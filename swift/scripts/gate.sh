#!/usr/bin/env bash
# The Swift kit's gate, apart from the Go one.
set -euo pipefail
cd "$(dirname "$0")/../.."
started=$SECONDS
swift/scripts/swift-format.sh lint
swift build --build-tests
swift test --skip-build
swift/scripts/compile-fail.sh
echo "swift gate: host checks passed in $((SECONDS - started))s"
swift/scripts/linux.sh
echo "GATE PASS in $((SECONDS - started))s"
