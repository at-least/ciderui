# ciderui

Decisions and their reasons are in `DESIGN.md` (numbered and cited across the repository; a new one
takes the next number); `.claude/rules/` loads when its paths are touched. Every file but `README.md`
is written for agents.

## Commands

- `go run ./scripts/gate` — the gate: host-only checks, then the browser half in one Docker image.
  Run once before a commit; the first run fetches the pinned tools into the user's cache. Iterate
  narrow before it: `go test ./go/console`, or a part's browser cases
  `go run ./scripts/docker go test -count=1 -tags browser ./components/<set>/<name>`.
- `UPDATE_GOLDEN=1` re-records: the pictures by that docker command on `./test/pictures` (each
  picture unlike its record is left under `test/pictures-changed`, untracked: look before keeping),
  a part's Safari record by `go run ./scripts/safari ./components/<set>/<name>`.
- `go run ./scripts/safari [<package>...]` — the parts' cases in Safari, on this Mac's host, once at
  integration on `main`. The screen must be unlocked and shown.
- `go run ./scripts/docker go test -count=1 -tags browser ./test/probes` — re-measures apple.com's
  pages; its failure is a drift, not a failing commit (decision 64).

## Working here

- An intermittent browser test failure is traced to its root cause; never rerun until it passes.
- Parallel agents get a worktree each (`git worktree add --detach <dir> main`) and iterate
  host-only; the full gate runs once, at integration, because the browser half contends for one
  Docker. Remove a worktree only after its commits are on `main`.
- `go/internal/…` is importable only from under `go/`.
- A measured number names its source (`reference/`); a guess says so.
