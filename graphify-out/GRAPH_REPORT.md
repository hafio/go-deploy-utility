# Graph Report - go-deploy-utility  (2026-12-07)

## Corpus Check
- 210 files · ~546,458 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 29 file(s) not represented in the graph (top: .golden 26, (none) 3)

## Summary
- 3064 nodes · 12567 edges · 154 communities (142 shown, 12 thin omitted)
- Extraction: 66% EXTRACTED · 34% INFERRED · 0% AMBIGUOUS · INFERRED: 4322 edges (avg confidence: 0.92)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `a6a6edd5`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- dev.sh
- fail
- runner_test.go
- goldens
- dev.ps1
- noticetest_test.go
- prompter_test.go
- abbrev_test.go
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
- deployManifest
- containercli.go
- dev-all.ps1
- core_test.go
- docInfo
- Exported names
- R3a tests
- systemd, systemd_test.go, client_test.go, state_test.go, show_test.go, linger_test.go, grammar_test.go
- T1 settled at its go-ahead (2026-12-06)
- Fake
- 3. The description (Go sketch)
- Tests by package
- R5 tests
- TestAssertPassesQuietly
- Env-file keys
- Quote
- kubernetes/fixtures_test.go
- Manifest
- 11. Resolve and pin the kube context
- testing.T
- 14. One check for the log tail count
- Check
- KV
- 18. Kubernetes objects a config no longer names are removed
- Surface review findings, 2026-11-15
- okCronJob
- 2.5 kube.Client (kubectl or oc)
- 6. Every artifact states its network mode
- 2. Operations
- 8. One gate for the test catalogue
- 9. Remove is idempotent on every platform
- tests
- The Kubernetes documents
- Spec
- Cmd
- github.com/hafio/go-deploy-utility/docs/review
- FieldError
- 2.2 containercli.Client (docker, podman, nerdctl engines and compose)
- 2. One table per secret type
- Ulimit
- The compose file
- The quadlet unit
- core.go
- 1. Tool A: solmq-conn-util
- Tests by package
- fixtureRefs
- Notice
- 2.3 podman.Client
- 2.4 systemd.Client
- node
- 1. Exported surface
- .Render
- 6.3 Inventory
- Docker delivery of tool-created TLS stores: is the script still the right way
- One catalogue (consolidation draft, 2026-11-17)
- 3.2 quadlet
- Smoke checks
- Result
- Plan R1: the workload package and its core checks
- Echo
- Package layout and build order
- Prompter
- cleanParts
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
- rootless_test.go
- runnertest_test.go
- R3a: `Spec`, its value types and its checks
- podman_test.go
- secretBuf
- Environment
- 7. Coverage of what A and B write today
- 19. One shape for the platform sections of the env file
- quadlet/extras_test.go
- 3. One step order for deploy and remove on every platform
- 7. One atomic write for files a tool installs
- Handoff: aligning solmq-conn-util and solace-util on Docker, Podman and Kubernetes
- Quote
- body.md
- Part 1: package `containerart/writer`
- posture_test.go
- Shared by all three renderers
- Config
- R4 tests
- Annotation
- 10. One deploy digest for podman units
- 15. Dev scripts build the pinned module unless asked for the checkout
- 17. A readiness wait for OnDelete StatefulSets
- 3. Alternatives
- inspect.go
- 13. A watch loop stops on an error no retry can fix
- To do
- 2. Per client (conventions, then each client)
- noticetest.go
- signalled
- TestEveryDocCarriesTheSupportNotice
- State
- tail
- E25. The list of inherent differences
- secretSource

## God Nodes (most connected - your core abstractions)
1. `Package layout and build order` - 206 edges
2. `6.3 Inventory` - 154 edges
3. `No decision needed` - 118 edges
4. `Exported names` - 83 edges
5. `FieldError` - 78 edges
6. `R5 tests` - 76 edges
7. `Cmd` - 68 edges
8. `Result` - 65 edges
9. `Str()` - 64 edges
10. `Runner` - 63 edges

## Surprising Connections (you probably didn't know these)
- `Why this step now` --references--> `Result`  [INFERRED]
  docs/design/2026-12-06-plan-t-clients.md → runner/result.go
- `3. House rules that bind the next session` --references--> `TestEveryDocCarriesTheSupportNotice()`  [INFERRED]
  docs/handoff/HANDOFF.md → docs_test.go
- `3.3 Rules for an executor` --references--> `Echo`  [INFERRED]
  docs/design/2026-11-15-shared-deploy-api.md → runner/echo.go
- `7. Next stages` --references--> `Echo`  [INFERRED]
  docs/handoff/HANDOFF.md → runner/echo.go
- `R3b not in this step` --references--> `Ulimit`  [INFERRED]
  docs/design/2026-11-28-plan-r3-spec-compose.md → containerart/workload/limits.go

