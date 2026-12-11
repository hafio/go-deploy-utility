# Plan AA: the sweep of both tools and the accepted additions

Road piece 8 of "Road to the breaking tag"
([plan T](2026-12-06-plan-t-clients.md)). Drafted 2026-12-11. The owner ruled on all four
questions the same day ("Owner's answers" below). Nothing here is built: each build that
follows has its own plan and approval.

It does three things:

1. The sweep of both tools for parallel code that the module does not supply (surface review,
   item 10).
2. The decision on the `output` package.
3. A ruling on every accepted addition that no plan built
   ([plan Y](2026-12-10-plan-package-table.md), "Accepted and not built", home 8): before
   v1.0.0, after it, or dropped.

## Owner's answers (2026-12-11)

1. **The `output` package** (verbatim): "lift but i also want to streamline the out to make it
   neater. both should display". My reading: the package moves into the module, its format is
   tidied first, and both tools print through it, so both read the same. This replaces my
   recommendation (leave it in B). The look, and what A does with a child's output, are put to
   the owner in the package's own plan.
2. **The six items before v1:** "All six (Recommended)".
3. **Test support:** "Before v1". This replaces my recommendation (after v1). It covers N72
   (the matcher script, the recording writer, the kube test package with the `can-i` default,
   `watchtest`), the three `Fake` parts found at this check, N75 and the bytes form of the
   ASCII check.
4. **The eight drops:** "Drop all eight (Recommended)".

What follows from them is under "After the rulings" at the end. The sections between are the
note as the owner read it.

## How it was read

Three Sonnet agents read the tools and the module, read-only: A (solmq-conn-util) on the
branch `adopt/go-deploy-utility` through git, B (solace-util) from its `main` working tree.
Their key claims were then checked against the code by grep in this session. No gate was run
for this note, and neither tool was changed.

Both tools already import the module's shipped packages (B pins v0.1.3). Neither imports
`atomicfile`, `goldentest`, `cataloguetest` or `tilde` yet, and neither renders through
`quadlet.Unit`, `compose.File` or the Kubernetes documents.

## The sorting rule proposed

The ruling of 2026-12-09 stands: before v1.0.0 the module holds only what A and B need. Each
tool adopts once. From those two facts:

- **Before v1:** both tools would call it and an operator sees the result. It rides the one
  adoption round, so the tools come out aligned.
- **Before v1, because later is a break:** it changes what an existing exported name does.
- **After v1:** it is test support, or only one tool would call it. It is additive, so it
  costs nothing to add later, and a tool can take it in any later commit.
- **Dropped:** no tool would call it, or a later ruling overtook it.

One more reason to hold test support back: the tools' own test fakes are what shows that
adoption changed nothing. Rewriting them in the same round removes that proof.

## Part 1: the sweep

Areas where both tools hold code for the same job. "In M" names what the module has today.

