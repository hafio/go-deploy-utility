# Graph Report - go-deploy-utility  (2026-12-10)

## Corpus Check
- 244 files · ~597,402 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 29 file(s) not represented in the graph (top: .golden 26, (none) 3)

## Summary
- 3459 nodes · 15228 edges · 145 communities (137 shown, 8 thin omitted)
- Extraction: 66% EXTRACTED · 34% INFERRED · 0% AMBIGUOUS · INFERRED: 5142 edges (avg confidence: 0.92)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `91d5801c`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- dev.sh
- FieldError
- runner_test.go
- containercli, containercli_test.go, client_test.go, list_test.go, inspect_client_test.go, stats_test.go, endpoint_test.go, compose_test.go, lifecycle_test.go, exec_test.go, target_test.go, pull_test.go
- dev.ps1
- noticetest_test.go
- prompter_test.go
- Client
- EscapePercent
- handoff/README.md
- github.com/hafio/go-deploy-utility
- go_pkg_fmt
- Str
- containercli/client_test.go
- execguard_test.go
- ParseImage
- artifacttest.go
- nsgate_test.go
- 3. Renderers
- 6.3 Inventory
- go-deploy-utility
- Package layout and build order
- watch_test.go
- Plan review findings, 2026-11-13
- context.Context
- dev-all.sh
- R4 tests
- Tests
- testing.T
- dev-all.ps1
- core_test.go
- docInfo
- Exported names
- R3a tests
- systemd, systemd_test.go, client_test.go, state_test.go, show_test.go, linger_test.go, grammar_test.go
- Package layout and build order
- Spec
- 3. The description (Go sketch)
- Tests by package
- abbrev_test.go
- TestAssertPassesQuietly
- Env-file keys
- Quote
- go_pkg_strings
- attach_test.go
- 11. Resolve and pin the kube context
- rows
- 14. One check for the log tail count
- Check
- .Run
- 18. Kubernetes objects a config no longer names are removed
- Surface review findings, 2026-11-15
- charset.go
- 2.5 kube.Client (kubectl or oc)
- 6. Every artifact states its network mode
- 2. Operations
- 8. One gate for the test catalogue
- 9. Remove is idempotent on every platform
- QuoteDollar
- The Kubernetes documents
- Spec
- Shared deployment API (design note)
- github.com/hafio/go-deploy-utility/docs/review
- fail
- 2.2 containercli.Client (docker, podman, nerdctl engines and compose)
- 2. One table per secret type
- Error
- The compose file
- The quadlet unit
- go_pkg_os
- 1. Tool A: solmq-conn-util
- inspect.go
- .composeRun
- Notice
- 2.3 podman.Client
- 2.4 systemd.Client
- healthy
- 1. Exported surface
- R3b tests
- Tests by package
- Docker delivery of tool-created TLS stores: is the script still the right way
- One catalogue (consolidation draft, 2026-11-17)
- 3.2 quadlet
- Smoke checks
- clientcore.Core
- Plan R1: the workload package and its core checks
- ValidKubeRestart
- 6.3 Inventory
- Prompter
- T5 to T9 (less detail, see "Order of parts")
- Appendix C: deferred code stages (not in this plan, separate approval)
- Surface review, 2026-11-15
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
- nsgate.go
- Config
- Seq
- Spec
- 7. Coverage of what A and B write today
- 19. One shape for the platform sections of the env file
- Handoff: aligning solmq-conn-util and solace-util on Docker, Podman and Kubernetes
- 3. One step order for deploy and remove on every platform
- 7. One atomic write for files a tool installs
- Runner
- compose_test.go
- Environment
- posture_test.go
- Shared by all three renderers
- Decisions on the 2026-11-11 critical review
- developer.md
- Result
- 10. One deploy digest for podman units
- 15. Dev scripts build the pinned module unless asked for the checkout
- 3. Alternatives
- 2. Per client (conventions, then each client)
- noticetest.go
- 5. One diff helper for golden tests
- Client
- E25. The list of inherent differences
- Critical review - go-deploy-utility
- Client

## God Nodes (most connected - your core abstractions)
1. `Package layout and build order` - 233 edges
2. `6.3 Inventory` - 153 edges
3. `Result` - 120 edges
4. `No decision needed` - 117 edges
5. `containercli, containercli_test.go, client_test.go, list_test.go, inspect_client_test.go, stats_test.go, endpoint_test.go, compose_test.go, lifecycle_test.go, exec_test.go, target_test.go, pull_test.go` - 106 edges
6. `Client` - 104 edges
7. `Exported names` - 83 edges
8. `FieldError` - 79 edges
9. `Seq()` - 76 edges
10. `R5 tests` - 76 edges

## Surprising Connections (you probably didn't know these)
- `N21. Platform words (`kubernetes`, `docker`, `podman`) and their short forms` --references--> `Engine`  [INFERRED]
  docs/review/2026-11-15-surface-review-questions.md → containercli/containercli.go
- `4. Effect on what is decided` --references--> `ComposeDown()`  [INFERRED]
  docs/design/2026-11-15-shared-deploy-api.md → containercli/containercli.go
- `Not in this step` --references--> `Mount`  [INFERRED]
  docs/design/2026-11-27-plan-r2-writer.md → containercli/inspect/inspect.go
- `CR-0024 [nit] [new] inspect.Printable keeps invisible format characters that execguard refuses` --references--> `Printable()`  [INFERRED]
  docs/review/2026-11-11-critical-review.md → containercli/inspect/inspect.go
- `N27. Which package holds `Printable`` --references--> `Printable()`  [INFERRED]
  docs/review/2026-11-15-surface-review-questions.md → containercli/inspect/inspect.go

