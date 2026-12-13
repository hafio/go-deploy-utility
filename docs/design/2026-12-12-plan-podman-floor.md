# Plan AI: the podman floor, `AddHost=` and `host-gateway` on Kubernetes

Road piece 10c of "Road to the breaking tag" ([plan T](2026-12-06-plan-t-clients.md)).
Drafted 2026-12-12. Approved 2026-12-13 (owner: "ok for AI"). Built and gated the same day.

M only: no change to A or B, no edit of `paritydoc/body.md`. What the tools do with it is
recorded in [plan AH](2026-12-12-plan-adoption.md), "After plan AG".

A is solmq-conn-util, B is solace-util, M is this module.

## The owner's rulings (2026-12-12)

- "increase the podman floor version. add in A's plan to refactor this to use AddHost"
- "For podman floor version, validate shows error, but only warning for execution /
  deployment. M maintains common floor, apps decide to adhere or deviate on their own."
- "B switches between 5.3 / 4.7 based on if extra-hosts is used"
- "switch A to behave like B too. sorry i missed this. add extraHosts to B now."
- "extrahost should also apply to k8 if specified. but doesn't support host-gateway
  (silently ignored, validate throws error)"

## What was checked

- Quadlet takes `AddHost=` from podman 5.3.0. Read word for word on 2026-12-13 at the tags of
  github.com/containers/podman: `RELEASE_NOTES.md` at v5.3.0, under "Features", has "Quadlet
  `.container` and `.pod` files now support a new key, `AddHost`, to add hosts to the
  container or pod."; `pkg/systemd/quadlet/quadlet.go` at v5.3.0 defines `KeyAddHost`, lists
  it in `supportedContainerKeys` and maps it to `--add-host`; the key list of the same file
  at v5.2.5 goes from `KeyAddDevice` to `KeyAllTags` with no `KeyAddHost`.
- A writes `PodmanArgs=--add-host=` because its floor is 4.5. A's `deploy` and `validate`
  refuse `host-gateway` below podman 4.7 today, and a version that cannot be read is a
  warning (`podmanLiveChecks` on A's `main`).
- On Kubernetes M leaves a `host-gateway` entry out of the Spec and `Check` reports nothing
  (plan AG). A's `validate` prints a warning for it today, and A's deploy skips it.
- B has no extra hosts and no floor check; its docs name 4.7. The operator bundle B ships
  (1.4.2) has no field for host entries.
- M knows one version question, "4.7 or newer" (`podman.SupportsReplace` and the client's
  cached read), and has no exported read of the version.
- `artifacttest.CheckQuadletKeys(unit, floor)` takes the floor from the caller and holds a
  release per key. M's own goldens are held to 4.5, 4.7 and 5.6.

## What M gains

| Item | What |
| --- | --- |
| `podman.Floor` | The constant `"5.3"`: the oldest podman release M's artifacts are written for when every shared key is used. Its comment names what sets it (`AddHost=`). Raising it is a change of its own |
| `podman.CheckFloor(version, floor string) error` | Pure. Nil at or above the floor. Below it, a `*podman.FloorError` (`Version`, `Floor`) whose text names the release found and the floor, says a unit may not load, and says to upgrade podman. A version or a floor that cannot be read is another error. The version is read as `SupportsReplace` reads it (a leading `v` and a suffix are ignored) |
| `Client.Version(ctx)` | The version, read once per client and shared with the 4.7 question: one `podman version` call answers both. A failed read is returned here, and still counts as below 4.7 for the secrets |
| `quadlet.Render` | `AddHost=name:ip`, one line per host name, at the place of the `PodmanArgs=--add-host=` lines (after the CPU list, before `ShmSize`). `host-gateway` and a bare IPv6 address as today |
| `artifacttest` | `AddHost` at 5.3 in the release table, citing the tag and the file |
| Goldens | `hosts_cpu.golden`: four lines change and its floor becomes 5.3. Every other golden keeps its floor |
| `internal/posture` | `addhost` stays refused as a tool-added line; only its comment changes (M now writes that key) |
| `KubernetesEnv.Unwritten()` | The `host-gateway` entries that `Spec` leaves out, each as a problem named by its key (`extraHosts[1].ip`) in M's wording: Kubernetes takes an IP address, give the host's. `Check` still reports nothing for them, so a command that calls only `Check` goes on without a word. The name is a proposal |

M decides nothing about errors and warnings and prints nothing: the tool calls `CheckFloor`
with `podman.Floor` or with a floor of its own, and words the result as an error or as a
warning. The release table is what lets a tool below the common floor prove that its own
units still load.

Memory, the CPU count and the CPU list stay on `PodmanArgs=`: `Memory=` needs podman 5.5
and quadlet has no key for the other two.

## What the tools do (at adoption, not built here)

- Each tool keeps its own floor (A 4.5, B 4.7) and passes `podman.Floor` instead when the
  file states `extraHosts`. The tool picks the floor it hands to `CheckFloor`, so M needs
  nothing more.
- `validate`: a podman below that floor is an error.
- `deploy`: a warning, and the deploy goes on. With `extraHosts` in the file the unit then
  fails to load on such a host; the warning says so.
- A version that cannot be read is a warning in both, as A's probes are today.
- A's `host-gateway` check at 4.7 goes.
- On Kubernetes `extraHosts` is written as the pod's `hostAliases`. A `host-gateway` entry
  is an error in `validate`, from `KubernetesEnv.Unwritten`, and every other command leaves
  it out without a word. This replaces the warning of A's `validate`.
- B gains `extraHosts` in the round on docker and podman, and refuses it on Kubernetes
  (owner 2026-12-13; [plan AH](2026-12-12-plan-adoption.md)). M accepts the key on all three.
- Each tool's tests hold a unit without extra hosts to the tool's own floor and a unit with
  them to `podman.Floor`, through `artifacttest.CheckQuadletKeys`.
- My reading of "execution / deployment": the commands that change the host warn; a command
  that only reads (status, logs) prints nothing about the floor.

## Open

Nothing. The owner's yes came on 2026-12-13.

## Tests

- `CheckFloor`: below, at and above the floor; a patch level, a `v` prefix and an `-rc`
  suffix; a version and a floor that cannot be read; a newer major. The error text holds
  both releases and no more of the version output than the release.
- `Client.Version`: one call for it and the 4.7 question together, in either order; a
  failed read returned and not repeated; no answer under the Echo runner.
- `podman.Floor` can be read by `CheckFloor`.
- `Unwritten`: nothing without a `host-gateway` entry; one problem per such entry, at its
  key; the same entries missing from `Spec`; `Check` still silent for them.
- Render: `TestRenderExtraHosts`, the line order, the zero values, the golden.
- `CheckQuadletKeys`: `AddHost` refused at 5.2 and passed at 5.3.
- Coverage stays at or above 99.9%; docs/test.md rows and totals.

## Docs

docs/developer.md (the quadlet paragraph, the package table row, a paragraph on the floor
under "Rules for shared code"), docs/env-keys.md (what `host-gateway` means on Kubernetes),
docs/test.md, docs/smoke.md (`AddHost=` on 5.3 with
`host-gateway` and an IPv6 address; the same unit on a podman below 5.3, recording what
systemd reports; a unit with extra hosts is run on 5.3 as its oldest podman).

## Executor

One Sonnet agent builds the code, the tests and the docs; it runs no go command, dev script
or engine, and git read-only. This session reviews the diff and runs the gates. A commit is
made by an agent only after the owner's yes to it (the owner's exception of 2026-12-12).

