# Plan AD: the three edit lists

Road piece 10 of "Road to the breaking tag" ([plan T](2026-12-06-plan-t-clients.md)): the
edits owed to the parity body, to `docs/developer.md` and the package docs, and to
`docs/test.md` and `docs/smoke.md`. Drafted 2026-12-11. The owner ruled D1 and D2 and approved the
build of lists 2 and 3 the same day (plan mode approval), and D3, PA, PB and the exit-code
choices on 2026-12-12. Open: how much of the exit-code contract moves into M.

A is solmq-conn-util. B is solace-util. M is this module.

No tool changes here. Part of this plan is built now, in M only (list 2 and list 3). The
parity body (list 1) is written here in full and applied later, in one step.

## How it was checked

Three read-only passes on 2026-12-11, each followed by spot checks of its main claims:

- the record: [plan Y](2026-12-10-plan-package-table.md), "Accepted and not built", home 10;
  plan T's own doc lists; every "for road piece 10" line of plans X, Z, AA, AB and AC;
- the parity body against A on its branch `adopt/go-deploy-utility` (tip `ef112aa`);
- the parity body against B on `main`.

Both tools pin M v0.1.3 and carry the 228 lines of `paritydoc/body.md` unchanged.

## The rule that sorts every edit

The parity body does not change before adoption. Both tools check their `docs/parity.md`
against it, and a tool linked through `go.work` would fail its gate at once (plans X and Z,
both approved). A new rule also enters "Contract" only when both tools follow it (plan review
P4, 2026-11-13). So:

- **List 1** holds the new wording. It is applied to `paritydoc/body.md` in road piece 15,
  with the re-sync of both tools, after both adoption rounds. Road piece 11 checks each tool
  against this wording.
- **Lists 2 and 3** are M's own documents and comments. They are true today and are built
  with this plan.

The body says "Both tools follow every rule in this section today". The two checks found
places where that is not so. Each is listed below as a correction (the words were wrong) or
as a gap (a tool does not follow the rule). Gaps are owner point D1.

## Owner points

Drawn out with samples in the owner's explainer (`erika-fb-tmp/road10-edit-lists/`).

**Ruled 2026-12-11.**

- **D1 a: a1.** B gains the probes for `broker start`, `stop` and `restart` on Kubernetes
  (`internal/cli/ops_k8s.go:541-564` write without one today; A probes `patch deployments`).
  The owner's words: "if things are probed, can we positively identify the sort of errors and
  remediation needed, hide the raw output, and prompt accordingly? if not I am leaning
  towards removing all command probes, show raw output, and suggest what could be the error
  base on the raw output." Answered under "What a check can say"; ruled PA1 on 2026-12-12.
- **D1 b: b1**, "same note as a1, right?". B runs `info` first on every run that uses docker
  or podman, `check` included. The note does not carry over unchanged: ruled PB1 on 2026-12-12.
- **D1 c: c1**, "but add to plan all exit codes and let's plan for a table to captured". B
  exits 2 on a mistyped top-level command. Every exit path of both tools is in the appendix
  [exit codes](2026-12-11-exit-codes.md), and rule 12 gains a table: see "Exit codes".
- **D1 d: d1.** A shows no restart count when systemd cannot answer.
- **D2: 2A.** A page `docs/deny-lists.md`, held to the code by a root test.

**Ruled 2026-12-12.** The owner's words: "D3: S7, but use "-" instead of "=". 07 exit codes,
as long as both are consistent... but will this be in M? 08 let's go with PA1 & PB1 - i might
change it later".

- **D3: S7, with dashes.** A list of checks ends with a summary line of dashes and one
  closing line that carries every tally:

  ```
  --- summary ------------------------------------------------
  [ ok ] validate: 3 ok, 1 warn, 1 skip, 0 fail
  ```

  Read as: only this line uses dashes, and the section lines that head a report keep `=`.
- **PA1 and PB1.** Every probe stays, and `info` stays first with the engine's own lines
  shown. The owner may change this later.
- **E1 to E5: both tools behave the same.** Read as the recommended option of each, since
  each makes the two tools agree: no command is 2; a declined question is 0 with a line; a
  `[fail]` row means exit 1; several instances and none named is 2; a follow ended by Ctrl-C
  is 0.