## Import Cycles
- 2-file cycle: `internal/clientcore/attach_test.go -> internal/clientcore/core_test.go -> internal/clientcore/attach_test.go`
- 2-file cycle: `internal/clientcore/core_test.go -> internal/clientcore/state_test.go -> internal/clientcore/core_test.go`
- 2-file cycle: `runner/print_test.go -> runner/result_test.go -> runner/print_test.go`
- 2-file cycle: `runner/print_test.go -> runner/setup_test.go -> runner/print_test.go`
- 2-file cycle: `runner/result_test.go -> runner/setup_test.go -> runner/result_test.go`
- 2-file cycle: `containercli/client_test.go -> containercli/compose_test.go -> containercli/client_test.go`
- 2-file cycle: `containercli/client_test.go -> containercli/endpoint_test.go -> containercli/client_test.go`
- 2-file cycle: `containercli/client_test.go -> containercli/exec_test.go -> containercli/client_test.go`
- 2-file cycle: `containercli/client_test.go -> containercli/inspect_client_test.go -> containercli/client_test.go`
- 2-file cycle: `containercli/client_test.go -> containercli/lifecycle_test.go -> containercli/client_test.go`
- 2-file cycle: `containercli/client_test.go -> containercli/list_test.go -> containercli/client_test.go`
- 2-file cycle: `containercli/client_test.go -> containercli/pull_test.go -> containercli/client_test.go`
- 2-file cycle: `containercli/client_test.go -> containercli/stats_test.go -> containercli/client_test.go`
- 2-file cycle: `containercli/compose_test.go -> containercli/endpoint_test.go -> containercli/compose_test.go`
- 2-file cycle: `containercli/compose_test.go -> containercli/exec_test.go -> containercli/compose_test.go`
- 2-file cycle: `containercli/compose_test.go -> containercli/inspect_client_test.go -> containercli/compose_test.go`
- 2-file cycle: `containercli/compose_test.go -> containercli/lifecycle_test.go -> containercli/compose_test.go`
- 2-file cycle: `containercli/compose_test.go -> containercli/list_test.go -> containercli/compose_test.go`
- 2-file cycle: `containercli/compose_test.go -> containercli/pull_test.go -> containercli/compose_test.go`
- 2-file cycle: `containercli/compose_test.go -> containercli/stats_test.go -> containercli/compose_test.go`

## Communities (145 total, 8 thin omitted)

### Community 0 - "dev.sh"
Cohesion: 0.19
Nodes (19): c(), expand(), finish(), log_begin(), NO_COLOR, run(), dev.sh script, die() (+11 more)

### Community 1 - "FieldError"
Cohesion: 0.09
Nodes (30): nfsServer(), ParseSeconds(), seconds(), TestParseSeconds(), ParsePort(), portNumber(), portRange(), TestParsePort() (+22 more)

### Community 2 - "runner_test.go"
Cohesion: 0.06
Nodes (90): cicd, CR-0015 [minor] [new] No gate runs before a tag exists, and for a Go module the tag is the release, CR-0016 [minor] [new] CI never runs the tests under the race detector, CR-0017 [minor] [new] Dev scripts and ci.yml have fallen behind the dev-script contract, N2. The three capture helpers `Combined`, `Split`, `Output`, N72. Test helpers beyond `Fake`, runner, runner_test.go, runner/runnertest, runnertest_test.go (+82 more)

### Community 3 - "containercli, containercli_test.go, client_test.go, list_test.go, inspect_client_test.go, stats_test.go, endpoint_test.go, compose_test.go, lifecycle_test.go, exec_test.go, target_test.go, pull_test.go"
Cohesion: 0.09
Nodes (71): New(), always(), asError(), assertNoMarker(), assertRefused(), dockerRig(), TestCheckName(), TestComposeVersionFailureIsUnsupported() (+63 more)

### Community 4 - "dev.ps1"
Cohesion: 0.22
Nodes (12): Get-Log(), Get-Now(), Invoke-Logged(), Task-build(), Task-cov(), Task-graphify(), Task-scan(), Task-test() (+4 more)

### Community 5 - "noticetest_test.go"
Cohesion: 0.27
Nodes (24): notice/noticetest, noticetest_test.go, AssertASCII(), Check(), block(), generated(), handWritten(), TestAssertASCIIRejectsControlAndNonASCII(), TestAssertHelpers() (+16 more)

### Community 6 - "prompter_test.go"
Cohesion: 0.13
Nodes (25): TestLineReusesBufferedReader(), TestPromptYes(), TestPromptYesNo(), IsNotTerminal(), New(), TestAskNonTerminalNeverWrites(), TestAskUnansweredIsNotAnError(), TestGateCustomNoPromptFlagAndDoing() (+17 more)

### Community 7 - "Client"
Cohesion: 0.14
Nodes (23): Client, answerless(), cancelled(), checkContainerName(), checkContext(), ended(), failedAs(), notRun() (+15 more)

### Community 8 - "EscapePercent"
Cohesion: 0.05
Nodes (41): EscapePercent(), 1. Facts this review settled, 2.1 Across the three plans, 2.2 Labels: gdu 1, 16, 18, 2.3 gdu 10, deploy digest, 2.5 gdu 6, 7, 9, 11 to 14, 17, 2.6 Dev scripts and init-devops, 2.7 A's file (+33 more)

### Community 12 - "go_pkg_fmt"
Cohesion: 0.20
Nodes (24): The core (`internal/clientcore`) and what T1 adds to `runner`, N4. `exitcode.ChildStatus` stays or goes private, exitcode, exitcode_test.go, childExitError, AsUsage(), ChildExit(), ChildStatus(), Code() (+16 more)

### Community 13 - "Str"
Cohesion: 0.12
Nodes (32): antiAffinity(), brokerSpec(), noBody(), writeWord(), metaEntry(), nameEntries(), quantity(), checkExtras() (+24 more)

