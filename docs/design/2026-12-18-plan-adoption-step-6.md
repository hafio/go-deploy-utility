# Plan AH, step 6: the docs

Step 6 of [plan AH](2026-12-12-plan-adoption.md), the adoption round. Drafted 2026-12-18. The
seven choices were answered 2026-12-19 (below); choice 1B brings four tool changes into the
step, which opened choices 8 and 9, answered the same day. Approved 2026-12-19 ("start"),
built and gated the same day (see "Result as built").
The choices with samples are in `erika-fb-tmp/road11-step6/01-choices.md`.

A is solmq-conn-util, B is solace-util, M is this module. Steps 0 to 5 are committed in all
three repos (the last: M 6059419, A 05a008e, B 8b0c01a).

Plan AH gives step 6 two parts: the parity body, with list 1 of
[plan AD](2026-12-11-plan-edit-lists.md) applied through `paritydoc.Check`, and the README and
docs of both tools. Plan AH also owes the body two rules here: the podman floor and "refuse
what cannot be applied".

## How it was checked

Three Sonnet agents read on 2026-12-18 (read-only); the session checked their main claims
against the code. Their full results, with file and line for every finding, are in
`erika-fb-tmp/road11-step6/`:

| File | What |
| --- | --- |
| `02-parity-check.md` | the 39 items of list 1, plan AH's two rules and the body's own lines, against both tools |
| `03-a-docs.md` | A's README and docs, except `docs/test.md` and `docs/parity.md` (33 findings) |
| `04-b-docs.md` | B's README and docs, the same (26 findings) |

## What the check found

The body: 12 items are in already (steps 3 to 5 applied rules 12, 14, 17 and 18 and part of
rule 9), 4 in part, 23 not at all, and 6 were overtaken by later rulings (rule 5 by step 3's
stale secrets, rule 11's `Network=bridge` by plan AG's `Network=private`, rule 14's "podman is
always podman" by step 3's `podman.cli`, the Workload row by plan AJ, the numbering by step 4,
A's `--no-prompt` refusal by A 1ecd39b). Nine lines of the body are false today, among them
rule 9's `all,persistentvolumeclaims,secrets,configmaps` listing (both tools use
`nsgate.Read`), rule 6's "`kubectl logs` flags pass through" (typed `LogOptions`), rule 11's
"an explicit `user:`" (`runAs: default` writes none) and many file pointers.

Four rules of list 1 describe what neither tool does yet; each is a to-do item decided earlier
and never built:

| Rule | To-do item | What is missing |
| --- | --- | --- |
| AD 1: the delete is bounded, and the tool says so | - | neither tool handles `runner.ErrTimedOut`; a timed-out delete is a plain failure |
| AD 6: `--tail` takes a count, never a word; `-f` | 14 | both accept `--tail all`; A has no `-f` |
| AD 18: a remove can be repeated | 9 | A stops an absent unit and removes secrets after a failed stop; B has no unit-absent skip; M has no load-state read |
| AD 19: one Kubernetes context, pinned | 11 | A never calls `kube.Client.Pin`; B calls it only to print the context |

The docs: no page of either tool describes step 4's output (the tags, `::`, the closing line,
`--- summary`) or the new exit codes; both migration pages cover keys only; A's DESIGN.md and
troubleshooting.md still say a crash loop leaves `status` at 0; B's operations.md still says a
mistyped top-level command exits 1; A's DESIGN.md section 12 names six helpers that are gone;
A's operations.md says podman is always `podman` and shows a host check A does not have; B's
configuration.md gives `runAs` the default "the image's own user". Both tools carry the
support notice under every H1 except A's `docs/test.md`.

## Owner's answers (2026-12-19)

Verbatim: "1B. 2A. 3: no changed/migration needed. 4A. 5: systemctl stop would stop a podman
quadlet even if restart = always? for docker, just add a note to user container will start
again. 6A. 7A".

- **1B.** The four rules are built inside step 6, each with its docs and parity rule (see
  "The four rules, built in this step").
- **2A.** A delete that reaches its bound fails the remove (exit 1), says the deletion goes on
  in the cluster, and the namespace gate keeps the namespace with a `[warn]`.
