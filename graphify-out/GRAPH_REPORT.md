# Graph Report - go-deploy-utility  (2026-12-05)

## Corpus Check
- 140 files · ~443,745 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 15 file(s) not represented in the graph (top: .golden 12, (none) 3)

## Summary
- 2305 nodes · 7560 edges · 137 communities (126 shown, 11 thin omitted)
- Extraction: 65% EXTRACTED · 35% INFERRED · 0% AMBIGUOUS · INFERRED: 2651 edges (avg confidence: 0.92)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `ed904be1`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- dev.sh
- Spec
- runner_test.go
- quadlet/fixtures_test.go
- dev.ps1
- noticetest_test.go
- prompter_test.go
- abbrev_test.go
- Check
- handoff/README.md
- github.com/hafio/go-deploy-utility
- exitcode_test.go
- Str
- Handoff: aligning solmq-conn-util and solace-util on Docker, Podman and Kubernetes
- execguard_test.go
- 4. One table per field
- artifacttest.go
- nsgate_test.go
- 2. Operations
- R3b tests
- kube.go
- consuming.md
- Decode
- watch_test.go
- Plan review findings, 2026-11-13
- rbac.go
- dev-all.sh
- quadlet/unit_test.go
- compose_test.go
- containercli.go
- dev-all.ps1
- posture_test.go
- runnertest.go
- Exported names
- R3a tests
- Cmd
- File
- testing.T
- 3. The description (Go sketch)
- Tests by package
- goldens
- 10. One deploy digest for podman units
- Env-file keys
- Quote
- go_pkg_strings
- ParseRunAs
- 11. Resolve and pin the kube context
- rootless_test.go
- 14. One check for the log tail count
- 15. Dev scripts build the pinned module unless asked for the checkout
- 17. A readiness wait for OnDelete StatefulSets
- 18. Kubernetes objects a config no longer names are removed
- 19. One shape for the platform sections of the env file
- 3. One step order for deploy and remove on every platform
- 2.5 kube.Client (kubectl or oc)
- 6. Every artifact states its network mode
- 7. One atomic write for files a tool installs
- 8. One gate for the test catalogue
- 9. Remove is idempotent on every platform
- 2. One guideline for expansion in config values
- The Kubernetes documents
- Part 1: package `containerart/writer`
- Runner
- github.com/hafio/go-deploy-utility/docs/review
- R3a: `Spec`, its value types and its checks
- 2.2 containercli.Client (docker, podman, nerdctl engines and compose)
- 2. One table per secret type
- FieldError
- The compose file
- The quadlet unit
- Shared by all three renderers
- 1. Tool A: solmq-conn-util
- Appendix C: deferred code stages (not in this plan, separate approval)
- Findings by area
- workload.go
- 2.3 podman.Client
- 2.4 systemd.Client
- node.go
- 1. Exported surface
- Decisions on the 2026-11-11 critical review
- 6.3 Inventory
- Docker delivery of tool-created TLS stores: is the script still the right way
- One catalogue (consolidation draft, 2026-11-17)
- Surface review, 2026-11-15
- Smoke checks
- 2. Per client (conventions, then each client)
- Plan R1: the workload package and its core checks
- 16. One behaviour for stale podman secrets
- rbac_test.go
- Prompter
- go_pkg_fmt
- ParsePort
- go_pkg_os
- abbrev
- confirm
- containerart/artifacttest
- containerart/compose
- containerart/quadlet
- containercli
- containercli/inspect
- envref
- execguard
- kube
- kube/nsgate
- kube/rbac
- notice
- notice/noticetest
- paritydoc
- podman
- rootless
- runner
- runner/runnertest
- systemd
- watch
- To do
- exitcode
- runnertest_test.go
- inspect.go
- exitcode, exitcode_test.go
- Critical review - go-deploy-utility
- 7. Coverage of what A and B write today
- build
- Printable
- 13. A watch loop stops on an error no retry can fix
- .ExitCode
- 9. Reuse by other tools
- Error
- nsgate.go
- Appendix A: research notes (licensing and shared module)
- 3. Alternatives
- E25. The list of inherent differences
- K18. Kinds and fields nobody uses yet
- childExitError

## God Nodes (most connected - your core abstractions)
1. `6.3 Inventory` - 154 edges
2. `Package layout and build order` - 142 edges
3. `No decision needed` - 118 edges
4. `Exported names` - 83 edges
5. `Cmd` - 68 edges
6. `FieldError` - 64 edges
7. `Runner` - 54 edges
8. `runner, runner_test.go` - 53 edges
9. `3. The description (Go sketch)` - 52 edges
10. `Tests` - 48 edges

## Surprising Connections (you probably didn't know these)
- `N37. Where `artifacttest` lives, and the Kubernetes checks` --references--> `Widening()`  [INFERRED]
  docs/review/2026-11-15-surface-review-questions.md → containerart/artifacttest/artifacttest.go
- `Today` --references--> `HostNetwork()`  [INFERRED]
  docs/todo.md → containerart/artifacttest/artifacttest.go
- `Q1. How B gets its `[Service]` limit lines` --references--> `Environment()`  [INFERRED]
  docs/review/2026-11-15-surface-review-questions.md → containerart/quadlet/quadlet.go
- `Why this step fourth` --references--> `Spec`  [INFERRED]
  docs/design/2026-12-05-plan-r4-quadlet.md → containerart/workload/spec.go
- `3.3 Rules for an executor` --references--> `Echo`  [INFERRED]
  docs/design/2026-11-15-shared-deploy-api.md → runner/echo.go

