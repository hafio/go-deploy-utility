# Plan R4: the quadlet renderer

Approved by the owner 2026-12-05 with the answers below (drafted the same day). R4 is the fourth build step of the rendering work
(design note 2026-11-15, sections 8 to 11, where 11 wins; consolidation draft
[2026-11-17-container-description.md](2026-11-17-container-description.md), sections 2, 3, 3.1, 4,
5.2, 6, 7.2, 7.5, 7.7 and 8; surface review questions Q1 to Q11). It adds `quadlet.Unit` and its
render function, the quadlet goldens, and small edits to code that R2 and R3 shipped. It
changes no tool and no tag. The plan follows R1
([plan](2026-11-17-plan-r1-workload-checks.md)), R2 ([plan](2026-11-27-plan-r2-writer.md)) and R3
([plan](2026-11-28-plan-r3-spec-compose.md)), and reuses the shapes and names of
`containerart/compose/file.go`, which R3b shipped.

Not split. R3 was about 70 new names, 20 test files and 6 goldens; R4 adds five exported names
(`Unit`, `Setting`, `File`, `FileMode`, `Unit.Render`), four new test files and six goldens, and
edits six existing source files by a few lines each (one of them doc lines only). One review, one gate. The order of work inside the
step is in "Order of work" below.

Executor: Sonnet agents launched by this session. This session reviews the diff. The owner runs
every gate.

## Why this step fourth

R3 shipped `Spec` and the compose renderer. Quadlet is the second sink and reuses `Spec`
unchanged (draft section 2). Both tools write a quadlet unit today (A `podmangen.go:139-232`, B
`render.go:895-1013`), so the renderer can be compared line by line with what they produce, as
compose was. It also builds the one thing no tool has: the deploy-digest label of a unit
(`docs/todo.md` item 10, decided 2026-11-13 and 2026-11-14).

Points the R2 and R3 reviews corrected, applied here: every claim about shipped code, a list or a
test is checked against the code and quoted where it matters; a test row names what it asserts.
This plan found six places where the shipped code and the draft disagree; they are in "Conflicts
between sources" and "Found in the shipped code" below.

## Owner's answers (2026-12-05)

The three points the draft left open, numbered as drafted, each with the owner's answer. The plan
is written to the answers. Everything else the sources leave open is a build note, decided in
"Settled at drafting" and marked so.

1. **What an empty `Network` writes on quadlet.** The draft (section 4, `Spec.Network`, and the
   "no decision needed" list under Q11) says `Network=private`. The same list says "whether the
   oldest podman accepts `Network=private` is still the owner check in the decisions file", and
   nothing in the repository records that check. Options:
   - A: write `Network=private` (the draft). The network is stated, never inherited, as the
     compose renderer states its project network for the same empty value. `private` is one of
     the six words `ValidNetwork` takes for a written value, so the renderer has one word path.
   - B: write nothing and leave podman's own default (pasta or slirp4netns rootless, bridge
     rootful, whichever the host's podman picks). No risk of a word the floor does not know, but
     the deploy then depends on the host's default, which differs by podman release.

   Recommendation: A, with the smoke row of "R4 smoke" run on the oldest podman each tool
   supports (A 4.5, B 4.7) before any tag. If the row fails, the change to B is one line and one
   golden pass. Reason: the draft and the C2 ruling both want an empty network to mean a stated
   private network; nothing found contradicts it, only an unrun check.

   Answer (owner): `Network=bridge` when `Network` is empty ("write bridge or the platform
   equivalent"). The owner first chose B (write nothing; neither tool writes a `Network=` line for
   this case today) and changed it to a stated word once the container rule was pointed out: an
   artifact states its posture and never inherits it, with bridge networking unless host is asked
   for. `bridge` is a `ValidNetwork` quadlet word and the default B's own comment names
   (B:render.go:976); `private` is dropped, since no one has checked the oldest podman accepts it.
   The same `bridge` is written rootful and rootless (assumption: podman 4.x runs a rootless
   bridge through its rootless network namespace); the R4 smoke row confirms it on 4.5 and 4.7 in
   both modes before any tag. On Kubernetes the equivalent is the pod network, which has no field.
