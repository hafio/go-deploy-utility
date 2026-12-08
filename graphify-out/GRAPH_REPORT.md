# Graph Report - go-deploy-utility  (2026-12-09)

## Corpus Check
- 220 files · ~560,591 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 29 file(s) not represented in the graph (top: .golden 26, (none) 3)

## Summary
- 3171 nodes · 13409 edges · 156 communities (146 shown, 10 thin omitted)
- Extraction: 66% EXTRACTED · 34% INFERRED · 0% AMBIGUOUS · INFERRED: 4543 edges (avg confidence: 0.92)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `4908b081`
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
- No decision needed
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
- os.File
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
- fail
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
- R3b tests
- rootless.go
- Docker delivery of tool-created TLS stores: is the script still the right way
- One catalogue (consolidation draft, 2026-11-17)
- 3.2 quadlet
- Smoke checks
- Result
- Plan R1: the workload package and its core checks
- runner, setup_test.go, result_test.go, error_test.go, print_test.go
- Cmd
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
- terminal/terminal_test.go
- runner/runnertest, runnertest_test.go
- R3a: `Spec`, its value types and its checks
- Seq
- secretBuf
- Part 1: package `containerart/writer`
- 7. Coverage of what A and B write today
- 19. One shape for the platform sections of the env file
- containerart/kubernetes
- 3. One step order for deploy and remove on every platform
- 7. One atomic write for files a tool installs
- Echo
- Quote
- body.md
- Appendix A: research notes (licensing and shared module)
- posture_test.go
- Shared by all three renderers
- Decisions on the 2026-11-11 critical review
- developer.md
- IsControl
- 5. The writer
- 10. One deploy digest for podman units
- 15. Dev scripts build the pinned module unless asked for the checkout
- 17. A readiness wait for OnDelete StatefulSets
- 3. Alternatives
- Tests
- 2. One guideline for expansion in config values
- To do
- 2. Per client (conventions, then each client)
- noticetest.go
- signalled
- 5. One diff helper for golden tests
- Client
- tail
- E25. The list of inherent differences
- ValidKubeRestart
- Plan R2: the writer, the posture package and the R1 follow-ups
- K18. Kinds and fields nobody uses yet

## God Nodes (most connected - your core abstractions)
1. `Package layout and build order` - 207 edges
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
- `2.2 Labels: gdu 1, 16, 18` --references--> `CreateSecret()`  [INFERRED]
  docs/review/2026-11-13-plan-review.md → podman/podman.go
- `Scope` --references--> `CreateSecret()`  [INFERRED]
  docs/todo.md → podman/podman.go
- `Today` --references--> `RemoveSecrets()`  [INFERRED]
  docs/todo.md → podman/podman.go
- `Why this step now` --references--> `Result`  [INFERRED]
  docs/design/2026-12-06-plan-t-clients.md → runner/result.go
- `T2: the attach session (not yet run)` --references--> `Exec`  [INFERRED]
  docs/smoke.md → runner/runner.go

## Import Cycles
- 2-file cycle: `containerart/artifacttest/artifacttest.go -> containerart/compose/file_test.go -> containerart/artifacttest/artifacttest.go`
- 2-file cycle: `containerart/artifacttest/artifacttest_test.go -> containerart/compose/file_test.go -> containerart/artifacttest/artifacttest_test.go`
- 2-file cycle: `containerart/compose/file.go -> internal/posture/posture_test.go -> containerart/compose/file.go`
- 2-file cycle: `containerart/compose/file_test.go -> containerart/compose/fixtures_test.go -> containerart/compose/file_test.go`
- 2-file cycle: `containerart/compose/file_test.go -> internal/posture/posture_test.go -> containerart/compose/file_test.go`
- 2-file cycle: `containerart/kubernetes/cross_test.go -> containerart/kubernetes/fixtures_test.go -> containerart/kubernetes/cross_test.go`
- 2-file cycle: `containerart/kubernetes/cross_test.go -> containerart/kubernetes/deployment_test.go -> containerart/kubernetes/cross_test.go`
- 2-file cycle: `containerart/kubernetes/cross_test.go -> containerart/kubernetes/jobs_test.go -> containerart/kubernetes/cross_test.go`
- 2-file cycle: `containerart/kubernetes/cross_test.go -> containerart/kubernetes/manifest_test.go -> containerart/kubernetes/cross_test.go`
- 2-file cycle: `containerart/kubernetes/cross_test.go -> containerart/kubernetes/pod_test.go -> containerart/kubernetes/cross_test.go`
- 2-file cycle: `containerart/kubernetes/cross_test.go -> containerart/kubernetes/statefulset_test.go -> containerart/kubernetes/cross_test.go`
- 2-file cycle: `containerart/kubernetes/cross_test.go -> containerart/kubernetes/workloads_test.go -> containerart/kubernetes/cross_test.go`
- 2-file cycle: `containerart/kubernetes/deployment_test.go -> containerart/kubernetes/fixtures_test.go -> containerart/kubernetes/deployment_test.go`
- 2-file cycle: `containerart/kubernetes/deployment_test.go -> containerart/kubernetes/jobs_test.go -> containerart/kubernetes/deployment_test.go`
- 2-file cycle: `containerart/kubernetes/deployment_test.go -> containerart/kubernetes/manifest_test.go -> containerart/kubernetes/deployment_test.go`
- 2-file cycle: `containerart/kubernetes/deployment_test.go -> containerart/kubernetes/pod_test.go -> containerart/kubernetes/deployment_test.go`
- 2-file cycle: `containerart/kubernetes/deployment_test.go -> containerart/kubernetes/statefulset_test.go -> containerart/kubernetes/deployment_test.go`
- 2-file cycle: `containerart/kubernetes/deployment_test.go -> containerart/kubernetes/workloads_test.go -> containerart/kubernetes/deployment_test.go`
- 2-file cycle: `containerart/kubernetes/fixtures_test.go -> containerart/kubernetes/jobs_test.go -> containerart/kubernetes/fixtures_test.go`
- 2-file cycle: `containerart/kubernetes/fixtures_test.go -> containerart/kubernetes/manifest_test.go -> containerart/kubernetes/fixtures_test.go`

