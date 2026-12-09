# Graph Report - go-deploy-utility  (2026-12-09)

## Corpus Check
- 224 files · ~569,262 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 29 file(s) not represented in the graph (top: .golden 26, (none) 3)

## Summary
- 3244 nodes · 13705 edges · 163 communities (150 shown, 13 thin omitted)
- Extraction: 66% EXTRACTED · 34% INFERRED · 0% AMBIGUOUS · INFERRED: 4675 edges (avg confidence: 0.92)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `283a1ea9`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- dev.sh
- FieldError
- runner_test.go
- R4 tests
- dev.ps1
- noticetest_test.go
- prompter_test.go
- testing.T
- EscapePercent
- handoff/README.md
- github.com/hafio/go-deploy-utility
- go_pkg_fmt
- Str
- Rules
- execguard_test.go
- 4. One table per field
- artifacttest.go
- nsgate_test.go
- 3. Renderers
- go_pkg_errors
- 6.3 Inventory
- go-deploy-utility
- Package layout and build order
- watch_test.go
- Plan review findings, 2026-11-13
- 16. One behaviour for stale podman secrets
- dev-all.sh
- quadlet/unit_test.go
- Tests
- containercli.go
- dev-all.ps1
- core_test.go
- docInfo
- Exported names
- R3a tests
- systemd, systemd_test.go, client_test.go, state_test.go, show_test.go, linger_test.go, grammar_test.go
- T1 settled at its go-ahead (2026-12-06)
- File
- 3. The description (Go sketch)
- Tests by package
- TestCustomBody
- TestAssertPassesQuietly
- Env-file keys
- Quote
- go_pkg_strings
- T5: `rootless.Host` and the pure refusals (ruling 7, catalogue 5)
- 11. Resolve and pin the kube context
- rows
- 14. One check for the log tail count
- Check
- Result
- 18. Kubernetes objects a config no longer names are removed
- Surface review findings, 2026-11-15
- Host
- 2.5 kube.Client (kubectl or oc)
- 6. Every artifact states its network mode
- 2. Operations
- 8. One gate for the test catalogue
- 9. Remove is idempotent on every platform
- tests
- The Kubernetes documents
- Spec
- Shared deployment API (design note)
- github.com/hafio/go-deploy-utility/docs/review
- fail
- 2.2 containercli.Client (docker, podman, nerdctl engines and compose)
- 2. One table per secret type
- host_test.go
- The compose file
- The quadlet unit
- go_pkg_os
- 1. Tool A: solmq-conn-util
- Decode
- .Show
- Notice
- 2.3 podman.Client
- 2.4 systemd.Client
- node
- 1. Exported surface
- R3b tests
- Tests by package
- Docker delivery of tool-created TLS stores: is the script still the right way
- One catalogue (consolidation draft, 2026-11-17)
- 3.2 quadlet
- Smoke checks
- clientcore.Core
- Plan R1: the workload package and its core checks
- T1 files and names
- Cmd
- Prompter
- cleanParts
- Appendix C: deferred code stages (not in this plan, separate approval)
- Settled by the rulings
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
- R4 tests
- runner/runnertest, runnertest_test.go
- Config
- Seq
- secretBuf
- Spec
- 7. Coverage of what A and B write today
- 19. One shape for the platform sections of the env file
- Handoff: aligning solmq-conn-util and solace-util on Docker, Podman and Kubernetes
- 3. One step order for deploy and remove on every platform
- 7. One atomic write for files a tool installs
- Runner
- compose_test.go
- body.md
- Environment
- posture_test.go
- Shared by all three renderers
- Decisions on the 2026-11-11 critical review
- developer.md
- context.Context
- quadlet/extras_test.go
- 10. One deploy digest for podman units
- 15. Dev scripts build the pinned module unless asked for the checkout
- 17. A readiness wait for OnDelete StatefulSets
- 3. Alternatives
- T5 settled at its go-ahead (2026-12-09)
- 2. One guideline for expansion in config values
- To do
- 2. Per client (conventions, then each client)
- noticetest.go
- signalled
- 5. One diff helper for golden tests
- Client
- tail
- E25. The list of inherent differences
- Critical review - go-deploy-utility
- Quote
- K18. Kinds and fields nobody uses yet
- NewUnit
- CheckCore
- State
- Conventions
- .walk
- countW

## God Nodes (most connected - your core abstractions)
1. `Package layout and build order` - 216 edges
2. `6.3 Inventory` - 154 edges
3. `No decision needed` - 118 edges
4. `Exported names` - 83 edges
5. `Result` - 80 edges
6. `FieldError` - 79 edges
7. `Seq()` - 76 edges
8. `R5 tests` - 76 edges
9. `Client` - 74 edges
10. `Cmd` - 68 edges

## Surprising Connections (you probably didn't know these)
- `T2: the attach session (not yet run)` --references--> `Exec`  [INFERRED]
  docs/smoke.md → runner/runner.go
- `3. House rules that bind the next session` --references--> `TestEveryDocCarriesTheSupportNotice()`  [INFERRED]
  docs/handoff/HANDOFF.md → docs_test.go
- `3.3 Rules for an executor` --references--> `Echo`  [INFERRED]
  docs/design/2026-11-15-shared-deploy-api.md → runner/echo.go
- `7. Next stages` --references--> `Echo`  [INFERRED]
  docs/handoff/HANDOFF.md → runner/echo.go
- `R3b not in this step` --references--> `Ulimit`  [INFERRED]
  docs/design/2026-11-28-plan-r3-spec-compose.md → containerart/workload/limits.go

