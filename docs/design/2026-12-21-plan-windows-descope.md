# Plan AM: remove Windows support from M, A and B

> [!IMPORTANT]
> **Supported by Solace Professional Services only.** `go-deploy-utility` was
> created by Solace Professional Services, who support it. For help with this
> module, contact your Solace Professional Services representative.

Status: approved 2026-12-21. The owner's answer: "yes.", read as the recommended answers
(Q1 A, Q2 A, Q3 A, Q4 B, Q5 B, Q6 A). The owner committed the v1.0.0 `require` line in A
(67ea1d3) and B (e854d74) on its own.

Drafted 2026-12-21, before the v1.0.0 tag. M is this module (`main`), A is solmq-conn-util
(`solace-ibmmq-connector-helper`) and B is solace-util (`solace-cnt-scripts`); A and B are on
`adopt/go-deploy-utility`. Executor: Sonnet agents build, the session directs them, reviews
each diff and runs the gates; the owner makes one commit per repo. Gates stay Linux-only here
(Windows runners go away with this plan).

## Context

M, A and B were written to run on Windows as well as Linux and macOS. The v1.0.0 tag is the
last cheap moment to stop promising Windows: after the tag every Windows branch is public API
behaviour. This plan removes the promise, the code that serves it and the tests and docs that
state it. Nothing here is built until the owner approves; the owner runs `gh variable set`.

## The owner's decisions (2026-12-21, settled)

1. Windows support, "Full descope (Recommended)": dev.ps1 (M, A, B), dev-all.ps1 (M), the
   windows-2025 leg of each ci.yml, the Windows release binaries, Windows-only code and its
   tests, Windows rows in docs and docs/smoke.md. Supported hosts are Linux and macOS (darwin
   stays).
2. "The workflows must be copies of the init-devops templates, and the dev-script contract
   requires a mirrored dev.ps1. How should the three repos go Linux-only?" Answer: "Edit the
   copies". Each repo's developer doc records the deviation from the template. The init-devops
   skill and the global `~/.claude/CLAUDE.md` are not changed.
3. "A and B both offer PowerShell completion ... pwsh also runs on Linux and macOS. Keep it?"
   Answer: "Remove it". Completion covers bash, zsh and fish.

## Rules this plan applies to every hit

- Windows-only: remove (code, tests, build tags, docs).
- Protective on every host: keep. A colon in a bind path is compose `-v a:b` grammar on any OS;
  CRLF tolerance (editors, `core.autocrlf` on macOS too, engine output) is a property of input,
  not of a host; a backslash is a quoting character in quadlet and compose.
- Unrelated: keep (Kubernetes node OS labels, darwin targets, `runtime.GOOS` that separates
  Linux from macOS).
- Reword a comment or error text only where it names Windows as the reason. Docs say only what
  is true now: "Supported hosts: Linux and macOS." No "no longer", "removed", "was", "dropped".
- `docs/handoff/`, `docs/design/`, `docs/review/` and `graphify-out/` are skipped. A line in
  `docs/consuming.md` "What each version adds" (v0.1.1, tests that hold on Windows) records a
  tag that exists; it stays.

Greps run on current-state tracked files of each repo: windows, GOOS, `_windows.go`,
`!windows`, `_other.go`, ps1, PowerShell, pwsh, `\\`, `C:`, drive letter, NUL, cmd.exe, CRLF,
runtime.GOOS, `.exe`. Roughly 1,070 raw lines matched in the three repos; most are `\r\n`
tolerance in tests, NUL bytes and the `Exec` family, listed below as grouped rows.

## Inventory: M (go-deploy-utility)

Action key: R remove, K keep, W reword (text only), U unrelated keep. Test rows say "rows" when
a table row goes and the function stays.

### M, code

