//go:build unit || ALL

// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package secret

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func TestParseSecretID(t *testing.T) {
	for _, tc := range []struct {
		id, separator            string
		project, namespace, name string
		wantErr                  bool
	}{
		{id: "team-a.team-a-x7k2p.web", separator: ".", project: "team-a", namespace: "team-a-x7k2p", name: "web"},
		// Secret names may contain dots: the split stops after the namespace.
		{id: "team-a.team-a-x7k2p.web.init", separator: ".", project: "team-a", namespace: "team-a-x7k2p", name: "web.init"},
		{id: "team-a/team-a-x7k2p/web", separator: "/", project: "team-a", namespace: "team-a-x7k2p", name: "web"},
		{id: "team-a::team-a-x7k2p::web", separator: "::", project: "team-a", namespace: "team-a-x7k2p", name: "web"},
		{id: "team-a.web", separator: ".", wantErr: true},
		{id: "team-a..web", separator: ".", wantErr: true},
		{id: "", separator: ".", wantErr: true},
	} {
		project, namespace, name, err := parseSecretID(tc.id, tc.separator)
		if (err != nil) != tc.wantErr {
			t.Errorf("%q: got error %v, want error %t", tc.id, err, tc.wantErr)
			continue
		}
		if !tc.wantErr && (project != tc.project || namespace != tc.namespace || name != tc.name) {
			t.Errorf("%q: got %q %q %q", tc.id, project, namespace, name)
		}
		if !tc.wantErr && secretID(project, namespace, name, tc.separator) != tc.id {
			t.Errorf("%q: secretID does not round-trip", tc.id)
		}
	}
}

func TestBuildDataPatch(t *testing.T) {
	patch, err := buildDataPatch(map[string]string{"user-data": "two", "new": "n"}, []string{"user-data", "stale", "other"})
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]map[string]any
	if err := json.Unmarshal(patch, &got); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"user-data": "dHdv", "new": "bg==", "stale": nil, "other": nil}
	if !reflect.DeepEqual(got["data"], want) {
		t.Fatalf("patch data: got %v, want %v", got["data"], want)
	}
	if strings.Contains(string(patch), "stringData") {
		t.Fatal("data must be sent base64-encoded in data, not through stringData")
	}
}

func TestDecodeSecretData(t *testing.T) {
	got, err := decodeSecretData(map[string][]byte{"password": []byte("s3cr3t"), "ca.crt": []byte("-----BEGIN-----")})
	if err != nil {
		t.Fatal(err)
	}
	if got["password"] != "s3cr3t" || got["ca.crt"] != "-----BEGIN-----" {
		t.Fatalf("decoded: %v", got)
	}
	if _, err := decodeSecretData(map[string][]byte{"ok": []byte("a"), "blob": {0xff, 0xfe}}); err == nil || !strings.Contains(err.Error(), `"blob"`) {
		t.Fatalf("invalid UTF-8 must fail naming the key, got %v", err)
	}
}

func TestSecretSchema(t *testing.T) {
	resp := &resource.SchemaResponse{}
	NewVcfaSecretResource().(*vcfaSecretResource).Schema(context.Background(), resource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	if diags := resp.Schema.ValidateImplementation(context.Background()); diags.HasError() {
		t.Fatal(diags)
	}
	dataWO := resp.Schema.Attributes["data_wo"]
	if !dataWO.IsWriteOnly() || !dataWO.IsSensitive() {
		t.Fatal("data_wo must be write-only and sensitive")
	}
}