## Import Cycles
- 2-file cycle: `podman/idmap_test.go -> podman/secret_test.go -> podman/idmap_test.go`
- 2-file cycle: `podman/idmap_test.go -> podman/labels_test.go -> podman/idmap_test.go`
- 2-file cycle: `runner/print_test.go -> runner/result_test.go -> runner/print_test.go`
- 2-file cycle: `runner/print_test.go -> runner/setup_test.go -> runner/print_test.go`
- 2-file cycle: `runner/result_test.go -> runner/setup_test.go -> runner/result_test.go`
- 2-file cycle: `systemd/client_test.go -> systemd/grammar_test.go -> systemd/client_test.go`
- 2-file cycle: `systemd/client_test.go -> systemd/linger_test.go -> systemd/client_test.go`
- 2-file cycle: `systemd/client_test.go -> systemd/show_test.go -> systemd/client_test.go`
- 2-file cycle: `systemd/client_test.go -> systemd/state_test.go -> systemd/client_test.go`
- 2-file cycle: `internal/clientcore/attach_test.go -> internal/clientcore/core_test.go -> internal/clientcore/attach_test.go`
- 2-file cycle: `internal/clientcore/core_test.go -> internal/clientcore/state_test.go -> internal/clientcore/core_test.go`
- 2-file cycle: `podman/client_test.go -> podman/idmap_test.go -> podman/client_test.go`
- 2-file cycle: `podman/client_test.go -> podman/labels_test.go -> podman/client_test.go`
- 2-file cycle: `podman/client_test.go -> podman/secret_test.go -> podman/client_test.go`
- 2-file cycle: `podman/labels_test.go -> podman/secret_test.go -> podman/labels_test.go`
- 2-file cycle: `execguard/charset_test.go -> execguard/hostpath_test.go -> execguard/charset_test.go`
- 2-file cycle: `runner/error_test.go -> runner/print_test.go -> runner/error_test.go`
- 2-file cycle: `runner/error_test.go -> runner/result_test.go -> runner/error_test.go`
- 2-file cycle: `runner/error_test.go -> runner/setup_test.go -> runner/error_test.go`
- 2-file cycle: `runner/runnertest/runnertest.go -> runner/setup_test.go -> runner/runnertest/runnertest.go`

## Communities (163 total, 13 thin omitted)

### Community 0 - "dev.sh"
Cohesion: 0.19
Nodes (19): c(), expand(), finish(), log_begin(), NO_COLOR, run(), dev.sh script, die() (+11 more)

### Community 1 - "FieldError"
Cohesion: 0.06
Nodes (42): nfsServer(), ParseSeconds(), seconds(), healthy(), TestHealthCheck(), TestHealthQuadletRefusesShellCharacters(), TestHealthRetriesEchoesTheNumber(), TestParseSeconds() (+34 more)

### Community 2 - "runner_test.go"
Cohesion: 0.11
Nodes (60): runner, runner_test.go, Combined(), Split(), attachFiles(), captureStdout(), helperArgv(), helperOn(), readFile() (+52 more)

### Community 3 - "R4 tests"
Cohesion: 0.18
Nodes (17): brokerIdentity(), brokerImage(), brokerMount(), brokerSecrets(), brokerUlimits(), connectorIdentity(), connectorImage(), fixtureAFull() (+9 more)

### Community 4 - "dev.ps1"
Cohesion: 0.22
Nodes (12): Get-Log(), Get-Now(), Invoke-Logged(), Task-build(), Task-cov(), Task-graphify(), Task-scan(), Task-test() (+4 more)

### Community 5 - "noticetest_test.go"
Cohesion: 0.26
Nodes (23): notice/noticetest, noticetest_test.go, AssertASCII(), block(), generated(), handWritten(), TestAssertASCIIRejectsControlAndNonASCII(), TestAssertHelpers(), TestCheckAcceptsBothToolShapes() (+15 more)

### Community 6 - "prompter_test.go"
Cohesion: 0.09
Nodes (42): checkShort(), New(), mustPanic(), sample(), TestAccessorsReturnCopies(), TestDigitsAreAllowed(), TestEntriesCloneKeepsNilShort(), TestExpandResolvesBothSpellings() (+34 more)

### Community 7 - "testing.T"
Cohesion: 0.10
Nodes (32): runner, setup_test.go, result_test.go, error_test.go, print_test.go, TestNewChecksEnv(), TestNewNilRunner(), QuadletDir(), env(), homeAt(), TestCreateSecretEmptyValueIsNonNil(), TestCreateSecretLabelOrder() (+24 more)

### Community 8 - "EscapePercent"
Cohesion: 0.09
Nodes (23): EscapePercent(), 1. Facts this review settled, 2.1 Across the three plans, 2.3 gdu 10, deploy digest, 2.5 gdu 6, 7, 9, 11 to 14, 17, 2.6 Dev scripts and init-devops, 2.7 A's file, 2.8 B's file (+15 more)

### Community 12 - "go_pkg_fmt"
Cohesion: 0.15
Nodes (27): N3. What exit code means when a child is killed by a signal, N4. `exitcode.ChildStatus` stays or goes private, N5. What `Result` holds when one operation runs two commands, exitcode, exitcode_test.go, Summary, childExitError, AsUsage(), ChildExit() (+19 more)

### Community 13 - "Str"
Cohesion: 0.13
Nodes (46): labelsNode(), serviceNode(), topNodes(), antiAffinity(), brokerSpec(), jobEntries(), noBody(), writeWord() (+38 more)

### Community 14 - "Rules"
Cohesion: 0.17
Nodes (17): N51. The delete check asks about one namespace, not all of them, kube/rbac, rbac_test.go, Answer(), CanI(), Check(), ClusterScoped(), Probe, Refused() (+9 more)

