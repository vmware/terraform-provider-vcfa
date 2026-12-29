//go:build unit || ALL

// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package fakevcfa_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/types"

	"github.com/vmware/terraform-provider-vcfa/internal/provider/kubernetes"
	"github.com/vmware/terraform-provider-vcfa/internal/testing/fakevcfa"
	"github.com/vmware/terraform-provider-vcfa/vcfa"
)

func login(t *testing.T, s *fakevcfa.Server, apiToken bool) *vcfa.VCDClient {
	t.Helper()
	config := vcfa.Config{Href: s.URL(), SysOrg: s.Org, Org: s.Org, InsecureFlag: true}
	if apiToken {
		config.ApiToken = s.APIToken
	} else {
		config.User, config.Password = s.User, s.Password
	}
	client, err := config.Client()
	if err != nil {
		t.Fatalf("login: %s\nrequests: %v", err, s.Requests())
	}
	return client
}

func namespaceClient(t *testing.T, s *fakevcfa.Server, tmClient *vcfa.VCDClient) *kubernetes.Client {
	t.Helper()
	k, err := kubernetes.NewClient(tmClient, fakevcfa.DefaultProject, fakevcfa.DefaultSupervisorNamespace)
	if err != nil {
		t.Fatalf("NewClient: %s\nrequests: %v", err, s.Requests())
	}
	return k
}

func TestSessionLoginAndSeededSecret(t *testing.T) {
	s := fakevcfa.New(t)
	s.SeedSecret(fakevcfa.DefaultSupervisorNamespace, "seeded", map[string]string{"key": "value"})

	k := namespaceClient(t, s, login(t, s, false))
	secret, err := k.ReadSecret(context.Background(), fakevcfa.DefaultSupervisorNamespace, "seeded")
	if err != nil {
		t.Fatalf("ReadSecret: %s", err)
	}
	if got := string(secret.Data["key"]); got != "value" {
		t.Fatalf("secret data: got %q, want %q", got, "value")
	}
	if secret.UID == "" || secret.ResourceVersion == "" {
		t.Fatalf("seeded secret lacks uid or resourceVersion: %+v", secret.ObjectMeta)
	}

	// The Supervisor namespace was looked up through CCI, and the Secret read at its endpoint
	// under the random prefix.
	var sawLookup, sawRead bool
	for _, r := range s.Requests() {
		sawLookup = sawLookup || r == "GET /cci/kubernetes/apis/infrastructure.cci.vmware.com/v1alpha3/namespaces/team-a/supervisornamespaces/team-a-x7k2p"
		sawRead = sawRead || (strings.HasSuffix(r, "/team-a-x7k2p/api/v1/namespaces/team-a-x7k2p/secrets/seeded") && !strings.Contains(r, "/cci/"))
	}
	if !sawLookup || !sawRead {
		t.Fatalf("expected a CCI lookup and an endpoint read, got %v", s.Requests())
	}
}

func TestAPITokenLogin(t *testing.T) {
	s := fakevcfa.New(t)
	k := namespaceClient(t, s, login(t, s, true))
	_, err := k.ReadSecret(context.Background(), fakevcfa.DefaultSupervisorNamespace, "missing")
	if !apierrors.IsNotFound(err) {
		t.Fatalf("reading a missing Secret: got %v, want NotFound", err)
	}
	if s.Logins() != 1 {
		t.Fatalf("expected one token exchange, got requests %v", s.Requests())
	}
}

func TestWrongPasswordIsRejected(t *testing.T) {
	s := fakevcfa.New(t)
	config := vcfa.Config{Href: s.URL(), SysOrg: s.Org, Org: s.Org, User: s.User, Password: "wrong", InsecureFlag: true}
	if _, err := config.Client(); err == nil {
		t.Fatal("login with a wrong password succeeded")
	}
}

func secretPayload(name string, data map[string]string) *map[string]any {
	stringData := map[string]any{}
	for k, v := range data {
		stringData[k] = v
	}
	payload := map[string]any{
		"apiVersion": "v1", "kind": "Secret",
		"metadata":   map[string]any{"name": name},
		"stringData": stringData,
	}
	return &payload
}