## Import Cycles
- 2-file cycle: `containerart/artifacttest/artifacttest.go -> containerart/compose/file_test.go -> containerart/artifacttest/artifacttest.go`
- 2-file cycle: `containerart/artifacttest/artifacttest.go -> containerart/quadlet/unit_test.go -> containerart/artifacttest/artifacttest.go`
- 2-file cycle: `containerart/compose/compose.go -> internal/posture/posture_test.go -> containerart/compose/compose.go`
- 2-file cycle: `containerart/compose/extras_test.go -> internal/posture/posture_test.go -> containerart/compose/extras_test.go`
- 2-file cycle: `containerart/compose/extras_test.go -> containerart/compose/fixtures_test.go -> containerart/compose/extras_test.go`
- 2-file cycle: `containerart/compose/extras_test.go -> containerart/compose/file_test.go -> containerart/compose/extras_test.go`
- 2-file cycle: `containerart/compose/file.go -> internal/posture/posture_test.go -> containerart/compose/file.go`
- 2-file cycle: `containerart/compose/file_test.go -> internal/posture/posture_test.go -> containerart/compose/file_test.go`
- 2-file cycle: `containerart/compose/file_test.go -> containerart/compose/fixtures_test.go -> containerart/compose/file_test.go`
- 2-file cycle: `containerart/quadlet/digest_test.go -> containerart/quadlet/extras_test.go -> containerart/quadlet/digest_test.go`
- 2-file cycle: `containerart/quadlet/digest_test.go -> containerart/quadlet/fixtures_test.go -> containerart/quadlet/digest_test.go`
- 2-file cycle: `containerart/quadlet/digest_test.go -> containerart/quadlet/unit_test.go -> containerart/quadlet/digest_test.go`
- 2-file cycle: `containerart/quadlet/extras_test.go -> containerart/quadlet/fixtures_test.go -> containerart/quadlet/extras_test.go`
- 2-file cycle: `containerart/quadlet/extras_test.go -> containerart/quadlet/unit_test.go -> containerart/quadlet/extras_test.go`
- 2-file cycle: `containerart/quadlet/extras_test.go -> internal/posture/posture_test.go -> containerart/quadlet/extras_test.go`
- 2-file cycle: `containerart/quadlet/fixtures_test.go -> containerart/quadlet/unit_test.go -> containerart/quadlet/fixtures_test.go`
- 2-file cycle: `containerart/quadlet/quadlet.go -> internal/posture/posture_test.go -> containerart/quadlet/quadlet.go`
- 2-file cycle: `containerart/quadlet/unit.go -> internal/posture/posture_test.go -> containerart/quadlet/unit.go`
- 2-file cycle: `containerart/quadlet/unit_test.go -> internal/posture/posture_test.go -> containerart/quadlet/unit_test.go`
- 2-file cycle: `containerart/artifacttest/artifacttest_test.go -> containerart/compose/file_test.go -> containerart/artifacttest/artifacttest_test.go`

## Communities (137 total, 11 thin omitted)

### Community 0 - "dev.sh"
Cohesion: 0.19
Nodes (19): c(), expand(), finish(), log_begin(), NO_COLOR, run(), dev.sh script, die() (+11 more)

### Community 1 - "Spec"
Cohesion: 0.08
Nodes (27): mountLine(), CheckTargets(), targetProblems(), under(), CheckLabelValue(), CheckComposeVar(), 5.2 Quadlet lines (Q3, Q4), 5.3 Compose order (C1) (+19 more)

### Community 2 - "runner_test.go"
Cohesion: 0.11
Nodes (59): runner, runner_test.go, Combined(), attachFiles(), captureStdout(), helperArgv(), helperOn(), readFile(), regularFile() (+51 more)

### Community 3 - "quadlet/fixtures_test.go"
Cohesion: 0.11
Nodes (34): hashWithout(), TestDigestDeterministic(), TestDigestIndependentOfKeyAndEnvVar(), TestDigestIsHashOfUnitWithoutDigestLine(), TestDigestMovesWithEveryInput(), TestDigestOfGolden(), TestDigestWithoutKey(), brokerIdentity() (+26 more)

### Community 4 - "dev.ps1"
Cohesion: 0.22
Nodes (12): Get-Log(), Get-Now(), Invoke-Logged(), Task-build(), Task-cov(), Task-graphify(), Task-scan(), Task-test() (+4 more)

### Community 5 - "noticetest_test.go"
Cohesion: 0.09
Nodes (56): Files, parity.md content, Stage 0: capture (both repos, docs only), Verification, CR-0013 [nit] [new] CheckDocs passes when Exclude removes every selected doc, 6.1 Counts, N63. The version command's output block, notice, notice_test.go (+48 more)

### Community 6 - "prompter_test.go"
Cohesion: 0.07
Nodes (44): TestLineReusesBufferedReader(), TestPromptYes(), TestPromptYesNo(), IsNotTerminal(), New(), TestAskNonTerminalNeverWrites(), TestAskUnansweredIsNotAnError(), TestGateCustomNoPromptFlagAndDoing() (+36 more)

### Community 7 - "abbrev_test.go"
Cohesion: 0.26
Nodes (19): New(), mustPanic(), sample(), TestAccessorsReturnCopies(), TestDigitsAreAllowed(), TestEntriesCloneKeepsNilShort(), TestExpandResolvesBothSpellings(), TestKind() (+11 more)

### Community 8 - "Check"
Cohesion: 0.05
Nodes (55): Conventions, go-deploy-utility, Process, EscapePercent(), TestEscapePercent(), Decisions on the findings, 1. Facts this review settled, 2.1 Across the three plans (+47 more)

### Community 12 - "exitcode_test.go"
Cohesion: 0.31
Nodes (9): ChildExit(), childStatusError(), TestChildExitFallsBackWhenThereIsNoStatus(), TestChildExitKeepsItsMessage(), TestChildStatusReportsOnlyMarkedRealStatus(), TestCodeClassifiesEveryBranch(), TestExitCodeIsNeverNegative(), TestExitValuesAreTheContract() (+1 more)

