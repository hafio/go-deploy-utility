# Plan AH, step 2: the artifacts

The second go-ahead note of the round planned in [plan AH](2026-12-12-plan-adoption.md).
Drafted 2026-12-14. The six choices put to the owner were answered on 2026-12-14 and
2026-12-15. Approved 2026-12-15 (owner: "yes. keep under resources - this should be the same
as broker and App A.").

A is solmq-conn-util, B is solace-util, M is this module. The code was read on 2026-12-14 at
M 2d5c971, A c496154 and B 1a7a8c2 (both on `adopt/go-deploy-utility`) by two read-only
readers. Their reports, with every claim cited by file and line, are
`erika-fb-tmp/road11-step2/findings/a-artifacts.md` and `b-artifacts.md`. The session checked
the rulings they lean on. The choices with samples are in
`erika-fb-tmp/road11-step2/01-choices.md`.

## Decided before

- Plan AH: step 2 moves each tool onto `compose.File`, `quadlet.Unit` and
  `kubernetes.Manifest`; ownership labels, the lib annotation and the digest come with them;
  "golden files change here and only here". B's broker resource is a `Custom`; the operator
  bundle, the sysctl drop-in and `kubectl set env` stay B's.
- The renderer plans: [R3](2026-11-28-plan-r3-spec-compose.md),
  [R4](2026-12-05-plan-r4-quadlet.md), [R5](2026-12-05-plan-r5-kubernetes.md), and
  [plan AG](2026-12-12-plan-module-gaps.md) (`cpu`, `extraHosts`, `Network=private`, the
  port name, the readiness delay, the YAML layout).
- [Plan AI](2026-12-12-plan-podman-floor.md) and plan AH "After plan AG": extra hosts on
  podman are `AddHost=` (podman 5.3); with `extraHosts` stated the host is held to
  `podman.Floor`, an error in `validate` and a warning in `deploy`; A's `host-gateway`
  check below 4.7 goes.
- The env layout (docs/review/2026-11-17-env-layout.md): E6 (A's docker restart default
  becomes `always`), E14 (`podAntiAffinity` refused unless `spread` is `none`), E21
  (`readOnlyRoot`: A true, B false), C2 (a written `bridge` is docker's shared bridge), and
  the B identity default (1000001 and 1000002 when unset;
  docs/design/2026-11-15-shared-deploy-api.md).
- docs/todo.md item 10, decided 2026-11-14: both tools stamp the quadlet unit with a deploy
  digest label of the unit text only (`solace-connector/deploy-sha256`,
  `solace-util.deploy-sha256`) and compare it, with the secret IDs, against the running
  container.
- Owner 2026-12-13 and 2026-12-14: only `validate`, `deploy` and `generate` take the full
  env file; the light path still holds every present value to its sink's grammar. A
  platform's own standard is checked in M; a floor or a product rule stays in the tool.
- "Refuse what cannot be applied" (docs/developer.md, "Rules for shared code").

## The owner's answers (2026-12-14)

| # | Choice | Answer |
| --- | --- | --- |
| 1 | N37 | asked back: "where should it rightfully be from a software design and business scenario perspective?", then "create md file to expand explanation" (`erika-fb-tmp/road11-step2/02-artifacttest-n37.md`); 2026-12-15: "go with option a" |
| 2 | B's operator image | "final operator image = image.repo + kubernetes.operator.image no? so the operator is implicitly assumed to use the same repo credentials specified under image.*"; then "don't allow operator to state its own. kubernetes.operator only has image,namespace,watchNamespaces,watchBrokerNamespace (changed from Ns), cpu, memory and no other keys" |
| 3 | `Pull=` and A's floor | 3a: A's podman floor becomes 4.6 |
| 4 | B's `sameHost` | "this is an entire piece of work on its own, disable and park it for now, plan for it after we adopt common library completely and after v1" |
| 5 | Ports under `host` or `none` | "A: module refuses, A&B surface error from M and doesn't allow user to continue" |
| 6 | A's `/tmp` | 6a: a tmpfs on compose, an emptyDir on Kubernetes |

Answer 2 replaces E23 for B's operator image. The operator states no registry of its own:
`kubernetes.operator.image` holds `name` and `tag` only, a `registry` under it is an unknown
key (E2), the image is always `image.registry` plus that name and tag, and `regcred` carries
the `image.*` account as today. So the operator always pulls from the broker image's
registry with its account, and no second registry arises. `watchBrokerNs` is renamed
`watchBrokerNamespace` (B's config, `convert`, docs, sample and example files, the generator
page, the check report's hints). `cpu` and `memory` stay under
`kubernetes.operator.resources` (E12), the same shape as the broker's `kubernetes.resources`
and A's (owner 2026-12-15).

Answer 5: M's env check (`envblock`, docker and podman) refuses `network.ports` beside
`network.mode` `host` or `none`, naming both keys; both tools print it with M's other
problems and stop. It runs where M's check runs, on the full path (`validate`, `deploy`,
`generate`); the other commands neither render nor publish ports (owner 2026-12-13).

Answer 6: A writes `/tmp` as a compose `tmpfs` extra and as an emptyDir mounted at `/tmp` on
Kubernetes; podman's `ReadOnly=true` already keeps one. A smoke row confirms the start.

Answer 4: `redundancy.sameHost` was added to B in step 1 and never took effect (it only named
the containers). It goes in step 2: the key, the monitor-name rule under it
(B:internal/config/validate.go:1439-1446), its rows in B's docs, the sample and example env
files and the generator page. A file that states it gets the unknown-key error (E2). The
work is parked in docs/todo.md, after the adoption and v1.

## Step 2 in M (first)

M only adds during the round (plan AH). Four additions:

1. **Compose names follow the compose spec.** `checkObjectName` asks a compose secret or
   config name to start with a letter or digit (containerart/workload/files.go:118-136). The
   compose spec's key pattern for top-level `secrets` and `configs` is `^[a-zA-Z0-9._-]+$`
   (compose-spec.json, read 2026-12-14), and A names every literal credential and created
   store `_GEN_...` (A:internal/consolidate/names.go:16-17). `compose.File.Render` would
   refuse A's file. On compose, M takes the spec's pattern, still at most 253 characters;
   quadlet, podman and Kubernetes keep their rules. Settled by the owner's rule that a
   platform's own standard lives in M (2026-12-12, 2026-12-14): M refuses what the platform
   refuses, no more.
2. **`artifacttest.AssertNetwork`** (N36, accepted 2026-11-18): checks that an artifact
   states the network word the tool expects. The four podman flag spellings of host
   networking join `Widening()`. `HostNetwork()` stays until the last step, which removes it
   (plan AH, Part 3).
3. **An ownership check for compose and quadlet** beside `CheckKubernetesOwnership`
   (answer 1: the half of N37 that is an addition). `artifacttest` stays under
   `containerart`; the move is dropped from N37, and docs/developer.md stops calling it
   "the top-level `artifacttest`".
4. **Ports beside `host` or `none`** are refused by `DockerEnv.Check` and
   `PodmanEnv.Check` (answer 5), with a row in `envblocktest`'s strictness documents.

Tests and docs/test.md in the same change; `docs/deny-lists.md` if `Widening` grows.

As built in M (2026-12-15, a Sonnet agent; reviewed and gated by the session; cov 99.9%,
151 files and 1298 functions):

- `workload.checkObjectName`: on compose any of letters, digits, '.', '_' and '-' may come
  first, with a compose-only message; quadlet and Kubernetes unchanged.
- `artifacttest`: `CheckNetwork` and `AssertNetwork` (the artifact told apart by a
  `[Container]` line; no network, two, or a word `workload.ValidNetwork` refuses are
  reported); `CheckComposeOwnership`, `CheckQuadletOwnership` and their `Assert` twins (the
  labels begin with `Identity.Labels()`; a later label under `app.kubernetes.io/managed-by`,
  `services.solace.com/` or `deploy.solace.com/` is refused; messages name keys only);
  `Widening()` gains the four podman host-network flags.
- `envblock`: one problem at `<platform>.network.ports` beside mode `host` or `none`, raised
  before the per-port checks. No `envblocktest` row: its samples never pair those modes
  with ports.
- docs/developer.md (the `internal/posture` paragraph now names `containerart/artifacttest`;
  the `artifacttest` notes list the new checks), docs/env-keys.md (the two `network.ports`
  rows), docs/test.md. docs/deny-lists.md lists no `Widening` token and is unchanged.
- The first gate run stopped at `vet` on gofmt spacing in two test files, fixed by hand from
  `gofmt -d`.

## Step 2 in A

- `dockergen.go`, `podmangen.go` and `deploy.go` give way to one `workload.Spec` per
  platform, built from `envblock`'s `Spec()`, `PodRunAs()`, `ContainerRunAs()` and
  `ServicePorts()` on A's filled sets (A:internal/spec/blocks.go), then A's own parts:
  identity (tool, instance, solution `accelerator`, developed-by `apac-psg`), labels,
  digest, Java and syslog environment, secrets, configs, mounts, health with per-platform
  timings, compose extras (`entrypoint`, `command`, `tmpfs`), the unit's description and
  `Rootful`, and on Kubernetes the container port `management`, the template (libs init
  container, ConfigMap volume, placement with A's affinity converted to a `writer.Node` and
  the spread term, liveness, readiness delay 15) and the other documents.
- Digest: compose keeps both labels as today: `deploy-sha256` is `Spec.Digest`,
  `stores-sha256` a `Label.Var` when a store is selected (R3's `a_full` fixture). The quadlet
  unit gains `Spec.Digest` (item 10). Today's compare of the unit on disk and the secret
  values stays until step 3 wires the running-container compare with the clients.
- Kubernetes: the eight documents become M's typed objects (Namespace, ConfigMap, the
  credentials Secret as `data` with one projected item per key, the stores Secret from raw
  bytes, `RegistrySecret`, PV, PVC, Deployment, Service). `remove` takes `Manifest.Refs`
  (K3). The Namespace that `deploy` creates stays `kube.NamespaceManifest` until the last
  step (R5); `generate` shows M's labelled Namespace meanwhile.
- The docker restart default becomes `always` (E6); A's `unless-stopped` fill goes.
- A writable `/tmp` under the read-only root: a compose `tmpfs` extra and an emptyDir at
  `/tmp` on Kubernetes (answer 6).
- The podman floor becomes 4.6 (answer 3): docs and `TestQuadletKeysAreWithinTheFloor`.
- The libs init container gets a read-only root and the container identity pair, as M's
  A-shaped fixture (least privilege); a smoke row checks that `wget` writes only to the
  volume.
- A keeps filling `management` for one unnamed Service port (no byte change).
- The compose remove file stays A's `Teardown` (M has no project-only form; step 3).
- Podman: `podman.CheckFloor` when `extraHosts` is stated, error in `validate`, warning in
  `deploy`; `podmanLiveChecks` loses the `host-gateway` check.
- Tests: the eight whole-document pins and the Namespace pin are rewritten against M's
  output; `TestQuoteRes` and `TestEnvValueQuoteEscapes` go with their helpers; about 77
  renderer-package and 36 gen-level tests that read rendered text are reviewed;
  `gen_runas_test.go` takes `AssertKubernetesPosture`, `AssertKubernetesOwnership`,
  `KubernetesWidening` and `AssertNetwork` in place of its hand-written strings and
  `HostNetwork`; the quadlet key floor is 4.6.
- Docs: configuration.md (the "written later" rows, the restart default, `/tmp`),
  migration.md, DESIGN.md (the floor 4.6, `AddHost=` for extra hosts), test.md.

As built in A (2026-12-15, an Opus agent; reviewed and gated by the session, green on the
first run; cov 96.3%, from 96.4%):

- `internal/dockergen`, `internal/podmangen` and `internal/deploy` stay as packages, now thin
  callers of M's renderers; `internal/spec/identity.go` holds the identity (`Owner`), the
  leader labels and the container environment shared by the three platforms. The quadlet
  unit still carries application.yml, the status script and logback as secrets.
- `validate` renders each stated platform once the other checks are clean and keeps M's
  problems (`renderChecks`), so a renderer refusal stops `validate` as it stops `generate`
  and `deploy`; a joined error prints one `error:` line per problem, exit 2.
- Pod and container identity are written apart (P11): `containerSecurity` alone leaves the
  pod at 1000 and fsGroup 0, where the fsGroup used to follow the container's gid.
- `/tmp` is added only under a read-only root (compose: first in the one `tmpfs` key;
  Kubernetes: the emptyDir volume `tmp`).
- `remove` refuses, before its question, a set `Manifest.Refs` refuses.
- The extra-hosts floor check reads the version with A's own reader and calls
  `podman.CheckFloor`; `validate` errors and `deploy` warns ("The deploy goes on").
- In the affinity conversion an integer that is not base 10, and a float, is written as a
  quoted string.
- The session set the generator page's docker restart default to `always` (the page states
  the value it writes) and added the two converter tests that brought the total from 96.2%
  to 96.3%. Five guards stay uncovered, each behind an earlier check (A's docs/test.md).

## Step 2 in B

- `render.Compose` and `render.Quadlet` give way to `compose.File` and `quadlet.Unit` from
  one `workload.Spec` per role. `EnvPairs` stays B's and feeds `Spec.Env`, without `TZ`
  (M refuses `TZ` beside `Timezone`). B's ulimits, shm size, cpuset, data volume (`:Z`),
  health check, secrets and runAs fit M's fields; B asks for no capability and no container
  sysctl, so M's posture changes nothing it needs.
- The broker resource becomes a `kubernetes.Custom` whose spec is a `writer.Node` tree in
  place of `fmt.Fprintf` (keys holding `_`, `.` or `/` as quoted data keys, M's `b_custom`
  fixture). The four identity ids are filled with 1000001 and 1000002 when unset; `default`
  still writes none.
- The admin, additional-users, TLS and image-pull Secrets move to `kubernetes.Secret`,
  `TLSSecret` (the `solace-util.sha256` annotation through `Meta.Annotations`) and
  `RegistrySecret`; the operator's `regcred` to `RegistrySecret` with `Unowned` (K10),
  keyed by `image.registry` (Docker Hub's key when empty) with the `image.*` account.
- The operator block (answer 2): `image` with `name` and `tag` only, always behind
  `image.registry`; `watchBrokerNs` becomes `watchBrokerNamespace`; `cpu` and `memory` stay
  under `resources`.
  `remove` takes `Manifest.Refs` in place of rendering the whole resource. The Namespace
  stays `kube.NamespaceManifest` until the last step (R5).
- Digest: compose keeps `solace-util.deploy-sha256` from `containercli.ComposeDigest` as
  `Spec.Digest`. The quadlet unit gains the same key (item 10); the on-disk compare stays
  until step 3.
- Network: every word is written (`bridge`, `pasta`, `none`, ...); empty is the project
  network on docker and `private` on podman. Extra hosts: `extra_hosts` and `AddHost=`, with
  `podman.CheckFloor` as in A over B's own 4.7.
- `restart`, `imagePullPolicy`, `projectName` (default `solace-event-brokers`) and `spread`
  (`none`, `preferred`, `required`) take effect.
- Load fixes found by the read, each a value that reaches an artifact as written and so is
  held to the sink's grammar at load (Golden Rules S3), on both paths:
  - `dataDir` through `workload.CheckMountSource` (a leading `\`, a UNC path or a `:` after
    the root is refused) and the node names through `workload.ValidHostName`;
  - `readOnlyRoot: true` on docker and podman is refused at load: B supports no read-only
    root (B:docs/configuration.md:255) and never drops a stated value;
  - `podAntiAffinity` with `spread` other than `none` is refused (E14).
- `redundancy.sameHost` goes (answer 4).
- Docker `remove` renders the full compose file today, which M's `Render` refuses on the
  light path when keys are missing. B writes a small teardown file of project and service
  names, as A's `Teardown`, until step 3 settles the down form.
- Tests: the 3 compose, 4 quadlet and 6 resource goldens, `envpairs_standalone` and the 4
  Secret goldens change; about 94 test functions in 13 files read artifacts;
  `TestReadOnlyRootFilesystemIsNeverRendered` and `TestSecurityIdsWrittenAsDefaultAreOmitted`
  are rewritten for the new rules; `HostNetwork()` by index gives way to `AssertNetwork`;
  `TestQuadletKeysAreWithinTheFloor` checks units with extra hosts at 5.3.
- Docs: configuration.md (step-2 rows, the ids, OpenShift writes `default`),
  container-security.md, migration.md (project rename, `bridge`, the ids), the sample env
  file's `mode: bridge` comment, test.md.

As built in B (2026-12-15; two Sonnet agents, the env surface then the artifacts, in place of
Opus for the resource tree, since `regen` writes the goldens; the session ran `regen` on the
owner's word of 2026-12-15, reviewed every golden diff and ran the gates; three fix rounds;
cov 97.8%, unchanged):

- Part 1, the env surface: `kubernetes.operator.image` is B's own type with `name` and `tag`;
  `OperatorImage` is always `image.registry` plus that reference. `convert` drops a registry in
  `SOLOP_IMAGE` with a warning that points at `image.registry`. `watchBrokerNamespace`,
  `sameHost` gone (parked as docs/todo.md item 22). `readOnlyRoot: true` and
  `podAntiAffinity` beside a spread other than `none` are refused in `refuseUnappliable`, so
  both load paths hold them. `dataDir` passes `workload.CheckMountSource` and the node names
  `workload.ValidHostName` on top of B's own rules.
- Part 2, the artifacts: new `internal/render/container.go` (`Compose`, `Quadlet`,
  `ComposeTeardown`), `brokercr.go` (`BrokerManifest`, `BrokerCR`, `BrokerRefs`) and
  `owner.go` (`Owner`, and `Problems`, M's refusals as one list). A role's Spec starts from
  `c.DockerEnv().Spec()` or `c.PodmanEnv().Spec()`, the set B's load hands to M's check, so
  load and render read the shared keys one way (found in review: the first build mapped them
  by hand). B adds the identity, host name, the monitor's memory and cpuset, the environment,
  secrets, the data mount, shm size and ulimits.
- The ids are filled per pair at render (1000001 and 1000002); `default` writes none. The
  built-in spread term is written only with `antiAffinityNamespaces`, as before.
- Secrets on M's `Secret`, `TLSSecret` (the `solace-util.sha256` annotation) and
  `RegistrySecret`; `regcred` unowned, keyed by `image.registry` or Docker Hub's key.
  `remove` on Kubernetes takes `BrokerRefs`; docker `remove` writes B's teardown file, which
  reads no secret.
- The tool version reaches the Kubernetes documents through `Config.SetToolVersion`, stamped
  by the command line after load.
- The extra-hosts floor (`checkExtraHostsFloor`) runs in `Check` (error) and `Deploy`
  (warning).
- A podman `healthCheck.cmd` token holding whitespace or a shell character is refused at load
  by M's check (Q6); the docs and `migration.md` say so.
- Found by the gates: the module's host-name message ends with a solace-util example and an
  underscore clause for any cause (docs/todo.md item 23).

## Both tools

- Every caller of a renderer gains an error path. M's problems are printed as one list and
  the command stops (step-1 answer 6).
- Ownership labels on every artifact; the lib annotation on every Kubernetes document; every
  string quoted; the first deploy after the upgrade redeploys.

## Settled here without a question

- Compose names follow the compose spec in M (above).
- The redeploy digest: plan AH left "which digest" and "a label on B's quadlet unit" open.
  R3's A fixture and docs/todo.md item 10 already answer both: compose keeps each tool's
  labels, and both quadlet units carry the digest label. Only the timing was open: the label
  lands in step 2 so the unit goldens change once; the compare against the running container
  needs `inspect` and the secret IDs, so it lands with the clients in step 3.
- B's `readOnlyRoot: true`, `dataDir`, node names and E14 fixes (above): each is a written
  rule B does not yet enforce.
- The Namespace stays bare in `deploy` until the last step, in both tools (R5).
- `remove` on Kubernetes through `Manifest.Refs` in both tools (K3).
- B's Secrets and `regcred` go through M's types: common artifacts live in the module
  (CLAUDE.md, 2026-11-15).

## Choices for the owner

Recommended option first. Samples in `erika-fb-tmp/road11-step2/01-choices.md`.

1. **N37, where `artifacttest` lives.** Accepted 2026-11-18: move it to the top level, with
   one ownership check for all three platforms. Since then R5 built the Kubernetes checks in
   place, and plan AH lets M only add during the round.
   a) Keep it under `containerart` and add the compose and quadlet ownership check in step 2.
      **Answered: a.**
   b) Move it in the last step, as accepted.
2. **Credentials for B's operator image.** Today `regcred` carries the broker image's
   registry and account. With E23 the operator image has its own registry (Docker Hub when
   empty). **Answered: the operator states no registry; it pulls from `image.registry` with
   the `image.*` account** (answer 2).
3. **`Pull=` and A's podman 4.5 floor.** M writes `Pull=` when a pull policy is set, and
   quadlet takes `Pull=` from podman 4.6. A fills `missing` by default, so every A unit would
   need 4.6 (B's floor is 4.7 already).
   a) Raise A's floor to 4.6. A has no 4.5 check in code, only docs and a test; by the
      session's recollection no RHEL release ships 4.5 (8.8 and 9.2 ship 4.4, 8.9 and 9.3
      ship 4.6); not checked against Red Hat's advisories. **Answered: a.**
   b) Pass the pull policy on podman only when stated (podman's default is `missing`), and
      hold the host to 4.6 then, as `extraHosts` and 5.3.
4. **B's `sameHost` beyond the names.** The ruling of 2026-11-18 makes the names
   `<name>-primary`, `-backup` and `-monitor` for three brokers on one host. The three would
   still share one `dataDir`, one ports list and one compose project. **Answered: the key
   goes and the work is parked until after v1** (answer 4).
5. **Ports under `network.mode` `host` or `none`.** M's renderers leave the ports out
   without a word (docker discards them with a warning). Both keys are M's.
   a) M's env check refuses `network.ports` with `host` or `none`, in both tools: "refuse
      what cannot be applied", never dropped silently. **Answered: a** (answer 5).
   b) Each tool refuses it as its own rule.
   c) `validate` warns; other commands say nothing.
6. **A writable `/tmp` under A's read-only root.** `readOnlyRoot` is true by default for A
   (E21). Podman's `ReadOnly=true` keeps a tmpfs at `/tmp`; docker and Kubernetes do not.
   The connector is a Spring Boot application, which creates its web server's work
   directory under `/tmp` at start (not run on an engine), and A's docs point heap dumps at
   `/tmp`.
   a) A tmpfs at `/tmp` on compose and an emptyDir at `/tmp` on Kubernetes, as M's A-shaped
      fixture; a smoke row confirms the start. **Answered: a.**
   b) Nothing now; the smoke run decides.

## What a user of each tool will see

- New bytes in every artifact: ownership labels, quoted strings, `read_only` and the pull
  policy stated; the first deploy after the upgrade redeploys.
- A: the docker restart default `always`; on Kubernetes the credentials Secret as `data`
  mounted one key at a time (a key the operator's Secret lacks stops the pod at mount);
  extra hosts on podman need 5.3; every unit needs podman 4.6; `/tmp` stays writable.
- Both: ports stated with `network.mode` `host` or `none` are refused.
- B: the compose project `solace-event-brokers` (take the old project down first); a written
  `bridge` is docker's shared bridge, and on rootless podman it is podman's bridge, not
  pasta; the Kubernetes ids are written (OpenShift users write `default`); `readOnlyRoot:
  true`, a `dataDir` with a leading `\`, `podAntiAffinity` with a spread,
  `redundancy.sameHost` and `kubernetes.operator.image.registry` are refused;
  `watchBrokerNs` is now `watchBrokerNamespace`.

## Not in this step

- Step 3: the running-container compare for podman (item 10); the down form of a compose
  remove; `execguard` and `--allow-command`; stale secrets and leftovers by name.
- The last step: `HostNetwork`, `kube.NamespaceManifest` and the line helpers go.
- Smoke (road piece 16): every artifact changes here, so the parked rows matter more. Rows
  to add: A's start under a read-only root, the init container's `wget`, B's ids on a
  running broker, whether the operator copies the resource's labels.

## Executor

Agents build, Opus for B's resource tree and A's Kubernetes move, Sonnet for M's additions;
the session reviews each diff and runs the gates in M, A and B (owner 2026-12-10 and
2026-12-13). The owner commits.

## Verification

In order: M `./scripts/dev.sh all scan` and `cov` (99.9%); then A and B each
`./scripts/dev.sh all scan` and `cov` through `go.work` (A 96.4%, B 97.8%), any change of
the total stated. Golden files change in this step only. Read-only: `gofmt -l` on changed
files, plain ASCII, doc lines of at most 100 characters.
