#!/usr/bin/env bash
# The gate: run before each commit; it prints GATE PASS. The tests read ciderui's checkout beside this one (decision 2).
set -euo pipefail
cd "$(dirname "$0")/.."
scripts/swift-format.sh lint
# TypedHTML's body size rule (its decision 40): at most 100 elements built in one body, the parts' and the tests' alike.
swift run --quiet typedhtml-lint Sources Tests
swift build
swift test
scripts/compile-fail.sh
scripts/linux.sh
echo "GATE PASS"
