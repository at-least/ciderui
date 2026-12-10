#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../.."
swift build --product CiderSite >/dev/null
swift build --product CiderIcons >/dev/null
swift build --product CiderConsole >/dev/null
bin=$(swift build --show-bin-path)
modules=$bin/Modules
[ -d "$modules" ] || modules=$bin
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
failures=$(ls swift/Tests/CompileFail/*.swift | xargs -P "$(sysctl -n hw.ncpu)" -I {} bash -c 'check "$1"' _ {})
if [ -n "$failures" ]; then
  echo "$failures" >&2
  exit 1
fi
echo "compile-fail: $(ls swift/Tests/CompileFail/*.swift | wc -l | tr -d ' ') refusals held"
