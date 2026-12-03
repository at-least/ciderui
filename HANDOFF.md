# Handoff: ciderui moves to the mini

For the agent on the mini. Delete this file in the commit that finishes the move; what lasts goes
to `DESIGN.md` (the next decision number), `README.md` and `CLAUDE.md`.

## Decided

- ciderui is developed, gated and probed on one machine, the mini: editing, the browser half of
  the gate in Docker there, and the Safari and iOS probes.
- One architecture for the records. The browser image becomes linux/arm64 and lab stops running
  the gate. No second set of pictures for amd64.
- Chromium and Safari are both tested. The browser half, in Chromium, stays the gate of every
  commit.

## State at handoff

- lab's checkout is at the commit that adds this file; the gate ran on it there, on amd64, before
  the commit. lab makes no further ciderui commit: from here the mini's checkout is the one that
  moves.
- The mini's checkout has `origin` set to lab's checkout over ssh. `git pull --ff-only` brings it
  here. GitHub's `main` is far behind and the repository is public: push there only when the
  owner asks.
- The mini has Go 1.27.4 and tart with no VM. Read on 2026-12-03: the Docker CLI and colima are
  installed, with a stopped `default` profile (aarch64, 2 CPUs, 2 GiB); no daemon runs.
- An agent's memory of this project on the mini is older than 2026-11-20. Check a note against
  the tree before relying on it.
- The consumers' checkouts are on lab. A scan of their code (decisions 51, 55 and 56 made such
  scans) reads them there over ssh.

## Ask the owner before acting

1. The global instructions on the mini may still say no Docker on the Macs, no VMs, and
   everything but Swift on lab. The owner chose this move knowing it crosses them. Those files
   are the owner's to change: have them changed or confirmed before step 1 (Docker, and this
   project on the mini) and before step 3 (a VM).
2. Whether colima is the Docker to use, and with how much memory and how many CPUs: the stopped
   profile's 2 GiB is small for Chromium and a Go build.
3. Why Docker left the Macs on 2026-11-20. If that reason still holds, stop and say so.
4. Whether a failing Safari round stops the work as a failing gate does. Recommended: it does,
   since a failure that stops nothing is recorded and not fixed.
5. Whether the Safari probes and the Safari round run on the mini's host or in a tart VM.

## Steps

Each step ends with `go run ./scripts/gate` exiting 0 and a commit. Do not start the next one
before that. A document line a step makes false is corrected in that step's commit.

### 1. The gate on the mini, on arm64

- Start Docker (questions 1 to 3).
- `test/Dockerfile`: Go's tarball becomes linux-arm64. Commit 662b68c holds that line with the
  checksum for Go 1.27.4. The base image's digest is an index holding both linux/amd64 and
  linux/arm64, so it stays. The comment above the tarball line says amd64 and lab.
- `internal/pinned/pinned.go`: Tailwind and Zola need a linux/arm64 entry. Commit 82460b8 removed
  both, with their checksums, at the versions pinned today. Node needs none: only a host test
  uses it, and darwin/arm64 is pinned. Keep the linux/amd64 entries: the consumers build their
  stylesheets on lab.
- `internal/pinned/pinned_test.go`: `TestUnsupportedPlatform` lists linux/arm64 as unpinned and
  fails once the entries exist.
- `README.md` says the image is amd64 on lab's Docker.
- Re-record the pictures (`CLAUDE.md` has the command). Commits 662b68c (to arm64) and 82460b8
  (back to amd64) are this switch made twice: each touched `README.md`,
  `internal/pinned/pinned.go`, `test/Dockerfile` and `test/pictures.json`, and no `golden.json`.
  662b68c moved 62 pictures. A picture whose hash today equals its hash before 662b68c should
  return to 662b68c's hash byte for byte. Look at every other picture that changes, and at the
  ones drawn since 82460b8, before keeping its record.
- A `golden.json` value that differs on arm64 is not expected. Trace it; do not re-record it.

### 2. The probes on the mini

- `go run ./scripts/probe` passes, or fails only as a drift (decision 64).
- The Safari probes of `internal/probe` run on the mini without the hop of the air runner (removed)
  (question 5). The iOS probes never took that hop. That command also holds the lock that keeps
  two runs from one Safari; agents share the mini's host, so the lock moves with the probes.
  `DESIGN.md` names that Mac and that command where it says how Safari is measured.
- `reference/chrome.Dockerfile` installs Google Chrome in the image. Whether Chrome has a
  linux/arm64 build is unverified; if it has none, that probe runs in Chrome on the mini's host.

### 3. A Safari round of the component cases

A proposal the owner has seen and not confirmed in detail. Settle questions 1, 4 and 5, then
write the design as a decision before building it.

- The cases of the parts run in Safari through `internal/probe`'s `Page`, with records of their
  own beside the Chromium ones. Values only, no pictures.
- Out of Safari's reach and left to Chromium: emulated touch, forced colors (WebKit has none),
  reduced motion, request interception, anything through a CDP session.
- If in a tart VM: its macOS and Safari versions are pinned in `internal/pinned/`, so a system
  update does not move a record and a version change is a deliberate re-record.
- A separate command, run once at integration on `main`, not in every worktree's gate.
- Start with one part end to end and measure a round's time before spreading it.

Unverified, check before relying on any of them:

- that a host runs at most two macOS VMs at once;
- tart's license terms for this use;
- that a macOS image at the version wanted exists, or one must be built from an IPSW;
- that a VM's Safari reads the same values as Safari on hardware (`DESIGN.md` records
  `reference/console/` read both in a VM and on a Mac: start there);
- how many golden values differ between Safari with the system font and Chromium with Inter.

### 4. Close

- `DESIGN.md`: a decision for the move and one for the Safari round.
- The mini's `origin` points at lab's checkout. Point it elsewhere before that checkout is
  retired, and tell the owner lab's can go.
- Delete this file.

## Considered and not taken

- go-rod/rod in place of playwright-go: it drives Chromium alone, the Firefox probes keep
  Playwright, and its latest release is v0.116.2 of 2024-07 (the module proxy, 2026-12-03).
- Safari through safaridriver on the host as the gate: one session at a time, no headless mode,
  and no media emulation.
- The browser half on lab with Safari on the mini: two machines and an ssh hop for one tree.
