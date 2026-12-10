# Pinned sources

What `swift run generate` reads; nothing is fetched when it runs.

- `lucide/icon-nodes.json`: lucide-static 1.61.0's `icon-nodes.json`, every icon's elements and their attributes in
  Lucide's order, copied 2026-12-10 from the tarball ciderui pins (its `internal/pinned`, at the sha256 in
  `lucide/versions`). `lucide/LICENSE` is the package's (ISC, with Feather's MIT), the same file as ciderui's
  `LICENSE-Lucide`. Each of the package's 2,171 `icons/*.svg` was read the same day: every one's `<svg>` carries
  `viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"
  stroke-linejoin="round"` beside its class, xmlns, width and height, which the generator writes as the one root
  (DESIGN.md decision 12).