## Communities (156 total, 10 thin omitted)

### Community 0 - "dev.sh"
Cohesion: 0.19
Nodes (19): c(), expand(), finish(), log_begin(), NO_COLOR, run(), dev.sh script, die() (+11 more)

### Community 1 - "FieldError"
Cohesion: 0.11
Nodes (24): ParseSeconds(), seconds(), ParsePort(), portNumber(), portRange(), TestParsePort(), TestParsePortEchoesOnlyNumbers(), TestParsePortRefuses() (+16 more)

### Community 2 - "runner_test.go"
Cohesion: 0.12
Nodes (62): N2. The three capture helpers `Combined`, `Split`, `Output`, runner, runner_test.go, Runner seams, Combined(), Output(), Split(), attachFiles(), captureStdout() (+54 more)

### Community 3 - "R4 tests"
Cohesion: 0.11
Nodes (35): hashWithout(), TestDigestDeterministic(), TestDigestIndependentOfKeyAndEnvVar(), TestDigestIsHashOfUnitWithoutDigestLine(), TestDigestMovesWithEveryInput(), TestDigestOfGolden(), TestDigestWithoutKey(), brokerIdentity() (+27 more)

### Community 4 - "dev.ps1"
Cohesion: 0.22
Nodes (12): Get-Log(), Get-Now(), Invoke-Logged(), Task-build(), Task-cov(), Task-graphify(), Task-scan(), Task-test() (+4 more)

### Community 5 - "noticetest_test.go"
Cohesion: 0.25
Nodes (23): notice/noticetest, noticetest_test.go, AssertASCII(), block(), generated(), handWritten(), TestAssertASCIIRejectsControlAndNonASCII(), TestAssertHelpers(), TestCheckAcceptsBothToolShapes() (+15 more)

### Community 6 - "prompter_test.go"
Cohesion: 0.12
Nodes (26): TestLineReusesBufferedReader(), TestPromptYes(), TestPromptYesNo(), IsNotTerminal(), New(), TestAskNonTerminalNeverWrites(), TestAskUnansweredIsNotAnError(), TestGateCustomNoPromptFlagAndDoing() (+18 more)

### Community 7 - "abbrev_test.go"
Cohesion: 0.23
Nodes (20): checkShort(), New(), mustPanic(), sample(), TestAccessorsReturnCopies(), TestDigitsAreAllowed(), TestEntriesCloneKeepsNilShort(), TestExpandResolvesBothSpellings() (+12 more)

### Community 8 - "EscapePercent"
Cohesion: 0.09
Nodes (24): EscapePercent(), TestEscapePercent(), 1. Facts this review settled, 2.1 Across the three plans, 2.2 Labels: gdu 1, 16, 18, 2.3 gdu 10, deploy digest, 2.5 gdu 6, 7, 9, 11 to 14, 17, 2.6 Dev scripts and init-devops (+16 more)

### Community 12 - "go_pkg_fmt"
Cohesion: 0.14
Nodes (27): N3. What exit code means when a child is killed by a signal, N4. `exitcode.ChildStatus` stays or goes private, N5. What `Result` holds when one operation runs two commands, exitcode, exitcode_test.go, childExitError, AsUsage(), ChildExit(), ChildStatus() (+19 more)

### Community 13 - "Str"
Cohesion: 0.10
Nodes (68): labelsNode(), serviceNode(), topNodes(), antiAffinity(), brokerSpec(), writeWord(), quantity(), secretVolumes() (+60 more)

### Community 14 - "Rules"
Cohesion: 0.11
Nodes (23): Docs edits across the whole plan, Executor and order of work per part, Open points for the owner, Plan T: the clients, Settled points (decided in the sources; the plan only applies them), T5 to T9 (less detail, see "Order of parts"), T8: `kube.Client` part 2, T9: `rbac.Run` and `nsgate.Read` (+15 more)