## Import Cycles
- 2-file cycle: `internal/clientcore/attach_test.go -> internal/clientcore/core_test.go -> internal/clientcore/attach_test.go`
- 2-file cycle: `runner/print_test.go -> runner/result_test.go -> runner/print_test.go`
- 2-file cycle: `runner/print_test.go -> runner/setup_test.go -> runner/print_test.go`
- 2-file cycle: `runner/result_test.go -> runner/setup_test.go -> runner/result_test.go`
- 2-file cycle: `internal/clientcore/core_test.go -> internal/clientcore/state_test.go -> internal/clientcore/core_test.go`
- 2-file cycle: `runner/runnertest/runnertest.go -> runner/setup_test.go -> runner/runnertest/runnertest.go`
- 2-file cycle: `runner/runnertest/runnertest_test.go -> runner/setup_test.go -> runner/runnertest/runnertest_test.go`
- 2-file cycle: `systemd/client_test.go -> systemd/grammar_test.go -> systemd/client_test.go`
- 2-file cycle: `systemd/client_test.go -> systemd/linger_test.go -> systemd/client_test.go`
- 2-file cycle: `systemd/client_test.go -> systemd/show_test.go -> systemd/client_test.go`
- 2-file cycle: `systemd/client_test.go -> systemd/state_test.go -> systemd/client_test.go`
- 2-file cycle: `systemd/grammar_test.go -> systemd/linger_test.go -> systemd/grammar_test.go`
- 2-file cycle: `systemd/grammar_test.go -> systemd/show_test.go -> systemd/grammar_test.go`
- 2-file cycle: `systemd/grammar_test.go -> systemd/state_test.go -> systemd/grammar_test.go`
- 2-file cycle: `systemd/linger_test.go -> systemd/show_test.go -> systemd/linger_test.go`
- 2-file cycle: `systemd/linger_test.go -> systemd/state_test.go -> systemd/linger_test.go`
- 2-file cycle: `systemd/show_test.go -> systemd/state_test.go -> systemd/show_test.go`
- 2-file cycle: `execguard/charset_test.go -> execguard/hostpath_test.go -> execguard/charset_test.go`
- 2-file cycle: `runner/error_test.go -> runner/print_test.go -> runner/error_test.go`
- 2-file cycle: `runner/error_test.go -> runner/result_test.go -> runner/error_test.go`

## Communities (154 total, 12 thin omitted)

### Community 0 - "dev.sh"
Cohesion: 0.19
Nodes (19): c(), expand(), finish(), log_begin(), NO_COLOR, run(), dev.sh script, die() (+11 more)

### Community 1 - "fail"
Cohesion: 0.23
Nodes (13): validAPIVersion(), flatten(), prefixed(), index(), nameProblem(), checkExtras(), mountProblems(), placementProblems() (+5 more)

### Community 2 - "runner_test.go"
Cohesion: 0.11
Nodes (63): N2. The three capture helpers `Combined`, `Split`, `Output`, runner, runner_test.go, Runner seams, Combined(), Output(), Split(), attachFiles(), captureStdout() (+55 more)

### Community 3 - "goldens"
Cohesion: 0.19
Nodes (13): brokerIdentity(), brokerImage(), brokerMount(), brokerSecrets(), brokerUlimits(), connectorIdentity(), connectorImage(), fixtureAMinimal() (+5 more)

### Community 4 - "dev.ps1"
Cohesion: 0.22
Nodes (12): Get-Log(), Get-Now(), Invoke-Logged(), Task-build(), Task-cov(), Task-graphify(), Task-scan(), Task-test() (+4 more)

### Community 5 - "noticetest_test.go"
Cohesion: 0.25
Nodes (25): notice/noticetest, noticetest_test.go, AssertASCII(), Check(), CheckDocs(), block(), generated(), handWritten(), TestAssertASCIIRejectsControlAndNonASCII() (+17 more)

### Community 6 - "prompter_test.go"
Cohesion: 0.14
Nodes (24): TestLineReusesBufferedReader(), TestPromptYes(), TestPromptYesNo(), New(), TestAskNonTerminalNeverWrites(), TestAskUnansweredIsNotAnError(), TestGateCustomNoPromptFlagAndDoing(), TestGateNonTerminalFailsNamingTheFlag() (+16 more)

### Community 7 - "abbrev_test.go"
Cohesion: 0.21
Nodes (21): checkShort(), New(), mustPanic(), sample(), TestAccessorsReturnCopies(), TestDigitsAreAllowed(), TestEntriesCloneKeepsNilShort(), TestExpandResolvesBothSpellings() (+13 more)

### Community 8 - "EscapePercent"
Cohesion: 0.11
Nodes (20): EscapePercent(), 1. Facts this review settled, 2.1 Across the three plans, 2.2 Labels: gdu 1, 16, 18, 2.3 gdu 10, deploy digest, 2.5 gdu 6, 7, 9, 11 to 14, 17, 2.6 Dev scripts and init-devops, 2.7 A's file (+12 more)

