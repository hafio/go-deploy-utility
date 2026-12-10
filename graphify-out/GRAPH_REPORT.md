# Graph Report - go-deploy-utility  (2026-12-10)

## Corpus Check
- 261 files · ~620,447 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 29 file(s) not represented in the graph (top: .golden 26, (none) 3)

## Summary
- 3626 nodes · 16386 edges · 162 communities (150 shown, 12 thin omitted)
- Extraction: 67% EXTRACTED · 33% INFERRED · 0% AMBIGUOUS · INFERRED: 5431 edges (avg confidence: 0.91)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `48167156`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- dev.sh
- 4. One table per field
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
- node
- R5 tests
- execguard_test.go
- .DeleteNamed
- artifacttest.go
- nsgate_test.go
- 3. Renderers
- deployManifest
- Settled by the rulings
- go-deploy-utility
- Package layout and build order
- watch_test.go
- Plan review findings, 2026-11-13
- context.Context
- dev-all.sh
- R4 tests
- Str
- testing.T
- dev-all.ps1
- core_test.go
- .problems
- Exported names
- R3a tests
- go_pkg_errors
- Catalogue against the shipped code
- File
- FieldError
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
- Runner
- 18. Kubernetes objects a config no longer names are removed
- Surface review findings, 2026-11-15
- T1 settled at its go-ahead (2026-12-06)
- 2.5 kube.Client (kubectl or oc)
- 6. Every artifact states its network mode
- 2. Operations
- 8. One gate for the test catalogue
- 9. Remove is idempotent on every platform
- Tests
- The Kubernetes documents
- fixtureRefs
- Shared deployment API (design note)
- github.com/hafio/go-deploy-utility/docs/review
- runner/runnertest, runnertest_test.go
- 2.2 containercli.Client (docker, podman, nerdctl engines and compose)
- 2. One table per secret type
- Printable
- The compose file
- The quadlet unit
- terminal/terminal_test.go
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
- Findings by area
- No decision needed
- Prompter
- kube/client_test.go
- Appendix C: deferred code stages (not in this plan, separate approval)
- os.File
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
- Open points for the owner
- .Render
- cleanParts
- Manifest
- Seq
- Appendix A: research notes (licensing and shared module)
- Spec
- containerart/kubernetes
- 19. One shape for the platform sections of the env file
- Handoff: aligning solmq-conn-util and solace-util on Docker, Podman and Kubernetes
- 3. One step order for deploy and remove on every platform
- 7. One atomic write for files a tool installs
- Runner
- compose_test.go
- okCronJob
- Environment
- posture_test.go
- Shared by all three renderers
- Decisions on the 2026-11-11 critical review
- developer.md
- Result
- fixtureBPrimary
- 10. One deploy digest for podman units
- 15. Dev scripts build the pinned module unless asked for the checkout
- NewWith
- 3. Alternatives
- TestEveryDocCarriesTheSupportNotice
- fakeInfo
- okStatefulSet
- 2. Per client (conventions, then each client)
- noticetest.go
- 16. One behaviour for stale podman secrets
- 5. One diff helper for golden tests
- Client
- 17. A readiness wait for OnDelete StatefulSets
- 2. One guideline for expansion in config values
- Critical review - go-deploy-utility
- 13. A watch loop stops on an error no retry can fix
- To do
- body.md
- signalled
- K18. Kinds and fields nobody uses yet
- writes
- countW

## God Nodes (most connected - your core abstractions)
1. `Package layout and build order` - 237 edges
2. `6.3 Inventory` - 153 edges
3. `Result` - 137 edges
4. `No decision needed` - 117 edges
5. `Client` - 107 edges
6. `containercli, containercli_test.go, client_test.go, list_test.go, inspect_client_test.go, stats_test.go, endpoint_test.go, compose_test.go, lifecycle_test.go, exec_test.go, target_test.go, pull_test.go` - 105 edges
7. `Client` - 104 edges
8. `Exported names` - 83 edges
9. `FieldError` - 79 edges
10. `Seq()` - 79 edges

## Surprising Connections (you probably didn't know these)
- `3.3 Rules for an executor` --references--> `Echo`  [INFERRED]
  docs/design/2026-11-15-shared-deploy-api.md → runner/echo.go
- `7. Next stages` --references--> `Echo`  [INFERRED]
  docs/handoff/HANDOFF.md → runner/echo.go
- `Why this step now` --references--> `Result`  [INFERRED]
  docs/design/2026-12-06-plan-t-clients.md → runner/result.go
- `R3b not in this step` --references--> `Ulimit`  [INFERRED]
  docs/design/2026-11-28-plan-r3-spec-compose.md → containerart/workload/limits.go
- `Why this step fourth` --references--> `Spec`  [INFERRED]
  docs/design/2026-12-05-plan-r4-quadlet.md → containerart/workload/spec.go

