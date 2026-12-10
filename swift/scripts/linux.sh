#!/usr/bin/env bash
# Linux (decision 15): cross-compiles the library modules for x86_64 and aarch64 with the swift.org toolchain and the
# Static Linux SDK a site deploys with, then runs the whole test suite on Linux in the official image of the same
# Swift, in Docker. TypedHTML's scripts/linux.sh, the same shape, with the two checkouts beside this one: TypedHTML, the
# path dependency, and ciderui, whose examples the tests read (decision 2).
set -euo pipefail
cd "$(dirname "$0")/.."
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
  for product in CiderSite CiderConsole CiderIcons; do
    # Apart from .build, which holds the Xcode toolchain's macOS build.
    "$swift" build --swift-sdk $arch-swift-linux-musl --scratch-path .build/static-linux --product $product --quiet
  done
  echo "linux: CiderSite, CiderConsole and CiderIcons build for $arch-swift-linux-musl"
done
# The checkouts are mounted read-only; this one and TypedHTML's are copied, but their .build, into the container,
# which builds there and is removed. The container's .build is a named volume, kept between runs so the Linux build is
# incremental; `docker volume rm swift-ciderui-linux-build` starts it over.
out=$(docker run --rm -v "$PWD":/src/swift-ciderui:ro -v "$PWD/../swift-typed-html":/src/swift-typed-html:ro \
  -v "$PWD/../ciderui":/work/ciderui:ro -v swift-ciderui-linux-build:/work/swift-ciderui/.build "$image" bash -c '
  set -euo pipefail
  for checkout in swift-ciderui swift-typed-html; do
    mkdir -p /work/$checkout
    tar -C /src/$checkout --exclude=./.build -cf - . | tar -C /work/$checkout -xf -
  done
  cd /work/swift-ciderui
  swift test 2>&1' 2>&1) || {
  grep -vE '^(◇|↳|✔)' <<<"$out" >&2
  echo "linux: swift test failed in $image" >&2
  exit 1
}
tests=$(grep -E '^✔ Test run with [0-9]+ tests' <<<"$out" | awk '{s += $5} END {print s}')
echo "linux: $tests tests passed in $image ($(docker image inspect "$image" --format '{{.Architecture}}'))"
