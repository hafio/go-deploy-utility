# Developer guide

> [!WARNING]
> **Not a supported Solace product.** `go-deploy-utility` was created by Solace
> Professional Services and is supported only by Solace Professional Services --
> not by Solace Support. For help with this module, contact your Solace
> Professional Services representative rather than opening a Solace Support
> case. This notice covers this module only, not the Solace products that the
> tools built on it deploy.

This module holds the code that `solmq-conn-util` and `solace-util` share. The
packages are built here first. Each tool then adopts them one component at a
time, both tools in the same step.

| Short name | Repo | Path |
| --- | --- | --- |
| M | this module | `/opt/claude-workspace/projects/go-deploy-utility` |
| A | `solmq-conn-util` | `/opt/claude-workspace/projects/solace-ibmmq-connector-helper` |
| B | `solace-util` | `/opt/claude-workspace/projects/solace-cnt-scripts` |

## Rules for shared code

- No package imports a type or config from either tool. Each tool adapts to the
  shared API. The env keys both tools share are the module's own, held by `envblock`
  (owner's ruling P6, 2026-12-12, plan AF); each tool keeps its own keys, its defaults and
  its own rules, and a key that belongs to one tool is still passed in by that tool.
- Common artifacts and operations live in the module; customisation and
  orchestration stay in the tools (decided 2026-11-15; it replaces the rule that a
  package needs both tools as users). Since P6 (2026-12-12) the shared env keys are not
  tool customisation: they are the module's, see above.
- The standard library comes first. A new dependency is pinned exactly, and the
  change that adds it says why.
- Packages are ordered leaf first, and the import graph has no cycles.
- Builders and parsers are pure. They return `runner.Cmd` values or parsed data
  and never execute. Only code that takes a `runner.Runner` executes: the
  clients, which run one operation, never ask, sleep or retry, never run a
  second operation after the first unless the method's doc names it (a podman
  secret create after its remove), and never decide whether a failure is a
  warning. A client runs only through the `runner.Runner` in the `runner.Setup`
  the tool hands in.
- `atomicfile` is the module's one file-writing helper. Renderers and builders still write
  no file. A tool writes every `generate` output and every file it installs through it, and
  keeps its own "overwrite?" question: `Check`, ask, write.
- Shared code has no globals, registers no flags and never calls `os.Exit`.
  Seams are function fields or parameters. A golden test's update switch is a
  parameter, never a package flag (`goldentest.File` takes it). The one exception is the
  parity body in `paritydoc`: `go:embed` needs a package-level variable, which stays
  unexported and is never assigned. The other is `internal/libver`: the lib
  annotation names the module version, and only a linker flag
  (`-X .../internal/libver.value=VERSION`) can stamp it into a build, so it is one
  unexported package variable, never assigned in code and read through
  `Annotation()`. An unstamped build reads `devel`. A client's cached state
  (the podman version, the pinned context) is per client, behind a pointer and
  `sync.Once`; it is not a global.
- Every text file is LF in the repo and in every checkout (`.gitattributes`),
  because embedded text and notices are compared byte for byte.
- An error names what failed and the offending value, with secrets masked, and
  says what to do next. A wrapped cause uses `%w`.
- Rendered YAML is fully expanded: no flow list, a list's dashes at the column of its key,
  and `{}` only for an empty map (`containerart/writer`).
- Least privilege. A command runs with the lowest permission that does the job:
  no escalation, rootless where it can be, and a permission probe only for what
  an operation is about to write. A step that needs more permission only for
  convenience (waiting for a rollout, offering an emptied namespace for deletion,
  reading state for a better message) degrades to a warning when it is refused
  and never blocks the operation; the operation's own result decides the exit
  code. A client returns a typed `Refused` error for a refused convenience step
  and the tool turns it into a warning; the module never converts a refusal
  itself.
- Refuse what cannot be applied. A standard Kubernetes field that a tool takes and applies
  otherwise (on another platform) and cannot apply in the case at hand is refused by that
  tool at load: a check that fails every command and says which key, why it cannot be
  applied and what to do. The tool never drops such a key without a word and never only
  warns. The module keeps accepting the field, since it is applied elsewhere. The rule
  reaches no further: a key a tool does not take at all is an unknown key, and no key is
  kept only to refuse it by name. The case that set the rule (owner 2026-12-13):
  `extraHosts` is written by solmq-conn-util on all three platforms and by solace-util on
  docker and podman; on Kubernetes solace-util writes the operator's resource, which has no
  field for host entries, so it refuses the key there. A word Kubernetes itself does not
  know is another case: a `host-gateway` entry is an error in `validate` and is left out by
  every other command.
- The podman floor. The module holds the common floor as `podman.Floor` (5.3, set by the
  quadlet key `AddHost=`). A tool keeps its own lower floor and holds a host to `podman.Floor`
  when the file uses a key that needs it (`extraHosts`). `podman.CheckFloor` only answers;
  the tool words the result: an error in `validate`, a warning in a command that changes the
  host, which then goes on. A version that cannot be read is a warning in both (owner
  2026-12-12).
- A lifted test keeps its original name, and [test.md](test.md) records its source.

### Printing through `output`

A tool prints through `output`, never with its own `Fprintf` marks. It builds one sink over
stderr for progress (`output.New(os.Stderr)`) and one over stdout for reports, and hands
`NewFunc` a client's progress channel when the client takes a line function. A command's own
output is not wrapped, read or reordered: a client writes it straight to the writers the tool
handed in. A result is a lower-case tag of six columns, a step is `::` ending in the column of
a tag's `]`, a further line of a message starts with `>` in that column, and every message
starts in column 8:

```
    :: pulling the image
     > this can take a few minutes the first time
[ ok ] podman 5.2.1, rootless
[warn] tls.stores.client: the certificate expires in 20 days
[fail] deploy podman: the image could not be pulled.
     > log in to the registry:
     > podman login registry.example.com
[info] image: solace/connector:3.1 (from the env file)
[skip] operator: not checked
```

The five tags are `OK` (checked, as expected), `Warn` (worth a look), `Fail` (needs
intervention), `Info` (a neutral fact the tool only read) and `Skip` (deliberately not done).
`Result(what, err)` closes a command that changes something. The rules for every line:

1. One message is one write, further lines included; a block or a table is one write per row.
   The package holds no lock, so several goroutines may share a sink when the writer allows it.
2. A line break in a message of a marked row starts a further line behind `     > `, in the
   message column. Its leading spaces and tabs are removed, an empty one is the `>` alone, and
   line breaks at the end are dropped.
3. A row with no mark (`KVRow`, `KVBlock`, `LevelNone`) indents the further lines of a value to
   the value column, with no `>`.
4. `Line` is for the tool's own text: it keeps leading spaces and starts a new line at the left
   edge. A value from outside the tool belongs in a marked row.
5. A line break in a key, a table cell or a section title is shown as `\n`.
6. A control character, an invisible format character and a byte that is not valid UTF-8 are
   shown escaped (`\x1b`, `\u202e`, `\xff`), so a value cannot redraw the terminal.
7. No line ends in a space.
8. Widths count characters, not bytes.

By rules 2 and 3 only the package starts a line of a marked or key and value row, so a value
cannot forge a tag. A value or a body cell that is empty or white space only prints `-`. The
tools move their printing to it in their adoption round.

`Group(title)` prints the heading of a set of report rows (the width of a tag in spaces, the
current indent, then the title, escaped as a section title is) and returns a sink whose
`KVRowAt` rows (`LevelNone` too) and `TaggedTable` rows and header start two columns further in.
The tag stays in its column, the further lines of a value keep `>` in its own column and follow
the moved value column, and groups nest, two more columns each. Every other method prints as
before, and the returned sink shares the emitter and the tally:

```
[ ok ] health                : UP
       connections
[warn]   solace : DOWN
```

A list of checks (`validate`) and a report (`status`) end with `Summary`, two lines in one
write: a line of dashes headed `summary`, 60 columns wide, then the tallies, tagged `[ ok ]`:

```
--- summary ------------------------------------------------
[ ok ] validate: 3 ok, 1 warn, 1 skip, 0 fail
```

A tool declares `var t output.Tally`, prints the rows through `sink.Counting(&t)` and calls
`sink.Summary("validate", &t)` last. What is counted, under its own tag:

| Printed through | Counted |
| --- | --- |
| `OK`, `Warn`, `Skip`, `Fail` | yes |
| `KVRowAt` with `LevelOK`, `LevelWarn`, `LevelSkip` or `LevelFail` | yes |
| a `TaggedTable` row with one of those four levels | yes, one per row |
| `Info`, and `KVRowAt` or `TaggedTable` rows at `LevelInfo` or `LevelNone` | no |
| `Line`, `Step`, `Section`, `KVBlock`, `KVRow`, `Table` | no |
| `Result`, the closing line of `Summary`, and the heading of a `Group` | no |

A message with further lines is one row, and a level the package does not know prints as
`[info]` and is not counted. Several sinks may count into one tally (a progress sink and a
report sink), the counters are atomic, and a sink that discards still counts, so a silent run
still fails on a failed row. `Counting(nil)` returns the sink as it is and `Summary(what, nil)`
prints four zeros. When a row failed the closing line is tagged `[fail]` and `Summary` returns
a `*output.FailedError`. It is a plain error, so `exitcode.Code` gives it exit 1; `output`
does not import `exitcode`. The closing line already says what failed, so a tool's `main`
does not print that error again: `output.Printed(err)` is true for a `*FailedError` anywhere
in the chain. `what` is data, never a format; with an empty `what` the line has no subject.

## Package layout and build order

Packages are built in this order. Each step is planned and approved on its own.

