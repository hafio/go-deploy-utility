# Plan X: the golden diff, the catalogue gate and the watch loop's usage error

Approved by the owner 2026-12-10, with the answers below, and built the same day. Drafted for
road piece 6 of [2026-12-06-plan-t-clients.md](2026-12-06-plan-t-clients.md) ("Road to the
breaking tag"). It adds two packages, changes one rule of the watch loop, and changes no tool
and no tag.

Checked against the decisions (docs/todo.md items 5, 8 and 13, "gdu 5", "gdu 8", "gdu 13"),
the tools' code (A, branch `adopt/go-deploy-utility`: the three `lineDiff` copies,
`cmd/solmq-conn-util/testcatalog_test.go`, `watchStatus` in `cmd/solmq-conn-util/status.go`;
B, `main`: the two `firstDiff` copies, `docs/test.md`, `internal/cli/watch.go`), read
2026-12-10, and M's `paritydoc`, `watch`, `exitcode` and `docs/test.md`. Nothing was run on a
terminal or a cluster.

## Decided before this plan

- 2026-11-13 (gdu 5): one diff function in a test-support package beside `artifacttest` and
  `noticetest`; both tools replace their copies in the same step.
- 2026-11-13 (gdu 8): the catalogue gate compares names. It collects `func Test` names from a
  module and compares them with the first column of the catalogue. M and both tools run it.
- 2026-11-13 and 2026-11-14 (gdu 13): the loop asks `exitcode.IsUsage` itself. A refresh error
  that is a usage error ends the loop and is returned; every other error is retried. B also
  checks `--pod` before its loop starts.

## Owner's answers (2026-12-10)

- **A. The diff's output:** the first differing line with the three lines before it.
- **B. `paritydoc`:** keeps its own message and does not use the shared function.
- **C. What the gate holds the catalogue to:** names and totals. The summary sentence and the
  per-package table that M and B have are checked against the tree. A's snapshot line becomes
  that summary at adoption, A's own three-totals test goes, and A's "case rows" count is no
  longer gated.
- **D. A usage error under a watch:** nothing is drawn. The error is returned and the tool
  prints it as it does without `--watch`.
- **E. The names:** `goldentest` for the diff, `cataloguetest` for the gate.

## Found in the tools (corrects the record)

- docs/todo.md item 13 says B "checks `--pod` before the loop starts". That is decided and not
  done: B parses `--pod` inside each refresh, on Kubernetes only. It stays an adoption line.
- Neither tool calls `watch.Loop`. Each calls `watch.LoopFrames` once.
- A's usage errors that reach the loop are the three "no kubernetes, docker or podman section
  in env.yaml" refusals, under mismatched target flags.
- No test in A or B feeds a usage error into its watch, so no tool test changes result.
- A's three `lineDiff` copies do not print alike: the copy in `internal/gen` quotes by hand
  and escapes nothing.
- Both tools' copies miss texts that differ only in the final newline.
- B's catalogue has two rows that hold two names in one cell.
- Names repeat across packages: 50 in M, 5 in B, 1 in A.
- B's summary counts `TestMain` among its 1670 test functions.

## X files and names

Two new packages at the module root, standard library only, imported by no other package of M.

| Name | Signature | Use |
| --- | --- | --- |
| `goldentest.Diff` | `(got, want string) string` | where two texts first part, or "" when equal |
| `cataloguetest.Options` | `struct{ Doc string; Skip []string }` | the catalogue's path and the directories left out |
| `cataloguetest.Check` | `(root string, o Options) error` | the catalogue against the test functions under root |
| `cataloguetest.Assert` | `(t testing.TB, root string, o Options)` | `Check` reported through `t` |

Files: `goldentest/goldentest.go`, `goldentest/goldentest_test.go`,
`cataloguetest/cataloguetest.go`, `cataloguetest/cataloguetest_test.go`. Changed:
`watch/watch.go`, `watch/watch_test.go`, and the root `docs_test.go`, which gains M's own
catalogue test.

## Settled at drafting (build notes, no owner decision)

### `goldentest`