### Community 13 - "Str"
Cohesion: 0.16
Nodes (42): block(), TestBlockComposeMarkers(), TestBlockEmptyLinesCarryNoIndent(), TestBlockIndentIndicator(), TestBlockKubernetesNoKeep(), TestBlockRefusals(), TestBlockRefusalsMatchCheckInlineText(), expectRefusal() (+34 more)

### Community 14 - "Handoff: aligning solmq-conn-util and solace-util on Docker, Podman and Kubernetes"
Cohesion: 0.12
Nodes (15): 2. State at export, 3. House rules that bind the next session, 4. Decisions already taken, 5.1 Same in both (the contract), 5.2 Different by policy, 5. Exact similarities and differences, 6.1 Repo A, solmq-conn-util, 6.3 Not scanned or not verified (+7 more)

### Community 16 - "execguard_test.go"
Cohesion: 0.15
Nodes (43): N13. `IsControl` and U+0085 (NEL), execguard, execguard_test.go, Approvals, Approve(), base(), Check(), checkBinary(), checkFlagShape() (+35 more)

### Community 17 - "4. One table per field"
Cohesion: 0.07
Nodes (32): ValidProject(), limitValue(), checkObjectName(), validDataKey(), isAlnum(), validTag(), validLabelValue(), validQualifiedName() (+24 more)

### Community 18 - "artifacttest.go"
Cohesion: 0.10
Nodes (52): recorder, unitLine, AssertAbsent(), AssertComposePosture(), AssertQuadletKeys(), AssertQuadletPosture(), AssertSecretTargets(), CheckAbsent() (+44 more)

### Community 19 - "nsgate_test.go"
Cohesion: 0.40
Nodes (14): kube/nsgate, nsgate_test.go, listing(), obj(), occupants(), TestDeleteProbe(), TestListArgv(), TestOccupantsCountsForeignObjects(), TestOccupantsDiscountsClusterDefaults() (+6 more)

### Community 20 - "2. Operations"
Cohesion: 0.05
Nodes (42): 2.1 Client methods, 2.2 Gaps: common operations no catalogue method covers, 2.3 Catalogue methods neither tool needs, 2.4 Operations both tools build locally, 2.5 Operations only one tool runs, 2.6 Owner questions, 2.7 Census notes, 2.8 Verifier (+34 more)

### Community 21 - "R3b tests"
Cohesion: 0.15
Nodes (34): TestExtrasAEntrypointCommandTmpfs(), TestExtrasAllowed(), TestExtrasDenied(), TestExtrasDuplicateKey(), TestExtrasEmptyAndBadNodes(), TestExtrasKeyGrammar(), TestExtrasPosition(), withExtras() (+26 more)

### Community 22 - "kube.go"
Cohesion: 0.12
Nodes (39): 2.4 gdu 2, 3, 4, kube, kube_test.go, 12. A bound on every delete, Decided, Goal, Scope, Today, Today (+31 more)

### Community 23 - "consuming.md"
Cohesion: 0.13
Nodes (14): Consuming go-deploy-utility, Develop against a local checkout, Pin an exact version, Release and merge order, Coverage, Running, Summary, Tests (+6 more)

### Community 24 - "Decode"
Cohesion: 0.38
Nodes (11): Decode(), TestContainersArgv(), TestDecodeDocker(), TestDecodeHealthSpellings(), TestDecodeNeverReadsEnv(), TestDecodePartial(), TestDecodePodman(), TestDecodePodmanTopLevelSecrets() (+3 more)

### Community 25 - "watch_test.go"
Cohesion: 0.14
Nodes (31): N23. `watch.CheckInterval`, N24. `watch.Sleep`, watch, watch_test.go, Today, Options, CheckInterval(), Loop(), loop() (+23 more)

### Community 26 - "Plan review findings, 2026-11-13"
Cohesion: 0.06
Nodes (31): Answers, Answers, Answers, Answers, Answers, Answers, Answers, Dev scripts, CI and init-devops; gdu 15 (+23 more)

### Community 27 - "rbac.go"
Cohesion: 0.24
Nodes (9): 4. Defects found on the way, N51. The delete check asks about one namespace, not all of them, DeleteProbe(), Answer(), Check(), Probe, Refused(), Verdict() (+1 more)

### Community 28 - "dev-all.sh"
Cohesion: 0.41
Nodes (12): is_tag(), known(), name(), notice(), notice_end(), pin(), required(), resolve() (+4 more)

### Community 29 - "quadlet/unit_test.go"
Cohesion: 0.19
Nodes (33): TestExtrasAllowed(), TestExtrasDenied(), TestExtrasKeyGrammar(), TestExtrasPosition(), TestExtrasTmpfsAndRepeats(), TestExtrasValueGrammar(), withExtras(), fixtureLeanRootful() (+25 more)

### Community 30 - "compose_test.go"
Cohesion: 0.13
Nodes (27): Secret, Escape(), Quote(), ServiceSecrets(), goldenSecrets(), TestComposeQuoteEscapes(), TestEscape(), TestFlowList() (+19 more)

### Community 31 - "containercli.go"
Cohesion: 0.08
Nodes (46): ByImage(), composeCmd(), ComposeDown(), ComposeUp(), EngineHint(), Exec(), InfoError(), List() (+38 more)

### Community 32 - "dev-all.ps1"
Cohesion: 0.38
Nodes (9): Get-Name(), Get-NoticeEnd(), Get-Required(), Invoke-Pin(), Invoke-Resolve(), Die(), Sync-Parity(), Show-Notice() (+1 more)

### Community 33 - "posture_test.go"
Cohesion: 0.19
Nodes (20): Part 2: module-root `internal/posture`, internal/posture, posture_test.go, composeEntries(), ComposeExtra(), ComposeExtraKeys(), QuadletExtra(), QuadletExtraKeys(), composeGroups() (+12 more)