- **3.** Neither 3A nor 3B. Clarified the same day, verbatim: "for 3: don't need to show
  history. docs just show the latest/current state. i dont' want to display (whether in docs
  or in app output) "XXX is no longer used" or "YYY has replaced XXX." etc." Read as: the
  docs and the app output say only what is true now. Both tools' `docs/migration.md` is
  deleted (each is a list of keys that moved, went or came, 430 lines); what it holds that is
  still true moves, worded in the present, to the page it belongs on. The output, the exit
  codes, `-o` and the rest are described as they are, on the pages that describe them
  (operations, commands, configuration). See Part A and Part B, items 3 and 7.
- **4A.** The round's step labels leave the user docs.
- **5.** The owner's question is answered under "Choice 5" below. For docker: the `stop` text
  gains a note that the restart policy starts the container again when the docker daemon or
  the host restarts. For podman: the text says the unit stays stopped until the next boot.
- **6A.** The labels rule exempts the operator bundle B applies as Solace ships it.
- **7A.** The output samples are fixed by hand from the goldens and tests; a test that holds
  each sample to real output goes to `docs/todo.md`.

### Choice 5: `systemctl stop` and `Restart=always`

Yes, a stop holds. The quadlet unit both tools write carries `Restart=always` in `[Service]`
(containerart/quadlet/unit.go:298-302), and systemd restarts a service only when its process
ends on its own; a service stopped on request (`systemctl stop`) is not restarted
(systemd.service(5), `Restart=`). The unit is `WantedBy=` `multi-user.target` (rootful) or
`default.target` (rootless) (unit.go:308-312), so it starts again at the next boot; a rootless
unit starts when the user's manager starts, which with linger is at boot. Docker differs: its
`always` policy starts a stopped container again when the docker daemon restarts, the host's
reboot included. Both tools' `stop` text says so, the same in each (both default to
`always`).

## Part M: the parity body

`paritydoc/body.md`, every edit below; the full wording proposed for each is in
`02-parity-check.md`, sections 1 to 8, checked again against the code by the agent that
writes it.

