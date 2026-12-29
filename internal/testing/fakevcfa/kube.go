// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package fakevcfa

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"time"

	jsonpatch "gopkg.in/evanphx/json-patch.v4"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/uuid"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
)

const cciPrefix = "/cci/kubernetes"

// endpoint is one Kubernetes API endpoint of the Server: CCI, or one Supervisor namespace.
type endpoint struct {
	base                string
	supervisorNamespace string
}

// Verb is a Kubernetes API verb, as hooks match it.
type Verb string

const (
	VerbGet    Verb = "get"
	VerbList   Verb = "list"
	VerbCreate Verb = "create"
	VerbUpdate Verb = "update"
	VerbPatch  Verb = "patch"
	VerbDelete Verb = "delete"
)

// Request is a parsed Kubernetes API request, as hooks and behaviours see it.
type Request struct {
	Verb      Verb
	Resource  schema.GroupVersionResource
	Namespace string
	Name      string
	// SupervisorNamespace is the Supervisor namespace whose endpoint received the request, or
	// empty for CCI.
	SupervisorNamespace string
	// APIToken is true when the request's token was exchanged from an API token.
	APIToken bool
}

// parseKubernetesPath splits a Kubernetes API path (/api/v1/... or /apis/<group>/<version>/...)
// into resource, namespace and name.
func parseKubernetesPath(path string) (gvr schema.GroupVersionResource, namespace, name, subresource string, err error) {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	var rest []string
	switch {
	case len(parts) >= 2 && parts[0] == "api":
		gvr.Version = parts[1]
		rest = parts[2:]
	case len(parts) >= 3 && parts[0] == "apis":
		gvr.Group, gvr.Version = parts[1], parts[2]
		rest = parts[3:]
	default:
		return gvr, "", "", "", fmt.Errorf("not a Kubernetes API path: %s", path)
	}
	if len(rest) >= 3 && rest[0] == "namespaces" {
		namespace = rest[1]
		rest = rest[2:]
	}
	if len(rest) == 0 || len(rest) > 3 {
		return gvr, "", "", "", fmt.Errorf("unsupported Kubernetes API path: %s", path)
	}
	gvr.Resource = rest[0]
	if len(rest) > 1 {
		name = rest[1]
	}
	if len(rest) > 2 {
		subresource = rest[2]
	}
	return gvr, namespace, name, subresource, nil
}

func verbOf(method string, hasName bool) (Verb, bool) {
	switch method {
	case http.MethodGet:
		if hasName {
			return VerbGet, true
		}
		return VerbList, true
	case http.MethodPost:
		return VerbCreate, !hasName
	case http.MethodPut:
		return VerbUpdate, hasName
	case http.MethodPatch:
		return VerbPatch, hasName
	case http.MethodDelete:
		return VerbDelete, hasName
	}
	return "", false
}

func (s *Server) serveKubernetes(w http.ResponseWriter, r *http.Request, ep endpoint) {
	if !s.auth.authorized(r, true) {
		writeStatus(w, apierrors.NewUnauthorized("the session token is missing, invalid or expired"))
		return
	}

	gvr, namespace, name, subresource, err := parseKubernetesPath(strings.TrimPrefix(r.URL.Path, ep.base))
	if err != nil {
		writeStatus(w, apierrors.NewNotFound(schema.GroupResource{}, r.URL.Path))
		return
	}
	verb, ok := verbOf(r.Method, name != "")
	if !ok || subresource != "" {
		writeStatus(w, apierrors.NewMethodNotSupported(gvr.GroupResource(), r.Method))
		return
	}
	req := Request{Verb: verb, Resource: gvr, Namespace: namespace, Name: name, SupervisorNamespace: ep.supervisorNamespace, APIToken: s.auth.issuedForAPIToken(r)}

	kind, served := s.store.kind(gvr)
	if !served || s.notServed(req) {
		writeStatus(w, apierrors.NewNotFound(gvr.GroupResource(), ""))
		return
	}
	if kind.Namespaced != (namespace != "") && verb != VerbList {
		writeStatus(w, apierrors.NewBadRequest(fmt.Sprintf("%s is namespaced=%t", gvr.Resource, kind.Namespaced)))
		return
	}

	if statusErr := s.hooks.injected(s, req); statusErr != nil {
		writeStatus(w, statusErr)
		return
	}
	if statusErr := s.intercept(req); statusErr != nil {
		writeStatus(w, statusErr)
		return
	}

	switch verb {
	case VerbGet:
		s.handleGet(w, req)
	case VerbList:
		s.handleList(w, r, req, kind)
	case VerbCreate:
		s.handleCreate(w, r, req, kind)
	case VerbUpdate:
		s.handleUpdate(w, r, req)
	case VerbPatch:
		s.handlePatch(w, r, req)
	case VerbDelete:
		s.handleDelete(w, req)
	}
}