## Import Cycles
- 2-file cycle: `kube/client_test.go -> kube/get_test.go -> kube/client_test.go`
- 2-file cycle: `kube/client_test.go -> kube/namespace_test.go -> kube/client_test.go`
- 2-file cycle: `kube/client_test.go -> kube/pods_client_test.go -> kube/client_test.go`
- 2-file cycle: `kube/client_test.go -> kube/rollout_test.go -> kube/client_test.go`
- 2-file cycle: `kube/pods_test.go -> kube/rollout_test.go -> kube/pods_test.go`
- 2-file cycle: `kube/get_test.go -> kube/pods_test.go -> kube/get_test.go`
- 2-file cycle: `kube/get_test.go -> kube/namespace_test.go -> kube/get_test.go`
- 2-file cycle: `kube/get_test.go -> kube/pods_client_test.go -> kube/get_test.go`
- 2-file cycle: `kube/get_test.go -> kube/rollout_test.go -> kube/get_test.go`
- 2-file cycle: `kube/namespace_test.go -> kube/pods_test.go -> kube/namespace_test.go`
- 2-file cycle: `kube/namespace_test.go -> kube/pods_client_test.go -> kube/namespace_test.go`
- 2-file cycle: `kube/namespace_test.go -> kube/rollout_test.go -> kube/namespace_test.go`
- 2-file cycle: `kube/pods_client_test.go -> kube/pods_test.go -> kube/pods_client_test.go`
- 2-file cycle: `kube/pods_client_test.go -> kube/rollout_test.go -> kube/pods_client_test.go`
- 2-file cycle: `internal/clientcore/attach_test.go -> internal/clientcore/core_test.go -> internal/clientcore/attach_test.go`
- 2-file cycle: `runner/print_test.go -> runner/result_test.go -> runner/print_test.go`
- 2-file cycle: `runner/print_test.go -> runner/setup_test.go -> runner/print_test.go`
- 2-file cycle: `runner/result_test.go -> runner/setup_test.go -> runner/result_test.go`
- 2-file cycle: `containercli/client_test.go -> containercli/compose_test.go -> containercli/client_test.go`
- 2-file cycle: `containercli/client_test.go -> containercli/endpoint_test.go -> containercli/client_test.go`

## Communities (162 total, 12 thin omitted)

### Community 0 - "dev.sh"
Cohesion: 0.19
Nodes (19): c(), expand(), finish(), log_begin(), NO_COLOR, run(), dev.sh script, die() (+11 more)

### Community 1 - "4. One table per field"
Cohesion: 0.05
Nodes (44): ParseSeconds(), TestParseSeconds(), ParseImage(), validDigest(), validRegistry(), validRepository(), validTag(), ParsePort() (+36 more)

### Community 2 - "runner_test.go"
Cohesion: 0.11
Nodes (63): N2. The three capture helpers `Combined`, `Split`, `Output`, runner, runner_test.go, Runner seams, Combined(), Output(), Split(), attachFiles(), captureStdout() (+55 more)

### Community 3 - "containercli, containercli_test.go, client_test.go, list_test.go, inspect_client_test.go, stats_test.go, endpoint_test.go, compose_test.go, lifecycle_test.go, exec_test.go, target_test.go, pull_test.go"
Cohesion: 0.07
Nodes (103): New(), always(), asError(), assertArgvs(), assertNoMarker(), assertRefused(), dockerArgv(), dockerRig() (+95 more)

### Community 4 - "dev.ps1"
Cohesion: 0.22
Nodes (12): Get-Log(), Get-Now(), Invoke-Logged(), Task-build(), Task-cov(), Task-graphify(), Task-scan(), Task-test() (+4 more)

### Community 5 - "noticetest_test.go"
Cohesion: 0.26
Nodes (23): notice/noticetest, noticetest_test.go, AssertASCII(), block(), generated(), handWritten(), TestAssertASCIIRejectsControlAndNonASCII(), TestAssertHelpers(), TestCheckAcceptsBothToolShapes() (+15 more)

### Community 6 - "prompter_test.go"
Cohesion: 0.13
Nodes (27): TestLineReusesBufferedReader(), TestPromptYes(), TestPromptYesNo(), IsNotTerminal(), New(), TestAskNonTerminalNeverWrites(), TestAskUnansweredIsNotAnError(), TestGateCustomNoPromptFlagAndDoing() (+19 more)

### Community 7 - "Client"
Cohesion: 0.14
Nodes (24): Client, answerless(), cancelled(), checkContainerName(), checkContext(), ended(), failedAs(), notRun() (+16 more)

### Community 8 - "EscapePercent"
Cohesion: 0.07
Nodes (31): EscapePercent(), 1. Facts this review settled, 2.1 Across the three plans, 2.2 Labels: gdu 1, 16, 18, 2.3 gdu 10, deploy digest, 2.5 gdu 6, 7, 9, 11 to 14, 17, 2.6 Dev scripts and init-devops, 2.7 A's file (+23 more)

### Community 12 - "go_pkg_fmt"
Cohesion: 0.14
Nodes (29): The core (`internal/clientcore`) and what T1 adds to `runner`, N3. What exit code means when a child is killed by a signal, N4. `exitcode.ChildStatus` stays or goes private, N5. What `Result` holds when one operation runs two commands, exitcode, exitcode_test.go, childExitError, AsUsage(), ChildExit() (+21 more)

### Community 14 - "R5 tests"
Cohesion: 0.15
Nodes (45): configured(), TestCrossDocumentConfigMap(), rawDoc(), TestCustomBody(), TestCustomGrammar(), TestCustomRefusesTypedKinds(), TestRawInRender(), TestRawText() (+37 more)

### Community 16 - "execguard_test.go"
Cohesion: 0.15
Nodes (41): execguard, execguard_test.go, Approve(), base(), Check(), checkBinary(), checkFlagShape(), checkToken(), escalator() (+33 more)

