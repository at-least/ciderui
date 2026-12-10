---
paths:
  - "components/**"
  - "go/site/**"
  - "go/console/**"
  - "swift/Sources/CiderSite/**"
  - "swift/Sources/CiderConsole/**"
---

# A part: its CSS, its examples, its Go type, its Swift type

Read first: `DESIGN.md`'s "What a component is", rules 1–14, and the decisions the part's files
cite.

One directory per part, `components/<set>/<name>/` (rule 1):

- `<name>.css` — the block `cui-<name>`; what varies is an attribute (rule 2); tokens only
  (rule 7); what is inside sits behind `:where()` (rule 4); hover inside
  `@media (hover: hover)` (rule 5).
- `examples/<id>.html` — the **one copy** of the markup. The Go type's test renders equal to it
  (`example.Check`). To change what a part writes, change the example first.
- `<name>_test.go` (build tag `browser`) — the cases, each naming its source (rule 13), and
  `golden.json` (Chromium's record; the Safari round, decision 66, records golden.safari.json beside
  it, on the host, for every part at once or for the packages named: `CLAUDE.md`'s commands).

## Changing a part, in order

1. The example (or a new one) in the part's `examples` directory.
2. The Go type (`go/site/<name>.go` or `go/console/<part>.go`, without the `console-` prefix), a
   thtml part (decision 72): its fields, its slots typed by what the CSS draws inside, the page's
   element where it decorates one (the fields it writes tagged `thtml:"owns=…"`), its panics
   (`need.Field`, `need.Some`, `need.At`, `need.Unset`). Its test file follows: every
   literal writes every field, the cases render equal to the examples, and each panic's exact
   words are a table row's want, the row named by its input (`panicOf`).
3. The Swift part (`swift/Sources/CiderSite/<Part>.swift` or
   `swift/Sources/CiderConsole/Console<Part>.swift`, named by decision 98): the same markup from the
   same inputs, given in `swift/Tests/CiderSiteTests/SiteExamples.swift` or
   `swift/Tests/CiderConsoleTests/ConsoleExamples.swift`; a `cui-` class or id written only in its
   module's `Kit.swift` (decision 83). `swift test --filter Example`.
4. `go test ./go/<set>`, then the part's browser cases
   (`go run ./scripts/docker go test -count=1 -tags browser ./components/<set>/<name>`).
5. A new example has no record yet: re-record each with `UPDATE_GOLDEN=1` (the part's
   `golden.json` by step 4's command; every picture by `CLAUDE.md`'s command, which leaves the new
   pngs under `test/pictures-changed`; the part's Safari record by
   `go run ./scripts/safari ./components/<set>/<name>`, which records then verifies) and look at the new pngs and at what differs from `golden.json`.
6. `go run ./scripts/gate` and `swift/scripts/gate.sh`, then one commit for the step (rule 14).

## Pitfalls

- Adding a field to a Go struct breaks every consumer's literals at its next bump (`exhaustruct`);
  note it in the commit message (decision 1).
- Prefix an id the kit names by itself with `cui-` (`cui-console-sidebar`); an id derived from the
  page's name or id extends it (`<name>-error`, `<id>-body`).
