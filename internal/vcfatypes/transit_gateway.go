// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package vcfatypes

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

const (
	LabelTransitGateway = "Transit Gateway"

	TransitGatewayAPI      = "vpc.nsx.vmware.com"
	TransitGatewayKind     = "TransitGateway"
	TransitGatewayVersion  = "v1alpha1"
	TransitGatewayResource = "transitgateways"

	// TransitGatewayConditionRealized is the condition type that reports the TransitGateway is realized in NSX.
	TransitGatewayConditionRealized = "Realized"
)

// GetTransitGatewayGVR returns the GroupVersionResource for TransitGateway. It is cluster-scoped and
// served by the base CCI endpoint, like VPC.
func GetTransitGatewayGVR() schema.GroupVersionResource {
	return schema.GroupVersionResource{Group: TransitGatewayAPI, Version: TransitGatewayVersion, Resource: TransitGatewayResource}
}

type TransitGateway struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   TransitGatewaySpec   `json:"spec,omitempty"`
	Status TransitGatewayStatus `json:"status,omitempty"`
}

type TransitGatewaySpec struct {
	RegionName     string   `json:"regionName"`
	IsDefault      bool     `json:"isDefault,omitempty"`
	TransitSubnets []string `json:"transitSubnets,omitempty"`
	Description    string   `json:"description,omitempty"`
}

type TransitGatewayStatus struct {
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

const (
	LabelTransitGatewayAttachment = "Transit Gateway Attachment"

	TgwAttachmentAPI      = "vpc.nsx.vmware.com"
	TgwAttachmentKind     = "TGWAttachment"
	TgwAttachmentVersion  = "v1alpha1"
	TgwAttachmentResource = "tgwattachments"

	TgwRouteAdvertisementPublic     = "Public"
	TgwRouteAdvertisementTGWPrivate = "TGWPrivate"

	// TgwAttachmentConditionRealized is the condition type that reports the TGWAttachment is realized in NSX.
	TgwAttachmentConditionRealized = "Realized"
)

// GetTgwAttachmentGVR returns the GroupVersionResource for TGWAttachment, which attaches a Transit Gateway
// to an external connection. It is cluster-scoped, and named "<transit gateway name>:<attachment name>".
func GetTgwAttachmentGVR() schema.GroupVersionResource {
	return schema.GroupVersionResource{Group: TgwAttachmentAPI, Version: TgwAttachmentVersion, Resource: TgwAttachmentResource}
}

type TgwAttachment struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec TgwAttachmentSpec `json:"spec,omitempty"`
}

type TgwAttachmentList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`

	Items []TgwAttachment `json:"items"`
}

// TgwAttachmentSpec attaches the Transit Gateway to one, and only one, connection.
type TgwAttachmentSpec struct {
	RegionName                     string                      `json:"regionName"`
	TransitGatewayName             string                      `json:"transitGatewayName"`
	GatewayConnectionName          *string                     `json:"gatewayConnectionName,omitempty"`
	DistributedVLANConnectionName  *string                     `json:"distributedVLANConnectionName,omitempty"`
	DistributedVXLANConnectionName *string                     `json:"distributedVXLANConnectionName,omitempty"`
	RouteAdvertisementRules        []TgwRouteAdvertisementRule `json:"routeAdvertisementRules,omitempty"`
}

type TgwRouteAdvertisementRule struct {
	RouteAdvertisementType string `json:"routeAdvertisementType,omitempty"`
}

// Connection gives the kind and the name of the only connection of the attachment, so two can be compared.
func (s TgwAttachmentSpec) Connection() [2]string {
	switch {
	case s.GatewayConnectionName != nil:
		return [2]string{"GatewayConnection", *s.GatewayConnectionName}
	case s.DistributedVLANConnectionName != nil:
		return [2]string{"DistributedVLANConnection", *s.DistributedVLANConnectionName}
	case s.DistributedVXLANConnectionName != nil:
		return [2]string{"DistributedVXLANConnection", *s.DistributedVXLANConnectionName}
	}
	return [2]string{}
}
