// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

// Package fakevcfa is an in-process stand-in for VCF Automation, used by the fake-backed tests
// (build tag "mock", make testmock) in place of a lab.
//
// A Server serves the VCF Automation login, the API-token exchange, the CCI Kubernetes endpoint
// under /cci/kubernetes, and one Kubernetes endpoint per seeded Supervisor namespace under a path
// prefix chosen at random per Server. Every endpoint is backed by the same in-memory object store.
//
// A test passing against the Fake VCFA is evidence about the Terraform provider, never about VCF
// Automation. Every behaviour beyond plain CRUD is declared in the behaviour registry (registry.go)
// with its evidence level, and fake-backed test binaries end by printing the proposed behaviours
// they relied on (ReportProposed).
//
// Known limits, which tests must not paper over: no schema validation; simplified patch semantics
// (JSON merge patch and JSON patch only); no server-side validation of immutability, sizing or
// policy; no admission webhooks except the rejections registered in the behaviour registry.
package fakevcfa

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// Default identity of a Server. They match the examples in the Planning repo's spec.
const (
	DefaultOrg                 = "tenant-org"
	DefaultUser                = "org-admin"
	DefaultProject             = "team-a"
	DefaultSupervisorNamespace = "team-a-x7k2p"
)

// Server is one Fake VCFA, started per test.
type Server struct {
	t  testing.TB
	ts *httptest.Server

	// Org is the Tenant organization users log in to.
	Org string
	// User and Password are the credentials for the session login.
	User     string
	Password string
	// APIToken is the refresh token accepted by the API-token exchange.
	APIToken string

	// namespacePrefix is the random path prefix of every Supervisor namespace endpoint.
	namespacePrefix string

	mu      sync.Mutex
	store   *objectStore
	auth    *authState
	hooks   *hookSet
	enabled map[string]bool
	log     []string
	// forbiddenBindings holds the Supervisor namespaces whose policy binding answers 403.
	forbiddenBindings map[string]bool
	// dsmAPITokenRequests counts DSM requests whose token came from the API-token exchange.
	dsmAPITokenRequests int
}

// Option configures a Server before it starts.
type Option func(*Server)

// WithoutDefaultSeed starts a Server with no Project and no Supervisor namespace.
func WithoutDefaultSeed() Option {
	return func(s *Server) { s.enabled["seed.none"] = true }
}

// New starts a Fake VCFA for the test and stops it when the test ends. Unless WithoutDefaultSeed
// is given, it seeds DefaultProject and DefaultSupervisorNamespace in it.
func New(t testing.TB, opts ...Option) *Server {
	t.Helper()
	s := &Server{
		t:               t,
		Org:             DefaultOrg,
		User:            DefaultUser,
		Password:        "pw-" + randomHex(8),
		APIToken:        "api-" + randomHex(16),
		namespacePrefix: "sv-" + randomHex(6),
		store:           newObjectStore(),
		hooks:           newHookSet(),
		enabled:         map[string]bool{},
	}
	s.auth = newAuthState(s)
	for _, opt := range opts {
		opt(s)
	}

	for _, install := range controllerFactories {
		install(s)
	}

	s.ts = httptest.NewTLSServer(http.HandlerFunc(s.serveHTTP))
	t.Cleanup(s.ts.Close)

	if !s.enabled["seed.none"] {
		s.SeedProject(DefaultProject)
		s.SeedSupervisorNamespace(DefaultProject, DefaultSupervisorNamespace)
	}
	return s
}

// URL is the VCF Automation URL to put in the Terraform provider's "url" argument.
func (s *Server) URL() string { return s.ts.URL }

// SupervisorNamespaceEndpoint returns the Kubernetes endpoint URL the Server reports in
// status.namespaceEndpointURL for the named Supervisor namespace.
func (s *Server) SupervisorNamespaceEndpoint(supervisorNamespace string) string {
	return fmt.Sprintf("%s/%s/%s", s.ts.URL, s.namespacePrefix, supervisorNamespace)
}

// requiredProviders names the Terraform provider by its full source address, so that Terraform
// and OpenTofu both resolve it to the in-process provider of the fake-backed tests.
const requiredProviders = `
terraform {
  required_providers {
    vcfa = {
      source = "registry.terraform.io/vmware/vcfa"
    }
  }
}
`

// ProviderConfig returns a terraform block and a Terraform provider block that log in to the
// Server with the session login (user and password).
func (s *Server) ProviderConfig() string {
	return requiredProviders + fmt.Sprintf(`
provider "vcfa" {
  url                  = %q
  org                  = %q
  sysorg               = %q
  user                 = %q
  password             = %q
  allow_unverified_ssl = true
}
`, s.URL(), s.Org, s.Org, s.User, s.Password)
}

// ProviderConfigAPIToken returns a terraform block and a Terraform provider block that log in to
// the Server with its API token.
func (s *Server) ProviderConfigAPIToken() string {
	return requiredProviders + fmt.Sprintf(`
provider "vcfa" {
  url                  = %q
  org                  = %q
  sysorg               = %q
  auth_type            = "api_token"
  api_token            = %q
  allow_unverified_ssl = true
}
`, s.URL(), s.Org, s.Org, s.APIToken)
}

// Requests returns the method and path of every request the Server has received, in order.
func (s *Server) Requests() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.log...)
}

// use marks a registered behaviour as relied on. It panics on an unregistered ID, so no
// behaviour can be implemented without a registry entry.
func (s *Server) use(id string) {
	if _, ok := registry[id]; !ok {
		panic(fmt.Sprintf("fakevcfa: behaviour %q is not in the registry", id))
	}
	markRelied(id)
}

// isEnabled reports whether an opt-in behaviour was switched on with Enable.
func (s *Server) isEnabled(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.enabled[id]
}

// Enable switches on an opt-in behaviour from the registry, such as BehaviourVMClassImmutable.
func (s *Server) Enable(id string) {
	b, ok := registry[id]
	if !ok {
		s.t.Fatalf("fakevcfa: behaviour %q is not in the registry", id)
	}
	if !b.OptIn {
		s.t.Fatalf("fakevcfa: behaviour %q is always on and cannot be enabled", id)
	}
	s.mu.Lock()
	s.enabled[id] = true
	s.mu.Unlock()
}

func (s *Server) serveHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	s.log = append(s.log, r.Method+" "+r.URL.Path)
	s.mu.Unlock()

	path := r.URL.Path
	switch {
	case path == "/api/versions":
		s.serveVersions(w, r)
	case path == "/cloudapi/1.0.0/sessions":
		s.serveSessionLogin(w, r)
	case strings.HasPrefix(path, "/oauth/tenant/") && strings.HasSuffix(path, "/token"):
		s.serveTokenExchange(w, r)
	case path == "/api/org" || path == "/api/org/":
		s.serveOrgList(w, r)
	case strings.HasPrefix(path, cciPrefix+"/"):
		s.serveKubernetes(w, r, endpoint{base: cciPrefix})
	case strings.HasPrefix(path, "/"+s.namespacePrefix+"/"):
		rest := strings.TrimPrefix(path, "/"+s.namespacePrefix+"/")
		name, _, _ := strings.Cut(rest, "/")
		s.serveKubernetes(w, r, endpoint{base: "/" + s.namespacePrefix + "/" + name, supervisorNamespace: name})
	default:
		http.Error(w, fmt.Sprintf("fakevcfa: no handler for %s %s", r.Method, path), http.StatusNotFound)
	}
}

func randomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}
