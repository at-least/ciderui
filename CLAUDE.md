# ciderui

Decisions and their reasons are in `DESIGN.md` (numbered and cited across the repository; a new one
takes the next number); `.claude/rules/` loads when its paths are touched. Every file but `README.md`
is written for agents.

## Commands

- `go run ./scripts/gate` — the gate: host-only checks, then the browser half in one Docker image.
  Run once before a commit. The host half needs the network: the pinned tools on a first run,
  `govulncheck` on every run. Iterate narrow before it: `go test ./go/console`.
- `npm run pictures [-- <base>]` — every example's picture at the base (`origin/main`) and at
  HEAD, each from its commit, compared pixel for pixel: run at integration before a push that
  changes CSS or examples; it fails unless HEAD's message has `Pictures-changed:` lines naming
  exactly the pictures changed (it prints the line to write), and names the directory of each
  changed picture's before, after and diff: look at them.
- `npm run gate` — the TypeScript half's gate (decision 102): tsc, eslint, prettier, `dist/`
  (`npm run dist`, Tailwind), the harness's and the probes' unit tests (`test/`, `reference/`),
  `npm audit` (it needs the network), `swift/scripts/gate.sh`, then every look table and sweep in Playwright's image,
  Chromium and WebKit. Run once before a commit, beside the Go gate until Go goes. `npm install`
  first in a new checkout. Iterate narrow: `npm run pw -- components/<set>/<name> --project=chromium`
  or a sweep's `npm run pw -- test/<sweep> --project=chromium`, seconds, in a container kept for the
  checkout; `CIDERUI_FIREFOX=1` adds Firefox, at integration.
- `npm run safari -- [--ios] [<part>...]` — the look tables in real Safari on this Mac's host, or with
  `--ios` on the iOS simulator's iPhone (the checkout's own device), at integration on `main`. The
  screen must be unlocked and shown; the run waits on the macOS UI tests' lock
  (`~/Library/Caches/macos-ui-tests.lock`), sets the Mac's appearance light and gives it back.
- `npm run slots` — writes CiderLint's table of each theme slot's utility (decision 104) after a
  change to theme.css or a set's slots; `test/stylesheets/` fails until it is run.
- `node reference/apple.com/probe.ts <page>` — apple.com's page read live, run by hand in the image
  `scripts/pw.ts` names (its header's command): writes `reference/apple.com/records/<page>.ts`, the
  probes the look tables and the sweeps (`record(...)` calls of a page imported from there) read.
  A reader naming a probe no record holds fails `reference/apple.com/apple.test.ts` and tsc: run
  the page again, or write the value `kit(reason)`.
- `node reference/asc/probe.ts --login | --run <spec>` — App Store Connect, read live in the owner's
  signed-in Chrome, run by hand: writes `reference/asc/records/` (the probes of `asc(...)` calls and
  the tokens a reader of `tokens.ts` names) once what the page handed back passes its check.
- `node reference/tracking/probe.ts derive|tables|analyze|run` — the tracking probe
  (`reference/tracking/MEASURED.md`): `derive` writes `reference/tracking/table.ts` from its results.
- `swift/scripts/gate.sh` — the Swift kit's gate, run by `npm run gate` and alone from any directory;
  it prints `GATE PASS`.
- The Swift kit (`swift/`, its `Package.swift` at the root; TypedHTML by URL and version, its checkout
  beside this one, `../swift-typed-html`, read by the Linux step): `swift build`, `swift test` (iterate with `--filter`);
  `swift/scripts/swift-format.sh format|lint`; `swift/scripts/compile-fail.sh`, the refusals, each
  `swift/Tests/CompileFail/*.swift` failing with the error its first line names (a new refusal is
  added before the code that makes it); `swift/scripts/linux.sh`, the products cross-compiled with
  the Static Linux SDK and the tests in Docker's `swift:6.4.2` (decision 91: the swift.org toolchain
  and the SDK it names); `swift run generate` rewrites
  `swift/Sources/CiderIcons/Lucide.generated.swift` from `swift/spec/lucide/` and
  `swift/Sources/*/*Stylesheet.generated.swift` from `dist/` and
  `swift/Sources/CiderFonts/Font.generated.swift` from `fonts/` (never edited by hand): after a
  change of the look, the Go gate (which writes `dist/`), then `swift run generate`, then the
  Swift gate. `swift run examples` writes every `components/*/*/examples/*.html` from
  `swift/Sources/examples` (decision 78): after a change of a part's markup, before the browser
  cases.
- `go run ./scripts/docker go test -count=1 -tags browser ./test/probes` — runs `reference/`'s nine
  local-page probes again in the image; a failure is a claim about its Chromium that no longer
  holds, not a failing commit (decision 64). The probes that read a live site are run by hand.

## Working here

- An intermittent browser test failure is traced to its root cause; never rerun until it passes.
- Parallel agents get a worktree each (`git worktree add --detach ../ciderui-<task> main`: beside
  this checkout, as the Linux step reads TypedHTML at `../swift-typed-html`) and iterate
  host-only; the full gate runs once, at integration, because the browser half contends for one
  Docker. Remove a worktree only after its commits are on `main`.
- `go/internal/…` is importable only from under `go/`.
- A measured number names its source (`reference/`); a guess says so.
