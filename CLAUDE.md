# go-deploy-utility

Shared Go module `github.com/hafio/go-deploy-utility` for solmq-conn-util and
solace-util (repo paths: docs/developer.md). GPLv3. init-devops library shape:
no image, no binaries; consumers fetch the tag.

## Conventions

- Shared code imports no tool type or config, has no globals (one exception: the linker-stamped `internal/libver`), registers no flags
  and never calls `os.Exit`. Builders and parsers return `runner.Cmd` values or
  data and never execute. Clients (`containercli`, `podman`, `systemd`, `kube`
  `Client`) execute one operation each, only through the `runner.Runner` in the
  `runner.Setup` the tool hands in. Full rules: docs/developer.md "Rules for shared code".
- The env keys both tools share are the module's own, in `envblock` (P6, 2026-12-12); a key
  of one tool is still passed in by that tool.
- Common artifacts and operations live in the module; customisation and
  orchestration stay in the tools (2026-11-15). Standard library first; any
  dependency is pinned exactly with its reason in the change.
- Least privilege: every command runs with the lowest permission that does the
  job, and a step that needs more only for convenience warns when refused and
  never blocks the operation (docs/developer.md "Rules for shared code").
- Refuse what cannot be applied: a standard Kubernetes field a tool applies otherwise and
  cannot apply in the case at hand is refused by that tool at load with a failing check,
  never dropped silently (2026-12-13; docs/developer.md "Rules for shared code").
- Every build and adoption step is planned and approved on its own
  (docs/developer.md).
- An adoption step lands here first, then one commit per tool on the branch
  `adopt/go-deploy-utility`. Tools link to this checkout through an untracked
  `go.work` until a tag is pinned (docs/consuming.md).
- The parity body is canonical here, in `paritydoc/body.md`. Both tools'
  `docs/parity.md` carry it unchanged below their own notice, checked by
  `paritydoc.Check`.
- README.md and every `docs/*.md` carry the support notice directly under the
  H1. `docs/handoff/` is planning history: mark items superseded, never rewrite.
- Lifted tests keep their names; docs/test.md lists every test and its source.

## Process

- The user runs every gate: `./scripts/dev.sh all scan`, or `full` before a tag.
  Never run build, vet, test, cov, scan or graphify here.
- Commit on `main` only when asked. Never push or tag. A pushed tag is permanent
  in the module proxy: fix forward with a new patch tag and `retract`.
- Plain ASCII everywhere.

| Topic | Where |
| --- | --- |
| Rules, package layout, build and adoption order | docs/developer.md |
| Tests and their sources | docs/test.md |
| Pinning, go.work, release order | docs/consuming.md |
| Hand checks on real engines, per step | docs/smoke.md |
| Planning history and the original stage plan | docs/handoff/ |
