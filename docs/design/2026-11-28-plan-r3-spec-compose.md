# Plan R3: the container description and the compose renderer

Approved by the owner 2026-12-01 with the answers below (drafted 2026-11-28); R3a first. R3a
shipped in `c4cb7ee` (2026-12-03, coverage 99.8%). R3b approved 2026-12-04 with the points in
"R3b settled at its go-ahead" below. R3 is
the third build step of the rendering work (design note
2026-11-15, sections 8 to 11; consolidation draft
[2026-11-17-container-description.md](2026-11-17-container-description.md), sections 3, 4, 5.1,
5.3, 5.5, 6, 7 and 8). It adds `Spec` and its checks, then the first renderer, compose. It
changes no tool and no tag. The plan follows R1
([plan](2026-11-17-plan-r1-workload-checks.md)) and R2 ([plan](2026-11-27-plan-r2-writer.md)).

Split. One review would be too large (about 70 new names, 20 test files, 6 goldens). The step is
two parts in this one file, each with its own tests, docs and gate, and R3b starts only after
R3a passes and is reviewed:

- R3a: `Spec`, its value types and `Spec.Check(Sink)`, with the cross-field checks (section 6 of
  the draft). Package `workload` only. No writer use, no renderer.
- R3b: `compose.File` and its render function, the compose goldens, and one small deny list
  edit. Packages `containerart/compose`, `internal/posture`, `containerart/writer` (one function).

Executor: Sonnet agents launched by this session. This session reviews the diff. The owner runs
every gate.

## Why this step third

R1 shipped the field checks, R2 the writer and the deny lists. What both wait for is the one
description a tool fills and the first renderer that turns it into bytes. Compose goes first
because both tools write compose today, so the renderer can be compared line by line with what A
and B produce (draft section 7.1 and 7.4). Quadlet and Kubernetes then reuse `Spec` unchanged.

Points the R2 review corrected, applied here: every claim about a list or a test is checked
against the shipped code (the deny list of `internal/posture` and its tests are quoted below);
a test row names what it asserts, not what it hopes.

## Owner's answers (2026-12-01)

The points the draft left open, numbered as drafted ("open N" below means these), each with the
owner's answer. The plan is written to the answers.

1. Conflict, S1 against S2 (`shm_size`, `ulimits`). S1 (2026-11-17) said B passes both as
   extras. S2's answer (same day, after the owner asked for an assessment) made both typed
   `Spec` fields M writes, and section 11 says "B passes no extras". The shipped compose deny
   list follows S1: `shm_size` and `ulimits` are allowed, and `TestComposeExtraAllowed` pins it.
   A tool passing both a field and an extra would write the key twice, and the writer refuses a
   duplicate key. Recommendation: S2 wins. R3b adds `shm_size` and `ulimits` to the "keys M
   writes" group of `ComposeExtra`, changes the two R2 test rows, and the extra is refused with
   `extra key "shm_size" is a key M writes itself`. Quadlet `ShmSize` and `Ulimit` have the same
   conflict (`TestQuadletExtraDenied` says they pass); that edit belongs to the quadlet step and
   is noted in the draft now. Answer (owner, D1): typed fields M writes, as recommended.
2. Fields that belong to another sink (`Secret.EnvVar` on quadlet, `Secret.Key`, `Secret.Volume`,
   `Config.Key`, `Identity.Version` and `Digest.EnvVar` outside their sinks). The draft rule
   "a field a sink cannot express is refused" fits features (host name, ulimits on Kubernetes)
   but not an input that only one sink reads: `Identity.Version` is "never on compose", meaning
   not written. Recommendation: sink-specific inputs are ignored on the other sinks and the doc
   of each says so. Features the sink cannot express stay refused (draft 6.6). A tool then fills
   one `Spec` for any sink. Answer (owner, D2): ignored elsewhere, as recommended.
3. Label key and value grammar. No label design note exists (review item 4 asked for one). The
   draft recommended the Kubernetes qualified name on every sink. Answer (owner, D3): one rule
   per sink, so a compose or quadlet description is not held to Kubernetes; a description valid
   on compose may be refused on Kubernetes. `CheckLabelKey(sink, key)`:
   - every sink: an empty key, and a key under a reserved prefix, are refused;
   - Kubernetes: the qualified name (an optional DNS subdomain prefix of at most 253 characters
     and `/`, then a name of at most 63 characters of letters, digits, `-`, `_`, `.`, starting
     and ending with a letter or digit);
   - compose and quadlet: `CheckText`, and no whitespace (`unicode.IsSpace`), `=` or `$`. The
     compose writer refuses `$` and a space in a data key (`writer.DataKV`), and podman splits
     `key=value` at the first `=`; one rule for both keeps a compose description valid on
     quadlet. No length limit.

   A and B's keys (`solace-connector/le-mode`, `solace-util.deploy-sha256`) pass on all three
   sinks. Values are as drafted: `Identity.Tool` and `Identity.Instance` take the Kubernetes
   label-value grammar on every sink (63 characters), since the five ownership labels are M's
   and the same on every sink (taken as stated with D3, not asked separately); a tool's own
   label value is held to that grammar only on Kubernetes, and to `CheckText` on compose and
   quadlet.
4. One new writer function. Draft 6.12 says no `$` interpolation can arise from extras, but a
   `Node` is sealed and compose cannot see an `Interp` inside a tool's extra. Recommendation:
   `writer.Interpolates(n Node) bool` (true when the tree holds an `Interp` node), and compose
   refuses such an extra. It is read-only, adds no node kind, and has its own tests in R3b.
