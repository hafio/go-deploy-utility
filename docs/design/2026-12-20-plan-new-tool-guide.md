# Plan AK, road row 14: the new-tool guide and the example tool

Drafted 2026-12-20. Every choice answered and approved by the owner 2026-12-20 (see "Owner's
answers" at the end); built after plan AL's stages before the tag. Executor: Sonnet agents build
each stage, the session directs them, reviews each diff and runs the gates, and the owner makes
the one commit.

M is this module, A is solmq-conn-util, B is solace-util. Plan AH is complete, so the API the
guide documents is final except choice 1.

## What is asked, and where from

- Road row 14 of plan T (docs/design/2026-12-06-plan-t-clients.md:2198): "Review item 7 and
  design note 9.3 step 3: the new-tool guide and the example tool as a nested module, gated
  how (every dev-script task runs on `./...` from the root)".
- Review item 7 (docs/review/2026-11-15-surface-review.md:233): "The scope of the guide and
  the example tool: where the nested module sits and how it is gated, since every dev-script
  task runs on `./...` from the root."
- Design note 9.3 step 3 (docs/design/2026-11-15-shared-deploy-api.md:345): a guide with "the
  operations and their order, the rules, how to pin, and the tests a tool runs (`artifacttest`,
  `noticetest`, `runnertest`)", and an example tool "kept as its own module inside the
  repository, so it stays out of the published module. Both ship in the breaking tag." The gap
  it closes is 9.2 (same file, :327).
- The surface review findings leave one owner call for the guide
  (docs/review/2026-11-15-surface-review-findings.md:1604): `paritydoc` is the contract of
  exactly two tools. See choice 7.
- Both ship in the v1.0.0 tag (plan T :11; design note :232).

## What the guide covers

One page, `docs/user-guide.md`, with the support notice directly under its H1 (a README or any
`docs/*.md` must carry it: docs_test.go:19-28; the check globs README.md and docs/*.md,
notice/noticetest/noticetest.go:119-138, so the page is held to it with no change to the test).
It states current behaviour only and names the example's files as its worked case.

1. The order of operations, taken from the shipped tools and parity rule 20
   (paritydoc/body.md:244): load the env file and refuse what cannot be applied (rule 26,
   body.md:307); validate and resolve; render through `compose.File.Render`
   (containerart/compose/file.go:75), `quadlet.Unit.Render` (containerart/quadlet/unit.go:97)
   or `kubernetes.Manifest.Render` (containerart/kubernetes/manifest.go:325); read-only
   preflight; compare with what runs; ask; apply through a client; wait (rule 16,
   body.md:205); clean up on remove (rule 21, body.md:254). A's docker path shows the same
   order: load and render (A cmd/solmq-conn-util/main.go:772-776), resolve credentials before
   any write (:779), preflight, ask before a recreate, then `ComposeUp` (:766-852); its remove
   asks before the preflight (:657-668).
2. The rules: docs/developer.md "Rules for shared code" (:18) and the parity body, linked, not
   copied.
3. Pinning: one exact tag in `require`, never a pseudo-version, never a `replace` in a shipped
   tool; the tool stamps `libver` in its build task; a new module version means a rebuild and
   a redeploy; the licence is GPLv3 so a tool must be GPL-compatible (docs/consuming.md:9-20;
   shared-deploy-api.md "Licence" in 9.2). The guide promises what consuming.md says at v1.0.0
   and no more.
4. The tests a tool runs: `artifacttest` (containerart/artifacttest/artifacttest.go:97-150),
   `noticetest` (noticetest.go:167-176), `runnertest` (runner/runnertest/runnertest.go:213,
   :260), `goldentest.File` (goldentest/goldentest.go:110), `envblocktest`
   (envblock/envblocktest/envblocktest.go:60), `exitcodetest`.
5. What a third tool leaves out (choice 7) and what the guide does not cover (status, logs,
   exec, watch: one line each pointing at the package).

## The example tool

`minitool`: the smallest tool that still shows the real flow. It deploys one container.

- Env file: `env.yaml` with `docker`, `podman` and `kubernetes` blocks using the module's
  `envblock` types (envblock/blocks.go:36, :67, :145) and the tool's own two keys (`name` and
  a greeting). Decoded strictly, checked with `Check()` (envblock/engine.go:53, :107;
  envblock/kubernetes.go:61).
- Commands: `generate`, `deploy`, `remove`, `version`, with `-h`.
- Load and refuse: a key the tool cannot apply on a platform fails at load (parity rule 26).
- Render: `generate` writes compose, a quadlet unit and a Kubernetes manifest through the three
  renderers, with `atomicfile` for `-o`.
- Clients: `deploy` and `remove` run through `containercli`, `podman`/`systemd` and `kube`
  clients, each given one `runner.Setup` (runner/setup.go:12); see choice 8 for the platforms.
- Output and exit: `output.New` (output/output.go:194), `exitcode.Usagef` (exitcode.go:41) and
  the summary closing line.
- Notice and version: `notice.New("minitool", "tool")` (notice/notice.go:35) and
  `notice.VersionBlock` (:142); `libver` is internal to M, so the example stamps its own value
  the way a tool's build task does.
- Tests: `artifacttest` posture and ownership checks on the rendered files; `noticetest` on the
  example's README and docs; `runnertest.Fake` for every client call; `goldentest.File` for the
  three goldens with an update switch passed as a parameter; `envblocktest.Assert`; `exitcodetest`.
  The example runs `cataloguetest` on its own tree (the root check needs a go.mod at the root it
  is given, cataloguetest.go:131).

Directory: `examples/minitool/`, about 12 Go files, a README with the notice, `testdata/`.
Its `go.mod` names the module `github.com/hafio/go-deploy-utility/examples/minitool`, requires
M and has `replace github.com/hafio/go-deploy-utility => ../..` (choice 3). The nested go.mod
keeps it out of the published module zip (a directory with its own go.mod is not part of the
parent module), and out of every root walk: `cataloguetest` and the root imports test skip a
directory that holds a go.mod (cataloguetest.go:221-227; imports_test.go:76-86, :163-169).
docs/test.md counts only the root module, so it stays correct.

## How it is gated

The root tasks run on `./...` (scripts/dev.sh:62, :70, :95-98, :101-106, :118-120;
scripts/dev.ps1:78, :86, :110, :119, :136), and `./...` stops at a nested go.mod, so the example
is outside every task today. `gofmt -l .` (dev.sh:78) walks directories and already lists the
example's files.

- Tasks: each of `build`, `vet`, `test` and `scan` also runs inside `examples/minitool`
  (`go -C`), in both scripts, one log per task (choice 5). `cov` stays root only: the floor
  is the module's (CLAUDE.md "coverage floor").
- CI: `ci.yml` and `tag.yml` call task names (ci.yml:5-9), so they need no change; the owner
  runs `full` before a tag (docs/consuming.md step 5).
- `scan`: the nested go.mod carries its own `tool golang.org/x/vuln/cmd/govulncheck` line at the
  version go.mod:5-9 pins, because `go tool` resolves a tool from the current module.
- Licence and notice: the root LICENSE (GPLv3) covers the tree; the example's README and any
  doc carry the notice for `minitool` under its H1, checked by the example's own `noticetest`
  run. The root notice test never reads it (non-recursive glob).
- Docs: README.md and docs/developer.md point to the guide; docs/test.md "Running" says the
  tasks also run the example and that its tests are catalogued in its own tree.
- Dependency: the example decodes YAML with `gopkg.in/yaml.v3 v3.0.1`, the pin both tools carry
  (A go.mod:10, B go.mod:15). The module itself stays stdlib only (choice 4).
- `go.sum` for the nested module needs network. The agent cannot write it; the owner runs
  `go mod tidy` in `examples/minitool` once (stage 1).

## What the guide promises about pinning

- A tool requires one exact tag. v1.0.0 is the first tag the guide names.
- The example requires `v1.0.0` and replaces it with the checkout while in this repo; a tool
  that copies the example deletes the `replace` line (choice 3, choice 9).
- A change to the exported API of M follows semantic versioning from v1.0.0; a breaking change
  is a new major. The names of docs/todo.md item 26 (:1546) are inside that promise until the
  owner rules after v1.
- The guide gives the 8-step release order by link to docs/consuming.md, not by copy.

## Staged build plan

Each stage ends green: the session runs `./scripts/dev.sh all scan` (and `dev.ps1` parity is
read, not run). The owner commits once, after stage 5.

1. Skeleton and gating: `examples/minitool/go.mod` and `doc.go`; the four tasks in dev.sh and
   dev.ps1 loop over `.` and `examples/minitool`. The owner runs `go mod tidy` there. Gate:
   `all scan`, which now covers both modules.
2. The tool: env decode, load and refuse, validation, renderers, `generate` with goldens.
   Gate: `all scan`.
3. Clients and flow: `deploy`, `remove`, output, exit codes, `version`. Gate: `all scan`.
4. Tests: posture, ownership, notice, catalogue, runnertest sequences, goldens. Gate:
   `all scan`, then `cov` (floor 99.8%; the root number must not move).
5. The guide and docs sync: docs/user-guide.md, README.md, docs/developer.md, docs/test.md,
   docs/consuming.md, docs/todo.md item 21, plan T road row 14 marked done, design note 9.3
   step 3 marked done. Gate: `all scan` (the notice test reads the new page), then `full`.

## Files touched

- New: docs/design/2026-12-20-plan-new-tool-guide.md (this note), docs/user-guide.md,
  `examples/minitool/**` (go.mod, go.sum, about 12 .go files, tests, testdata, README.md).
- Edited: scripts/dev.sh, scripts/dev.ps1, README.md, docs/developer.md, docs/consuming.md,
  docs/test.md, docs/todo.md (item 21 per choice 1), docs/design/2026-12-06-plan-t-clients.md
  (row 14), docs/design/2026-11-15-shared-deploy-api.md (9.3 step 3), and, if choice 6 is A,
  one new root test file `guide_test.go`.
- Not touched: A, B, any package of M, `.github/workflows/*`, `go.mod` of M.
- Shared with plan AL (road 15a, docs/design/2026-12-20-plan-dev-scripts-ci.md): both edit
  scripts/dev.sh and scripts/dev.ps1, so the two are built one after the other, never at once.

## Choices

1. The six Kubernetes kinds no tool writes (docs/todo.md:1341-1366; StatefulSet, DaemonSet,
   ReplicaSet, Pod, Job, CronJob in containerart/kubernetes/jobs.go and pod.go). The guide
   documents the v1 surface, so this is decided first. Two owner rulings bear on it: v1 holds
   only what A and B need (2026-12-09), and unused names stay public, listed for after v1
   (choice 7B of the last step, 2026-12-20; docs/todo.md item 26).
   - A (recommended): keep all six in v1.0.0. They are built, tested and documented, removing
     them is a breaking change after the tag, and the module takes extension points later.
   - B: remove them until a tool needs one. Smallest v1 surface; costs a new plan and the
     tests and docs that cover them, and re-adding later is additive.
   - C: move them behind a later tag. Same cost as B and a second public tag to manage.
2. Where the guide lives.
   - A (recommended): one page, `docs/user-guide.md`. One notice check, one link target.
   - B: a folder `docs/guide/` of pages by operation. Easier to grow; each page needs the
     notice and the root glob (non-recursive) would skip them, so a test change is needed.
3. How the example links the module.
   - A (recommended): a tracked `replace ... => ../..` in its go.mod. It builds from a clean
     checkout; `go.work` is gitignored here (.gitignore:12) so a workspace is not tracked.
   - B: an untracked `go.work` like the tools use (docs/consuming.md:31-47). Each clone must
     create it, and a clean checkout fails to build the example.
   - C: no link; `require` a published tag only. Cannot build before the tag exists.
4. The example's YAML decoder.
   - A (recommended): `gopkg.in/yaml.v3 v3.0.1`, as both tools do. Shows the strict decode
     `envblock` expects; the dependency is confined to the nested module.
   - B: stdlib only, with a small key=value env file. No dependency, but it cannot show
     the module's env blocks.
5. How the dev scripts reach the example.
   - A (recommended): each existing task also runs in `examples/minitool`. `all scan` and CI
     keep their names and cover it.
   - B: a new `example` task, added to `ALL` and `FULL`. A separate log; scripts and docs gain
     one task name.
   - C: a root Go test that runs `go test` in the nested module. A test that starts the
     toolchain breaks the "tasks run Go" rule and hides failures in one test.
6. A root gate for the guide.
   - A (recommended): `guide_test.go` fails when docs/user-guide.md names a package path or a
     file that is not in the tree. The guide is long-lived and drifts silently otherwise
     (CLAUDE.md "docs in sync").
   - B: no gate; the session checks the page at review. Less code, no protection later.
7. What the guide says about `paritydoc` for a third tool (findings :1604).
   - A (recommended): state that a third tool does not run `paritydoc.Check`, because the
     body is the contract of A and B only. No code change.
   - B: split the body into a generic contract and the pair's differences. A larger
     change to the parity body and both tools' `docs/parity.md`; outside this row.
8. Which platforms `deploy` and `remove` cover in the example.
   - A (recommended): docker and Kubernetes through clients, podman through `generate` only.
     Shows a compose path and a cluster path; the unit and systemd steps stay in the guide
     with a link to A's and B's code.
   - B: all three. Complete, about 4 more files and many more fake-runner rows.
   - C: Kubernetes only. Smallest; leaves the compose and unit flows undocumented.
9. The example's `require` version while the tag does not exist.
   - A (recommended): `v1.0.0`, the tag it will ship under; the replace line makes it build
     (docs/consuming.md:31-47); the pin step of row 15 is the place to confirm it.
   - B: `v0.0.0`. Obviously a placeholder, but a copy of it pins a version that never exists.

## Owner's answers (2026-12-20)

Verbatim: "1A. 2A: docs/user-guide.md. no need to care about previous versions. 3A. 4A. 5A.
6A, yes. 7: no need parity. 8: all platforms, why podman excluded? 9A."

- 1A: the six kinds stay in v1.0.0; docs/todo.md item 21 closes with that.
- 2A: one page, named `docs/user-guide.md`. It describes v1.0.0 as it is and says nothing about
  earlier versions.
- 3A, 4A, 5A, 6A, 9A as written.
- 7: a third tool carries no parity page and does not use `paritydoc`; the guide says so in
  one line and the example has none.
- 8: `deploy` and `remove` cover docker, podman and Kubernetes. Podman was left out of the
  draft only to keep the example small; it adds the quadlet install, the unit's start and stop
  through `systemd`, and the secrets through `podman`.

## As built (2026-12-20)

Stage 1, skeleton and gating. `examples/minitool/go.mod` (module
`github.com/hafio/go-deploy-utility/examples/minitool`, M `v1.0.0` and yaml.v3 required, M's
indirect requires mirrored, a `replace` to `../..`). Its `go.sum` is composed from lines copied
verbatim from this module's go.sum and solmq-conn-util's, since `go mod tidy` was not run.
`scripts/dev.sh` and `scripts/dev.ps1`: `build`, `vet`, `test` and `scan` also run in the
example with `go -C`. The example's build writes to `/dev/null` (`NUL` in dev.ps1), because a
plain build of a `main` package leaves a binary. `test` always runs the example suite; when
`cov` is queued it skips only the root suite. `cov` stays root only.

Stage 2, the tool (`examples/minitool`): `env.go` (strict decode, tilde, the tool's defaults),
`check.go` (the module's checks, then the tool's own), `build.go` (compose file, quadlet unit,
Kubernetes manifest), `generate.go`, `main.go`, `doc.go`, `testdata/env.yaml` and three goldens.
The tool's own keys are `greeting` (required) and `greetingPath`, not `name`, because every
platform block already has a `name`. It refuses at load a registry login, `kubernetes.secrets.
credentials.existing`, a `kubernetes.placement.spread` other than empty or `none`, and
`extraHosts` with `host-gateway` on Kubernetes.

Stage 3, clients and flow: `docker.go`, `podman.go`, `kube.go`. `deploy` and `remove` cover
docker, podman and Kubernetes, each client built from the one `runner.Setup`.

Stage 4, tests: 10 test files and 70 test functions, catalogued in
`examples/minitool/docs/test.md` and held to it by the example's own cataloguetest. The
goldens are rewritten with `MINITOOL_UPDATE_GOLDEN=1 ./scripts/dev.sh test`.

Stage 5: `docs/user-guide.md`; the root test `guide_test.go`, which fails when the guide names a
file or directory that is not in the tree; the pointers in README.md, docs/developer.md,
docs/consuming.md and docs/test.md; docs/todo.md item 21 closed; row 14 of plan T and step 3
of design note 9.3 marked built.

Review fixes (2026-12-20): `generate --platform kubernetes --output` writes the manifest 0600
through `atomicfile.Install` (compose and the unit keep the umask mode), since the manifest holds
the greeting in a Secret; the greeting is described as "in no compose file and no unit" where it
was "never printed"; the remove question is built per platform (docker names no secret); the
no-context row says kubectl runs unpinned, in a pod as the service account; tests pin the
modes, the unit file surviving a declined remove, the XDG_CONFIG_HOME message and the version
call count.

Gaps: `main` itself is uncovered, and a few defensive branches cannot be reached after a passing
`check` (`Spec()` failing in the three builders, `PodRunAs` and `ServicePorts` failing, the
docker `Render` error).

The session gated stages 1 to 4 with `all cov scan`: all green, root coverage 99.8%, the
example's suite under the race detector, scan clean in both modules.