### Community 17 - ".DeleteNamed"
Cohesion: 0.16
Nodes (18): T7: `kube.Client` part 1 (not yet run), kindIsNamespaceOrCRD(), checkKind(), checkNamespace(), checkObjectName(), checkOptionalNamespace(), command(), notFoundRule() (+10 more)

### Community 18 - "artifacttest.go"
Cohesion: 0.13
Nodes (36): unitLine, CheckAbsent(), CheckComposePosture(), checkComposeSecret(), CheckQuadletKeys(), CheckQuadletPosture(), CheckSecretTargets(), composeSecretItems() (+28 more)

### Community 19 - "nsgate_test.go"
Cohesion: 0.44
Nodes (13): kube/nsgate, nsgate_test.go, listing(), obj(), occupants(), TestDeleteProbe(), TestListArgv(), TestOccupantsCountsForeignObjects(), TestOccupantsDiscountsClusterDefaults() (+5 more)

### Community 20 - "3. Renderers"
Cohesion: 0.12
Nodes (16): 3.1 compose, 3.3 kubernetes, 3. Renderers, compose: census notes, compose: differences, compose: extras, compose: model, compose: owner questions (+8 more)

### Community 21 - "deployManifest"
Cohesion: 0.15
Nodes (33): TestCrossDocumentIdentity(), TestWorkloadPodLabelsInMetadata(), initSpec(), inOrder(), TestDeploymentCollectsEveryProblem(), TestDeploymentErrorPrefix(), TestDeploymentLineOrder(), TestDeploymentRefusesNeverEchoesFreeText() (+25 more)

### Community 22 - "Settled by the rulings"
Cohesion: 0.12
Nodes (24): 10. Rulings after the surface review, 7. Open points, 1. Verdict, 2. Rulings needed, in order, 3.2 Operations, 3.4 Env keys, 3. What each stream found, 4. Defects found on the way (+16 more)

### Community 23 - "go-deploy-utility"
Cohesion: 0.33
Nodes (6): Development, go-deploy-utility, Licence, Packages, Status, Using it

### Community 24 - "Package layout and build order"
Cohesion: 0.09
Nodes (77): CheckKubernetesOwnership(), CheckKubernetesPosture(), KubernetesWidening(), ValidProject(), validAPIVersion(), claimProblems(), CheckContainerPath(), ValidDataKey() (+69 more)

### Community 25 - "watch_test.go"
Cohesion: 0.19
Nodes (25): watch, watch_test.go, Today, Options, Loop(), loop(), LoopFrames(), section(), clock() (+17 more)

### Community 26 - "Plan review findings, 2026-11-13"
Cohesion: 0.06
Nodes (31): Answers, Answers, Answers, Answers, Answers, Answers, Answers, Dev scripts, CI and init-devops; gdu 15 (+23 more)

### Community 27 - "context.Context"
Cohesion: 0.19
Nodes (4): boundContainer, AttachOptions, LogOptions, Result

### Community 28 - "dev-all.sh"
Cohesion: 0.41
Nodes (12): is_tag(), known(), name(), notice(), notice_end(), pin(), required(), resolve() (+4 more)

### Community 29 - "R4 tests"
Cohesion: 0.10
Nodes (53): hashWithout(), TestDigestDeterministic(), TestDigestIndependentOfKeyAndEnvVar(), TestDigestIsHashOfUnitWithoutDigestLine(), TestDigestMovesWithEveryInput(), TestDigestOfGolden(), TestDigestWithoutKey(), TestExtrasAllowed() (+45 more)

### Community 30 - "Str"
Cohesion: 0.07
Nodes (83): TestExtrasAEntrypointCommandTmpfs(), TestExtrasEmptyAndBadNodes(), TestExtrasRefuseInterpolation(), labelsNode(), serviceNode(), topNodes(), identProblems(), typedKinds() (+75 more)

### Community 31 - "testing.T"
Cohesion: 0.07
Nodes (51): ComposeDigestEntry(), TestComposeDigestEntry(), ComposeDigest(), Exec(), List(), ParseList(), TestByImage(), TestComposeDigest() (+43 more)

### Community 32 - "dev-all.ps1"
Cohesion: 0.38
Nodes (9): Get-Name(), Get-NoticeEnd(), Get-Required(), Invoke-Pin(), Invoke-Resolve(), Die(), Sync-Parity(), Show-Notice() (+1 more)

### Community 33 - "core_test.go"
Cohesion: 0.20
Nodes (33): rig, T1 tests, internal/clientcore, core_test.go, state_test.go, asError(), newRig(), TestActWritesBothStreams(), TestAnswerAnyExitKeepsStdout(), TestAnswerEmptyIsNilNotUnansweredOnARealRun() (+25 more)

### Community 34 - ".problems"
Cohesion: 0.08
Nodes (30): mountLine(), replicaProblems(), flatten(), prefixed(), index(), pathed(), configData(), checkExtras() (+22 more)

### Community 35 - "Exported names"
Cohesion: 0.04
Nodes (52): LogOptions, Exported names, Group: confirm, abbrev, watch and platform words, Group: containercli, inspect, the compose and quadlet helpers and artifacttest, Group: kube, nsgate and rbac, Group: notice, noticetest and paritydoc, Group: podman, systemd and rootless, Group: runner, exit codes, character rules and command guards (+44 more)

### Community 36 - "R3a tests"
Cohesion: 0.09
Nodes (47): configsAt(), mountsAt(), secretsAt(), TestCheckContainerPath(), TestCheckTargets(), TestCheckTargetsNoPathEchoed(), TestConfigCheck(), TestMountCheck() (+39 more)

