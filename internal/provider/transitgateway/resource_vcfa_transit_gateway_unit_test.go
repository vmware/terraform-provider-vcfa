//go:build unit || ALL

// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package transitgateway

import (
	"context"
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/vmware/terraform-provider-vcfa/internal/vcfatypes"
)

func TestTransitGatewayRoundTrip(t *testing.T) {
	ctx := context.Background()
	in := vcfatypes.TransitGateway{
		Spec: vcfatypes.TransitGatewaySpec{
			RegionName:     "region1",
			Description:    "desc",
			TransitSubnets: []string{"100.64.0.0/21", "100.65.0.0/21"},
		},
		Status: vcfatypes.TransitGatewayStatus{Conditions: []metav1.Condition{{Type: "Realized", Status: "True"}}},
	}
	in.Name = "my-tgw"

	var diags diag.Diagnostics
	var model vcfaTransitGatewayResourceModel
	mapTransitGatewayToResourceModel(ctx, &in, &model, &diags)
	if !model.Realized.ValueBool() || model.IsDefault.ValueBool() {
		t.Errorf("unexpected realized/default: %v %v", model.Realized, model.IsDefault)
	}
	got := buildTransitGateway(ctx, &model, &diags)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	if !reflect.DeepEqual(got.Spec, in.Spec) {
		t.Errorf("spec = %+v, want %+v", got.Spec, in.Spec)
	}
	if got.Name != "my-tgw" || got.Kind != "TransitGateway" || got.APIVersion != "vpc.nsx.vmware.com/v1alpha1" {
		t.Errorf("unexpected metadata %s %s %s", got.APIVersion, got.Kind, got.Name)
	}
}

func TestMapTransitGatewayEmptyOptionals(t *testing.T) {
	var diags diag.Diagnostics
	var model vcfaTransitGatewayResourceModel
	mapTransitGatewayToResourceModel(context.Background(), &vcfatypes.TransitGateway{Spec: vcfatypes.TransitGatewaySpec{RegionName: "r"}}, &model, &diags)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	if !model.TransitSubnets.IsNull() || model.Realized.ValueBool() {
		t.Errorf("absent list must be null and realized false")
	}
}

func TestTransitGatewayAttachmentsRoundTrip(t *testing.T) {
	ctx := context.Background()
	vlan, vxlan := "vlan-conn", "vxlan-conn"
	attachments := []vcfatypes.TgwAttachment{
		{
			Spec: vcfatypes.TgwAttachmentSpec{
				RegionName: "region1", TransitGatewayName: "my-tgw", DistributedVLANConnectionName: &vlan,
				RouteAdvertisementRules: []vcfatypes.TgwRouteAdvertisementRule{{RouteAdvertisementType: "Public"}, {RouteAdvertisementType: "TGWPrivate"}},
			},
		},
		{
			Spec: vcfatypes.TgwAttachmentSpec{
				RegionName: "region1", TransitGatewayName: "my-tgw", DistributedVXLANConnectionName: &vxlan,
				RouteAdvertisementRules: []vcfatypes.TgwRouteAdvertisementRule{{RouteAdvertisementType: "Public"}},
			},
		},
		// An attachment of another Transit Gateway is ignored.
		{Spec: vcfatypes.TgwAttachmentSpec{TransitGatewayName: "other", DistributedVLANConnectionName: &vlan}},
	}
	attachments[0].Name, attachments[1].Name, attachments[2].Name = "my-tgw:a", "my-tgw:b", "other:c"

	var diags diag.Diagnostics
	model := vcfaTransitGatewayResourceModel{Name: types.StringValue("my-tgw"), RegionName: types.StringValue("region1")}
	mapTransitGatewayAttachmentsToResourceModel(ctx, "my-tgw", attachments, &model, &diags)
	if diags.HasError() || len(model.ExternalConnections.Elements()) != 2 {
		t.Fatalf("unexpected external connections %v (%v)", model.ExternalConnections, diags)
	}

	built := buildTransitGatewayAttachments(ctx, &model, &diags)
	if diags.HasError() || len(built) != 2 {
		t.Fatalf("unexpected built attachments %v (%v)", built, diags)
	}
	a := built["a"]
	if a.Name != "my-tgw:a" || a.Kind != "TGWAttachment" || a.Spec.RegionName != "region1" || a.Spec.TransitGatewayName != "my-tgw" ||
		a.Spec.GatewayConnectionName != nil || *a.Spec.DistributedVLANConnectionName != "vlan-conn" || len(a.Spec.RouteAdvertisementRules) != 2 {
		t.Errorf("unexpected attachment %+v", a)
	}
	if got := built["b"].Spec.Connection(); got != [2]string{"DistributedVXLANConnection", "vxlan-conn"} {
		t.Errorf("unexpected connection %v", got)
	}

	// No attachments give a null set.
	mapTransitGatewayAttachmentsToResourceModel(ctx, "my-tgw", nil, &model, &diags)
	if !model.ExternalConnections.IsNull() {
		t.Errorf("expected a null set, got %v", model.ExternalConnections)
	}
}

