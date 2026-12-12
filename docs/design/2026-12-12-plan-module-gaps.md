# Plan AG: what the module adds before the tools move

Road piece 10b of "Road to the breaking tag" ([plan T](2026-12-06-plan-t-clients.md)).
Drafted 2026-12-12. Approved by the owner the same day ("ok to build"). Built and gated the
same day (see "As built").

At adoption the module writes every artifact. The read of both tools for
[plan AH](2026-12-12-plan-adoption.md) found what a tool writes today and the module cannot,
or what the module refuses and a tool needs. This plan builds those points, in M only. No
change to A or B, no edit of `paritydoc/body.md`.

A is solmq-conn-util, B is solace-util, M is this module.

## The owner's answers (2026-12-12)

| # | Point | Answer |
| --- | --- | --- |
| 1 | Extra hosts | 1A: one top-level list, `extraHosts`, entries `ip` and `hostnames`; built in M |
| 2 | `cpu` with `cpuset` | 2B: both may be stated. B's file takes `cpuset` only; B works out its CPU number from the tier and checks the count (it does today) |
| 3 | The YAML rule and generated files | 3A: generated compose files and manifests follow it too |
| 4 | Env variable names | "M should accept anything that is commonly acceptable, B adds additional logic and gates/guards these additional invalid characters" |
| 5 | Host names with `_` | check Solace's docs; the owner can test. Confirmed after the read: "4 & 5 will have module accept everything and B gating it" |
| 6 | Quadlet network when the mode is absent | 6A: `Network=private` |
| 7 | A name on a Kubernetes container port | built in M (the owner asked whether B writes one too; see below); "7 ok" |
| 8 | The readiness probe's first delay | "M has optional field to write this to kubernetes, if omitted, it doesn't write anything and let kubernetes decide"; "8 ok for optional" |
| 9 | What `version` prints | 9A: the owner's look of 2026-12-09, in both tools |

The YAML rule (owner, 2026-12-12): "YAMLs must be fully expanded and never to use []{}. also
alignment of children array items should be the same as its parent - the "-" has the same
left space padding".

## What was checked for points 4, 5, 7 and 8

Solace's documentation, read 2026-12-12 (container configuration keys, router names, host
names):

- An env variable is the key path joined by `_`, so "those portions cannot contain an
  underscore": the `<name>` in `username_<name>_...` and `redundancy_group_node_<name>_...`.
- The same page says such a `<name>` "must consist only of lowercase letters and numbers".
- `routername` "must be constructed using only lowercase letters and numbers from 0 to 9,
  especially when it is to be used to configure redundancy. The use of other characters will
  prevent the proper functioning of redundancy."
- A host name is letters, digits, `.` and `-`, up to 64 characters. `_` is not in the list.
- The CLI pages allow more in a router name (`_`, `.`, `-`, upper case). The docs do not
  reconcile the two.

What follows:

- Point 5: a broker host name has no `_`, so M's host name rule stays as it is (RFC 1123).
  B narrows its node names. No change in M.
- Point 4: M widens the name of a variable set inside the container. B guards the names it
  builds: at least `_` and upper case go by the docs. Whether `-` and `.` stay allowed in B
  (its sample uses `solace-primary`, outside the documented rule) is B's question at step 1
  of its round; the owner offered to test.
- Point 7: B writes port names, but inside the operator's custom resource
  (`spec.service.ports[]`), which B builds as a `Custom` object from
  `kubernetes.service.ports` (K2, already in `envblock`). The operator makes the pods. Only A
  writes a pod template with a named container port.
- Point 8, today: A writes `initialDelaySeconds: 15` on its readiness probe and 30 on its
  liveness probe (M has the liveness field). B writes no probe on Kubernetes, since the
  operator makes the pods; on docker and podman B writes `start_period` from
  `healthCheck.startPeriod` (default 60s).

## Settled here without a question

- One `CPU` field on `workload.Spec` for all three sinks, each with its own grammar, as
  `Memory` already is. `kubernetes.Template.CPU` goes; no tool calls it.
- The readiness delay is its own Kubernetes field, not the health check's start period:
  docker keeps probing during a start period, Kubernetes does not probe during the delay.