1. `Diff` takes strings. B's three call sites convert their byte slices. No generic form: M
   has none today.
2. The order is got, then want, and the labels are `got:` and `want:`. Each tool's message
   already names the stale file and how to regenerate it. No label option.
3. A text is split on `\n`. A final newline ends the last line and adds no empty one. A
   carriage return is kept and shows in the quoting.
4. Every line is printed with `%q`. No line is clipped: the difference may be past any limit.
5. Two lines differ at line N (counted from 1): the header, up to three lines before N, each
   with its number, then the two lines.

   ```
   first difference at line 12:
          9  "    image: broker"
         10  "    ports:"
         11  "      - 8080:8080"
     got:    "      - 55555:55555"
     want:   "      - 55554:55555"
   ```

6. One text ends first: the header reads `first difference at line N: got has no line N` (or
   `want has no line N`), then the context, then the one line that exists. An empty text is
   the same case with N = 1.
7. Only the final newline differs: one line that says which text ends with a newline and which
   does not.
8. The report has no trailing newline; the call sites end their message with it.
9. No `Assert` form and no `testing` import: every call site in both tools sets the diff
   inside its own message.
10. No update flag and no golden reading: each tool's test owns its flag and its files.

### `cataloguetest`

11. The signatures follow `noticetest.CheckDocs` and `AssertDocs`: the root is an argument.
    `Options.Doc` is relative to the root and `""` means `docs/test.md`.
12. The core works on an `fs.FS` (`os.DirFS(root)` in `Check`), so the tests build trees in
    memory and reach every error branch.
13. The root must hold a `go.mod`. One that does not is refused at once: it is the wrong
    directory.
14. What is walked is what `go test ./...` at the root sees: not `testdata`, not `vendor`, not
    a directory whose name starts with `.` or `_`, not a directory below the root that holds
    its own `go.mod` (M keeps `graphify-out` and `docs/review` out this way), and not a
    directory named in `Options.Skip` (slash-separated, relative to the root). A `Skip` entry
    that does not exist is not an error: B's is an untracked scratch directory.
15. Every `_test.go` file is read whatever its build constraint, with `go/parser`. A file that
    does not parse fails the check and is named.
16. A test function is what the go tool takes as one: a top-level function with no receiver
    and no type parameter, named `Test` followed by nothing or by a character that is not a
    lower-case letter, with one parameter of type `*T` or `*<package>.T` and no result.
    `TestMain` takes `*testing.M` and is not a test.
17. The catalogue is read as text. A carriage return at the end of a line is dropped. A table
    is a run of lines that start with `|`. A header row is a row directly above a separator
    row and is never read as a name.
18. A listed name is the first cell of a body row: one test name, with or without one pair of
    backticks. A first cell that starts with a test name and holds more is refused with its
    line number. Any other first cell is not a test row.
19. The name rule: for each name, the number of functions that carry it equals the number of
    tables that list it. This reads all three layouts as they stand (A repeats a name down
    one table, once per case), and it catches a twin removed from one package.
20. The totals rule, from the first match of `<F> test files, <N> test functions` and the
    first table whose header is `Package`, `Files`, `Tests`:
    - F is the number of `_test.go` files walked and N the number of test functions.
    - Each row's first cell names a directory: backticks dropped, the first word taken, `root`
      for the root itself. Its two numbers are that directory's files and tests.
    - Every directory with a `_test.go` file has one row, and no row names another.
    - The `Total` row holds F and N. Bold marks around a cell are dropped.
    - A catalogue without the sentence or the table is a finding that says what to add.
21. Every finding is collected, sorted and returned in one error, one per line, each saying
    what to do. Paths are slash-separated and relative to the root. `Assert` calls `t.Helper`
    and reports the error once.
22. A finding names the directories of a repeated name, and the catalogue line of a row.
23. M's own test: `TestTheCatalogueMatchesTheTests` in `docs_test.go` calls
    `cataloguetest.Assert(t, ".", cataloguetest.Options{})`.

### `watch`

24. `loop` returns a pass error for which `exitcode.IsUsage` is true, unchanged, after the
    check for a done context. An error returned once the context is done still ends the loop
    with nil, usage error or not: Ctrl-C wins.
