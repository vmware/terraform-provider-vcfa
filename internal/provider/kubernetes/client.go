// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package kubernetes

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"reflect"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/vmware/go-vcloud-director/v3/util"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"

	"github.com/vmware/terraform-provider-vcfa/internal/provider/helpers"
	"github.com/vmware/terraform-provider-vcfa/internal/vcfatypes"
	"github.com/vmware/terraform-provider-vcfa/vcfa"
)

const (
	defaultFieldManager = "terraform-provider-vcfa"

	// markedForDeletionMessage is part of the error that NSX returns when a resource is created with the path of one that
	// it has deleted, but not purged yet. The Kubernetes resource is already gone at that point, so waiting for it to
	// disappear is not enough.
	markedForDeletionMessage = "is marked for deletion"
)

type Client struct {
	mainClientSet *kubernetes.Clientset
	dynamicClient dynamic.Interface
	warnings      *warningCollector
	// tmClient is the VCF Automation client whose session token the requests carry. It is nil for
	// a client built from a rest config only.
	tmClient *vcfa.VCDClient
}

// NewClient builds a Client scoped to either a base CCI endpoint, or to a specific,
// already-existing Supervisor Namespace.
func NewClient(tmClient *vcfa.VCDClient, projectName string, supervisorNamespaceName string) (*Client, error) {
	clusterServer := fmt.Sprintf(vcfatypes.KubernetesSubpath, tmClient.Client.VCDHREF.Scheme, tmClient.Client.VCDHREF.Host)
	clusterName := fmt.Sprintf("%s:%s", tmClient.Org, tmClient.Client.VCDHREF.Host)
	contextName := fmt.Sprintf("%s:%s", tmClient.Org, projectName)

	if supervisorNamespaceName != "" {
		var err error
		clusterServer, err = helpers.GetSupervisorNamespaceEndpointURL(tmClient, projectName, supervisorNamespaceName)
		if err != nil {
			return nil, err
		}

		clusterName = fmt.Sprintf("%s:%s@%s", tmClient.Org, supervisorNamespaceName, tmClient.Client.VCDHREF.Host)
		contextName = fmt.Sprintf("%s:%s:%s", tmClient.Org, supervisorNamespaceName, projectName)
	}

	restConfig, err := buildKubernetesRestConfig(tmClient, clusterServer, clusterName, contextName)
	if err != nil {
		return nil, fmt.Errorf("error creating Kubernetes rest config: %w", err)
	}

	return newClientFromRestConfig(restConfig, tmClient)
}

func buildKubernetesRestConfig(tmClient *vcfa.VCDClient, clusterServer string, clusterName string, contextName string) (*rest.Config, error) {
	kubeconfig, err := BuildKubeconfig(tmClient, clusterServer, clusterName, contextName)
	if err != nil {
		return nil, err
	}

	// Convert to rest.Config using clientcmd API
	configBytes, err := json.Marshal(kubeconfig)
	if err != nil {
		return nil, fmt.Errorf("error marshaling kubeconfig: %w", err)
	}

	restConfig, err := clientcmd.RESTConfigFromKubeConfig(configBytes)
	if err != nil {
		return nil, fmt.Errorf("error building rest config: %w", err)
	}

	return restConfig, nil
}

func newClientFromRestConfig(restConfig *rest.Config, tmClient *vcfa.VCDClient) (*Client, error) {
	restConfig.WrapTransport = func(rt http.RoundTripper) http.RoundTripper {
		rt = &kubernetesloggingRoundTripper{wrapped: rt}
		if tmClient != nil {
			// Send the current session token, so that a new login during a wait takes effect.
			rt = &sessionTokenRoundTripper{wrapped: rt, tmClient: tmClient}
		}
		return rt
	}

	warnCollector := &warningCollector{}
	restConfig.WarningHandler = warnCollector

	mainClientSet, err := kubernetes.NewForConfig(restConfig)
	if err != nil {
		return nil, fmt.Errorf("error creating Kubernetes main clientSet: %w", err)
	}

	dynamicClient, err := dynamic.NewForConfig(restConfig)
	if err != nil {
		return nil, fmt.Errorf("error creating Kubernetes dynamic client: %w", err)
	}

	return &Client{mainClientSet: mainClientSet, dynamicClient: dynamicClient, warnings: warnCollector, tmClient: tmClient}, nil
}

