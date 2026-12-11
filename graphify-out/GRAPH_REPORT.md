# Graph Report - go-deploy-utility  (2026-12-12)

## Corpus Check
- 314 files · ~740,328 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 29 file(s) not represented in the graph (top: .golden 26, (none) 3)

## Summary
- 4485 nodes · 21030 edges · 178 communities (165 shown, 13 thin omitted)
- Extraction: 67% EXTRACTED · 33% INFERRED · 0% AMBIGUOUS · INFERRED: 6835 edges (avg confidence: 0.91)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `356b891c`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- dev.sh
- AB as built (2026-12-11)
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
- kube/nsgate, nsgate_test.go, rig_test.go, read_test.go, occupants_test.go, decide_test.go
- 3. Renderers
- deployManifest
- output.go
- Tests by package
- Package layout and build order
- watch_test.go
- Plan review findings, 2026-11-13
- Result
- dev-all.sh
- R4 tests
- Str
- ComposeDigest
- dev-all.ps1
- core_test.go
- docInfo
- Exported names
- R3a tests
- go_pkg_strings
- Catalogue against the shipped code
- 8.1 Settled since the first draft
- FieldError
- Tests by package
- abbrev_test.go
- Recorder
- Env-file keys
- Quote
- Client
- attach_test.go
- 11. Resolve and pin the kube context
- testing.T
- 14. One check for the log tail count
- Check
- Smoke checks
- 18. Kubernetes objects a config no longer names are removed
- Surface review findings, 2026-11-15
- T1 settled at its go-ahead (2026-12-06)
- 2.5 kube.Client (kubectl or oc)
- 6. Every artifact states its network mode
- 2. Operations
- 8. One gate for the test catalogue
- 9. Remove is idempotent on every platform
- block_test.go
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
- cataloguetest_test.go
- output, output_test.go, screens_test.go, summary_test.go
- Plan AE: the summary of a list and the exit-code check
- 2.3 podman.Client
- 2.4 systemd.Client
- healthy
- 1. Exported surface
- R3b tests
- Host
- Docker delivery of tool-created TLS stores: is the script still the right way
- One catalogue (consolidation draft, 2026-11-17)
- 3.2 quadlet
- imports_test.go
- clientcore.Core
- Plan R1: the workload package and its core checks
- Findings by area
- No decision needed
- Prompter
- kube/client_test.go
- Appendix C: deferred code stages (not in this plan, separate approval)
- cataloguetest.go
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
- Run
- TestBuildersShareTheClientsArgv
- T5: `rootless.Host` and the pure refusals (ruling 7, catalogue 5)
- Manifest
- Seq
- rootless_test.go
- Spec
- containerart/kubernetes
- 19. One shape for the platform sections of the env file
- Handoff: aligning solmq-conn-util and solace-util on Docker, Podman and Kubernetes
- 3. One step order for deploy and remove on every platform
- 7. One atomic write for files a tool installs
- execguard.go
- compose_test.go
- kindManifest
- exitcodetest_test.go
- posture_test.go
- Shared by all three renderers
- Decisions on the 2026-11-11 critical review
- developer.md
- Result
- host_test.go
- Check
- 15. Dev scripts build the pinned module unless asked for the checkout
- CheckHostPath
- Plan AC: the `output` package
- docs_test.go
- fakeInfo
- src
- 2. Per client (conventions, then each client)
- tests
- To do
- goldentest_test.go
- Tests
- 17. A readiness wait for OnDelete StatefulSets
- 2. One guideline for expansion in config values
- 2026-12-06-plan-t-clients.md
- LoopFrames
- tilde_test.go
- Assert
- signalled
- StreamObjects
- CanI
- ProcLimits
- Plan Y: the package table and its gate
- SubIDFix
- podFits
- TestSecretBufferZeroed
- Deny lists
- Tests
- 12. A bound on every delete
- SafeNames
- R3a: `Spec`, its value types and its checks
- Developer guide
- Road to the breaking tag
- recorder
- kubernetes.Object
- List
- E25. The list of inherent differences
- secretSource

## God Nodes (most connected - your core abstractions)
1. `Package layout and build order` - 283 edges
2. `Result` - 220 edges
3. `Client` - 150 edges
4. `6.3 Inventory` - 150 edges
5. `Runner` - 145 edges
6. `Echo` - 140 edges
7. `Target` - 114 edges
8. `No decision needed` - 114 edges
9. `kube, kube_test.go, clientutil_test.go, client_test.go, pods_test.go, rollout_test.go, get_test.go, pods_client_test.go, namespace_test.go, pod_test.go, logs_test.go, target_test.go, secret_test.go, top_test.go, version_test.go, object_test.go` - 113 edges
10. `Client` - 111 edges

## Surprising Connections (you probably didn't know these)
- `Ruled 2026-12-10 (plan W, docs/design/2026-12-10-plan-atomic-write.md)` --references--> `InstallFrom()`  [INFERRED]
  docs/todo.md → atomicfile/atomicfile.go
- `Ruled and built 2026-12-11 (plan Z, docs/design/2026-12-11-plan-tilde.md)` --references--> `CheckHostPath()`  [INFERRED]
  docs/todo.md → charset/charset.go
- `N30. One container-name grammar or two` --references--> `ValidName()`  [INFERRED]
  docs/review/2026-11-15-surface-review-questions.md → containercli/containercli.go
- `C7. Line breaks inside inline config text` --references--> `IsControl()`  [INFERRED]
  docs/review/2026-11-15-surface-review-questions.md → execguard/execguard.go
- `Other items` --references--> `IsUsage()`  [INFERRED]
  docs/review/2026-11-13-decisions.md → exitcode/exitcode.go

