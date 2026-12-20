# Plan AH: the adoption round of each tool

Road piece 11 of "Road to the breaking tag" ([plan T](2026-12-06-plan-t-clients.md)).
Drafted 2026-12-12. Shape approved 2026-12-13 (the steps 0 to 6 and the order M, A, B; each
step still needs its own yes). The seven choices put with it were answered the same day
(see "Open choices") and are built by [plan AG](2026-12-12-plan-module-gaps.md).
The round is complete: steps 0 to 6 are committed in M, A and B, and the last step was built
and gated in four stages on 2026-12-20 (its commits are the owner's). See "As built" in
[the last step](2026-12-19-plan-adoption-last-step.md).

It fixes the order in which each tool moves onto the module's final API, what each step
holds, what the module still owes before and after, and which questions go to the owner at
which step. It changes no code. Every step below is planned and approved on its own
(CLAUDE.md), with a go-ahead note that reads the code again.

A is solmq-conn-util, B is solace-util, M is this module.

## Decided before this plan

- One adoption round per tool, after M is complete (open point 22 of plan T, 2026-12-06).
- Owner, 2026-12-12: "i want both A & B adoption to be done on a branch instead, no matter
  the current state". A's branch exists (`adopt/go-deploy-utility`); B's is cut from its
  `main`. Nothing lands on a tool's `main` before the tag sequence of road piece 17.
- The env file: the layout approved 2026-12-06
  ([../review/2026-11-17-env-layout.md](../review/2026-11-17-env-layout.md), E1 to E25) with
  P1, P3 and K2, P5, P6 and F1, built as `envblock` ([plan AF](2026-12-12-plan-env-blocks.md)).
  E2: strict decoding in both tools. E24: the `command` keys and `--allow-command` go.
- Lookups are only ever by name (2026-12-09). The clients' rulings of plan T (T3 to T9).
- Printing through `output` with the ruled look ([plan AC](2026-12-11-plan-output.md)); the
  summary and the exit codes ([plan AE](2026-12-12-plan-exit-contract.md), E1 to E5, D1, D3,
  PA1, PB1); one atomic write ([plan W](2026-12-10-plan-atomic-write.md));
  `tilde.Expand` ([plan Z](2026-12-11-plan-tilde.md)); the additions of
  [plan AB](2026-12-11-plan-additions.md).
- Owner, 2026-12-12, during this check:
  - `resources.cpu` on docker and podman lives in M and may be stated with `cpuset`. B's file
    takes `cpuset` only; B works out its CPU number from the tier and checks the count.
  - Extra hosts are built in M as one top-level list, `extraHosts`, with `ip` and
    `hostnames` entries.
  - YAML is written fully expanded: no `[]` or `{}`, a list's dashes at the indent of its
    key. Whether generated artifacts follow is choice 3 below.

## How it was checked

Five read-only agents, 2026-12-12: A's env file and artifacts (Opus), B's env file and
artifacts (Opus), A's execution and printing (Sonnet), B's execution and printing (Sonnet),
and the state of every removal M parked "until adoption" (Sonnet). A was read through
`git show` and `git grep` on `adopt/go-deploy-utility` and `main` only. Their reports are kept
in `/opt/claude-workspace/projects/erika-fb-tmp/road11/findings/`.

Checked again by the session: the trial merge of A's `main` into its branch (a scratch copy);
B's `NoEnv` wrapper, its selector lookup, its `--allow-command` flag and its label-free podman
secrets; the env variable names B builds; B's cpuset count check; A's `version` output on
`main` against `notice.VersionBlock`; A's `app=<name>` lookup; the clients' general `Run` and
`Output` calls.

## Where the tools stand

| | A | B |
| --- | --- | --- |
| Branch for the round | `adopt/go-deploy-utility` (ef112aa) | to be cut from `main` (12e68a7) |
| Module in use | v0.1.3, steps S1 to S9, on the branch only | v0.1.3, steps S1 to S9, on `main` |
| `main` | no use of M; 4 commits and 18 uncommitted files the branch lacks | one uncommitted line (`go.mod`, go1.27.5) |
| Uses today | the old builders and line helpers | the old builders and line helpers |
| Uses none of | clients, renderers, `envblock`, `output`, `atomicfile`, `tilde`, the test support | the same |
| Size | `internal/runner/runner.go` 1214 lines, its test 2553 | about 30600 lines, tests 57800 |

Neither tool calls a client, so "builders go private" is the whole client move, and neither
calls a renderer, so every artifact byte changes once.

A v0.12.0 (commit eb0f2a1, on `main` only) ships `docker.resources` and `podman.resources`
with `cpu`, a top-level `extra-hosts` list and live podman checks. The branch gets them by
the merge of step 0.

## The shape

1. **Before the tools move.** The owner's two git operations, and plan AG: what M cannot
   write or wrongly refuses today.
2. **The round.** Six steps, the same six for both tools. A step lands in M first when it
   needs a change there, then one commit on A's branch, then one on B's. During the round M
   only adds: no public name is removed or changed, so a branch never breaks from outside.
3. **The last step.** M's parked removals and signature changes, with one small commit per
   tool. Then smoke (road piece 16) and the tag sequence (17).

## Part 1: before the tools move

### The owner's git operations

- A: commit the pending work on `main` (`git add -u`, not `-A`: `go.work` is not ignored
  there), then merge `main` into `adopt/go-deploy-utility`. The trial merge stops on 15 files:
  6 generated graph files, 3 docs, 6 code files (12 hunks, about 220 lines). Files that merge
  cleanly still need A's old names replaced (`composeQuote`, `runner.Runner`,
  `extraAllowed`). Check with `GOWORK=off ./scripts/dev.sh all scan`, against v0.1.3.
  Steps and the per-file table: `erika-fb-tmp/road11/01-bring-A-up-to-date.md`.