2. **Two cross-field rules belong in `workload`, which R3a shipped.** The quadlet unit is the first
   sink where two checks that `Spec.Check` does not make can corrupt the file (details in "Found
   in the shipped code", items 1 and 2): a `Secret=` or `Volume=` target holding a comma,
   whitespace, a quote, a backslash or `$`; and a Secret and a Config sharing one name, which on
   quadlet are one podman secret. Options:
   - A: add both to `workload` (`Mount.Check`, `Secret.Check`, `Config.Check` and `Spec.Check`,
     quadlet branch only), so a tool's load-time `Spec.Check(SinkQuadlet)` refuses them, as it
     does for mount sources (Q7, `CheckMountSource`). About 25 lines and 4 test rows in two
     existing test files.
   - B: refuse them in `Unit.Render` only. `workload` stays as R3a shipped it; a tool learns at
     generate, after load.

   Recommendation: A. Reason: S10 says every value rule is an exported check the tool calls at
   load and the renderer calls again, and `CheckMountSource` already holds the quadlet source
   rule in `workload`; a target rule in the renderer would be the first value rule outside it.
   Answer (owner): A.
3. **Three keys the release table lacks, and nobody on this host can read podman.**
   `artifacttest.CheckQuadletKeys` reports a `[Container]` key that is not in `quadletKeySince`
   ("quadlet refuses a unit carrying a key it does not know"), and the table has neither `Pull`
   nor `ReadOnly`, nor `Tmpfs`. The renderer writes the first two, and the `edges` golden carries
   `Tmpfs` extras (corrected at review: `TestRenderArtifactChecks` runs `CheckQuadletKeys` on every
   golden, extras included), so every golden that holds one fails the check until the table has
   the release that introduced it. Q10's notes say `ReadOnly` "goes into its
   release table with the release read from podman's source, not yet read", and the same holds
   for `Pull` and `Tmpfs`. Options:
   - A: the executor reads the three releases from podman's source at the tag that introduced each key
     (`pkg/systemd/quadlet/quadlet.go`, as the table comment already says) or from the "Added in"
     lines of the quadlet reference, over the web, and cites tag and file in the table comment.
     If the web is unreachable it stops and asks.
   - B: the owner supplies the three release numbers before the build starts.

   Recommendation: A, B as the fallback. Reason: the numbers are public facts; asking for them up
   front costs the owner a lookup the agent can make. The result decides A's floor: if `ReadOnly`
   is above 4.5, A's documented floor must rise before A turns read-only on (E21), and the plan
   reports it instead of hiding it (see the floor column of the goldens). Answer (owner): A, with
   the owner as the fallback.

## Settled at drafting (build notes, no owner decision)

The R3b plan listed the points a renderer plan must decide up front. The quadlet answers:

1. **`Render` sequence.** `Unit.Render` checks, in order and collecting every problem: the
   `Spec` with `Spec.Check(SinkQuadlet)`, the description, and each extra. Each extra that
   passes the empty-key and deny-list checks gets the writer's verdict by being written alone
   into a scratch `writer.Unit` (`Section("Container")`, `Extra(key, value)`, `Bytes()`), so a
   bad value is a `*writer.Error` in the same joined error. The description is checked the same
   way (a scratch `Section("Unit")`, `Bare("Description", d)`). The full unit is built and
   written, twice for the digest, only when nothing was found, so a spec value is never reported
   twice. A `Bytes` error at that stage goes through the same prefixing helper, so no branch is
   left that a test cannot reach (the R3b rule).
2. **Message prefix and wrapping.** Every problem reads `quadlet: unit "NAME": ...`, or `quadlet:
   unit: ...` when the name failed `CheckName`, wrapping its cause with `%w`, so `errors.As`
   reaches `*workload.FieldError` and `*writer.Error`. A description problem is a
   `*workload.FieldError` with `Field: "description"` (built as a struct literal: the fields are
   exported). An extra problem reads `extra[N]: ...`, a denied key `extra key "PodmanArgs"
   carries any podman flag, including privilege` (the key echoed only when its lower-case form is
   in `posture.QuadletExtraKeys()`, else `extra[N]: ... (the key is not shown)`; the writer
   refuses a key outside the grammar the same way). No message holds free text (S8). `Render`
   returns the zero `File` with an error, never a partial one.
3. **Extras.** `Setting{Key, Value string}`: a quadlet extra is a text line, not a tree. Checked
   in this order: empty key, `posture.QuadletExtra` (case-insensitive deny list), then the
   writer's `Extra` verdict on the value (whitespace, quote, backslash or `$` refused; `%`
   doubled). A key may repeat: many `[Container]` keys are lists (`Tmpfs=`, `AddHost=`, `DNS=`),
   so unlike compose a repeated key is not an error, and the given order is kept. `[Unit]`,
   `[Service]` and `[Install]` take no extras (Q1). A key M writes is denied, so a field and an
   extra of one name cannot meet (the deny list includes `ShmSize` and `Ulimit` after the edit
   below).
4. **A zero value writes nothing**, except where the draft states an explicit word: `Restart`
   empty writes `Restart=always`, `Network` empty writes `Network=bridge` (open 1), and
   `[Service]` is always written (the writer does it).
5. **Header comment (Q10).** `# Generated by TOOL. Do not edit: a deploy overwrites this file.`
   with `TOOL` = `Identity.Tool`, through `Unit.Comment`. No version, so an upgrade changes no
   byte. It is the first line, with no blank line before `[Unit]`, as A writes its comment today.
6. **Health.** `HealthCmd=` is the `Test` argv joined by one space (`Health.Check` already refuses
   whitespace and shell characters in a token on quadlet, Q6), then `HealthInterval=<n>s`,
   `HealthTimeout=<n>s`, `HealthRetries=<n>`, and `HealthStartPeriod=<n>s` only when above 0,
   the rule R3b settled for compose ("a zero value writes nothing", draft section 3). The draft's
   "five `Health*` lines" is read as "up to five". Both tools write a start period today, so no
   golden of theirs changes by this.
7. **Memory and CPU on `PodmanArgs=`.** Draft section 4 writes `PodmanArgs=--memory=<v>` and
   `PodmanArgs=--cpuset-cpus=<v>`, and B does it today (B:render.go:950-953) for the reasons in
   its comment: quadlet has no key for a cpuset at all, and `Memory=` needs podman 5.5
   (`quadletKeySince`, `{5, 5} Memory`), so on 4.7 to 5.4 it would fail the whole unit. M writes
   both through `Unit.Bare("PodmanArgs", ...)`. This does not conflict with `podmanargs` being on
   the extras deny list as `reasonFlags` ("carries any podman flag, including privilege"):
   `posture.QuadletExtra` is asked only about a tool's `Setting` (the `Unit.Extra` doc says the
   renderer asks first), and `Bare` does not ask. A tool cannot pass `PodmanArgs` because every
   `Setting` goes through that check; M can because the two lines come from `Memory` and
   `CPUSet`, each held to a closed grammar (`ValidMemory`: digits and one unit; `ValidCPUSet`:
   digits, ranges and commas), so no flag can ride in them. `Memory=` stays denied as "a key M
   writes itself", so a tool cannot add it beside the `PodmanArgs` line. Order: memory, then
   cpuset (draft section 4 and compose), which swaps B's two lines (see "Conflicts").
8. **Posture lines.** Written from `posture.QuadletLines`, split at the first `=` of each line
   and given to `Bare`, so there is one copy of the text. A test pins that the written bytes are
   the constant (`TestRenderArtifactChecks`, `TestPostureBytes` stays in `quadlet_test.go`).
9. **Secrets and configs are both `Secret=` lines**: `Secret=<name>,type=mount,target=<path>`,
   through `Bare` (the bytes of `quadlet.Secret`: `%` doubled, no `mode=`, no owner, S9). Secrets
   first, then configs, each in the given order.
10. **The shipped helpers stay.** `Escape`, `EscapePercent`, `Environment`, `Secret` and `Posture`
    stay exported, each with a doc line saying `Unit.Render` replaces it, and the `quadlet.go`
    package paragraph "Each tool keeps its own renderer" becomes one saying `Unit.Render` is the
    renderer and the pieces stay until the last adoption step (R3b open 5, the same rule).
    Both tools still call them.
11. **Tests are an external package** `quadlet_test`, since `artifacttest` imports `quadlet`
    (an internal test file cannot import it: cycle). The existing internal `quadlet_test.go`
    stays as it is.