### Community 12 - "go_pkg_fmt"
Cohesion: 0.08
Nodes (39): Checks the owner runs, Decided 2026-11-15, Decisions on the 2026-11-11 critical review, Decisions on the plan review, Labels (gdu 1, 16, 18), Other items, Readings the owner confirmed (2026-11-15), Releases (+31 more)

### Community 13 - "Str"
Cohesion: 0.14
Nodes (36): block(), TestBlockComposeMarkers(), TestBlockEmptyLinesCarryNoIndent(), TestBlockIndentIndicator(), TestBlockKubernetesNoKeep(), TestBlockRefusals(), TestBlockRefusalsMatchCheckInlineText(), TestErrorText() (+28 more)

### Community 14 - "Rules"
Cohesion: 0.11
Nodes (25): CheckValue(), 7. Open points, Docs edits across the whole plan, Executor and order of work per part, Open points for the owner, Plan T: the clients, Settled points (decided in the sources; the plan only applies them), T5 to T9 (less detail, see "Order of parts") (+17 more)

### Community 16 - "execguard_test.go"
Cohesion: 0.15
Nodes (42): N11. One exported check for a plain value (`execguard` charset check), N13. `IsControl` and U+0085 (NEL), execguard, execguard_test.go, Approve(), base(), Check(), checkBinary(), checkFlagShape() (+34 more)

### Community 17 - "4. One table per field"
Cohesion: 0.15
Nodes (13): 4. One table per field, compose.File.Project, Entrypoint and command (not fields, P4), quadlet.Unit.Description, Rootful, Spec.Env, Spec.Identity, Spec.Image, Spec.Network (+5 more)

### Community 18 - "artifacttest.go"
Cohesion: 0.13
Nodes (33): unitLine, CheckAbsent(), checkComposeSecret(), CheckQuadletKeys(), CheckQuadletPosture(), CheckSecretTargets(), composeSecretItems(), HostNetwork() (+25 more)

### Community 19 - "nsgate_test.go"
Cohesion: 0.40
Nodes (14): kube/nsgate, nsgate_test.go, listing(), obj(), occupants(), TestDeleteProbe(), TestListArgv(), TestOccupantsCountsForeignObjects(), TestOccupantsDiscountsClusterDefaults() (+6 more)

### Community 20 - "3. Renderers"
Cohesion: 0.12
Nodes (16): 3.1 compose, 3.3 kubernetes, 3. Renderers, compose: census notes, compose: differences, compose: extras, compose: model, compose: owner questions (+8 more)

### Community 21 - "go_pkg_errors"
Cohesion: 0.26
Nodes (8): cancelled(), Classify(), TestQuote(), TestQuoteEscapesUnprintable(), Error, kinds(), TestErrorIsKind(), Setup

### Community 22 - "6.3 Inventory"
Cohesion: 0.11
Nodes (43): T7: `kube.Client` part 1 (catalogue 2.5), 2.4 gdu 2, 3, 4, N52. The module refuses to delete a protected namespace itself, kube, kube_test.go, 12. A bound on every delete, Decided, Goal, Inputs from the solace-util review to items 1 to 4 and 9 (+35 more)

### Community 23 - "go-deploy-utility"
Cohesion: 0.25
Nodes (6): Development, go-deploy-utility, Licence, Packages, Status, Using it

### Community 24 - "Package layout and build order"
Cohesion: 0.12
Nodes (62): CheckKubernetesOwnership(), CheckKubernetesPosture(), KubernetesWidening(), CheckContainerPath(), ValidDataKey(), ValidKubeCPU(), Join(), 8.1 Today (+54 more)

### Community 25 - "watch_test.go"
Cohesion: 0.05
Nodes (59): What each version adds, Accepted (not re-litigated), build, cicd, conventions, correctness, Coverage, CR-0001 [minor] [new] Exported API with no consumer in either tool (+51 more)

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
Cohesion: 0.17
Nodes (27): TestExtrasPosition(), fixtureEdges(), fixtureLeanRootful(), allFields(), refuse(), rep(), sectionKeys(), TestRenderCollectsEveryProblem() (+19 more)

### Community 30 - "deployManifest"
Cohesion: 0.13
Nodes (36): configured(), TestCrossDocumentConfigMap(), TestCrossDocumentIdentity(), TestWorkloadPodLabelsInMetadata(), initSpec(), inOrder(), TestDeploymentCollectsEveryProblem(), TestDeploymentErrorPrefix() (+28 more)

### Community 31 - "containercli.go"
Cohesion: 0.09
Nodes (47): ByImage(), composeCmd(), ComposeDown(), ComposeUp(), EngineHint(), Exec(), HasName(), Info() (+39 more)

### Community 32 - "dev-all.ps1"
Cohesion: 0.38
Nodes (9): Get-Name(), Get-NoticeEnd(), Get-Required(), Invoke-Pin(), Invoke-Resolve(), Die(), Sync-Parity(), Show-Notice() (+1 more)

