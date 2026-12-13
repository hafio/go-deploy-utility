# Plan AH, steps 0 and 1: the branches and the env file

The first go-ahead note of the round planned in [plan AH](2026-12-12-plan-adoption.md).
Drafted 2026-12-12. The owner answered choices 1 to 8 the same day and the last four points
on 2026-12-13, plan AH's shape among them. Approved 2026-12-13 (owner: "both both"), with one
addition to step 0 in A (the three `dockergen` tests, below).

A is solmq-conn-util, B is solace-util, M is this module. The choices with their samples are in
`erika-fb-tmp/road11-step1/`; the reads behind them are `erika-fb-tmp/road11/findings/`
(`a1-env-artifacts.md`, `b1-env-artifacts.md`, `a3-app-keys.md`).

## Decided before

- The key layout: docs/review/2026-11-17-env-layout.md with its corrections, and the rulings
  P1, P3, P5, P6, K2 and F1 of 2026-12-12.
- E2: a key the tool does not know is refused; no key is kept only to refuse it by name.
- E24: `cli`, `context` and `contextFile` replace the free `command` keys.
- [Plan Z](2026-12-11-plan-tilde.md): a leading `~` in a path key is expanded by
  `tilde.Expand`; a `${VAR}` is passed on as written; A loses `spec.Expand`.
- [Plan AF](2026-12-12-plan-env-blocks.md): the shared keys are M's blocks, one check and one
  mapping per platform, `envblocktest.Assert` in each tool. M fills no default.
- [Plan AG](2026-12-12-plan-module-gaps.md): `cpu` on docker and podman, `extraHosts`.
- Migration is out of scope (2026-11-14): a file from before the change is edited by hand,
  and each tool ships a page that says how.

## The owner's answers (2026-12-12)

| # | Choice | Answer |
| --- | --- | --- |
| 1 | B: names inside the broker's keys | 1B: "- and . passes, tested". Lower-case letters, digits, `-` and `.`; `_` is refused. Upper case is refused (U1, 2026-12-13) |
| 2 | B: the port rules B keeps | 2B: "k8 common behavior should reside in M" |
| 3 | B: the three old Secret-name keys | "ignore old keys ... updating it now: validate also ignore". `convert`: C2, the password as material (2026-12-13) |
| 4 | B: the default compose project | 4A: `solace-event-brokers`, with a migration note |
| 5 | B: the mate site's command key | 5A: `cli`, `context`, `contextFile` |
| 6 | Both: M's list of problems | 6A: the whole list is printed, then the tool stops |
| 7 | B: `convert` and a wrapped kubectl | 7A: `cli: kubectl` and a warning |
| 8 | A: the spelling of A's own keys | "only top level keys are camel, the rest will remain kebab or follow the original convention (what it ultimately lands up in)" |
| 9 | Who runs the gates in A and B | The session runs the dev-script gates on the adoption branches (2026-12-13); the owner commits |

Answer 3 replaces the answer of 2026-11-27, which had `validate` warn. Answer 8 narrows E1 and
P5: four nested keys that would have become camelCase stay as they are.

## Step 0: the branches

The owner's git operations (plan AH, Part 1): A's `main` is merged into
`adopt/go-deploy-utility`; B's `adopt/go-deploy-utility` is cut from `main`. Then one small
commit per tool:

- `go.work` points at this checkout and stays untracked (A's `.gitignore` has it on the
  branch; B's is checked).
- The `toolchain` line of `go.mod` says go1.27.5, as M's.
- The `build` task stamps M's version into the binary (`internal/libver`, docs/consuming.md):
  the version `go list -m` gives for the module, or `devel` when `go.work` replaces it with
  this checkout, so a local build never claims a release it was not built from.
- In A only (added on approval, owner 2026-12-13): `TestRenderFull_WithEverything`,
  `TestRenderFull_Minimal` and `TestRenderResources` in `internal/dockergen` take the list
  layout M writes since plan AG (the dash at the parent key's indent). Through `go.work` they
  fail on the branch today; against the pinned v0.1.3 they pass.
- In B, for the same reason (owner 2026-12-13, "ok"): the compose goldens
  `docker_compose_primary`, `docker_compose_healthcheck` and `docker_compose_standalone` in
  `internal/render/testdata` take the same layout, two lines each (`- ALL` and
  `- no-new-privileges=true`). The only golden files of rendered artifacts in step 0.

A's `main` was merged into its branch on 2026-12-13 (merge `9413263`). Both tools already carry
the toolchain line and an untracked `go.work`, so each commit holds the stamp, A's also the
three tests and B's the three goldens. No behaviour changes in step 0. A's commit is `b09e513`.

## Step 1 in M

One addition, from answer 2: `kubernetes.Service` and `envblock`'s Service check refuse two
ports with the same number and protocol (an absent protocol is TCP), which the API server
refuses too. The problem is named at the later entry, `kubernetes.service.ports[2].port`.
Nothing else changes in M; `paritydoc/body.md` waits for step 6.

Added 2026-12-13 (owner: "error. but i think this should reside in M"): `KubernetesEnv`'s check
refuses `kubernetes.secrets.imagePull.existing` beside a registry account in the image keys
(`image.user`, `image.pass`, `image.userEnv`, `image.passEnv`); A let the named Secret win
without a word. The problem is on `kubernetes.secrets.imagePull.existing`. Half an account stays
A's own rule. Built and gated the same day: rows in `TestKubernetesCheck`,
`TestKubernetesStatesNothing` and `TestKubernetesCheckOrder`; the sample document of
`envblocktest` (and its golden `testdata/sample.yaml`) leaves the pull Secret empty, as it
leaves one key of each credential pair empty.

As built (2026-12-13): the check sits beside the range check of `.port` in `Service.doc` and in
`servicePorts` (a port outside 1 to 65535 gets only its range problem); the message names the
earlier entry and ends "change the port or the protocol"; `docs/env-keys.md` states the rule.
Rows were added to `TestService`, `TestKubernetesCheck` and `TestKubernetesStatesNothing`, so
the totals stay 151 files and 1286 functions. Gates: build, vet, test, scan, race test, cov
99.9% (the same six functions below 100%).

Added 2026-12-14 (owner: "similar to k8, library should refuse any well known standards (if
unit is required by platform, library will prevent it)"): `workload.ValidMemory` refuses a
compose or quadlet memory limit below 6m (6291456 bytes), the least docker and podman accept
for a container, so `docker.resources.memory` and `podman.resources.memory` fail at load
rather than at the end of a deploy. A bare number stays a byte count, since both engines take
it. The message does not show the value. A's own floor (`checkMemoryFloor`) goes, and its
rows expect the module's problem.

As built (2026-12-14): `ValidMemory` runs the grammar first, then `sizeBytes` (a count at or
above the floor is not multiplied, so nothing overflows). `TestValidMemoryAndShmSize` splits
its rows into accepted, below the floor (still a valid shm-size), too large to multiply and
refused, on both sinks; `envblock`'s engine table has two rows (`5m`, `6898`) on
`<platform>.resources.memory`; `docs/env-keys.md` says at least 6m. Gates: build, vet, test,
scan, race test, cov 99.9% (the same six functions below 100%). In A, `checkMemoryFloor`,
`minContainerMemory` and `containerMemoryRE` went; `TestContainerResourcesRejected` expects the
module's problem, and `TestSharedProblemsFirstAndOnce` keeps its order check with A's
`libs.dir` rule as the own problem. A's gates green, cov 96.4% as before. (Committed as
90b0045 in M and 52efbf0 in A; replaced by the correction below.)

Corrected 2026-12-14 (owner: "M should only refuse values without units, A need to gate with
6m floor"): M has no floor. `workload.ValidMemory` refuses a compose or quadlet memory limit
written without a unit (b, k, m or g, either case), since a bare number is read as bytes, so
`6898` meant as megabytes is refused at load. Kubernetes quantities are unchanged (my reading:
the ruling is about the docker and podman keys). A's own `checkMemoryFloor` comes back as it
was; its bare-number rows now expect the module's problem.

As built (2026-12-14): `memoryFloor` and `sizeBytes` went; `ValidMemory` refuses a value whose
last character is not a unit ("has no unit: write b, k, m or g after the number, for example
512m; a bare number would be read as bytes"); shm-size still takes a bare number.
`TestValidMemoryAndShmSize` and one `envblock` engine row (`6898`) cover it, the shared
`validSpec` memory became `512M`, and `docs/env-keys.md` names the unit. Gates: build, vet,
test, scan, race test, cov 99.9% (the same six). In A the floor is back; its pattern now
requires the unit, so a bare number gets the module's problem alone. A's gates green, cov 96.4%.

## Step 1 in A

- The decoder is strict. `TestParseEnvUnknownKeyIgnored` turns into its opposite. An unknown
  key inside `connections.<name>.solace` or `.mq` is still a connector property (the owner's
  exception). `CertSources` checks its own keys, since strictness stops at a custom
  unmarshaler.
- The structs inline M's blocks (the list is `a1-env-artifacts.md`, section 2). A's shared
  `Resources` type splits by platform; the fields that repeat a tag of an inlined block go;
  `Port.UnmarshalYAML` and the `create` unmarshalers go.
- Keys: the platform sections and `image` move to the approved layout (30 keys move, 13 are
  new, about 22 kept-to-refuse keys go). Outside them only five top-level names change:
  `javaOptions`, `extraHosts`, `leaderElection`, `solaceDefaults`, `mqDefaults`.
  `docker.resources.cpu` and `podman.resources.cpu` are declared by A beside the inlined block.
- A fills its defaults before M's check: `readOnlyRoot` true, `runAs` `1000:0`, the four
  Kubernetes ids, `imagePullPolicy` `missing` on docker and podman, `service.type` `ClusterIP`,
  `projectName`, both names, `cli`. A bare uid is turned into `uid:0` first.
- A's own rules run after M's check: the 6m memory floor, the length of the derived names, the
  rootless range and uid 0 warnings, one replica in standalone mode, the `_GEN_` prefix. A
  `host-gateway` entry on Kubernetes is an error in `validate`, from M once plan AI is built,
  and every other command leaves it out without a word (owner 2026-12-12; A warns today).
  The live podman checks stay as they are in this step; the floor check replaces the
  `host-gateway` one in step 2.
- `spec.Expand` goes. `tilde.Expand` runs on A's path keys. A's table of fields says, per
  field, whether a `${...}` is refused (the field has a grammar) or passed on (free text); the
  table is part of the build and of `docs/configuration.md`.
- `validate` prints every problem as today. The other commands print M's whole list, then
  stop; A's own rules still stop at the first.
- Only `validate` and `deploy` need the full env file (owner 2026-12-13: "only validate and
  deploy requires full env.yaml. all other commands only require the bare minimal env.yaml to
  execute"); `generate`, which renders the same artifacts, is read with them. `remove`,
  `start`, `stop`, `restart`, `status`, `logs` and `cli` decode strictly but run neither M's
  check nor A's full rules, and work with a file that holds only the keys they use.
- `remove` deletes what the given env file names (owner 2026-12-13: "generate the k8 yamls
  without any validation (omit any missing parts) and delete based on that"). On Kubernetes:
  the Deployment and `<name>-config` always; the Service when `service.ports` has entries;
  `<name>-credentials` when a connection names a user or password and
  `secrets.credentials.existing` is not set; `<name>-image-pull` when the image account is set
  and `secrets.imagePull.existing` is not; `<name>-stores` when `tls.stores` lists stores the
  tool builds; `<name>-libs` when `libs.pvc.create` is stated, with its PV when that block
  names nfs. A Secret named in an `existing` key is never deleted. No lookup first: one
  `delete --ignore-not-found`, and the preflight asks `can-i delete` only for the kinds in that
  set. On podman the secrets are those the file names plus those the deployed unit's `Secret=`
  lines name while the unit is there. Docker takes the project and service names only.

As built in A (2026-12-13; five fix rounds, an independent review, gates green, cov 96.4% as
before): `<name>-credentials` is in the remove set for any credential env.yaml states that
deploy puts in that Secret (a connection's, the leader session's, a management user's, a store
password); a credential only in a workflow file is not seen, so on Kubernetes that Secret can
stay (documented). No Secret named in any `existing` key, `tls.stores.<n>.existing.secret.name`
included, is in the set. `remove` without `kubernetes.namespace` is refused before the prompt,
naming the key. `status`, `logs` and `cli` hold the names from the file to a DNS-1123 label.
A wrong-type value reads "line N: <key> takes a number" (or a list, a block, text), never the
value or a Go type. Guard messages name the key written (`docker.context`, `--command`). No
golden of a rendered artifact changed.
- Until step 3 one small function builds the old command line from `cli`, `context` and
  `contextFile`.
- Files: the example env file, the golden env file, the generator page, `docs/configuration.md`
  and the pages that name keys, a new migration page, and one test calling
  `envblocktest.Assert`.

## Step 1 in B

- The structs inline M's blocks (`b1-env-artifacts.md`, section 2). Five fields that repeat a
  tag of an inlined block go; the `Command` type leaves the docker block.
- Keys: 45 key paths change, 15 are new, 16 kept-to-refuse keys go. The mate site takes `cli`,
  `context` and `contextFile`.
- `extraHosts` is new in B (owner 2026-12-12: "add extraHosts to B now"): B declares M's
  optional top-level list and hands it to M's check on every platform. It reaches the compose
  file and the quadlet unit in step 2. On Kubernetes B refuses the key at load, in every
  command (owner 2026-12-13): the operator's resource has no field for host entries.
- By the same rule ("Refuse what cannot be applied", docs/developer.md) every key B takes
  that reaches Kubernetes is held against the operator's resource in this step; one B applies
  elsewhere and cannot apply there is refused at load. A key B does not take at all stays an
  unknown key.
- The three old Secret-name keys (`kubernetes.adminSecret`, `tlsServerSecret`,
  `imagePullSecret`) stay as three fields that every command reads and ignores, with no
  warning. B builds each Secret under its derived name from the material in the file, or uses
  `secrets.<kind>.existing` when that is stated; both is an error.
- B fills its defaults before M's check (`b1-env-artifacts.md`, 2.4), `docker.projectName`
  `solace-event-brokers` among them. `network.mode` is no longer filled.
- B's own rules run after M's check: the names of nodes and users (answer 1: an upper-case
  letter is refused, never lower-cased on load, so a standalone host whose own name breaks
  the rule needs `redundancy.primary.name` stated); a Service port
  name held to `workload.ValidPortName`, since the operator copies it to the container port;
  unique container ports; the cpuset count against the tier; a stated memory below the tier's
  default memory (owner 2026-12-14: "B will additionally refuse any memory that is less than
  the tier specification"), on every platform; `monitorCpuset`; an absolute
  `dataDir`; the version gate; an id of 0; a digest in `image.tag`; the length of
  `<name>-monitor` under `sameHost`; `loadBalancer` keys only with `LoadBalancer`.
  B's own unique-service-port check goes: M's replaces it.
- B prints M's whole list, then stops; its own rules still stop at the first.
- Only `validate`, `deploy` and `generate` need the full env file, as in A (owner 2026-12-13:
  "Same as A"). Every other command decodes strictly, runs the guards on the keys that reach a
  shell, and works with a file that holds only the keys it uses. `remove` keeps the delete set
  it has: the broker CR rendered from the file and the Secrets B builds under their derived
  names, never a Secret the file only names, with `can-i delete` asked only for those kinds.
- `convert` writes the new keys, and maps `KUBE` by answer 7. When the old file holds both
  the admin password and an old Secret name, `convert` writes the password as material (C2,
  owner 2026-12-13): B builds the Secret under its derived name, the old Secret stays behind
  in the cluster, and `convert` and the migration page say so. The generator page, the sample
  env file, the README and the docs follow; a new migration page, which says to take the old
  compose project down first; one test calling `envblocktest.Assert`.
- The comment bug in `convert` (`admin.additionalUsers` for `semp.additionalUsers`) is fixed.

As built in B (2026-12-14; five fix rounds, an independent review and its re-check, gates green,
cov 97.8% against 97.7%):

- `needsFullEnv` marks `validate`, `deploy` and `generate`, which run `config.Load`; every other
  command runs `config.LoadLight`. The light path holds every value that is present to its
  grammar (`presentProblems` keeps a module problem only where its key holds a value;
  `validateLightValues` runs B's own grammars) and skips only not-stated checks, cross-key
  rules and B's product rules. An unset `...Env` variable is left empty there and fails where
  it is used, naming the key. A light `broker` command refuses a missing `kubernetes.name` or
  `kubernetes.namespace` before any prompt.
- The CR and Secret goldens changed in their Secret names only: the sample's old names are
  ignored now, so the derived names show. This is the one exception to "no golden changes".
- The four Kubernetes ids are not filled in step 1, since filling them changes the CR; the fill
  moves to step 2 with the renderers. Container names follow the module's DNS-label rule.
  `podman.quadletDir` and `podman.baseDir` are unknown keys and the legacy cert-bundle cleanup
  went (E19, E20). A bare port entry is written with both sides, through the module's port type.
- Found in review and built: the CR values B writes as-is are held to their grammar on both
  paths (`serviceAccount`, `storage.class` and the claims as DNS subdomains, the anti-affinity
  namespaces as labels, `loadBalancer.ip` as MetalLB's address list, `ipPool` as a subdomain,
  the nodeAffinity operator); `dataDir` must be absolute, not start with `-` and not be the
  root, at load and again before `--delete-data`; memory below the tier's memory is refused.
- `--allow-command` widens nothing for the client keys now (open for step 3, as in A). The
  generator page takes the new keys and mirrors the new rules (its JavaScript is untested).
  Five passages of B's CLAUDE.md follow the new code (owner: yes). Nine `internal/broker` and
  `internal/k8s` files that were not gofmt-clean at the last commit are left alone.

## Both tools

- Order at load: decode strictly, resolve the `...Env` references, the tool's defaults,
  `tilde.Expand` on the path keys, M's check, the tool's own rules.
- No artifact changes in this step. A new key that only the new renderers read
  (`readOnlyRoot`, `imagePullPolicy`, `network.mode`, `compose`, `context`) is checked now and
  takes effect in step 2. The golden files of rendered artifacts do not change.
- Messages for a shared key are M's: the full key path, no echoed value.

## Settled here without a question

- B does not know `docker.resources.cpu`, `podman.resources.cpu` or
  `kubernetes.containerSecurity.readOnlyRootFilesystem`: each is an unknown key (E2).
- A refuses an empty toleration at load; A's compose project name may hold `_`; A with no
  `kubernetes.service.ports` writes no Service.
- `workflows.file_pattern` keeps its `_`, by answer 8.
- Each generator page is updated by hand and keeps the test it has.
- Which credentials pull B's operator image when it has its own registry is asked at step 2.

## Open

Nothing. Answered 2026-12-13: upper case in B's names is refused (U1); `convert` writes the
password as material (C2; C1, `existing: <name>`, was recommended); the session runs the gates
in A and B (choice 9); plan AH's shape is approved; this note is approved.

## Tests

- M: a refused and a passing row for the Service port pair, in the renderer and in `envblock`;
  coverage stays at or above 99.9%.
- Each tool: `envblocktest.Assert`; a row per moved key in the tool's own check table; every
  default filled before M's check; every own rule after it; the strict decoder against one
  unknown key per section; the three ignored keys of B; `convert`'s table for `KUBE`.
- A tool's coverage total is stated against its last recorded one, with the reason when code
  left the tool.

## Executor

Agents build each part, at a level fitted to the work: M first, then A, then B, each on the
tool's branch `adopt/go-deploy-utility`, which the owner has checked out. The session reviews
every diff. The session runs the dev-script gates in M and, on the adoption branches, in A and
B (owner 2026-12-13); it never checks out, pushes or tags. The owner commits.

## Verification

M: `./scripts/dev.sh all scan`, `cov`, `DEV_RACE=1 ./scripts/dev.sh test`. Then in A, then in
B: `./scripts/dev.sh all scan` and `cov` through `go.work`. `git status` in each repo shows
only that step's files, and no golden file of a rendered artifact among them.