25. `LoopFrames` makes the same check before it writes the header and the frame, so a usage
    error draws nothing and the last complete frame stays (answer D). What the failing refresh
    had written to its frame is dropped.
26. `Loop` writes its header before the refresh runs, so that header is already out when the
    error is returned. Neither tool calls `Loop`.
27. `Warn` is not called for a usage error, and the loop does not sleep after it.
28. `watch` gains one import, `exitcode`, which imports only the standard library.
29. The parity body's rule 13 is not edited in this step. Both tools carry the body unchanged
    and their gate would fail under `go.work`, so the wording goes on the parity edit list
    (road piece 10), as rule 9 did: "A failed refresh is reported and retried, unless it is a
    usage error, which ends the loop with that error."

## X tests

All new.

- `goldentest`: equal texts; a difference at line 1, 2, 3 and 12 (none, one, two and three
  context lines); got ends first; want ends first; an empty got and an empty want; the final
  newline only, each way; a tab, a trailing space and a carriage return shown by the quoting;
  a long line printed whole; no trailing newline in the report.
- `cataloguetest`, on trees in memory:
  - a matching tree in each of the three layouts (M's, B's, A's);
  - a test with no row; a row with no test; a renamed test; a twin removed from one package;
    a name listed in more tables than functions carry it;
  - two names in one cell; a header cell `Test`; a name without backticks;
  - what is not a test: `TestMain`, a method, a wrong signature, a lower-case `Testfoo`, a
    function with a type parameter; a build-constrained file counted;
  - what is not walked: `testdata`, `vendor`, a dot and an underscore directory, a nested
    module, a `Skip` entry, a `Skip` entry that does not exist;
  - the refusals: a root without `go.mod`, a missing catalogue, a file that does not parse, a
    read that fails;
  - the totals: a wrong file count and a wrong function count in the sentence; no sentence;
    no table; a wrong row; a missing row; a row for a directory without tests; a repeated
    row; a wrong and a missing `Total` row; bold numbers; the `root` row;
  - a catalogue with CRLF line ends; several findings returned together and in order;
  - `Check` on a real directory, and `Assert` through a recording `testing.TB` (the pattern
    of `noticetest`'s own tests).
- `watch`: a usage error ends `Loop` after one pass and is returned unchanged, with no `Warn`
  and no sleep; a wrapped usage error does the same; `LoopFrames` writes nothing for it and
  an earlier frame is not written again; a usage error returned after the context is done
  ends both forms with nil; a plain error is still retried (the existing tests).
- Root: `TestTheCatalogueMatchesTheTests`.

## X docs, in the same step

- README.md: a `goldentest` row and a `cataloguetest` row; the `watch` row if it states the
  retry.
- docs/developer.md: a build-order row; the two packages in the layout with their import
  lines; `watch`'s import line and its rule for a usage error; that docs/test.md is gated by
  `cataloguetest` and what its layout must keep (one name per first cell, the sentence, the
  table).
- docs/test.md: a row for every new test, the counts, and the "maintained by hand" wording
  if any now reads wrong.
- docs/smoke.md: a section, not yet run: a usage error under each tool's `--watch` on a real
  terminal (nothing drawn, exit 2); a golden failure read by eye.
- docs/todo.md items 5, 8 and 13: the rulings and the corrections above.
- The road table: piece 6 built.

## X effect on the tools (for the adoption plan; nothing changes now)

- A: the three `lineDiff` copies and `quote`, `itoa` go; the 7 call sites call
  `goldentest.Diff(got, want)`. The argument order turns round.
- B: the two `firstDiff` copies go; the 3 call sites call `goldentest.Diff(string(got),
  string(want))`. The labels become `got` and `want`.
- A: `TestTestCatalogSnapshotInSync` and its four self-tests go; a test calls
  `cataloguetest.Assert`. The snapshot line becomes the summary sentence and the per-package
  table.
- B: a test calls `cataloguetest.Assert` with its scratch directory in `Skip`. The two
  two-name rows are split. The summary says 1669 and the `internal/cli` row drops by one,
  since `TestMain` is not a test.
- Both: a test that a usage error ends the tool's watch with exit 2 and draws nothing.
- B: `--pod` is checked before the loop (decided 2026-11-13).
- Built from this workspace, both tools take the loop change at once through `go.work`: B's
  `broker status --watch --pod nope` and A's missing-section cases end with exit 2 where they
  warned for ever. Their pinned tag does not move.
- The parity body's rule 13 takes the wording of point 29.

## X not in this step

A full line diff, labels of the caller's choice, an `Assert` for the diff, a golden reader or
an update flag, `paritydoc`'s message, the other golden tests that print both documents whole,
A's case-row count, one catalogue layout for all three, the removal of `watch.Loop` (it goes
on the list for road piece 8), and any change to A, B or the parity body.

## X verification

`./scripts/dev.sh all scan`, `DEV_RACE=1 ./scripts/dev.sh test` and `./scripts/dev.sh cov`
against the 99.9% floor. `TestTheCatalogueMatchesTheTests` then checks docs/test.md itself on
every run.

## X as built (2026-12-10)

- The gates passed: build, vet, test, the race test and scan, with every statement of the two
  packages and of the watch change covered (99.9% in total). The first test run failed on
  purpose: `TestTheCatalogueMatchesTheTests` listed the 45 new tests and the four stale
  counts, and passed once docs/test.md carried them.
- 45 tests: 2 in `goldentest`, 37 in `cataloguetest`, 5 in `watch` and 1 at the root. The
  catalogue is now 131 test files and 1099 test functions.
- `goldentest`: as settled. `Diff` and two private helpers; it imports `fmt` and `strings`.
- `cataloguetest`, beyond the settled points:
  - A finding is one line under the header, indented by two spaces. Findings that name a
    catalogue line come first, by line and then by text; the rest follow by text.
  - A name finding shows the module root as `root`, as the package table does.
  - What a pair of backticks holds beyond a test name counts as "more": a first cell such as
    `TestB/case` in backticks is refused with its line. An unclosed backtick is not a test
    row.
  - `Options.Doc` must be a clean path inside the root: a leading slash, `.` and `..` are
    refused before anything is read.
  - A package-table row with a cell that is not a number is reported and its numbers are not
    compared; a second row for one directory is reported and not compared; a first cell with
    no word names no directory.
  - Two functions of one name in one directory (a package and its `_test` package) count as
    two.
  - A first cell that is the word `Test` followed by prose is refused as a test name with
    more after it. No catalogue has such a row.
- `watch`: as settled. `Loop`'s header for the failing pass is already written, and
  `LoopFrames` writes nothing.
- docs/test.md had no sentence that called it hand-kept; docs/developer.md now says the root
  test gates it.
- Not run on a terminal or a cluster: the smoke rows are in docs/smoke.md, section X.

## Changed after X (2026-12-11)

The owner ruled on two points that plan Y (docs/design/2026-12-10-plan-package-table.md) had
left open: "keep diff on string so caller will write string. switch to %+q".

- Point 1 of `goldentest` stands: `Diff` takes strings. The byte slices accepted in N74 of
  the surface review are replaced by this ruling.
- Point 4 changes: every line is printed with `%+q`, not `%q`. `%q` shows a printable
  character outside ASCII as itself, so a Cyrillic letter, an en dash or a curly quote in one
  text printed the same as its ASCII look-alike in the other; `%+q` prints it as an escape
  (`"sol\u0430ce"`). A text that is plain ASCII prints as before.
- Files: the four format strings and the package comment in `goldentest/goldentest.go`, three
  rows in `TestDiffReports` (the context line, the got and want lines, and each of the two
  one-sided shapes hold a character outside ASCII), and the sentences in docs/developer.md
  and docs/test.md. No name, signature or test count changes.
- Gates on go1.27.5, 2026-12-11: build, vet, test, scan, the race test and cov passed; the
  total is 99.9% and `Diff` is covered in full. The three new rows pass, which confirms the
  escapes that `%+q` prints (`é`, `а`, `–`, `\U0001f600`).
