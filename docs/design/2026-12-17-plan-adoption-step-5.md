# Plan AH, step 5: files and test support

The fifth go-ahead note of the round planned in [plan AH](2026-12-12-plan-adoption.md).
Drafted 2026-12-17. The three choices were answered 2026-12-18: "1A. 2A. 3B, but use a generic
implementation that A (and B) can use? possible?". Two follow-ups were answered the same day:
"module" (the default answers to M's own client commands live in M) and "one commit, but run
the devops multiple times to compartmentalize the changes" (How it is built). Approved
2026-12-18 ("start").

A is solmq-conn-util, B is solace-util, M is this module. The session read the code on
2026-12-17 at M f277817, A 38aa220 and B db866a1, and read the fakes again on 2026-12-18 at
the same commits of A and B. The choices with samples are in
`erika-fb-tmp/road11-step5/01-choices.md`.

## Decided before

- S11 (2026-11-17): a `generate` output takes its mode from the umask, like a shell redirect,
  for every output, secrets included; a symbolic link is refused; the file is written beside
  the target and renamed. The cost was named and accepted: under umask 022 an output that
  holds a Secret or a password is readable by every user of the host. The question "overwrite?"
  stays in each tool.
- Q5 (2026-11-17): an installed unit is 0600, its directory 0755.
- Plan W (2026-12-10): the package `atomicfile`; a failed rename on Windows fails at once; the
  reader form `InstallFrom` for A's jar download. Its table "W effect on the tools" names every
  write site.
- Plan X (2026-12-10): `goldentest.Diff` takes `(got, want)`; `cataloguetest` in both tools.
- Plan AB (2026-12-11): `goldentest.File` with each tool's own flag; the fake runners move to
  `runnertest`, the fake sleeps to `watchtest`, the probe answers to `kubetest`. A's two ASCII
  loops are checked before they move to `CheckASCII`.
- Plan AA (2026-12-11): A's `vt_windows.go` and `ignoreInterruptWhileAttached` are checked for
  removal here.

## What the check found

- **M needs four small pieces of test support for choice 3B** (Part M). Every other function
  this step calls is built.
- **A writes files in five places.** `emit` (`generate -o`), `runner.WriteFile` (the unit),
  `examples.Write`, `libs.writeAtomic` (jars), and the tests that regenerate documents.
- **B writes files in three.** `emitOrWrite` (7 callers: `generate` of both scopes,
  `examples`, `convert`, `export-config`), `writeArtifact` (the unit and the sysctl drop-in),
  and the `keepYAML` branch of `DeployBroker`, which no command reaches.
- **A's terminal code repeats M's.** `clientcore.Attach` already turns on escape processing for
  a terminal session and catches Ctrl-C for every session. A does both again around it.
- **Both catalogues nearly pass.** By a count that follows `cataloguetest`'s rules: A has 73
  test files and 1138 functions, all listed, and lacks the totals sentence and the package
  table. B has 100 files and 1818 functions; its totals say 1819 because they count `TestMain`,
  and two rows name two tests each.
- **The ASCII loops can move.** Neither the four completion scripts nor the status script holds
  a tab or DEL, the only bytes `CheckASCII` refuses and the loops allow.
- **The fakes.** A has 11 hand-written runners and B has 4, with 4 more in B that embed one of
  them or wrap `runner.Echo`. None calls `runner.CheckRun`, so a command the real runner would
  refuse passes in a test. About 1350 test lines read a recorded call (680 in A, 674 in B).
  `runnertest` is used in 1 test file of A and 3 of B; `kubetest` in none.
- **Both tools work round the same four gaps** in their fakes: a queue of answers that falls
  back to a default when it runs out (A `queueRunner`, `streamRunner`, `attachRunner`; B
  `recRunner`); separate queues for captured, streamed and attached calls (A `streamRunner`,
  `attachRunner`; B through `legacyMethod`); a filter on the recorded calls (A `callsWith`);
  and default answers to commands M's own clients send: `auth can-i` (A `defaultAnswer`, B
  `opRunner`, `recRunner`), `kubectl version -o json` (B `opRunner`, `recRunner`), the namespace
  read (A `defaultAnswer`), `systemctl show -p ExecStart` (A `defaultAnswer`) and
  `podman version` (A `liveRunner`, `podmanDeployRunner`). `kubetest.CanI` already answers the
  first.