### Community 14 - "containercli/client_test.go"
Cohesion: 0.13
Nodes (33): assertArgvs(), dockerArgv(), newRig(), podmanArgv(), podmanRig(), sessionEnv(), TestComposeCores(), TestComposeVersionOnPodmanIsUnsupportedBeforeAnyRun() (+25 more)

### Community 16 - "execguard_test.go"
Cohesion: 0.08
Nodes (61): What goes private, and when, build, conventions, CR-0002 [minor] [new] execguard accepts a flag value that makes the allowed binary run a file beside the env file, CR-0007 [nit] [new] cmd, stdin, shQuote and Upload are duplicated across the builder packages, CR-0008 [nit] [new] dev-all discovers sibling tasks by scraping their dev scripts with two different regexes, CR-0018 [minor] [new] cov truncates cov.log before the previous total can be compared, CR-0019 [minor] [new] dev.ps1 and dev.sh disagree on cov exit status, task-name matching and timestamp culture (+53 more)

### Community 17 - "ParseImage"
Cohesion: 0.15
Nodes (13): isAlnum(), ParseImage(), TestImageCheck(), TestParseImage(), TestParseImageRefuses(), validDigest(), validRegistry(), validRepository() (+5 more)

### Community 18 - "artifacttest.go"
Cohesion: 0.14
Nodes (34): unitLine, CheckAbsent(), CheckComposePosture(), checkComposeSecret(), CheckQuadletKeys(), CheckQuadletPosture(), CheckSecretTargets(), composeSecretItems() (+26 more)

### Community 19 - "nsgate_test.go"
Cohesion: 0.40
Nodes (14): kube/nsgate, nsgate_test.go, listing(), obj(), occupants(), TestDeleteProbe(), TestListArgv(), TestOccupantsCountsForeignObjects(), TestOccupantsDiscountsClusterDefaults() (+6 more)

### Community 20 - "3. Renderers"
Cohesion: 0.12
Nodes (16): 3.1 compose, 3.3 kubernetes, 3. Renderers, compose: census notes, compose: differences, compose: extras, compose: model, compose: owner questions (+8 more)

### Community 22 - "6.3 Inventory"
Cohesion: 0.11
Nodes (44): 10. Rulings after the surface review, 3.4 Catalogue, 7. Open points, T7: `kube.Client` part 1 (catalogue 2.5), What each part changes in A and B, 2.4 gdu 2, 3, 4, 2. Rulings needed, in order, 4. Defects found on the way (+36 more)

### Community 23 - "go-deploy-utility"
Cohesion: 0.33
Nodes (6): Development, go-deploy-utility, Licence, Packages, Status, Using it

### Community 24 - "Package layout and build order"
Cohesion: 0.11
Nodes (63): CheckKubernetesOwnership(), CheckKubernetesPosture(), KubernetesWidening(), mountProblems(), CheckContainerPath(), ValidDataKey(), ValidKubeCPU(), Join() (+55 more)

### Community 25 - "watch_test.go"
Cohesion: 0.11
Nodes (24): watch, watch_test.go, fakeInfo, Options, loop(), LoopFrames(), section(), clock(), run() (+16 more)

### Community 26 - "Plan review findings, 2026-11-13"
Cohesion: 0.06
Nodes (31): Answers, Answers, Answers, Answers, Answers, Answers, Answers, Dev scripts, CI and init-devops; gdu 15 (+23 more)

### Community 27 - "context.Context"
Cohesion: 0.14
Nodes (4): boundContainer, logsArgs(), AttachOptions, LogOptions

### Community 28 - "dev-all.sh"
Cohesion: 0.41
Nodes (12): is_tag(), known(), name(), notice(), notice_end(), pin(), required(), resolve() (+4 more)

### Community 29 - "R4 tests"
Cohesion: 0.08
Nodes (64): hashWithout(), TestDigestDeterministic(), TestDigestIndependentOfKeyAndEnvVar(), TestDigestIsHashOfUnitWithoutDigestLine(), TestDigestMovesWithEveryInput(), TestDigestOfGolden(), TestDigestWithoutKey(), TestExtrasAllowed() (+56 more)

### Community 30 - "Tests"
Cohesion: 0.14
Nodes (46): dataEntries(), block(), TestBlockComposeMarkers(), TestBlockEmptyLinesCarryNoIndent(), TestBlockIndentIndicator(), TestBlockKubernetesNoKeep(), TestBlockRefusals(), TestBlockRefusalsMatchCheckInlineText() (+38 more)

### Community 31 - "testing.T"
Cohesion: 0.06
Nodes (64): TestEngineTitle(), Exec(), List(), Restart(), Stop(), TestByImage(), TestComposeUpAndDown(), TestExec() (+56 more)

### Community 32 - "dev-all.ps1"
Cohesion: 0.38
Nodes (9): Get-Name(), Get-NoticeEnd(), Get-Required(), Invoke-Pin(), Invoke-Resolve(), Die(), Sync-Parity(), Show-Notice() (+1 more)

### Community 33 - "core_test.go"
Cohesion: 0.09
Nodes (59): countW, rig, signalled, TestPrintable(), docs/test.md rows (T1), T1 least privilege, T1 tests, internal/clientcore, core_test.go, state_test.go (+51 more)

### Community 34 - "docInfo"
Cohesion: 0.08
Nodes (30): identProblems(), validAPIVersion(), validKind(), controller(), replicaProblems(), jobEntries(), runProblems(), flatten() (+22 more)

### Community 35 - "Exported names"
Cohesion: 0.04
Nodes (50): ValidName(), LogOptions, Spec.Name, Exported names, Group: confirm, abbrev, watch and platform words, Group: containercli, inspect, the compose and quadlet helpers and artifacttest, Group: kube, nsgate and rbac, Group: notice, noticetest and paritydoc (+42 more)

