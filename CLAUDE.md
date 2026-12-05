# ciderui

Every file but `README.md` is written for agents. Put decisions in `DESIGN.md` and values in their
own files, not here.

## Read first

- `DESIGN.md` — what is decided, and why. Rules 1–14 bind every part. Decisions are numbered and
  cited across the repository; a new one takes the next number.
- `.claude/rules/` — loads when its paths are touched: `parts.md` (a part, its CSS, its examples,
  its Go type).

## Where things are

| Path | Holds |
| --- | --- |
| `components/<set>/<name>/` | A part: its stylesheet, its `examples` directory (the one copy of its markup), its browser test and `golden.json` (Chromium's record; the Safari round writes golden.safari.json beside it) |
| `go/site/`, `go/console/` | The Go types that write the parts' markup, with gomponents |
| `zola/` | The Zola theme |
| `acceptance/` | Boundary tests importing only public entry points and gomponents |
| `internal/pinned/` | Every tool at one version and checksum: Tailwind, Zola, Node, jsdom, axe, lucide |
| `internal/kit/` | The repository's layout and the stylesheets' build |
| `internal/harness/`, `internal/browser/` | What runs a part's cases (`harness.Run`) and the Chromium pages under it and under the suites; `internal/browser/`'s own browser-tagged test runs in the gate's browser half |
| `test/` | The browser suite (pictures, rules, surfaces, settings, tokens, touch, type), the kit's own tests (`assets`, `page`), the host's axe, the probes, the image's Dockerfile |
| `reference/` | What was measured, each value with its probe, page, browser and date |
| `scripts/` | `gate`, `docker`, `safari`, `build-lucide`, `fetch` |

## Commands

- `go run ./scripts/gate` — the gate: host-only checks first, then the browser half in one Docker
  image. Run once before a commit. The first run fetches the pinned tools into the user's cache.
- Iterate narrow before running the gate: `go test ./go/console`, and for a part's browser cases
  `go run ./scripts/docker go test -count=1 -tags browser ./components/<set>/<name>`.
- `UPDATE_GOLDEN=1 go run ./scripts/docker go test -count=1 -tags browser ./test/pictures`
  re-records the pictures. That run, like a failed one, leaves each picture unlike the old record under
  `test/pictures-changed` (untracked) and says how many: look at them before keeping the record.
- `go run ./scripts/docker go test -count=1 -tags browser ./test/probes` — re-measures apple.com's
  pages with `reference/`'s probes, apart from the gate. Its failure is a drift, not a failing
  commit (decision 64).
- `go run ./scripts/safari [<package>...]` — the parts' cases in Safari, on this Mac's host, once at
  integration on `main`; with packages named, those alone. Its failure stops the work as the gate's
  does (decision 66); the screen must be unlocked and shown. A new case or part has no Safari record
  yet: `UPDATE_GOLDEN=1 go run ./scripts/safari ./components/<set>/<name>` records its package, then
  verifies it, in the one run; look at what differs from `golden.json` before keeping it. With no
  package the round is every part's.

## What the gate refuses

- A comment whose first line carries no `@invariant:`, `@trap:` or `@external:` tag
  (`comments_test.go`: `.go`, `.css`, `.js`, `Dockerfile`).
- A literal of a kit type that leaves a field out (`ciderui check`).
- A statement in `go/site` or `go/console` that no test runs.
- A stale backticked path, `decision`/`rule` citation, or `cui-*` class in docs (`pointers_test.go`).
- A picture or a golden value that differs from its record.
- A part with no golden.safari.json beside its `golden.json`, or a Safari key `golden.json` lacks
  (`records_test.go`).

## Working here

- Pin wanted behavior with a test named for it; do not record dated user quotes as authority. Keep
  taste, look and architecture in `DESIGN.md`.
- A measured number names its source (`reference/`). A number nobody measured is a guess, and
  says so.
- Parallel agents get a worktree each (`git worktree add --detach <dir> main`). Let them iterate
  with the host-only checks and run the full gate once, at integration: the browser half contends
  for one Docker. Remove a worktree only after its commits are on `main`.
- Trace an intermittent browser test failure to its root cause; do not rerun until it passes.
- `go/internal/…` is importable only from under `go/`. `zola/` and the root's tests use
  `internal/…`.
- Pin external tools in `internal/pinned/` (decision 53); do not add package.json or `node_modules`.