- **A's `generate` has no `--no-prompt`.** Only `deploy` and `remove` register the flag, so
  `generate --no-prompt` is an unknown flag there (exit 2).

## What changes for a user

| | A | B |
| --- | --- | --- |
| `-o` file, mode | 0600 to the umask's (0644 under 022) | the same |
| `-o` on a symbolic link or a device (`/dev/stdout`) | refused; today it is written through | refused already; a device is new |
| `-o` on an existing file | asks, as B does (1A); today it overwrites | asks, as today |
| A `-o` write that fails half-way | the old file stays whole | as today |
| Installed quadlet unit | 0644 to 0600, written by rename | 0600 as today, now by rename |
| `examples` files | mode by umask; a link is refused | mode by umask, through `-o` |
| Downloaded jars | 0644 as today; a link in the directory is refused, today it is replaced | - |
| Sysctl drop-in | - | 0600 as today, now by rename |

In both: replacing a file needs write permission on its directory, and the new file belongs to
whoever ran the tool.

An unchanged unit is not rewritten, so an old 0644 unit keeps its mode until its text changes.
The artifact step changed every unit's text, so the first deploy after the upgrade writes it.

## Part M

Test support only: nothing a tool's user sees changes. Every piece is used by both tools.

1. `runnertest.SeqThen(rest Script, replies ...Reply) Script`: call n gets `replies[n]`; a
   call past the end goes to `rest` with its own n, and with a nil `rest` gets the zero Reply.
2. `runnertest.ByKind(captured, streamed, attached Script) Script`: an attached call goes to
   `attached`, a call whose stdout is `os.Stdout` to `streamed`, and every other call to
   `captured`. Each script counts its own calls from 0, so a test queues each kind apart. A nil
   script gives the zero Reply. It is safe for concurrent calls. `Call.Streamed()` reports the
   same test, for assertions.
3. `Fake.CallsWith(tokens ...string) []Call`: the recorded calls that hold every token, by the
   rule of `Call.HasTokens` (whole tokens, in the given order).
4. Default answers to the commands M's own clients send, each in the test package of its client
   and each a script with a `rest`, as `kubetest.CanI` is:
   - `kubetest.Version(rest)`: `kubectl version -o json` answers a healthy cluster.
   - `kubetest.Namespaces(rest)`: the namespace read (`get namespace <ns> --ignore-not-found
     -o name`) answers `namespace/<ns>`, so the namespace exists. This replaces plan AB's "that
     stays a rule the tool adds with `Match`" on the owner's word "module" (2026-12-18).
   - `systemdtest.UnitProgram(rest, program)`: `systemctl show <unit> -p ExecStart` answers
     the ExecStart line of program; "" answers `/usr/bin/podman`.
   - `podmantest.Version(rest, version)`: `podman version --format {{.Client.Version}}`
     answers version; "" answers 5.8.2, above every floor M holds.

   Each answer is tested through the client that sends the command, as
   `TestCanIThroughRbacRun` does, so a change to a command's shape fails in M, not in a tool.
   `podman/podmantest` and `systemd/systemdtest` are new and import `runner/runnertest` only.
   A tool chains them once, with its own answers in front:

```go
defaults := kubetest.CanI(kubetest.Namespaces(kubetest.Version(nil)))
f := &runnertest.Fake{Script: runnertest.SeqThen(defaults,
	runnertest.Reply{Stdout: "deployment.apps/x\n"},
	runnertest.Reply{Stderr: "Error from server (Forbidden)\n", Code: 1},
)}
```