### Community 36 - "R3a tests"
Cohesion: 0.14
Nodes (36): configsAt(), mountsAt(), secretsAt(), TestCheckTargets(), TestCheckTargetsNoPathEchoed(), TestConfigCheck(), TestMountCheck(), TestSecretCheck() (+28 more)

### Community 37 - "systemd, systemd_test.go, client_test.go, state_test.go, show_test.go, linger_test.go, grammar_test.go"
Cohesion: 0.12
Nodes (47): Tests (`systemd/client_test.go`, `state_test.go`, ...), systemd, systemd_test.go, client_test.go, state_test.go, show_test.go, linger_test.go, grammar_test.go, New(), asError(), assertCall(), assertRefused(), badUnits(), newRig() (+39 more)

### Community 38 - "Package layout and build order"
Cohesion: 0.09
Nodes (49): CheckValue(), IsControl(), IsInvisible(), IsSpace(), ByImage(), EngineHint(), HasName(), InfoError() (+41 more)

### Community 39 - "Spec"
Cohesion: 0.10
Nodes (26): Setting, checkExtras(), flatten(), labelsNode(), plainKey(), serviceNode(), topNodes(), ValidProject() (+18 more)

### Community 40 - "3. The description (Go sketch)"
Cohesion: 0.10
Nodes (42): CheckSecretName(), TestCheckSecretName(), kubeQuantity(), kubeSuffixes(), sizeCheck(), ValidCPUSet(), ValidMemory(), ValidShmSize() (+34 more)

### Community 41 - "Tests by package"
Cohesion: 0.36
Nodes (13): envref, envref_test.go, env(), ref(), TestCheckBothSet(), TestCheckInvalidName(), TestCheckReferenceForm(), TestMessagesNeverCarryTheValue(), TestRefWiringErrors() (+5 more)

### Community 42 - "abbrev_test.go"
Cohesion: 0.21
Nodes (21): checkShort(), New(), mustPanic(), sample(), TestAccessorsReturnCopies(), TestDigitsAreAllowed(), TestEntriesCloneKeepsNilShort(), TestExpandResolvesBothSpellings() (+13 more)

### Community 43 - "TestAssertPassesQuietly"
Cohesion: 0.13
Nodes (26): recorder, AssertAbsent(), AssertComposePosture(), AssertKubernetesOwnership(), AssertKubernetesPosture(), AssertQuadletKeys(), AssertQuadletPosture(), AssertSecretTargets() (+18 more)

### Community 44 - "Env-file keys"
Cohesion: 0.08
Nodes (25): E10. B's operator pull Secret when the broker's is "existing", E11. B's admin password together with "existing", E12. Memory and CPU: one key name, two unit grammars, E13. Placement keys on Kubernetes, E14. Spread and B's always-on anti-affinity, E15. The Service block on Kubernetes, E16. A gains `docker.compose`; command keys take a list, E17. Which programs `docker.command` and `docker.compose` may name (+17 more)

### Community 45 - "Quote"
Cohesion: 0.23
Nodes (8): Quote(), TestQuote(), blockProblem(), dataKeyProblem(), dotted(), keywordKeyProblem(), validVarName(), emitter

### Community 46 - "go_pkg_strings"
Cohesion: 0.05
Nodes (190): kubeDoc, podParts, checkContainers(), checkPod(), countLine(), indented(), indentOf(), kubeDocs() (+182 more)

### Community 47 - "attach_test.go"
Cohesion: 0.41
Nodes (11): events, Tests, sessionCore(), sessionFake(), sessionOptions(), TestAttachNeverStartedIsErrNotStarted(), TestAttachRefusesMissingFile(), TestAttachRefusesTTYWithoutStdin() (+3 more)

### Community 48 - "11. Resolve and pin the kube context"
Cohesion: 0.33
Nodes (6): 11. Resolve and pin the kube context, Decided, Goal, Scope, Today, Undecided

### Community 49 - "rows"
Cohesion: 0.09
Nodes (27): limitValue(), ParseLimit(), refusedLimits(), sinkSize(), TestParseLimit(), TestParseLimitRefuses(), TestUlimitCheck(), TestUlimitNames() (+19 more)

### Community 50 - "14. One check for the log tail count"
Cohesion: 0.33
Nodes (6): 14. One check for the log tail count, Decided, Goal, Scope, Today, Undecided

### Community 51 - "Check"
Cohesion: 0.16
Nodes (24): Open point 22: when each tool adopts, Road to the breaking tag, The ordering constraint, What "ready" means per tool, N70. `paritydoc.CheckFile`, N71. The parity page for a third tool, paritydoc, paritydoc_test.go, Body() (+16 more)

### Community 52 - ".Run"
Cohesion: 0.10
Nodes (24): IsCharDevice(), StdinIsTerminal(), Docs edits across the whole plan, docs, smoke, least privilege, Executor and order of work per part, Files and names, Packages and imports (review item 5, for the clients), Plan T: the clients (+16 more)

### Community 53 - "18. Kubernetes objects a config no longer names are removed"
Cohesion: 0.33
Nodes (6): 18. Kubernetes objects a config no longer names are removed, Decided, Goal, Scope, Today, Undecided

### Community 54 - "Surface review findings, 2026-11-15"
Cohesion: 0.18
Nodes (11): 4.1 Alignment, 4.2 Owner questions, 4.3 Notes, 4.4 Verifier, 4. Env keys (gdu 19), 5. Critic, Contradictions, Gaps (+3 more)

### Community 55 - "charset.go"
Cohesion: 0.29
Nodes (8): TestCheckValue(), TestCheckValueNoEcho(), TestIsControl(), TestIsControlNEL(), TestIsInvisible(), TestIsSpace(), TestUnsafeChars(), charset, charset_test.go

