# Plan AH, step 4: printing and exit codes

The fourth go-ahead note of the round planned in [plan AH](2026-12-12-plan-adoption.md).
Drafted 2026-12-15. The six choices were answered 2026-12-17 ("1A. 2A. 3A. 4B. 5B. 6B.").
Approved 2026-12-17 ("1. go ahead"). Built and gated the same day; see the three "As built"
sections.

A is solmq-conn-util, B is solace-util, M is this module. The code was read on 2026-12-15 at
M 31ddff7, A 6493a6b and B 5d863ab (both on `adopt/go-deploy-utility`) by two read-only
readers. Their reports, with every claim cited by file and line, are
`erika-fb-tmp/road11-step4/findings-a.md` and `findings-b.md`. The session checked the claims
the choices turn on. The choices with samples are in `erika-fb-tmp/road11-step4/01-choices.md`.

## Decided before

- Plan AH, row 4: `output` sinks, `Summary`, `Result`, `VersionBlock`, `Choose`, `Resolve`;
  `exitcodetest`; B deletes `internal/output`. Nothing in M first.
- Plan AC (the look, 2026-12-11): lower-case bracket tags of one width; `::` for a step, set
  to end under the `]`; further lines start with `>` and lose their leading spaces;
  `key : value` with the colons lined up; A1 (every report carries the tags); B1 (a value
  only read has no tag in a report and `[info]` in a check list); the `!!! WARNING` banner is
  not lifted and its caller prints a `[warn]` line; the closing line names the command and
  the platform, `[fail] deploy kubernetes: <reason>`; A's `note:`, `wrote:`, `exists` and
  `next:` become `[info]`, `[ ok ]`, `[skip]` and a plain `next:` line.
- Plan AD, D3 (2026-12-12): a list of checks ends with `--- summary ---...` and one closing
  line with every tally. E1 to E5, both tools the same: no command is 2; a declined question
  is 0 with a line; a `[fail]` row means exit 1, in a list and in a report; several instances
  and none named is 2; a follow ended by Ctrl-C is 0. The exit table of plan AD "Exit codes"
  holds every other row. `help <unknown>`, `auto-complete` with no shell and a `convert`
  source that does not convert are usage errors (2). B gains A's terminal check before an
  interactive session. `env file` and `platform` are `::` lines.
- Plan AE (2026-12-12): `output` counts (`Tally`, `Counting`) and prints the summary; R1 (a
  report ends with the summary too); S1 (eight rows in `exitcodetest`, none left out by a
  tool); B's `main` prints its error line only when `!output.Printed(err)`; a watch calls
  `Summary` in every frame and drops the returned error.
- The parity body's rules 22 (`version` prints the notice) and 23 (one look), and the table
  for rule 12, were worded in plan AD, list 1, to be applied when the behaviour lands.
- Plan AH, "Open choices", step 4: A's spinner and `--verbose`; which status conditions are
  `[fail]` and which `[warn]`; B's banner as `[warn]` lines. All three are choices below.

## What the readers found

- **A.** No use of `output`, `Choose`, `VersionBlock` or `exitcodetest` yet. 95 prints to
  stderr, 6 to stdout and 17 to other writers; seven helpers (`errExit`, `usageExit`,
  `usageExitEach`, `failFast`, `failAll`, `report`, `printWarnings`) carry about 100 of them.
  Tests: 189 capture sites, 73 lines that assert the old prefixes, 13 progress tests, 19
  `statusreport` tests. No golden file of an artifact changes; the help text changes, so the
  generated `docs/commands.md` and the completion goldens may.
- **A, exit codes.** Of the eight shared rows only "a wrong number of arguments" differs: six
  verbs take extra words and exit 0 (`version x`, `validate x`, `help a b`, `examples a b`,
  `generate config x`, `auto-complete bash x`). E4 differs (the instance picker exits 0,
  logs.go:220-224, shell.go:182-185); E2 differs for a declined status install (exit 1,
  status.go:1008-1013); the container view of `status` always exits 0; `--verbose --watch`
  prints a note and exits 0 (status.go:279-288). E5 already holds.