## Part A

1. `emit` calls `atomicfile.Output`. By choice 1A it calls `atomicfile.Check` first and asks,
   and `generate` takes `--no-prompt`.
2. The unit is written with `atomicfile.Install(path, content, quadlet.FileMode)`;
   `runner.WriteFile` and its tests go. What they held (nested directories, a blocked parent, a
   directory at the target) is `atomicfile`'s own test; A keeps one test that the installed unit
   is 0600, over an existing 0644 unit too.
3. `examples.Write` keeps the directory, the skip and `--force`, and uses `Check` and `Output`.
4. `libs.writeAtomic` becomes a checking reader handed to `InstallFrom(dst, r, 0o644)`. The
   reader hashes and counts as it is read and returns the error in place of end of file, so the
   cap, the empty body, the length, the checksum and "no length and no checksum" all stop the
   write before the rename. Every test of these rules stays, with its message.
5. `vt_windows.go`, `vt_other.go` and `ignoreInterruptWhileAttached` go.
6. Tests: the three `lineDiff` copies and `itoa` go for `goldentest.Diff` (7 calls, the argument
   order turns round; `quote` stays, the goldens are built with it); the rewrite loops for
   `docs/commands.md`, `docs/abbreviation.md` and the completion scripts go for `goldentest.File`,
   on the flag they have; `sleepAfter` goes for `watchtest.StopAfter`; the two ASCII loops go for
   `CheckASCII`. The two goldens embedded in the generator page keep their own loop and take `Diff`.
7. `docs/test.md` gains the totals sentence and the package table, and `cataloguetest.Assert`
   replaces `TestTestCatalogSnapshotInSync` and its four self-tests. The count of case rows
   goes: nothing would hold it true any more.
8. The fakes by choice 3B. All 11 hand-written runners go. Each test builds a `runnertest.Fake`
   whose script is one of A's answer functions chained to M's defaults: `liveScript(...)` in
   place of `liveRunner`, and so on for `podmanDeployRunner`, `probeRunner`, `occupiedRunner`,
   `fakeRunner`, `queueRunner`, `inspectRunner`, `funcRunner` and `targetRunner`.
   `streamRunner` and `attachRunner` become `ByKind`, and the interrupt case a `ContextScript`.
   `defaultAnswer` goes for M's defaults; the answer `out` to an unscripted call stays in A's
   scripts where a test reads it. Reads of `.calls[i].argv`, `.stdin` and `.env` become
   `Calls()[i].Argv`, `Stdin` and `Env`; `callsWith` becomes `CallsWith`; `noAttach` becomes
   `NoAttach`. Any use of `callsWith` that relies on another token order is rewritten.

## Part B

1. `emitOrWrite` keeps its question and calls `atomicfile.Check` before it and `Output` after.
   A link is still refused before anything is asked.
2. `writeArtifact` keeps the preview line and the "already up to date" skip, and calls `Install`
   with 0600.
3. `keepYAML` goes, by choice 2A: the parameter of `DeployBroker`, its branch and
   `brokerYAMLFile`.
4. Tests: the two `firstDiff` copies go for `goldentest.Diff`; the rewrite loops that compare a
   whole file go for `goldentest.File`, each on its package's `-update`; the block of the
   generator page keeps its own loop; the two `mustNotice` copies go for `notice.Must`;
   `stopAfter` goes for `watchtest.StopAfter`.
5. `docs/test.md`: the two rows are split, the totals become 1818 and 296 (then this step's own
   changes), and the sentence on `TestMain` says it is not counted. A new test calls
   `cataloguetest.Assert` with `tmp` skipped.
6. The test that pins 0600 on an overwritten `export-config` file turns into one that pins the
   umask's mode.