5. Compose helpers stay exported. N25 makes `compose.Quote`, `Escape`, `FlowList`, `Secret`,
   `ServiceSecrets` and `TopSecrets` private "in the renderer step". Both tools still call them
   and would stop building through the untracked `go.work`. Recommendation: R3b only marks them
   in their docs as replaced by `File.Render`; they become private in the last adoption step,
   together with `Posture`.
6. `environment: "VAR"` of a top-level secret. Today both tools write the variable bare. The
   writer has no bare-name node and a closed `Word` list of one name is a trick. Recommendation:
   quoted (ruling 9: every text value a tool supplies is quoted; the name passes
   `CheckComposeVar`). Compose reads both forms the same. Both tools' goldens change this line.
7. Sink-specific writing choices without a recorded answer, taken as stated (none needs more than
   a nod): an empty `Config.Content` is refused (a config of nothing is a tool bug); secret,
   config and mount targets must be clean absolute paths with no `:` (equal to `path.Clean`), so
   the nesting test is exact; a network word is written bare through `Word` (as `network_mode:
   host` is today); `ValidProject` returns a bool as the draft says.

Points 4 to 7: Answer (owner, D4): accepted as recommended.

## Conflicts between sources, and how the plan reads them

- C1 sample order (review) against draft 5.3 (mount order, no tmpfs, `pull_policy`, `cpuset`,
  `shm_size`, `ulimits`, extras). The draft is later and includes P4 and S2: it wins.
- C1 sample puts `entrypoint` and `command` after `restart`. They are extras now (P4) and sit at
  the extras position, after `ulimits` and before `networks`. A's golden moves them.
- Draft section 4 says `pull_policy` is "after image"; 5.3 puts `container_name` after it. They
  agree on `image`, `pull_policy`, `container_name`, and the plan follows 5.3.
- Draft section 2 says `compose.File` has `Extra []Setting` and "Setting extras"; section 3.1
  types it `Setting{Key string; Value writer.Node}`. Section 5.5's `writer.Map` is the Kubernetes
  form. Compose takes the list of `Setting`.
- R2 plan says `compose.Posture` is made private by the renderer step; see open point 5.
- Draft 5.1 doubles `$` in compose block text; the shipped `writer` does it in `block`. The plan
  relies on that and pins it in a golden.

# R3a: `Spec`, its value types and its checks

Package `containerart/workload`. Imports stay `execguard`, `envref` and the standard library. No
package variable holds state. No renderer, no writer, no file system. `Spec` is data; every check
is a function or method returning a `*FieldError` or an `error` built from them.

## R3a files and names

| File | Contents |
| --- | --- |
| `spec.go` | `Spec`, `RootFS` (`RootUnset`, `RootReadOnly`, `RootWritable`), `EnvVar`, `Spec.Check` |
| `labels.go` | `Identity`, `Label`, `DigestLabel`, `CheckLabelKey`, `CheckLabelValue`, `ReservedLabelPrefixes`, `Identity.Labels` |
| `files.go` | `Mount`, `Relabel` (`RelabelNone`, `RelabelShared`, `RelabelPrivate`), `Secret`, `Config`, `CheckTargets` |
| `image.go`, `port.go` (edits) | `Image.Check`, `Port.Check` |

`Spec` fields are exactly those of draft section 3, in that order, without `Entrypoint`,
`Command` and `Tmpfs` (P4 never had them as fields). `Port.Name` and the Kubernetes-only items
`Pod`, `Resources` and `Probe` are the Kubernetes step's and are not added.

