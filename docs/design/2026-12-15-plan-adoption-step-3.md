# Plan AH, step 3: the clients

The third go-ahead note of the round planned in [plan AH](2026-12-12-plan-adoption.md).
Drafted 2026-12-15. Approved 2026-12-15 ("start all if possible"); every choice answered, the
last (choice 8, the podman program check) the same day.

A is solmq-conn-util, B is solace-util, M is this module. The code was read on 2026-12-15 at
M 785cbf0, A 215c942 and B 834fbc0 (both on `adopt/go-deploy-utility`) by three read-only
readers. Their reports, with every claim cited by file and line, are
`erika-fb-tmp/road11-step3/findings/m-clients.md`, `a-clients.md` and `b-clients.md`. The
session checked the claims the choices turn on. The choices with samples are in
`erika-fb-tmp/road11-step3/01-choices.md`.

## Decided before

- Plan AH, row 3: every wrapper moves to `containercli`, `inspect`, `podman`, `systemd`,
  `rootless`, `kube`, `rbac.Run`, `nsgate.Read` and `Decide`; pods by name; `execguard`,
  `--allow-command` and approvals go. In M first: the new gate form of `confirm`, added
  beside `Gate`. M only adds during the round; removals wait for the last step.
- Plan AH, "Settled": A's live podman checks and B's `describe`, `set env` and column reads go
  through the clients' general `Run` and `Output`; B's host commands (`mkdir`, `chown`,
  `sysctl`) stay plain runner calls; `podman.Client.CreateSecret` writes the identity labels on
  B's secrets too; A's `status --all` reads `top` one namespace at a time (T8, point C).
- Lookups by name only, never by label or selector (owner 2026-12-09). `ListLabelled`,
  `NamespaceLabels` and `WhoAmI` are not built (T6 to T9).
- The namespace gate (T9): it reads no label; every namespace takes a yes, then the typed
  name (`confirm.AskName`); `nsgate.Decide` takes `--no-prompt` and `--delete-namespace`
  (kube/nsgate/decide.go:6-45). `--no-prompt` alone keeps the namespace.
- E24 and plan Z: the `command` keys gave way to `cli`, `context` and `contextFile` (step 1);
  `execguard` is deleted in the last step, its character names being `charset`'s.
- N18 and N19 (accepted 2026-11-18): the tool works out "approved" itself and passes the words
  of its own alternative; `Options.NoPromptFlag` goes; the unanswered case becomes an error
  inside the form; two plain error values replace `NotTerminalError` and `Unanswered()`.
- docs/todo.md item 10 (2026-11-14): the podman unit carries a digest label of the unit text
  (landed in step 2); a deploy compares it, and the secret IDs the running container
  recorded, against the store; a mismatch counts as changed and forces a daemon-reload.
- docs/todo.md items 16 and 18: the label method for stale secrets and Kubernetes leftovers is
  overridden by the names-only ruling; "Failed removal" stands (a deploy names what stayed and
  exits 0; a remove exits non-zero when a Secret survives). What replaces the label method is
  asked here.
- The step-2 note, "Not in this step": the running-container compare, the down form of a
  compose remove, `execguard` and `--allow-command`, stale secrets and leftovers by name.

## What the readers found

- M: every client call the tools need is built (runner.Setup, the clients, Pods/PodsOf, Logs,
  WorkloadLogs, Top, Get, RolloutStatus, DeleteNamed, rbac.Run, nsgate.Read and Decide,
  podman SecretIDs). Not built: the new gate form (confirm has Gate, Ask, AskName and Choose,
  confirm/prompter.go:109-176); a compose down without a full file (ComposeDown refuses an
  empty File, containercli/compose.go:64-69); a reader of `Container.SecretRefs`; an exec that
  returns stdout on a non-zero exit (`ExecOutput` answers through `core.Answer` without
  `AnyExit`, containercli/exec.go:29-39, kube/pod.go:81-92).