12. **`flatten`** (the helper that looks inside nested `errors.Join` values) is copied into
    `quadlet`, eight lines: `compose` and `quadlet` may not import each other (rule 4a), and a
    shared `internal` package for eight lines is more than the rule asks.
13. **Coverage floor 99.8%**, the R3b total recorded in `docs/test.md`.

## Conflicts between sources, and how the plan reads them

- **Memory and cpuset order.** Draft section 4 lists `--memory` then `--cpuset-cpus` (and compose
  writes `mem_limit` then `cpuset`); B writes the cpuset first (B:render.go:949-954); section 5.2
  says only "Memory/CPU `PodmanArgs`". The plan follows section 4. B's golden changes by one swap
  of two lines, in a file that changes anyway (Q3 reorders it).
- **Start period.** Draft section 4: "five `Health*` lines"; A and B both write `HealthStartPeriod`
  (A:podmangen.go:219, B:render.go:974); R3b writes compose `start_period` only above 0. The plan
  follows R3b and section 3's "zero value writes nothing" (settled point 6).
- **`File` fields.** Draft section 2 says `File{Name, Content, Digest}`; section 3.1 says `File{Name,
  Service string; Content []byte; Digest string}`. 3.1 is later and typed: it wins.
- **Description grammar.** Draft section 4 (`quadlet.Unit.Description`): "no control, no line
  break, no trailing backslash"; section 5.2: bare, `%` doubled. The shipped `writer.Unit.Bare`
  refuses a control character and `$` but not a trailing backslash, so the first rule is not
  enforced anywhere (below). Its refusal of `$` also applies, so a description cannot hold `$`;
  nothing in the sources wants one.