### Community 56 - "2.5 kube.Client (kubectl or oc)"
Cohesion: 0.10
Nodes (20): 2.5 kube.Client (kubectl or oc), Apply, Delete, CheckSecretKeys (new, Secrets decision 2026-11-27; working name), DeleteNamed (replaces DeletePod), DeleteNamespace, Exec, ExecOutput, Attach, Get, ListLabelled (decided only: gdu 18) (+12 more)

### Community 57 - "6. Every artifact states its network mode"
Cohesion: 0.33
Nodes (6): 6. Every artifact states its network mode, Decided, Goal, Scope, Today, Undecided

### Community 58 - "2. Operations"
Cohesion: 0.22
Nodes (9): 2.1 Client methods, 2.2 Gaps: common operations no catalogue method covers, 2.3 Catalogue methods neither tool needs, 2.4 Operations both tools build locally, 2.5 Operations only one tool runs, 2.6 Owner questions, 2.7 Census notes, 2.8 Verifier (+1 more)

### Community 59 - "8. One gate for the test catalogue"
Cohesion: 0.33
Nodes (6): 8. One gate for the test catalogue, Decided, Goal, Scope, Today, Undecided

### Community 60 - "9. Remove is idempotent on every platform"
Cohesion: 0.33
Nodes (6): 9. Remove is idempotent on every platform, Decided, Goal, Scope, Today, Undecided

### Community 61 - "QuoteDollar"
Cohesion: 0.22
Nodes (11): QuoteDollar(), TestQuoteDollar(), TestQuoteMatchesComposeQuote(), 5.1 YAML sinks (compose, Kubernetes), 5.2 Quadlet lines (Q3, Q4), 5.3 Compose order (C1), 5.4 Kubernetes order, 5.5 Errors (S8) (+3 more)

### Community 62 - "The Kubernetes documents"
Cohesion: 0.10
Nodes (21): K10. Instance label of the operator's pull Secret, K11. Registry key when the image names none, K12. A's own affinity block, K13. A dollar sign in exec probes, K14. How the Secret file mode is written, K15. One list of what a manifest writes, K16. The size limit of one applied object, K17. Volume sources other than NFS (+13 more)

### Community 63 - "Spec"
Cohesion: 0.19
Nodes (17): quadletKeySince(), topLevel(), checkObjectName(), checkTarget(), quadletTarget(), TestQuadletTargets(), CheckMountSource(), TestCheckMountSource() (+9 more)

### Community 64 - "Shared deployment API (design note)"
Cohesion: 0.12
Nodes (17): 1. Direction, 2. What each tool repeats today, 3.1 One client per command family, 3.2 Output and results, 3.3 Rules for an executor, 3.5 What stays in each tool, 3.6 Example, 3. Shape (+9 more)

### Community 66 - "fail"
Cohesion: 0.10
Nodes (42): selectorProblems(), checkSchedule(), scheduleMacros(), annotationProblems(), fail(), nameProblem(), scopeProblem(), nfsPath() (+34 more)

### Community 67 - "2.2 containercli.Client (docker, podman, nerdctl engines and compose)"
Cohesion: 0.12
Nodes (16): 2.2 containercli.Client (docker, podman, nerdctl engines and compose), ComposeDown, ComposeUp, ComposeVersion (new, ruling 6), CopyTo, CopyFrom (new, ruling 6), Exec, ExecOutput, Attach (ruling 5), Info, Inspect (+8 more)

### Community 68 - "2. One table per secret type"
Cohesion: 0.14
Nodes (14): 1. Purpose and the proposed rule, 2.1 Kubernetes credentials (A connection credentials; B admin, monitor, psk), 2.2 Kubernetes image pull (broker or connector namespace), 2.3 B operator `regcred` (A has no operator), 2.4 TLS (A stores Secret and per-store existing Secrets; B server TLS), 2.5 B additional users, 2.6 Docker compose secrets (both), 2.7 Podman secrets (both) (+6 more)

### Community 69 - "Error"
Cohesion: 0.22
Nodes (7): cancelled(), Classify(), Error, kinds(), TestErrorIsKind(), notStarted(), unanswered()

### Community 70 - "The compose file"
Cohesion: 0.14
Nodes (14): C10. Inline text that does not end in exactly one newline, C11. One service per file, C12. Named volumes and other networks, C1. One order of keys in the file, C2. B's word "bridge" would move every deploy to docker's shared bridge, C3. Read-only root and how compose hands over secrets, C4. Does the project network carry labels, C5. A secret or config target must not sit under a mount (+6 more)

### Community 71 - "The quadlet unit"
Cohesion: 0.13
Nodes (15): No decision needed, Q10. First line of the unit, Q11. `WantedBy` follows rootful or rootless, Q1. How B gets its `[Service]` limit lines, Q2. The compare of the installed unit stays beside the digest label, Q3. Line order inside the unit, Q4. Which lines are written quoted, and what is escaped where, Q5. File mode of the installed unit: 0600 or 0644 (+7 more)

### Community 72 - "go_pkg_os"
Cohesion: 0.10
Nodes (22): seams, internal/terminal, terminal_test.go, terminal_linux_test.go, console_windows_test.go, newCore(), isTerminal(), notTerminal(), EnableVT(), EnableVT(), IsTerminal() (+14 more)

### Community 73 - "1. Tool A: solmq-conn-util"
Cohesion: 0.14
Nodes (14): 1. Tool A: solmq-conn-util, 2. Tool B: solace-util, 3. Moves, 4. The owner's answers (2026-11-18), 5. Still open, A: docker, A: image, A: kubernetes (+6 more)