### Community 16 - "execguard_test.go"
Cohesion: 0.09
Nodes (60): The rule change, What goes private, and when, build, conventions, CR-0001 [minor] [new] Exported API with no consumer in either tool, CR-0002 [minor] [new] execguard accepts a flag value that makes the allowed binary run a file beside the env file, CR-0018 [minor] [new] cov truncates cov.log before the previous total can be compared, CR-0019 [minor] [new] dev.ps1 and dev.sh disagree on cov exit status, task-name matching and timestamp culture (+52 more)

### Community 17 - "4. One table per field"
Cohesion: 0.13
Nodes (15): TestValidProject(), ValidProject(), 4. One table per field, compose.File.Project, Entrypoint and command (not fields, P4), quadlet.Unit.Description, Rootful, Spec.HostName, Spec.Image (+7 more)

### Community 18 - "artifacttest.go"
Cohesion: 0.13
Nodes (36): unitLine, CheckAbsent(), CheckComposePosture(), checkComposeSecret(), CheckQuadletKeys(), CheckQuadletPosture(), CheckSecretTargets(), composeSecretItems() (+28 more)

### Community 19 - "nsgate_test.go"
Cohesion: 0.40
Nodes (14): kube/nsgate, nsgate_test.go, listing(), obj(), occupants(), TestDeleteProbe(), TestListArgv(), TestOccupantsCountsForeignObjects(), TestOccupantsDiscountsClusterDefaults() (+6 more)

### Community 20 - "3. Renderers"
Cohesion: 0.12
Nodes (16): 3.1 compose, 3.3 kubernetes, 3. Renderers, compose: census notes, compose: differences, compose: extras, compose: model, compose: owner questions (+8 more)

### Community 21 - "go_pkg_errors"
Cohesion: 0.22
Nodes (8): seams, newCore(), Error, kinds(), TestErrorIsKind(), Client, notStarted(), unanswered()

### Community 22 - "6.3 Inventory"
Cohesion: 0.10
Nodes (48): 3.4 Catalogue, Open points for the owner, T5 to T9 (less detail, see "Order of parts"), T7: `kube.Client` part 1 (catalogue 2.5), T8: `kube.Client` part 2, T9: `rbac.Run` and `nsgate.Read`, What each part changes in A and B, 2.4 gdu 2, 3, 4 (+40 more)

### Community 23 - "go-deploy-utility"
Cohesion: 0.33
Nodes (6): Development, go-deploy-utility, Licence, Packages, Status, Using it

### Community 24 - "Package layout and build order"
Cohesion: 0.11
Nodes (69): AssertKubernetesOwnership(), CheckKubernetesOwnership(), CheckKubernetesPosture(), KubernetesWidening(), typedKinds(), TestGoldenArtifactChecks(), mountProblems(), CheckContainerPath() (+61 more)

### Community 25 - "watch_test.go"
Cohesion: 0.09
Nodes (34): watch, watch_test.go, 13. A watch loop stops on an error no retry can fix, Decided, Goal, Scope, Today, Undecided, fakeInfo (+26 more)

### Community 26 - "Plan review findings, 2026-11-13"
Cohesion: 0.06
Nodes (31): Answers, Answers, Answers, Answers, Answers, Answers, Answers, Dev scripts, CI and init-devops; gdu 15 (+23 more)

### Community 27 - "16. One behaviour for stale podman secrets"
Cohesion: 0.33
Nodes (6): 16. One behaviour for stale podman secrets, Decided, Failed removal, Goal, Scope, Today

### Community 28 - "dev-all.sh"
Cohesion: 0.41
Nodes (12): is_tag(), known(), name(), notice(), notice_end(), pin(), required(), resolve() (+4 more)

### Community 29 - "quadlet/unit_test.go"
Cohesion: 0.19
Nodes (23): TestExtrasPosition(), fixtureLeanRootful(), allFields(), errLines(), refuse(), rep(), sectionKeys(), TestFileMode() (+15 more)

### Community 30 - "Tests"
Cohesion: 0.15
Nodes (32): block(), TestBlockComposeMarkers(), TestBlockEmptyLinesCarryNoIndent(), TestBlockIndentIndicator(), TestBlockKubernetesNoKeep(), TestBlockRefusals(), TestBlockRefusalsMatchCheckInlineText(), expectRefusal() (+24 more)

### Community 31 - "containercli.go"
Cohesion: 0.08
Nodes (51): ByImage(), composeCmd(), ComposeDown(), ComposeUp(), EngineHint(), Exec(), HasName(), Info() (+43 more)

### Community 32 - "dev-all.ps1"
Cohesion: 0.38
Nodes (9): Get-Name(), Get-NoticeEnd(), Get-Required(), Invoke-Pin(), Invoke-Resolve(), Die(), Sync-Parity(), Show-Notice() (+1 more)

### Community 33 - "core_test.go"
Cohesion: 0.09
Nodes (62): IsInvisible(), TestIsInvisible(), TestUnsafeChars(), events, T1 settled at its go-ahead (2026-12-06), T1 tests, Tests, internal/clientcore, core_test.go, state_test.go (+54 more)

### Community 34 - "docInfo"
Cohesion: 0.09
Nodes (24): identProblems(), validAPIVersion(), validKind(), controller(), replicaProblems(), runProblems(), flatten(), typed() (+16 more)

### Community 35 - "Exported names"
Cohesion: 0.04
Nodes (51): TestValidName(), ValidName(), Spec.Name, Exported names, Group: confirm, abbrev, watch and platform words, Group: containercli, inspect, the compose and quadlet helpers and artifacttest, Group: kube, nsgate and rbac, Group: notice, noticetest and paritydoc (+43 more)

### Community 36 - "R3a tests"
Cohesion: 0.10
Nodes (45): configsAt(), mountsAt(), secretsAt(), TestCheckTargets(), TestCheckTargetsNoPathEchoed(), TestConfigCheck(), TestMountCheck(), TestSecretCheck() (+37 more)