### Community 16 - "execguard_test.go"
Cohesion: 0.09
Nodes (61): 7. Open points, The rule change, What goes private, and when, build, conventions, CR-0001 [minor] [new] Exported API with no consumer in either tool, CR-0002 [minor] [new] execguard accepts a flag value that makes the allowed binary run a file beside the env file, CR-0018 [minor] [new] cov truncates cov.log before the previous total can be compared (+53 more)

### Community 17 - "4. One table per field"
Cohesion: 0.07
Nodes (29): nfsServer(), isAlnum(), ParseImage(), TestImageCheck(), TestParseImage(), TestParseImageRefuses(), validDigest(), validRegistry() (+21 more)

### Community 18 - "artifacttest.go"
Cohesion: 0.15
Nodes (33): unitLine, CheckAbsent(), checkComposeSecret(), CheckQuadletKeys(), CheckQuadletPosture(), CheckSecretTargets(), composeSecretItems(), HostNetwork() (+25 more)

### Community 19 - "nsgate_test.go"
Cohesion: 0.40
Nodes (14): kube/nsgate, nsgate_test.go, listing(), obj(), occupants(), TestDeleteProbe(), TestListArgv(), TestOccupantsCountsForeignObjects(), TestOccupantsDiscountsClusterDefaults() (+6 more)

### Community 20 - "3. Renderers"
Cohesion: 0.12
Nodes (16): 3.1 compose, 3.3 kubernetes, 3. Renderers, compose: census notes, compose: differences, compose: extras, compose: model, compose: owner questions (+8 more)

### Community 21 - "go_pkg_errors"
Cohesion: 0.28
Nodes (3): Error, kinds(), TestErrorIsKind()

### Community 22 - "6.3 Inventory"
Cohesion: 0.10
Nodes (49): 10. Rulings after the surface review, 3.4 Catalogue, T7: `kube.Client` part 1 (catalogue 2.5), What each part changes in A and B, 2.4 gdu 2, 3, 4, N75. A drift-check helper for generated files, Settled by the rulings, kube, kube_test.go (+41 more)

### Community 23 - "go-deploy-utility"
Cohesion: 0.33
Nodes (6): Development, go-deploy-utility, Licence, Packages, Status, Using it

### Community 24 - "Package layout and build order"
Cohesion: 0.09
Nodes (74): CheckKubernetesOwnership(), CheckKubernetesPosture(), KubernetesWidening(), typedKinds(), claimProblems(), CheckContainerPath(), ValidDataKey(), ValidKubeCPU() (+66 more)

### Community 25 - "watch_test.go"
Cohesion: 0.12
Nodes (34): watch, watch_test.go, 13. A watch loop stops on an error no retry can fix, Decided, Goal, Scope, Today, Undecided, Options (+26 more)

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
Cohesion: 0.15
Nodes (28): TestExtrasAllowed(), TestExtrasDenied(), TestExtrasKeyGrammar(), TestExtrasPosition(), TestExtrasTmpfsAndRepeats(), TestExtrasValueGrammar(), withExtras(), fixtureLeanRootful() (+20 more)

### Community 30 - "deployManifest"
Cohesion: 0.14
Nodes (35): configured(), TestCrossDocumentConfigMap(), TestCrossDocumentIdentity(), TestWorkloadPodLabelsInMetadata(), initSpec(), inOrder(), TestDeploymentCollectsEveryProblem(), TestDeploymentErrorPrefix() (+27 more)

### Community 31 - "containercli.go"
Cohesion: 0.10
Nodes (46): ByImage(), composeCmd(), ComposeDown(), ComposeUp(), EngineHint(), Exec(), HasName(), Info() (+38 more)

### Community 32 - "dev-all.ps1"
Cohesion: 0.38
Nodes (9): Get-Name(), Get-NoticeEnd(), Get-Required(), Invoke-Pin(), Invoke-Resolve(), Die(), Sync-Parity(), Show-Notice() (+1 more)

### Community 33 - "core_test.go"
Cohesion: 0.15
Nodes (46): countW, rig, T1 tests, internal/clientcore, core_test.go, state_test.go, New(), asError(), clock(), exitcodeIs() (+38 more)

### Community 34 - "docInfo"
Cohesion: 0.07
Nodes (34): identProblems(), validAPIVersion(), validKind(), controller(), replicaProblems(), jobEntries(), runProblems(), flatten() (+26 more)

### Community 35 - "Exported names"
Cohesion: 0.04
Nodes (52): TestValidName(), ValidName(), Printable(), LogOptions, Spec.Name, Exported names, Group: confirm, abbrev, watch and platform words, Group: containercli, inspect, the compose and quadlet helpers and artifacttest (+44 more)

### Community 36 - "R3a tests"
Cohesion: 0.13
Nodes (35): configsAt(), mountsAt(), secretsAt(), TestCheckContainerPath(), TestCheckTargets(), TestCheckTargetsNoPathEchoed(), TestConfigCheck(), TestMountCheck() (+27 more)