- **B.** `internal/output` (296 lines, 381 of tests) has 20 importers and about 230 calls; it
  maps onto M's `output` one to one apart from the banner. Raw prints outside it are few:
  `main.go:23` (`Error:`), the platform menu, `version`. 90 test lines in 14 files assert
  printed text; README, `CLAUDE.md` and five docs promise `==> ` and `[ OK ]`.
- **B, exit codes.** Three shared rows fail: no command exits 0 (the root has no `RunE`; a
  bare group, commands.go:70-73), a mistyped top-level command exits 1, `help <unknown>`
  exits 0. Beyond the shared rows: three declines exit 1 (operatorversion.go:162,
  operator.go:247, helpers.go:190) and about 18 print nothing; `status` with a `[fail]` row
  exits 0; `logs -f` ended by Ctrl-C ends by the signal; `convert` and `auto-complete` exit
  1 where the contract says 2; no terminal check before `cli` or `shell`.
- **B, status.** Its Kubernetes report already tags rows by one rule (internal/k8s/inspect.go:
  31-33): `[fail]` "needs intervention" (a pod `Failed` or `Unknown`, none ready, a condition
  false, a claim `Lost`), `[warn]` "exists, not there yet" (pending, short of replicas,
  restarts). Its docker and podman view tags nothing. A tags nothing in either view; its docs
  (docs/operations.md 7.5) promise exit 0 for a standby, an unhealthy container or a crash
  loop, and 1 for a missing or failed status script or a running workflow not connected.
- **M.** No gap blocks the step. `podman.OSResolver` calls `exec.LookPath` itself, not
  `runner.Resolve` (podman/program.go:18), so the two ways of finding a program differ in
  their refusals. `output.Printed` sees a `FailedError` inside `errors.Join` too, so a tool
  that joins a remedy to the summary's error loses the remedy (answered in A and B below).
  `KVBlock` has no indent, which matters for A's nested report (choice 6,
  answered: M gains one).

## Step 4 in M (first)

