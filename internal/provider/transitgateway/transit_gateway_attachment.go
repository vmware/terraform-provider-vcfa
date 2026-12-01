// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package transitgateway

import (
	"context"
	"fmt"
	"reflect"

	apierrors "k8s.io/apimachinery/pkg/api/errors"

	"github.com/vmware/terraform-provider-vcfa/internal/provider/kubernetes"
	"github.com/vmware/terraform-provider-vcfa/internal/vcfatypes"
)

// listTransitGatewayAttachments lists the TGWAttachments of the Transit Gateway, which the API filters by its name.
func listTransitGatewayAttachments(ctx context.Context, client *kubernetes.Client, gatewayName string) ([]vcfatypes.TgwAttachment, error) {
	var list vcfatypes.TgwAttachmentList
	if err := client.ListClusterScopedResources(ctx, vcfatypes.GetTgwAttachmentGVR(), "", "spec.transitGatewayName="+gatewayName, &list); err != nil {
		return nil, err
	}
	return list.Items, nil
}

// applyTransitGatewayAttachments makes the TGWAttachments of the Transit Gateway the desired ones, deleting the
// ones that are not wanted first, so their connections are free.
func applyTransitGatewayAttachments(ctx context.Context, client *kubernetes.Client, gatewayName string, desired map[string]vcfatypes.TgwAttachment) error {
	gvr := vcfatypes.GetTgwAttachmentGVR()
	existing, err := listTransitGatewayAttachments(ctx, client, gatewayName)
	if err != nil {
		return err
	}

	live := map[string]vcfatypes.TgwAttachment{}
	for _, a := range existing {
		live[a.Name] = a
	}

	for name, a := range live {
		keep := false
		for _, d := range desired {
			if d.Name == name && reflect.DeepEqual(d.Spec.Connection(), a.Spec.Connection()) {
				keep = true
			}
		}
		if !keep {
			if err := client.DeleteClusterScopedResource(ctx, name, gvr, false); err != nil && !apierrors.IsNotFound(err) {
				return fmt.Errorf("could not delete the attachment %s: %s", name, err)
			}
			delete(live, name)
		}
	}

	for _, d := range desired {
		if l, found := live[d.Name]; found {
			if reflect.DeepEqual(sortedRules(l.Spec.RouteAdvertisementRules), sortedRules(d.Spec.RouteAdvertisementRules)) {
				continue
			}
			d.ResourceVersion = l.ResourceVersion
			var updated vcfatypes.TgwAttachment
			if err := client.UpdateClusterScopedResource(ctx, gvr, &d, &updated, false); err != nil {
				return fmt.Errorf("could not update the attachment %s: %s", d.Name, err)
			}
			continue
		}
		var out vcfatypes.TgwAttachment
		if err := client.CreateClusterScopedResource(ctx, gvr, &d, &out, false); err != nil {
			return fmt.Errorf("could not create the attachment %s: %s", d.Name, err)
		}
	}
	return nil
}

// deleteTransitGatewayAttachments deletes the TGWAttachments of the Transit Gateway.
func deleteTransitGatewayAttachments(ctx context.Context, client *kubernetes.Client, gatewayName string) error {
	existing, err := listTransitGatewayAttachments(ctx, client, gatewayName)
	if err != nil {
		return err
	}
	for _, a := range existing {
		if err := client.DeleteClusterScopedResource(ctx, a.Name, vcfatypes.GetTgwAttachmentGVR(), false); err != nil && !apierrors.IsNotFound(err) {
			return fmt.Errorf("could not delete the attachment %s: %s", a.Name, err)
		}
	}
	return nil
}
