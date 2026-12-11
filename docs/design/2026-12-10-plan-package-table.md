# Plan Y: the package table and its gate

Drafted 2026-12-10 for road piece 7 of
[2026-12-06-plan-t-clients.md](2026-12-06-plan-t-clients.md) ("Road to the breaking tag"):
review item 5, one package inventory and import graph for everything proposed, test support
included. Approved by the owner 2026-12-11 ("Build y now"). It adds one table to
docs/developer.md and one root test, and changes no package, no tool and no tag.

Checked against the code (every `import` of every `.go` file, read 2026-12-10, nothing run),
the two import tables that exist (plan T, "Packages and imports"; the container description,
section 2), docs/developer.md, README.md, and the planning record of what was proposed (the
surface review of 2026-11-15, its questions N1 to N75, docs/todo.md).

## Owner's answer (2026-12-10)

- **A. The table and a gate.** The merged table goes into docs/developer.md, taken from the
  code, and a root test fails when the table and the code disagree.

- **B. The accepted items that no plan built get a home (2026-12-11).** "Add them to build
  plan as per your proposal then. Make sure everything gets included." The whole planning
  record was then swept for more of them. The inventory and each item's home are under
  "Accepted and not built" below. A home says where the item is put to the owner with its
  facts; nothing in the list is approved for building by this.

One point was left with the owner and did not change this plan's build: the type and the
quoting of `goldentest.Diff`. Ruled 2026-12-11 ("keep diff on string so caller will write
string. switch to %+q"): `Diff` stays on strings, which replaces the bytes of N74, and every
line is shown with `%+q`. The quoting change is its own step, noted at the end of plan X.

## What the code says

- 35 packages, the module root included. No cycle.
- No import outside the standard library and the module, in production code or in tests.
- Both older tables are out of date. Plan T's says `systemd` imports `internal/build` (it
  does not; `internal/clientcore` does) and misses `kube` importing `charset` and
  `execguard` and `kube/nsgate` importing `confirm`. The container description's names
  `outfile` (built as `atomicfile`) and a top-level `artifacttest` (it is
  `containerart/artifacttest`).
- docs/developer.md has no table of packages and imports, and its build-order table names
  neither `internal/build` nor the root package.
- README's package table leaves out `containerart/workload` and `containerart/writer`.

## The table

"Imports" is every package of the module that the directory's non-test files import. "Tests
also import" is what its `_test.go` files add, the package itself left out.

| Package | Imports | Tests also import |
| --- | --- | --- |
| `root` | none | `cataloguetest`, `notice`, `notice/noticetest` |
| `abbrev` | none | none |
| `atomicfile` | none | none |
| `cataloguetest` | none | none |
| `charset` | none | none |
| `envref` | none | none |
| `exitcode` | none | none |
| `goldentest` | none | none |
| `notice` | none | none |
| `notice/noticetest` | `notice` | none |
| `paritydoc` | none | `notice` |
| `internal/libver` | none | none |
| `internal/posture` | none | `containerart/compose`, `containerart/quadlet` |
| `internal/terminal` | none | none |
| `confirm` | `internal/terminal` | none |
| `watch` | `exitcode`, `internal/terminal` | none |
| `execguard` | `charset` | none |
| `containerart/writer` | none | `containerart/workload` |
| `containerart/workload` | `envref`, `execguard` | none |
| `containerart/compose` | `containerart/workload`, `containerart/writer`, `internal/posture` | `containerart/artifacttest` |
| `containerart/quadlet` | `containerart/workload`, `containerart/writer`, `internal/posture` | `containerart/artifacttest` |
| `containerart/kubernetes` | `containerart/workload`, `containerart/writer`, `internal/libver`, `internal/posture` | `containerart/artifacttest` |
| `containerart/artifacttest` | `containerart/compose`, `containerart/quadlet`, `containerart/workload`, `internal/libver`, `internal/posture` | none |
| `runner` | `charset`, `execguard`, `exitcode` | `runner/runnertest` |
| `runner/runnertest` | `exitcode`, `runner` | none |
| `internal/build` | `runner` | none |
| `internal/clientcore` | `charset`, `internal/build`, `internal/terminal`, `runner` | `exitcode`, `runner/runnertest` |
| `containercli/inspect` | `runner` | none |
| `containercli` | `charset`, `containerart/workload`, `containercli/inspect`, `envref`, `execguard`, `internal/build`, `internal/clientcore`, `runner` | `runner/runnertest` |
| `podman` | `containerart/workload`, `internal/build`, `internal/clientcore`, `runner` | `runner/runnertest` |
| `rootless` | `podman`, `runner` | none |
| `systemd` | `charset`, `internal/clientcore`, `runner` | `rootless`, `runner/runnertest` |
| `kube` | `charset`, `containerart/kubernetes`, `containerart/workload`, `execguard`, `internal/build`, `internal/clientcore`, `runner` | `runner/runnertest` |
| `kube/rbac` | `charset`, `kube`, `runner` | `runner/runnertest` |
| `kube/nsgate` | `confirm`, `kube`, `kube/rbac`, `runner` | `runner/runnertest` |

