// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package testutils

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"github.com/vmware/go-vcloud-director/v3/govcd"
	"github.com/vmware/go-vcloud-director/v3/types/v56"
)

// The vCenter, NSX Manager and Region (tm.shareRegion) that all the tests of a test binary share. The hcl.go
// helpers (VCenterHcl, NsxManagerHcl, RegionHcl) reuse an entity that already exists in VCFA as a data source,
// so creating them once before the tests run, instead of each test creating and deleting them, is all that is
// needed. They are the counterpart of the shared setup of the vcfa package, which the binaries of the internal
// packages don't run.

const (
	sharedNsxManagerName = "test-tf-shared-nsx"
	sharedVcenterName    = "test-tf-shared-vc"

	// sharedSetupRetries is the number of attempts for operations of the shared vCenter setup that can fail transiently
	sharedSetupRetries = 3
	// sharedSetupRetryDelay is the time to wait between attempts
	sharedSetupRetryDelay = 15 * time.Second
)

// SetupSharedInfrastructure creates the vCenter, NSX Manager and, if tm.shareRegion is set, the Region of the test
// configuration that do not exist yet, and returns the function that removes the ones it created. It does nothing
// when there are no acceptance tests to run: no configuration, or neither TF_ACC nor the configuration enable them.
func SetupSharedInfrastructure() (cleanup func() error, err error) {
	noCleanup := func() error { return nil }
	cfg, found, err := loadConfigWithoutTest()
	if err != nil {
		return noCleanup, err
	}
	// The configuration can enable the acceptance tests too, see GetTestConfig
	if !found || VcfaShortTest || (os.Getenv("TF_ACC") == "" && !cfg.Provider.TerraformAcceptanceTests) {
		return noCleanup, nil
	}
	client, err := newClient(cfg)
	if err != nil {
		return noCleanup, err
	}

	var cleanups []func() error
	cleanup = func() error {
		var firstErr error
		for i := len(cleanups) - 1; i >= 0; i-- {
			if err := cleanups[i](); err != nil {
				fmt.Printf("# error removing the shared infrastructure: %s\n", err)
				if firstErr == nil {
					firstErr = err
				}
			}
		}
		return firstErr
	}

	nsxManager, nsxCleanup, err := getOrCreateNsxManager(client, cfg)
	if err != nil {
		return cleanup, fmt.Errorf("error getting the shared NSX Manager: %s", err)
	}
	cleanups = append(cleanups, nsxCleanup)
	vcenter, vcenterCleanup, err := getOrCreateVcenter(client, cfg)
	if err != nil {
		return cleanup, fmt.Errorf("error getting the shared vCenter: %s", err)
	}
	cleanups = append(cleanups, vcenterCleanup)

	if cfg.Tm.ShareRegion {
		regionCleanup, err := getOrCreateRegion(client, cfg, vcenter, nsxManager)
		if err != nil {
			return cleanup, fmt.Errorf("error getting the shared Region: %s", err)
		}
		// The Region depends on the vCenter and the NSX Manager, so it is removed before them
		cleanups = append(cleanups, regionCleanup)
		SharedRegionName = cfg.Tm.Region
	}
	return cleanup, nil
}

// loadConfigWithoutTest reads the test configuration for the shared infrastructure, which a binary sets up before
// any test runs. It reports whether there is a configuration file.
func loadConfigWithoutTest() (TestConfig, bool, error) {
	var cfg TestConfig
	file := resolveConfigFileName()
	if file == "" {
		return cfg, false, nil
	}
	raw, err := os.ReadFile(filepath.Clean(file))
	if err != nil {
		return cfg, false, fmt.Errorf("could not read config file %s: %s", file, err)
	}
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return cfg, false, fmt.Errorf("could not unmarshal config file %s: %s", file, err)
	}
	return cfg, true, nil
}