func (s *Server) handleGet(w http.ResponseWriter, req Request) {
	obj := s.store.get(req.Resource, req.Namespace, req.Name)
	if obj == nil {
		writeStatus(w, apierrors.NewNotFound(req.Resource.GroupResource(), req.Name))
		return
	}
	obj, gone := s.afterRead(req, obj)
	if gone {
		writeStatus(w, apierrors.NewNotFound(req.Resource.GroupResource(), req.Name))
		return
	}
	writeJSON(w, http.StatusOK, obj.Object)
}

func (s *Server) handleList(w http.ResponseWriter, r *http.Request, req Request, kind Kind) {
	if fs := r.URL.Query().Get("fieldSelector"); fs != "" {
		writeStatus(w, apierrors.NewBadRequest("fakevcfa: field selectors are not served yet"))
		return
	}
	selector := labels.Everything()
	if ls := r.URL.Query().Get("labelSelector"); ls != "" {
		var err error
		if selector, err = labels.Parse(ls); err != nil {
			writeStatus(w, apierrors.NewBadRequest(err.Error()))
			return
		}
	}
	items := []any{}
	for _, obj := range s.store.list(req.Resource, req.Namespace) {
		if selector.Matches(labels.Set(obj.GetLabels())) {
			items = append(items, obj.Object)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"apiVersion": req.Resource.GroupVersion().String(),
		"kind":       kind.Name + "List",
		"metadata":   map[string]any{"resourceVersion": s.store.currentResourceVersion()},
		"items":      items,
	})
}

func readObject(r *http.Request) (*unstructured.Unstructured, *apierrors.StatusError) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, apierrors.NewBadRequest(err.Error())
	}
	obj := &unstructured.Unstructured{}
	contentType, _, _ := strings.Cut(r.Header.Get("Content-Type"), ";")
	if contentType == runtime.ContentTypeProtobuf {
		// client-go's typed clientset sends built-in kinds, such as Secrets, as protobuf.
		typed, gvk, err := clientgoscheme.Codecs.UniversalDeserializer().Decode(body, nil, nil)
		if err != nil {
			return nil, apierrors.NewBadRequest(fmt.Sprintf("invalid protobuf body: %s", err))
		}
		if obj.Object, err = runtime.DefaultUnstructuredConverter.ToUnstructured(typed); err != nil {
			return nil, apierrors.NewBadRequest(err.Error())
		}
		obj.SetAPIVersion(gvk.GroupVersion().String())
		obj.SetKind(gvk.Kind)
		return obj, nil
	}
	if err := json.Unmarshal(body, &obj.Object); err != nil {
		return nil, apierrors.NewBadRequest(fmt.Sprintf("invalid JSON body: %s", err))
	}
	return obj, nil
}

