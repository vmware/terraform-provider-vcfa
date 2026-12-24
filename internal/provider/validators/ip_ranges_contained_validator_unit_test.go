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
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestIPAddressRanges(t *testing.T) {
	cidr, _ := cidrRange("10.0.0.0/24")
	if cidr.start.String() != "10.0.0.0" || cidr.end.String() != "10.0.0.255" {
		t.Errorf("unexpected CIDR range %s - %s", cidr.start, cidr.end)
	}
	v6, _ := cidrRange("fd00::/64")
	if v6.end.String() != "fd00::ffff:ffff:ffff:ffff" {
		t.Errorf("unexpected IPv6 CIDR range end %s", v6.end)
	}

	inside, _ := parseIPRange("10.0.0.1", "10.0.0.9")
	edge, _ := parseIPRange("10.0.0.250", "10.0.1.1")
	if !cidr.contains(inside) || cidr.contains(edge) {
		t.Errorf("unexpected containment")
	}

	for _, bad := range [][2]string{{"10.0.0.9", "10.0.0.1"}, {"10.0.0.1", "fd00::1"}, {"foo", "10.0.0.1"}} {
		if _, err := parseIPRange(bad[0], bad[1]); err == nil {
			t.Errorf("expected an error for %v", bad)
		}
	}
}

func TestIPRangesContainedInValidator(t *testing.T) {
	ctx := context.Background()
	rangeType := types.ObjectType{AttrTypes: map[string]attr.Type{"start": types.StringType, "end": types.StringType}}
	rangeValue := func(start, end string) attr.Value {
		return types.ObjectValueMust(rangeType.AttrTypes, map[string]attr.Value{"start": types.StringValue(start), "end": types.StringValue(end)})
	}
	sch := schema.Schema{Attributes: map[string]schema.Attribute{
		"cidrs":    schema.ListAttribute{Optional: true, ElementType: types.StringType},
		"ranges":   schema.ListAttribute{Optional: true, ElementType: rangeType},
		"excluded": schema.ListAttribute{Optional: true, ElementType: rangeType},
	}}
	tfType := sch.Type().TerraformType(ctx)

	validate := func(cidrs, ranges, excluded types.List) bool {
		raw := tftypes.NewValue(tfType, map[string]tftypes.Value{
			"cidrs":    mustToTerraform(ctx, t, cidrs),
			"ranges":   mustToTerraform(ctx, t, ranges),
			"excluded": mustToTerraform(ctx, t, excluded),
		})
		req := validator.ListRequest{
			Path:        path.Root("excluded"),
			ConfigValue: excluded,
			Config:      tfsdk.Config{Schema: sch, Raw: raw},
		}
		var resp validator.ListResponse
		IPRangesContainedIn(path.Root("cidrs"), path.Root("ranges")).ValidateList(ctx, req, &resp)
		return !resp.Diagnostics.HasError()
	}

	cidrs := types.ListValueMust(types.StringType, []attr.Value{types.StringValue("10.0.0.0/24")})
	ranges := types.ListValueMust(rangeType, []attr.Value{rangeValue("10.1.0.1", "10.1.0.100")})
	list := func(v ...attr.Value) types.List { return types.ListValueMust(rangeType, v) }
	noCidrs, noRanges := types.ListNull(types.StringType), types.ListNull(rangeType)

	tests := []struct {
		name     string
		cidrs    types.List
		ranges   types.List
		excluded types.List
		want     bool
	}{
		{"in a CIDR", cidrs, noRanges, list(rangeValue("10.0.0.1", "10.0.0.9")), true},
		{"in a range", noCidrs, ranges, list(rangeValue("10.1.0.5", "10.1.0.6")), true},
		{"in the CIDR or the range", cidrs, ranges, list(rangeValue("10.0.0.1", "10.0.0.2"), rangeValue("10.1.0.5", "10.1.0.6")), true},
		{"outside", cidrs, ranges, list(rangeValue("10.2.0.1", "10.2.0.2")), false},
		{"partly in a CIDR", cidrs, noRanges, list(rangeValue("10.0.0.250", "10.0.1.1")), false},
		{"reversed", cidrs, noRanges, list(rangeValue("10.0.0.9", "10.0.0.1")), false},
		{"without CIDRs and ranges", noCidrs, noRanges, list(rangeValue("10.0.0.1", "10.0.0.2")), false},
		{"unknown CIDRs", types.ListUnknown(types.StringType), noRanges, list(rangeValue("10.9.0.1", "10.9.0.2")), true},
		{"null excluded", cidrs, ranges, types.ListNull(rangeType), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := validate(tt.cidrs, tt.ranges, tt.excluded); got != tt.want {
				t.Errorf("valid = %v, want %v", got, tt.want)
			}
		})
	}
}

func mustToTerraform(ctx context.Context, t *testing.T, v attr.Value) tftypes.Value {
	t.Helper()
	tv, err := v.ToTerraformValue(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return tv
}