### Community 33 - "core_test.go"
Cohesion: 0.12
Nodes (59): countW, events, rig, T1 tests, Tests, internal/clientcore, core_test.go, state_test.go, sessionCore(), sessionFake() (+51 more)

### Community 34 - "docInfo"
Cohesion: 0.11
Nodes (22): identProblems(), validKind(), controller(), replicaProblems(), jobEntries(), runProblems(), noBody(), typed() (+14 more)

### Community 35 - "Exported names"
Cohesion: 0.04
Nodes (55): TestValidName(), ValidName(), 10. Rulings after the surface review, Spec.Name, 2. Rulings needed, in order, 4. Defects found on the way, Exported names, Group: confirm, abbrev, watch and platform words (+47 more)

### Community 36 - "R3a tests"
Cohesion: 0.11
Nodes (42): configsAt(), mountsAt(), secretsAt(), TestCheckContainerPath(), TestCheckTargets(), TestCheckTargetsNoPathEchoed(), TestConfigCheck(), TestMountCheck() (+34 more)

### Community 37 - "systemd, systemd_test.go, client_test.go, state_test.go, show_test.go, linger_test.go, grammar_test.go"
Cohesion: 0.11
Nodes (51): Tests, Tests (`systemd/client_test.go`, `state_test.go`, ...), systemd, systemd_test.go, client_test.go, state_test.go, show_test.go, linger_test.go, grammar_test.go, New(), asError(), assertCall(), assertRefused(), badUnits() (+43 more)

### Community 38 - "T1 settled at its go-ahead (2026-12-06)"
Cohesion: 0.08
Nodes (41): IsControl(), IsInvisible(), IsSpace(), TestCheckValue(), TestCheckValueNoEcho(), TestIsControl(), TestIsControlNEL(), TestIsInvisible() (+33 more)

### Community 39 - "Fake"
Cohesion: 0.22
Nodes (9): 3.1 One client per command family, 3.2 Output and results, 3.3 Rules for an executor, 3.5 What stays in each tool, 3.6 Example, 3. Shape, cloneStrings(), Fake (+1 more)

### Community 40 - "3. The description (Go sketch)"
Cohesion: 0.09
Nodes (48): quantity(), kubeQuantity(), kubeSuffixes(), sizeCheck(), ValidMemory(), ValidShmSize(), duplicateNames(), index() (+40 more)

### Community 41 - "Tests by package"
Cohesion: 0.36
Nodes (13): envref, envref_test.go, env(), ref(), TestCheckBothSet(), TestCheckInvalidName(), TestCheckReferenceForm(), TestMessagesNeverCarryTheValue(), TestRefWiringErrors() (+5 more)

### Community 42 - "R5 tests"
Cohesion: 0.13
Nodes (46): rawDoc(), TestCustomBody(), TestCustomGrammar(), TestCustomRefusesTypedKinds(), TestRawInRender(), TestRawText(), typedKindNames(), widget() (+38 more)

### Community 43 - "TestAssertPassesQuietly"
Cohesion: 0.16
Nodes (22): recorder, AssertAbsent(), AssertComposePosture(), AssertKubernetesOwnership(), AssertKubernetesPosture(), AssertQuadletKeys(), AssertQuadletPosture(), AssertSecretTargets() (+14 more)

### Community 44 - "Env-file keys"
Cohesion: 0.08
Nodes (25): E10. B's operator pull Secret when the broker's is "existing", E11. B's admin password together with "existing", E12. Memory and CPU: one key name, two unit grammars, E13. Placement keys on Kubernetes, E14. Spread and B's always-on anti-affinity, E15. The Service block on Kubernetes, E16. A gains `docker.compose`; command keys take a list, E17. Which programs `docker.command` and `docker.compose` may name (+17 more)

### Community 45 - "Quote"
Cohesion: 0.23
Nodes (8): Quote(), TestQuote(), blockProblem(), dataKeyProblem(), dotted(), keywordKeyProblem(), validVarName(), emitter

### Community 46 - "kubernetes/fixtures_test.go"
Cohesion: 0.14
Nodes (59): kubeDoc, File, golden, CheckComposePosture(), kubeDocs(), kubeScalar(), parseKubeDoc(), TestExtrasAEntrypointCommandTmpfs() (+51 more)

### Community 47 - "Manifest"
Cohesion: 0.16
Nodes (32): brokerCR(), brokerIdentity(), deploymentGoldens(), fixtureADeployment(), fixtureAImageUser(), fixtureASecrets(), fixtureAStorage(), fixtureBarePod() (+24 more)

### Community 48 - "11. Resolve and pin the kube context"
Cohesion: 0.33
Nodes (6): 11. Resolve and pin the kube context, Decided, Goal, Scope, Today, Undecided

### Community 49 - "testing.T"
Cohesion: 0.07
Nodes (55): healthy(), TestHealthCheck(), TestHealthQuadletRefusesShellCharacters(), TestHealthRetriesEchoesTheNumber(), TestParseSeconds(), sinkSize(), TestParseLimitRefuses(), TestUlimitCheck() (+47 more)