func (s *Server) handleCreate(w http.ResponseWriter, r *http.Request, req Request, kind Kind) {
	obj, statusErr := readObject(r)
	if statusErr != nil {
		writeStatus(w, statusErr)
		return
	}
	if obj.GetName() == "" && obj.GetGenerateName() != "" {
		obj.SetName(obj.GetGenerateName() + randomHex(3))
	}
	if obj.GetName() == "" {
		writeStatus(w, apierrors.NewBadRequest("metadata.name is required"))
		return
	}
	if ns := obj.GetNamespace(); ns != "" && ns != req.Namespace {
		writeStatus(w, apierrors.NewBadRequest(fmt.Sprintf("the namespace of the object (%s) does not match the namespace of the request (%s)", ns, req.Namespace)))
		return
	}
	req.Name = obj.GetName()
	if s.store.get(req.Resource, req.Namespace, req.Name) != nil {
		writeStatus(w, apierrors.NewAlreadyExists(req.Resource.GroupResource(), req.Name))
		return
	}

	obj.SetNamespace(req.Namespace)
	obj.SetUID(uuid.NewUUID())
	obj.SetCreationTimestamp(metav1.NewTime(time.Now().UTC().Truncate(time.Second)))
	obj.SetResourceVersion(s.store.nextResourceVersion())
	if req.Resource.Group != "" {
		obj.SetGeneration(1)
		// Kinds served with a status subresource ignore the status of a create.
		delete(obj.Object, "status")
	}
	if kind.Name == "Secret" {
		foldStringData(obj)
	}
	if statusErr := s.admit(req, nil, obj); statusErr != nil {
		writeStatus(w, statusErr)
		return
	}
	s.store.put(req.Resource, obj)
	s.afterWrite(req, obj)
	writeJSON(w, http.StatusCreated, s.store.get(req.Resource, req.Namespace, req.Name).Object)
}

func (s *Server) handleUpdate(w http.ResponseWriter, r *http.Request, req Request) {
	stored := s.store.get(req.Resource, req.Namespace, req.Name)
	if stored == nil {
		writeStatus(w, apierrors.NewNotFound(req.Resource.GroupResource(), req.Name))
		return
	}
	obj, statusErr := readObject(r)
	if statusErr != nil {
		writeStatus(w, statusErr)
		return
	}
	if obj.GetName() != req.Name {
		writeStatus(w, apierrors.NewBadRequest("metadata.name does not match the request"))
		return
	}
	s.finishWrite(w, req, stored, obj)
}

func (s *Server) handlePatch(w http.ResponseWriter, r *http.Request, req Request) {
	stored := s.store.get(req.Resource, req.Namespace, req.Name)
	if stored == nil {
		writeStatus(w, apierrors.NewNotFound(req.Resource.GroupResource(), req.Name))
		return
	}
	patch, err := io.ReadAll(r.Body)
	if err != nil {
		writeStatus(w, apierrors.NewBadRequest(err.Error()))
		return
	}
	original, err := json.Marshal(stored.Object)
	if err != nil {
		writeStatus(w, apierrors.NewInternalError(err))
		return
	}

	var patched []byte
	contentType, _, _ := strings.Cut(r.Header.Get("Content-Type"), ";")
	switch contentType {
	case string(types.MergePatchType):
		patched, err = jsonpatch.MergePatch(original, patch)
	case string(types.JSONPatchType):
		var p jsonpatch.Patch
		if p, err = jsonpatch.DecodePatch(patch); err == nil {
			patched, err = p.Apply(original)
		}
	default:
		writeStatus(w, apierrors.NewGenericServerResponse(http.StatusUnsupportedMediaType, "patch", req.Resource.GroupResource(), req.Name,
			fmt.Sprintf("fakevcfa serves only JSON merge patch and JSON patch, not %q", contentType), 0, false))
		return
	}
	if err != nil {
		writeStatus(w, apierrors.NewBadRequest(fmt.Sprintf("invalid patch: %s", err)))
		return
	}
	obj := &unstructured.Unstructured{}
	if err := json.Unmarshal(patched, &obj.Object); err != nil {
		writeStatus(w, apierrors.NewBadRequest(err.Error()))
		return
	}
	s.finishWrite(w, req, stored, obj)
}

