//go:build mock || ALL

// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package virtualmachineimage_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/vmware/terraform-provider-vcfa/internal/testing/fakevcfa"
	"github.com/vmware/terraform-provider-vcfa/internal/testing/mocktest"
)

func TestMain(m *testing.M) { mocktest.Main(m) }

const (
	project   = fakevcfa.DefaultProject
	namespace = fakevcfa.DefaultSupervisorNamespace
	address   = "data.vcfa_virtual_machine_image.img"
)

func imageConfig(s *fakevcfa.Server, displayName string) string {
	return s.ProviderConfig() + fmt.Sprintf(`
data "vcfa_virtual_machine_image" "img" {
  context      = { project = %q, namespace = %q }
  display_name = %q
}
`, project, namespace, displayName)
}

// runImage applies the config, then plans it again and expects no changes.
func runImage(t *testing.T, s *fakevcfa.Server, displayName string, check resource.TestCheckFunc, expectError *regexp.Regexp) {
	steps := []resource.TestStep{{Config: imageConfig(s, displayName), Check: check, ExpectError: expectError}}
	if expectError == nil {
		steps = append(steps, resource.TestStep{Config: imageConfig(s, displayName), PlanOnly: true})
	}
	resource.Test(t, resource.TestCase{ProtoV6ProviderFactories: mocktest.ProviderFactories(), Steps: steps})
}

func TestVirtualMachineImageOneMatch(t *testing.T) {
	t.Run("namespace image", func(t *testing.T) {
		s := fakevcfa.New(t)
		runImage(t, s, fakevcfa.SeedNamespaceImageName, resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(address, "resource_name", fakevcfa.SeedNamespaceImage),
			resource.TestCheckResourceAttr(address, "kind", "VirtualMachineImage"),
			resource.TestCheckResourceAttr(address, "id", project+"."+namespace+"."+fakevcfa.SeedNamespaceImage),
		), nil)
	})
	t.Run("cluster-wide image", func(t *testing.T) {
		s := fakevcfa.New(t)
		runImage(t, s, fakevcfa.SeedClusterImageName, resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(address, "resource_name", fakevcfa.SeedClusterImage),
			resource.TestCheckResourceAttr(address, "kind", "ClusterVirtualMachineImage"),
		), nil)
	})
}

func TestVirtualMachineImageNoMatch(t *testing.T) {
	s := fakevcfa.New(t)
	runImage(t, s, "no-such-image", nil,
		regexp.MustCompile(`no VM image with display name "no-such-image" in Supervisor Namespace\s+`+namespace+`\s+of\s+Project\s+`+project+`\s+or\s+cluster-wide`))
}

func TestVirtualMachineImageMatchInBothScopes(t *testing.T) {
	s := fakevcfa.New(t)
	s.SeedVirtualMachineImage("", "vmi-00000000000000dup", fakevcfa.SeedNamespaceImageName)
	runImage(t, s, fakevcfa.SeedNamespaceImageName, nil, regexp.MustCompile(
		`2 VM images have display name "`+fakevcfa.SeedNamespaceImageName+`":\s+VirtualMachineImage\s+`+fakevcfa.SeedNamespaceImage+`,\s+ClusterVirtualMachineImage\s+vmi-00000000000000dup`))
}

// TestVirtualMachineImageClusterForbidden: with vm.cluster-images-forbidden on, a namespace image is
// still found (with a warning), and a cluster-wide one is not, with an error saying so.
func TestVirtualMachineImageClusterForbidden(t *testing.T) {
	t.Run("namespace image still found", func(t *testing.T) {
		s := fakevcfa.New(t)
		s.Enable(fakevcfa.BehaviourVMClusterImagesForbidden)
		runImage(t, s, fakevcfa.SeedNamespaceImageName, resource.TestCheckResourceAttr(address, "resource_name", fakevcfa.SeedNamespaceImage), nil)
	})
	t.Run("cluster-wide image not searched", func(t *testing.T) {
		s := fakevcfa.New(t)
		s.Enable(fakevcfa.BehaviourVMClusterImagesForbidden)
		runImage(t, s, fakevcfa.SeedClusterImageName, nil, regexp.MustCompile(`\(cluster-wide images were not\s+searched\)`))
	})
}