- **Name length.** The Q "no decision needed" list says M checks `containercli.ValidName` and
  that `<name>.container` fits 255 bytes; draft section 4 (`Spec.Name`) says `CheckName` (a DNS
  label, 63) and that `ValidName` stays for names read back (N30). `CheckName` wins, and 255 can
  never be reached (63 plus ten), so no length check is written ("a guard no test can reach is
  not written").
- **Q1 against S2.** Q1 recommended a typed `[Service]` limit field; S2 (2026-11-17) settled it as
  the typed ulimits field that writes `Ulimit=` in `[Container]` and `Limit*=` in `[Service]`.
  S2 wins, and Q1's answer says so.
- **Ruling 9 against Q4.** Ruling 9 quotes every text value; Q4 makes the bare keys exceptions
  and was answered ok. Q4 holds (draft 5.2).
- **Q3 against 5.2 on order.** Q3 puts `Volume=` after `Secret=` and has no `ShmSize`, `Ulimit` or
  `Pull`; 5.2 is later and includes them. 5.2 wins; the order is in the table below.
- **S1 against S2 on `ShmSize` and `Ulimit`.** The shipped quadlet deny list follows S1 (both
  pass; `TestQuadletExtraDenied` pins it). D1 (owner, 2026-12-01) made both typed fields M
  writes. D1 wins; the edit is in "Files and names".
- **Q4's fallback.** Q4 says that if `Label="k=v"` is not read like `Environment="k=v"` at podman
  4.5, `Label` goes bare "under a no-space grammar; one switch in the writer". The shipped
  `writer.Unit` has no such switch. Not built: the quoted form is what both tools' own
  `Environment=` lines already use and the check is a smoke row (below); if it fails, the change
  is a fix-forward, not part of this step.
- **A and B line references in draft 7.2.** `User=` and `Group=` are `A:podmangen.go:161-162`
  (the draft says 160-163); the rest of 7.2 and 7.5 match the code read for this plan. Cited
  below from the code.

## Found in the shipped code (contradicts or is missing from the draft)

1. **A target can corrupt a unit.** `workload.checkTarget` (files.go) refuses a relative path, a
   `:` and an unclean path, but only `CheckText` otherwise, so a secret, config or mount target
   may hold a comma, space, quote, backtick, backslash or `$`. In `Secret=<name>,type=mount,
   target=<path>` a comma starts another option (`mode=`, `uid=`), which S9 says M never sets; a
   trailing backslash joins the next line to this one (systemd's line continuation) and can
   swallow a posture line; `Bare` refuses `$` and control characters but nothing else. The same
   holds for the `Volume=` target. Compose never needs this (YAML quoting). The draft's Q7 holds
   the source to a grammar (`CheckMountSource`, `quadletUnsafe`) and says nothing of targets.
2. **One namespace for secrets and configs.** On quadlet a Config is a podman secret named
   `Config.Name`, created by the tool from `Content`, beside the Secrets. `Spec.Check` checks names
   unique within each list (`duplicateNames("secrets", ...)`, `duplicateNames("configs", ...)`)
   and not across them, so a Secret and a Config of one name would pass, and the tool would
   create one podman secret with two payloads. Compose has two namespaces and Kubernetes two
   kinds, so only the quadlet branch needs the rule.
3. **`writer.Unit.Bare` and a trailing backslash** (draft section 4's Description rule, above).
   `TestUnitBare` has a row with a mid-value backslash that must keep passing:
   `sh -c "test \"x\""` ends in a quote.
4. **The quadlet deny list lacks `shmsize` and `ulimit`** in the "keys M writes" group (D1), and
   draft 6.9 says it holds "the memory, cpu, shm, ulimit and health keys now". There is no cpu key
   to deny: quadlet has none (settled point 7). `quadletEntries` in `internal/posture/posture.go`
   has `memory` and the five `health*` keys as written.
5. **The release table lacks `Pull` and `ReadOnly`** (open 3). It has `Memory` at 5.5 although M
   writes `PodmanArgs` instead, on purpose: "it stays so that writing it again fails the check".
6. **The deny list is "recalled, not yet run" and names `Podman 5.6`**
   (`posture.QuadletCheckedAgainst`; draft 8.2). R4 is the step where it meets a renderer, so the
   build checks it once against the quadlet reference: a `[Container]` key the reference lists
   that reaches the host or another container, or on which M's own output depends (for example a
   key that renames the generated service, which would make `File.Service` wrong), is added with
   its test row; anything else is reported to this session, not added silently. Nothing here
   asserts such a key exists; this plan did not read the reference.

## Order of work

1. `workload` (open 2), `writer` and `posture` edits and their test rows: small, independent.
2. `artifacttest` table rows (open 3).
3. `quadlet/unit.go` and the fixtures.
4. The goldens, written from the tables below, then the digest lines (see "Goldens").
5. The tests, then the docs.

## R4 files and names

| File | Contents |
| --- | --- |
| `containerart/quadlet/unit.go` (new) | `Unit`, `Setting`, `File`, `FileMode`, `Unit.Render`; private `build`, `checkExtras`, `flatten`, `mountLine`, `limitLine` |
| `containerart/quadlet/quadlet.go` (edit) | doc lines only (settled point 10) |
| `containerart/writer/unit.go` (edit) | `Bare` refuses a value ending in a backslash (table below) |
| `containerart/workload/files.go` (edit) | a private `quadletTarget` check used by `Mount.Check`, `Secret.Check` and `Config.Check` on quadlet (open 2) |
| `containerart/workload/spec.go` (edit) | on quadlet, a Secret and a Config of one name are refused (open 2) |
| `internal/posture/posture.go` (edit) | `shmsize` and `ulimit` added to the "keys M writes" group of `quadletEntries` (D1) |
| `containerart/artifacttest/artifacttest.go` (edit) | `Pull`, `ReadOnly` and `Tmpfs` added to `quadletKeySince` (open 3) |

| Name | Signature | Refuses, and what it says |
| --- | --- | --- |
| `Unit` | struct: `Spec workload.Spec`, `Description string`, `Rootful bool`, `Extra []Setting` | doc: one unit is one container; the zero value of an optional field writes nothing; `Description` is required; `Rootful` false writes `WantedBy=default.target`, true `multi-user.target` (Q11) |
| `Setting` | struct: `Key string`, `Value string` | a `[Container]` extra line. Doc: how a tool passes `Tmpfs=` (Q "settled by the rulings"); a repeated key is written as many times |
| `File` | struct: `Name string`, `Service string`, `Content []byte`, `Digest string` | `Name` is `<Spec.Name>.container`, `Service` is `<Spec.Name>.service` (the unit quadlet generates from it); `Content` is the unit text; `Digest` is described below. No directory: the tool joins it (E19 is B's key) |
| `FileMode` | `const FileMode os.FileMode = 0o600` | Q5 answer: the mode of the installed unit, which the tool's write helper (S11, `outfile`, later) applies. The renderer writes no file |
| `Unit.Render` | `(u Unit) Render() (File, error)` | in order: `Spec.Check(SinkQuadlet)`, description, extras, build, write. Every problem collected and returned as `errors.Join`; the zero `File` with it. Messages as settled point 2 |

`Description` rule (draft section 4): not empty (`description: is empty: ...`, required), and
`workload.CheckText` (a line break is a control character, so one line), then the writer's `Bare`
verdict (`$` and, after the edit below, a trailing backslash refused). `%` is doubled by `Bare`.
The text is never echoed.

### `writer.Unit` needs one change

`Unit` has everything else the renderer needs: `Comment`, `Section`, `Bare`, `Quoted`, `Extra`,
`Bytes`, the section order and the always-written `[Service]`. The one change, as its own small
table like R3's `writer.Interpolates`:

| Name | Change | Refuses, and what it says |
| --- | --- | --- |
| `Unit.Bare` | a value that ends in `\` is refused | `the value ends in a backslash, which joins the next line to this one (the value is not shown)` as a `*writer.Error` at the key's path. A backslash inside a value is still left alone (podman splits an unquoted command line itself); `Quoted` escapes it; `Extra` already refuses any backslash |

Reason: `Bare`'s own doc says a refused value "would start another key"; a trailing backslash does
exactly that and is the one case it misses. Only the description depends on it once open 2 is
accepted, but the writer owns line safety for every caller.

### `workload` edits (open 2)

| Name | Change | Refuses, and what it says |
| --- | --- | --- |
| `quadletTarget(field, target)` (private) | called after `checkTarget` by `Mount.Check`, `Secret.Check` and `Config.Check` when the sink is quadlet | a target holding whitespace, `"`, `'`, a backtick, `\`, `$` or `,`: `must not hold whitespace, a quote, a backtick, a backslash, '$' or ',' on quadlet (the value is not shown): the unit line cannot carry them`. One rule for all three kinds: the mount source rule `quadletUnsafe` plus whitespace plus the comma. Compose and Kubernetes keep taking them |
| `Spec.Check` | on quadlet, each Config whose `Name` equals a Secret's `Name` | `configs[N].name has the same name as secrets[M]: on quadlet both are podman secrets in one store, so give each its own name (the name is not shown)`; not refused on compose or Kubernetes |

Neither adds an exported name.

### `internal/posture` and `artifacttest` edits

- `quadletEntries`: `shmsize` and `ulimit` join the "keys M writes" group. The doc comment of the
  function gains the line R3b added to `composeEntries` ("R4 made ... typed Spec fields").
- `quadletKeySince`: `Pull`, `ReadOnly` and `Tmpfs` rows at the releases found for open 3, each with its
  source in the comment. The comment that says neither tool writes `Memory` stays true.

## What `Render` writes, in order (draft 5.2 and Q3, each line decided by draft section 4)

Sections `[Unit]`, `[Container]`, `[Service]`, `[Install]`, one blank line between, none after
the last, the header comment first (all by `writer.Unit`).

`[Unit]`: `Description=`, `Wants=network-online.target`, `After=network-online.target` (Q3 order;
the two constants are M's).

| Position | `[Container]` line | Rule |
| --- | --- | --- |
| 1 | `Image=<ref>` | `Image.String()`, bare |
| 2 | `Pull=<word>` | when `PullPolicy` is set |
| 3 | `ContainerName=<name>` | always |
| 4 | `HostName=<h>` | when set (podman 4.6) |
| 5 | `Label="k=v"` | the five identity labels (`Identity.Labels()`), then `Labels` in order, then the digest label last; through `Quoted` |
| 6 | `User=<uid>`, `Group=<gid>` | when `RunAs` is stated; a stated `0:0` is written; zero writes neither |
| 7 | `NoNewPrivileges=true`, `DropCapability=all` | the posture, from `posture.QuadletLines` |
| 8 | `ReadOnly=true` | `RootReadOnly` only; writable writes nothing; unset is refused earlier |
| 9 | `Network=<word>` | always: empty writes `bridge` (open 1), a word is written bare, validated by `ValidNetwork` |
| 10 | `PublishPort=<Port.String()>` | one per port; left out under `host` and `none` (ruling 9, the doc says so) |
| 11 | `PodmanArgs=--memory=<v>`, `PodmanArgs=--cpuset-cpus=<v>` | each when set, memory first (settled point 7) |
| 12 | `ShmSize=<v>` | when set (podman 4.7) |
| 13 | `Ulimit=<name>=<soft>[:<hard>]` | one per limit, given order, `Ulimits` names are a closed list; single value when soft equals hard; `-1` as `-1` (podman 4.7) |
| 14 | `Environment="K=V"` | `TZ` first when `Timezone` is set, then `Env` in order; the whole assignment through `Quoted`, so `\`, `"`, `%` and `$` are escaped |
| 15 | `Secret=<name>,type=mount,target=<path>` | `Secrets` in order, then `Configs` in order |
| 16 | `Volume=<src>:<dst>[:opts]` | opts as compose (R3b): `ro` unless `Writable`, then `z` or `Z`, joined by a comma after one colon: `:ro`, `:ro,Z`, `:Z`, `:z`, none; `%` doubled by `Bare`, and a source holds no `$` (Q7, `CheckMountSource`) |
| 17 | `HealthCmd=`, `HealthInterval=`, `HealthTimeout=`, `HealthRetries=`, `HealthStartPeriod=` | settled point 6; a nil `Health` writes nothing |
| 18 | extras | `Setting` lines, given order, repeats allowed |

`[Service]`: `Restart=<word>` first (empty writes `always`, always written), then one
`Limit<NAME>=` per `Ulimit` in the given order: `<NAME>` is the upper-case name (`nofile` gives
`LimitNOFILE`; a test pins all 13 accepted names against an explicit list, not the rule), a value
is spelled `<soft>` when soft equals hard else `<soft>:<hard>`, and `-1` is `infinity` (systemd's
word; B:render.go:1008 and `config.go` say so). `[Install]`: `WantedBy=` as above.

## The digest label

`File.Digest` is the lower-case hexadecimal `crypto/sha256` of the unit text rendered **without
the digest label line**. `Render` builds the unit twice from one private `build(digestLine
string)` function:

1. `build("")`: the whole unit, with no digest label. These bytes are hashed. `File.Digest` is the
   64-character hex of that hash.
2. `build(key + "=" + digest)` when `Spec.Digest.Key` is set: the same unit with one more
   `Label="key=digest"` line, written last among the label lines (position 5). These bytes are
   `File.Content`. When the key is empty there is no second pass and `Content` is the first
   pass's bytes.

So the hashed bytes are exactly `Content` with the one digest line removed (or `Content` itself
when there is none). `Digest` is returned even when no label is asked for; then it is the hash of
`Content`. It does not depend on the label key, so two tools with two keys (A
`solace-connector/deploy-sha256`, B `solace-util.deploy-sha256`) get one digest for one unit.
`DigestLabel.EnvVar` is ignored (D2). The hash input holds nothing derived from a secret value
(todo item 10, decision of 2026-11-14): a Config's `Content` is not in the unit, a Secret's value
never enters `Spec`. It is not `ComposeDigest`'s construction (a length prefix and the sorted
environment): a unit's text is the whole input, and the secret IDs are compared by the tool
(todo item 10, "Decided").

Deterministic because `Render` is a pure function of the `Unit`: every list is walked in its given
order (no map is ranged over), the section and line order are fixed (above and in the writer),
endings are LF, nothing reads the clock, the environment or the host, and the hash is over the
final bytes. Tests: `digest_test.go`, below. The on-disk compare and the question stay in the tool
(Q2): it compares `Content` with the installed file and `Digest` with the running container's
label (`inspect.Container.Labels`).

## Configs on quadlet: what M writes and what stays with the tool

M writes one `Secret=<Config.Name>,type=mount,target=<Config.Target>` line per Config, after the
Secrets, and nothing else: `Content` is checked by `Config.Check` (`CheckInlineText`, never empty)
and never reaches the unit or any error. The tool creates the podman secret from `Content` before
the unit starts (stdin, never argv: P5, the `podman` builders), compares it by the stored value
(S7), replaces it, and removes it at remove time. `File` carries no payload and no secret list.
`Config.Key` is ignored here (D2).

## R4: what A and B write today, and what changes (draft 7.2, 7.5, 7.7)

Every line either keeps its bytes or is a decided difference. Nothing in draft 7.2 or 7.5 is left
without a home (7.7: none found; the two gaps found by this plan are in "Found in the shipped
code" and are check changes, not missing lines).

Same bytes after adoption: `Image=`, `ContainerName=`, `HostName=`, `User=`, `Group=`,
`NoNewPrivileges=true`, `DropCapability=all`, `PublishPort=`, `Network=host`,
`Environment="..."`, `Secret=...,type=mount,target=...`, `Volume=...:ro` (A:podmangen.go:200) and
`...:Z` (B:render.go:985), `HealthCmd=` for the tools' argv forms, `HealthInterval=` and the other
`Health*` lines where the tool's value is kept, `ShmSize=2g`, `Ulimit=nofile=2448:1048576`,
`Ulimit=memlock=-1`, `Ulimit=core=-1`, `LimitNOFILE=2448:1048576`, `LimitMEMLOCK=infinity`,
`LimitCORE=infinity`, `Restart=always` and `WantedBy=`.

Decided differences, each with the golden line it changes in the tools at adoption:

| Difference | Decided by | A golden | B golden |
| --- | --- | --- | --- |
| header comment is M's one line | Q10 | A's product line goes (A:podmangen.go:139) | new |
| `[Unit]` order `Description`, `Wants`, `After` | Q3 | `After` and `Wants` swap (A:podmangen.go:143-144) | none (B:render.go:897-898 already) |
| `Label="k=v"` quoted; five ownership labels; tool labels; digest last | gdu 1, Q4, Q2 | A's two labels become quoted and move after `Pull`/`HostName`, five added, digest new | new |
| `Pull=` | 2026-11-27 | new when set | new when set |
| `Network=bridge` when empty | owner, open 1 | new (A writes no `Network=` line today) | new (B writes none today; its comment calls bridge the default) |
| `ReadOnly=true` | E21, C3 | new when A turns it on | none (B writable) |
| order: `Network`, `PublishPort` before `PodmanArgs`; `Volume` after `Secret`; `Health*` last | Q3, draft 5.2 | none (A's order already) | `Volume=` and the network lines move |
| `PodmanArgs` memory before cpuset | draft 4 | none | the two lines swap |
| `[Service]` always written; `Restart=always` when empty | Q3, E6 | written when `Restart` is empty (A:podmangen.go:223) | none |
| `WantedBy` from `Rootful` | Q11 | rootful: `multi-user.target` | none (B's rule) |
| health times 10s, 5s, 3, 60s | P3 | A's input, not M | none |
| a probe token with whitespace or a shell character refused at load | Q6 | none (A's probe is a constant) | B's `sh -c '...'` probes refused at load, not mis-rendered |

Each tool's redeploy check compares the unit on disk, so the first deploy after adoption asks and
restarts the unit (Q3 answer).

## Goldens

In `containerart/quadlet/testdata/`, one `Unit` fixture per golden, built in `fixtures_test.go`
(`fixtureAFull()`, `fixtureAMinimal()`, `fixtureBPrimary()`, `fixtureBHost()`, `fixtureEdges()`,
`fixtureLeanRootful()`), shaped like the compose fixtures of the same names (the `Spec` of each is
copied and adjusted, no shared code across packages) and like A's and B's current units, with no
import of either tool; real names and paths are copied as strings. There is no update switch: the
text is written from the tables above and reviewed in the diff (R3b rule). The digest line of
`a_full`, `a_minimal` and `b_primary` cannot be written by hand: the executor computes the hex once
with `sha256sum` over the golden with that line removed (read-only), and `TestDigestOfGolden`
recomputes it in Go from the file, so a wrong hex fails.

Every golden is held to `artifacttest`: `CheckQuadletPosture`, `CheckSecretTargets`,
`CheckQuadletKeys` at the floor in the table, `CheckAbsent` over `Widening()` and over
`HostNetwork()` (except `b_host`, which asserts the single `Network=host` line instead).

| Golden and fixture | Shaped like | Floor | What it pins |
| --- | --- | --- | --- |
| `a_full.golden`, `fixtureAFull` | A `RenderQuadlet` (A:podmangen.go:139-232), `TestRenderQuadletFull` (A:podmangen_test.go:69) | 4.5, or the `ReadOnly` row if higher (open 3) | header; `Description=...(solmq-connector)`; five ownership labels, `le-mode`, `role`, digest last; `User=1000`, `Group=0`; `ReadOnly=true`; `Network=bridge`; two `PublishPort`; `TZ` then `JAVA_TOOL_OPTIONS` quoted; credentials as `Secret`; app yml, status script and logback as `Config` lines after them; libs `Volume=...:ro`; health `sh /app/external/.status-script --health` at 10s, 5s, 3, 60s; `[Service]` `Restart=always`; `WantedBy=default.target` |
| `a_minimal.golden`, `fixtureAMinimal` | A `TestRenderQuadletMinimal` (A:podmangen_test.go:116) | 4.5 | zero values write nothing: no `User`, `Group`, `PublishPort`, `Environment`, `Volume`, `PodmanArgs`, `Health*`, `Limit*`; `[Service]` holds `Restart=always` alone; `Network=bridge`; one config; digest present |
| `b_primary.golden`, `fixtureBPrimary` | B `podman_quadlet_primary.golden` (B:render.go:895-1013, `render_test.go:283`) | 4.7 (B:render_test.go:1643) | `HostName`; `PodmanArgs` memory then cpuset; `ShmSize=2g`; three `Ulimit` lines; seven `PublishPort` including `127.0.0.1:2222:2222/tcp` and a range; `Volume=...:Z`; a long `Environment` list; three `Secret`; digest `solace-util.deploy-sha256`; `[Service]` with `Restart` then `LimitNOFILE=2448:1048576`, `LimitMEMLOCK=infinity`, `LimitCORE=infinity`; no `ReadOnly` (`RootWritable`) |
| `b_host.golden`, `fixtureBHost` | B `podman_quadlet_monitor.golden` (`render_test.go:306`) | 4.7 | `Network=host` bare; no `PublishPort` though the spec holds ports; the only `HostNetwork()` hit is that line |
| `edges.golden`, `fixtureEdges` | built for the escape rules (draft 5.2, Q4) | 5.6 (the release of `posture.QuadletCheckedAgainst`) | `Environment` values with `"`, `\`, `%`, `$`, a tab and an empty value; a label value with `%` and `$`; `%` doubled in `Description`, `HealthCmd`, `Secret` target and `Volume` source; two `Tmpfs` extras, the second holding `%` (the only extra key in a golden, since `CheckQuadletKeys` reads extras too); restart `on-failure`; ulimits `nofile` soft:hard, equal, `-1` soft with `-1` hard, and a soft number with hard `-1` (`1024:infinity`); every written `Limit*` name in order |
| `lean_rootful.golden`, `fixtureLeanRootful` | the Q11, C2 and S4 cases | 5.6 | `Rootful` gives `WantedBy=multi-user.target`; `Solution` and `DevelopedBy` empty leave three ownership labels; `Pull=newer`; `Network=pasta`; `Writable` mount with `RelabelShared` gives `:z`; no `Labels` and no `Digest` (no digest line, `Digest` equals the hash of `Content`); `Health` with a zero start period writes four `Health*` lines; `RootWritable`; restart `on-failure` |

## R4 tests

External package `quadlet_test` (settled point 11). Marker and S8 rules as in R3: each refusal row
is built around `hunter2` and asserts the message holds neither it nor the whole input, except for
echoed names and fixed-list words, which are pinned where echoed. No test touches the host.

`containerart/quadlet/unit_test.go`:

- `TestRenderGolden`: the six fixtures against their files, byte for byte; each run twice for the
  same bytes; the text ends in exactly one LF; `File.Name` is `NAME.container` and `File.Service`
  is `NAME.service`.
- `TestRenderArtifactChecks`: each golden passes `CheckQuadletPosture`, `CheckSecretTargets`,
  `CheckQuadletKeys` at its floor and `CheckAbsent` over `Widening()`, and over `HostNetwork()`
  except `b_host`, where exactly one line `Network=host` is found; the bytes hold
  `posture.QuadletLines` lines once each inside `[Container]`.
- `TestRenderLineOrder`: a fixture with every field set: the `[Container]` keys come in the 18
  positions of the table, sections in order, `[Service]` has `Restart=` first then the `Limit*`
  lines, and `[Install]` is last.
- `TestRenderZeroValuesWriteNothing`: each optional field at its zero value, one at a time,
  removes exactly its keys; `Restart` empty still writes `Restart=always`; `Network` empty still
  writes `Network=bridge`.
- `TestRenderNetwork`: empty writes `bridge`; each of the six words is written bare; `host` and
  `none` drop the ports without an error; `private`, `bridge`, `pasta` and `slirp4netns` keep them.
- `TestRenderPostureAndReadOnly`: the two posture lines and `ReadOnly=true` after them for
  `RootReadOnly`; `RootWritable` writes no `ReadOnly`; `RootUnset` is refused and the error
  reaches a `*workload.FieldError`.
- `TestRenderResources`: `PodmanArgs` memory then cpuset, each alone, `ShmSize`; no `Memory=` key
  is ever written.
- `TestRenderUlimits`: soft equals hard writes one value, `-1` is `-1` in `Ulimit=` and `infinity`
  in `Limit*=`, unequal writes `soft:hard`, a soft number with hard `-1` writes `1024:-1` and
  `1024:infinity`; the 13 accepted names map to the explicit `Limit*` list; order is the given
  order; `nice`, `rtprio` and `rttime` are refused.
- `TestRenderMountOptions`: `:ro`, `:ro,Z`, `:Z`, `:z` and no suffix; `%` doubled in the source.
- `TestRenderSecretsAndConfigs`: secrets then configs in given order; `%` doubled in name and
  target; the Config `Content` marker is absent from the unit and from every error; a Config
  writes no `mode=`.
- `TestRenderHealth`: argv joined by one space; `<n>s` times; `HealthStartPeriod` only above 0;
  `%` doubled in `HealthCmd`; a token with a space or a shell character is refused through
  `Spec.Check` and not echoed.
- `TestRenderEnvironmentAndLabels`: `TZ` first; each assignment quoted whole with `\`, `"`, `%`
  and `$` escaped; five identity labels then tool labels then digest; three labels when `Solution`
  and `DevelopedBy` are empty; `Label.Var` refused on quadlet.
- `TestRenderHeaderAndSections`: the header names `Identity.Tool`, has no version and no blank
  line before `[Unit]`; `[Unit]` order; `Rootful` false and true; `[Service]` written with no
  limits.
- `TestRenderDescription`: empty, a line break, another control character refused as a
  `*workload.FieldError`; `$` and a trailing backslash refused as a `*writer.Error`; `%` doubled;
  not echoed.
- `TestRenderCollectsEveryProblem`: description, spec and extras all bad: one joined error, the
  zero `File`, `errors.As` reaches a `*workload.FieldError` and a `*writer.Error`.
- `TestRenderErrorPrefix`: `quadlet: unit "NAME": ...` when the name passed; `quadlet: unit: ...`
  when it is bad, the bad name not shown.
- `TestRenderRefusesNeverEchoesFreeText`: the marker in an env value, label value, config
  content, image part, extra value, description and health token: absent from every message.
- `TestFileMode`: `quadlet.FileMode` is `0o600`.

`containerart/quadlet/extras_test.go`:

- `TestExtrasPosition`: extras are the last `[Container]` lines, after `Health*`; given order kept.
- `TestExtrasTmpfsAndRepeats`: `Tmpfs=` passes (Q "settled by the rulings"); a repeated key is
  written each time, in order.
- `TestExtrasDenied`: every key of `posture.QuadletExtraKeys()` is refused with its group
  sentence and the key echoed, in lower case and as `PodmanArgs`-style mixed case, `ShmSize` and
  `Ulimit` included after the edit; a Spec field and an extra of one name give one clear error,
  not a duplicate line.
- `TestExtrasAllowed`: keys not on the list pass (`Tmpfs`, `Exec`, `Entrypoint`, `Notify`).
- `TestExtrasKeyGrammar`: an empty key and a key with `=`, a space or a control character are
  refused and the key is not shown.
- `TestExtrasValueGrammar`: whitespace, a quote, a backslash or `$` refused with the key named and
  the value not; a line break cannot start another key or section; `%` doubled.

`containerart/quadlet/digest_test.go`:

- `TestDigestIsHashOfUnitWithoutDigestLine`: removing the one digest `Label` line from `Content`
  and hashing the rest with `crypto/sha256` gives `File.Digest`, 64 lower-case hex characters.
- `TestDigestWithoutKey`: no key, no digest line, and `Digest` is the hash of `Content`.
- `TestDigestIndependentOfKeyAndEnvVar`: two keys, and `DigestLabel.EnvVar` set and empty, give
  one `Digest`; the digest line is the last label and the only line that differs.
- `TestDigestMovesWithEveryInput`: changing the image tag, an env value, a secret name, a mount, a
  label value, an extra, the description or `Rootful` each changes `Digest`; the same `Unit` twice
  gives the same bytes and digest.
- `TestDigestDeterministic`: 20 renders give one byte string; `t.Setenv("TZ", ...)` between two
  renders changes nothing.
- `TestDigestOfGolden`: for `a_full`, `a_minimal` and `b_primary`, the digest line in the file
  equals the hash of the file without that line, computed in the test.

`containerart/quadlet/fixtures_test.go`: the six fixtures, `marker`, helpers, the golden list.

Edited tests:

- `containerart/writer/unit_test.go`: `TestUnitBare` gains the rows for a trailing backslash
  refused (not echoed) and a mid-value backslash still passing.
- `containerart/workload/files_test.go`: `TestQuadletTargets` (new): a target with a space, tab,
  `"`, `'`, a backtick, `\`, `$` and `,` is refused on quadlet for a mount, a secret and a config,
  passes compose and Kubernetes where those kinds exist, and the path is not echoed.
- `containerart/workload/spec_test.go`: `TestSpecCheckDuplicates` gains the Secret and Config of
  one name: refused on quadlet naming both fields by index, accepted on compose and Kubernetes.
- `internal/posture/posture_test.go`: `quadletGroups` gains `shmsize` and `ulimit` in the "keys M
  writes" group; `TestQuadletExtraDenied` drops `ShmSize` and `Ulimit` from its passing list and
  keeps `Tmpfs`, `Exec`, `Entrypoint` and `Notify`; `TestQuadletExtraCase` gains `ShmSize` and
  `ULIMIT`.
- `containerart/artifacttest/artifacttest_test.go`: `TestCheckQuadletKeys` gains `Pull`,
  `ReadOnly` and `Tmpfs` passing at their releases and failing one release below.

## R4 coverage

Floor 99.8%, the R3b total (2026-12-05). Each new statement is reached by the tests above,
including each refusal, each position of the table and each branch of the digest (key set and not
set). A branch no test reaches is not written; a drop is reported with the number and cause.

## R4 docs, in the same step

- `docs/test.md`: the `containerart/quadlet` section split into the existing internal file and
  the four new ones, every test with its source (`new`, or the tool test or golden it is shaped
  like); the changed `workload`, `writer`, `internal/posture` and `artifacttest` rows; summary
  line and totals (the agent counts exactly); the Coverage line after the owner reports the
  total.
- `docs/developer.md`: an R4 row in the build table; `quadlet.Unit` under the package layout with
  the "add a quadlet key" walkthrough (where it goes in the table above, the golden row to change,
  the `quadletEntries` entry if M writes it, the `quadletKeySince` row with its source); the rule
  that a tool passes a key M does not model through `Unit.Extra` and a key M writes is denied; the
  sentence at the end of the package notes that says `quadlet` "still holds pieces: each tool
  keeps its own unit renderer" becomes the R3b form.
- `docs/design/2026-11-17-container-description.md`: status line says R4 shipped `quadlet.Unit`;
  section 3.1 notes the shipped `Setting`, `File`, `FileMode` and `Render`; section 5.2 gains the
  digest bytes, the `PodmanArgs` order, the `Health` start period rule and the target grammar;
  section 6 item 1 and 2 gain the quadlet target rule and the cross-kind name rule; section 6.9
  notes `shmsize` and `ulimit` moved into the quadlet keys M writes; section 8.1 records the owner's
  answers to open points 1 to 3; the S1 line on quadlet `ShmSize` and `Ulimit` is marked superseded
  by D1.
- `docs/smoke.md`: an R4 section, "not yet run" like S7 to S9 and R3, below.
- Design note 2026-11-15 section 11: a pointer to this plan. `docs/todo.md` item 10: the scope
  line "A digest function beside `ComposeDigest` for a quadlet unit" gets "built in R4 as
  `quadlet.File.Digest`".
- `docs/consuming.md`, the parity doc, README: no change.

### R4 smoke (hand checks M cannot run)

Write a unit from the goldens (copy one to a scratch directory, edit the values) and give it to a
real podman. Podman 5.6 is the release the deny list was written against; run each row on the oldest
podman each tool supports too (A 4.5, B 4.7).

- [ ] `Label="k=v"` read like `Environment="k=v"` (Q4): `podman inspect` shows the label value
      with `%` and `$` as written, at 4.5.
- [ ] `Network=bridge` (open 1): the unit starts on 4.5 and 4.7, rootless and rootful, and
      `podman inspect` shows the bridge network in both modes; `Network=pasta` on 5.x.
- [ ] `Pull=` and `ReadOnly=true` accepted at the releases the table row gives; `touch /x` fails
      on the read-only root.
- [ ] Two `PodmanArgs=` lines both apply: `HostConfig.Memory` and `CpusetCpus` in `podman inspect`.
- [ ] `Ulimit=` and `Limit*=` together: `ulimit -n -l -c` inside the container shows soft 2448 and
      hard 1048576, `unlimited` for `memlock` and `core`; `systemctl show` shows `LimitNOFILE`.
- [ ] A Config as `Secret=`: the tool creates the podman secret first, the file reads at the
      absolute target, `mode` is podman's default.
- [ ] `Volume=...:ro,Z` and `:z` on an SELinux host; `HealthCmd=` without a shell and
      `HealthStartPeriod=` omitted at 0.
- [ ] A 0600 unit under `/etc/containers/systemd` loads for a rootful unit, and under the user's
      directory for a rootless one (Q5, reasoned and not run).
- [ ] `WantedBy=multi-user.target` for a rootful unit starts at boot (Q11, not run).
- [ ] The digest: `podman inspect -f '{{index .Config.Labels "<key>"}}'` equals `File.Digest`, and
      `sha256sum` of the file without the digest line equals it.
- [ ] `Tmpfs=` extra accepted; a description with `%` shows as written in `systemctl status`.

## R4 not in this step

`outfile` and the write of the installed unit (S11; `FileMode` is only the constant), any
change to `podman`, `systemd` or `inspect` (the secret create, the ID compare and the label read of
todo item 10 stay with the tool and the catalogue step), the Kubernetes package, the Q4 bare-label
fallback switch, a unit parser (Q "no decision needed": none), `[Service]`, `[Unit]` or
`[Install]` extras (Q1), a `.network`, `.volume` or `.pod` file, an exported `ParseDigest` or
label-line helper, making the quadlet helpers private (R3b open 5, the last adoption step), any tool
change or golden of A or B, a tag.

## R4 effect on the tools

None in this step: no tool imports `quadlet.Unit`, and the old helpers keep their text. At
adoption (one commit per tool on `adopt-go-deploy-utility`, both tools in the same step) each tool
replaces its unit writer with a `Spec`, a `Unit` and `Render`, deletes its copies of the checks,
regenerates its goldens (the table above lists every changed line), writes `File.Content` through
the write helper at `quadlet.FileMode`, compares `Content` with the installed file and `Digest`
with the running label, and keeps its payloads, `EnvPairs`, the monitor swap, the podman secret
create from each `Config.Content`, and its own floor test
(`artifacttest.AssertQuadletKeys`, A at 4.5 `gen_runas_test.go:155`, B at 4.7
`render_test.go:1643`; M keeps no floor). Neither tool passes extras: A's tmpfs is compose-only
(P4) and B's limits are typed (S2). B's env files with a `sh -c '...'` probe fail at load (Q6).

## R4 verification (the owner runs them)

1. `./scripts/dev.sh all scan`
2. `./scripts/dev.sh cov`; compare with 99.8%.

Commit headline when the gates pass: `add the quadlet renderer with goldens shaped like both
tools' units, and a unit digest; deny ShmSize and Ulimit as extras`
