// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package validators

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"k8s.io/apimachinery/pkg/util/validation"
)

type kubernetesNameValidator struct{}

// IsKubernetesName returns a validator.String that accepts a Kubernetes object name: a DNS-1123
// subdomain of at most 253 lower-case alphanumeric characters, '-' or '.', starting and ending
// with an alphanumeric character.
func IsKubernetesName() validator.String {
	return kubernetesNameValidator{}
}

func (v kubernetesNameValidator) Description(_ context.Context) string {
	return "must be a Kubernetes object name (a DNS-1123 subdomain, such as \"web-cloud-init\")"
}

func (v kubernetesNameValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v kubernetesNameValidator) ValidateString(_ context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	val := req.ConfigValue.ValueString()
	if problems := validation.IsDNS1123Subdomain(val); len(problems) > 0 {
		resp.Diagnostics.AddAttributeError(
			req.Path,
			"Invalid Kubernetes name",
			fmt.Sprintf("%q is not a valid Kubernetes object name: %s", val, strings.Join(problems, "; ")),
		)
	}
}