### Community 50 - "14. One check for the log tail count"
Cohesion: 0.33
Nodes (6): 14. One check for the log tail count, Decided, Goal, Scope, Today, Undecided

### Community 51 - "Check"
Cohesion: 0.10
Nodes (34): Consuming go-deploy-utility, Develop against a local checkout, Pin an exact version, Release and merge order, Road to the breaking tag, The ordering constraint, What "ready" means per tool, N70. `paritydoc.CheckFile` (+26 more)

### Community 52 - "KV"
Cohesion: 0.17
Nodes (34): TestExtrasRefuseInterpolation(), labelsNode(), mountLine(), serviceNode(), topNodes(), antiAffinity(), brokerSpec(), extraEntries() (+26 more)

### Community 53 - "18. Kubernetes objects a config no longer names are removed"
Cohesion: 0.33
Nodes (6): 18. Kubernetes objects a config no longer names are removed, Decided, Goal, Scope, Today, Undecided

### Community 54 - "Surface review findings, 2026-11-15"
Cohesion: 0.18
Nodes (11): 4.1 Alignment, 4.2 Owner questions, 4.3 Notes, 4.4 Verifier, 4. Env keys (gdu 19), 5. Critic, Contradictions, Gaps (+3 more)

### Community 55 - "okCronJob"
Cohesion: 0.13
Nodes (31): TestDeploymentGolden(), kindManifest(), readGolden(), jobTemplate(), okCronJob(), okJob(), TestCronJobConcurrency(), TestCronJobSchedule() (+23 more)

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
Cohesion: 0.10
Nodes (21): K10. Instance label of the operator's pull Secret, K11. Registry key when the image names none, K12. A's own affinity block, K13. A dollar sign in exec probes, K14. How the Secret file mode is written, K15. One list of what a manifest writes, K16. The size limit of one applied object, K17. Volume sources other than NFS (+13 more)

### Community 63 - "Spec"
Cohesion: 0.08
Nodes (43): quadletKeySince(), checkDescription(), checkExtras(), flatten(), checkObjectName(), checkTarget(), quadletTarget(), TestQuadletTargets() (+35 more)

### Community 64 - "Cmd"
Cohesion: 0.06
Nodes (43): Conventions, go-deploy-utility, Process, selfWrap, wrapped, 1. Direction, 2. What each tool repeats today, 4. Effect on what is decided (+35 more)

### Community 66 - "FieldError"
Cohesion: 0.08
Nodes (50): selectorProblems(), checkSchedule(), scheduleMacros(), annotationProblems(), fail(), scopeProblem(), nfsPath(), nfsServer() (+42 more)

### Community 67 - "2.2 containercli.Client (docker, podman, nerdctl engines and compose)"
Cohesion: 0.12
Nodes (16): 2.2 containercli.Client (docker, podman, nerdctl engines and compose), ComposeDown, ComposeUp, ComposeVersion (new, ruling 6), CopyTo, CopyFrom (new, ruling 6), Exec, ExecOutput, Attach (ruling 5), Info, Inspect (+8 more)

### Community 68 - "2. One table per secret type"
Cohesion: 0.14
Nodes (14): 1. Purpose and the proposed rule, 2.1 Kubernetes credentials (A connection credentials; B admin, monitor, psk), 2.2 Kubernetes image pull (broker or connector namespace), 2.3 B operator `regcred` (A has no operator), 2.4 TLS (A stores Secret and per-store existing Secrets; B server TLS), 2.5 B additional users, 2.6 Docker compose secrets (both), 2.7 Podman secrets (both) (+6 more)

### Community 69 - "Ulimit"
Cohesion: 0.09
Nodes (18): isAlnum(), validDigest(), validRegistry(), validRepository(), validTag(), validLabelValue(), validQualifiedName(), limitValue() (+10 more)

### Community 70 - "The compose file"
Cohesion: 0.14
Nodes (14): C10. Inline text that does not end in exactly one newline, C11. One service per file, C12. Named volumes and other networks, C1. One order of keys in the file, C2. B's word "bridge" would move every deploy to docker's shared bridge, C3. Read-only root and how compose hands over secrets, C4. Does the project network carry labels, C5. A secret or config target must not sit under a mount (+6 more)

### Community 71 - "The quadlet unit"
Cohesion: 0.13
Nodes (15): No decision needed, Q10. First line of the unit, Q11. `WantedBy` follows rootful or rootless, Q1. How B gets its `[Service]` limit lines, Q2. The compare of the installed unit stays beside the digest label, Q3. Line order inside the unit, Q4. Which lines are written quoted, and what is escaped where, Q5. File mode of the installed unit: 0600 or 0644 (+7 more)