1. `podman.OSResolver` resolves through `runner.Resolve` and then follows the links, so the
   tools find a program by one rule (a match in the current directory and a relative result
   are refused with `Resolve`'s words). Its test gains the refusal rows.
2. The parity body: rule 12 gains the exit table of plan AD and the sentence on
   `exitcodetest`; rules 22 and 23 are added as worded in plan AD, list 1; the Output row of
   "Divergences" closes. Both tools copy the body in the same step. In the body they are rules
   17 and 18, since the body ends at 16 today; plan AD's rules 17 to 21 take the next free
   numbers in step 6. Rule 19 states choice 1. The row "A cancelled log follow" leaves the
   runner table (E5). Rule 23 gains two sentences: a declined question prints
   `[info] cancelled; nothing was changed` and no closing line (choice 5), and the rows of a
   group in a report are set two columns in under its heading, their tags staying in the first
   column (choice 6).
3. `output` gains one method (choice 6 b), and nothing else in it changes:

   ```go
   // Group prints title as the heading of a group of report rows, with no tag, and returns a
   // Sink whose KVRowAt and TaggedTable rows start two columns further in. The tags stay in
   // their column. Groups nest, each two columns further.
   func (s *Sink) Group(title string) *Sink
   ```

   - The returned sink shares the emitter and the tally of `s`; `Counting` keeps the indent.
     The heading is one write, is not counted, and is escaped as a section title is (rule 5).
   - Only the rows with a tag column move: `KVRowAt` (with `LevelNone` too) and
     `TaggedTable`. `KVRow`, `KVBlock` and `Table` stay at the left edge, and a leveled line,
     `Step`, `Line`, `Section`, `Result` and `Summary` print as before.
   - A further line of a value still starts with `>` in its own column and continues in the
     value column, which moves with the group. A nil sink discards.

   A tag never moves, so a reader scans one column for `[fail]`, and a value still cannot
   forge a tag.
4. docs/developer.md ("Printing through `output`", the counting table and the README row),
   and the docs/test.md rows.

## Step 4 in A and in B

Both tools, the same:

- Every print goes through `output`: one sink on stderr for progress and one on stdout for a
  command's own output and reports; a command that counts builds one `Tally` and hands
  `Counting(&t)` to both. A's `error:`, `warning:`, `note:`, `ok:` and B's `Error:` go.
- A command that changes something ends with `Result("<command> <platform>", err)`. `main`
  prints `Result("", err)` for an error not already on the screen (`!output.Printed(err)`),
  and each command wraps its error as `<command> <platform>: %w` so the closing line reads as
  plan AC draws it. The exit code still comes from `exitcode.Code`.
- A list of checks (`validate`) and every report (`status`, B's cluster report, the import
  verification, `copy`, A's `download`) end with `Summary`. A one-fact command
  (`semp-login-check`, `examples`) ends with `Result`.
- A failed check's remedy is printed on its `[fail]` row as `>` lines, not joined to the
  returned error, so `Printed` hides nothing.
- `version` prints `notice.VersionBlock` (rule 22). The platform menu is `Prompter.Choose`;
  the caller adds `; pass --platform instead` to a `NotTerminalError` or a `ChoiceError`.
- `:: env file` and `:: platform` lines (rule 23, plan AD); no other new step lines.
- The contract: `TestTheExitCodesFollowTheContract` over `exitcodetest.Assert`, every row.
  Help printed for an exit 2 goes to stderr.
- A declined question prints `[info] cancelled; nothing was changed` on stderr, with no
  closing line, and exits 0 (E2, choice 5). Every such question is asked before the command's
  first write, which is what makes the line true; an agent that finds one asked later reports
  it. The two declines that are not this line keep their rulings: a namespace kept is a
  `[warn]` line (B prints none today when the answer is no, ops_k8s.go:828), and A's declined
  status install is a `[skip]` row. A question with no terminal and no `--no-prompt` stays 1.
- `status` tags its rows by the table of choice 1, column a, and exits 1 on a `[fail]` row
  (E3); a watch ends with 0; `--output json` counts through a sink with a nil writer and
  prints no summary.

A only:

- The six verbs refuse extra words with exit 2. `--verbose --watch` exits 2 (the contract: a
  flag with no effect is a usage error); A's comment at status.go:279-287 argues for the note,
  so the change is named here.
- `validate` keeps exit 2 for an env-file or spec error (the contract: an invalid env file
  is 2, which is what B does before its checks) and 1 for a failed host check.
- `validate` prints on stdout, one row per check (choice 2), each `KVRowAt` with what was
  checked as the key: `env.yaml`, `workflows` (one row for all of them when each is valid),
  and `docker host` and `podman host` for the sections the file has. A check that finds
  something prints one `[fail]` or `[warn]` row per problem, keyed by the file or the host,
  in place of its `[ ok ]` row. A host check that cannot run until the file is fixed is a
  `[skip]` row (today it is left out without a word).
- The instance picker exits 2 (E4): the paste-able commands stay on stdout, and
  `[fail] logs kubernetes: 3 pods match and none was named` goes to stderr above them.
- A declined status install is a `[skip]` row and exit 0 (E2), the report says what it
  lacks; with no terminal it stays 1.
- `statusreport` returns rows with their level and `cmd` prints them, so the package stays
  pure and its tests stay on data. `runner.PodmanDeploy` takes a sink. The sinks reach the
  handlers through two writers on `app`, read at call time so `captureStderr` keeps working.
- The spinner stays as it is; `--verbose` prints `::` lines with the elapsed time in the text
  (choice 3).
- The report's groups (connections, health components, workflows, the components table, the
  block of one instance under `--details`) print through `Group` (choice 6). The health
  document of `--raw` goes through `Line`, which keeps its indent.
- docs/operations.md 7.5 is rewritten for choice 1: an unhealthy or stopped container and a
  crash loop are exit 1; a standby and a missing metrics API stay 0.

B only:

- `internal/output` is deleted; its 20 importers move to M's. B1 and rule 23 decide the
  echoes: in a report (`status`, the cluster report) a value only read loses its `[info]`
  (the status echoes, the "none found" `[info]` rows, the inspect cells); in a list of checks
  it is `[info]`, so the `info()` constructor (35 sites) stays and the docker and podman check
  echoes (untagged `KVRow` today) gain `[info]`. The reader proposed no tag for the check
  list too, which B1 does not allow. The `skipped (preview)` rows become `[skip]` and are
  counted. Broker and engine text printed with `Line` (the import diff, about 8 sites) moves
  onto marked rows with `>` lines (A1).
- The root gets a `RunE` and an argument check; a bare group is a usage error; B's own
  `help` command refuses an unknown topic (no match on cobra's error text). `auto-complete`
  with no shell and a `convert` source that does not convert are 2.
- The three declines that exit 1 and the 18 silent ones print the line of choice 5 and exit
  0: a decline travels as one error value to `leaf`, which prints the line, leaves the
  closing line out and returns nil. `Manager.cancelled` (manager.go:807-810) loses its second
  sentence.
- `status`: `podHealth` (internal/k8s/inspect.go:311-325) reads the waiting reason, so a crash
  loop is `[fail]` and a pod still being created stays `[warn]`; no pods at all for a deployed
  broker becomes `[fail]`; the docker and podman view gains tags (choice 1).
- `logs -f` (broker and operator) ended by Ctrl-C exits 0 (E5). `cli` and `shell` check for a
  terminal first and exit 1 naming the one-command form.
- The closing line comes from `leaf`, `dispatchLeaf` and the eight `wireExec` commands. The
  tally is a field on `Manager` and `Cluster`, set by the command.
- The operator-downgrade banner (choice 4): `[warn] the installed operator is newer than
  kubernetes.operator.image`, then `existing : 1.4.2` and `new      : 1.4.0` on `>` lines. The
  body and its test stay.

## Ruled or listed earlier, and in no step note

Found 2026-12-17 by holding plan AD's "Handed to road piece 11"
([plan AD](2026-12-11-plan-edit-lists.md)) against the notes of steps 1 to 4 and the code. The
owner was asked to add all five to this step, and answered "yes to all" the same day: G1, G2, G4,
G5, G6 and `--no-prompt` are built as the section "Follow-up" below says, and G3 is dropped.

| # | Tool | Item | Source | Where in the code |
| --- | --- | --- | --- | --- |
| G1 | B | a permission probe before `broker start`, `stop` and `restart` on Kubernetes | D1 a, ruled a1 and PA1 | internal/k8s/ops.go:122-240, no probe |
| G2 | B | `<engine> info` first on every docker and podman run | D1 b, ruled b1 and PB1 | internal/container/manager.go:239-256 runs `version` first; `Status`, `Logs`, `CLI`, `Shell` and the copies run none |
| G3 | B | a bad `--pod` is refused before the watch loop starts | plan X | internal/cli/commands.go:247-250, inside `withWatch` |
| G4 | A | no restart count when systemd cannot answer | D1 d, ruled d1 | cmd/solmq-conn-util/status.go:694-722 keeps the container's own count, always 0 |
| G5 | A | `validate` checks the engine before it asks `podman info` for facts | plan AD, finding | cmd/solmq-conn-util/runas.go:183-196, called from `hostChecks` |

One more, found while B was built (2026-12-17):

- **G6, B:** `broker deploy` on docker and podman asks its redeploy question after the host
  preparation (internal/cli/ops_container.go:76-87), which has by then run `mkdir -p`, `chmod`
  and `chown` on the data directory and logged in to the registry. Plan AD's rule 17 says every
  question is answered before the first write, and the declined line says nothing was changed.
  The order is the same before and after this step. Recommended: ask first, then prepare.

Answered the same day, beside them:

- **The status account's password** leaves the compose file and the ConfigMap for a secret
  ("ok to move to secret"). Its own small step after this one, with its own note: it changes
  artifacts and the status script, which reads the password back from `application.yml`.
- **`--no-prompt` where nothing is asked** ("standardize is my preference, so completely ignore
  or?"; "yes to all" to the recommendation): accept it everywhere and ignore it where nothing is
  asked. Before this it was refused with exit 2 on a Kubernetes deploy in both tools and on B's
  `broker perform assert-leader` there. B's refusal on deploy is also wrong on its own terms:
  that deploy asks one question, the restart for a renewed server certificate
  (internal/cli/ops_k8s.go:128), and only `--restart` can answer it without a terminal. With
  the recommendation `--no-prompt` answers it yes; with no terminal and no flag the deploy
  still leaves the broker running and warns. The exit table's row "a flag that has no effect"
  then names `--no-prompt` as its exception.

## Follow-up: G1 to G6 and `--no-prompt`

Approved 2026-12-17 ("yes to all") on the explainer `erika-fb-tmp/road11-step4/02-g1-to-g6.md`.
One more commit per tool. M changes only the parity body and this note.

- **G1, B.** On Kubernetes `ReplicasStart` and `ReplicasStop` probe `patch` on `statefulsets` with
  the subresource `scale`, which is what `kubectl scale` sends. `RestartPod` and `RestartRolling`
  probe `delete` on `pods`. Each is asked once, before the first change and after the question,
  the order `broker remove` uses.
- **G2, B.** `<engine> info` runs first on every docker and podman command: `status`, `logs`,
  `cli`, `shell`, `describe`, the copies, and the `configure` and `perform` commands that go
  through the exec transport. Once per command, and once per refresh under `--watch`, as A does.
  `validate` drops its `version` call, since `info` answers more; the compose check stays.
- **G3, B.** Dropped. M's `LoopFrames` ends at once on a usage error and draws nothing, so a wrong
  `--pod` under `--watch` already exits 2 before the first refresh.
- **G4, A.** When systemd gives no answer for an instance of the deployment, the restart count is
  unknown: `unknown` in the table, `(unknown: systemd did not report NRestarts)` in a detail row,
  no `restarts` field in the JSON. An unknown count is never `[warn]`. The JSON contract in
  `internal/statusreport/statusreport.go` asks for a new version when a field is removed, so
  `SchemaVersion` becomes 2.
- **G5, A.** `validate` runs `podman info` through the client's engine check before its first
  question to podman, and only when it has one to ask. No answer is one warning with the hint, in
  place of one per question; the questions are then skipped. What does not ask podman still runs.
- **G6, B.** `broker deploy` on docker and podman: the engine check, what only reads, the compare,
  the question, and only then the host checks that may repair, `mkdir`, `chmod`, `chown`, the DNS
  check, the registry login and the writes. A "no", and a run with no terminal and no flag, leave
  the host as it was.
- **`--no-prompt`.** A command that takes the flag takes it on every platform. A's `deploy` and B's
  `broker perform assert-leader` on Kubernetes ignore it. On B's `broker deploy` there it answers
  yes to the restart for a renewed server certificate. A command that asks nothing on any platform
  does not gain the flag. Unchanged: alone it never deletes a namespace or data, and it never
  approves the operator watching more namespaces.

### As built (2026-12-17)

One Sonnet agent per tool; the session reviewed both, ran regen and the gates. Gates: build, vet,
test and scan in all three; cov A 96.4% (1127 functions), B 98.1% (100 files, 1819 functions), the
new floor of B. M has no code change.

- **G1, G2, G4, G5, `--no-prompt`:** as above. In B the commands that go through the exec transport
  call `engineUp` (`internal/cli/ops_container.go`) after their own input is checked and before
  their question. A standalone `assert-leader` or `redundancy-test`, and one on the monitor, reach
  no engine and check none. The replication commands check the engine first.
- **G4:** a container that `--all` lists and the env file does not name keeps the engine's count.
- **G5:** a `podman.runAs` that needs a subordinate id range was an error in `validate` when podman
  did not answer. It is now part of the one warning.
- **G6:** the preparation (`PrepHost`) runs inside `Deploy`, after the answer. A step of it that
  fails ends the deploy before its first write.

## Settled here without a question

Each follows a ruling above or is a point of construction with one sensible answer.

- `main` prints errors through `Result("", err)`, not a word of its own: plan AC's closing
  line is the one form of a failure.
- Help on stderr when the exit is 2: an exit 2 is an error and stdout stays clean for a
  script; A already does it.
- Remedies on the `[fail]` row: rule 23 puts further lines on `>`, and it keeps one source.
- A's validate exit split, the six verbs, `--verbose --watch`: the contract table and S1.
- A's declined install as `[skip]` and exit 0: E2 says 0 everywhere; the reader recommended
  `[fail]`, which E2 does not allow.
- The picker form: E4 keeps the picker; the `[fail]` line is the closing-line rule.
- One tally per command, the tally on `Manager` and `Cluster` (B), writers on `app` (A),
  `statusreport` as rows (A), `PodmanDeploy` with a sink (A): construction.
- `OSResolver` through `Resolve`: one rule for finding a program (reuse before reinvent).

## Choices for the owner

Each with samples in `erika-fb-tmp/road11-step4/01-choices.md`. Recommended first. All
answered 2026-12-17: "1A. 2A. 3A. 4B. 5B. 6B."

1. **Which status conditions are `[fail]`** (both tools; a `[fail]` row makes `status` exit 1).
   - a) "Needs intervention", B's Kubernetes rule for every platform and both tools, with a
     crash loop counted as needing it: a stopped, exited or missing container or pod, a pod
     `Failed`, none ready, an unhealthy container, a crash loop (`restarting`; `waiting` with
     an error reason such as `CrashLoopBackOff` or `ImagePullBackOff`), a condition false,
     health `DOWN`, a status script not run, a running workflow not connected. `[warn]` for
     "not there yet" (starting, `ContainerCreating`, short of replicas, restarts while
     serving, image differs). Plan AC's approved screen 4 draws a crash-looping pod as
     `[fail]`. A's docs/operations.md 7.5 changes.
   - b) As a, but a crash loop is `[warn]`, as B's `podHealth` reads a running pod that is not
     ready today (internal/k8s/inspect.go:309-323).
   - c) Only what exits 1 in A today is `[fail]` (the status script, a running workflow not
     connected); every container and pod condition is `[warn]` at most, in both tools, so
     B's Kubernetes report loses its `[fail]` marks and `status` exits 0 for a stopped
     instance.

   **Answered: a.**