## Import Cycles
- 2-file cycle: `containerart/artifacttest/artifacttest.go -> containerart/compose/file_test.go -> containerart/artifacttest/artifacttest.go`
- 2-file cycle: `containerart/compose/file_test.go -> containerart/compose/fixtures_test.go -> containerart/compose/file_test.go`
- 2-file cycle: `containerart/compose/file_test.go -> internal/posture/posture_test.go -> containerart/compose/file_test.go`
- 2-file cycle: `containerart/artifacttest/artifacttest_test.go -> containerart/compose/file_test.go -> containerart/artifacttest/artifacttest_test.go`
- 2-file cycle: `containerart/compose/file.go -> internal/posture/posture_test.go -> containerart/compose/file.go`
- 2-file cycle: `containerart/writer/block_test.go -> containerart/writer/node_test.go -> containerart/writer/block_test.go`
- 2-file cycle: `containerart/writer/block_test.go -> containerart/writer/unit_test.go -> containerart/writer/block_test.go`
- 2-file cycle: `containerart/writer/node_test.go -> containerart/writer/unit_test.go -> containerart/writer/node_test.go`
- 2-file cycle: `containerart/writer/quote_test.go -> containerart/writer/unit_test.go -> containerart/writer/quote_test.go`
- 2-file cycle: `containerart/kubernetes/cross_test.go -> containerart/kubernetes/manifest_test.go -> containerart/kubernetes/cross_test.go`
- 2-file cycle: `containerart/kubernetes/cross_test.go -> containerart/kubernetes/fixtures_test.go -> containerart/kubernetes/cross_test.go`
- 2-file cycle: `containerart/kubernetes/cross_test.go -> containerart/kubernetes/deployment_test.go -> containerart/kubernetes/cross_test.go`
- 2-file cycle: `containerart/kubernetes/cross_test.go -> containerart/kubernetes/jobs_test.go -> containerart/kubernetes/cross_test.go`
- 2-file cycle: `containerart/kubernetes/cross_test.go -> containerart/kubernetes/pod_test.go -> containerart/kubernetes/cross_test.go`
- 2-file cycle: `containerart/kubernetes/cross_test.go -> containerart/kubernetes/statefulset_test.go -> containerart/kubernetes/cross_test.go`
- 2-file cycle: `containerart/kubernetes/cross_test.go -> containerart/kubernetes/workloads_test.go -> containerart/kubernetes/cross_test.go`
- 2-file cycle: `containerart/kubernetes/deployment_test.go -> containerart/kubernetes/manifest_test.go -> containerart/kubernetes/deployment_test.go`
- 2-file cycle: `containerart/kubernetes/deployment_test.go -> containerart/kubernetes/fixtures_test.go -> containerart/kubernetes/deployment_test.go`
- 2-file cycle: `containerart/kubernetes/deployment_test.go -> containerart/kubernetes/jobs_test.go -> containerart/kubernetes/deployment_test.go`
- 2-file cycle: `containerart/kubernetes/deployment_test.go -> containerart/kubernetes/pod_test.go -> containerart/kubernetes/deployment_test.go`

## Communities (178 total, 13 thin omitted)

### Community 0 - "dev.sh"
Cohesion: 0.19
Nodes (19): c(), expand(), finish(), log_begin(), NO_COLOR, run(), dev.sh script, die() (+11 more)

### Community 1 - "AB as built (2026-12-11)"
Cohesion: 0.06
Nodes (43): ChoiceError, 1. `confirm.Prompter.Choose`, 2. `abbrev.Set.Resolve`, 3. `notice.VersionBlock`, 4. `notice.Must`, 5. The frame writer of `watch.LoopFrames`, 7. `kube/kubetest` (new package), 9. `goldentest`: the drift check and the ASCII check (+35 more)

### Community 2 - "runner_test.go"
Cohesion: 0.05
Nodes (79): Options, Settled points (decided in the sources; the plan only applies them), N2. The three capture helpers `Combined`, `Split`, `Output`, runner, echo_test.go, runner, runner_test.go, Contract, Decisions, Divergences (+71 more)

### Community 3 - "containercli, containercli_test.go, client_test.go, list_test.go, inspect_client_test.go, stats_test.go, endpoint_test.go, compose_test.go, lifecycle_test.go, exec_test.go, target_test.go, pull_test.go"
Cohesion: 0.07
Nodes (104): checkContext(), New(), always(), asError(), assertArgvs(), assertNoMarker(), assertRefused(), dockerArgv() (+96 more)

### Community 4 - "dev.ps1"
Cohesion: 0.22
Nodes (12): Get-Log(), Get-Now(), Invoke-Logged(), Task-build(), Task-cov(), Task-graphify(), Task-scan(), Task-test() (+4 more)

### Community 5 - "noticetest_test.go"
Cohesion: 0.12
Nodes (46): N63. The version command's output block, notice, notice_test.go, notice/noticetest, noticetest_test.go, Notice, checkCovers(), checkKind(), checkName(), Must() (+38 more)

### Community 6 - "prompter_test.go"
Cohesion: 0.11
Nodes (39): TestLineReusesBufferedReader(), TestPromptYes(), TestPromptYesNo(), IsNotTerminal(), New(), TestAskNameEndOfInputIsUnanswered(), TestAskNameFollowsAnAskOnTheSameInput(), TestAskNameMatchesOnlyTheExactName() (+31 more)

### Community 7 - "Client"
Cohesion: 0.13
Nodes (25): Client, answerless(), cancelled(), checkContainerName(), CheckName(), ended(), failedAs(), notRun() (+17 more)

### Community 8 - "EscapePercent"
Cohesion: 0.06
Nodes (37): EscapePercent(), Containers(), Not in this step, 1. Facts this review settled, 2.1 Across the three plans, 2.2 Labels: gdu 1, 16, 18, 2.3 gdu 10, deploy digest, 2.5 gdu 6, 7, 9, 11 to 14, 17 (+29 more)

### Community 12 - "go_pkg_fmt"
Cohesion: 0.20
Nodes (25): How each tool reaches its code, Exit codes in M, Printing through `output`, N4. `exitcode.ChildStatus` stays or goes private, exitcode, exitcode_test.go, AsUsage(), ChildExit(), ChildStatus() (+17 more)

### Community 14 - "R5 tests"
Cohesion: 0.13
Nodes (42): rawDoc(), TestCustomBody(), TestCustomGrammar(), TestCustomRefusesTypedKinds(), TestRawInRender(), TestRawText(), typedKindNames(), widget() (+34 more)

### Community 16 - "execguard_test.go"
Cohesion: 0.23
Nodes (31): execguard, execguard_test.go, Check(), clusterRules(), composeRules(), forced(), hex2(), runtimeRules(), TestAllowCommandsAccepts() (+23 more)

### Community 17 - ".DeleteNamed"
Cohesion: 0.12
Nodes (29): Rule, Order of parts and why, T7 settled at its go-ahead (2026-12-10), T7: `kube.Client` part 1 (not yet run), T8: `kube.Client` part 2 (not yet run), kindIsNamespaceOrCRD(), TestRefusedKindFromForbidden(), checkKind() (+21 more)

### Community 18 - "artifacttest.go"
Cohesion: 0.07
Nodes (66): kubeDoc, podParts, recorder, unitLine, AssertAbsent(), AssertComposePosture(), AssertKubernetesPosture(), AssertQuadletKeys() (+58 more)