1. The false lines corrected: rules 5, 6, 9 and 11, the Divergences rows (compose
   `--project-directory`, the namespace gate's typed name), the Decisions (the podman redeploy
   compare is `podman.Changed`; the typed name), Inherent differences (Workload after plan AJ;
   no `shm` check), Runner seams (B's child environment reaches systemd too).
2. The rules both tools follow added or completed: rule 4 (reload only after a change, a
   changed secret included), rule 7's last sentence, rule 8's `--filter status=running`,
   rule 13's usage-error exception; new rules for the step order (AD 17), the ownership
   labels (AD 20, choice 6), `~` in path keys (AD 21), the podman floor, "refuse what cannot
   be applied", the podman same-program check, the compose teardown file, generated files
   held in a secret (plan AJ), and every written file going through `atomicfile`.
3. The shared-keys rule (E25, ruled 2026-12-12): written from each tool's embedded `envblock`
   blocks, with the optional keys each tool leaves out listed under Inherent differences.
4. The four rules of the table above (choice 1B), worded as list 1 of plan AD has them, with
   rule 1 stating choice 2A.
5. The file named at the end of each rule, refreshed in every rule.
6. New rules take the next numbers in the order they enter.

Gates: `./scripts/dev.sh all scan` (the root test holds `docs/developer.md`; `paritydoc`'s own
tests hold the body's shape).

## Part A and Part B: the docs

Each tool, the same way:

1. `docs/parity.md` takes the new body unchanged below its notice (`paritydoc.Check`).
2. Every finding of `03-a-docs.md` or `04-b-docs.md` marked stale-fact is fixed, with the code
   it was checked against. A's help text is fixed in its generator source
   (`cmd/solmq-conn-util/commands.go`), then the regen writes `docs/commands.md`.
3. By choices 3 and 4: the docs say only what is true now. `docs/migration.md` is deleted and
   every link to it goes (README, the other pages, `env/sample.yaml`, the examples, code
   comments, tests). What it holds that is still true moves, in present words, to its page: B's
   `convert` how-to and its result check go to the operations page, and B's note on a
   `<name>-tls-servercertificate.pem` under a host's broker directory (it holds a private key
   and the tool does not read it: delete it) goes to the configuration page. Every user page,
   the README, the developer page and the help text lose their history wording ("no longer",
   "now needs", "was", "renamed", "replaced", "used to", "any more", "old key", "new key",
   "this release", "an earlier build"); the step labels go. The behaviour the readers found
   undocumented is described where it belongs: the output and the exit codes on the operations
   page and in the help text, `--no-prompt`, the engine check on every run, the deploy question
   before the host is prepared, `-o` (the umask's mode, the rename, the refusals, the
   question), `~` in every path key; for A also the generated files in a secret on every
   platform (docker's `_GEN_` variables, `create secrets` needed), the refused Secret named
   like one A writes and status JSON `schemaVersion` 2.
4. The developer page (A `docs/DEVELOPMENT.md`, B `docs/developer.md`): the module and its
   tag, the untracked `go.work`, the `devel` stamp, the output and exit-code packages, the
   test support and the catalogue test, the coverage figure.
5. Both: the `stop` text by choice 5. B: the keys B takes that no page names
   (`kubernetes.podAnnotations`, `podLabels`, `placement.tolerations`, `placement.labels`,
   `placement.podAffinity`, a row of its own for `watchBrokerNamespace`), and the
   `COMPOSE_PROJECT_NAME` advice removed (both tools pass `-p`).
6. A: `docs/test.md` gains the support notice, as M's has, and A's gate stops exempting it.
7. The app output says only what is true now (choice 3), with its tests and goldens. Found
   so far: A's usage error for a positional target or platform (`"%q is no longer a
   positional target"`, cmd/solmq-conn-util/main.go:464 and 611) says it is not an argument
   and names `--platform`; the strict decoder's hint in both tools (A internal/spec/env.go:149,
   B internal/config/load.go:152) sends the human to `docs/configuration.md` only; B's
   `convert` keeps its job and says what it does not carry over without "no longer"
   (internal/convert/convert.go:252, 445, 549, 557, 611), and its help drops "legacy"; B's
   warning on an admin Secret the env file "no longer names" (internal/cli/ops_k8s.go:763)
   says "does not name". The agent sweeps every printed string for the same words.

Gates per tool: `./scripts/dev.sh all scan`, the regen, `cov`.

## Settled here without a question

- Docs only: no behaviour changes in step 6, apart from what choice 1 brings in.
- Every body edit both tools already follow is applied; a rule enters the body only when both
  follow it (plan review P4).
- Every key a tool takes is documented. The `-o` mode is as ruled in step 5 (the umask's).
- The output samples in the docs are fixed by hand from the goldens and tests (choice 7A).
- After a timed-out delete B stops there and deletes nothing after it (to-do 12 left this
  open): 2A makes the remove fail, and rule 18 makes a second run finish the job.
- No shared tail check is added to M (to-do 14 asked for one): `runner.LogOptions.Tail` is a
  count by type, and `containercli` and `kube` already refuse a negative `Tail` or `Since`
  (containercli/lifecycle.go:59-62, kube/logs.go:64-67). What is left is each tool's flag.
- The context goes on the platform line, `:: platform: kubernetes (context prod)`, as plan AC's
  approved screen 2 draws it, in both tools (to-do 11 asked whether A prints it).
- `transform-headers` stays "deprecated by Solace" in A's docs and warnings: that is the
  connector's state today, not the tool's history.
- M's planning records (`docs/design/`, `docs/handoff/`, the build-order table in
  `docs/developer.md`) stay as history by the project's rule; the `Replaced by` doc comments
  on `containercli`'s builders name the client method to use and stay.
- The parity reader said M has no load-state read; it has, since T3
  (`systemd.Client.LoadState`, systemd/show.go:68-70).

## The four rules, built in this step (choice 1B)

M already holds what they need: `kube.DefaultDeleteTimeout` (300s) written on every delete and
a run-out wait read as `runner.ErrTimedOut` (kube/client.go:18-20, kube/clientutil.go:90-92);
`kube.Client.Pin` with `runner.ErrNoContext` (kube/client.go:154-167);
`systemd.Client.LoadState`; typed log options. M changes nothing but the body. In A and B:

| Rule | To-do | A | B |
| --- | --- | --- | --- |
| AD 1: the delete is bounded and says so | 12 | a timed-out `Delete` or `DeleteNamespace` prints `[fail] the deletion was asked for and goes on in the cluster` with a `>` line to run remove again; the gate keeps the namespace with a `[warn]`; exit 1 (2A) | the same, for the custom resource, its PVCs, pods and Secrets; nothing is deleted after the first that timed out |
| AD 6: `--tail` takes a count | 14 | `all` refused (exit 2) in the flag, help, docs, completions and tests; the 100000 cap stays; `-f` for `--follow` | `all` refused (exit 2); leaving the flag out means every line |
| AD 18: a remove can be repeated | 9 | `LoadState` first: a unit not found and no unit file means no stop; secrets go only after the unit is confirmed gone; then the engine is asked whether the container is gone, and the remove fails if it is not | the same; B's `serviceState` tolerance goes |
| AD 19: one context, pinned | 11 | every client of the run built from `Pin`'s answer; the context on the platform line | the same; `announceKubeContext` prints the pinned name, and the mate channel pins its own |

What a repeat remove prints is choice 8A, and a run with no context is choice 9A (below). A
smoke row records `systemctl --user stop <absent>.service; echo $?` (to-do 9).

## Choices 8 and 9 (answered 2026-12-19)

Verbatim: "8A. 9A.". The samples are sections 8 and 9 of `01-choices.md`.

- **8A.** A repeat remove prints one `[info]` line per thing already gone, then
  `[ ok ] remove podman`, and exits 0. With no unit file on disk, both tools remove the secret
  names the env file derives, so a first run that removed the unit and then failed leaves
  nothing behind: B does so today, A gains it. With the unit file on disk, the secrets are
  still read from it (step 3).
- **9A.** With no kubeconfig context (kubectl inside a pod) the run goes on unpinned and the
  platform line says so:
  `:: platform: kubernetes (no kubeconfig context; acting as the pod's service account)`.
  Nothing more is run; `WhoAmI` stays unbuilt (T7).

## How it is built

One commit per repo, the gates after each stage (owner 2026-12-18).

| Stage | Repo | What | The session runs |
| --- | --- | --- | --- |
| M | M | Part M | `./scripts/dev.sh all scan` |
| 1 | A, B | the four rules and the app output by choice 3 (code, tests, help text) | `all scan`, the regen, `cov` |
| 2 | A, B | `docs/parity.md`, the stale facts, A's generator source | `all scan`, the regen |
| 3 | A, B | the pages by choices 3 and 4 (`docs/migration.md` deleted), the developer pages, the missing keys, A's `docs/test.md` notice | `all scan`, the regen, `cov` |

Agents: Sonnet, one for M and one per tool. Stage 1's code in A and B is built while M's
body is written, since neither reads the other; each tool's `docs/parity.md` takes the body
once M is gated, before stage 1's gates, because `paritydoc.Check` in each tool's tests holds
the copy to M's body through `go.work`. The session reads every changed doc line against the code
claim it makes, and a Sonnet reviewer reads each tool's diff for any statement the code does
not bear out. Coverage floors: M 99.8%, A 96.5%, B 98.1%.

## Found while building (2026-12-19)

Three choices went to the owner, with samples in `05-build-choices.md`: 10, a podman unit file
on disk that systemd has not loaded (10A: skip the stop whenever systemd does not know the
unit); 11, a context read that fails for a reason other than "no context" (11A: the run stops,
exit 1); 12, A enabling linger before the deploy question (12A: ask first). Answered
2026-12-19, verbatim: "10A. 11A. 12A." Read as: a unit systemd does not know is never stopped,
with `[info] <unit> is not loaded; nothing to stop` when its file is on disk (the file is then
removed and systemd reloaded) and `is not installed` when it is not; a context read that fails
for any other reason stops the run before anything runs, exit 1, with a hint to set
`kubernetes.context` or fix the kubeconfig; A asks the deploy question before it enables
linger, and rule 20 names host settings among what is written only after the questions.

Settled while building: a namespace delete that reaches its bound fails the remove (the
table above, choice 2A); both tools ask the engine whether the container is gone before any
podman secret is removed, and after `compose down` on docker too (plan AD rule 18's order);
solace-util prints one platform line on Kubernetes, the context joined to its other notes
with "; " as solmq-conn-util does; a site's own cluster is pinned like the mate channel.

## Result as built (2026-12-19)

Built by Sonnet agents in the stages above, each stage gated by the session (regen reviewed
line by line), then a Sonnet reviewer per tool read every changed doc line against the code
and its findings were fixed. Final gates: M `all scan` green (no code change, coverage as
before); A regen, `all scan` and `cov` green at 96.5%; B the same at 98.1%. Nothing committed.

M:

- `paritydoc/body.md`: rules 1 to 19 corrected against the code (rule 4's restart-count
  command, rule 8's `Find` matching any one key, rule 9's `Decide` before `Read`, history
  words removed) and rules 20 to 31 added: 20 steps in one order (host settings such as
  linger after the questions, 12A), 21 a remove can be repeated (8A, 10A; the engine is asked
  whether the container is gone before any podman secret goes, and after `compose down`),
  22 one context (9A, 11A, a site's own cluster), 23 ownership labels (the Namespace and B's
  operator bundle exempt), 24 `~`, 25 the podman floor, 26 refuse what cannot be applied, 27
  the unit's podman, 28 the compose teardown file, 29 generated files in a secret, 30
  `atomicfile`, 31 the shared keys. Rule 1 and rule 9 state 2A for both deletes.
- `docs/todo.md`: items 9, 11, 12 and 14 closed; `docs/smoke.md`: the step-6 rows.

A (solmq-conn-util):

- Code: the bounded delete (`deletionContinues`, bare closing line); `--tail` a count, `-f`
  (the flag table gained a `Key` so `-f` and `--force` coexist); the repeatable podman remove
  (`LoadState`, 10A, `containerGone` by `inspect` on podman and docker, then the secrets, with
  the env-derived names when no unit file is on disk); one pinned context per run
  (`pinKubernetes`, `kubeClient`), on the platform line, an unreadable one exit 1 on every
  verb (`sessionFail`); linger after the deploy question (`runner.PodmanDeployAfter` with a
  `ready` step, 12A); history removed from printed text.
- Docs: `docs/migration.md` deleted (staged by the agent's `git rm`) and every link gone;
  history swept from every page and the help text; the behaviour of choice 3 described; the
  `stop` text (5); DESIGN.md section 13 rewritten in the present; troubleshooting gains the
  pods-by-name message and the half-failed podman redeploy; `docs/test.md` carries the support
  notice and the gate holds it; DEVELOPMENT.md names the module, `go.work`, `devel`, the test
  support and 96.5%. 1156 test functions.

B (solace-util):

- Code: the bounded delete on every delete (`deleteBounded`, an `alreadyReported` error so the
  closing line is bare); `--tail` a count; the repeatable podman remove (10A) and
  `containerGone` (a listing matched in Go) on podman and docker; the context pinned into the
  run's config, one platform line (`platformNote`, `kubePlatformLine`), the mate channel and a
  site's own cluster pinned (`pinned`), an unreadable context ends the run, exit 1
  (`contextErr`, `wireClosing`); history removed from printed text and from `convert`.
- Docs: `docs/migration.md` deleted and every link gone (B's CLAUDE.md included); the
  `convert` how-to and the private-key `.pem` note moved in present words; the keys no page
  named documented; the `COMPOSE_PROJECT_NAME` advice and `--allow-command` gone; output,
  exit codes, the delete bound and the context described; the `stop` text (5); `docs/test.md`
  rows rewritten in the present and its coverage history reduced to today's total (the totals
  stay in `scripts/logs/cov.log`). 1832 test functions.

Known limits, recorded and not changed:

- B checks the context before a command's own argument checks, so a run with both a usage
  error and an unreadable kubeconfig reports the context (exit 1) first.
- A's older kube tests run through a test runner that answers the context read and strips
  `--context`; the pin itself is held by tests of its own.
- `gofmt -l` with the local gofmt lists nine B files this step did not touch; the gates pass.