## Settled at drafting (build notes, no owner decision)

1. The table is a new section, "Packages and imports", in docs/developer.md, after "Package
   layout and build order". Its header is exactly `Package`, `Imports`, `Tests also import`.
2. One row per directory that holds a `.go` file. The module root is `root`, as in the test
   catalogue. A name is in backticks; an empty list is the word `none`; a list is sorted and
   comma-separated.
3. Rows run leaf first: a package comes after everything it imports. The order is for the
   reader and is not gated; the compiler already refuses a cycle.
4. Under the table, the rules the graph keeps today, as prose:
   - nothing outside the standard library is imported;
   - an artifact package (`containerart/...`) imports no package that executes (`runner`, the
     clients); the links run the other way only: the clients import `containerart/workload`,
     and `kube` also imports `containerart/kubernetes`;
   - a test-support package (`artifacttest`, `noticetest`, `runnertest`, `cataloguetest`) is
     imported by tests only, and `goldentest` by nothing in the module;
   - an `internal/...` package is out of a tool's reach.
5. The gate is `TestThePackageTableMatchesTheImports` in a new root file `imports_test.go`.
   It is test code only: no new package, nothing a tool can import.
6. What it reads is what `cataloguetest` walks: not `testdata`, not `vendor`, not a directory
   whose name starts with `.` or `_`, not a nested module. Every `.go` file is read whatever
   its build constraint, with `go/parser` in imports-only mode.
7. It compares the table with the code and reports every difference at once, each saying
   what to write: a package with no row, a row for no package, a row named twice, an
   `Imports` or a `Tests also import` cell that differs (both lists shown), and a missing
   table.
8. It does not check the prose rules of point 4 or the row order.
9. The gate has no test of its own. At the gate run a row is changed by hand, the test is
   seen to fail with the right message, and the row is put back; "Y as built" records it.

## Y docs, in the same step

- docs/developer.md: the section and its rules; one line under "Adding a package" that a new
  package gets a row.
- README.md: rows for `containerart/workload` and `containerart/writer`.
- docs/test.md: the new test's row and the counts (132 test files, 1100 test functions).
- Plan T's "Packages and imports" and the container description's section 2: one line each,
  "superseded by docs/developer.md, Packages and imports (2026-12-11)". Neither is rewritten.
- The road table: piece 7 built.

## What was proposed and where it ended up

| Proposed | Outcome |
| --- | --- |
| atomic write (`outfile`) | built as `atomicfile` |
| YAML writer (`yamlw`) | built as `containerart/writer` |
| Kubernetes documents (`kube/manifest`) | built as `containerart/kubernetes` |
| label vocabulary, shared leaf types, network and restart words | built in `containerart/workload` |
| name grammars | built in `containerart/workload` and in each client |
| neutral charset | built as `charset` |
| terminal helpers | built as `internal/terminal` |
| the clients' shared run logic | built as `internal/clientcore` |
| a reader for the lib annotation | built as `internal/libver` |
| posture constants (`containerart/internal`) | built as `internal/posture` |
| the golden diff | built as `goldentest` |
| the catalogue gate | built as `cataloguetest` |
| Kubernetes posture checks | built in `containerart/artifacttest` |
| the quadlet deploy digest | built as `quadlet.File.Digest` |
| a `platform` vocabulary package | decided against (N21, 2026-11-18) |
| a step-order pipeline (gdu 3) | decided against (2026-11-15) |
| the output hook and its recording hook | decided against (ruling 1) |
| the `output` package | road piece 8 |
| the example tool as a nested module | road piece 14 |