- B: cut `adopt/go-deploy-utility` from `main`.

### Plan AG (road piece 10b): the module's gaps

Drafted 2026-12-12 as [plan AG](2026-12-12-plan-module-gaps.md), with the answers. Its items:

| Item | For | State |
| --- | --- | --- |
| `cpu` on docker and podman: one `Spec.CPU` for all three sinks with the sink's grammar (as `Memory`), compose `cpus`, quadlet `--cpus`; the optional keys `docker.resources.cpu` and `podman.resources.cpu` | A | ruled 2026-12-12 |
| Extra hosts: `Spec.ExtraHosts`, compose `extra_hosts`, quadlet `--add-host`, pod `hostAliases` (a `host-gateway` entry is left out on Kubernetes); the optional top-level key `extraHosts` | A | ruled 2026-12-12 |
| The writer's YAML layout | A, B | 3A: generated files follow the rule |
| Env variable names with `-` and `.` | B | M accepts them; B guards its own names |
| Host names with `_` | B | no change in M: Solace's docs allow no `_` in a host name, B narrows |
| `Network=` on quadlet when the mode is absent | A, B | 6A: `Network=private` |
| A name on a Kubernetes container port | A | built in M |
| The readiness probe's first delay | A | an optional Kubernetes field of its own; nothing written when unset |
| `notice.VersionBlock`'s text | A, B | 9A: the owner's look of 2026-12-09 |

Quadlet refuses `PodmanArgs` as a tool-added line (`internal/posture`), so `--cpus` and
`--add-host` cannot be passed in by a tool: both need the typed fields above.

### After plan AG: `AddHost=` and the podman floor

Ruled by the owner 2026-12-12, after plan AG was built, in this order:

1. "increase the podman floor version. add in A's plan to refactor this to use AddHost"
2. "For podman floor version, validate shows error, but only warning for execution /
   deployment. M maintains common floor, apps decide to adhere or deviate on their own."