### Community 74 - "inspect.go"
Cohesion: 0.14
Nodes (26): Decode(), DecodeImages(), Find(), TestContainersArgv(), TestDecodeDocker(), TestDecodeHealthSpellings(), TestDecodeImages(), TestDecodeImagesRefuses() (+18 more)

### Community 75 - ".composeRun"
Cohesion: 0.36
Nodes (5): CheckName(), checkCompose(), ComposeOptions, composeArgs(), upArgs()

### Community 76 - "Notice"
Cohesion: 0.23
Nodes (18): N63. The version command's output block, notice, notice_test.go, checkCovers(), checkKind(), checkName(), Notice, New(), Short() (+10 more)

### Community 78 - "2.3 podman.Client"
Cohesion: 0.22
Nodes (9): 2.3 podman.Client, CreateSecret, IDMap, RemoveSecrets, Run, Output, SecretIDs (decided only: gdu 10), SecretLabels (decided only: gdu 16), SecretMatches (+1 more)

### Community 79 - "2.4 systemd.Client"
Cohesion: 0.22
Nodes (9): 2.4 systemd.Client, DaemonReload, Linger, EnableLinger, LoadState (decided only: gdu 9), NRestarts, Run, Output, Show (new, ruling 6), Start, Stop, Restart (+1 more)

### Community 80 - "healthy"
Cohesion: 0.47
Nodes (5): healthy(), TestHealthCheck(), TestHealthQuadletRefusesShellCharacters(), TestHealthRetriesEchoesTheNumber(), health_test.go

### Community 81 - "1. Exported surface"
Cohesion: 0.17
Nodes (12): 1. Exported surface, exitcode, exitcode: placement, exitcode: signatures, Verifiers for the cli group, Verifiers for the containerart group, Verifiers for the containercli group, Verifiers for the docs group (+4 more)

### Community 82 - "R3b tests"
Cohesion: 0.10
Nodes (50): File, golden, TestExtrasAEntrypointCommandTmpfs(), TestExtrasAllowed(), TestExtrasDenied(), TestExtrasDuplicateKey(), TestExtrasEmptyAndBadNodes(), TestExtrasKeyGrammar() (+42 more)

### Community 83 - "Tests by package"
Cohesion: 0.06
Nodes (78): T5: `rootless.Host` and the pure refusals (ruling 7, catalogue 5), T5 settled at its go-ahead (2026-12-09), N38. Does the session repair reach podman commands too, N41. The sub-id refusal: one function, and the range size, T5: `rootless.Host` (not yet run), internal/build, build_test.go, rootless, host_test.go, rootless, refusal_test.go (+70 more)

### Community 84 - "Docker delivery of tool-created TLS stores: is the script still the right way"
Cohesion: 0.15
Nodes (12): 1. Purpose, 2.1 Where the store comes from, 2.2 The docker mechanism, 2.3 Who reads the stores in this connector, 2.4 The other platforms, 2.5 Facts that matter for the comparison, 2. Today, 4. Side by side (+4 more)

### Community 85 - "One catalogue (consolidation draft, 2026-11-17)"
Cohesion: 0.33
Nodes (6): 1. Purpose, 3. The 13 gap operations (findings 2.2), 4. Methods neither tool needs today (findings 2.3), 5. Host facts (ruling 7), 6. Exported names that go private, move or change, One catalogue (consolidation draft, 2026-11-17)

### Community 86 - "3.2 quadlet"
Cohesion: 0.33
Nodes (6): 3.2 quadlet, quadlet: census notes, quadlet: differences, quadlet: extras, quadlet: model, quadlet: owner questions

### Community 87 - "Smoke checks"
Cohesion: 0.15
Nodes (13): Environment, R3: the compose renderer (not yet run), R4: the quadlet renderer (not yet run), R5: the Kubernetes renderer (not yet run), Runs, S7: redeploy asks before any write (not yet run), S8: the shared watch loop (not yet run), S9: kube, rbac and the namespace gate (not yet run) (+5 more)

### Community 88 - "clientcore.Core"
Cohesion: 0.22
Nodes (7): class, Cmd, echoes(), envKeys(), lastLine(), notStarted(), notFoundRule()

### Community 89 - "Plan R1: the workload package and its core checks"
Cohesion: 0.33
Nodes (6): Docs in the same step, Gates (the owner runs them), Package, Plan R1: the workload package and its core checks, Tests, Why this step first

### Community 90 - "ValidKubeRestart"
Cohesion: 0.53
Nodes (6): kubeKinds(), kubeRestartWords(), TestValidKubeRestart(), TestValidKubeRestartEmptyPerKind(), ValidKubeRestart(), R5b settled at its go-ahead (2026-12-06)

### Community 91 - "6.3 Inventory"
Cohesion: 0.07
Nodes (53): Set, composeCmd(), ComposeDown(), ComposeUp(), Info(), Logs(), Start(), TestBuildersCopyInputs() (+45 more)

### Community 92 - "Prompter"
Cohesion: 0.09
Nodes (26): countingReader, Form, Line(), Yes(), YesNo(), NotTerminalError, Options, Prompter (+18 more)

### Community 93 - "T5 to T9 (less detail, see "Order of parts")"
Cohesion: 0.67
Nodes (3): T5 to T9 (less detail, see "Order of parts"), T8: `kube.Client` part 2, T9: `rbac.Run` and `nsgate.Read`

### Community 94 - "Appendix C: deferred code stages (not in this plan, separate approval)"
Cohesion: 0.10
Nodes (20): A.1 Facts that shape the answer, A.2 Enforcement options, weakest to strongest, A.3 Key format and verification (options 1 and 2), A.4 Where the key comes from, A.5 Where the gate plugs in, A.6 Shared module, A.8 Shared module: layout and GitHub mechanics, Align docker, podman and kubernetes behaviour across solmq-conn-util and solace-util (+12 more)