func (k *Client) CreateClusterScopedResource(ctx context.Context, gvr schema.GroupVersionResource, payload any, outType any, dryRun bool) error {
	util.Logger.Printf("[K8S] Creating resource %s (target type: %s)", gvr.String(), reflect.TypeOf(outType))

	unstructuredMap, err := runtime.DefaultUnstructuredConverter.ToUnstructured(payload)
	if err != nil {
		return fmt.Errorf("error converting payload of type %s to unstructured: %w", reflect.TypeOf(payload), err)
	}

	result, err := k.dynamicClient.Resource(gvr).Create(
		ctx,
		&unstructured.Unstructured{Object: unstructuredMap},
		metav1.CreateOptions{
			DryRun: func() []string {
				if dryRun {
					return []string{"All"}
				}
				return []string{}
			}(),
			FieldManager: defaultFieldManager,
		},
	)
	if err != nil {
		if dryRun {
			return err
		}
		return fmt.Errorf("error creating resource %s: %w", gvr.String(), err)
	}

	if err = runtime.DefaultUnstructuredConverter.FromUnstructured(result.Object, outType); err != nil {
		return fmt.Errorf("error converting %s result to resource object %s: %w", gvr.String(), reflect.TypeOf(outType), err)
	}

	return nil
}

// IsMarkedForDeletionError reports whether the error says that NSX has not purged yet a deleted resource of the same path.
func IsMarkedForDeletionError(err error) bool {
	return err != nil && strings.Contains(err.Error(), markedForDeletionMessage)
}

// CreateClusterScopedResourceRetrying creates the cluster-scoped resource like CreateClusterScopedResource, and retries
// while NSX still has a resource of the same path that was deleted, which is purged after a few minutes, until the
// timeout expires. It makes the replacement of a resource work, as it is deleted and created right away.
func (k *Client) CreateClusterScopedResourceRetrying(ctx context.Context, gvr schema.GroupVersionResource, payload any, outType any, timeout time.Duration) error {
	return retry.RetryContext(ctx, timeout, func() *retry.RetryError {
		err := k.CreateClusterScopedResource(ctx, gvr, payload, outType, false)
		if IsMarkedForDeletionError(err) {
			log.Printf("[DEBUG] %s is not purged yet, retrying the creation: %s", gvr.Resource, err)
			return retry.RetryableError(err)
		}
		if err != nil {
			return retry.NonRetryableError(err)
		}
		return nil
	})
}

func (k *Client) ReadClusterScopedResource(ctx context.Context, name string, gvr schema.GroupVersionResource, outType any) error {
	util.Logger.Printf("[K8S] Reading resource %s %s into target type %s", gvr.String(), name, reflect.TypeOf(outType))

	result, err := k.dynamicClient.Resource(gvr).Get(
		ctx,
		name,
		metav1.GetOptions{},
	)
	if err != nil {
		return fmt.Errorf("error reading resource %s %s: %w", gvr.String(), name, err)
	}

	if err = runtime.DefaultUnstructuredConverter.FromUnstructured(result.Object, outType); err != nil {
		return fmt.Errorf("error converting %s result to resource object %s: %w", gvr.String(), reflect.TypeOf(outType), err)
	}

	return nil
}

// ReadClusterScopedResourceIfExists reads a cluster-scoped resource into outType, and reports whether it
// was found. A resource that does not exist is not an error, any other failure is.
func (k *Client) ReadClusterScopedResourceIfExists(ctx context.Context, name string, gvr schema.GroupVersionResource, outType any) (bool, error) {
	err := k.ReadClusterScopedResource(ctx, name, gvr, outType)
	if err == nil {
		return true, nil
	}
	if apierrors.IsNotFound(err) {
		return false, nil
	}
	return false, err
}