func TestGenericCRUDAndMergePatch(t *testing.T) {
	s := fakevcfa.New(t)
	k := namespaceClient(t, s, login(t, s, false))
	ctx := context.Background()
	ns := fakevcfa.DefaultSupervisorNamespace

	var created unstructured.Unstructured
	if err := k.CreateNamespaceScopedResource(ctx, fakevcfa.SecretsGVR, ns, secretPayload("s1", map[string]string{"a": "1"}), &created.Object, false); err != nil {
		t.Fatalf("create: %s", err)
	}
	if created.GetUID() == "" {
		t.Fatal("created object has no uid")
	}
	if err := k.CreateNamespaceScopedResource(ctx, fakevcfa.SecretsGVR, ns, secretPayload("s1", nil), &created.Object, false); !apierrors.IsAlreadyExists(err) {
		t.Fatalf("second create: got %v, want AlreadyExists", err)
	}

	patch, _ := json.Marshal(map[string]any{"data": map[string]any{"a": nil, "b": "Mg=="}})
	var patched unstructured.Unstructured
	if err := k.PatchNamespaceScopedResource(ctx, fakevcfa.SecretsGVR, ns, "s1", types.MergePatchType, patch, &patched.Object, false); err != nil {
		t.Fatalf("patch: %s", err)
	}
	data, _, _ := unstructured.NestedStringMap(patched.Object, "data")
	if _, ok := data["a"]; ok || data["b"] != "Mg==" {
		t.Fatalf("merge patch result: %v", data)
	}
	if patched.GetUID() != created.GetUID() {
		t.Fatal("patch changed the uid")
	}

	if err := k.DeleteNamespaceScopedResource(ctx, ns, "s1", fakevcfa.SecretsGVR, false); err != nil {
		t.Fatalf("delete: %s", err)
	}
	if _, err := k.ReadSecret(ctx, ns, "s1"); !apierrors.IsNotFound(err) {
		t.Fatalf("read after delete: got %v, want NotFound", err)
	}
	if got := fakevcfa.ReliedOn(fakevcfa.Proposed); len(got) == 0 || got[0] != fakevcfa.BehaviourSecretTenantWrite {
		t.Fatalf("secret writes should rely on %s, got %v", fakevcfa.BehaviourSecretTenantWrite, got)
	}
}

func TestInjectedStatusCodes(t *testing.T) {
	s := fakevcfa.New(t)
	k := namespaceClient(t, s, login(t, s, false))
	ctx := context.Background()
	ns := fakevcfa.DefaultSupervisorNamespace
	s.SeedSecret(ns, "target", nil)

	for _, tc := range []struct {
		code  int
		check func(error) bool
	}{
		{http.StatusForbidden, apierrors.IsForbidden},
		{http.StatusNotFound, apierrors.IsNotFound},
		{http.StatusConflict, apierrors.IsConflict},
	} {
		s.InjectStatus(fakevcfa.Match{Resource: fakevcfa.SecretsGVR, Name: "target"}, fakevcfa.VerbGet, tc.code, 1)
		if _, err := k.ReadSecret(ctx, ns, "target"); !tc.check(err) {
			t.Fatalf("injected %d: got %v", tc.code, err)
		}
		if _, err := k.ReadSecret(ctx, ns, "target"); err != nil {
			t.Fatalf("after one injected %d, the next read should pass: %s", tc.code, err)
		}
	}

	s.RejectWrite(fakevcfa.Match{Resource: fakevcfa.SecretsGVR}, fakevcfa.VerbCreate, metav1.Status{
		Code: http.StatusUnprocessableEntity, Reason: metav1.StatusReasonInvalid, Message: "rejected by test",
	}, 1)
	var out unstructured.Unstructured
	if err := k.CreateNamespaceScopedResource(ctx, fakevcfa.SecretsGVR, ns, secretPayload("new", nil), &out.Object, false); !apierrors.IsInvalid(err) {
		t.Fatalf("rejected create: got %v, want Invalid", err)
	}
}

func TestConditionsGenerationAndDeletionHold(t *testing.T) {
	s := fakevcfa.New(t)
	k := namespaceClient(t, s, login(t, s, false))
	ctx := context.Background()
	project := fakevcfa.DefaultProject
	name := fakevcfa.DefaultSupervisorNamespace
	gvr := fakevcfa.SupervisorNamespacesGVR
	cci, err := kubernetes.NewClient(login(t, s, false), project, "")
	if err != nil {
		t.Fatal(err)
	}

	match := fakevcfa.Match{Resource: gvr, Namespace: project, Name: name}
	s.SetConditionsAfterReads(match, 2, metav1.Condition{Type: "Degraded", Status: metav1.ConditionTrue, Reason: "Test"})
	read := func() *unstructured.Unstructured {
		var obj unstructured.Unstructured
		if err := cci.ReadNamespaceScopedResource(ctx, project, name, gvr, &obj.Object); err != nil {
			t.Fatalf("read: %s", err)
		}
		return &obj
	}
	hasDegraded := func(obj *unstructured.Unstructured) bool {
		conditions, _, _ := unstructured.NestedSlice(obj.Object, "status", "conditions")
		for _, c := range conditions {
			if c.(map[string]any)["type"] == "Degraded" {
				return true
			}
		}
		return false
	}
	if hasDegraded(read()) {
		t.Fatal("condition set before the second read")
	}
	if !hasDegraded(read()) {
		t.Fatal("condition missing after the second read")
	}

	s.BumpGeneration(gvr, project, name)
	s.ObserveGenerationAfterReads(match, 1)
	obj := read()
	observed, _, _ := unstructured.NestedInt64(obj.Object, "status", "observedGeneration")
	if obj.GetGeneration() != 2 || observed != 2 {
		t.Fatalf("generation %d, observedGeneration %d: want 2 and 2", obj.GetGeneration(), observed)
	}

	s.HoldDeletion(match, 2)
	if err := cci.DeleteNamespaceScopedResource(ctx, project, name, gvr, false); err != nil {
		t.Fatalf("delete: %s", err)
	}
	if read().GetDeletionTimestamp() == nil {
		t.Fatal("held object has no deletionTimestamp")
	}
	var gone unstructured.Unstructured
	if err := cci.ReadNamespaceScopedResource(ctx, project, name, gvr, &gone.Object); !apierrors.IsNotFound(err) {
		t.Fatalf("after the hold: got %v, want NotFound", err)
	}
	_ = k
}