### Community 95 - "Surface review, 2026-11-15"
Cohesion: 0.29
Nodes (7): 1. Verdict, 3.2 Operations, 3.4 Env keys, 3. What each stream found, 5. Not verified, 6. Next work, Surface review, 2026-11-15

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

### Community 117 - "nsgate.go"
Cohesion: 0.09
Nodes (32): Adding a package, Adoption order, Dev tasks, Developer guide, Rules for shared code, CR-0001 [minor] [new] Exported API with no consumer in either tool, N24. `watch.Sleep`, N49. How the namespace check lists what is in a namespace (+24 more)

### Community 120 - "Config"
Cohesion: 0.15
Nodes (16): mountLine(), fullConfigs(), configKeyOf(), CheckTargets(), targetProblems(), under(), configKey(), R3a coverage (+8 more)

### Community 121 - "Seq"
Cohesion: 0.08
Nodes (86): Tests, N47. A single call that resolves the whole podman scope, N48. Does `QuadletDir` stay in `podman`, podman, podman_test.go, client_test.go, secret_test.go, labels_test.go, idmap_test.go, unshare_test.go, New(), asError(), assertArgvs(), assertRefused() (+78 more)

### Community 123 - "Spec"
Cohesion: 0.12
Nodes (26): checkDescription(), limitValue(), mountLine(), escapeQuoted(), percent(), sectionIndex(), sectionName(), 11. Answers to the detail questions (+18 more)

### Community 124 - "7. Coverage of what A and B write today"
Cohesion: 0.33
Nodes (6): 7.1 A, compose (internal/dockergen/dockergen.go), 7.2 A, quadlet (internal/podmangen/podmangen.go), 7.4 B, compose (internal/render/render.go), 7.5 B, quadlet (internal/render/render.go), 7.7 Lines no field covers, 7. Coverage of what A and B write today

### Community 125 - "19. One shape for the platform sections of the env file"
Cohesion: 0.33
Nodes (6): 19. One shape for the platform sections of the env file, Decided, Goal, Scope, Today, Undecided

### Community 126 - "Handoff: aligning solmq-conn-util and solace-util on Docker, Podman and Kubernetes"
Cohesion: 0.12
Nodes (15): 2. State at export, 3. House rules that bind the next session, 4. Decisions already taken, 5.1 Same in both (the contract), 5.2 Different by policy, 5. Exact similarities and differences, 6.1 Repo A, solmq-conn-util, 6.3 Not scanned or not verified (+7 more)

### Community 127 - "3. One step order for deploy and remove on every platform"
Cohesion: 0.33
Nodes (6): 3. One step order for deploy and remove on every platform, Decided, Goal, Scope, Today, Undecided

### Community 128 - "7. One atomic write for files a tool installs"
Cohesion: 0.33
Nodes (6): 7. One atomic write for files a tool installs, Decided, Goal, Scope, Today, Undecided

### Community 129 - "Runner"
Cohesion: 0.08
Nodes (25): Conventions, go-deploy-utility, Process, selfWrap, wrapped, T1 docs, T1 files and names, T1 smoke (not yet run) (+17 more)

### Community 130 - "compose_test.go"
Cohesion: 0.23
Nodes (19): Secret, Escape(), FlowList(), Quote(), ServiceSecrets(), goldenSecrets(), TestComposeQuoteEscapes(), TestEscape() (+11 more)

### Community 132 - "Environment"
Cohesion: 0.13
Nodes (27): Environment(), Escape(), TestEnvironmentIsAlwaysQuoted(), TestEscapePercent(), TestEscapeWritesControlsAsCEscapes(), TestPostureBytes(), TestQuadletEscape(), TestSecretLine() (+19 more)

### Community 133 - "posture_test.go"
Cohesion: 0.12
Nodes (41): TestWideningKeysAreDenied(), checkExtras(), flatten(), Part 2: module-root `internal/posture`, `internal/posture` and `artifacttest` edits, internal/posture, posture_test.go, composeEntries(), ComposeExtra() (+33 more)

### Community 134 - "Shared by all three renderers"
Cohesion: 0.14
Nodes (14): S10. Check at load as well as at render, S11. How `generate` writes its output file, S12. What a host name may contain, S13. What a time zone may contain, S2. Which settings get their own field, S3. A stated root user against a forgotten one, S4. The `solution` and `developed-by` labels, S5. Quotes on keys that are data (+6 more)

### Community 135 - "Decisions on the 2026-11-11 critical review"
Cohesion: 0.17
Nodes (12): Checks the owner runs, Decided 2026-11-15, Decisions on the 2026-11-11 critical review, Decisions on the plan review, Labels (gdu 1, 16, 18), Other items, Readings the owner confirmed (2026-11-15), Releases (+4 more)

### Community 136 - "developer.md"
Cohesion: 0.21
Nodes (8): Consuming go-deploy-utility, Develop against a local checkout, Pin an exact version, Release and merge order, Coverage, Running, Summary, Tests

### Community 137 - "Result"
Cohesion: 0.21
Nodes (13): docs/test.md, smoke, docs, Order of parts and why, T3: `systemd.Client` (not yet run), refusedResult(), Result, answerless(), cancelled(), refused() (+5 more)

### Community 139 - "10. One deploy digest for podman units"
Cohesion: 0.24
Nodes (10): ComposeDigestEntry(), TestComposeDigestEntry(), ComposeDigest(), TestComposeDigest(), 10. One deploy digest for podman units, Decided, Goal, Scope (+2 more)

### Community 140 - "15. Dev scripts build the pinned module unless asked for the checkout"
Cohesion: 0.33
Nodes (6): 15. Dev scripts build the pinned module unless asked for the checkout, Decided, Goal, Scope, Today, Undecided