// finishWrite completes an update or a patch: it checks the resource version, keeps the fields
// the server owns, bumps the generation on a spec change, and stores the object.
func (s *Server) finishWrite(w http.ResponseWriter, req Request, stored, obj *unstructured.Unstructured) {
	if rv := obj.GetResourceVersion(); rv != "" && rv != stored.GetResourceVersion() {
		writeStatus(w, apierrors.NewConflict(req.Resource.GroupResource(), req.Name,
			fmt.Errorf("the object has been modified; please apply your changes to the latest version and try again")))
		return
	}
	obj.SetNamespace(stored.GetNamespace())
	obj.SetName(stored.GetName())
	obj.SetUID(stored.GetUID())
	obj.SetCreationTimestamp(stored.GetCreationTimestamp())
	obj.SetDeletionTimestamp(stored.GetDeletionTimestamp())
	obj.SetGeneration(stored.GetGeneration())
	if req.Resource.Group != "" {
		// Kinds served with a status subresource keep their status on a write to the main resource.
		if status, ok := stored.Object["status"]; ok {
			obj.Object["status"] = status
		} else {
			delete(obj.Object, "status")
		}
		if !reflect.DeepEqual(stored.Object["spec"], obj.Object["spec"]) {
			obj.SetGeneration(stored.GetGeneration() + 1)
		}
	}
	if obj.GetKind() == "Secret" {
		foldStringData(obj)
	}
	if statusErr := s.admit(req, stored, obj); statusErr != nil {
		writeStatus(w, statusErr)
		return
	}
	obj.SetResourceVersion(s.store.nextResourceVersion())

	// An object being deleted goes away once its last finalizer is removed.
	if obj.GetDeletionTimestamp() != nil && len(obj.GetFinalizers()) == 0 {
		s.store.remove(req.Resource, req.Namespace, req.Name)
		writeJSON(w, http.StatusOK, obj.Object)
		return
	}
	s.store.put(req.Resource, obj)
	s.afterWrite(req, obj)
	writeJSON(w, http.StatusOK, s.store.get(req.Resource, req.Namespace, req.Name).Object)
}

func (s *Server) handleDelete(w http.ResponseWriter, req Request) {
	stored := s.store.get(req.Resource, req.Namespace, req.Name)
	if stored == nil {
		writeStatus(w, apierrors.NewNotFound(req.Resource.GroupResource(), req.Name))
		return
	}
	if statusErr := s.admit(req, stored, nil); statusErr != nil {
		writeStatus(w, statusErr)
		return
	}
	held := s.hooks.holdDeletion(s, req)
	stored = s.store.get(req.Resource, req.Namespace, req.Name)
	if held || len(stored.GetFinalizers()) > 0 {
		if stored.GetDeletionTimestamp() == nil {
			now := metav1.NewTime(time.Now().UTC().Truncate(time.Second))
			stored.SetDeletionTimestamp(&now)
			stored.SetResourceVersion(s.store.nextResourceVersion())
			s.store.put(req.Resource, stored)
		}
		s.afterWrite(req, stored)
		writeJSON(w, http.StatusOK, stored.Object)
		return
	}
	s.store.remove(req.Resource, req.Namespace, req.Name)
	s.afterWrite(req, stored)
	writeJSON(w, http.StatusOK, map[string]any{
		"kind": "Status", "apiVersion": "v1", "status": metav1.StatusSuccess,
		"details": map[string]any{"name": req.Name, "group": req.Resource.Group, "kind": req.Resource.Resource, "uid": string(stored.GetUID())},
	})
}

// foldStringData moves a Secret's stringData into data, base64-encoded, as the Kubernetes API
// server does for every Secret write.
func foldStringData(obj *unstructured.Unstructured) {
	stringData, ok := obj.Object["stringData"].(map[string]any)
	if !ok {
		return
	}
	data, _ := obj.Object["data"].(map[string]any)
	if data == nil {
		data = map[string]any{}
	}
	for k, v := range stringData {
		if str, ok := v.(string); ok {
			data[k] = base64.StdEncoding.EncodeToString([]byte(str))
		}
	}
	obj.Object["data"] = data
	delete(obj.Object, "stringData")
}

func writeStatus(w http.ResponseWriter, statusErr *apierrors.StatusError) {
	status := statusErr.ErrStatus
	status.Kind = "Status"
	status.APIVersion = "v1"
	if status.Status == "" {
		status.Status = metav1.StatusFailure
	}
	// The Kubernetes API server sends Retry-After with a 429; client-go retries only when it is set.
	if status.Details != nil && status.Details.RetryAfterSeconds > 0 {
		w.Header().Set("Retry-After", strconv.Itoa(int(status.Details.RetryAfterSeconds)))
	}
	writeJSON(w, int(status.Code), status)
}