2. **A's `validate` rows.**
   - a) As B's check: one row per check, `[ ok ]` rows included, on stdout.
   - b) Problems only, on stdout.
   - c) Problems only, on stderr, as today.

   **Answered: a.**
3. **A's spinner and `--verbose`** (both exist only in `status`).
   - a) Keep the spinner as it is (stderr, terminal only, off under `--watch`); `--verbose`
     prints `::` lines with the elapsed time in the text.
   - b) Drop the spinner; `--verbose` prints the `::` lines; silent otherwise.
   - c) Drop both; always print the `::` lines.

   **Answered: a.**
4. **B's operator-downgrade banner as a `[warn]` line.**
   - a) `[warn] operator downgrade`, then `existing` and `new` on `>` lines.
   - b) A sentence first: `[warn] the installed operator is newer than
     kubernetes.operator.image`, then the same two lines.

   **Answered: b.**
5. **The line of a declined question** (both tools, E2).
   - a) The closing line: `[skip] remove kubernetes: cancelled; nothing was changed`.
   - b) `[info] cancelled; nothing was changed`, and no closing line.
   - c) A line worded for each action, as A prints today (`remove: cancelled`).

   **Answered: b.**
6. **A's nested report rows** (workflows, connections and health components under an
   application block).
   - a) Flattened to `key : value` rows with a prefix (`workflow 0 : running`,
     `binder solace : UP`), each tagged; no change in M.
   - b) M gains an indent for key and value rows, and the groups stay nested.
   - c) Nested lines printed with `Line` and a hand-made indent, untagged.

   **Answered: b.**