### Community 19 - "kube/nsgate, nsgate_test.go, rig_test.go, read_test.go, occupants_test.go, decide_test.go"
Cohesion: 0.07
Nodes (75): T9: `rbac.Run` and `nsgate.Read` (not yet run), kube/nsgate, nsgate_test.go, rig_test.go, read_test.go, occupants_test.go, decide_test.go, TestDecideReasonsNameBothFlags(), TestDecideTable(), TestDecideZeroActionIsKeep(), TestDeleteNamespaceName(), TestDeleteProbeFor(), DeleteProbeFor() (+67 more)

### Community 20 - "3. Renderers"
Cohesion: 0.12
Nodes (16): 3.1 compose, 3.3 kubernetes, 3. Renderers, compose: census notes, compose: differences, compose: extras, compose: model, compose: owner questions (+8 more)

### Community 21 - "deployManifest"
Cohesion: 0.14
Nodes (35): configured(), TestCrossDocumentConfigMap(), TestCrossDocumentIdentity(), TestWorkloadPodLabelsInMetadata(), initSpec(), inOrder(), TestDeploymentCollectsEveryProblem(), TestDeploymentErrorPrefix() (+27 more)

### Community 22 - "output.go"
Cohesion: 0.16
Nodes (20): KV, Level, esc(), joinCells(), kvRow(), layout(), lead(), orDash() (+12 more)

### Community 23 - "Tests by package"
Cohesion: 0.06
Nodes (73): Check(), checkMode(), errEmptyPath(), Install(), InstallFrom(), osOps(), Output(), assertDir() (+65 more)

### Community 24 - "Package layout and build order"
Cohesion: 0.09
Nodes (77): AssertKubernetesOwnership(), CheckKubernetesOwnership(), CheckKubernetesPosture(), KubernetesWidening(), typedKinds(), TestGoldenArtifactChecks(), CheckContainerPath(), ValidDataKey() (+69 more)

### Community 25 - "watch_test.go"
Cohesion: 0.14
Nodes (28): watch, watch_test.go, usageRig, section(), checkUsageEnd(), clock(), run(), runFrames(), stopAfter() (+20 more)

### Community 26 - "Plan review findings, 2026-11-13"
Cohesion: 0.06
Nodes (31): Answers, Answers, Answers, Answers, Answers, Answers, Answers, Dev scripts, CI and init-devops; gdu 15 (+23 more)

### Community 27 - "Result"
Cohesion: 0.12
Nodes (16): boundContainer, TestContainerTargetIsATarget(), containerArgs(), copyArgs(), execArgs(), logsArgs(), boundPod, logFlags() (+8 more)

### Community 28 - "dev-all.sh"
Cohesion: 0.41
Nodes (12): is_tag(), known(), name(), notice(), notice_end(), pin(), required(), resolve() (+4 more)

### Community 29 - "R4 tests"
Cohesion: 0.08
Nodes (62): hashWithout(), TestDigestDeterministic(), TestDigestIndependentOfKeyAndEnvVar(), TestDigestIsHashOfUnitWithoutDigestLine(), TestDigestMovesWithEveryInput(), TestDigestOfGolden(), TestDigestWithoutKey(), TestExtrasAllowed() (+54 more)

### Community 30 - "Str"
Cohesion: 0.09
Nodes (76): labelsNode(), serviceNode(), topNodes(), antiAffinity(), brokerSpec(), noBody(), writeWord(), metaEntry() (+68 more)

### Community 31 - "ComposeDigest"
Cohesion: 0.24
Nodes (10): ComposeDigestEntry(), TestComposeDigestEntry(), ComposeDigest(), TestComposeDigest(), 10. One deploy digest for podman units, Decided, Goal, Scope (+2 more)

### Community 32 - "dev-all.ps1"
Cohesion: 0.38
Nodes (9): Get-Name(), Get-NoticeEnd(), Get-Required(), Invoke-Pin(), Invoke-Resolve(), Die(), Sync-Parity(), Show-Notice() (+1 more)

### Community 33 - "core_test.go"
Cohesion: 0.12
Nodes (54): countW, rig, T1 tests, internal/clientcore, core_test.go, state_test.go, New(), newCore(), asError(), clock() (+46 more)

### Community 34 - "docInfo"
Cohesion: 0.10
Nodes (28): identProblems(), validAPIVersion(), validKind(), controller(), replicaProblems(), jobEntries(), runProblems(), flatten() (+20 more)

### Community 35 - "Exported names"
Cohesion: 0.04
Nodes (54): LogOptions, 3. The questions asked, Exported names, Group: confirm, abbrev, watch and platform words, Group: containercli, inspect, the compose and quadlet helpers and artifacttest, Group: kube, nsgate and rbac, Group: notice, noticetest and paritydoc, Group: podman, systemd and rootless (+46 more)

### Community 36 - "R3a tests"
Cohesion: 0.10
Nodes (42): configsAt(), mountsAt(), secretsAt(), TestCheckTargets(), TestCheckTargetsNoPathEchoed(), TestConfigCheck(), allSinks(), fieldsOf() (+34 more)

### Community 37 - "go_pkg_strings"
Cohesion: 0.09
Nodes (79): selfWrap, State, tail, wrapped, Exec(), TestExec(), TestExecRefuses(), TestUpload() (+71 more)

### Community 38 - "Catalogue against the shipped code"
Cohesion: 0.14
Nodes (23): ByImage(), EngineHint(), HasName(), InfoError(), NoPrevious(), ParseList(), TestByImage(), TestHasNameIsExact() (+15 more)

### Community 39 - "8.1 Settled since the first draft"
Cohesion: 0.07
Nodes (38): File, Setting, HostNetwork(), checkExtras(), flatten(), mountLine(), plainKey(), ValidProject() (+30 more)

### Community 40 - "FieldError"
Cohesion: 0.03
Nodes (145): selectorProblems(), checkSchedule(), scheduleMacros(), annotationProblems(), fail(), scopeProblem(), nfsPath(), nfsServer() (+137 more)

### Community 41 - "Tests by package"
Cohesion: 0.36
Nodes (13): envref, envref_test.go, env(), ref(), TestCheckBothSet(), TestCheckInvalidName(), TestCheckReferenceForm(), TestMessagesNeverCarryTheValue(), TestRefWiringErrors() (+5 more)

### Community 42 - "abbrev_test.go"
Cohesion: 0.23
Nodes (21): checkShort(), New(), mustPanic(), sample(), TestAccessorsReturnCopies(), TestDigitsAreAllowed(), TestEntriesCloneKeepsNilShort(), TestExpandResolvesBothSpellings() (+13 more)

### Community 43 - "Recorder"
Cohesion: 0.19
Nodes (6): TestRecorder(), TestRecorderConcurrentStreams(), recorded, Recorder, recWriter, frameWriter

