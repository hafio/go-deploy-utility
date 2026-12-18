# Plan AH, step 5 follow-up: the common test support moves into the module

A follow-up to [step 5](2026-12-17-plan-adoption-step-5.md) of
[plan AH](2026-12-12-plan-adoption.md). Drafted 2026-12-18. The four choices were answered the
same day: "all A choices" (1A, 2A, 3A, 4A). The scope was not answered; the note keeps to test
support. Approved 2026-12-18 ("yes").

A is solmq-conn-util, B is solace-util, M is this module. Step 5 was committed 2026-12-18
(M 9a30e73, A 079a52e, B 8a10693). Asked whether the tools keep their own answer types, the
owner answered: "consolidate all common stuff into library". Read here as: every test helper
both tools write for the same job, and every helper that repeats one M already has, moves into
M's test packages; what encodes a product's own commands or JSON stays in the tool. Production
code is not in this step: what the tools still share there is the round's last step. The
choices with samples are in `erika-fb-tmp/road11-step5b/01-choices.md`.

## What the check found

A Sonnet agent read every test file of A and B at the commits above (read-only); the session
checked its file and line claims. Counts are uses in the test files.

| Job | A | B | M today |
| --- | --- | --- | --- |
| Capture stdout and stderr around a call | `captureStdout`, `captureStderr` (205) | `capture`, `captureStdout`, `captureStderr` in `internal/cli`, a second `captureStdout` in `internal/engine` (145) | none |
| Write a test file | `write` twice (204), `writeMode` (15) | `writeFile` twice (32) | none |
| Check a file's mode, the umask's mode | inline | `assertMode` (6), `umaskMode` (4) | none |
| An error that is a command's exit status | `exitCoded`, `asExit`, `exitCodeErr` (24) | `exitFailure`, `injected` (16) | `exitcode.Exited`, which carries no message of the test's |
| A failed call's reply: the text on both streams, exit 1 | `failReply`, `failFromScript` (10) | `replies.failText` (4) | none |
| What kind of call it was | inline `Streamed()`, `Attach` | `via*` three times (149), `captured` (71), `shapeOf` | `Call.Streamed`, `Call.Attach` |
| The program and its arguments | `Argv` | `argsOf` (181), `opCall` and `capCall` views | `Call.Argv` |
| The last call, a call list for a failure message | none | `lastCall` twice, two shapes (51); `dumpCalls` (97) | none |
| Whether a command ran | `ranPrefix` (3), `containsToken` (62) | `hasCall` with three meanings (134) | `Call.HasToken`, `Fake.CallsWith` |
| Two call lists alike | `sameCommands` (3) | `eqArgs` twice (106) | none (`slices.Equal` for argv) |
| The permission probes a command made | `canIAsked` (9) | `afterPreflight`, `afterPreflights`, `probedNamespace` (68) | `kubetest.CanI` answers them; nothing reads them |
| A stand-in for podman's program resolver | `fakeResolve` | `fakeProgramResolver` | none |
| The unit's ExecStart text | `unitExecStart` | `unitExecStart`, `unitProgram` | `systemdtest.UnitProgram` |

What stays in each tool, because it answers a product's own commands or reads its own JSON:
A `occupiedFake`, `podmanFake`, `liveFake`, `probeFake`, `newInspect`, `newTargetFake`, `verbs`,
`creates`, `removesSecret`, `withPrompter`, `testApp`; B `replies`, `fixtures`, `ops`, the `cap*`
layers, `podmanHost*`, `failApplies` and the env file writers. A's `funcScript` and the
`attachExits` and `runFails` of B are one line of `ByKind` or a Script each, so they stay too.

## Part M

1. `runner/runnertest`, the call: `Call.Name()` (`Argv[0]`), `Call.Args()` (`Argv[1:]`),
   `Call.Captured()` (neither streamed nor attached), `Call.Kind()` (choice 1),
   `Call.HasPrefix(argv ...string)`; on the Fake, `Last()` (the zero Call when none) and
   `Dump()` (one numbered line per call, kind and argv, stdin never shown, since it may hold a
   secret); `SameCalls(a, b []Call) bool` (Argv, Stdin and Env, in order; the writers are not
   compared).