- A: `runner.go` (1245 lines) shrinks to about 260-300; approvals are 144 identifier uses in
  17 files, 13 files import `execguard`; about 60 of `runner_test.go`'s 95 tests are M's own
  already and go, plus about 40 guard, allow-command and selector tests; 144 tests in
  `main_test.go` use a fake runner. One selector lookup: kubeDiscovery's `app=<name>`
  (A:cmd/solmq-conn-util/instances.go). `status --all` matches containers by image in Go. A's
  stale podman secrets are already found by name (the fixed list and the old unit's
  `Secret=` lines); A removes no Kubernetes leftovers.
- B: about 24 files; 65 `engine.*` calls, 21 `Cmd` literals, 15 `kube.Get` in 8 files; about
  1300 lines of tests go (allow-command, execguard, command). The step-1 seam is
  B:internal/config/execguard.go:123-166 with the `...Command` accessors. One selector
  lookup: the operator's pods by `control-plane=controller-manager`
  (B:internal/k8s/operator.go:632). `--no-prompt` deletes the namespace today. B creates and
  removes only the secrets the current file names, so a dropped one stays, the
  server-certificate secret (it holds the private key) among them; on Kubernetes a dropped
  TLS, pull or additional-user Secret stays. `NoEnv` refuses any `Cmd.Env`; the podman
  session variables are set on B's own process with `os.Setenv`.

## Step 3 in M (first)

M only adds. Settled additions:

1. **`confirm.Confirm(prompt, form, approved, doing, instead)`**, beside `Gate` (choice 1,
   N18's shape). The tool passes what its own flags approved and the whole way out
   (`instead`, e.g. `pass --no-prompt --delete-namespace`); without a terminal and without
   approval it is an error naming `instead`, and an unanswered prompt is an error inside. The
   prompt is passed whole, hint included, as `Gate` takes it today.
2. **An exec that keeps its output on a non-zero exit**, for `containercli` and `kube`
   targets, as `kube.Client.Output` already has `AnyExit`: B's import driver reports a
   rejected chunk as a non-zero exit with output to parse (B:internal/broker/importops.go:
   873-890, broker.go:215-220). A client call a tool needs and M lacks.

3. **A compose teardown file** in `containerart/compose` (choice 3): the project and one
   service by name, each checked as a compose name; both tools pipe it to `ComposeDown`.
4. **The podman running-container compare** (choice 4): one pure function; the running
   container's labels and secret references, the unit's `File.Digest` and the store's secret
   IDs in; changed or not out. Any read error counts as changed (podman.Client.SecretIDs).
5. **Any program as `cli`** (choices 2 and 8): `containercli` (docker and podman) and `kube`
   take any single program, a bare name (no whitespace, shell or control character, no path
   separator) or an absolute path (held to the host-path rule, so a Windows path with a space
   is taken), never starting with `-`, and run directly, never through a shell; the
   arguments stay the platform's. A privilege-escalation wrapper (the list `execguard` holds)
   is still refused, as today. Each client gives one sentence when the program is not the
   standard one (`running /opt/bin/kubectl in place of kubectl`), so both tools word it the
   same and print it as an info line.
6. **A find for `--all`** (choice 6): one call per platform that returns what matches any of
   three keys, in listing order and without repeats: a label the tool wrote at deploy, a part
   of the name, and the image's own name (the last path element, tag and digest removed,
   compared exactly). Read-only; nothing in M acts on what it returns.