### Community 37 - "systemd, systemd_test.go, client_test.go, state_test.go, show_test.go, linger_test.go, grammar_test.go"
Cohesion: 0.13
Nodes (43): Tests (`systemd/client_test.go`, `state_test.go`, ...), systemd, systemd_test.go, client_test.go, state_test.go, show_test.go, linger_test.go, grammar_test.go, New(), asError(), assertCall(), assertRefused(), badUnits(), newRig() (+35 more)

### Community 38 - "T1 settled at its go-ahead (2026-12-06)"
Cohesion: 0.20
Nodes (14): CheckValue(), IsControl(), IsSpace(), TestCheckValue(), TestCheckValueNoEcho(), TestIsControl(), TestIsControlNEL(), TestIsSpace() (+6 more)

### Community 39 - "File"
Cohesion: 0.13
Nodes (27): File, golden, Setting, checkExtras(), flatten(), plainKey(), brokerHealth(), brokerImage() (+19 more)

### Community 40 - "3. The description (Go sketch)"
Cohesion: 0.09
Nodes (47): CheckSecretName(), TestCheckSecretName(), kubeQuantity(), kubeSuffixes(), sizeCheck(), ValidCPUSet(), ValidMemory(), ValidShmSize() (+39 more)

### Community 41 - "Tests by package"
Cohesion: 0.36
Nodes (13): envref, envref_test.go, env(), ref(), TestCheckBothSet(), TestCheckInvalidName(), TestCheckReferenceForm(), TestMessagesNeverCarryTheValue(), TestRefWiringErrors() (+5 more)

### Community 42 - "TestCustomBody"
Cohesion: 0.38
Nodes (6): TestCustomBody(), TestCustomGrammar(), TestCustomRefusesTypedKinds(), typedKindNames(), widget(), custom_test.go

### Community 43 - "TestAssertPassesQuietly"
Cohesion: 0.20
Nodes (17): recorder, AssertAbsent(), AssertComposePosture(), AssertKubernetesPosture(), AssertQuadletKeys(), AssertQuadletPosture(), AssertSecretTargets(), report() (+9 more)

### Community 44 - "Env-file keys"
Cohesion: 0.08
Nodes (25): E10. B's operator pull Secret when the broker's is "existing", E11. B's admin password together with "existing", E12. Memory and CPU: one key name, two unit grammars, E13. Placement keys on Kubernetes, E14. Spread and B's always-on anti-affinity, E15. The Service block on Kubernetes, E16. A gains `docker.compose`; command keys take a list, E17. Which programs `docker.command` and `docker.compose` may name (+17 more)

### Community 45 - "Quote"
Cohesion: 0.23
Nodes (8): Quote(), TestQuote(), blockProblem(), dataKeyProblem(), dotted(), keywordKeyProblem(), validVarName(), emitter

### Community 46 - "go_pkg_strings"
Cohesion: 0.06
Nodes (176): kubeDoc, kubeDocs(), kubeScalar(), parseKubeDoc(), configured(), TestCrossDocumentConfigMap(), TestCrossDocumentIdentity(), TestWorkloadPodLabelsInMetadata() (+168 more)

### Community 47 - "T5: `rootless.Host` and the pure refusals (ruling 7, catalogue 5)"
Cohesion: 0.23
Nodes (22): T5: `rootless.Host` and the pure refusals (ruling 7, catalogue 5), rootless, refusal_test.go, SubIDRefusal(), fixLines(), refuse(), TestCheckIDMapErrorType(), TestCheckIDMappingPassesGidZeroWithAnEmptyGIDMap(), TestCheckIDMappingRefusesAnUnmappedRunUser() (+14 more)

### Community 48 - "11. Resolve and pin the kube context"
Cohesion: 0.33
Nodes (6): 11. Resolve and pin the kube context, Decided, Goal, Scope, Today, Undecided

### Community 49 - "rows"
Cohesion: 0.14
Nodes (20): sinkSize(), TestUlimitCheck(), TestValidCPUSet(), TestValidMemory(), TestValidMemoryAndShmSize(), TestValidMemoryKubernetesRefusesBareM(), TestCheckComposeVar(), TestCheckMountSource() (+12 more)

### Community 50 - "14. One check for the log tail count"
Cohesion: 0.33
Nodes (6): 14. One check for the log tail count, Decided, Goal, Scope, Today, Undecided

### Community 51 - "Check"
Cohesion: 0.18
Nodes (24): Road to the breaking tag, The ordering constraint, What "ready" means per tool, Decisions on the findings, N74. The one diff function for golden and doc mismatches, paritydoc, paritydoc_test.go, Body(), Check() (+16 more)

### Community 52 - "Result"
Cohesion: 0.14
Nodes (16): Docs edits across the whole plan, docs, smoke, least privilege, Executor and order of work per part, Files and names, Order of parts and why, Packages and imports (review item 5, for the clients), Plan T: the clients, Settled points (decided in the sources; the plan only applies them) (+8 more)

### Community 53 - "18. Kubernetes objects a config no longer names are removed"
Cohesion: 0.33
Nodes (6): 18. Kubernetes objects a config no longer names are removed, Decided, Goal, Scope, Today, Undecided

### Community 54 - "Surface review findings, 2026-11-15"
Cohesion: 0.18
Nodes (11): 4.1 Alignment, 4.2 Owner questions, 4.3 Notes, 4.4 Verifier, 4. Env keys (gdu 19), 5. Critic, Contradictions, Gaps (+3 more)

### Community 55 - "Host"
Cohesion: 0.17
Nodes (12): T5: `rootless.Host` (not yet run), Host, isNumber(), lookupName(), OSHost(), statDir(), validLogin(), Login (+4 more)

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

