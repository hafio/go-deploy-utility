# Plan AE: the summary of a list and the exit-code check

Part of road piece 10 of "Road to the breaking tag"
([plan T](2026-12-06-plan-t-clients.md)). Drafted 2026-12-12. Approved by the owner
2026-12-12 ("R & S recommended. go ahead").

It moves two parts of the exit-code contract into the module: `output` counts the tagged
rows of a list and prints the summary, and a new test package, `exitcode/exitcodetest`, holds
the rows of the contract that a tool reaches with nothing real behind it.

A is solmq-conn-util, B is solace-util, M is this module.

## Decided before this plan

- The exit codes are 0, 1 and 2, with a session's own status for `cli` and `shell`
  (`exitcode`, in M since gdu 3). The table of situations is in
  [plan AD](2026-12-11-plan-edit-lists.md), "Exit codes", and enters rule 12 of the parity
  body at adoption.
- D3 (2026-12-12): a list of checks ends with a line of dashes headed `summary` and one
  closing line that carries every tally. Read as: only that line uses dashes; a section line
  keeps `=`.
- E1 to E5 (2026-12-12): both tools behave the same, read as the recommended option of each.
  E3 says a `[fail]` row means exit 1, for a list and for a report.
- M1 (2026-12-12): the owner answered "M1" to "how much of the exit-code contract moves into
  M". This plan is that answer worked out.
- N1 was dropped (plan AA, 2026-12-11): M marks no error as a usage error. This plan does
  not reverse it. `exitcodetest` reads the code a tool returns; it marks nothing.
