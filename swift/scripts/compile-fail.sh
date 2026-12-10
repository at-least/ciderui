#!/usr/bin/env bash
# Each Tests/CompileFail/*.swift must fail to typecheck against the built library modules with an error holding the
# text its first line names (`// error: <text>`): what a part refuses at compile time is its product (docs/comparison.md
# lists each Go runtime check it holds), so a refusal that goes away is a failure. TypedHTML's scripts/compile-fail.sh,
# the same shape.
set -euo pipefail
cd "$(dirname "$0")/.."
swift build --product CiderSite >/dev/null
swift build --product CiderIcons >/dev/null
swift build --product CiderConsole >/dev/null
bin=$(swift build --show-bin-path)
modules=$bin/Modules
[ -d "$modules" ] || modules=$bin
# One snippet: prints why it fails the check, if it does. The snippets are independent, so they run in parallel.
check() {
  snippet=$1
  want=$(head -n 1 "$snippet" | sed -n 's|^// error: ||p')
  if [ -z "$want" ]; then echo "$snippet: first line is not // error: <text>"; return; fi
  if got=$(xcrun swiftc -swift-version 6 -typecheck -I "$modules" "$snippet" 2>&1); then
    echo "$snippet: compiled, want error: $want"
  elif ! grep 'error: ' <<<"$got" | grep -qF -- "$want"; then
    echo "$snippet: want error: $want; got:"
    grep 'error:' <<<"$got" | sort -u
  fi
}
export -f check
export modules
failures=$(ls Tests/CompileFail/*.swift | xargs -P "$(sysctl -n hw.ncpu)" -I {} bash -c 'check "$1"' _ {})
if [ -n "$failures" ]; then
  echo "$failures" >&2
  exit 1
fi
echo "compile-fail: $(ls Tests/CompileFail/*.swift | wc -l | tr -d ' ') refusals held"