func TestExpiredTokenReturns401UntilLogin(t *testing.T) {
	s := fakevcfa.New(t)
	tmClient := login(t, s, false)
	k := namespaceClient(t, s, tmClient)
	ctx := context.Background()
	s.SeedSecret(fakevcfa.DefaultSupervisorNamespace, "x", nil)

	s.ExpireTokensAfter(1)
	if _, err := k.ReadSecret(ctx, fakevcfa.DefaultSupervisorNamespace, "x"); !apierrors.IsUnauthorized(err) {
		t.Fatalf("got %v, want Unauthorized", err)
	}
	k2 := namespaceClient(t, s, login(t, s, false))
	if _, err := k2.ReadSecret(ctx, fakevcfa.DefaultSupervisorNamespace, "x"); err != nil {
		t.Fatalf("after a new login: %s", err)
	}
}

func TestRegistryRules(t *testing.T) {
	for _, b := range fakevcfa.Behaviours() {
		if b.ID == "" || b.Description == "" || b.Source == "" {
			t.Errorf("incomplete registry entry: %+v", b)
		}
		switch b.Evidence {
		case fakevcfa.Documented, fakevcfa.Reported, fakevcfa.Scenario:
		case fakevcfa.Proposed:
			if !strings.Contains(b.Source, "lab check") {
				t.Errorf("proposed behaviour %s names no lab check", b.ID)
			}
		default:
			t.Errorf("behaviour %s has unknown evidence %q", b.ID, b.Evidence)
		}
		if b.Evidence == fakevcfa.Scenario && !b.OptIn {
			t.Errorf("scenario behaviour %s must be opt-in", b.ID)
		}
	}
	for _, id := range []string{
		fakevcfa.BehaviourVMCreated, fakevcfa.BehaviourVMDefaultEth0, fakevcfa.BehaviourVMInterfacesImmutable,
		fakevcfa.BehaviourVMImageRef, fakevcfa.BehaviourVMClassImmutable, fakevcfa.BehaviourVMV1alpha5NotServed,
		fakevcfa.BehaviourVMSeedClassesImages, fakevcfa.BehaviourVMClusterImagesForbidden,
		fakevcfa.BehaviourNSXSeedSubnets, fakevcfa.BehaviourSecretTenantWrite,
	} {
		if _, ok := fakevcfa.Lookup(id); !ok {
			t.Errorf("PR 1 behaviour %s missing from the registry", id)
		}
	}
	// PR 2: the IDs of spec/pr-2-postgres-policy.md section 4, with their evidence.
	for id, evidence := range map[string]fakevcfa.Evidence{
		fakevcfa.BehaviourDSMServed: fakevcfa.Proposed, fakevcfa.BehaviourDSMAPIToken: fakevcfa.Proposed,
		fakevcfa.BehaviourDSMBindingPath: fakevcfa.Proposed, fakevcfa.BehaviourDSMBindingSeed: fakevcfa.Documented,
		fakevcfa.BehaviourDSMBindingStatus: fakevcfa.Scenario, fakevcfa.BehaviourDSMBindingUnreadable: fakevcfa.Scenario,
		fakevcfa.BehaviourDSMNotServed: fakevcfa.Scenario, fakevcfa.BehaviourDSMPostgresServiceType: fakevcfa.Proposed,
	} {
		if b, ok := fakevcfa.Lookup(id); !ok || b.Evidence != evidence {
			t.Errorf("PR 2 behaviour %s: registered %t with evidence %q, want %q", id, ok, b.Evidence, evidence)
		}
	}
}

func TestSeededPolicyBinding(t *testing.T) {
	s := fakevcfa.New(t)
	other := "second-ns"
	s.SeedSupervisorNamespace(fakevcfa.DefaultProject, other)
	for _, ns := range []string{fakevcfa.DefaultSupervisorNamespace, other} {
		obj := s.Get(fakevcfa.DataServicePolicyBindingsGVR, ns, fakevcfa.PolicyBindingName)
		if obj == nil {
			t.Fatalf("no policy binding in %s", ns)
		}
		entries, _, _ := unstructured.NestedSlice(obj.Object, "status", "dataServiceVersions")
		if len(entries) == 0 {
			t.Errorf("binding in %s lists no versions", ns)
		}
	}
	s.SetPolicyBindingStatus(other, fakevcfa.PolicyStatusEmptyLists())
	got, _, _ := unstructured.NestedSlice(s.Get(fakevcfa.DataServicePolicyBindingsGVR, other, fakevcfa.PolicyBindingName).Object, "status", "aggregatePostgresPolicy", "allowedReplicas")
	if got == nil || len(got) != 0 {
		t.Errorf("fixture not applied: allowedReplicas = %#v", got)
	}
}