### Community 37 - "go_pkg_errors"
Cohesion: 0.07
Nodes (70): secretBuf, State, tail, Tests (`systemd/client_test.go`, `state_test.go`, ...), systemd, systemd_test.go, client_test.go, state_test.go, show_test.go, linger_test.go, grammar_test.go, imageWire, Secret, wire (+62 more)

### Community 38 - "Catalogue against the shipped code"
Cohesion: 0.23
Nodes (15): ByImage(), EngineHint(), HasName(), InfoError(), NoPrevious(), Remote(), Engine, FindRow() (+7 more)

### Community 39 - "File"
Cohesion: 0.12
Nodes (26): File, golden, Setting, checkExtras(), flatten(), plainKey(), brokerHealth(), brokerImage() (+18 more)

### Community 40 - "FieldError"
Cohesion: 0.07
Nodes (84): quadletKeySince(), selectorProblems(), checkSchedule(), scheduleMacros(), annotationProblems(), fail(), nameProblem(), scopeProblem() (+76 more)

### Community 41 - "Tests by package"
Cohesion: 0.36
Nodes (13): envref, envref_test.go, env(), ref(), TestCheckBothSet(), TestCheckInvalidName(), TestCheckReferenceForm(), TestMessagesNeverCarryTheValue(), TestRefWiringErrors() (+5 more)

### Community 42 - "abbrev_test.go"
Cohesion: 0.16
Nodes (23): checkShort(), New(), mustPanic(), sample(), TestAccessorsReturnCopies(), TestDigitsAreAllowed(), TestEntriesCloneKeepsNilShort(), TestExpandResolvesBothSpellings() (+15 more)

### Community 43 - "TestAssertPassesQuietly"
Cohesion: 0.19
Nodes (19): recorder, AssertAbsent(), AssertComposePosture(), AssertKubernetesOwnership(), AssertKubernetesPosture(), AssertQuadletKeys(), AssertQuadletPosture(), AssertSecretTargets() (+11 more)

### Community 44 - "Env-file keys"
Cohesion: 0.08
Nodes (25): E10. B's operator pull Secret when the broker's is "existing", E11. B's admin password together with "existing", E12. Memory and CPU: one key name, two unit grammars, E13. Placement keys on Kubernetes, E14. Spread and B's always-on anti-affinity, E15. The Service block on Kubernetes, E16. A gains `docker.compose`; command keys take a list, E17. Which programs `docker.command` and `docker.compose` may name (+17 more)

### Community 45 - "Quote"
Cohesion: 0.23
Nodes (8): Quote(), TestQuote(), blockProblem(), dataKeyProblem(), dotted(), keywordKeyProblem(), validVarName(), emitter

### Community 46 - "go_pkg_strings"
Cohesion: 0.23
Nodes (22): kubeDoc, kubeDocs(), kubeScalar(), parseKubeDoc(), streamObj(), TestStreamObjects(), TestStreamObjectsAgreesWithObjects(), stream_test.go (+14 more)

### Community 47 - "attach_test.go"
Cohesion: 0.35
Nodes (11): events, Tests, sessionCore(), sessionFake(), sessionOptions(), TestAttachNeverStartedIsErrNotStarted(), TestAttachRefusesMissingFile(), TestAttachRefusesTTYWithoutStdin() (+3 more)

### Community 48 - "11. Resolve and pin the kube context"
Cohesion: 0.33
Nodes (6): 11. Resolve and pin the kube context, Decided, Goal, Scope, Today, Undecided

### Community 49 - "rows"
Cohesion: 0.09
Nodes (29): limitValue(), ParseLimit(), sinkSize(), TestParseLimit(), TestParseLimitRefuses(), TestUlimitCheck(), TestUlimitNames(), TestValidCPUSet() (+21 more)

### Community 50 - "14. One check for the log tail count"
Cohesion: 0.33
Nodes (6): 14. One check for the log tail count, Decided, Goal, Scope, Today, Undecided

### Community 51 - "Check"
Cohesion: 0.18
Nodes (24): Open point 22: when each tool adopts, Road to the breaking tag, The ordering constraint, What "ready" means per tool, Decisions on the findings, paritydoc, paritydoc_test.go, Body(), Check() (+16 more)

### Community 52 - "Runner"
Cohesion: 0.09
Nodes (22): Conventions, go-deploy-utility, Process, selfWrap, wrapped, docs, smoke, least privilege, T2 settled at its go-ahead (2026-12-06), T2: the attach session, the terminal and the `Target` interface (+14 more)

### Community 53 - "18. Kubernetes objects a config no longer names are removed"
Cohesion: 0.33
Nodes (6): 18. Kubernetes objects a config no longer names are removed, Decided, Goal, Scope, Today, Undecided

### Community 54 - "Surface review findings, 2026-11-15"
Cohesion: 0.18
Nodes (11): 4.1 Alignment, 4.2 Owner questions, 4.3 Notes, 4.4 Verifier, 4. Env keys (gdu 19), 5. Critic, Contradictions, Gaps (+3 more)

### Community 55 - "T1 settled at its go-ahead (2026-12-06)"
Cohesion: 0.17
Nodes (21): IsControl(), IsInvisible(), IsSpace(), TestCheckValue(), TestCheckValueNoEcho(), TestIsControl(), TestIsControlNEL(), TestIsInvisible() (+13 more)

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

