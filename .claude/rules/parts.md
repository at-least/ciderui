---
paths:
  - "components/**"
  - "go/site/**"
  - "go/console/**"
  - "swift/Sources/CiderSite/**"
  - "swift/Sources/CiderConsole/**"
  - "swift/Sources/examples/**"
---

# A part: its CSS, its Swift type, its examples, its Go type

Read first: `DESIGN.md`'s "What a component is", rules 1–14, and the decisions the part's files
cite.

One directory per part, `components/<set>/<name>/` (rule 1):

- `<name>.css` — the block `cui-<name>`; what varies is an attribute (rule 2); tokens only
  (rule 7); what is inside sits behind `:where()` (rule 4); hover inside
  `@media (hover: hover)` (rule 5).
- `examples/<id>.html` — the **one copy** of the markup, written by `swift run examples` from the
  fixtures in `swift/Sources/examples` (decision 78); never edited by hand but the two
  `handWritten` names.
- `<name>.look.ts` — the cases, each check's wants a `record` (apple.com's, `reference/apple.com/records/`, or a
  live TypeScript probe's, `reference/<probe>/records.ts`), an `asc` (App Store Connect's,
  `reference/asc/records/`), a `tb` (its toolkit's tokens, `reference/asc/records/tokens.ts`) or a `kit`
  value with its reason (decision 102). A part not yet ported has `<name>_test.go` (build tag
  `browser`) and `golden.json` (Chromium's record; the Safari round, decision 66, records
  golden.safari.json beside it): porting it writes its look table, compares once what both read, and
  deletes the Go test and its records in the same commit.

## Changing a part, in order

1. The Swift part (`swift/Sources/CiderSite/<Part>.swift` or
   `swift/Sources/CiderConsole/Console<Part>.swift`, named by decision 98), and its fixture in
   `swift/Sources/examples/SiteExamples.swift` or `ConsoleExamples.swift`; a `cui-` class or id
   written only in its module's `Kit.swift` (decision 83). `swift test`.
2. `swift run examples`, and read the diff of the examples it wrote.
3. The Go type, until the Go kit goes (`go/site/<name>.go` or `go/console/<part>.go`, a thtml
   part, decision 72): its test's `example.Check` compares it to the example as the parser reads
   both (decision 79). `go test ./go/<set>`.
4. The part's browser cases: `npm run pw -- components/<set>/<name> --project=chromium` (a Go test's,
   `go run ./scripts/docker go test -count=1 -tags browser ./components/<set>/<name>`). A failure's
   table names the stylesheet to mend, or the want's source when the look moved on purpose.
5. A new or changed example has no record yet: a look table's value is written in it, with its
   reason; a Go test's is re-recorded with `UPDATE_GOLDEN=1` (the part's `golden.json` by step 4's
   command; every picture by `CLAUDE.md`'s command, which leaves the new pngs under
   `test/pictures-changed`; the part's Safari record by
   `go run ./scripts/safari ./components/<set>/<name>`, which records then verifies) and look at
   the new pngs and at what differs from `golden.json`.
6. `go run ./scripts/gate` and `npm run gate`, then one commit for the step (rule 14).

## Pitfalls

- Adding a field to a Go struct breaks every consumer's literals at its next bump (`exhaustruct`);
  note it in the commit message (decision 1).
- Prefix an id the kit names by itself with `cui-` (`cui-console-sidebar`); an id derived from the
  page's name or id extends it (`<name>-error`, `<id>-body`).