| Where | What | Class | Action |
| --- | --- | --- | --- |
| internal/terminal/console_windows.go (whole file) | IsTerminal, EnableVT by GetConsoleMode | R | delete |
| internal/terminal/console_other.go:1-9 | `!windows` EnableVT, always true | R twin | see Q1, Q3 |
| internal/terminal/isterm_other.go:1,7 | tag `!linux && !windows`, comment | K | tag `!linux`; W comment ("Off Linux") |
| internal/terminal/terminal.go:3 | package doc "switch a Windows console" | W | per Q1 |
| internal/terminal/interrupt.go:15-17,28-30 | CTRL_C_EVENT paragraph, "both platforms" | W | code stays (no tag); trim comment |
| watch/watch.go:235-246 | CanRedraw, enableVT comments name Windows console | W | code per Q1 |
| atomicfile/atomicfile.go:31-34 | package doc "Windows: the rename is tried once" | R | delete paragraph |
| atomicfile/atomicfile.go:102-103,121 | `goos` field, `runtime.GOOS` | R | delete field and import |
| atomicfile/atomicfile.go:260-263 | hint "may be open in another program" | R | delete branch |
| filetest/filetest.go:38,41-43,56 | AssertMode skip, UmaskMode doc | R | delete branch, W docs |
| charset/charset.go:25-27 | "a Windows path cannot appear in any token" | W | per Q2 |
| charset/charset.go:34-36 | embedded tilde = 8.3 short name | W | tilde rule stays (a `~` inside a POSIX name is legal); drop the 8.3 reason |
| charset/charset.go:43 | "a Windows-only check would let" | W | `./kubectl` reason stays; drop "Windows-only" |
| charset/charset.go:115 | CheckHostPath admits backslash "a Windows path is a path" | R | Q2: refuse backslash |
| tilde/tilde.go:9-10,32 | `~\x` form, backslashes of the home turned to `/` | R | Q2 |
| containerart/workload/names.go:139-141,159-174 | `hasDriveRoot`, compose drive-root mount source, messages | R | Q2: delete function and branch |
| containerart/workload/names.go:38 | `quadletUnsafe` holds backslash | K | quadlet escape character, any host |
| internal/clientcore/program.go:15-18,59-62,88-96 | drive and UNC program paths, `.exe` strip, `\` split | R | Q2, Q5 |
| internal/clientcore/program.go Escalator list | `runas`, `gsudo` | R? | Q5 |
| containercli/client.go:30, kube/client.go:28, podman/client.go:17 | "(Windows ones too)" | W | drop clause |
| containercli/exec.go:125 | "filepath.IsAbs adds the drive and share paths of Windows" | W | drop clause |
| kube/pod.go:141,181 | colon in a local path, "(on Windows, give a relative path)" | K | refusal is kubectl grammar on any host; delete the parenthesis in both |
| containercli/containercli.go:65 | "on macOS or Windows, start the podman machine" | W | "on macOS" |
| runner/runner.go:210 | "Where an interrupt cannot be sent (Windows)" | W | code stays (Signal can fail anywhere); drop the name |
| exitcode/exitcode.go:140 | "unreachable on Windows (TerminateProcess ...)" | W | keep the reasoning for `code > 0`, drop Windows |
| rootless/rootless.go:39,49; rootless/host.go:84-87 | euid -1 guards, "(Windows)" | K | Q4: keep, W comments |
| notice/noticetest/noticetest.go:198 | "PowerShell 5.1" as a reason for ASCII | W | ASCII rule is house rule S2; reword |
| notice/notice.go:143 | `runtime.GOOS + "/" + runtime.GOARCH` in version line | U | keep |
| rootless/host.go:51-59 | `runtime.GOOS == "linux"` | U | keep (Linux vs macOS) |
| paritydoc/body.md:188 | rule 14 "(a Windows path with a space is taken)" | W | Q2; M-canonical, A and B carry it |
| paritydoc/body.md:455 | `runner.Exec` PATH resolution, current directory | K | check wording; not Windows-only |
| CRLF folds: containerart/artifacttest/artifacttest.go:245,429,511,629,676,771; goldentest/goldentest.go:107,115; paritydoc/paritydoc.go:33,36; notice/noticetest/noticetest.go:36,42; output/output.go:33,565-568; kube/nsgate/read.go:169; kube/secret.go:157; containerart/kubernetes/stream.go:13; kube/rbac/rbac.go:134 | line-end tolerance | K | keep; W only where a comment says "Windows checkout" |
| NUL byte guards: containercli/containercli.go:92-93, containercli/exec.go:18,67, kube/pod.go:46-66, containerart/quadlet/quadlet.go:34 | a NUL cannot sit in argv or a unit | U | keep |
| `Exec` family (runner.Exec, ExecStart, Exec in names) | not Windows | U | keep |
| examples/minitool/main.go:70-73,223 | `runner.Exec`, `a.execute` | U | keep |

### M, tests

| Where | What | Class | Action |
| --- | --- | --- | --- |
| internal/terminal/console_windows_test.go | TestEnableVTRestoresTheConsoleMode | R | delete file |
| watch/vt_windows_test.go | TestEnableVTOnAConsole | R | delete file |
| atomicfile/atomicfile_test.go:685-705 | TestWindowsHint | R | delete function |
| atomicfile/atomicfile_test.go:714-715 | skip on Windows in a concurrency test | R | delete the `if` and the unused import if any |
| atomicfile/unix_test.go:1 | `//go:build unix` | K | stays (symlink and mode rows; Linux and macOS are unix) |
| internal/terminal/terminal_test.go:41-45,65-76 | Windows null-device skip; `want := GOOS != "windows"` | R | delete skip; want is `true`; W comments |
| confirm/terminal_test.go:67-68 | skip on Windows | R | delete skip |
| filetest/filetest_test.go:80,99-108 | `GOOS != "windows"` branches | R | delete branches |
| runner/runner_test.go:792-794,810,965-969,1074,1122,1138-1139 | `.bat`, `.exe`, no-interrupt skip | R | delete the Windows branches; W comments |
| runner/runner_test.go:125 | "ModeNamedPipe on Windows and unix alike" | W | drop clause |
| podman/podman_test.go:151-156 | `abs` helper adds `C:` on Windows | R | `abs` returns the slash path |
| watch/watch_test.go:428,457-458 | null device on Windows | R | `want` is true |
| tilde/tilde_test.go:23-28,59-60,78,150-157 | backslash home, `C:\Users\...` rows, TestExpandNormalisesTheBackslashesOfTheHome | R | Q2: delete function and rows |
| charset/hostpath_test.go:10,22-24; charset/charset_test.go:85 | drive root, backslash rows, 8.3 row | R | Q2: backslash row becomes a refusal row; drive rows go; keep an embedded-tilde row with a POSIX path |
| containerart/workload/names_test.go:97-129; files_test.go:133-134 | drive-letter rows of TestCheckMountSource | R | Q2: drive rows become refusal rows |
| internal/clientcore/program_test.go:11-26,37-39,57-58 | drive, UNC, `.exe` rows | R | Q2, Q5 |
| containercli/client_test.go:202-209,222-223; containercli/find_test.go:166-170; kube/client_test.go:192; kube/find_test.go:209-221; podman/client_test.go:339-342 | Windows program paths | R | Q2: delete or turn into refusal rows; TestCLIRunsTheProgram keeps a POSIX path with a space |
| kube/pod_test.go:595 | `C:\x` local path in the colon refusal | K | row stays (colon refusal); W nothing |
| rootless/host_test.go:315-316 | `Linux != (GOOS == "linux")` | U | keep |
| rootless/rootless_test.go:25-26,147; rootless/host_test.go:167-169 | euid -1 rows | K | Q4 keep |
| cataloguetest/cataloguetest_test.go:301-305 | `//go:build windows` as a sample constraint | U | keep (tests the catalogue, not Windows) |
| containerart/compose/compose_test.go:18,53; quadlet/quadlet_test.go:20; writer/quote_test.go:39,66; writer/unit_test.go:42 | `-Dpath=C:\tmp` escaping rows | K | backslash escaping is grammar on any host; keep |
| CRLF rows in noticetest_test.go:73-80, paritydoc_test.go:41,77-80, goldentest_test.go (several), artifacttest_test.go, yamllayout_test.go, docs_test.go:139,322, imports_test.go:257, stream_test.go:45-48, custom_test.go:138, systemd/*, kube/secret_test.go, kube/rbac/*, output_test.go | CRLF tolerance | K | keep; W comments "Windows checkout" in noticetest_test.go:73, paritydoc_test.go:77 |
| notice/notice_test.go:132 | "PowerShell" as ASCII reason | W | reword |
| notice/notice_test.go:213 | `runtime.GOOS` in the expected line | U | keep |
| `Exec`, NUL and `\r\n` rows elsewhere | not Windows | U | keep |

### M, scripts, workflows, config

| Where | What | Class | Action |
| --- | --- | --- | --- |
| scripts/dev.ps1 (whole file, 5 hits and the rest) | mirror, `-o NUL`, gofmt.exe | R | delete |
| scripts/dev-all.ps1 (whole file) | mirror | R | delete |
| scripts/dev.sh:3,232 | "Keep dev.ps1 behaviourally identical", `$KnownTasks` note | W | delete the mirror sentences |
| scripts/dev-all.sh:6 | "dev-all.ps1 is its Windows mirror" | R | delete line |
| scripts/dev.sh build task | `-o /dev/null` | U | check only; no change expected |
| .github/workflows/ci.yml:8 | comment "and dev.ps1" | W | edit the copy |
| .github/workflows/ci.yml:24 | paths filter `scripts/dev.ps1` | R | delete line |
| .github/workflows/ci.yml:41,49 | windows-2025 comment, matrix `[ubuntu-24.04, windows-2025]` | R | matrix `[ubuntu-24.04]` and delete the comment |
| .github/workflows/ci.yml:63-69 | `runner.os != 'Windows'` step and the pwsh "Gates (Windows)" step | R | one step, no `if` |
| .github/workflows/tag.yml:8 | "ubuntu + windows" | R | "ubuntu" |
| .github/workflows/tag.yml:246 | GOOS/GOARCH in a comment about BUILD_TARGETS | U | keep |
| .gitattributes:3-6 | comment names Windows autocrlf | W | rule `eol=lf` stays; comment says a checkout that converts line ends |
| .gitignore | no Windows entry | U | none |
| README.md:61 | "`./scripts/dev.sh` or `./scripts/dev.ps1`" | R | "`./scripts/dev.sh`"; add "Supported hosts: Linux and macOS." |

### M, docs

| Where | What | Class | Action |
| --- | --- | --- | --- |
| docs/developer.md:200 (row T2) | terminal row names Windows | W | per Q1 |
| docs/developer.md:208 (row W) | atomicfile row, Windows hint | R | delete clause |
| docs/developer.md:289-294 | `GetConsoleMode` on Windows, `EnableVT` "off Windows" | R | per Q1 |
| docs/developer.md:523 | "22 names ... `.exe` stripped" | W | per Q5 |
| docs/developer.md:873 | CopyTo "tell a Windows caller to give a relative path" | R | delete clause |
| docs/developer.md:1097,1106,1126 | `$KnownTasks`, `dev-all.ps1 on Windows`, `function Task-` shape | R | delete the ps1 sentences |
| docs/developer.md (new paragraph) | none | add | "Supported hosts: Linux and macOS. The repo carries no dev.ps1 and no dev-all.ps1; ci.yml runs ubuntu-24.04 only. This differs from the init-devops templates, which carry a Windows leg and a dev.ps1 mirror; the workflows are edited copies." |
| docs/consuming.md:104,121,123,128 | release steps 4, 5, 7 name Windows runs | R | steps 4, 5, 7 lose the Windows clause |
| docs/consuming.md:69 | v0.1.1 "tests that hold on Windows" | K | records an existing tag |
| docs/consuming.md:90 | CheckSecretTargets reads CRLF | K | keep |
| docs/smoke.md:245-246 | T2 Windows Terminal and cmd.exe row | R | delete row |
| docs/smoke.md:248-251 | darwin vet row (keep), "with GOOS=windows go vet" parenthesis | W | keep the darwin row, drop the parenthesis |
| docs/smoke.md:294 | remote podman machine (macOS or Windows) | W | "(macOS)" |
| docs/smoke.md:439 | colon path "and `C:\x` on Windows" | W | drop clause |
| docs/smoke.md:489-490,503,506 | W atomicfile: Windows host sentence, two Windows rows | R | delete both rows and the sentence |
| docs/smoke.md:531 | AC output: "and in a PowerShell 5.1 console" | R | Linux terminal only |
| docs/smoke.md:687 and AL row text | "with dev-all.sh and with dev-all.ps1" | R | dev-all.sh only |
| docs/smoke.md "Left for the owner" style lines on `.ps1` gates | none other | U | none |
| docs/todo.md:500 | item "Behaviour on Windows, where a rename over an open file fails" | R | delete bullet |
| docs/todo.md:957 | "`dev-all.sh` and `dev-all.ps1` accept `--local`" | W | `dev-all.sh` only |
| docs/test.md:20 | "`./scripts/dev.ps1` takes the same tasks" | R | delete sentence |
| docs/test.md:26,83 | totals 161 files, 1306 functions | W | new totals (see Tests) |
| docs/test.md:95,1368-1380,1950-1969,2005 | console_windows_test.go and vt_windows_test.go sections and rows | R | delete sections; edit remaining terminal rows |
| docs/test.md:254,361,1041,1087,1321,1359,1534,1643,1693,1875,1957,1959 | rows naming Windows | R/W | delete or reword per the code row |
| docs/user-guide.md, docs/env-keys.md, docs/deny-lists.md, examples/minitool/** | no Windows text found | U | none |

## Inventory: A (solmq-conn-util)

### A, code and tests

| Where | What | Class | Action |
| --- | --- | --- | --- |
| cmd/solmq-conn-util/owner_other.go (whole file, `//go:build !unix`) | fileOwner reports no owner off Unix | R | delete; see Q3 for owner_unix.go |
| cmd/solmq-conn-util/completion.go:125,206-215,832-890 | powershell renderer, `psQuote`, `$verbAlias` | R | delete renderer and psQuote |
| cmd/solmq-conn-util/completion.go:446-447 | bash `complete ... solmq-conn-util.exe` | R | register only `solmq-conn-util` |
| cmd/solmq-conn-util/commands.go:212 | comment on psQuote and fish quoting | W | drop powershell |
| cmd/solmq-conn-util/commands.go:529,536 | `auto-complete <bash|zsh|fish|powershell>`, powershell example | R | three shells |
| cmd/solmq-conn-util/main.go:17,1792 | usage line, renderer map | R | three shells |
| cmd/solmq-conn-util/main.go:801; internal/gen/stores.go:377-441,471; internal/gen/gen.go:70-91,193,490 | `EnvVarMax(goos)`, 32767 Windows environment limit, `Resolver.GOOS` | R | one limit (131072 bytes); delete `GOOS` seam and the Windows UTF-16 count |
| cmd/solmq-conn-util/clients.go:86-92 | backslash in context file turned to `/` | R | Q2: delete the replace; kubeConfig passes the value |
| cmd/solmq-conn-util/progress.go:54 | "console call on Windows" in a comment | W | drop clause |
| cmd/solmq-conn-util/commands.go:483 | version line prints GOOS/GOARCH | U | keep |
| cmd/solmq-conn-util/runas.go:110 | `GOOS != "linux"` | U | keep |
| internal/runner/runner.go:155,168,178,182 | euid -1 "(Windows)", `Linux: GOOS == linux` | K | Q4 keep, W comment; Linux flag U |
| internal/spec/targets.go:106-118 | `BaseName` splits on `\` for Windows-authored configs | R | Q2: split on `/` only |
| internal/validate/validate.go:859-883 | pathShellMeta minus `\`, safeHostPath admits `\` and 8.3 tilde | R | Q2: refuse backslash; keep embedded tilde |
| internal/scan/scan.go:105-110 | `sameFile` EqualFold when separator is `\` | R | delete branch (macOS is case-insensitive too, but `filepath.Separator == '\\'` is the Windows test) |
| internal/statusscript/statusscript_test.go:836-849 | finds Git for Windows `sh.exe` | R | PATH `sh` only, else skip |
| internal/libs/libs_test.go:169-173 | skip on Windows | R | delete skip |
| cmd/solmq-conn-util/runas_test.go:39-40; main_test.go:3183,3217,3858,7824-7825,8803-8806,8950 | Windows skips, `USERPROFILE`, `C:\kube\config`, comments | R | delete skips and rows; W comments |
| cmd/solmq-conn-util/main_test.go:4107 | `/usr/bin/Doas.EXE` | K | Q5 |
| internal/runner/runner_test.go:72-73,89-91,116-120 | `windows` scope rows, `C:\srv\xdg` | K/R | euid -1 rows per Q4; `C:\` branch R |
| internal/validate/validate_extra_test.go:539-551,916-934,1644-1654; validate_deploycommand_test.go:35; validate_javaoptions_test.go:54 | Windows path rows | R | Q2 |
| internal/spec/spec_test.go:480-487; internal/spec/paths_test.go:108-119 | `C:\certs\...` rows | R | Q2 |
| internal/gen/gen_extra_test.go:1699-1753; stores_test.go:293,348-353,410-459,569-609 | Windows limit rows and tests | R | delete rows; TestEnvVarMax goes with the function |
| cmd/solmq-conn-util/completion_test.go:29,78,83,89,212,252,275,299,340,356-359,389,485,559,592-607 | powershell rows | R | delete rows |
| cmd/solmq-conn-util/commands_doc_test.go:18-20; internal/gen/golden_test.go:174-177; htmlgolden_test.go | "Windows-first repo" in comments, CRLF fold | W | keep fold, W comment |
| internal/statusreport/parse.go:731; parse_test.go:823; statusscript_test.go:58-61 | CRLF tolerance, LF-only script | K | keep |
| cmd/solmq-conn-util/testdata/completions/solmq-conn-util.ps1 (whole file) | golden | R | delete |
| testdata/completions/solmq-conn-util.bash:46,202-203; _solmq-conn-util:49; solmq-conn-util.fish:46-49 | lists "powershell", `.exe` line | R | regen |
| solmq-conn-util-generator.html:2798,2817 | `\\/` split and `.exe` strip, Windows comment | R | Q2, Q5; edit by hand, golden self-test follows |
| `Exec`, NUL, `\r\n` fixtures elsewhere (`internal/storescript`, `internal/libs/image_test.go:101`) | not Windows | U | keep |

### A, scripts, workflows, docs

| Where | What | Class | Action |
| --- | --- | --- | --- |
| scripts/dev.ps1 (whole file) | mirror | R | delete |
| scripts/dev.sh:3 | "Keep dev.ps1 behaviourally identical" | R | delete |
| scripts/dev.sh:51-59 | `TARGET_OS` translation; `[ windows ] && BIN_NAME .exe` | R | delete the `.exe` line; the OS translation stays (linux, darwin) |
| scripts/dev.sh:79 | cross-compile `GOOS="$T_OS"` | U | keep |
| .github/workflows/ci.yml:8,24,41,48,59-65 | same lines as M | R | edit the copy as in M |
| .github/workflows/tag.yml:8 | "ubuntu + windows" | R | "ubuntu" |
| .github/workflows/tag.yml:212 | GOOS comment | U | keep |
| .gitignore:3 | `/solmq-conn-util.exe` | R | delete |
| .gitattributes:2 | autocrlf comment | W | reword |
| README.md | no Windows text | U | add "Supported hosts: Linux and macOS." under the notice |
| docs/getting-started.md:14 | asset list names `solmq-conn-util-windows-amd64.exe` | R | list the Linux and darwin names |
| docs/DEVELOPMENT.md:46,52,57,155 | dev.ps1 lines, `[.exe]`, "Ubuntu and Windows" | R | delete; add the deviation paragraph (below) |
| docs/commands.md:40,67,409-415 | auto-complete powershell | R | regen (generated from commands.go) |
| docs/operations.md:42,873,894-903 | powershell completion text and table row | R | edit by hand |
| docs/configuration.md:1197; docs/troubleshooting.md:189,194; docs/DESIGN.md:336,352 | 32767-character Windows limit | R | state the 131072-byte limit only |
| docs/DESIGN.md:898 | "turns on escape processing on a Windows terminal" | R | delete clause |
| docs/parity.md:195 | rule 14 Windows clause | W | carry M's body (paritydoc.Check) |
| docs/test.md:14,159,899-902,961,1138,1155,1162,1221 and the powershell, EnvVarMax rows | Windows rows | R | per code row |
| docs/test.md:80 | 73 files, 1156 functions | W | new totals (see Tests) |
| CLAUDE.md | no Windows text found | U | none |

## Inventory: B (solace-util)

### B, code and tests

| Where | What | Class | Action |
| --- | --- | --- | --- |
| internal/cli/completion.go:35-36,50,89-103 | powershell shell, help text, `GenPowerShellCompletion` | R | three shells; error text "bash, zsh, or fish" |
| internal/cli/completion_test.go:58,114,245,279,601-609 | powershell rows, "want 4" | R | rows go; want 3 |
| internal/cli/completion_test.go:139-144 | "Windows runner has Git Bash" | W | comment |
| internal/cli/cli_test.go:592 | `auto-complete powershell` in a list | R | delete |
| internal/cli/root.go:112-125 | `cobra.MousetrapHelpText = ""` and its comment | R | delete block |
| internal/cli/cli_test.go:4875 (TestMousetrapIsDisabled) | pins the Windows guard | R | delete function |
| internal/cli/flags.go:213-216; commands.go:171; docs | `-o/--out` justified by PowerShell redirection | W | Q6: flag stays, reason reworded |
| internal/cli/cli_test.go:1356-1357,1485 | `.\setup.cli`, `C:\setup.cli` rows | R | Q2 |
| internal/cli/cli_test.go:2614,3311,3959,4181,4791 | Windows in comments and one `GOOS == "windows"` branch | R | delete branch, W comments |
| internal/cli/cliprogram_test.go:133,156,181,254 | Windows branches, `C:\kube\config` | R | delete |
| internal/cli/examples_test.go:154-155; exportconfig_test.go:458-460,538-542; internal/container/manager_test.go:3264-3265 | skips on Windows | R | delete skips |
| internal/cli/watch.go:39,135; operations.md:672 | "on Windows it asks the console for VT" | W | per M Q1 |
| internal/cli/version.go:35 | "(built by scripts/dev.sh or dev.ps1)" | R | `scripts/dev.sh` |
| internal/config/hostpath.go:33-50 | CheckHostPath minus backslash; 8.3 tilde | R | Q2 |
| internal/config/hostpath.go:128-166 | `IsAbsHostPath` drive-letter branch, `SafeDataDir(runtime.GOOS == "windows")`, `safeDataDir(dir, windows)` | R | Q2: one answer; `windows` parameter goes |
| internal/config/hostpath.go:188-200,292; domaincerts.go:154-177; broker/config_ops.go:247 | `BaseName` on both separators, cert dir names | R | Q2 |
| internal/config/validate.go:1500 | "a drive letter or a leading '\' only on Windows" | R | reword refusal text |
| internal/container/manager.go:1381 | "(a drive letter only on Windows)" | R | reword |
| internal/container/euid.go:32; rootless.go:21,57; manager.go:61; manager_test.go:1781; limits.go:95-96,392 | euid -1 skips, "driven from Windows" | K | Q4 keep guards; W comments. The `sh -c` probes stay: the paths are on the engine host, also true behind Docker Desktop on macOS |
| internal/container/limits_test.go:741-757 | TestCheckLimitsSkipsWithoutPosixRlimits | K | Q4 keep; W comment |
| internal/config/hostpath_test.go:21,49-52,62-74,176,239-241,264-266,279,288-320,335,354,947,976 | Windows rows and `safeDataDir(.., true)` | R | Q2 |
| internal/config/domaincerts_test.go:66-73,189; domaincerts_resolve_test.go:132-138 | Windows separator rows | R | Q2 |
| internal/render/render_test.go:35 | comment | W | drop |
| internal/broker/config_ops_test.go:82 | `C:\ops\job.sh` row | R | Q2 |
| internal/broker/blocks.go:196; blocks_test.go:414-435 | CRLF capture parses like LF | K | keep; W "Windows host" in two comments |
| internal/convert/parse.go:307; convert_test.go:1032-1039 | `"C:\Users\me"` backslash kept in a double-quoted legacy env value | K | backslash handling is parsing grammar; W comment |
| internal/tools/vulnjudge/main.go:108; main_test.go:102-103 | BOM handling "PowerShell's UTF-8 writers" | W | BOM tolerance stays (cheap); reword reason |
| internal/tools/vulnjudge/testdata/called_fixable.json:21 | advisory text "NUL byte on Windows" | U | third-party data |
| internal/k8s/assets/operator-1.4.2.yaml.tmpl:1344-1367 | `windowsOptions` in the operator CRD schema | U | keep (Kubernetes API) |
| internal/cli/replication_test.go, broker/diff.go:268, broker_test.go:1288-1301 | NUL joiner, CRLF join | U/K | keep |
| solace-yaml-generator.html | `\n` in JS strings only | U | none |

### B, scripts, workflows, docs

| Where | What | Class | Action |
| --- | --- | --- | --- |
| scripts/dev.ps1 (whole file) | mirror | R | delete |
| scripts/dev.sh:4,33,83,145 | mirror comments, `DIST_TARGETS=(... windows/amd64)`, `.exe` line | R | drop `windows/amd64` and the `.exe` line; W comments |
| .github/workflows/ci.yml:8,24,41,49,60-71 | same as M plus the race/Windows-leg comment at 60-63 | R | one Linux step; rewrite the race comment (race is on by default in dev.sh) |
| .github/workflows/tag.yml:8,212 | "ubuntu + windows"; GOOS comment | R / U | as M |
| .gitignore:14,22,40-41 | `dev.sh|dev.ps1` comment, `/solace-util.exe`, `/capture-docker.ps1` | R | delete all three (the ps1 entry names a deleted Windows helper) |
| .gitattributes:3-5 | autocrlf comment | W | reword |
| README.md:89,108-114 | PowerShell completion | R | delete lines and the PowerShell paragraph and code block; add "Supported hosts: Linux and macOS." |
| CLAUDE.md:112,162,213 | Mousetrap rule, "PowerShell 5.1" output reason, `dev.ps1` in a table | R / W | delete the Mousetrap paragraph; reword 162; table keeps `scripts/dev.sh` |
| docs/commands.md:26,81,204-205,217,268-288,604,1316 | powershell completion, `-o` reason, "dev.sh or dev.ps1" | R / W | regen (generated); `-o` text per Q6 |
| docs/configuration.md:120-122,136,673,678,709-710 | Windows path and 8.3 text, `runas`, `gsudo`, `SUDO.exe` | R / W | Q2, Q5; the macOS case-insensitivity sentence stays |
| docs/developer.md:24-30,86-105,225,256 | dev.ps1 examples, `.exe`, windows/amd64 target, "Ubuntu and Windows", scripts row | R | delete; add the deviation paragraph |
| docs/operations.md:672,1209 | Windows VT note, PowerShell 5.1 UTF-16 note | R | delete |
| docs/parity.md:195 | rule 14 | W | carry M's body |
| docs/test.md:19-26,47,271,385,389,652,712,837,845,847,1230,1897,2656 | Windows column, Windows rows | R | drop the Windows column of the table at lines 19-23; rows per code |
| docs/test.md:66 | 101 files, 1830 functions | W | new totals (see Tests) |

## Exported symbols in M that change

No exported symbol is removed or renamed, and no signature changes. Behaviour and text change
under the recommended answers (Q2, Q5 keeps the list):

| Symbol | Change | Used by |
| --- | --- | --- |
| `charset.CheckHostPath` | refuses a backslash; message and doc | B (7 files); A none |
| `charset.UnsafeChars`, `charset.PathSeparators` | values stay; docs lose the Windows reasons | A (1), B (2 / 1) |
| `tilde.Expand` | `~\x` is the "~user" refusal; the home's backslashes are not rewritten | A (1), B (2) |
| `workload.CheckMountSource` | compose takes no drive root; `C:\x` is refused on every sink | B (1) |
| `containercli`, `podman`, `kube` `Config.CLI` (via `clientcore.CheckProgram`) | Windows drive and UNC program paths refused; `.exe` stripping per Q5 | A, B |
| `atomicfile.Output`, `Install`, `InstallFrom` | the rename error never carries the "open in another program" hint | A (5), B (2) |
| `filetest.AssertMode`, `UmaskMode` | no Windows branch | A (8), B (6) |
| `kube.Client.CopyTo`, `CopyFrom` | refusal text loses "(on Windows, a relative path)" | A, B |
| `paritydoc` body (`paritydoc.Body`, `Check`) | rule 14 text | A and B must carry it |

The internal package `internal/terminal` loses `console_windows.go`; its `EnableVT` stays or
goes per Q1 (internal, no tool imports it). If the owner answers Q2 B, the first four rows
change only in text.

## Tests, docs/test.md and coverage

Each repo's `docs/test.md` is gated by its root test (counts of files and functions, rows).

| Repo | Now | Removed files | Removed functions | Expected (recommended answers) |
| --- | --- | --- | --- | --- |
| M | 161 files, 1306 functions | console_windows_test.go, vt_windows_test.go | TestEnableVTRestoresTheConsoleMode, TestEnableVTOnAConsole, TestWindowsHint, TestExpandNormalisesTheBackslashesOfTheHome (Q2) | 159 files, 1302 functions (1303 under Q2 B) |
| A | 73 files, 1156 functions | none (the `.ps1` golden is testdata) | TestEnvVarMax (the function it tests goes); TestSafeHostPathAllowsWindowsShortNames is rewritten with POSIX rows and renamed (net 0) | 73 files, 1155 functions |
| B | 101 files, 1830 functions | none | TestMousetrapIsDisabled | 101 files, 1829 functions |

The agent recounts each total from the root test's failure message at the end of the stage
rather than trusting this table; the rows above are the expectation, not the gate.

Coverage floors (M 99.8%, A 96.5%, B 98.1%): the floor is the last recorded total.
- M: removed lines are Windows-only files, which Linux never measured (`console_windows.go`,
  `atomicfile` hint branch is measured and has a test that goes with it). Branches removed
  together with their tests leave the ratio the same or higher. No drop expected.
- A: the PowerShell renderer (about 55 lines, exercised by completion tests) and the
  `EnvVarMax` Windows branch and their tests go together. A drop is unlikely; a rise is
  possible. Stated in the stage if the number moves.
- B: `GenPowerShellCompletion` calls and the Mousetrap block go with their tests; the
  `safeDataDir` `windows` parameter goes with its table. No drop expected.
If a total falls below the floor, the stage states which lines moved it (S5).

## Build plan

Order: M, then A, then B. One commit per repo, built in the stages below with the gates run
after each. Builders are Sonnet agents; an agent runs only `./scripts/dev.sh build`, `vet`
and `test` in its repo. The session runs `./scripts/dev.sh all cov scan` after each stage
(A and B: `./scripts/dev.sh regen` first when a generated file changes). Each stage's gate is
green before the next starts.

**Stage M1, code and tests** (M, `main`).
- Delete: internal/terminal/console_windows.go, console_windows_test.go, watch/vt_windows_test.go.
- Edit: internal/terminal/{console_other,isterm_other,terminal,interrupt}.go (Q1, Q3),
  terminal_test.go; watch/watch.go, watch_test.go; atomicfile/atomicfile.go, atomicfile_test.go;
  filetest/filetest.go, filetest_test.go; charset/charset.go, charset_test.go,
  hostpath_test.go; tilde/tilde.go, tilde_test.go; containerart/workload/names.go,
  names_test.go, files_test.go; internal/clientcore/program.go, program_test.go;
  containercli/{client,containercli,exec,client_test,find_test}.go; kube/{client,pod,
  client_test,find_test,pod_test}.go; podman/{client,client_test,podman_test}.go;
  runner/{runner,runner_test}.go; confirm/terminal_test.go; exitcode/exitcode.go;
  rootless/{rootless,host}.go (comments); notice/noticetest/noticetest.go, noticetest_test.go,
  notice/notice_test.go; paritydoc/body.md, paritydoc_test.go.
- Docs in the same stage, because docs/test.md is gated by the root test: docs/test.md.
- Gate: `./scripts/dev.sh all cov scan`; the new totals in docs/test.md.

**Stage M2, scripts, workflows, docs** (M).
- Delete: scripts/dev.ps1, scripts/dev-all.ps1.
- Edit: scripts/dev.sh, scripts/dev-all.sh (comments); .github/workflows/ci.yml, tag.yml;
  .gitattributes (comment); README.md; docs/developer.md (rows T2, W, lines 289-294, 523, 873,
  1097-1126, and the deviation paragraph); docs/consuming.md (steps 4, 5, 7 and lines 104);
  docs/smoke.md (rows listed above); docs/todo.md (lines 500, 957).
- Gate: `./scripts/dev.sh all cov scan` (the root docs tests read these files). Hand check:
  `grep -rniE 'windows|ps1|powershell|pwsh' README.md docs scripts .github` outside the skipped
  directories names only the deviation paragraph, the v0.1.1 history line and unrelated hits.

**Stage A1, code, tests, goldens** (A, `adopt/go-deploy-utility`).
- Delete: cmd/solmq-conn-util/owner_other.go, testdata/completions/solmq-conn-util.ps1.
- Edit: completion.go, commands.go, main.go, clients.go, progress.go (comment), completion_test.go,
  commands_doc_test.go, main_test.go, runas_test.go; internal/gen/{stores,gen}.go and tests;
  internal/runner/runner.go (comment) and runner_test.go; internal/spec/targets.go and tests;
  internal/validate/validate.go and tests; internal/scan/scan.go; internal/libs/libs_test.go;
  internal/statusscript/statusscript_test.go; solmq-conn-util-generator.html (Q2, Q5);
  docs/parity.md (written by `pin`, above); docs/test.md.
- `./scripts/dev.sh regen` first (goldens: `.bash`, `_solmq-conn-util`, `.fish`; docs/commands.md).
- Gate: `./scripts/dev.sh regen all cov scan`.

**Stage A2, scripts, workflows, docs** (A).
- Delete: scripts/dev.ps1.
- Edit: scripts/dev.sh; .github/workflows/ci.yml, tag.yml; .gitignore; .gitattributes;
  README.md; docs/getting-started.md, DEVELOPMENT.md (with the deviation paragraph),
  operations.md, configuration.md, troubleshooting.md, DESIGN.md.
- Gate: `./scripts/dev.sh all cov scan`.

**Stage B1, code, tests, docs generated from code** (B).
- Edit: internal/cli/{completion,root,flags,commands,version,watch}.go and their tests
  (cli_test.go, cliprogram_test.go, completion_test.go, examples_test.go, exportconfig_test.go);
  internal/config/{hostpath,domaincerts,validate}.go and tests; internal/container/{manager,
  euid,rootless,limits}.go (comments, refusal text) and tests; internal/broker/{blocks,
  config_ops}.go (comments) and tests; internal/convert/parse.go (comment);
  internal/tools/vulnjudge/main.go (comment); docs/parity.md (written by `pin`); docs/test.md.
- `./scripts/dev.sh regen` first (docs/commands.md and the completion text).
- Gate: `./scripts/dev.sh regen all cov scan`.

**Stage B2, scripts, workflows, docs** (B).
- Delete: scripts/dev.ps1.
- Edit: scripts/dev.sh (DIST_TARGETS, `.exe` line); .github/workflows/ci.yml, tag.yml;
  .gitignore; .gitattributes; README.md; CLAUDE.md (Mousetrap paragraph, line 162);
  docs/developer.md (with the deviation paragraph), configuration.md, operations.md.
- Gate: `./scripts/dev.sh all cov scan`.

**Release variables** (owner, after A2 and B2 are merged and before any tag of A or B; never
the agent). Two commands, run once each:

```
gh variable set BUILD_TARGETS --repo hafio/solace-ibmmq-connector-helper --body '[{"os":"linux","arch":"amd64"},{"os":"linux","arch":"arm64"},{"os":"darwin","arch":"amd64"},{"os":"darwin","arch":"arm64"}]'
gh variable set BUILD_TARGETS --repo hafio/solace-cnt-scripts --body '[{"os":"linux","arch":"amd64"},{"os":"linux","arch":"arm64"},{"os":"darwin","arch":"arm64"}]'
```

The parity body reaches A and B through `./scripts/dev-all.sh pin v1.0.0`, run by the session
at the start of stage A1 (after M1 is green). Both tools already require v1.0.0 (pinned
2026-12-20, uncommitted), so `pin` rewrites only `docs/parity.md` below the notice. That `require`
line goes into each tool's descope commit unless the owner commits it first.

## Checks after the three commits

- `grep -rniE 'windows|ps1|powershell|pwsh|\.exe|GOOS' <repo>` outside skipped directories:
  M names only the deviation paragraph, the v0.1.1 line, `runtime.GOOS` in notice, rootless and
  tests, `GOOS=darwin` in smoke, and the `.exe` strip if Q5 is kept; A and B the same plus
  `GOOS` in their build scripts and version output; B also `windowsOptions` in the operator
  template.
- `GOOS=windows go build ./...` fails in each repo (not run by an agent; the owner may run it
  once as a hand check). `GOOS=darwin go vet ./...` compiles (docs/smoke.md row, owner).
- `./scripts/dev-all.sh regen all scan cov` green across the three repos.
- ci.yml fired once by `workflow_dispatch` on ubuntu-24.04 per repo before the tag.

## Counts of inventory rows

Each table row above is one group of hits; "R" counts rows whose action removes, "K" rows
kept as protective, "U" unrelated, "W" reword only.

| Repo | R (remove) | K (keep) | W (reword) | U (unrelated) |
| --- | --- | --- | --- | --- |
| M | 47 | 13 | 25 | 14 |
| A | 32 | 4 | 6 | 7 |
| B | 29 | 4 | 8 | 4 |

Rows are groups of grep hits (a row may span many lines); a row marked "R / W" counts as R,
and the one "add" row per developer doc is not counted.

## Not in this plan

- `docs/handoff/`, `docs/design/`, `docs/review/`, `graphify-out/`: planning history.
- The init-devops skill (its templates, skeletons and dev-script contract keep the Windows leg)
  and the global `~/.claude/CLAUDE.md`: the developer docs state the deviation.
- Tagging, `dev-all.sh pin`, `resolve`, and the release order in docs/consuming.md (only the
  Windows clauses change).
- Real-engine smoke (road row 16).
- Moving B's `-o/--out` flag or any behaviour not named here.
- Dependabot, which has no Windows entry in these repos (not re-checked beyond the grep).

## Open questions

Each is a genuine choice; the recommendation is marked.

**Q1. `EnableVT` once the Windows twin is gone.** `internal/terminal` is internal, so nothing
outside M sees it; `clientcore` and `watch` call it through a seam.
- A (recommended): keep `EnableVT` as the always-true no-op, move it into `terminal.go` and
  delete `console_other.go`. No seam, test or caller changes.
- B: delete `EnableVT`, the `enableVT` seam in `clientcore` (`core.go:85,112`, `attach.go:37`,
  `export_test.go`, `attach_test.go`) and `watch.enableVT`. Cleaner, but a refactor with
  test churn inside a descope.

**Q2. Windows path grammar in the shared checks.** Decision 1 names A's `internal/validate` and
B's `internal/config/hostpath.go`, so the plan assumes the Windows forms go.
- A (recommended): refuse backslash in host paths, refuse drive-letter and UNC program and
  mount paths, split basenames and `~` forms on `/` only, drop the 8.3 reasoning (an embedded
  tilde stays legal because POSIX names may hold one). Every row in the inventory marked "Q2"
  follows. A Windows-authored env file stops validating, which is the point of the descope.
- B: keep the acceptance (backslash, drive letter, both-separator basename) as input
  tolerance, rewording the comments that name Windows as the reason. Smallest diff and no
  behaviour change, but the shared rule and the parity text still describe Windows paths.

**Q3. Build tags and file names after the twin is gone.**
- M `isterm_other.go`: tag `!linux && !windows` becomes `!linux` (darwin needs it); the name
  stays accurate. No choice.
- M `console_other.go` (`!windows`): with Q1 A it is merged into `terminal.go`; with Q1 B it is
  deleted. No choice beyond Q1.
- A `owner_unix.go` (`unix`) once `owner_other.go` is deleted:
  - A (recommended): keep the file name and the `unix` tag. Linux and macOS are both unix, the
    name is true, and `GOOS=windows go build` fails visibly on the undefined `fileOwner`.
  - B: drop the tag and rename to `owner.go`. The Windows build still fails, now on
    `syscall.Stat_t`; one more rename in the diff.
- M `atomicfile/unix_test.go` (`unix`): unchanged under either answer.

**Q4. The `euid < 0` guards** (M `rootless.Decide` and `userSession`, A `internal/runner`,
B `GuardPodmanEUID`, `checkLimits`, `checkPodmanHost`). `os.Geteuid` returns -1 only on
Windows (and Plan 9).
- A: delete the guards and their rows. Pure Windows code, but `userSession(-1)` would build
  `/run/user/-1` and the exported `Decide(-1, ...)` changes answer.
- B (recommended): keep them as a guard on a nonsensical input, reword the comments to say
  "-1 where the host has no effective uid". No test or coverage change, fail-safe.

**Q5. The escalator deny list** (22 names, `runas`, `gsudo`, `.exe` stripped before compare;
docs/developer.md:523, B docs/configuration.md:709, docs/deny-lists.md and its root gate).
- A: remove `runas`, `gsudo` and the `.exe` strip; the count and the gated lists change.
- B (recommended): keep the list and the strip. Refusing a name is fail-closed, costs nothing
  on Linux and macOS, and narrowing a deny list only widens what may run. Reword only the
  sentences that say Windows resolves `SUDO.exe` to the same binary (macOS stays the reason
  for case folding).

**Q6. B's `-o/--out` flag**, introduced because `>` redirection in PowerShell 5.1 re-encodes
output (internal/cli/flags.go:213, commands.go:171, commands.md:604, operations.md:1209).
- A (recommended): keep the flag (it writes atomically through `atomicfile` on any host) and
  reword the reason to "redirection is not atomic and is shell-dependent"; delete the
  PowerShell paragraph in operations.md.
- B: remove the flag and its tests. A feature removal, not a Windows branch.

## Left undecided from the sources

- The exact count of removed rows and functions in A and B tests (`gen_extra_test.go`,
  `stores_test.go`, `completion_test.go`, `hostpath_test.go`): the agent recounts at the gate.
- Whether `windows-2025` was the only runner that exercised `GOOS=windows` vet in CI: nothing
  else in the three repos builds for Windows once the leg goes.

## As built (2026-12-21)

All six stages built by Sonnet agents; the session ran `all cov scan` after each (with `regen`
in A and B) and a final `./scripts/dev-all.sh regen all scan cov`, all green. Coverage held:
M 99.8% (floor recorded), A 96.5%, B 98.1%.

- M: 159 test files and 1303 functions. One test added,
  `TestCheckMountSourceDriveAndUNCMessage`. New refusal messages keep the module's rule that a
  refusal names the field, the rule and the remedy and never echoes the value (the tests pin
  it). `atomicfile`'s internal `fail` closure lost its always-empty hint argument. Parity rule
  14 reads "an absolute path that starts with `/` (a space is taken; a drive-letter or UNC path
  is refused)"; A and B carry it through `dev-all.sh pin v1.0.0`.
- M docs/smoke.md, beyond the plan's rows: AB's mintty row becomes a piped-stdin row; A's podman
  floor reads 4.6 (A's own docs and the parity body), not 4.5; the AG `resources.cpu` row names
  solmq-conn-util only (solace-util takes `cpuset`). docs/developer.md row AH5b lost a Windows
  skip.
- A: 73 files and 1155 functions. `gen.EnvVarMax` is the constant 131072 (bytes); the host
  parameter of the docker size checks and of `ResolveDockerStores` went with it.
  `TestSafeHostPathAllowsWindowsShortNames` is `TestSafeHostPathAllowsTildes`. The generator
  page mirrors Go: it refuses a backslash in host paths and allows an embedded `~`. The
  `unsafe character` messages list the backslash.
- B: 101 files and 1829 functions. `TestBaseNameSplitsOnBothSeparators` is
  `TestBaseNameSplitsOnTheSlash`, and
  `TestExecShellScriptNamesTheRemoteFileByBaseNameOnEitherSeparator` is
  `TestExecShellScriptNamesTheRemoteFileByBaseName`. `clusterCLILine` passes the kubeconfig
  path as written. `HasPathSeparator` still refuses both separators in a script name. The
  B2 agent deleted scripts/dev.ps1 with `git rm`, so that deletion is staged.
- Left to the owner: one commit per repo, the two `gh variable set BUILD_TARGETS` commands
  above, and one `workflow_dispatch` run of ci.yml per repo.