| Area | A | B | In M | Reading |
| --- | --- | --- | --- | --- |
| Output sink (step lines, tags, tables) | none; about 107 `fmt.Fprint` sites with word prefixes (`warning:`, `error:`, `ok:`, `wrote:`, `note:`, `next:`) | `internal/output`, 296 lines, standard library only, about 150 call sites | nothing | Part 2 |
| Aligned table and key/value block | `internal/statusreport` `Table` and `KV` (2-space gutter, `-` for an empty cell, `key: value`) | `output.Table`, `TaggedTable`, `KVBlock` (1-space gutter, no `-`, `key : value`) | nothing | Part 2; same rule, different details |
| Platform menu | `promptPlatformMenu`, main.go:1144 | platform.go:264 to 287; the list goes to raw stderr | `Prompter.ReadLine` | N20 below |
| Platform words and short forms | main.go:60 to 125 | config/platform.go:15 to 58 | `abbrev.Set` | stays in each tool (N21, accepted) |
| "Unknown word" errors | three wordings | two wordings; the platform one is already `invalid <kind> "<word>": expected <list>` | `abbrev.Expand`, `List` | N22 below |
| Version command | first line, then `notice.Short()` | first line only | `notice.Short` | N63 below |
| `generate` output (`-o`) | `emit`, main.go:1771: `os.WriteFile` in place, 0600, no overwrite check, no link check | `emitOrWrite`, helpers.go:136: link refused, overwrite asked, temporary file and rename, 0600, a `==> wrote` line | `atomicfile.Output`, `Check` | the write is plan W; the overwrite question goes to pieces 10 and 11 |
| Quadlet unit write | `runner.WriteFile`, 0644 | `writeArtifact`, 0600, skipped when unchanged | `atomicfile.Install` | adoption (plan W); the mode is todo item 10 |
| `examples` | writes five embedded files into a directory, 0644, skip unless `-f` | writes one named template, 0600, overwrite asked | `atomicfile.Install` | different jobs; only the write is shared |
| Env-file loading | lenient decode, `env.yaml` in the working directory | strict decode, base directory then `env/` | nothing (no YAML library) | decided: strict decoding is each tool's convention (env layout, 2026-11-17; A needs CR-0046) |
| Path rebase and host-path check | `absPath`; `safeHostPath` allows a leading `~` | `rebaseHostPaths`; `CheckHostPath` | `tilde.Expand`, `charset.CheckHostPath` | adoption (plan Z) |
| Secret references (`*Env` keys) | `checkCred`; kebab-case keys | `secretref.go`; camelCase keys | `envref.Ref` | in M; the key style is the env layout's |
| Ports, image reference, time zone, health durations, Kubernetes quantities | own grammars, narrower or wider | own grammars | `containerart/workload` checks | settled by renderer adoption (piece 11) |
| Allowed-binary lists | `AllowedCommands` | `execBinaries` (also `docker-compose`, `nerdctl`) | `execguard.Rules` | goes with E24 |
| Namespace removal | namespace.go:60 to 163 | ops_k8s.go:790, k8s/namespace.go | `nsgate`, `rbac`, `confirm.AskName` | orchestration stays in the tools; adoption of T9 |
| Doc drift tests (`-update`) | 5 rewrite loops, 3 flags, CRLF folded | 7 loops, 6 flags, byte-exact | `goldentest.Diff` | N75 below |
| Age text in status | `statusreport.Age` | `k8s/inspect.go` `age` | nothing | different on purpose (bands, zero value); stays |
| Duration flag round trip | `sinceFlag`, `watchFlag` | `CanonicalDuration`, `watchInterval` | `watch` bounds | a few lines each; stays |

One tool only, so not parallel: A's Maven download, key-store builder, completion renderer and
flag model; B's broker package (with its own `Transport` seam and five fakes), `convert`, the
cobra tree and `vulnjudge`.

Nothing in the sweep is both sizeable and identical in the two tools. Apart from the output
sink, every shared job is either already in the module and waiting for adoption, or one of
the accepted items in Part 3.

## Part 2: the `output` package

The record: docs/developer.md says the package "waits until the output-model decision is
made, because only B uses it until then". The parity body's one open row is Output: A buffers
and prints one `ok:` or `error:` line at the end, B streams.

Facts:

- B's package imports `fmt`, `io` and `strings` only. It reads no flag, no config and no
  terminal, and holds one exported variable (`TagWidth`). It could be lifted unchanged.
- Its shapes (`==> step`, `[ OK ]`, `[WARN]`, `[FAIL]`, `[INFO]`, `[SKIP]`, the section rule)
  are promised in B's README and help text, and 61 test lines assert them.
- A has no sink. Taking B's would change the text at about 107 print sites and at least 33
  asserting test lines, and would move A's status table to B's gutter and empty-cell rules.
- Since ruling 1 (2026-11-18) a client writes to two writers the tool hands in, so the module
  needs no sink of its own, and each tool keeps its output model through adoption.

Choices:

- **A (recommended): the package stays in B until after v1.** Only B uses it, which is the
  rule of 2026-12-09. It is additive, so lifting it later breaks nothing. The Output row stays
  open in the parity body.
- **B: lift it now, unchanged; only B imports it.** No risk, and a third tool finds it in the
  module. It puts a package in v1 that one tool uses.
- **C: lift it now and A takes B's style at adoption.** The tools read the same. Every message
  of A changes, in the same round that changes its renderers, clients and env file.

## Part 3: the accepted items

"A" and "B" say what each tool has today and would change. The last column is the proposed
ruling under the sorting rule.

### Proposed: build before v1