### Community 37 - "systemd, systemd_test.go, client_test.go, state_test.go, show_test.go, linger_test.go, grammar_test.go"
Cohesion: 0.12
Nodes (46): Tests (`systemd/client_test.go`, `state_test.go`, ...), systemd, systemd_test.go, client_test.go, state_test.go, show_test.go, linger_test.go, grammar_test.go, New(), asError(), assertCall(), assertRefused(), badUnits(), newRig() (+38 more)

### Community 38 - "T1 settled at its go-ahead (2026-12-06)"
Cohesion: 0.16
Nodes (22): CheckValue(), IsControl(), IsSpace(), TestCheckValue(), TestCheckValueNoEcho(), TestIsControl(), TestIsControlNEL(), TestIsInvisible() (+14 more)

### Community 39 - "No decision needed"
Cohesion: 0.14
Nodes (9): Entry, Set, countingReader, CheckComposePosture(), N1. Who marks a bad input as exit code 2, N22. `abbrev`: error text, reference table, and `Set.Kind`, No decision needed, Ref (+1 more)

### Community 40 - "3. The description (Go sketch)"
Cohesion: 0.10
Nodes (47): fullConfigs(), configKeyOf(), CheckSecretName(), CheckTargets(), targetProblems(), TestCheckSecretName(), under(), kubeQuantity() (+39 more)

### Community 41 - "Tests by package"
Cohesion: 0.36
Nodes (13): envref, envref_test.go, env(), ref(), TestCheckBothSet(), TestCheckInvalidName(), TestCheckReferenceForm(), TestMessagesNeverCarryTheValue(), TestRefWiringErrors() (+5 more)

### Community 42 - "R5 tests"
Cohesion: 0.15
Nodes (40): rawDoc(), TestCustomBody(), TestCustomGrammar(), TestCustomRefusesTypedKinds(), TestRawInRender(), TestRawText(), typedKindNames(), widget() (+32 more)

### Community 43 - "TestAssertPassesQuietly"
Cohesion: 0.19
Nodes (19): recorder, AssertAbsent(), AssertComposePosture(), AssertKubernetesOwnership(), AssertKubernetesPosture(), AssertQuadletKeys(), AssertQuadletPosture(), AssertSecretTargets() (+11 more)

### Community 44 - "Env-file keys"
Cohesion: 0.08
Nodes (25): E10. B's operator pull Secret when the broker's is "existing", E11. B's admin password together with "existing", E12. Memory and CPU: one key name, two unit grammars, E13. Placement keys on Kubernetes, E14. Spread and B's always-on anti-affinity, E15. The Service block on Kubernetes, E16. A gains `docker.compose`; command keys take a list, E17. Which programs `docker.command` and `docker.compose` may name (+17 more)

### Community 45 - "Quote"
Cohesion: 0.23
Nodes (8): Quote(), TestQuote(), blockProblem(), dataKeyProblem(), dotted(), keywordKeyProblem(), validVarName(), emitter

### Community 46 - "kubernetes/fixtures_test.go"
Cohesion: 0.26
Nodes (11): kubeDoc, kubeDocs(), kubeScalar(), parseKubeDoc(), dockerAuth, secretItem, secretSource, secretVolume (+3 more)

### Community 47 - "Manifest"
Cohesion: 0.16
Nodes (36): aConfigs(), brokerCR(), brokerIdentity(), connectorIdentity(), deploymentGoldens(), fixtureADeployment(), fixtureAImageUser(), fixtureASecrets() (+28 more)

### Community 48 - "11. Resolve and pin the kube context"
Cohesion: 0.33
Nodes (6): 11. Resolve and pin the kube context, Decided, Goal, Scope, Today, Undecided

### Community 49 - "testing.T"
Cohesion: 0.08
Nodes (46): TestPostureBytes(), healthy(), TestHealthCheck(), TestHealthQuadletRefusesShellCharacters(), TestHealthRetriesEchoesTheNumber(), TestParseSeconds(), sinkSize(), TestParseLimitRefuses() (+38 more)

### Community 50 - "14. One check for the log tail count"
Cohesion: 0.33
Nodes (6): 14. One check for the log tail count, Decided, Goal, Scope, Today, Undecided

### Community 51 - "Check"
Cohesion: 0.18
Nodes (24): Road to the breaking tag, The ordering constraint, What "ready" means per tool, Decisions on the findings, N74. The one diff function for golden and doc mismatches, paritydoc, paritydoc_test.go, Body(), Check() (+16 more)

### Community 52 - "os.File"
Cohesion: 0.17
Nodes (17): events, Tests, sessionCore(), sessionFake(), sessionOptions(), TestAttachNeverStartedIsErrNotStarted(), TestAttachRefusesMissingFile(), TestAttachRefusesTTYWithoutStdin() (+9 more)

### Community 53 - "18. Kubernetes objects a config no longer names are removed"
Cohesion: 0.33
Nodes (6): 18. Kubernetes objects a config no longer names are removed, Decided, Goal, Scope, Today, Undecided

### Community 54 - "Surface review findings, 2026-11-15"
Cohesion: 0.18
Nodes (11): 4.1 Alignment, 4.2 Owner questions, 4.3 Notes, 4.4 Verifier, 4. Env keys (gdu 19), 5. Critic, Contradictions, Gaps (+3 more)