## Accepted and not built: the inventory and where each is decided

Found at this piece's design check (nine items) and by a sweep of the whole record on
2026-12-11: the surface review's S, C, Q, K and N1 to N75 entries and its closing bullets,
docs/todo.md items 1 to 20, docs/review/2026-11-13-decisions.md, the design note of 2026-11-15
and the 23 findings still open in docs/review/findings.json. Eight Sonnet agents read; each
"not built" line below was then checked against the code by grep. The E entries (env-file
keys) were not swept: they are the tools' own files and road piece 9 holds them.

Every line was accepted by the owner (2026-11-18 with every remaining N recommendation, or on
the date given), is not in the code, and was named in no road piece. The owner's instruction
of 2026-12-11 gives each a home by one rule:

- **7a, its own small plan:** `tilde`, which both tools need at adoption.
- **8, the sweep of both tools:** what the module would gain: a new name, a changed behaviour,
  test support. Each is checked against both tools there (v1 holds only what A and B need)
  and ruled: build before v1, after v1, or drop.
- **10, the edit lists:** lines that change only a document.
- **11, the adoption plan:** whatever removes, renames, moves or hides an existing name, or
  changes a signature or a message, because the old form stays until the tools switch and
  the plan lists each call site.
- **15a, new:** the dev scripts and CI.

### Home 7a: its own plan

| Item | Accepted | Today |
| --- | --- | --- |
| gdu 2 | a `tilde` package for the leading-`~` expansion, the home directory an argument; A stops expanding `${VAR}` | nothing; docs/developer.md still says expansion stays in each tool; B has `expandTilde` and `expandTildeToken` (3 call sites) |

### Home 8: what the module would gain

| Item | Accepted | Today |
| --- | --- | --- |
| N72 | a matcher script and a recording writer in `runnertest`; a kube test package with the `can-i` default; `watchtest` | none of them; A has 11 hand-written fake runners and B has 9 |
| closing bullet | `runnertest.FailOn` matches whole tokens | it matches a token that contains the text |
| N73 | `AssertASCII` moves to the test-support package, with a bytes form | still in `noticetest`; A calls it twice, B never; M repeats the loop by hand in three tests |
| N74 (rest) | `noticetest.describe` reports through the one diff | it keeps its own wording; `paritydoc` keeps its own by the ruling of 2026-12-10 |
| N75 | a drift-check helper (path, rendered bytes, the update switch as a parameter) | nothing; B registers `-update` in 6 test packages, A has 3 flags |
| N20 | `Prompter.Choose(heading, choices)`, a numbered menu, and a guide line on why `ReadLine` stays | no `Choose` |
| N22 | `abbrev.Resolve(word)` with the one error text `invalid <kind> "<word>": expected <list>` | no `Resolve` |
| N63 | one `notice` function returns the version line plus the short notice; a parity row (home 10) | no such function |
| N64 | `notice.Must(name, kind, covers)` | no `Must` |
| N1 | M marks exit 2 on `execguard` refusals and `envref` errors; two doc sentences rewritten | neither package imports `exitcode`; the sentences stand |
| N7 (part) | one masked display method on `Cmd`, used by `Echo`, `Call.String` and `Announce` | `Cmd` has `Check` only; the masked form exists as `Result.String` |
| N12 (rest) | `runner`'s private printable test and `quadlet.Escape`'s control test use `charset` | both private copies remain (runner/echo.go, containerart/quadlet/quadlet.go) |
| closing bullet | `Unit.Filename` and the `.service` name come from the unit renderer | no `Filename` |
| closing bullet | `LoopFrames` hands the refresh a writer that serialises | no lock in `watch` |
| closing bullet | the quadlet key release table moves into `quadlet`, read by `artifacttest` | `quadletKeySince` is in `artifacttest`; docs/developer.md says to add keys there |
| closing bullet | `CheckComposePosture` counts once per service | it counts once per file (one service per file today) |

### Home 10: document lines

| Item | Accepted | Today |
| --- | --- | --- |
| N5 (part) | `Result.Argv[0]` is documented as the name as built | the doc says "as they ran" |
| S1 (part) | each deny list written into the docs with the reason for every key, and reviewed on every engine release | the lists and their version tests are in `internal/posture`; no doc page lists the keys; unclear whether the code was meant to be the list |
| parity rows | N8, N43, N63, gdu 1, 3, 6, 9, 10, 11, 12, 14 and 19 each change or add a row; rule 13 gains the usage-error sentence (plan X) | none written; road piece 10 already names the parity list as not designed |
| parity rule 5 | says both tools remove stale secrets with `podman secret rm --ignore` | B does not; reworded or made true with gdu 16 (home 11) |
| comment | paritydoc_test.go still says the test pins the body's length | a stale comment since CR-0014 |

