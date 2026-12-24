// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package validators

import (
	"context"
	"fmt"
	"net/netip"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type ipRangesContainedValidator struct {
	cidrs  path.Path
	ranges path.Path
}

// IPRangesContainedIn returns a validator.List for a list of IP ranges, which are objects with the string
// attributes `start` and `end`. It requires each IP range to be valid, with both addresses of the same family
// and the start not after the end, and to be contained in one of the CIDRs of the list attribute at the cidrs
// path, or in one of the IP ranges of the list attribute at the ranges path. Either path can be empty to skip it.
// The validation is skipped when any of the values involved is unknown, as it is only known at apply time.
func IPRangesContainedIn(cidrs, ranges path.Path) validator.List {
	return ipRangesContainedValidator{cidrs: cidrs, ranges: ranges}
}

func (v ipRangesContainedValidator) Description(_ context.Context) string {
	return fmt.Sprintf("each IP range must be valid and contained in one of the CIDRs of %s or the IP ranges of %s", v.cidrs, v.ranges)
}

func (v ipRangesContainedValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v ipRangesContainedValidator) ValidateList(ctx context.Context, req validator.ListRequest, resp *validator.ListResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}

	var blocks []ipAddressRange
	if !v.cidrs.Equal(path.Empty()) {
		cidrs, known := siblingList(ctx, req, v.cidrs, resp)
		if !known {
			return
		}
		for _, c := range cidrs {
			s, ok := c.(types.String)
			if !ok || s.IsUnknown() {
				return
			}
			if b, ok := cidrRange(s.ValueString()); ok {
				blocks = append(blocks, b)
			}
		}
	}
	if !v.ranges.Equal(path.Empty()) {
		ranges, known := siblingList(ctx, req, v.ranges, resp)
		if !known {
			return
		}
		for _, r := range ranges {
			start, end, ok := rangeBounds(r)
			if !ok {
				return
			}
			if b, err := parseIPRange(start, end); err == nil {
				blocks = append(blocks, b)
			}
		}
	}
	if resp.Diagnostics.HasError() {
		return
	}

	for i, e := range req.ConfigValue.Elements() {
		at := req.Path.AtListIndex(i)
		start, end, ok := rangeBounds(e)
		if !ok {
			continue
		}
		ex, err := parseIPRange(start, end)
		if err != nil {
			resp.Diagnostics.AddAttributeError(at, "Invalid IP range", err.Error())
			continue
		}
		contained := false
		for _, b := range blocks {
			if b.contains(ex) {
				contained = true
				break
			}
		}
		if !contained {
			resp.Diagnostics.AddAttributeError(at, "IP range not contained",
				fmt.Sprintf("the range %s - %s is not contained in any of the CIDRs or IP ranges of %s", ex.start, ex.end, v.scope()))
		}
	}
}

func (v ipRangesContainedValidator) scope() string {
	switch {
	case !v.cidrs.Equal(path.Empty()) && !v.ranges.Equal(path.Empty()):
		return fmt.Sprintf("`%s` and `%s`", v.cidrs, v.ranges)
	case !v.cidrs.Equal(path.Empty()):
		return fmt.Sprintf("`%s`", v.cidrs)
	default:
		return fmt.Sprintf("`%s`", v.ranges)
	}
}

// siblingList reads the list attribute of the configuration at the path, and reports whether its value is known.
// A null list gives no elements.
func siblingList(ctx context.Context, req validator.ListRequest, p path.Path, resp *validator.ListResponse) ([]attr.Value, bool) {
	var list types.List
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, p, &list)...)
	if resp.Diagnostics.HasError() || list.IsUnknown() {
		return nil, false
	}
	return list.Elements(), true
}

// rangeBounds gives the start and end of an IP range object, and reports whether both are known.
func rangeBounds(v attr.Value) (string, string, bool) {
	obj, ok := v.(types.Object)
	if !ok || obj.IsNull() || obj.IsUnknown() {
		return "", "", false
	}
	start, ok1 := obj.Attributes()["start"].(types.String)
	end, ok2 := obj.Attributes()["end"].(types.String)
	if !ok1 || !ok2 || start.IsUnknown() || end.IsUnknown() || start.IsNull() || end.IsNull() {
		return "", "", false
	}
	return start.ValueString(), end.ValueString(), true
}

// ipAddressRange is a range of IP addresses, given by its first and last ones.
type ipAddressRange struct {
	start, end netip.Addr
}

func (r ipAddressRange) contains(other ipAddressRange) bool {
	return r.start.Compare(other.start) <= 0 && other.end.Compare(r.end) <= 0
}

// parseIPRange parses the range, which must have valid IP addresses of the same family, in order.
func parseIPRange(start, end string) (ipAddressRange, error) {
	s, err := netip.ParseAddr(start)
	if err != nil {
		return ipAddressRange{}, fmt.Errorf("%q is not a valid IP address", start)
	}
	e, err := netip.ParseAddr(end)
	if err != nil {
		return ipAddressRange{}, fmt.Errorf("%q is not a valid IP address", end)
	}
	if s.Is4() != e.Is4() {
		return ipAddressRange{}, fmt.Errorf("%s and %s are not of the same IP address family", start, end)
	}
	if s.Compare(e) > 0 {
		return ipAddressRange{}, fmt.Errorf("the start %s is after the end %s", start, end)
	}
	return ipAddressRange{s, e}, nil
}

// cidrRange gives the range of IP addresses that the CIDR covers.
func cidrRange(cidr string) (ipAddressRange, bool) {
	p, err := netip.ParsePrefix(cidr)
	if err != nil {
		return ipAddressRange{}, false
	}
	p = p.Masked()
	first := p.Addr()
	last := first.AsSlice()
	for i := p.Bits(); i < len(last)*8; i++ {
		last[i/8] |= 1 << (7 - i%8)
	}
	end, _ := netip.AddrFromSlice(last)
	return ipAddressRange{first, end}, true
}