### Community 34 - "runnertest.go"
Cohesion: 0.11
Nodes (19): 10. Rulings after the surface review, 1. Direction, 2. What each tool repeats today, 3.1 One client per command family, 3.2 Output and results, 3.3 Rules for an executor, 3.5 What stays in each tool, 3.6 Example (+11 more)

### Community 35 - "Exported names"
Cohesion: 0.05
Nodes (39): Exported names, Group: confirm, abbrev, watch and platform words, Group: containercli, inspect, the compose and quadlet helpers and artifacttest, Group: kube, nsgate and rbac, Group: notice, noticetest and paritydoc, Group: podman, systemd and rootless, Group: runner, exit codes, character rules and command guards, Group: test support (+31 more)

### Community 36 - "R3a tests"
Cohesion: 0.13
Nodes (38): configsAt(), mountsAt(), secretsAt(), TestCheckTargets(), TestCheckTargetsNoPathEchoed(), TestConfigCheck(), TestMountCheck(), TestQuadletTargets() (+30 more)

### Community 37 - "Cmd"
Cohesion: 0.14
Nodes (29): 7. Open points, Adding a package, Dev tasks, Developer guide, Rules for shared code, 2. Rulings needed, in order, N46. Typed unit state for `Active` and `Stopped`, systemd, systemd_test.go (+21 more)

### Community 38 - "File"
Cohesion: 0.18
Nodes (16): File, Setting, checkExtras(), flatten(), plainKey(), 11. Answers to the detail questions, Conflicts between sources, and how the plan reads them, Plan R3: the container description and the compose renderer (+8 more)

### Community 39 - "testing.T"
Cohesion: 0.08
Nodes (53): TestPostureBytes(), TestPostureBytes(), healthy(), TestHealthCheck(), TestHealthQuadletRefusesShellCharacters(), TestHealthRetriesEchoesTheNumber(), TestParseSeconds(), sinkSize() (+45 more)

### Community 40 - "3. The description (Go sketch)"
Cohesion: 0.13
Nodes (37): ValidMemory(), ValidShmSize(), duplicateNames(), index(), everyDuration(), kubeKinds(), kubeRestartWords(), networkWords() (+29 more)

### Community 41 - "Tests by package"
Cohesion: 0.24
Nodes (17): envref, envref_test.go, internal/build, build_test.go, Tests by package, watch, vt_windows_test.go, env(), ref(), TestCheckBothSet(), TestCheckInvalidName() (+9 more)

### Community 42 - "goldens"
Cohesion: 0.16
Nodes (12): golden, brokerHealth(), brokerImage(), connectorDigest(), connectorHealth(), connectorIdentity(), connectorImage(), fixtureAMinimal() (+4 more)

### Community 43 - "10. One deploy digest for podman units"
Cohesion: 0.33
Nodes (6): 10. One deploy digest for podman units, Decided, Goal, Scope, Today, Undecided

### Community 44 - "Env-file keys"
Cohesion: 0.08
Nodes (25): E10. B's operator pull Secret when the broker's is "existing", E11. B's admin password together with "existing", E12. Memory and CPU: one key name, two unit grammars, E13. Placement keys on Kubernetes, E14. Spread and B's always-on anti-affinity, E15. The Service block on Kubernetes, E16. A gains `docker.compose`; command keys take a list, E17. Which programs `docker.command` and `docker.compose` may name (+17 more)

### Community 45 - "Quote"
Cohesion: 0.23
Nodes (8): Quote(), TestQuote(), blockProblem(), dataKeyProblem(), dotted(), keywordKeyProblem(), validVarName(), emitter

### Community 47 - "ParseRunAs"
Cohesion: 0.09
Nodes (21): runAs(), ParseImage(), TestImageCheck(), TestParseImage(), TestParseImageRefuses(), validDigest(), validRegistry(), validRepository() (+13 more)

### Community 48 - "11. Resolve and pin the kube context"
Cohesion: 0.33
Nodes (6): 11. Resolve and pin the kube context, Decided, Goal, Scope, Today, Undecided

### Community 49 - "rootless_test.go"
Cohesion: 0.21
Nodes (19): rootless, rootless_test.go, dirs(), env(), procLimits(), TestCheckCore(), TestCheckIDMap(), TestCheckLinger(), TestDecide() (+11 more)

### Community 50 - "14. One check for the log tail count"
Cohesion: 0.33
Nodes (6): 14. One check for the log tail count, Decided, Goal, Scope, Today, Undecided

### Community 51 - "15. Dev scripts build the pinned module unless asked for the checkout"
Cohesion: 0.33
Nodes (6): 15. Dev scripts build the pinned module unless asked for the checkout, Decided, Goal, Scope, Today, Undecided

### Community 52 - "17. A readiness wait for OnDelete StatefulSets"
Cohesion: 0.33
Nodes (6): 17. A readiness wait for OnDelete StatefulSets, Decided, Goal, Scope, Today, Undecided

### Community 53 - "18. Kubernetes objects a config no longer names are removed"
Cohesion: 0.33
Nodes (6): 18. Kubernetes objects a config no longer names are removed, Decided, Goal, Scope, Today, Undecided

### Community 54 - "19. One shape for the platform sections of the env file"
Cohesion: 0.33
Nodes (6): 19. One shape for the platform sections of the env file, Decided, Goal, Scope, Today, Undecided

### Community 55 - "3. One step order for deploy and remove on every platform"
Cohesion: 0.33
Nodes (6): 3. One step order for deploy and remove on every platform, Decided, Goal, Scope, Today, Undecided