### Community 142 - "3. Alternatives"
Cohesion: 0.25
Nodes (8): 3.1 Keep today's script (baseline), 3.2 One-shot init service decoding into a tmpfs-backed named volume, 3.3 PEM instead of PKCS12, 3.4 `secrets:` with `file:` from an in-memory host location, 3.5 Newer Docker Compose features that carry binary, 3.6 Letting Spring decode base64 itself, 3.7 Variants of the baseline (mine), 3. Alternatives

### Community 146 - "2. Per client (conventions, then each client)"
Cohesion: 0.33
Nodes (6): 2.1.1 Method counts, 2.1 Set-up, writers, Run and Output (rulings 1 to 3), 2.6 kube/rbac and kube/nsgate, 2. Per client (conventions, then each client), nsgate.Read, rbac.Run

### Community 147 - "noticetest.go"
Cohesion: 0.16
Nodes (15): Files, parity.md content, Stage 0: capture (both repos, docs only), Verification, CR-0013 [nit] [new] CheckDocs passes when Exclude removes every selected doc, 6.1 Counts, N74. The one diff function for golden and doc mismatches, root, docs_test.go (+7 more)

### Community 149 - "5. One diff helper for golden tests"
Cohesion: 0.33
Nodes (6): 5. One diff helper for golden tests, Decided, Goal, Scope, Today, Undecided

### Community 150 - "Client"
Cohesion: 0.20
Nodes (19): docs, smoke, least privilege, T4: `podman.Client`, T4 settled at its go-ahead (2026-12-07), T4: `podman.Client` (not yet run), CheckArgs(), Client, answerless(), cancelled() (+11 more)

### Community 152 - "E25. The list of inherent differences"
Cohesion: 0.67
Nodes (3): E25. The list of inherent differences, No decision needed, Settled by the rulings

### Community 153 - "Critical review - go-deploy-utility"
Cohesion: 0.18
Nodes (10): Accepted (not re-litigated), Coverage, CR-0005 [minor] [new] inspect reads podman secrets from a top-level Secrets key, CR-0006 [minor] [new] quadlet.Environment leaves a dollar sign for systemd to expand, Critical review - go-deploy-utility, Dynamic checks, Fixed since last report, Summary (+2 more)

### Community 159 - "Client"
Cohesion: 0.12
Nodes (8): secretBuf, State, tail, TestStateOnce(), versionCache, Client, TestValidProperty(), TestValidUnit()

## Knowledge Gaps
- **3 isolated node(s):** `NO_COLOR`, `github.com/hafio/go-deploy-utility`, `github.com/hafio/go-deploy-utility/docs/review`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 622 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **8 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Package layout and build order` connect `Package layout and build order` to `Runner`, `compose_test.go`, `containercli, containercli_test.go, client_test.go, list_test.go, inspect_client_test.go, stats_test.go, endpoint_test.go, compose_test.go, lifecycle_test.go, exec_test.go, target_test.go, pull_test.go`, `Environment`, `posture_test.go`, `runner_test.go`, `Client`, `EscapePercent`, `Result`, `10. One deploy digest for podman units`, `go_pkg_fmt`, `Str`, `execguard_test.go`, `artifacttest.go`, `6.3 Inventory`, `Client`, `Package layout and build order`, `watch_test.go`, `context.Context`, `R4 tests`, `Tests`, `Client`, `core_test.go`, `docInfo`, `R3a tests`, `Spec`, `3. The description (Go sketch)`, `TestAssertPassesQuietly`, `Quote`, `go_pkg_strings`, `.Run`, `QuoteDollar`, `Spec`, `fail`, `Error`, `inspect.go`, `.composeRun`, `Notice`, `R3b tests`, `Tests by package`, `clientcore.Core`, `ValidKubeRestart`, `6.3 Inventory`, `Prompter`, `nsgate.go`, `Config`, `Seq`, `Spec`?**
  _High betweenness centrality (0.160) - this node is a cross-community bridge._
- **Are the 232 inferred relationships involving `Package layout and build order` (e.g. with `CheckValue()` and `IsSpace()`) actually correct?**
  _`Package layout and build order` has 232 INFERRED edges - model-reasoned connections that need verification._
- **What connects `NO_COLOR`, `github.com/hafio/go-deploy-utility`, `github.com/hafio/go-deploy-utility/docs/review` to the rest of the system?**
  _3 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `FieldError` be split into smaller, more focused modules?**
  _Cohesion score 0.09230769230769231 - nodes in this community are weakly interconnected._
- **Why does `Runner` connect `Runner` to `Shared deployment API (design note)`, `runner_test.go`, `containercli, containercli_test.go, client_test.go, list_test.go, inspect_client_test.go, stats_test.go, endpoint_test.go, compose_test.go, lifecycle_test.go, exec_test.go, target_test.go, pull_test.go`, `systemd, systemd_test.go, client_test.go, state_test.go, show_test.go, linger_test.go, grammar_test.go`, `Package layout and build order`, `Decisions on the 2026-11-11 critical review`, `EscapePercent`, `go_pkg_os`, `go_pkg_fmt`, `go_pkg_strings`, `.Run`, `nsgate.go`, `go_pkg_errors`, `Smoke checks`, `clientcore.Core`, `Seq`, `6.3 Inventory`, `Prompter`?**
  _High betweenness centrality (0.101) - this node is a cross-community bridge._
- **Are the 152 inferred relationships involving `6.3 Inventory` (e.g. with `.Entries()` and `.Expand()`) actually correct?**
  _`6.3 Inventory` has 152 INFERRED edges - model-reasoned connections that need verification._
- **Should `runner_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.060492905153099324 - nodes in this community are weakly interconnected._