### Home 11: the adoption plan

| Item | Accepted | Today |
| --- | --- | --- |
| N18 | `confirm.Gate` is rewritten and `Options.NoPromptFlag` goes | not done; T9 built `AskName` and `nsgate.Decide`; `Gate` has 3 callers in A and 5 in B, and each tool builds one question by hand from `Ask` |
| N19 | `NotTerminalError` and `Unanswered()` become two plain error values | not done |
| closing bullets, CR-0001 | `confirm.Line`, `Yes`, `YesNo` and `StdinIsTerminal` go private; an unknown `Form` is strict; `confirm.IsNotTerminal` is removed | all exported; an unknown `Form` is lenient |
| N36 | `artifacttest.HostNetwork` goes; `AssertNetwork` is added | `HostNetwork` stays; no `AssertNetwork` |
| N37 | `artifacttest` moves to the module's top level; one `AssertLabels` for all three platforms | not moved; the Kubernetes checks were built in place (plan R5); no ownership check for compose or quadlet |
| N35 | the `Check*` twins of `artifacttest` and `noticetest` go private, every `Assert*` stays | all exported, and later approved plans added more (`CheckKubernetesPosture`, `CheckKubernetesOwnership`, `cataloguetest.Check`): drop N35 or apply it to all |
| N23, N24, closing bullet | `watch.CheckInterval`, `watch.Sleep` and `Options.Now` go private; the loop's refusal of a bad `Every` is a usage error | all exported; the refusal is a plain error (plan X did not take these up) |
| N66, N67, N68 | the zero `noticetest.Options` is strict; the default `CheckDocs` always includes README.md; `AssertDocs(t, root, n, o)` | `Strict bool` (zero is weak); "no docs matched" comes before the README; `AssertDocs(t, n, root, o)` |
| N69, N70, CR-0001 | `notice.Width` and `paritydoc.Title` go private; `paritydoc.Check` leaves the path out of its messages; `paritydoc.Body` and `Compose` are removed | all exported; every message names docs/parity.md |
| closing bullet | `execguard` messages stop saying "this tool" and "the env file"; `envref`'s nil-lookup message stops saying "run a command that deploys" | the old wording stands |
| ruling 9, N25 | `quadlet.Secret` stops being a function; the compose and quadlet line helpers go private | exported; the R3 plan says "until the last adoption step", and no road row named them |
| plan T's M table | the old forms that stay "until adoption" and that road row 11 did not name: M11, M18, M19, M23, M24, with N2 (`runner.Combined`, `Split`, `Output`), N26, N32, N33 and the free `kube.MissingNamespace` | all still there |
| gdu 16, 18 | stale podman secrets and Kubernetes leftovers are found by ownership labels | no helper; the finding half is overridden by the names-only ruling of 2026-12-09 and has no replacement on record; the deleting half exists by name (`podman.Client.RemoveSecrets`, `kube.Client.DeleteNamed`). Its own question in the adoption plan, with the fate of `podman.Client.SecretLabels` (built, no caller) |

### Home 15a: the dev scripts and CI

| Item | Accepted | Today |
| --- | --- | --- |
| CR-0016 | the scripts add `-race` when gcc is on PATH and log the mode; `cov` races too | race is opt-in (`DEV_RACE=1`) |
| CR-0017 | CI runs `all cov scan`; `test` skips when `cov` is queued; the GOTOOLCHAIN export leaves the scripts | CI runs `all scan`; the export is in both scripts |
| CR-0018 | `cov` prints the previous total before it truncates the log and warns on a drop | the previous total is never read |
| CR-0019 | the four differences between `dev.sh` and `dev.ps1` are fixed | at least the timestamp is still formatted in the host's culture; the rest was not re-read line by line |
| CR-0020 | `pin` refuses a tool whose `go.mod` or `docs/parity.md` holds other changes | no such check |
| gdu 15 | `--local`, `GOWORK=off` by default, the `go.work` toolchain check, docs/consuming.md rewritten | none of it; decided 2026-11-14 to follow the tag |