// ListClusterScopedResources lists the resources matching labelSelector into outType, which
// must point to a List type.
func (k *Client) ListClusterScopedResources(ctx context.Context, gvr schema.GroupVersionResource, labelSelector string, fieldSelector string, outType any) error {
	util.Logger.Printf("[K8S] Listing resources %s with label selector %q and field selector %q into target type %s", gvr.String(), labelSelector, fieldSelector, reflect.TypeOf(outType))

	result, err := k.dynamicClient.Resource(gvr).List(
		ctx,
		metav1.ListOptions{LabelSelector: labelSelector, FieldSelector: fieldSelector},
	)
	if err != nil {
		return fmt.Errorf("error listing resources %s: %w", gvr.String(), err)
	}

	if err = runtime.DefaultUnstructuredConverter.FromUnstructured(result.UnstructuredContent(), outType); err != nil {
		return fmt.Errorf("error converting %s list result to resource object %s: %w", gvr.String(), reflect.TypeOf(outType), err)
	}

	return nil
}

func (k *Client) UpdateClusterScopedResource(ctx context.Context, gvr schema.GroupVersionResource, payload any, outType any, dryRun bool) error {
	util.Logger.Printf("[K8S] Updating resource %s (target type: %s)", gvr.String(), reflect.TypeOf(outType))

	unstructuredMap, err := runtime.DefaultUnstructuredConverter.ToUnstructured(payload)
	if err != nil {
		return fmt.Errorf("error converting payload of type %s to unstructured: %w", reflect.TypeOf(payload), err)
	}

	result, err := k.dynamicClient.Resource(gvr).Update(
		ctx,
		&unstructured.Unstructured{Object: unstructuredMap},
		metav1.UpdateOptions{
			DryRun: func() []string {
				if dryRun {
					return []string{"All"}
				}
				return []string{}
			}(),
			FieldManager: defaultFieldManager,
		},
	)
	if err != nil {
		if dryRun {
			return err
		}
		return fmt.Errorf("error updating resource %s: %w", gvr.String(), err)
	}

	if err = runtime.DefaultUnstructuredConverter.FromUnstructured(result.Object, outType); err != nil {
		return fmt.Errorf("error converting %s result to resource object %s: %w", gvr.String(), reflect.TypeOf(outType), err)
	}

	return nil
}

func (k *Client) DeleteClusterScopedResource(ctx context.Context, name string, gvr schema.GroupVersionResource, dryRun bool) error {
	util.Logger.Printf("[K8S] Deleting resource %s %s", gvr.String(), name)

	if err := k.dynamicClient.Resource(gvr).Delete(
		ctx,
		name,
		metav1.DeleteOptions{
			DryRun: func() []string {
				if dryRun {
					return []string{"All"}
				}
				return []string{}
			}(),
		},
	); err != nil {
		if dryRun {
			return err
		}
		return fmt.Errorf("error deleting resource %s %s: %w", gvr.String(), name, err)
	}

	return nil
}

func (k *Client) CreateNamespaceScopedResource(ctx context.Context, gvr schema.GroupVersionResource, namespace string, payload any, outType any, dryRun bool) error {
	util.Logger.Printf("[K8S] Creating resource %s in namespace %s (target type: %s)", gvr.String(), namespace, reflect.TypeOf(outType))

	unstructuredMap, err := runtime.DefaultUnstructuredConverter.ToUnstructured(payload)
	if err != nil {
		return fmt.Errorf("error converting payload of type %s to unstructured: %w", reflect.TypeOf(payload), err)
	}

	unstructuredCluster := &unstructured.Unstructured{Object: unstructuredMap}
	result, err := k.dynamicClient.Resource(gvr).Namespace(namespace).Create(
		ctx,
		unstructuredCluster,
		metav1.CreateOptions{
			DryRun: func() []string {
				if dryRun {
					return []string{"All"}
				}
				return []string{}
			}(),
			FieldManager: defaultFieldManager,
		},
	)
	if err != nil {
		if dryRun {
			return err
		}
		return fmt.Errorf("error creating resource %s: %w", gvr.String(), err)
	}

	if err = runtime.DefaultUnstructuredConverter.FromUnstructured(result.Object, outType); err != nil {
		return fmt.Errorf("error converting %s result to resource object %s: %w", gvr.String(), reflect.TypeOf(outType), err)
	}

	return nil
}

