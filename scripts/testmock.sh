#!/usr/bin/env bash
# © Broadcom. All Rights Reserved.
# The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
# SPDX-License-Identifier: MPL-2.0

# Runs the fake-backed tests (build tag "mock") twice: once with Terraform, which
# terraform-plugin-testing downloads and verifies, and once with OpenTofu, which it cannot
# download. They need no VCF Automation endpoint and no credentials.
#
#   TF_ACC_TERRAFORM_VERSION  Terraform version to download (default below)
#   TOFU                      OpenTofu binary (default: tofu on PATH)
#   TEST                      packages (default: ./internal/...)
#   TESTARGS                  extra go test arguments, such as -run
set -euo pipefail

terraform_version="${TF_ACC_TERRAFORM_VERSION:-1.17.3}"
tofu="${TOFU:-$(command -v tofu || true)}"
packages="${TEST:-./internal/...}"

if [[ -z "$tofu" ]]; then
  echo "testmock: OpenTofu not found; install it or set TOFU to its path" >&2
  exit 1
fi

report_dir="$(mktemp -d)"
trap 'rm -rf "$report_dir"' EXIT
export FAKEVCFA_REPORT_DIR="$report_dir"

echo "==> Fake-backed tests with Terraform ${terraform_version}"
env -u TF_ACC_TERRAFORM_PATH TF_ACC=1 TF_ACC_TERRAFORM_VERSION="$terraform_version" \
  go test -tags mock -count=1 ${TESTARGS:-} $packages

echo "==> Fake-backed tests with OpenTofu $("$tofu" version | head -n 1)"
env -u TF_ACC_TERRAFORM_VERSION TF_ACC=1 TF_ACC_TERRAFORM_PATH="$tofu" \
  go test -tags mock -count=1 ${TESTARGS:-} $packages

echo "==> Proposed Fake VCFA behaviours this run relied on (unconfirmed against VCF Automation)"
relied="$(cat "$report_dir"/*.txt 2>/dev/null | grep '^  ' | sort -u || true)"
if [[ -z "$relied" ]]; then
  echo "none"
else
  echo "$relied"
fi