### Community 61 - "tests"
Cohesion: 0.29
Nodes (7): squeeze(), CR-0009 [major] [new] Real-engine smoke checks for S7 to S9 are recorded as not run for a tagged release, CR-0010 [minor] [new] Widening and HostNetwork miss the podman flag spellings that ride PodmanArgs, CR-0011 [minor] [new] CheckSecretTargets passes a compose secrets block it does not recognise, CR-0012 [minor] [new] The Windows console branch of CanRedraw is never executed by a test, CR-0014 [nit] [new] TestBodyShape pins the parity body to a line count, tests

### Community 62 - "The Kubernetes documents"
Cohesion: 0.11
Nodes (18): K10. Instance label of the operator's pull Secret, K11. Registry key when the image names none, K12. A's own affinity block, K13. A dollar sign in exec probes, K14. How the Secret file mode is written, K15. One list of what a manifest writes, K16. The size limit of one applied object, K17. Volume sources other than NFS (+10 more)

### Community 63 - "Spec"
Cohesion: 0.18
Nodes (19): quadletKeySince(), topLevel(), checkObjectName(), checkTarget(), quadletTarget(), TestQuadletTargets(), CheckMountSource(), CheckInlineText() (+11 more)

### Community 64 - "Shared deployment API (design note)"
Cohesion: 0.12
Nodes (17): 1. Direction, 2. What each tool repeats today, 3.1 One client per command family, 3.2 Output and results, 3.3 Rules for an executor, 3.5 What stays in each tool, 3.6 Example, 3. Shape (+9 more)

### Community 66 - "fail"
Cohesion: 0.09
Nodes (47): selectorProblems(), checkSchedule(), scheduleMacros(), annotationProblems(), fail(), nameProblem(), scopeProblem(), nfsPath() (+39 more)

### Community 67 - "2.2 containercli.Client (docker, podman, nerdctl engines and compose)"
Cohesion: 0.12
Nodes (16): 2.2 containercli.Client (docker, podman, nerdctl engines and compose), ComposeDown, ComposeUp, ComposeVersion (new, ruling 6), CopyTo, CopyFrom (new, ruling 6), Exec, ExecOutput, Attach (ruling 5), Info, Inspect (+8 more)

### Community 68 - "2. One table per secret type"
Cohesion: 0.14
Nodes (14): 1. Purpose and the proposed rule, 2.1 Kubernetes credentials (A connection credentials; B admin, monitor, psk), 2.2 Kubernetes image pull (broker or connector namespace), 2.3 B operator `regcred` (A has no operator), 2.4 TLS (A stores Secret and per-store existing Secrets; B server TLS), 2.5 B additional users, 2.6 Docker compose secrets (both), 2.7 Podman secrets (both) (+6 more)

### Community 69 - "host_test.go"
Cohesion: 0.24
Nodes (18): rootless, host_test.go, fakeMachine, TestAccountNameFallsBackToNumber(), TestHostHardLimitReadsProcSelfLimits(), TestHostHardLimitWithoutProcIsErrNoLimits(), TestHostLogin(), TestHostNeverTouchesTheMachine(), TestHostRuntimeDirKeepsAnInheritedValueAndRefusesAFile() (+10 more)

### Community 70 - "The compose file"
Cohesion: 0.15
Nodes (13): C10. Inline text that does not end in exactly one newline, C12. Named volumes and other networks, C1. One order of keys in the file, C2. B's word "bridge" would move every deploy to docker's shared bridge, C3. Read-only root and how compose hands over secrets, C4. Does the project network carry labels, C5. A secret or config target must not sit under a mount, C6. Secret variable names: duplicates and names the child process reads (+5 more)

### Community 71 - "The quadlet unit"
Cohesion: 0.17
Nodes (12): Q10. First line of the unit, Q1. How B gets its `[Service]` limit lines, Q2. The compare of the installed unit stays beside the digest label, Q3. Line order inside the unit, Q4. Which lines are written quoted, and what is escaped where, Q5. File mode of the installed unit: 0600 or 0644, Q6. What a health command means on podman, Q7. What a mount source may contain (+4 more)

### Community 72 - "go_pkg_os"
Cohesion: 0.08
Nodes (32): IsCharDevice(), swapStdin(), TestIsCharDeviceDevNull(), TestIsCharDeviceReportsAPipe(), TestStdinIsTerminalFalseForPipeFileAndClosed(), T2 settled at its go-ahead (2026-12-06), N16. One home for the terminal facts, and the Windows console switch for attached sessions, internal/terminal, terminal_test.go, terminal_linux_test.go, console_windows_test.go (+24 more)

### Community 73 - "1. Tool A: solmq-conn-util"
Cohesion: 0.14
Nodes (14): 1. Tool A: solmq-conn-util, 2. Tool B: solace-util, 3. Moves, 4. The owner's answers (2026-11-18), 5. Still open, A: docker, A: image, A: kubernetes (+6 more)

### Community 74 - "Decode"
Cohesion: 0.32
Nodes (11): Decode(), health(), TestContainersArgv(), TestDecodeDocker(), TestDecodeHealthSpellings(), TestDecodeNeverReadsEnv(), TestDecodePartial(), TestDecodePodman() (+3 more)

### Community 75 - ".Show"
Cohesion: 0.27
Nodes (11): docs/test.md, smoke, docs, T3 settled at its go-ahead (2026-12-07), T3: `systemd.Client`, T3: `systemd.Client` (not yet run), answerless(), refused(), ValidProperty(), ValidUnit() (+3 more)

### Community 76 - "Notice"
Cohesion: 0.23
Nodes (18): N63. The version command's output block, notice, notice_test.go, checkCovers(), checkKind(), checkName(), Notice, New(), Short() (+10 more)