func (k *Client) ReadNamespaceScopedResource(ctx context.Context, namespace, name string, gvr schema.GroupVersionResource, outType any) error {
	util.Logger.Printf("[K8S] Reading resource %s %s/%s into target type %s", gvr.String(), namespace, name, reflect.TypeOf(outType))

	result, err := k.dynamicClient.Resource(gvr).Namespace(namespace).Get(
		ctx,
		name,
		metav1.GetOptions{},
	)
	if err != nil {
		return fmt.Errorf("error reading resource %s %s/%s: %w", gvr.String(), namespace, name, err)
	}

	if err = runtime.DefaultUnstructuredConverter.FromUnstructured(result.Object, outType); err != nil {
		return fmt.Errorf("error converting %s result to resource object %s: %w", gvr.String(), reflect.TypeOf(outType), err)
	}

	return nil
}

// ListNamespaceScopedResources lists the resources matching labelSelector into outType, which
// must point to a List type. An empty namespace lists across all namespaces.
func (k *Client) ListNamespaceScopedResources(ctx context.Context, namespace string, gvr schema.GroupVersionResource, labelSelector string, outType any) error {
	util.Logger.Printf("[K8S] Listing resources %s in namespace %q with selector %q into target type %s", gvr.String(), namespace, labelSelector, reflect.TypeOf(outType))

	result, err := k.dynamicClient.Resource(gvr).Namespace(namespace).List(
		ctx,
		metav1.ListOptions{LabelSelector: labelSelector},
	)
	if err != nil {
		return fmt.Errorf("error listing resources %s in namespace %q: %w", gvr.String(), namespace, err)
	}

	if err = runtime.DefaultUnstructuredConverter.FromUnstructured(result.UnstructuredContent(), outType); err != nil {
		return fmt.Errorf("error converting %s list result to resource object %s: %w", gvr.String(), reflect.TypeOf(outType), err)
	}

	return nil
}

func (k *Client) UpdateNamespaceScopedResource(ctx context.Context, gvr schema.GroupVersionResource, namespace string, payload any, outType any, dryRun bool) error {
	util.Logger.Printf("[K8S] Updating resource %s in namespace %s (target type: %s)", gvr.String(), namespace, reflect.TypeOf(outType))

	unstructuredMap, err := runtime.DefaultUnstructuredConverter.ToUnstructured(payload)
	if err != nil {
		return fmt.Errorf("error converting payload of type %s to unstructured: %w", reflect.TypeOf(payload), err)
	}

	unstructuredCluster := &unstructured.Unstructured{Object: unstructuredMap}
	result, err := k.dynamicClient.Resource(gvr).Namespace(namespace).Update(
		ctx,
		unstructuredCluster,
		metav1.UpdateOptions{
			DryRun: func() []string {
				if dryRun {
					return []string{"All"}
				}
				return []string{}
			}(),
			FieldManager: defaultFieldManager,
		},
	)
	if err != nil {
		if dryRun {
			return err
		}
		return fmt.Errorf("error updating resource %s: %w", gvr.String(), err)
	}

	if err = runtime.DefaultUnstructuredConverter.FromUnstructured(result.Object, outType); err != nil {
		return fmt.Errorf("error converting %s result to resource object %s: %w", gvr.String(), reflect.TypeOf(outType), err)
	}

	return nil
}

