#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../.."
swift_version=6.4.2
toolchain=~/Library/Developer/Toolchains/swift-$swift_version-RELEASE.xctoolchain
sdk=swift-$swift_version-RELEASE_static-linux-0.1.0
image=swift:$swift_version
swift=$toolchain/usr/bin/swift
[ -x "$swift" ] || {
  echo "linux: missing the swift.org toolchain $swift_version at $toolchain: install it from https://www.swift.org/install/macos/" >&2
  exit 1
}
grep -qx "$sdk" <<<"$("$swift" sdk list)" || {
  echo "linux: missing the Static Linux SDK $sdk: install it with $swift sdk install, as https://www.swift.org/documentation/articles/static-linux-getting-started.html says" >&2
  exit 1
}
for arch in x86_64 aarch64; do
  for product in CiderSite CiderConsole CiderIcons CiderFonts; do
    # Apart from .build, which holds the Xcode toolchain's macOS build.
    "$swift" build --swift-sdk $arch-swift-linux-musl --scratch-path .build/static-linux --product $product --quiet
  done
  echo "linux: CiderSite, CiderConsole, CiderIcons and CiderFonts build for $arch-swift-linux-musl"
done
[ -f node_modules/lucide-static/icon-nodes.json ] || {
  echo "linux: node_modules/lucide-static is not installed, which the tests read: run npm ci" >&2
  exit 1
}
# The container's .build is a named volume, so the Linux build is incremental; one per checkout, so two worktrees'
# runs do not build into one.
volume=ciderui-swift-linux-$(printf %s "$PWD" | shasum | cut -c1-12)
out=$(docker run --rm -v "$PWD":/src/ciderui:ro -v "$PWD/../swift-typed-html":/src/swift-typed-html:ro \
  -v "$volume":/work/ciderui/.build "$image" bash -c '
  set -euo pipefail
  mkdir -p /work/ciderui /work/swift-typed-html
  tar -C /src/ciderui --exclude=./.build --exclude=./.git --exclude=./.claude/worktrees --exclude=./node_modules -cf - . | tar -C /work/ciderui -xf -
  # Lucide, from npm (decision 88): the one package the Swift tests read.
  mkdir -p /work/ciderui/node_modules/lucide-static
  cp /src/ciderui/node_modules/lucide-static/package.json /src/ciderui/node_modules/lucide-static/icon-nodes.json /work/ciderui/node_modules/lucide-static/
  # The container holds no GitHub key: TypedHTML resolves from the checkout beside this one, its .git and tags included,
  # at the version Package.resolved pins; not its agents'"'"' worktrees (.claude), whose builds change as they are read.
  tar -C /src/swift-typed-html --exclude=./.build --exclude=./.claude -cf - . | tar -C /work/swift-typed-html -xf -
  git config --global --add safe.directory "*"
  # The shared configuration, so the lint fixture'"'"'s package resolves through it too.
  mkdir -p ~/.swiftpm/configuration
  echo '"'"'{"object":[{"mirror":"/work/swift-typed-html","original":"git@github.com:newlix/swift-typed-html.git"}],"version":1}'"'"' >~/.swiftpm/configuration/mirrors.json
  cd /work/ciderui
  swift test 2>&1
  swift/scripts/plugin.sh 2>&1' 2>&1) || {
  grep -vE '^(◇|↳|✔)' <<<"$out" >&2
  echo "linux: swift test or the plugin failed in $image" >&2
  exit 1
}
tests=$(grep -E '^✔ Test run with [0-9]+ tests' <<<"$out" | awk '{s += $5} END {print s}')
echo "linux: $tests tests passed in $image ($(docker image inspect "$image" --format '{{.Architecture}}'))"
grep -E '^plugin: ' <<<"$out" | sed 's/^/linux: /'
