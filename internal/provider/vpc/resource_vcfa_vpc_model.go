// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package vpc

import (
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type vcfaVpcResourceModel struct {
	ID                         types.String   `tfsdk:"id"`
	Name                       types.String   `tfsdk:"name"`
	RegionName                 types.String   `tfsdk:"region_name"`
	Description                types.String   `tfsdk:"description"`
	ProjectName                types.String   `tfsdk:"project_name"`
	PrivateIPs                 types.List     `tfsdk:"private_ips"`
	IPQuotas                   types.List     `tfsdk:"ip_quotas"`
	LoadBalancerEnabled        types.Bool     `tfsdk:"load_balancer_enabled"`
	VpcConnectivityProfileName types.String   `tfsdk:"vpc_connectivity_profile_name"`
	Realized                   types.Bool     `tfsdk:"realized"`
	WaitForRealized            types.Bool     `tfsdk:"wait_for_realized"`
	Timeouts                   timeouts.Value `tfsdk:"timeouts"`
	IPQuotaUsage               types.List     `tfsdk:"ip_quota_usage"`
	IPBlockUsage               types.List     `tfsdk:"ip_block_usage"`
}