| Item | Accepted | A | B | Why now |
| --- | --- | --- | --- | --- |
| N20 | `Prompter.Choose(heading, choices)`, a numbered menu | one menu, through the prompter; heading "multiple platforms are configured in env.yaml; choose one:" and prompt `> ` | one menu; the list bypasses the prompter; heading "This env file describes more than one platform:" and prompt "Which platform? [1-2] " | both call it; the operator sees one menu. The review said the menus were the same; only the `  N) name` lines are. Each tool keeps its `--platform` hint by wrapping the error |
| N22 | `abbrev.Resolve(word)` with `invalid <kind> "<word>": expected <list>` | `--platform %q must be %s` and `unknown target %q (want %s)`; tests pin substrings only | platform already reads exactly so; the node-role text differs | both call it; A's platform and target errors are reworded, B's platform error stays byte for byte |
| N63 | one `notice` function: the version line plus the short notice | prints both today; `TestVersionOutputShape` pins the whole output | prints the line only, so its binary carries no support statement | both call it; A's output stays byte for byte, B gains the two notice lines. The parity row is home 10 |
| N64 | `notice.Must(name, kind, covers)` | one wrapper, in production code | two wrappers, in tests | both call it; a few lines |
| closing bullet | `LoopFrames` hands the refresh a writer that serialises | one writing goroutine; no change | its own `lockedWriter`, because a command's two streams are copied by two goroutines | both call `LoopFrames`; the module's own clients create the two writers, so the guard belongs with the loop. About ten lines |
| closing bullet | `runnertest.FailOn` matches whole tokens | no caller | no caller; its own `failOn` has 31 sites | it changes what a shipped name matches (`start` matches `restart` today); after the tag that is a silent change |

### Proposed: after v1 (test support, additive)

| Item | Accepted | A | B |
| --- | --- | --- | --- |
| N72 | a matcher script in `runnertest` | 10 fake runners, about 300 uses; none calls `runner.CheckRun` | 8 fake runners, about 350 uses; none calls `runner.CheckRun`; `runnertest.Fake` used in 2 files |
| N72 | a recording writer | no custom test writer; buffers and pipes | the same |
| N72 | a kube test package with the `can-i` default | the default is coded in 2 fakes (one also answers `get namespace`) | coded in 3 fakes, with per-verb and per-resource answers |
| N72 | `watchtest`, the fake sleep | one 10-line helper, 5 uses | one 10-line helper, 5 uses; it stops another way |
| N75 | a drift-check helper (path, bytes, the update switch as a parameter) | 5 loops, 3 flags, CRLF folded | 7 loops, 6 flags, byte-exact; the helper must pick one CRLF rule |
| N73 (part) | a `[]byte` form of the ASCII check that allows a newline | two hand loops with a weaker rule (high bytes only) | no ASCII check |

The fakes all implement `runner.Runner`, so they keep working through adoption unchanged.

### Proposed: dropped

| Item | Accepted | Why dropped |
| --- | --- | --- |
| N1 | M marks exit 2 on `execguard` refusals and `envref` errors | E24 removes the tools' calls to `execguard.Check` and `Approve`. A client constructor returns a plain error by the T1 decision ("a tool decides what exit it earns"). An `envref` error already reaches exit 2 in both tools (B marks once at load, A reports it as a validation issue). Nothing is left for the mark to do |
| N7 (part) | one masked display method on `Cmd`; `Announce` takes the `Cmd` | only B has a command trail, at one site; A has none. The change alters the signature of `Exec.Announce`. The three display forms inside M can be made one later with no change to any exported name. (`runner.Quote` is already a wrapper around `DisplayQuote` and goes at the last adoption step) |
| N12 (rest) | `runner`'s private printable test and `quadlet.Escape`'s control test use `charset` | the definitions differ on purpose. `printable` also refuses non-ASCII spaces, private-use and unassigned runes, so a swap would stop escaping them in an echoed command. `Escape` works on bytes and `charset.IsControl` on runes. No tool is affected either way |
| N73 (part) | `AssertASCII` moves out of `noticetest` | a move breaks A's two calls and gives B nothing. It stays where A calls it |
| N74 (rest) | `noticetest.describe` reports through the one diff | only one of its five messages is a line difference, and that one names the notice line and the fix. `paritydoc` keeps its own message by the ruling of 2026-12-10; this is the same case. No tool asserts the wording |
| closing bullet | the quadlet key release table moves into `quadlet`; one release parser in `podman` | neither tool reads the table. The move adds an exported name to `quadlet` for a test package to read |
| closing bullet | `CheckComposePosture` counts once per service | `compose.File` holds one service, and both tools write one service per file. Nothing can render two |
| closing bullet | the podman secret store name (container name, dash, suffix) is derived once in M | one string join in each tool, and the result is held to `workload.CheckSecretName` either way |