### Community 55 - "okCronJob"
Cohesion: 0.25
Nodes (18): kindManifest(), jobTemplate(), okCronJob(), okJob(), TestCronJobConcurrency(), TestCronJobSchedule(), TestCronJobShape(), TestJobLiveness() (+10 more)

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
Cohesion: 0.10
Nodes (34): quadletKeySince(), mountLine(), limitValue(), mountLine(), checkObjectName(), checkTarget(), quadletTarget(), TestQuadletTargets() (+26 more)

### Community 64 - "Cmd"
Cohesion: 0.06
Nodes (32): Conventions, go-deploy-utility, Process, selfWrap, wrapped, 1. Direction, 2. What each tool repeats today, 3.1 One client per command family (+24 more)

### Community 66 - "fail"
Cohesion: 0.11
Nodes (30): selectorProblems(), checkSchedule(), scheduleMacros(), annotationProblems(), fail(), nameProblem(), scopeProblem(), nfsPath() (+22 more)

### Community 67 - "2.2 containercli.Client (docker, podman, nerdctl engines and compose)"
Cohesion: 0.12
Nodes (16): 2.2 containercli.Client (docker, podman, nerdctl engines and compose), ComposeDown, ComposeUp, ComposeVersion (new, ruling 6), CopyTo, CopyFrom (new, ruling 6), Exec, ExecOutput, Attach (ruling 5), Info, Inspect (+8 more)

### Community 68 - "2. One table per secret type"
Cohesion: 0.14
Nodes (14): 1. Purpose and the proposed rule, 2.1 Kubernetes credentials (A connection credentials; B admin, monitor, psk), 2.2 Kubernetes image pull (broker or connector namespace), 2.3 B operator `regcred` (A has no operator), 2.4 TLS (A stores Secret and per-store existing Secrets; B server TLS), 2.5 B additional users, 2.6 Docker compose secrets (both), 2.7 Podman secrets (both) (+6 more)

### Community 69 - "Ulimit"
Cohesion: 0.25
Nodes (9): limitValue(), ParseLimit(), refusedLimits(), TestParseLimit(), UlimitNames(), Spec.Ulimits, R4 docs, in the same step, R4 smoke (hand checks M cannot run) (+1 more)

### Community 70 - "The compose file"
Cohesion: 0.14
Nodes (14): C10. Inline text that does not end in exactly one newline, C11. One service per file, C12. Named volumes and other networks, C1. One order of keys in the file, C2. B's word "bridge" would move every deploy to docker's shared bridge, C3. Read-only root and how compose hands over secrets, C4. Does the project network carry labels, C5. A secret or config target must not sit under a mount (+6 more)

### Community 71 - "The quadlet unit"
Cohesion: 0.17
Nodes (12): Q10. First line of the unit, Q1. How B gets its `[Service]` limit lines, Q2. The compare of the installed unit stays beside the digest label, Q3. Line order inside the unit, Q4. Which lines are written quoted, and what is escaped where, Q5. File mode of the installed unit: 0600 or 0644, Q6. What a health command means on podman, Q7. What a mount source may contain (+4 more)

### Community 72 - "core.go"
Cohesion: 0.23
Nodes (3): class, seams, newCore()

### Community 73 - "1. Tool A: solmq-conn-util"
Cohesion: 0.14
Nodes (14): 1. Tool A: solmq-conn-util, 2. Tool B: solace-util, 3. Moves, 4. The owner's answers (2026-11-18), 5. Still open, A: docker, A: image, A: kubernetes (+6 more)

### Community 74 - "Tests by package"
Cohesion: 0.11
Nodes (27): Decode(), TestContainersArgv(), TestDecodeDocker(), TestDecodeHealthSpellings(), TestDecodeNeverReadsEnv(), TestDecodePartial(), TestDecodePodman(), TestDecodePodmanTopLevelSecrets() (+19 more)

### Community 75 - "fixtureRefs"
Cohesion: 0.15
Nodes (19): marker(), topLevel(), lines(), okSecret(), rawCRD(), rawDeployment(), rawNamespace(), TestRenderDuplicates() (+11 more)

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
Cohesion: 0.08
Nodes (60): File, golden, Setting, TestExtrasAEntrypointCommandTmpfs(), TestExtrasAllowed(), TestExtrasDenied(), TestExtrasDuplicateKey(), TestExtrasEmptyAndBadNodes() (+52 more)

### Community 83 - "rootless.go"
Cohesion: 0.11
Nodes (38): T5: `rootless.Host` and the pure refusals (ruling 7, catalogue 5), N41. The sub-id refusal: one function, and the range size, N43. The core-limit checks: common or solace-util's own, N44. Reading `/proc/self/limits` through a command or in Go, N47. A single call that resolves the whole podman scope, rootless, rootless_test.go, CheckCore(), CheckIDMap() (+30 more)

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
Nodes (34): Cmd, docs, smoke, least privilege, Files and names, T2 settled at its go-ahead (2026-12-06), T2: the attach session, the terminal and the `Target` interface, T3 settled at its go-ahead (2026-12-07), The core (`internal/clientcore`) and what T1 adds to `runner`, T3: `systemd.Client` (not yet run) (+26 more)