### Community 44 - "Env-file keys"
Cohesion: 0.08
Nodes (25): E10. B's operator pull Secret when the broker's is "existing", E11. B's admin password together with "existing", E12. Memory and CPU: one key name, two unit grammars, E13. Placement keys on Kubernetes, E14. Spread and B's always-on anti-affinity, E15. The Service block on Kubernetes, E16. A gains `docker.compose`; command keys take a list, E17. Which programs `docker.command` and `docker.compose` may name (+17 more)

### Community 45 - "Quote"
Cohesion: 0.19
Nodes (9): countWrites, Quote(), TestQuote(), blockProblem(), dataKeyProblem(), dotted(), keywordKeyProblem(), validVarName() (+1 more)

### Community 46 - "Client"
Cohesion: 0.44
Nodes (3): Client, dockerAuth, targetRef

### Community 47 - "attach_test.go"
Cohesion: 0.35
Nodes (11): events, Tests, sessionCore(), sessionFake(), sessionOptions(), TestAttachNeverStartedIsErrNotStarted(), TestAttachRefusesMissingFile(), TestAttachRefusesTTYWithoutStdin() (+3 more)

### Community 48 - "11. Resolve and pin the kube context"
Cohesion: 0.33
Nodes (6): 11. Resolve and pin the kube context, Decided, Goal, Scope, Today, Undecided

### Community 49 - "testing.T"
Cohesion: 0.05
Nodes (73): sinkSize(), TestParseLimitRefuses(), TestUlimitCheck(), TestUlimitNames(), TestValidCPUSet(), TestValidKubeCPU(), TestValidMemory(), TestValidMemoryAndShmSize() (+65 more)

### Community 50 - "14. One check for the log tail count"
Cohesion: 0.33
Nodes (6): 14. One check for the log tail count, Decided, Goal, Scope, Today, Undecided

### Community 51 - "Check"
Cohesion: 0.25
Nodes (18): Decisions on the findings, N69. Two names nobody outside the module uses: `notice.Width` and `paritydoc.Title`, paritydoc, paritydoc_test.go, Body(), Compose(), brokerBlock(), connectorBlock(), noticeBlock() (+10 more)

### Community 52 - "Smoke checks"
Cohesion: 0.11
Nodes (18): resilience, N17. Keeping the tool alive on Ctrl-C while a shell is attached, AC: the `output` package (not yet run), Environment, R3: the compose renderer (not yet run), R4: the quadlet renderer (not yet run), R5: the Kubernetes renderer (not yet run), Runs (+10 more)

### Community 53 - "18. Kubernetes objects a config no longer names are removed"
Cohesion: 0.29
Nodes (7): 18. Kubernetes objects a config no longer names are removed, Decided, Goal, Ruled 2026-12-11 (plan Y, docs/design/2026-12-10-plan-package-table.md), Scope, Today, Undecided

### Community 54 - "Surface review findings, 2026-11-15"
Cohesion: 0.18
Nodes (11): 4.1 Alignment, 4.2 Owner questions, 4.3 Notes, 4.4 Verifier, 4. Env keys (gdu 19), 5. Critic, Contradictions, Gaps (+3 more)

### Community 55 - "T1 settled at its go-ahead (2026-12-06)"
Cohesion: 0.09
Nodes (39): CheckValue(), IsControl(), IsInvisible(), TestCheckValue(), TestCheckValueNoEcho(), TestIsControl(), TestIsControlNEL(), TestIsInvisible() (+31 more)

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
Cohesion: 0.29
Nodes (7): 8. One gate for the test catalogue, Decided, Goal, Ruled 2026-12-10 (plan X, docs/design/2026-12-10-plan-diff-catalogue-watch.md), Scope, Today, Undecided

### Community 60 - "9. Remove is idempotent on every platform"
Cohesion: 0.33
Nodes (6): 9. Remove is idempotent on every platform, Decided, Goal, Scope, Today, Undecided

### Community 61 - "block_test.go"
Cohesion: 0.45
Nodes (3): TestErrorText(), error_test.go, Error

### Community 62 - "The Kubernetes documents"
Cohesion: 0.10
Nodes (21): K10. Instance label of the operator's pull Secret, K11. Registry key when the image names none, K12. A's own affinity block, K13. A dollar sign in exec probes, K14. How the Secret file mode is written, K15. One list of what a manifest writes, K16. The size limit of one applied object, K17. Volume sources other than NFS (+13 more)

### Community 63 - "fixtureRefs"
Cohesion: 0.18
Nodes (15): marker(), topLevel(), rawCRD(), rawDeployment(), rawNamespace(), rawServiceAccount(), refKinds(), refs() (+7 more)

### Community 64 - "Shared deployment API (design note)"
Cohesion: 0.06
Nodes (32): Find(), 10. Rulings after the surface review, 1. Direction, 2. What each tool repeats today, 3.2 Output and results, 3.3 Rules for an executor, 3.5 What stays in each tool, 3.6 Example (+24 more)

### Community 66 - "runner/runnertest, runnertest_test.go"
Cohesion: 0.10
Nodes (39): parseRelease(), Home 8: what the module would gain, 6. `runner/runnertest`, Found at this check: parts the inventory missed, Found built, Part 3: the accepted items, Proposed: after v1 (test support, additive), Proposed: build before v1 (+31 more)

### Community 67 - "2.2 containercli.Client (docker, podman, nerdctl engines and compose)"
Cohesion: 0.12
Nodes (16): 2.2 containercli.Client (docker, podman, nerdctl engines and compose), ComposeDown, ComposeUp, ComposeVersion (new, ruling 6), CopyTo, CopyFrom (new, ruling 6), Exec, ExecOutput, Attach (ruling 5), Info, Inspect (+8 more)

### Community 68 - "2. One table per secret type"
Cohesion: 0.14
Nodes (14): 1. Purpose and the proposed rule, 2.1 Kubernetes credentials (A connection credentials; B admin, monitor, psk), 2.2 Kubernetes image pull (broker or connector namespace), 2.3 B operator `regcred` (A has no operator), 2.4 TLS (A stores Secret and per-store existing Secrets; B server TLS), 2.5 B additional users, 2.6 Docker compose secrets (both), 2.7 Podman secrets (both) (+6 more)

### Community 69 - "Printable"
Cohesion: 0.20
Nodes (8): runner, setup_test.go, result_test.go, error_test.go, print_test.go, kinds(), TestErrorIsKind(), TestErrorTextForms(), TestErrorUnwrapKeepsCause(), TestResultStringMasksEnv(), TestResultStringStdinIsACount(), TestSetupCheck()

