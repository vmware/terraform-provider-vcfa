// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package validators

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

type objectExactlyOneAttributeValidator struct {
	attributes []string
}

// ObjectExactlyOneAttribute returns a validator.Object that requires exactly one of the given attributes of
// the object to be set. It is meant for nested attribute objects: unlike objectvalidator.ExactlyOneOf, which
// counts the object itself as one of the paths, it only counts the given attributes of the object.
// Attributes that are unknown are not validated, as they are only known at apply time.
func ObjectExactlyOneAttribute(attributes ...string) validator.Object {
	return objectExactlyOneAttributeValidator{attributes: attributes}
}

func (v objectExactlyOneAttributeValidator) Description(_ context.Context) string {
	return fmt.Sprintf("exactly one of %s must be set", v.quotedAttributes())
}

func (v objectExactlyOneAttributeValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v objectExactlyOneAttributeValidator) ValidateObject(_ context.Context, req validator.ObjectRequest, resp *validator.ObjectResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}

	set, unknown := 0, false
	for _, name := range v.attributes {
		value, ok := req.ConfigValue.Attributes()[name]
		if !ok {
			resp.Diagnostics.AddAttributeError(req.Path, "Invalid validator configuration",
				fmt.Sprintf("The object has no attribute %q. This is a bug in the provider, please report it to the provider developers.", name))
			return
		}
		switch {
		case value.IsUnknown():
			unknown = true
		case !value.IsNull():
			set++
		}
	}

	// An unknown value may turn out to be the only one set, or to be unset, so it is validated once it is known
	if set > 1 || (set == 0 && !unknown) {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid attribute combination",
			fmt.Sprintf("Exactly one of %s must be set, got %d", v.quotedAttributes(), set))
	}
}

func (v objectExactlyOneAttributeValidator) quotedAttributes() string {
	quoted := make([]string, len(v.attributes))
	for i, a := range v.attributes {
		quoted[i] = "`" + a + "`"
	}
	return strings.Join(quoted, ", ")
}
