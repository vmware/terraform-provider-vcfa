// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package fakevcfa

import (
	"fmt"
	"net/http"
	"sync"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

// Registry entries for the scriptable controller hooks. Each hook only does what a test programs,
// so it claims nothing about VCF Automation: evidence "scenario".
const (
	HookInjectStatus       = "hook.inject-status"
	HookRejectWrite        = "hook.reject-write"
	HookConditionsAfter    = "hook.conditions-after-reads"
	HookGeneration         = "hook.generation"
	HookHoldDeletion       = "hook.hold-deletion"
	HookOutOfBandChange    = "hook.out-of-band-change"
	HookSessionExpiry      = "hook.session-expiry"
	scenarioHookSourceNote = "test-programmed hook; spec/fake-vcfa.md \"Scriptable controller hooks\""
)

func init() {
	for id, description := range map[string]string{
		HookInjectStatus:    "A programmed verb on matching objects returns 403, 404, 409 or 429 (with Retry-After).",
		HookRejectWrite:     "A programmed write on matching objects is rejected with a given Kubernetes Status.",
		HookConditionsAfter: "Matching objects get programmed status conditions after N reads.",
		HookGeneration:      "A test bumps metadata.generation, and status.observedGeneration follows after N reads.",
		HookHoldDeletion:    "Deleting a matching object holds it behind a finalizer for N reads.",
		HookOutOfBandChange: "A test changes a stored object out of band, for drift tests.",
		HookSessionExpiry:   "Issued tokens stop working (401) at the Kubernetes endpoints after N requests until the next login, or every token is rejected.",
	} {
		register(Behaviour{ID: id, Description: description, Evidence: Scenario, Source: scenarioHookSourceNote, OptIn: true})
	}
}

// Match selects objects for a hook. Empty fields match anything.
type Match struct {
	Resource  schema.GroupVersionResource
	Namespace string
	Name      string
}

func (m Match) matches(req Request) bool {
	return (m.Resource.Empty() || m.Resource == req.Resource) &&
		(m.Namespace == "" || m.Namespace == req.Namespace) &&
		(m.Name == "" || m.Name == req.Name)
}

type statusHook struct {
	match     Match
	verb      Verb
	err       *apierrors.StatusError
	remaining int // negative: forever
	id        string
}

type readHook struct {
	match  Match
	after  int
	reads  map[string]int
	apply  func(obj *unstructured.Unstructured)
	id     string
	repeat bool
}

type deletionHold struct {
	match Match
	reads int
}

type hookSet struct {
	mu          sync.Mutex
	status      []*statusHook
	reads       []*readHook
	holds       []deletionHold
	held        map[string]int // object key to reads left before it goes away
	controllers []Controller
}

func newHookSet() *hookSet { return &hookSet{held: map[string]int{}} }

// Controller is the extension point for kind-specific behaviours. Each one belongs to one
// registry entry; the Server marks the entry as relied on whenever the controller acts.
type Controller struct {
	// Behaviour is the registry ID of what the controller does.
	Behaviour string
	// Resource is the resource the controller watches.
	Resource schema.GroupVersionResource
	// NotServed, if set, reports that the request's resource is not served at all.
	NotServed func(s *Server, req Request) bool
	// Intercept, if set, runs on every request for the resource before it is handled, reads
	// included. It may answer the request with an error, or return nil to let it through.
	Intercept func(s *Server, req Request) *apierrors.StatusError
	// Admit, if set, may reject a create (old nil), an update or patch, or a delete (new nil).
	Admit func(s *Server, req Request, old, new *unstructured.Unstructured) *apierrors.StatusError
	// AfterWrite, if set, runs after a successful write and may change the stored object in place.
	// It returns true when it changed it.
	AfterWrite func(s *Server, req Request, obj *unstructured.Unstructured) bool
	// AfterRead, if set, runs on every read of an object and may change it in place, as a
	// controller reconciling between reads would. It returns true when it changed it.
	AfterRead func(s *Server, req Request, obj *unstructured.Unstructured) bool
}

// controllerFactories install the default controllers of every new Server. Behaviour files add
// theirs from init.
var controllerFactories []func(s *Server)

// AddController installs a controller on the Server. Its behaviour must be in the registry.
func (s *Server) AddController(c Controller) {
	if _, ok := registry[c.Behaviour]; !ok {
		panic(fmt.Sprintf("fakevcfa: controller for unregistered behaviour %q", c.Behaviour))
	}
	s.hooks.mu.Lock()
	s.hooks.controllers = append(s.hooks.controllers, c)
	s.hooks.mu.Unlock()
}

func (s *Server) controllersFor(gvr schema.GroupVersionResource) []Controller {
	s.hooks.mu.Lock()
	defer s.hooks.mu.Unlock()
	var out []Controller
	for _, c := range s.hooks.controllers {
		if c.Resource == gvr {
			out = append(out, c)
		}
	}
	return out
}

func (s *Server) notServed(req Request) bool {
	for _, c := range s.controllersFor(req.Resource) {
		if c.NotServed != nil && c.NotServed(s, req) {
			s.use(c.Behaviour)
			return true
		}
	}
	return false
}

func (s *Server) intercept(req Request) *apierrors.StatusError {
	for _, c := range s.controllersFor(req.Resource) {
		if c.Intercept == nil {
			continue
		}
		if err := c.Intercept(s, req); err != nil {
			s.use(c.Behaviour)
			return err
		}
	}
	return nil
}

func (s *Server) admit(req Request, old, new *unstructured.Unstructured) *apierrors.StatusError {
	for _, c := range s.controllersFor(req.Resource) {
		if c.Admit == nil {
			continue
		}
		if err := c.Admit(s, req, old, new); err != nil {
			s.use(c.Behaviour)
			return err
		}
	}
	return nil
}

func (s *Server) afterWrite(req Request, obj *unstructured.Unstructured) {
	changed := false
	for _, c := range s.controllersFor(req.Resource) {
		if c.AfterWrite != nil && c.AfterWrite(s, req, obj) {
			s.use(c.Behaviour)
			changed = true
		}
	}
	if changed {
		obj.SetResourceVersion(s.store.nextResourceVersion())
		s.store.put(req.Resource, obj)
	}
}

// afterRead runs the read hooks and controllers on an object that was just read, and counts down
// a held deletion. It returns the object to answer with, and whether it is gone.
func (s *Server) afterRead(req Request, obj *unstructured.Unstructured) (*unstructured.Unstructured, bool) {
	key := req.Resource.String() + "|" + storeKey(req.Namespace, req.Name)

	s.hooks.mu.Lock()
	if left, ok := s.hooks.held[key]; ok && obj.GetDeletionTimestamp() != nil {
		if left <= 1 {
			delete(s.hooks.held, key)
			s.hooks.mu.Unlock()
			if len(withoutHoldFinalizer(obj.GetFinalizers())) == 0 {
				s.store.remove(req.Resource, req.Namespace, req.Name)
				return nil, true
			}
			obj.SetFinalizers(withoutHoldFinalizer(obj.GetFinalizers()))
			obj.SetResourceVersion(s.store.nextResourceVersion())
			s.store.put(req.Resource, obj)
			return obj, false
		}
		s.hooks.held[key] = left - 1
	}
	var due []*readHook
	for _, h := range s.hooks.reads {
		if !h.match.matches(req) {
			continue
		}
		h.reads[key]++
		if h.reads[key] == h.after || (h.repeat && h.reads[key] > h.after) {
			due = append(due, h)
		}
	}
	s.hooks.mu.Unlock()

	changed := false
	for _, h := range due {
		h.apply(obj)
		s.use(h.id)
		changed = true
	}
	for _, c := range s.controllersFor(req.Resource) {
		if c.AfterRead != nil && c.AfterRead(s, req, obj) {
			s.use(c.Behaviour)
			changed = true
		}
	}
	if changed {
		obj.SetResourceVersion(s.store.nextResourceVersion())
		s.store.put(req.Resource, obj)
	}
	return obj, false
}

const holdFinalizer = "fakevcfa.test/hold-deletion"

func withoutHoldFinalizer(finalizers []string) []string {
	var out []string
	for _, f := range finalizers {
		if f != holdFinalizer {
			out = append(out, f)
		}
	}
	return out
}

// injected returns the error a status hook programs for the request, if any.
func (h *hookSet) injected(s *Server, req Request) *apierrors.StatusError {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, hook := range h.status {
		if hook.remaining == 0 || hook.verb != req.Verb || !hook.match.matches(req) {
			continue
		}
		if hook.remaining > 0 {
			hook.remaining--
		}
		markRelied(hook.id)
		return hook.err
	}
	return nil
}

// holdDeletion reports whether a deletion hold applies to the request, and arms it.
func (h *hookSet) holdDeletion(s *Server, req Request) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, hold := range h.holds {
		if hold.match.matches(req) {
			key := req.Resource.String() + "|" + storeKey(req.Namespace, req.Name)
			if _, armed := h.held[key]; !armed {
				h.held[key] = hold.reads
				if obj := s.store.get(req.Resource, req.Namespace, req.Name); obj != nil {
					obj.SetFinalizers(append(obj.GetFinalizers(), holdFinalizer))
					s.store.put(req.Resource, obj)
				}
			}
			markRelied(HookHoldDeletion)
			return true
		}
	}
	return false
}