### Community 56 - "2.5 kube.Client (kubectl or oc)"
Cohesion: 0.10
Nodes (20): 2.5 kube.Client (kubectl or oc), Apply, Delete, CheckSecretKeys (new, Secrets decision 2026-11-27; working name), DeleteNamed (replaces DeletePod), DeleteNamespace, Exec, ExecOutput, Attach, Get, ListLabelled (decided only: gdu 18) (+12 more)

### Community 57 - "6. Every artifact states its network mode"
Cohesion: 0.33
Nodes (6): 6. Every artifact states its network mode, Decided, Goal, Scope, Today, Undecided

### Community 58 - "7. One atomic write for files a tool installs"
Cohesion: 0.33
Nodes (6): 7. One atomic write for files a tool installs, Decided, Goal, Scope, Today, Undecided

### Community 59 - "8. One gate for the test catalogue"
Cohesion: 0.33
Nodes (6): 8. One gate for the test catalogue, Decided, Goal, Scope, Today, Undecided

### Community 60 - "9. Remove is idempotent on every platform"
Cohesion: 0.33
Nodes (6): 9. Remove is idempotent on every platform, Decided, Goal, Scope, Today, Undecided

### Community 61 - "2. One guideline for expansion in config values"
Cohesion: 0.33
Nodes (6): 2. One guideline for expansion in config values, Decided, Goal, Scope, Today, Undecided

### Community 62 - "The Kubernetes documents"
Cohesion: 0.11
Nodes (18): K10. Instance label of the operator's pull Secret, K11. Registry key when the image names none, K12. A's own affinity block, K13. A dollar sign in exec probes, K14. How the Secret file mode is written, K15. One list of what a manifest writes, K16. The size limit of one applied object, K17. Volume sources other than NFS (+10 more)

### Community 63 - "Part 1: package `containerart/writer`"
Cohesion: 0.16
Nodes (25): Environment(), Escape(), TestEnvironmentIsAlwaysQuoted(), TestEscapeWritesControlsAsCEscapes(), TestQuadletEscape(), TestSecretLine(), TestSystemdEnvEscapes(), escapeQuoted() (+17 more)

### Community 64 - "Runner"
Cohesion: 0.12
Nodes (25): 1. What this is, 5.3 Runner seams (why nothing is shared yet), 6.2 Repo B, solace-util, A.7.1 Runtime layer: docker, podman, kubectl, Stage 1: B runner seam, minimum for stdin plus env, N16. One home for the terminal facts, and the Windows console switch for attached sessions, N17. Keeping the tool alive on Ctrl-C while a shell is attached, N2. The three capture helpers `Combined`, `Split`, `Output` (+17 more)

### Community 66 - "R3a: `Spec`, its value types and its checks"
Cohesion: 0.40
Nodes (5): R3a coverage, R3a docs, in the same step, R3a effect on the tools, R3a: `Spec`, its value types and its checks, R3a verification (the owner runs them)

### Community 67 - "2.2 containercli.Client (docker, podman, nerdctl engines and compose)"
Cohesion: 0.12
Nodes (16): 2.2 containercli.Client (docker, podman, nerdctl engines and compose), ComposeDown, ComposeUp, ComposeVersion (new, ruling 6), CopyTo, CopyFrom (new, ruling 6), Exec, ExecOutput, Attach (ruling 5), Info, Inspect (+8 more)

### Community 68 - "2. One table per secret type"
Cohesion: 0.14
Nodes (14): 1. Purpose and the proposed rule, 2.1 Kubernetes credentials (A connection credentials; B admin, monitor, psk), 2.2 Kubernetes image pull (broker or connector namespace), 2.3 B operator `regcred` (A has no operator), 2.4 TLS (A stores Secret and per-store existing Secrets; B server TLS), 2.5 B additional users, 2.6 Docker compose secrets (both), 2.7 Podman secrets (both) (+6 more)

### Community 69 - "FieldError"
Cohesion: 0.16
Nodes (22): ParseSeconds(), seconds(), kubeQuantity(), kubeSuffixes(), limitValue(), ParseLimit(), refusedLimits(), sizeCheck() (+14 more)

### Community 70 - "The compose file"
Cohesion: 0.14
Nodes (14): C10. Inline text that does not end in exactly one newline, C12. Named volumes and other networks, C1. One order of keys in the file, C2. B's word "bridge" would move every deploy to docker's shared bridge, C3. Read-only root and how compose hands over secrets, C4. Does the project network carry labels, C5. A secret or config target must not sit under a mount, C6. Secret variable names: duplicates and names the child process reads (+6 more)

### Community 71 - "The quadlet unit"
Cohesion: 0.14
Nodes (14): No decision needed, Q10. First line of the unit, Q11. `WantedBy` follows rootful or rootless, Q1. How B gets its `[Service]` limit lines, Q2. The compare of the installed unit stays beside the digest label, Q3. Line order inside the unit, Q4. Which lines are written quoted, and what is escaped where, Q5. File mode of the installed unit: 0600 or 0644 (+6 more)

### Community 72 - "Shared by all three renderers"
Cohesion: 0.14
Nodes (14): S10. Check at load as well as at render, S11. How `generate` writes its output file, S12. What a host name may contain, S13. What a time zone may contain, S2. Which settings get their own field, S3. A stated root user against a forgotten one, S4. The `solution` and `developed-by` labels, S5. Quotes on keys that are data (+6 more)

### Community 73 - "1. Tool A: solmq-conn-util"
Cohesion: 0.14
Nodes (14): 1. Tool A: solmq-conn-util, 2. Tool B: solace-util, 3. Moves, 4. The owner's answers (2026-11-18), 5. Still open, A: docker, A: image, A: kubernetes (+6 more)