| Name | Signature | Refuses, and what it says |
| --- | --- | --- |
| `Spec` | struct, draft section 3 | the zero value of a required field (`Identity`, `Name`, `Image`, `Root`) is an error; no optional field has a default that widens. Doc: one `Spec` is one container, the zero value of an optional field writes nothing |
| `RootFS` | `int`; `RootUnset` is zero | `RootUnset` is refused: "state read-only or writable; M has no default" |
| `EnvVar` | `struct{Name, Value string}` | name by `envref.ValidName`, value by `CheckText`; the value is never echoed, the name is |
| `Spec.Check` | `(s Spec) Check(sink Sink) error` | every field for the sink, then the cross-field checks below. Returns `errors.Join` of every `*FieldError` found, nil when none; never a typed-nil. An invalid sink returns one error and checks nothing else. Fields are named in lower camel case with an index or key: `identity.tool`, `pullPolicy`, `env["NAME"]`, `secrets[1].target`; each check's `Field` is renamed to that path with `At`, so a direct call keeps the check's own name (`pull-policy`, `shm-size`) (added at review) |
| `Identity` | struct: `Tool`, `Instance`, `Solution`, `DevelopedBy`, `Version` | `Tool` and `Instance` empty or not a label value (63 characters, letters, digits, `-`, `_`, `.`, starting and ending with a letter or digit); `Solution` and `DevelopedBy` empty are allowed (S4) and checked by the same grammar when set; `Version` is checked as a label value when set and ignored outside Kubernetes (open 2) |
| `Identity.Labels` | `(i Identity) Labels() []Label` | returns the five ownership labels in the decided order: `app.kubernetes.io/managed-by`, `services.solace.com/product`, `services.solace.com/solution`, `services.solace.com/developed-by`, `deploy.solace.com/instance`; an empty solution or developed-by is left out; fresh slice. It does not check; `Spec.Check` does. Compose and quadlet renderers read it, so the five keys are written once |
| `Label` | struct: `Key`, `Value`, `Var` | key by `CheckLabelKey(sink, key)`; value by `CheckLabelValue` unless `Var` is set; `Var` and `Value` together is an error; `Var` set on quadlet or Kubernetes is refused with the field named; `Var` by `CheckComposeVar` |
| `DigestLabel` | struct: `Key`, `EnvVar` | zero value is "no digest". Key set needs the key to pass `CheckLabelKey(sink, key)`; compose needs `EnvVar` by `CheckComposeVar`; quadlet ignores `EnvVar`; Kubernetes refuses a set digest (draft 6.6) |
| `CheckLabelKey` | `(sink Sink, key string) *FieldError` | per sink (open 3, D3). Every sink: an empty key, or a key under a reserved prefix. Kubernetes: not a qualified name. Compose and quadlet: `CheckText` fails, or the key holds whitespace (`unicode.IsSpace`), `=` or `$`. An invalid sink is one error. The reserved prefix is echoed (a fixed list word); the key is not |
| `CheckLabelValue` | `(sink Sink, v string) *FieldError` | `CheckText` on every sink; on Kubernetes also the 63-character label-value grammar. Never echoes the value |
| `ReservedLabelPrefixes` | `() []string` | a fresh slice of the prefixes a tool may not use (draft 6.9): `app.kubernetes.io/managed-by`, `services.solace.com/`, `deploy.solace.com/`, `com.docker.compose.`, `io.containers.`, `io.podman.`, `run.oci.`, `io.kubernetes.cri-o.`, `container.apparmor.security.beta.kubernetes.io/`, `seccomp.security.alpha.kubernetes.io/`. The Namespace-only `pod-security.kubernetes.io/` waits for the Kubernetes step. The match is on the key's start, case-sensitive |
| `Mount` | struct: `Source`, `Target`, `Writable`, `Relabel` | source by `CheckMountSource(sink, s)`; target a clean absolute path with no `:` (open 7); `Relabel` outside the three values; refused on Kubernetes (draft 6.6). Zero `Writable` is read-only (ruling 9) |
| `Relabel` | `int`; none, shared (`z`), private (`Z`) | a value outside the three |
| `Secret` | struct: `Name`, `Target`, `EnvVar`, `Key`, `Volume` | name: letters, digits, `.`, `_`, `-`, starting with a letter or digit, at most 253; on Kubernetes also each dot part a DNS label. Target as for a mount. Compose needs `EnvVar` by `CheckComposeVar`; Kubernetes needs `Key` and `Volume` (names, DNS label grammar); each error names the field. Other sinks ignore the fields they do not read (open 2) |
| `Config` | struct: `Name`, `Target`, `Key`, `Content` | name and target as for a secret; `Content` empty is refused, and `CheckInlineText` otherwise (offset only, never the text). `Key` is read on Kubernetes only: empty means the basename of `Target`, else a ConfigMap key (letters, digits, `-`, `_`, `.`, at most 253) |
| `CheckTargets` | `(secrets []Secret, configs []Config, mounts []Mount) error` | C5 and the duplicate rule: two equal targets across the three lists; a secret or config target equal to or under a mount target, and a mount target under a secret or config target. Mount under mount is allowed (a mount may sit inside another). Returns `errors.Join`, nil when none; every error names both fields by index and never a path (a path is a name here and is echoed only as its list index) |
| `Image.Check` | `(i Image) Check() *FieldError` | the grammar `ParseImage` applies, for a value built by hand (it calls the existing private `check`). Never echoes a part |
| `Port.Check` | `(p Port) Check() *FieldError` | the grammar `ParsePort` applies, applied to a struct built by hand (re-parses `p.String()` and compares, so a struct that does not round-trip is refused). Only an out-of-range number is echoed |

What `Spec.Check` runs, in this order (all collected, none stops the rest):

1. `Identity`, `Name` (`CheckName`), `Image.Check`, `ValidPullPolicy`, `ValidHostName` (refused on
   Kubernetes), `RunAs` (a stated zero value is fine; the type cannot hold a bad one), `Restart`
   (`ValidRestart`; on Kubernetes the kind-free word check), `Root`, `ValidTimezone`.
2. `Env`: each name and value; names unique; a name `TZ` beside a non-empty `Timezone` is a
   duplicate (draft 4, `Spec.Timezone`).
3. `Ports`: each `Port.Check`; a published host that is not the container port is refused on
   Kubernetes (draft 6.5). Ports under host or none are still checked, only left out later.
4. `Network` (`ValidNetwork`; refused on Kubernetes), `Memory`, `CPUSet`, `ShmSize`, `Ulimits`
   (each `Ulimit.Check`; names unique; refused on Kubernetes).
5. `Secrets`, `Configs`, `Mounts` (each check), names unique within a kind, then `CheckTargets`.
   On Kubernetes a secret entry is the Secret name and key together, since one Secret supplies
   several keys, each its own entry (P2); two entries with one name and two keys pass there
   (added at review).
6. `Health` (`Health.Check`), `Labels`, `Digest`; label keys unique across the five identity
   keys, `Labels` and the digest key; on compose the variable names of `Secret.EnvVar`,
   `Digest.EnvVar` and `Label.Var` unique among themselves (draft 6.2 and 6.3, C6).

Kubernetes `Readiness` against `Health` (draft 6.8) is a field of `kubernetes.Deployment`, so
not here.

## R3a tests

Internal test package `workload`, like R1 (corrected at review: every R1 test file is
internal, and the shared helpers `marker`, `expectRefusal` and `rows` live in
`workload_test.go`). The marker convention (S8): each refusal row for
free text is built around `hunter2`, and the row asserts the error text contains neither the
marker nor the whole input. Names that are echoed on purpose are pinned where echoed.
One shared fixture file builds a valid `Spec` (`fixtures_test.go`: `validSpec()`), and each row
changes one field of it, so a failing row shows which field is under test.