### Community 72 - "core.go"
Cohesion: 0.10
Nodes (24): docs, smoke, least privilege, Files and names, T2 settled at its go-ahead (2026-12-06), T2: the attach session, the terminal and the `Target` interface, internal/terminal, terminal_test.go, terminal_linux_test.go, console_windows_test.go, isTerminal(), notTerminal(), EnableVT() (+16 more)

### Community 73 - "1. Tool A: solmq-conn-util"
Cohesion: 0.14
Nodes (14): 1. Tool A: solmq-conn-util, 2. Tool B: solace-util, 3. Moves, 4. The owner's answers (2026-11-18), 5. Still open, A: docker, A: image, A: kubernetes (+6 more)

### Community 74 - "Tests by package"
Cohesion: 0.13
Nodes (24): Decode(), TestContainersArgv(), TestDecodeDocker(), TestDecodeHealthSpellings(), TestDecodeNeverReadsEnv(), TestDecodePartial(), TestDecodePodman(), TestDecodePodmanTopLevelSecrets() (+16 more)

### Community 75 - "fixtureRefs"
Cohesion: 0.16
Nodes (18): marker(), topLevel(), aConfigs(), fixtureRefs(), lines(), rawCRD(), rawDeployment(), rawNamespace() (+10 more)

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

### Community 82 - ".Render"
Cohesion: 0.22
Nodes (10): Setting, checkExtras(), flatten(), plainKey(), ValidProject(), Map(), Conflicts between sources, and how the plan reads them, Plan R3: the container description and the compose renderer (+2 more)

### Community 83 - "6.3 Inventory"
Cohesion: 0.09
Nodes (36): Set, IsCharDevice(), StdinIsTerminal(), T5: `rootless.Host` and the pure refusals (ruling 7, catalogue 5), 6.3 Inventory, N15. `envref.ValidName`, N16. One home for the terminal facts, and the Windows console switch for attached sessions, N1. Who marks a bad input as exit code 2 (+28 more)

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

### Community 88 - "Result"
Cohesion: 0.10
Nodes (33): class, Cmd, Core, docs/test.md, smoke, docs, Order of parts and why, T3 settled at its go-ahead (2026-12-07), T3: `systemd.Client`, T3: `systemd.Client` (not yet run) (+25 more)

### Community 89 - "Plan R1: the workload package and its core checks"
Cohesion: 0.33
Nodes (6): Docs in the same step, Gates (the owner runs them), Package, Plan R1: the workload package and its core checks, Tests, Why this step first

### Community 90 - "Echo"
Cohesion: 0.19
Nodes (13): Packages and imports (review item 5, for the clients), 5.3 Runner seams (why nothing is shared yet), 6.2 Repo B, solace-util, A.7.1 Runtime layer: docker, podman, kubectl, Stage 1: B runner seam, minimum for stdin plus env, N7. One text form for a whole command (`Quote`, `MaskEnv`, `Call.String`, `Announce`), Echo, MaskEnv() (+5 more)

### Community 91 - "Package layout and build order"
Cohesion: 0.15
Nodes (31): IsNotTerminal(), ComposeDigest(), Printable(), 3.4 Catalogue, docs, smoke, least privilege, Open point 22: when each tool adopts, T4: `podman.Client`, The core (`internal/clientcore`) and what T1 adds to `runner` (+23 more)

### Community 92 - "Prompter"
Cohesion: 0.14
Nodes (18): countingReader, Form, Line(), Yes(), YesNo(), NotTerminalError, Options, Prompter (+10 more)

### Community 93 - "cleanParts"
Cohesion: 0.35
Nodes (10): podParts, checkContainers(), checkPod(), countLine(), indented(), indentOf(), pad(), cleanParts() (+2 more)

### Community 94 - "Appendix C: deferred code stages (not in this plan, separate approval)"
Cohesion: 0.11
Nodes (18): A.1 Facts that shape the answer, A.2 Enforcement options, weakest to strongest, A.3 Key format and verification (options 1 and 2), A.4 Where the key comes from, A.5 Where the gate plugs in, A.6 Shared module, A.8 Shared module: layout and GitHub mechanics, Appendix A: research notes (licensing and shared module) (+10 more)

### Community 95 - "Surface review, 2026-11-15"
Cohesion: 0.50
Nodes (4): 1. Verdict, 5. Not verified, 6. Next work, Surface review, 2026-11-15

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
Cohesion: 0.20
Nodes (16): N49. How the namespace check lists what is in a namespace, N55. `Object` moves to `kube`, and `Occupants` takes and returns `Object`, 1. Ownership labels on every artifact, Decided, Goal, Scope, Today, Undecided (+8 more)

### Community 118 - "rootless_test.go"
Cohesion: 0.21
Nodes (19): rootless, rootless_test.go, dirs(), env(), procLimits(), TestCheckCore(), TestCheckIDMap(), TestCheckLinger(), TestDecide() (+11 more)