### Found built

| Item | Accepted | Where |
| --- | --- | --- |
| closing bullet | `Unit.Filename` and the `.service` name come from the unit renderer | `quadlet.Unit.Render` returns `File{Name, Service}` since R4 (unit.go:119 to 122). Plan Y's inventory searched for the word `Filename`. A's `PodmanServiceName` and B's twelve hand-built names go when the tools render through `Unit` (piece 11) |

### Found at this check: parts the inventory missed

Plan Y's inventory listed one part of the `runnertest` closing bullet (`FailOn`) and one part
of two others. The same bullets also accepted:

| Part | Today | Proposed |
| --- | --- | --- |
| a `Fake` script sees the context | `Script func(n int, c Call) Reply` has no context; A's `streamRunner` (33 uses) needs one | after v1, with N72, as a second field so nothing breaks |
| the `Script` type gets a name | an unnamed function type | after v1, with N72 |
| a strict mode for an unscripted `Attach` | none | after v1, with N72 |
| one podman release parser in `podman` serves the key floor | two parsers: `podman.SupportsReplace` and `artifacttest.parseRelease` | dropped with the key-table move above |
| the podman secret store name derived once in M | not built (T4 note, point 2) | dropped, above |

`Reply.Code` applying to `Run`, the other part of that bullet, is built.

## Questions for the owner

1. The `output` package: A, B or C in Part 2.
2. The six items under "build before v1": all six, only the four a tool calls (`Choose`,
   `Resolve`, the version block, `Must`), only the two fixes inside the module (the
   `LoopFrames` writer, `FailOn`), or none.
3. Test support (N72 with the three `Fake` parts, N75, the bytes form of the ASCII check):
   after v1, before v1 so the adoption round can delete the tools' fakes and loops, or
   dropped.
4. The eight items under "dropped": drop them all, or keep them listed for after v1.

## For road pieces 10 and 11 (found by the sweep, not decided here)

- Both tools write a `generate -o` file with mode 0600 today. `atomicfile.Output` leaves the
  mode to the umask (plan W), so the mode changes in both at adoption.
- A's `-o` overwrites without asking and follows a link; B asks and refuses a link.
  `atomicfile.Output` refuses the link in both; whether A also asks is a parity question.
- A writes its example files, placeholder credentials included, with 0644; B with 0600.
- A's `vt_windows.go` and `ignoreInterruptWhileAttached` look redundant once A calls the
  module's `Attach`; to be checked at adoption.
- `containerart/workload` and `runner` still call `execguard.IsControl` and `IsInvisible`
  through the pass-through names; they move to `charset` before `execguard` is removed.
- A's two hand-written ASCII loops allow a tab and DEL, which `AssertASCII` refuses.

## After the rulings

Dropped (2026-12-11), with the reasons in the table above: N1, the `Announce` part of N7, the
rest of N12, the move of `AssertASCII` (N73), the rest of N74, the quadlet key table move with
its one release parser, the per-service posture count, and the podman secret store-name
helper. `AssertASCII` stays in `noticetest`.

To build before v1, each under its own plan:

- **The six items:** `Prompter.Choose`, `abbrev.Resolve`, the version block, `notice.Must`,
  the serialising frame writer of `LoopFrames`, and `FailOn` on whole tokens.
- **Test support:** the `runnertest` matcher script, recording writer, named `Script` type,
  a script that sees the context and the strict mode for an unscripted `Attach`; a kube test
  package with the `can-i` default; `watchtest`; the drift-check helper; the bytes form of the
  ASCII check.
- **The `output` package:** lifted, tidied, and used by both tools. The parity body's Output
  row closes with it (home 10), and A's switch is a line of the adoption plan (home 11).

Adoption lines these add for road piece 11: both tools call `Choose`, `Resolve`, the version
block and `Must`; B deletes `lockedWriter`; the tools' fake runners, their `can-i` defaults,
fake sleeps and rewrite loops move to the new test support; A's and B's printing moves to
`output`.

## Not in this plan

No code. No change to A or B. The N21 vocabulary, the env-file keys, the renderer and client
adoption, and every removal or rename (home 11) are outside it.
