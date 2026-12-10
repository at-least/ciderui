# swift-ciderui

Decisions and their reasons are in `DESIGN.md` (numbered and cited; a new one takes the next number);
`docs/comparison.md` holds each Go check of ciderui's parts and what the Swift part does with it. Every file but
`README.md` is written for agents.

## Commands

- `scripts/gate.sh` — the gate; it prints `GATE PASS`. Run once before a commit. The tests read the `ciderui` and
  `swift-typed-html` checkouts beside this one (DESIGN.md decisions 1 and 2).
- `scripts/swift-format.sh format` — formats every non-generated Swift file; `lint` is the gate's.
- `swift run generate` — rewrites `Sources/CiderIcons/Lucide.generated.swift` from `spec/lucide/` (never edited by
  hand; `CiderIconsTests` fails when it is stale).
- `scripts/linux.sh` — the library cross-compiled with the Static Linux SDK, then the tests in Docker's `swift:6.4.2`
  (decision 15); it needs the swift.org toolchain and the SDK it names, and Docker running.
- `scripts/compile-fail.sh` — the refusals: each `Tests/CompileFail/*.swift` must fail with an error holding the text
  its first line names. A new refusal is added there before the code that makes it.

## Working here

- A part's markup is ciderui's example (`../ciderui/components/<set>/<name>/examples/<id>.html`): a change of markup
  starts in ciderui, and a part here follows it, its inputs in `Tests/CiderSiteTests/SiteExamples.swift` or
  `Tests/CiderConsoleTests/ConsoleExamples.swift`.
- A `cui-` class or id is written only in a module's `Kit.swift` (decision 7).
