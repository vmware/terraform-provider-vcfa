//go:build unit || ALL

// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package validators

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestObjectExactlyOneAttribute(t *testing.T) {
	attrTypes := map[string]attr.Type{"name": types.StringType, "a": types.StringType, "b": types.StringType, "c": types.Int64Type}
	object := func(a, b types.String, c types.Int64) types.Object {
		return types.ObjectValueMust(attrTypes, map[string]attr.Value{"name": types.StringValue("n"), "a": a, "b": b, "c": c})
	}
	null, unknown := types.StringNull(), types.StringUnknown()

	tests := []struct {
		name    string
		value   types.Object
		wantErr bool
	}{
		{"one string", object(types.StringValue("x"), null, types.Int64Null()), false},
		{"one number", object(null, null, types.Int64Value(1)), false},
		{"none", object(null, null, types.Int64Null()), true},
		{"two", object(types.StringValue("x"), types.StringValue("y"), types.Int64Null()), true},
		{"unknown only", object(unknown, null, types.Int64Null()), false},
		{"unknown and one set", object(unknown, types.StringValue("y"), types.Int64Null()), false},
		{"unknown and two set", object(unknown, types.StringValue("y"), types.Int64Value(1)), true},
		{"null object", types.ObjectNull(attrTypes), false},
		{"unknown object", types.ObjectUnknown(attrTypes), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var resp validator.ObjectResponse
			ObjectExactlyOneAttribute("a", "b", "c").ValidateObject(context.Background(),
				validator.ObjectRequest{Path: path.Root("obj"), ConfigValue: tt.value}, &resp)
			if got := resp.Diagnostics.HasError(); got != tt.wantErr {
				t.Errorf("error = %v, want %v: %v", got, tt.wantErr, resp.Diagnostics)
			}
		})
	}

	t.Run("unknown attribute name", func(t *testing.T) {
		var resp validator.ObjectResponse
		ObjectExactlyOneAttribute("missing").ValidateObject(context.Background(),
			validator.ObjectRequest{Path: path.Root("obj"), ConfigValue: object(null, null, types.Int64Null())}, &resp)
		if !resp.Diagnostics.HasError() {
			t.Error("expected an error for an attribute that the object does not have")
		}
	})
}