### Community 70 - "The compose file"
Cohesion: 0.14
Nodes (14): C10. Inline text that does not end in exactly one newline, C11. One service per file, C12. Named volumes and other networks, C1. One order of keys in the file, C2. B's word "bridge" would move every deploy to docker's shared bridge, C3. Read-only root and how compose hands over secrets, C4. Does the project network carry labels, C5. A secret or config target must not sit under a mount (+6 more)

### Community 71 - "The quadlet unit"
Cohesion: 0.13
Nodes (15): No decision needed, Q10. First line of the unit, Q11. `WantedBy` follows rootful or rootless, Q1. How B gets its `[Service]` limit lines, Q2. The compare of the installed unit stays beside the digest label, Q3. Line order inside the unit, Q4. Which lines are written quoted, and what is escaped where, Q5. File mode of the installed unit: 0600 or 0644 (+7 more)

### Community 72 - "terminal/terminal_test.go"
Cohesion: 0.09
Nodes (31): seams, docs, smoke, least privilege, Files and names, T2 settled at its go-ahead (2026-12-06), T2: the attach session, the terminal and the `Target` interface, N16. One home for the terminal facts, and the Windows console switch for attached sessions, internal/terminal, terminal_test.go, terminal_linux_test.go, console_windows_test.go, watch, vt_windows_test.go (+23 more)

### Community 73 - "1. Tool A: solmq-conn-util"
Cohesion: 0.14
Nodes (14): 1. Tool A: solmq-conn-util, 2. Tool B: solace-util, 3. Moves, 4. The owner's answers (2026-11-18), 5. Still open, A: docker, A: image, A: kubernetes (+6 more)

### Community 74 - "cataloguetest_test.go"
Cohesion: 0.26
Nodes (32): check(), goodDoc(), lineOf(), smallTree(), TestCRLFCatalogue(), TestFailedReadsRefused(), TestFindingsComeTogetherInOrder(), TestHeaderCellAndProseAreNotNames() (+24 more)

### Community 75 - "output, output_test.go, screens_test.go, summary_test.go"
Cohesion: 0.20
Nodes (32): Tests, output, output_test.go, screens_test.go, summary_test.go, CheckASCII(), newSink(), spaces(), TestALineBreakInAKeyACellOrATitleIsShownEscaped(), TestAnUnknownLevelPrintsAsInfo(), TestAnUntaggedRowIsIndentedByTheWidthOfATag() (+24 more)

### Community 76 - "Plan AE: the summary of a list and the exit-code check"
Cohesion: 0.08
Nodes (26): A report, AE as built (2026-12-12), Decided before this plan, Docs in the same change, Executor, Handed to road piece 11, How it was checked, Nil and discarding values (+18 more)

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
Nodes (48): golden, TestExtrasAEntrypointCommandTmpfs(), TestExtrasAllowed(), TestExtrasDenied(), TestExtrasDuplicateKey(), TestExtrasEmptyAndBadNodes(), TestExtrasKeyGrammar(), TestExtrasPosition() (+40 more)

### Community 83 - "Host"
Cohesion: 0.15
Nodes (15): T5 settled at its go-ahead (2026-12-09), T5: `rootless.Host` (not yet run), Host, isNumber(), lookupName(), OSHost(), statDir(), validLogin() (+7 more)

### Community 84 - "Docker delivery of tool-created TLS stores: is the script still the right way"
Cohesion: 0.10
Nodes (20): 1. Purpose, 2.1 Where the store comes from, 2.2 The docker mechanism, 2.3 Who reads the stores in this connector, 2.4 The other platforms, 2.5 Facts that matter for the comparison, 2. Today, 3.1 Keep today's script (baseline) (+12 more)

### Community 85 - "One catalogue (consolidation draft, 2026-11-17)"
Cohesion: 0.33
Nodes (6): 1. Purpose, 3. The 13 gap operations (findings 2.2), 4. Methods neither tool needs today (findings 2.3), 5. Host facts (ruling 7), 6. Exported names that go private, move or change, One catalogue (consolidation draft, 2026-11-17)

### Community 86 - "3.2 quadlet"
Cohesion: 0.33
Nodes (6): 3.2 quadlet, quadlet: census notes, quadlet: differences, quadlet: extras, quadlet: model, quadlet: owner questions

### Community 87 - "imports_test.go"
Cohesion: 0.15
Nodes (21): failFS, Settled at drafting (build notes, no owner decision), Y as built (2026-12-11), compareDenyListPage(), finding, pkgImports, cellList(), cellsOf() (+13 more)

### Community 88 - "clientcore.Core"
Cohesion: 0.14
Nodes (10): class, Cmd, Core, CheckArgs(), echoes(), envKeys(), notStarted(), refusedResult() (+2 more)

### Community 89 - "Plan R1: the workload package and its core checks"
Cohesion: 0.33
Nodes (6): Docs in the same step, Gates (the owner runs them), Package, Plan R1: the workload package and its core checks, Tests, Why this step first

### Community 90 - "Findings by area"
Cohesion: 0.07
Nodes (28): Accepted (not re-litigated), build, cicd, conventions, Coverage, CR-0001 [minor] [new] Exported API with no consumer in either tool, CR-0002 [minor] [new] execguard accepts a flag value that makes the allowed binary run a file beside the env file, CR-0007 [nit] [new] cmd, stdin, shQuote and Upload are duplicated across the builder packages (+20 more)

### Community 91 - "No decision needed"
Cohesion: 0.07
Nodes (56): composeArgs(), composeCmd(), ComposeDown(), ComposeUp(), Info(), Logs(), logsArgs(), Restart() (+48 more)

### Community 92 - "Prompter"
Cohesion: 0.10
Nodes (28): Entry, Set, Form, Line(), Yes(), YesNo(), NotTerminalError, Prompter (+20 more)

### Community 93 - "kube/client_test.go"
Cohesion: 0.07
Nodes (115): T5 to T9 (less detail, see "Order of parts"), T7: `kube.Client` part 1 (catalogue 2.5), T8: `kube.Client` part 2, T8 settled at its go-ahead (2026-12-10), kube, kube_test.go, clientutil_test.go, client_test.go, pods_test.go, rollout_test.go, get_test.go, pods_client_test.go, namespace_test.go, pod_test.go, logs_test.go, target_test.go, secret_test.go, top_test.go, version_test.go, object_test.go, always(), asError(), assertArgvs() (+107 more)