### Community 61 - "Tests"
Cohesion: 0.07
Nodes (44): kubeKinds(), kubeRestartWords(), TestValidKubeRestart(), TestValidKubeRestartEmptyPerKind(), TestValidNetwork(), TestValidPullPolicy(), TestValidPullPolicyEchoes(), TestValidRestart() (+36 more)

### Community 62 - "The Kubernetes documents"
Cohesion: 0.11
Nodes (18): K10. Instance label of the operator's pull Secret, K11. Registry key when the image names none, K12. A's own affinity block, K13. A dollar sign in exec probes, K14. How the Secret file mode is written, K15. One list of what a manifest writes, K16. The size limit of one applied object, K17. Volume sources other than NFS (+10 more)

### Community 63 - "fixtureRefs"
Cohesion: 0.15
Nodes (19): marker(), topLevel(), aConfigs(), fixtureRefs(), lines(), rawCRD(), rawDeployment(), rawNamespace() (+11 more)

### Community 64 - "Shared deployment API (design note)"
Cohesion: 0.12
Nodes (16): 1. Direction, 2. What each tool repeats today, 3.1 One client per command family, 3.2 Output and results, 3.3 Rules for an executor, 3.5 What stays in each tool, 3.6 Example, 3. Shape (+8 more)

### Community 66 - "runner/runnertest, runnertest_test.go"
Cohesion: 0.16
Nodes (20): N72. Test helpers beyond `Fake`, runner/runnertest, runnertest_test.go, CheckRun(), cloneStrings(), FailOn(), cmd(), files(), TestAssertResult() (+12 more)

### Community 67 - "2.2 containercli.Client (docker, podman, nerdctl engines and compose)"
Cohesion: 0.12
Nodes (16): 2.2 containercli.Client (docker, podman, nerdctl engines and compose), ComposeDown, ComposeUp, ComposeVersion (new, ruling 6), CopyTo, CopyFrom (new, ruling 6), Exec, ExecOutput, Attach (ruling 5), Info, Inspect (+8 more)

### Community 68 - "2. One table per secret type"
Cohesion: 0.14
Nodes (14): 1. Purpose and the proposed rule, 2.1 Kubernetes credentials (A connection credentials; B admin, monitor, psk), 2.2 Kubernetes image pull (broker or connector namespace), 2.3 B operator `regcred` (A has no operator), 2.4 TLS (A stores Secret and per-store existing Secrets; B server TLS), 2.5 B additional users, 2.6 Docker compose secrets (both), 2.7 Podman secrets (both) (+6 more)

### Community 69 - "Printable"
Cohesion: 0.11
Nodes (17): Printable(), TestPrintable(), TestPrintableIsRunnerPrintable(), N13. `IsControl` and U+0085 (NEL), N27. Which package holds `Printable`, runner, setup_test.go, result_test.go, error_test.go, print_test.go, kinds(), TestErrorIsKind() (+9 more)

### Community 70 - "The compose file"
Cohesion: 0.14
Nodes (14): C10. Inline text that does not end in exactly one newline, C11. One service per file, C12. Named volumes and other networks, C1. One order of keys in the file, C2. B's word "bridge" would move every deploy to docker's shared bridge, C3. Read-only root and how compose hands over secrets, C4. Does the project network carry labels, C5. A secret or config target must not sit under a mount (+6 more)

### Community 71 - "The quadlet unit"
Cohesion: 0.13
Nodes (15): No decision needed, Q10. First line of the unit, Q11. `WantedBy` follows rootful or rootless, Q1. How B gets its `[Service]` limit lines, Q2. The compare of the installed unit stays beside the digest label, Q3. Line order inside the unit, Q4. Which lines are written quoted, and what is escaped where, Q5. File mode of the installed unit: 0600 or 0644 (+7 more)

### Community 72 - "terminal/terminal_test.go"
Cohesion: 0.19
Nodes (15): Files and names, internal/terminal, terminal_test.go, terminal_linux_test.go, console_windows_test.go, TestEnableVTRestoresTheConsoleMode(), CatchInterrupt(), catchInterrupt(), IsTerminal(), IsCharDevice(), TestIsTerminalFileLinux() (+7 more)

### Community 73 - "1. Tool A: solmq-conn-util"
Cohesion: 0.14
Nodes (14): 1. Tool A: solmq-conn-util, 2. Tool B: solace-util, 3. Moves, 4. The owner's answers (2026-11-18), 5. Still open, A: docker, A: image, A: kubernetes (+6 more)

### Community 74 - "inspect.go"
Cohesion: 0.23
Nodes (18): Decode(), DecodeImages(), Find(), health(), TestContainersArgv(), TestDecodeDocker(), TestDecodeHealthSpellings(), TestDecodeImages() (+10 more)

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
Cohesion: 0.17
Nodes (28): TestExtrasAllowed(), TestExtrasDenied(), TestExtrasDuplicateKey(), TestExtrasKeyGrammar(), TestExtrasPosition(), withExtras(), allFields(), errLines() (+20 more)

### Community 83 - "Tests by package"
Cohesion: 0.05
Nodes (88): T5: `rootless.Host` and the pure refusals (ruling 7, catalogue 5), T5 settled at its go-ahead (2026-12-09), N38. Does the session repair reach podman commands too, N41. The sub-id refusal: one function, and the range size, N42. `CheckIDMap`: typed error, and both maps in one call, N47. A single call that resolves the whole podman scope, T5: `rootless.Host` (not yet run), internal/build, build_test.go (+80 more)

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
Cohesion: 0.20
Nodes (10): Environment, R3: the compose renderer (not yet run), R4: the quadlet renderer (not yet run), R5: the Kubernetes renderer (not yet run), Runs, S7: redeploy asks before any write (not yet run), S8: the shared watch loop (not yet run), S9: kube, rbac and the namespace gate (not yet run) (+2 more)