### Community 89 - "Plan R1: the workload package and its core checks"
Cohesion: 0.33
Nodes (6): Docs in the same step, Gates (the owner runs them), Package, Plan R1: the workload package and its core checks, Tests, Why this step first

### Community 90 - "runner, setup_test.go, result_test.go, error_test.go, print_test.go"
Cohesion: 0.12
Nodes (18): TestPrintable(), docs/test.md rows (T1), T1 docs, T1 files and names, T1 least privilege, T1 smoke (not yet run), runner, setup_test.go, result_test.go, error_test.go, print_test.go, lastLine() (+10 more)

### Community 91 - "Cmd"
Cohesion: 0.13
Nodes (30): docs/test.md, smoke, docs, T3: `systemd.Client`, CR-0023 [nit] [new] Builders in one package disagree on whether an empty name is refused, N42. `CheckIDMap`: typed error, and both maps in one call, N46. Typed unit state for `Active` and `Stopped`, CreateSecret(), IDMap(), RemoveSecrets() (+22 more)

### Community 92 - "Prompter"
Cohesion: 0.12
Nodes (22): Form, Line(), Yes(), YesNo(), NotTerminalError, Options, Prompter, Unanswered() (+14 more)

### Community 93 - "cleanParts"
Cohesion: 0.30
Nodes (11): podParts, checkContainers(), checkPod(), countLine(), indented(), indentOf(), pad(), cleanParts() (+3 more)

### Community 94 - "Appendix C: deferred code stages (not in this plan, separate approval)"
Cohesion: 0.10
Nodes (20): 3. House rules that bind the next session, Align docker, podman and kubernetes behaviour across solmq-conn-util and solace-util, Appendix B: B tests and doc lines pinned to the on-disk compose file (Stage 2 input), Appendix C: deferred code stages (not in this plan, separate approval), Context, Files, Open decisions (recorded in parity.md, not settled here), parity.md content (+12 more)

### Community 95 - "Surface review, 2026-11-15"
Cohesion: 0.25
Nodes (8): 1. Verdict, 2. Rulings needed, in order, 3.2 Operations, 3.4 Env keys, 3. What each stream found, 5. Not verified, 6. Next work, Surface review, 2026-11-15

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
Cohesion: 0.10
Nodes (27): Adding a package, Adoption order, Dev tasks, Developer guide, Rules for shared code, N16. One home for the terminal facts, and the Windows console switch for attached sessions, N49. How the namespace check lists what is in a namespace, N52. The module refuses to delete a protected namespace itself (+19 more)

### Community 118 - "terminal/terminal_test.go"
Cohesion: 0.23
Nodes (12): internal/terminal, terminal_test.go, terminal_linux_test.go, console_windows_test.go, TestEnableVTRestoresTheConsoleMode(), IsTerminal(), IsCharDevice(), TestIsTerminalFileLinux(), notTerminals(), TestCatchInterruptRestores(), TestCatchInterruptReturnsRestore() (+4 more)

### Community 119 - "runner/runnertest, runnertest_test.go"
Cohesion: 0.12
Nodes (26): cicd, CR-0007 [nit] [new] cmd, stdin, shQuote and Upload are duplicated across the builder packages, CR-0008 [nit] [new] dev-all discovers sibling tasks by scraping their dev scripts with two different regexes, CR-0015 [minor] [new] No gate runs before a tag exists, and for a Go module the tag is the release, CR-0016 [minor] [new] CI never runs the tests under the race detector, CR-0017 [minor] [new] Dev scripts and ci.yml have fallen behind the dev-script contract, quality, N72. Test helpers beyond `Fake` (+18 more)

### Community 120 - "R3a: `Spec`, its value types and its checks"
Cohesion: 0.33
Nodes (6): R3a coverage, R3a docs, in the same step, R3a effect on the tools, R3a not in this step, R3a: `Spec`, its value types and its checks, R3a verification (the owner runs them)

### Community 121 - "Seq"
Cohesion: 0.08
Nodes (83): Tests, N48. Does `QuadletDir` stay in `podman`, podman, podman_test.go, client_test.go, secret_test.go, labels_test.go, idmap_test.go, unshare_test.go, New(), asError(), assertArgvs(), assertRefused(), badNames() (+75 more)

### Community 123 - "Part 1: package `containerart/writer`"
Cohesion: 0.09
Nodes (38): Environment(), Escape(), TestEnvironmentIsAlwaysQuoted(), TestEscapeWritesControlsAsCEscapes(), TestQuadletEscape(), TestSecretLine(), TestSystemdEnvEscapes(), checkDescription() (+30 more)

### Community 124 - "7. Coverage of what A and B write today"
Cohesion: 0.33
Nodes (6): 7.1 A, compose (internal/dockergen/dockergen.go), 7.2 A, quadlet (internal/podmangen/podmangen.go), 7.4 B, compose (internal/render/render.go), 7.5 B, quadlet (internal/render/render.go), 7.7 Lines no field covers, 7. Coverage of what A and B write today

