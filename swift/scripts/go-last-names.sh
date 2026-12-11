#!/usr/bin/env bash
# Writes swift/docs/go-last-names.txt: each word of the Go kit as tagged go-last that DESIGN.md's "The Swift kit" or
# swift/docs/comparison.md holds, one a line, which swift/Tests/SourceRulesTests/DocTests.swift reads as the Go names a
# document may cite (decision 100). Run after a document cites a Go name the file lacks; a misspelt name is in no Go and
# stays refused.
set -euo pipefail
cd "$(dirname "$0")/../.."
go=$(mktemp)
trap 'rm -f "$go"' EXIT
git grep -h -oE '[A-Za-z0-9_]+' go-last -- '*.go' | sort -u >"$go"
{ awk '/^## The Swift kit$/ { on = 1; print; next } /^## / { on = 0 } on' DESIGN.md; cat swift/docs/comparison.md; } |
  grep -oE '[A-Za-z0-9_]+' | sort -u | comm -12 "$go" - >swift/docs/go-last-names.txt
echo "go-last-names: $(wc -l <swift/docs/go-last-names.txt | tr -d ' ') names written to swift/docs/go-last-names.txt"