// InjectStatus makes the verb on matching objects fail with the HTTP status code, which must be
// 403, 404, 409 or 429, for the next times requests (every request when times is 0 or less).
func (s *Server) InjectStatus(m Match, verb Verb, code int, times int) {
	gr := m.Resource.GroupResource()
	var err *apierrors.StatusError
	switch code {
	case http.StatusForbidden:
		err = apierrors.NewForbidden(gr, m.Name, fmt.Errorf("fakevcfa: injected 403"))
	case http.StatusNotFound:
		err = apierrors.NewNotFound(gr, m.Name)
	case http.StatusConflict:
		if verb == VerbCreate {
			err = apierrors.NewAlreadyExists(gr, m.Name)
		} else {
			err = apierrors.NewConflict(gr, m.Name, fmt.Errorf("fakevcfa: injected 409"))
		}
	case http.StatusTooManyRequests:
		err = apierrors.NewTooManyRequests("fakevcfa: injected 429", 1)
	default:
		s.t.Fatalf("fakevcfa: InjectStatus supports 403, 404, 409 and 429, not %d", code)
	}
	s.addStatusHook(m, verb, err, times, HookInjectStatus)
}

// RejectWrite makes the write verb on matching objects fail with the given Kubernetes Status, for
// the next times requests (every request when times is 0 or less).
func (s *Server) RejectWrite(m Match, verb Verb, status metav1.Status, times int) {
	if verb == VerbGet || verb == VerbList {
		s.t.Fatalf("fakevcfa: RejectWrite takes a write verb, not %s", verb)
	}
	if status.Code == 0 {
		s.t.Fatalf("fakevcfa: RejectWrite needs a Status with a code")
	}
	s.addStatusHook(m, verb, &apierrors.StatusError{ErrStatus: status}, times, HookRejectWrite)
}

