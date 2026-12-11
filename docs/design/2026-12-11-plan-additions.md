# Plan AB: the additions ruled in plan AA

Road piece 8 of "Road to the breaking tag" ([plan T](2026-12-06-plan-t-clients.md)), after
the owner's rulings of 2026-12-11 in [plan AA](2026-12-11-plan-sweep.md). Drafted 2026-12-11.
Approved by the owner 2026-12-11 ("Build both parts").

Two parts, built side by side because they share no code file:

- **AB1:** what a tool calls in its own code: `Prompter.Choose`, `abbrev.Resolve`, the
  version block, `notice.Must`, and the serialising frame writer of `LoopFrames`.
- **AB2:** test support: the `runnertest` additions (with `FailOn` on whole tokens), the
  packages `kube/kubetest` and `watch/watchtest`, and the drift check and ASCII check in
  `goldentest`.

The `output` package is not here. It has its own plan (AC).

No tool changes. Each tool takes these in its one adoption round (road piece 11).

## AB1: five additions a tool calls

### 1. `confirm.Prompter.Choose`

```go
func (p *Prompter) Choose(heading string, choices []string) (index int, answered bool, err error)
```

- Off a terminal it returns a `*NotTerminalError` and writes and reads nothing, as `ReadLine`
  does. It does not look at `--no-prompt`: a tool that has a flag for the choice checks it
  first, as both do with `--platform`.
- It writes, through the prompter's `Out`, in one write: the heading on its own line, one
  line `  N) <choice>` per choice counted from 1, then the prompt `Choose [1-N]: `.
- It reads one line through the run's one buffered reader, so it can follow an `Ask`.
- End of input before a reply is `answered == false` with a nil error, as `ReadLine`.
- A reply that is not a whole number from 1 to N is a `*ChoiceError{Reply, Count}`, worded
  `"<reply>" is not a choice: enter a number from 1 to <N>`. The reply is shown with `%q`.
  There is no second question: both tools end the command on a bad reply today.
- `index` is zero-based. No choices at all is an error before anything is written.
- The heading and the choices are the tool's words and are written as given.

### 2. `abbrev.Set.Resolve`

```go
func (s *Set) Resolve(word string) (string, error)
```

The canonical spelling, as `Expand` gives it, or the error
`invalid <kind> "<word>": expected <list>`, where the list is `List()`. This is byte for byte
what solace-util prints for a platform today. The error is plain: the tool marks it as a
usage error (N1 was dropped). `Kind()` gains a reader.

### 3. `notice.VersionBlock`

```go
func VersionBlock(name, version string) []string
```

The lines a `version` command prints: `<name> <version> <go version> <os>/<arch>`, then the
lines of `Short()`. The Go version, the system and the architecture are read from `runtime`
inside the function. `name` and `version` are written as given. For solmq-conn-util the
output is what it prints today, byte for byte.

### 4. `notice.Must`

```go
func Must(name, kind, covers string) Notice
```

`New`, with a panic that carries `New`'s error, for a notice built from constants. It follows
`abbrev.New`, which panics on a bad declaration.

### 5. The frame writer of `watch.LoopFrames`

The writer `LoopFrames` hands a refresh now takes writes from several goroutines: a mutex
guards the frame. A command's two streams are copied by two goroutines when the writers
differ, and a client that keeps a stderr tail makes them differ, so a refresh that hands its
frame to a client needs this today.

Each pass gets its own writer. A write that arrives after the refresh has returned belongs
to no frame and is dropped, so it cannot land in the next one. The signature and every
documented behaviour of `LoopFrames` stay as they are.

### AB1 tests

| Package | New tests |
| --- | --- |
| `confirm` | `Choose`: the text written (one write, heading, numbered lines, prompt); a good reply gives its zero-based index; `0`, `N+1`, a word and an empty reply give a `*ChoiceError` with the reply and the count; end of input is unanswered; off a terminal nothing is written or read and the error is `*NotTerminalError`; no choices is an error and nothing is written; it reads after an `Ask` through the same reader |
| `abbrev` | `Resolve`: a canonical word, a short form, and an unknown word with the exact error text; the text for a set with no short forms |
| `notice` | `VersionBlock`: the first line built from `runtime`, then `Short()`; `Must`: returns what `New` returns, and panics with `New`'s error on a bad name |
| `watch` | two goroutines write inside one refresh and every byte arrives (run with the race detector); a write after the refresh returned is not in that frame or the next |

## AB2: test support

### 6. `runner/runnertest`

- **`type Script func(n int, c Call) Reply`.** The field `Fake.Script` and the results of
  `Seq` and `FailOn` take the name. A function literal still assigns, so no caller changes.