- `labels_test.go`: `TestIdentityCheck` (required `Tool` and `Instance`, optional `Solution` and
  `DevelopedBy`, 63 and 64 characters, bad edge characters, the marker), `TestIdentityLabelsOrder`
  (five labels in the decided order; none empty; two left out; fresh slice), `TestCheckLabelKey`
  (per sink: A's and B's real keys pass on all three; a key with two slashes, a 64-character
  name or an upper-case prefix passes compose and quadlet and is refused on Kubernetes; a
  space, a tab, U+00A0, `=` and `$` refused on compose and quadlet; a prefix over 253 and bad
  characters refused on Kubernetes; empty refused on all three; invalid sink; the marker not
  echoed), `TestCheckLabelKeyReservedPrefixes` (each of the ten prefixes refused on every sink
  and echoed as a prefix; a look-alike such as `services.solace.com` without the slash passes;
  case-sensitive),
  `TestCheckLabelValue` (compose and quadlet take any `CheckText` text; Kubernetes grammar and 63
  limit; the marker not echoed; invalid sink), `TestReservedLabelPrefixesAreFresh`,
  `TestLabelCheck` (`Var` and `Value` together, `Var` refused on quadlet and Kubernetes,
  `Var` names `PATH` and `DOCKER_X` refused), `TestDigestLabelCheck` (zero accepted; key without
  variable on compose; variable ignored on quadlet; refused on Kubernetes).
- `files_test.go`: `TestMountCheck` (relative source, `C:\x` accepted once on compose, `$` and
  quotes, target with `:`, a relative or unclean target, bad `Relabel`, Kubernetes refusal, the
  marker not echoed), `TestSecretCheck` (name grammar, 253 and 254 characters, Kubernetes dot
  parts, compose `EnvVar` required and vetted, Kubernetes `Key` and `Volume` required, other
  sinks ignore the fields they do not read), `TestConfigCheck` (empty content refused, each
  `CheckInlineText` character with offset only, `Key` on Kubernetes, the marker not echoed),
  `TestCheckTargets` (duplicates across the three lists, secret under mount, mount under secret,
  equal to a mount, config under mount, mount under mount allowed, `/data` against `/database`
  not nested, errors name indexes), `TestCheckTargetsNoPathEchoed`.
- `image_test.go` and `port_test.go` (rows added): `TestImageCheck` (the `TestParseImage` rows
  built by hand; a hand-built part that holds the marker is refused and not shown),
  `TestPortCheck` (every `TestParsePort` row as a struct; a struct that does not round-trip, such
  as a host range with a container range of another size; IPv6 literal without brackets).
- `spec_test.go`: `TestSpecCheckValid` (the fixture passes on all three sinks; one assertion per
  sink), `TestSpecCheckRequired` (each required field at its zero value, `RootUnset`),
  `TestSpecCheckField` (one table row per field and sink: the pass and the refusal, including the
  Kubernetes refusals of host name, CPU list, shm size, ulimits, mounts, network, `Var` and
  digest, and a label key that passes compose and quadlet and is refused on Kubernetes),
  `TestSpecCheckDuplicates` (env names, `TZ` against `Timezone`, ulimit names, label
  keys across the five and the digest, secret names, one Secret with two keys passing on
  Kubernetes and one key twice refused there, compose variable namespace),
  `TestSpecCheckCollectsEveryProblem` (several bad fields, one joined error, `errors.As` reaches a
  `*FieldError`), `TestSpecCheckNoTypedNil` (a good spec returns a true nil interface),
  `TestSpecCheckInvalidSink` (zero sink, one error), `TestSpecCheckNeverEchoesFreeText` (the marker
  in env value, image part, config content, label value, host name: absent from every message),
  `TestSpecCheckFieldPaths` (the names in the table above, `env["NAME"]` with the key quoted).

## R3a coverage

Last recorded total 99.8% (R2). Every new statement is reached by the rows above, including each
refusal and each sink branch. Expected: the total stays at 99.8% or rises. A guard no test can
reach is not written. If the total drops, the report names the number and the cause.

## R3a docs, in the same step

- `docs/test.md`: new rows in the `containerart/workload` section for the four new test files
  and the added `image_test.go` and `port_test.go` rows (source `new`, with the tool vector where
  one is copied); summary line and package table totals (the agent counts exactly); Coverage line
  after the owner reports the total.
- `docs/developer.md`: an R3a row in the build table; `Spec` under the package layout with the
  "add a field" walkthrough (a type, a check, a `Spec.Check` line, a row in `spec_test.go`, the
  renderer line); the rule that a tool-specific input is ignored on other sinks (open 2).
- `docs/design/2026-11-17-container-description.md`: status line says R3a shipped `Spec` and its
  checks; section 3 table marks each name `R3a`. The owner's answers are already in section
  8.1 (D1 to D4, recorded at approval). The `Port.Name` and Kubernetes-only names stay marked
  "Kubernetes step".
- Design note 2026-11-15 section 11: a pointer to this plan.

## R3a not in this step

The writer's use, compose, `quadlet.Unit`, the Kubernetes package and its `Pod`, `Resources`,
`Probe`, `Port.Name`, the Namespace label prefix, the Kubernetes kind check for restart
(`ValidKubeRestart` stays the renderer's), a general `CheckTargets` over Kubernetes
`VolumeMount` (the Kubernetes step may add a second function), `outfile`, any tool change.
Also the Kubernetes step's, found at review: two configs whose ConfigMap key is the same (an
empty `Key` takes the basename of `Target`, so `/a/app.yml` and `/b/app.yml` collide), and two
secrets in one `Volume` whose item path (the basename of `Target`) is the same.

## R3a effect on the tools