func (k *Client) PatchNamespaceScopedResource(ctx context.Context, gvr schema.GroupVersionResource, namespace, name string, patchType types.PatchType, patchData []byte, outType any, dryRun bool) error {
	util.Logger.Printf("[K8S] Patching (%s)resource %s %s/%s (target type: %s)", gvr.String(), patchType, namespace, name, reflect.TypeOf(outType))

	result, err := k.dynamicClient.Resource(gvr).Namespace(namespace).Patch(
		ctx,
		name,
		patchType,
		patchData,
		metav1.PatchOptions{
			DryRun: func() []string {
				if dryRun {
					return []string{"All"}
				}
				return []string{}
			}(),
			FieldManager: defaultFieldManager,
		},
	)
	if err != nil {
		if dryRun {
			return err
		}
		return fmt.Errorf("error patching (%s) resource %s %s/%s: %w", gvr.String(), patchType, namespace, name, err)
	}

	if err = runtime.DefaultUnstructuredConverter.FromUnstructured(result.Object, outType); err != nil {
		return fmt.Errorf("error converting %s result to resource object %s: %w", gvr.String(), reflect.TypeOf(outType), err)
	}

	return nil
}

func (k *Client) DeleteNamespaceScopedResource(ctx context.Context, namespace, name string, gvr schema.GroupVersionResource, dryRun bool) error {
	util.Logger.Printf("[K8S] Deleting resource %s %s/%s", gvr.String(), namespace, name)

	if err := k.dynamicClient.Resource(gvr).Namespace(namespace).Delete(
		ctx,
		name,
		metav1.DeleteOptions{
			DryRun: func() []string {
				if dryRun {
					return []string{"All"}
				}
				return []string{}
			}(),
		},
	); err != nil {
		if dryRun {
			return err
		}
		return fmt.Errorf("error deleting resource %s %s/%s: %w", gvr.String(), namespace, name, err)
	}

	return nil
}

func (k *Client) ReadSecret(ctx context.Context, namespace string, name string) (*corev1.Secret, error) {
	util.Logger.Printf("[K8S] Reading secret %s/%s", namespace, name)

	secret, err := k.mainClientSet.CoreV1().Secrets(namespace).Get(
		ctx,
		name,
		metav1.GetOptions{},
	)
	if err != nil {
		return nil, fmt.Errorf("error reading secret %s/%s: %w", namespace, name, err)
	}

	return secret, nil
}

// CreateSecret creates a Secret in the namespace with the typed core v1 client.
func (k *Client) CreateSecret(ctx context.Context, namespace string, secret *corev1.Secret) (*corev1.Secret, error) {
	util.Logger.Printf("[K8S] Creating secret %s/%s", namespace, secret.Name)

	created, err := k.mainClientSet.CoreV1().Secrets(namespace).Create(
		ctx,
		secret,
		metav1.CreateOptions{FieldManager: defaultFieldManager},
	)
	if err != nil {
		return nil, fmt.Errorf("error creating secret %s/%s: %w", namespace, secret.Name, err)
	}

	return created, nil
}

// PatchSecret applies a JSON merge patch to a Secret with the typed core v1 client.
func (k *Client) PatchSecret(ctx context.Context, namespace, name string, patchData []byte) (*corev1.Secret, error) {
	util.Logger.Printf("[K8S] Patching secret %s/%s", namespace, name)

	patched, err := k.mainClientSet.CoreV1().Secrets(namespace).Patch(
		ctx,
		name,
		types.MergePatchType,
		patchData,
		metav1.PatchOptions{FieldManager: defaultFieldManager},
	)
	if err != nil {
		return nil, fmt.Errorf("error patching secret %s/%s: %w", namespace, name, err)
	}

	return patched, nil
}

// DeleteSecret deletes a Secret with the typed core v1 client.
func (k *Client) DeleteSecret(ctx context.Context, namespace, name string) error {
	util.Logger.Printf("[K8S] Deleting secret %s/%s", namespace, name)

	if err := k.mainClientSet.CoreV1().Secrets(namespace).Delete(ctx, name, metav1.DeleteOptions{}); err != nil {
		return fmt.Errorf("error deleting secret %s/%s: %w", namespace, name, err)
	}

	return nil
}