- **M: M1 (the owner's word: "M1").** `output` counts the rows of a list and prints the
  summary (W1), and a shared check holds the rows of the contract that need no engine.
  Worked out as [plan AE](2026-12-12-plan-exit-contract.md), approved 2026-12-12 with R1 (a
  report ends with the summary too) and S1 (eight rows in the shared check).

Settled here without a question, each following a ruling already on record:

- The body is frozen until adoption (plans X and Z).
- New shared behaviour goes into "Contract" as a numbered rule, not into the Divergences
  table: the table compares the tools, and after adoption there is nothing to compare.
- `env file` and `platform` are step lines (`::`), as the approved screens of plan AC draw
  them.
- N43 and N44 are read together: the limit helpers stay in M (N43), and one of them,
  `ProcLimits`, is replaced by a read in Go (N44). That removal is road piece 11.
- A rule names the module's package or client where the module does the work (design note,
  section 5). A tool's file is named only where the behaviour is the tool's own code. The
  file names are written at the re-sync, from the adopted code. Three are stale today:
  rule 5 (`createPodmanSecrets` is now `writePodmanSecrets`), rule 12 (A's mapping is in
  `main.go`) and rule 15 (A's code is in `namespace.go`).
- `docs/review/findings.json` is not edited by hand. CR-0014 closes at the next review run.

## List 1: the parity body

Applied in road piece 15. "Now" means the words are wrong today; "A" or "B" names the tool
that has to change first; "both" means both do.

### Contract

**Rule 1** (gdu 12; both). The delete is bounded:

> `kubectl delete -f - --ignore-not-found --timeout=300s` removes. When the bound ends the
> deletion has been asked for and goes on in the cluster, and the tool says so.

The 300s follows the owner's timing of one real broker remove (smoke, before the tag).

**Rule 2** (D1 a, ruled a1 and PA1; B). The words stay.

**Rule 3** (D1 b, ruled b1 and PB1; B). The words stay. One sentence is
added, since `info` cannot name the cause: "The engine's own lines are shown, followed by the
likely fixes for that engine."

**Rule 4** (now). Both tools reload only after a change, and neither restarts an unchanged
unit:

> After a unit file is written or removed the tool runs `systemctl [--user] daemon-reload`,
> then `start`, `stop` or `restart <service>`. A unit that did not change is not written,
> nothing is reloaded, and a running one is left running.

**Rule 5** (road piece 11's answer; B). The sentence "Stale secrets go with
`podman secret rm --ignore`" is true for A only. B removes secrets on `broker remove` alone.
What replaces the label method is the owner's question in road piece 11 (plan Y), and the
sentence takes one of two forms from that answer:

> A secret the new unit no longer names is removed by name with `podman secret rm --ignore`.
> The names come from the unit on disk before it is replaced, never from a label.

or

> Secrets are removed by name with `podman secret rm --ignore` on remove, after the unit is
> gone.

Rule 5 also gains, from gdu 1 (both): "Every `secret create` passes the ownership labels."

**Rule 6** (now for two details; gdu 14 for the tail; both). Three changes:

> Kubernetes uses `kubectl exec [-i] [-t] <pod> -n <namespace> [-c <container>] --
> <command>`.

> A file is uploaded with `exec -i ... sh -c 'cat > <path>'`, the path single-quoted and the
> body on stdin; a tool may have the script create the directory first.

> `--tail` takes a count of lines and never a word. `--tail 0` shows no line already logged,
> so with `--follow` it shows only what comes next. `-f` is the short form of `--follow` in
> both tools. `--previous` is refused on docker and podman.

The sentence "`kubectl logs` flags pass through" goes: the clients take typed options.

**Rule 7** (now; D1 d, ruled d1; A). The systemd count is for the deployment's own unit only:

> On podman the restart count of the deployment's own unit comes from systemd, not from the
> engine. A container the env file does not name shows the engine's count. When systemd
> cannot answer, no count is shown.

**Rule 8** (now). The listing may be narrowed to running containers:

> `<engine> ps --all --no-trunc --format` with a tab-separated name, image and status
> template lists the containers, with `--filter status=running` when only running ones are
> wanted.

**Rule 9** (gdu 1 as ruled at T9, gdu 12; both). The listing is wider, the gate reads no
label, and `--no-prompt` alone no longer deletes:

> After a successful remove the tool lists every namespaced kind in the namespace, reading
> names and owners only and no value of a Secret or a ConfigMap. A listing that is refused
> for one kind, or is otherwise incomplete, keeps the namespace.

> `delete namespaces` is probed before the question. The offer is a yes and then the name of
> the namespace typed in full. `--no-prompt` alone keeps the namespace;
> `--no-prompt --delete-namespace` deletes it, and `--delete-namespace` has no other effect.
> Without a terminal and without both flags the namespace is kept.

> A listing that fails or cannot be read, a refusal, a decline, a failed delete and a delete
> still in progress when its bound ends each keep the namespace with a `[warn]` line, and
> none of them fails the remove.

The list of what does not count stays, corrected at smoke (T9, point B).

**Rule 10** (no change to the words). A finding for road piece 11, not an edit: A's compose
file carries `application.yml` inline as `configs: content:`, and that file is built with
the status account's password. See "Handed to road piece 11".

**Rule 11** (now for the user; gdu 6 for the network; A). Two changes:

> Compose files carry `privileged: false`, `cap_drop: [ALL]`,
> `security_opt: no-new-privileges=true` and an explicit `user:`. Quadlet units carry
> `DropCapability=all`, `NoNewPrivileges=true`, `User=` and `Group=`. The user lines are
> left out only where the env file asks for the image's own user.

> Every artifact states its network. With no key a compose file writes its project network
> with `driver: bridge`, and a quadlet unit writes `Network=bridge`. Host networking is
> `network_mode: host` and `Network=host`, and is written only when the env file asks for
> it. A network that belongs to another container, another service or another namespace is
> refused. A Kubernetes manifest carries no network key.

**Rule 12** (D1 c, ruled c1; B, and A for the open choices). The rule gains the table under
"Exit codes" below, and its first sentences stay.

**Rule 13** (plan X, point 29; both). One sentence changes:

> A failed refresh is reported and retried, unless it is a usage error, which ends the loop
> with that error and draws nothing.

**Rule 14** (E24; both). Rewritten whole:

> 14. **No free-form command reaches a command line.** The program is a fixed name chosen by
>     a key: `kubernetes.cli` is `kubectl` or `oc`, `docker.cli` is `docker`, and podman is
>     always `podman`. `docker.compose` chooses the compose plugin or the standalone
>     `docker-compose`. `kubernetes.contextFile`, `kubernetes.context` and `docker.context`
>     are the only other words a file can add, each checked when the client is built. The
>     name is resolved through `PATH`, and a match in the current directory is refused.
>     There is no `command:` key and no `--allow-command`. To run with more rights, run the
>     tool itself under `sudo`.

`nerdctl` joins `docker.cli` after v1 (T6, point A). The key names follow road piece 9.

**Rule 15** (now). The last clause was not how A works, and the file was wrong:

> refused, the tool warns and carries on, and a deploy into a missing namespace then stops
> at its next probe or its first write.

**Rule 16.** No change.

**Rule 17, new** (gdu 3; both):

> 17. **Steps run in one order.** Deploy: validate and resolve, read-only preflight, compare
>     with what is running, ask, act. Remove: load the names, ask, preflight for what was
>     answered, act. A remove resolves no credential. Every question is answered before the
>     first write or delete; the one exception is the namespace offer of rule 9, which
>     follows the remove it depends on. Host checks sit in the read-only preflight, and a
>     change to the host comes after the question.

**Rule 18, new** (gdu 9; both):

> 18. **A remove can be repeated.** Removing what is already gone exits 0. A podman remove
>     skips the stop when the unit file is absent and the unit is not loaded, then removes
>     what is left. Every compose call passes `-p <project>`, and the project name is a key
>     of the env file. After a remove the tool asks the engine whether the container is
>     gone, and fails if it is not. Podman secrets are removed only after that.

**Rule 19, new** (gdu 11, E24; both):

> 19. **One Kubernetes context for the whole run.** The context is `kubernetes.context`
>     when the env file sets it, otherwise the session's current context, read once before
>     anything runs. Every kubectl call of the run carries it as `--context`. With no
>     context at all, as inside a pod on its service account, the tool says so, pins nothing
>     and continues. The name kubectl answers with is checked before it reaches a command
>     line.

The `auth whoami` line of gdu 11 is not in the rule: T7 ruled that `WhoAmI` waits.

**Rule 20, new** (gdu 1; both):

> 20. **Every object names the tool that made it.** Each Kubernetes object, compose service,
>     quadlet unit and podman secret carries the labels `app.kubernetes.io/managed-by`,
>     `services.solace.com/product` and `deploy.solace.com/instance`, with
>     `services.solace.com/solution` and `services.solace.com/developed-by` when the tool
>     sets them. A Kubernetes object also carries the annotations `deploy.solace.com/lib`
>     and `deploy.solace.com/version`. The labels are written and never read: every lookup
>     is by name.

**Rule 21, new** (gdu 2, plan Z; both):

> 21. **One thing is expanded in a config value.** A leading `~` in a path key becomes the
>     home directory of the user running the tool; `~user` is refused. Nothing else is
>     expanded: not `$VAR` or `${VAR}`, not a `~` further in, not a `~` in any other key. A
>     secret is never expanded, and a reference key names its variable. A `$` that is passed
>     on reaches the container as written.

**Rule 22, new** (N63; B):

> 22. **`version` prints the support notice.** Its first line is the tool's name, its
>     version, the Go version and the platform, and the short notice follows. `README.md`
>     and every page under `docs/` carry the notice directly under the title. Both tools
>     take the text from the shared `notice`.

**Rule 23, new** (plan AC; both). It replaces the open Output row:

> 23. **Everything printed has one look.** Both tools print through the shared `output`. A
>     result line starts with a tag of one width: `[ ok ]`, `[warn]`, `[fail]`, `[info]` or
>     `[skip]`. A line that says what the tool is working on or about to do (the env file,
>     the platform, each step) starts with `::`, set to end under the tag's `]`. A further
>     line of a message starts with `>` in that column. What a command prints, and what the
>     programs it runs print, appears as it happens; nothing is held to the end. A command
>     that changes something ends with one closing line, `[ ok ] <command> <platform>` or
>     `[fail] <command> <platform>: <cause>`. A list of checks and a report (`status`) end
>     with a line of dashes headed `summary` and one closing line that carries every tally
>     in the order of the tags, `[ ok ] <command>: 3 ok, 1 warn, 1 skip, 0 fail`, tagged
>     `[fail]` when a row failed. The rows are counted by `output`, not by the tool. A value
>     that was only read carries no tag in a report and `[info]` in a list of checks, and is
>     not counted. Control characters and invisible characters are shown escaped.

The summary is ruling D3 (S7 with dashes). A report ends the same way by ruling R1 of
[plan AE](2026-12-12-plan-exit-contract.md) (2026-12-12), which also puts the counting into
`output`.

**A rule for the shared keys** (gdu 19, E25; both) is not worded here. It waits for the
owner's rulings on P2, P3, P5 and P6 (road piece 9), as does the list of keys under
"Inherent differences". It is written with road piece 11.

### Divergences

| Row | Change | When |
| --- | --- | --- |
| Compose file | both cells read "handed to compose on stdin with `--project-directory` set to the env file's directory, never written" and "the same" | now: A sets it too |
| Redeploy over a running service | the row stays; its decision is rewritten (below) | gdu 10 |
| Namespace gate details | "probes `delete namespaces` before asking" becomes "probes `delete namespaces`, then asks a yes and the typed name" | gdu 1, T9 |
| Output | the row goes; rule 23 takes its place | plan AC |

### Decisions

**Confirmation without a terminal** (now). One paragraph is added:

> An offer that follows the command's work is not such a question. Without a terminal the
> namespace offer and `solace-util`'s restart offer are declined, and a line says what was
> left. `solace-util`'s question about watching every namespace always needs a terminal:
> `--no-prompt` does not answer it.

**Redeploy over a running service** (gdu 10; both). The podman sentence is replaced:

> A quadlet unit carries a label set from a digest of the unit's text alone, and it is
> compared with the label of the running container. Nothing taken from a secret's value is
> written to a label. A secret that was written and never applied is found by comparing the
> secret IDs the running container recorded with the store's IDs for the same names. A
> mismatch of either kind counts as a change and forces a `daemon-reload` before the
> restart.

**Namespace gate** (gdu 1, T9). "what either tool asked before deleting is asked" gains "and
a delete is confirmed by typing the namespace's name".

### Inherent differences

- **Workload** (now): "`solmq-conn-util` renders a Deployment with its ConfigMap, its
  Secrets and a volume claim for its libraries, and a Service unless the env file turns it
  off."
- **Registry** (now): "`solmq-conn-util` pulls the image on docker when it has to read the
  entrypoint and the engine does not hold the image."
- **Host limits** (N43; now for `shm`, B has no such host check): "The `fs.nr_open`, nofile,
  memlock and session core checks match the broker's needs, and only `solace-util` runs
  them. The core check itself is shared (`rootless`): any tool whose unit sets a core limit
  needs it. `solmq-conn-util`'s unit sets none."

### Runner seams

- **Verbose trail**, A's cell (now): "no command trail; `status --verbose` prints one timed
  line per step".
- **Environment for the child**, B's cell (N8; B): "compose and the user session; every
  other holder refuses it".
- The closing line becomes "Output is rule 23."

### What the body does not gain

- B's file copy through `kubectl cp` and `<engine> cp`: one tool only.
- A's refusal of `--no-prompt` on a Kubernetes deploy (exit 2): A's comment says B does the
  same; not checked in B. Road piece 11 checks it, and it enters rule 12 if both do.
- A's reads of existing Secrets before an apply, and its note for an unchanged volume.

## What a check can say

The owner's question on D1 a and b, answered from the code.

| Check | Said for certain | Stays a guess | Raw output |
| --- | --- | --- | --- |
| `auth can-i` answers `no` | which permission, in which namespace, which binding to ask for | nothing | hidden; the tool prints its own message (`rbac.RefusedError`) |
| `auth can-i` gives no answer | that the cluster did not answer | why: an expired login, no context, a server that is down | kubectl's line is shown, then a login hint (`rbac.Run`) |
| `<engine> info` fails | that the engine did not answer | why: a stopped daemon, the docker group, the context, the user session, no subuid range | the engine's lines are shown, then the likely fixes for that engine (`containercli.EngineHint`) |

- A probe covers permissions only. A write can still fail for another reason (an admission
  rule, a quota), and that error is always shown as kubectl wrote it.
- Beyond the message, a probe stops a deploy or a remove that writes several kinds before
  its first write, and it stops the namespace offer from asking for a delete that would be
  refused.
- For a command that writes one thing (start, stop, restart) a probe buys the message only.
  kubectl's own refusal there is one precise line, and `kube.Forbidden` recognises it.

**Ruled PA1 and PB1 (2026-12-12; the owner may change it later).** One rule for both checks:
what a check can say for certain it says in the tool's words and the raw output is hidden;
what it cannot, it shows raw and follows with a suggestion. Every probe stays, start, stop
and restart included. `info` stays first on every run, with the engine's own lines shown.
Not taken: probing only commands that write more than one kind; no probes; naming the cause
of a failed engine check from a list of known messages (possible later, after the smoke
runs); checking the engine only before a change; no engine check.

## Exit codes

Every exit path of both tools is in the appendix [exit codes](2026-12-11-exit-codes.md). Rule
12 gains this table at adoption.

| Situation | Exit |
| --- | --- |
| The command did what it was asked | 0 |
| Help was asked for (`help`, `--help`) | 0 |
| A question was answered no, and nothing changed | 0, with a line that says so |
| The namespace offer kept the namespace, for any reason | 0, with a `[warn]` line |
| A step taken only for convenience was refused (a rollout wait, a read-back) | 0, with a `[warn]` line |
| A list of checks with warnings or skipped rows only | 0 |
| A watch or a log follow ended by Ctrl-C | 0 |
| No command was given | 2 |
| An unknown command, flag or value; a wrong number of arguments; `help` for an unknown command | 2 |
| A flag that has no effect on this command or platform | 2 |
| The env file is missing, unreadable or invalid, or a file or variable it names is | 2 |
| Any other input file is unreadable or wrong | 2 |
| The platform cannot be chosen: several sections, no `--platform`, no terminal | 2 |
| Several instances match and none was named | 2 |
| A probe was refused; the cluster or the engine did not answer | 1 |
| A host check failed | 1 |
| A command the tool ran failed or timed out | 1 |
| A question needs an answer, and there is no terminal and no `--no-prompt` | 1 |
| A list of checks with a failed row | 1 |
| A report with a `[fail]` row (`status`) | 1 |
| A session (`cli`, `shell`) ended with status N | N |
| A session's program was killed by a signal, or never started | 1 |
| Ctrl-C or a termination signal anywhere else | the process ends by the signal; the tool sets no code |

A crash is a bug and exits 2 from the Go runtime; it is not part of the contract.

Under the table, rule 12 gains one sentence ([plan AE](2026-12-12-plan-exit-contract.md)):
"Both tools' tests run the module's `exitcodetest` on the rows a tool reaches with nothing
real behind it: no command, an unknown command, flag or value, a wrong number of arguments,
`help` for an unknown command, help, and a missing env file."

Ruled 2026-12-12 ("as long as both are consistent"), read as the recommended option of each:

- **E1.** No command given is 2 in both, at the top and under a bare group of B.
- **E2.** A question answered no is 0 everywhere, always with a line. B's three declines that
  exit 1 (the operator downgrade, watching every namespace, the `-o` overwrite) change.
- **E3.** A `[fail]` row means exit 1, in a list of checks and in a report. B's `status`
  changes, and A's views are evened out. A watch still ends with 0.
- **E4.** Several instances and none named is 2 in A; the picker is still printed.
- **E5.** A log follow ended by Ctrl-C is 0 in both, and the row "A cancelled log follow"
  leaves the runner table.

Not choices, by the contract's own definition of a usage error (adoption lines for B):
`help <unknown>`, `auto-complete` with no shell, a `convert` source that does not convert.
B also gains A's check for a terminal before an interactive session (exit 1, naming the
one-command form).

## Exit codes in M

The owner asked: "but will this be in M?" Today:

- **In M already.** `exitcode` holds the three codes, turns an error into a code (`Code`),
  marks a usage error (`Usagef`, `AsUsage`) and passes a session's own status through
  (`ChildExit`). Both tools use it. The table above goes into M's parity body, which both
  tools must carry unchanged.
- **Not in M.** Which situation is which. Each tool decides that in its own code, by marking
  an error or not, and that is where the two drifted (the twelve rows of the appendix).

Ruled M1 on 2026-12-12 and drafted as [plan AE](2026-12-12-plan-exit-contract.md). As
proposed to the owner:

1. **The summary in `output`** (W1). A tally of the rows a list printed, and one call that
   prints the dashed line and the closing line and returns the failure. The exit code 1 of
   ruling E3 then follows from the same call in both tools, and neither counts for itself.
2. **A shared check of the contract** (`exitcode/exitcodetest`), in the way `artifacttest`
   and `noticetest` hold other rules. Each tool hands it a function that runs the tool with
   an argument list and returns the code, and its own arguments for each situation that
   needs no engine: no command, an unknown command, an unknown flag, `help` for an unknown
   command, `--help`, a missing env file. One table in M, run by both tools' tests.
3. **Left to each tool**, held by the parity table and the adoption lines: a declined
   question, several instances, a follow ended by Ctrl-C. These need a prompt, an engine or
   a signal, which a shared test cannot stage without each tool's own fakes.

The other choice is W2: the table lives in the parity body only, and each tool counts and
classifies for itself.

## List 2: `docs/developer.md`, package docs and comments (built now)

1. **N5.** `runner/result.go`, the `Argv` comment: "Argv is the program and its arguments as
   built. Argv[0] is the name the builder wrote, not the path it was resolved to." The same
   sentence joins the `Result` paragraph of `docs/developer.md`.
2. **Plan T, package docs.** `containercli/containercli.go`, `kube/kube.go` and
   `podman/podman.go` say "Nothing here executes". Each becomes: "The builders and parsers
   here execute nothing: a tool runs the returned Cmd through its Runner, or calls the
   `Client`, which runs it." `runner/runner.go`, the package comment: "only code that holds
   a Runner executes one: a tool, or a client the tool hands its `Setup` to."
3. **Plan T, the `Echo` row** of `docs/developer.md`: "`W` becomes required at the last
   adoption step."
4. **The stale comment** in `paritydoc/paritydoc_test.go` ("TestBodyShape pins the length on
   purpose") loses its bracket: the test no longer checks a length.
5. **The catalogue** (`docs/design/2026-11-17-catalogue.md`): a status line under the
   existing one, naming plan T as built and the plans that followed. The old line stays.
6. **`docs/todo.md`.** Items 1, 2, 3, 6, 9, 10, 11, 12, 14, 16 and 19 gain one line: "Parity
   wording: plan AD." Nothing is rewritten.
7. **S1** (D2). As recommended: a new page `docs/deny-lists.md`, with the support notice
   under its title. One table per list (compose, quadlet, Kubernetes pod, Kubernetes
   container), with the key, its group and the group's reason sentence, so every key has its
   reason. The page names the release each list was checked against and says the lists are
   read again on every compose, podman and Kubernetes release. A root test,
   `TestTheDenyListPageMatchesTheLists`, compares the page with `internal/posture`. `README`
   and `docs/developer.md` link to it.
8. **Plan T, road rows 10 and 15**: their status says the lists are drafted in this plan.

## List 3: `docs/test.md` and `docs/smoke.md` (built now)

- `docs/test.md`: the row and totals for the new root test (D2 as recommended), and the
  coverage line after the gates.
- `docs/smoke.md`, three additions, all "not yet run":
  - gdu 9, in section T3: the bare host check `systemctl --user stop <absent>.service;
    echo $?`.
  - a new section AC: the five screens of plan AC on a Linux terminal and on a PowerShell
    5.1 console.
  - a new section AB: `Prompter.Choose` at a real terminal and under a mintty-style shell.

## Handed to road piece 11

Tool changes the two checks call for. Each is put to the owner there.

- B: probes for `broker start`, `stop` and `restart` on Kubernetes, through `rbac.Run`
  (D1 a).
- B: `info` first on every run that uses docker or podman, `check` included (D1 b).
- B: a mistyped top-level command exits 2 (D1 c).
- A: no restart count when systemd cannot answer (D1 d).
- A: the status account's password leaves the inline compose config
  (`internal/dockergen/dockergen.go:109`, `internal/gen/gen.go:425`). Read in part only;
  road piece 11 reads it in full.
- A: `validate` reaches `podman info --format` without the engine check before it.
- A and B: every keep path of the namespace gate prints a `[warn]` line; A prints three of
  its six without one today.
- A: a Kubernetes remove prints one closing line, not two.
- A: `validate` ends with the closing line of rule 23, not `N error(s)` and `ok: no errors`.
  B: `check` ends the same way, not with `N check(s) failed; the rows tagged [FAIL] ...`.
- B: `--pod` is checked before the watch loop starts (plan X).
- Whether B refuses `--no-prompt` where it does nothing, as A's comment says.
- Rule 5's stale secrets, with the label question already listed there (plan Y).
- B: `help <unknown>`, `auto-complete` with no shell and a `convert` source that does not
  convert exit 2; an interactive session without a terminal exits 1 with a hint.
- A and B: the rulings E1 to E5 (see "Exit codes"), and B's probes and engine check (PA1, PB1).
- The shared-keys rule and the list of inherent keys, after P2, P3, P5 and P6.

## Not in this plan

Any change to A or B. Any edit of `paritydoc/body.md`. The wording of the shared-keys rule.
The file names at the end of each rule. Running a smoke row.

## Verification

After the build: `./scripts/dev.sh all scan`, then `./scripts/dev.sh cov` against the 99.9%
floor. The build adds comments, documents and one root test, so no package's coverage moves.

## AD as built (2026-12-11)

Lists 2 and 3 are built by one Sonnet agent and reviewed. The gates pass: build, vet, test
and scan through `./scripts/dev.sh all scan`, and `./scripts/dev.sh cov` at 99.9%, the floor;
the same seven functions as before sit below 100%. `docs/test.md` lists 137 test files and
1180 test functions.

- The page is `docs/deny-lists.md`: 61 compose keys, 59 quadlet keys, 28 Kubernetes pod keys
  and 17 Kubernetes container keys, each with the reason sentence the code returns.
- Two root tests in `docs_test.go`: `TestTheDenyListPageMatchesTheLists`, and
  `TestTheDenyListComparisonFindsWhatIsWrong` for the comparison itself (the pattern of the
  package-table gate). The package table's root row gains `internal/posture`.
- Not built: the notes plan T promised on todo items 4, 6, 7 and 12. Plan T does not say
  which part carries each, and items 2 and 7 went to plans Z and W; nothing is lost by it.
- Two review changes: a comment line in `runner/runner.go` and one in `docs/developer.md`
  rewrapped.
- List 1 is not applied, and neither tool is touched.