### Community 78 - "2.3 podman.Client"
Cohesion: 0.22
Nodes (9): 2.3 podman.Client, CreateSecret, IDMap, RemoveSecrets, Run, Output, SecretIDs (decided only: gdu 10), SecretLabels (decided only: gdu 16), SecretMatches (+1 more)

### Community 79 - "2.4 systemd.Client"
Cohesion: 0.22
Nodes (9): 2.4 systemd.Client, DaemonReload, Linger, EnableLinger, LoadState (decided only: gdu 9), NRestarts, Run, Output, Show (new, ruling 6), Start, Stop, Restart (+1 more)

### Community 81 - "1. Exported surface"
Cohesion: 0.17
Nodes (12): 1. Exported surface, exitcode, exitcode: placement, exitcode: signatures, Verifiers for the cli group, Verifiers for the containerart group, Verifiers for the containercli group, Verifiers for the docs group (+4 more)

### Community 82 - "R3b tests"
Cohesion: 0.14
Nodes (35): TestExtrasAEntrypointCommandTmpfs(), TestExtrasAllowed(), TestExtrasDenied(), TestExtrasDuplicateKey(), TestExtrasEmptyAndBadNodes(), TestExtrasKeyGrammar(), TestExtrasPosition(), TestExtrasRefuseInterpolation() (+27 more)

### Community 83 - "Tests by package"
Cohesion: 0.17
Nodes (23): N38. Does the session repair reach podman commands too, N47. A single call that resolves the whole podman scope, internal/build, build_test.go, rootless, rootless_test.go, Tests by package, Decide(), dirs(), env() (+15 more)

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
Cohesion: 0.18
Nodes (11): Environment, R3: the compose renderer (not yet run), R4: the quadlet renderer (not yet run), R5: the Kubernetes renderer (not yet run), Runs, S7: redeploy asks before any write (not yet run), S8: the shared watch loop (not yet run), S9: kube, rbac and the namespace gate (not yet run) (+3 more)

### Community 88 - "clientcore.Core"
Cohesion: 0.17
Nodes (10): class, Cmd, The core (`internal/clientcore`) and what T1 adds to `runner`, CheckArgs(), echoes(), envKeys(), notStarted(), refusedResult() (+2 more)

### Community 89 - "Plan R1: the workload package and its core checks"
Cohesion: 0.33
Nodes (6): Docs in the same step, Gates (the owner runs them), Package, Plan R1: the workload package and its core checks, Tests, Why this step first

### Community 90 - "T1 files and names"
Cohesion: 0.14
Nodes (14): Printable(), TestPrintable(), docs/test.md rows (T1), T1 docs, T1 files and names, T1 least privilege, T1 smoke (not yet run), N27. Which package holds `Printable` (+6 more)

### Community 91 - "Cmd"
Cohesion: 0.13
Nodes (27): countingReader, CR-0023 [nit] [new] Builders in one package disagree on whether an empty name is refused, 2.2 Labels: gdu 1, 16, 18, No decision needed, Today, CreateSecret(), IDMap(), RemoveSecrets() (+19 more)

### Community 92 - "Prompter"
Cohesion: 0.11
Nodes (23): Form, Line(), Yes(), YesNo(), NotTerminalError, Options, Prompter, Unanswered() (+15 more)

### Community 93 - "cleanParts"
Cohesion: 0.35
Nodes (10): podParts, checkContainers(), checkPod(), countLine(), indented(), indentOf(), pad(), cleanParts() (+2 more)

### Community 94 - "Appendix C: deferred code stages (not in this plan, separate approval)"
Cohesion: 0.08
Nodes (22): A.1 Facts that shape the answer, A.2 Enforcement options, weakest to strongest, A.3 Key format and verification (options 1 and 2), A.4 Where the key comes from, A.5 Where the gate plugs in, A.6 Shared module, A.7 Code the two repos could share (synergy), A.8 Shared module: layout and GitHub mechanics (+14 more)

### Community 95 - "Settled by the rulings"
Cohesion: 0.13
Nodes (21): 10. Rulings after the surface review, 7. Open points, 1. Verdict, 2. Rulings needed, in order, 3.2 Operations, 3.4 Env keys, 3. What each stream found, 4. Defects found on the way (+13 more)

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
Nodes (27): ComposeDigest(), Adding a package, Adoption order, Dev tasks, Developer guide, Rules for shared code, N49. How the namespace check lists what is in a namespace, N52. The module refuses to delete a protected namespace itself (+19 more)

### Community 118 - "R4 tests"
Cohesion: 0.23
Nodes (16): hashWithout(), TestDigestDeterministic(), TestDigestIndependentOfKeyAndEnvVar(), TestDigestIsHashOfUnitWithoutDigestLine(), TestDigestMovesWithEveryInput(), TestDigestOfGolden(), TestDigestWithoutKey(), readGolden() (+8 more)

### Community 119 - "runner/runnertest, runnertest_test.go"
Cohesion: 0.14
Nodes (27): rig, cicd, CR-0007 [nit] [new] cmd, stdin, shQuote and Upload are duplicated across the builder packages, CR-0008 [nit] [new] dev-all discovers sibling tasks by scraping their dev scripts with two different regexes, CR-0015 [minor] [new] No gate runs before a tag exists, and for a Go module the tag is the release, CR-0016 [minor] [new] CI never runs the tests under the race detector, CR-0017 [minor] [new] Dev scripts and ci.yml have fallen behind the dev-script contract, quality (+19 more)

### Community 120 - "Config"
Cohesion: 0.14
Nodes (17): mountLine(), fullConfigs(), configKeyOf(), CheckTargets(), targetProblems(), under(), configKey(), 6. Cross-field checks (+9 more)