## Verification

`./scripts/dev.sh all scan`, `cov` against 99.9%, `DEV_RACE=1 ./scripts/dev.sh test`. Text
checks on the changed documents. `git status` shows M's files only.

## As built (2026-12-13)

Built by one Sonnet agent; the session reviewed the diff, reworded four comments and ran the
gates. Nothing in A or B was touched.

What differs from the plan as drafted, or was settled at the build:

- `FloorError.Version` and `FloorError.Floor` hold `MAJOR.MINOR` only (`5.2`, never
  `5.2.1-rc1`), written from the numbers that were read and not from podman's text.
- A version that cannot be read is reported without its text, since it is command output. A
  floor that cannot be read is quoted (it is the caller's constant) and is checked first, so
  a wrong constant shows on a host without podman too.
- One unexported `release` reads every version; `SupportsReplace` goes through it, with no
  change of what it answers.
- `Client.Version` returns the version trimmed of surrounding space. A failed read is the
  error of every later call, as it already was for the 4.7 question; under the Echo runner
  that error is `runner.ErrUnanswered`.
- `AddHost` is its own position in the unit, the 19th: after the three `PodmanArgs` lines and
  before `ShmSize`. `hosts_cpu.golden` carries no digest label, so only its four lines changed.
- `KubernetesEnv.Unwritten()` kept the proposed name. It reads `ExtraHosts` only. Its text is
  `extraHosts[0].ip "host-gateway": has no form on Kubernetes, since a pod's hostAliases
  takes an IP address only; write the host's address`.
- docs/deny-lists.md needed no change: its `addhost` row already reads "is a key M writes
  itself".
- docs/smoke.md: the two unchecked podman rows of plan AG on `--add-host` became three (the
  CPU count on 4.5 and 4.7; `AddHost=` on 5.3; the same unit below 5.3).

Gates: `./scripts/dev.sh all scan` (build, vet, test, scan: no vulnerabilities), `cov` at
99.9% with the same six functions below 100% as before and every new function at 100%,
`DEV_RACE=1 ./scripts/dev.sh test`. 151 test files and 1286 test functions (one new file and
eleven new tests). Nothing was run on an engine or a cluster: every smoke row is unchecked.