3. "B switches between 5.3 / 4.7 based on if extra-hosts is used"
4. "switch A to behave like B too. sorry i missed this. add extraHosts to B now."
5. "extrahost should also apply to k8 if specified. but doesn't support host-gateway
   (silently ignored, validate throws error)"
6. 2026-12-13: "B refuses extraHosts then, M (and A) allows it. add another golden rule:
   actively refuse (gate + fail) when standard k8 fields that are normally accepted (by M)
   cannot be applied (in this case for B)."
7. 2026-12-13: "to clarify, refuse what can't be apply only for those that can be applied
   otherwise."

Ruling 4 replaces the flat floor of 5.3 that ruling 1 gave A. Together:

- Extra hosts on podman are written as `AddHost=name:ip`, one line per host name, in place
  of `PodmanArgs=--add-host=name:ip`. Quadlet takes the key from podman 5.3 (podman's
  release notes for 5.3.0; the build reads the sentence at the tag and cites it).
- A's own `podmangen.go` goes in step 2, so the line is M's: `quadlet.Render` writes it.
  This is a build step of its own in M, before step 2:
  [plan AI](2026-12-12-plan-podman-floor.md), road piece 10c.
- M holds the common floor, `podman.Floor` (5.3), and the check `podman.CheckFloor`.
- Each tool keeps its own floor (A 4.5, B 4.7) and holds the host to M's floor when the
  file states `extraHosts`.
- A podman below that floor is an error in `validate` and a warning in `deploy`, which goes
  on. A version that cannot be read is a warning in both.
- A's check that refuses `host-gateway` below podman 4.7 goes: the floor check covers it.
  A's `deploy` no longer refuses such a file, it warns.