7. The fakes by choice 3B. The four runners go (`opRunner`, `capRunner`, `recRunner`,
   `fixtureRunner`), and so do the four built on them or on `runner.Echo`
   (`interactiveFailRunner`, `runFailRunner`, `covApplyRunner`, `badJSONRunner`). Each test
   builds a `runnertest.Fake` whose script is one of B's answer functions chained to M's
   defaults; the queues of `recRunner` become `SeqThen` inside `ByKind`. The three copies of
   `legacyMethod` and the method names in the recorded calls go: an assertion on `Output` or
   `Run` reads `Call.Streamed()`, one on `RunInput` or `RunEnv` reads `Stdin` or `Env`, and
   one on `RunInteractive` reads `Attach`. B's `fakeTransport` and the three error transports
   fake B's own transport interface, not a runner, and stay. Plain uses of `runner.Echo` stay.

## Docs

- A: `docs/DESIGN.md` (two places), `docs/operations.md` and `docs/troubleshooting.md` say `-o`
  writes 0600; they say instead that the file takes the umask's mode, that `generate config`
  and `generate --platform kubernetes` put secrets in it, and to set `umask 077` first on a
  shared host.
- B: `docs/operations.md` (four places) and `docs/configuration.md` the same, for
  `broker generate` on Kubernetes, `operator generate`, `convert` and `export-config`.
- By 1A, A's `generate` help and `docs/commands.md` state the question, and the parity body
  gains a row for an existing `-o` file.