- A container port name has no form on compose or quadlet, so it is refused there, like
  every field with no form on a sink.
- `writer.Flow` is removed: under 3A nothing may write a flow list. An empty map stays
  `{}`, which YAML cannot write another way (`emptyDir: {}`).
- A `host-gateway` entry is left out of a Kubernetes manifest by `KubernetesEnv`; the
  warning stays in the tool (plan AF: a warning is the tool's).
- Whether this host's podman accepts `host-gateway` (4.7) stays a live check in the tool.

## Part 1: `containerart`

| Item | Change |
| --- | --- |
| Layout (3A) | `writer.Marshal` puts a list's dashes at the indent of its key and never writes a flow list. `Flow` is removed; the compose health `test` becomes a block list. Every compose and Kubernetes golden file changes (23 files) |
| `Spec.CPU` | checked by `ValidCPU(sink, s)`: on compose and quadlet a plain number of CPUs (digits, an optional fraction, not zero; A's rule), on Kubernetes `ValidKubeCPU`. Compose writes `cpus: 1.5` as a bare number after `mem_limit`; quadlet writes `PodmanArgs=--cpus=1.5` between memory and the CPU list; Kubernetes writes what `Template.CPU` wrote. `CPU` and `CPUSet` may both be set |
| `Spec.ExtraHosts` | `[]ExtraHost{IP, Hostnames}` and the word `workload.HostGateway`. Rules (A's): `ip` is an IPv4 or IPv6 literal with no zone, or `host-gateway`; at least one name; names are DNS-1123; a name appears once in the list; `host-gateway` has no Kubernetes form and is refused on that sink. Compose writes `extra_hosts` with one quoted `"name:ip"` per name; quadlet writes one `PodmanArgs=--add-host=name:ip` per name; Kubernetes writes `hostAliases` in the pod spec. The three keys join the lists of keys a tool may not add itself |
| Env variable names (4) | a new rule for a variable set inside the container: letters, digits, `_`, `-` and `.`, not starting with a digit. It is what all three sinks accept (Kubernetes' own rule; docker, compose and podman accept more). `envref.ValidName` stays for a HOST variable a file points at (`userEnv`, `passEnv`) and for the names compose interpolates |
| Quadlet network (6A) | an empty `Network` writes `Network=private` (was `bridge`) |
| Port name (7) | `workload.Port.Name`, written as `name` on a Kubernetes container port; held to Kubernetes' own rule for a container port name (1 to 15 characters, lower-case letters, digits and `-`, at least one letter, no `-` at either end, no `--`; corrected at the build, the first wording named the Service port rule); unique in the container; refused on compose and quadlet |
| Readiness delay (8) | `kubernetes.Template.ReadinessInitialDelaySeconds`: written as `initialDelaySeconds` when above 0, nothing when 0; refused when negative or when there is no health check |

## Part 2: `envblock`

- Optional keys `docker.resources.cpu` and `podman.resources.cpu` (a string, declared by the
  tool beside the inlined `Resources` block): `DockerEnv.CPU` and `PodmanEnv.CPU`, checked and
  mapped to `Spec.CPU`. `KubernetesEnv.Spec()` now sets `Spec.CPU` from
  `kubernetes.resources.cpu`.
- Optional top-level key `extraHosts`: block `ExtraHost` (`ip`, `hostnames`), a field
  `ExtraHosts` on each of the three sets, problems named `extraHosts[1].hostnames[0]`.
- `Tree()`, `docs/env-keys.md`, `envblocktest`'s sample and its golden file follow. The
  sample is written to the YAML rule.

## Part 3: `notice` and docs

- 9A: `notice.VersionBlock` returns the first line as today, an empty line, then
  `Supported by Solace Professional Services only`. `Short` returns that one line.
- `docs/developer.md` (the writer's layout, the sink tables, the rules for shared code),
  `docs/env-keys.md`, `docs/deny-lists.md`, `docs/test.md`, package comments, and smoke rows
  in `docs/smoke.md`: `cpus` and `--cpus`, extra hosts with `host-gateway` on docker and on
  podman, `Network=private` under a rootless user, a named container port, the new layout
  through `docker compose config` and `kubectl apply --dry-run`.

## Handed to road piece 11

- B, step 1: the rule for the names B puts into the broker's keys (node names, user names).
  The docs refuse `_` and ask for lower-case letters and digits only; B allows
  `[A-Za-z0-9._-]` today and lower-cases nothing (docs/todo.md item 20). The owner decides
  how far B narrows, and tests `-` and `.` if they are to stay.
- B, step 1: `cpu` under `docker.resources` or `podman.resources` is refused; B decides the
  wording.
- A, step 1: `extra-hosts` becomes `extraHosts`; A warns for each `host-gateway` entry on
  Kubernetes.
- A, step 2: `Port.Name` `management`, the readiness delay of 15 seconds.
- Both, step 4: `version` prints `VersionBlock`.

## Tests

Every new rule with its refusals and the downstream artifact not written; golden files for
each new line on each sink; the forbidden tokens of the posture tests unchanged; a test that
no golden file holds a flow list or a dash indented past its key; `envblock` rows for the
new keys in tree order. Coverage stays at or above 99.9%.

## Executor

Agents build it, at a level fitted to the work; the session reviews the diff and runs the
gates (the owner's exception of 2026-12-10). The owner commits.

## Verification

`./scripts/dev.sh all scan`, `cov` against 99.9%, `DEV_RACE=1 ./scripts/dev.sh test`; text
checks on changed documents; `git status` shows only M's files. Then the coverage line in
`docs/test.md`, "as built" here, memory, a commit headline.

## As built (2026-12-12)

Built the same day by four agents (the layout and the docs on Sonnet, the new `containerart`
fields on Opus, `envblock` and `notice` on Sonnet); the session reviewed the diff, fixed what
the gates found and ran the gates.

What differs from the plan as drafted:

- The port name is held to Kubernetes' rule for a container port name
  (`workload.ValidPortName`, 15 characters), not to the Service port rule.
- `workload.ValidCPU` also refuses a whole part with a leading zero (`010`): compose writes the
  count bare, and a YAML reader takes `010` for an octal number. A accepts it today.
- `workload.ValidEnvName` also refuses `.` and a name starting with `..`, as Kubernetes does.
- The quadlet key `addhost` joins the deny list, by the precedent of `memory`: the module
  writes `PodmanArgs=--add-host` itself. Neither tool passes `AddHost` as an extra.
- `internal/posture` (the posture lines as text) and `artifacttest` (the readers of an
  artifact) follow the layout too. `artifacttest` reads a compose secret item at indent 4 or
  at indent 6, since the parked `compose.ServiceSecrets` writes the old indent until a tool
  moves to `Render` (step 2 of the round).
- `envblocktest`'s sample holds the common keys only, so it gains no key; it is re-laid, and
  the strictness documents are block style now.
- `DockerEnv.CPU` and `PodmanEnv.CPU` are `*string`, as `KubernetesEnv.CPU` is. The tree holds
  51 common and 20 optional keys.
- Compose writes `cpus` through `writer.Word`; the writer has no node for a bare number.
- On Kubernetes `KubernetesEnv` leaves a `host-gateway` entry out and reports nothing; the
  tool finds such entries by `workload.HostGateway` and prints its warning.

Fixed by the session at the gates: seven Kubernetes test assertions still at the old indent,
two `envblock` tests that compared lists of two types, two gofmt points, one missing coverage
row in `artifacttest`, and the totals of docs/test.md.

Gates: `./scripts/dev.sh all scan` (build, vet, test, scan: no vulnerabilities), `cov` at
99.9% with the same six functions below 100% as before, `DEV_RACE=1 ./scripts/dev.sh test`.
150 test files and 1275 test functions. Nothing was run on an engine or a cluster: docs/smoke.md
has twelve new rows, all unchecked.

Ruled after the build (owner, 2026-12-12): A's podman floor rises to 5.3 and the extra hosts
on podman become `AddHost=` lines. Planned in [plan AH](2026-12-12-plan-adoption.md), "After
plan AG"; not built here.