| Step | Packages | Lifted from |
| --- | --- | --- |
| B1 | `exitcode` | B `internal/cli/exit.go`; the cobra parts stay in B |
| B1 | `notice`, `notice/noticetest` | A `cmd/solmq-conn-util/support.go` and `support_test.go`; B `internal/cli/commanddoc_test.go` |
| B1 | `paritydoc` | `paritydoc/body.md` (moved from `docs/handoff/parity-body.md`), embedded, with a check each tool runs on its own `docs/parity.md` |
| B1 | `abbrev` | B `internal/abbrev` |
| B1 | `confirm` | A `promptLine` and `stdinIsTerminal`; B `internal/cli/confirm.go` |
| B2 | `execguard`, `envref` | B `internal/config/execguard.go` and `secretref.go`; A `internal/validate` and `internal/gen` `ResolveCredentials` |
| B3 | `runner`, `runner/runnertest` | A `internal/runner` seam; B `internal/engine` |
| B4 | `containerart/compose`, `containerart/quadlet`, `containerart/artifacttest` | A `internal/dockergen` and `internal/podmangen` escaping, hardening and secret lines; B `internal/render` `Compose` and `Quadlet` and their posture tests. A's `internal/yamlwriter` stays in A, its only user |
| B5 | `podman`, `systemd`, `rootless` | A `internal/runner` podman version, secret and systemctl functions, `ResolveQuadletScope`, and the subid check in `cmd/solmq-conn-util/runas.go`; B `internal/container` `euid.go`, the session, linger and id-mapping code in `rootless.go`, the core-limit and limit parsing in `limits.go`, and the secret and systemctl calls in `manager.go` and `inspect.go`, plus `xdgConfigHome` in `internal/config/load.go`. A's mount-readability checks and B's nr_open, nofile, user-manager and data-dir checks stay in the tools |
| B6 | `containercli`, `containercli/inspect`, `watch` | A `internal/runner` `Docker`, `DockerLifecycle`, `Preflight`'s engine branch, `EngineList`, `EngineInspectJSON`, `ExecArgv`, `InstallScript` and `LogsArgv`, the decoding and name filter in `internal/statusreport/parse.go`, and the watch loop in `cmd/solmq-conn-util/status.go`; B `internal/container` `preflight.go`, the docker deploy, delete, listing, lifecycle and logs paths in `manager.go`, `transport.go`'s exec and upload, `inspect.go`, and `internal/cli/watch.go`. A's status model, image, stats and status-script code and B's `cp` transport, registry login and cert-digest comparison stay in the tools |
| B7 | `kube`, `kube/rbac`, `kube/nsgate` | A `internal/runner/runner.go` `Kubernetes`, `KubernetesLifecycle`, `Preflight`'s can-i branch and `canIDenied`, the get and list builders and the kubernetes branches of `ExecArgv` and `LogsArgv`, plus `cmd/solmq-conn-util/namespace.go` and `NamespaceManifest`; B `internal/k8s` `cluster.go` apply and delete, `prep.go` namespace read, create and delete, `ops.go` scale, rollout and logs, `transport.go` exec and upload, `preflight.go` and `namespace.go`. A's status parsers, `top` and secret probes and B's operator, CR, `cp` and delete-pod restart code stay in the tools |
| R1 | `containerart/workload` | new; rules from the 2026-11-15 surface review answers. Value types and checks only: image, run-as, port, restart and network words, container name, host name, time zone, health, ulimit, memory, CPU list, compose variable name, inline text and mount source, each returning a `*FieldError` that never echoes free text. It imports only the standard library, `execguard` and `envref`, so `kube.ValidLabel` can delegate to `ValidDNSLabel` later. No renderer, `Spec` or tool change |
| R2 | `containerart/writer`, `internal/posture` | new; plan 2026-11-27 (docs/design/2026-11-27-plan-r2-writer.md). `writer`: the two quotes (`Quote`, `QuoteDollar`), a YAML node tree for compose and Kubernetes (`Marshal`, `Join`) and the quadlet unit-line writer (`NewUnit`), standard library only. `internal/posture`: the two posture texts and the S1 deny lists for compose and quadlet extras. `compose.Posture` and `quadlet.Posture` now alias `posture`. R1 follow-ups in `workload`: Kubernetes memory quantities, Kubernetes restart words with `ValidKubeRestart`, `ValidPullPolicy` and `ValidServiceType`. No renderer, `Spec` or tool change |
| R3a | `containerart/workload` | new; plan 2026-11-28 (docs/design/2026-11-28-plan-r3-spec-compose.md), part R3a. `Spec` and its value types (`Identity`, `Label`, `DigestLabel`, `Mount`, `Secret`, `Config`, `EnvVar`, `RootFS`, `Relabel`), `Spec.Check(Sink)` with the cross-field checks, `CheckTargets`, `CheckLabelKey`, `CheckLabelValue`, `ReservedLabelPrefixes`, `Identity.Labels`, and `Image.Check` and `Port.Check`. Data and checks only: no writer, no renderer, no tool imports it yet. Imports stay `execguard`, `envref` and the standard library |
| R3b | `containerart/compose`, `internal/posture`, `containerart/writer` | new; plan 2026-11-28 (docs/design/2026-11-28-plan-r3-spec-compose.md), part R3b. `compose.File`, `compose.Setting`, `File.Render` and `ValidProject`: one `workload.Spec` in, one `docker-compose.yml` out, built as a `writer` tree in the draft 5.3 order and checked for `SinkCompose`; a service extra is checked against the deny list, and an extra that interpolates is refused with `writer.Interpolates`. `internal/posture`: `shm_size` and `ulimits` join the "keys M writes" group of the compose deny list (D1). The shipped compose helpers stay, each documented as replaced by `File.Render`, until the last adoption step. Six hand-written goldens in `containerart/compose/testdata`. Imports `workload`, `writer`, `internal/posture` and the standard library; no tool imports `File` yet |
| R4 | `containerart/quadlet`, `containerart/workload`, `containerart/writer`, `internal/posture`, `containerart/artifacttest` | new; plan 2026-12-05 (docs/design/2026-12-05-plan-r4-quadlet.md). `quadlet.Unit`, `Setting`, `File`, `FileMode` and `Unit.Render`: one `workload.Spec` in, one `.container` unit out, written with `writer.Unit` in the 18 positions of the plan and checked for `SinkQuadlet`; a unit extra is checked against the deny list. `File.Digest` is the SHA-256 of the unit without its digest label line, and the unit then carries it as the last label. `workload`: on quadlet a mount, secret or config target holding whitespace, a quote, a backtick, a backslash, `$` or `,` is refused, and a Secret and a Config may not share a name. `writer`: `Bare` refuses a trailing backslash. `internal/posture`: `shmsize` and `ulimit` join the "keys M writes" group of the quadlet deny list (D1), and `servicename` is denied for renaming the generated service; the podman 5.6 keys `remapusers`, `remapuid`, `remapgid` and `remapuidsize` join the host group beside `userns`. `artifacttest`: `ReadOnly`, `Tmpfs` and `Pull` join the release table. The shipped quadlet helpers stay, each documented as replaced by `Unit.Render`, until the last adoption step. Six hand-written goldens in `containerart/quadlet/testdata`. Imports `workload`, `writer`, `internal/posture` and the standard library; no tool imports `Unit` yet |
| R5a | `containerart/kubernetes`, `internal/libver`, `containerart/workload`, `containerart/artifacttest`, `kube` | new; plan 2026-12-05 (docs/design/2026-12-05-plan-r5-kubernetes.md), part R5a. `kubernetes.Manifest{Owner, Docs}` with `Render`, `Refs` (removal order, Namespace and Raw CustomResourceDefinition left out) and `Objects` (kind, name, namespace, size against `ObjectLimit`); documents `Secret`, `TLSSecret`, `RegistrySecret`, `Namespace`, `ConfigMap`, `PersistentVolume`, `PersistentVolumeClaim`, `Service`, `Custom` and `Raw`, each through the writer's Kubernetes dialect; every problem is collected before any text is built. Owned documents carry the five `Identity.Labels`, the `deploy.solace.com/lib` annotation (`go-deploy-` plus `internal/libver`, `go-deploy-devel` unstamped), the `deploy.solace.com/version` annotation when set, then the tool's own; `Raw` and an unowned `RegistrySecret` carry none. `workload`: `ValidDNSSubdomain`, and `ValidDataKey` exported. `artifacttest`: `CheckKubernetesOwnership` and `AssertKubernetesOwnership`. `kube.NamespaceManifest` is documented as replaced by `kubernetes.Namespace` at the last adoption step. Six hand-written goldens in `containerart/kubernetes/testdata`. Imports `workload`, `writer`, `internal/libver` and the standard library; no tool imports it yet |
| R5b | `containerart/kubernetes`, `internal/posture`, `containerart/workload`, `containerart/artifacttest` | new; plan 2026-12-05, part R5b (R5c folded in by the owner). Seven workload documents: `Deployment`, `StatefulSet`, `ReplicaSet`, `DaemonSet`, `Job`, `CronJob` and `Pod`, each a `Meta` plus a shared `Template` (the `workload.Spec` container, init containers, a ConfigMap and its volume, CPU, `Placement`, a TCP liveness probe, mounts, and pod and container extras). Hardening is stated, not inherited: automount off, the seccomp profile, and per container no privilege escalation, not privileged, every capability dropped, a read-only root unless writable, and `runAsNonRoot` whenever a user other than 0 is stated. Secrets are projected volumes with `defaultMode: 0400`; configs mount by `subPath`. `Manifest.Render` also checks across documents: a workload's ConfigMap must be in the manifest, in its namespace, with its keys, and its `Spec.Identity` must be the owner. Names: StatefulSet a DNS label and CronJob a DNS subdomain, each of at most 52; Job a DNS label. `internal/posture`: Kubernetes posture constants and the pod and container deny lists for extras, with `KubernetesCheckedAgainst` (1.30). `workload`: `ValidKubeCPU`, `CheckContainerPath` and Kubernetes-only file checks in `Spec.Check`. `artifacttest`: `CheckKubernetesPosture` and `KubernetesWidening`, and a Pod may carry labels after the five. Ten hand-derived goldens. The R5c row of the plan is part of this one |
| T1 | `charset`, `internal/clientcore`, `runner`, `runner/runnertest`, `execguard`, `confirm` | new; plan 2026-12-06 (docs/design/2026-12-06-plan-t-clients.md), part T1, with its go-ahead note. `charset`: the character rules and `CheckValue`, `execguard` re-exporting them. `CheckHostPath` (in `execguard` as first built; moved to `charset` 2026-12-11). `runner`: `Setup`, `Result`, `Error` with eight kinds, `DisplayQuote`, `Printable`, `PrintableLines`. `runnertest`: `Fake.Setup`, `AssertResult`, and a `Reply.Code` read by `Run`. `confirm.NoPromptName`. `internal/clientcore`: the executor core every client will share (five stream classes, the bounded stderr tail, the secret buffer that is wiped, `Classify`, per-client `State`). No client yet and no exported name removed or changed; every shipped builder keeps working until the last adoption step |
| T2 | `internal/terminal`, `internal/clientcore`, `runner`, `confirm`, `watch` | new; plan 2026-12-06 (docs/design/2026-12-06-plan-t-clients.md), part T2, with its go-ahead note. `internal/terminal`: `IsCharDevice` (moved from `confirm`), `IsTerminal` (the core's stderr test: the `TCGETS` ioctl on Linux, `GetConsoleMode` on Windows, a character device that is not the null device elsewhere), `EnableVT` returning `(on, restore)` and `CatchInterrupt`, lifted from A's `ignoreInterruptWhileAttached` and `enableVirtualTerminal`. `runner`: `AttachOptions`, `LogOptions` and the `Target` interface, types only. `internal/clientcore`: `Core.Attach`, the interactive session (a session that ran is a success whose code the tool returns; only one that never ran is `ErrNotStarted`), and the stderr tail is now kept under any `2>` redirect, null device included. `confirm.IsCharDevice` and `watch.CanRedraw` delegate to `terminal`; `watch`'s two `enableVT` files become one in `watch.go`. No exported name removed or changed |
| T3 | `systemd`, `internal/clientcore` | new; plan 2026-12-06 (docs/design/2026-12-06-plan-t-clients.md), part T3, with its go-ahead note. `systemd.Client` (`New`, `With`, `DaemonReload`, `Start`, `Stop`, `Restart`, `State`, `LoadState`, `NRestarts`, `Show`, `Linger`, `EnableLinger`, `Run`, `Output`), `UnitState` with `Active` and `Stopped` ("unknown" is stopped), `ShowOptions`, `RunOptions`, `ValidUnit` and `ValidProperty`. `internal/clientcore`: `Cmd.AnyExit`, read by `Answer` for a command whose stdout is its answer whatever the exit code. Every shipped builder and parser keeps working and now says which method replaces it |
| T4 | `podman`, `containerart/workload` | new; plan 2026-12-06 (docs/design/2026-12-06-plan-t-clients.md), part T4, with its go-ahead note. `podman.Client` (`New`, `With`, `CreateSecret`, `RemoveSecrets`, `SecretMatches`, `SecretLabels`, `SecretIDs`, `IDMap`, `Unshare`, `Run`, `Output`), `Config`, `RunOptions`, `IDMaps`, `Labels` and `Owned`. The podman version is read once per client, behind a pointer `With` shares, and an unreadable one counts as below 4.7. `workload.CheckSecretName`: the store-name rule a `Secret`'s `Name` passes, exported for the client. Every shipped builder and parser keeps working and now says which method replaces it, except `QuadletDir` and `SystemQuadletDir`, which stay |
| T5 | `rootless` | new; plan 2026-12-06 (docs/design/2026-12-06-plan-t-clients.md), part T5, with its go-ahead note. `rootless.Host` (`ReadFile`, `Stat`, `Getenv`, `LookupID`, `Linux`), `OSHost`, and its reads `SubIDs`, `RuntimeDir`, `UserSession`, `HardLimit` (`ErrNoLimits`), `AccountName` and `Login`; the pure `CheckIDMaps` (`*IDMapError`), `SubIDRefusal` and `LingerFix`. No child process is started for a read. A name printed into a line an administrator pastes is held to a login-name grammar; a name from `$LOGNAME` or `$USER` is printed with a request to check it, and with no name the usermod line carries a placeholder, since usermod takes a login name and not a uid (owner 2026-12-09). The shipped `UserSession`, `CheckIDMap`, `NextFreeRange`, `SubIDFix`, `ProcLimits` and `HardLimit` keep working and say what replaces them |
| T6 | `containercli`, `containercli/inspect` | new; plan 2026-12-06 (docs/design/2026-12-06-plan-t-clients.md), part T6, with its go-ahead note. `containercli.Client` (`New`, `With`, `Info`, `ComposeVersion`, `List`, `Inspect`, `InspectImage`, `Stats`, `Endpoint`, `ComposeUp`, `ComposeDown`, `Start`, `Stop`, `Restart`, `Logs`, `Exec`, `ExecOutput`, `Attach`, `Upload`, `CopyTo`, `CopyFrom`, `Pull`, `Container`, `Run`, `Output`), `Config{Engine, CLI, Compose, Context, Rootless, Env}` checked once in `New` (`CLI` takes `docker` only: nerdctl waits until after v1.0.0 by the owner's ruling of 2026-12-10), `ListOptions`, `ComposeOptions`, `RunOptions`, `StatRow`. Docker holds two cores, the engine's and compose's (the plugin, or the standalone `docker-compose`); Podman has no compose and answers `ErrUnsupported` before any run. `Container(name)` is a `runner.Target`, pinned by `var _ runner.Target`. `Pull` applies the pull policy word and reads a failed pull's kept stderr into `ErrNotFound`, `ErrUnanswered` or `ErrRefused` (a pure function; no login runs, nothing is retried). New pure helpers: `CheckName`, `SafeNames`, `FindRow`, `Remote`, `ComposeDigestEntry` and `Engine.Title`. `inspect`: `Secret`, `Container.SecretRefs`, `Find`, `Image` and `DecodeImages`; `Printable` calls `runner.Printable`. `Remove` is deleted (neither tool calls it); every other shipped builder stays and now says which method replaces it. Lookups are by name only: there is no label filter (owner 2026-12-09) |
| T7 | `kube`, `containerart/kubernetes`, `internal/clientcore`, `kube/nsgate` | new; plan 2026-12-06 (docs/design/2026-12-06-plan-t-clients.md), part T7, with its go-ahead note. `kube.Client` (`New`, `With`, `Context`, `Pin`, `Apply`, `Delete`, `NamespaceState`, `DeleteNamespace`, `DeleteNamed`, `Scale`, `RolloutRestart`, `RolloutStatus`, `Get`, `Pods`, `MissingNamespace`, `Run`, `Output`), `Config{CLI, ContextFile, Context}` checked once in `New` (`CLI` is empty, `kubectl` or `oc`; a leading `~` in `ContextFile` is refused), `DeleteOptions{Timeout, CRDs}`, `RunOptions`, `DefaultDeleteTimeout` and `DefaultRolloutTimeout` (300s each), and the grammar `ValidKind` and `ValidContext`. `Protected` moves here and `nsgate.Protected` calls it. `PodsOf` is pure: it keeps the pod names a workload's name gives its pods by the naming convention of Kubernetes (six kinds, the 63-character cut), and `Client.Pods` lists a namespace's pods once and calls it. `containerart/kubernetes`: `StreamObjects`, the scan of a manifest stream that `Apply` and `Delete` read (kind, name, namespace and size of each document; it is a scan, not a parser). `internal/clientcore`: `Cmd.KeepStderr` keeps the stderr tail even at a terminal (every `kube` command sets it, so a refused rollout wait is named there too) and `Core.WithFlags` adds flags for a pinned copy. Owner rulings of 2026-12-10: the pods of a workload come from its naming convention, derived in the module and called by both tools, and `Get` refuses a label selector (lookups are by name only); `DeleteNamed` is built and `NamespaceLabels` is not; a CustomResourceDefinition in a `Delete` stream is refused unless `DeleteOptions.CRDs` is set, and a Namespace document always. `Get` refuses a Secret read unless `Output` is `name`. `Logs`, `Exec`, `Upload`, copy, `Top` and the Secret reads came with T8 (`WhoAmI` and `ListLabelled` are not built, see T8). Every shipped builder and parser that a method replaces stays and now says which one (`Exec`, `Upload` and `Logs` say so since T8) |
| T8 | `kube`, `runner`, `containercli` | new; plan 2026-12-06 (docs/design/2026-12-06-plan-t-clients.md), part T8, with its go-ahead note. `kube.Pod{Namespace, Name, Container}` and `Client.Pod`, a `runner.Target` pinned by `var _ runner.Target`, whose seven methods call the client's own `Exec`, `ExecOutput`, `Attach`, `Upload`, `CopyTo`, `CopyFrom` and `Logs` (each takes a `Pod`); `WorkloadLogs` (kind and name, for `deployment`, `statefulset`, `daemonset`, `replicaset` and `job`); `SecretKeys` (names only, from a constant template), `CheckSecretKeys` with the pure `MissingKeys`, and `SecretValue` (base64 decoded in the module); `Top` and `TopRow{Pod, Container, CPU, Memory}` (one call for the namespace, rows kept by pod name); `ServerVersion` and `Versions{Client, Server}`. `runner.LogOptions.FromNow` is `--tail 0`, refused together with a `Tail`, and `containercli.Client.Logs` honours it as `kube` does. The seven target methods carry no rule and do not set `KeepStderr`, since kubectl's stderr and the command's are one stream, so a failure there is the plain failure. A local path of `CopyTo` and `CopyFrom` holds no colon (kubectl reads the first one as the end of a pod name). `SecretValue` keeps no stderr, so a refused read is the plain failure. `Exec`, `Upload`, `Logs`, `ExecOptions` and `LogOptions` stay and now say which method replaces them. Not built, by the owner's rulings of 2026-12-10: `ListLabelled` (lookups are by name only), `WhoAmI` (after v1) and `NamespaceLabels`. Least privilege: the Secret reads need `get` on the one Secret, `Top` needs `list` on pod metrics, `ServerVersion` only reaches the API server, and no method escalates |
| T9 | `kube`, `kube/rbac`, `kube/nsgate`, `confirm` | new; plan 2026-12-06 (docs/design/2026-12-06-plan-t-clients.md), part T9, with its go-ahead note. `kube`: `RunOptions.AnyExit` (read by `Output` only: a command that started and exited non-zero returns the stdout it wrote with the error), `Object{Kind, Name}` with `String()` and `ValidResource`. `kube/rbac`: `Run(ctx, kc, p)` asks the question on a `kube.Client` with `AnyExit`, keeps both streams off the writers and returns a `*RefusedError` (which now answers `errors.Is(err, runner.ErrRefused)`), `ErrUnanswered` with the login hint for no verdict, and `ErrNotStarted` for an argument outside its rule; a probe of `namespaces` with a `Name` is asked `auth can-i <verb> namespaces/<name> -n <name>`, so an identity that may delete only that namespace passes. `rbac` imports `kube` and `charset`. `kube/nsgate`: `DeleteNamespaceName`, `Object` as an alias of `kube.Object`, `DeleteProbeFor(ns)`, `Read(ctx, kc, ns)` and the `Listing` it returns with `Listing.Occupants(owned)`, and the pure `Decide(Facts)` with `Facts` and `Action` (`Keep`, `Delete`, `Ask`). `Read` reads no label and, through one fixed template, only metadata, so no Secret or ConfigMap value leaves kubectl. `nsgate` imports `confirm`. `confirm`: `Prompter.AskName(prompt, want)`, for the typed namespace name. The gate's order is now `Decide`, `Protected`, `Read` and `Occupants`, `rbac.Run` of `DeleteProbeFor`, the questions (a yes, then the typed name), `kube.Client.DeleteNamespace`; `--no-prompt` alone never deletes a namespace. `CanI`, `Check`, `List`, `Occupants(out, owned)` and `DeleteProbe()` stay until adoption and now say what replaces them; `Answer`, `Refused` and `Verdict` stay |
| W | `atomicfile` | new; plan 2026-12-10 (docs/design/2026-12-10-plan-atomic-write.md). The module's one file-writing helper, standard library only: `Output(path, content)` for a `generate` output, `Install(path, content, mode)` and `InstallFrom(path, reader, mode)` for a file a tool installs, and `Check(path)`, which runs the refusals a write would make and reports whether a regular file is there. Every entry refuses an empty path and a target that exists and is a symbolic link (a dangling one too), a directory or anything else that is not a regular file; only the last element of the path is checked. `Output` leaves the mode to the umask (0666 less the umask, no chmod, secrets included) and creates no directory, so a missing one is an error. `Install` and `InstallFrom` set the exact mode on the open temporary file before the first byte, whatever the umask is, and create missing directories with 0755 (an install only); a mode is refused unless it holds only permission bits and gives the owner read and write; a nil reader is refused. The temporary file is `.atomicfile-<16 hex>.tmp`, created with O_EXCL beside the target, so a file or link planted under its name is never opened. The sequence ends with a sync, a close and a rename over the target; any failure closes and removes the temporary file and returns an error naming the step and the path. The directory is not synced. On Windows the rename is tried once, and a failure says the file may be open in another program, with a hint to close it and run again; the previous file stays whole. No tool changes until adoption |
| X | `goldentest`, `cataloguetest`, `watch` | new; plan 2026-12-10 (docs/design/2026-12-10-plan-diff-catalogue-watch.md). `goldentest.Diff(got, want)` returns "" for equal texts and otherwise a report of the first line where they part: the header "first difference at line N:", up to three numbered lines of context, then the got and want lines, each shown with `%+q` (`%q` as first built; changed 2026-12-11) and none clipped; one text with no line N, or only the final newline differing, has its own one-line shape. It reads no file, owns no update flag and imports only the standard library, no `testing`. `cataloguetest.Check(root, Options{Doc, Skip})` and `Assert(t, root, Options)` check a catalogue (`docs/test.md` by default) against the tree: every test function has a row (one test name alone in the first cell), a name is listed in as many tables as functions carry it, the sentence "<F> test files, <N> test functions" is right, and the Package / Files / Tests table has the right row per directory (the word root for the module root) and a Total row; every finding is returned in one error with its line. Imports the standard library only, with `testing`, `go/parser`, `go/ast` and `go/token`. `watch`: a refresh error for which `exitcode.IsUsage` is true ends `Loop` and `LoopFrames` and is returned unchanged, `LoopFrames` draws nothing for it, and every other error is still warned and retried; Ctrl-C still ends both with nil. `watch` now imports `exitcode`. The root test `TestTheCatalogueMatchesTheTests` runs `cataloguetest.Assert` on `docs/test.md`. At adoption they replace A's three `lineDiff` copies and `TestTestCatalogSnapshotInSync`, and B's two `firstDiff` copies; no tool changes until then |
| Y | root (test only) | new; plan 2026-12-10 (docs/design/2026-12-10-plan-package-table.md). The section "Packages and imports" and the root test `TestThePackageTableMatchesTheImports` in imports_test.go, which reads every Go file's imports and fails when the table and the code disagree. No package added or changed. Owner ruling of 2026-12-10: the table and a gate |
| Z | `tilde` | new; plan 2026-12-11 (docs/design/2026-12-11-plan-tilde.md). `tilde.Expand(field, p, home)`, the module's one expansion of a leading `~`, for a path key (a file or a directory) only, lifted from solace-util's `expandTilde`. "" and a path with no leading `~` come back unchanged and `home` is not called; `~` alone or before `/` or `\` becomes the home plus the rest, joined as text, with every backslash turned into `/`; `~user` is refused, as is a home that cannot be resolved (the cause kept with `%w`), is empty or holds whitespace. Whitespace after the `~` is left to the tool's path check. The tool passes the home function (`os.UserHomeDir`); the package reads no environment. Every message starts with the field and ends with the remedy, and none shows the value. Imports `charset` and the standard library; nothing imports it. At adoption both tools call it for their path keys, in the order expand, `charset.CheckHostPath`, rebase; no tool changes until then |
| AB | `confirm`, `abbrev`, `notice`, `watch`, `runner/runnertest`, `kube/kubetest`, `watch/watchtest`, `goldentest` | new; plan 2026-12-11 (docs/design/2026-12-11-plan-additions.md). `confirm.Prompter.Choose(heading, choices)` writes the heading, one line `  N) <choice>` per choice counted from 1 and the prompt `Choose [1-N]: ` in one write, reads one line through the run's one buffered reader (so it can follow an `Ask`) and returns the zero-based index; off a terminal it returns a `*NotTerminalError` and writes and reads nothing, and it does not look at `--no-prompt`; end of input is unanswered with a nil error; a reply that is not a whole number from 1 to N is a `*ChoiceError{Reply, Count}` (`"<reply>" is not a choice: enter a number from 1 to <N>`); no choices is an error before anything is written. `abbrev.Set.Resolve(word)` gives the canonical spelling as `Expand` does, or the error `invalid <kind> "<word>": expected <list>` with `List()` as the list, and `Kind()` gains a reader. `notice.VersionBlock(name, version)` returns the lines a `version` command prints: `<name> <version> <go version> <os>/<arch>` (read from `runtime`), then the lines of `Short()`. `notice.Must(name, kind, covers)` is `New` with a panic that carries `New`'s error. The writer `watch.LoopFrames` hands a refresh takes writes from several goroutines (a mutex guards the frame); each pass gets its own writer, and a write that arrives after the refresh returned is dropped, so it cannot land in the next frame. `runnertest`: `type Script func(n int, c Call) Reply` names the type of `Fake.Script` and of the results of `Seq` and `FailOn`; `Fake.ContextScript` answers `Run` in place of `Script` and is handed the call's context (`Attach` always goes to `Script`); `Fake.NoAttach` records every `Attach` and fails it with an error naming the command; `Call.HasToken` and `Call.HasTokens` match whole tokens (`HasTokens` in the given order, not necessarily adjacent), while `Call.Has` still matches inside a token; `FailOn` now matches a whole token, so `FailOn("rm", err)` no longer fails a call with `--format`; `Rule{Tokens, Reply}` and `Match(rest, rules...)` answer a call with the first rule whose tokens it holds, else from `rest` (the zero `Reply` when `rest` is nil); `Recorder` (zero value ready, safe for several goroutines) has `Stdout()` and `Stderr()` writers and `Out()`, `Err()` and `All()` (both, in the order of the writes). `kubetest.CanI(rest, refuse ...Probe)` with `Probe{Verb, Resource}` is a script that answers every `auth can-i` call `yes` with exit 0 and a call matching a `refuse` entry `no` with exit 1, as kubectl does; an empty field matches any, a resource is compared up to a `/`, and every other call goes to `rest`. `watchtest.StopAfter(n, cancel)` returns a `Sleep` for `watch.Options` that records each pause and stops the loop at the nth, and a function that returns the pauses; it calls `cancel` when one is given and returns the context's error, and with a nil `cancel` returns `context.Canceled`, and a cancel of another context still ends the loop; both end `Loop` and `LoopFrames` with nil. `goldentest.File(path, got, update)` compares `got` with the committed file: with `update` false a missing file or a difference is an error naming the path (a difference carries the `Diff` report), with `update` true a file that already matches is left alone and otherwise `got` is written through `atomicfile.Install` with mode 0644; a CRLF in the committed file is read as LF, and `got` is compared and written as it is. `goldentest.CheckASCII(text)` passes text whose every byte is 0x20 to 0x7e or a newline and otherwise names the byte, its line and offset and the line shown with `%+q`. `goldentest` now imports `atomicfile`, still no `testing`. The module's four golden tests (`containerart/compose`, `containerart/quadlet`, and two in `containerart/kubernetes`) call `goldentest.File` with `update` false, and `paritydoc`'s body test calls `goldentest.CheckASCII`. No tool changes until adoption |
| AC | `output` | new; plan 2026-12-11 (docs/design/2026-12-11-plan-output.md). Lifted from solace-util's `internal/output` and tidied; imports `charset` and the standard library, nothing imports it. `Sink` is built with `New(w)` over a writer or `NewFunc(f)` over a line function (called once per printed line with the format `%s` and the finished line); a nil writer, a nil function and a nil `*Sink` discard. A tool builds one sink over stderr for progress and one over stdout for reports. Methods: `Line` prints the text with no mark; `Step` prints `    :: <text>`; `OK`, `Warn`, `Fail`, `Info` and `Skip` print `[ ok ] `, `[warn] `, `[fail] `, `[info] ` and `[skip] ` before the text; `Result(what, err)` prints `[ ok ] <what>`, or `[fail] <what>: <err>` (`[fail] <err>` with an empty `what`), `what` and the error being data and never a format; `Section(title)` prints `=== <title> ===` padded with `=` to `SectionWidth` (60), a longer title whole; `KVBlock(rows)` prints `<key> : <value>` per row at the left edge with keys padded to the longest; `KVRow(width, key, value)` is one such row (a value that is empty or white space only prints `-`); `KVRowAt(level, width, key, value)` is the same row behind its tag; `Table(header, rows)` and `TaggedTable(header, rows)` print a header line and the rows, two spaces between columns, the last cell unpadded, `-` for a body cell that is empty or white space only and a short row filled, and no header line for an empty header (`TaggedTable` leads each row with its tag and indents the header by the width of one). `KV{Key, Value}` and `Row{Level, Cells}` are the row types. `Level` is `LevelInfo`, `LevelOK`, `LevelWarn`, `LevelSkip`, `LevelFail` in that order (skip ranks above warn and below fail, so the worst-of idiom `if row.Level > worst` keeps working; the zero value is info and an unknown value prints as info) and `LevelNone` (-1), a row with no tag indented by the width of one, for `KVRowAt` and `TaggedTable`. Every line obeys eight rules, set out in "Printing through `output`" above: one message one write; further lines of a marked row behind `     > `; further lines of an untagged value in the value column; `Line` keeps leading spaces; a line break in a key, a cell or a title shown as `\n`; control characters, invisible format characters and invalid bytes shown escaped; no line ends in a space; widths count characters. Not lifted: solace-util's `!!! WARNING` banner (its one caller prints a `[warn]` line with further lines) and the exported `TagWidth` variable (the module holds no variable). No tool changes until adoption |
| AE | `output`, `exitcode/exitcodetest` | new; plan 2026-12-12 (docs/design/2026-12-12-plan-exit-contract.md). `output`: `Tally` counts the tagged rows a list or a report printed (four atomic counters; `Failed()` says whether a `[fail]` row was counted); `Sink.Counting(t)` returns a sink that prints as the first does and counts each tagged row into `t` (`OK`, `Warn`, `Skip`, `Fail`, `KVRowAt` and `TaggedTable` rows at a tagged level; `Info`, untagged rows, steps, lines, sections and `Result` are not counted); `Sink.Summary(what, t)` prints, in one write, `--- summary ` filled with `-` to `SectionWidth`, then `[ ok ] <what>: N ok, N warn, N skip, N fail`, tagged `[fail]` when a row failed, and returns a `*FailedError{What, Failed}` (a plain error, so exit 1 by `exitcode.Code`) or nil; `Printed(err)` is true for a `*FailedError` anywhere in the chain, so a tool's `main` does not print it twice. A sink that discards still counts; `Counting(nil)` and `Summary(what, nil)` are safe. A list of checks and a report end with the summary (owner ruling R1). `exitcode/exitcodetest`: `Situation` and its eight constants, `Row`, `Table()` in the order of the contract, `Cases`, `Check(run, cases)` and `Assert(t, run, cases)`: each tool hands in a `run(args) int` over its own fakes and at least one argument list per situation, a missing or unknown situation and every wrong code are returned in one error, and the empty argument list always runs for `NoCommand`. Imports `exitcode` and the standard library; nothing imports either change. No tool changes until adoption (road piece 11) |
| AF | `envblock`, `envblock/envblocktest`, `containercli`, `kube`, `internal/clientcore`, `containerart/kubernetes`, `containerart/workload` | new; plan 2026-12-12 (docs/design/2026-12-12-plan-env-blocks.md), Part 2, the surface the shared env blocks (`envblock`, owner's ruling P6) need. Part 1, `envblock`: the env keys both tools share as typed blocks a tool embeds (`yaml:",inline"`), one check and one mapping per platform (`DockerEnv`, `PodmanEnv`, `KubernetesEnv`: `Check`, `Spec`, and the client or run-as or service-port mapping each has), `Problem` (the key path of the file and the error, text starting with the key) and the pinned `Tree()` of 51 common and 15 optional keys; it reads no file, imports no YAML library and fills no default. `envblock/envblocktest`: `Assert` and `Check` hold a tool's own structs and its own strict decoder to the tree (shape, the sample decodes, strictness, no panic), and `Sample()` is the document of the common keys. The page docs/env-keys.md lists the keys and its root gate `TestTheEnvKeysPageMatchesTheTree` holds its key, type and common-or-optional columns to `Tree()`. Part 2, the surface the blocks need: `containercli.Config.Check()` and `kube.Config.Check()` hold the Config rules without building a client, and `New` calls them; a refusal of one field is a `*clientcore.ConfigError{Field, Rule}` whose text is `Config.<Field> <Rule>` (the Podman one, which names three fields, and a `kube` `ContextFile` refused by `charset.CheckHostPath` stay plain errors). `ComposeOptions.Project` is held to `compose.ValidProject` (C9), the rule the renderer holds, so `containercli` now imports `containerart/compose`; `CheckName` no longer applies to it. `kubernetes.Service` takes `Ports []ServicePort{Name, Port, TargetPort, Protocol}`, at least one: a name is a DNS label, required when there are several ports and never repeated, and one unnamed port renders as before. `workload.Image.CheckPart` is `Check` that also names the part that failed (`registry`, `repository`, `tag` or `digest`), and `workload.ParseID` reads one id (0 to 2147483647). Nothing else changes before adoption |
| AG | `containerart/writer`, `containerart/workload`, `containerart/compose`, `containerart/quadlet`, `containerart/kubernetes`, `internal/posture`, `containerart/artifacttest`, `envblock`, `envblock/envblocktest`, `notice`, root (test only) | new; plan 2026-12-12 (docs/design/2026-12-12-plan-module-gaps.md), Part 1. `writer.Marshal` writes a list's dashes at the column of its key and no flow list; `writer.Flow` is removed, the compose health `test` is a block list, and `{}` stays for an empty map. The root test `TestYAMLGoldensKeepTheLayout` in `yamllayout_test.go` holds the compose, Kubernetes and env sample goldens to it. `workload`: `Spec.CPU` with `ValidCPU(sink, s)` (replaces `kubernetes.Template.CPU`, same output); `Spec.ExtraHosts` of `ExtraHost{IP, Hostnames}` with `HostGateway` (refused on Kubernetes); `Port.Name` with `ValidPortName` (refused on compose and quadlet); `ValidEnvName` for a variable set inside the container (`envref.ValidName` stays for host variables and compose interpolation). Compose writes `cpus` and `extra_hosts`; quadlet writes `PodmanArgs=--cpus=`, one `PodmanArgs=--add-host=` per host name, and `Network=private` for an empty network (was `bridge`); Kubernetes writes `hostAliases`, the port `name`, and `initialDelaySeconds` from `Template.ReadinessInitialDelaySeconds`. `internal/posture`: `cpus`, `extra_hosts`, `addhost` and `hostAliases` join the deny lists as keys M writes itself. New goldens `hosts_cpu` (compose, quadlet) and `hosts_deployment`; every compose and Kubernetes golden is re-laid. `artifacttest` reads the new layout. Part 2, `envblock`: the optional keys `docker.resources.cpu` and `podman.resources.cpu` (`DockerEnv.CPU`, `PodmanEnv.CPU`, mapped to `Spec.CPU`; `KubernetesEnv.Spec` now carries `kubernetes.resources.cpu` there too) and the optional top-level list `extraHosts` (the block `ExtraHost` with `ip` and `hostnames`, a field `ExtraHosts` on each set, every problem named by its key path such as `extraHosts[1].hostnames[0]`). On Kubernetes an entry at `host-gateway` is not reported and is left out of the Spec; the tool finds such entries by `workload.HostGateway` and prints the warning. `Tree()` now holds 51 common and 20 optional keys, and the documents `envblocktest` writes, the strictness ones included, follow the layout. Part 3, `notice`: `VersionBlock` is the first line, an empty line and the line `Supported by Solace Professional Services only`, which is also the one line of `Short` (the owner's look of 2026-12-09) |
| AI | `podman`, `containerart/quadlet`, `containerart/artifacttest`, `internal/posture`, `envblock` | new; plan 2026-12-12 (docs/design/2026-12-12-plan-podman-floor.md). `podman`: `Floor` ("5.3", set by `AddHost=`), `CheckFloor(version, floor)` (pure; a `*FloorError` below the floor, a plain error when the floor or the version cannot be read, and the version text never echoed) and `Client.Version(ctx)` (read once per client and shared with the 4.7 question of the secrets; a failed read is returned on every call and still counts as below 4.7); one unexported `release` reads every version, `SupportsReplace` included. `quadlet.Render` writes `AddHost=name:ip` for each extra host name where it wrote `PodmanArgs=--add-host=` (after the CPU list, before `ShmSize`), so the unit `hosts_cpu` is held to 5.3. `artifacttest` holds `AddHost` at 5.3 in `quadletKeySince`, with the tag it was read at. `internal/posture`: the comment on `addhost` only. `envblock`: `KubernetesEnv.Unwritten()` returns the `host-gateway` entries `Spec` leaves out, as problems at `extraHosts[i].ip`; `Check` and `Spec` are unchanged. |
| AH5 | `runner/runnertest`, `kube/kubetest`, `systemd/systemdtest`, `podman/podmantest` | new; plan 2026-12-17 (docs/design/2026-12-17-plan-adoption-step-5.md), Part M, test support for the tools' fakes (choice 3B, owner 2026-12-18). `runnertest.SeqThen(rest Script, replies ...Reply) Script` answers call n with `replies[n]` and a call past the end with `rest`, handed the same n (the zero `Reply` when `rest` is nil); the replies are copied. `runnertest.ByKind(captured, streamed, attached Script) Script` sends an attached call to `attached`, a call whose stdout is `os.Stdout` to `streamed` and every other call to `captured`; each script counts its own calls from 0, a nil script gives the zero `Reply`, and it is safe for concurrent calls. `Call.Streamed() bool` reports whether the stdout handed to `Fake.Run` was the process's `os.Stdout` at that moment, fixed on the record, so it still holds after a test swaps `os.Stdout` back (false for an attached call and for a `Call` built by hand). `(*Fake).CallsWith(tokens ...string) []Call` returns copies of the recorded calls for which `Call.HasTokens(tokens...)` holds. Default answers, each a `Script` with a `rest` for every other call (the zero `Reply` when nil) that reads its command by whole tokens, ignores the flags in front, and is tested through the client that sends the command: `kubetest.Version(rest)` answers `version -o json` with a healthy cluster (client and server `v1.30.0`); `kubetest.Namespaces(rest)` answers `get namespace <ns> --ignore-not-found -o name` with `namespace/<ns>`, so the namespace exists, and replaces plan AB's "a tool adds that with `Match`"; `systemdtest.UnitProgram(rest Script, program string)` answers `systemctl show <unit> -p ExecStart` (only when the program is `systemctl`; the same words run by another program go to `rest`) with an ExecStart line that `systemd.ExecStartPath` reads as `program` ("" is `/usr/bin/podman`); `podmantest.Version(rest Script, version string)` answers `podman version --format {{.Client.Version}}` with `version` ("" is `5.8.2`). A tool chains them once, such as `kubetest.CanI(kubetest.Namespaces(kubetest.Version(nil)))`. `podman/podmantest` and `systemd/systemdtest` are new and import `runner/runnertest` only. No tool changes until its adoption step 5 |
| AH5b | `runner/runnertest`, `kube/kubetest`, `podman/podmantest`, `capturetest`, `filetest` | new; plan 2026-12-18 (docs/design/2026-12-18-plan-adoption-step-5-test-support.md), Part M, the test helpers both tools wrote for the same job (owner 2026-12-18). `runnertest.Call`: `Name() string` (`Argv[0]`, "" for no argv), `Args() []string` (`Argv[1:]`, nil for fewer than two tokens), `Captured() bool` (a `Run` neither streamed nor attached), `Kind() string` and `HasPrefix(argv ...string) bool` (whole tokens, from the start). `Kind` is `captured`, `streamed` or `attached`, then `+stdin` when the call carried a non-nil `Stdin` (empty counts) and then `+env` when it carried environment entries, so `captured+stdin`, `streamed+stdin`, `streamed+env`, `streamed+stdin+env` and `attached+env` also occur; a hand-built `Call` is `captured`. `(*Fake).Last() Call` is a copy of the last call, the zero `Call` when none. `(*Fake).Dump() string` is one line per call, `N. <kind> <argv as Call.String quotes it>` ending in a newline, N counted from 0 as the Script's n is; stdin and env are never shown, since they may hold a secret. `SameCalls(a, b []Call) bool` compares Argv, Stdin and Env in order, not the writers or the kind. `Exit(msg string, code int) error` is an error with the test's message whose `ExitCode()` is code, the method the clients read to tell a command that ran and failed from one that never started (`exitcode.Exited` has it too); `AsExit(err error) error` keeps nil, keeps an error that carries a status and turns any other into exit 1 with its text that wraps it (`errors.Is` and `errors.As` still reach the cause; `Exit` wraps nothing); `Fail(out string, err error) Reply` puts out on both streams with `AsExit(err)` (`Code` 1 for a nil err); `FailFrom(rest Script, from int, err error) Script` is rest, except that every call from index from on fails with `Fail(err.Error(), err)`. `kubetest.AskedBy(calls []runnertest.Call) []Asked` reads back the `auth can-i` probes among calls in the order made as `Asked{Verb, Resource, Name, Namespace string; AllNamespaces bool}` (the resource before a `/` as `CanI` compares it, the name after it or "", the namespace of `-n`; the function cannot be named `Asked`, which is the type), and `kubetest.After(calls []runnertest.Call) []runnertest.Call` returns a copy of the calls after the leading run of probes; both are tested through `rbac.Run`. `podmantest.Resolver(links map[string]string) func(string) (string, error)` is a `podman.Resolver` stand-in: a listed program resolves to its value, one listed with "" is not found (an error naming it that wraps `exec.ErrNotFound`, as `runner.Resolve`'s does) and any other resolves to itself. `capturetest.Stdout(t, fn) string`, `Stderr(t, fn) string` and `Both(t, fn) (stdout, stderr string)` (`t` a `testing.TB`) swap `os.Stdout` or `os.Stderr` for a pipe while fn runs, drain it as it is written, restore it even when fn panics, and fail the test on a pipe or read error; not for a parallel test, and a call a `Fake` records meanwhile still reports `Streamed()`, which is fixed at call time. `filetest.Write(t, dir, name, body string) string` writes dir/name with mode 0600 and returns the path, `filetest.WriteFile(t, path, body string, mode os.FileMode)` writes with the mode, `filetest.AssertMode(t, path string, want os.FileMode)` fails a differing permission (skipped on Windows) and `filetest.UmaskMode(t) os.FileMode` is the permission a new 0666 file gets, read from a file made in `t.TempDir()`, never changing the umask. `capturetest` and `filetest` are new, import the standard library only, and sit at the module root beside `goldentest`. No tool changes until its adoption step 5 follow-up |

The `output` package is built (AC; owner 2026-12-11, docs/design/2026-12-11-plan-output.md): it is
lifted from solace-util, tidied, and both tools print through it from their adoption round.
Its summary (AE) counts the tagged rows of a list or a report; the tools end both with it.
The lines of a `version` command come from `notice.VersionBlock` (AB), which
each tool takes at adoption.

`internal/build` holds the helpers `containercli`, `kube` and `podman` share: the
argv copy, the non-nil stdin copy, sh single-quoting and the upload script. It is
internal, so neither tool can import it, and it changes no builder's output.

`internal/clientcore` (T1) is the executor core the clients (T3 onwards) share, so no
client copies the write, capture, mask, time and classify code. `New(setup, program,
flags, env)` checks the `Setup`, the program and the env entries once and returns the
plain error, unmarked. A method builds a `clientcore.Cmd` (args after the program and
flags, stdin, extra env, its `Rule` list, `Bounded`, `AnyExit`, `KeepStderr`) and calls one of five
classes, which fix what happens to the two streams: `Act` (both to the writers, stderr
also kept for the error), `Answer` (stdout returned, `ErrUnanswered` under `Echo`, also
behind a tool's wrapper that names the `Runner` it wraps through `Unwrap() runner.Runner`;
with `AnyExit` set, a command that ran and exited non-zero returns the stdout it printed
together with its classified error, for the one answer that comes with a failing code,
`systemctl is-active`; a command that never started or was cancelled returns nil, and no
other class reads it), `Probe` (stdout dropped), `Stream` (both to the writers, nothing kept) and `Secret` (stdout returned
from a private buffer that is wiped, never in a writer, `Result` or error, stderr not
kept). `Run` and `Output` are `Act` and `Answer` for arguments a tool supplies, refused
first when empty or holding a control character; they allow spaces and braces. Stderr is
kept, last 64 KiB, unless the writer is a terminal (capturing needs a pipe and a pipe
turns progress bars off); `Cmd.KeepStderr` (T7) keeps it at a terminal too, at the price
of the program's colour and progress bars, for a client whose rules must name a refusal there
(`kube` sets it on every command). The terminal test is `terminal.IsTerminal`, not `IsCharDevice`: the
null device is a character device, and a `2>/dev/null` or cron `>/dev/null 2>&1` redirect must
still keep the stderr tail, or a `Rule` could not read a refusal. With no stderr writer,
`Error()` ends with the last cleaned stderr line. A result with no exit status means the
command never started: `-1` and `ErrNotStarted`. `With` returns a copy that writes elsewhere
and shares the `State`; `WithFlags` (T7) returns a copy that carries more flags after the
program, with a `State` of its own, for a client that pins its context. To add a client method:

1. Write the builder (pure, in the package, taking the client's program and flags) and
   its parser.
2. Add the method to the client in the file of its family; pick the stream class and the
   `Rule` list; wrap the cause with `%w`.
3. Add its row to the package's `client_test.go` with the fake: argv, what it captures,
   what goes to each writer, every `Kind`.
4. Add it to the catalogue table of [test.md](test.md) and, when only a real engine can
   confirm it, to [smoke.md](smoke.md). The root test `TestTheCatalogueMatchesTheTests` gates
   the catalogue: a missing row, a wrong count or a stale name fails it.

`Core.Attach(op, cmd, runner.AttachOptions)` (T2) is the sixth way to run a command and takes
none of the five classes, because the child gets the operator's own three files and there is no
stream to route. The attach rule: a session that ran is a success whose code the tool returns.
`Attach` gives a nil error and `Result.ExitCode` the child's code, `exit 5` included; only a
session that never ran is an error, a `*runner.Error` of kind `ErrNotStarted` with `Code` -1, and
only the tool chooses `exitcode.ChildExit` (or anything else) for a non-zero code. It checks
`AttachOptions` (a TTY without `Stdin` is refused) and `runner.CheckAttach` before it touches
anything, so a refused session changes neither the console nor the signal sink. For the life of
the session it sets the console mode on `Out` when `TTY` is set, catches Ctrl-C, and puts both
back when the session ends, the error path too. Under `Echo`, also behind a wrapper, it touches
neither. `Attach` takes no context: the operator's terminal owns the session. Nothing here
installs a signal handler or a console mode for longer than the call (least privilege).

`runner.Target` (T2) is the interface `containercli` and `kube` will bind to one container, pod
or container-in-pod: `Exec`, `ExecOutput`, `Attach`, `Upload`, `CopyTo`, `CopyFrom` and `Logs`,
with `runner.AttachOptions{Stdin, TTY, In, Out, Err}` and `runner.LogOptions{Follow, Timestamps,
Previous, Tail, Since, FromNow}`. T2 added the types only; `containercli.Client.Container` (T6) implements
`Target`, and `kube` followed at T8 (`kube.Client.Pod`).

`internal/terminal` (T2) is what the core and the shared packages ask of the terminal, with no
state and no import of any other package of the module. `IsCharDevice` is the test `confirm` and
`watch` always used (true for the null device). `IsTerminal` is the core's stderr test: the
`TCGETS` ioctl on Linux (`isterm_linux.go`), `GetConsoleMode` on Windows (`console_windows.go`),
and elsewhere a character device that is not the null device (`isterm_other.go`), because a raw
ioctl is deprecated on darwin and `golang.org/x/sys` would be the module's first dependency; only
a redirect to another non-terminal device such as `/dev/zero` is missed there. `EnableVT(f)`
returns `(on, restore)`: `on` is always true off Windows, and `restore` puts back the mode that
was found and does nothing when nothing changed. `watch` calls it and never restores.
`CatchInterrupt` notifies a buffered channel nobody reads, never `signal.Ignore`, because
`SIG_IGN` is inherited across exec and the shell in the container could then not be interrupted;
its restore may be called more than once.

`internal/posture` sits at the module root, not under `containerart`, so that the
renderers and `containerart/artifacttest` can both import it and no tool can.
It holds the posture lines and the deny lists as constants and functions that
return fresh slices, so no package variable holds state. `compose.Posture` and
`quadlet.Posture` are those constants under their exported names, with the same
bytes; making them private is the last adoption step's job (N25, R3 plan open 5). Each deny list
entry carries its group, as a fixed reason sentence the renderer prints after the
key (a name, so S8 lets it echo). A key a later engine adds passes until it is
listed, so `ComposeCheckedAgainst` and `QuadletCheckedAgainst` name the releases
the lists were written against. `artifacttest`'s `Widening()` and `HostNetwork()`
stay substrings searched in rendered text; a test pins that every `Widening()`
token that is a key name is denied by `posture` (the flag spellings are not key names).
[docs/deny-lists.md](deny-lists.md) lists every denied key with its reason and the release
its list was checked against, and the root test `TestTheDenyListPageMatchesTheLists` holds it
to the code.

`containerart/writer` is the one writer of the renderers' text. A tool needs only
`Quote` and `QuoteDollar`, for text it still writes itself. Renderers build a
`Node` tree (`Str`, `StrDollar`, `Int`, `Bool`, `Word`, `Interp`, `Block`,
`Map`, `Seq`, `EmptyMap`, with `KV` for a keyword key and `DataKV` for a key that
is data) and call `Marshal` for a compose or Kubernetes document, `Join` for a
stream, and `NewUnit` for a quadlet unit. `Marshal` writes YAML fully expanded: a list's
dashes sit at the column of the key that holds the list, a map in a list item starts after
its dash, and no flow list is written (there is no `Flow`; a list of scalars is a `Seq`).
The one flow form is `{}`, for an empty map (`EmptyMap`), which YAML writes no other way.
The root test `TestYAMLGoldensKeepTheLayout` holds the compose, Kubernetes and env sample
goldens to this layout. A writer value keeps its state in
itself, and an `*Error` carries a path built from keys and a fixed rule, never a
value. To add a node kind, add a constructor and one case in `emitter.inline`,
`mapping` or `sequence`, and a row in `node_test.go`.

`workload.Spec` (R3a) is the one container description a tool fills for any sink.
Its checks live beside it: each value type has a `Check` method that returns a
`*FieldError` and names its fields as `type.member` (`secret.target`), and
`Spec.Check(Sink)` runs every one, then the cross-field checks, and returns the
`errors.Join` of every `*FieldError` found, renamed to the lower-camel path of
the value in the Spec (`identity.tool`, `pullPolicy`, `env["NAME"]`,
`secrets[1].target`). A direct call to a check keeps the check's own name
(`pull-policy`). The rule for a sink (D2): an input that only one sink reads
(`Identity.Version`, `Secret.EnvVar`, `Secret.Key`, `Secret.Volume`,
`Config.EnvVar`, `Config.Key`, `DigestLabel.EnvVar`) is ignored on the other sinks, so a tool
fills one `Spec` for any sink; a feature a sink cannot express (host name, CPU
list, shared memory, ulimits, mounts, network, `Label.Var` and the digest on
Kubernetes, `Label.Var` on quadlet, `host-gateway` as an extra host address on
Kubernetes, a port name on compose and quadlet) is refused with the field named, never
dropped. A variable set inside the container (`EnvVar.Name`) is held to
`workload.ValidEnvName`: letters, digits, `_`, `-` and `.`, not starting with a digit,
and not `.` or a name starting `..`, which is what all three sinks take. `envref.ValidName`
is the narrower rule for a variable of the host that a file points at, and for the names
compose interpolates (`Secret.EnvVar`, `Label.Var`, `DigestLabel.EnvVar`). `Spec.CPU` is
one field for all three sinks, held by `ValidCPU(sink, s)`: a plain count of CPUs on
compose and quadlet, a Kubernetes quantity on Kubernetes; it may be set beside `CPUSet`.
`Spec.ExtraHosts` is a list of `ExtraHost{IP, Hostnames}`; the address is an IPv4 or IPv6
literal with no zone, or `workload.HostGateway` on compose and quadlet, and a host name is
listed once. `Port.Name` is held to Kubernetes' container port name rule
(`ValidPortName`). To add a field to `Spec`:

1. Add the type, if it is not a plain word, with a doc comment per exported name.
2. Add its check, returning a `*FieldError` that never echoes free text, in the
   file of the nearest sibling (`labels.go`, `files.go`) or its own.
3. Add one line to `Spec.Check` in `spec.go`, in the position of its group,
   renaming the check's field with `At` or `pathed`. A field read by one sink
   only is skipped on the others; a feature a sink lacks is refused there.
4. Add a row to `TestSpecCheckField` in `spec_test.go` (one per sink, each
   changing one field of `validSpec`) and rows in the test of the check itself.
5. Add the renderer line in each of compose, quadlet and Kubernetes when those
   renderers exist, and the row of the field table in the container
   description (docs/design/2026-11-17-container-description.md).

`compose.File` (R3b) is the compose renderer: `File{Project, Service, Extra}.Render()`
checks the project (`ValidProject`), `Spec.Check(SinkCompose)` and the extras,
collects every problem into one `errors.Join` (each reads `compose: service "NAME":
...`, or `compose: service: ...` when the name is bad, or `compose: project: ...`, and
wraps its cause with `%w`), and only then builds a `writer` tree and marshals it. It
writes no file and runs nothing. The service keys come in the order of draft 5.3
(docs/design/2026-11-17-container-description.md), with `cpus` (a bare number) after
`mem_limit` and `extra_hosts` (one quoted `"name:ip"` per host name) after `ports`; the top level is `name`,
`services`, `networks`, `secrets`. A `workload.Config` is written as a secret after the Spec's
secrets, in the service and at the top level, read from `Config.EnvVar`: the document never holds
the text of a file, and the tool hands the text over in the environment compose runs with. Config
and secret names share the one `secrets:` map and their variables share the one environment, so
`Spec.Check` refuses a repeated name or variable across the lists. A key M does not model goes
through `File.Extra` as a `Setting`, written after `ulimits` and before the network: A passes
`entrypoint`, `command` and `tmpfs` that way (P4), B passes none. A key M writes itself
(`image`, `shm_size`, `ulimits`, ...) or that reaches the host is refused by name from
`internal/posture`, and a value that holds a `writer.Interp` is refused, since an extra
cannot interpolate. To add a compose key M writes:

1. Add the field to `workload.Spec` (the walkthrough above) with its check.
2. Write it in `serviceNode` in `containerart/compose/file.go`, at its position of
   the draft 5.3 order, with the writer node that fits (`Str` for text a tool
   supplies, `Word` against a closed list for a bare word).
3. Add the key to the "keys M writes" group of `composeEntries` in
   `internal/posture/posture.go` and to `composeGroups` in `posture_test.go`, so a
   tool cannot also pass it as an extra.
4. Set the field in `allFields` (`file_test.go`), add its position to
   `TestRenderKeyOrder`, a zero-value row to `TestRenderZeroValuesWriteNothing`, and
   change the golden lines it moves (`containerart/compose/testdata`): the goldens
   are written by hand and reviewed in the diff, there is no update switch.

`quadlet.Unit` (R4) is the quadlet renderer: `Unit{Spec, Description, Rootful,
Extra}.Render()` checks `Spec.Check(SinkQuadlet)`, the description and the extras,
collects every problem into one `errors.Join` (each reads `quadlet: unit "NAME":
...`, or `quadlet: unit: ...` when the name is bad, and wraps its cause with `%w`),
and only then writes the unit with `writer.Unit`, twice: once without the digest
label, hashed into `File.Digest`, and once with it as the last label. It writes no
file and runs nothing; `FileMode` (0600) is the mode the tool passes to `atomicfile.Install`.
A key M does not model goes through `Unit.Extra` as a `Setting`, written after the
`Health*` keys, and a key may repeat (`Tmpfs=`); a key M writes itself or that reaches
the host is refused by name from `internal/posture`; `AddHost` is refused as an extra because
M writes `AddHost=name:ip`, one line per host name, from `Spec.ExtraHosts` since plan AI, which
needs podman 5.3 (`podman.Floor`). The `PodmanArgs` lines are `--memory`, `--cpus` and
`--cpuset-cpus`, then come the `AddHost` lines, then `ShmSize`; an empty `Network` writes
`Network=private`. To add a quadlet key M writes:

1. Add the field to `workload.Spec` (the walkthrough above) with its check.
2. Write it in `build` in `containerart/quadlet/unit.go`, at its position of the
   `[Container]` table in the R4 plan, through `Bare` for a bare value or `Quoted`
   for text a tool supplies.
3. Add the key to the "keys M writes" group of `quadletEntries` in
   `internal/posture/posture.go` and to `quadletGroups` in `posture_test.go`, so a
   tool cannot also pass it as an extra.
4. Add the key with the podman release that first accepts it to `quadletKeySince` in
   `containerart/artifacttest/artifacttest.go`, citing the tag and file it was read
   from, and raise the floor of the goldens that now carry it (`goldens` in
   `fixtures_test.go`).
5. Set the field in `allFields` (`unit_test.go`), add its position to
   `TestRenderLineOrder`, a zero-value row to `TestRenderZeroValuesWriteNothing`, and
   change the golden lines it moves (`containerart/quadlet/testdata`): the goldens are
   written by hand and reviewed in the diff, there is no update switch. A golden with
   a digest line needs the hex again: `sha256sum` of the file without that line.

`kubernetes.Manifest` (R5a) is the Kubernetes document writer: `Manifest{Owner,
Docs}.Render()` checks every document, collects each problem into one `errors.Join`
(each reads `kubernetes: KIND "NAME": ...`), and only then writes the documents
with `writer.Join`. It writes no file and runs nothing. To add a Kubernetes document:

1. Add the type in `containerart/kubernetes/objects.go` (or its own file), with a
   `Meta` field unless it is never owned, and implement the sealed `Doc` through a
   `docInfo` built by `typed()`: the kind, API version, scope (namespaced, cluster or
   either) and name rule, a `check` that returns every problem, and a `body` that
   writes the lines after `metadata`.
2. Name the object with `nameProblem` and `scopeProblem` so the prefix and the
   duplicate check stay uniform, and refuse free text with `workload.CheckText`
   without echoing it.
3. Add the kind to `typedKinds()` in `custom.go`, so `Custom` cannot spell it.
4. Add a fixture to `fixtures_test.go`, a row in the type's test file and, where
   the shape is new, a golden in `containerart/kubernetes/testdata`: the goldens are
   written by hand and reviewed in the diff, there is no update switch. Give it to
   `TestGoldenArtifactChecks`, which runs `artifacttest.CheckKubernetesOwnership`.

The files a tool generates (`workload.Config`) are held in a secret on every platform. On
Kubernetes they are the keys of one `ConfigSecret` document (an Opaque Secret written through the
same `secretBody` and `dataEntries` as `Secret`, so `data:` is base64 and sorted), named by
`Template.ConfigSecret`; the pod mounts each key by `subPath`, readOnly, from a `secret:` volume
(`Template.ConfigVolume`) of `defaultMode: 0400`, and the manifest must hold a `ConfigSecret` of
that namespace and name with the same keys (an ordinary `Secret` of the name does not count). The
mount is by `subPath` because the kubelet never refreshes a `subPath` mount, so a file keeps the
text the pod started with. `ConfigMap` stays in `typedKinds()` so `Custom` still refuses it, but M
no longer builds one.

The pod spec carries `hostAliases` (from `Spec.ExtraHosts`) between `imagePullSecrets` and
`nodeSelector`; a container port with a `Name` writes `name` as its first line; and
`Template.ReadinessInitialDelaySeconds`, when above 0, writes `initialDelaySeconds` after the
readiness probe's `exec`. The CPU is `Spec.CPU`; `Template.CPU` is gone. `hostAliases` is on
the pod deny list.

To add a pod or container key (R5b) that M does not model, tools use
`Template.Extra` and `Template.ContainerExtra`, checked against the deny lists in
`internal/posture` (`KubernetesPodExtra`, `KubernetesContainerExtra`). To make M
write a new pod or container key itself:

1. Add the field to `workload.Spec` (the walkthrough above) or to `Template`,
   `Placement` or `Init` in `containerart/kubernetes/pod.go` and `template.go`, with
   its check in `Template.problems`; refuse free text without echoing it.
2. Add the key to the matching deny list in `internal/posture/posture.go` under
   the group "a key M writes itself", so an extra cannot also write it, and a row to
   `TestKubernetesPodExtra` or `TestKubernetesContainerExtra`.
3. Write it in `podEntries` or `containerNode` in the position the plan tables give,
   and keep the posture block where `CheckKubernetesPosture` reads it.
4. Add a row to the refusal tests in `pod_test.go`, extend the fixtures, and edit
   the goldens by hand; a widening spelling goes into `KubernetesWidening()`.

Notes on the available packages:

- `exitcode` never prints or exits. A tool marks usage errors with `Usagef` or
  `AsUsage`, and its main calls `os.Exit(exitcode.Code(err))`; a tool whose
  handlers return an int uses the constants. 2 means the tool refused before
  acting because of what it was given: argv, the env file, and the files and
  environment variables the env file names (decided 2026-11-05). 1 means
  something ran and failed, or the live system said no. A session's own status
  passes through only when the caller marks it with `ChildExit`. `Exited(name,
  code)` turns the code `runner.Attach` returns into an error that carries it and
  reads `name: exit status N`, as os/exec words it. The rows of the contract a tool reaches
  with nothing real behind it are held by `exitcode/exitcodetest`: no command, an unknown
  command, an unknown flag, an unknown value for a flag, a wrong number of arguments, help for
  an unknown command, help asked for, and a missing env file (`NoCommand`, `UnknownCommand`,
  `UnknownFlag`, `UnknownValue`, `WrongArgCount`, `HelpUnknownCommand`, `Help`,
  `EnvFileMissing`). Each tool's tests call `exitcodetest.Assert(t, run, cases)` with a `run`
  over the tool's own fakes and at least one argument list per situation; the empty argument
  list is always run for `NoCommand`.
- `notice.New` takes the name, the kind word and the covers clause without its
  final period. One greedy wrap at 80 columns reproduces every committed notice.
- `noticetest` checks `README.md` plus `docs/*.md` by default. The glob does not
  descend, so a doc in a subfolder of `docs/` is not checked unless listed in
  `Options.Files`.
- `paritydoc/body.md` is the only copy of the shared parity text that is edited.
  A change there is tagged and then picked up by both tools in one step.
- `confirm` holds one buffered reader per `Prompter`, so a tool keeps one
  Prompter per run. A destructive question goes through `Confirm` (the approval the tool's
  flags already hold, and the whole way out named in the error; `Gate` is the older form
  that names only the no-prompt flag); a question `--no-prompt` must never answer
  (solace-util's widening of the operator watch to every namespace) goes through `Confirm`
  with approved false, so it is refused without a terminal and names the env-file setting
  instead. `AskName`
  (T9) is the question answered by typing a given name, such as the namespace a delete
  would remove: it matches the trimmed reply byte for byte, an empty name never
  matches, and it refuses a non-terminal like `Ask`.
- `execguard.Check` is the one command guard. A tool calls it from its
  validator and again in every executor right before argv is built, with one
  `Rules` value per command field. `Approve` turns `--allow-command` values into
  `Approvals`, and is the only way to widen an allowlist. A privilege-escalation
  wrapper (22 names, case-folded, `.exe` stripped) is never permitted, by either
  route. A leading `~` is expanded in path keys only (`tilde`, below); the guard
  refuses a leading `~` it is handed.
  A client checks its structured words once in `New` (E24); `Run` and `Output`
  check their arguments with the core's control-character rule (below). `Check`,
  `Rules`, `Approvals` and `Approve` stay until the last adoption step and go
  with it.
- `charset` (T1) is the one charset definition: `IsControl`, `IsInvisible`,
  `IsSpace`, `UnsafeChars`, `PathSeparators` and `CheckValue`, the check for a
  plain value written bare (valid UTF-8, not empty, no control, whitespace or
  invisible character, none of `UnsafeChars`, no leading `~`; a leading `-` and
  an embedded `~` pass). U+0085 is a control character there. `execguard`
  re-exports the names under their old spelling until the last adoption step,
  with one difference kept on purpose: `execguard.IsControl` still leaves NEL to
  the whitespace check, so no tool changes through `go.work`; the adoption step
  turns it into a plain re-export. `charset.CheckHostPath` is the host-path
  gate: valid UTF-8, no control, invisible or whitespace character, none of
  `UnsafeChars` except the backslash, no leading `~` (the tool expands it), an
  empty path passes, and no message shows the path.
- Expansion in a config value. A tool expands one thing: a leading `~` in a path key (a
  file or a directory), through `tilde.Expand(field, p, home)` with the home directory of
  the user running the tool (`os.UserHomeDir`). `~` alone or before `/` or `\` is expanded
  and every backslash becomes `/`; `~user` is refused, and so is a home directory that
  cannot be resolved, is empty or holds whitespace. Nothing else is expanded: not `$VAR`
  or `${VAR}`, not an embedded `~`, not a `~` in a command word, a name or any other
  value. A secret never expands; a reference key names its variable (`envref`). The order
  is expand, then check (`charset.CheckHostPath` refuses a `~` that is left), then rebase
  a relative path. No message shows the value.
- A `$` that is passed on reaches the container as written. Compose doubles it in every
  value. Quadlet doubles it in a quoted value, and a mount source refuses it. A Kubernetes
  manifest doubles it in an env value, an init container's command and an exec probe's
  command, and writes it as it is elsewhere (the probe is a hand check in
  [smoke.md](smoke.md)). The application's own config file is the tool's sink: the tool
  writes the value as it is and documents what the application does with it. A `${` that
  is passed on earns no warning, and a field held to a grammar refuses it with its normal
  error.
- `envref.Ref` pairs a secret field with its reference key. `Check` needs no
  environment; `Resolve` takes the lookup seam (`os.LookupEnv`, or nil for a
  command with no environment access). An unset or empty variable is an
  `*UnsetError`, which a validator may downgrade to a warning. No message
  prints a value, or a name that fails the name rules, since that is most
  likely the secret pasted into the wrong key. Reserved-name rules, such as A's
  `_GEN_` prefix, stay in the tool. The shared image keys are `image.pass` and
  `image.passEnv`, the module's own since P6 (`envblock.Image`).
- `runner.Runner` has two methods, `Run` and `Attach`. Every capture mode is a
  helper over `Run`: `Combined` (A's `Run`), `Split` (A's `RunSplit`) and
  `Output` (B's `Output`). Each returns what was captured even when the run
  fails. The package doc maps every old method of both tools.
- `runner.Setup{Runner, Stdout, Stderr}` is what a client's `New` takes; its
  `Check` refuses a nil `Runner` and a typed-nil `*os.File`. A real `*os.File`
  reaches the child as it is; any other writer is piped; nil discards.
  `runner.Result{Argv, Stdin, EnvKeys, ExitCode, Duration}` describes the last
  command a method ran and comes back with a failure too: stdin as a byte
  count (-1 when none), env as keys only, `ExitCode` never negative once a
  command ran (a signalled child and a cancelled run are 1) and -1 when it
  never started. `Argv` is the command as built: `Argv[0]` is the name the builder wrote, not
  the resolved path. `runner.Error{Op, Kind, Stderr, Code, Err}` carries the method,
  one of eight kinds (`ErrRefused`, `ErrNotFound`, `ErrUnanswered`,
  `ErrTimedOut`, `ErrUnsupported`, `ErrNoContext`, `ErrPartial`,
  `ErrNotStarted`; nil for a plain failure), the exact stderr, the exit code and
  the cause; `errors.Is` matches the kind, `Unwrap` reaches the cause, and
  `ExitCode()` is what `exitcode.ChildStatus` reads. Its text is `Op: cause`
  and never holds stdout, an argument value or an env value. `DisplayQuote` is
  `Quote` under its final name (`Quote` calls it until the last adoption step);
  `Printable` and `PrintableLines` drop control and format characters, the
  second keeping newline and tab. `runnertest.Fake.Setup` builds a `Setup`,
  `AssertResult` checks a `Result`'s argv, and a `Reply.Code` on a `Run` is an
  `exitcode.Exited` error.
- `Exec` interrupts a cancelled command and kills it when `Grace` ends (2s by
  default). A cancelled run is an error wrapping `ctx.Err()`, never success. A
  command that exits 0 while a process it started holds its output open
  succeeds when the grace period ends. `Attach` takes no context, and the runner
  never interrupts or kills a session.
- Errors read `argv0: cause` and never carry an argument, the stdin bytes or an
  env value. `Resolve` refuses ErrDot and any other relative result.
  `Cmd.Check`, `CheckRun` and `CheckAttach` are the shared preconditions, and
  `Exec`, `Echo` and the fake all apply them.
- `Echo` is a value type, so a tool may type-assert against it. It prints
  `+ argv`, with the stdin size and the env keys with masked values, and writes
  nothing to the command's own streams. `W` becomes required at the last adoption
  step. `Quote` is for display only. It
  single-quotes a token with shell syntax from `execguard.UnsafeChars` or a
  leading `~`, and Go-escapes a token with an unprintable rune.
- `runnertest.Fake` records calls and answers each from its `Script`: `Seq`
  matches by position, while `FailOn` or any other function matches by argv
  content. `FailOn` matches a whole token, and `Match` answers from rules of whole
  tokens, in order. `SeqThen` queues replies ahead of a default script, `ByKind` queues
  captured, streamed and attached calls apart, and `Fake.CallsWith` lists the recorded calls
  that hold tokens. `Call.Kind`, `Fake.Last` and `Fake.Dump` name how a call ran, give the
  last call and list every call (stdin never shown), `SameCalls` compares two lists, and
  `Exit`, `AsExit`, `Fail` and `FailFrom` script a command that ran and failed.
  `ContextScript` answers `Run` with the call's context, `NoAttach` fails every `Attach`
  as unexpected, and `Recorder` keeps what a call writes to its
  two streams. It refuses what `Exec` refuses, and records nothing for a refused
  call.
- Some runner policy stays in the tools:
  - A keeps its `report` ok/error line, and maps a cancelled `logs --follow` to
    a clean end. Its helpers take a context, and its commands pass `bg()`. It
    imports the shared package as `gdurunner`, because its own helper package
    is also named `runner`.
  - B keeps its `NewExec` verbose announcer, which is built on B's `output`
    package. Its `engine` package keeps the process-stream helpers `Run` and
    `Output`, and `Interactive`, which attaches the process's three files and
    returns `exitcode.Exited`.
  - B's `EnvRunner` narrowing becomes `engine.NoEnv`, a wrapper that refuses
    `Cmd.Env` for every holder except compose. `engine.IsEcho` sees through it.
- `containerart/compose` is a renderer since R3b (`File.Render`); its older
  helpers (`Quote`, `Escape`, `FlowList`, `Secret`, `ServiceSecrets`,
  `TopSecrets`, `Posture`) stay exported until the last adoption step, because
  both tools still call them. `containerart/quadlet` is a renderer since R4
  (`Unit.Render`); its helpers (`Escape`, `EscapePercent`, `Environment`, `Secret`,
  `Posture`) stay exported until the last adoption step, for the same reason. A
  block ends in a newline and is written as it is; a line or scalar has none.
  Both tools put the service at indent 4.
- One quoting policy, solace-util's, decided 2026-11-04: a compose scalar
  derived from operator input or from a name goes through `compose.Quote`
  (`strconv.Quote` after `Escape` doubles every `$`); the image, numbers and
  tool constants stay bare; every quadlet assignment is `quadlet.Environment`,
  quoted whole. A value meant for interpolation, such as a digest label
  `"${VAR}"`, is written by the tool and never escaped.
- `writer.Quote` and `writer.QuoteDollar` (R2; `QuoteDollar` is the bytes of
  `compose.Quote`) cannot carry invalid UTF-8, since YAML has no escape for a raw
  byte: a raw byte comes out as `\xNN`, a different code point. The node writer
  (`writer.Marshal`) refuses invalid UTF-8 instead. `compose.Quote` stays until the
  last adoption step makes it private. `quadlet.Escape` writes a control character as a C escape that podman
  decodes, so a newline cannot add keys to a unit. Each tool still checks every
  value it routes to either against execguard's charset at load.
- `compose.Posture` and `quadlet.Posture` are the privilege lines, and are
  aliases of `internal/posture` since R2: one source, the same bytes. The S1 deny
  lists for compose and quadlet extras live there too (`ComposeExtra`,
  `QuadletExtra`); a renderer asks them and names the key in its own error. The user line
  stays with the tool, which may keep the image's own user.
  `compose.ServiceSecrets`, `compose.TopSecrets` and `quadlet.Secret` are the
  secret wiring: values come from the environment compose runs with or from
  podman's secret store, never from the file, and targets are absolute.
- `goldentest.Diff(got, want)` is what a golden test puts in its mismatch message: "" for
  equal texts, else the first line where they part with up to three lines before it, the got
  and want lines shown with `%+q` (so a tab, a trailing space or a carriage return can be
  seen, and a character outside ASCII is shown as its escape), or one sentence when only the
  final newline differs. It imports no `testing`, reads no file and owns no update flag; the
  tool's message names the stale file and says how to regenerate it. `goldentest.File(path,
  got, update)` is the drift check built on it: a missing file or a difference is an error
  naming the path (with the `Diff` report), `update` writes through `atomicfile.Install`, and a
  CRLF in the committed file reads as LF. `goldentest.CheckASCII` is the plain-ASCII check.
- `cataloguetest` checks a test catalogue (`docs/test.md` by default, `Options.Doc`) against
  the test functions of the tree. A catalogue keeps one test name alone in the first cell of a
  row (the name may be in one pair of backticks), lists a name in as many tables as functions
  carry it, holds the sentence "<F> test files, <N> test functions", and has a Package /
  Files / Tests table with a row per directory that holds a `_test.go` file (the word `root`
  for the module root) and a Total row. A test is a top-level `TestXxx(t *testing.T)` with no
  receiver, type parameter or result; every `_test.go` file is read whatever its build
  constraint. The walk skips `testdata`, `vendor`, directories starting with "." or "_",
  nested modules and `Options.Skip`. Every finding comes back in one error, with its line in
  the catalogue.
- `artifacttest` checks rendered artifacts, and a tool passes every shape it
  renders. It covers:
  - the widening spellings of both tools (`Widening()`), with the four podman flag
    spellings of host networking (`--network=host`, `--network host`, `--net=host`,
    `--net host`);
  - host networking as a compose or quadlet key (`HostNetwork()`), kept separate because
    solace-util writes it when asked; it stays exported until the last adoption step, which
    replaces it with `AssertNetwork`;
  - the one network a file states (`CheckNetwork`, `AssertNetwork`): `want` is `""` for the
    default M writes (compose: the service lists `default` under `networks:` and has no
    `network_mode`; quadlet: `Network=private`) or a network word (compose `network_mode:`
    with that word and no `networks:` list; quadlet `Network=WORD`); no network, two, and a word
    M does not accept for the sink are reported;
  - the ownership labels on a compose service or a quadlet unit
    (`CheckComposeOwnership`, `CheckQuadletOwnership`, with `AssertComposeOwnership` and
    `AssertQuadletOwnership`): the labels begin with `Identity.Labels()`, in order, and no later
    label uses a key prefix M owns (`app.kubernetes.io/managed-by`, `services.solace.com/`,
    `deploy.solace.com/`);
  - the posture blocks;
  - quadlet `[Container]` keys against the tool's own podman floor
    (`CheckQuadletKeys(unit, "4.7")`); a unit with extra hosts is held to `podman.Floor`;
  - absolute secret targets.

  A new quadlet key goes into the release table in `quadletKeySince`, with the
  podman release that introduced it. `CheckKubernetesOwnership` (R5a) reads a
  rendered stream and wants the ownership labels of `Identity.Labels` (three to
  five) and the lib annotation on every
  document, except those the caller names as unowned; it reads only the
  `metadata` block. `CheckKubernetesPosture` (R5b) reads every pod spec in a
  stream at its own depth (6 for a Deployment, 10 for a CronJob, 2 for a Pod): the
  automount line, the pod security context ending in the seccomp profile, and one
  container security context that begins with the container lines in each
  `containers` and `initContainers` item. `KubernetesWidening()` lists the
  Kubernetes spellings that must never appear (`allowPrivilegeEscalation: true`,
  `privileged: true`, `hostNetwork`, `hostPID`, `hostIPC`, `hostPath` and others).
- `containerart/kubernetes` (R5a) renders Kubernetes documents in the writer's
  Kubernetes dialect and never executes. `Secret` data is written only as sorted,
  quoted keys with base64 values. `Custom` takes a `writer.Node` spec and refuses
  the typed kinds and the cluster RBAC kinds; `Raw` is the escape hatch for one
  vendor document a tool already holds: valid text, no `---` or `...` line, and one
  `apiVersion` and one `kind` line at column 0 that equal its fields. It carries no
  ownership. The module stamps the lib annotation itself
  (`internal/libver`), so a tool sets only `Identity` and its own annotations.
- `podman`, `systemd` and `rootless` build commands, read answers and check
  facts; they never execute. `podman` and `systemd` read nothing themselves:
  every probe is a `runner.Cmd` or a seam parameter (`getenv`, `home`), so a
  tool runs it through its own runner, a fake sees it and a preview skips it.
  `rootless` reads through the injected `rootless.Host` (the two subid files,
  `/proc/self/limits`, the runtime directory, the account lookup and the
  environment), starts no child process, and `OSHost` is the real one; a tool
  keeps its memoising and its reports. `systemd` also has a `Client` (T3) and
  `podman` a `Client` (T4), the way to run these commands; their builders and
  parsers stay exported until the last adoption step, and each doc line says
  which method replaces it (`podman.QuadletDir` and `SystemQuadletDir` stay for
  good).
- A podman builder takes `base`, the engine argv the tool built and checked with
  execguard, and copies it.
- Secrets: `podman.Client.CreateSecret` writes
  `secret create [--replace] --label k=v... <name> -` with the value on stdin
  only, as a non-nil copy that is never in a `Result`, an error or a label, and
  the labels are the identity's (`Identity.Labels`, after
  `Identity.Check(SinkQuadlet)`). The client picks replace or remove-then-create:
  it reads `version` once per client (shared by `With` copies, behind a pointer
  and a `sync.Once`; any error counts as below 4.7 and is cached, not reported),
  and at 4.7 or later one create with `--replace` does it; otherwise
  `secret rm --ignore <name>` runs first, a failed remove runs no create, and a
  failed create after it keeps its kind, code and stderr and says the secret stays
  gone until the next deploy. Every secret name any method takes is held to
  `workload.CheckSecretName` (the rule a quadlet `Secret=` line passes) before
  anything runs; a refusal is `ErrNotStarted` and never shows the name.
  `SecretMatches` (class SEC) reads the stored value with `--showsecret` at 4.7 or
  later, compares bytes and clears them; every outcome of a run is false with a
  nil error, and below 4.7 it runs nothing. `RemoveSecrets` with no names runs
  nothing and returns the not-run `Result`. `SecretLabels` and `SecretIDs` decide
  from the rows printed (the inspect calls set `AnyExit`), with space-separated
  templates so no tab or newline goes on argv: some rows missing is `ErrPartial`,
  none found with "no such secret" is `ErrNotFound`. `Owned` compares the product
  and instance labels. `IDMap` reads both maps in one `info` call, the two
  templates joined by one `|`; empty halves (rootful) are an answer.
- `systemd.IsActive` exits non-zero for every state but an active one, so
  `Client.State` reads stdout alone (the core's `AnyExit`) and ignores the exit
  code: a printed word is the `UnitState` with a nil error, and `Result.ExitCode`
  carries the code. An empty answer is `ErrUnanswered`, keeping the code, the stderr
  and the cause, and is never a state. `UnitState.Active` (active or reloading)
  picks restart over start on deploy; `Stopped` (inactive, failed, unknown) is what
  a teardown needs before it may assume the unit is down, "unknown" included
  because older systemd says it for a unit it does not have; any other word, and
  no answer, is neither. The old `State`, `Active` and `Stopped` functions read the
  same words, so adoption moves each caller to the methods.
- `systemd.Client.Show` is `show [<unit>] -p <prop>...` decoded from its K=V lines
  at the first `=`; unit "" reads the manager and `ShowOptions.System` drops `--user`,
  reading the system manager as the caller, never as root. `LoadState` and
  `NRestarts` are `Show` wrappers (`NRestarts` asks for both properties in one call
  and is `ErrUnanswered` unless the unit is `loaded` and the count a number). The
  client holds three cores (systemctl for the configured manager, systemctl for the
  system manager, loginctl) and caches nothing. `Linger` names its hint (rootless
  quadlet units need logind) on an unanswered read; `EnableLinger` names no user and
  a refusal is a plain failure for the tool to warn on. Unit names and property
  names are checked (`ValidUnit`, `ValidProperty`) before anything runs.
- `systemd.ExecStartPath` reads the first `path=` of an `ExecStart` value and
  `Client.UnitProgram` is a `Show` of that property (unanswered when none can be read).
  `podman.CheckSameProgram(cli, unitProgram, resolve)` refuses a `podman.cli` that is not
  the same real file as the unit's program, naming both; `podman.OSResolver()` is the real
  `Resolver` (`runner.Resolve`, so a match in the current directory is refused in its words,
  then links), in `podman` because it reads the host and runs nothing.
- `podman.QuadletDir` is the directory a unit is written to, resolved the way
  `os.UserConfigDir`, and so podman's generator, resolves it. The generator reads
  the user manager's environment, so an `XDG_CONFIG_HOME` set only in a shell
  profile is not seen there; a relative one is refused.
- `rootless.Decide` is the rootless rule: rootless is the default, and rootful
  podman is deployed only when asked for, by root. A tool passes its rootful
  setting (false when unset) and the setting's key, which the refusals name; `rootless`
  hard-codes no config key (a tool that embeds the shared blocks passes `envblock.KeyRootful`,
  `podman.rootful`, the module's own key since P6).
- `rootless.Host.UserSession` derives `XDG_RUNTIME_DIR` and the D-Bus address
  only when unset, after the runtime directory is proven to exist, and repairs
  nothing off Linux (`Host.Linux`) or without a euid; `Env` is the derived
  entries alone, for `os.Setenv` or `Cmd.Env`. It replaces the function
  `rootless.UserSession`, which stays until adoption. `Host.RuntimeDir`,
  `Host.SubIDs` and `Host.HardLimit` (`ErrNoLimits` for a host with no /proc)
  are the other reads.
- Subordinate ids are checked against podman's own mapping (`podman.IDMap`,
  `rootless.CheckIDMaps`, which returns a `*IDMapError`), for rootless deploys
  only, and a run-as id outside it is refused (decided 2026-11-04). The
  refusal, `rootless.SubIDRefusal`, reads: the cause, a period, a newline, then
  the fix, a block computed from `Host.SubIDs` and sized for both ids, for the
  account `Host.Login` found (a name outside its grammar is never printed; a
  number does not work in a usermod line), then the tool's own alternatives.
  `LingerFix` is the matching line for `CheckLinger`. The old `CheckIDMap`,
  `SubIDFix`, `NextFreeRange`, `ProcLimits` and `HardLimit` are replaced by
  these and stay until adoption. `CheckCore` and `CheckLinger` are generic
  too; a tool appends its drop-in file or config key to the error.
- `containercli` builds engine commands from `base`, the guarded engine argv,
  and compose commands from `compose`, the guarded compose argv; how a tool
  derives either stays tool config. Compose takes its file on stdin only
  (`-f - --project-directory <dir>`) with secrets in `Cmd.Env`, so nothing is
  written to disk; both tools' files declare `name:`, so `<dir>` only anchors
  relative paths. Lifecycle is plain engine verbs on the container (decided
  2026-11-04).
- A redeploy is left to the platform and asks before anything is written
  (decided 2026-11-06). Compose: the file carries a label interpolated from an
  environment variable set to `containercli.ComposeDigest` of the file and the
  compose child's environment, so compose recreates exactly when either
  changed; the tool compares it with the running container's label to know
  whether to ask. Podman: on 4.7 and later each secret's stored value is read
  back with `podman.SecretData` over stdout and compared in memory
  (`SecretMatches`), and the unit is compared with the one on disk; only a
  change is written, and only a change restarts an active unit. Below 4.7 every
  secret counts as changed. No digest of a value is written as a label, since a
  label goes on `secret create`'s argv, which any local user can read.
- `containercli.InfoError` is the one preflight message: engine, command,
  wrapped cause, the engine's own output when the tool captured it, then
  `EngineHint`.
- `containercli.List` lists with real tab separators and `ParseList` reads it;
  matching is done in Go (`HasName` exact, `ByImage` substring), never with
  `--filter name=`, which is an unanchored regex. A listed name that fails
  `ValidName` is reported, not passed back to the engine.
- `Exec` and `Upload` return an error for an empty name, command or
  destination, and `Exec` for a terminal without stdin. `Upload` single-quotes
  the destination, a POSIX path inside the container.
- `inspect.Containers` asks `container inspect`, which only containers answer.
  `inspect.Decode` strips docker's leading slash, takes health from the first of
  `State.Health` and `State.Healthcheck` with a status, and never decodes the
  environment. A tool prints engine text through `inspect.Printable`.
- `containercli.Client` (T6) runs the same commands through a `runner.Setup`, and
  the builders above are its old form. A container name passes `ValidName` before
  anything runs, and a refusal is `ErrNotStarted` that never shows the value.
  Compose takes `-p <project>` as well, the project held to `CheckName`, and the
  environment travels on `Cmd.Env`, so a `Result` names keys only. Exec's argv is
  refused only when empty or holding a NUL byte, since a script of several lines
  is one `sh -c` argument. `Pull` applies the policy word of the sink
  (`SinkCompose` on Docker, `SinkQuadlet` on Podman) and never logs in: a login
  failure names `<cli> login <registry>` for the user to run. A pull's failure is
  classified only from the stderr the core kept, which is none when stderr is a
  live terminal, so there it stays plain. Lookups are by name; there is no label
  filter.
- `watch.Loop` redraws only when `watch.CanRedraw` says the output is a terminal
  that takes escape sequences, and appends 60-column section lines otherwise. A
  refresh error goes to the tool's `Warn` and the loop carries on, except a usage error
  (`exitcode.IsUsage`, wrapped or not), which no retry can fix: it ends the loop and is
  returned unchanged. A refresh that reports its own failure returns nil. The loop ends with
  nil when its context does, so Ctrl-C exits 0, and it wins over a usage error returned once
  the context is done.
- `watch.LoopFrames` is the same loop for a slow refresh, such as a status report
  that runs commands inside containers. The refresh writes its frame to the
  writer it is given; the clear, header and frame then go to `Out` in one Write,
  so the last frame stays on screen while the next is collected. A refresh that
  returns once the context is done writes nothing, and a refresh error is written
  with its header before `Warn`, but a usage error draws nothing, so the last complete frame
  stays above it. The writer the refresh gets is safe for several goroutines, as a
  command's two stream copiers are, and a write that arrives after the refresh returned is
  dropped. `Loop` stays for a refresh that is quick or
  streams its own output.
- `kube` builders take `base`, the guarded kubectl argv with any `--context` or
  `--kubeconfig`, and put a namespace after the subcommand's own arguments as
  `-n <ns>`. They trust their names: a tool checks every namespace and object
  name with `kube.ValidLabel` at load, since a name starting with `-` would be
  read as a flag. Manifests travel on stdin (`Apply`, `Delete`).
- `kube.Client` (T7) runs the same commands through a `runner.Setup`, and the builders
  above are its old form (each says which method replaces it). The argv is written once,
  in private helpers the builders and the methods share. `Config.ContextFile` and
  `Config.Context` are each one argv token (`--kubeconfig=<file>`, `--context=<name>`), so
  no value adds a flag, and `Pin` returns a new client that carries the context it found.
  A namespace is a DNS label and an object name a DNS subdomain, checked before anything
  runs; a refusal is `ErrNotStarted` and never shows the value. `Forbidden` on the kept
  stderr is `ErrRefused`, `Delete`, `DeleteNamespace`, `DeleteNamed` and `RolloutStatus`
  are bounded and a wait that ran out is `ErrTimedOut`, and only `Get` reads `ErrNotFound`.
  `Get` refuses a selector and any Secret read but `-o name` (the kind is found in each
  comma piece, before a `/`, in any case and with a group). `Pods` finds a workload's pods
  by name alone (`PodsOf`); a name cannot tell `myapp`'s pods from another controller
  named `myapp-<word>`, which the owner accepted.
- `kube.Client` (T8) adds the pod target and the reads. A `Pod`'s `Name` is a DNS subdomain,
  its `Namespace` a DNS label or empty (the context's namespace then applies) and its
  `Container` a DNS label or empty (kubectl then takes the pod's default); each is checked
  when a method runs, and a refusal is `ErrNotStarted` that names the field and never shows
  the value. `Client.Pod(p)` returns a `runner.Target` bound to `p`. The target methods carry
  no rule and do not set `KeepStderr`: kubectl's stderr and that of the command in the pod
  are one stream, so a failure is the plain failure and `ErrNotFound` is not promised.
  `CopyTo` and `CopyFrom` refuse a local path with a colon (kubectl reads the first colon of
  either argument as the end of a pod name and nothing escapes it) and tell a Windows caller
  to give a relative path. `Logs` takes a `Pod`; `WorkloadLogs(kind, name, ns)` is `logs
  <kind>/<name>`, where kubectl picks one pod, for the five kinds that resolve to a pod. The
  tools' own `logs` goes by pods (`Pods`, then `Logs` for each). `runner.LogOptions.FromNow`
  writes `--tail 0` and is refused with a `Tail`. `SecretKeys` prints key names through a
  constant template, so no value leaves kubectl; `CheckSecretKeys` is `SecretKeys` and the
  pure `MissingKeys`, and a missing key is `ErrNotFound` naming the keys. `SecretValue` is the
  SEC class: the value reaches no writer, `Result` or error, the caller clears the bytes, and
  a refused read is the plain failure. `Top(ns, pods...)` is one `top pod` call for the
  namespace with `TopRow` strings kept as kubectl prints them; the metrics text on stderr is
  `ErrUnsupported`. `ServerVersion` reads `version -o json`; a server that did not answer is
  `ErrUnanswered`.
- Namespace create-if-absent, in each tool: `GetNamespace` and `ParseNamespace`;
  an existing namespace needs nothing more and no cluster permission. Absent:
  probe `create namespaces`, then `Apply` the `NamespaceManifest` on its own; a
  refusal is `MissingNamespace`, a real failure. Unknown (the read was refused):
  probe `create namespaces`; allowed, apply it; refused, warn and carry on, since
  the next write's own probe stops a deploy into a missing namespace.
- After deploy, start and restart a tool waits with `RolloutStatus` (300s) on
  the workload it rolls out itself. The wait is a convenience: when `Forbidden`
  says it was refused, the tool warns and succeeds. A rollout that times out or
  fails is an error. solace-util's deploy applies a custom resource whose
  StatefulSets the operator creates later, so it reads the resource back
  instead of waiting, and a refused read-back warns the same way.
- `rbac.Run(ctx, kc, p)` (T9) is the permission probe a tool calls. It runs `auth can-i`
  on a `kube.Client` with `RunOptions.AnyExit`, since kubectl prints the verdict on stdout
  and exits 1 on "no", and neither stream reaches a writer. It asks cluster-wide
  (`--all-namespaces`) for a cluster-scoped resource or an `AllNamespaces` probe, otherwise
  in its namespace, or in the context's namespace when none is given. A probe of
  `namespaces` with a `Name` is the exception: it is asked `namespaces/<name> -n <name>`,
  so an identity that may delete only that namespace passes, and a refusal names that
  namespace and a role binding. A refusal is a `*rbac.RefusedError` (find it with
  `errors.As`; it also answers `errors.Is(err, runner.ErrRefused)`), no verdict is
  `ErrUnanswered` with the login hint, and an argument outside its rule (`kube.ValidResource`
  for the resource, `charset.CheckValue` for a name) is `ErrNotStarted` before anything
  runs. `CanI` and `Check` stay until adoption for a caller that runs the command itself and
  say "Replaced by Run"; they share its argv and wording. Tools probe only what they are
  about to write, never a read. A read the step depends on fails at the read; a read taken
  only for convenience (a rollout wait, a read-back) warns when `Forbidden` says it was
  refused.
- The namespace gate (`kube/nsgate`) runs after a successful remove and never
  fails it. Its order (T9): `Decide`, then `Protected`, then `Read` and
  `Listing.Occupants`, then `rbac.Run` of `DeleteProbeFor`, then the questions (a yes, then
  the typed namespace name through `AskName`), then `kube.Client.DeleteNamespace`. `Decide` is a
  pure table over `Facts{Terminal, NoPrompt, DeleteNamespace}`: `--no-prompt` with
  `--delete-namespace` deletes without asking, `--no-prompt` alone never deletes a
  namespace, and without `--no-prompt` a terminal asks and no terminal keeps. A `Keep` ends
  the gate before anything is read or probed. The gate reads no label: every namespace
  takes the yes and the typed name (owner 2026-12-10). Any refusal, error, occupant,
  decline, or missing terminal keeps the namespace with a warning. `Read` makes two quiet
  calls: `api-resources --verbs=list --namespaced -o name`, each line held to
  `kube.ValidResource`, then one `get` of those kinds in the namespace through a fixed
  go-template that prints metadata only (apiVersion, kind, name, uid, deletion timestamp,
  owners, the service account annotation and `type`), so no Secret or ConfigMap value
  leaves kubectl; a non-zero exit of either call is `ErrPartial` and keeps the namespace.
  `Listing.Occupants` takes the tool's own `[]kube.Object` by kind and name in any API
  group, follows ownerReferences from them, and leaves out terminating objects and a
  short list held to its API groups, to be corrected at smoke: Events, LimitRanges,
  ResourceQuotas, what Kubernetes puts in every namespace, PodMetrics, and the Endpoints
  of a Service that does not count. `List`, `Occupants(out, owned)` and `DeleteProbe()` stay
  until adoption and say what replaces them.
- `kube.Client` (T9) gains `RunOptions.AnyExit` (`Output` only), `kube.Object{Kind,
  Name}` with `String()` (lower-case kind, a slash, the name; `nsgate.Object` is an alias)
  and `kube.ValidResource` (a name as `api-resources -o name` prints it, at most 253
  characters of lower-case letters, digits, `-` and `.`, a letter or digit at each end).

## Packages and imports

One row per directory that holds a Go file; the module root is `root`. "Imports" is every
package of the module that the directory's non-test files import. "Tests also import" is
what its `_test.go` files add, the package itself left out; an empty list is `none`. Rows run
leaf first: a package comes after everything it imports. The root test
`TestThePackageTableMatchesTheImports` (imports_test.go) fails when the table and the code
disagree.

| Package | Imports | Tests also import |
| --- | --- | --- |
| `root` | none | `cataloguetest`, `envblock`, `internal/posture`, `notice`, `notice/noticetest` |
| `abbrev` | none | none |
| `atomicfile` | none | none |
| `capturetest` | none | none |
| `cataloguetest` | none | none |
| `charset` | none | none |
| `envref` | none | none |
| `exitcode` | none | none |
| `exitcode/exitcodetest` | `exitcode` | none |
| `filetest` | none | none |
| `goldentest` | `atomicfile` | none |
| `notice` | none | none |
| `notice/noticetest` | `notice` | none |
| `paritydoc` | none | `goldentest`, `notice` |
| `internal/libver` | none | none |
| `internal/posture` | none | `containerart/compose`, `containerart/quadlet` |
| `internal/terminal` | none | none |
| `confirm` | `internal/terminal` | none |
| `watch` | `exitcode`, `internal/terminal` | none |
| `watch/watchtest` | none | `watch` |
| `execguard` | `charset` | none |
| `tilde` | `charset` | none |
| `containerart/writer` | none | `containerart/workload` |
| `containerart/workload` | `envref`, `execguard` | none |
| `containerart/compose` | `containerart/workload`, `containerart/writer`, `internal/posture` | `containerart/artifacttest`, `goldentest` |
| `containerart/quadlet` | `containerart/workload`, `containerart/writer`, `internal/posture` | `containerart/artifacttest`, `goldentest` |
| `containerart/kubernetes` | `containerart/workload`, `containerart/writer`, `internal/libver`, `internal/posture` | `containerart/artifacttest`, `goldentest` |
| `containerart/artifacttest` | `containerart/compose`, `containerart/quadlet`, `containerart/workload`, `internal/libver`, `internal/posture` | none |
| `runner` | `charset`, `execguard`, `exitcode` | `runner/runnertest` |
| `runner/runnertest` | `exitcode`, `runner` | none |
| `internal/build` | `runner` | none |
| `internal/clientcore` | `charset`, `internal/build`, `internal/terminal`, `runner` | `exitcode`, `runner/runnertest` |
| `containercli/inspect` | `runner` | none |
| `containercli` | `charset`, `containerart/compose`, `containerart/workload`, `containercli/inspect`, `envref`, `internal/build`, `internal/clientcore`, `runner` | `runner/runnertest` |
| `podman` | `containerart/quadlet`, `containerart/workload`, `internal/build`, `internal/clientcore`, `runner` | `runner/runnertest` |
| `podman/podmantest` | `runner/runnertest` | `podman` |
| `rootless` | `podman`, `runner` | none |
| `systemd` | `charset`, `internal/clientcore`, `runner` | `rootless`, `runner/runnertest` |
| `systemd/systemdtest` | `runner/runnertest` | `systemd` |
| `kube` | `charset`, `containerart/kubernetes`, `containerart/workload`, `internal/build`, `internal/clientcore`, `runner` | `runner/runnertest` |
| `kube/rbac` | `charset`, `kube`, `runner` | `runner/runnertest` |
| `kube/nsgate` | `confirm`, `kube`, `kube/rbac`, `runner` | `runner/runnertest` |
| `kube/kubetest` | `runner/runnertest` | `kube`, `kube/rbac`, `runner` |
| `envblock` | `charset`, `containerart/compose`, `containerart/kubernetes`, `containerart/workload`, `containercli`, `envref`, `internal/clientcore`, `kube` | none |
| `envblock/envblocktest` | `envblock` | `goldentest` |
| `output` | `charset` | `goldentest`, `kube`, `rootless` |

These are rules the graph keeps today. The test checks neither them nor the row order.

- Nothing outside the standard library is imported.
- An artifact package (`containerart/...`) imports no package that executes (`runner`, the
  clients). The links run the other way only: the clients import `containerart/workload`,
  and `kube` also imports `containerart/kubernetes`.
- A test-support package (`artifacttest`, `noticetest`, `runnertest`, `cataloguetest`,
  `goldentest`, `kubetest`, `systemdtest`, `podmantest`, `watchtest`, `exitcodetest`,
  `envblocktest`, `capturetest`, `filetest`) is imported by tests only, or by another test-support package (`kubetest`,
  `systemdtest` and `podmantest` import `runnertest`, `envblocktest` imports `envblock`), and
  `tilde` and `output` by nothing in the module. `envblock` is imported by nothing in the
  module but its own test support and the root test.
- An `internal/...` package is out of a tool's reach.

## Adoption order

Each step lands in M first. Then each tool gets one commit on its
`adopt/go-deploy-utility` branch. Tests that leave a tool must exist in M in the
same step. When a tool's coverage total falls because code moved out, the step
states the old and new totals and why.

| Step | Component | Behaviour change | Decision needed first |
| --- | --- | --- | --- |
| S1 | exitcode, notice, paritydoc, abbrev; both tools re-copy `tag.yml`, add `go.work` and `go.work.sum` to `.gitignore`, and require v0.1.0 through an untracked `go.work` | A: an env file that is missing, unreadable, unparsable or invalid, the files and environment variables it names, an unknown `--platform` or missing platform section, an unsafe configured command or name, and bad `status --user` or `--management-port` values exit 2 instead of 1; `validate` exits 2 when the env file has errors and 1 when only host checks fail; the alias tables are `abbrev` sets, so a declaration that breaks the shared rules fails at start-up. B: none; `internal/abbrev` and the lifted `exit.go` code move to the module, so its coverage total drops by what they carried. Both: the notice is built by `notice.New` and `docs/parity.md` is checked by `paritydoc.Check`, with no change to any committed doc but B's abbreviation.md naming the module's `abbrev` | none: env-file problems exit 2 in both (decided 2026-11-05) |
| S2 | confirm; the parity body's confirmation row becomes `aligned` | A: one prompter per run, so one piped write answers both `remove` questions, and end of input at a terminal prints a newline; otherwise none. B: a destructive confirmation whose stdin is not a terminal, without `--no-prompt`, fails with exit 1 and names the flag, and a pipe is never read (it used to read stdin, and end of input declined with a warning and exit 0); end of input at a terminal is the same error; `operator deploy` gains `--no-prompt`, which approves a downgrade but never the widening of the operator watch to every namespace, which still needs a terminal; the "refusing to ... without confirmation" warnings become the shared `confirming ... interactively` errors | none: the non-TTY rule was decided; `--no-prompt` approves the downgrade only (decided 2026-11-05) |
| S3 | execguard, envref; the parity body's rule 14 gains the escalator ban | A refuses invisible and C1 characters, invalid UTF-8, any escalator in a command (`sudo podman` goes; run `sudo solmq-conn-util` instead) and `--allow-command sudo`, accepts an embedded `~` and `.Exe`, and takes the shared guard messages; a guard refusal exits 2 wherever it surfaces; its other token and host-path checks are rebuilt from execguard's charset, so they refuse C1, invisible characters and invalid UTF-8 too; a set-but-empty `-env` variable fails deploy and warns at validate, and an invalid name is no longer echoed. B refuses C1 characters, invalid UTF-8 and 8 more escalators (`runuser`, `sg`, `chroot`, `gosu`, `su-exec`, `setuidgid`, `s6-setuidgid`, `chpst`), its escalator and leading-`~` messages change, an invalid `*Env` name is no longer echoed back, and its host paths and probe command refuse C1 | none, already decided (ban in both, 2026-11-02) |
| S4 | runner, and `exitcode.Exited` for B's session status; the parity body's "Runner seams" section is rewritten in the same step | A: every call takes a context and is interrupted, then killed, on cancel (was `Stream` only); a cancel is an error, which `logs --follow` maps to its clean end; errors read `kubectl: exit status 1`; B's resolve messages, and a relative resolution is refused; the optional `Streamer`, `Splitter` and `Attacher` interfaces go; a pipe held open after exit 0 no longer hangs. B: a cancel interrupts, then kills, instead of killing; stdin and env pass together; `RunInteractive` becomes `Attach`, which returns the exit code and is never killed; Echo annotates stdin and env on one line; `Quote` quotes more shell syntax and escapes unprintable runes; a held pipe no longer hangs; `EnvRunner` becomes the `engine.NoEnv` wrapper | none |
| S5 | containerart: compose, quadlet, artifacttest; the parity body's rule 11 states the quoting policy and names the shared packages | B: its artifact bytes stay identical. The timezone, which had no check, is held to the token charset without the tilde rule (as A's is); health-probe tokens and host paths also refuse invisible characters and invalid UTF-8. Its widening test gains A's spellings (`Privileged=true`, `no-new-privileges=false`, `NoNewPrivileges=false`, `SYS_ADMIN`, `label=disable`, `label:disable`, `Unconfined`), and the audit greps in `docs/container-security.md` follow. A: compose quotes the project `name:`, the service key, `container_name`, the `TZ` and `LOGGING_SYSLOG_*` values, volume entries, and secret and config `source:` names and their top-level keys. Every quadlet `Environment=` is quoted whole. The image, numbers and tool constants stay bare. Values routed to `Quote` or `Environment` are checked against execguard's charset, so `java-options` also refuses C1 and invisible characters and invalid UTF-8. The posture tests use `artifacttest`, keeping A's Kubernetes extras, and A gains B's quadlet key floor check (at its own 4.5 floor) and the rendered secret-target check | none: A adopts B's always-quote policy (decided 2026-11-04) |
| S6 | podman, systemd, rootless; the parity body's rootless, quadlet directory, host check, secret replace and subuid rows are updated in the same step | Both: rootless is the default and rootful podman is deployed only when `podman.rootful: true` asks for it, by root; a user asking for it, or root without it, is refused with exit 2 and nothing run. A: `podman.rootful` is new, so root now needs it where the mode used to follow the effective uid; the effective uid everywhere; the quadlet directory honours `XDG_CONFIG_HOME` and refuses a relative one or an unresolvable home; session repair before `systemctl --user`; a linger check, and deploy enables linger for its own account; the subid check asks `podman info` and refuses, in deploy and in validate, replacing the /etc/subuid warning, and its fix names both ranges; validate runs these probes; `is-active` is read as text from stdout and loses `--quiet`; a version with surrounding space still parses; a negative `NRestarts` is refused; no core check, since its unit asks for no core limit. B: `podman.rootless` gives way to `podman.rootful`, so rootless becomes the default, and the old key is refused at load naming the new one; `convert` writes `rootful: true` where the source meant rootful; `secret create --replace` on podman 4.7 and later, with a `podman version` call before the first secret; the `NRestarts` argv becomes `show <unit> -p NRestarts --value`; the core probe becomes `cat /proc/self/limits`, parsed in Go; the linger and core messages no longer name the broker; a reloading unit is restarted; id 0 passes the subid check; a relative `XDG_CONFIG_HOME` or an unresolvable home is a load error, retiring the `~` fallback | rootful only when asked for, by root (decided 2026-11-06); subid ranges are checked through `podman info` and a miss is refused, saying what to correct and how (decided 2026-11-04) |
| S7 | containercli, inspect, and `containercli.ComposeDigest`, `podman.SecretData` and `podman.SecretMatches` for the redeploy check; the parity body's preflight, exec, inspect and listing rules and its compose file and redeploy rows are updated in the same step | Both: a redeploy is left to the platform and asks before anything is written. Compose: the file carries a deploy-digest label interpolated from the environment (`ComposeDigest` of the file and every value the compose child receives), so compose itself recreates exactly when the file or a secret changed, and `up -d` always runs; a running container whose label differs asks first. Podman: the unit is compared with the one on disk and, on 4.7 and later, every secret's stored value with the new one (`SecretData`, read over stdout and never put on argv) before any write; below 4.7 every secret counts as changed; an unchanged secret is not replaced, nothing changed means nothing is written or restarted, and a change to an active unit asks before the restart. A "no" changes nothing and exits 0; `--no-prompt` approves; without a terminal and without `--no-prompt` the deploy fails with exit 1 naming the flag. Lifecycle verbs are `<engine> start <name>`, `stop` and `restart`; inspect is `container inspect`; one preflight message with merged hints; engine text is printed through `Printable`. A: deploy gains `--no-prompt`, so a CI deploy that changes a running service passes it; an unchanged podman deploy no longer restarts the unit; the listing gains a status column and `ValidName` replaces the `SafeToken` re-check of listed names; upload paths are quoted; the `--previous` refusal takes the shared wording. B: compose gets its file on stdin with `--project-directory` set to the env file's directory, and no compose file is written; the deploy digest replaces the on-disk diff and the docker certificate label, so a rotated password is detected; `docker.composeFile` is retired and refused by name; `compose -f <file> start`, `stop` and `restart` give way to engine verbs; `--restart` keeps meaning "recreate even when unchanged", and a stopped container is no longer force-recreated; every podman secret is compared, not only the certificate, and the certificate's digest label goes; the restart question no longer declines silently without a terminal, and the stale-artifact warning goes; `exec -it` becomes `-i -t`; the logs flags take A's order; the listing adds `--no-trunc`; `Printable` also drops C1 controls | none: engine lifecycle verbs, and the redeploy prompt in both with `--no-prompt` (decided 2026-11-04); the redeploy is left to the platform and asks before any write, and a podman secret is compared by reading its value back, never through a label on argv (decided 2026-11-06) |
| S8 | watch; the parity body's rule 13 states the shared loop | Both: `status --watch` runs `watch.Loop`, and each tool keeps its flag spelling (A `-w[=<seconds>]`, B `--watch --interval <duration>`). A: no screen clears into a pipe (section lines instead); a refresh reports its own error and returns nil; a fixed pause after each refresh rather than a fixed rate; the header reads `Every <d>: solmq-conn-util status <view>   <time>   Ctrl-C to stop`, naming `--details` and `--all` when given, with the date in the time; Ctrl-C no longer prints a trailing newline; `clearScreen` goes, and `enableVirtualTerminal` stays for the shell session. B: the same header text; an `--interval` above 1h is a usage error (exit 2); `enableVT`, `stdoutIsTerminal` and the loop's own sleep give way to `watch.CanRedraw` and `watch.Sleep` | none |
| S9 | kube, rbac, nsgate; the parity body's rules 2 and 9 are rewritten, rules 15 (namespace only when absent) and 16 (rollout wait) are added, and its namespace, waiting, permission-probe, can-i and namespace-gate rows become `aligned` | Both: the namespace gate is the union of both tools (`nsgate.List` and `Occupants` with the tool's own objects by kind and name, then `delete namespaces` probed before the prompt, then `kube.DeleteNamespace`) and never fails a remove: a refusal, a decline, no terminal without `--no-prompt`, or a failed delete keeps the namespace with a warning and exit 0; a rollout wait refused with Forbidden is a warning; a refused namespace read plus a refused create warns and carries on; permission probes cover writes only, read through `rbac.Check`, so `no (...)` refuses and the messages are the shared ones. A: the deploy apply no longer carries the Namespace document (`generate` output still does): the namespace is read, probed and created on its own only when absent; waits with `rollout status --timeout=300s` after deploy, start and restart; deploy probes `create` and remove `delete` on every kind they write (persistent volumes cluster-wide, only with `libs.pvc.create`), with plural resource names, and the status, logs and cli probes go; `-n <ns>` after the subcommand replaces `--namespace` before it; `CreatedNames` returns kinds, so a Service sharing the Deployment's name is matched by kind; only the default service account's token Secret is discounted, and a `{}` listing keeps the namespace; the upload path inside the pod is single-quoted; logs `--tail` is passed as a string. B: the gate lists JSON without `--ignore-not-found` and discounts the custom resource and what it owns, its own Secrets, terminating objects and the default token Secret, and an empty answer from a silent runner skips it; the read probes go (`get` on the custom resource at deploy and in the admin-password check, `get secrets` before the TLS patch, the cluster-wide broker list before operator remove), so a refused read-back or claim read warns; a refused rollout wait no longer fails a start, a restart or an operator scale; exec is `exec -i -t <pod> -n <ns> --`, and the transport and mate channel put the pod before `-n` too; `scale statefulset/<n>`, `scale deployment/<n>` and `rollout restart deployment/<n>`; logs are `logs <target> -n <ns>` with the shared flag order; `errNotAllowed` becomes `*rbac.RefusedError`; can-i messages name no command, and an empty-namespace refusal says the current namespace | none: the union gate and write-only probes (decided 2026-11-04); least privilege (decided 2026-11-05); solace-util's read probes go too (decided 2026-11-07) |

Compose reads its file from stdin in every implementation the tools allow, so no
interim file is written: docker compose v2 and `docker-compose` v1 document
`-f -`, and `nerdctl compose` loads through compose-go, which reads stdin for
`-` (checked from documentation and source on 2026-11-06; the S7 smoke run
confirms on a host). A's Kubernetes path has never run on a real cluster. Root deploying
on behalf of a rootless user is refused after S6 and is its own step: it needs a
key naming the user and a way to run podman and `systemctl --user` as that user.

## Adding a shared env key

The keys of the env file both tools share are the module's own (`envblock`,
[env-keys.md](env-keys.md)).

1. The owner decides the key first (docs/review/2026-11-17-env-layout.md and its
   corrections); every new key is decided on its own.
2. Add the field, with its yaml tag, to the block in `envblock/blocks.go`, or a new block for
   a new mapping node. Plain fields only: never an `UnmarshalYAML` method
   (`TestBlocksHaveNoUnmarshaler`), and never, inside a common block, a key a tool might not
   implement; an optional key is declared by the tool or is a block of its own.
3. Add the key to `Tree()` in `envblock/tree.go`, in file order, with its kind; an optional
   key gets `Optional` (through `opt`), and a key of an optional block also `Block` (the
   keys of a list entry name the list, as `extraHosts[]`).
4. Check the key in the build step of each platform set that has it (`engine.go`,
   `kubernetes.go`) and map it; a problem is named by the full key path of the file.
5. Add a value to `sampleValues` in `envblock/envblocktest/samples.go` that passes the check
   (a list key has none), and update the golden `envblock/envblocktest/testdata/sample.yaml`,
   which holds the common keys only and is laid out with a list's dashes at its key's column.
6. Add the row to docs/env-keys.md; `TestTheEnvKeysPageMatchesTheTree` fails until it is there.
7. Tests: a good and a refused row of the check table, the mapping, and the order test
   (`TestEngineCheckOrder`, `TestKubernetesCheckOrder`); `TestTreeCountsAndOrder` holds the
   counts.
8. Each tool adds the key to its own struct in its adoption or follow-up change; its
   `envblocktest.Assert` test fails until it does.

## Adding a package

1. Read both source implementations and their tests in A and B.
2. Pick the superset or better-tested source, and note the choice in the change.
3. Cut every dependency on tool types: take plain values, small option structs
   or function seams instead.
4. Lift the tests under their original names and add rows to [test.md](test.md).
5. Add the package to the table in the README and in this guide, and a row to
   "Packages and imports".
6. Hand over `./scripts/dev.sh all scan` and record the new coverage total.

## Dev tasks

| Task | What it does |
| --- | --- |
| `build` | `go build ./...` as a compile check; writes nothing |
| `vet` | `go vet ./...` plus a `gofmt -l` check that reports and never rewrites |
| `test` | `go test -count=1 ./...`; `DEV_RACE=1` adds `-race` |
| `cov` | coverage profile and HTML, total printed into `scripts/logs/cov.log` |
| `scan` | `go tool govulncheck ./...`; any reachable finding fails |
| `graphify` | refreshes the knowledge graph; local only |

`all` runs build, vet and test, and CI runs `all scan`. `full` adds cov, scan
and graphify, and is the sweep before a tag. The tag pipeline uses the
init-devops library shape, which needs the repo variable `SHIP_LIBRARY=true`.
Releases and the order across the three repos are in [consuming.md](consuming.md).

`scripts/dev-all.sh`, and `scripts/dev-all.ps1` on Windows, run the same tasks
in this repo and both tools, each repo getting only the words its own dev script
knows, and print which go-deploy-utility code each tool is tested with. Two more
words stand alone and change files in the tools only: `pin <version>` sets both
tools' `require` and copies the parity body into their `docs/parity.md`, and
`resolve` writes their `go.sum` once the tag is pushed. The tools are expected
next to this repo; `DEV_ALL_SOLMQ_DIR` and `DEV_ALL_SOLACE_UTIL_DIR` point
elsewhere. Neither script is part of the dev-script contract, and CI never
calls them, since a runner checks out only this repo.

`dev-all` learns each repo's words by reading its dev scripts, so a dev script
keeps the shape that is read. In `dev.sh`, a task is a function `task_<name>()`
at the start of a line, and an aggregate is a `case` arm on one line that names
`$ALL`, `$FULL` or the word `tasks`, such as `all)  echo "$ALL" ;;`. In
`dev.ps1`, a task is a `function Task-<name>` at the start of a line, and an
aggregate is a switch arm `'<name>' { $queue += ... }`. A name is lower-case
letters and `_`. A word written any other way is refused as unknown.
