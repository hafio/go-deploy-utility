# Plan AH, the last step: what M parked

The last step of [plan AH](2026-12-12-plan-adoption.md), the adoption round ("Part 3: the last
step"). Drafted 2026-12-19; the seven choices were answered the same day (below), and the
answer to choice 3 opened three choices on the support notice's wording (W1 and W3
answered A, W2 answered C). Approved 2026-12-20 ("yes go ahead to build").
The choices with samples are in `erika-fb-tmp/road11-last/01-choices.md`, the notice in
`erika-fb-tmp/road11-last/02-notice-wording.md`.

A is solmq-conn-util, B is solace-util, M is this module. Steps 0 to 6 are committed in all
three repos (the last: M e85adeb, A c273ebf, B b87d380). Both tools are on the branch
`adopt/go-deploy-utility` and link M through an untracked `go.work`.

During the round M only added. This step removes or makes private what M kept for the
tools while they moved, and each tool takes the few call sites left. After it, plan AH is
complete.

## How it was checked

A Sonnet reader re-checked every parked item of the 2026-12-12 list against M at e85adeb and
both tools at their step 6 commits, and counted code call sites (comments left out) in M,
A and B. Its table is `erika-fb-tmp/road11-last/findings/m-last-breaks-now.md`. The session
read the sites behind every open choice again.

## What the check found

Steps 3 and 5 moved both tools onto the clients, so most of the step is M deleting code:

- No tool calls any compose or quadlet line helper, any `execguard` name, or any builder but
  `containercli.NoPrevious`. Neither tool imports `execguard`.
- Three of the 38 parked rows are done already: `containercli.Remove` is gone, N37 was
  answered in step 2 ("keep under `containerart`"), and both tools use `tilde.Expand`.