### Community 74 - "Appendix C: deferred code stages (not in this plan, separate approval)"
Cohesion: 0.15
Nodes (12): Align docker, podman and kubernetes behaviour across solmq-conn-util and solace-util, Appendix B: B tests and doc lines pinned to the on-disk compose file (Stage 2 input), Appendix C: deferred code stages (not in this plan, separate approval), Context, Open decisions (recorded in parity.md, not settled here), Stage 2: B compose on stdin, like A, Stage 3: B non-TTY confirmations fail fast, Stage 4: A podman session and host parity (+4 more)

### Community 75 - "Findings by area"
Cohesion: 0.12
Nodes (16): cicd, conventions, correctness, CR-0001 [minor] [new] Exported API with no consumer in either tool, CR-0002 [minor] [new] execguard accepts a flag value that makes the allowed binary run a file beside the env file, CR-0007 [nit] [new] cmd, stdin, shQuote and Upload are duplicated across the builder packages, CR-0008 [nit] [new] dev-all discovers sibling tasks by scraping their dev scripts with two different regexes, CR-0015 [minor] [new] No gate runs before a tag exists, and for a Go module the tag is the release (+8 more)

### Community 76 - "workload.go"
Cohesion: 0.11
Nodes (34): quadletKeySince(), checkTarget(), quadletTarget(), CheckMountSource(), CheckInlineText(), CheckText(), scan(), 8.1 Settled since the first draft (+26 more)

### Community 78 - "2.3 podman.Client"
Cohesion: 0.22
Nodes (9): 2.3 podman.Client, CreateSecret, IDMap, RemoveSecrets, Run, Output, SecretIDs (decided only: gdu 10), SecretLabels (decided only: gdu 16), SecretMatches (+1 more)

### Community 79 - "2.4 systemd.Client"
Cohesion: 0.22
Nodes (9): 2.4 systemd.Client, DaemonReload, Linger, EnableLinger, LoadState (decided only: gdu 9), NRestarts, Run, Output, Show (new, ruling 6), Start, Stop, Restart (+1 more)

### Community 80 - "node.go"
Cohesion: 0.18
Nodes (24): FlowList(), TestExtrasRefuseInterpolation(), labelsNode(), mountLine(), serviceNode(), topNodes(), Bool(), DataKV() (+16 more)

### Community 81 - "1. Exported surface"
Cohesion: 0.22
Nodes (9): 1. Exported surface, Verifiers for the cli group, Verifiers for the containerart group, Verifiers for the containercli group, Verifiers for the docs group, Verifiers for the guards group, Verifiers for the kube group, Verifiers for the podman-host group (+1 more)

### Community 82 - "Decisions on the 2026-11-11 critical review"
Cohesion: 0.17
Nodes (12): Checks the owner runs, Decided 2026-11-15, Decisions on the 2026-11-11 critical review, Decisions on the plan review, Labels (gdu 1, 16, 18), Other items, Readings the owner confirmed (2026-11-15), Releases (+4 more)

### Community 83 - "6.3 Inventory"
Cohesion: 0.10
Nodes (48): ComposeDigest(), HasName(), Info(), Containers(), 3.4 Catalogue, Adoption order, Package layout and build order, CR-0023 [nit] [new] Builders in one package disagree on whether an empty name is refused (+40 more)

### Community 84 - "Docker delivery of tool-created TLS stores: is the script still the right way"
Cohesion: 0.15
Nodes (12): 1. Purpose, 2.1 Where the store comes from, 2.2 The docker mechanism, 2.3 Who reads the stores in this connector, 2.4 The other platforms, 2.5 Facts that matter for the comparison, 2. Today, 4. Side by side (+4 more)

### Community 85 - "One catalogue (consolidation draft, 2026-11-17)"
Cohesion: 0.29
Nodes (6): 1. Purpose, 3. The 13 gap operations (findings 2.2), 4. Methods neither tool needs today (findings 2.3), 5. Host facts (ruling 7), 6. Exported names that go private, move or change, One catalogue (consolidation draft, 2026-11-17)

### Community 86 - "Surface review, 2026-11-15"
Cohesion: 0.29
Nodes (7): 1. Verdict, 3.2 Operations, 3.4 Env keys, 3. What each stream found, 5. Not verified, 6. Next work, Surface review, 2026-11-15

### Community 87 - "Smoke checks"
Cohesion: 0.22
Nodes (9): Environment, R3: the compose renderer (not yet run), R4: the quadlet renderer (not yet run), Runs, S7: redeploy asks before any write (not yet run), S8: the shared watch loop (not yet run), S9: kube, rbac and the namespace gate (not yet run), Smoke checks (+1 more)

### Community 88 - "2. Per client (conventions, then each client)"
Cohesion: 0.33
Nodes (6): 2.1.1 Method counts, 2.1 Set-up, writers, Run and Output (rulings 1 to 3), 2.6 kube/rbac and kube/nsgate, 2. Per client (conventions, then each client), nsgate.Read, rbac.Run

### Community 89 - "Plan R1: the workload package and its core checks"
Cohesion: 0.33
Nodes (6): Docs in the same step, Gates (the owner runs them), Package, Plan R1: the workload package and its core checks, Tests, Why this step first

### Community 90 - "16. One behaviour for stale podman secrets"
Cohesion: 0.33
Nodes (6): 16. One behaviour for stale podman secrets, Decided, Failed removal, Goal, Scope, Today

### Community 91 - "rbac_test.go"
Cohesion: 0.33
Nodes (8): kube/rbac, rbac_test.go, TestAnswer(), TestCanIArgv(), TestCheck(), TestClusterScoped(), TestProbeString(), TestRefused(), TestVerdict()

### Community 92 - "Prompter"
Cohesion: 0.15
Nodes (15): countingReader, Form, Line(), Yes(), YesNo(), NotTerminalError, Options, Prompter (+7 more)

### Community 93 - "go_pkg_fmt"
Cohesion: 0.24
Nodes (4): checkShort(), Entry, Set, N22. `abbrev`: error text, reference table, and `Set.Kind`