### Community 94 - "Appendix C: deferred code stages (not in this plan, separate approval)"
Cohesion: 0.08
Nodes (22): A.1 Facts that shape the answer, A.2 Enforcement options, weakest to strongest, A.3 Key format and verification (options 1 and 2), A.4 Where the key comes from, A.5 Where the gate plugs in, A.6 Shared module, A.7 Code the two repos could share (synergy), A.8 Shared module: layout and GitHub mechanics (+14 more)

### Community 95 - "cataloguetest.go"
Cohesion: 0.16
Nodes (22): buildTable(), cellAt(), cellsOf(), dirLabel(), firstName(), isSeparator(), isTest(), isTestName() (+14 more)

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

### Community 117 - "Run"
Cohesion: 0.09
Nodes (43): T9: `rbac.Run` and `nsgate.Read`, T9 settled at its go-ahead (2026-12-10), 4. Defects found on the way, N51. The delete check asks about one namespace, not all of them, kube/rbac, rbac_test.go, run_test.go, ValidLabel(), ValidResource(), DeleteProbe() (+35 more)

### Community 118 - "TestBuildersShareTheClientsArgv"
Cohesion: 0.14
Nodes (26): 3.1 One client per command family, 2.4 gdu 2, 3, 4, applyArgs(), deleteManifestArgs(), deleteNamedArgs(), deleteNamespaceArgs(), getArgs(), getNamespaceArgs() (+18 more)

### Community 119 - "T5: `rootless.Host` and the pure refusals (ruling 7, catalogue 5)"
Cohesion: 0.19
Nodes (20): T5: `rootless.Host` and the pure refusals (ruling 7, catalogue 5), rootless, refusal_test.go, IDMapError, CheckIDMaps(), SubIDRefusal(), fixLines(), refuse(), TestCheckIDMapErrorType() (+12 more)

### Community 120 - "Manifest"
Cohesion: 0.14
Nodes (35): aConfigs(), brokerCR(), brokerIdentity(), deploymentGoldens(), fixtureADeployment(), fixtureAImageUser(), fixtureASecrets(), fixtureAStorage() (+27 more)

### Community 121 - "Seq"
Cohesion: 0.05
Nodes (124): Tests, Tests (`systemd/client_test.go`, `state_test.go`, ...), N48. Does `QuadletDir` stay in `podman`, podman, podman_test.go, client_test.go, secret_test.go, labels_test.go, idmap_test.go, unshare_test.go, systemd, systemd_test.go, client_test.go, state_test.go, show_test.go, linger_test.go, grammar_test.go, New(), asError(), assertArgvs() (+116 more)

### Community 122 - "rootless_test.go"
Cohesion: 0.19
Nodes (21): N47. A single call that resolves the whole podman scope, rootless, rootless_test.go, CheckCore(), Decide(), LimitText(), NextFreeRange(), dirs(), env() (+13 more)

### Community 123 - "Spec"
Cohesion: 0.08
Nodes (47): Environment(), Escape(), TestEnvironmentIsAlwaysQuoted(), TestEscapePercent(), TestEscapeWritesControlsAsCEscapes(), TestPostureBytes(), TestQuadletEscape(), TestSecretLine() (+39 more)

### Community 124 - "containerart/kubernetes"
Cohesion: 0.20
Nodes (11): connectorIdentity(), boolInt(), TestKindGoldens(), TestRenderDuplicates(), TestRenderOrderAndJoin(), TestObjectLimit(), containerart/kubernetes, fixtures_test.go, testdata (+3 more)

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
Cohesion: 0.29
Nodes (7): 7. One atomic write for files a tool installs, Decided, Goal, Ruled 2026-12-10 (plan W, docs/design/2026-12-10-plan-atomic-write.md), Scope, Today, Undecided

### Community 129 - "execguard.go"
Cohesion: 0.13
Nodes (27): 7. Open points, Docs edits across the whole plan, Executor and order of work per part, Packages and imports (review item 5, for the clients), Plan T: the clients, The rule change, Verification (the owner runs them), What each part changes in A and B (+19 more)

### Community 130 - "compose_test.go"
Cohesion: 0.10
Nodes (39): Secret, Escape(), FlowList(), Quote(), ServiceSecrets(), goldenSecrets(), TestComposeQuoteEscapes(), TestEscape() (+31 more)

### Community 131 - "kindManifest"
Cohesion: 0.17
Nodes (25): TestDeploymentGolden(), kindManifest(), readGolden(), jobTemplate(), okCronJob(), okJob(), TestCronJobConcurrency(), TestCronJobSchedule() (+17 more)

### Community 132 - "exitcodetest_test.go"
Cohesion: 0.25
Nodes (18): exitcode/exitcodetest, exitcodetest_test.go, Assert(), Check(), quoteArgs(), Table(), goodCases(), TestAssertFailsTheTestWithTheFindings(), TestCheckAlwaysRunsTheEmptyArgumentList() (+10 more)

### Community 133 - "posture_test.go"
Cohesion: 0.12
Nodes (41): quadletKeySince(), Part 2: module-root `internal/posture`, `internal/posture` and `artifacttest` edits, R4 docs, in the same step, R4 smoke (hand checks M cannot run), denyLists(), internal/posture, posture_test.go, composeEntries() (+33 more)

### Community 134 - "Shared by all three renderers"
Cohesion: 0.14
Nodes (14): S10. Check at load as well as at render, S11. How `generate` writes its output file, S12. What a host name may contain, S13. What a time zone may contain, S2. Which settings get their own field, S3. A stated root user against a forgotten one, S4. The `solution` and `developed-by` labels, S5. Quotes on keys that are data (+6 more)

### Community 135 - "Decisions on the 2026-11-11 critical review"
Cohesion: 0.17
Nodes (12): Checks the owner runs, Decided 2026-11-15, Decisions on the 2026-11-11 critical review, Decisions on the plan review, Labels (gdu 1, 16, 18), Other items, Readings the owner confirmed (2026-11-15), Releases (+4 more)

### Community 136 - "developer.md"
Cohesion: 0.18
Nodes (9): Consuming go-deploy-utility, Develop against a local checkout, Pin an exact version, Release and merge order, Development, go-deploy-utility, Licence, Status (+1 more)

### Community 137 - "Result"
Cohesion: 0.14
Nodes (25): docs/test.md, smoke, docs, T3 settled at its go-ahead (2026-12-07), T3: `systemd.Client`, T3: `systemd.Client` (not yet run), Client, answerless(), cancelled(), notStarted() (+17 more)

### Community 138 - "host_test.go"
Cohesion: 0.24
Nodes (18): rootless, host_test.go, fakeMachine, TestAccountNameFallsBackToNumber(), TestHostHardLimitReadsProcSelfLimits(), TestHostHardLimitWithoutProcIsErrNoLimits(), TestHostLogin(), TestHostNeverTouchesTheMachine(), TestHostRuntimeDirKeepsAnInheritedValueAndRefusesAFile() (+10 more)