func (s *Server) addStatusHook(m Match, verb Verb, err *apierrors.StatusError, times int, id string) {
	if times <= 0 {
		times = -1
	}
	s.hooks.mu.Lock()
	s.hooks.status = append(s.hooks.status, &statusHook{match: m, verb: verb, err: err, remaining: times, id: id})
	s.hooks.mu.Unlock()
}

// SetConditionsAfterReads sets the conditions in status.conditions of each matching object on its
// reads-th read, replacing conditions of the same type. Each condition gets the object's current
// generation as observedGeneration.
func (s *Server) SetConditionsAfterReads(m Match, reads int, conditions ...metav1.Condition) {
	s.addReadHook(m, reads, false, HookConditionsAfter, func(obj *unstructured.Unstructured) {
		setConditions(obj, conditions...)
	})
}

// ObserveGenerationAfterReads sets status.observedGeneration to metadata.generation on each
// matching object from its reads-th read on.
func (s *Server) ObserveGenerationAfterReads(m Match, reads int) {
	s.addReadHook(m, reads, true, HookGeneration, func(obj *unstructured.Unstructured) {
		_ = unstructured.SetNestedField(obj.Object, obj.GetGeneration(), "status", "observedGeneration")
	})
}

func (s *Server) addReadHook(m Match, reads int, repeat bool, id string, apply func(*unstructured.Unstructured)) {
	if reads < 1 {
		reads = 1
	}
	s.hooks.mu.Lock()
	s.hooks.reads = append(s.hooks.reads, &readHook{match: m, after: reads, reads: map[string]int{}, apply: apply, id: id, repeat: repeat})
	s.hooks.mu.Unlock()
}