2. `runner/runnertest`, the replies: `Exit(msg string, code int) error` (an error with the test's
   message whose `ExitCode()` is code, as a command that ran and failed); `AsExit(err) error`
   (nil stays nil, an error that carries a status keeps it, any other is exit 1 with its text);
   `Fail(out string, err error) Reply` (out on both streams, `AsExit(err)`, as a real engine
   writes its reason to stderr); `FailFrom(rest Script, from int, err error) Script` (rest, but
   every call from index from fails with `Fail`).
3. `kube/kubetest`, the probes read back: `AskedBy(calls []runnertest.Call) []Asked` (a
   function cannot share the type's name) with
   `Asked{Verb, Resource, Name, Namespace string; AllNamespaces bool}` in the order made
   (Resource is the part of the target before "/", Name the part after it), and
   `After(calls []runnertest.Call) []runnertest.Call` (the calls after the leading probes).
   Each is tested through `rbac.Run`, as `CanI` is.
4. `podman/podmantest`: `Resolver(links map[string]string) func(string) (string, error)` for
   the program resolver: a listed program resolves to its value, an empty value is not found,
   any other program resolves to itself (choice 4).
5. Two new test-support packages (names by choice 2):
   - the streams: `Stdout(t, fn) string`, `Stderr(t, fn) string` and `Both(t, fn) (string,
     string)`: os.Stdout or os.Stderr is a pipe while fn runs, drained as it is written, and
     restored even when fn panics; a pipe or read error fails the test. Not for a parallel
     test, which the doc says. A call a Fake records meanwhile still reports `Streamed()`.
   - the files: `Write(t, dir, name, body) string` (0600, the path returned), `WriteFile(t,
     path, body, mode)`, `AssertMode(t, path, want)` (skipped on Windows) and `UmaskMode(t)
     os.FileMode` (the mode a new 0666 file takes under the process's umask, read from a file
     made in a temp directory; the umask itself is never changed).
6. Docs: `docs/developer.md` (the build-order row, the package table, the test-support list),
   `docs/test.md`.

## Part A and Part B

Each tool deletes its copies and calls M's: the capture helpers, the file helpers, the exit
errors, `failReply`, `failFromScript`, `containsToken` (`Call.HasToken`), `eqArgs`
(`slices.Equal`), `unitExecStart` and `unitProgram` (`systemdtest.UnitProgram`), the two
resolvers, the `via*`, `captured`, `argsOf`, `lastCall`, `dumpCalls`, `hasCall` and
`sameCommands` helpers, `canIAsked` and the `afterPreflight` family (onto `kubetest.AskedBy` and
`After`, the tool keeping a one-line assert where a test wants one). `useFakeRunner` in A, an
alias of `newFake`, goes. B's `opCall` and `capCall` views go once their readers use the Call's
own methods. A's three structs that embed the Fake by choice 3.

## Settled here without a question

- A helper used by one tool only stays in it unless it repeats something M has.
- Nothing in production code changes. No user-facing behaviour changes, so no doc outside the
  test catalogues and `docs/developer.md` does.
- The stream helpers swap a process-wide file, as both tools' copies do today; they are test
  support only and say they are not for a parallel test.

## Choices, answered 2026-12-18

| # | Choice | Answer |
| --- | --- | --- |
| 1 | The words `Call.Kind()` gives | 1A: M's own (captured, streamed, attached, with stdin or env) |
| 2 | Where the stream and file helpers live | 2A: two packages, `capturetest` and `filetest` |
| 3 | A's `liveFake`, `probeFake`, `podmanFake` (structs that embed the Fake) | 3A: narrow them to descriptions that build a plain Fake |
| 4 | The podman resolver stand-in | 4A: in M, `podmantest.Resolver` |

## How it is built

As step 5: one commit per repo, the gates after every stage (owner 2026-12-18).

| Stage | Repo | What | The session runs |
| --- | --- | --- | --- |
| M | M | Part M | `./scripts/dev.sh all scan`, `cov` |
| 1 | A, B | the streams, the files, the exit errors and replies, `containsToken`, `eqArgs`, the unit text, the resolvers | `./scripts/dev.sh test` |
| 2 | A, B | the call views, `hasCall`, `dumpCalls`, `lastCall`, the probes read back | `./scripts/dev.sh test` |
| 3 | A | choice 3 | `./scripts/dev.sh test` |
| last | A, B | `docs/test.md`, the catalogue | `./scripts/dev.sh all scan`, the regen, `cov` |

Each tool stage keeps the check count of every test file and passes a deliberate break, as in
step 5. Agents: Sonnet, one for M and one per tool, continued from stage to stage; the tools
start when M is gated. Coverage floors: M 99.9%, A 96.5%, B 98.1%.

## As built (2026-12-18)

Built by Sonnet agents (one for M, one per tool), gated by the session after every stage, one
commit per repo.

M:

- `runner/runnertest`: `Call.Name`, `Args`, `Captured`, `Kind`, `HasPrefix`; `Fake.Last`,
  `Dump` (numbered from 0, as `Calls()` is indexed; stdin and env never shown); `SameCalls`
  (nil and empty alike, as the runner treats an empty Env and Stdin); `Exit`, `AsExit`,
  `Fail`, `FailFrom`. The Kind words are `captured`, `streamed` or `attached`, then `+stdin`
  when Stdin is set (an empty stdin counts) and `+env` when the call has env entries. After
  the review, `AsExit` keeps the cause (`Unwrap`), so `errors.Is` reaches a wrapped error.
- `kube/kubetest`: the reader is `AskedBy` (a function cannot share the type's name), and
  `Asked` gained `Name`, the part of the target after "/", once A showed a named probe
  lost its name. It reads `-n <ns>` and `--all-namespaces`, the only forms `rbac` writes.
- `systemd/systemdtest.UnitProgram` answers only when the program is `systemctl`, as B's
  old fake did, so a wrong program is not covered up (found in the review).
- `podman/podmantest.Resolver`; the new packages `capturetest` and `filetest`.
- `docs/developer.md` (build-order row AH5b, package table, test-support list),
  `docs/test.md` (162 files, 1395 functions).
- Gates: `all scan` green; cov 99.8%, down from 99.9%. The four lines left uncovered can
  only run on another system or under a fault: a pipe that cannot be made, a pipe read
  that fails, the Windows return of `AssertMode` and a stat that fails on a file just made.
  Reaching them would need a hook held in a global, which the rules forbid.

A: the capture, file, exit and reply helpers, `containsToken`, `useFakeRunner`,
`unitExecStart`, `ranPrefix`, `sameCommands` and `indexOfCall` moved onto M. `failingFake`
stays as one line over `FailFrom`, `writeMode` as a write and a chmod, `fakeResolve` as a
`podmantest.Resolver` value. `liveFake`, `probeFake` and `podmanFake` no longer embed the
Fake: each is a description with a `fake` pointer it builds, whose script reads its fields
on every call (choice 3A). `canIAsked` keeps A's exact form, every token after `auth can-i`:
the review found that a form rebuilt from `AskedBy` hid an extra flag, so it stays A's.
Gates: `all scan`, regen and cov 96.5%; 73 files and 1138 functions.

B: the capture and file helpers, `exitFailure`, `injected`, `eqArgs`, `unitExecStart`,
`fakeProgramResolver`, the `opCall` and `capCall` views, `lastCall`, `dumpCalls`, `argsOf`
and `captured` moved onto M; the `via*` predicates, `hasCall`, `callCount` and a new
`isCall` stay as one line each over the Call's methods. `afterPreflight` keeps its exact
argv check (restored by the session); `afterPreflights` and `probedNamespace` read
`AskedBy` and compare verb, resource and name exactly (tightened after the review).
`replies.failText` and `withoutNamespaceStage` stay B's. Gates: `all scan`, regen and cov
98.1%; 86 files and 1447 functions.

Checks: the per-file count of `t.Error`, `t.Errorf`, `t.Fatal` and `t.Fatalf` lines drops
only inside the deleted helpers (A 6, B 13). Each stage passed a deliberate break, among
them `TestDeployPodmanSeamWritesUnitsAndStarts`,
`TestExportConfigWithOutWritesFileAndReportsOnStdout`, `TestKubernetesProbeSets`,
`TestDeleteBrokerNoPurge`, `TestDeployBrokerApply` and
`TestDeployPodmanUnchangedRunningIsLeftAlone`. Three Sonnet reviewers then read every diff
line; their findings were fixed as above, or left with a reason: B's resolver lists only
the programs its tests use, and `kubetest.After` finds `auth can-i` anywhere in argv
(only a malformed probe would tell).
