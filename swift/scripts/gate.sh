#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
scripts/swift-format.sh lint
swift run --quiet typedhtml-lint Sources Tests
swift build
swift test
scripts/compile-fail.sh
scripts/linux.sh
echo "GATE PASS"