### Community 125 - "19. One shape for the platform sections of the env file"
Cohesion: 0.33
Nodes (6): 19. One shape for the platform sections of the env file, Decided, Goal, Scope, Today, Undecided

### Community 126 - "containerart/kubernetes"
Cohesion: 0.16
Nodes (15): TestDeploymentGolden(), readGolden(), boolInt(), TestKindGoldens(), TestRenderGolden(), TestObjectLimit(), okTemplate(), TestPod() (+7 more)

### Community 127 - "3. One step order for deploy and remove on every platform"
Cohesion: 0.33
Nodes (6): 3. One step order for deploy and remove on every platform, Decided, Goal, Scope, Today, Undecided

### Community 128 - "7. One atomic write for files a tool installs"
Cohesion: 0.33
Nodes (6): 7. One atomic write for files a tool installs, Decided, Goal, Scope, Today, Undecided

### Community 129 - "Echo"
Cohesion: 0.09
Nodes (28): 1. What this is, 2. State at export, 4. Decisions already taken, 5.1 Same in both (the contract), 5.2 Different by policy, 5.3 Runner seams (why nothing is shared yet), 5. Exact similarities and differences, 6.1 Repo A, solmq-conn-util (+20 more)

### Community 130 - "Quote"
Cohesion: 0.15
Nodes (29): Secret, Escape(), FlowList(), Quote(), ServiceSecrets(), goldenSecrets(), TestComposeQuoteEscapes(), TestEscape() (+21 more)

### Community 131 - "body.md"
Cohesion: 0.40
Nodes (4): Contract, Decisions, Divergences, Inherent differences

### Community 132 - "Appendix A: research notes (licensing and shared module)"
Cohesion: 0.15
Nodes (11): A.1 Facts that shape the answer, A.2 Enforcement options, weakest to strongest, A.3 Key format and verification (options 1 and 2), A.4 Where the key comes from, A.5 Where the gate plugs in, A.6 Shared module, A.7.1 Runtime layer: docker, podman, kubectl, A.7 Code the two repos could share (synergy) (+3 more)

### Community 133 - "posture_test.go"
Cohesion: 0.12
Nodes (38): TestWideningKeysAreDenied(), checkExtras(), flatten(), internal/posture, posture_test.go, composeEntries(), ComposeExtra(), ComposeExtraKeys(), kubernetesContainerEntries() (+30 more)

### Community 134 - "Shared by all three renderers"
Cohesion: 0.14
Nodes (14): S10. Check at load as well as at render, S11. How `generate` writes its output file, S12. What a host name may contain, S13. What a time zone may contain, S2. Which settings get their own field, S3. A stated root user against a forgotten one, S4. The `solution` and `developed-by` labels, S5. Quotes on keys that are data (+6 more)

### Community 135 - "Decisions on the 2026-11-11 critical review"
Cohesion: 0.17
Nodes (12): Checks the owner runs, Decided 2026-11-15, Decisions on the 2026-11-11 critical review, Decisions on the plan review, Labels (gdu 1, 16, 18), Other items, Readings the owner confirmed (2026-11-15), Releases (+4 more)

### Community 136 - "developer.md"
Cohesion: 0.33
Nodes (4): Consuming go-deploy-utility, Develop against a local checkout, Pin an exact version, Release and merge order

### Community 137 - "IsControl"
Cohesion: 0.48
Nodes (7): IsInvisible(), N11. One exported check for a plain value (`execguard` charset check), N12. Where the character rules live, No decision needed, TestCharsetReexport(), IsControl(), IsInvisible()

### Community 138 - "5. The writer"
Cohesion: 0.33
Nodes (6): 5.1 YAML sinks (compose, Kubernetes), 5.2 Quadlet lines (Q3, Q4), 5.3 Compose order (C1), 5.4 Kubernetes order, 5.5 Errors (S8), 5. The writer

### Community 139 - "10. One deploy digest for podman units"
Cohesion: 0.20
Nodes (11): ComposeDigest(), The digest label, No decision needed, Q11. `WantedBy` follows rootful or rootless, Settled by the rulings, 10. One deploy digest for podman units, Decided, Goal (+3 more)

### Community 140 - "15. Dev scripts build the pinned module unless asked for the checkout"
Cohesion: 0.33
Nodes (6): 15. Dev scripts build the pinned module unless asked for the checkout, Decided, Goal, Scope, Today, Undecided

### Community 141 - "17. A readiness wait for OnDelete StatefulSets"
Cohesion: 0.33
Nodes (6): 17. A readiness wait for OnDelete StatefulSets, Decided, Goal, Scope, Today, Undecided

### Community 142 - "3. Alternatives"
Cohesion: 0.25
Nodes (8): 3.1 Keep today's script (baseline), 3.2 One-shot init service decoding into a tmpfs-backed named volume, 3.3 PEM instead of PKCS12, 3.4 `secrets:` with `file:` from an in-memory host location, 3.5 Newer Docker Compose features that carry binary, 3.6 Letting Spring decode base64 itself, 3.7 Variants of the baseline (mine), 3. Alternatives

