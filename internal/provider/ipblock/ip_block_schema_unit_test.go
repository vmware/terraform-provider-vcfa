//go:build unit || ALL

// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package ipblock

import (
	"context"
	"reflect"
	"sort"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// tfsdkNames gives the names of the tfsdk tags of the fields of a model.
func tfsdkNames(model any) []string {
	var names []string
	t := reflect.TypeOf(model)
	for i := 0; i < t.NumField(); i++ {
		names = append(names, t.Field(i).Tag.Get("tfsdk"))
	}
	sort.Strings(names)
	return names
}

// TestSchemasMatchModels checks that every attribute of the schemas is in the model, and the other way around,
// as Terraform cannot read the state or the plan into a model that differs from the schema.
func TestSchemasMatchModels(t *testing.T) {
	ctx := context.Background()

	var rs resource.SchemaResponse
	(&vcfaIpBlockResource{}).Schema(ctx, resource.SchemaRequest{}, &rs)
	var ds datasource.SchemaResponse
	(&vcfaIpBlockDataSource{}).Schema(ctx, datasource.SchemaRequest{}, &ds)

	var resourceAttributes, dataSourceAttributes []string
	for name := range rs.Schema.Attributes {
		resourceAttributes = append(resourceAttributes, name)
	}
	for name := range ds.Schema.Attributes {
		dataSourceAttributes = append(dataSourceAttributes, name)
	}
	sort.Strings(resourceAttributes)
	sort.Strings(dataSourceAttributes)

	if want := tfsdkNames(vcfaIpBlockResourceModel{}); !reflect.DeepEqual(resourceAttributes, want) {
		t.Errorf("resource schema attributes %v differ from its model's %v", resourceAttributes, want)
	}
	if want := tfsdkNames(vcfaIpBlockDataSourceModel{}); !reflect.DeepEqual(dataSourceAttributes, want) {
		t.Errorf("data source schema attributes %v differ from its model's %v", dataSourceAttributes, want)
	}
}