The signatures, fixed here so the three repos can be built at the same time:

    // confirm
    func (p *Prompter) Confirm(prompt string, f Form, approved bool,
        doing, instead string) (bool, error)
    //   approved: (true, nil), nothing read. Otherwise Ask; a decline is (false, nil); no
    //   terminal or no answer: "confirming <doing> interactively: <cause>; <instead> instead".

    // containercli
    type Config struct{ ...; CLI string }      // docker and podman; empty is the engine's name
    func (c Config) Notice() string            // "" or "running <cli> in place of <engine>"
    type Find struct {
        Label        string   // key or key=value, matched by the engine's label filter
        NameContains string
        ImageNames   []string // compared with ImageName(row.Image)
        RunningOnly  bool
    }
    func (c *Client) Find(ctx context.Context, f Find) ([]Row, runner.Result, error)
    func ImageName(ref string) string          // "reg/ns/name:tag@sha256:..." -> "name"

    // kube
    type Config struct{ ...; CLI string }      // any program; empty is kubectl
    func (c Config) Notice() string
    type Find struct {
        Label        string   // key or key=value, matched in Go on metadata.labels
        NameContains string
        ImageNames   []string // any container or init container of the pod template
        Namespace    string   // empty: every namespace
    }
    func (c *Client) Find(ctx context.Context, kind string, f Find) ([]byte, runner.Result, error)
    //   one `get <kind> -o json` read; the answer is a List document of the matched items,
    //   so a tool's parser of `get -o json` reads it unchanged.
    func IsForbidden(err error) bool           // a refused read, for the namespace fallback

    // both: ExecOutput (the clients and their Targets) returns what the command wrote on
    // stdout beside the error when it ran and exited non-zero.

    // containerart/compose
    func Teardown(project, service string) ([]byte, error)

    // podman
    type RunningUnit struct{ Labels map[string]string; SecretIDs map[string]string }
    func Changed(running RunningUnit, unitDigest string, store map[string]string) bool

The names of the compose and podman pieces may follow the package's style; the behaviour
may not change.

Tests and docs/test.md in the same change.

## Step 3 in A and in B

- Every wrapper and direct call moves to the clients built from `runner.Setup`; the step-1
  seam (the function that builds the old command line) goes.
- The tools stop calling `execguard`. Their character checks call `charset`, whose
  `IsControl` also refuses U+0085 (NEL), which `execguard.IsControl` let through (A 5 uses,
  B 3): a value holding NEL is now refused. `--allow-command` (A and B) and A's `--command`
  go; the `cli` keys take any program and the tools print the clients' sentence (choice 2).
- Pods by name: A's `app=<name>` lookup and B's operator-pod selector become `Pods(kind, name,
  ns)`; B knows the operator Deployment's name from its own bundle.
- The namespace gate on `nsgate.Read` and `Decide` with `Ask` then `AskName`, and a
  `--delete-namespace` flag in both tools (T9). In B, `--no-prompt` alone no longer deletes
  the namespace.
- Every `Gate` call and hand-built fold of `Ask` moves to `Confirm` (A 3 and 2, B 5 and 2);
  B's `confirmRestart` stays `Ask`.
- Secrets on Kubernetes are read through the clients' guards: A's status check becomes an
  existence read (`-o name`); B reads the one annotation of its TLS Secret through the general
  `Output` with a jsonpath on the metadata only.
- B's podman session variables go to the clients' `Env` (podman, systemd, containercli) in
  place of `os.Setenv` on the process (no global state); `NoEnv` stays on the kube Setups and
  the transports, where nothing sets an environment. B's host reads go through
  `rootless.Host`.
- The compose down form and the podman compare from M (choices 3 and 4). Secrets per choice
  5: only the names the current env file derives; podman remove keeps its secret removal as
  today; the docs give the commands that remove a dropped secret by hand.
- `status --all` (choice 6) uses the find with all three keys: the tool's ownership label
  (`app.kubernetes.io/managed-by=<tool>`), a part of the name and its image names (A:
  `solace-pubsub-connector-ibmmq`; B: the broker images it knows, standard, enterprise and
  the `pubsubplus-` spellings). The name part is each tool's own, from its default names. B
  keeps listing every resource of its broker kind on Kubernetes, which already holds every
  broker the operator runs. If listing every namespace is refused, the tool warns and lists
  the env file's namespace.
- Tests: rewritten tests may use `runnertest` and `kubetest`; the sweep of the remaining fake
  runners is step 5. A test of behaviour M now owns goes, with its row in docs/test.md.