### Community 119 - "runnertest_test.go"
Cohesion: 0.26
Nodes (16): runner/runnertest, runnertest_test.go, cmd(), files(), TestAssertResult(), TestFakeAttach(), TestFakeConcurrentUse(), TestFakeCopiesItsInputs(), TestFakeFailOn() (+8 more)

### Community 120 - "R3a: `Spec`, its value types and its checks"
Cohesion: 0.40
Nodes (5): R3a coverage, R3a docs, in the same step, R3a effect on the tools, R3a: `Spec`, its value types and its checks, R3a verification (the owner runs them)

### Community 121 - "podman_test.go"
Cohesion: 0.23
Nodes (16): podman, podman_test.go, env(), homeAt(), TestCreateSecretEmptyValueIsNonNil(), TestCreateSecretLabelOrder(), TestCreateSecretReplaceIsOneCall(), TestCreateSecretValueOnlyOnStdin(), TestIDMapArgv() (+8 more)

### Community 123 - "Environment"
Cohesion: 0.12
Nodes (28): Environment(), Escape(), TestEnvironmentIsAlwaysQuoted(), TestEscapePercent(), TestEscapeWritesControlsAsCEscapes(), TestPostureBytes(), TestQuadletEscape(), TestSecretLine() (+20 more)

### Community 124 - "7. Coverage of what A and B write today"
Cohesion: 0.33
Nodes (6): 7.1 A, compose (internal/dockergen/dockergen.go), 7.2 A, quadlet (internal/podmangen/podmangen.go), 7.4 B, compose (internal/render/render.go), 7.5 B, quadlet (internal/render/render.go), 7.7 Lines no field covers, 7. Coverage of what A and B write today

### Community 125 - "19. One shape for the platform sections of the env file"
Cohesion: 0.33
Nodes (6): 19. One shape for the platform sections of the env file, Decided, Goal, Scope, Today, Undecided

### Community 126 - "quadlet/extras_test.go"
Cohesion: 0.36
Nodes (9): TestExtrasAllowed(), TestExtrasDenied(), TestExtrasKeyGrammar(), TestExtrasTmpfsAndRepeats(), TestExtrasValueGrammar(), withExtras(), errLines(), extras_test.go (+1 more)

### Community 127 - "3. One step order for deploy and remove on every platform"
Cohesion: 0.33
Nodes (6): 3. One step order for deploy and remove on every platform, Decided, Goal, Scope, Today, Undecided

### Community 128 - "7. One atomic write for files a tool installs"
Cohesion: 0.33
Nodes (6): 7. One atomic write for files a tool installs, Decided, Goal, Scope, Today, Undecided

### Community 129 - "Handoff: aligning solmq-conn-util and solace-util on Docker, Podman and Kubernetes"
Cohesion: 0.12
Nodes (15): 2. State at export, 3. House rules that bind the next session, 4. Decisions already taken, 5.1 Same in both (the contract), 5.2 Different by policy, 5. Exact similarities and differences, 6.1 Repo A, solmq-conn-util, 6.3 Not scanned or not verified (+7 more)

### Community 130 - "Quote"
Cohesion: 0.15
Nodes (29): Secret, Escape(), FlowList(), Quote(), ServiceSecrets(), goldenSecrets(), TestComposeQuoteEscapes(), TestEscape() (+21 more)

### Community 131 - "body.md"
Cohesion: 0.40
Nodes (4): Contract, Decisions, Divergences, Inherent differences

### Community 132 - "Part 1: package `containerart/writer`"
Cohesion: 0.35
Nodes (8): escapeQuoted(), percent(), sectionIndex(), sectionName(), Part 1: package `containerart/writer`, Settled at drafting (build notes, no owner decision), `writer.Unit` needs one change, Unit

### Community 133 - "posture_test.go"
Cohesion: 0.14
Nodes (34): TestWideningKeysAreDenied(), internal/posture, posture_test.go, composeEntries(), ComposeExtra(), ComposeExtraKeys(), kubernetesContainerEntries(), KubernetesContainerExtra(), KubernetesContainerExtraKeys() (+26 more)

### Community 134 - "Shared by all three renderers"
Cohesion: 0.13
Nodes (15): No decision needed, S10. Check at load as well as at render, S11. How `generate` writes its output file, S12. What a host name may contain, S13. What a time zone may contain, S2. Which settings get their own field, S3. A stated root user against a forgotten one, S4. The `solution` and `developed-by` labels (+7 more)

### Community 136 - "Config"
Cohesion: 0.18
Nodes (12): pathed(), configData(), limitValue(), mountLine(), CheckTargets(), targetProblems(), under(), configKey() (+4 more)

### Community 137 - "R4 tests"
Cohesion: 0.29
Nodes (14): hashWithout(), TestDigestDeterministic(), TestDigestIndependentOfKeyAndEnvVar(), TestDigestIsHashOfUnitWithoutDigestLine(), TestDigestMovesWithEveryInput(), TestDigestOfGolden(), TestDigestWithoutKey(), fixtureAFull() (+6 more)