- M: `docs/developer.md` gains the build-order row for step 5, the package table rows for
  `podman/podmantest` and `systemd/systemdtest`, and both names in the list of test-support
  packages; `kubetest`'s package comment drops "it adds no rule of its own for `get namespace
  <name>`"; `docs/test.md` lists the new tests.
- Both tools' `docs/test.md`.

## Settled here without a question

- The overwrite question is asked after rendering, as B asks it: a file that cannot be rendered
  asks nothing.
- `noticetest.AssertASCII` stays where it is (plan AB).
- B's `diagnostics` makes its own 0700 directory and `docker cp` fills it; neither is a file
  write of this kind.
- No smoke row is added: plan W's rows (umask, Windows rename, a full disk) and the attach rows
  of step 3 cover it. All stay parked.
- M ships no combined default script: each client's test package holds its own answers, and a
  tool chains the ones it needs in one function. The names `SeqThen`, `ByKind`, `CallsWith`,
  `Streamed`, `Version`, `Namespaces`, `UnitProgram`, `podmantest` and `systemdtest` are the
  session's; the owner may rename any at approval.

## Choices, answered 2026-12-18

| # | Choice | Answer |
| --- | --- | --- |
| 1 | Does A ask before `-o` overwrites a file | 1A: yes, as B does |
| 2 | B's `keepYAML` write, which no command reaches | 2A: remove it |
| 3 | How far the fake runners move | 3B: the tools' fakes go and every test uses M's `runnertest.Fake`, with the gaps both tools share filled in M (Part M) |
| 3a | Where the default answers to M's own client commands live | M, in each client's test package |
| 3b | Commits and gates | one commit per repo; the gates run after every stage (below) |

## How it is built

One commit per repo, as in every step. Inside a tool the work runs in stages, and the session
runs the gates after each stage, so a failure points at one stage's diff (owner 2026-12-18).

| Stage | Repo | What | The session runs |
| --- | --- | --- | --- |
| M | M | Part M and the parity row | `./scripts/dev.sh all scan` |
| 1 | A, B | Parts A and B without the fakes: files, 1A, 2A, `goldentest`, `watchtest`, `cataloguetest`, the ASCII checks, A's terminal code, the docs | `./scripts/dev.sh all scan`, the regen |
| 2 | A | `fakeRunner`, `queueRunner`, `funcRunner` (the shared defaults land here) | `./scripts/dev.sh test` |
| 3 | A | `liveRunner`, `probeRunner`, `podmanDeployRunner` | `./scripts/dev.sh test` |
| 4 | A | `occupiedRunner`, `inspectRunner`, `targetRunner`, `streamRunner`, `attachRunner` | `./scripts/dev.sh test` |
| 2 | B | `recRunner`, `covApplyRunner` (`internal/k8s`) | `./scripts/dev.sh test` |
| 3 | B | `fixtureRunner`, `badJSONRunner` (`internal/k8s`) | `./scripts/dev.sh test` |
| 4 | B | `opRunner`, `interactiveFailRunner`, `runFailRunner` (`internal/cli`), `capRunner` (`internal/container`) | `./scripts/dev.sh test` |
| last | A, B | `docs/test.md` and the catalogue | `./scripts/dev.sh all scan`, the regen, the coverage floor |

Each fakes stage (2 to 4) also passes three checks before the next starts:

- The checks per test file (`t.Error`, `t.Errorf`, `t.Fatal`, `t.Fatalf` and the assert
  helpers) are counted before and after; no count drops unless the note names why.
- The session breaks one scripted answer of the stage, runs `./scripts/dev.sh test` to see the
  test that reads it fail, and restores it.
- The session reads the stage's diff in full.

Agents, all Sonnet (the work is mechanical): one for Part M, one per tool. Part M and stage 1 of
both tools start together; a tool's stage 2 waits until Part M is gated. Each tool's agent is
continued from stage to stage, so it keeps what it learned. Agents run no `go`, no `gofmt -w`
and no engine, and use git read-only. Coverage floors are the last recorded totals: M 99.9%,
A 96.5%, B 98.1%. A and B lose tested fake code, so a total can move either way; the note will
name the cause if one drops. The owner commits M first, then A and B.

## As built (2026-12-18)

Built by three Sonnet agents in the stages above; the session reviewed every diff and ran every
gate. All three repos are green: build, vet, test and scan; the regen in A and B; coverage M
99.9%, A 96.5%, B 98.1%. Not committed.

- M: Part M as written, the parity row, and one fix found by B's stage 4: `Call.Streamed()`
  compared `os.Stdout` when the record was read, so a test that swaps `os.Stdout` around a call
  read a streamed call as captured. The Fake now records it when the call is made. The
  build-order row is `AH5` (plan AH, step 5), not a new plan letter.
- A: Part A as written. The unit write names its step ("writing the quadlet unit <path>: ...").
  The five self-tests of the old snapshot check went for `TestTheCatalogueMatchesTheTests`
  (73 files, 1138 tests); that removed the only 16 checks of the step. The regen wrote the six
  changed goldens at 0644 through `goldentest.File`; the session set them back to 0755, the
  mode A keeps on 138 tracked files, so the commit carries no mode change.
- B: Part B as written. `TestConvertWriteError` pins atomicfile's wording for a missing
  directory. `TestCatalogueMatchesTheTests` is new (101 files, 1820 tests; `TestMain` is not
  counted). The two rows that named two tests are split.
- Fakes: every hand-written runner in A (11) and B (8) is gone and every test runs on
  `runnertest.Fake`. Check counts per test file are unchanged in every stage, and in each stage a
  broken scripted answer made its test fail. What the tools kept for their answers:
  - A: answer functions (`defaultScript`, `queueScript`, `failingFake`, `streamFake`,
    `attachFake`, `occupiedFake`, `newInspect`, `newTargetFake`) and three structs that embed
    `runnertest.Fake` with their answer fields beside it (`liveFake`, `probeFake`,
    `podmanFake`), because tests change those fields after building.
  - B: description values with a script method (`replies`, `fixtures`, `ops`, the `cap*`
    layers); the Fake records, `ByKind` splits the kinds and `kubetest.CanI` and
    `kubetest.Version` answer the probes and the version read.
  - Open with the owner: keep these shapes, narrow A's three embedding structs to descriptions,
    or dissolve every answer type onto `SeqThen` and `ByKind`.