func getOrCreateNsxManager(client *govcd.VCDClient, cfg TestConfig) (*govcd.NsxtManagerOpenApi, func() error, error) {
	nsxManager, err := client.GetNsxtManagerOpenApiByUrl(cfg.Tm.NsxManagerUrl)
	if err == nil {
		return nsxManager, noop, nil
	}
	if !govcd.ContainsNotFound(err) {
		return nil, noop, err
	}
	if !cfg.Tm.CreateNsxManager {
		return nil, noop, fmt.Errorf("NSX Manager creation disabled")
	}

	PrintfVerbose("# Creating the shared NSX Manager %s\n", cfg.Tm.NsxManagerUrl)
	nsxCfg := &types.NsxtManagerOpenApi{
		Name:     sharedNsxManagerName,
		Username: cfg.Tm.NsxManagerUsername,
		Password: cfg.Tm.NsxManagerPassword,
		Url:      cfg.Tm.NsxManagerUrl,
	}
	// The certificate must be trusted before adding the NSX Manager
	nsxUrl, err := url.Parse(nsxCfg.Url)
	if err != nil {
		return nil, noop, err
	}
	if _, err = client.AutoTrustHttpsCertificate(nsxUrl, nil); err != nil {
		return nil, noop, err
	}
	nsxManager, err = client.CreateNsxtManagerOpenApi(nsxCfg)
	if err != nil {
		return nil, noop, err
	}

	return nsxManager, func() error {
		PrintfVerbose("# Deleting the shared NSX Manager %s\n", sharedNsxManagerName)
		nsxManager, err := client.GetNsxtManagerOpenApiByName(sharedNsxManagerName)
		if err != nil {
			if govcd.ContainsNotFound(err) {
				return nil
			}
			return err
		}
		return nsxManager.Delete()
	}, nil
}

func getOrCreateVcenter(client *govcd.VCDClient, cfg TestConfig) (*govcd.VCenter, func() error, error) {
	vcenter, err := client.GetVCenterByUrl(cfg.Tm.VcenterUrl)
	if err == nil {
		if !vcenter.VSphereVCenter.IsEnabled {
			PrintfVerbose("# vCenter %s found, enabling it\n", cfg.Tm.VcenterUrl)
			vcenter.VSphereVCenter.IsEnabled = true
			if vcenter, err = vcenter.Update(vcenter.VSphereVCenter); err != nil {
				return nil, noop, err
			}
			if err = waitForListenerStatusConnected(vcenter); err != nil {
				return nil, noop, err
			}
			if err = vcenter.Refresh(); err != nil {
				return nil, noop, err
			}
			if err = vcenter.RefreshStorageProfiles(); err != nil {
				return nil, noop, err
			}
		}
		return vcenter, noop, nil
	}
	if !govcd.ContainsNotFound(err) {
		return nil, noop, err
	}
	if !cfg.Tm.CreateVcenter {
		return nil, noop, fmt.Errorf("vCenter creation disabled")
	}

	PrintfVerbose("# Creating the shared vCenter %s\n", cfg.Tm.VcenterUrl)
	vcCfg := &types.VSphereVirtualCenter{
		Name:      sharedVcenterName,
		Username:  cfg.Tm.VcenterUsername,
		Password:  cfg.Tm.VcenterPassword,
		Url:       cfg.Tm.VcenterUrl,
		IsEnabled: true,
	}
	// The certificate must be trusted before adding the vCenter
	vcUrl, err := url.Parse(vcCfg.Url)
	if err != nil {
		return nil, noop, err
	}
	if _, err = client.AutoTrustHttpsCertificate(vcUrl, nil); err != nil {
		return nil, noop, err
	}
	if vcenter, err = client.CreateVcenter(vcCfg); err != nil {
		return nil, noop, err
	}

	PrintfTrace("# Waiting for the listener status of the vCenter to become 'CONNECTED'\n")
	if err = waitForListenerStatusConnected(vcenter); err != nil {
		return nil, noop, err
	}
	time.Sleep(4 * time.Second) // TODO: TM: Re-evaluate need for sleep

	// VCFA can run its own periodic refresh of a freshly added vCenter at the same time as this request, and
	// the two can collide (HTTP 500 'Batch update returned unexpected row count ... vcf_compute_cluster_inv').
	// The vCenter is already created at this point, so only the refresh is retried
	if err = retryOnError("refresh vCenter", vcenter.RefreshVcenter); err != nil {
		return nil, noop, err
	}
	if err = retryOnError("refresh vCenter storage profiles", vcenter.RefreshStorageProfiles); err != nil {
		return nil, noop, err
	}
	time.Sleep(30 * time.Second) // TODO: TM: Re-evaluate need for sleep

	return vcenter, func() error {
		PrintfVerbose("# Disabling and deleting the shared vCenter %s\n", cfg.Tm.VcenterUrl)
		vcenter, err := client.GetVCenterByName(sharedVcenterName)
		if err != nil {
			if govcd.ContainsNotFound(err) {
				return nil
			}
			return err
		}
		if err = vcenter.Disable(); err != nil {
			return err
		}
		return vcenter.Delete()
	}, nil
}