### Community 139 - "Check"
Cohesion: 0.12
Nodes (16): Conventions, go-deploy-utility, Process, Accepted and not built: the inventory and where each is decided, Checked and found in order, Home 10: document lines, Home 15a: the dev scripts and CI, Home 7a: its own plan (+8 more)

### Community 140 - "15. Dev scripts build the pinned module unless asked for the checkout"
Cohesion: 0.29
Nodes (7): 15. Dev scripts build the pinned module unless asked for the checkout, Decided, Goal, Ruled 2026-12-11 (plan Y, docs/design/2026-12-10-plan-package-table.md), Scope, Today, Undecided

### Community 141 - "CheckHostPath"
Cohesion: 0.14
Nodes (17): CheckHostPath(), IsSpace(), TestCheckHostPath(), TestCheckHostPathNoEcho(), Decided before this plan, Done before Z (2026-12-11): `CheckHostPath` moved to `charset`, For road piece 10 (the parity body), Found in the tools (read only) (+9 more)

### Community 142 - "Plan AC: the `output` package"
Cohesion: 0.12
Nodes (17): AC as built (2026-12-11), Docs, in the same step, For road pieces 10, 11 and 16, How the rulings are read, Key and value rows, Levels, Not in this plan, One type (+9 more)

### Community 143 - "docs_test.go"
Cohesion: 0.09
Nodes (26): AD as built (2026-12-11), Contract, Decisions, Divergences, Exit codes, Handed to road piece 11, How it was checked, Inherent differences (+18 more)

### Community 145 - "src"
Cohesion: 0.28
Nodes (14): build(), head(), mustPass(), raw(), src(), TestBuildConstrainedFileIsCounted(), TestFileWithoutTestFunctionCounts(), TestMatchingTreeLayoutA() (+6 more)

### Community 146 - "2. Per client (conventions, then each client)"
Cohesion: 0.33
Nodes (6): 2.1.1 Method counts, 2.1 Set-up, writers, Run and Output (rulings 1 to 3), 2.6 kube/rbac and kube/nsgate, 2. Per client (conventions, then each client), nsgate.Read, rbac.Run

### Community 147 - "tests"
Cohesion: 0.25
Nodes (7): CR-0009 [major] [new] Real-engine smoke checks for S7 to S9 are recorded as not run for a tagged release, CR-0011 [minor] [new] CheckSecretTargets passes a compose secrets block it does not recognise, CR-0012 [minor] [new] The Windows console branch of CanRedraw is never executed by a test, CR-0013 [nit] [new] CheckDocs passes when Exclude removes every selected doc, CR-0014 [nit] [new] TestBodyShape pins the parity body to a line count, tests, noDocsError

### Community 148 - "To do"
Cohesion: 0.18
Nodes (11): 16. One behaviour for stale podman secrets, 20. Tool bugs found during the surface review, Decided, Failed removal, Goal, Goal, Scope, To do (+3 more)

### Community 149 - "goldentest_test.go"
Cohesion: 0.14
Nodes (24): Changed after X (2026-12-11), X: the watch loop's usage error and the golden diff (not yet run), goldentest, goldentest_test.go, 5. One diff helper for golden tests, Decided, Goal, Ruled 2026-12-10 (plan X, docs/design/2026-12-10-plan-diff-catalogue-watch.md), Ruled 2026-12-11 (+16 more)

### Community 150 - "Tests"
Cohesion: 0.30
Nodes (14): Tests, New(), NewFunc(), closing(), TestANilTallyCountsNothing(), TestASinkThatDiscardsStillCounts(), TestCountingCountsEveryTaggedRow(), TestCountingLeavesOutWhatIsNotARow() (+6 more)

### Community 151 - "17. A readiness wait for OnDelete StatefulSets"
Cohesion: 0.33
Nodes (6): 17. A readiness wait for OnDelete StatefulSets, Decided, Goal, Scope, Today, Undecided

### Community 152 - "2. One guideline for expansion in config values"
Cohesion: 0.25
Nodes (8): 2. One guideline for expansion in config values, Decided, Goal, Ruled 2026-12-11 (plan Y, docs/design/2026-12-10-plan-package-table.md), Ruled and built 2026-12-11 (plan Z, docs/design/2026-12-11-plan-tilde.md), Scope, Today, Undecided

### Community 153 - "2026-12-06-plan-t-clients.md"
Cohesion: 0.21
Nodes (5): A: solmq-conn-util, B: solace-util, Exit codes of both tools, as read on 2026-12-11, Not read, Where the two tools differ, or one differs from itself

### Community 154 - "LoopFrames"
Cohesion: 0.12
Nodes (29): `cataloguetest`, Decided before this plan, Found in the tools (corrects the record), `goldentest`, Owner's answers (2026-12-10), Plan X: the golden diff, the catalogue gate and the watch loop's usage error, Settled at drafting (build notes, no owner decision), `watch` (+21 more)

### Community 155 - "tilde_test.go"
Cohesion: 0.44
Nodes (12): For road piece 11 (the adoption plan; no tool changes now), Z tests, tilde, tilde_test.go, Expand(), TestExpandBlankHome(), TestExpandDoesNotAskForTheHomeWithoutALeadingTilde(), TestExpandedPathPassesTheHostPathCheck(), TestExpandErrorsNameTheFieldAndNeverTheValue() (+4 more)

### Community 156 - "Assert"
Cohesion: 0.36
Nodes (10): Assert(), Check(), realDoc(), TestAssertReportsOnce(), TestCheckOnARealDirectory(), TestCustomDocPath(), writeTree(), Options (+2 more)

### Community 159 - "StreamObjects"
Cohesion: 0.36
Nodes (8): isSeparator(), nextLine(), scalar(), scanDocument(), StreamObjects(), TestStreamObjects(), TestStreamObjectsAgreesWithObjects(), stream_test.go

### Community 160 - "CanI"
Cohesion: 0.33
Nodes (9): kube/kubetest, kubetest_test.go, CanI(), probeOf(), probe(), TestCanI(), TestCanICopiesRefuse(), TestCanINoRefusalsAndFlags(), TestCanIPassesOtherCallsToRest() (+1 more)

### Community 161 - "ProcLimits"
Cohesion: 0.25
Nodes (8): Owner points, N43. The core-limit checks: common or solace-util's own, N44. Reading `/proc/self/limits` through a command or in Go, HardLimit(), ParseLimit(), ProcLimits(), TestHardLimit(), TestParseLimit()

