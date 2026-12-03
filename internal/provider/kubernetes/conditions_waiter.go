// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package kubernetes

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

const (
	// DefaultConditionTimeout is the default time to wait for a condition of a resource.
	DefaultConditionTimeout = 10 * time.Minute
	// ConditionPollInterval is the time between two reads of a resource while waiting for a condition.
	ConditionPollInterval = 5 * time.Second
)

// WaitForClusterScopedCondition blocks until the given condition of the cluster-scoped resource is True, or the
// timeout expires. The label is the kind of the resource, for the messages.
func (k *Client) WaitForClusterScopedCondition(ctx context.Context, gvr schema.GroupVersionResource, name, label, conditionType string, timeout time.Duration) error {
	const (
		stateMet    = "Met"
		stateNotMet = "NotMet"
	)

	conf := &retry.StateChangeConf{
		Pending:      []string{stateNotMet},
		Target:       []string{stateMet},
		Timeout:      timeout,
		PollInterval: ConditionPollInterval,
		Refresh: func() (any, string, error) {
			var obj struct {
				Status struct {
					Conditions []metav1.Condition `json:"conditions,omitempty"`
				} `json:"status,omitempty"`
			}
			if err := k.ReadClusterScopedResource(ctx, name, gvr, &obj); err != nil {
				if apierrors.IsNotFound(err) {
					return nil, "", fmt.Errorf("%s %s not found while waiting for its %s condition", label, name, conditionType)
				}
				return nil, "", fmt.Errorf("error polling %s %s while waiting for its %s condition: %w", label, name, conditionType, err)
			}

			if IsConditionTrue(obj.Status.Conditions, conditionType) {
				return &obj, stateMet, nil
			}
			if c := FindCondition(obj.Status.Conditions, conditionType); c != nil {
				log.Printf("[DEBUG] waiting for %s %s to become %s (status: %s - reason: %s - message: %s)", label, name, conditionType, c.Status, c.Reason, c.Message)
			} else {
				log.Printf("[DEBUG] waiting for %s %s to become %s", label, name, conditionType)
			}
			return &obj, stateNotMet, nil
		},
	}

	if _, err := conf.WaitForStateContext(ctx); err != nil {
		return fmt.Errorf("error waiting for %s %s to be %s: %w", label, name, conditionType, err)
	}
	return nil
}