### Community 94 - "ParsePort"
Cohesion: 0.29
Nodes (8): ParsePort(), TestParsePort(), TestParsePortEchoesOnlyNumbers(), TestParsePortRefuses(), TestPortCheck(), Spec.Ports, port_test.go, Port

### Community 96 - "abbrev"
Cohesion: 0.50
Nodes (4): abbrev, abbrev: missing, abbrev: placement, abbrev: signatures

### Community 97 - "confirm"
Cohesion: 0.50
Nodes (4): confirm, confirm: missing, confirm: placement, confirm: signatures

### Community 98 - "containerart/artifacttest"
Cohesion: 0.50
Nodes (4): containerart/artifacttest, containerart/artifacttest: missing, containerart/artifacttest: placement, containerart/artifacttest: signatures

### Community 99 - "containerart/compose"
Cohesion: 0.50
Nodes (4): containerart/compose, containerart/compose: missing, containerart/compose: placement, containerart/compose: signatures

### Community 100 - "containerart/quadlet"
Cohesion: 0.50
Nodes (4): containerart/quadlet, containerart/quadlet: missing, containerart/quadlet: placement, containerart/quadlet: signatures

### Community 101 - "containercli"
Cohesion: 0.50
Nodes (4): containercli, containercli: missing, containercli: placement, containercli: signatures

### Community 102 - "containercli/inspect"
Cohesion: 0.50
Nodes (4): containercli/inspect, containercli/inspect: missing, containercli/inspect: placement, containercli/inspect: signatures

### Community 103 - "envref"
Cohesion: 0.50
Nodes (4): envref, envref: missing, envref: placement, envref: signatures

### Community 104 - "execguard"
Cohesion: 0.50
Nodes (4): execguard, execguard: missing, execguard: placement, execguard: signatures

### Community 105 - "kube"
Cohesion: 0.50
Nodes (4): kube, kube: missing, kube: placement, kube: signatures

### Community 106 - "kube/nsgate"
Cohesion: 0.50
Nodes (4): kube/nsgate, kube/nsgate: missing, kube/nsgate: placement, kube/nsgate: signatures

### Community 107 - "kube/rbac"
Cohesion: 0.50
Nodes (4): kube/rbac, kube/rbac: missing, kube/rbac: placement, kube/rbac: signatures

### Community 108 - "notice"
Cohesion: 0.50
Nodes (4): notice, notice: missing, notice: placement, notice: signatures

### Community 109 - "notice/noticetest"
Cohesion: 0.50
Nodes (4): notice/noticetest, notice/noticetest: missing, notice/noticetest: placement, notice/noticetest: signatures

### Community 110 - "paritydoc"
Cohesion: 0.50
Nodes (4): paritydoc, paritydoc: missing, paritydoc: placement, paritydoc: signatures

### Community 111 - "podman"
Cohesion: 0.50
Nodes (4): podman, podman: missing, podman: placement, podman: signatures

### Community 112 - "rootless"
Cohesion: 0.50
Nodes (4): rootless, rootless: missing, rootless: placement, rootless: signatures

### Community 113 - "runner"
Cohesion: 0.50
Nodes (4): runner, runner: missing, runner: placement, runner: signatures

### Community 114 - "runner/runnertest"
Cohesion: 0.50
Nodes (4): runner/runnertest, runner/runnertest: missing, runner/runnertest: placement, runner/runnertest: signatures

### Community 115 - "systemd"
Cohesion: 0.50
Nodes (4): systemd, systemd: missing, systemd: placement, systemd: signatures

### Community 116 - "watch"
Cohesion: 0.50
Nodes (4): watch, watch: missing, watch: placement, watch: signatures

### Community 117 - "To do"
Cohesion: 0.40
Nodes (5): 20. Tool bugs found during the surface review, Goal, To do, Today, Undecided

### Community 118 - "exitcode"
Cohesion: 0.67
Nodes (3): exitcode, exitcode: placement, exitcode: signatures

### Community 119 - "runnertest_test.go"
Cohesion: 0.26
Nodes (15): runner/runnertest, runnertest_test.go, Seq(), cmd(), files(), TestCallHasAndString(), TestFakeAttach(), TestFakeConcurrentUse(), TestFakeCopiesItsInputs() (+7 more)

### Community 120 - "inspect.go"
Cohesion: 0.33
Nodes (6): health(), N26. Where the inspect types and `Decode` live, Container, Mount, State, wire

### Community 121 - "exitcode, exitcode_test.go"
Cohesion: 0.50
Nodes (8): exitcode, exitcode_test.go, AsUsage(), IsUsage(), TestAsUsageNeverDoubleWraps(), TestIsUsageAcrossWrapping(), TestUsageErrorKeepsItsMessage(), TestUsagefWrapsWithPercentW(), Usagef()

### Community 123 - "Critical review - go-deploy-utility"
Cohesion: 0.18
Nodes (10): Accepted (not re-litigated), Coverage, CR-0005 [minor] [new] inspect reads podman secrets from a top-level Secrets key, CR-0006 [minor] [new] quadlet.Environment leaves a dollar sign for systemd to expand, Critical review - go-deploy-utility, Dynamic checks, Fixed since last report, Summary (+2 more)

### Community 124 - "7. Coverage of what A and B write today"
Cohesion: 0.25
Nodes (9): Join(), 7.1 A, compose (internal/dockergen/dockergen.go), 7.2 A, quadlet (internal/podmangen/podmangen.go), 7.3 A, Kubernetes (internal/deploy/deploy.go), 7.4 B, compose (internal/render/render.go), 7.5 B, quadlet (internal/render/render.go), 7.6 B, Kubernetes (internal/k8s, internal/render), 7.7 Lines no field covers (+1 more)