None in this step: no tool imports `Spec`. At adoption each tool fills a `Spec` from its env
file and calls `Spec.Check(sink)` at load, then renames fields with `At` to its own keys; its own
validators for the same rules (A's `validate`, B's `config.Validate` limits) are deleted in the
same adoption step.

## R3a verification (the owner runs them)

1. `./scripts/dev.sh all scan`
2. `./scripts/dev.sh cov`; compare with 99.8%.

Commit headline when the gates pass: `add the container description and its cross-field checks
to the workload package`

# R3b: the compose renderer

Packages `containerart/compose`, `internal/posture` (one edit), `containerart/writer` (one
function). The renderer builds a `writer.Node` tree and calls `writer.Marshal(root,
writer.Compose)`; it writes no file and runs nothing. It imports `workload`, `writer` and
`internal/posture` only. The shipped helpers (`Quote`, `Escape`, `FlowList`, `Secret`,
`ServiceSecrets`, `TopSecrets`, `Posture`) stay as they are, with a doc line each saying
`File.Render` replaces them (open 5).

## R3b settled at its go-ahead (2026-12-04)

The R3b text was checked against the shipped code after R3a (`workload`, `writer`,
`internal/posture`, `compose`, `artifacttest`). Names, signatures and layout match: the writer
puts the service `secrets:` at indent 4 with its items at indent 6, which is what
`CheckSecretTargets` reads, and the posture entries marshal to exactly `posture.ComposeLines`.
Two test rows were wrong and are corrected in place (`edges.golden`, below):

- The environment key `123` cannot occur: `EnvVar.Check` refuses it (`envref.ValidName`). The
  edges fixture uses environment names that are YAML 1.1 words and valid variable names
  (`true`, `NO`, `null`, `y`), and `123` is a label key there, which compose allows (D3).
- No name can hold `$` (`CheckName`, the secret and config name rule, the writer's compose data
  key), so `$` is doubled in environment values, label values, config block text and extra `Str`
  values, not in names.

Points the text left open, settled here:

1. `Render` sequence. Project, `Spec.Check(SinkCompose)` and the extras are each checked and
   every problem is collected. Each extra that passed the empty, deny, duplicate and
   `Interpolates` checks gets the writer's verdict by being marshalled alone,
   `writer.Marshal(writer.Map(writer.KV(key, value)), writer.Compose)`, so a bad extra key or
   value is a `*writer.Error` in the same joined error. The full tree is built and marshalled
   only when nothing was found, so a spec value is never reported twice. The last `Marshal`
   error goes through the same prefixing helper as the others, so no branch is left that a test
   cannot reach.
2. Message prefix. Every problem reads `compose: service "NAME": ...`, or `compose: service: ...`
   when the name failed `CheckName`. An extra reads `compose: service "NAME": extra key
   "cap_add" reaches the host or another container`. The project reads `compose: project: ...`.
3. `name:` is written with `Str` (quoted): ruling 9 quotes every value a tool supplies.
4. `healthcheck`: `interval`, `timeout` and `retries` are written whenever `Health` is set
   (`Health.Check` requires each above 0); `start_period` only when above 0, since compose's
   default is 0s and a zero value writes nothing.
5. Networks: the service's `networks:` is `- default` through `Word`; the top-level block is
   `default:` (`KV`) holding `driver: bridge` through `Word`.
6. The `compose.go` package doc paragraph "Each tool keeps its own renderer, its field order and
   its product settings" becomes one saying `File.Render` is the renderer and the pieces stay
   exported until the last adoption step (open 5).
7. Coverage floor: 99.8%, the R3a total.

## R3b files and names

| File | Contents |
| --- | --- |
| `file.go` (new) | `File`, `Setting`, `File.Render`, `ValidProject`; private tree builders (`serviceNode`, `labelsNode`, `topNodes`) |
| `compose.go` (edits) | doc lines only |
| `internal/posture/posture.go` (edit) | `shm_size` and `ulimits` added to the "keys M writes" group of `composeEntries` (open 1) |
| `containerart/writer/node.go` (edit) | `Interpolates` (open 4) |

| Name | Signature | Refuses, and what it says |
| --- | --- | --- |
| `File` | struct: `Project string`, `Service workload.Spec`, `Extra []Setting` | doc: one file is one service (C11); `Project` required; the file is the bytes of `docker-compose.yml`, `name:` first |
| `Setting` | struct: `Key string`, `Value writer.Node` | a compose service extra. Doc: how a tool writes `entrypoint`, `command` and `tmpfs` (below) |
| `File.Render` | `(f File) Render() ([]byte, error)` | in order: project, `Spec.Check(SinkCompose)`, extras, tree build, `writer.Marshal`. Every problem is collected and returned as `errors.Join`; nothing partial. Messages are prefixed `compose: service "NAME": ` (the name only when it passed `CheckName`, else `compose: service: `) with `%w`, so `errors.As` reaches the `*FieldError` and `*writer.Error` (P11(b)) |
| `ValidProject` | `(s string) bool` | true for `^[a-z0-9][a-z0-9_-]*$` (C9). The project is never folded and never left out. `Render` reports a bad project as `compose: project: not a compose project name (lower-case letters, digits, '_' and '-', starting with a letter or digit); the value is not shown` |
| `writer.Interpolates` | `(n Node) bool` | true when the tree holds an `Interp`. Does not refuse by itself |

Extras (settled here, draft 5.3 and 6.12):

- A `Setting` key is checked in this order: empty, then `posture.ComposeExtra(key)` (denied: the
  key is a fixed-list name and is echoed with its reason, `compose: extra key "cap_add" reaches
  the host or another container`), then duplicate extra keys (the key is echoed only if it is not
  denied and passed the key grammar, else not shown). A key outside the writer's keyword-key
  grammar is refused by the writer with the key not shown.