## As built in M (2026-12-17)

One Sonnet agent (`Group`, `OSResolver`, their tests and docs); the session wrote the parity body.
Gates: build, vet, test, scan (no vulnerabilities), cov 99.9% (158 files, 1348 functions).

- `Group` and `OSResolver` as designed above.
- `paritydoc/body.md`: the exit table in rule 12, new rules 17 (`version`), 18 (the look) and 19
  (`status`); the Output row and the row on a cancelled follow are gone.
- docs/smoke.md (the `host-gateway` row) and docs/todo.md (items 16 and 20 closed) were stale.

## As built in B (2026-12-17)

Two Sonnet agents in parallel, then one round of fixes after the session's review. The session
copied the parity body and ran regen: only `docs/commands.md` changed, one sentence. Gates: build,
vet, test, scan, cov 98.0%, the floor (99 files, 1808 functions).

- `internal/cli/closing.go` is the one ending of a command. The kind of ending is declared where
  the command is built: a closing line (the default), a summary, its own, only with `--out`, or
  none. The line names the command without `broker`: `[ ok ] deploy podman`.
- `engine.ErrDeclined` carries a declined question. `Cluster`, `Manager` and `Ops` count into a
  `Tally`; a list returns an error only when it could not run to its end.
- Kubernetes `status`: the waiting reason of every container and init container is read, and a
  stuck one wins. No pods for a deployed broker is `[fail]`.