### Community 138 - "Annotation"
Cohesion: 0.40
Nodes (6): The ownership labels, the annotations, and how the link-time variable is added, internal/libver, libver_test.go, Annotation(), annotation(), TestStampedValue(), TestUnstampedIsDevel()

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

### Community 143 - "inspect.go"
Cohesion: 0.31
Nodes (6): Containers(), N26. Where the inspect types and `Decode` live, Container, Mount, State, wire

### Community 144 - "13. A watch loop stops on an error no retry can fix"
Cohesion: 0.40
Nodes (5): 13. A watch loop stops on an error no retry can fix, Decided, Goal, Scope, Undecided

### Community 145 - "To do"
Cohesion: 0.25
Nodes (8): 20. Tool bugs found during the surface review, 4. Builders refuse a name outside its grammar, Goal, Goal, To do, Today, Undecided, Undecided

### Community 146 - "2. Per client (conventions, then each client)"
Cohesion: 0.33
Nodes (6): 2.1.1 Method counts, 2.1 Set-up, writers, Run and Output (rulings 1 to 3), 2.6 kube/rbac and kube/nsgate, 2. Per client (conventions, then each client), nsgate.Read, rbac.Run

### Community 147 - "noticetest.go"
Cohesion: 0.27
Nodes (7): CR-0013 [nit] [new] CheckDocs passes when Exclude removes every selected doc, 6.1 Counts, Assert(), AssertDocs(), describe(), noDocsError, Options

### Community 149 - "TestEveryDocCarriesTheSupportNotice"
Cohesion: 0.25
Nodes (8): Align docker, podman and kubernetes behaviour across solmq-conn-util and solace-util, Context, Files, parity.md content, Stage 0: capture (both repos, docs only), Verification, root, docs_test.go, TestEveryDocCarriesTheSupportNotice()

### Community 152 - "E25. The list of inherent differences"
Cohesion: 0.67
Nodes (3): E25. The list of inherent differences, No decision needed, Settled by the rulings

### Community 153 - "secretSource"
Cohesion: 0.40
Nodes (4): secretVolumes(), secretItem, secretSource, secretVolume

## Knowledge Gaps
- **3 isolated node(s):** `NO_COLOR`, `github.com/hafio/go-deploy-utility`, `github.com/hafio/go-deploy-utility/docs/review`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 612 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **12 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Package layout and build order` connect `Package layout and build order` to `fail`, `Quote`, `runner_test.go`, `Part 1: package `containerart/writer``, `posture_test.go`, `EscapePercent`, `Config`, `go_pkg_fmt`, `Str`, `Rules`, `inspect.go`, `execguard_test.go`, `artifacttest.go`, `go_pkg_errors`, `6.3 Inventory`, `Package layout and build order`, `watch_test.go`, `quadlet/unit_test.go`, `containercli.go`, `core_test.go`, `docInfo`, `Exported names`, `R3a tests`, `T1 settled at its go-ahead (2026-12-06)`, `Fake`, `3. The description (Go sketch)`, `R5 tests`, `TestAssertPassesQuietly`, `Quote`, `kubernetes/fixtures_test.go`, `Manifest`, `KV`, `okCronJob`, `Spec`, `Cmd`, `FieldError`, `core.go`, `Tests by package`, `Notice`, `.Render`, `6.3 Inventory`, `Result`, `Echo`, `Prompter`, `nsgate.go`, `Environment`?**
  _High betweenness centrality (0.143) - this node is a cross-community bridge._
- **Are the 205 inferred relationships involving `Package layout and build order` (e.g. with `CheckValue()` and `IsSpace()`) actually correct?**
  _`Package layout and build order` has 205 INFERRED edges - model-reasoned connections that need verification._
- **What connects `NO_COLOR`, `github.com/hafio/go-deploy-utility`, `github.com/hafio/go-deploy-utility/docs/review` to the rest of the system?**
  _3 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `runner_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.1125 - nodes in this community are weakly interconnected._
- **Why does `Runner` connect `Cmd` to `runner_test.go`, `EscapePercent`, `go_pkg_fmt`, `Rules`, `inspect.go`, `To do`, `noticetest.go`, `go_pkg_errors`, `containercli.go`, `systemd, systemd_test.go, client_test.go, state_test.go, show_test.go, linger_test.go, grammar_test.go`, `T1 settled at its go-ahead (2026-12-06)`, `kubernetes/fixtures_test.go`, `core.go`, `6.3 Inventory`, `Result`, `Echo`, `Package layout and build order`, `nsgate.go`, `runnertest_test.go`?**
  _High betweenness centrality (0.090) - this node is a cross-community bridge._
- **Are the 153 inferred relationships involving `6.3 Inventory` (e.g. with `.Entries()` and `.Expand()`) actually correct?**
  _`6.3 Inventory` has 153 INFERRED edges - model-reasoned connections that need verification._
- **Should `prompter_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.135632183908046 - nodes in this community are weakly interconnected._