- On Kubernetes `extraHosts` is written (A: the pod's `hostAliases`). A `host-gateway` entry
  has no form there: `validate` reports it as an error, in M's wording (plan AI), and every
  other command leaves it out without a word. A's `validate` warns today.
- B gains the top-level list `extraHosts`: the key in step 1, `extra_hosts` on docker and
  `AddHost=` on podman in step 2.
- B on Kubernetes refuses `extraHosts` (ruling 6): B writes the operator's resource, and
  the operator bundle B ships (1.4.2) has no field for host entries. The refusal is B's own
  rule at load, so every command fails, with B's wording: the key, the reason, and what to
  do. On docker and podman B applies the key (rulings 4 and 7).
- The rule behind ruling 6 is in docs/developer.md, "Rules for shared code" ("Refuse what
  cannot be applied"). At step 1 every key B takes that reaches Kubernetes is held against
  the operator's resource; one B applies elsewhere and cannot apply there is refused the
  same way. A key B does not take at all stays an unknown key (ruling 7, E2).
- Memory, the CPU count and the CPU list stay on `PodmanArgs=`: `Memory=` needs podman 5.5
  and quadlet has no key for the other two.
- The parity body gains both rules in step 6: the floor, and "refuse what cannot be applied".

What a user of A loses: a file with `extra-hosts` works on podman 4.5 to 5.2 today, through
`--add-host`. After step 2 the same file needs podman 5.3: `validate` says so, and a deploy
warns and then the unit does not load. A's migration page names it. By the podman each
release ships, that leaves out RHEL 8.10 and RHEL 9.4 (4.9.4) and RHEL 9.5 (a 5.x below
5.3; the exact number was not confirmed); RHEL 9.6 (5.4.0) and RHEL 10 (5.4 and later) are
inside. Read from Red Hat's advisories and a rebuild's package list on 2026-12-12, not from
a host.

## Part 2: the round

| Step | Holds | In M first |
| --- | --- | --- |
| 0 | The branch: merge or cut; `go.work` to this checkout; the `toolchain` line; the `libver` stamp in the `build` task | - |
| 1 | The env file: strict decoding, the flattened keys, `envblock` inlined, `envblocktest.Assert`, `tilde.Expand` for path keys, examples, `convert` (B), the generator page, `docs/configuration.md` | plan AG |
| 2 | The artifacts: `compose.File`, `quadlet.Unit`, `kubernetes.Manifest`; ownership labels, the lib annotation, the digest; `artifacttest`; golden files change here and only here | plan AG |
| 3 | The clients: every wrapper moves to `containercli`, `podman`, `systemd`, `kube`, `rbac.Run`, `nsgate.Read` and `Decide`; pods by name; `execguard`, `--allow-command` and approvals go | the new gate form of `confirm` (added beside `Gate`) |
| 4 | Printing and exit codes: `output` sinks, `Summary`, `Result`, `VersionBlock`, `Choose`, `Resolve`; `exitcodetest`; B deletes `internal/output` | - |
| 5 | Files and test support: `atomicfile`; `runnertest`, `kubetest`, `watchtest`, `goldentest`, `cataloguetest` | - |
| 6 | Docs: the parity body (list 1 of [plan AD](2026-12-11-plan-edit-lists.md)) through `paritydoc.Check`; README and docs | `paritydoc/body.md` |

Order inside a step: M, then A, then B. A step is done in both tools before the next starts,
so what the first tool teaches reaches the second.

Step 1 leaves one seam for step 3: the old wrappers take a command line, and the `command`
keys are gone after step 1. Until step 3 each tool builds that command line from `cli`,
`context` and `contextFile` in one small function, which step 3 deletes.

### What each step is in A

| Step | Size (from the readers) |
| --- | --- |
| 1 | 30 keys move, 13 are new, about 22 refuse-by-name keys go (E2); `Port.UnmarshalYAML` and the `create` unmarshalers go; `spec.Expand` goes (plan Z); A's shared `Resources` type splits; A fills its defaults before M's check; about 18 test files, the example file, the generator page (4396 lines, keys by name) |
| 2 | `dockergen.go` and `podmangen.go` (36 helper calls) and `deploy.go` (8 Kubernetes documents) become three renderer calls; the two Kubernetes golden tests and every compose and quadlet golden change; extra hosts on podman become `AddHost=` lines and the floor check replaces the `host-gateway` one (owner 2026-12-12, "After plan AG") |
| 3 | `runner.go` shrinks from 1214 lines to about 225 (podman deploy and remove, probes, the status script); its test (2553 lines, 92 tests) mostly goes to M's own; approvals leave about 33 sites in 12 files; 25 `Combined` and `Split` sites; the namespace gate is rewritten |
| 4 | 88 prints to stderr and 6 to stdout move to a sink; `statusreport.Table`, `KV` and the banners move to `Table`, `KVBlock` and `Section`; 64 asserting test lines and 158 capture sites; `progress.go` (297 lines) is choice at this step |
| 5 | `emit`, `runner.WriteFile`, `examples.Write`, `libs.writeAtomic`; three `lineDiff` copies; the catalogue test; `vt_windows.go` and `ignoreInterruptWhileAttached` checked for removal |

### What each step is in B

| Step | Size (from the readers) |
| --- | --- |
| 1 | 45 key paths change (4 dropped, 1 changes type, 3 change shape), 15 are new, 16 refuse-by-name keys go; five fields would collide with the inlined blocks and go; `expandTilde` goes; `convert` and the generator page (1664 lines) write keys by name |
| 2 | `render.go` and `hostpath.go` (22 helper calls) become renderer calls, with `extra_hosts` and `AddHost=` for the new `extraHosts` (owner 2026-12-12); the broker's custom resource is written as a `Custom` object; the operator bundle (8 documents), the sysctl drop-in and `kubectl set env` stay B's own |
| 3 | 38 files import `runner`; `kube.Get` alone has 15 calls in 8 files; `internal/container/manager.go`, `transport.go`, `rootless.go` and `internal/k8s`; 29 `confirm` sites; 11 fake runners; `NoEnv` and `IsEcho` |
| 4 | `internal/output` (296 lines, 381 of tests) is deleted, 20 importers move; 89 test lines in 14 files, the README and the help text pin the old marks; three of the eight exit-code situations fail today (no command, a mistyped command, `help` for an unknown command) |
| 5 | `emitOrWrite` (7 callers), `writeArtifact`; two `firstDiff` copies, nine `-update` loops, `lockedWriter`; B gains a catalogue test |

## Part 3: the last step

Built 2026-12-20 (see "As built" in [the last step](2026-12-19-plan-adoption-last-step.md)).
After step 6 in both tools, M removes or changes what it parked, and each tool takes one small
commit for the few call sites left. The readers found 36 parked items still open (the table
is `findings/m-last-breaks.md`; re-checked 2026-12-19 in
[the last step](2026-12-19-plan-adoption-last-step.md)):

- Builders go private in `containercli`, `inspect`, `podman`, `systemd`, `kube`, `rbac`,
  `nsgate`; `runner.Combined`, `Split` and `Quote` go private; `Output` stays.
- The compose and quadlet line helpers go private; `quadlet.Secret` stops being a function.
- `execguard` is deleted: its character names are `charset`'s, the rest goes with E24.
- `confirm`: the old `Gate`, `Options.NoPromptFlag`, `Line`, `Yes`, `YesNo`,
  `StdinIsTerminal`, `IsNotTerminal` go; the two errors become the values `ErrNotTerminal` and
  `ErrNoReply` (N18, N19).
- `watch.CheckInterval`, `Sleep`, `Options.Now` go private (N23, N24); `noticetest` and
  `paritydoc` take N66 to N70; `artifacttest` takes N36.
- Old forms: `kube.ValidLabel`, `NamespaceManifest`, `MissingNamespace`, `RolloutTimeout`;
  `systemd.State`, `Active`, `Stopped`; the old `rootless` functions; `inspect.Printable` and
  `Container.Secrets`; `nsgate.Occupants`, `List`, `DeleteProbe`.

Already done or overtaken, and not planned again: `containercli.Remove` is gone; plan T's
"adoption fixes the unknown reading" was overtaken by the ruling of 2026-12-07.

## What a user of each tool will see

- Env file: renamed keys, an unknown key is refused, messages in M's wording that name the
  full key path and do not echo the value. Each tool ships a migration note; B's `convert`
  writes the new keys.
- No `command` keys and no `--allow-command`; `cli`, `context` and `contextFile` instead.
- Artifacts: ownership labels and the lib annotation on every object, every string quoted,
  `read_only` and the pull policy stated. Same meaning, new bytes, so the first deploy after
  the upgrade redeploys.
- A on Kubernetes: the credentials Secret holds `data`, and its volume mounts one item per
  key; identity moves partly to the container.
- Pods are found by name, never by label.
- Podman: extra hosts are `AddHost=` lines, which need podman 5.3; below it `validate`
  fails and a deploy warns. B gains `extraHosts` on docker and podman.
- Output: the bracket tags, the step mark, the closing line and the summary; exit codes by
  the contract (B: no command, a mistyped command and `help <unknown>` exit 2).
- A `generate -o` file takes its mode from the umask; an installed unit is 0600.
- The namespace gate asks for the typed name in both tools.

## Settled here without a question

- The round's steps are the same six in both tools and run step by step, M then A then B.
- During the round M only adds; every removal and signature change waits for the last step.
- Spread and affinity stay each tool's (plan AF). A converts its raw `affinity` block itself.
- A takes M's form for pod identity, the credentials Secret and tolerations.
- A keeps as its own rules, after M's check: a bare uid read as `uid:0`, the 6m memory floor,
  the container name `connector` on Kubernetes.
- A's live podman checks and B's `describe`, `set env` and column reads go through the
  clients' general `Run` and `Output`. B's host commands (`mkdir`, `chown`, `sysctl`) stay
  plain runner calls in B.
- `podman.Client.CreateSecret` writes the identity labels on B's secrets too. They name the
  tool and the instance, not the value, so B's reason for writing none does not apply.
- A's `status --all` reads `top` one namespace at a time (T8, point C).
- B passes M's Docker Hub key for its pull Secret.

## Open choices

Answered 2026-12-12 (samples in `erika-fb-tmp/road11/03-module-gaps.md`; the answers in the
owner's words are in plan AG):

| # | Choice | Answer |
| --- | --- | --- |
| 3 | Does the YAML rule cover generated artifacts | 3A: yes |
| 4 | Env variable names with `-` and `.` | M accepts what is commonly accepted; B guards the names it builds |
| 5 | Host names with `_` | checked in Solace's docs: not allowed, so M does not change and B narrows |
| 6 | Quadlet network when the mode is absent | 6A: `Network=private` |
| 7 | A name on the Kubernetes container port | M takes an optional name (B's names are in the operator's resource) |
| 8 | The readiness probe's first delay | an optional field in M; nothing written when unset |
| 9 | What `version` prints | 9A: the owner's look of 2026-12-09, in both tools |

Asked at a step's go-ahead, with that step's note (each is listed in the readers' reports):

- Step 1: which of A's keys outside the platform sections change case (E1 and P5); the port
  rules B keeps; B's three old Secret-name keys against strict decoding, and what `convert`
  writes for them; B's default compose project name, which renames running projects; B's
  mate-site `command` key (recommended: `cli`, `context`, `contextFile`, as E24); how B
  prints M's whole list of problems; the migration notes; whether B lower-cases the host
  names of its `redundancy` section (asked by the owner 2026-12-12; a first read says it does
  not, docs/todo.md item 20); and the rule for the names B puts into the broker's keys:
  Solace's docs refuse `_` there and ask for lower-case letters and digits only, while B
  allows `[A-Za-z0-9._-]` and its sample uses `solace-primary` (plan AG, "What was checked").
- Step 2 (added and ruled 2026-12-12): a podman below the tool's floor is an error in
  `validate` and a warning in `deploy` ("After plan AG"). B refuses `extraHosts` on
  Kubernetes (ruled 2026-12-13).
- Step 2: which digest becomes the redeploy label; a digest label on B's quadlet unit;
  `artifacttest` (N36, and whether N37's move still holds).
- Step 3: deleting `execguard`, and B's `--allow-command` with it; what finds stale podman
  secrets and Kubernetes leftovers now that lookups are by name (gdu 16 and 18), and
  `podman.Client.SecretLabels`; B's `status --all` by image and its listing of custom
  resources by kind; A's `--command` flag; B's `NoEnv` wrapper against the clients' own
  environment; the new gate form's signature.
- Step 4: A's spinner and `--verbose`; which status conditions are `[fail]` and which
  `[warn]`; B's banner as `[warn]` lines.
- Step 5: whether A asks before `-o` overwrites; B's unused `keepYAML` write; how far the fake
  runners move. Drafted 2026-12-17 in [step 5](2026-12-17-plan-adoption-step-5.md); answered
  2026-12-18 (1A, 2A, 3B with M's fake and M's default answers; one commit, gates per stage);
  built and committed 2026-12-18 (M 9a30e73, A 079a52e, B 8a10693). Its follow-up, the common
  test support into M ("consolidate all common stuff into library"), is drafted in
  [step 5, test support](2026-12-18-plan-adoption-step-5-test-support.md); answered (all A),
  approved, built and gated 2026-12-18; committed (M 6059419, A 05a008e, B 8b0c01a).
- Step 6: the parity body (list 1 of plan AD, the floor, "refuse what cannot be applied") and
  both tools' docs. Drafted 2026-12-18 in [step 6](2026-12-18-plan-adoption-step-6.md), with
  seven choices, answered 2026-12-19 with 1B (the four rules of list 1 built in the step),
  then choices 8 to 12; approved ("start"), built and gated 2026-12-19 in three stages;
  committed (M e85adeb, A c273ebf, B b87d380).
- Last step: N35 (dropped: all 15 `Check` twins stay exported), N19 (`confirm.ErrNotTerminal`
  and `ErrNoReply`), N66 (`Strict` goes) and N32 (settled in the note). Drafted 2026-12-19 in
  [the last step](2026-12-19-plan-adoption-last-step.md) with seven choices, answered the same
  day; approved 2026-12-20 and built and gated in four stages (M, A and B; coverage floors
  M 99.8%, A 96.5%, B 98.1%). Its commits are pending the owner's word.

The first of these notes is [steps 0 and 1](2026-12-12-plan-adoption-step-1.md), drafted
2026-12-12 with the owner's answers to its choices 1 to 8; its last points (upper case,
`convert`, the gates in A and B) were answered 2026-12-13, and the note was approved the same
day with one addition to step 0 in A. The second is [step 2](2026-12-14-plan-adoption-step-2.md),
drafted 2026-12-14: it settles the digest questions from earlier rulings and puts six
choices, answered 2026-12-14 and 2026-12-15; approved 2026-12-15. The third is
[step 3](2026-12-15-plan-adoption-step-3.md), drafted 2026-12-15 with eight choices, all
answered and approved the same day ("start all if possible"); built, gated and committed in M
(31ddff7), A (6493a6b) and B (5d863ab). The fourth is
[step 4](2026-12-15-plan-adoption-step-4.md), drafted 2026-12-15 with six choices, answered
and approved 2026-12-17; built, gated and committed the same day in M (b6f8b42), A (abd465f)
and B (cd97368), with a follow-up (G1 to G6 and `--no-prompt`) built and gated the same day. The
generated files, the status account's password among them, move into a secret in a small step of
their own, [plan AJ](2026-12-17-plan-status-password.md), redrafted 2026-12-17 after the owner's
answer "everything goes into secret, no need to handle multiple artifacts"; approved, built
and gated the same day.

## Corrections to earlier records

- Plan T says both tools merged S1 to S9 on `main`. True for B. A's `main` has no use of M;
  its branch holds the adoption.
- CLAUDE.md, docs/developer.md and docs/consuming.md name the branch
  `adopt-go-deploy-utility`. A's is `adopt/go-deploy-utility`. Ruled 2026-12-12 ("use same
  branch name"): both tools use `adopt/go-deploy-utility`; CLAUDE.md, docs/developer.md and
  docs/smoke.md say so now (docs/consuming.md never named it).
- P1 said B gains a cpuset count check. B has it (`internal/config/validate.go`); only its
  key moves.
- Plan AC counted 61 test lines in B that pin the old marks and about 33 in A. The readers
  count 89 and 64.
- CR-0001 says both tools take the flag name from `execguard.ApproveFlag`. Neither does.

## Not in this plan

- Any code. Plan AG and each step's go-ahead note come next, each approved on its own.
- The six Kubernetes kinds neither tool writes (v1 scope, point 1): parked by the owner on
  2026-12-12; they stay as built and docs/todo.md item 21 holds the point.
- Road pieces 14 (the new-tool guide), 15a (dev scripts), 16 (smoke) and 17 (the tag).

## Executor

Agents build each step, at a level fitted to the work (owner, 2026-12-12); the session
reviews the diff. In M the session runs the gates (the exception of 2026-12-10). In A and B
the session runs the dev-script gates on the adoption branches (owner 2026-12-13) and the
owner makes every commit.

## Verification

Per step, in this order: M's `./scripts/dev.sh all scan` and `cov` when M changed; then in
the tool `./scripts/dev.sh all scan` and `cov` against the checkout through `go.work`, with
the coverage total stated against the last recorded one. A tool's golden files change in
step 2 only; a second change means a step was cut wrong (plan T, "What ready means").