### Community 88 - "clientcore.Core"
Cohesion: 0.17
Nodes (9): class, Cmd, Core, T2: the attach session (not yet run), CheckArgs(), echoes(), envKeys(), lastLine() (+1 more)

### Community 89 - "Plan R1: the workload package and its core checks"
Cohesion: 0.33
Nodes (6): Docs in the same step, Gates (the owner runs them), Package, Plan R1: the workload package and its core checks, Tests, Why this step first

### Community 90 - "Findings by area"
Cohesion: 0.07
Nodes (30): build, cicd, conventions, correctness, CR-0001 [minor] [new] Exported API with no consumer in either tool, CR-0002 [minor] [new] execguard accepts a flag value that makes the allowed binary run a file beside the env file, CR-0003 [major] [new] Namespace gate lists only all, PVCs, Secrets and ConfigMaps, so a namespace holding other kinds is offered for deletion, CR-0007 [nit] [new] cmd, stdin, shQuote and Upload are duplicated across the builder packages (+22 more)

### Community 91 - "No decision needed"
Cohesion: 0.06
Nodes (79): countingReader, composeCmd(), ComposeDown(), ComposeUp(), Info(), Logs(), Restart(), Start() (+71 more)

### Community 92 - "Prompter"
Cohesion: 0.12
Nodes (22): Form, Line(), Yes(), YesNo(), NotTerminalError, Options, Prompter, Unanswered() (+14 more)

### Community 93 - "kube/client_test.go"
Cohesion: 0.06
Nodes (100): CheckValue(), isSeparator(), nextLine(), scalar(), scanDocument(), StreamObjects(), T5 to T9 (less detail, see "Order of parts"), T7: `kube.Client` part 1 (catalogue 2.5) (+92 more)

### Community 94 - "Appendix C: deferred code stages (not in this plan, separate approval)"
Cohesion: 0.15
Nodes (12): Align docker, podman and kubernetes behaviour across solmq-conn-util and solace-util, Appendix B: B tests and doc lines pinned to the on-disk compose file (Stage 2 input), Appendix C: deferred code stages (not in this plan, separate approval), Context, Open decisions (recorded in parity.md, not settled here), Stage 2: B compose on stdin, like A, Stage 3: B non-TTY confirmations fail fast, Stage 4: A podman session and host parity (+4 more)

### Community 95 - "os.File"
Cohesion: 0.14
Nodes (12): seams, New(), newCore(), isTerminal(), notTerminal(), TestAnswerThroughAWrapperIsAnAnswer(), TestNewRefusesABadSetupProgramOrEnv(), TestNewUsesTheRealClockAndTerminalTest() (+4 more)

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

### Community 117 - "Open points for the owner"
Cohesion: 0.16
Nodes (17): Open points for the owner, Adding a package, Adoption order, Dev tasks, Developer guide, Rules for shared code, N51. The delete check asks about one namespace, not all of them, DeleteProbe() (+9 more)

### Community 118 - ".Render"
Cohesion: 0.18
Nodes (11): brokerCR(), render(), TestObjectLimit(), TestObjects(), The ownership labels, the annotations, and how the link-time variable is added, internal/libver, libver_test.go, objects_list_test.go, Annotation() (+3 more)

### Community 119 - "cleanParts"
Cohesion: 0.30
Nodes (11): podParts, checkContainers(), checkPod(), countLine(), indented(), indentOf(), pad(), cleanParts() (+3 more)

### Community 120 - "Manifest"
Cohesion: 0.16
Nodes (34): brokerIdentity(), connectorIdentity(), deploymentGoldens(), fixtureADeployment(), fixtureAImageUser(), fixtureASecrets(), fixtureAStorage(), fixtureBarePod() (+26 more)

### Community 121 - "Seq"
Cohesion: 0.08
Nodes (85): Tests, N48. Does `QuadletDir` stay in `podman`, podman, podman_test.go, client_test.go, secret_test.go, labels_test.go, idmap_test.go, unshare_test.go, New(), asError(), assertArgvs(), assertRefused(), badNames() (+77 more)

### Community 122 - "Appendix A: research notes (licensing and shared module)"
Cohesion: 0.17
Nodes (10): A.1 Facts that shape the answer, A.2 Enforcement options, weakest to strongest, A.3 Key format and verification (options 1 and 2), A.4 Where the key comes from, A.5 Where the gate plugs in, A.6 Shared module, A.7 Code the two repos could share (synergy), A.8 Shared module: layout and GitHub mechanics (+2 more)

### Community 123 - "Spec"
Cohesion: 0.09
Nodes (33): checkDescription(), checkExtras(), flatten(), limitValue(), mountLine(), escapeQuoted(), percent(), sectionIndex() (+25 more)

### Community 124 - "containerart/kubernetes"
Cohesion: 0.20
Nodes (11): TestDeploymentGolden(), readGolden(), boolInt(), TestKindGoldens(), TestRenderGolden(), TestPod(), TestReplicaSetAndDaemonSet(), containerart/kubernetes (+3 more)