- 18 rows and the whole of `execguard` are M work with no tool site.
- 14 rows need a tool edit: A 37 code sites and 45 test sites, B 23 code sites and 18 test
  sites. The largest are the `nsgate.Object` rename (A 15 and 39, B 3), `inspect.Printable`
  (A 11, B 8), the old `rootless` functions (A 3, B 4) and the Namespace document (A 3,
  B 2, and B's goldens).
- Plan AH's line "the names N19, N66 and N32 left open" is partly out of date: N32's unset
  `Tail` is `FromNow` (built in plan T, T8 point B), so only N19 and N66 have open names.
- Three facts the earlier list did not have: A calls one `Check` twin
  (`artifacttest.CheckQuadletKeys`, `internal/gen/gen_runas_test.go:248`), so N35's premise
  "no tool calls a twin" no longer holds; three tool sites still fold
  `confirm.Unanswered()` after `Choose` or `AskName` (A `main.go:1296`, B `platform.go:297`,
  B `ops_k8s.go:901`), so N18's "`Unanswered` goes private with it" does not hold yet; and
  B still needs `runner.Output` for its host commands (`internal/engine/runner.go:151`),
  which no client replaces.

## Part M: removed or made private, no tool site

- `confirm`: `Prompter.Gate`, `Options.NoPromptFlag`, `DefaultNoPromptFlag` go (N18;
  `Confirm` is the one form, step 3 choice 1a); `Line`, `Yes`, `YesNo`, `StdinIsTerminal` go
  private; `IsNotTerminal` goes; `Ask` refuses an unknown `Form` (it reads it as lenient
  today).
- `watch`: `CheckInterval`, `Sleep` and `Options.Now` go private (N23, N24); a bad `Every`
  ends the loop with `exitcode.Usagef` in today's words.
- `notice.Width`, `paritydoc.Title` go private (N69); `paritydoc.Body` and `Compose` go
  (CR-0001), and the two messages that tell the reader to run `Compose` say to copy
  `paritydoc/body.md` below the notice instead.
- The compose and quadlet line helpers go private (ruling 9, N25): `compose.Escape`, `Quote`,
  `FlowList`, `ServiceSecrets`, `TopSecrets`, the `compose.Secret` type; `quadlet.Escape`,
  `EscapePercent`, `Environment`, `Secret`. `compose.Posture` and `quadlet.Posture` move to
  `internal/posture` (N25), and `artifacttest` reads them there.
- The builders go private with the option types only they take: `containercli` (`Info`,
  `InfoError`, `EngineHint`, `ComposeUp`, `ComposeDown`, `Start`, `Stop`, `Restart`, `List`,
  `ParseList`, `Exec`, `Upload`, `Logs`, `ExecOptions`, `LogOptions`), `inspect.Containers`
  (N26), `podman` (`Version`, `SupportsReplace`, `CreateSecret`, `SecretData`,
  `SecretMatches`, `RemoveSecrets`, `IDMap`), `systemd` (`Systemctl`, `DaemonReload`,
  `Start`, `Stop`, `Restart`, `IsActive`, `NRestarts`, `ShowLinger`, `EnableLinger`, and the
  old `State`, `Active`, `Stopped`, M18), `kube` (`Apply`, `Delete`, `GetNamespace`,
  `DeleteNamespace`, `Scale`, `RolloutRestart`, `RolloutStatus`, `Get`, `Exec`, `Upload`,
  `Logs`, `ExecOptions`, `LogOptions`; the free `MissingNamespace` goes). `ComposeDigest`,
  `QuadletDir`, `SystemQuadletDir`, `kube.GetOptions` and the parsers the clients call stay.
- `rbac.Verdict` goes; `CanI` and `Check` go private (M15). `nsgate.Occupants`, `List` and
  `DeleteProbe` go (M17).
- `rootless.ProcLimits` (no caller) goes.
- `podman.Client.SecretLabels` and `podman.Owned` go (step 3 note, "The last step").
- `runner.Combined` and `Split` go private (N2); `runner.Output` stays exported (choice 5A).
- `execguard` is deleted (step 3 note). Its three M callers move to `charset`:
  `runner/echo.go:108` and `containerart/workload/health.go:53` (`UnsafeChars`),
  `containerart/workload/workload.go:141-147` (`IsControl`, `IsInvisible`; NEL is already
  added there, so that check keeps its behaviour).
- `artifacttest.HostNetwork` goes (N36); `AssertNetwork` is the form.

## Part A and Part B: the call sites left

| Change | A | B |
| --- | --- | --- |
| `nsgate.Object` and `Protected` to `kube` (choice 6A) | 16 code, 39 test | 4 code |
| `inspect.Printable` to `runner.Printable` | 11 code | 8 code |
| `inspect.Container.Secrets` to `SecretRefs` (M9) | 1 code | none |
| `kube.ValidLabel` to `workload.ValidDNSLabel` (M11) | 3 code | none |
| `kube.NamespaceManifest` to `kubernetes.Namespace` (M12) | 1 code, 2 test | 2 code, goldens |
| old `rootless` forms to `Host.UserSession` and `SubIDRefusal` (M19) | 3 code | 4 code |
| `containercli.NoPrevious` (N33, settled below) | 1 code | 1 code, 1 test |
| `confirm.Unanswered` folds go (choice 2A) | 2 code | 2 code |
| `noticetest.Options`: `Strict` goes, no settings (choice 3) | 2 test | 1 test |
| `paritydoc.Check` message names no path (N70) | 1 test | none |
| the support notice and `notice.Support` (choice 3, W1 to W3) | 11 docs, page, 3 lines | 10 docs, 5 lines |
| `runner.Quote` to `DisplayQuote` (M3) | none | 1 code, 3 test |
| `runner.Echo` literals without `W` (choice 4A) | none | 5 test |
| `artifacttest.HostNetwork` to `AssertNetwork` (N36) | none | 2 test |
| `kube.RolloutTimeout` to `DefaultRolloutTimeout` | none | 1 test |
| `containercli.List`, `ParseList` in tests to the fake | none | 3 test |
| `rbac.CanI`, `Check` in tests to `rbac.Run` | none | 2 test |

Every site is listed with its line in the findings table. Stale comments go with them: A
`status.go:1177` names `watch.Sleep`, A `logs.go:30` and `:85` read `runner.TailAll` as M's
(it is A's own), B `context.go:44` and `cli_test.go:32` and `:1708` name
`confirm.StdinIsTerminal`.

## Settled here without a question

- `execguard` is deleted, and B's mate-site command key and `--allow-command` are moot: the
  step 3 note settled the first, and both tools dropped the others in step 3 (choice 2a).
- `SecretLabels` and `Owned` go: the step 3 note lists them for this step; stale podman
  secrets are found by name (step 3 choice 5, docs/todo.md item 16 closed 2026-12-17). The two
  lines of docs/todo.md that still say "put to the owner" (items 16 and 18) are closed.
- `compose.Secret` and the Posture constants: `File.Render` takes `workload.Secret`, and N25
  moved Posture to `internal/posture`. Not open.
- N32: `runner.LogOptions` holds `Tail int`, `Since time.Duration` and `FromNow`; the
  string-typed `LogOptions` of `containercli` and `kube` serve only the builders and go
  private with them. A zero `Since` stays "no limit" in M (plan T: "a typed `--since 0s` is
  therefore each tool's to refuse").
- N33: `NoPrevious` goes private and `Client.Logs` refuses `Previous` in its words (today the
  client says it differently, though its doc says "in these words"). `--previous` on docker
  or podman stays exit 2 in both tools (docs/design/2026-12-11-exit-codes.md, rows 74 and
  146): B's flag check in `cli/platform.go` already gives it, so B drops the guard in
  `container/manager.go:1691`; A keeps its usage check at `logs.go:197` in its own words,
  the same as B's.
- The Namespace a deploy creates is `kubernetes.Namespace` in both tools, with the ownership
  labels. Step 2 left it bare "until the last step, in both tools". One smoke row is added.
- `rootless`: both tools build the usermod refusal with `SubIDRefusal`, and A reads the
  session through `Host.UserSession`; `UserSession`, `HardLimit` and `NextFreeRange` go
  private, `CheckIDMap` and `SubIDFix` go (M19).
- The bad-`Every` wording keeps today's text; only the exit class changes to a usage error.

## Owner's answers (2026-12-19)

"1A. 2A. 3: shouldn't A&B use the same check created in M? the check/test should always allow
comments. Also change text to "Supported by Solace Professional Services packages only" - or
propose something that is not "denying support" but "only supported by" manner. do a scan on
all docs / outputs by apps to ensure this is aligned. 4A. 5A.6A. 7B." Then, on the notice:
"can we have a public read-only constant in M to use as this "support" text?"

1. 1A: N35 is dropped. All 15 `Check` twins stay exported, A's test is unchanged.
2. 2A: `confirm.ErrNotTerminal` and `confirm.ErrNoReply` replace `NotTerminalError`,
   `IsNotTerminal` and `Unanswered()`. `Choose` and `AskName` return `ErrNoReply`
   themselves and drop `answered`; `Ask` keeps it. The three folds go; A's namespace
   question keeps its warning through `errors.Is`.
3. One notice check, the same in every repo: the title, then any number of HTML comments,
   then the notice. `Strict` goes with nothing in its place (N66 is overtaken), and all three
   repos call the check with no settings; A drops its list of docs. `Files` and `Exclude`
   stay (7B). The notice's wording changes to an "only supported by" form, with no denial,
   in every doc and every output of M, A and B; a public constant `notice.Support` holds
   the one-line form, the notice opens with it, `version` prints it, and `notice.Short`
   goes. The wording is W1 to W3 in the notice file: W1A answered 2026-12-19 (the headline
   and `notice.Support` read "Supported by Solace Professional Services only"; the body
   says Solace Professional Services created the tool and support it, and gives the contact);
   W3A answered 2026-12-20 (`[!IMPORTANT]`); W2 answered C the same day ("drop it", after
   asking "why is W2 needed?"): the notice has no sentence about other products, and
   `notice.New` takes only the name and the kind.
   The scan of every place the wording appears is in the same file, part 4.
4. 4A: a nil `Echo.W` makes the run fail and run nothing, with a message naming the fix.
5. 5A: `runner.Output` stays exported; `Combined` and `Split` go private.
6. 6A: the `nsgate.Object` and `Protected` aliases go; the tools rename to `kube`.
7. 7B: the eight unused names the reader found stay exported and are listed in
   docs/todo.md for after v1.

## How it is built

One commit per repo, built in stages with the gates run after each (owner 2026-12-18):

1. M adds what the tools move to and keeps every old form: the two `confirm` values
   (choice 2A), `Client.Logs` in `NoPrevious`'s words. A and B move every site in the
   table. Gates: M `all scan`; A and B `regen`, then `all scan`.
2. M removes and makes private everything in Part M and the old forms. The same gates.
3. The support notice (choice 3): the one check, `notice.Support`, the new wording in the
   template, then every copy in M, A and B (part 4 of the notice file) in the same stage,
   since the tools' doc tests read M's template through `go.work`. The same gates.
4. Docs and records: docs/developer.md (the package table, which a root test gates; the rules
   that name removed helpers, among them lines 632 to 635, which already say something
   false), docs/test.md (the catalogue gate; `execguard` takes 2 files and about 29
   functions), docs/consuming.md, docs/todo.md (the 7B names), docs/smoke.md, both tools'
   docs/test.md, plan AH and the road table in plan T. The same gates, then `cov` in all three.

Executor: three Sonnet agents, one per repo (the work is mechanical and the sites are
listed). The session reviews each diff, runs the gates, regen included, and reviews every
generated diff line by line. A Sonnet reviewer per tool then reads the doc diff against the
code. The owner commits. Coverage floors: M 99.8%, A 96.5%, B 98.1%.

## What a user of each tool will see

- The namespace a Kubernetes deploy creates carries the ownership labels.
- A's refusal of `--previous` on docker or podman is in new words; the exit code stays 2.
- The support notice at the top of every doc, and the line under `version`, read in the
  new wording.
- Nothing else: every other change is inside the code.

## As built (2026-12-20)

Four stages, the gates run after each: M `all scan`, A and B `regen` then `all scan`, with
the session reviewing every diff. Coverage after stage 3: M 99.8%, A 96.5%, B 98.1% (the
floors). docs/test.md ends at 160 test files and 1304 test functions. Nothing is committed;
the commits are the owner's, one per repo.

1. Stage 1, additions. M: `confirm.ErrNotTerminal` and `ErrNoReply` (text "reading input:
   EOF", wrapping `io.EOF`) in `confirm/prompter.go`; `containercli.Client.Logs` refuses
   `Previous` with `runner.ErrUnsupported` wrapping `NoPrevious`'s words
   (`containercli/lifecycle.go`). A and B moved every site of the table above (the
   `nsgate.Object` and `Protected` rename, `inspect.Printable` to `runner.Printable`,
   `SecretRefs`, `workload.ValidDNSLabel`, `kubernetes.Namespace`, `Host.UserSession` and
   `SubIDRefusal`, the `Unanswered` folds, `runner.DisplayQuote`, `Echo` with `W`,
   `AssertNetwork`, `DefaultRolloutTimeout`, the clients' fakes in tests, `rbac.Run`).
2. Stage 2, removals. M, per Part M:
   - `confirm`: `Gate`, `NoPromptFlag`, `DefaultNoPromptFlag`, `NotTerminalError`,
     `IsNotTerminal` and `Unanswered` are gone; `askLine`, `yesNo`, `yesOnly` and
     `stdinIsTerminal` are private; `Choose` and `AskName` return `(value, error)` with
     `ErrNoReply`; `Ask` refuses an unknown `Form`; `Confirm` has no default flag.
   - `watch`: `checkInterval` (a `exitcode.Usagef` error), `pause` and `Options.now` are private.
   - `notice.width` and `paritydoc.title` are private; `paritydoc.Body` and `Compose` are gone.
   - The compose and quadlet line helpers are private; the posture constants are read from
     `internal/posture`; `artifacttest.HostNetwork` is gone.
   - The builders are deleted or private in `containercli`, `inspect` (`Containers`,
     `Printable`, `Container.Secrets`), `podman` (`SecretLabels` and `Owned` too), `systemd`,
     `kube` (`ValidLabel` too), `rbac` (`Verdict`; `canI` and `check` private) and `nsgate`
     (`Occupants`, `List`, `DeleteProbe`, the `Object` and `Protected` aliases); the old
     `rootless` functions are gone or private; `runner.Quote` is gone, `combined` and `split`
     are private, and a nil `Echo.W` fails every run with a message naming the fix.
   - `execguard` is deleted; its three callers use `charset`.
   A and B took the few sites that were left (the four `Choose` and `AskName` call sites among
   them: A `main.go` and `namespace.go`, B `platform.go` and `ops_k8s.go`).
3. Stage 3, the support notice. M: `notice.Support`; the template renders `> [!IMPORTANT]`
   opening with the bold `Support` line, then "`<name>` was created by Solace Professional
   Services, who support it. For help with this <kind>, contact your Solace Professional
   Services representative."; `notice.New(name, kind)` and `Must(name, kind)` lose the covers
   clause; `Short` is gone and `VersionBlock` ends with `Support`; `noticetest` has one form
   (title, any number of HTML comments, the notice) and `Options.Strict` is gone;
   `paritydoc` expects `> [!IMPORTANT]`; the 8 copies in M (README.md and 7 docs) are
   regenerated. The session reworded parity rule 17 in `paritydoc/body.md` ("`version` prints
   the support line ... an empty line and `notice.Support` follow ... after any HTML
   comments") and both tools carry the body. A: its 11 docs (two generated), the generator
   page `solmq-conn-util-generator.html`, `cmd/solmq-conn-util/support.go` and its test (no
   list of docs, `notice.Support` read directly), and the `version` help in `commands.go` with
   `docs/commands.md`. B: its 10 docs, `internal/cli/commanddoc_test.go` and
   `internal/broker/importdoc_test.go` (the `notice.Must` calls and `Options{}`), `main.go`,
   `CLAUDE.md` and `README.md`.
4. Stage 4, docs and records, in M only. docs/developer.md: the rules that named removed or
   unexported names (the older `confirm` form, the command guard, the `charset` re-exports,
   the compose and quadlet helpers and the quoting policy, the posture constants, the podman,
   systemd, rootless, containercli, inspect and kube builders, the namespace create-if-absent
   rule, the `rbac` and `nsgate` old forms, the notice and `noticetest` rules) say what is
   true now; docs/test.md rows follow the code; README.md's package table lists `envref`
   alone; docs/smoke.md has the Namespace-labels row and names the confirm errors by their values;
   docs/todo.md closes items 16 and 18 and lists the eight 7B names as item 26; plan AH and
   the road table of plan T read complete.

## After this step

Plan AH is complete, and with it road rows 11, 12 and 13 of plan T; the parity part of row
15 was done in step 6. Rows 14 (the new-tool guide and the example tool), 15
(`scripts/dev-all.sh pin v1.0.0`), 15a (the dev scripts and CI) and 16 (the real-engine smoke
rows, all parked) remain before the v1.0.0 tag.

## Verification

- M: `./scripts/dev.sh all scan` after each stage, `cov` at the end (floor 99.8%).
- A and B: `./scripts/dev.sh regen`, then `all scan` after each stage, `cov` at the end
  (floors 96.5% and 98.1%); every generated diff reviewed line by line.
- `grep` in M, A and B finds no removed name outside planning records (docs/design,
  docs/handoff, docs/review).
- Plain ASCII; lines of at most 100 characters outside tables.
