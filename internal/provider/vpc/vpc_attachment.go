// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package vpc

import (
	"context"
	"fmt"
	"sort"
	"time"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/vmware/terraform-provider-vcfa/internal/provider/kubernetes"
	"github.com/vmware/terraform-provider-vcfa/internal/vcfatypes"
)

// listVpcAttachments lists the VPCAttachments of the VPC, sorted by name. The list is filtered on the client side.
func listVpcAttachments(ctx context.Context, client *kubernetes.Client, vpcName string) ([]vcfatypes.VpcAttachment, error) {
	var list vcfatypes.VpcAttachmentList
	if err := client.ListClusterScopedResources(ctx, vcfatypes.GetVpcAttachmentGVR(), "", "", &list); err != nil {
		return nil, err
	}
	var attachments []vcfatypes.VpcAttachment
	for _, a := range list.Items {
		if a.Spec.VpcName == vpcName {
			attachments = append(attachments, a)
		}
	}
	sort.Slice(attachments, func(i, j int) bool { return attachments[i].Name < attachments[j].Name })
	return attachments, nil
}

// readVpcConnectivityProfileName returns the name of the VPC Connectivity Profile that the VPC is attached to,
// or an empty string when it is not attached to any.
func readVpcConnectivityProfileName(ctx context.Context, client *kubernetes.Client, vpcName string) (string, error) {
	attachments, err := listVpcAttachments(ctx, client, vpcName)
	if err != nil {
		return "", fmt.Errorf("could not list the %s of %s %s: %s", vcfatypes.LabelVpcAttachment, vcfatypes.LabelVpc, vpcName, err)
	}
	if len(attachments) == 0 {
		return "", nil
	}
	return attachments[0].Spec.VpcConnectivityProfileName, nil
}

// applyVpcAttachment attaches the VPC to the VPC Connectivity Profile. The VPCAttachment of the VPC is updated
// when it is attached to another one, and created when there is none. Any other VPCAttachment of the VPC is deleted.
// When wait is true, it blocks until the VPCAttachment is realized.
func applyVpcAttachment(ctx context.Context, client *kubernetes.Client, vpcName, regionName, profileName string, wait bool, timeout time.Duration) error {
	gvr := vcfatypes.GetVpcAttachmentGVR()
	existing, err := listVpcAttachments(ctx, client, vpcName)
	if err != nil {
		return fmt.Errorf("could not list the %s of %s %s: %s", vcfatypes.LabelVpcAttachment, vcfatypes.LabelVpc, vpcName, err)
	}

	var name string
	if len(existing) == 0 {
		name = vpcName + ":default"
		attachment := vcfatypes.VpcAttachment{
			TypeMeta:   metav1.TypeMeta{Kind: vcfatypes.VpcAttachmentKind, APIVersion: vcfatypes.VpcAPI + "/" + vcfatypes.VpcVersion},
			ObjectMeta: metav1.ObjectMeta{Name: name},
			Spec:       vcfatypes.VpcAttachmentSpec{RegionName: regionName, VpcName: vpcName, VpcConnectivityProfileName: profileName},
		}
		var created vcfatypes.VpcAttachment
		if err := client.CreateClusterScopedResource(ctx, gvr, &attachment, &created, false); err != nil {
			return fmt.Errorf("could not create the %s %s: %s", vcfatypes.LabelVpcAttachment, name, err)
		}
	} else {
		keep := existing[0]
		name = keep.Name
		if keep.Spec.VpcConnectivityProfileName != profileName {
			keep.Spec.VpcConnectivityProfileName = profileName
			var updated vcfatypes.VpcAttachment
			if err := client.UpdateClusterScopedResource(ctx, gvr, &keep, &updated, false); err != nil {
				return fmt.Errorf("could not update the %s %s: %s", vcfatypes.LabelVpcAttachment, name, err)
			}
		}
		for _, extra := range existing[1:] {
			if err := client.DeleteClusterScopedResource(ctx, extra.Name, gvr, false); err != nil && !apierrors.IsNotFound(err) {
				return fmt.Errorf("could not delete the %s %s: %s", vcfatypes.LabelVpcAttachment, extra.Name, err)
			}
		}
	}

	if wait {
		if err := client.WaitForClusterScopedCondition(ctx, gvr, name, vcfatypes.LabelVpcAttachment, vcfatypes.VpcConditionRealized, timeout); err != nil {
			return err
		}
	}
	return nil
}

// deleteVpcAttachments deletes the VPCAttachments of the VPC.
func deleteVpcAttachments(ctx context.Context, client *kubernetes.Client, vpcName string) error {
	existing, err := listVpcAttachments(ctx, client, vpcName)
	if err != nil {
		return fmt.Errorf("could not list the %s of %s %s: %s", vcfatypes.LabelVpcAttachment, vcfatypes.LabelVpc, vpcName, err)
	}
	for _, a := range existing {
		if err := client.DeleteClusterScopedResource(ctx, a.Name, vcfatypes.GetVpcAttachmentGVR(), false); err != nil && !apierrors.IsNotFound(err) {
			return fmt.Errorf("could not delete the %s %s: %s", vcfatypes.LabelVpcAttachment, a.Name, err)
		}
	}
	return nil
}