- docker and podman `status`: the state and health rows are judged; a running container that has
  restarted is `[warn]`. `--all` judges each container once, in its table.
- The detail of an import difference is an `[info]` row with the lines behind `>`, since the table
  above it already counts the `[fail]`.
- `CLAUDE.md` of B: two passages that named `internal/output` now name the module's `output`.

## As built in A (2026-12-17)

Two Sonnet agents in parallel, then one round of fixes after the session's review. The session
copied the parity body; regen changed nothing. Gates: build, vet, test, scan (no called
vulnerabilities), cov 96.4% (1122 functions), above the 96.3% floor.

- `cmd/solmq-conn-util/print.go` holds the sinks, `finish`, `declined` and the failure helpers.
  Every failure is one line, `[fail] deploy docker: <cause>`, with further problems behind `>`.
- The output of kubectl, docker and podman shows as it happens, on stderr. The one text not shown
  before is kubectl's `namespace/<name> created`.
- `statusreport.Build` returns rows and groups as data. `--output json` keeps its document and
  exits 1 on a `[fail]` row too.

## What a user of each tool will see

- Both: the marks of plan AC on every line; one closing line per command; a summary under
  every check list and report; `version` with the notice; the same exit codes for the same
  situations, including `status` by choice 1.
- A: `error:`, `warning:`, `note:` and `ok:` give way to tags; output appears as it happens;
  extra words, a picker with no name and `--verbose --watch` exit 2.