- **`Fake.ContextScript func(ctx context.Context, n int, c Call) Reply`.** When set, it
  answers `Run` in place of `Script` and is handed the context of the call, so a script can
  wait for a cancel. `Attach` has no context and always goes to `Script`.
- **`Fake.NoAttach bool`.** When set, every `Attach` is recorded and fails with an error
  that names the command, so an interactive call a test did not expect cannot pass quietly.
- **`Call.HasToken(token string) bool`** and **`Call.HasTokens(tokens ...string) bool`.**
  Whole tokens only; `HasTokens` wants them in the given order, not necessarily adjacent.
  `Call.Has` (a token that contains the text) stays.
- **`FailOn(token, err)`** matches a whole token. Today `FailOn("rm", err)` also fails a call
  with `--format`.
- **The matcher script:**

  ```go
  type Rule struct {
      Tokens []string // every one a whole token of the argv, in this order
      Reply  Reply
  }
  func Match(rest Script, rules ...Rule) Script
  ```

  The first rule whose tokens the call holds answers it. A call no rule matches goes to
  `rest`, and with a nil `rest` gets the zero `Reply`.
- **The recording writer:**

  ```go
  type Recorder struct{ /* a mutex and the writes, in order */ }
  func (r *Recorder) Stdout() io.Writer
  func (r *Recorder) Stderr() io.Writer
  func (r *Recorder) Out() string // what was written to Stdout
  func (r *Recorder) Err() string // what was written to Stderr
  func (r *Recorder) All() string // both, in the order of the writes
  ```

  The zero value is ready and safe for several goroutines. A test hands the two writers to
  `Fake.Setup` and reads the text afterwards.

### 7. `kube/kubetest` (new package)

```go
type Probe struct{ Verb, Resource string }
func CanI(rest runnertest.Script, refuse ...Probe) runnertest.Script
```

A script that answers every `auth can-i` call with `yes` and exit 0, as a cluster that
allows everything would. A call whose verb and resource match a `refuse` entry is answered
`no` with exit 1, as kubectl does. An empty `Verb` or `Resource` matches any; a resource is
compared up to a `/`, so `namespaces` matches `namespaces/prod`. Every other call goes to
`rest`. It reads the verb and the resource from the two tokens after `auth can-i`, the shape
`rbac` writes.

It imports `runner/runnertest` only. A's default also answers `get namespace <name>`; that
stays a rule the tool adds with `Match`.

### 8. `watch/watchtest` (new package)

```go
func StopAfter(n int, cancel context.CancelFunc) (sleep func(context.Context, time.Duration) error,
    slept func() []time.Duration)
```

A `Sleep` for `watch.Options` that records each pause and stops the loop at the nth: it
calls `cancel` when one is given and returns the context's error, and with a nil `cancel`
returns `context.Canceled`. Both end `Loop` and `LoopFrames` with nil. This covers the two
forms the tools wrote. It imports the standard library only.

### 9. `goldentest`: the drift check and the ASCII check

```go
func File(path string, got []byte, update bool) error
func CheckASCII(text []byte) error
```

- **`File`** compares `got` with the committed file at `path`.
  - With `update` false: a missing file is an error that names the path, and a difference is
    an error that names the path and carries the report of `Diff`. The caller adds how to
    regenerate, since the switch is its own.
  - With `update` true: a file that already matches is left alone; otherwise `got` is
    written through `atomicfile.Install` with mode 0644 (missing directories are made, and a
    link is refused).
  - A CRLF in the committed file is read as LF, so a Windows checkout that converted line
    ends still matches. `got` is compared and written as it is.
  - The update switch is a parameter. The package still registers no flag.
- **`CheckASCII`** passes text whose every byte is 0x20 to 0x7e or a newline. Otherwise the
  error gives the byte, its line and offset, and the line shown with `%+q`. A tab, a carriage
  return and DEL are refused, the rule `noticetest.AssertASCII` has for one line.
- `goldentest` now imports `atomicfile`. It still imports no `testing`.

### In the module's own tests

- The four golden comparisons (`containerart/compose`, `containerart/quadlet`, and two in
  `containerart/kubernetes`) call `goldentest.File` with `update` false. The goldens stay
  hand-written.
- `paritydoc`'s body test calls `goldentest.CheckASCII`, since its rule is the same. The
  loops in `notice` and `kube/nsgate` refuse a newline as well and stay.
- The six `rig` copies and the two `always` copies stay. Sharing them is not in this plan.

### AB2 tests

