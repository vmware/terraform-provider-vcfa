//go:build unit || ALL

// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package validators

import (
	"context"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestIsKubernetesName(t *testing.T) {
	for _, tc := range []struct {
		value   types.String
		wantErr bool
	}{
		{types.StringValue("web-cloud-init"), false},
		{types.StringValue("a.b-c"), false},
		{types.StringValue("Upper"), true},
		{types.StringValue("-leading"), true},
		{types.StringValue("under_score"), true},
		{types.StringValue(strings.Repeat("a", 254)), true},
		{types.StringNull(), false},
		{types.StringUnknown(), false},
	} {
		resp := &validator.StringResponse{}
		IsKubernetesName().ValidateString(context.Background(), validator.StringRequest{Path: path.Root("name"), ConfigValue: tc.value}, resp)
		if resp.Diagnostics.HasError() != tc.wantErr {
			t.Errorf("%s: got errors %v, want error %t", tc.value, resp.Diagnostics, tc.wantErr)
		}
	}
}
