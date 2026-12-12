# Plan AF: the shared env keys as typed blocks in the module

Road piece 10a of "Road to the breaking tag" ([plan T](2026-12-06-plan-t-clients.md)).
Drafted 2026-12-12. Approved by the owner 2026-12-12, with the four answers below.

It moves the env keys both tools share into the module: a new package, `envblock`, holds
them as typed blocks a tool embeds, with one check and one mapping per platform, a pinned
key tree, and a test helper each tool runs against its own decoder.

A is solmq-conn-util, B is solace-util, M is this module.

## Decided before this plan

- P6 (owner, 2026-12-12): "for common keys, ok to put in M. also ok for optional keys so M
  maintain a libraries for A & B (& others) to use."
- The layout the keys follow, approved 2026-12-06
  ([../review/2026-11-17-env-layout.md](../review/2026-11-17-env-layout.md)), as changed by
  the rulings of 2026-12-10 to 2026-12-12:
  - P1: one `resources` block on docker and podman with `memory` and `cpuset`; B's
    `monitorCpuset` moves inside it; B gains a cpuset count check.
  - P2: no change. Kubernetes identity stays four keys (E22).
  - P3 and K2: `kubernetes.service.ports` is a list of `{name, port, targetPort, protocol}`
    in both tools. A's `enabled` and its `port` string go.
  - P5: a block of connector properties in A keeps kebab-case for every key.
  - F1: Kubernetes keys take Kubernetes' own words; docker and podman keep the approved keys;
    every new key is decided on its own. A's `readOnlyRoot` on Kubernetes becomes
    `containerSecurity.readOnlyRootFilesystem`.
- Each tool keeps its own defaults (2026-11-18): the keys are the same, the values a tool
  fills in are not.
- The word `default` for an identity tells M to write none, on every platform (2026-11-18).
- Each tool decodes strictly (2026-11-18). B does. A does not yet (CR-0046).
- nerdctl waits until after v1.0.0 (plan T, T6 point A).
- A compose project name allows `_` (C9).
- Standard library first; any dependency is pinned with its reason.

## How it was checked

Four read-only audits on Sonnet, spot-checked here against the code: A's config on its
adoption branch, B's config, M's sinks, and the record. Then one scratch program, run once
with the owner's word (answer 4), in the session scratchpad with yaml.v3 v3.0.1 copied from
the module cache. No repository was touched. What it showed:

| Case | Result |
| --- | --- |
| Blocks from another package, inlined, strict decoding | decodes; every value lands |
| A tool struct that inlines a block and adds its own key | decodes |
| A block inlined in a block (`Image` holds `ImageRef`) | decodes |
| A misspelled key of an inlined block | `field nmae not found in type main.Docker` (the tool's type) |
| A misspelled key of a block used as a field | `field mdoe not found in type shared.Network` (M's type) |
| A misspelled key in a list entry | `field prot not found in type shared.ServicePort` |
| A tool key spelled like a key of the inlined block | panic: `duplicated key 'name' in struct main.Clash` |
| An inlined type with its own `UnmarshalYAML` | the outer struct's own keys are refused: unusable |
| An embedded struct without the `inline` tag | its keys are unknown |
| `~` and a bare number into a string field | `""` and `"123"` |
| An absent `*bool`; an absent section held by pointer | nil; nil |

A decode error names a line and a Go type, never a key path. That is each tool's to word.

## Owner's answers (2026-12-12)

1. The package is `envblock`, with its test support in `envblock/envblocktest`.
2. Four keys one tool has today become M's own as optional keys: the `healthCheck` block on
   docker and podman (B), `kubernetes.replicas`, `kubernetes.resources.cpu` and
   `kubernetes.containerSecurity.readOnlyRootFilesystem` (A).
3. Kubernetes identity is taken in pairs in v1. One key of a pair stated and the other not
   is refused, with a message naming both keys. M's writer does not change.
4. This session ran the scratch check of yaml.v3, once.

## Settled here without a question

- **No YAML dependency in M.** The blocks are structs with tags; a tag is a string. M's own
  gates never decode a file. The decode was proven by the scratch check and is proven again
  by each tool's `envblocktest` run.
- **One block per mapping node.** yaml.v3 cannot add a key to a nested block of an inlined
  struct, and both tools add keys inside `resources`, `secrets`, `placement`, `service` and
  `containerSecurity`. So M has no whole-section struct. A tool owns each mapping node as its
  own struct and inlines M's block for that node, or uses M's block as the field type when
  it adds nothing.
- **A block has plain fields only**: no default, no custom unmarshaler, exactly the tag
  `yaml:",inline"` where it holds another block.
- **M fills no default.** A tool fills its defaults after decoding and before M's check. One
  exception is the platform's own: a port entry with no `targetPort` targets `port`, as in
  Kubernetes.
- **M checks the platform's grammar; a tool's own rule stays in the tool.** A narrower
  range, a refusal (B refuses an image digest and the id 0 on Kubernetes) or a warning (A's
  uid 0) runs after M's check, in the tool.
- **An optional key is never a field of a common block.** A tool that does not take the key
  would accept it and ignore it. A single optional key is declared by the tool that has it;
  an optional block (`HealthCheck`) is a field type.
- `docker.cli` takes `docker` only in v1.
- `targetPort` is a number in v1; both tools write numbers.
- `image.user` gets no charset rule beyond `envref`: the value lands in an encoded Secret,
  never on a command line.
- Reading of F1: Kubernetes' own words change only the port entry names and A's
  `readOnlyRoot`; `resources.memory` and the block name `containerSecurity` stay.

## Part 1: `envblock`

Outside `containerart/`; imported by nothing in the module. It imports
`containerart/workload`, `containerart/kubernetes`, `containerart/compose`, `containercli`,
`kube`, `envref`, `charset` and `internal/clientcore`. No reflection, no global, no flag.

### The blocks

| Block | Keys (yaml tag: Go type) | In a tool |
| --- | --- | --- |
| `ImageRef` | `registry`, `name`, `tag`: string | other image keys (E23) |
| `Image` | `ImageRef` inlined; `user`, `userEnv`, `pass`, `passEnv`: string | the `image` field |
| `Docker` | `cli`, `compose`, `context`, `projectName`, `name`, `restart`, `imagePullPolicy`, `runAs`: string; `readOnlyRoot`: *bool | inlined in the tool's docker struct |
| `Podman` | `rootful`: bool; `name`, `restart`, `imagePullPolicy`, `runAs`: string; `readOnlyRoot`: *bool | inlined |
| `Network` | `mode`: string; `ports`: []string | the `network` field |
| `Resources` | `memory`, `cpuset`: string | inlined in the tool's `resources` |
| `HealthCheck` (optional) | `enabled`: bool; `cmd`: []string; `interval`, `timeout`, `startPeriod`: string; `retries`: int | the `healthCheck` field |
| `Kubernetes` | `cli`, `contextFile`, `context`, `name`, `namespace`, `imagePullPolicy`: string | inlined |
| `KubeResources` | `memory`: string | inlined in the tool's `resources` |
| `Existing` | `existing`: string | a Secret a tool names |
| `Secrets` | `credentials`, `imagePull`: `Existing` | inlined in the tool's `secrets` |
| `SecurityContext` | `runAsUser`, `fsGroup`: string | the `securityContext` field |
| `ContainerSecurity` | `runAsUser`, `runAsGroup`: string | inlined in the tool's `containerSecurity` |
| `Placement` | `spread`: string | inlined in the tool's `placement` |
| `ServicePort` | `name`, `protocol`: string; `port`, `targetPort`: int | a `ports` entry |
| `Service` | `type`: string; `ports`: []`ServicePort` | inlined in the tool's `service` |

`timezone` is one top-level string key. The tool declares it; the tree pins it.

The four Kubernetes ids are strings, so a file may write `1000`, `"1000"` or `default`, and
an explicit `0` differs from unset (B's way today).

```go
// in B
type Docker struct {
    envblock.Docker `yaml:",inline"`
    Network     envblock.Network     `yaml:"network"`
    Resources   DockerResources      `yaml:"resources"`
    HealthCheck envblock.HealthCheck `yaml:"healthCheck"`
    DataDir     string               `yaml:"dataDir"`
}
type DockerResources struct {
    envblock.Resources `yaml:",inline"`
    MonitorCpuset string `yaml:"monitorCpuset"`
}
```

### The sets: one check and one mapping per platform

A tool hands the blocks of one platform to M as a set.

```go
type DockerEnv struct {
    Image     Image
    Timezone  string
    Docker    Docker
    Network   Network
    Resources Resources
    Health    *HealthCheck // nil: the tool has no healthCheck key
}
func (e DockerEnv) Check() []Problem
func (e DockerEnv) Spec() (workload.Spec, error)
func (e DockerEnv) Client() containercli.Config

type PodmanEnv struct { Image; Timezone; Podman; Network; Resources; Health } // as above
func (e PodmanEnv) Check() []Problem
func (e PodmanEnv) Spec() (workload.Spec, error)

type KubernetesEnv struct {
    Image             Image
    Timezone          string
    Kubernetes        Kubernetes
    Resources         KubeResources
    Secrets           Secrets
    SecurityContext   SecurityContext
    ContainerSecurity ContainerSecurity
    Placement         Placement
    Service           Service
    // Optional keys. Nil: the tool has no such key.
    Replicas               *int
    CPU                    *string
    ReadOnlyRootFilesystem *bool
}
func (e KubernetesEnv) Check() []Problem
func (e KubernetesEnv) Spec() (workload.Spec, error)
func (e KubernetesEnv) Client() kube.Config
func (e KubernetesEnv) PodRunAs() (workload.RunAs, error)       // runAsUser, fsGroup
func (e KubernetesEnv) ContainerRunAs() (workload.RunAs, error) // runAsUser, runAsGroup
func (e KubernetesEnv) ServicePorts() ([]kubernetes.ServicePort, error)
```

Also: `ImageRef.Check(at string) []Problem` and `ImageRef.Workload(at string)
(workload.Image, error)` for an image key elsewhere in a file, `Image.Refs(at string)
(user, pass envref.Ref)`, and the constant `KeyRootful = "podman.rootful"`, the key
`rootless.Decide` names.

### A problem

```go
type Problem struct {
    Key string // the full key path: docker.network.ports[1]
    Err error  // its text starts with Key
}
func (p Problem) Error() string
func (p Problem) Unwrap() error
```

- `Check` returns every problem, in the order of the tree. `Spec` and the other mappings
  return the first as an `error`, or nil.
- The text reads `key: rule`, or `key "value": rule` where the value may be shown. A
  `*workload.FieldError` is renamed with `At(key)`; a client's `ConfigError` (Part 2) gives
  its rule. No value is shown that the check it came from does not show.
- An index is written `ports[1]`, counted from 0.

### What each key is held to

| Key | Rule (existing function unless marked new) |
| --- | --- |
| `image.registry`, `.name`, `.tag` | `workload.Image` built as Registry, Repository, and Tag or, when the tag starts with `sha256:`, Digest; `Image.CheckPart` (new, Part 2) names the part: registry -> `registry`, repository -> `name`, tag or digest -> `tag` |
| `image.user`/`userEnv`, `image.pass`/`passEnv` | `envref.Ref.Check` on each pair |
| `timezone` | `workload.ValidTimezone` when set |
| `docker.cli`, `.compose`, `.context` | `containercli.Config{Engine: Docker, ...}.Check` (new, Part 2) |
| `docker.projectName` | required; `compose.ValidProject` |
| `docker.name`, `podman.name` | required; `workload.CheckName` |
| `*.restart` | `workload.ValidRestart(sink, w)` |
| `*.imagePullPolicy` | `workload.ValidPullPolicy(sink, w)` |
| `docker.runAs`, `podman.runAs` | empty or `default`: not stated; else `workload.ParseRunAs` |
| `docker.readOnlyRoot`, `podman.readOnlyRoot` | required (nil is refused: write true or false) |
| `*.network.mode` | `workload.ValidNetwork(sink, w)` |
| `*.network.ports[i]` | `workload.ParsePort` |
| `*.resources.memory` | `workload.ValidMemory(sink, s)` when set |
| `*.resources.cpuset` | `workload.ValidCPUSet` when set |
| `*.healthCheck.*` | a stated time passes `workload.ParseSeconds`; when `enabled`, `cmd`, `interval`, `timeout` and `retries` are required and the built `workload.Health` passes `Health.Check(sink)` |
| `kubernetes.cli`, `.contextFile`, `.context` | `kube.Config{...}.Check` (new, Part 2) |
| `kubernetes.name`, `.namespace` | required; `kube.ValidLabel` |
| `kubernetes.resources.memory` | `workload.ValidMemory(SinkKubernetes, s)` when set |
| `kubernetes.resources.cpu` (optional) | `workload.ValidKubeCPU` when set |
| `kubernetes.replicas` (optional) | 1 or more |
| `kubernetes.secrets.*.existing` | `workload.CheckSecretName(SinkKubernetes, s)` when set |
| the four ids | empty or `default`: not stated; else `workload.ParseID` (new, Part 2) |
| an identity pair | both stated or neither (answer 3); the problem is on the key not stated and names both |
| `kubernetes.placement.spread` | empty, `none`, `preferred` or `required` (new, in `envblock`) |
| `kubernetes.service.type` | `workload.ValidServiceType` when set |
| `kubernetes.service.ports[i]` | `port` from 1 to 65535; `targetPort` 0 (then `port`) or 1 to 65535; `protocol` empty, `TCP` or `UDP`; `name` a DNS label, required when there are several entries, never repeated |

A required key that is empty is a problem that says so: a tool fills its default first.

### What the mappings fill

- `DockerEnv.Spec`, `PodmanEnv.Spec`: Name, Image, PullPolicy, RunAs, Restart, Root (true ->
  `RootReadOnly`, false -> `RootWritable`), Timezone, Ports, Network, Memory, CPUSet, and
  Health when the set has an enabled `HealthCheck`. Everything else in the Spec is the
  tool's.
- `KubernetesEnv.Spec`: Name, Image, PullPolicy, RunAs (the container pair), Timezone,
  Memory, and Root when `ReadOnlyRootFilesystem` is not nil.
- `Client`: the three keys as written; a tool expands `~` in `contextFile` first
  (`tilde.Expand`), since `kube.Config` refuses one.
- `replicas`, `resources.cpu` and `placement.spread` are checked by M and used by the tool
  as plain values (`Deployment.Replicas`, `Template.CPU`, its own affinity).

### The tree

```go
type Kind int // KindString, KindBool, KindBoolOrUnset (*bool), KindInt, KindStrings, KindList
type Key struct {
    Path     string // docker.network.ports; an entry key: kubernetes.service.ports[].name
    Kind     Kind
    Optional bool   // a tool may leave the key out
    Block    string // for an optional block: its path (docker.healthCheck); all or none
}
func Tree() []Key // a fresh slice, in file order
```

47 common key paths plus the four of a port entry, and 15 optional ones (six of
`docker.healthCheck`, six of `podman.healthCheck`, the three Kubernetes keys).

M's own test holds every block's tags to the tree by reflection, in a test file.

### `envblock/envblocktest`

```go
type Tool struct {
    New    func() any                     // a pointer to a zero root struct
    Decode func(doc []byte, v any) error  // the tool's own strict decode
}
func Sample() []byte            // every common key with a value, as a YAML document
func Check(tool Tool) error     // every finding, joined
func Assert(t testing.TB, tool Tool)
```

`Check` holds a tool to four rules:

1. **Shape.** Walking the root struct by its yaml tags (through `inline`, pointers and
   lists; a field with no tag has yaml.v3's name, the lower-cased field name; `-` is
   skipped): every common key is there with the tree's Go type; an optional key that is
   there has the tree's type; an optional block is whole or absent.
2. **The sample decodes.** `Decode(Sample())` returns no error, and every sample value is
   found at its path in the decoded struct.
3. **Strictness.** For the top level and for every mapping node and list entry of the tree,
   a document holding one unknown key there is refused.
4. **No panic.** A panic in `Decode` is caught and reported with the hint that a key of the
   tool's struct is spelled like one of an inlined block.

`Sample` is generated from the tree and a table of sample values, in the plainest block
style (every string double-quoted), and pinned by a golden file in M. M tests `Check` with
fake tools; it never decodes YAML.

### The page

`docs/env-keys.md`, with the support notice under the H1: one table per section (image and
timezone, docker, podman, kubernetes) with the key, its type, common or optional, and the
rule in a few words. A root test, `TestTheEnvKeysPageMatchesTheTree`, holds the key, type
and common-or-optional cells to `Tree()`, with a second test that the comparison finds what
is wrong (the pattern of `docs/deny-lists.md`).

## Part 2: what the blocks need from existing code

- **`containerart/kubernetes`.** `Service.Port` becomes `Ports []ServicePort`, with
  `ServicePort{Name string; Port, TargetPort int; Protocol string}`. At least one entry;
  numbers from 1 to 65535; `Protocol` empty, `TCP` or `UDP`; `Name` a DNS label, required
  when there are several, never repeated. An entry writes `name` (when stated), `port`,
  `targetPort`, then `protocol` (when stated). A Service with one unnamed port renders as
  today.
- **The clients' Config rules without a client.** `containercli.Config.Check() error` and
  `kube.Config.Check() error` hold the rules `New` holds today, and `New` calls them. A field
  rule is a `*clientcore.ConfigError{Field, Rule}` whose text is
  `Config.<Field> <Rule>`, so the messages of `New` do not change. `envblock` reads the two
  parts and writes `<key>: <Rule>`.
- **One compose project rule.** `containercli` holds `ComposeOptions.Project` to
  `compose.ValidProject` instead of the DNS label rule, which refused the `_` the renderer
  accepts.
- **`workload`.** `Image.CheckPart() (part string, f *FieldError)`, with `Check` built on
  it; `ParseID(s string) (uint32, *FieldError)`, one plain decimal id from 0 to 2147483647
  with no sign and no leading zero, field `id`.

## Part 3: docs and records

- `docs/developer.md`: the package rows (the imports table is gated); the rule sentences P6
  narrows; how to add a shared key; the new client and Service surface.
- `README.md`: the package row and a link to `docs/env-keys.md`.
- `CLAUDE.md`: one clause, that the shared env keys are the module's own.
- `docs/test.md`: every new test and the totals (gated).
- `docs/smoke.md`: one row, a Service with two named ports on a real cluster.
- Package comments that call a key the tool's where it is now M's (`rootless`, `envref`,
  `workload.FieldError`).
- `docs/review/2026-11-17-env-layout.md`: a dated corrections block at the top (P1, K2, A's
  service keys, A's `readOnlyRootFilesystem`, B has no Kubernetes CPU key, nerdctl waits),
  pointing to `docs/env-keys.md`. The trees are not rewritten.
- Status notes on the planning lines P6 reverses: `docs/todo.md` ("the module holds no
  tool's keys"), N21, and the design note of 2026-11-15 ("Config ... stays in each tool").
- [Plan T](2026-12-06-plan-t-clients.md): road row 10a.

## What stays in each tool

- Reading the file, strict decoding, and the wording of a decode error.
- Its defaults, filled before M's check, and its own rules, run after.
- Every key that is not in the tree, and every mapping node as a struct of its own.
- Turning `placement.spread` into affinity; B's operator resource, key by key.
- Resolving a credential (`envref.Ref.Resolve` with the tool's lookup and reserved names).

## Handed to road piece 11

- A's adoption branch is 4 commits behind A's `main` (78f2bf4, f4f7593, eb0f2a1, 784c9fc).
  Bringing it up to date is the owner's git operation before A's round. One of them
  (eb0f2a1) adds `resources.{cpu,cpuset,memory}` on docker and podman; `resources.cpu` there
  is outside the approved layout and has no sink in M.
- A: strict decoding (CR-0046), which flips `TestParseEnvUnknownKeyIgnored`; `spec.Expand`
  skips secrets by a struct tag it cannot put on M's fields, so it needs a skip by key path;
  `Port.UnmarshalYAML` goes (a bare number decodes into a string); its Kubernetes messages
  gain the `kubernetes.` prefix; `service.enabled` goes (no ports, no Service).
- B: its built-in probe fills `healthCheck.cmd` before M's check; the cpuset count check (P1)
  needs a counter beside `workload.ValidCPUSet` if B has none; `convert` and the generator
  page write keys by name.
- Both: message texts pinned by tests change to M's wording; examples, goldens and
  `docs/configuration.md`; one `envblocktest.Assert` test each.
- The rule text for `image.name` says "the repository", `workload`'s word for that part.

## Tests

- `envblock`: every block's tags against the tree; every row of "What each key is held to",
  good and refused, with the key path and that no hidden value is shown; the identity pair
  rule both ways; `default`; a required key left empty; every mapping, field by field; the
  port entry rules; the order of `Check`.
- `envblocktest`: a fake tool that passes; one fake per rule that fails it (a missing key, a
  wrong type, a half optional block, a decode error, a value that does not land, a decoder
  that accepts an unknown key, a decoder that panics); the sample golden.
- `containerart/kubernetes`: one port as today's golden; two named ports; each refusal.
- `containercli`, `kube`: `Config.Check` row by row; `New`'s messages unchanged; a project
  name with `_` accepted, one with an upper-case letter refused.
- `workload`: `CheckPart` per part; `ParseID` rows.
- Root: the env-keys page gate and its twin.

## Executor

Sonnet agents, in order: Part 2, then Part 1 with the page and its gate, then Part 3. They
run no go command, dev script or engine; git read-only. This session reviews each diff and
runs the gates (owner's exception of 2026-12-10). The owner commits.

## Not in this plan

- Any change to A or B, or to `paritydoc/body.md`.
- A key path in a decode error; a YAML library in M.
- `resources.cpu` on docker and podman; `ulimits`; `dataDir`; `libs`; `monitorCpuset`.
- A half identity pair on Kubernetes; a named `targetPort`; nerdctl.

## Verification

- `./scripts/dev.sh all scan`: build, vet, test (with the root gates), scan.
- `./scripts/dev.sh cov` against the 99.9% floor; `DEV_RACE=1 ./scripts/dev.sh test`.
- Text checks on new and changed documents: plain ASCII, lines of at most 100 characters
  outside tables and code.
- `git status`: only M's files; `paritydoc/body.md`, A and B untouched.

## AF as built (2026-12-12)

Built by three Sonnet agents (Part 2, Part 1, the docs in two passes), reviewed and gated
here. `./scripts/dev.sh all scan` passes, the race run passes, and the coverage total is
99.9% with every new function at 100%. `containercli.New` reads 95.0% where it read 96.9%:
its rules moved into `Config.Check`, so the one statement no test reaches is now one of
fewer. The catalogue holds 148 test files and 1260 test functions.

What differs from the plan above, or was settled at the build:

- **`KindBoolOrUnset`**, not `KindOptBool`: "optional" already means a key a tool may leave
  out.
- **An optional single key may be its type or a pointer to it** in a tool's struct
  (`Replicas int` or `*int`); a `*bool` key is always the pointer.
- **`Config.Check` returns the first refusal.** So the three client keys of a platform give
  one problem at a time, in the order of the tree. The Podman refusal that names three fields
  and a `kube` `ContextFile` refused by `charset.CheckHostPath` stay plain errors;
  `envblock` runs `CheckHostPath` itself under the key `kubernetes.contextFile`.
  `containercli.Config.Check` also holds the `Engine` rule.
- **A health check's `retries`** has no rule of its own: an enabled block with 0 is refused
  by `workload.Health.Check`. That check runs only when the block has no earlier problem, so
  one key never carries two.
- **A credential problem** is put on the key its text starts with: both keys set is on the
  literal key, a bad variable name on the `Env` key.
- **The mappings beside `Spec`** (`PodRunAs`, `ContainerRunAs`, `ServicePorts`) return the
  first problem under their own keys only. `Spec` returns the first of the whole set.
- **`kubernetes.replicas`** sits after `kubernetes.imagePullPolicy` in the tree.
- **`envblocktest`**: a shape finding ends the check, since the decode rules would only repeat
  it; the sample holds one key of each credential pair and leaves the other empty; the
  two-port Service golden is compared directly and is not one of the package's listed goldens.
- **Found in review and fixed here:** the walk of a tool's structs now stops at a struct
  that holds itself. A's `affinity` key is a `yaml.Node`, which does, and the walk would not
  have ended. The fields of `ServicePort` follow the K2 order. One test helper ordered list
  entries wrongly.
- **The formatter.** One new test file failed the `gofmt -l` check of the vet gate. The diff
  was read with `gofmt -d` (which writes nothing) and applied by hand.
- **No package layout table exists** beside the build table in docs/developer.md, so the two
  packages are described in its AF row, and the walkthrough is "Adding a shared env key".