| Package | New tests |
| --- | --- |
| `runner/runnertest` | the named `Script` still takes a function literal; `ContextScript` answers `Run`, sees the call's context and a cancel, and is not asked for `Attach`; `NoAttach` records the call and fails it; `HasToken` and `HasTokens` (whole tokens, order, a fragment does not match); `FailOn("rm")` leaves `--format` alone; `Match` (first rule wins, fall through to `rest`, nil `rest`); `Recorder` (each stream, the joined order, two goroutines under the race detector) |
| `kube/kubetest` | a probe is answered `yes`; a refused verb, a refused resource, both, and a `namespaces/<name>` probe; a call that is no probe goes to `rest`; the answers pass through `rbac.Run` as allowed and as refused |
| `watch/watchtest` | the pauses are recorded; the nth pause cancels and ends `LoopFrames` with nil; with a nil `cancel` it ends the same way |
| `goldentest` | `File`: equal; different (the path and the `Diff` report); missing; CRLF in the committed file; `update` writes a changed file, leaves an equal one, makes a missing directory and refuses a link. `CheckASCII`: clean text with newlines; a high byte, a tab, a carriage return and DEL, each with its line and offset |

## Docs, in the same step

- docs/developer.md: the build-order row AB; the package table rows for `kube/kubetest` and
  `watch/watchtest` and the new import of `goldentest`; the `runnertest` paragraph (whole
  tokens, `Match`, `Recorder`); the golden-test rule names `goldentest.File`.
- README.md: rows for the two new packages; the `goldentest` row gains the two checks.
- docs/test.md: every new test and the totals (the root gate checks them).
- Package comments of every package touched.

## For road piece 11

- Both tools call `Choose` for the platform menu and keep their `--platform` hint by wrapping
  the error. Both headings change to the tool's one sentence plus the shared prompt.
- Both tools call `Resolve`. A's `--platform` and target errors are reworded; B's node-role
  error changes only if B moves it.
- Both tools print `VersionBlock`; B's `version` gains the notice lines. The parity row is
  road piece 10.
- A drops `mustNotice`; B drops its two test copies.
- B deletes `lockedWriter`.
- The tools' fake runners move to `runnertest` (`Match`, `ContextScript`, `NoAttach`,
  `Recorder`) and `kubetest.CanI`; their fake sleeps to `watchtest.StopAfter`; their rewrite
  loops to `goldentest.File`, each keeping its own flag. B's compare becomes blind to CRLF in
  the committed file. A's two ASCII loops allow a tab and DEL, so each is checked before it
  moves to `CheckASCII`.

## Not in this plan

The `output` package (plan AC). Any change to A or B. `AssertASCII` stays in `noticetest`.
`Exec.Announce` keeps its signature. `Options.Now`, `CheckInterval` and the other removals
and renames stay with road piece 11.

## Verification

`./scripts/dev.sh all scan`, `./scripts/dev.sh cov` against the floor of 99.9%, and
`DEV_RACE=1 ./scripts/dev.sh test` for the frame writer and the recorder.

## AB as built (2026-12-11)

Built by two Sonnet agents side by side (AB1, AB2) and a third for the docs, reviewed in the
session.

- Everything in AB1 and AB2 is built as written above. New exported names: `Prompter.Choose`
  and `ChoiceError`; `Set.Resolve`; `notice.VersionBlock` and `notice.Must`;
  `runnertest.Script`, `Fake.ContextScript`, `Fake.NoAttach`, `Call.HasToken`,
  `Call.HasTokens`, `Rule`, `Match` and `Recorder`; `kubetest.Probe` and `kubetest.CanI`;
  `watchtest.StopAfter`; `goldentest.File` and `goldentest.CheckASCII`.
- `Choose` words the no-choices error "confirm: Choose needs at least one choice; pass the
  options to offer", and checks it before the terminal test.
- `notice.Must` panics with the text "notice.Must: " and `New`'s error.
- `Fake.NoAttach` is checked before the files, so an unexpected `Attach` fails whatever it
  was handed.
- `goldentest.File` with `update` true returns the read error for a path that exists and
  cannot be read (a directory), and writes nothing over it.
- Changed in review: `watchtest.StopAfter` returns `context.Canceled` when the `cancel` it
  was given belongs to another context, so the loop still ends; one test added
  (`TestStopAfterCancelOfAnotherContext`). An unused import left in
  `containerart/compose/fixtures_test.go` was removed.
- In the module's own tests: the four golden comparisons call `goldentest.File` with
  `update` false, `readGolden` is gone from `containerart/compose` (unused), `TestKindGoldens`
  checks "differs between two writes" on its own line, and `paritydoc`'s `TestBodyShape`
  calls `goldentest.CheckASCII`.
- Tests: 38 new test functions and two new test files; the catalogue is 135 test files and
  1146 test functions.
- Gates, run in the session under the owner's exception: `./scripts/dev.sh all scan` (build,
  vet, test and scan OK, no vulnerabilities), `./scripts/dev.sh cov` (99.9%, every new
  function 100%, the same seven older functions below 100%), and
  `DEV_RACE=1 ./scripts/dev.sh test` (OK). Nothing was run on Windows.