### Community 125 - "build"
Cohesion: 0.33
Nodes (6): build, CR-0018 [minor] [new] cov truncates cov.log before the previous total can be compared, CR-0019 [minor] [new] dev.ps1 and dev.sh disagree on cov exit status, task-name matching and timestamp culture, CR-0020 [nit] [new] dev-all pin edits both tools with no clean-tree or branch check and can stop half way, CR-0021 [nit] [new] dev-all.sh needs bash 4 but does not check for it, CR-0022 [nit] [new] The module zip carries graphify-out and docs/handoff, 77 percent of its bytes

### Community 126 - "Printable"
Cohesion: 0.50
Nodes (4): Printable(), CR-0024 [nit] [new] inspect.Printable keeps invisible format characters that execguard refuses, observability, N27. Which package holds `Printable`

### Community 127 - "13. A watch loop stops on an error no retry can fix"
Cohesion: 0.40
Nodes (5): 13. A watch loop stops on an error no retry can fix, Decided, Goal, Scope, Undecided

### Community 128 - ".ExitCode"
Cohesion: 0.31
Nodes (7): N3. What exit code means when a child is killed by a signal, N4. `exitcode.ChildStatus` stays or goes private, N5. What `Result` holds when one operation runs two commands, ChildStatus(), Code(), TestExitedCarriesTheStatus(), exitedError

### Community 129 - "9. Reuse by other tools"
Cohesion: 0.50
Nodes (4): 9.1 Where a new tool stands, 9.2 Gaps beyond code, 9.3 Steps, in order, 9. Reuse by other tools

### Community 132 - "nsgate.go"
Cohesion: 0.13
Nodes (21): CR-0003 [major] [new] Namespace gate lists only all, PVCs, Secrets and ConfigMaps, so a namespace holding other kinds is offered for deletion, 3. The questions asked, N49. How the namespace check lists what is in a namespace, N52. The module refuses to delete a protected namespace itself, N55. `Object` moves to `kube`, and `Occupants` takes and returns `Object`, 1. Ownership labels on every artifact, Decided, Goal (+13 more)

### Community 134 - "Appendix A: research notes (licensing and shared module)"
Cohesion: 0.17
Nodes (10): A.1 Facts that shape the answer, A.2 Enforcement options, weakest to strongest, A.3 Key format and verification (options 1 and 2), A.4 Where the key comes from, A.5 Where the gate plugs in, A.6 Shared module, A.7 Code the two repos could share (synergy), A.8 Shared module: layout and GitHub mechanics (+2 more)

### Community 135 - "3. Alternatives"
Cohesion: 0.25
Nodes (8): 3.1 Keep today's script (baseline), 3.2 One-shot init service decoding into a tmpfs-backed named volume, 3.3 PEM instead of PKCS12, 3.4 `secrets:` with `file:` from an in-memory host location, 3.5 Newer Docker Compose features that carry binary, 3.6 Letting Spring decode base64 itself, 3.7 Variants of the baseline (mine), 3. Alternatives

### Community 137 - "E25. The list of inherent differences"
Cohesion: 0.67
Nodes (3): E25. The list of inherent differences, No decision needed, Settled by the rulings

### Community 138 - "K18. Kinds and fields nobody uses yet"
Cohesion: 0.67
Nodes (3): K18. Kinds and fields nobody uses yet, No decision needed, Settled by the rulings

## Knowledge Gaps
- **3 isolated node(s):** `NO_COLOR`, `github.com/hafio/go-deploy-utility`, `github.com/hafio/go-deploy-utility/docs/review`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 595 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **11 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `To do` connect `To do` to `nsgate.go`, `Check`, `kube.go`, `10. One deploy digest for podman units`, `11. Resolve and pin the kube context`, `14. One check for the log tail count`, `15. Dev scripts build the pinned module unless asked for the checkout`, `17. A readiness wait for OnDelete StatefulSets`, `18. Kubernetes objects a config no longer names are removed`, `19. One shape for the platform sections of the env file`, `3. One step order for deploy and remove on every platform`, `6. Every artifact states its network mode`, `7. One atomic write for files a tool installs`, `8. One gate for the test catalogue`, `9. Remove is idempotent on every platform`, `2. One guideline for expansion in config values`, `Runner`, `todo.md`, `16. One behaviour for stale podman secrets`, `13. A watch loop stops on an error no retry can fix`?**
  _High betweenness centrality (0.137) - this node is a cross-community bridge._
- **Are the 153 inferred relationships involving `6.3 Inventory` (e.g. with `.Entries()` and `.Expand()`) actually correct?**
  _`6.3 Inventory` has 153 INFERRED edges - model-reasoned connections that need verification._
- **What connects `NO_COLOR`, `github.com/hafio/go-deploy-utility`, `github.com/hafio/go-deploy-utility/docs/review` to the rest of the system?**
  _3 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `Spec` be split into smaller, more focused modules?**
  _Cohesion score 0.08095238095238096 - nodes in this community are weakly interconnected._
- **Why does `Runner` connect `Runner` to `runner_test.go`, `nsgate.go`, `noticetest_test.go`, `exitcode_test.go`, `kube.go`, `rbac.go`, `containercli.go`, `runnertest.go`, `Cmd`, `go_pkg_strings`, `Decisions on the 2026-11-11 critical review`, `6.3 Inventory`, `Prompter`, `go_pkg_fmt`, `go_pkg_os`, `To do`, `runnertest_test.go`, `inspect.go`, `exitcode, exitcode_test.go`?**
  _High betweenness centrality (0.132) - this node is a cross-community bridge._
- **Are the 141 inferred relationships involving `Package layout and build order` (e.g. with `File` and `.Render()`) actually correct?**
  _`Package layout and build order` has 141 INFERRED edges - model-reasoned connections that need verification._
- **Should `runner_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.11422527763088314 - nodes in this community are weakly interconnected._