func getOrCreateRegion(client *govcd.VCDClient, cfg TestConfig, vcenter *govcd.VCenter, nsxManager *govcd.NsxtManagerOpenApi) (func() error, error) {
	if cfg.Tm.Region == "" {
		return noop, fmt.Errorf("the property tm.region is required to share a Region")
	}
	_, err := client.GetRegionByName(cfg.Tm.Region)
	if err == nil {
		return noop, nil
	}
	if !govcd.ContainsNotFound(err) {
		return noop, err
	}
	if !cfg.Tm.CreateRegion {
		return noop, fmt.Errorf("the creation of the Region is disabled")
	}
	supervisor, err := vcenter.GetSupervisorByName(cfg.Tm.VcenterSupervisor)
	if err != nil {
		return noop, fmt.Errorf("error retrieving Supervisor '%s': %s", cfg.Tm.VcenterSupervisor, err)
	}

	PrintfVerbose("# Creating the shared Region %s\n", cfg.Tm.Region)
	region, err := client.CreateRegion(&types.Region{
		Name:            cfg.Tm.Region,
		Description:     cfg.Tm.Region,
		NsxManager:      &types.OpenApiReference{ID: nsxManager.NsxtManagerOpenApi.ID},
		Supervisors:     []types.OpenApiReference{{ID: supervisor.Supervisor.SupervisorID}},
		StoragePolicies: []string{cfg.Tm.VcenterStorageProfile},
	})
	if err != nil {
		return noop, err
	}

	return func() error {
		PrintfVerbose("# Deleting the shared Region %s\n", region.Region.Name)
		r, err := client.GetRegionByName(region.Region.Name)
		if err != nil {
			if govcd.ContainsNotFound(err) {
				return nil
			}
			return err
		}
		return r.Delete()
	}, nil
}

func noop() error { return nil }

func waitForListenerStatusConnected(v *govcd.VCenter) error {
	startTime := time.Now()
	tryCount := 20
	for c := 0; c < tryCount; c++ {
		if err := v.Refresh(); err != nil {
			return fmt.Errorf("error refreshing vCenter: %s", err)
		}
		if v.VSphereVCenter.ListenerState == "CONNECTED" {
			return nil
		}
		time.Sleep(2 * time.Second)
	}
	return fmt.Errorf("waiting for listener state to become 'CONNECTED' expired after %d tries (%d seconds), got '%s'",
		tryCount, int(time.Since(startTime)/time.Second), v.VSphereVCenter.ListenerState)
}

// retryOnError runs fn up to sharedSetupRetries times, sleeping sharedSetupRetryDelay between attempts, and
// returns the last error if all of them fail. It must only wrap idempotent operations
func retryOnError(what string, fn func() error) error {
	var err error
	for attempt := 1; attempt <= sharedSetupRetries; attempt++ {
		if err = fn(); err == nil {
			return nil
		}
		fmt.Printf("# %s failed (attempt %d of %d): %s\n", what, attempt, sharedSetupRetries, err)
		if attempt < sharedSetupRetries {
			time.Sleep(sharedSetupRetryDelay)
		}
	}
	return fmt.Errorf("%s failed after %d attempts: %s", what, sharedSetupRetries, err)
}