### Community 125 - "19. One shape for the platform sections of the env file"
Cohesion: 0.33
Nodes (6): 19. One shape for the platform sections of the env file, Decided, Goal, Scope, Today, Undecided

### Community 126 - "Handoff: aligning solmq-conn-util and solace-util on Docker, Podman and Kubernetes"
Cohesion: 0.13
Nodes (14): 2. State at export, 4. Decisions already taken, 5.1 Same in both (the contract), 5.2 Different by policy, 5. Exact similarities and differences, 6.1 Repo A, solmq-conn-util, 6.3 Not scanned or not verified, 6. What was scanned (+6 more)

### Community 127 - "3. One step order for deploy and remove on every platform"
Cohesion: 0.33
Nodes (6): 3. One step order for deploy and remove on every platform, Decided, Goal, Scope, Today, Undecided

### Community 128 - "7. One atomic write for files a tool installs"
Cohesion: 0.33
Nodes (6): 7. One atomic write for files a tool installs, Decided, Goal, Scope, Today, Undecided

### Community 129 - "Runner"
Cohesion: 0.09
Nodes (31): Docs edits across the whole plan, docs/test.md rows (T1), Executor and order of work per part, Packages and imports (review item 5, for the clients), Plan T: the clients, Settled points (decided in the sources; the plan only applies them), T1 docs, T1 files and names (+23 more)

### Community 130 - "compose_test.go"
Cohesion: 0.17
Nodes (25): Secret, Escape(), FlowList(), Quote(), ServiceSecrets(), goldenSecrets(), TestComposeQuoteEscapes(), TestEscape() (+17 more)

### Community 131 - "okCronJob"
Cohesion: 0.36
Nodes (11): jobTemplate(), okCronJob(), okJob(), TestCronJobConcurrency(), TestCronJobSchedule(), TestCronJobShape(), TestJobLiveness(), TestJobName() (+3 more)

### Community 132 - "Environment"
Cohesion: 0.19
Nodes (21): Environment(), Escape(), TestEnvironmentIsAlwaysQuoted(), TestEscapePercent(), TestEscapeWritesControlsAsCEscapes(), TestPostureBytes(), TestQuadletEscape(), TestSecretLine() (+13 more)

### Community 133 - "posture_test.go"
Cohesion: 0.12
Nodes (39): TestWideningKeysAreDenied(), TestExtrasDenied(), errLines(), `internal/posture` and `artifacttest` edits, internal/posture, posture_test.go, composeEntries(), ComposeExtra(), ComposeExtraKeys() (+31 more)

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
Cohesion: 0.12
Nodes (22): docs/test.md, smoke, docs, T3 settled at its go-ahead (2026-12-07), T3: `systemd.Client`, T3: `systemd.Client` (not yet run), answerless(), cancelled(), refused(), exerciseAll() (+14 more)

### Community 138 - "fixtureBPrimary"
Cohesion: 0.27
Nodes (9): brokerIdentity(), brokerImage(), brokerMount(), brokerSecrets(), brokerUlimits(), fixtureBHost(), fixtureBPrimary(), runAs() (+1 more)

### Community 139 - "10. One deploy digest for podman units"
Cohesion: 0.33
Nodes (6): 10. One deploy digest for podman units, Decided, Goal, Scope, Today, Undecided

### Community 140 - "15. Dev scripts build the pinned module unless asked for the checkout"
Cohesion: 0.33
Nodes (6): 15. Dev scripts build the pinned module unless asked for the checkout, Decided, Goal, Scope, Today, Undecided

### Community 141 - "NewWith"
Cohesion: 0.36
Nodes (10): clock(), exitcodeIs(), tempFile(), TestActPassesAFileDirect(), TestDurationMeasured(), TestErrorTextShowsTheLastStderrLineOnlyWithoutAWriter(), TestKeepStderrAtATerminal(), TestStderrTeeSkippedForTerminal() (+2 more)

### Community 142 - "3. Alternatives"
Cohesion: 0.25
Nodes (8): 3.1 Keep today's script (baseline), 3.2 One-shot init service decoding into a tmpfs-backed named volume, 3.3 PEM instead of PKCS12, 3.4 `secrets:` with `file:` from an in-memory host location, 3.5 Newer Docker Compose features that carry binary, 3.6 Letting Spring decode base64 itself, 3.7 Variants of the baseline (mine), 3. Alternatives

### Community 143 - "TestEveryDocCarriesTheSupportNotice"
Cohesion: 0.29
Nodes (7): 3. House rules that bind the next session, Files, parity.md content, Stage 0: capture (both repos, docs only), Verification, root, docs_test.go, TestEveryDocCarriesTheSupportNotice()

### Community 145 - "okStatefulSet"
Cohesion: 0.53
Nodes (6): okStatefulSet(), TestStatefulSetClaimMountable(), TestStatefulSetName(), TestStatefulSetOptionalFields(), TestStatefulSetRefusals(), statefulset_test.go

### Community 146 - "2. Per client (conventions, then each client)"
Cohesion: 0.33
Nodes (6): 2.1.1 Method counts, 2.1 Set-up, writers, Run and Output (rulings 1 to 3), 2.6 kube/rbac and kube/nsgate, 2. Per client (conventions, then each client), nsgate.Read, rbac.Run

### Community 147 - "noticetest.go"
Cohesion: 0.30
Nodes (9): CR-0013 [nit] [new] CheckDocs passes when Exclude removes every selected doc, 6.1 Counts, Assert(), AssertDocs(), Check(), CheckDocs(), describe(), noDocsError (+1 more)

