# Plan AL, road piece 15a: the dev scripts and CI

Road row 15a of [plan T](2026-12-06-plan-t-clients.md) (the road table, "The dev scripts and
CI"). Drafted 2026-12-20; every choice answered A and approved by the owner 2026-12-20 ("AL:
all A"). A is solmq-conn-util, B is solace-util, M is this
module. The next tag is v1.0.0; row 16 (real-engine smoke) and row 17 (the tag, release order
in [consuming.md](../consuming.md)) follow this piece.

## What is asked, and where from

- CR-0016 to CR-0020, [findings.json](../review/findings.json) and
  [the review](../review/2026-11-11-critical-review.md) (lines 342 to 460); each fix decided
  2026-11-13 ([decisions](../review/2026-11-13-decisions.md), lines 84 to 88), home init-devops
  (CR-0020: this repo).
- gdu 15 ([todo.md](../todo.md) item 15, `--local`): decided 2026-11-14 to follow the tag.
- Row 15a of [plan Y](2026-12-10-plan-package-table.md) (home 15a, lines 228 to 239) lists
  these six items and no other. The owner rules at the go-ahead which parts come before the
  tag (choice 1).

## Why the order matters

A library tag is fetchable the moment it is pushed and the module proxy keeps it for good
(`tag.yml` lines 10 to 14). The tag pipeline's gates job is `ci.yml` (`tag.yml:110-115`), so
a gate that first runs red on the tag burns v1.0.0 and the fix goes out as v1.0.1.
`ci.yml` can be fired by hand before the tag (`ci.yml:14`, `workflow_dispatch`).

## The five findings, as the tree stands

All five are present. A and B carry the same family of scripts; their sites are noted where
a fix reaches them.

**CR-0016, CI never races.** Present. Race is opt-in: `scripts/dev.sh:93-99`,
`scripts/dev.ps1:107-112` (`DEV_RACE=1`); `ci.yml:50-51` sets only `NO_COLOR`, and
`ci.yml:61,66` call `all scan`. `TestFakeConcurrentUse` is at
`runner/runnertest/runnertest_test.go:451`.
Fix (decided): both scripts add `-race` (with `CGO_ENABLED=1`) where gcc is on PATH and write
the mode into `test.log`; under `CI` a missing gcc fails; locally it warns and runs without.
`cov` races too, in atomic mode, so CI's `all cov scan` keeps the detector while `test` skips
the suite `cov` runs (CR-0017). The skeletons already hold the gcc form
(`dev_sh.skeleton:97-111`, `dev_ps1.skeleton:121-128`).
Touches: M scripts. A: `dev.sh:35-38` races by default on POSIX, `dev.ps1:58-61` is off by
default, `cov` never races (`SOLACE_RACE`). B: `dev.sh:112`, `dev.ps1:124` never race.

**CR-0017, behind the contract.** Present, in four clauses:
- CI runs `all scan` (`ci.yml:61,66`) and `tag.yml:8` says the gates include `cov`; the
  template runs `all cov scan` (`assets/ci.yml:64,69`).
- No `COV_QUEUED`: `dev.sh:130-131,156-167` and `dev.ps1:149-150,166-182` queue `test` and
  `cov` as two suite runs under `full`.
- `gofmt` is the PATH one (`dev.sh:72-78`, `dev.ps1:87-93`); the contract names
  `$(go env GOROOT)/bin/gofmt`.
- The `GOTOOLCHAIN` export (`dev.sh:19-25`, `dev.ps1:19-26`) is the compensation the contract
  forbids. M has no `go.work`, so M's own `go.mod` pin is self-honouring and the export can
  leave M now. A keeps its export (`dev.sh:49-52`, `dev.ps1:72-76`); B has none. Both tools'
  untracked `go.work` carry `toolchain go1.27.5`, the line gdu 15 requires.
Fix: dev scripts by hand to the contract, workflows by redeploy of the init-devops
templates, copied unchanged. M's `ci.yml` lacks the template's `cov` step and its comment
(`assets/ci.yml:59-69`); M's `tag.yml` lacks 46 lines of the template (a `vX.Y.Z` tag check,
the `latest` rule, build args). A's and B's workflows differ from the templates the same way.
Touches: M scripts and both workflows; later A and B.

