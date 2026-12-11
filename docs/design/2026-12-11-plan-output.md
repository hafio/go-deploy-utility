# Plan AC: the `output` package

Road piece 8 of "Road to the breaking tag" ([plan T](2026-12-06-plan-t-clients.md)), after
the owner's rulings of 2026-12-11 in [plan AA](2026-12-11-plan-sweep.md) and the rulings on
the look below. Drafted 2026-12-11. Approved by the owner 2026-12-11 ("build now.").

Status 2026-12-12: one line of "Not in this plan" is reversed. The owner ruled that `output`
counts the rows of a list and prints the summary
([plan AE](2026-12-12-plan-exit-contract.md)); screens 3 and 4 below gain the two summary
lines there.

The package is lifted from solace-util's `internal/output`, tidied, and used by both tools.
No tool changes here. Each tool moves its printing in its one adoption round (road piece 11).

A is solmq-conn-util. B is solace-util.

## Owner's rulings (2026-12-11)

In order, verbatim:

1. The package: "lift but i also want to streamline the out to make it neater. both should
   display".
2. A command's own output: "As it happens (Recommended)", in both tools.
3. "1C but 1A's screen 3 and use small case for status within []. 2b."
4. "let's rationalize / standardize tags [] and >>. for execution runs, use tags [], fixed
   width status. for rows with >>, align >> to end at ]. also, A1, B1, C1. for C1, can we
   have those directory tree branches to show where the tag [] applies until which line?"
5. "i think >> is too confusing. propose a few different symbols to replace it. and we will
   use > instead of |, no need for `-"
6. "also prefer D2"
7. ":: is good."

The six smaller points of the options file were offered with "Tell me if you disagree with
any of them", and the five smaller changes from B's look with the same words. Neither drew
an objection. Both lists are taken as proposed and are below.

## How the rulings are read

- **A result is a bracket tag** in lower case, six columns wide, on both streams: `[ ok ]`,
  `[warn]`, `[fail]`, `[info]`, `[skip]` (rulings 3 and 4; the words of option 1C are gone).
- **A step is `::`**, set to the right so that it ends in the column of a tag's `]`
  (rulings 4 and 7). Every message starts in column 8, behind a tag or behind a `::`.
- **A further line of a message starts with `>`** in that same column, on every further
  line, with no corner on the last (rulings 4 and 5).
- **The leading spaces of a further line are removed**, so further lines start in one column
  whatever the text carries (ruling 6, option D2).
- **Key and value** is `key : value` with the colons lined up (ruling 3, option 2B).
- **A1:** every report carries the tags. **B1:** a fact the tool only read has no tag in a
  key and value block or a table, and `[info]` in a check list.

## The look

Screen 1, a deploy that works (stderr):

```
    :: env file: ./env.yaml
    :: platform: podman
[ ok ] podman 5.2.1, rootless
[warn] tls.stores.client: the certificate expires in 20 days
    :: writing the unit and starting the service
Created symlink /home/ops/.config/systemd/user/default.target.wants/connector.service
[ ok ] deploy podman
```

Screen 2, a deploy that fails (stderr; the `error:` line is kubectl's own):

```
    :: env file: ./env.yaml
    :: platform: kubernetes (context prod)
    :: applying 4 objects to namespace solace
configmap/connector-config unchanged
deployment.apps/connector configured
    :: waiting for the rollout (up to 300s)
error: timed out waiting for the condition
[fail] deploy kubernetes: the rollout did not finish in 300s; run status to see the pods
```

Screen 3, a list of checks (stdout):

```
[ ok ] user session: XDG_RUNTIME_DIR=/run/user/1000 (derived)
[ ok ] subuid range: 65536 ids
[fail] nr_open: 65536 (need 1048576)
[skip] operator: not checked; this identity may not list deployments cluster-wide
[info] image: solace/connector:3.1 (from the env file)
[fail] validate: 1 check failed
```

Screen 4, a report (stdout):

```
=== connector ==============================================
       platform   : kubernetes
       namespace  : solace
[ ok ] deployment : 2/2 ready
[warn] service    : LoadBalancer has no address yet
     >              run status again in a minute

       NAME                       STATE    READY  RESTARTS  AGE