- B: `==> ` and `[ OK ]` give way to `::` and `[ ok ]`; no command, a mistyped command and an
  unknown help topic exit 2; a declined question exits 0 with a line; Ctrl-C on `logs -f`
  exits 0.

## Not in this step

- Step 5: `atomicfile`, `runnertest`, `kubetest`, `watchtest`, `goldentest`, `cataloguetest`;
  whether A asks before `-o` overwrites (B's `-o` decline becomes exit 0 here, by E2).
- Step 6: the rest of the docs.
- The last step: `confirm.Gate` and the old forms; anything removed from `output`.
- Colour, elapsed time in M, wrapping to the terminal width, JSON for B (plan AC).
- Smoke (road piece 16): the screens on a Linux terminal and a PowerShell 5.1 console join the
  parked rows.

## Executor

Agents build, Sonnet (the work is wide but mechanical; every site is mapped). M first: one
agent (`Group` and `OSResolver` with their tests), the session the parity body. Then at the
same time on disjoint files: A two agents
(`statusreport`, `status.go` and `progress.go`; the rest of `cmd` and `internal`), B two
agents (`internal/k8s` and `internal/broker`; `internal/cli`, `internal/container` and
`main.go`). The session adds the docs/test.md rows where an agent cannot, reviews each diff,
runs regen in A and B (owner 2026-12-15) with every generated diff read, and runs the gates,
M first. The owner commits, M first.

## Verification

In order: M `./scripts/dev.sh all scan` and `cov` (99.9%); then A and B each
`./scripts/dev.sh all scan` and `cov` through `go.work` (A 96.3%, B 98.0%), any change of
the total stated. No golden file of a rendered artifact changes. Read-only: `gofmt -l` on
changed files, plain ASCII, doc lines of at most 100 characters.