### Community 148 - "16. One behaviour for stale podman secrets"
Cohesion: 0.33
Nodes (6): 16. One behaviour for stale podman secrets, Decided, Failed removal, Goal, Scope, Today

### Community 149 - "5. One diff helper for golden tests"
Cohesion: 0.33
Nodes (6): 5. One diff helper for golden tests, Decided, Goal, Scope, Today, Undecided

### Community 150 - "Client"
Cohesion: 0.20
Nodes (19): docs, smoke, least privilege, Order of parts and why, T4: `podman.Client`, T4 settled at its go-ahead (2026-12-07), T4: `podman.Client` (not yet run), Client, answerless(), cancelled() (+11 more)

### Community 151 - "17. A readiness wait for OnDelete StatefulSets"
Cohesion: 0.33
Nodes (6): 17. A readiness wait for OnDelete StatefulSets, Decided, Goal, Scope, Today, Undecided

### Community 152 - "2. One guideline for expansion in config values"
Cohesion: 0.33
Nodes (6): 2. One guideline for expansion in config values, Decided, Goal, Scope, Today, Undecided

### Community 153 - "Critical review - go-deploy-utility"
Cohesion: 0.20
Nodes (9): Accepted (not re-litigated), Coverage, CR-0005 [minor] [new] inspect reads podman secrets from a top-level Secrets key, Critical review - go-deploy-utility, Dynamic checks, Fixed since last report, Summary, Suspected (needs confirmation) (+1 more)

### Community 154 - "13. A watch loop stops on an error no retry can fix"
Cohesion: 0.40
Nodes (5): 13. A watch loop stops on an error no retry can fix, Decided, Goal, Scope, Undecided

### Community 155 - "To do"
Cohesion: 0.40
Nodes (5): 20. Tool bugs found during the surface review, Goal, To do, Today, Undecided

### Community 156 - "body.md"
Cohesion: 0.40
Nodes (4): Contract, Decisions, Divergences, Inherent differences

### Community 159 - "K18. Kinds and fields nobody uses yet"
Cohesion: 0.67
Nodes (3): K18. Kinds and fields nobody uses yet, No decision needed, Settled by the rulings

## Knowledge Gaps
- **3 isolated node(s):** `NO_COLOR`, `github.com/hafio/go-deploy-utility`, `github.com/hafio/go-deploy-utility/docs/review`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 625 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **12 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Package layout and build order` connect `Package layout and build order` to `Runner`, `compose_test.go`, `4. One table per field`, `Environment`, `posture_test.go`, `prompter_test.go`, `Client`, `EscapePercent`, `runner_test.go`, `Result`, `go_pkg_fmt`, `execguard_test.go`, `.DeleteNamed`, `artifacttest.go`, `Settled by the rulings`, `Client`, `watch_test.go`, `context.Context`, `R4 tests`, `Str`, `testing.T`, `core_test.go`, `.problems`, `Exported names`, `R3a tests`, `go_pkg_errors`, `Catalogue against the shipped code`, `File`, `FieldError`, `TestAssertPassesQuietly`, `Quote`, `go_pkg_strings`, `Check`, `Runner`, `T1 settled at its go-ahead (2026-12-06)`, `Tests`, `runner/runnertest, runnertest_test.go`, `Printable`, `terminal/terminal_test.go`, `inspect.go`, `.composeRun`, `Notice`, `R3b tests`, `Tests by package`, `clientcore.Core`, `No decision needed`, `Prompter`, `kube/client_test.go`, `Open points for the owner`, `.Render`, `Manifest`, `Seq`, `Spec`?**
  _High betweenness centrality (0.117) - this node is a cross-community bridge._
- **Are the 236 inferred relationships involving `Package layout and build order` (e.g. with `CheckValue()` and `IsSpace()`) actually correct?**
  _`Package layout and build order` has 236 INFERRED edges - model-reasoned connections that need verification._
- **What connects `NO_COLOR`, `github.com/hafio/go-deploy-utility`, `github.com/hafio/go-deploy-utility/docs/review` to the rest of the system?**
  _3 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `4. One table per field` be split into smaller, more focused modules?**
  _Cohesion score 0.05012531328320802 - nodes in this community are weakly interconnected._
- **Why does `Runner` connect `Runner` to `Runner`, `runner_test.go`, `containercli, containercli_test.go, client_test.go, list_test.go, inspect_client_test.go, stats_test.go, endpoint_test.go, compose_test.go, lifecycle_test.go, exec_test.go, target_test.go, pull_test.go`, `Decisions on the 2026-11-11 critical review`, `EscapePercent`, `go_pkg_fmt`, `noticetest.go`, `Package layout and build order`, `To do`, `go_pkg_errors`, `Catalogue against the shipped code`, `go_pkg_strings`, `T1 settled at its go-ahead (2026-12-06)`, `Shared deployment API (design note)`, `runner/runnertest, runnertest_test.go`, `clientcore.Core`, `No decision needed`, `Prompter`, `Open points for the owner`, `Seq`?**
  _High betweenness centrality (0.102) - this node is a cross-community bridge._
- **Are the 152 inferred relationships involving `6.3 Inventory` (e.g. with `.Entries()` and `.Expand()`) actually correct?**
  _`6.3 Inventory` has 152 INFERRED edges - model-reasoned connections that need verification._
- **Should `runner_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.10719131614654002 - nodes in this community are weakly interconnected._