### Community 162 - "Plan Y: the package table and its gate"
Cohesion: 0.25
Nodes (8): After Y (2026-12-11): `CheckHostPath` moved to `charset`, Owner's answer (2026-12-10), Plan Y: the package table and its gate, The table, What the code says, What was proposed and where it ended up, Y docs, in the same step, Y verification

### Community 163 - "SubIDFix"
Cohesion: 0.29
Nodes (7): N41. The sub-id refusal: one function, and the range size, N42. `CheckIDMap`: typed error, and both maps in one call, CheckIDMap(), covers(), idMapGap(), SubIDFix(), TestCheckIDMap()

### Community 164 - "podFits"
Cohesion: 0.33
Nodes (7): isPodChars(), isPodDigits(), isPodRandom(), podCut(), podFits(), podPatterns(), podWhole()

### Community 166 - "Deny lists"
Cohesion: 0.33
Nodes (6): Compose service extras, Deny lists, Keys that are not plain keys, Kubernetes container extras, Kubernetes pod extras, Quadlet container extras

### Community 167 - "Tests"
Cohesion: 0.33
Nodes (6): Coverage, Running, Summary, Tests, regularFile(), TestHelperProcess()

### Community 168 - "12. A bound on every delete"
Cohesion: 0.33
Nodes (6): 12. A bound on every delete, Decided, Goal, Scope, Today, Undecided

### Community 169 - "SafeNames"
Cohesion: 0.40
Nodes (4): FindRow(), SafeNames(), TestFindRow(), TestSafeNames()

### Community 170 - "R3a: `Spec`, its value types and its checks"
Cohesion: 0.40
Nodes (5): R3a coverage, R3a docs, in the same step, R3a effect on the tools, R3a: `Spec`, its value types and its checks, R3a verification (the owner runs them)

### Community 171 - "Developer guide"
Cohesion: 0.40
Nodes (5): Adding a package, Dev tasks, Developer guide, Packages and imports, Rules for shared code

### Community 172 - "Road to the breaking tag"
Cohesion: 0.50
Nodes (4): Open point 22: when each tool adopts, Road to the breaking tag, The ordering constraint, What "ready" means per tool

### Community 175 - "List"
Cohesion: 0.67
Nodes (3): List(), listArgs(), TestListArgvAndTabs()

### Community 176 - "E25. The list of inherent differences"
Cohesion: 0.67
Nodes (3): E25. The list of inherent differences, No decision needed, Settled by the rulings

### Community 177 - "secretSource"
Cohesion: 0.67
Nodes (3): secretItem, secretSource, secretVolume

## Knowledge Gaps
- **3 isolated node(s):** `github.com/hafio/go-deploy-utility`, `NO_COLOR`, `github.com/hafio/go-deploy-utility/docs/review`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 740 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **13 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Package layout and build order` connect `Package layout and build order` to `execguard.go`, `compose_test.go`, `AB as built (2026-12-11)`, `exitcodetest_test.go`, `posture_test.go`, `prompter_test.go`, `Client`, `EscapePercent`, `noticetest_test.go`, `runner_test.go`, `containercli, containercli_test.go, client_test.go, list_test.go, inspect_client_test.go, stats_test.go, endpoint_test.go, compose_test.go, lifecycle_test.go, exec_test.go, target_test.go, pull_test.go`, `go_pkg_fmt`, `CheckHostPath`, `Result`, `docs_test.go`, `execguard_test.go`, `.DeleteNamed`, `artifacttest.go`, `kube/nsgate, nsgate_test.go, rig_test.go, read_test.go, occupants_test.go, decide_test.go`, `goldentest_test.go`, `output.go`, `Tests by package`, `Tests`, `LoopFrames`, `Result`, `Assert`, `R4 tests`, `Str`, `StreamObjects`, `ComposeDigest`, `ProcLimits`, `docInfo`, `Exported names`, `R3a tests`, `go_pkg_strings`, `Catalogue against the shipped code`, `8.1 Settled since the first draft`, `FieldError`, `SafeNames`, `SubIDFix`, `Developer guide`, `core_test.go`, `Quote`, `Client`, `Recorder`, `testing.T`, `Check`, `T1 settled at its go-ahead (2026-12-06)`, `Shared deployment API (design note)`, `runner/runnertest, runnertest_test.go`, `terminal/terminal_test.go`, `output, output_test.go, screens_test.go, summary_test.go`, `Plan AE: the summary of a list and the exit-code check`, `R3b tests`, `Host`, `imports_test.go`, `clientcore.Core`, `No decision needed`, `Prompter`, `kube/client_test.go`, `Run`, `TestBuildersShareTheClientsArgv`, `T5: `rootless.Host` and the pure refusals (ruling 7, catalogue 5)`, `Manifest`, `Seq`, `rootless_test.go`, `Spec`?**
  _High betweenness centrality (0.128) - this node is a cross-community bridge._
- **Are the 282 inferred relationships involving `Package layout and build order` (e.g. with `.Kind()` and `Install()`) actually correct?**
  _`Package layout and build order` has 282 INFERRED edges - model-reasoned connections that need verification._
- **What connects `github.com/hafio/go-deploy-utility`, `NO_COLOR`, `github.com/hafio/go-deploy-utility/docs/review` to the rest of the system?**
  _3 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `AB as built (2026-12-11)` be split into smaller, more focused modules?**
  _Cohesion score 0.061224489795918366 - nodes in this community are weakly interconnected._
- **Why does `Runner` connect `go_pkg_strings` to `execguard.go`, `runner_test.go`, `containercli, containercli_test.go, client_test.go, list_test.go, inspect_client_test.go, stats_test.go, endpoint_test.go, compose_test.go, lifecycle_test.go, exec_test.go, target_test.go, pull_test.go`, `Client`, `Decisions on the 2026-11-11 critical review`, `Result`, `Check`, `go_pkg_fmt`, `To do`, `Package layout and build order`, `R4 tests`, `core_test.go`, `Exported names`, `Developer guide`, `Client`, `Smoke checks`, `T1 settled at its go-ahead (2026-12-06)`, `Shared deployment API (design note)`, `runner/runnertest, runnertest_test.go`, `clientcore.Core`, `No decision needed`, `Prompter`, `Seq`?**
  _High betweenness centrality (0.123) - this node is a cross-community bridge._
- **Are the 6 inferred relationships involving `Client` (e.g. with `Order of parts and why` and `T7: `kube.Client` part 1 (catalogue 2.5)`) actually correct?**
  _`Client` has 6 INFERRED edges - model-reasoned connections that need verification._
- **Should `runner_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.05329593267882188 - nodes in this community are weakly interconnected._