- The value is any `writer` node except an `Interp` (`Interpolates` true is refused: "an extra
  cannot interpolate a variable; only the two interpolations M writes are allowed"). Text goes
  through `Str`, so compose's `$` is doubled. Marshal refuses an empty node, invalid UTF-8 and a
  list in a list.
- The key is written with `KV` (a compose keyword, bare). Keys inside a map value are the
  tool's data and use `DataKV`, so they are quoted (S5).
- Position: after `ulimits`, before `networks` or `network_mode` (draft 5.3). Order of the list
  is kept.
- How A writes its three keys (P4), as `File.Extra`:
  - `entrypoint`: `writer.Flow(writer.Str(shell), writer.Str(path))`
  - `command`: `writer.Flow` of one `writer.Str` per token
  - `tmpfs`: `writer.Seq(writer.Str("/app/external/stores:mode=0700,uid=1000,gid=0"))`, with the
    size A states. The `uid` and `gid` come from A's own `RunAs`; M does not see them.
  The deny list holds none of the three (P4); the writer's flow list writes the same bytes as
  `compose.FlowList` (`QuoteDollar` per item).

## What `Render` writes, in order (draft 5.3, each line decided by the draft's section 4)

Top level: `name`, `services`, `networks` (only when `Network` is empty), `configs`, `secrets`;
a block with nothing in it is left out. Service key and every name are data keys, quoted.

| Position | Written | Rule |
| --- | --- | --- |
| 1 | `image: "<ref>"` | `Image.String()`, quoted |
| 2 | `pull_policy: "<word>"` | when set |
| 3 | `container_name: "<name>"` | always |
| 4 | `hostname: "<h>"` | when set |
| 5 | `user: "<uid>:<gid>"` | when `RunAs` is stated; a stated `0:0` is written |
| 6 | `restart: "<word>"` | empty writes `"always"`; `"no"` is quoted |
| 7 | posture block | `privileged: false` (`Bool`), `cap_drop` with `Word` `ALL`, `security_opt` with `Word` `no-new-privileges=true`. The bytes equal `posture.ComposeLines`; the tests pin it |
| 8 | `read_only: true` | `RootReadOnly` only; writable writes nothing; unset is refused earlier |
| 9 | `mem_limit`, `cpuset`, `shm_size` | each quoted, when set, in that order |
| 10 | `ulimits:` | one `KV` per limit in given order (names are a closed list); `Int` when soft equals hard, else a map `soft`, `hard` |
| 11 | extras | above |
| 12 | `networks:` or `network_mode` | `Network` empty: `- default` (`Word`) and the top-level project network; a word: `network_mode: <word>` bare through `Word` against `bridge`, `host`, `none` |
| 13 | `ports:` | one quoted `Port.String()` each; left out under `host` or `none` (ruling 9, doc says so) |
| 14 | `environment:` | `TZ` first when `Timezone` is set, then `Env` in given order; keys quoted, values quoted with `$` doubled; `"KEY": ""` for empty |
| 15 | `secrets:` | long syntax, `source` and `target` quoted |
| 16 | `configs:` | the same shape |
| 17 | `volumes:` | `"<src>:<dst>"`, then `:ro` unless `Writable`, then the relabel letter; options join with a comma after one colon: `...:ro`, `...:ro,Z`, `...:Z`, `...:z`, none gives no suffix |
| 18 | `healthcheck:` | `test` a flow list `["CMD", token...]` (the argv in `Health.Test` without `CMD`), then `interval`, `timeout` (quoted `"<n>s"`), `retries` (`Int`), `start_period` (quoted). Nil `Health` writes nothing |
| 19 | `labels:` | the five identity labels, then `Labels` in order (`Str`, or `Interp(Var)` when `Var` is set), then `Digest` as `Interp(EnvVar)` last. Keys quoted. The digest label ends the service. No labels on the network (C4), none on a top-level entry |

Top-level `networks:` is `default:` with `driver: bridge`. Top-level `configs:` is one entry per
`Config` with `content:` as `Block` (C10 markers, `$` doubled, blank lines carry no indent).
Top-level `secrets:` is one entry per `Secret` with `environment: "<EnvVar>"` (open 6). No
version, annotation or lib stamp is written to a compose file (ruling 10 feeds Kubernetes only),
so a module upgrade alone changes no byte.

## R3b: what A and B write today, and what changes (draft 7.1, 7.4, 7.7)

Every line either keeps its bytes or is a decided difference. Nothing in draft 7.1 or 7.4 is left
without a home (7.7: none found).

Same bytes after adoption: `privileged`, `cap_drop`, `security_opt`; flow lists (`entrypoint`,
`command`, `healthcheck.test`); `$$` in config text; `network_mode: host`; `cpuset` quoted
(B today); `user` and `hostname` values; ulimit map and the single integer (`memlock: -1`);
volume `:Z` of B and `:ro` of A; `ports` entries; block text `|` for A's four texts.

Decided differences, each with the golden line it changes in the tools at adoption:

| Difference | Decided by | A golden | B golden |
| --- | --- | --- | --- |
| `name:` always written | C9 | when the project was empty | B stops folding the name |
| `image`, `restart`, `mem_limit`, `shm_size`, health times, secret `target` and `environment` quoted | ruling 9, S2, open 6 | yes | yes |
| `restart` written when empty | E6 | yes (omitted today) | `always` now quoted |
| data keys quoted: environment names, label keys, service keys | S5 | environment, labels | environment, labels |
| five ownership labels added, all labels last, digest closes the service | gdu 1, C1 | labels move from under `container_name` | new labels |
| `networks: - default` and the top-level project network | ruling 13, C2, C4 | new | new (B stops filling in `bridge`) |
| `read_only: true` | E21, C3 | new when A turns it on | none (B writable) |
| `entrypoint`, `command`, `tmpfs` move to the extras position | P4, C1 | moved | none |
| `volumes` before `healthcheck`; `secrets`, `configs` before `volumes`; B's order changes | C1 | yes | yes |
| `pull_policy` | 2026-11-27 | new | new |
| health timings 10s, 5s, 3, 60s | P3 | A's input, not M | none |

Each tool's redeploy check hashes the file, so the first deploy after adoption asks and recreates
the container (C1 answer).

## R3b goldens

In `containerart/compose/testdata/`, one `Spec` fixture per golden, built in `fixtures_test.go`
(`fixtureAFull()`, `fixtureAMinimal()`, `fixtureBPrimary()`, `fixtureBHost()`, `fixtureEdges()`,
`fixtureBridgeLean()`). Shaped like A's and B's current files, with no import of either tool;
real names and paths are copied as strings. There is no update switch: the text is written from
the tables above and reviewed in the diff (a golden update flag would be a parameter, never a
package flag, if one is wanted later). Every golden is held to `artifacttest`:
`CheckComposePosture`, `CheckSecretTargets`, `CheckAbsent` over `Widening()` and over
`HostNetwork()` (except the one golden that asks for host, which asserts the single
`network_mode: host` line instead).

| Golden and fixture | Shaped like | What it pins |
| --- | --- | --- |
| `a_full.golden`, `fixtureAFull` | A `Render` with created stores, syslog, libs and two existing stores (A dockergen.go:101-315) | extras at their position (`entrypoint`, `command` flow lists, `tmpfs` with a size); four `configs` with block text and `$$`; secrets under `/run`-free absolute targets; `Label.Var` and `Digest` as `"${VAR:-}"` and last; volumes `:ro` in order; ports; `TZ` then `JAVA_*` then `LOGGING_SYSLOG_*`; `read_only: true`; run-as `1000:0`; health 10s, 5s, 3, 60s; empty `Network` gives the default network |
| `a_minimal.golden`, `fixtureAMinimal` | A with no credentials, no stores, `run-as: default` (the zero `RunAs`), no ports | zero values write nothing: no `user`, `ports`, `environment`, `secrets`, `volumes`; no dangling null key; `restart: "always"`; the deploy digest label alone |
| `b_primary.golden`, `fixtureBPrimary` | B `docker_compose_primary.golden` (B render.go:1043-1190) | `hostname`; `cpuset`, `mem_limit`, `shm_size` quoted; `ulimits` with a map for `nofile` and single integers for `memlock` and `core`; health; `volumes` with `:Z` (`Writable`, `RelabelPrivate`); a long environment; three secrets; no `read_only` line (`RootWritable`); B's `solace-util.deploy-sha256` digest; `networks` default |
| `b_host.golden`, `fixtureBHost` | B `network.mode: host` with ports in the spec | `network_mode: host` bare; no `ports:` and no `networks:`; the only `HostNetwork()` hit is that one line |
| `edges.golden`, `fixtureEdges` | built for the writer rules (draft 5.1, C10) | config block markers `|-`, `|`, `|+` and the indent indicator; blank lines carry no indent; `$` doubled in environment values, label values and block text (no name can hold `$`); environment names `true`, `NO`, `null`, `y` quoted; label key `123` quoted; empty value `"KEY": ""`; restart `"no"` quoted; a name such as `yes` quoted |
| `bridge_lean.golden`, `fixtureBridgeLean` | the S4 and C2 cases | `Solution` and `DevelopedBy` empty leave three ownership labels; `Network` `bridge` writes `network_mode: bridge` and no `networks` block; `pull_policy: "if_not_present"`; `Writable` mount with `RelabelShared` gives `:z`; no `Digest` and no `Labels` |

## R3b tests

External package `compose_test`, so it can import `artifacttest` (the existing internal
`compose_test.go` stays as it is). Marker and S8 rules as in R3a: each refusal row is built
around `hunter2` and asserts the message holds neither it nor the whole input, except for echoed
names and fixed-list words, which are pinned where echoed. No test touches the host.

`containerart/compose/file_test.go`:

- `TestRenderGolden` (the six fixtures against their files, byte for byte; each also run twice
  for the same bytes, and the joined text ends in exactly one LF).
- `TestRenderArtifactChecks` (each rendered golden passes `CheckComposePosture`,
  `CheckSecretTargets`, `CheckAbsent` over `Widening()`, and `HostNetwork()` except `b_host`;
  also asserts the bytes contain `posture.ComposeLines` exactly once at service indent).
- `TestRenderKeyOrder` (a fixture with every field set: the service keys come in the 19 positions
  of the table, and top-level order is `name`, `services`, `networks`, `configs`, `secrets`).
- `TestRenderZeroValuesWriteNothing` (each optional field at its zero value, one at a time,
  leaves its key out).
- `TestRenderPortsLeftOutUnderHostAndNone` (`host` and `none` drop ports without an error;
  `bridge` and empty keep them).
- `TestRenderMountOptions` (`ro`, `ro,Z`, `Z`, `z`, none).
- `TestRenderUlimits` (equal soft and hard writes the integer, `-1` unlimited, unequal writes the
  map).
- `TestRenderRestartWords` (empty gives `"always"`, `"no"`, `on-failure:3` quoted, a bad word
  refused and not echoed).
- `TestRenderLabels` (five identity labels, tool labels, `Var`, digest last, keys quoted, a
  quoted key such as `123`).
- `TestRenderCollectsEveryProblem` (project, spec and extras all bad: one joined error, nothing
  partial, `errors.As` reaches a `*workload.FieldError` and a `*writer.Error`).
- `TestRenderErrorPrefix` (`compose: service "NAME": ...` when the name passed; `compose:
  service: ...` when the name itself is bad; the bad name not shown).
- `TestRenderRefusesNeverEchoesFreeText` (the marker in env value, config content, label value,
  image part, extra string value: absent from every message).
- `TestValidProject` (grammar rows, leading `-` and `_`, upper case, dot, empty, unicode).
- `TestRenderProjectErrorNotEchoed`.

`containerart/compose/extras_test.go`:

- `TestExtrasPosition` (extras after `ulimits`, before `networks`; given order kept).
- `TestExtrasAEntrypointCommandTmpfs` (A's three keys as in P4: flow lists equal
  `compose.FlowList` bytes; the tmpfs sequence; `$` doubled).
- `TestExtrasDenied` (every key of `posture.ComposeExtraKeys()` refused with its group sentence
  and echoed, including `shm_size` and `ulimits` after the edit; the Spec field and the extra
  of one name together are one clear error, not a duplicate-key writer error).
- `TestExtrasAllowed` (keys not on the list pass, `x-` keys among them).
- `TestExtrasKeyGrammar` (empty key, a key with a space, `$`, a control character, `yes`: refused,
  the key not shown).
- `TestExtrasDuplicateKey` (the same allowed key twice).
- `TestExtrasRefuseInterpolation` (an `Interp` node, bare and nested in a map, refused).
- `TestExtrasEmptyAndBadNodes` (empty map, empty list, invalid UTF-8: refused, nothing partial).

`internal/posture/posture_test.go` (changed rows): `TestComposeExtraDenied` gains `shm_size` and
`ulimits` in the "keys M writes" group; `TestComposeExtraAllowed` loses them and keeps
`entrypoint`, `command`, `tmpfs` (P4). The quadlet rows are unchanged (open 1).

`containerart/writer/node_test.go` (rows added): `TestInterpolates` (a bare `Interp`, one nested
in `Map`, `Seq` and `Flow`, none, a nil node).

`containerart/artifacttest/artifacttest_test.go`: no change; the goldens are checked from the
compose tests, which import it.

## R3b coverage

Floor 99.8%, the R3a total (2026-12-03). Each new statement is
reached by the tests above, including each refusal, each position of the key order and each
sink-owned branch (`Network` empty, word, host and none). The expected total stays at 99.8% or
rises. A branch no test reaches is not written; a drop is reported with the number and cause.

## R3b docs, in the same step

- `docs/test.md`: a `containerart/compose` section split into the existing internal file and the
  two new files, with every test and its source (`new`, or the tool golden it is shaped like);
  the changed `internal/posture` rows; the new `writer` row; summary line and totals; the
  Coverage line after the owner reports the total.
- `docs/developer.md`: an R3b row in the build table; `compose.File` under the package layout
  with the "add a compose key" walkthrough (where it goes in the tree, the golden row to
  change, the deny list entry if M writes it); the rule that a tool passes a key M does not model
  through `File.Extra` and a key M writes is denied; the key order table by reference to the
  draft 5.3; the posture change.
- `docs/design/2026-11-17-container-description.md`: status line says R3b shipped
  `compose.File`; section 3.1 notes the shipped `Setting` and `Render` names; section 5.3 gains the
  mount option spelling and the bare network word; section 8.1 records the owner's answers to open
  points 1, 4, 5, 6, 7; the S1 line on `shm_size` and `ulimits` is marked superseded by S2.
- `docs/smoke.md`: an R3 section with the hand checks that M cannot run: C3 (an A-shaped file with
  `read_only: true`, one secret and one inline config, then `up`), C2 and C4 (the project network
  and `network_mode: bridge`, what `down` does), `environment: "VAR"` and quoted `target` read by
  the environment provider, `shm_size` and `ulimits` in quoted and map forms, `:ro,Z` on a real
  engine, `pull_policy: "if_not_present"` and `every_1d` on Compose 2.40. Each row marked "not yet
  run" like S7 to S9.
- Design note 2026-11-15 section 11: a pointer to this plan.
- `docs/consuming.md`, the parity doc, README: no change.

## R3b not in this step

`quadlet.Unit`, the Kubernetes package, `outfile`, the `artifacttest` move (N37) and its
`AssertLabels` and `AssertNetwork`, making the compose helpers private (N25, open 5), the
quadlet deny list edit for `ShmSize` and `Ulimit`, a named volume or extra network (C12), more
than one service (C11), any tool change or golden of A or B, a tag.

## R3b effect on the tools

None in this step: no tool imports `compose.File`, and the old helpers keep their text. At
adoption (one commit per tool on `adopt-go-deploy-utility`, both tools in the same step) each
tool replaces its compose writer with a `Spec`, a `File` and `Render`, deletes its copies of the
checks, regenerates its goldens (the table above lists every changed line), keeps its payloads,
`EnvPairs`, the monitor swap and its own mount-nesting check for existing stores, and stops
calling `compose.Quote`, `Escape`, `FlowList`, `ServiceSecrets` and `TopSecrets`. A passes
`entrypoint`, `command` and `tmpfs` through `File.Extra`. B passes no extras.

## R3b verification (the owner runs them)

1. `./scripts/dev.sh all scan`
2. `./scripts/dev.sh cov`; compare with the R3a total.

Commit headline when the gates pass: `add the compose renderer with goldens shaped like both
tools' files, and deny shm_size and ulimits as extras`