**CR-0018, cov erases its floor.** Present. `log_begin` truncates the log of the task about
to run (`dev.sh:36-39,163`, `dev.ps1:42-46,175`), so `cov.log` holds only the new total
(`dev.sh:108`, `dev.ps1:123`) and the previous total is never read, though the comments at
`dev.sh:103-105` and `dev.ps1:116-118` say it is the floor.
Fix: read the floor before truncating, print `previous total`, warn on a drop (decided).
The contract has since added floor lines (`floor: N% (inherited)`, `(recorded)` only when
every check passed); choice 5 asks which form.
Touches: M scripts; later A (`dev.sh:166-172`, `dev.ps1:211`) and B (`dev.sh:114-122`).

**CR-0019, the mirrors disagree.** Present, four differences:
- A failed `go tool cover` is OK on Windows (`dev.ps1:121-125` never reads `$LASTEXITCODE`,
  returns 0) and FAILED on Linux (`dev.sh:108` takes `tail`'s status under `pipefail`);
  `dev.sh:107` leaves the `-html` step unchecked.
- `dev.ps1:173` and `dev.ps1:168` match with `Get-Command "Task-$task"`, which takes `b*`
  and `BUILD`; `dev.sh:161` is exact.
- `dev.ps1:36-39` formats `:` in the host's culture; `dev.sh:34` is `%z`.
- Both validate task names inside the run loop (`dev.sh:160-161`, `dev.ps1:172-173`), after
  earlier tasks ran.
Fix (decided): `$LASTEXITCODE` after each `go tool cover` and `|| return $?` after `-html`;
`InvariantCulture`; exact, case-sensitive matching through a `$KnownTasks` list with
`-cnotcontains` (as `dev_ps1.skeleton:186,210`); validate the whole queue first in both.
Skeleton first: its timestamp (`dev_ps1.skeleton:32`) is `ToString('...sszzz')`, which is
culture-bound and writes `+08:00`, not `+0800`, so a rebuild from it would undo the fix.
Constraint: `dev-all` finds task words by the `function Task-<name>` shape
(`developer.md` lines 1099-1110); the new queue check keeps those lines.
Touches: M scripts, the skeleton, later A and B (`dev.ps1:200`, `dev.ps1:340`).

**CR-0020, `dev-all pin` writes unchecked.** Present. `pin` checks only the go.work and the
notice (`dev-all.sh:104-115`, `dev-all.ps1:121-136`); it never reads `git status`, and the
second tool's `go mod edit` failure exits after the first is written
(`dev-all.sh:121-124`, `dev-all.ps1:149-152`).
Fix (decided): before the first write, refuse a tool whose `go.mod` or `docs/parity.md`
holds changes beyond what `pin` writes (the require line of this module; the body under the
notice), checked for both tools first. A second `pin` of the same version stays clean.
Touches: M `dev-all.sh` and `dev-all.ps1`, `docs/developer.md`, `docs/consuming.md`.
**Must land before the tag**: `pin v1.0.0` is release step 2 and writes into both tools.
The branch half is open (choice 6): decisions line 88 says no branch check, while
`CLAUDE.md:27-28` and `consuming.md:110,123` keep the adoption branch.

## gdu 15: `--local`

Decided 2026-11-14, to follow the tag ([todo.md](../todo.md) lines 913 to 978). Nothing in it
is built: no script mentions `--local`, and `dev-all` reads `GOWORK` and `go.work` only
(`dev-all.sh:180`, `dev-all.ps1:220`).

- M: `dev-all.sh` and `dev-all.ps1` accept `--local`, forward it to A and B only when given,
  never to M's own script, never with `pin` or `resolve`; the notice line follows the flag;
  `consuming.md` ("Develop against a local checkout", release steps 2 to 4 and 7) is
  rewritten. M's `dev.sh` and `dev.ps1` take no flag: M has no `go.work`.
- A and B (same step in both): a default run sets `GOWORK=off` and refuses a caller's
  `GOWORK` without `--local`; `--local` stops unless the tool's `go.work` exists, replaces
  this module and carries a `toolchain` line equal to `go.mod`'s; an unpublished pin says to
  pass `--local`; `full --local` says at the start and in the footer it is not the release
  build. Neither tool's scripts mention `GOWORK` today.
- Order: the flag is built after v1.0.0. A tool's default flips only once the tool holds a
  tag it needs; v1.0.0 is the first, reached at `resolve` (release step 6). Before then
  `GOWORK=off` would fail on an unpublished pin.
- Skill: the contract records the flag and the go.work check.

## Mirrors

Every item above is made in `dev.sh` and `dev.ps1` together, and in `dev-all.sh` and
`dev-all.ps1` together; the three gaps in CR-0019 are the only differences today. The
agent cannot run PowerShell here, so the owner runs every `.ps1` gate on Windows.

## The init-devops skill (a separate unit, outside this repo)

What would change in `/home/hafio/.claude/skills/init-devops`:
- `assets/dev_ps1.skeleton:32`: invariant culture, offset without a colon (CR-0019).
- `assets/dev_sh.skeleton:19-25` and `dev_ps1.skeleton:17-23`: the `GOTOOLCHAIN` export,
  which the contract's "Toolchain parity" forbids.
- `references/dev-script-contract.md`: the `--local` flag, the go.work toolchain check and
  the `GOWORK=off` default (with gdu 15, after the tag).
No change to `assets/ci.yml` or `assets/tag.yml`. Choice 8 asks whether any of it is in this
step.

## Build plan

Plan AK (road 14, docs/design/2026-12-20-plan-new-tool-guide.md) also edits `scripts/dev.sh`
and `scripts/dev.ps1`, so the two are built one after the other, never at once.

Builders are Sonnet agents directed by the session. The session reviews each diff and runs
the gates; the owner makes one commit per repo. Gates on Windows are the owner's.

Before the tag, M only:
1. Stage 1, scripts (CR-0016, 0017, 0018, 0019). `dev.sh`, `dev.ps1`. Gate:
   `./scripts/dev.sh all cov scan` and `.\scripts\dev.ps1 all cov scan`; hand checks: `BUILD`
   and `b*` are refused, a bad word late in the list runs nothing, `cov` twice prints the
   previous total, `test.log` names the race mode.
2. Stage 2, workflows. Copy `assets/ci.yml` and `assets/tag.yml` unchanged (never edited by
   hand). Gate: the owner fires `ci.yml` by `workflow_dispatch` on both runners before the tag.
3. Stage 3, `pin` (CR-0020). `dev-all.sh`, `dev-all.ps1`, `docs/developer.md`,
   `docs/consuming.md`, `CLAUDE.md` for the branch wording. Gate: `./scripts/dev.sh all scan`
   and the hand checks added to `docs/smoke.md`: a tool with an unrelated change in `go.mod`
   is refused with nothing written; a clean one is pinned; a second run of the same version
   changes nothing.

After the tag (v1.0.0 resolved in A and B, release step 6):
4. Stage 4, M: `--local` in `dev-all.*`, the notice line, `consuming.md`. Gate:
   `./scripts/dev.sh all scan`; `dev-all` with and without `--local` against the tools.
5. Stage 5, A and B: CR-0016 to CR-0019 and gdu 15 in each tool's scripts. Gate per tool:
   its `./scripts/dev.sh all cov scan` and `.ps1` twin, plain, and `--local`; then
   `./scripts/dev-all.sh regen all scan cov`.

Commits: one for M before the tag (stages 1 to 3); one per repo after it (stages 4 and 5,
on `main`, since the adoption branch is merged at release step 8). Each stage's gate is green
before the next starts.

## Choices

1. Which parts come before the tag?
   - A (recommended): M's CR-0016 to CR-0020 and the workflows (stages 1 to 3); gdu 15 and
     the tools' scripts after. The tag pipeline runs M's gates; the tools are not on it.
   - B: only CR-0020 (stage 3) before; every other part after the tag. Smallest, but the first
     run of `cov` and `-race` in CI is the tag itself.
   - C: everything, gdu 15 and the tools included. Reverses "follows the tag" (2026-11-14).
2. How does the race detector run (CR-0016)?
   - A (recommended): the decided form: gcc detected, `-race` in `test` and, atomic, in `cov`;
     missing gcc fails under `CI`, warns locally.
   - B: keep `DEV_RACE=1` opt-in and set it in `ci.yml` (the review's own patch). Edits a
     template file by hand.
   - C: race on POSIX only, as A's scripts do. The two scripts then differ.
3. Are `ci.yml` and `tag.yml` both redeployed from the templates?
   - A (recommended): both, unchanged; `tag.yml` adds the `vX.Y.Z` check for a tag that is
     permanent.
   - B: `ci.yml` only (CR-0017); `tag.yml` stays at its 46-line distance.
4. Do A's and B's scripts take CR-0016 to CR-0019 before or with gdu 15?
   - A (recommended): with gdu 15, once, after the tag (stage 5): one touch per tool.
   - B: before the tag, a separate commit per tool, then gdu 15 later: two touches.
5. What does `cov` keep as its floor (CR-0018)?
   - A (recommended): the contract's `floor:` lines (inherited, recorded only on a passing
     run) with a warning on a drop; an intended drop is stated and `cov.log` deleted.
   - B: the same, but a drop fails the task.
   - C: only the decided `previous total` line and a warning.
6. Does `pin` check the branch (CR-0020)?
   - A (recommended): warn, never refuse, when a tool is not on `adopt/go-deploy-utility`;
     the owner ruled both rounds on a branch (2026-12-12), after decisions line 88.
   - B: no branch check; `CLAUDE.md` and `consuming.md` lose the branch wording.
   - C: refuse a tool that is not on that branch.
7. Does `pin` restore after a mid-run failure?
   - A (recommended): no; the checks before the first write leave only a `go mod edit` or
     disk failure, and the message names what changed.
   - B: yes; save both files per tool first and put them back.
8. Is any init-devops skill change in this step?
   - A (recommended): a separate unit before stage 1, only the two skeleton fixes; the
     contract text for `--local` goes with gdu 15.
   - B: one separate unit after gdu 15, covering every skill change at once.
   - C: inside this step, the builders edit the skill files.
9. When do A and B flip their default to the pin?
   - A (recommended): together, after v1.0.0 is resolved in both.
   - B: solace-util after v1.0.0; solmq-conn-util when its own tag needs it (todo.md names
     only solace-util).

## Not settled from the sources

- Whether the `windows-2025` image carries gcc: the contract says both runners do; nothing
  in the repo shows it. Stage 2's dispatch run is the check.
- todo.md item 15 says solmq-conn-util decided that its `full` sets `GOWORK=off` (its
  CR-0037), and that gdu 15 takes its place; neither tool's scripts hold `GOWORK` today.

## As built (2026-12-20, stages before the tag)

- Skill unit (choice 8A): `dev_ps1.skeleton` writes its timestamp in the invariant culture
  with a `+0800` offset; both skeletons carry no `GOTOOLCHAIN` export. The skill directory is
  not a git repository, so the edit is live with no commit.
- Stage 1, `scripts/dev.sh` and `scripts/dev.ps1`: the race detector runs in `test` and, in
  atomic mode, in `cov` where gcc is on PATH, and the log says which; a missing gcc fails
  under `CI` and warns locally. With `cov` queued, `test` leaves the suite to `cov`. `vet`
  uses the toolchain's own gofmt. No `GOTOOLCHAIN` export. `cov` reads the floor before its
  log is truncated, writes `floor: N% (inherited)`, and `floor: N% (recorded)` only for a
  passing run at or above the floor; a lower total warns and is not recorded. Every task name
  is checked, exactly and case-sensitively, before any task runs. docs/developer.md and
  docs/test.md follow.
- Stage 2: `.github/workflows/ci.yml` and `tag.yml` are verbatim copies of the skill's
  templates (CI runs `all cov scan`; the tag pipeline refuses a tag that is not vX.Y.Z).
- Stage 3, `scripts/dev-all.sh` and `scripts/dev-all.ps1`: `pin` checks both tools before the
  first write and refuses, with nothing written, a tool whose go.mod differs from HEAD beyond
  this module's require line or whose docs/parity.md differs above the shared body; a tool off
  `adopt/go-deploy-utility` is warned about (6A); a failure part way restores nothing and
  names what was written (7A). docs/developer.md, docs/consuming.md and docs/smoke.md follow.
- Gates (session, Linux): `all cov scan` after stage 1 (cov 99.8% with the race detector on),
  `all scan` after stage 3; hand checks: `BUILD`, `b*` and a late unknown word refused with
  nothing run, no gcc warns locally and fails under `CI`, a floor above the total warns and is
  not recorded; `pin` against two throwaway repositories (an unrelated go.mod line and an
  edited parity title refused with nothing written, a clean pin, a second pin unchanged, the
  branch warning).
- Left for the owner: the `.ps1` gates and the plan AL rows of docs/smoke.md on Windows (no
  PowerShell here); one `workflow_dispatch` run of `ci.yml` on both runners before the tag.
- After the tag: stages 4 and 5 (`--local`, and the tools' scripts).
