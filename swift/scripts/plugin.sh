#!/usr/bin/env bash
# Decision 104: a site's target taking CiderLint fails its build on a cui- name and on a theme slot's utility, each
# line naming what to write, and on nothing else. Run by the Swift gate on macOS and by linux.sh in the container.
set -euo pipefail
cd "$(dirname "$0")/../.."
fixture=swift/Tests/LintFixture
if out=$(swift build --package-path $fixture --scratch-path .build/lint-fixture 2>&1); then
  echo "plugin: the fixture built, where its Planted.swift writes a cui- class and a theme slot's utility" >&2
  exit 1
fi
for line in \
  "$fixture/Sources/Site/Planted.swift:2: error: \"cui-btn\": ciderui's class or id, written by its parts alone: use PillButton" \
  "$fixture/Sources/Site/Planted.swift:3: error: \"text-(--cui-c-text)\": a theme slot's utility: write text-body, the sets' name for this color"; do
  grep -qxF "$PWD/$line" <<<"$out" || {
    grep -E 'error|warning' <<<"$out" | cut -c1-400 >&2
    echo "plugin: no line \"$PWD/$line\" in the fixture's build" >&2
    exit 1
  }
done
others=$(grep -F ': error: ' <<<"$out" | grep -vF "$PWD/$fixture/Sources/Site/Planted.swift:" | grep -v '^error: ' || true)
if [ -n "$others" ]; then
  echo "$others" >&2
  echo "plugin: the fixture's build failed on more than Planted.swift's two lines" >&2
  exit 1
fi
echo "plugin: the fixture's build failed on Planted.swift's cui- class and slot utility alone"
