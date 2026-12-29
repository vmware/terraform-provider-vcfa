// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package fakevcfa

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// API version the Fake VCFA advertises. It is the minimum the Terraform provider requests
// (minVcfaApiVersion in vcfa/config.go), which go-vcloud-director maps to VCF Automation 9.0.
const apiVersion = "40.0"

// authState holds the session tokens the Server has issued, and the token-expiry hook.
type authState struct {
	s          *Server
	signingKey []byte
	valid      map[string]bool
	// expireAfter, when positive, is the number of Kubernetes requests left before every token
	// issued so far stops being accepted.
	expireAfter int
	// rejectAll makes the Kubernetes endpoints reject every token, including later ones.
	rejectAll bool
	// fromAPIToken holds the access tokens issued by the API-token exchange.
	fromAPIToken map[string]bool
}

func newAuthState(s *Server) *authState {
	return &authState{s: s, signingKey: []byte(randomHex(32)), valid: map[string]bool{}, fromAPIToken: map[string]bool{}}
}

// issueToken returns a new session JWT. Upstream's Kubernetes client reads only the
// preferred_username claim from it (internal/provider/kubernetes/kubeconfig.go).
func (a *authState) issueToken(username string) string {
	now := time.Now()
	claims := jwt.MapClaims{
		"preferred_username": username,
		"iss":                "fakevcfa",
		"iat":                now.Unix(),
		"exp":                now.Add(time.Hour).Unix(),
		"jti":                randomHex(8),
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(a.signingKey)
	if err != nil {
		panic(err)
	}
	a.s.mu.Lock()
	a.valid[token] = true
	a.s.mu.Unlock()
	return token
}

// bearerToken extracts the token from a request, from either the Authorization header or
// go-vcloud-director's X-Vmware-Vcloud-Access-Token header.
func bearerToken(r *http.Request) string {
	if h := r.Header.Get("Authorization"); h != "" {
		if scheme, token, ok := strings.Cut(h, " "); ok && strings.EqualFold(scheme, "bearer") {
			return strings.TrimSpace(token)
		}
	}
	return r.Header.Get("X-Vmware-Vcloud-Access-Token")
}

// authorized reports whether the request carries a token the Server accepts. For Kubernetes
// requests (countsTowardExpiry), it also advances the token-expiry hook.
func (a *authState) authorized(r *http.Request, countsTowardExpiry bool) bool {
	token := bearerToken(r)
	a.s.mu.Lock()
	defer a.s.mu.Unlock()
	if countsTowardExpiry && a.expireAfter > 0 {
		a.expireAfter--
		if a.expireAfter == 0 {
			a.valid = map[string]bool{}
		}
	}
	if countsTowardExpiry && a.rejectAll {
		return false
	}
	return token != "" && a.valid[token]
}

// RejectEveryToken makes the Kubernetes endpoints answer 401 to every token, including tokens
// issued by later logins. Logins themselves still succeed.
func (s *Server) RejectEveryToken() {
	s.use(HookSessionExpiry)
	s.mu.Lock()
	s.auth.rejectAll = true
	s.mu.Unlock()
}

// ExpireTokensAfter makes every token issued so far stop working after the given number of
// further Kubernetes requests. Tokens issued by a later login work again.
func (s *Server) ExpireTokensAfter(requests int) {
	s.use(HookSessionExpiry)
	s.mu.Lock()
	defer s.mu.Unlock()
	if requests <= 0 {
		s.auth.valid = map[string]bool{}
		return
	}
	s.auth.expireAfter = requests
}

// Logins returns how many session logins and API-token exchanges the Server has answered.
func (s *Server) Logins() int {
	n := 0
	for _, req := range s.Requests() {
		if req == "POST /cloudapi/1.0.0/sessions" || (strings.HasPrefix(req, "POST /oauth/tenant/") && strings.HasSuffix(req, "/token")) {
			n++
		}
	}
	return n
}

type versionInfo struct {
	Version  string `xml:"Version"`
	LoginURL string `xml:"LoginUrl"`
}

type supportedVersions struct {
	XMLName     xml.Name      `xml:"SupportedVersions"`
	Xmlns       string        `xml:"xmlns,attr"`
	VersionInfo []versionInfo `xml:"VersionInfo"`
}

// serveVersions answers go-vcloud-director's API version negotiation.
func (s *Server) serveVersions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeXML(w, http.StatusOK, supportedVersions{
		Xmlns:       "http://www.vmware.com/vcloud/versions",
		VersionInfo: []versionInfo{{Version: apiVersion, LoginURL: s.URL() + "/cloudapi/1.0.0/sessions"}},
	})
}