### Not for v1 as things stand (recorded so the list is whole)

- K6: typed documents for eleven more Kubernetes kinds wait for their own steps (R5, answer
  B, 2026-12-05). Under the ruling of 2026-12-09 they follow v1 unless a tool needs one.
- S1: the `pod-security.kubernetes.io/` label prefix on a Namespace is added when a step gives
  a Namespace tool labels (R5 plan).
- `kube.Client.WhoAmI` waits until after v1 (ruled 2026-12-10).

### Checked and found in order

The sweep found nothing unowned among S2 to S13, C1 to C12, Q1 to Q11, K1 to K5, K7 to K18,
N3, N4, N6, N9 to N11, N13 to N17, N21, N26 to N34 (their built parts), N38 to N62, N65 and
N71: each is built, built another way under a later ruling, dropped by a ruling, or already
named by road rows 10, 11 or 13.

Plan X and N74: N74 accepted a diff over byte slices, called by `paritydoc` and
`noticetest.describe`. Plan X built `Diff(got, want string)` without N74 in front of it. The
owner ruled on 2026-12-10 that `paritydoc` keeps its own message, which stands, and on
2026-12-11 that `Diff` stays on strings, so the bytes of N74 are replaced and a caller writes
strings. Plan X also missed N23 and N24 (home 11 above).

## Y verification

`./scripts/dev.sh all scan`, `DEV_RACE=1 ./scripts/dev.sh test` and `./scripts/dev.sh cov`
against the 99.9% floor, and the hand check of point 9.

## Y as built (2026-12-11)

Built by a Sonnet agent, reviewed here.

- `imports_test.go` (root, test only, standard library only):
  `TestThePackageTableMatchesTheImports`, with the walk (`readModuleImports`) and the pure
  compare (`comparePackageTable`).
- docs/developer.md: the section "Packages and imports" (35 rows), build-order row Y, and
  step 5 of "Adding a package".
- README.md: rows for `containerart/workload` and `containerart/writer`.
- docs/test.md: the test's row; 132 test files, 1100 test functions.
- Plan T and the container description: one "superseded" line each; road row 7 built.

Corrected at review: the plan said 34 packages, and the table has 35 with the root; the
second prose rule said `kube` importing `containerart/kubernetes` was the one link from a
client to an artifact package, and three clients import `containerart/workload` as well.

Gates, run in this session under the owner's exception:

- First run, on the pinned toolchain go1.27.3: build, vet and test OK, cov 99.9%, the race run
  OK. **scan failed** on a finding that is not in this change: GO-2026-7038 in
  `encoding/json`, fixed in go1.27.5 (the scanner's database moved since 2026-12-10).
- The owner then said "Up go first and rerun test". go.mod's `toolchain` line went from
  go1.27.3 to go1.27.5, the newest 1.27 patch, as its own change beside this plan.
- Second run, on go1.27.5: `./scripts/dev.sh all scan` OK ("No vulnerabilities found"),
  `./scripts/dev.sh cov` 99.9% (the floor; the same seven older functions below 100%),
  `DEV_RACE=1 ./scripts/dev.sh test` OK.
- The hand check of point 9: with one cell shortened, one row removed, one row doubled, one
  row invented and one cell unsorted, the test failed with five findings, each naming the
  line and what to write; the table was restored and the test passed.


## After Y (2026-12-11): `CheckHostPath` moved to `charset`

N14 is listed above as built another way under a later ruling: plan T built `CheckHostPath`
in `execguard`, where N14 had said `execguard` does not take it. The owner asked on
2026-12-11 where it should sit and for the move at once ("for question 2, where should it
sit? fix it now"). The session's pick was `charset`, beside `CheckValue`.

- Moved: the function and its two tests (`charset/hostpath_test.go`). No message changed.
- `containercli` and `kube` call `charset.CheckHostPath` and no longer import `execguard`;
  the package table says so.
- Its comment said it runs "before any expansion"; it now says after the `~` step and before
  a relative path is rebased.
- No tool called it, so nothing changes for A or B.
- Gates on go1.27.5: build, vet, test, scan, the race test and cov passed; the total is
  99.9% and the function is covered in full.
- For road piece 11: once the command guard goes (E24) and the character names are read
  from `charset`, `execguard` holds nothing. Its removal is put to the owner there.