- T1: a client's error is plain, and "a tool decides what exit it earns".
- Plan AC, rule 1: one message is one write, and `output` holds no lock.
- Plan AC left counting to each tool ("Not in this plan: a helper that counts the rows of a
  check list"). M1 reverses that line.

## How it was checked

Read, not run: `output/output.go` and `output/screens_test.go` (screen 3 pins the old last
row, `[fail] validate: 1 check failed`), `exitcode/exitcode.go`, the helper shape of
`cataloguetest` and `notice/noticetest`, plan AA's dropped list, and the entry points of both
tools: A has `run(args []string) int` over `dispatch(args, app)`
(`cmd/solmq-conn-util/main.go`, branch `adopt/go-deploy-utility`), B has
`newRootCmd(app)` behind `cli.Execute()` and `os.Exit(exitcode.Code(err))` in `main.go`. Both
can hand a test "run these arguments and give me the code" over their own fakes.

## Owner's answers (2026-12-12)

"R & S recommended. go ahead". Both points were drawn with samples in the owner's explainer
(`erika-fb-tmp/road10-edit-lists/10-plan-ae.md`).

- **R: R1.** A report (`status`) ends with the same two lines as a list of checks, always.
  E3 makes a report with a failed row exit 1, so a report is counted either way; the choice
  was what it prints. Not chosen: R2 (nothing more than the rows) and R3 (the two lines only
  when a row failed).
- **S: S1.** The shared check holds eight rows: the six of the M1 explainer, plus a wrong
  number of arguments and an unknown value for a flag, which sit in the same row of the
  contract and need no engine either. Not chosen: S2 (the six).

## Settled here without a question

Each follows a ruling above or is a point of construction with one sensible answer.

- A tally is a value of its own, not a count inside every sink. Both tools build more than
  one sink (progress on stderr, a report on stdout, a client's line function), so a count
  that lived in one sink would miss rows, and a count that was always on would take in a
  `[warn]` printed before the list began.
- The counters are atomic integers, so rows printed from several goroutines are each counted
  once. `output` still holds no lock (plan AC, rule 1).
- A sink that discards still counts. A tool that runs silent must exit 1 on a failed row all
  the same.
- `[info]` rows, untagged rows, steps, plain lines, section lines and the closing lines
  (`Result`, and the summary's own) are not counted (rule 23: "a value that was only read
  ... is not counted").
- The summary is printed even when every tally is zero. One rule, no special case.
- The failure handed back is a plain error, so it is exit 1 by `exitcode.Code`. `output`
  does not import `exitcode`.
- The closing line already says what failed, so a tool does not print the returned error
  again. `output.Printed(err)` tells a tool's `main` so.
- The shared check lives in `exitcode/exitcodetest`, beside `notice/noticetest`,
  `kube/kubetest`, `watch/watchtest` and `runner/runnertest`: a pure `Check` and an `Assert`
  for a test.
- No tool may leave a row of the shared check out. Before v1.0.0 the module holds only what
  A and B need, and every row applies to both.

## Part 1: the summary in `output`

### What is added

```go
// Tally counts the tagged rows a list or a report printed.
type Tally struct{ /* four atomic counters: ok, warn, skip, fail */ }

// Failed reports whether a row tagged [fail] was counted.
func (t *Tally) Failed() bool

// Counting returns a Sink that prints as s does and counts each tagged row into t.
func (s *Sink) Counting(t *Tally) *Sink

// Summary prints the closing two lines of a list and returns the failure.
func (s *Sink) Summary(what string, t *Tally) error

// FailedError is what Summary returns when a row failed.
type FailedError struct {
	What   string
	Failed int
}

// Printed reports whether err is already on the screen as a summary's closing line.
func Printed(err error) bool
```

`Sink` gains one private field, the tally, which is nil for a sink that does not count.
`Counting` copies the sink and sets it; the emitter is shared, so both print to the same
place.

### What counts

| Printed through | Counted |
| --- | --- |
| `OK`, `Warn`, `Skip`, `Fail` | yes, under its tag |
| `KVRowAt` with `LevelOK`, `LevelWarn`, `LevelSkip` or `LevelFail` | yes |
| a `TaggedTable` row with one of those four levels | yes, one per row |
| `Info`, `KVRowAt` and `TaggedTable` rows with `LevelInfo` or `LevelNone` | no |
| `Line`, `Step`, `Section`, `KVBlock`, `KVRow`, `Table` | no |
| `Result`, and the closing line of `Summary` | no |

A message with further lines is one row. A level the package does not know prints as
`[info]` and is not counted.

### What `Summary` prints

Two lines in one write:

```
--- summary ------------------------------------------------
[ ok ] validate: 3 ok, 1 warn, 1 skip, 0 fail
```

- The first line is `--- summary ` filled with `-` to `SectionWidth` (60 columns).
- The second carries the four tallies in the order ok, warn, skip, fail, each a number and
  the tag's word, with no plural form. It is tagged `[fail]` when the fail tally is not
  zero, and `[ ok ]` otherwise: a warning or a skipped row does not fail the run.
- `what` is data, never a format, and is escaped like every message. With an empty `what`
  the line is `[ ok ] 3 ok, 1 warn, 1 skip, 0 fail`.
- No blank line is added above. A tool that wants one prints it.

### What `Summary` returns

Nil when no row failed. Otherwise a `*FailedError` with the command and the number of failed
rows. Its text is for a log, not for the screen:
`validate: 1 row failed; see the rows marked [fail] above`
(`2 rows failed` for more than one; without the `validate: ` when `what` is empty).

- A: a handler ends with `return exitcode.Code(sink.Summary("validate", &t))`.
- B: a command returns `sink.Summary("check", &t)`, and `main` prints its `Error:` line only
  when `!output.Printed(err)`.

`Printed` is true for a `*FailedError` anywhere in the chain, so a wrapped one is still
known.

### Nil and discarding values

- `Counting(nil)` returns the sink unchanged.
- `Summary(what, nil)` prints four zeros under `[ ok ]` and returns nil.
- A nil `*Sink`, a sink over a nil writer and a sink over a nil function print nothing and
  still count; `Summary` on one prints nothing and still returns the failure.
- A `Tally` is used through a pointer. Several sinks may count into one tally.

### A report

By ruling R1 a report ends the same way: the tool prints its rows through a counting sink
and calls `Summary` last. A report with several sections gets one summary at the very end,
over one tally. Nothing more is needed for it; `Tally` gains no reader beside `Failed`.

## Part 2: `exitcode/exitcodetest`

### The table

| Situation | Constant | Exit |
| --- | --- | --- |
| no command | `NoCommand` | 2 |
| an unknown command | `UnknownCommand` | 2 |
| an unknown flag | `UnknownFlag` | 2 |
| an unknown value for a flag | `UnknownValue` | 2 |
| a wrong number of arguments | `WrongArgCount` | 2 |
| help for an unknown command | `HelpUnknownCommand` | 2 |
| help was asked for | `Help` | 0 |
| the env file is missing | `EnvFileMissing` | 2 |

The first cell is the constant's text, and it is what a finding prints.

### What is added

```go
// Situation is one row of the contract a tool reaches with nothing real behind it.
type Situation string

// Row is a situation and the exit code it must end with.
type Row struct {
	Situation Situation
	Want      int
}

// Table returns the rows in the order of the contract.
func Table() []Row

// Cases holds a tool's own argument lists for each situation.
type Cases map[Situation][][]string

// Check runs every case and returns one error naming each wrong code.
func Check(run func(args []string) int, c Cases) error

// Assert is Check for a test.
func Assert(t testing.TB, run func(args []string) int, c Cases)
```

### The rules of `Check`

- `run` is the tool's own: it runs the tool with an argument list, over the tool's fakes,
  and returns the exit code. M cannot see what stands behind it; the tool's test must hand
  in a function that reaches no engine and no cluster.
- Every situation of the table needs at least one argument list. A missing one is a finding,
  so a tool cannot leave a row out.
- `NoCommand` always runs the empty argument list, whatever the tool hands in. A tool adds
  its own forms, as B does for `broker` and `operator` alone.
- A situation that is not in the table is a finding.
- Each argument list is run once, in table order and then in the order given.
- Every finding is collected and returned in one error: a first line
  `exitcodetest: the exit codes do not follow the contract:` and then one line per finding,
  indented by two spaces. Findings come in table order, and within a situation in the order
  run; situations that are not in the table follow, sorted by their text.
  - a wrong code: `an unknown command: ["depoy" "broker"]: exit 1, want 2`
  - a situation left out: `an unknown flag: no argument list was given`
  - not in the table: `"a typo": not a situation of the contract`
- A nil `run` is refused alone: `exitcodetest: run is nil`.

A tool's test then reads like this (a sketch for A; the fake and the flags are the tool's own):

```go
func TestTheExitCodesFollowTheContract(t *testing.T) {
	absent := filepath.Join(t.TempDir(), "absent.yaml")
	exitcodetest.Assert(t, func(args []string) int { return dispatch(args, fakeApp(t)) },
		exitcodetest.Cases{
			exitcodetest.UnknownCommand:     {{"depoy"}},
			exitcodetest.UnknownFlag:        {{"deploy", "--no-such-flag"}},
			exitcodetest.UnknownValue:       {{"deploy", "--platform", "nope"}},
			exitcodetest.WrongArgCount:      {{"deploy", "one", "two", "three"}},
			exitcodetest.HelpUnknownCommand: {{"help", "depoy"}},
			exitcodetest.Help:               {{"help"}, {"--help"}, {"-h"}, {"deploy", "--help"}},
			exitcodetest.EnvFileMissing:     {{"validate", "-e", absent}},
		})
}
```

## What stays in each tool

A declined question (E2), several instances with none named (E4, A only), a follow or a
watch ended by Ctrl-C (E5), a session's own status, and every row that needs an engine, a
cluster, a prompt or a signal. The parity table and the adoption lines hold them. Marking an
error as a usage error also stays in each tool (N1 dropped).

## Handed to road piece 11

- Each tool prints every list of checks and every report through a counting sink and ends
  it with `Summary` (A `validate`, B `check`, and `status` in both by R1).
- B's `main` prints `Error:` only when `!output.Printed(err)`.
- Each tool adds `TestTheExitCodesFollowTheContract` over `exitcodetest.Assert`. B's known
  differences surface there and are fixed in the same round: no command exits 0 (E1), a
  mistyped top-level command exits 1 (c1), and `help` for an unknown command.
- A watch calls `Summary` in every frame, since the two lines are part of the report (R1),
  and drops the returned error: a watch ends with 0 (E3, E5).

## Docs in the same change

- `docs/developer.md`: "Printing through `output`" gains the summary, what counts and the
  `Printed` line for a tool's `main`; the `exitcode` notes gain `exitcodetest`; the package
  table gains the row `exitcode/exitcodetest` (imports `exitcode`); the build table gains
  row AE.
- `README.md`: the `output` row names the summary; a new row for `exitcode/exitcodetest`.
- `docs/test.md`: the new tests, the new package row and the totals; the coverage line after
  the gates.
- `docs/smoke.md`, section AC: the list-of-checks screen and the report screen are redrawn
  with the summary.
- `output` and `exitcode` package docs.
- [Plan AD](2026-12-11-plan-edit-lists.md), list 1: rule 12 names `exitcodetest` for the
  rows it holds, and rule 23 says the rows are counted by `output`. The body itself stays
  frozen until adoption.
- [Plan AC](2026-12-11-plan-output.md): a status line that its "no helper that counts" is
  reversed by this plan.

## Tests

`output` (new unless marked):

| Test | Holds |
| --- | --- |
| `TestTheFiveScreensRenderAsPlanned` (changed) | screens 3 and 4 end with the two summary lines through `Summary` (R1) |
| `TestSummaryPrintsTheDashedLineAndEveryTally` | both lines, 60 columns, the order ok, warn, skip, fail |
| `TestSummaryIsTaggedFailAndReturnsTheFailureWhenARowFailed` | the tag, the error type, its text for one and for several rows |
| `TestSummaryIsOneWrite` | one `Write` for the two lines; one call per line through `NewFunc` |
| `TestSummaryEscapesWhatAndTakesAnEmptyOne` | a control character in `what`; the empty `what` |
| `TestCountingCountsEveryTaggedRow` | `OK`, `Warn`, `Skip`, `Fail`, `KVRowAt`, `TaggedTable` |
| `TestCountingLeavesOutWhatIsNotARow` | `Info`, `LevelNone`, `Line`, `Step`, `Section`, `KVBlock`, `KVRow`, `Table`, `Result`, the summary itself, an unknown level |
| `TestASinkThatDiscardsStillCounts` | a nil `*Sink`, a nil writer, a nil function |
| `TestSeveralSinksCountIntoOneTally` | a writer sink and a function sink over one tally |
| `TestANilTallyCountsNothing` | `Counting(nil)`, `Summary(what, nil)` |
| `TestPrintedKnowsTheSummaryFailure` | direct, wrapped, another error, nil |
| `TestTheTallyCountsFromSeveralGoroutines` | the race run |

`exitcode/exitcodetest` (all new):

| Test | Holds |
| --- | --- |
| `TestTheTableHoldsTheContract` | the eight rows, their order and their codes |
| `TestCheckPassesAToolThatFollowsTheContract` | nil for a fake that answers as the table says |
| `TestCheckNamesEveryWrongCodeInTheOrderRun` | the first line, the finding lines, the quoting |
| `TestCheckAlwaysRunsTheEmptyArgumentList` | `NoCommand` with no case handed in |
| `TestCheckRefusesAMissingSituation` | one finding per situation left out |
| `TestCheckRefusesAnUnknownSituation` | a key that is not in the table |
| `TestCheckRefusesANilRun` | the error returned alone |
| `TestAssertFailsTheTestWithTheFindings` | through a recording `testing.TB` |

## Executor

One agent on Sonnet for the code and its tests, a second on Sonnet for the docs, reviewed in
this session. Neither runs a go command, a dev script or an engine; git read-only.

## Not in this plan

Any change to A or B. An edit of `paritydoc/body.md`. Marking errors in M (N1). A shared
helper for a declined question. Rows of the contract that need an engine, a cluster, a
prompt, a terminal or a signal. A check of what a tool prints beside its code. Readers for
the single tallies, and a failure without the printed lines (`Tally.Err`, which only R2
would have needed). Colour, JSON, elapsed time.

## Verification

- `./scripts/dev.sh all scan`: build, vet, test (the root gates for the package table and
  the catalogue pass with the new package), scan clean.
- `./scripts/dev.sh cov` against the floor of 99.9%.
- `DEV_RACE=1 ./scripts/dev.sh test`, for the counters.
- Text checks on every new or changed document: plain ASCII, lines of at most 100 characters
  outside tables.
- `git status`: only M's files changed; `paritydoc/body.md` untouched.

## AE as built (2026-12-12)

Built by one agent on Sonnet (code and tests) and a second (docs), reviewed in this session.

- `output/output.go`: `Tally` (four atomic counters) with `Failed`, `Sink.Counting`,
  `Sink.Summary`, `FailedError` and `Printed`. `Sink` gained the private field `tally`.
  `marked` counts and then prints through the new private `mark`; `Result` and the closing
  line of `Summary` print through `mark` alone, so neither is counted. `KVRowAt` and
  `TaggedTable` count each row by its level. New imports: `errors`, `sync/atomic`.
- `exitcode/exitcodetest/exitcodetest.go`: `Situation` and its eight constants, `Row`,
  `Table`, `Cases`, `Check` and `Assert`. It imports `exitcode` and the standard library.
- `exitcode/exitcode.go`: one sentence of the package comment names the new package.
- Tests: 11 new functions in `output/summary_test.go`, 8 in
  `exitcode/exitcodetest/exitcodetest_test.go`, and `TestTheFiveScreensRenderAsPlanned`
  changed in place (screens 3 and 4 end with the summary). The catalogue reads 139 test files
  and 1199 test functions.
- Docs: `docs/developer.md` ("Printing through `output`", the `exitcode` note, the package
  table row `exitcode/exitcodetest`, the build table row AE), `README.md`, `docs/test.md`,
  `docs/smoke.md` (section AC), and the planning lines in plan AD (rules 12 and 23), plan AC
  (status line) and road row 10 of plan T.

Changed in review: the tally variable of screens 3 and 4 was renamed from `t` to `tally` (it
hid the test's own `t`), the new sentence in `exitcode/exitcode.go` was rewrapped to the
file's width, and the README row was merged into the `exitcode` row, as `notice` and
`notice/noticetest` share one.

Not covered by a test: a `what` with a line break. It goes through the same layout as every
message, so its further lines would print behind `>`.

Gates (2026-12-12, on Linux): `./scripts/dev.sh all scan` (build, vet, test with the three
root gates, scan: no vulnerabilities found), `./scripts/dev.sh cov` (total 99.9%; every new
function at 100%, and the seven functions below 100% are the same as before), and
`DEV_RACE=1 ./scripts/dev.sh test`. Nothing was run on Windows, a real terminal, a cluster
or an engine. A and B are unchanged; they take both parts in their adoption round.