// HoldDeletion makes a delete of each matching object set its deletionTimestamp and keep it,
// behind a finalizer, for the given number of reads before it goes away.
func (s *Server) HoldDeletion(m Match, reads int) {
	if reads < 1 {
		reads = 1
	}
	s.hooks.mu.Lock()
	s.hooks.holds = append(s.hooks.holds, deletionHold{match: m, reads: reads})
	s.hooks.mu.Unlock()
}

// BumpGeneration increments metadata.generation of a stored object, as a spec change by someone
// else would.
func (s *Server) BumpGeneration(gvr schema.GroupVersionResource, namespace, name string) {
	s.Mutate(gvr, namespace, name, func(obj *unstructured.Unstructured) {
		obj.SetGeneration(obj.GetGeneration() + 1)
	})
	s.use(HookGeneration)
}

// Mutate changes a stored object out of band, for drift tests. The test fails if the object does
// not exist.
func (s *Server) Mutate(gvr schema.GroupVersionResource, namespace, name string, change func(obj *unstructured.Unstructured)) {
	obj := s.store.get(gvr, namespace, name)
	if obj == nil {
		s.t.Fatalf("fakevcfa: Mutate: %s %s not found", gvr, storeKey(namespace, name))
		return
	}
	change(obj)
	obj.SetResourceVersion(s.store.nextResourceVersion())
	s.store.put(gvr, obj)
	s.use(HookOutOfBandChange)
}

// Get returns a copy of a stored object, or nil, for test assertions.
func (s *Server) Get(gvr schema.GroupVersionResource, namespace, name string) *unstructured.Unstructured {
	return s.store.get(gvr, namespace, name)
}

// List returns copies of the stored objects of a resource in a namespace (every namespace when
// empty), for test assertions.
func (s *Server) List(gvr schema.GroupVersionResource, namespace string) []*unstructured.Unstructured {
	return s.store.list(gvr, namespace)
}

func setConditions(obj *unstructured.Unstructured, conditions ...metav1.Condition) {
	var existing []metav1.Condition
	if raw, ok, _ := unstructured.NestedSlice(obj.Object, "status", "conditions"); ok {
		for _, item := range raw {
			m, ok := item.(map[string]any)
			if !ok {
				continue
			}
			var c metav1.Condition
			if err := fromUnstructured(m, &c); err == nil {
				existing = append(existing, c)
			}
		}
	}
	for _, c := range conditions {
		c.ObservedGeneration = obj.GetGeneration()
		if c.LastTransitionTime.IsZero() {
			c.LastTransitionTime = metav1.Now()
		}
		meta.SetStatusCondition(&existing, c)
	}
	out := make([]any, 0, len(existing))
	for _, c := range existing {
		m, err := toUnstructured(&c)
		if err != nil {
			panic(err)
		}
		out = append(out, m)
	}
	if err := unstructured.SetNestedSlice(obj.Object, out, "status", "conditions"); err != nil {
		panic(err)
	}
}