[ ok ] connector-7d9f8c6b5-k8m1r  running  yes    0         3d7h
[fail] connector-7d9f8c6b5-x2n4q  waiting  no     7         -
```

Screen 5, messages with further lines (stderr; the two lines after `Trying` are podman's):

```
    :: env file: ./env.yaml
    :: platform: podman
[ ok ] podman 5.2.1, rootless
    :: pulling the image
     > this can take a few minutes the first time
Trying to pull registry.example.com/solace/connector:3.1...
Error: unauthorized: authentication required
[fail] deploy podman: the image could not be pulled.
     > log in to the registry:
     > podman login registry.example.com
     > then run deploy again
```

The module's own errors carry further lines (`rootless`, `containercli`, `kube`,
`kube/rbac`), each with its own leading spaces. By ruling 6 no error text is rewritten: the
package evens them out.

Not a choice: a control character or an invisible format character in anything printed is
shown escaped (`\x1b`, `\u202e`). That is the house rule for a value landing in a line an
operator reads, and it stops a value from a cluster or an engine redrawing the terminal.

## The package

`output`, standard library plus the module's `charset`. It reads no flag, no config and no
terminal, holds no variable, and never ends the process. It prints to the writer a tool hands
in. It does not wrap, read or reorder a command's own output: since ruling 1 of 2026-11-18 a
client writes to the two writers the tool hands in.

### One type

```go
type Sink struct{ /* ... */ }
func New(w io.Writer) *Sink
func NewFunc(f func(format string, args ...any)) *Sink
```

These are B's names. A tool builds one sink over stderr for progress and one over stdout for
reports, as B does. `NewFunc` wraps a line function: B's `Cluster`, `Manager` and `Ops` hand
in their progress channel as one, and about 80 call sites pass it. The function is called
once per printed line, with the format `%s` and the finished line, so a percent sign in a
message is never read as a verb. A nil writer, a nil function and a nil receiver discard.

| Method | Prints |
| --- | --- |
| `Line(format, args...)` | the text, no mark |
| `Step(format, args...)` | `    :: <text>` |
| `OK`, `Warn`, `Fail`, `Info`, `Skip` | `[ ok ] <text>`, `[warn] `, `[fail] `, `[info] `, `[skip] ` |
| `Result(what string, err error)` | `[ ok ] <what>`, or `[fail] <what>: <err>` |
| `Section(title)` | `=== <title> ===...`, padded with `=` to `SectionWidth` (60) |
| `KVBlock(rows []KV)` | `<key> : <value>` per row, at the left edge, keys padded to the longest |
| `KVRow(width, key, value)` | one such row at a width the caller names |
| `KVRowAt(level, width, key, value)` | the same row behind its tag |
| `Table(header, rows [][]string)` | a header line and the rows |
| `TaggedTable(header, rows []Row)` | the same behind a tag column; the header is indented |

`Result` is new: the closing line of a command that changes something (smaller point 3).
With an empty `what` and an error it prints `[fail] <err>`.

`KV` is `struct{ Key, Value string }` and `Row` is `struct{ Level Level; Cells []string }`,
both as in B. `SectionWidth` stays an exported constant. `TagWidth` is no longer exported: it
was a variable, the module holds none, and nothing outside the package read it.

### Levels

`LevelInfo`, `LevelOK`, `LevelWarn`, `LevelSkip`, `LevelFail`, in that order and with B's
meanings, so the worst-of idiom (`if row.Level > worst`) keeps working: skip ranks above
warn and below fail. The zero value stays `LevelInfo`. A value the package does not know
prints as info.

New, by ruling B1: `LevelNone` (-1). The row has no tag and is indented by the width of one.
It applies to `KVRowAt` and `TaggedTable`.

### Rules for every line

1. **One message, one write.** `Line`, `Step`, a leveled line, `Result`, `Section`, `KVRow`
   and `KVRowAt` make one write each, further lines included. `KVBlock`, `Table` and
   `TaggedTable` make one write per row. The package holds no lock; it is safe for several
   goroutines when the writer is.
2. **A line break in a message** (`\n` or `\r\n`), for a row with a mark (`Step`, a leveled
   line, `Result`, `KVRowAt` with a tag): the first line follows the mark. Each further line
   starts with `     > ` (five spaces, `>`, a space) and continues in the message column, or
   in the value column for a key and value row. The spaces and tabs a further line starts
   with are removed. An empty further line is the `>` alone. A line break at the end of the
   message is dropped.
3. **A row without a mark** (`KVRow`, `KVBlock`, `KVRowAt` with `LevelNone`): the further
   lines of a value are indented to the value column, with no `>`, their own leading spaces
   and tabs removed.
4. **`Line`** prints a tool's own text: a line break starts a new line at the left edge and
   leading spaces are kept. A value from outside the tool belongs in a marked row.
5. **A line break in a key, a table cell or a section title** is shown as `\n`: each is one
   line by its nature.
6. **A control character** (`charset.IsControl`: C0, DEL, C1) other than a line break, **an
   invisible format character** (`charset.IsInvisible`) and a byte that is not valid UTF-8
   are shown escaped, in the form `strconv.QuoteRuneToASCII` gives without its quotes
   (`\t`, `\r`, `\x1b`, `\x7f`, `\u0085`, `\u202e`), an invalid byte as `\xNN`. A backslash
   in the text is left alone: this is for reading, not for parsing back.
7. **No line ends in a space.**
8. **Widths count characters**, not bytes.

By rules 2 and 3 nothing but the package starts a line of a marked or a key and value row,
so a value cannot forge a tag.

### Key and value rows

`<key><pad> : <value>`. `KVBlock` computes the pad from its longest key. A key longer than a
named width is printed whole. An empty value prints `-`. A block with no tag starts at the
left edge (B indents it by two today).

### Tables

Both tables: two spaces between columns (B's plain table has one), the last cell of a line
not padded, an empty cell printed as `-` (A's rule), a row shorter than the widest filled
with `-`, and no header line when the header is empty. The column count is the widest of the
header and the rows.

### What is not lifted

The `!!! WARNING` banner (smaller point 2). Its one caller prints a `[warn]` line whose body
follows on `>` lines by rule 2.

## The six smaller points (taken as proposed)

1. A section header stays `=== title ===...`, padded to 60 columns.
2. The `!!! WARNING` banner is not moved.
3. The closing line names the command and the platform (`deploy podman`); on a failure the
   reason follows a colon, with what to do next: `[ ok ] deploy podman`,
   `[fail] deploy kubernetes: <reason>`.
4. No elapsed time on the closing line.
5. A command's own output is not indented.
6. A's `note:`, `wrote:`, `exists ...` and `next:` lines become an `[info]` line, an `[ ok ]`
   line, a `[skip]` line and a plain `next: <command>` line at the end (adoption).

## The five smaller changes from B's look (taken as proposed)

1. Both tables have two spaces between columns and `-` for an empty cell.
2. A key and value block without tags starts at the left edge.
3. An empty value prints `-`, and no line ends in a space.
4. One closing line, worded the same in both tools.
5. Columns are measured in characters.

## Tests

Lifted from B's `internal/output/output_test.go`, names kept, expectations moved to the new
marks: `TestTagsShareOneWidth`, `TestStepKeepsTheArrowPrefix`,
`TestLeveledLinesCarryTheTagAndNoArrow`, `TestLineAddsNoPrefix`,
`TestNewFuncRoutesThroughTheGivenLineSink`, `TestNilSinksDiscard`, `TestSectionPadsToWidth`,
`TestKVBlockAlignsOnTheLongestKey`, `TestKVRowHonorsAnExplicitWidth`,
`TestTableComputesColumnWidths`, `TestLevelTagsMapToTheHouseTags`,
`TestLevelOrderKeepsSkipBelowFail`, `TestKVRowAtLeadsWithTheTag`,
`TestTaggedTableAlignsUnderTheTagColumn`. B's two banner tests are not lifted.

New, one behaviour each:

| Behaviour | Covered by a test that |
| --- | --- |
| a step ends in the column of a tag's `]` | compares the column of the message after `Step` and after `OK` |
| the closing line | calls `Result` with nil, an error, an error with a line break, and an empty `what` |
| rule 1 | counts writes per method, and calls per line for the function form |
| rule 2 | prints a message of two, three and four lines through `Step`, each level, `Result` and a tagged value, with further lines that start with spaces, with a tab, and that are empty |
| rule 3 | prints a two-line value through `KVRow`, `KVBlock` and `KVRowAt` with `LevelNone` |
| rule 4 | prints a two-line text with an indented second line through `Line` |
| a value cannot forge a tag | passes `x\n[ ok ] forged` as an argument and finds one line starting with a tag |
| rule 5 | puts a line break in a key, a cell and a title |
| rule 6 | puts ESC, a lone CR, a tab, DEL, U+009B, U+202E and an invalid byte in a message, a key, a cell and a title |
| a percent sign | prints `100%` as an argument through the function form |
| rule 7 | prints an empty message, an empty value, an empty further line and a long title |
| rule 8 | aligns a column holding a two-byte character |
| `-` for an empty value and an empty cell; a short row filled; a long row widens the table | three tables and a block |
| no header, no header line | prints both tables with a nil header |
| an untagged row is indented (`LevelNone`) | `KVRowAt` and `TaggedTable` |
| an unknown level prints as info | `Level(99)` |
| the five screens of this plan | renders each and compares it with the text above; the bytes pass `goldentest.CheckASCII` |
| the module's own multi-line errors come out even | prints the errors of `rootless.SubIDRefusal` and `kube.MissingNamespace` through `Fail` |

Every new function reaches 100%.

## Docs, in the same step

- `README.md`: a row for `output`.
- `docs/developer.md`: a build-order row `AC`; the paragraph "The `output` package is
  decided ..." rewritten to say what was built; a row in the package table (`output` imports
  `charset`; its tests also import what they use); the marks and the eight rules under the
  rules for shared code, as the one place a tool author reads them.
- `docs/test.md`: the package row, one row per test with its source, the totals, and the
  coverage line after the gates.
- [Plan T](2026-12-06-plan-t-clients.md): road row 8.

## For road pieces 10, 11 and 16

- **10 (edit lists):** the parity body's Output row closes (both tools show a command's
  output as it happens and print through `output`). New rows: the marks, the closing line,
  the last row of a check list (`<command>: N checks failed`, and the wording when all
  pass), and which rows are a step and which a fact (`env file`, `platform`).
- **11 (adoption), A:** every stderr print moves to a sink; `report` becomes `Result` and
  stops buffering the command's output; `statusreport.Table`, `KV` and the two banners move
  to `Table`, `KVBlock` and `Section`; about 33 asserting test lines change.
- **11 (adoption), B:** the import path changes and `internal/output` is deleted; the README
  and help text that promise `==> ` and `[ OK ]` change, with 61 test lines; the banner's
  caller prints a `[warn]` line; rows that echo a value move from `LevelInfo` to `LevelNone`
  (ruling B1); B gains the closing line.
- **16 (smoke):** the five screens on a Linux terminal and a PowerShell 5.1 console.

## Not in this plan

Any change to A or B. Any change to an error text of the module. Colour. Wrapping to the
width of the terminal. Elapsed time. A verbosity flag: a tool that wants silence hands in a
nil writer. JSON output. A helper that counts the rows of a check list: each tool prints its
own last row, with the wording held by a parity row. The parity body edit (road piece 10).

## Verification

`./scripts/dev.sh all scan`, `./scripts/dev.sh cov` against the floor of 99.9%, and
`DEV_RACE=1 ./scripts/dev.sh test`.

## AC as built (2026-12-11)

Built by one agent on Sonnet (code and tests) and a second (docs), reviewed in this session.

- `output/output.go`: `Sink`, `New`, `NewFunc`, `Line`, `Step`, `OK`, `Warn`, `Fail`, `Info`,
  `Skip`, `Result`, `Section`, `KVBlock`, `KVRow`, `KVRowAt`, `Table`, `TaggedTable`, `Level`
  with `LevelInfo`, `LevelOK`, `LevelWarn`, `LevelSkip`, `LevelFail` and `LevelNone`, `KV`,
  `Row` and `SectionWidth`. It imports `fmt`, `io`, `strconv`, `strings`, `unicode/utf8` and
  `charset`.
- Tests: 32 functions in two files (`output/output_test.go`, `output/screens_test.go`), the
  fourteen lifted ones with their names. The five screens of this plan are pinned as text.
  The tests also import `goldentest`, `kube` and `rootless`.
- One change at review, beyond the plan: a value or a body cell of white space only prints
  `-`, the same as an empty one, so a row never ends in a bare colon.
- Settled at the build, not in the plan: all line breaks at the end of a message are
  dropped, not only one; the first line of a message keeps its own leading spaces; a header
  cell is printed as given, and only body cells get `-`; `KVBlock` does not take tagged rows
  (a tagged block is built with `KVRowAt`, as in B).