// serveSessionLogin answers POST /cloudapi/1.0.0/sessions with basic authentication
// "<user>@<org>:<password>", returning the session JWT in X-VMWARE-VCLOUD-ACCESS-TOKEN.
func (s *Server) serveSessionLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	user, password, ok := r.BasicAuth()
	if !ok || user != s.User+"@"+s.Org || password != s.Password {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"minorErrorCode": "UNAUTHORIZED", "message": "invalid credentials"})
		return
	}
	token := s.auth.issueToken(s.User)
	w.Header().Set("X-VMWARE-VCLOUD-ACCESS-TOKEN", token)
	w.Header().Set("X-VMWARE-VCLOUD-TOKEN-TYPE", "Bearer")
	writeJSON(w, http.StatusOK, map[string]any{
		"id":   "urn:vcloud:session:" + randomHex(8),
		"user": map[string]any{"name": s.User},
		"org":  map[string]any{"name": s.Org},
	})
}

// serveTokenExchange answers POST /oauth/tenant/{org}/token with grant_type=refresh_token,
// exchanging the Server's API token for an access token.
func (s *Server) serveTokenExchange(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	org := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/oauth/tenant/"), "/token")
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if org != s.Org || r.PostForm.Get("grant_type") != "refresh_token" || r.PostForm.Get("refresh_token") != s.APIToken {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid_grant"})
		return
	}
	accessToken := s.auth.issueToken(s.User)
	s.mu.Lock()
	s.auth.fromAPIToken[accessToken] = true
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{
		"access_token":  accessToken,
		"token_type":    "Bearer",
		"expires_in":    3600,
		"refresh_token": s.APIToken,
	})
}

type orgRef struct {
	Name string `xml:"name,attr"`
	HREF string `xml:"href,attr"`
	Type string `xml:"type,attr"`
}

type orgList struct {
	XMLName xml.Name `xml:"OrgList"`
	Xmlns   string   `xml:"xmlns,attr"`
	Org     []orgRef `xml:"Org"`
}

// serveOrgList answers GET /api/org, which go-vcloud-director calls to check a token.
func (s *Server) serveOrgList(w http.ResponseWriter, r *http.Request) {
	if !s.auth.authorized(r, false) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	writeXML(w, http.StatusOK, orgList{
		Xmlns: "http://www.vmware.com/vcloud/v1.5",
		Org:   []orgRef{{Name: s.Org, HREF: s.URL() + "/api/org/" + s.Org, Type: "application/vnd.vmware.vcloud.org+xml"}},
	})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		panic(fmt.Sprintf("fakevcfa: encoding JSON response: %s", err))
	}
}

func writeXML(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/*+xml;version="+apiVersion)
	w.WriteHeader(code)
	_, _ = w.Write([]byte(xml.Header))
	if err := xml.NewEncoder(w).Encode(v); err != nil {
		panic(fmt.Sprintf("fakevcfa: encoding XML response: %s", err))
	}
}

// AcceptTokensAgain undoes RejectEveryToken and ExpireTokensAfter, so that tokens issued by later
// logins work again, for example for the destroy at the end of a test.
func (s *Server) AcceptTokensAgain() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.auth.rejectAll = false
	s.auth.expireAfter = 0
}

// issuedForAPIToken reports whether the request's token was issued by the API-token exchange.
func (a *authState) issuedForAPIToken(r *http.Request) bool {
	token := bearerToken(r)
	a.s.mu.Lock()
	defer a.s.mu.Unlock()
	return a.fromAPIToken[token]
}