- Docs: configuration.md and the help text (flags), migration.md (the removed flags, NEL,
  `--delete-namespace`, the namespace kept under `--no-prompt` in B), operations.md, test.md.

## Settled here without a question

- A's status parsers take the clients' bytes in step 3; whether status is rebuilt on the
  decoded types is step 4's (printing).
- Output keeps streaming where it streams today; sinks are step 4.
- `Top` per namespace (T8, point C). `Pods` cannot tell "no pods" from "no such workload";
  the tools say "no pods found for <kind>/<name>", as today.
- `runnertest` is step 5; step 3 touches only the fakes its rewrites need.

## Choices for the owner

Recommended option first. Samples in `erika-fb-tmp/road11-step3/01-choices.md`.

1. **The new gate form.**
   a) N18's shape: `Confirm(prompt string, f Form, approved bool, doing, instead string)
      (bool, error)` on `Prompter`, beside `Gate`; the tool passes its flag's value and the
      words of its alternative (`--no-prompt`, `--install`, `--no-prompt --delete-namespace`);
      an unanswered prompt is an error inside. The two N19 error values come in the last step.
   b) `Require(prompt, f, doing, instead)` without `approved`: the tool checks its flag first.
   c) `Gate`'s arguments plus an options struct.
   **Answered: a** (owner 2026-12-15: "so instead of different functions, you're saying to
   change all to confirm() ? if so, yes."): every `Gate` call and every hand-built fold moves
   to `Confirm`; `Gate` goes in the last step. `confirmRestart` (B) stays `Ask`: it declines
   without a terminal and has no way out to name.
2. **`--allow-command` (A and B) and A's `--command`.**
   a) Deleted in step 3 with the `execguard` calls; migration.md says what replaces them
      (`cli`, `context`, `contextFile`, E24). Nothing is left to approve.
   b) Kept for one release as flags that do nothing and warn.
   Asked back ("does cli not check anything? ... i don't find restricting the commands much
   value add as the user can always repoint the command to something else. suggest how
   else"), then **answered: "Any program, said aloud"** (owner 2026-12-15): `cli` takes any
   single program, a bare name or an absolute path, held to the token rules (no whitespace,
   no shell or control character, no leading `-`) and run directly, never through a shell;
   the arguments stay the platform's. When it is not the standard program the tool says which
   it runs and goes on. `--allow-command` and `--command` go. In M: the client checks of
   `containercli` and `kube` widen (an addition in the round's terms).
3. **The compose down form.** Both tools write the same small teardown file today (project and
   one service by name, `image: scratch`; A `dockergen.Teardown`, B `render.ComposeTeardown`).
   a) M adds it to `containerart/compose` (project and service names, checked as compose
      names); both tools call it. One artifact, one home (CLAUDE.md, 2026-11-15).
   b) Each tool keeps its own.
   **Answered: a** (owner 2026-12-15).
4. **The podman running-container compare (item 10).**
   a) M adds one pure function: the running container's labels and secret references, the
      unit's `File.Digest` and the store's secret IDs in, changed or not out. Both tools need
      the same compare.
   b) Each tool composes `Inspect`, `File.Digest` and `SecretIDs` itself.
   **Answered: a** (owner 2026-12-15).
5. **Stale secrets by name (items 16 and 18).**
   a) Each tool's candidates are every secret name its config can build, minus the names the
      current file builds; they are removed by name (`podman.Client.RemoveSecrets`,
      `kube.Client.DeleteNamed`), idempotent, with "Failed removal". Secrets only in step 3
      (podman and Kubernetes); B's admin Secret stays exempt while its data is kept. The
      other leftovers of item 18 (workloads, the PV) are planned after the round.
   b) As a), plus a by-name read of each candidate's labels before the delete, on podman only
      (Kubernetes has no label read in M).
   c) Today's behaviour in step 3 (A by name, B none); items 16 and 18 after the round.
   **Answered** (owner 2026-12-15): "if the user updated env.yaml, we only care about what
   can be directly derived from the updated env.yaml and not anything else", then, on the
   session's reading, "yes. but podman keeps its secret remove". So deploy and remove act
   only on the names the current file derives, and nothing an earlier file made is looked
   for; on podman, remove keeps its secret removal as today (A also removes the names the
   deployed unit's `Secret=` lines hold and its fixed list). A secret dropped from the file
   otherwise stays, and the docs give the command that removes it by hand. docs/todo.md items
   16 and 18 close as decided not to build; the parity body's rule 5 follows in step 6.
   Then, 2026-12-15: "for podman delete, secret lookup remains from within the quadlet file
   that was deploy." Podman remove in both tools reads the deployed unit before deleting it
   and removes the secrets its `Secret=` lines name, the tool's own names only, through M's
   `quadlet.SecretNames`; with no unit on disk B falls back to the names the current env file
   derives. A dropped secret that the deployed unit names is therefore removed on podman.
   Then, 2026-12-15, on a redeploy: "B should also delete all the secrets inside the quadlet
   unit - same as A. can we make this a M behaviour?" M gains `quadlet.StaleSecrets(previous,
   next)` and `podman.Client.RemoveStaleSecrets`: a podman redeploy in both tools removes every
   secret the previously deployed unit mounts that the new unit does not, after the new
   secrets are stored and before the start (podman keeps a removed secret inside a container
   that uses it). A keeps its fixed file-secret names on top.
   Docker has no secret to remove: compose reads each value from the environment of its own
   process and puts it into the container, so `compose down` takes it with the container.
6. **`status --all`.** A lists containers by image; B lists its custom resources by kind and
   its containers by image. Neither is by label, neither is by name.
   a) Kept as read-only listings: nothing listed is acted on.
   b) Dropped in both tools.
   Answered "keep - not by image name but with substring of deployment name or label. m
   implements both, A&B decides what to pass. assess and evaluate if this is feasible.
   propose any better options." Assessed in `01-choices.md` section 6 (feasible on every
   platform; a read-only carve-out from the names-only rule of 2026-12-09), then answered "A
   label, B substring", then on the substring question **"--all should do a few things
   altogether: 1) list by labels that was included by utility during deployment 2) list by
   substring kind name 3) list by image match (image name only e.g. last part after "/", but
   without the tag)"** (owner 2026-12-15). Every action stays by name.
7. **The shape of step 3.**
   a) Two parts per tool, each gated and committed on its own: 3a the clients, `execguard`
      and the flags, pods by name; 3b the gate form, `--delete-namespace`, the compare and
      stale secrets.
   b) One part per tool, as steps 1 and 2.
   **Answered:** "1 part per tool but make changes in parallel/agents" (owner 2026-12-15).
   One build, review, gate run and commit per tool, the work split among agents (Executor).
8. **`podman.cli`.** Asked 2026-12-15; the owner: "as docker and kubernetes both has cli,
   podman should have it too for consistency - let me know if otherwise". The session's
   caveat, put back to the owner: quadlet units are started by systemd with the podman its
   generator belongs to, never with the tool's program. So `podman.cli` would reach only the
   tool's own calls (secrets, inspect, logs, ps, the version floor), and a program that is
   not that same podman would create secrets in another store, or pass the 5.3 floor while
   systemd runs an older podman. **Answered: "add it. but how can we ensure podman create
   secret rans the same as systemctl quadlet?"** Put to the owner with three ways (choices file
   section 8), then **answered: "Same program file"** (owner 2026-12-15). Deploy on podman writes
   the unit, reloads systemd, reads the program the unit runs (`ExecStart`'s `path=`), resolves
   `podman.cli` and that program to real files (PATH, then links) and refuses before any
   secret is created or anything started when they differ, naming both and the fix (set
   `podman.cli` to the unit's program, or leave it out). A wrapper script is refused too.
   `validate` checks `podman.cli` itself only (no unit yet).

## What a user of each tool will see

- No `--allow-command`, and in A no `--command`; `cli` takes any program, `podman.cli` is
  new, and the tool says when it is not the standard one (choices 2 and 8).
- A value holding U+0085 is refused.
- `--delete-namespace` in both tools; in B `--no-prompt` alone keeps the namespace.
- Podman: a deploy that failed half-way is redeployed next time (choice 4). A secret dropped
  from the env file stays, except what podman remove already removes (choice 5).
- `status --all` finds by the tool's label, by a part of the name and by the image's own
  name together (choice 6).
- The operator's pods (B) and the connector's pods (A) are found by name.

## Not in this step

- The last step: `Gate`, the N19 errors, `execguard`, the builders, `HostNetwork`,
  `SecretLabels` and `Owned` (no caller).
- docs/todo.md item 9 (remove asks the engine whether the container is gone) and item 18's
  workloads and PV.
- Smoke (road piece 16): the secret IDs on a real podman (docs/smoke.md, item 10) join the
  parked rows.

## Executor

Agents build, all Sonnet (no part needs Opus: the calls exist or are small, and the readers
mapped every site), at the same time on disjoint files against the signatures above (choice
7, "start all"): in M `confirm` and the parity body; `containercli`, `kube` and the podman
client; `containerart/compose` and the podman compare. A one agent (its code sits in one
package). B two: `internal/cli`, `internal/k8s/namespace.go` and the docs; the rest. The
session adds the docs/test.md rows, reviews each diff and runs the gates, M first (owner
2026-12-10, 2026-12-13). The owner commits, M first.

## Verification

In order: M `./scripts/dev.sh all scan` and `cov` (99.9%); then A and B each
`./scripts/dev.sh all scan` and `cov` through `go.work` (A 96.3%, B 97.8%), any change of
the total stated. No golden file of a rendered artifact changes in this step. Read-only:
`gofmt -l` on changed files, plain ASCII, doc lines of at most 100 characters.

## As built in M (2026-12-15)

Built by three Sonnet agents at the same time; reviewed, completed and gated by the session.
Gates: build, vet, test, scan (no vulnerabilities), cov 99.9% (156 files, 1330 functions).

- `confirm.Confirm` as fixed above; an empty `instead` falls back to `Gate`'s wording, "pass
  <the no-prompt flag>". `docs/developer.md` describes it, and B's watch question goes through
  it with approved false.
- `internal/clientcore`: `CheckProgram` (a bare name: no path separator, no `:`, one word;
  an absolute path, POSIX, Windows drive or UNC: a program-path rule that takes a space and
  parentheses for `Program Files (x86)`; never a leading `-`; never a privilege-escalation
  wrapper, compared by base name without `.exe`, case folded), `Notice`, `CheckLabel` (a key
  `[A-Za-z0-9][A-Za-z0-9_./-]*`, an optional non-empty value) and `ImageName`.
  `containercli.Config.CLI` on Docker and Podman, `kube.Config.CLI` and the new
  `podman.Config.CLI` hold to it; each `Config.Notice()` is "" for the standard program
  (`kube`: `kubectl` and `oc`, the session's ruling) and "running <cli> in place of
  <standard>" otherwise. Ops and hints name the program's base name; `Result.Argv[0]` is the
  value as given. `programOC` is gone.
- `containercli.Find` (one listing matched on a part of the name and the image names, then a
  label listing through `--filter label=`, rows of the first then labelled rows not already
  there) and `kube.Find` (one `get <kind> -o json`, every namespace unless one is given, no
  selector, labels matched in Go, a Secret kind refused; the answer is a List document of the
  matched items byte for byte), `kube.IsForbidden`.
- `ExecOutput` (both clients and their Targets) returns the stdout beside the error when the
  command ran and exited non-zero (`AnyExit` in clientcore).
- `compose.Teardown(project, service)`: B's form (the project required, both names checked,
  `image: "scratch"`); A, which left `name:` out for an empty project, now gets a refusal.
- `podman.Changed(running RunningUnit, digestKey, unitDigest string, store map[string]string)
  (bool, string)`: `digestKey` added (each tool stamps its own digest label key); the reason
  is one of "secret store not read", "no unit digest", "digest label missing", "digest
  differs", "secret NAME missing", "secret NAME replaced". A secret in the store the container
  does not reference is not looked at.
- `envblock`: `podman.cli` is a common key (`Podman.CLI`, `PodmanEnv.Client()`, checked under
  its key); `Tree()` holds 52 common keys. docs/env-keys.md, the sample document and the
  envblock tests follow; the rows that used a now valid program as the bad value use `sudo`,
  `doas` or a leading dash.
- `quadlet.SecretNames(unit []byte) []string`: the `[Container]` section's `Secret=` names in
  unit order, once each, `%%` read back; podman remove in both tools reads the deployed unit
  with it (choice 5, the owner's ruling). 157 files, 1331 functions, cov 99.9%.
- `quadlet.StaleSecrets(previous, next []byte) []string` and `podman.Client.RemoveStaleSecrets(
  ctx, previous, next)` (one idempotent `secret rm --ignore`, nothing run when none): the
  redeploy cleanup of choice 5. 158 files, 1340 functions, cov 99.9%.
- The podman program check (choice 8): `systemd.ExecStartPath` and `Client.UnitProgram` (a Show
  of `ExecStart`), `podman.Resolver`, `podman.OSResolver()` (LookPath, then EvalSymlinks) and
  `podman.CheckSameProgram(cli, unitProgram, resolve)`. Both tools call it in deploy between
  the daemon-reload and the first secret. 158 files, 1338 functions, cov 99.9%.
- `paritydoc/body.md`: rules 8, 9 and 14, the confirmation row and its decision text follow
  the spec. Both tools' `docs/parity.md` take the body in their own commits.
- Not changed: `podman/idmap.go` and the builder functions still take a caller-built argv;
  `systemd` runs `systemctl` and `loginctl`; standalone compose stays `docker-compose`.

## As built in B (2026-12-15)

Built by two Sonnet agents in parallel (`internal/cli` with the namespace gate and the docs;
the rest), then one Sonnet agent made it build and migrated the tests, running B's gates under
the owner's exception. The session ran regen (the owner's word) and reviewed its diff: only
`docs/commands.md` (no `--allow-command`, `[flags]` gone where no local flag is left,
`--delete-namespace` on broker remove) and `docs/import.md` (one sentence) changed. Gates:
build, vet, test, scan (no called vulnerabilities), cov 98.0% (from 97.8%; 98 files, 1790
functions).

- Every engine, podman, systemd and kubectl call goes through M's clients; `engine.RunTee`,
  `OutputTee` and `Interactive`, `internal/config/execguard.go`, the `config.Command` type and
  `--allow-command` are gone; `config.Load` and `LoadLight` take no approvals. The podman
  session rides the clients' `Env` (`Manager.sessionEnv`, `Manager.Host`); no `os.Setenv`.
- `podman.cli` (the common envblock key) feeds `containercli` and `podman`; `CLINotices`
  prints the info lines. On docker and podman the `kubernetes` client keys are still checked,
  since a replication `passSecret` is read with that client on every platform.
- `Confirm` everywhere `Gate` was; `confirmScope` names the env-file setting; `confirmRestart`
  stays `Ask`.
- The namespace gate: Protected, `Decide`, `nsgate.Read`, occupants, the delete probe (through
  `Cluster.PreflightAll`), a yes, the typed name, the delete; `--delete-namespace` on broker
  remove, Kubernetes only; `--no-prompt` alone keeps the namespace.
- The operator's pods by name; logs on `runner.LogOptions` (`--tail 0` is `FromNow`).
- `status --all`: docker and podman by the label `app.kubernetes.io/managed-by=solace-util`,
  the name part `solace` and the image names `solace-pubsub-standard`,
  `solace-pubsub-enterprise`, `pubsubplus-standard` and `pubsubplus-enterprise` (an image such
  as `solace-pubsubplus-enterprise`, which the old substring caught, is now found only by
  label or name); Kubernetes lists every resource of the broker kind, an unlabelled one
  included, and falls back to the env file's namespace when every namespace is refused.
- Podman deploy: the unit is written and systemd reloaded, then `UnitProgram` and
  `CheckSameProgram`, then the secrets (created with B's ownership labels) and the start; the
  redeploy compare is `podman.Changed` with the unit-on-disk and value compares kept.
  `broker configure server-certs` runs the same check before it writes the certificate
  secret. Podman remove deletes the secrets the deployed unit names (`quadlet.SecretNames`, B's
  `<name>-` names), or the env-derived names when no unit is left. A redeploy calls
  `RemoveStaleSecrets` after the secrets are written and before the start, and names what it
  removed; a preview reads no previous unit. Gates after this: all OK, cov 98.0%.
- `convert`: `KUBE` takes any single program; `CONTAINER_RUNTIME` maps to `docker.cli` or
  `podman.cli` when it is one program the client check takes; a wrapper falls back with a
  warning.
- `docs/parity.md` carries M's body; `env/sample.yaml` matches `full.yaml`.

## As built in A (2026-12-15)

Built by one Sonnet agent, then a second made it pass vet and the tests, running A's gates
under the owner's exception (it also ran bare `go test` to read failures, against the rule;
nothing changed by it). The session ran regen (the owner's word, 2026-12-15) and reviewed its
diff: `docs/commands.md` and the four completion goldens lose `--allow-command` and
`--command` and gain `--delete-namespace` and the new `--all` text; two flag texts were
reworded without an apostrophe, which the completion scripts escape. Gates: build, vet, test,
scan, cov 96.3% (the floor held; 1096 functions).

- `internal/runner/runner.go` 1245 -> about 445 lines; every wrapper, `ParseCommand` and the
  step-1 seam are gone; the clients come from `cmd/solmq-conn-util/clients.go` (new).
  `--allow-command` and `--command` are gone; `spec.Command` and the command guard left.
- `podman.cli` (the common envblock key); `clientNotices` prints the info lines once a run.
  NEL is refused, `javaOptions` included (checked on the raw value, since `strings.Fields`
  splits on it). A keeps its own rule refusing `$` in `docker.context`.
- `Confirm` at every question (`pass --no-prompt`, `pass --no-prompt --delete-namespace`,
  `pass --install`). The namespace gate: Decide, Read, Occupants, the probe, a yes, the typed
  name, the delete; `--delete-namespace` on remove, a usage error on docker and podman.
- Pods by the deployment's name; Top per namespace; a Secret read only as a name.
- `status --all`: the label `app.kubernetes.io/managed-by=solmq-conn-util`, the name part
  `connector` and the image `solace-pubsub-connector-ibmmq`, on every platform; on Kubernetes
  a refused all-namespace read falls back to the env file's namespace with a note.
- Podman deploy: `PodmanDeploy(write, verify, store)`: the unit, the reload, `UnitProgram` and
  `CheckSameProgram`, then the secrets and the start; `podman.Changed` joins the unit and value
  compares. Remove deletes the secrets the deployed unit names (`quadlet.SecretNames` with A's
  prefix) and A's fixed list. A redeploy calls `RemoveStaleSecrets` after the creates (every
  secret the previous unit mounted and the new one does not, a credential included, which the
  old store-prefix read missed), then A's fixed names the new unit does not mount;
  `previousStoreSecrets` and `gen.PodmanUnitStoreSecrets` left. Compose remove uses
  `compose.Teardown`. Gates after this: all OK, cov 96.3%.
- `docs/parity.md` carries M's body; the generator page has the podman cli input.