### Community 121 - "Seq"
Cohesion: 0.12
Nodes (66): Tests, podman, podman_test.go, client_test.go, secret_test.go, labels_test.go, idmap_test.go, unshare_test.go, New(), asError(), assertArgvs(), assertRefused(), badNames(), fullID() (+58 more)

### Community 123 - "Spec"
Cohesion: 0.09
Nodes (30): checkDescription(), limitValue(), mountLine(), escapeQuoted(), percent(), sectionIndex(), sectionName(), 11. Answers to the detail questions (+22 more)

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
Cohesion: 0.07
Nodes (41): selfWrap, wrapped, 1. What this is, 5.3 Runner seams (why nothing is shared yet), 6.2 Repo B, solace-util, A.7.1 Runtime layer: docker, podman, kubectl, Stage 1: B runner seam, minimum for stdin plus env, resilience (+33 more)

### Community 130 - "compose_test.go"
Cohesion: 0.23
Nodes (14): goldenSecrets(), TestComposeQuoteEscapes(), TestEscape(), TestFlowList(), TestPostureBytes(), TestQuoteEscapesUnprintable(), TestQuoteMatchesBothTools(), TestServiceSecrets() (+6 more)

### Community 131 - "body.md"
Cohesion: 0.40
Nodes (4): Contract, Decisions, Divergences, Inherent differences

### Community 132 - "Environment"
Cohesion: 0.27
Nodes (13): Environment(), Escape(), TestEnvironmentIsAlwaysQuoted(), TestEscapePercent(), TestEscapeWritesControlsAsCEscapes(), TestPostureBytes(), TestQuadletEscape(), TestSecretLine() (+5 more)

### Community 133 - "posture_test.go"
Cohesion: 0.12
Nodes (38): TestWideningKeysAreDenied(), Owner's answers (2026-12-01), Plan R3: the container description and the compose renderer, Why this step third, `internal/posture` and `artifacttest` edits, internal/posture, posture_test.go, composeEntries(), ComposeExtra() (+30 more)

### Community 134 - "Shared by all three renderers"
Cohesion: 0.14
Nodes (14): S10. Check at load as well as at render, S11. How `generate` writes its output file, S12. What a host name may contain, S13. What a time zone may contain, S2. Which settings get their own field, S3. A stated root user against a forgotten one, S4. The `solution` and `developed-by` labels, S5. Quotes on keys that are data (+6 more)

### Community 135 - "Decisions on the 2026-11-11 critical review"
Cohesion: 0.17
Nodes (12): Checks the owner runs, Decided 2026-11-15, Decisions on the 2026-11-11 critical review, Decisions on the plan review, Labels (gdu 1, 16, 18), Other items, Readings the owner confirmed (2026-11-15), Releases (+4 more)

### Community 136 - "developer.md"
Cohesion: 0.23
Nodes (7): Consuming go-deploy-utility, Develop against a local checkout, Pin an exact version, Release and merge order, Coverage, Running, Tests

### Community 137 - "context.Context"
Cohesion: 0.40
Nodes (3): exerciseAll(), TestErrorsNameOpAndNoValue(), RunOptions

### Community 138 - "quadlet/extras_test.go"
Cohesion: 0.29
Nodes (11): TestExtrasAllowed(), TestExtrasDenied(), TestExtrasKeyGrammar(), TestExtrasTmpfsAndRepeats(), TestExtrasValueGrammar(), withExtras(), checkExtras(), flatten() (+3 more)

### Community 139 - "10. One deploy digest for podman units"
Cohesion: 0.33
Nodes (6): 10. One deploy digest for podman units, Decided, Goal, Scope, Today, Undecided

### Community 140 - "15. Dev scripts build the pinned module unless asked for the checkout"
Cohesion: 0.33
Nodes (6): 15. Dev scripts build the pinned module unless asked for the checkout, Decided, Goal, Scope, Today, Undecided

### Community 141 - "17. A readiness wait for OnDelete StatefulSets"
Cohesion: 0.33
Nodes (6): 17. A readiness wait for OnDelete StatefulSets, Decided, Goal, Scope, Today, Undecided

### Community 142 - "3. Alternatives"
Cohesion: 0.25
Nodes (8): 3.1 Keep today's script (baseline), 3.2 One-shot init service decoding into a tmpfs-backed named volume, 3.3 PEM instead of PKCS12, 3.4 `secrets:` with `file:` from an in-memory host location, 3.5 Newer Docker Compose features that carry binary, 3.6 Letting Spring decode base64 itself, 3.7 Variants of the baseline (mine), 3. Alternatives

### Community 143 - "T5 settled at its go-ahead (2026-12-09)"
Cohesion: 0.25
Nodes (10): T5 settled at its go-ahead (2026-12-09), N41. The sub-id refusal: one function, and the range size, N42. `CheckIDMap`: typed error, and both maps in one call, IDMaps, IDMapError, CheckIDMaps(), CheckIDMap(), covers() (+2 more)

### Community 144 - "2. One guideline for expansion in config values"
Cohesion: 0.33
Nodes (6): 2. One guideline for expansion in config values, Decided, Goal, Scope, Today, Undecided

### Community 145 - "To do"
Cohesion: 0.40
Nodes (5): 20. Tool bugs found during the surface review, Goal, To do, Today, Undecided

### Community 146 - "2. Per client (conventions, then each client)"
Cohesion: 0.33
Nodes (6): 2.1.1 Method counts, 2.1 Set-up, writers, Run and Output (rulings 1 to 3), 2.6 kube/rbac and kube/nsgate, 2. Per client (conventions, then each client), nsgate.Read, rbac.Run

