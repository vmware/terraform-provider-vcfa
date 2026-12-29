// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

// Package mocktest runs fake-backed Terraform tests (build tag "mock", make testmock): the muxed
// Terraform provider is served in process and talks to a fakevcfa.Server.
//
// make testmock runs every fake-backed test twice, once with Terraform (TF_ACC_TERRAFORM_VERSION)
// and once with OpenTofu (TF_ACC_TERRAFORM_PATH). Both versions are recorded in the Planning repo's
// evidence/pin.md.
package mocktest

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tfprotov6"

	"github.com/vmware/terraform-provider-vcfa/internal/mux"
	"github.com/vmware/terraform-provider-vcfa/internal/testing/fakevcfa"
)

// ProviderFactories returns the provider factories for resource.Test's ProtoV6ProviderFactories.
func ProviderFactories() map[string]func() (tfprotov6.ProviderServer, error) {
	return map[string]func() (tfprotov6.ProviderServer, error){
		"vcfa": func() (tfprotov6.ProviderServer, error) {
			return mux.NewMuxServer(context.Background())
		},
	}
}

// Main runs a fake-backed test package from its TestMain, and ends the run with the list of
// proposed behaviours of the Fake VCFA it relied on.
func Main(m *testing.M) {
	// The in-process provider is reattached as registry.terraform.io/vmware/vcfa, which both
	// Terraform and OpenTofu accept. The library's default namespace "-" is rejected by OpenTofu.
	if os.Getenv("TF_ACC_PROVIDER_NAMESPACE") == "" {
		_ = os.Setenv("TF_ACC_PROVIDER_NAMESPACE", "vmware")
	}
	code := m.Run()
	fmt.Println()
	fakevcfa.ReportProposed(os.Stdout)
	// go test hides the output of a passing package, so make testmock collects the reports
	// from this directory and prints them at the end of the run.
	if dir := os.Getenv("FAKEVCFA_REPORT_DIR"); dir != "" {
		name := strings.TrimSuffix(filepath.Base(os.Args[0]), ".test")
		// #nosec G703 -- the directory is set by make testmock and the name is the test binary's
		if f, err := os.Create(filepath.Join(dir, name+".txt")); err == nil {
			fakevcfa.ReportProposed(f)
			_ = f.Close()
		}
	}
	os.Exit(code)
}
