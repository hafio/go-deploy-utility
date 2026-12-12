# Plan AI: the podman floor and `AddHost=`

Road piece 10c of "Road to the breaking tag" ([plan T](2026-12-06-plan-t-clients.md)).
Drafted 2026-12-12. NOT approved.

M only: no change to A or B, no edit of `paritydoc/body.md`. What the tools do with it is
recorded in [plan AH](2026-12-12-plan-adoption.md), "After plan AG".

A is solmq-conn-util, B is solace-util, M is this module.

## The owner's rulings (2026-12-12)

- "increase the podman floor version. add in A's plan to refactor this to use AddHost"
- "For podman floor version, validate shows error, but only warning for execution /
  deployment. M maintains common floor, apps decide to adhere or deviate on their own."

## What was checked

- Quadlet takes `AddHost=` from podman 5.3.0. Two reads of podman's release notes agree; the
  sentence was not read word for word, so the build reads it at the tag and cites it.
- A writes `PodmanArgs=--add-host=` because its floor is 4.5. A's `deploy` and `validate`
  refuse `host-gateway` below podman 4.7 today, and a version that cannot be read is a
  warning (`podmanLiveChecks` on A's `main`).
- B has no extra hosts and no floor check; its docs name 4.7.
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

M decides nothing about errors and warnings and prints nothing: the tool calls `CheckFloor`
with `podman.Floor` or with a floor of its own, and words the result as an error or as a
warning. The release table is what lets a tool below the common floor prove that its own
units still load.

Memory, the CPU count and the CPU list stay on `PodmanArgs=`: `Memory=` needs podman 5.5
and quadlet has no key for the other two.

## What the tools do (at adoption, not built here)

- `validate`: a podman below the tool's floor is an error.
- `deploy`: a warning, and the deploy goes on. With `extraHosts` in the file the unit then
  fails to load on such a host; the warning says so.
- A version that cannot be read is a warning in both, as A's probes are today.
- A adheres to `podman.Floor`. Its `host-gateway` check at 4.7 goes.
- My reading of "execution / deployment": the commands that change the host warn; a command
  that only reads (status, logs) prints nothing about the floor.

## Open

- B: adhere to 5.3, or keep 4.7 as its own floor (recommended: nothing B writes needs more,
  and 5.3 would make `validate` fail on RHEL 8.10 and RHEL 9.4, which ship podman 4.9.4).
- The owner's yes to this plan.

## Tests

- `CheckFloor`: below, at and above the floor; a patch level, a `v` prefix and an `-rc`
  suffix; a version and a floor that cannot be read; a newer major. The error text holds
  both releases and no more of the version output than the release.
- `Client.Version`: one call for it and the 4.7 question together, in either order; a
  failed read returned and not repeated; no answer under the Echo runner.
- `podman.Floor` can be read by `CheckFloor`.
- Render: `TestRenderExtraHosts`, the line order, the zero values, the golden.
- `CheckQuadletKeys`: `AddHost` refused at 5.2 and passed at 5.3.
- Coverage stays at or above 99.9%; docs/test.md rows and totals.

## Docs

docs/developer.md (the quadlet paragraph, the package table row, a paragraph on the floor
under "Rules for shared code"), docs/test.md, docs/smoke.md (`AddHost=` on 5.3 with
`host-gateway` and an IPv6 address; the same unit on a podman below 5.3, recording what
systemd reports; A's oldest podman becomes 5.3).

## Executor

One Sonnet agent builds the code, the tests and the docs; it runs no go command, dev script
or engine, and git read-only. This session reviews the diff and runs the gates. The owner
commits; plan AG is committed first, as its own unit.

## Verification

`./scripts/dev.sh all scan`, `cov` against 99.9%, `DEV_RACE=1 ./scripts/dev.sh test`. Text
checks on the changed documents. `git status` shows M's files only.
