#!/usr/bin/env bash
# Builds the test binaries a CI runs against a VCFA: the tests of vcfa/ and the acceptance tests of
# internal/acceptance, with the unit and functional tags, so that it can run them without the Go toolchain or
# the sources' dependencies. The unit tests of the other packages need no VCFA, and are not built.
#
# Usage: scripts/build-test-binaries.sh <output directory>
#
# The directory gets vcfa.test and acceptance.test, and manifest.txt, which lists them in the order to run
# them, one per line: <binary><TAB><directory of the package, relative to the repository>.
# Run each binary in its package's directory with VCFA_CONFIG set to the test configuration, as in
#   while IFS=$'\t' read -r binary dir; do (cd "$repo/$dir" && "$out/$binary" -test.timeout 0 -test.v); done < manifest.txt
# vcfa/ goes first: its tests and the acceptance ones use the same vCenter, NSX and Region, so they must run
# one after the other.

set -euo pipefail

if [ $# -ne 1 ]; then
    echo "usage: $0 <output directory>" >&2
    exit 1
fi
out=$(mkdir -p "$1" && cd "$1" && pwd)
cd "$(dirname "$0")/.."
root=$PWD
tags='unit functional'

packages=(./vcfa ./internal/acceptance)

go test -c -tags "$tags" -o "$out/" "${packages[@]}"

: > "$out/manifest.txt"
for package in "${packages[@]}"; do
    printf '%s.test\t%s\n' "$(basename "$package")" "${package#./}" >> "$out/manifest.txt"
done
echo "Built ${#packages[@]} test binaries in $out"