### Community 147 - "noticetest.go"
Cohesion: 0.20
Nodes (14): Files, parity.md content, Stage 0: capture (both repos, docs only), Verification, CR-0013 [nit] [new] CheckDocs passes when Exclude removes every selected doc, root, docs_test.go, TestEveryDocCarriesTheSupportNotice(), Assert() (+6 more)

### Community 149 - "5. One diff helper for golden tests"
Cohesion: 0.33
Nodes (6): 5. One diff helper for golden tests, Decided, Goal, Scope, Today, Undecided

### Community 150 - "Client"
Cohesion: 0.20
Nodes (19): docs, smoke, least privilege, T4: `podman.Client`, T4 settled at its go-ahead (2026-12-07), T4: `podman.Client` (not yet run), Client, answerless(), cancelled(), checkName() (+11 more)

### Community 152 - "E25. The list of inherent differences"
Cohesion: 0.67
Nodes (3): E25. The list of inherent differences, No decision needed, Settled by the rulings

### Community 153 - "Critical review - go-deploy-utility"
Cohesion: 0.18
Nodes (10): Accepted (not re-litigated), Coverage, CR-0005 [minor] [new] inspect reads podman secrets from a top-level Secrets key, CR-0006 [minor] [new] quadlet.Environment leaves a dollar sign for systemd to expand, Critical review - go-deploy-utility, Dynamic checks, Fixed since last report, Summary (+2 more)

### Community 154 - "Quote"
Cohesion: 0.53
Nodes (9): Secret, Escape(), FlowList(), Quote(), ServiceSecrets(), TopSecrets(), R3b effect on the tools, N25. Do the compose and quadlet helpers and the hardening constants stay public? (+1 more)

### Community 155 - "K18. Kinds and fields nobody uses yet"
Cohesion: 0.67
Nodes (3): K18. Kinds and fields nobody uses yet, No decision needed, Settled by the rulings

### Community 156 - "NewUnit"
Cohesion: 0.46
Nodes (8): NewUnit(), containerLines(), TestUnitBare(), TestUnitCollectsEveryProblem(), TestUnitExtra(), TestUnitQuoted(), TestUnitSections(), unit_test.go

### Community 158 - "CheckCore"
Cohesion: 0.33
Nodes (6): N43. The core-limit checks: common or solace-util's own, CheckCore(), HardLimit(), LimitText(), ParseLimit(), TestParseLimit()

### Community 159 - "State"
Cohesion: 0.40
Nodes (3): State, TestStateOnce(), versionCache

### Community 160 - "Conventions"
Cohesion: 0.50
Nodes (3): Conventions, go-deploy-utility, Process

## Knowledge Gaps
- **3 isolated node(s):** `NO_COLOR`, `github.com/hafio/go-deploy-utility`, `github.com/hafio/go-deploy-utility/docs/review`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 619 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **13 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Package layout and build order` connect `Package layout and build order` to `Runner`, `compose_test.go`, `R4 tests`, `Environment`, `posture_test.go`, `runner_test.go`, `testing.T`, `EscapePercent`, `context.Context`, `go_pkg_fmt`, `Str`, `Rules`, `T5 settled at its go-ahead (2026-12-09)`, `execguard_test.go`, `4. One table per field`, `artifacttest.go`, `go_pkg_errors`, `6.3 Inventory`, `Client`, `watch_test.go`, `Quote`, `NewUnit`, `quadlet/unit_test.go`, `Tests`, `containercli.go`, `CheckCore`, `core_test.go`, `docInfo`, `Exported names`, `R3a tests`, `T1 settled at its go-ahead (2026-12-06)`, `File`, `3. The description (Go sketch)`, `TestAssertPassesQuietly`, `Quote`, `go_pkg_strings`, `T5: `rootless.Host` and the pure refusals (ruling 7, catalogue 5)`, `Check`, `Result`, `Host`, `Spec`, `fail`, `go_pkg_os`, `Decode`, `.Show`, `Notice`, `R3b tests`, `Tests by package`, `clientcore.Core`, `T1 files and names`, `Cmd`, `Prompter`, `Settled by the rulings`, `nsgate.go`, `Config`, `Spec`?**
  _High betweenness centrality (0.163) - this node is a cross-community bridge._
- **Are the 215 inferred relationships involving `Package layout and build order` (e.g. with `CheckValue()` and `IsSpace()`) actually correct?**
  _`Package layout and build order` has 215 INFERRED edges - model-reasoned connections that need verification._
- **What connects `NO_COLOR`, `github.com/hafio/go-deploy-utility`, `github.com/hafio/go-deploy-utility/docs/review` to the rest of the system?**
  _3 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `FieldError` be split into smaller, more focused modules?**
  _Cohesion score 0.061952074810052604 - nodes in this community are weakly interconnected._
- **Why does `Runner` connect `Runner` to `runner_test.go`, `Decisions on the 2026-11-11 critical review`, `EscapePercent`, `go_pkg_fmt`, `Rules`, `execguard_test.go`, `To do`, `go_pkg_errors`, `Package layout and build order`, `containercli.go`, `Conventions`, `core_test.go`, `systemd, systemd_test.go, client_test.go, state_test.go, show_test.go, linger_test.go, grammar_test.go`, `go_pkg_strings`, `Shared deployment API (design note)`, `go_pkg_os`, `clientcore.Core`, `Cmd`, `Prompter`, `nsgate.go`, `runner/runnertest, runnertest_test.go`, `Seq`?**
  _High betweenness centrality (0.108) - this node is a cross-community bridge._
- **Are the 153 inferred relationships involving `6.3 Inventory` (e.g. with `.Entries()` and `.Expand()`) actually correct?**
  _`6.3 Inventory` has 153 INFERRED edges - model-reasoned connections that need verification._
- **Should `runner_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.11418330773169483 - nodes in this community are weakly interconnected._