// TestExternalConnectionExactlyOneConnection checks that an external connection needs exactly one connection name.
func TestExternalConnectionExactlyOneConnection(t *testing.T) {
	ctx := context.Background()
	var resp resource.SchemaResponse
	(&vcfaTransitGatewayResource{}).Schema(ctx, resource.SchemaRequest{}, &resp)

	nested := resp.Schema.Attributes["external_connections"].(schema.SetNestedAttribute)
	objType := nested.NestedObject.Type().TerraformType(ctx).(tftypes.Object)
	schemaType := resp.Schema.Type().TerraformType(ctx).(tftypes.Object)

	connection := func(names ...string) tftypes.Value {
		values := map[string]tftypes.Value{}
		for name, typ := range objType.AttributeTypes {
			values[name] = tftypes.NewValue(typ, nil)
		}
		values["name"] = tftypes.NewValue(tftypes.String, "first")
		for _, n := range names {
			values[n] = tftypes.NewValue(tftypes.String, "x")
		}
		return tftypes.NewValue(objType, values)
	}

	tests := []struct {
		name    string
		names   []string
		wantErr bool
	}{
		{"centralized", []string{"centralized_connection_name"}, false},
		{"distributed vlan", []string{"distributed_vlan_connection_name"}, false},
		{"distributed vxlan", []string{"distributed_vxlan_connection_name"}, false},
		{"none", nil, true},
		{"two", []string{"centralized_connection_name", "distributed_vlan_connection_name"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			conn := connection(tt.names...)
			values := map[string]tftypes.Value{}
			for name, typ := range schemaType.AttributeTypes {
				values[name] = tftypes.NewValue(typ, nil)
			}
			values["external_connections"] = tftypes.NewValue(schemaType.AttributeTypes["external_connections"], []tftypes.Value{conn})
			config := tfsdk.Config{Schema: resp.Schema, Raw: tftypes.NewValue(schemaType, values)}

			objValue, err := nested.NestedObject.Type().ValueFromTerraform(ctx, conn)
			if err != nil {
				t.Fatal(err)
			}
			obj := objValue.(types.Object)
			req := validator.ObjectRequest{
				Path:           path.Root("external_connections").AtSetValue(obj),
				PathExpression: path.MatchRoot("external_connections").AtSetValue(obj),
				Config:         config,
				ConfigValue:    obj,
			}
			var out validator.ObjectResponse
			for _, v := range nested.NestedObject.Validators {
				v.ValidateObject(ctx, req, &out)
			}
			if got := out.Diagnostics.HasError(); got != tt.wantErr {
				t.Errorf("error = %v, want %v: %v", got, tt.wantErr, out.Diagnostics)
			}
		})
	}
}

// TestTransitSubnetsAreComputed checks that the system-assigned transit subnets, which the API returns when
// they are not configured, do not make the result of the apply inconsistent with the plan.
func TestTransitSubnetsAreComputed(t *testing.T) {
	var resp resource.SchemaResponse
	(&vcfaTransitGatewayResource{}).Schema(context.Background(), resource.SchemaRequest{}, &resp)
	subnets := resp.Schema.Attributes["transit_subnets"]
	if !subnets.IsOptional() || !subnets.IsComputed() {
		t.Errorf("transit_subnets must be optional and computed, got optional=%v computed=%v", subnets.IsOptional(), subnets.IsComputed())
	}
}
