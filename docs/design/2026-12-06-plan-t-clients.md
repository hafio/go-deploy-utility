# Plan T: the clients

Approved 2026-12-06 with the recommended answers to the open points, except as the owner ruled:
open 22 is A (one adoption round per tool, after M is complete); open 17 is not built; open 16
puts the `--delete-namespace` name in M; the env flatten (road item 9) is decided; the breaking
tag is v1.0.0, and it comes much later. The rulings are written under each point.

The owner chose the clients as the next build step on
2026-12-06, after R1 to R5 (the rendering work, all committed; R5b passed its gates the same
day at 99.9%). The owner also ruled that everything lands before the breaking tag: the clients,
the atomic generate write (S11 and gdu 7), the new-tool guide and example tool (design note
9.3 step 3), the renderer adoption into A and B, and items 4 to 11 of
[../review/2026-11-15-surface-review.md](../review/2026-11-15-surface-review.md) section 6 (item 3
is R1 to R5, item 2 is the catalogue). This plan details the clients only; "Road to the breaking
tag" lists the rest in a proposed order.

Sources: the catalogue [2026-11-17-catalogue.md](2026-11-17-catalogue.md) (the spec; "the
catalogue" below), the design note
[2026-11-15-shared-deploy-api.md](2026-11-15-shared-deploy-api.md)
sections 3, 5, 6, 9.3, 10 and 11 (11 wins over 3 to 8, 10 wins over 11), the surface review
questions N1 to N75 and E18 and E24 (every N answered "ok" 2026-11-18 as recommended, N9 and N10
reshaped by E24), and the shipped code of `runner`, `runner/runnertest`, `containercli`,
`containercli/inspect`, `podman`, `systemd`, `rootless`, `kube`, `kube/rbac`, `kube/nsgate`,
`watch`, `execguard`, `envref`, `exitcode`, `internal/build` and `confirm`, read for this plan.
Model: [2026-12-05-plan-r5-kubernetes.md](2026-12-05-plan-r5-kubernetes.md). M changes only; no tool
and no tag changes in any T part.

Executor: a Sonnet agent builds each part, this session reviews the diff, and the owner runs
every gate (`./scripts/dev.sh all scan`, then `cov`). Each part is approved, built, reviewed and
gated on its own and ends with the tree green. Every part is additive (settled point 1), so a
part that fails its gate blocks nothing already shipped.

## Where the tools stand

Both tools already adopted S1 to S9: A merged `adopt-go-deploy-utility` as `53747e5` and B as
`f89232b`; each go.mod requires `go-deploy-utility v0.1.3`; A has 30 and B 83 Go files that
import the module, covering runner, execguard, envref, exitcode, confirm, abbrev, notice,
paritydoc, compose, quadlet, artifacttest, containercli, inspect, podman, systemd, rootless,
watch, kube, rbac and nsgate. The branch is gone because it was merged. So the adoption question
is about what comes after S9 (renderers, labels, keys, clients); "Road to the breaking tag" is
written on that basis.

## Why this step now

Rendering is finished, so the artifacts a tool writes are M's. What each tool still repeats is
the code that runs one operation: build the command, run it, capture what is parsed, classify a
refusal, word the error (design note section 2). The tools' own wrappers are large: A's
`internal/runner/runner.go` is 1214 lines, B's `internal/container/manager.go` and
`internal/k8s/*.go` are 7027 lines together (18156 with their tests). The catalogue's 71
operations replace most of it. They are also the part of the breaking tag with the most new
behaviour (typed errors, writers, a masked `Result`), so they are built first and smoke-checked
on real engines longest.

## Settled points (decided in the sources; the plan only applies them)

1. **Additive.** Every T part adds a client and leaves the builders and parsers it covers
   exported and working, each documented as "replaced by `Client.X`", exactly as R3b and R4 left
   `compose.Quote` and `quadlet.Escape` (docs/developer.md, notes on `containerart/compose`;
   R3 open 5). They go private at the last adoption step, which is when the tools stop calling
   them (open 2). Design note 7 point 6 and section 6 say the same: the tools change their call
   sites in the breaking tag.
2. **One client per command family, set up once** (section 3.1, ruling 3 as reshaped by E24):
   `New(s runner.Setup, cfg) (*Client, error)` checks the structured words once and returns
   its error unwrapped and unmarked (N1), so A keeps its exit 2. A client value is safe for
   concurrent use; `With(stdout, stderr)` returns a copy for one call and shares cached state
   (podman version, pinned context) through a pointer behind `sync.Once` (X10). That is state
   per client, so "no global state" holds.
3. **Two writers, one answer** (ruling 1): a method with an answer hands its stdout back and
   writes only stderr; a method that acts writes both. No error text embeds captured stdout.
   The stream classes ANS, ACT, PRB, STR and SEC of catalogue 2 are fixed per method.
4. **Errors and result** (ruling 4, N3, N4, N5, N28, X3): `runner.Result{Argv, ExitCode,
   Duration}` describes the last command a method ran and comes back on failure too; `ExitCode`
   is never negative after a command ran (a signalled child is 1), -1 means it never started.
   `runner.Error` carries `Op`, `Kind`, the exact stderr bytes, the code and the cause; the
   seven kinds of ruling 4 plus two the method tables need (a plain failure, and "never
   started"; X3).
5. **Run and Output** on every client (ruling 2): the command gets the client's program,
   context flags, session environment, writers, result and errors; the module decides nothing
   about the command (X13).
6. **Program words** (E24): `kubernetes.cli` is `kubectl` or `oc`; `docker.cli` is `docker` or
   `nerdctl`; `docker.compose` is `plugin` or `standalone`; contexts are optional; podman and
   systemd have no command word. The program resolves on PATH by its fixed name through
   `runner.Resolve`. No `--allow-command`, no free-form command key.
7. **Output of a command never goes to a log by M.** M writes to the two writers it was given
   and to nothing else; it prints no line of its own.
8. **Least privilege** (docs/developer.md "Rules for shared code"): no client escalates, none
   runs a command to learn something it can read in Go (ruling 7), a probe asks only about what
   an operation is about to write, and a step taken only for convenience returns a typed error
   the tool downgrades. Each part states its own rows below.
9. **Rulings 5, 6, 11 and 13 and the decided-only methods** (`LoadState`, `SecretIDs`,
   `SecretLabels`, `WhoAmI`, `ListLabelled`, `NamespaceLabels`) are in; `Login` is not (E18).

## Catalogue against the shipped code

Found by reading the catalogue next to the code. Each row gives what the catalogue assumes, what
the code has, and the correction the plan adopts. Tool call sites are in "What each part changes
in A and B"; the catalogue's own `A` and `B` line numbers are stale (the tools merged S1 to S9
after 11-17: A's `Preflight` is now at internal/runner/runner.go:376, not :391; `Kubernetes` at
:136), so each part's go-ahead re-greps them.

| # | Catalogue says | Code has | Plan adopts |
| --- | --- | --- | --- |
| M1 | `runner.Result`, `Setup`, `Error`, seven kinds | none of them; `Runner` is `Run` and `Attach` only (runner/runner.go:123-136) | T1 adds them; `Runner` is unchanged, so the fake and Echo keep working |
| M2 | `Error` has field `ExitCode` and method `ExitCode()` | Go forbids a field and a method of one name | the field is `Code`; the method `ExitCode()` stays, since `exitcode.ChildStatus` reads `interface{ ExitCode() int }` (exitcode.go:141-152) |
| M3 | `Echo.W` required (ruling 12), `Quote` becomes `DisplayQuote`, `Exec.Announce` takes the Cmd (N7) | `W` optional, defaulting to stdout (echo.go:25-36); `Quote` (echo.go:92); `Announce(path, args)` (runner.go:100) | T1 adds `DisplayQuote` as the name and keeps `Quote` until adoption; `W` stays optional until the last adoption step, where it becomes required (ruling 12), so every T part stays additive (review); `Announce` keeps its signature until adoption (open 2) |
| M4 | the fake scripts a failed command's exit code | `Reply.Code` is read by `Attach` only; `Run` returns `Reply.Err` (runnertest.go:75-85, :114-131) | `exitcode.Exited(name, code)` already is an error carrying `ExitCode()` (exitcode.go:105); T1 lets `Reply.Code` on a `Run` return it, so no test needs a helper process to get a code |
| M5 | builders take no base; the client builds the program from `Config` | every builder takes `base []string`, "the guarded engine argv", and the docs name a wrapper such as `["lima", "nerdctl"]` (containercli.go:6-9) | the client derives its base from `Config` (E24); the builders keep `base`. A wrapper command is gone with the free-form key, as E24 says |
| M6 | `Engine.Title` exported (N34) | `title()` unexported (containercli.go:35) | T6 exports `Title`, keeps `title` as a thin caller until adoption |
| M7 | `containercli.Remove` goes (CR-0001) | still exported (containercli.go:154); neither tool calls it | T6 removes it; no tool test names it |
| M8 | `ComposeUp` and `ComposeDown` run `-p <project>`, take `Env`, `Recreate` | `composeCmd` writes `-f - --project-directory <dir>` and no `-p`; the file always carries `name:` (R3b, C9) (containercli.go:90-114) | the client adds `-p` (gdu 9, G-name) and an options struct as the catalogue says; the old builders stay as they are |
| M9 | `inspect.Containers` returns an error; `Container.Secrets` has name and ID | returns `(Cmd, ok bool)` (inspect.go:26); `Secrets []string`, names only (inspect.go:66) | T6 adds the client method over a private builder, decodes `Config.Secrets[].ID` into a new `Secret{Name, ID}` slice beside `Secrets`, and keeps `Secrets` until adoption |
| M10 | `podman.CreateSecret(..., labels Labels)` and `Selector{Product, Instance}` are placeholders because the label design note is not written | R3a shipped `workload.Identity`, `Label`, `Identity.Labels()` (the five keys, labels.go:85), `CheckLabelKey` and `CheckLabelValue`; `CreateSecret(base, name, value, replace, labels ...string)` takes strings (podman.go:65) | the client takes `workload.Identity` and writes `Identity.Labels()`; `ListLabelled` takes the same Identity (open 12) |
| M11 | `kube.ValidDNSLabel` is a rename of `ValidLabel` and `ValidDNSSubdomain` is added (N59) | both exist in `workload` since R1 and R5a (names.go:13, :30); `kube.ValidLabel` is its own copy of the loop (kube.go:265) | nothing is added to `kube`; clients call `workload.ValidDNSLabel` and `ValidDNSSubdomain`; `kube.ValidLabel` becomes a one-line delegate in T7 (R1 planned it) and is removed at adoption |
| M12 | N58: the Namespace document lives "in a package under kube" | `kubernetes.Namespace` in `containerart/kubernetes` (R5a), with the ownership labels; `kube.NamespaceManifest` documented as replaced (kube.go:50-56) | N58 is met by R5a; `NamespaceManifest` stays until adoption |
| M13 | K16: `Apply` checks each document of the stream against the size limit | `ObjectLimit` and `Manifest.Objects` exist (manifest.go:23-27, :369) but read a `Manifest`, and `Apply` gets bytes | a stream scan is needed; it goes in `kubernetes` beside `ObjectLimit` (open 11), and `generate` uses the same scan to warn |
| M14 | Remove reads names; X18 (CRD) open | `Manifest.Refs` already writes a name-only delete stream in reverse order and leaves out a Namespace and a raw CRD (manifest.go:341-350) | `Delete(refs)` is the remove path for a rendered set; `DeleteNamed` is for names the tool holds; X18 is answered in open 9 |
| M15 | `rbac.Verdict` is removed (unused) | B calls it (solace-cnt-scripts internal/k8s/preflight.go:120) | `Verdict` stays through T9; `rbac.Run`'s error answers the same three states, and the adoption step moves B (open 14) |
| M16 | `rbac.Probe.Subresource` and `AllNamespaces` have no non-test caller | B reads `p.AllNamespaces` (preflight.go:79) and A passes an `AllNamespaces` to `kube.Get` | both fields stay; the catalogue's "drop is the owner's" stands. Re-grep for a setter at T9's go-ahead |
| M17 | `nsgate.Occupants(Listing, Owned)`, `Object` and `Protected` move to `kube` | `Occupants(out string, owned []Object) ([]string, error)`, `Object`, `Protected`, `List`, `DeleteProbe()` all in `nsgate` (nsgate.go:30-93) | T7 adds `kube.Protected` and `kube.Object`, T9 the `Listing` forms; the old ones stay until adoption |
| M18 | `systemd.State` returns `UnitState`; "unknown" is not Stopped (N46, ruling 13) | `State(out) (string, bool)`, `Stopped("unknown")` is true (systemd.go:49-75) | T3 adds `UnitState` and its methods; the old functions stay until adoption, and adoption fixes the "unknown" reading in the tools |
| M19 | `rootless.Host`, `UserSession(euid, Host)`, `CheckIDMap(maps, uid, gid) *IDMapError`, `SubIDRefusal`, `LingerFix` | `UserSession(euid, getenv, isDir)` (rootless.go:84), `CheckIDMap(out, file, id, key, value) error` (:230), `ProcLimits` (:184), `HardLimit(procLimits, name)` (:192), `NextFreeRange`, `SubIDFix` exported; the rest do not exist | T5 builds them; the old forms stay until adoption |
| M20 | `execguard.CheckValue`, `CheckHostPath`, a neutral character package (N11, N12, N14) | not there; `IsControl` leaves U+0085 out (execguard.go:194); `Rules`, `Approvals`, `Approve`, `ApproveFlag` still the token rules E24 removes | T1 adds `CheckValue`, `CheckHostPath` and the package; the token rules stay until adoption (open 7, open 8) |
| M21 | `NoPromptName` and `NoPromptFlag` in `execguard` (N10) | `confirm.DefaultNoPromptFlag` exists (prompter.go:12) | no second constant in `execguard`; `confirm` gains `NoPromptName` (open 6) |
| M22 | `kube.Config.ContextFile` "G-host with a leading `~` expanded (gdu 2)" | the module reads no environment or home outside `Host`, and docs/developer.md says tilde expansion stays in each tool, the guard refusing a leading `~` | the tool expands, `New` refuses a leading `~` (N14); catalogue 2.5 corrected |
| M23 | `Info` answers PRB and carries `EngineHint` | `Info`, `InfoError(engine, base, rootless, out, err)`, `EngineHint` (containercli.go:49-90) | as catalogue; `InfoError`'s `out` parameter goes with the builder at adoption |
| M24 | `inspect.Printable` moves to `runner.Printable` plus a form keeping newline and tab (N27) | `Printable` in `inspect` (inspect.go:195), and `runner.printable` is a different private test (echo.go:121) | T1 adds `runner.Printable` and `PrintableLines`; `inspect.Printable` delegates until adoption |
| M25 | the pull classifier needs the policy word list | `workload.ValidPullPolicy(sink, word)` exists (words.go:145) and `ParseImage` and `Image.Check` hold the image grammar | `Pull` calls them; no new image or policy grammar in `containercli` |
| M26 | gdu 4 grammar table "still to be written" (X11) | R1 and R3a ship: image reference, container name rule (`CheckName`), label value, DNS label and subdomain, time zone, host name, mount source | what is still missing is listed per part: unit name (T3), registry-free kind, verb, resource, selector, context (T7), path operand and `CheckHostPath` (T1), property name (T3) |
| M27 | `runner.Exec.Run` hands back only an error | confirmed (runner.go:179); `Attach` returns `(int, error)` | clients build the `Result` around `Exec`; `Duration` is measured in the core, not the runner |
| M28 | tool call-site lines | stale, see above | re-grepped per part |
| M29 | `Run` and `Output` forbid control characters in args | `Cmd.Check` forbids an empty Argv, an empty program and a bad Env entry only (runner.go:59-72) | the control-character check lives in the core, over `CheckValue`, not in `Cmd.Check` (it would change `Exec` for every tool) |
| M30 | what R1 to R5 already give the clients | posture, writer, renderers, `Identity`, `libver`, `Refs`, `Objects`, `ObjectLimit`, `kubernetes.Namespace` | clients import `workload` (names, words, labels) and `kubernetes` (size, refs) and nothing else of `containerart`; `writer` and `posture` are not needed |

## The rule change

CLAUDE.md and docs/developer.md say builders and parsers never execute, and only code that
takes a `runner.Runner` executes. The clients of design note section 3 execute. The sources
already allow it: section 1 lists "Executors, new" as a fourth kind of shared code; section 5
lists the edits "if this is accepted" and the owner accepted them on 2026-11-15 (section 7
points 1 to 8); section 10 ruling 7 reaches further, because host facts are read "in Go", so a
package that "reads nothing" (docs/developer.md:358-360) now reads files through an injected
`Host`. Two sentences stay true and are kept: nothing executes without a `runner.Runner` in a
`Setup` the tool hands in, and the builders and parsers are still pure. What changes is that
"only code that takes a Runner executes" now has a second kind of code that takes one. The
edits below are made by T1 (first four) or by the part named; this plan changes none of them.

| Where | Today | New wording |
| --- | --- | --- |
| CLAUDE.md:10-11 | "Builders and parsers return `runner.Cmd` values or data and never execute." | "Builders and parsers return `runner.Cmd` values or data and never execute. Clients (`containercli`, `podman`, `systemd`, `kube` `Client`) execute one operation each, only through the `runner.Runner` in the `runner.Setup` the tool hands in. Full rules: docs/developer.md." |
| docs/developer.md:31-32 | "Builders and parsers are pure. They return `runner.Cmd` values or parsed data and never execute. Only code that takes a `runner.Runner` executes." | "Builders and parsers are pure ... and never execute. Only code that takes a `runner.Runner` executes: the clients, which run one operation, never ask, sleep or retry, never run a second operation after the first unless the method's doc names it (a podman secret create after its remove), and never decide whether a failure is a warning." |
| docs/developer.md:34-35 (no globals) | "Shared code has no globals ..." | add: "A client's cached state (the podman version, the pinned context) is per client, behind a pointer and `sync.Once`; it is not a global." |
| docs/developer.md:46-52 (least privilege) | commands, probes, warning on convenience steps | add: "A client returns a typed `Refused` error for a refused convenience step and the tool turns it into a warning; the module never converts a refusal itself." |
| docs/developer.md:248-254 (`execguard.Check` "is the one command guard") | a tool calls it in every executor right before argv is built with a `Rules` value per field | "A client checks its structured words once in `New` (E24); `Run` and `Output` check their arguments with `execguard.CheckValue`. `Check`, `Rules`, `Approvals` and `Approve` stay until the last adoption step and go with it." |
| docs/developer.md:265-277 (`runner.Runner`, `Exec`, errors) | "Errors read `argv0: cause` and never carry an argument" | add `Result`, `Error` and the kinds, `Setup`, the writers; `Quote` named `DisplayQuote` |
| docs/developer.md:278 (`Echo`) | "writes nothing to the command's own streams" | a method that answers returns Unanswered under Echo; `W` becomes required at the last adoption step |
| docs/developer.md:357-362 (podman, systemd, rootless) | "they never execute, read a file or read the environment ... Every host probe is a `runner.Cmd` or a seam parameter" | "`podman`, `systemd`, `containercli`, `kube` have a client that executes (above). `rootless` reads files and the environment only through the injected `rootless.Host`; every other function is pure." |
| docs/developer.md:363, 392, 436 ("A podman builder takes `base`", `containercli` and `kube` builders) | builders take the guarded argv | "Until the last adoption step the builders keep `base`; a client builds its own base from its `Config`." |
| docs/developer.md:365-369 (secrets), :370-377 (`IsActive`), :383-391 (`UserSession`), :441-446 (namespace create), :447-452 (rollout wait), :453-460 (`rbac.CanI`), :461-468 (nsgate) | each tells a tool which builders to chain | each gains the client method that replaces the chain, or is rewritten at the step that removes the builder |
| docs/developer.md "Package layout and build order" | rows B1 to R5b | rows T1 to T9; `internal/clientcore` and `internal/terminal` named under the layout |
| package docs: containercli/containercli.go:10, kube/kube.go:13, podman/podman.go:7, systemd/systemd.go:5 | "Nothing here executes: a tool runs the returned Cmd through its runner.Runner." | "The builders and parsers execute nothing: a tool runs a returned Cmd through its runner.Runner, or calls the `Client`, which runs it." |
| runner/runner.go:2-3 | "Builders return a Cmd; only code that holds a Runner executes one." | add the clients |
| design note 3.3 rule 4 ("never reads the environment or a file") | superseded by ruling 7 for `rootless` | already overridden by section 10; the catalogue 7 says it is reworded; no edit to the note |
| README.md package table | no clients | a client row per package |
| paritydoc/body.md | rules that name each tool's wrapper | the adoption plan's list (parity body edits are item 8 of the review); not edited here |

## Packages and imports (review item 5, for the clients)

Superseded by docs/developer.md, "Packages and imports" (2026-12-11). Kept as written.

New packages: `internal/clientcore` (the shared executor core), `internal/terminal` (terminal
facts and the attach session), and `charset` (the character rules, open 7). Every other part adds
files to a package that exists. Imports, each leaf first, no cycles:

| Package | Imports (module) | Added by |
| --- | --- | --- |
| `charset` | none | T1 |
| `exitcode` | none | shipped |
| `execguard` | `charset` | T1 |
| `runner` | `exitcode`, `charset`, `execguard` (for `UnsafeChars` in `DisplayQuote`) | T1 |
| `internal/terminal` | none | T2 |
| `internal/clientcore` | `runner`, `charset`, `internal/terminal` | T1, T2 |
| `systemd` | `runner`, `internal/clientcore`, `internal/build` | T3 |
| `podman` | `runner`, `internal/clientcore`, `containerart/workload` | T4 |
| `rootless` | `podman` (for `IDMaps`) | T5 |
| `containercli`, `containercli/inspect` | `runner`, `internal/clientcore`, `workload` | T6 |
| `kube` | `runner`, `internal/clientcore`, `workload`, `containerart/kubernetes` | T7, T8 |
| `kube/rbac`, `kube/nsgate` | `kube`, `runner` | T9 |

`rootless` imports `podman` only for the `IDMaps` value (open 12 settles the home of that type);
`podman` never imports `rootless`. `kube` importing `containerart/kubernetes` (for `ObjectLimit`
and the stream scan) is the one new link from an operation package to an artifact package;
`kubernetes` imports nothing of `kube`, so there is no cycle. The alternative (copy the limit)
is rejected: the K16 number would then live twice.

## Order of parts and why

| Part | Holds | Depends on | Why here |
| --- | --- | --- | --- |
| T1 | set-up, `Result`, `Error`, writers, `Run` and `Output`, fake, `execguard` additions | none | every client needs it; rulings 1 to 3 and catalogue 2.1 are the shared conventions |
| T2 | the attach session, the terminal package, the `Target` interface | T1 | exec and attach are used by two clients and need Windows hand checks; built once |
| T3 | `systemd.Client` (12 methods) | T1 | smallest client, no secret, no attach: it proves the core on a real shape before the larger ones |
| T4 | `podman.Client` (9 methods) | T1 | secrets stdin, the SEC class, the version cache and `sync.Once` |
| T5 | `rootless.Host` and the pure refusals | T4 | ruling 7; `IDMaps` comes from T4; no executor |
| T6 | `containercli.Client` (21 methods), `inspect` | T1, T2 | engines, compose, pull; uses `Target` |
| T7 | `kube.Client` part 1: cluster operations | T1 | apply, delete, namespace, scale, rollout, get, logs, pin |
| T8 | `kube.Client` part 2: pod target, Secret reads, the extras | T2, T7 | exec, upload, copy, `SecretKeys`, `CheckSecretKeys`, `SecretValue`, `ServerVersion`, `Top`, `WhoAmI`, `ListLabelled` |
| T9 | `rbac.Run`, `nsgate.Read` and the pure gate | T7 | needs `kube.Client`; the namespace gate as a whole (review item 6) |

T1 to T4 are detailed below, in the form of the R5 plan. T5 to T9 are given at the level of
method tables, tests and smoke rows, with less prose, because the catalogue already carries each
method's grammar and errors and repeating it here would add nothing; each of them gets a short
"settled at its go-ahead" section when it starts, the way R5b did, after the plan is checked
against the code of the part before it.

Two splits the owner may fold (open 1): T7 with T8 (60 percent of kube is in T7) and T3 with
T4.

## The core (`internal/clientcore`) and what T1 adds to `runner`

Four clients would otherwise copy the same 150 lines: write the writers, capture, mask, time,
classify. They are written once, privately, so no tool imports them and no client can drift.

```go
package runner // public, T1

type Setup struct {
	Runner Runner    // required
	Stdout io.Writer // nil discards; a real *os.File goes direct, a buffer is piped
	Stderr io.Writer
}
func (s Setup) Check() error // a nil Runner, a typed-nil *os.File (CheckRun's rule)

type Result struct {
	Argv     []string // argv as run; stdin and env described by Stdin and EnvKeys (open 5)
	Stdin    int      // byte count of Cmd.Stdin, -1 when none
	EnvKeys  []string // Cmd.Env keys; values are never kept
	ExitCode int      // >= 0 after a command ran (a signal is 1); -1 never started
	Duration time.Duration
}
func (r Result) String() string // DisplayQuote of Argv, "<<< (N bytes on stdin)", "(env: K=***)"

type Error struct {
	Op     string // the method, "podman secret create"
	Kind   error  // one of the vars below, nil for a plain failure
	Stderr string // exact bytes (N28), empty when streamed or when the writer was a terminal
	Code   int    // exit code, -1 never started
	Err    error  // the cause, usually *exec.ExitError, ctx.Err()
}
func (e *Error) Error() string  // "Op: cause"; never stdout, never an argument value
func (e *Error) Unwrap() error  // Err, so errors.Is(err, context.Canceled) holds
func (e *Error) Is(t error) bool // t == e.Kind
func (e *Error) ExitCode() int  // Code, for exitcode.ChildStatus (N4)

var ( // each is a plain sentinel; no text carries a value
	ErrRefused, ErrNotFound, ErrUnanswered, ErrTimedOut, ErrUnsupported,
	ErrNoContext, ErrPartial, ErrNotStarted error
)

func DisplayQuote(name string, args ...string) string // Quote under its final name (N7)
func Printable(s string) string      // inspect.Printable's rule (N27)
func PrintableLines(s string) string // the same, keeping newline and tab
```

```go
package clientcore // internal, T1

type Core struct { /* runner, writers, program, flags, env, shared *state */ }

func New(s runner.Setup, program string, flags, env []string) (Core, error)
func (c Core) With(stdout, stderr io.Writer) Core
func (c Core) Shared() *State            // the pointer clients hang their cache on

// The five stream classes. op names the method for the error; every one returns the Result
// of the command it ran, on failure too, and wraps the cause with %w.
func (c Core) Act(ctx context.Context, op string, k Cmd) (runner.Result, error)    // ACT
func (c Core) Answer(ctx context.Context, op string, k Cmd) ([]byte, runner.Result, error) // ANS
func (c Core) Probe(ctx context.Context, op string, k Cmd) (runner.Result, error)  // PRB
func (c Core) Stream(ctx context.Context, op string, k Cmd) (runner.Result, error) // STR
func (c Core) Secret(ctx context.Context, op string, k Cmd) ([]byte, runner.Result, error) // SEC

type Cmd struct { Args []string; Stdin []byte; Env []string }
func Classify(err error, stderr string, kinds ...Rule) *runner.Error
type Rule struct { Kind error; Match func(code int, stderr string) bool }
```

Behaviour the core fixes, once:

- `Act` passes both writers to `Runner.Run`; when a writer is a buffer or any non-`*os.File` the
  runner pipes it. Stderr is also teed into a bounded buffer (64 KiB, the tail kept) for
  `Error.Stderr`, unless that writer is a character device, where the tee would turn a live
  terminal into a pipe and lose the engine's progress bars (open 3).
- `Answer` returns stdout bytes (a copy, non-nil when the command ran, nil when it printed
  nothing) and sends stderr to the writer; `Probe` drops stdout; `Stream` keeps no copy at all;
  `Secret` keeps stdout in a private buffer it zeroes after returning the copy, never gives it to
  a writer, `Result` or error, and never tees stderr into `Error.Stderr` (a failed secret read's
  stderr names the Secret and the key, not the value, but the tee is cheap to leave out).
- Under `runner.Echo` a command prints and returns nil with no stdout; `Answer` then returns
  `ErrUnanswered`, never a parsed empty answer ("a read answers nothing", ruling 12 keeps Echo
  for tests only).
- `Result.Duration` is measured around `Runner.Run`; `Result.ExitCode` is read through
  `errors.As` for `interface{ ExitCode() int }`, so it works for `*exec.ExitError` and for the
  fake's `exitcode.Exited`; a cancelled run is `Code` 1 with `ErrTimedOut` only when the
  method says it is bounded (the delete family and `RolloutStatus`), else a plain error
  wrapping `ctx.Err()`.
- `Error.Kind` is set by the method's `Rule` list (refused when stderr holds `Forbidden`
  `kube.Forbidden`'s two phrases, not found on `NotFound`, ...); the core knows none of them.
- Control characters: `Run` and `Output` reject an argument holding one through
  `execguard.CheckValue` before any command starts (M29); an empty argument list is refused.

### T1 files and names

`runner`: `setup.go` (`Setup`, `Setup.Check`), `result.go` (`Result`, `Result.String`),
`error.go` (`Error`, the eight sentinels), `print.go` (`DisplayQuote`, `Printable`,
`PrintableLines`). `runner/echo.go`: `Quote` stays and calls `DisplayQuote`; `W` stays optional
(review: making it required is a break, so it moves to the last adoption step with the other
removals). `runnertest`: `Reply.Code` read by `Run`
too; `Fake.Setup(stdout, stderr)` returns a `runner.Setup`; `AssertResult(t, res, argv)`.

`charset` (open 7): `IsControl`, `IsInvisible`, `UnsafeChars`, `PathSeparators` and
`CheckValue(field, v string) error`, with U+0085 now a control character (N13: `IsControl`
today leaves it to the whitespace check, execguard.go:194). In M nothing newly fails:
`execguard`'s token check already refuses a NEL as whitespace and `workload` adds U+0085 itself
(workload.go:147). The tools call `execguard.IsControl` in their own checks (A
internal/validate/validate.go; B internal/config/artifactvalues.go, hostpath.go, validate.go);
where such a check allows whitespace, a NEL newly fails once the tool pins the tag. N13 decided
the change; the adoption plan lists each such check (review). `execguard` re-exports each name
(constants and one-line functions) so no tool changes
yet, and gains `CheckHostPath(field, p string) error` (N14; a leading `~` refused, since the
tool expands it) beside `Check`. `confirm`: `NoPromptName = "no-prompt"`.

`internal/clientcore`: `core.go`, `state.go` (the pointer and `sync.Once` helper),
`classify.go`, `capture.go` (bounded tail buffer, secret buffer with zeroing).

Names: about 24 exported (`runner` 14, `charset` 6, `execguard` 1, `confirm` 1, `runnertest` 2).

#### What goes private, and when

Nothing in T1 goes private. `runner.Combined`, `Split` and `Output` go private at adoption (N2),
`runner.Quote` is renamed there, `Echo.W` becomes required there (ruling 12), `execguard.Rules`,
`Approvals`, `Approve`, `ApproveFlag` and the
token and binary checks go there too (E24, open 8).

#### T1 tests

External packages, markers as in R3 to R5: a refusal row is built around `hunter2` and asserts
the message holds neither it nor the whole input, except for names the method echoes.

- `runner/setup_test.go`: `TestSetupCheck` (nil runner, typed-nil `*os.File` stdout and stderr,
  both nil writers accepted); `TestSetupWritersDirect` (an `*os.File` is passed as the same
  value to the fake; a buffer is passed as a buffer).
- `runner/result_test.go`: `TestResultStringMasksEnv` (keys, `***`, no value);
  `TestResultStringStdinIsACount`; `TestResultArgvIsACopy`.
- `runner/error_test.go`: `TestErrorIsKind` (`errors.Is(err, ErrRefused)` and not the others);
  `TestErrorUnwrapKeepsCause` (`context.Canceled`, `*exec.ExitError`);
  `TestErrorExitCodeFeedsChildStatus` (wrapped by `exitcode.ChildExit`);
  `TestErrorTextHasNoStdout`; `TestErrorTextHasNoArgumentValue`; `TestErrorStderrKeptExact` (CRLF,
  control characters and all).
- `runner/print_test.go`: `TestDisplayQuoteIsQuote` (every row of the existing quote table,
  lifted names `TestQuote*` kept in `echo_test.go` and extended); `TestPrintable` and
  `TestPrintableLines` (lifted from `inspect.TestPrintable`, same rows plus newline and tab).
- `runner/echo_test.go`: the existing Echo tests keep their names; `TestEchoWRequired` comes with
  the adoption step that makes `W` required.
- `runnertest/runnertest_test.go`: `TestFakeRunReplyCodeIsExitStatus` (`ExitCode()` is read by
  `exitcode.ChildStatus` on a marked error); `TestFakeSetup`.
- `internal/clientcore/core_test.go`: `TestActWritesBothStreams`; `TestAnswerReturnsStdoutOnly`
  (nothing on the stdout writer, stderr on the stderr writer);
  `TestAnswerEmptyIsNilNotUnansweredOnARealRun`; `TestAnswerUnderEchoIsUnanswered`;
  `TestProbeDropsStdout`; `TestStreamKeepsNoCopy`
  (a large stream, no retained bytes); `TestSecretNeverReachesAWriterResultOrError` (marker in the
  stdout, absent from every writer, the `Result`, the error text and `Error.Stderr`);
  `TestSecretBufferZeroed`; `TestResultOnFailure` (the result comes back with the error);
  `TestExitCodeNeverNegativeAfterRun` (a signalled child is 1; -1 only when the runner never
  started); `TestDurationMeasured` (an injected clock seam, not `time.Now`: `Core` takes a
  `func() time.Time` in its unexported constructor); `TestCancelIsNotSuccess` (wraps
  `ctx.Err()`); `TestStderrTeeBounded` (tail kept at 64 KiB); `TestStderrTeeSkippedForTerminal`
  (a `*os.File` that `terminal.IsTerminal` says is one; the seam is injected); `TestWithCopies`
  (the original is unchanged; the shared pointer is the same); `TestConcurrentCalls` (run with
  `-race` by the owner: `DEV_RACE=1`); `TestClassifyRules` (first matching rule wins; none gives
  a plain error); `TestRunRefusesControlCharacter` and `TestRunRefusesEmptyArgs` (and the fake
  shows no call was made).
- `charset/charset_test.go`, lifted: `TestIsControl*`, `TestIsInvisible`, `TestUnsafeChars`
  from `execguard`, kept by name; new `TestIsControlNEL`, `TestCheckValue` (empty, control,
  invisible, invalid UTF-8, a leading `-` accepted, `~` accepted mid-value),
  `TestCheckValueNoEcho`.
- `execguard/execguard_test.go`: `TestCharsetReexport` (every re-exported name equals its
  `charset` twin); `TestCheckHostPath` (relative, absolute, a Windows drive root, a leading `~`
  refused, a control character refused, no path echoed); `TestIsControlNELChanged`.
- `confirm/prompter_test.go`: `TestNoPromptName`.

Coverage: floor 99.9%. Every new statement is reached by the rows above; a branch no test reaches
is not written.

#### docs/test.md rows (T1)

A section per new package with every test and its source (`new`, or the lifted name and file:
`inspect.TestPrintable`, `execguard.TestIsControl*`); the changed `runner`, `execguard`,
`confirm` and `runnertest` rows; summary counts; the Coverage line after the owner reports the
total.

#### T1 docs

docs/developer.md: the rule edits of "The rule change" (first six rows), the T1 build-table row,
`clientcore` under the package layout with an "add a client method" walkthrough:

1. Write the builder (pure, in the package, taking the client's program and flags) and its
   parser.
2. Add the method to the client in the file of its family; pick the stream class and the `Rule`
   list; wrap the cause with `%w`.
3. Add its row to the package's `client_test.go` with the fake: argv, what it captures, what
   goes to each writer, every `Kind`.
4. Add it to the catalogue table of docs/test.md and, when only a real engine can confirm it, to
   docs/smoke.md.

CLAUDE.md:10-11 as above. README: the `charset` row. docs/consuming.md: nothing.

#### T1 smoke (not yet run)

- [ ] A bare `kubectl apply -f -` through `Act` with `os.Stdout` and `os.Stderr` shows kubectl's
      own output live, in order.
- [ ] `docker compose up -d` through `Act` with a buffer as stderr: the pull progress is piped
      (no bars, as N6 expected) and the compose child still finishes; with `os.Stderr` as a
      terminal the bars are drawn (open 3's reason).
- [ ] `Exec.Run` of a command that exits 3: `Result.ExitCode` is 3; of one killed by `kill -9`:
      1.
- [ ] A command that exits 0 while a grandchild holds stdout open: the call returns after the
      grace period with `ExitCode` 0 (runner.go:143-148).

#### T1 least privilege

T1 runs nothing and reads nothing but what the runner is handed. `Setup` has no field for a
command, so a tool cannot widen what runs; the core never builds a program name, the client
does, from a closed list.

### T1 settled at its go-ahead (2026-12-06)

The T1 text was checked against the shipped code of `runner` (including `echo.go`),
`runner/runnertest`, `execguard`, `confirm`, `containercli/inspect`, `exitcode` and `watch`, and
against A and B by grep. What T1 builds on is there: `exitcode.Exited` is an error with
`ExitCode()`, `Cmd.Check`, `CheckRun` and `CheckAttach` are the shared preconditions, and the fake
records the writers it was handed. Nothing found needs an owner decision (no public name beyond
the plan, no break of A or B, no ruling contradicted); every point below is settled in the build.

1. **The terminal seam (open 13).** `internal/terminal` is T2, so T1's core takes the test of
   "is this writer a live terminal" as a seam, `func(*os.File) bool`, and its default is
   `confirm.IsCharDevice`, the shipped function, moved nowhere. `internal/clientcore` therefore
   imports `confirm` in T1 (the import table gains that row); T2 swaps the default for
   `terminal.IsTerminal` and drops the import. `/dev/null` is a character device, so a stderr
   writer that is the null device is not teed either, which loses nothing.
   `TestStderrTeeSkippedForTerminal` injects the seam and needs no real terminal.
2. **`runner.Error` (M2).** The field is `Code`; the method `ExitCode()` returns it, which is what
   `exitcode.ChildStatus` reads.
3. **`Echo.W` stays optional.** The plan says why (making it required breaks every tool); it is
   required at the last adoption step. No Echo change in T1 except that `Quote` calls
   `DisplayQuote`.
4. **The clock seam is unexported.** `clientcore.New` uses `time.Now`; an unexported constructor
   takes the clock and the terminal seam, and a test-only `export_test.go` hands it to the external
   test package. No clock appears in any public signature.
5. **`execguard.IsControl` keeps its old answer for U+0085 in T1.** The plan has `execguard`
   re-export `IsControl` with the NEL change and a `TestIsControlNELChanged`. That changes the
   behaviour of an exported name that both tools call (`execguard.IsControl` in A's
   `validate.go` and B's `hostpath.go`, `validate.go` and `artifactvalues.go`) and breaks the
   shipped `TestExportedCharset`, which pins U+0085 as not a control character; settled point 1
   says T1 is additive. So `charset.IsControl` has U+0085 (N13) and `execguard.IsControl` stays a
   wrapper that excludes it; the other four names are plain re-exports. `TestIsControlNELChanged`
   becomes `TestIsControlNELStaysUntilAdoption` (execguard says false, charset says true), and the
   adoption step turns the wrapper into a re-export, which is the one-line change N13 listed.
6. **`CheckValue` has one home and is not the argument check.** The plan says `charset` in the
   file list and `execguard.CheckValue` in M20, the rule table and the core text. It is in
   `charset` only (the name count, "execguard 1", agrees); `execguard` gains `CheckHostPath` alone.
   `CheckValue` is N11's bare-value check: valid UTF-8, no control, whitespace or invisible
   character, none of `UnsafeChars`, a leading `~` refused, an empty value refused, a leading `-`
   and an embedded `~` accepted. `Run` and `Output` cannot use it on their arguments, because an
   argument legitimately holds spaces and braces (`--format {{.Name}}`, a JSONPath), so the core's
   argument check (M29) is its own private rule: an empty list and a control character (the
   `charset.IsControl` set) are refused, and nothing else. `charset` has six names as the plan
   counts: `IsControl`, `IsInvisible`, `IsSpace` (N11 asks for the whitespace test to be exported),
   `UnsafeChars`, `PathSeparators`, `CheckValue`.
7. **`CheckHostPath`'s rule.** The plan names the tests only. It follows A and B's shared
   behaviour: valid UTF-8, no control, no invisible character, no whitespace, none of
   `UnsafeChars` except the backslash, a leading `~` refused; an empty path passes (B's rule: the
   mandatory-field check owns it); a colon passes (N14: the renderer decides). No message shows the
   path.
8. **No `TestIsControl*`, `TestIsInvisible` or `TestUnsafeChars` exists in `execguard`.** Its one
   charset test is `TestExportedCharset`, which stays where it is. The three `charset` tests are
   new, their rows taken from it, and test.md says so.
9. **Where three `runner` tests live.** `runner` has no constructor for a `Result` and an `Error`
   cannot know what a command wrote (the core fills both), so `TestResultArgvIsACopy`,
   `TestErrorTextHasNoStdout`, `TestErrorTextHasNoArgumentValue` and `TestErrorStderrKeptExact`
   are tested in `clientcore`, not in `runner`; `runner/error_test.go` has `TestErrorTextForms`
   for the text shapes instead.
10. **The core's call shape.** `Act` and the other classes take only `(ctx, op, Cmd)`, yet the
    `Rule` list and the bounded flag (`ErrTimedOut`) belong to the method. The internal `Cmd`
    gains `Rules []Rule` and `Bounded bool`; the signatures stay as the plan has them. `Classify`
    stays a free function the core calls. The core also gets `Run` and `Output` (the plan's
    `TestRunRefuses...` rows need something to call; clients forward to them): both check the
    arguments (point 6) and then take the `Act` and `Answer` paths.
11. **Never started.** After `Runner.Run` fails the core reads `ExitCode()` through `errors.As`; a
    code at or below 0 becomes 1. An error with no exit status and a context that is done is a
    cancelled run (code 1). Any other error with no exit status means the command never started
    (a missing binary, a refused call, a bad argument): code -1 and `ErrNotStarted`. A context
    already done before the call is `ErrNotStarted` too and the runner is not called. `ErrTimedOut`
    is set only when the `Cmd` is `Bounded`.
12. **`Answer` and an empty stdout.** The core paragraph says both "non-nil when the command ran"
    and "nil when it printed nothing"; the test name (`...EmptyIsNil...`) settles it: nil when
    nothing was printed, else a copy.
13. **Open 4 without a new field.** `Error()` shows the last non-empty line of the cleaned stderr
    only when `Setup.Stderr` is nil. The core does it by wrapping that line into `Error.Err`
    (`cause: line`), cleaned by `PrintableLines` and cut at 512 characters, so `runner.Error`
    keeps the five fields of the plan and `errors.Is` still reaches the cause. A secret call never
    does.
14. **`inspect.Printable` is not touched.** The M24 row says it delegates; the T1 file list does not
    touch `inspect`, and `inspect` imports `runner` first in T6 (import table). `runner.Printable`
    drops `charset.IsControl` and `charset.IsInvisible` runes, which is the set of
    `unicode.IsControl` and category Cf that `inspect.Printable` drops, so T6's delegation
    changes no output.
15. **"First four" and "first six".** The rule-change intro says T1 makes the first four edits;
    the T1 docs line and the owner's brief say the first six. Six are made: CLAUDE.md,
    developer.md "builders and parsers are pure", "no globals", "least privilege", the
    `execguard.Check` paragraph (reworded: `Run` and `Output` check arguments with the core's own
    control-character rule, point 6) and the `runner.Runner` paragraph. The Echo paragraph, the
    podman/systemd/rootless paragraph and the package docs wait for the part that needs them.
16. **`Fake.Run` and `Reply.Code`.** A non-nil `Reply.Err` still wins; `Code` makes an
    `exitcode.Exited` error only when `Err` is nil and `Code` is not 0. Both tools' tests set
    `Code` only on replies used by `Attach` (B `internal/engine/runner_test.go`), so they see no
    change.
17. **Counts.** The plan's "about 24 exported names" counts types, variables, constants and
    functions, not methods: `runner` 14 (`Setup`, `Result`, `Error`, 8 sentinels, `DisplayQuote`,
    `Printable`, `PrintableLines`), `charset` 6, `execguard` 1, `confirm` 1, `runnertest` 2
    (`Fake.Setup`, `AssertResult`).
18. **Echo behind a wrapper (review).** B hands every holder but one a runner wrapped in
    `engine.NoEnv`, so a type switch on `runner.Echo` alone would miss a dry run and `Answer`
    would return an empty answer. The core walks through any `Runner` with an
    `Unwrap() runner.Runner` method (at most 16 steps, so a wrapper that names itself cannot
    hang a call). No exported name is added. At adoption B's `noEnv` and `redirect` gain that
    method, and B's `engine.IsEcho` can go.

## T2: the attach session, the terminal and the `Target` interface

#### Files and names

`internal/terminal`: `terminal.go` (`IsTerminal(*os.File) bool`, the char-device test `confirm`
and `watch` each carry today), `console_windows.go` and `console_other.go` (`EnableVT(*os.File)
func()`, which sets the Windows console mode and returns the restore; a no-op elsewhere),
`interrupt.go` (`CatchInterrupt() func()`, installs a `signal.Notify` sink for `os.Interrupt` so
Ctrl-C reaches the child on the shared terminal and not the tool, and returns the removal).
`watch/vt_windows.go` and `confirm.IsCharDevice` delegate to it (pure refactor; their tests keep
their names; open 13).

`runner`: `AttachOptions{Stdin, TTY bool; In, Out, Err *os.File}`, `LogOptions{Follow, Timestamps,
Previous bool; Tail int; Since time.Duration}` and:

```go
// Target is one container, pod or container-in-pod. containercli and kube bind it.
type Target interface {
	Exec(ctx context.Context, argv ...string) (Result, error)
	ExecOutput(ctx context.Context, stdin []byte, argv ...string) ([]byte, Result, error)
	Attach(o AttachOptions, argv ...string) (Result, error)
	Upload(ctx context.Context, dest string, body []byte, mkdir bool) (Result, error)
	CopyTo(ctx context.Context, local, dest string) (Result, error)
	CopyFrom(ctx context.Context, remote, local string) (Result, error)
	Logs(ctx context.Context, o LogOptions) (Result, error)
}
```

`clientcore`: `Core.Attach(op string, k Cmd, o runner.AttachOptions) (runner.Result, error)`:
checks `o` (a terminal without input is refused, N57; `In`, `Out`, `Err` all set), calls
`terminal.EnableVT`, `CatchInterrupt`, `Runner.Attach`, restores both, builds the `Result` with
the child's code, returns a nil error for a session that ran (ruling 5); only a session that
never ran is an error (`ErrNotStarted`).

Names: about 10.

#### Tests

- `internal/terminal/terminal_test.go`: `TestIsTerminalFile` (a regular file, a pipe, the null
  device, a char device path where one exists; skipped where none does);
  `TestEnableVTReturnsRestore` (Windows file only; other platforms assert the no-op);
  `TestCatchInterruptRestores` (a signal sent to the process during the catcher is swallowed,
  and after the restore the default is back; uses `os/signal`'s `Reset` view through a seam).
- `watch/watch_test.go`, `confirm/prompter_test.go`: lifted tests keep their names and pass with
  the delegation unchanged.
- `internal/clientcore/attach_test.go`: `TestAttachSuccessCarriesCode` (code 7 is `Result.
  ExitCode` 7 and a nil error); `TestAttachRefusesTTYWithoutStdin`;
  `TestAttachRefusesMissingFile`; `TestAttachNeverStartedIsErrNotStarted`;
  `TestAttachRestoresInterruptAndConsole` (both
  seams called in order and restored even on a panic-free error); `TestAttachNoContext` (the
  runner never interrupts: the fake sees no context).
- `runner/target_test.go`: `TestTargetIsImplementedByFakeBoundTypes` is in T6 and T8; here only
  `TestAttachOptionsZero`.

Coverage floor 99.9%; the Windows file is compiled by the Windows gate only, and its statements
are covered by the Windows run the owner makes (the same arrangement as `watch/vt_windows.go`).

#### docs, smoke, least privilege

docs/test.md rows for `internal/terminal`, `clientcore` Attach, the changed `watch` and
`confirm` rows. docs/developer.md: the `Target` paragraph, the attach rule (a session that ran
is a success whose code the tool returns; only the tool chooses `exitcode.ChildExit`).

- [ ] Attach `docker exec -it`, `podman exec -it` and `kubectl exec -it` to a shell on Linux; type
      Ctrl-C inside: the shell sees it, the tool does not exit; `exit 5` returns `Result.
      ExitCode` 5.
- [ ] The same on Windows Terminal and `cmd.exe`: colours and line editing work (console mode
      set), and the mode is back after the session.
- [ ] A session whose terminal is closed under it ends with a code, not a hang.

Least privilege: Attach installs a signal sink and sets a console mode for the call and
restores both; it escalates nothing.

### T2 settled at its go-ahead (2026-12-06)

Checked against the shipped code (`watch`, `confirm`, `runner`, `internal/clientcore` after T1)
and both tools' attach paths (A `cmd/solmq-conn-util/shell.go` and `vt_windows.go`, B
`internal/engine/runner.go`). Where these points differ from the T2 text above, they win.

1. `EnableVT` returns `(on bool, restore func())`. `watch.CanRedraw` needs the yes or no (it
   appends when escape processing cannot be turned on), and A's `enableVirtualTerminal` leaves
   the mode on and restores nothing. `on` is always true off Windows; `restore` puts back the
   mode it found and does nothing when nothing changed. `watch`'s `vt_other.go` and
   `vt_windows.go` become one `enableVT` in `watch.go` that returns `on` and never restores, as
   today; `TestEnableVTOnAConsole` stays in `watch/vt_windows_test.go` unchanged.
   `Core.Attach` restores after the session.
2. Ruled 2026-12-06: "stderr must be captured properly to support 2>". The core keeps the
   stderr tail whenever stderr is not the operator's terminal, so every `2>` redirect (a file, a
   pipe, `/dev/null`, cron's `>/dev/null 2>&1`) keeps it and a `Rule` still matches a refusal.
   T1's char-device test keeps nothing under `2>/dev/null`, and from T7 on a refused
   convenience step there would be a plain failure that blocks instead of warning. So there are
   two tests:
   - `terminal.IsCharDevice(*os.File) bool` is today's test and is true for the null device.
     `confirm.IsCharDevice` and `watch.CanRedraw` delegate to it and behave as today
     (`TestCanRedraw` relies on the null device being one).
   - `terminal.IsTerminal(*os.File) bool` is the core's stderr seam. On Linux the `TCGETS`
     ioctl succeeds (`syscall.Syscall(syscall.SYS_IOCTL, fd, syscall.TCGETS, &termios)`), in
     `isterm_linux.go`. On Windows `GetConsoleMode` succeeds, in `console_windows.go`. Elsewhere
     (darwin, which B ships) it is a character device that is not the null device (`os.SameFile`
     against `os.DevNull`), in `isterm_other.go` (`!linux && !windows`): a raw ioctl through
     `syscall.Syscall` is deprecated on darwin, and `golang.org/x/sys` would be the module's
     first dependency. Only a redirect to another non-terminal device (`/dev/zero`) is missed
     there.
   - Tests: `TestIsTerminalFile` (a regular file, a pipe and the null device are not terminals
     on every platform; on Linux `/dev/zero` is not and a pty master opened from `/dev/ptmx` is,
     skipped where it cannot be opened). `internal/clientcore`:
     `TestStderrRedirectedToNullIsKept` builds the Core with `New` (the real seam) and
     `Setup.Stderr` set to the opened null device; a failing run's stderr reaches `Error.Stderr`
     and a `Rule` sets the kind.
   - `New`'s doc and docs/developer.md (the terminal test is `confirm.IsCharDevice` until T2)
     name `terminal.IsTerminal`. `isterm_other.go` is compiled only off Linux and Windows, so
     no gate here builds it; before the tag the owner runs `GOOS=darwin go vet
     ./internal/terminal/` once (a docs/smoke.md row), and B's darwin build compiles it at
     adoption.
3. `CatchInterrupt` lifts A's `ignoreInterruptWhileAttached` (shell.go) with its comment:
   `signal.Notify` on a buffered channel nobody reads, never `signal.Ignore`, because `SIG_IGN`
   is inherited across exec and the shell in the container could then not be interrupted. B's
   `Interactive` catches nothing and gains it at adoption. The test goes through two seams
   (notify and stop): `TestCatchInterruptRestores` checks that notify got `os.Interrupt` on a
   buffered channel and that the restore stops that same channel. The drafted test cannot
   work: once restored, a signal sent to the test process kills it, and `os/signal` cannot
   report the disposition. The real check is the first smoke row.
4. `Core.Attach` calls `EnableVT` on `o.Out` only when `o.TTY`, as A does only for its attached
   shell; a session without a terminal writes nothing the tool draws.
5. `Core.Attach` checks `o` (a TTY without `Stdin` is refused, N57) and `runner.CheckAttach`
   (all three files set, `Cmd.Stdin` nil, the command well formed) before it touches anything,
   so a refused session changes neither the console nor the signal sink. Under `Echo` (the
   `echoes` walk) nothing runs, so neither seam is called; `Echo.Attach` prints the command and
   reports 0.
6. The `Result`: `Argv` and `EnvKeys` as for every call, `Stdin` -1 (the session reads the
   terminal), `ExitCode` the child's code, `Duration` measured. A non-zero code comes with a nil
   error (ruling 5); an error from `Runner.Attach` is `ErrNotStarted` with `Code` -1.
7. Dropped as ceremony: `TestAttachNoContext` (`Runner.Attach` takes no context, so no test can
   observe one) and `TestAttachOptionsZero` (a zero struct). `runner/target.go` holds only
   types, so it has no statements to cover and no test of its own in T2.
8. `TestIsTerminalFile`: a regular file and a pipe are neither; the null device is a character
   device and not a terminal. A real console is checked by the smoke rows.
9. Names: `terminal.IsCharDevice`, `IsTerminal`, `EnableVT`, `CatchInterrupt`;
   `runner.AttachOptions`, `LogOptions`, `Target`; `Core.Attach`. docs/test.md's coverage note
   names `internal/terminal/console_windows.go` in place of `watch/vt_windows.go`. Coverage
   floor 99.9%, the T1 total.

## T3: `systemd.Client`

Twelve operations (catalogue 2.4), none new except `LoadState`, `Show`, `Linger`. Config:

```go
type Config struct { User bool; Env []string } // Env = rootless.Session.Env(), as []string
func New(s runner.Setup, c Config) (*Client, error) // Setup.Check, each Env entry KEY=VALUE
func (c *Client) With(stdout, stderr io.Writer) *Client

func (c *Client) DaemonReload(ctx) (runner.Result, error)                  // ACT
func (c *Client) Start(ctx, unit string) (runner.Result, error)            // ACT; Stop, Restart
func (c *Client) State(ctx, unit string) (UnitState, runner.Result, error) // ANS
func (c *Client) LoadState(ctx, unit string) (string, runner.Result, error)
func (c *Client) NRestarts(ctx, unit string) (int, runner.Result, error)
func (c *Client) Show(ctx, unit string, o ShowOptions, props ...string) (map[string]string,
	runner.Result, error)
func (c *Client) Linger(ctx, uid int) (string, runner.Result, error)
func (c *Client) EnableLinger(ctx) (runner.Result, error)
func (c *Client) Run(ctx, args []string, o RunOptions) (runner.Result, error)
func (c *Client) Output(ctx, args []string, o RunOptions) ([]byte, runner.Result, error)

type UnitState string // "active", "reloading", "inactive", "failed", "activating", ...
func (s UnitState) Active() bool  // active or reloading
func (s UnitState) Stopped() bool // inactive or failed; "unknown" is NOT stopped (ruling 13)
type ShowOptions struct{ System bool } // System drops --user
type RunOptions struct{ Stdin []byte }
func ValidUnit(unit string) error // M26: no leading '-', no control, no whitespace, <= 255
func ValidProperty(p string) error // [A-Za-z0-9]+
```

`State`: `systemctl is-active` exits non-zero for every state but active, so the method reads
stdout and ignores the exit code on purpose (docs/developer.md:370-377); it returns `ErrUnanswered`
when nothing was printed, never a state word (ruling 13). `LoadState` and `NRestarts` are wrappers
over `Show`, so `systemctl show <unit> --property=NRestarts --value` has one builder.
`EnableLinger` names no user (the doc says why), `Linger` says on `ErrUnanswered` that the host
needs logind.

Builders and parsers: `Systemctl`, `DaemonReload`, `Start`, `Stop`, `Restart`, `IsActive`,
`State`, `NRestarts`, `ParseNRestarts`, `ShowLinger`, `EnableLinger`, `ParseLinger` go private at
the last adoption step; `Active` and `Stopped` become the methods of `UnitState` there (the old
functions would keep "unknown" as stopped, so adoption must move each caller, not alias).

Files: `systemd/client.go`, `state.go`, `show.go`, `linger.go`, `grammar.go`.

#### Tests (`systemd/client_test.go`, `state_test.go`, ...)

- `TestNewChecksEnv` (a non-KEY=VALUE entry is refused without printing it); `TestNewNilRunner`.
- `TestDaemonReloadUserAndSystem`, `TestStartStopRestartArgv` (`--user` placement, unit last),
  `TestStartRefusesBadUnit` (a leading `-`, a control character, whitespace: no command runs).
- `TestStateReadsStdoutIgnoresExit` (exit 3 with `inactive` is `Stopped`, nil error);
  `TestStateEmptyIsUnanswered` (never a state word); `TestStateUnknownIsNotStopped`;
  `TestUnitStateActive` (active, reloading true, activating false); lifted names
  `TestSystemctlNRestarts` (A, internal/runner/runner_test.go:1624) kept.
- `TestNRestartsParses` (`3\n`; empty and `abc` are `ErrUnanswered`, replacing the `known` bool);
  `TestLoadStateWrapsShow`; `TestShowDecodesProperties` (`K=V` lines, a value holding `=`);
  `TestShowSystemDropsUser`; `TestShowEmptyManagerUnit` (unit "" is `--property=Version`);
  `TestShowNothingPrintedIsUnanswered`; `TestShowRefusesBadProperty`.
- `TestLingerReadsYesNo`; `TestLingerNegativeUIDRefused`;
  `TestLingerUnansweredCarriesLogindHint`; `TestEnableLingerArgv`; `TestEnableLingerFailure` (kind
  plain failure, the cause kept).
- `TestSessionEnvOnEveryCommand` (each fake call carries the Env); `TestRunOutput` (args after
  the program and `--user`, control character refused).
- `TestNeverEscalates` (no argv starts with `sudo`, `doas` and the rest of execguard's 22: the
  program is `systemctl` or `loginctl` in every row).
- `TestErrorsNameOpAndNoValue`.

A's `TestEnsureLinger` (internal/runner/runner_test.go:463) is not lifted: the sequence it tests
stays in the tool; only the two methods it calls move.

#### docs/test.md, smoke, docs

Rows for the `systemd` client files. docs/developer.md: the `systemd` client rule (State reads
stdout alone; "unknown" is not stopped; `Show` has `System`), package doc edit.

- [ ] `State` on a real unit in each state (active, inactive, failed, activating) and on a unit
      that does not exist: the word is returned (todo item 9; systemd source exit codes 5, 3, 4
      are not run on a host); `Stop` of an unloaded unit exits 5 (from systemd's source, not run
      on a host): the row records the code and the stderr phrase before `NotFound` is mapped.
- [ ] `Show` of `Version` with `System` true works for a user without privileges, and
      `user@<uid>.service` limits are read (B limits.go:182-190).
- [ ] `Linger` and `EnableLinger` on a host without logind: `Unanswered` carries the hint, no
      escalation attempted.
- [ ] `NRestarts` on a unit that has restarted twice: 2.

Least privilege: `EnableLinger` may be refused by polkit; it returns a plain failure and the
tool warns (convenience); `Show` with `System` reads the system manager as the caller, never as
root; no `--machine` or `sudo`.

### T3 settled at its go-ahead (2026-12-07)

Approved by the owner 2026-12-07 with point 3 ruled as written there.

Checked against the shipped code (`systemd/systemd.go`, `rootless.Session.Env`,
`internal/clientcore` after T2) and the tools' call sites (A `internal/runner/runner.go`
`ProbeLinger`, `EnsureLinger`, the is-active read and `NRestarts`; B
`internal/container/manager.go` `serviceState` and `deletePodman`, `inspect.go`, `rootless.go`
`ensureLinger`, `limits.go` `checkUserManagerLimits`). Where these points differ from the T3
text above, they win.

1. The core cannot read `is-active` as it stands: `Answer` returns nil stdout on any non-zero
   exit (T1), and `is-active` exits non-zero for every state but active. T3 adds
   `clientcore.Cmd.AnyExit bool`, read by `Answer` only: when the command ran and exited
   non-zero, `Answer` returns its stdout and the `*runner.Error` (code, stderr tail, kind from
   `Rules`) together, and the method decides. A command that never started, `Echo`
   (`ErrUnanswered`) and the other classes are unchanged; `Secret` never returns bytes on a
   failure. Test `TestAnswerAnyExitKeepsStdout` in `internal/clientcore` (exit 3 with stdout:
   the bytes and an error of code 3; exit 3 with nothing: nil and the error; exit 0: as
   before; not started: nil; `Secret` with the field: nil and the buffer wiped). The core
   paragraph of docs/developer.md names it.
2. `State` sets `AnyExit`. Printed stdout is the `UnitState` (trimmed) with a nil error,
   whatever the exit code; nothing printed is `ErrUnanswered` keeping the code, the stderr and
   the cause, never a state word. `Result.ExitCode` carries the code either way.
3. "unknown" is stopped (owner's ruling at the go-ahead, 2026-12-07). Ruling 13 (design note
   2026-11-15, point 13) says an empty answer is not read as "unknown"; the shipped `State`
   already marks an empty answer as no answer. The catalogue (N46) went further and took the
   word "unknown" out of `Stopped`; that reading is not taken. Older systemd prints "unknown"
   for a unit it does not have (newer prints "inactive"; not verified on a host, smoke row 1
   records it), and B's `deletePodman` treats it as stopped on purpose ("systemd saying it has
   no such unit, which is equally safe to remove"). `UnitState.Stopped` is inactive, failed or
   unknown, the same set as the shipped `systemd.Stopped`; an empty answer stays
   `ErrUnanswered` and is never a `UnitState`. This replaces, in the T3 text above: the
   `Stopped` comment (it reads "inactive, failed or unknown; an empty answer is never a state
   (ruling 13)"); `TestStateUnknownIsNotStopped`, which becomes `TestStateUnknownIsStopped`
   (stdout `unknown` with exit 4 is `Stopped`, not `Active`, nil error); the docs/developer.md
   rule, which says an empty answer is unanswered and "unknown" is stopped; and the adoption
   note, since the old functions and the methods now agree on every word.
4. `Show` is `systemctl [--user] show <unit> -p <prop>...` without `--value`, as B's limits
   read is, and decodes `K=V` lines at the first `=`. At least one property is required, each
   held to `ValidProperty`. Unit "" reads the manager (`show -p Version`); any other unit is
   held to `ValidUnit`. `System` drops `--user`. Nothing printed is `ErrUnanswered`.
5. `LoadState` and `NRestarts` are `Show` wrappers. `NRestarts` asks for `LoadState` and
   `NRestarts` in one call and is `ErrUnanswered` when `LoadState` is not `loaded` or the count is
   empty, negative or not a number, so A's fallback to the engine's count keeps working whatever
   systemd prints for a unit it does not have (not verified on a host; smoke row 4 also records
   that answer). `LoadState` returns the word, `ErrUnanswered` when empty. The lifted name
   `TestSystemctlNRestarts` keeps its name with rows for the new argv; the shipped `NRestarts`
   builder and `ParseNRestarts` are unchanged.
6. Two programs and two managers: the client holds three cores, each from its own
   `clientcore.New` with `Config.Env`: `systemctl` with `--user` when `Config.User`,
   `systemctl` with no flag (for `ShowOptions.System`, and the only one when `Config.User` is
   false), and `loginctl`. The client caches nothing, so the cores need no shared `State` and
   `clientcore` gains no API for it. `With` copies all three.
7. `Linger`: a negative uid is refused before anything runs (`ErrNotStarted`). A read that ran
   and failed, and an empty answer, are `ErrUnanswered` keeping the code, the stderr and the
   cause; a `loginctl` that is missing stays `ErrNotStarted`. Both texts carry the hint both
   tools print today: rootless quadlet units need logind, so run on a systemd host in the user's
   own login session. A word other than yes or no comes back as it is; the tool decides.
8. `EnableLinger` names no user. A refusal (polkit) is a plain failure with the cause and the
   stderr kept; the tool warns and prints the administrator's form, as both do today. M prints
   nothing.
9. Settled point 1: each shipped builder and parser gains a "replaced by `Client.X`" line;
   `Active` and `Stopped` name the `UnitState` methods. Coverage floor 99.9%, the T2 total.

## T4: `podman.Client`

Nine operations. Config `{Env []string}`; the program is `podman` (local only, E24); Env entries
KEY=VALUE are the session environment on every command (N38); the version is read once on the
first use of `CreateSecret` or `SecretMatches`, through a `sync.Once` on the shared pointer;
an unanswered read counts as below 4.7 (a degrade, the replace path then uses remove-then-create).

```go
func New(s runner.Setup, c Config) (*Client, error)
func (c *Client) CreateSecret(ctx, name string, value []byte,
	id workload.Identity) (runner.Result, error)
func (c *Client) RemoveSecrets(ctx, names ...string) (runner.Result, error) // none given: no-op
func (c *Client) SecretMatches(ctx, name string, value []byte) (bool, runner.Result, error)
func (c *Client) SecretLabels(ctx) (map[string]Labels, runner.Result, error)
func (c *Client) SecretIDs(ctx, names ...string) (map[string]string, runner.Result, error)
func (c *Client) IDMap(ctx) (IDMaps, runner.Result, error)
func (c *Client) Unshare(ctx, argv ...string) (runner.Result, error)
func (c *Client) Run(...) / Output(...)
type IDMaps struct{ UID, GID string }  // "0:1 1:65536 " as podman prints them
type Labels map[string]string          // as read back; the pure compare is Owned(l, id)
func Owned(l Labels, id workload.Identity) bool // product and instance equal (gdu 16)
```

`CreateSecret`: at 4.7 or later, `secret create --replace --label k=v ... <name> -` once; below,
`secret rm --ignore <name>` then `secret create ...`; a failed create after the remove leaves the
secret gone until the next deploy and the error says so; the value is on stdin only, as a non-nil
copy, never in `Result` (the `Result` of the last command shows `<<< (N bytes on stdin)`). Labels
are `id.Labels()` checked with `CheckLabelKey` and `CheckLabelValue` for `SinkQuadlet` (open 12),
because a label goes on argv, which any local user can read: no secret-derived value is ever
written as a label (docs/developer.md:~430). `name` is `ValidName` (the engine grammar) plus the
store-name rule. `SecretMatches` returns (false, result, nil) for absent, unreadable, different
and below 4.7, class SEC, so the stored value reaches no writer, `Result` or error; it asks
`secret inspect --showsecret --format {{.SecretData}} <name>` only at 4.7 or later.

`SecretLabels`: `secret ls --format {{.Name}}` then one `secret inspect --format` for all names
(`ls` cannot filter on a label); `ErrPartial` when `inspect` exits non-zero because a name vanished
between the two commands, with the names it did return. `SecretIDs`: `secret inspect --format
<name,ID> <names...>`; `ErrNotFound` for a missing name (counts as changed), `ErrPartial` for
several. `IDMap`: one `podman info` call with the two templates (N42); an empty answer is an
answer (rootful reports none); rootless callers only (the tool's condition). `Unshare`: `podman
unshare <argv...>`, a non-zero exit is a plain failure with its code (B reads any error as "not
writable").

Builders and parsers: `Version`, `SupportsReplace`, `CreateSecret`, `SecretData`,
`SecretMatches`, `RemoveSecrets`, `IDMap` go private at the last adoption step; the `ok` bool of
`RemoveSecrets` and the `gid bool` of `IDMap` go there. `QuadletDir`, `SystemQuadletDir` stay
(N48). `Version` leaves the public catalogue for good (ruling 13), so a tool must stop calling
it; both tools call it (A runner.go:480 region, B manager.go:627-631), which is why it cannot
go private before adoption.

Files: `podman/client.go`, `secret.go`, `labels.go`, `idmap.go`, `version.go` (the once).

#### Tests

- `client_test.go`: `TestNewChecksEnv`; `TestEnvOnEveryCommand`; `TestRunOutputProgram`.
- `secret_test.go`, lifted names from A's `internal/runner/runner_test.go` and B's
  `internal/container/manager_test.go`, kept:
  `TestPodmanSecretCreateRemovesThenCreatesValueOnStdin` (:794),
  `TestPodmanSecretCreateReplacesInOneCall` (:829),
  `TestPodmanSecretCreateSkipsCreateWhenRmFails` (:871),
  `TestPodmanSecretCreateReportsCreateFailure` (:885),
  `TestPodmanSecretRemoveBatchesNames` (:909), `TestPodmanSecretRemoveNoNamesIsNoop` (:924),
  `TestPodmanSecretRemoveReportsFailure` (:948); `TestPodmanSecretCreateRejectsUnsafeCommand`
  and `...RemoveRejectsUnsafeCommand` are NOT lifted (the unsafe command no longer reaches M:
  E24). New: `TestCreateSecretVersionReadOnce` (two creates, one `version` call; `With` shares
  the cache); `TestCreateSecretUnansweredVersionFallsBack`; `TestCreateSecretLabelsAreIdentity`
  (five and three labels, order); `TestCreateSecretRefusesBadLabelValue` (no command runs);
  `TestCreateSecretValueNeverOnArgv` (marker absent from every argv and from `Result.String`);
  `TestCreateSecretFailureMessageSaysSecretGone`; `TestSecretMatchesSame` (stdout `v\n`);
  `TestSecretMatchesDifferentAbsentBelow47IsFalseNilError`; `TestSecretMatchesValueNeverLeaks`
  (SEC: marker in the stored value absent from writers, result, error);
  `TestSecretMatchesBelow47RunsNothing`.
- `labels_test.go`: `TestSecretLabelsDecodes`; `TestSecretLabelsPartial` (inspect exits 1:
  `ErrPartial`, the rows read so far); `TestOwned` (product and instance compare, a third-party
  secret is not owned); `TestSecretIDs`.
- `idmap_test.go`: lifted `TestPodmanIDMap` (A :512) kept; `TestIDMapEmptyIsAnAnswer`;
  `TestIDMapUnanswered`.
- `unshare_test.go`: `TestUnshareArgv`; `TestUnshareExitCodeInResult`; `TestUnshareRefusesEmpty`.
- `TestNeverEscalates`; `TestErrorsNameOpAndNoValue`.

#### docs, smoke, least privilege

docs/test.md rows; docs/developer.md: the `podman` client paragraph and the secrets bullet
rewritten ("the client picks replace or remove-then-create").

- [ ] 4.7 and a pre-4.7 host: `CreateSecret` twice leaves one secret with the labels; a `secret
      ls` shows UPDATED.
- [ ] `SecretMatches` after `CreateSecret` is true; after changing the value false; on 4.6 false
      with no `--showsecret` run (no error on stderr).
- [ ] `SecretLabels` and `Owned` against a secret created by hand with no labels.
- [ ] `IDMap` one-call template on podman (N42), rootless and rootful; the output matches `podman
      info` by hand.
- [ ] `Unshare` `test -w` on a bind source owned by a mapped uid.
- [ ] A remote podman machine (macOS or Windows): `CreateSecret` works, the quadlet path does
      not apply.

Least privilege: rootless by default (the tool passes the rule); no `sudo`; a failed version read
degrades to the remove-first path; `SecretMatches` never reads a value it was not asked to
compare; the secret value is never a label.

### T4 settled at its go-ahead (2026-12-07)

Approved by the owner 2026-12-08 as written.

Checked against the shipped code (`podman/podman.go`, `containerart/workload` labels and names,
`internal/clientcore` after T3, `rootless.CheckIDMap`) and the tools' call sites (A
`internal/runner/runner.go` `PodmanVersion`, `PodmanSecretCreate`, `PodmanSecretRemove`,
`PodmanSecretMatches`, `PodmanIDMap`; B `internal/container/manager.go` `storedMatches`,
`writePodmanSecrets`, `secretReplace`, the `unshare` calls, `rootless.go` id mappings). Where
these points differ from the T4 text above, they win.

1. Labels: `CheckLabelKey` cannot be the check, because every identity key starts with a
   prefix it reserves for M (`app.kubernetes.io/managed-by`, `services.solace.com/`,
   `deploy.solace.com/`), so it would refuse all five. `CreateSecret` runs
   `id.Check(workload.SinkQuadlet)` instead (open 12: Tool and Instance required, every value
   held to the label-value grammar), then writes `id.Labels()` in that order as
   `--label key=value`, three to five of them. A refused identity runs nothing. Both tools
   document podman 4.5 as their floor; that `secret create --label` exists there is not verified
   on a host (smoke row 1 adds a 4.5 host).
2. Secret names: `podman` does not import `containercli` (the imports table), so the engine
   grammar comes from `workload`, which gains `CheckSecretName(sink Sink, name string)
   *FieldError`, the exported form of the rule quadlet `Secret=` lines already pass
   (`checkObjectName`: at most 253 letters, digits, '.', '_' and '-', starting with a letter or
   digit). Every name `CreateSecret`, `RemoveSecrets`, `SecretMatches` and `SecretIDs` take is
   held to it for `SinkQuadlet`, so the client creates only names a unit can mount; a refusal is
   `ErrNotStarted`, runs nothing and does not show the name. Deriving the store name (container
   name plus suffix) is not in T4: M has no helper for it yet, and the tools pass the names they
   derive today.
3. The version cache: `clientcore.State` hands out a `sync.Once` but has nowhere to keep the
   answer, so the `Client` holds a pointer to its own small cache (the once and the replace
   bool), made in `New` and shared by `With`; `clientcore` is unchanged. The read is `Answer` on
   `version --format {{.Client.Version}}` (op `podman version`), passed to `SupportsReplace`. Any
   error (`Echo`'s `ErrUnanswered`, a failure, a program that never started, a cancel) counts as
   below 4.7, stays cached for the client's life and is not reported, as both tools degrade
   today. Under `Echo` the preview shows the version line, then `secret rm` and `secret create`
   (B's preview today shows no version line).
4. `CreateSecret` (op `podman secret create`, the rm step `podman secret rm`): class ACT; `Stdin`
   is a non-nil copy of the value, also for a nil or empty value. A failed rm runs no create and
   the error names the rm step; a failed create after the rm keeps the kind, code and stderr and
   says the secret stays gone until the next deploy. The `Result` is the last command run.
5. `SecretMatches` (op `podman secret inspect`): class SEC, version read first. Below 4.7 it runs
   nothing and returns false, the not-run `Result` (`Stdin` and `ExitCode` -1) and nil. Every
   outcome of a run (absent, failed, never started, cancelled) is false with the `Result` and nil;
   only a bad name is an error. The compare is on bytes (the stored value plus one newline), with
   no string copy of the stored value, and the returned slice is cleared afterwards. stderr goes
   to the writer, as B has it; A drops it, and a tool that wants that passes `With(stdout, nil)`.
   A's `TestPodmanSecretMatches` (internal/runner/runner_test.go:2520) is lifted under its name:
   equal despite a stderr warning, the argv, different, no trailing newline, an extra newline, a
   failed probe, nothing printed, an empty name runs nothing.
6. `RemoveSecrets` with no names returns nil and the not-run `Result`, not a zero `Result`, whose
   `ExitCode` 0 would say a command ran.
7. `SecretLabels` and `SecretIDs` decide from what was printed, held against the names listed
   or asked, never from stderr alone: the core keeps no stderr when it goes to a terminal. Both
   `inspect` calls set `AnyExit`, so the rows printed before a non-zero exit are read. The
   templates separate fields with a space (no name can hold one), so no tab or newline goes on
   argv.
   - `SecretLabels`: `secret ls --format {{.Name}}`. No secrets is an empty map, the ls
     `Result` and nil, and no inspect runs. Each listed name is held to `CheckSecretName` before
     it goes back on argv; one that fails is left out and makes the answer `ErrPartial`. Then
     `secret inspect --format {{.Spec.Name}} {{json .Spec.Labels}} <names...>` (the template one
     argument), decoded per line at the first space; `null` is empty `Labels`. Fewer rows than
     names (one vanished between the two commands) is `ErrPartial` with the rows read; no row at
     all from a failed inspect is a plain failure keeping the code and stderr.
   - `SecretIDs`: one `secret inspect --format {{.Spec.Name}} {{.ID}} <names...>`. Every name
     found is the map and nil. Some missing is `ErrPartial` with the ones found, the message
     naming the missing. None found with a non-zero exit is `ErrNotFound` when the kept stderr
     carries podman's "no such secret" (a `Rule`), otherwise a plain failure. A caller counts any
     error as changed (gdu 10).
8. `IDMap` (op `podman info`): one call, `info --format <UIDMap range>|<GIDMap range>`, the
   two templates of the shipped builder joined by `|` (the map text is digits, ':' and spaces),
   so no newline goes on argv. The answer is split at the one `|` after dropping the final
   newline; `IDMaps` keeps each half as printed, trailing space included, and empty halves are an
   answer (rootful). A failed read is `ErrUnanswered` keeping the code, stderr and cause (both
   tools stop with "cannot read the range"), a program that never started stays
   `ErrNotStarted`, and a cancel passes through, as T3's reads do; output without exactly one `|`
   is `ErrUnanswered`. Smoke row 4 also checks the joined template on podman.
9. `Unshare` (op `podman unshare`), `Run` and `Output`: arguments through `CheckArgs`, class ACT
   (`Output` ANS). The ops of `Run` and `Output` are `podman (Run)` and `podman (Output)`, not
   `podman run`, which would name podman's own subcommand.
10. `Owned(l, id)`: `l["services.solace.com/product"] == id.Tool` and
    `l["deploy.solace.com/instance"] == id.Instance`; an identity with an empty Tool or Instance,
    and nil `Labels`, own nothing.
11. Each shipped builder and parser gains a "Replaced by `Client.X`" line (settled point 1);
    the package doc says the client runs `podman` by its fixed name and the builders stay until
    the last adoption step. The lifted A names in the test list all exist at the lines given.
    Smoke rows add: a 4.5 host for `--label` and `rm --ignore` (row 1); whether `secret ls
    --format {{.Name}}` prints a header, and what `secret inspect` prints before failing on a
    missing name (row 3). Coverage floor 99.9%, the T3 total.

## T5 to T9 (less detail, see "Order of parts")

### T5: `rootless.Host` and the pure refusals (ruling 7, catalogue 5)

Files: `rootless/host.go` (`Host{ReadFile, Stat, Getenv, LookupID}`, `OSHost()`, `SubIDs`,
`RuntimeDir`, `AccountName`, `HardLimit`), `refusal.go` (`SubIDRefusal`, `CheckIDMap(maps,
uid, gid) *IDMapError`, `LingerFix(user)`, `IDMapError`), and `UserSession(euid, h Host)`.
Reads: `/etc/subuid`, `/etc/subgid`, `/proc/self/limits`, a `stat` of the runtime directory,
`os/user`. No `sh`, `test`, `cat` or `id` child (N40, N44). `NextFreeRange` and `SubIDFix` go
private (N41), `ProcLimits` goes (N44), `HardLimit` becomes a `Host` method; the old forms stay
until adoption. Unchanged and pure: `Decide`, `Session.Env`, `Session.String`, `CheckLinger`,
`ParseLimit`, `LimitText`, `CheckCore`.

Tests: lifted and kept by name from B `internal/container/rootless_test.go`:
`TestCheckIDMappingRefusesAnUnmappedRunUser`, `TestCheckIDMappingPassesGidZeroWithAnEmptyGIDMap`,
`TestCheckIDMappingSkipsNamedRunUser`, `TestCheckIDMappingRefusesWhenNothingIsAllocated`,
`TestSuggestSubIDRangeAvoidsExistingAllocations`, `TestSuggestSubIDRangeSaysWhenItIsGuessing`,
`TestIDMappingErrProposesTheNextFreeBlock`, `TestCheckLingerRefusesWhenDisabled`. New:
`TestHostSubIDsUnreadableSetsReadableFalse`, `TestHostRuntimeDirMissingIsNotAnError`,
`TestHostRuntimeDirStatErrorReturned`, `TestAccountNameFallsBackToNumber` (N40),
`TestHostHardLimitReadsProcSelfLimits`, `TestUserSessionNoNeedToRepairOnNegativeEuid`,
`TestSubIDRefusalRangeSizedFromLargerOfUIDAndGID` (N41), `TestCheckIDMapErrorType`,
`TestLingerFixNamesTheAccount`, `TestHostNeverTouchesTheMachine` (every test host is injected).
Smoke: a number in the linger fix line on a host whose account is not in /etc/passwd (N40, X15);
`/proc/self/limits` on a container host; `user@<uid>.service` runtime dir missing after `su`.
Least privilege: reads only what the invoking user can read; an unreadable file is a fact
(`readable=false`), never a failure that blocks.

#### T5 settled at its go-ahead (2026-12-09)

Approved 2026-12-09, with point 8 ruled b. Points 4, 6, 7, 11 and 12 carry what that ruling
changes.

Checked against the shipped code (`rootless/rootless.go`, `podman.IDMaps` after T4) and the
tools' call sites (A `cmd/solmq-conn-util/rootless.go` `checkSubIDs`, `subIDRefusal`,
`runas.go` `currentUserName`, `internal/runner/runner.go` `ResolveQuadletScope`, `statIsDir`,
`EnsureLinger`; B `internal/container/rootless.go` `ensureUserSession`, `checkIDMapping`,
`idMappingErr`, `suggestSubIDRange`, `hostUserName`, `ensureLinger`, `limits.go`
`sessionCoreLimit`). Where these points differ from the T5 text above, they win.

1. Names: `UserSession` and `CheckIDMap` are shipped with other signatures, and the old forms
   stay until adoption, so the T5 text's names cannot be built beside them. The new forms are the
   method `Host.UserSession(euid int) (Session, error)` and the function
   `CheckIDMaps(maps podman.IDMaps, uid, gid int) *IDMapError`. Both names stay for good; the
   old `UserSession(euid, getenv, isDir)` and `CheckIDMap(out, file, id, key, value)` go at the
   last adoption step. `Host.HardLimit(name)` is a method, so it stands beside the old
   `HardLimit(procLimits, name)` function. One private core serves the old and the new form of
   each, so their words cannot differ.
2. `Host` gains a fifth field, `Linux bool`, for N39: the session repair applies on Linux with a
   real uid only, and `OSHost` sets it from `runtime.GOOS`. `Host.UserSession` returns the empty
   `Session` and nil when `Linux` is false or euid is negative, and reads nothing. A field, not
   a build tag, so the off-Linux branch is tested on any machine. Every field is required;
   `OSHost` fills all five and a test host fills what its test reads. There is no nil guard.
3. `Host.SubIDs() SubIDs`, with `type SubIDs struct { Subuid, Subgid string; Readable bool }`,
   in place of three results, so the value goes straight into `SubIDRefusal`. It keeps what
   was read when one file fails and sets `Readable` false, as A does (B drops both files'
   text today). A missing file counts as unreadable, as in both tools.
4. `SubIDRefusal(cause error, login Login, uid, gid int, ids SubIDs) error` is pure; uid and gid
   are the container's run-as ids, and `login` (point 8) is the account on the host. It returns
   cause, a period, a newline, then the fix, and wraps cause, so `errors.As` still finds the
   `*IDMapError`. The range starts past every range in both files, at 100000 or above, and
   holds max(65536, max(uid, gid)+1) ids (N41), so one command fixes both maps. With
   `Readable` false the line carries the "check this does not overlap" note. The tool appends
   only its own alternative.
5. `CheckIDMaps` checks the uid against `maps.UID`, then the gid against `maps.GID`, and returns
   the first that fails. Id 0 always passes. `IDMapError` has `File` ("subuid" or "subgid"),
   `ID` and `Ranges` (empty when the user has no allocation), so B words its report row from the
   fields. Its text names no config key: the tool puts its own key in front. The doc says to
   compare the result with nil before it is assigned to an `error`.
6. `Host.AccountName(uid int) string`: `LookupID`, then the uid in decimal when the lookup fails
   or the name is empty, as A's `currentUserName` does (N40). `LookupID` under `CGO_ENABLED=0`
   reads `/etc/passwd` only, so a directory (LDAP or AD) account gets the number. A name
   outside point 8's grammar gets the number too. It serves the linger line and the match
   against `/etc/subuid` lines; the usermod line takes `Host.Login` (point 8).
7. `LingerFix(user string) string` is the two lines both tools print: "Ask an administrator to
   run:" and `sudo loginctl enable-linger <user>`. A number works there: loginctl "takes one or
   more user names or numeric UIDs" (its man page). A `user` that is neither all digits nor
   inside point 8's grammar is never printed: the line then ends in `<login name or uid>`.
8. **Ruled 2026-12-09: b.** The usermod line does not work with a number. usermod looks its
   LOGIN argument up by name only (`prefix_getpwnam(user_name)`, then "user '%s' does not exist";
   shadow-utils `src/usermod.c`, read 2026-12-09), so `sudo usermod --add-subuids ... 12345`
   fails unless a login is named 12345. N40 left this "not checked on a real host". Both tools
   print the number today when the lookup fails; with N40 a directory account in B gets it
   every time, and those are the accounts that arrive with no sub-id range. The choices were a
   (print `<login name of uid N>` in the number's place), b (try `$LOGNAME`, then `$USER`, held
   to a login-name grammar, then a) and c (keep the number, as N40 decided). Built as:
   - `type Login struct { UID int; Name, From string }`. UID is the account's uid on the host.
     Name is its login name, empty when none is known. From is empty when Name is the account
     database's, and "LOGNAME" or "USER" when Name is that variable's value.
   - `Host.Login(uid int) Login` always sets UID. Name is the `LookupID` name when the lookup
     succeeds and the name is inside the grammar; else the value of `$LOGNAME`, then of `$USER`,
     the first inside the grammar, with From set; else empty.
   - The grammar, private to `rootless`: 1 to 256 bytes, each an ASCII letter, a digit, `_`,
     `.`, `-` or `@`; the first a letter, a digit or `_`; not all digits, since usermod reads a
     number as a name. Nothing a shell reads as syntax passes, and a `DOMAIN\user` name gets
     the placeholder, not a command that loses its backslash when pasted.
   - `SubIDRefusal` holds `login` to the same rules itself, since a tool can build one by hand:
     a Name outside the grammar, or a From that is not one of the three values, is treated as
     no name known and is never printed.
   - The text, on one private core with `SubIDFix`. A database name: the lines `SubIDFix`
     prints today, unchanged. A name from the environment: the same command, under the header
     "Ask an administrator to run, after checking that <name> is the login name of uid <UID>
     (it is the value of $<From>):". No name: the command ends in `<login name of uid <UID>>`,
     under the header "Ask an administrator to run, with the login name of uid <UID> in its
     place (usermod takes a login name, not a uid):". Pasted unchanged, that line stops in the
     shell at the `<` and usermod never runs.
   - A name from the environment is not checked against the account database: the lookup has
     already failed, which is why the header asks the administrator to check it.
9. `Host.HardLimit(name string) (int, error)` reads `/proc/self/limits` through `ReadFile`. A
   failed or empty read is the new sentinel `ErrNoLimits`, wrapping the cause, so B keeps its
   "skipped" row for a host with no `/proc`. A missing line, or one with no hard limit, stays a
   plain error, as today.
10. `Host.RuntimeDir(euid int) (dir string, exists bool, err error)`: `$XDG_RUNTIME_DIR`, else
    `/run/user/<euid>`. exists means it is a directory. A missing path is false with a nil
    error; any other `Stat` error is returned (A's `statIsDir`). An inherited value is kept as it
    is, as today.
11. Tests. The eight lifted names stand, less one: `TestCheckIDMappingSkipsNamedRunUser` is not
    lifted, since `CheckIDMaps` takes numbers and a named run user never reaches M; it stays in
    B. `TestIDMappingCommandsNameTheAccountLiterally` is lifted as well. B's
    `TestHostUserNameFallsBackToTheUID` is the source of `TestAccountNameFallsBackToNumber`;
    its comment says usermod takes a number, which point 8 corrects. New beyond the T5 list:
    the off-Linux row of `Host.UserSession`, `OSHost` (fields set, none called), `ErrNoLimits`,
    one file unreadable keeping the other's text, and point 8: `Host.Login` (the database
    first, then `$LOGNAME`, then `$USER`, and the empty answer), the grammar as a table, the
    three texts of `SubIDRefusal`, and a hand-built `Login` outside the rules never printed.
    The shipped tests of the old forms stay unchanged.
12. Docs: the `rootless` package doc and docs/developer.md say reads go through the injected
    `Host` (the "Rule change" row for developer.md:357-362). "Replaced by" lines go on
    `UserSession`, `CheckIDMap`, `NextFreeRange`, `SubIDFix`, `ProcLimits` and `HardLimit`. The
    smoke row for an account that is not in /etc/passwd covers both lines: the linger line
    with the number, and the usermod line with the `$LOGNAME` name under its check header,
    with the placeholder when both variables are unset, and usermod run with a directory
    account's name on a real host. `rootless` imports `podman` for `IDMaps` only, and keeps `runner` for
    `ProcLimits` until adoption. Coverage floor 99.9%, the T4 total.

### T6: `containercli.Client` and `inspect` (catalogue 2.2)

Methods: `Info` (PRB, `EngineHint` in the message), `List` (label filter, ANS, `Row`, `SafeNames`),
`Inspect` (ANS, `ErrNotFound` for one missing name, `ErrPartial` for several, N29),
`InspectImage`, `Stats`, `ComposeUp` and `ComposeDown` (`-p`, options struct, env masked, M8),
`ComposeVersion` (`ErrUnsupported` carrying B's hint, X8), `Start`, `Stop`, `Restart`, `Logs`
(Tail count, Since duration, Previous refused with `ErrUnsupported` before any run, N32 N33),
`Exec`, `ExecOutput`, `Attach`, `Upload`, `CopyTo`, `CopyFrom`, `Pull` (X20, E18), `Run`, `Output`;
`Client.Container(name) runner.Target`. `Config{Engine, CLI, Compose, Context, Rootless, Env}`
checked in `New` (E24): Engine Docker or Podman; CLI `docker` or `nerdctl` for Docker (open 18);
Compose `plugin` or `standalone`; a Context on standalone compose refused (open 10). `Engine.Title`
exported (M6), `CheckName` added (the DNS-label rule, delegating to `workload.CheckName`'s
grammar, N30), `containercli.Remove` removed (M7). `Pull` classifies login, image, unreachable
from the engine's stderr (the classifier is a pure function over text, tested with captured
messages) and applies the word of `workload.ValidPullPolicy` for the sink: `always` pulls;
`missing` and compose's `if_not_present` (its other spelling of `missing`) inspect the image
first and pull only when it is absent; `never` pulls nothing and stops when the image is absent;
`newer`, `daily`, `weekly` and `every_<d>` pull nothing and leave the engine to decide (open 20;
review: the draft had `if_not_present` pulling nothing). No login is attempted; the message names
`<engine> login <registry>`.
Docker Hub's "denied" names both causes.

`inspect`: `Decode` stays; `Container.Secrets` gains `[]Secret{Name, ID}` (M9); the private
`Containers` builder; a new `Image{RepoDigests, Entrypoint, Cmd}` decoder.

Tests, lifted names kept: from A `TestPreflightDockerArgvIsInfo` (:1081),
`TestPreflightPodmanArgvIsInfo`, `TestPreflightFailureWrapsPlatformHint`,
`TestPreflightFailureDropsControlCharactersFromEngineOutput`, `TestEngineInspectJSONArgv`,
`TestEngineInspectJSONNoNamesIsAnErrorAndRunsNothing`,
`TestEngineInspectJSONFailureNamesTheTargets`,
`TestEngineImageInspectJSONArgv`, `TestEngineStatsArgv`, `TestExecArgvPerPlatform`,
`TestExecArgvRefusesAnEmptyCommand`, `TestExecArgvRefusesATTYWithoutStdin`; from B
`TestTransportExecArgs`, `TestTransportUpload`, `TestTransportUploadQuotesDest`,
`TestTransportEchoHidesUploadBody`, `TestInspectContainerArgv`, `TestInspectDecodesPartialOutput`,
`TestManagerDeployDockerFeedsComposeOnStdin`. New rows per method: argv, writers, every kind,
`TestNewRefusesWordsOutsideTheirList`, `TestPullClassifiesLoginImageUnreachable`,
`TestPullMissingInspectsFirst`, `TestPullNeverStopsWhenAbsent`, `TestPullNoLoginEver`,
`TestPullHubDeniedNamesBothCauses`, `TestComposeUpEnvMaskedInResult`, `TestComposeUpProjectFlag`,
`TestContainerTargetIsATarget` (compile-time `var _ runner.Target`),
`TestLogsPreviousRefusedBeforeAnyRun`, `TestListLabelFilterMatchesInGo`,
`TestInspectPartialListsMissing`,

Smoke (X15): missing-name `inspect` exit code on docker 24+ and podman (N29); piped compose and
pull output (N6); `stats` template on both engines; `image inspect` on a local-only image;
`Pull` of a private image refused, of a wrong tag, with the registry down; compose plugin
missing; `nerdctl` as Docker (open 18). Least privilege: engine calls only, no `sudo`, no `docker
login`, no `--config`; `ComposeVersion` and `Info` are PRB probes whose refusal is the tool's
warning.

#### T6 settled at its go-ahead (2026-12-09)

Approved 2026-12-10, with the three owner points ruled: A on 2026-12-10, B and C on 2026-12-09.

Checked against the shipped code (`containercli/containercli.go`, `containercli/inspect`,
`internal/clientcore`, `runner/target.go`, `podman/client.go` as the model) and the tools' call
sites (A, branch `adopt/go-deploy-utility`: `internal/runner/runner.go` `Docker`, `Preflight`,
`DockerImageCommand`, `DockerImagePull`, `EngineInspectJSON`, `EngineImageInspectJSON`,
`EngineStats`, `ExecArgv`, `InstallScript`, `cmd/solmq-conn-util/main.go` the deploy digest,
`instances.go`, `logs.go`, `internal/statusreport/parse.go` `ApplyStats`; B, `main`:
`internal/container/manager.go` `Reachable`, `registryLogin`, `deployDocker`, `listContainers`,
`solaceRows`, `Logs`, `transport.go` `exec`, `Upload`, the two `cp` calls, `preflight.go`,
`inspect.go`). Where these points differ from the T6 text above or from catalogue 2.2, they win.

Owner points:

- **A. nerdctl.** Ruled 2026-12-10: after v1.0.0. `Config.CLI` takes `docker` only. Reasons:
  nerdctl has no `--context` flag and no `context` command, so `Context` and `Endpoint` would
  both need a refusal for it; `EngineHint` and the pull classifier have no nerdctl wording; no
  smoke row has run on it. A word added to the list later breaks no caller. When it is added:
  `nerdctl` is a second CLI word, `Context` and `Compose: standalone` with it are refused in
  `New` (its compose is built in), `Endpoint` answers `ErrUnsupported`, and the hint is the
  generic line with the title `nerdctl`. The owner asked how far nerdctl is from docker
  (2026-12-09). From nerdctl's command reference, read that day and not run on a host: every
  command T6 runs exists under the same name with the flags T6 passes, except `context inspect`
  and `--context` (`docker context` is listed as unimplemented; the engine is chosen with
  `--address` and `--namespace`). Not documented, so open until a host is checked: the
  `container inspect` spelling (the reference shows `inspect`), which fields the
  Docker-compatible `inspect` and `image inspect` fill, the `ps` and `stats` template fields,
  the answer for a missing name, compose reading `-f -`, and the pull failure wording. Two
  documented limits: `logs` covers containers created detached, and `cp` is described for
  running containers. B's env accepts the word `nerdctl` today and A's does not, so waiting
  adds one line to B's adoption plan (the word is refused at load).
- **B. The label filter of `List` (N31).** Ruled 2026-12-09: never. The owner: lookups are
  "only ever by names (namespace, sts, deployment, project, container name, etc.)".
  `ListOptions` gets no label field, N31 is closed unbuilt and
  `TestListLabelFilterMatchesInGo` is dropped. The planner reads the ruling as covering
  `kube.Client.ListLabelled` of T8 as well; T8's go-ahead records it. Labels are still written
  on every artifact (R3); nothing is found through one.
- **C. One part or two.** Ruled 2026-12-09: one part (the owner's "1"). T6 is built, reviewed
  and gated once.

Settled points:

1. `Config{Engine Engine; CLI, Compose, Context string; Rootless bool; Env []string}`, checked
   once in `New`, whose error is plain (N1), names the `Config` field and the words allowed, and
   shows no value. Docker: `CLI` is empty or `docker`; `Compose` is empty, `plugin` or
   `standalone`; empty means `docker` and `plugin`, so both tools default alike. `Context` is
   optional: when set it holds no control character and does not start with `-`, and it is
   written `--context=<name>` after the program on every engine command. `standalone` with a
   `Context` is refused (open 10). Podman: the program is `podman`, and a set `CLI`, `Compose`
   or `Context` is refused, since it would be ignored without a word. No message names a tool's
   config key.
2. The core runs one program, and standalone compose is a second one. The client holds two
   cores: the engine core (the program and the context flag) and the compose core, which for
   `plugin` is the engine core with `compose` as the first argument and for `standalone` is a
   core for `docker-compose` with no flags and the same `Env`. `With` copies both. T6 caches
   nothing.
3. A container name on any method passes `ValidName` (the engine grammar, N30) before anything
   runs; a refusal is `ErrNotStarted`, names the rule and never shows the name.
   `CheckName(name) error` is added for a name a tool creates and returns
   `workload.CheckName`'s answer; `ComposeOptions.Project` is held to it.
4. No method classifies a refused engine socket. Catalogue 2.2 lists REF for `List` and
   `Inspect`, but the two engines word it differently, no tool acts on the difference, and
   `Info`'s hint already names the `docker` group. The kinds T6 returns are `ErrNotStarted`,
   `ErrUnanswered`, `ErrNotFound`, `ErrPartial`, `ErrUnsupported`, `ErrRefused` (a pull only)
   and the plain failure.
5. `Info(ctx) (Result, error)`: PRB, `<engine> info`. A command that ran and failed is
   `ErrUnanswered` with the text "cannot talk to the <Title> engine: <cause>; <hint>", the hint
   from `EngineHint(engine, rootless)`, and it keeps the code and the stderr. A command that
   never started or was cancelled keeps the core's error. B's `<engine> version` probe is
   dropped at adoption.
6. `List(ctx, ListOptions{RunningOnly bool}) ([]Row, Result, error)`: ANS, the shipped `List`
   argv, decoded by `ParseList`. A listing that ran and failed is `ErrUnanswered`. New pure
   helpers (N34): `SafeNames(rows []Row) (names []string, unsafe []Row)`, the names that pass
   `ValidName` in listing order and the rows that do not, and `FindRow(rows, name) (Row, bool)`
   by exact name. `HasName`, `ByImage` and `ValidName` stay.
7. `Inspect(ctx, names ...string) ([]inspect.Container, Result, error)`: `container inspect
   <names...>`, ANS with `AnyExit`. No name is `ErrNotStarted`. The verdict comes from the
   printed array, as in T4: the answer is decoded by `inspect.Decode`, and a name is missing
   when no decoded container carries it. One name asked and missing is `ErrNotFound`. Several
   asked and some missing returns the containers found with `ErrPartial`, whose text lists the
   missing names (they passed `ValidName`). Several asked and none found is `ErrNotFound`. A
   non-zero exit whose stdout is not a list stays the core's plain failure, so an engine that
   is down is never read as "not found". A zero exit with an undecodable answer is
   `ErrUnanswered`. A name is a container name: an ID is not matched, and the doc says so.
   `inspect.Find(cs []Container, name string) (Container, bool)` picks one by exact name (N34).
8. `inspect` changes: `type Secret struct{ Name, ID string }` and `Container.SecretRefs
   []Secret`, decoded from `Config.Secrets` beside the shipped `Secrets []string`. At adoption
   `Secrets` goes and `SecretRefs` keeps its name, so the tools rename once. `type Image
   struct{ RepoDigests, Entrypoint, Cmd []string }` and `DecodeImages(out string) ([]Image,
   error)` under `Decode`'s rules. `Containers` stays, documented as replaced by
   `containercli.Client.Inspect`. `Printable` becomes a call to `runner.Printable` (T1 point
   14: same set, no output changes).
9. `InspectImage(ctx, ref string) (inspect.Image, Result, error)`: `image inspect <ref>`, ANS
   with `AnyExit`, decoded by `DecodeImages`. An empty list is `ErrNotFound`, on either exit
   code; a non-zero exit without a list stays the plain failure. The reference may be one the
   engine reported (A reads it from a container's inspect), so it is held to
   `charset.CheckValue` and no leading `-`, not to `workload.Image.Check`, which demands a tag
   or a digest. One method replaces A's template read and its plain read.
10. `Stats(ctx, names ...string) ([]StatRow, Result, error)`, `StatRow{Name, CPUPerc, MemUsage,
    MemPerc string}`: `stats --no-stream --format
    "{{.Name}}\t{{.CPUPerc}}\t{{.MemUsage}}\t{{.MemPerc}}" <names...>`, ANS. No name is
    `ErrNotStarted`. The parser is A's `ApplyStats` loop: split on tabs, trim, skip a line with
    fewer than four fields or an empty name. The strings are the engine's own; M converts none.
    A failure is the plain failure, which A turns into a note.
11. `Endpoint(ctx) (string, Result, error)` is method 22 (open 19, approved with the plan, and
    missing from the T6 text). Docker: `context inspect [<Context>] --format
    "{{.Endpoints.docker.Host}}"`, ANS, trimmed; an empty answer is `ErrUnanswered`. Podman:
    nothing runs and the answer is empty, since podman is local only (E24). The pure
    `Remote(endpoint string) bool` is true for a non-empty endpoint that starts with neither
    `unix://` nor `npipe://`. Each tool refuses a bind-mount source when it is true (the flatten
    answer of 2026-11-18).
12. `ComposeOptions{File []byte; Project, Dir string; Env []string; Recreate bool}`. `ComposeUp`
    is `<compose> -f - -p <project> --project-directory <dir> up -d [--force-recreate]` and
    `ComposeDown` the same with `down`; both ACT, the file on stdin. Refused before anything
    runs: an empty `File`; a `Project` that fails `CheckName`; a `Dir` that is empty, starts
    with `-` or fails `execguard.CheckHostPath`; an `Env` entry that is not `KEY=VALUE` with a
    key `envref.ValidName` takes (the entry is not shown). `Env` goes through `Cmd.Env`, so the
    `Result` holds keys only. `Project` is the name the tool gave the renderer; `-p` and the
    file's `name:` then agree. On Podman all three compose methods are `ErrUnsupported` before
    any run. New pure helper (N34): `ComposeDigestEntry(file []byte, env []string, envVar
    string) (digest, entry string)`, the `ComposeDigest` and `envVar=digest`, with `envVar` the
    `workload.DigestLabel.EnvVar` the tool gave the renderer.
13. `ComposeVersion(ctx) (Result, error)`: PRB, `<compose> version`. A command that ran and
    failed is `ErrUnsupported`: "the compose command did not answer (<argv> failed): <cause>;
    install the docker compose plugin, or use the standalone docker-compose binary". The text
    names no config key (B's hint named `docker.compose`); the tool adds its own. A standalone
    binary that is not on PATH never started, so it stays `ErrNotStarted`.
14. `Start`, `Stop`, `Restart(ctx, name) (Result, error)`: ACT, the plain failure with the
    engine's stderr (N29). `Remove` is deleted with its test row (M7): neither tool calls it.
15. `Logs(ctx, name string, o runner.LogOptions) (Result, error)`: STR, `logs [-f]
    [--timestamps] [--tail <n>] [--since <n>s] <name>`. `Previous` is `ErrUnsupported` before
    any run, in `NoPrevious`'s words with the option named by meaning (N33). A negative `Tail`
    or `Since` is refused; zero leaves the flag out, as T2 fixed the type. `Since` is written
    in whole seconds, rounded up. A typed `--since 0s` is therefore each tool's to refuse (N32);
    the adoption plan carries that line for B.
16. `Exec(ctx, name, argv...)` is `exec <name> <argv...>`, ACT. `ExecOutput(ctx, name, stdin,
    argv...)` adds `-i` when stdin is non-nil, ANS. `Attach(name, o runner.AttachOptions,
    argv...)` adds `-i` and `-t` as `o` says and runs through `Core.Attach`, which refuses a
    terminal without input. argv is refused when it is empty or holds a NUL byte and for nothing
    else: B hands a script of several lines to `sh -c`, so the control-character rule of `Run`
    cannot apply here.
17. `Upload(ctx, name, dest string, body []byte, mkdir bool)`: `exec -i <name> sh -c <script>`
    with `build.UploadScript`, ACT, body on stdin. `dest` starts with `/` and holds no control
    character; every destination in A and B is built from a fixed absolute directory.
18. `CopyTo(ctx, name, local, dest)` is `cp <local> <name>:<dest>` and `CopyFrom(ctx, name,
    remote, local)` is `cp <name>:<remote> <local>`; both ACT. `local` is non-empty, holds no
    control character and does not start with `-`. A relative `local` that holds a colon and
    does not start with `.` is refused, because the engine would read it as
    `<container>:<path>`; the message says to write `./` in front. `dest` and `remote` are
    non-empty with no control character.
19. `Container(name string) runner.Target` returns a bound value whose seven methods call the
    client's own. It returns no error: each method checks the name when it runs.
    `var _ runner.Target` pins it at compile time.
20. `Pull(ctx, ref, policy string) (Result, error)`: ACT. `ref` passes `workload.ParseImage` and
    `Image.Check`; `policy` passes `workload.ValidPullPolicy` for `SinkCompose` on Docker and
    `SinkQuadlet` on Podman. `always` runs `<engine> pull <ref>`. Empty, `missing` and
    `if_not_present` run point 9's inspect first and pull only on `ErrNotFound`; any other
    inspect failure is returned and nothing is pulled. `never` inspects and returns
    `ErrNotFound` when the image is absent ("the image is not on this host and the policy is
    never"). `newer`, `daily`, `weekly` and `every_<d>` run nothing and return a `Result` with
    `ExitCode` -1. The `Result` is that of the last command run.
21. A failed pull is read by a pure function over the kept stderr, tested with captured
    messages. Image ("manifest unknown", "manifest for ... not found", "name unknown") is
    `ErrNotFound`. Unreachable ("no such host", "connection refused", "i/o timeout", "network
    is unreachable") is `ErrUnanswered`. Login ("unauthorized", "authentication required",
    "denied") is `ErrRefused`, and its text names `<cli> login <registry>` with the registry of
    the parsed reference; when the engine said "denied" the text also says that a registry
    answers so for a repository that does not exist. Anything else is the plain failure.
    Nothing is retried and no login runs. When stderr is a live terminal no tail is kept (open
    3), so the failure stays plain; the doc says so.
22. `Engine.Title()` is exported and `title()` calls it until adoption. Every shipped builder
    stays exported with a "Replaced by `Client.X`" line: `Info`, `InfoError`, `EngineHint`,
    `ComposeUp`, `ComposeDown`, `Start`, `Stop`, `Restart`, `List`, `ParseList`, `Exec`,
    `Upload`, `Logs`, `NoPrevious`, `LogOptions`, `ExecOptions`. The package doc says the
    builders are the old form.
23. Tests keep the lifted names of the T6 text, less `TestListLabelFilterMatchesInGo` (point
    B). Added: a row per `New` refusal, the two-core argv for `plugin` and `standalone`, the
    `Inspect` verdicts from printed arrays, `Endpoint` and `Remote`, the copy colon rule, the
    exec NUL rule, every `Pull` policy word, and the pure helpers. Smoke rows as the T6 text,
    plus: `context inspect` with `DOCKER_HOST` set, and the missing-image exit code and stdout
    of `image inspect` on both engines. The `nerdctl` row waits with point A.

### T7: `kube.Client` part 1 (catalogue 2.5)

Methods: `Pin` (Context given: it wins, nothing runs; else `config current-context`; `ErrNoContext`
returns the unpinned receiver), `Apply` (stdin, K16 scan, open 11), `Delete` (stdin,
`--ignore-not-found --timeout`, `ErrTimedOut`, refuses a CRD or Namespace document in the stream,
open 9), `NamespaceState`, `NamespaceLabels`, `DeleteNamespace` (refuses `kube.Protected`),
`DeleteNamed` (refuses `namespace` and `customresourcedefinition`, open 9), `Scale`,
`RolloutRestart`, `RolloutStatus` (`time.Duration`, zero is `RolloutTimeout`, X7), `Get`, `Logs`,
`Run`, `Output`, `MissingNamespace`. `Config{CLI, ContextFile, Context}` (a leading `~` refused,
M22). Grammar added in `kube`: `ValidKind`, `ValidVerb`, `ValidResource`, `ValidSelector`,
`ValidContext` (M26); `kube.Protected` and `kube.Object` (M17); `ValidLabel` delegates (M11).
`Get` refuses a `secret`/`secrets` read unless `-o name` (open 15). Types: `NamespaceState` with
`NamespaceUnknown` as the zero value (N50) returned with its typed error.

Tests, lifted by name: A `TestKubernetesDeployApplyOnStdin` (:177), B `TestApplyOnStdin`,
`TestReplicasStop`, `TestRestartPodWarnsWhenTheRolloutWaitIsRefused` (policy part stays in the
tool), `TestDeployBrokerApply`; new: `TestPinWins`, `TestPinCurrentContext`,
`TestPinNoContextReturnsReceiver`, `TestPinRefusesBadContextName`,
`TestNewRefusesNamespaceFlagInContext`,
`TestApplySizeRefusalNamesObjectAndSize`, `TestApplyNoNamespaceFlag`, `TestDeleteTimeout`,
`TestDeleteRefusesCRDAndNamespace`, `TestDeleteNamedRefusesNamespaceAndCRD`,
`TestDeleteNamespaceProtected`, `TestRolloutStatusZeroIsDefault`, `TestRefusedKindFromForbidden`,
`TestGetRefusesSecretJSON`, `TestNamespaceStateUnknownWithTypedError`, `TestEmptyAnswerIsAbsent`.
Smoke: `Pin` inside a pod (kubectl in a pod); a Forbidden delete maps to `Refused`; timed out
delete continues in the cluster; `Delete(Refs())` of a deployed set (K3, R5's smoke row).
Least privilege: `Apply` needs only apply; the size scan is local; `RolloutStatus` and
`RolloutRestart` refusals are `Refused`, the tool's warning (parity rule 16).

#### T7 settled at its go-ahead (2026-12-10)

Approved 2026-12-10. The owner ruled all three points that day: B and C first, and
A last, after asking how the pod names can be had (the owner record each pod carries, the
workload's own selector, or the naming convention). A is ruled for the naming convention,
derived in M, which A and B call.

Checked against the shipped code (`kube/kube.go`, `kube/nsgate`, `kube/rbac`,
`containerart/kubernetes/manifest.go`, `internal/clientcore`, `containercli/client.go` as the
model) and the tools' call sites (A, branch `adopt/go-deploy-utility`:
`internal/runner/runner.go` `Kubernetes`, `KubernetesPodsJSON`, `KubernetesGetJSON`,
`KubernetesTop`, the lifecycle and rollout calls, `cmd/solmq-conn-util/instances.go`
`kubeDiscovery`, `secretprobe.go`, `status.go`; B, `main`: `internal/k8s/cluster.go`, `ops.go`,
`operator.go`, `prep.go`, `deploy.go`, `adminsecret.go`, `matechannel.go`, `statusreport.go`,
`check.go`, `internal/cli/context.go`). Where these points differ from the T7 text above or
from catalogue 2.5, they win.

Owner points:

- **A. Finding a workload's pods.** Ruled 2026-12-10: M derives the pod names from the naming
  convention, and A and B call it. The owner ruled on 2026-12-09 that lookups are "only ever by
  names". Both tools find pods through a label they assume today: A asks for `app=<deployment
  name>` in status and in `top` (`kubeDiscovery`, runner.go:841 and :896), and B asks for
  `control-plane=controller-manager` to show the operator's pods (operator.go:638). `Pods`
  (point 18) lists the pod names of the namespace and keeps those the workload's kind gives
  its pods. `Get` refuses a selector, `ValidSelector` is not added, and `Top` in T8 takes
  names. Shown to the owner and not taken: the controller owner reference each pod carries,
  by uid, which is how Kubernetes itself decides and is exact, and costs a read of the
  workload and of what stands between it and its pods; and the workload's own `spec.selector`
  as a server-side filter, which is a label read. Point 18 says what a name cannot tell.
- **B. The decided-only methods.** Ruled 2026-12-10: as recommended. `DeleteNamed` has
  callers: B deletes a pod, a Secret and a claim by name through its own raw calls
  (ops.go:138, prep.go:283, deploy.go:215). The v1-scope list was wrong to say it had none.
  `DeleteNamed` is built in T7; `NamespaceLabels` is not built (no caller in either tool, and
  it decides ownership from labels); `WhoAmI` waits (T8's go-ahead records it).
- **C. Deleting a CRD.** Ruled 2026-12-10: M can delete a CRD, and B does so only under
  `--delete-crd`. Open 9 made `Delete` refuse a stream that holds a CustomResourceDefinition,
  and B's operator remove deletes the operator's CRDs through that call (operator.go:570). The
  ruling is read as: the refusal stays the default and `DeleteOptions.CRDs` lifts it, so B
  sets it under its flag and nowhere else; a Namespace document is refused always.

Settled points:

1. `Config{CLI, ContextFile, Context string}`, checked once in `New`, whose error is plain,
   names the field and shows no value. `CLI` is empty, `kubectl` or `oc`; empty means
   `kubectl`. `ContextFile`, when set, passes `execguard.CheckHostPath`, does not start with
   `~` (M22: the tool expands it) or `-`, and is written `--kubeconfig=<file>`. `Context`, when
   set, passes `ValidContext` and is written `--context=<name>`. Each is one argv token, so no
   value can add a flag. There is no `Env` field: the catalogue has none and no call site
   passes one.
2. Stderr is kept at a terminal. The core keeps no stderr when the writer is a live terminal
   (open 3), so no rule could name a refusal there, and both tools would fail an interactive
   start, restart or deploy whose rollout wait is refused, where they warn today (parity rule
   16; A reads the combined output, B tees stderr). T7 adds `clientcore.Cmd.KeepStderr`: the
   core tees stderr into the tail even at a terminal. Every `kube` command of the ACT, ANS and
   PRB classes sets it. kubectl draws its rollout progress on stdout, which stays on the
   terminal; what a pipe on stderr costs is the colour of kubectl's warnings. Open 3 stands for
   the engines, whose progress bars need the terminal.
3. Grammar in `kube`: `ValidKind` (lower-case letters, digits, `.` and `-`, starting with a
   letter: `deployment`, `statefulset.apps`, a custom resource with its group),
   `ValidContext` (`charset.CheckValue` and no leading `-`, which takes the `:`, `/`, `@` and
   `_` cloud contexts carry). `ValidSelector` is not added (point A). `ValidVerb` and
   `ValidResource` come with T9, their first caller. A namespace passes
   `workload.ValidDNSLabel` and an object name `workload.ValidDNSSubdomain`; `ValidLabel`
   becomes a call to `workload.ValidDNSLabel` (M11). A refused value is `ErrNotStarted`, names
   the rule and is never shown.
4. Kinds. `ErrRefused` when the kept stderr passes `Forbidden`; `ErrNotFound` on kubectl's
   `Error from server (NotFound)` line, for `Get` alone; `ErrTimedOut` on `timed out waiting
   for the condition` and on a context that ended (`Bounded`); `ErrNoContext` from `Pin`;
   `ErrUnanswered` for an answer that cannot be read; `ErrNotStarted`; the plain failure. No
   method names an unreachable cluster or an expired login by its wording: `rbac.Run` (T9) is
   where both tools ask that question, and its hint is already written there.
5. `Pin(ctx) (*Client, Result, error)`. With `Config.Context` set, it returns the receiver and
   runs nothing. Otherwise `config current-context`, ANS: the answer, trimmed, passes
   `ValidContext` and the method returns a new client whose every command carries
   `--context=<name>`. "current-context is not set" (kubectl in a pod) is `ErrNoContext` with
   the receiver returned, so the tool carries on unpinned. An empty or refused answer is
   `ErrUnanswered` with the receiver. `Context() string` is the configured or pinned name, or
   empty. A pinned client shares nothing with the one it came from, so there is no cache.
6. `Apply(ctx, manifest []byte) (Result, error)`: `apply -f -`, ACT, the manifest on stdin and
   never on argv; no `-n`, since the documents carry their namespaces. An empty manifest is
   refused. Before anything runs, each document is held to `kubernetes.ObjectLimit` (K16): one
   over it is `ErrNotStarted` naming the object and its size. The scan is the new
   `kubernetes.StreamObjects(stream []byte) []Object` (open 11): it splits on `---` lines at
   column 0, reads `kind:` at column 0 and the `name:` and `namespace:` under a column-0
   `metadata:`, and counts the document's bytes. It is a scan and not a parser: a field it
   cannot read is empty, the object is then named by its position, and `ClusterWide` is not
   set. `generate` calls the same function to warn.
7. `Delete(ctx, manifest []byte, o DeleteOptions) (Result, error)` with
   `DeleteOptions{Timeout time.Duration; CRDs bool}` (point C): `delete -f -
   --ignore-not-found --timeout=<n>s`, ACT. A zero `Timeout` is `DefaultDeleteTimeout` (300s,
   until the owner has timed a real broker remove, gdu 12); a negative one is refused; it is
   written in whole seconds, rounded up. Refused before anything runs, from the same scan: an
   empty manifest; a `Namespace` document (K9: it goes through `DeleteNamespace`); a
   `CustomResourceDefinition` unless `CRDs` is set (K4); a `List`, whose items the scan cannot
   see; and a document whose kind cannot be read. The size is not checked. A delete that
   kubectl gave up waiting for is `ErrTimedOut`: the cluster goes on deleting.
8. `NamespaceState(ctx, ns) (NamespaceState, Result, error)`: the shipped `GetNamespace` argv,
   ANS, read by `ParseNamespace`. Exists and absent return a nil error (an empty answer with
   exit 0 is absent). A refused read is `NamespaceUnknown` with `ErrRefused`, any other failure
   `NamespaceUnknown` with the plain failure, and an answer that is neither is
   `NamespaceUnknown` with `ErrUnanswered`, so the tool decides by its create probe (N50).
9. `DeleteNamespace(ctx, ns string, timeout time.Duration) (Result, error)`: `delete namespace
   <ns> --ignore-not-found --timeout=<n>s`, ACT, the timeout as in point 7. A name that fails
   the label rule or that `Protected` lists is `ErrNotStarted`. `kube.Protected` is the list
   `nsgate.Protected` has, and `nsgate.Protected` becomes a call to it (M17). `kube.Object`
   waits for T9, its first caller now that `ListLabelled` is gone.
10. `DeleteNamed(ctx, kind string, names []string, ns string, timeout time.Duration) (Result,
    error)` (point B): `delete <kind> <names...> [-n <ns>] --ignore-not-found
    --timeout=<n>s`, ACT. `kind` passes `ValidKind` and is not a namespace or a CRD in any
    spelling (`namespace`, `namespaces`, `ns`, `customresourcedefinition`,
    `customresourcedefinitions`, `crd`, `crds`, with or without a group). No name is refused,
    each name is a subdomain, and `ns` is a label or empty for a cluster-wide kind.
11. `Scale(ctx, kind, name, ns string, replicas int)`, `RolloutRestart(ctx, kind, name, ns)`
    and `RolloutStatus(ctx, kind, name, ns string, timeout time.Duration)`: the shipped argv,
    ACT. `replicas` is not negative. A zero timeout is `DefaultRolloutTimeout` (300s); the
    string constant `RolloutTimeout` stays for the builders until adoption. A refused wait is
    `ErrRefused`, which each tool turns into its warning; a wait that ran out is `ErrTimedOut`.
12. `Get(ctx, o GetOptions, what ...string) ([]byte, Result, error)`: the shipped argv and the
    shipped `GetOptions`, ANS. `what` is not empty and each word passes `charset.CheckValue`
    with no leading `-`. `Output` is empty, `name`, `json`, `wide`, or `jsonpath=` followed by
    a template with no control character. A set `Selector` is refused (point A): the pods of
    a workload come from `Pods`, and the field goes with the builder at adoption.
    `IgnoreNotFound` with no object name is refused, since kubectl then prints nothing for an
    empty list. The bytes are the tool's to read, and an empty answer is
    never an error: with `IgnoreNotFound` it means absent, and a list may be empty. A Secret is
    refused unless `Output` is `name` (open 15): any word that is `secret` or `secrets`, alone,
    in a comma list or before a `/`. Four call sites read one another way today and move at
    adoption: A secretprobe.go:36 to `CheckSecretKeys`, A status.go:582 to `-o name`, B
    matechannel.go:152 to `SecretValue`, and B prep.go:353 (the name and one annotation, no
    data) to `Output`.
13. `Logs` moves to T8. The shipped `LogOptions` holds strings and cannot change before
    adoption, and `runner.LogOptions` has no namespace or container, so the method needs the
    `Pod{Namespace, Name, Container}` target T8 brings. One signature then serves
    `Client.Logs` and the `runner.Target` of a pod. `Top` in T8 takes pod names (point A);
    kubectl's `top pod` takes one name or a selector, so T8's go-ahead chooses between one call
    a pod and one call for the namespace with the rows kept by name.
14. `(c *Client) MissingNamespace(ns string, err error) error` words the shipped error with the
    client's own program and flags in the `create namespace` line (N60). `Run` and `Output` are
    as on the other clients: none, or a control character, in the arguments is refused.
15. Every shipped builder and parser stays exported with a "Replaced by `Client.X`" line, and
    the client builds its argv through private helpers the builders share, so the two cannot
    drift. `Forbidden` stays and says the kinds replace it.
16. Tests keep the lifted names of the T7 text. Added: each `New` refusal, the context and
    kubeconfig flags on every command, `KeepStderr` in the core (a refusal named at a
    terminal), every refusal of points 6 to 12 with nothing run and no value shown, the scan
    (`---` inside a block, an unreadable kind, the position name), the Secret rule in each
    spelling, and `Pin` returning a client that pins. `TestNamespaceStateUnknownWithTypedError`
    and `TestEmptyAnswerIsAbsent` stay. Smoke rows as the T7 text, plus: kubectl's stderr
    through a pipe at a terminal loses only the warning colour; the wording of a delete and of
    a rollout wait that timed out; `config current-context` inside a pod; `StreamObjects` over
    B's operator bundle. For point 18: `PodsOf` for each of the six kinds, a name
    that fits and one that does not; the pods of the Deployment `<name>-web` asked about as
    `<name>`; a StatefulSet's pod asked about as a Deployment; an indexed Job; a name of 63
    characters cut inside the hash and one cut inside the workload's name; a name of 62 that
    must fit whole; a kind `PodsOf` does not list and a name that is not a subdomain. For
    `Pods`: the argv, a line that is not `pod/<name>`, an empty answer, a refused read, and
    nothing run for a bad kind, name or namespace. The `Selector` refusal of `Get`. Smoke
    rows: `get pods -o name` prints `pod/<name>` under kubectl and under oc; the pod names a
    real cluster gives each of the six kinds; the pod names of a Deployment whose name is 50
    characters long.
17. For the adoption plan, beyond point 12: B's `describe` and `set env` calls go through
    `Run`; B's `custom-columns` read of a StorageClass (check.go:100) goes through `Output`;
    both tools' free-form `kubernetes.command` gives way to `cli`, `contextFile` and `context`
    (E24). For point A: A's `kubeDiscovery` default branch and `KubernetesTop`, and B's
    `OperatorStatus`, move from a selector to `Pods`. A's `status
    --all` finds pods across the cluster by their image, which is neither a name nor a label;
    the adoption plan asks the owner whether it stays.
18. `Pods(ctx, kind, name, ns string) ([]string, Result, error)` (point A): `get pods -n <ns>
    -o name`, ANS, one call. `kind` is one of the six words below, `name` is a subdomain and
    `ns` a label, all required. Each line of the answer is `pod/<name>`, and a line that is
    anything else is `ErrUnanswered`. The names are kept by the new pure `kube.PodsOf(kind,
    name string, pods []string) ([]string, error)` and come back sorted. A tool that already
    holds pod names (A reads the pods' details in one `Get`) calls `PodsOf` itself.

    | `kind` | A pod's name |
    | --- | --- |
    | `deployment` | `<name>-<hash>-<5 random>` |
    | `statefulset` | `<name>-<ordinal>` |
    | `daemonset` | `<name>-<5 random>` |
    | `replicaset` | `<name>-<5 random>` |
    | `job` | `<name>-<5 random>`, or `<name>-<index>-<5 random>` for an indexed Job |
    | `cronjob` | `<name>-<run time>-<5 random>` |

    `<5 random>` is five lower-case letters or digits. `<hash>` is one or more lower-case
    letters or digits; its alphabet is not held further, since it has changed between
    Kubernetes releases. `<ordinal>`, `<index>` and `<run time>` are digits. No segment holds
    a `-`, which is what tells `myapp` from `myapp-web`.

    The cut. Kubernetes cuts what stands before the five characters to 58, so that a
    generated name is never over 63. A pod name shorter than 63 must fit the whole pattern. A
    pod name of 63 fits when its first 58 characters are the first 58 of the pattern, with
    the hash, or the name itself, ending where the cut falls. A StatefulSet's pod names are
    not generated and are never cut.

    No pod that fits is an empty list and a nil error: a name cannot tell a workload with no
    pod from one that does not exist, and the tool words it. A refused read is `ErrRefused`.
    No label and no owner reference is read.

    What a name cannot tell, which the owner accepted with the ruling:

    - another controller named `<name>-<word>` in the namespace. A Job `myapp-db`, a
      DaemonSet `myapp-agent` or a ReplicaSet made by hand gives pods that fit the Deployment
      `myapp`. Deployments are told from one another, and from a StatefulSet, whose pods end
      in a number;
    - two workloads of different kinds with one name;
    - a name long enough that the cut removes the hash, where any pod sharing the first 58
      characters fits.

    A and B ask about a Deployment alone today; the other five kinds are a row in the table
    and tests. Not built: a custom resource as the workload (B names its broker pods).

As built (2026-12-10), beyond the points above:

- `clientcore.Core.WithFlags` is new: a copy with more flags and a `State` of its own, which
  the client `Pin` returns is built on.
- `Run` and `Output` take `RunOptions{Stdin}`, as on `containercli`.
- `StreamObjects` leaves `Kind` empty for a document with two column-0 `kind:` lines, since
  readers differ on which counts; `Delete` then refuses it as a kind that cannot be read.
- `Delete` compares a kind without regard to case.
- The Secret rule of `Get` also folds case and drops a group or version (`Secret`,
  `secrets.v1`). A second word that is `secret` is taken for the kind, so an object of another
  kind with that name is read as `<kind>/secret`.
- `Scale` and the rollout methods take an empty namespace, as the builders do.

### T8: `kube.Client` part 2

Methods: `Pod{Namespace, Name, Container}` target and `Client.Pod(Pod) runner.Target`, `Exec`,
`ExecOutput`, `Attach`, `Upload`, `CopyTo`, `CopyFrom`, `SecretKeys` (names only, SEC-safe
template), `CheckSecretKeys` (open 14), `SecretValue` (SEC, jsonpath, base64 decoded in M),
`ServerVersion`, `Top`, `WhoAmI` (`ErrRefused`, `ErrUnsupported` before 1.28), `ListLabelled`
(`ErrPartial` when kubectl prints some kinds and exits 1, kind folded: `deployment.apps/x` equals
Deployment). Tests lifted: B `TestTransportExecArgs` pattern for kube, `TestLogs`; A
`TestKubernetesTopArgv`, `TestKubernetesTopWithoutMetricsAPIWraps`; new `TestSecretKeysNamesOnly`,
`TestSecretValueNeverLeaks`, `TestCheckSecretKeysMissingNamesKeysOnly`,
`TestListLabelledPartialReturnsNoNames`, `TestWhoAmIRefusedUnsupported`. Smoke: `SecretKeys`
template, namespace templates (N49, N56), `top` on a cluster with no metrics API, `exec` of a
command exiting 1
versus a pod unreachable (same status, no `NotFound` promised). Least privilege: `SecretKeys`
and `SecretValue` need `get secrets`; refusal is `Refused`, a warning where the tool chooses.

#### T8 settled at its go-ahead (2026-12-10)

Approved 2026-12-10. The owner ruled all four points that day and then gave the build its
go-ahead.

Checked against the shipped code (`kube/kube.go` `Exec`, `Upload` and `Logs`, `kube/client.go`
and `clientutil.go` as T7 built them, `containercli/exec.go`, `target.go` and `lifecycle.go` as
the model, `runner/target.go`, `internal/clientcore`), the tools' call sites (A, branch
`adopt/go-deploy-utility`: `internal/runner/runner.go` `ExecArgv`, `LogsArgv`, `InstallScript`,
`RunStatusScript`, `KubernetesTop`, `KubernetesGetJSON`, `cmd/solmq-conn-util/shell.go`,
`logs.go`, `secretprobe.go`, `status.go`; B, `main`: `internal/k8s/transport.go`, `ops.go`,
`operator.go`, `matechannel.go`, `adminsecret.go`, `check.go`, `prep.go`,
`internal/cli/commands.go`) and kubectl's source for three behaviours (the file spec of `cp`,
the arguments and rows of `top pod`, the jsonpath field rule), read 2026-12-10 and not run on a
cluster. Where these points differ from the T8 text above or from catalogue 2.5, they win.

Owner points:

- **A. The log of a workload.** Ruled 2026-12-10: "add kind level in M, A & B logs command
  default to pod. A & B will call derive pod name, then get logs from them". B prints the
  operator's log with `logs deployment/<name>` (operator.go:644), where kubectl picks one
  pod, and `Logs` takes a `Pod` (T7 point 13). The ruling is read as: M builds the
  kind-level call, `WorkloadLogs` (point 6), and each tool's `logs` command goes by pods all
  the same, asking `Pods` for the names and then `Logs` for each. So B's operator log moves
  to `Pods` and `Logs` at adoption, and `WorkloadLogs` is there for a caller that wants the
  one pod kubectl picks. How a tool follows several pods at once is its own to settle in the
  adoption plan. Shown and not taken: no kind-level method at all, and B keeping the command
  through `Run`.
- **B. `--tail 0`.** Ruled 2026-12-10: keep it. Both tools pass a typed `--tail 0` on today:
  no line already logged, which with `--follow` shows only what comes next. A keeps 0 as a
  count on purpose (logs.go:33) and B passes the word as typed (commands.go:820).
  `runner.LogOptions` (T2) reads a zero `Tail` as "every line" and `containercli.Logs` (T6)
  refuses a negative one, so neither client could say it. `runner.LogOptions` gains `FromNow
  bool`, written `--tail 0` by both clients and refused together with a `Tail`; T8 adds it to
  `containercli.Logs` as well. Not taken: both tools refusing `--tail 0` at adoption. The
  owner added that `-f` is the short form of `--follow`: B has it (commands.go:819), A has
  `--follow` alone (logs.go:117), and M registers no flag, so A gains `-f` in its adoption
  round.
- **C. `Top`.** Ruled 2026-12-10: one call for the namespace, the rows kept by name. The
  owner asked what it is for: A's `status --details` alone, which shows each connector
  container's CPU and memory; B has nothing like it. `top pod` takes one pod name or none,
  and a second name is an error (kubectl's source). The namespace call needs `list` on pod
  metrics, which A's selector call needs today, and costs one call whatever the number of
  pods. Not taken: one call a pod (`get` alone, a call a pod, and a pod with no sample yet
  fails its call), and leaving `Top` out of M.
- **D. `ListLabelled`.** Ruled 2026-12-10: dropped for good, as the ruling of 2026-12-09
  (lookups by names only) was read. `Delete(Refs())` and `DeleteNamed` are the remove path.
  `WhoAmI` waits until after v1 (ruled 2026-12-10) and `NamespaceLabels` is not built (T7
  point B).

Settled points:

1. `Pod{Namespace, Name, Container string}`. `Name` is a DNS subdomain. `Namespace` is a DNS
   label, or empty, and the context's namespace then applies (A allows it today).
   `Container` is a DNS label, or empty, and kubectl then takes the pod's default container
   (B names none; A names one on every call). Each is checked when a method runs: a refusal
   is `ErrNotStarted`, names the field and shows no value. `Client.Pod(p Pod) runner.Target`
   returns a bound value whose seven methods call the client's own, as
   `containercli.Client.Container` does, and `var _ runner.Target` pins it.
2. The seven target methods carry no rule and do not set `KeepStderr`, so a failure is the
   plain failure. kubectl's own stderr and that of the command in the pod are one stream, and
   a rule would read the command's words as kubectl's verdict; no call site reads a refusal
   there; and one `runner.Target` then behaves alike for a container and a pod. This is the
   exception to T7 point 2. kubectl gives an unreachable pod and a command that exited 1 the
   same status, so no `ErrNotFound` is promised.
3. `Exec(ctx, p Pod, argv ...string)`: `exec <pod> [-n <ns>] [-c <c>] -- <argv...>`, ACT.
   `ExecOutput(ctx, p, stdin, argv...)` adds `-i` when stdin is non-nil, ANS; the stdin is a
   byte count in the `Result` and nothing more (B feeds credentials to `curl -K -`).
   `Attach(p, o runner.AttachOptions, argv...)` adds `-i` and `-t` as `o` says and runs
   through `Core.Attach`. argv is refused when it is empty or holds a NUL byte and for
   nothing else (T6 point 16). The flags stand where the shipped builder writes them.
4. `Upload(ctx, p, dest string, body []byte, mkdir bool)`: `exec -i <pod> [-n <ns>] [-c <c>]
   -- sh -c <script>` with `build.UploadScript`, ACT, the body on stdin. `dest` starts with
   `/` and holds no control character (T6 point 17).
5. `CopyTo(ctx, p, local, dest)` is `cp [-n <ns>] [-c <c>] <local> <pod>:<dest>` and
   `CopyFrom(ctx, p, remote, local)` is `cp [-n <ns>] [-c <c>] <pod>:<remote> <local>`; both
   ACT. `dest` and `remote` are non-empty with no control character. `local` is non-empty,
   holds no control character, does not start with `-` and holds no colon. kubectl reads the
   first colon of either argument as the end of a pod name and nothing escapes it: `./a:b` is
   an error and `C:\x` is the pod `C`. The message says so and tells a Windows caller to give
   a relative path. This is stricter than `containercli` (T6 point 18), whose engines take
   `./`.
6. `Logs(ctx, p Pod, o runner.LogOptions) (Result, error)`: `logs <pod> [-n <ns>] [-c <c>]
   [-p] [-f] [--timestamps] [--tail <n>] [--since <n>s]`, STR. `Previous` is `-p`. A negative
   `Tail` or `Since` is refused, zero leaves the flag out, and `Since` is whole seconds,
   rounded up (T6 point 15). The pod is written bare, as A writes it; B's `pod/<name>` is the
   same pod to kubectl. `FromNow` writes `--tail 0` and is refused together with a `Tail`
   (point B); `containercli.Logs` and its doc take the same field.
   `WorkloadLogs(ctx, kind, name, ns string, o runner.LogOptions) (Result, error)` (point A)
   is `logs <kind>/<name> -n <ns>` with the same flags and rules, STR. `kind` is one of
   `deployment`, `statefulset`, `daemonset`, `replicaset` and `job`, the kinds kubectl
   resolves to a pod; `name` is a subdomain and `ns` a label, all required. kubectl prints
   one pod's log and names the pod on stderr when the workload has several. It takes no
   container, so the pod's default one is read.
7. `Top(ctx, ns string, pods ...string) ([]TopRow, Result, error)` with `TopRow{Pod,
   Container, CPU, Memory string}` (point C): `top pod -n <ns> --containers --no-headers`,
   ANS, one call. `ns` is a label and required; at least one pod name is given, each a
   subdomain. A row is four fields split on white space, in that order; a line with fewer is
   skipped (A's `ApplyTop` loop) and a row of another pod is dropped. The strings are
   kubectl's (`12m`, `34Mi`); M converts none. A named pod with no row has no sample yet, and
   the tool words that. `Metrics API not available` on the kept stderr is `ErrUnsupported`, a
   refused read is `ErrRefused`, and anything else is the plain failure; A turns each into
   its note.
8. `ServerVersion(ctx) (Versions, Result, error)` with `Versions{Client, Server string}`:
   `version -o json`, ANS, the `gitVersion` of `clientVersion` and of `serverVersion`. A
   command that ran and failed is `ErrUnanswered`: "the API server did not answer (<argv>
   failed): <cause>; check the kubeconfig and the context". kubectl prints its own version
   and exits 1 when the server is away. Exit 0 with no server version to read is
   `ErrUnanswered` too. B discards the answer today (check.go:39).
9. `SecretKeys(ctx, ns, name string) ([]string, Result, error)`: `get secret <name> -n <ns>
   -o go-template=<t>`, ANS, where the template is `{{range $k, $v := .data}}{{$k}}{{"\n"}}
   {{end}}` on one line. It prints the key names and no value, so no value leaves kubectl.
   `ns` is a label and `name` a subdomain, both required. Each line of the answer is a key
   name (`[-._A-Za-z0-9]+`); any other line is `ErrUnanswered` and is not shown. A Secret
   with no data is an empty list. kubectl's NotFound line is `ErrNotFound` and a refused read
   `ErrRefused`. The template is a constant, so the one path where kubectl prints the object
   it read (a template that fails to execute) takes no input.
10. `CheckSecretKeys(ctx, ns, name string, want ...string) (Result, error)`: `SecretKeys`,
    then the new pure `MissingKeys(have, want []string) []string`. `want` is not empty and
    each is a key name. A missing key is `ErrNotFound`, naming the Secret and the missing
    keys and nothing else. A missing Secret and a refused read keep the kinds of
    `SecretKeys`; M turns no refusal into a warning (open 14). A tool that words the two
    cases apart calls `SecretKeys` and `MissingKeys` itself.
11. `SecretValue(ctx, ns, name, key string) ([]byte, Result, error)`: `get secret <name> -n
    <ns> --ignore-not-found -o jsonpath={.data.<key>}`, every `.` of the key written `\.`,
    the SEC class, base64 decoded in M. `key` is a key name. The value reaches no writer,
    `Result` or error, and the caller clears the bytes it is handed. An empty answer is
    `ErrNotFound`: no such Secret, no such key or an empty value, for each of which kubectl
    prints nothing. An answer that is not base64 is `ErrUnanswered`. The decoded bytes come
    back as they are; B's trim of a final line break and its control-character rule stay
    B's. A refused read is the plain failure and not `ErrRefused`, which differs from the T8
    text: the SEC class keeps no stderr for a rule to read, no call site reads that refusal
    (B falls back on any failure), and the core is not changed for it. kubectl's reason
    still reaches the client's stderr writer.
12. Not built: `ListLabelled` (point D), `WhoAmI` and `NamespaceLabels`. Their two tests in
    the T8 text go with them.
13. `Exec`, `Upload`, `Logs`, `ExecOptions` and `LogOptions` stay exported with a "Replaced
    by" line each, and the client and the builders share private argv helpers (T7 point 15).
14. Tests. Lifted by name, the Kubernetes rows of each: from A `TestExecArgvPerPlatform`,
    `TestExecArgvRefusesAnEmptyCommand`, `TestExecArgvRefusesATTYWithoutStdin`,
    `TestLogsArgvPerPlatform`, `TestInstallScriptArgv`,
    `TestInstallScriptPassesScriptOnStdinNotArgv`, `TestKubernetesTopArgv`,
    `TestKubernetesTopWithoutMetricsAPIWraps`; from B `TestTransportExecArgs`,
    `TestTransportUpload`, `TestTransportUploadQuotesDest`, `TestTransportCopy`,
    `TestTransportEchoHidesUploadBody`, `TestLogs`, `TestCLIAndShellAreInteractive`,
    `TestReachable`, `TestReadSecretKeyArgvAndDecoding`, `TestReadSecretKeyEscapesADottedKey`,
    `TestReadSecretKeyRefusesAnEmptyReading`, `TestReadSecretKeyRefusesNonBase64`. New, as
    the T8 text: `TestSecretKeysNamesOnly`, `TestSecretValueNeverLeaks`,
    `TestCheckSecretKeysMissingNamesKeysOnly`. Added: `TestPodTargetIsATarget`; every refusal
    of points 1 to 11 with nothing run and no value shown; the context and kubeconfig flags
    on each command; the copy colon rule; the top rows (a short line, another pod's row, a
    pod with no row, the two kinds); the version answer with and without a server; a key
    with a dot and one with a dash; the marker value absent from every argv, `Result`,
    writer and error of `SecretValue`; `MissingKeys`; `FromNow` on both clients (the argv,
    and the refusal with a `Tail`); `WorkloadLogs` (the argv, each kind, a kind outside the
    five, nothing run for a bad name or namespace).
15. Smoke rows (not run), beyond the T8 text: what kubectl says for a local `cp` path with a
    colon; the `SecretKeys` template on a Secret with no data and under `oc`; `SecretValue`
    for a key with a dot and one with a dash; `version -o json` under `oc` and with the
    server away; the `top pod` rows under `oc`; that kubectl prints nothing of a Secret on a
    refused or a missing read; `logs -f --tail 0` on kubectl, docker and podman; `logs
    <kind>/<name>` for each of the five kinds, and what kubectl says for a workload with two
    pods and for a cronjob.
16. Least privilege. `SecretKeys`, `CheckSecretKeys` and `SecretValue` need `get` on the one
    Secret. `Top` needs `list` on pod metrics in the namespace. `ServerVersion` needs only
    to reach the API server. Exec, copy and upload need `pods/exec`, and logs `pods/log`. No
    method escalates, and a refusal comes back for the tool to turn into its warning.
17. For the adoption plan. A: `ExecArgv`, `LogsArgv`, `InstallScript`, `RunStatusScript` and
    `attachShell` move to the `Pod` target (the status script's marker is on stdout, so
    `ExecOutput` reads it); `KubernetesTop` moves to `Pods` and `Top`, which also ends two
    faults of today's call (two `--pod` names fail, since `top pod` takes one, and under
    `--all` each row starts with a namespace column A's parser does not expect);
    `probeOperatorSecrets` moves to `CheckSecretKeys` and no longer reads the whole Secret.
    B: the transport's `Run`, `Output` and `OutputInput` move to `Exec` and `ExecOutput`,
    `interactiveExec` to `Attach`, `UploadFile` and `Download` to `CopyTo` and `CopyFrom`
    (the local name B builds from a remote base name is refused when it holds a colon),
    `Reachable` to `ServerVersion`, `readSecretKey` to `SecretValue` under B's own trim and
    control-character rule, and the `--tail` word to a count. Both tools map a typed
    `--tail 0` to `FromNow`, and A gains `-f` for `--follow` (point B). Each tool's `logs`
    goes by pods (point A): B's `OperatorLogs` moves from `logs deployment/<name>` to `Pods`
    and `Logs`, and the plan settles how a tool follows several pods at once.

As built (2026-12-10), beyond the points above:

- `CheckSecretKeys` with no key to check is refused before anything runs.
- A line of the `SecretKeys` answer that is white space alone is not blank, so it is
  `ErrUnanswered`.
- `SecretValue` trims the white space around the base64 answer before it decodes it, and
  wipes a partly decoded value when the decoding fails.
- `ServerVersion` returns no `Versions` for a command that failed, though kubectl printed
  its own version by then.
- `Upload` takes a nil body as an empty one, so the file is still created.
- The gates passed on the first run, with every T8 statement covered (99.9% in total).

### T9: `rbac.Run` and `nsgate.Read`

`rbac.Run(ctx, kc *kube.Client, p Probe) (runner.Result, error)` returns `*RefusedError` (also
`errors.Is(err, runner.ErrRefused)`, N61), `ErrUnanswered` with the login hint, or
`ErrNoContext`; the PRB class. `nsgate.Read(ctx, kc, ns) (Listing, runner.Result, error)` lists
every kind of `api-resources --verbs=list --namespaced -o name` with a metadata-only template
(Secret and ConfigMap values never leave kubectl, N49), `ErrPartial` when `api-resources` or one
kind is refused (the tool then keeps the namespace with a warning, the shipped gate rule);
`Occupants(Listing, Owned) []Object`, `DeleteProbe(ns)` (N51), the pure gate function (N54, open
16). Tests lifted from B `TestNamespaceOccupants*` (kept by name) and
`TestPreflightRefusalIsARefusedError`; new `TestReadMetadataOnly`, `TestReadPartialKeepsNamespace`,
`TestRunDeniedIsRefusedBothWays`. Smoke: the metadata template on a cluster with CRs,
`can-i delete namespaces/<ns>`.
Least privilege: reads only what the gate needs to decide whether to ask; any refusal keeps the
namespace.

#### T9 settled at its go-ahead (2026-12-10)

Approved 2026-12-10. The owner ruled the three points below that day and gave the build its
go-ahead once T8 was committed.

Checked against the shipped code (`kube/rbac/rbac.go`, `kube/nsgate/nsgate.go`, `kube/client.go`
`Run` and `Output`, `kube/version.go` as the model of a failure turned into `ErrUnanswered`,
`internal/clientcore` `AnyExit`, `confirm/prompter.go`), the recorded decisions (docs/todo.md
item 1, "gdu 1"; review points N18, N49, N51, N53, N54, N55 and N61; open point 16), the tools'
call sites (A, branch `adopt/go-deploy-utility`: `internal/runner/runner.go` `CheckProbe` and
the preflight, `cmd/solmq-conn-util/namespace.go`; B, `main`: `internal/k8s/preflight.go`,
`internal/cli/ops_k8s.go`) and the source of kubectl and the API server for six behaviours (how
`auth can-i` picks the review's namespace, its answers and exit codes, the request attributes
of a namespace delete, `get` with several kinds when one fails, the go-template printer on a
failed template, `api-resources` on a partial discovery), read 2026-12-10 and not run on a
cluster. Where these points differ from the T9 text above, they win.

Owner points:

- **A. Labels in the gate.** Ruled 2026-12-10: the gate reads no label, and every namespace
  takes a yes and then the typed namespace name. The decision of 2026-11-14 (a labelled
  namespace takes one yes; an object carrying the tool's labels does not count) met the
  names-only ruling of 2026-12-09 and T7 point B, and the owner chose names only. The labels
  are still written (R3 to R5). `NamespaceLabels` stays unbuilt, N53 is not built, and N55's
  `Owned` value is a plain `[]kube.Object`.
- **B. The discount list of the wider listing.** Ruled 2026-12-10: built now with the short
  list of point 9, and corrected at smoke. The decision of 2026-11-14 left the list to be
  "fixed against a live namespace", and no cluster is available. A wrong guess keeps a
  namespace and never deletes one.
- **C. The typed-name question.** Ruled 2026-12-10: built in T9 as `confirm.Prompter.AskName`
  (point 12). The `Gate` rewrite of N18 is not part of T9.

Settled:

1. **`kube` gains three names.** `RunOptions.AnyExit`: read by `Output` only; a command that
   started and exited non-zero returns the stdout it wrote together with the error.
   `Object{Kind, Name}` with `String()`, the lower-case kind, a slash and the name (N55);
   `nsgate.Object` becomes an alias of it. `ValidResource(s) bool`: a resource name as
   `api-resources -o name` prints it and `auth can-i` takes it, at most 253 characters of
   lower-case letters, digits, `-` and `.`, with a letter or digit at each end.
2. **`rbac.Run(ctx, kc, p)` is not the PRB class.** The verdict is on stdout and kubectl exits
   1 on "no", so the run keeps stdout on a non-zero exit: `kc.With(nil, nil).Output` with
   `AnyExit`. Neither stream reaches a writer; the stderr tail stays in the error.
3. **What `Run` refuses before anything runs** (`ErrNotStarted`, the value never shown): a nil
   client; a `Verb` that is not lower-case letters; a `Resource` that fails
   `kube.ValidResource`; a set `Name` that fails `charset.CheckValue`, holds a `/` or starts
   with `-`; a set `Subresource` that is not lower-case letters; a set `Namespace` that fails
   `kube.ValidLabel`.
4. **What `Run` returns**, read from the last non-empty line of stdout (`Answer`):
   - nil for an exit 0 that answered `yes`;
   - a `*RefusedError` for a refusal (`Refused`), whatever the exit code;
   - the core's error unchanged when the command did not run to a non-zero exit (never
     started, cancelled, or `runner.Echo`, which is `ErrUnanswered`);
   - `ErrUnanswered` keeping the code and stderr, with the shipped login hint, when it exited
     non-zero with no verdict, whatever kind the core gave the failure;
   - `ErrUnanswered` with the shipped "could not read the answer" text for an exit 0 with no
     `yes`.
   `runner.ErrNoContext` is not promised: kubectl has no dependable wording for it on this
   command. `Run` and `Check` share their wording through unexported helpers.
5. **`*RefusedError` answers `errors.Is(err, runner.ErrRefused)`** through an `Is` method (N61).
6. **A named namespace is asked in itself.** A probe of `namespaces` with a `Name` is written
   `auth can-i <verb> namespaces/<name> -n <name>`, and its refusal names that namespace and a
   role binding. The API server gives a request on `namespaces/<name>` the namespace `<name>`,
   and `can-i` sends `-n` as it is for a cluster-scoped resource. The `--all-namespaces` form
   asks about every namespace and refuses an identity that may delete only this one. kubectl
   prints "resource 'namespaces' is not namespace scoped" on stderr each time, which point 2
   keeps off the terminal. `CanI` and `Run` write their argv through one unexported function,
   so `CanI` changes for this one combination, which no tool writes today. Every other probe
   is written as before.
7. **`nsgate.DeleteProbeFor(ns)`** is `Probe{Verb: "delete", Resource: "namespaces", Name: ns}`
   (N51). `DeleteProbe()` stays until adoption, so A and B keep compiling; the adoption step
   removes it and renames the new one to the approved `DeleteProbe(ns)`.
8. **`nsgate.Read(ctx, kc, ns) (Listing, runner.Result, error)`** makes two quiet calls.
   - `api-resources --verbs=list --namespaced -o name`. Each non-empty line must pass
     `kube.ValidResource`; none, or one that fails, is `ErrUnanswered`. A non-zero exit is
     `ErrPartial` even when lines were printed (kubectl prints what it found when one API
     group is down).
   - `get <kinds, comma-joined> -n <ns> --allow-missing-template-keys=true
     -o go-template=<the template>`. A non-zero exit is `ErrPartial`: kubectl prints what it
     could read and then fails when one kind is refused.
   - Refused before anything runs: a nil client, and a namespace that fails `kube.ValidLabel`.
   - Under `runner.Echo` the core's `ErrUnanswered` is returned unchanged.
   - With any error the `Listing` is the zero value: a partial listing is never judged.
9. **`Listing.Occupants(owned []kube.Object) []kube.Object`**, sorted by `String()` and without
   repeats (an Event is listed under two API groups). None of these counts:
   - an object being deleted;
   - an Event (`v1` or the group `events.k8s.io`), a LimitRange or a ResourceQuota (`v1`);
   - ConfigMap `kube-root-ca.crt`, ServiceAccount `default` and the default service
     account's token Secret (`v1`);
   - a PodMetrics (group `metrics.k8s.io`): a view of a Pod, which is listed itself;
   - an Endpoints (`v1`) named as a Service in `owned`, or as a listed Service that does not
     count;
   - an object in `owned`, by kind in any case and name, in any API group, as today;
   - the ownerReference chain, as today.
   The built-in rows are held to their API group, so a custom resource of kind `Event` in
   another group counts. No label is read (point A). A nil `owned` counts the deployment's
   objects too. What a platform adds to every namespace (OpenShift, a service mesh) counts
   and is named in the warning; today's narrow listing keeps the namespace there too.
   `Occupants(out, owned)` and `List` stay unchanged until adoption, with a "Replaced by"
   line.
10. **The listing template** is one unexported constant, and it cannot fail on an absent
    field. When a template fails, kubectl prints the raw objects, Secret values included, to
    stdout (read from its source).
    - It uses only `range`, `with`, `if eq` on a range key, `printf "%q"` and string
      constants; no `index`, and no field chain through a field that may be absent.
    - It holds no control character: a newline is `{{"\n"}}` and a tab `{{"\t"}}`.
    - It prints the top kind on the first line (it must be `List`), one line per object and a
      fixed last line, so a cut answer is told from an empty namespace.
    - Per object: apiVersion, kind, name, uid, deletionTimestamp, each owner's kind, name and
      uid, the value of the one annotation `kubernetes.io/service-account.name`, and the
      top-level `type`. Fields are split by tabs and every value is quoted with `%q`, so a
      name holding a tab or a newline stays one field on one line.
    - It never names `data`, `stringData`, `binaryData` or any other annotation (the
      last-applied one holds a whole object).
    `Read` wipes the answer on every path and shows none of it in an error. No first or last
    line, a top kind that is not `List`, a line that does not parse, or an object with no kind
    or name is `ErrUnanswered`.
11. **`nsgate.Decide(f Facts) (Action, string)`** is the pure question table (N54, open 16).
    `Facts{Terminal, NoPrompt, DeleteNamespace bool}`; `Action` is `Keep` (the zero value),
    `Delete` or `Ask`. With point A there is no "ask once", so it is not built.

    | `--no-prompt` | `--delete-namespace` | terminal | action |
    | --- | --- | --- | --- |
    | yes | yes | either | `Delete`, without asking |
    | yes | no | either | `Keep` |
    | no | either | yes | `Ask`: a yes, then the typed namespace name |
    | no | either | no | `Keep` |

    The string is the reason of a `Keep` and names both flags from `confirm.NoPromptName` and
    `nsgate.DeleteNamespaceName` (`"delete-namespace"`, ruled 2026-12-06), so `nsgate` imports
    `confirm`. `generate`'s warning does not change the rows.
12. **`confirm.Prompter.AskName(prompt, want string) (matched, answered bool, err error)`**
    (point C). On a non-terminal it returns a `*NotTerminalError` without writing or reading.
    `matched` is true only when the trimmed reply equals `want` exactly, case included; an
    empty `want` never matches. It reads through the run's one buffered reader, so it follows
    an `Ask`. The tool words both questions.
13. **The gate's order changes**, and the package doc of `nsgate` is rewritten to it:
    `Decide` first; then `Protected`; `Read` and `Occupants`; `rbac.Run` of
    `DeleteProbeFor(ns)`; the questions; `kube.Client.DeleteNamespace`. A `Keep` from `Decide`
    ends the gate before anything is read or probed. Every way out short of a confirmed delete
    keeps the namespace and fails nothing.
14. **Least privilege.** `Run` needs only the right to create a self subject access review,
    which every authenticated identity has. `Read` needs `list` on every listable kind in the
    one namespace, and an identity without it is never offered the namespace (decided
    2026-11-14). `Read` runs only when `Decide` does not keep. Secret and ConfigMap values
    stay inside kubectl.
15. **Kept and marked.** `Answer`, `Refused` and `Verdict` stay (M15). `CanI`, `Check`, `List`,
    `Occupants(out, owned)` and `DeleteProbe()` say "Replaced by" and go at adoption.
16. **Tests.** Lifted from B and kept by name: `TestNamespaceOccupants*` and
    `TestPreflightRefusalIsARefusedError`. New: `TestReadMetadataOnly`,
    `TestReadPartialKeepsNamespace`, `TestRunDeniedIsRefusedBothWays`, and one per refusal,
    outcome and table row above. The template constant is executed in the tests with Go's
    `text/template` over JSON fixtures decoded the way kubectl decodes them: a usual list;
    items missing each optional field; a Secret and a ConfigMap with values and the
    last-applied annotation, whose values must not appear; names holding a tab, a newline and
    a quote.
17. **Smoke** (parked with the rest): `can-i delete namespaces/<ns>` for an identity with a
    grant in the namespace only, and for one with none; the template on a cluster with custom
    resources and a Secret; a fresh namespace under the wider list; one refused kind;
    `api-resources` with an API group down; the line format of `-o name`.
18. **For the adoption plan.** Both tools register `--delete-namespace` under
    `nsgate.DeleteNamespaceName`. `--no-prompt` alone no longer deletes a namespace (decided
    2026-11-14; both tools delete on it today). A's `CheckProbe`, B's `preflightOne` and
    `canI` move to `rbac.Run` (B's "skipped (preview)" is the `ErrUnanswered` of an echo).
    Both gates move to the order of point 13 and ask the typed name through `AskName`. The
    parity body's rule 9 is rewritten. B's operator namespace is never deleted, which stays
    in B.

As built (2026-12-10), beyond the points above:

- A probe of one named namespace ignores `AllNamespaces`: it is always asked in that
  namespace.
- An error `Run` or `Read` passes on unchanged (never started, cancelled, an echo) keeps the
  client's `Op`; the ones they build carry `auth can-i`, `api-resources` or `get`.
- `Listing.Occupants` drops a repeat by kind and name, whatever the API group, since the
  warning prints both the same way.
- A top-level `type` that is not a string (a custom resource may hold any value there) reads
  as absent.
- `Action` has no `String`, as `confirm.Form` and `kube.NamespaceState` have none.
- `nsgate.Object` being an alias, vet now reports an unkeyed `nsgate.Object{...}` literal as
  one of another package's struct. M's own test file had five and they are keyed now; both
  tools write keyed literals (checked 2026-12-10).
- The first gate run failed vet on those literals and on one line gofmt wanted split; both
  were fixed and every later run passed, with every T9 statement covered (99.9% in total).

## Open points for the owner

Each has a recommendation and its reason. None is decided silently.

1. **Executor split and fold.** T7 and T8 as two parts, T3 and T4 as two parts (recommended).
   Reason: kube is 27 of 71 operations; R5b was the largest review so far at 29 names. Fold T7 and
   T8 only if the owner wants one kube gate.
2. **When the builders go private.** At the last adoption step, as R3 open 5 did (recommended).
   Reason: both tools call every builder today (A 14 files of `runner`, B 38; `kube` 7 and 17), so
   making one private in M breaks them through `go.work` at once. The alternative (private at
   each T part) forces a tool commit per part and makes the tools' tests fail between parts. The
   price: each builder's doc says "replaced by Client.X" for the whole build.
3. **Stderr capture against a live terminal.** Tee stderr into `Error.Stderr` only when the
   writer is not a character device (recommended). Reason: capturing needs a pipe, which turns off
   docker's
   pull progress bars and `kubectl rollout status` redraw; a terminal operator already saw the text.
   Cost: `Error.Stderr` is empty in that one case, said in its doc. Alternative: always tee (loses
   the live terminal), never tee (loses `Forbidden` detection).
4. **`Error()` text and stderr (X12).** Include the last non-empty line of cleaned stderr in
   `Error()` only when `Setup.Stderr` is nil (recommended). Reason: no repeat for a tool that
   printed it, no loss for one that discards it. Alternative: never include (a tool that
   discards stderr loses today's `<cmd>: <output>`), always include (repeated text).
5. **What `Result` holds.** `Argv`, `Stdin` count and `EnvKeys` as fields (recommended), `String()`
   renders the Echo form. Reason: the catalogue says "stdin as a byte count, env values masked" in
   `Argv`, which would put a non-token in an argv slice a test could execute. Alternative: the
   catalogue's three fields only, with the description folded into `Argv`.
6. **Where the no-prompt pair lives (N10).** `confirm.NoPromptName`, beside the existing
   `confirm.DefaultNoPromptFlag` (recommended). Reason: it exists; `execguard` is the command
   guard and N10 removed `--allow-command` from it.
7. **The character package (N12).** A new public `charset` with `execguard` re-exporting until
   adoption (recommended). Reason: 26 tool lines call `execguard.IsControl`, `UnsafeChars`,
   `PathSeparators` (grep of both tools); a move now breaks them. Alternative: leave the rules in
   `execguard` and make `runner` import it (it already does for `UnsafeChars`): simpler, but then
   `runner` depends on the command rules E24 removes.
8. **What of `execguard` goes with E24 (X19).** At the last adoption step: `Rules`, `Approvals`,
   `Approve`, `ApproveFlag`, `Check` and its token, binary and flag-shape code (recommended: all
   of it); stays: `CheckValue`, `CheckHostPath`, the character rules. Reason: a closed word list
   cannot name an escalator, so the 22-name ban has nothing left to guard; the sources list only
   the keys that go, not the code. Alternative: keep `Check` for `Run`'s program (no: the
   program is the fixed word).
9. **CRDs in a remove (X18) and `DeleteNamed`.** `DeleteNamed` refuses `customresourcedefinition`
   and `namespace` (START-class); `Delete` refuses a stream holding either kind, scanning `kind:` at
   column 0 with the K16 splitter (recommended). Reason: K4 says a CRD is never deleted, K9 refuses
   a Namespace in a stream, and `Refs` already leaves both out; the client should not be the
   place they sneak back in. Alternative: refuse in the tool only.
10. **Compose `standalone` with a context (X21).** Refuse the combination in `New` until a smoke
    row proves `docker-compose` takes the context (recommended). Reason: not verified from the
    sources, and a silent ignore would run against the wrong engine.
11. **K16 scan home (M13).** `kubernetes.Objects(stream []byte)` style scan in `kubernetes`,
    exported for `generate` to warn, called by `kube.Client.Apply` (recommended). Reason:
    `ObjectLimit` is
    there, and `kube` importing `kubernetes` adds no cycle. Alternative: a private copy in `kube`
    and the exported check in `kubernetes`: two scans.
12. **`podman.IDMaps` and secret labels (M10, M19).** `IDMaps` lives in `podman`, `rootless`
    imports `podman` (recommended); `CreateSecret` and `ListLabelled` take `workload.Identity`
    and check labels for `SinkQuadlet` (recommended). Reason: one source of the five keys;
    A and B pass what they pass to the renderers. Alternative: `[]workload.Label`, which lets a
    tool write a label no renderer writes.
13. **The terminal facts (N16).** Move `watch`'s VT code and `confirm.IsCharDevice` into
    `internal/terminal`, both delegating (recommended). Reason: one definition; the three copies are
    each right but would drift. Cost: a pure refactor of shipped, tested code.
14. **`CheckSecretKeys` and a refused read.** Return a `Refused` error and let the tool warn
    (recommended). Reason: ruling 4 and design 3.3 rule 2 say a refusal is never turned into a
    warning by M; the catalogue says "REF is a warning and does not block (least privilege)",
    which is the tool's policy, not M's. Also `rbac.Verdict` (M15): keep it through T9, drop at
    adoption with the mapping nil/`RefusedError`/`ErrUnanswered`.
15. **Refuse a Secret read through `Get` (X9).** Yes: `Get` refuses `secret` and `secrets` unless
    `-o name` (recommended). Reason: `SecretKeys` and `SecretValue` are the safe forms and ruling
    1 keeps stdout from the writer only for methods that answer; `Get` with `-o json` returns raw
    bytes to the tool. Risk: a call site in the tools reads one that way (grep at T7's go-ahead).
16. **The namespace gate's question table (N54, review item 6).** The pure gate function takes the
    table as data; T9 builds only the function and its tests, with the table rows the shipped gate
    already has (protected, occupants, probe, prompt). Whether `generate`'s warning and the owner's
    `--delete-namespace` flag name (review item 4) change the rows is not decided; settle before T9.
    Ruled 2026-12-06: the flag name belongs to M as common behaviour. T9 adds
    `nsgate.DeleteNamespaceName = "delete-namespace"`, mirroring `confirm.NoPromptName`. M
    registers no flag, so each tool registers it under that name, and the gate's refusal names
    both flags from M's constants. Whether `generate`'s warning changes the rows is settled in
    T9's go-ahead note.
17. **Root deploying for a rootless user (review item 11).** Settle before T3 to T5 are approved.
    Ruled 2026-12-06: not built, and no `Config` field is added. Neither tool's env file has a
    setting for it. Both refuse root without `rootful: true` and tell the operator to run as the
    rootless user (A and B docs/configuration.md, the `rootful` row). At adoption, A's "not
    built yet" becomes "not supported". The reason given below was too strong: adding a field
    to a struct does not break callers under Go's compatibility rules, so if the feature is
    wanted after v1.0.0 it can come in a minor release.
    The recorded later step needs a way to run podman and `systemctl --user` as another user,
    which every such mechanism (`sudo -u`, `runuser`, `machinectl shell`) conflicts with the
    no-escalation rule and with `execguard`'s 22-name ban; `systemctl --machine=<user>@.host` is the
    one that is not an escalator. If it is wanted, `systemd.Config` gains a field and `podman`
    needs one. Reason to ask now: a `Config` field added after the tag is a break.
18. **nerdctl (X14).** `Engine` stays Docker or Podman, `CLI` picks the program; nerdctl runs as
    Docker with its own program name and a `Title` of `nerdctl` (recommended: draft of the
    catalogue). Alternative: a third `Engine` value, which would add a branch to every engine
    switch.
19. **Remote docker engine (X17).** Add `containercli.Client.Endpoint(ctx) (string, Result,
    error)` reading the selected context's host (docker only; podman is local), so each tool can
    refuse a bind-mount source (recommended). Reason: the flatten review needs the check in both
    tools and no M piece reads it. Alternative: the tool over `Output`.
20. **Pull policy words (X20).** `missing` and compose's `if_not_present` behave alike; `newer`,
    `daily`, `weekly`, `every_<d>` pull nothing and let the engine decide; the switch lives in M
    (recommended). Reason: the sources list only these words and M owns the word list.
21. **Catalogue section 7's remaining X points** answered as the catalogue drafts them: X1 (`Target`
    includes `Logs`, with `LogOptions` common and the namespace and container in the bound value;
    recommended), X2, X3, X4, X5, X7 (`Duration`), X8, X10, X13, X16, with one change: X13's control
    check goes in the core and not in `Cmd.Check` (M29). X11 is closed by M26.

## Docs edits across the whole plan

docs/developer.md (rules table above, build-table rows T1 to T9, layout, five walkthroughs),
CLAUDE.md (one sentence), README (package rows), docs/test.md per part, docs/smoke.md (a "T" section
per
part, "not yet run"), package docs (four sentences), the catalogue (a status line that T shipped
and the mismatch table, M1 to M30, as its corrections), the design note section 11 (a pointer to
this plan, as R5 did) and docs/todo.md (items 2, 4, 6, 7 and 12 note the T part that carries them).
No change to the parity body here.

## Road to the breaking tag

Facts: M is at v0.1.3 (tags v0.1.0 to v0.1.3). The next tag is the breaking one, v1.0.0 (owner
2026-12-06; the owner tags it, never an agent), and it comes much later. A v1 tag keeps the
module path. After it, a break needs the path `github.com/hafio/go-deploy-utility/v2`, so every
removal must land before v1.0.0. Both tools merged S1 to S9 and pin v0.1.3 on main ("Where the
tools stand"). Status words: decided (the owner ruled), drafted (a design text exists, not
built), not designed.

| # | Piece | Repo | Status |
| --- | --- | --- | --- |
| 1 | Review and approval of this plan, with open points 1 to 22 | M | decided (approved 2026-12-06) |
| 2 | Review item 11: root for a rootless user (open 17); item 4 leftovers (version reader, `--delete-namespace` flag owner); item 6 gate table (open 16) | M, then A and B docs | decided 2026-12-06: open 17 not built, the flag name in M (open 16); the version reader is R5a's `internal/libver`; the rest of the gate rows at T9's go-ahead |
| 3 | T1, T2 (set-up, writers, Run and Output, attach) | M | built (T1 `d4e0f71`, T2 `a6a6edd`) |
| 4 | T3 to T9 (the clients) | M | built, each with a go-ahead note (T3 `4908b08`, T4 `283a1ea`, T5 `91d5801`, T6 `4816715`, T7 `1bdf889`, T8 `20f88cc`, T9 `5a7c8c7`, 2026-12-10) |
| 5 | S11 and gdu 7: one atomic write for every `generate` output and installed file (temp file, rename, mode by umask, symlink refused), checked on Windows (review item 9) | M, used by A and B | built 2026-12-10 as `atomicfile` ([plan W](2026-12-10-plan-atomic-write.md)): the owner ruled the name, a failed rename on Windows fails at once, and a reader form; the Windows rows first run in the tag pipeline |
| 6 | gdu 5 (one diff helper beside `artifacttest`), gdu 8 (a test-catalogue gate) and gdu 13 (the watch loop ends on a usage error) | M | built 2026-12-10 as `goldentest`, `cataloguetest` and a change to `watch` ([plan X](2026-12-10-plan-diff-catalogue-watch.md)): the owner answered the three open points, the diff's shape, the catalogue layout and nothing for the watch |
| 7 | Review item 5: package inventory and import graph for everything proposed | M | built 2026-12-11 ([plan Y](2026-12-10-plan-package-table.md)): the merged table "Packages and imports" in docs/developer.md, and a root test that fails when it and the code disagree |
| 7a | gdu 2: the `tilde` package, the leading-`~` expansion both tools share, with the home directory an argument (decided 2026-11-13 to 2026-11-15) | M | built 2026-12-11 ([plan Z](2026-12-11-plan-tilde.md)): one function, `tilde.Expand`, for path keys only (owner 2026-12-11); given this row on 2026-12-11 ([plan Y](2026-12-10-plan-package-table.md), "Accepted and not built", home 7a) |
| 8 | Review item 10: sweep of both tools for parallel code (B `internal/output`, the two `examples` packages, the `generate` writer); decides the `output` package; and, since 2026-12-11, every accepted addition that no plan built ([plan Y](2026-12-10-plan-package-table.md), "Accepted and not built", home 8: N72, N73, N75, the rest of N74, N20, N22, N63, N64, N1, part of N7, the rest of N12, and five closing bullets), each ruled with both tools read: before v1, after v1, or dropped | A and B read-only, then M | swept and ruled 2026-12-11 ([plan AA](2026-12-11-plan-sweep.md)): the `output` package is lifted, tidied and used by both tools; six items and the test support are built before v1; eight items are dropped; the unit file and service names were found built (R4). The six items and the test support are built 2026-12-11 ([plan AB](2026-12-11-plan-additions.md)); the `output` package is built 2026-12-11 ([plan AC](2026-12-11-plan-output.md)) with the look the owner ruled; both tools move their printing to it at adoption |
| 9 | The flatten of the env file (gdu 19, E1 to E25, ruling 11): [../review/2026-11-17-env-layout.md](../review/2026-11-17-env-layout.md); every key decided by 2026-11-27 (docs/todo.md item 19) | A and B | decided (the owner approved the layout 2026-12-06); building it is part of 11. **Reviewed by the owner 2026-12-12 (rulings at the end of this cell).** As it stood on 2026-12-11: the alignment check of 2026-12-09 found the approved layout not yet near-identical and made proposals that would change it. P1 is ruled yes (2026-12-10): one `resources` block under `docker` and under `podman` holds `memory` and `cpuset`, B's `monitorCpuset` moves into it, B has no `resources.cpu` and gains a check that `cpuset` names as many CPUs as the tier needs. P4 is a correction of the record (B has no `kubernetes.resources.cpu`). Awaiting a ruling: P2, one `kubernetes.runAs` key in place of `securityContext` and `containerSecurity` (reverses E22); P3, one `kubernetes.service.ports` list in both tools, A's `enabled` and `port` go (reverses part of E15); P5, in A a block of connector properties keeps kebab-case for every key in it (narrows E1); P6, the shared keys become typed blocks in M that both tools embed (reverses "config stays in each tool", 2026-11-15). All four are needed before 11 is written **Ruled 2026-12-12:** P2 no change (E22 stays: four keys on Kubernetes); P3 a `ports` list in both tools (A's `enabled` and `port` go), with the two field names open as choice K (B's `servicePort` and `containerPort` are the names of the operator's `PubSubPlusEventBroker` resource, a Kubernetes Service says `port` and `targetPort`); P5 yes; P6 yes, typed blocks in M for the common keys, and for optional keys too, as a library for A, B and others. The owner's rule of the same day: "for sections under platform, I want to stick as close as possible to the platform's original format"; how far it reaches is open as choice F (the approved docker and podman keys are the tools' own words, not the compose file's or the quadlet unit's). Both choices are in erika-fb-tmp/env-alignment/ (files 08 and 09), and both were ruled the same day: K2 (the entries of `kubernetes.service.ports` carry `port` and `targetPort` in both tools, and B maps them to the operator's names) and F1, as the owner clarified it ("kubernetes will take its original keywords. for new key words, we will decide separately"): Kubernetes keys take Kubernetes' own words, the approved docker and podman keys stay, a new key is decided when it comes up; A's `readOnlyRoot` on Kubernetes becomes `containerSecurity.readOnlyRootFilesystem`. Next: the plan for the shared env package in M (P6), before 11. |
| 10 | Review item 8: the three edit lists (parity body, docs/developer.md and package docs, docs/test.md and smoke rows); this plan gives the second and third for the clients; since 2026-12-11 also the document lines of [plan Y](2026-12-10-plan-package-table.md), "Accepted and not built", home 10 (N5, the S1 doc lists, the parity rows of N8, N43, N63 and gdu 1, 3, 6, 9, 10, 11, 12, 14, 19, rule 5 and rule 13), and the parity row for the expansion rule of gdu 2 ([plan Z](2026-12-11-plan-tilde.md)) | M, A and B docs | drafted 2026-12-11 as [plan AD](2026-12-11-plan-edit-lists.md): the parity wording is written there and applied in 15; M's own docs, the page `docs/deny-lists.md` with its root gate, and the smoke rows are built; every exit code of both tools is in its appendix; ruled 2026-12-12: the summary line of a check list (a dashed `summary` line and one closing line with every tally), every probe and the engine check stay, and both tools take the same exit codes; ruled M1 on 2026-12-12 (`output` counts and prints the summary, and a shared check `exitcode/exitcodetest`), drafted as [plan AE](2026-12-12-plan-exit-contract.md) approved 2026-12-12 with R1 (a report ends with the summary too) and S1 (eight rows in the shared check), and built and gated the same day (cov 99.9%, 139 files and 1199 functions) |
| 10a | P6: the env keys both tools share as typed blocks in the module (package `envblock`, with `envblock/envblocktest`): one block per mapping node, one check and one mapping per platform, a pinned key tree, a helper each tool runs against its own strict decoder, the page `docs/env-keys.md` with its root gate; with it, a list of named ports on `kubernetes.Service` (K2), the clients' Config rules callable without a client, one compose project rule, `workload.ParseID` and `Image.CheckPart` | M | approved 2026-12-12 as [plan AF](2026-12-12-plan-env-blocks.md), with the owner's four answers (the name `envblock`; `healthCheck`, `kubernetes.replicas`, `kubernetes.resources.cpu` and `containerSecurity.readOnlyRootFilesystem` as optional keys; Kubernetes identity in pairs in v1; one scratch check of yaml.v3 run by the session, which passed); built and gated 2026-12-12 (cov 99.9%, 148 test files and 1260 test functions) |
| 10b | What the module cannot write, or wrongly refuses, for the tools as they are today: `cpu` on docker and podman (one `Spec.CPU` for the three sinks), extra hosts (`Spec.ExtraHosts` and the optional top-level key `extraHosts`), and the points found by the read of road piece 11 (the writer's YAML layout, env variable names with `-` and `.`, host names with `_`, `Network=` on quadlet when the mode is absent, a name on a Kubernetes container port, the readiness probe's first delay, the text of `notice.VersionBlock`) | M | not designed; `cpu` and extra hosts are ruled (owner 2026-12-12: both live in M, `cpu` may be stated with `cpuset`, one top-level list `extraHosts`); the other seven were choices 3 to 9 of [plan AH](2026-12-12-plan-adoption.md), answered the same day (generated YAML follows the owner's layout rule, M accepts `-` and `.` in a container's env variable names, host names do not change, `Network=private`, an optional port name, an optional readiness delay, the owner's `version` look of 2026-12-09); drafted 2026-12-12 as [plan AG](2026-12-12-plan-module-gaps.md), approved, built and gated the same day (cov 99.9%, 150 files and 1275 functions) |
| 10c | The podman floor, `AddHost=` and `host-gateway` on Kubernetes (an error in `validate`, left out without a word elsewhere): the common floor `podman.Floor` (5.3) with `podman.CheckFloor` and `Client.Version`, and extra hosts on podman written as `AddHost=` lines (owner 2026-12-12: M maintains the common floor, a tool adheres or deviates; `validate` errors, `deploy` warns) | M | done: drafted 2026-12-12 as [plan AI](2026-12-12-plan-podman-floor.md), approved, built and gated 2026-12-13 (cov 99.9%, 151 files and 1286 functions) |
| 11 | Adoption plan for A and B, one round per tool (open 22), drafted after this plan's approval (renderer adoption, labels, config keys, clients, builders private, the removals M3, M7, M12, M15, M17 and the `execguard` rules); since 2026-12-11 also every accepted removal, rename, move and message change that no plan built ([plan Y](2026-12-10-plan-package-table.md), "Accepted and not built", home 11: N18, N19, N23, N24, N35, N36, N37, N66 to N70, the three CR-0001 removals, the `confirm` and wording bullets, `quadlet.Secret` and the N25 helpers, the rest of the M table), and, as its own question to the owner, what replaces the label method of gdu 16 and 18; since [plan Z](2026-12-11-plan-tilde.md) also its list "For road piece 11": both tools call `tilde.Expand` for their path keys, A drops `spec.Expand`, B's mate-site command key takes the structured keys of E24, and `execguard`, empty after adoption, is removed (each put to the owner there) | A and B, M plan | drafted 2026-12-12 as [plan AH](2026-12-12-plan-adoption.md), its shape approved 2026-12-13: both rounds run on a branch (owner 2026-12-12), M only adds during the round and removes in a last step; steps 0 to 6 built and committed in M, A and B (the last 2026-12-19: M e85adeb, A c273ebf, B b87d380); the last step drafted 2026-12-19 in [the last step](2026-12-19-plan-adoption-last-step.md), approved and built in four gated stages 2026-12-20; done, pending the owner's commits |
| 12 | Renderer adoption: `compose.File`, `quadlet.Unit`, `kubernetes.Manifest`, the lib annotation stamped in each tool's `build` task, `Identity`, goldens changed once | A, B | done: plan AH step 2 ([step 2](2026-12-14-plan-adoption-step-2.md)), and the Namespace a deploy creates in its [last step](2026-12-19-plan-adoption-last-step.md) |
| 13 | Client adoption: both tools replace their wrappers with the clients; builders go private (open 2) | A, B | done: plan AH steps 3 to 5, and the builders go private in its [last step](2026-12-19-plan-adoption-last-step.md) |
| 14 | Review item 7 and design note 9.3 step 3: the new-tool guide and the example tool as a nested module, gated how (every dev-script task runs on `./...` from the root) | M | built 2026-12-20 with [plan AK](2026-12-20-plan-new-tool-guide.md): `docs/user-guide.md` and the example `examples/minitool`, gated by the dev scripts |
| 15 | `docs/parity.md` in both tools through `paritydoc.Check`; `scripts/dev-all.sh pin v1.0.0` | M, A, B | decided (docs/consuming.md); the body edits are list 1 of [plan AD](2026-12-11-plan-edit-lists.md), applied here in one step |
| 15a | The dev scripts and CI: CR-0016 to CR-0020 (decided 2026-11-14, home init-devops) and gdu 15 (`--local`; decided 2026-11-14 to follow the tag) | M scripts, the init-devops skill | the part before the tag built 2026-12-20 ([plan AL](2026-12-20-plan-dev-scripts-ci.md): CR-0016 to CR-0020, the workflows, two skeleton fixes); `--local` and the tools' scripts follow the tag |
| 16 | Real-engine smoke rows (S7 to S9, R3 and R4, R5, T): all parked "not yet run"; the owner is reminded before any tag | M, A, B hosts | drafted, not run |
| 17 | The tag: `dev-all.sh regen all scan cov` green in all three, `GOWORK=off ./scripts/dev.sh full` on a clean checkout, then the owner tags, then `resolve`, then `GOWORK=off all scan`, then merge | M, A, B | decided (docs/consuming.md) |

Proposed order: 1, 2 (before T3 is approved), 3, then 4 in the part order; 5 to 8 run beside 4 (they
share no file with it) and finish before 11; 9 must be decided before 11 because the renderers
and clients take each tool's config and map it once (docs/todo.md, order of work); 10 and 7 are
written once 4 is built; 11 after 8, 9 and 10; 12 and 13 together after 4, in one round per tool
(open point 22 below); 14 after 4 and 12; 15 to 17 last. Pieces 12 and 13 touch different
files (artifact producers, and execution wrappers), so within the round they can run in either
order.

Added 2026-12-11 (owner: "Add them to build plan as per your proposal then. Make sure
everything gets included."): 7a comes before 11. 15a is placed at its go-ahead, before 17 or
after the tag. The additions to rows 8, 10 and 11 name where each accepted and unbuilt item is
put to the owner; none is approved for building by its row.

Ruled 2026-12-09 (owner): before v1.0.0 the module holds only what A and B need, and anything
else comes after it. The owner also wants the changes simplified and the two tools aligned,
starting with the env file. What this moves out of the road above (six of the seven Kubernetes
kinds, piece 14, the `output` package of piece 8, piece 7, and the client methods with no caller
in either tool) is proposed, not ruled; until the owner rules on that list, the table stands.

### Open point 22: when each tool adopts

Because S1 to S9 are done, the options are:

- A: one adoption round after M is complete (renderers, labels, clients, keys): one
  `adopt-go-deploy-utility` branch per tool, one smoke round, one set of golden changes. This is
  design note section 6 answer 4 read literally.
- B: two rounds on one branch per tool, renderers and labels and keys first (they need only R1 to
  R5, all built), clients second, one merge and one tag after both.
- C: adopt the renderers now, tag them as v0.2.0, and the clients as v0.3.0.

The double churn of adopting in two rounds is smaller than it looks. A tool adopted the builders
in S4 to S9, and the clients replace those wrappers once whichever round they land in; no new
builder is proposed, so nothing is adopted now that later goes private. The renderers touch
the artifact producers (A `internal/dockergen`, `podmangen`, `render`, `deploy`, `yamlwriter`; B
`internal/render`) and the clients touch the executors (A `internal/runner`, B `internal/container`
and `internal/k8s`); the two meet only where a rendered byte string is handed to `ComposeUp`,
`Apply` or `CreateSecret`, a few call sites. The cost of B is a second round of review and smoke on
real engines, which the smoke list needs anyway; its gain is that renderer smoke can start now,
while T is being built, and a bug in the artifacts is found before the clients depend on them. C
contradicts the owner's "everything before the new tag" and the design note's one tag, so it is
listed and not recommended.

Recommendation: B. Reason: the same two weeks of owner smoke time are used in parallel with the T
parts instead of after them; labels change every artifact once (so each service restarts once, as
section 6 wants); and nothing is adopted twice. A is acceptable if the owner prefers one review of
each tool. Whichever is chosen, one tag, one merge and `go.work` until the tag exists
(docs/consuming.md): the tools link to this checkout, so no intermediate tag is needed.

Ruled 2026-12-06: A. Each tool gets one adoption round, on a new `adopt-go-deploy-utility`
branch cut from main, once M is complete (T9 gated, with pieces 5 to 8 and 10). Renderers,
labels, keys and clients land together, with one smoke round and one set of golden changes per
tool. No piece of A or B changes before then.

### What "ready" means per tool

For A (solmq-conn-util) and B (solace-util), each on its `adopt-go-deploy-utility` branch, cut again
from main (the merged one is gone):

- `./scripts/dev-all.sh regen all scan cov` green against the untracked `go.work`, with the
  `toolchain` line copied in (docs/consuming.md), and `GOWORK=off` green once the tag is
  published.
- `docs/parity.md` carries the pinned body below its own notice and passes `paritydoc.Check`.
- Its goldens changed exactly once, in the renderer step: the labels, hardening lines, key
  order and digest of R3 to R5; a second change means a step was split wrong.
- Its coverage total stated against the last recorded one, with the cause of any drop (docs/
  developer.md "Adoption order").
- Its smoke rows run and recorded under "Runs" in docs/smoke.md, with host and versions.
- Its env layout migrated to the flattened keys with strict decoding (A needs CR-0046 first, E2),
  `--allow-command` and the three `command` keys gone, and the `-ldflags -X .../libver.value`
  stamp in its `build` task.
- No import of a builder that has gone private, no use of `compose.Quote`, `quadlet.Escape` and the
  other helpers listed in docs/developer.md as replaced.

For M: `GOWORK=off ./scripts/dev.sh full` green on a clean checkout and on Windows, coverage at or
above the last recorded total, every `docs/test.md` row present, `docs/smoke.md` rows run or
explicitly parked by the owner, builders private, the replaced helpers removed, `docs/developer.md`
and the package docs matching the code.

### The ordering constraint

docs/consuming.md fixes the order and this plan keeps it: a tool links to M through the untracked
`go.work` (a `replace` of every version of the module to this checkout, so the `require` line can
name the coming tag before it exists), `go mod tidy` cannot run until the tag exists, and a pushed
tag is public at once and kept permanently by the module proxy (a bad one is fixed forward with a
new patch tag and a `retract`). So both tools must pass all gates against the checkout before M is
tagged; `dev-all.sh pin v1.0.0` runs before, `resolve` after. The T parts are written to keep this
true: every part ends green for M and for each tool on main, because nothing is removed from a
public name until the last adoption step.

## What each part changes in A and B

Read-only look at the call sites. T parts change no tool; the list says what adoption will do, and
confirms each method has a caller.

- Both: `runner.Combined`, `Split`, `Output`, `Quote` (A `internal/runner/runner.go`, 14 imports of
  `runner`; B 38) move to `client.Run`, `Output` and `DisplayQuote`; `execguard.Rules`, `Approvals`
  and `Approve` go (A has 14 `execguard` imports, B 7).
- systemd (A runner.go state and linger, B `internal/container/manager.go`, `rootless.go`,
  `inspect.go`): every method has a caller except `LoadState` (decided only, gdu 9).
- podman: A and B both call `CreateSecret`, `RemoveSecrets`, `SecretMatches`, `IDMap`; `SecretIDs`
  and `SecretLabels` have no caller until gdu 10 and 16 are adopted; `Unshare` is B's.
- containercli: `Info`, `List`, `Inspect`, `Logs`, `Exec`, `Upload`, `ComposeUp`, `ComposeDown`
  both; `InspectImage`, `Stats` A only; `CopyTo`, `CopyFrom`, `ComposeVersion` B only; `Pull` both.
- kube: `Apply`, `Delete`, `NamespaceState`, `DeleteNamespace`, `Scale`, `RolloutStatus`, `Get`,
  `Logs`, `Exec`, `Upload` both; `Top` A only; `SecretValue`, `ServerVersion` B only; `Pin` both
  (new for A, gdu 11); `WhoAmI`, `ListLabelled`, `NamespaceLabels`, `DeleteNamed` after the
  decided items land.
- Catalogue lines `A` and `B` are re-grepped at each part's go-ahead (M28).
- `rbac.Verdict` has a B caller (M15); `rbac.Probe.AllNamespaces` has a B reader (M16).
- B's `NoEnv` and `IsEcho` wrap the runner; the clients take a `Setup.Runner`, so B passes its
  wrapper, and `runner.Echo` is seen through it once B's `noEnv` and `redirect` gain
  `Unwrap() runner.Runner` (T1 go-ahead point 18).

## Executor and order of work per part

1. The agent reads this plan's part, the catalogue entries it cites and the code of the part
   before it, and writes a short "settled at its go-ahead" note for the owner (the form of R5b's)
   before building, listing any mismatch the code shows.
2. It writes the tests first for every new branch, then the code, then the docs rows.
3. This session reviews the diff against the part's list, the rule edits and the least-privilege
   rows.
4. The owner runs `./scripts/dev.sh all scan` and `cov` and reports the total; the next part
   starts only on a green tree and the owner's go-ahead.

No agent runs a gate, a build, a test or a tool; none commits, pushes or tags.

## Verification (the owner runs them)

Per part: `./scripts/dev.sh all scan`, then `./scripts/dev.sh cov` and report the total (floor
99.9%, the R5b total in docs/test.md). Before the tag: `./scripts/dev-all.sh regen all scan cov`,
`GOWORK=off ./scripts/dev.sh full` on a clean checkout, `.\scripts\dev.ps1 full` on Windows, the
smoke rows of every part, and the checklist of "What ready means".