### Community 143 - "Tests"
Cohesion: 0.33
Nodes (6): Coverage, Running, Summary, Tests, regularFile(), TestHelperProcess()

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
Cohesion: 0.35
Nodes (8): CR-0013 [nit] [new] CheckDocs passes when Exclude removes every selected doc, Assert(), AssertDocs(), Check(), CheckDocs(), describe(), noDocsError, Options

### Community 149 - "5. One diff helper for golden tests"
Cohesion: 0.33
Nodes (6): 5. One diff helper for golden tests, Decided, Goal, Scope, Today, Undecided

### Community 150 - "Client"
Cohesion: 0.12
Nodes (27): State, docs, smoke, least privilege, Order of parts and why, Packages and imports (review item 5, for the clients), T4: `podman.Client`, T4 settled at its go-ahead (2026-12-07), T4: `podman.Client` (not yet run), TestStateOnce() (+19 more)

### Community 152 - "E25. The list of inherent differences"
Cohesion: 0.67
Nodes (3): E25. The list of inherent differences, No decision needed, Settled by the rulings

### Community 153 - "ValidKubeRestart"
Cohesion: 0.60
Nodes (5): kubeKinds(), kubeRestartWords(), TestValidKubeRestart(), TestValidKubeRestartEmptyPerKind(), ValidKubeRestart()

### Community 154 - "Plan R2: the writer, the posture package and the R1 follow-ups"
Cohesion: 0.40
Nodes (5): Coverage, Not in this step, Plan R2: the writer, the posture package and the R1 follow-ups, Verification (the owner runs them), Why this step second

### Community 155 - "K18. Kinds and fields nobody uses yet"
Cohesion: 0.67
Nodes (3): K18. Kinds and fields nobody uses yet, No decision needed, Settled by the rulings

## Knowledge Gaps
- **3 isolated node(s):** `NO_COLOR`, `github.com/hafio/go-deploy-utility`, `github.com/hafio/go-deploy-utility/docs/review`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 612 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **10 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Package layout and build order` connect `Package layout and build order` to `Echo`, `Quote`, `R4 tests`, `runner_test.go`, `posture_test.go`, `prompter_test.go`, `EscapePercent`, `IsControl`, `10. One deploy digest for podman units`, `go_pkg_fmt`, `Str`, `Rules`, `execguard_test.go`, `artifacttest.go`, `6.3 Inventory`, `Client`, `ValidKubeRestart`, `watch_test.go`, `quadlet/unit_test.go`, `containercli.go`, `core_test.go`, `docInfo`, `Exported names`, `R3a tests`, `T1 settled at its go-ahead (2026-12-06)`, `No decision needed`, `3. The description (Go sketch)`, `TestAssertPassesQuietly`, `Quote`, `Manifest`, `Check`, `Spec`, `Cmd`, `fail`, `Tests by package`, `Notice`, `R3b tests`, `rootless.go`, `Result`, `runner, setup_test.go, result_test.go, error_test.go, print_test.go`, `Cmd`, `Prompter`, `nsgate.go`, `runner/runnertest, runnertest_test.go`, `Seq`, `Part 1: package `containerart/writer``?**
  _High betweenness centrality (0.123) - this node is a cross-community bridge._
- **Are the 206 inferred relationships involving `Package layout and build order` (e.g. with `CheckValue()` and `IsSpace()`) actually correct?**
  _`Package layout and build order` has 206 INFERRED edges - model-reasoned connections that need verification._
- **What connects `NO_COLOR`, `github.com/hafio/go-deploy-utility`, `github.com/hafio/go-deploy-utility/docs/review` to the rest of the system?**
  _3 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `FieldError` be split into smaller, more focused modules?**
  _Cohesion score 0.11229946524064172 - nodes in this community are weakly interconnected._
- **Why does `Runner` connect `Cmd` to `Echo`, `runner_test.go`, `Appendix A: research notes (licensing and shared module)`, `Decisions on the 2026-11-11 critical review`, `EscapePercent`, `go_pkg_fmt`, `Rules`, `execguard_test.go`, `To do`, `noticetest.go`, `go_pkg_errors`, `Package layout and build order`, `containercli.go`, `systemd, systemd_test.go, client_test.go, state_test.go, show_test.go, linger_test.go, grammar_test.go`, `T1 settled at its go-ahead (2026-12-06)`, `No decision needed`, `kubernetes/fixtures_test.go`, `core.go`, `rootless.go`, `Result`, `Cmd`, `Prompter`, `nsgate.go`, `runner/runnertest, runnertest_test.go`, `Seq`?**
  _High betweenness centrality (0.100) - this node is a cross-community bridge._
- **Are the 153 inferred relationships involving `6.3 Inventory` (e.g. with `.Entries()` and `.Expand()`) actually correct?**
  _`6.3 Inventory` has 153 INFERRED edges - model-reasoned connections that need verification._
- **Should `runner_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.11557539682539683 - nodes in this community are weakly interconnected._