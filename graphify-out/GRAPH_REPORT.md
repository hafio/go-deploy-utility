# Graph Report - go-deploy-utility  (2026-12-06)

## Corpus Check
- 170 files · ~499,622 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 29 file(s) not represented in the graph (top: .golden 26, (none) 3)

## Summary
- 2713 nodes · 10629 edges · 131 communities (123 shown, 8 thin omitted)
- Extraction: 66% EXTRACTED · 34% INFERRED · 0% AMBIGUOUS · INFERRED: 3632 edges (avg confidence: 0.92)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `8275bd4b`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- dev.sh
- 3. The description (Go sketch)
- runner_test.go
- quadlet/fixtures_test.go
- dev.ps1
- noticetest_test.go
- prompter_test.go
- abbrev_test.go
- To do
- handoff/README.md
- github.com/hafio/go-deploy-utility
- exitcode_test.go
- Str
- Runner
- execguard_test.go
- 4. One table per field
- artifacttest.go
- nsgate_test.go
- 3. Renderers
- R3b tests
- 6.3 Inventory
- consuming.md
- Package layout and build order
- watch_test.go
- Plan review findings, 2026-11-13
- No decision needed
- dev-all.sh
- quadlet/unit_test.go
- deployManifest
- containercli.go
- dev-all.ps1
- posture_test.go
- docInfo
- Exported names
- R3a tests
- systemd.go
- quadlet/extras_test.go
- rbac.go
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
- Part 1: package `containerart/writer`
- Shared deployment API (design note)
- github.com/hafio/go-deploy-utility/docs/review
- 3. The description (Go sketch)
- 2.2 containercli.Client (docker, podman, nerdctl engines and compose)
- 2. One table per secret type
- FieldError
- The compose file
- The quadlet unit
- Shared by all three renderers
- 1. Tool A: solmq-conn-util
- Tests by package
- fixtureRefs
- 8.1 Settled since the first draft
- 2.3 podman.Client
- 2.4 systemd.Client
- node
- 1. Exported surface
- .Render
- rootless.go
- Docker delivery of tool-created TLS stores: is the script still the right way
- One catalogue (consolidation draft, 2026-11-17)
- 3.2 quadlet
- Smoke checks
- 2. Per client (conventions, then each client)
- Plan R1: the workload package and its core checks
- os.File
- Tests by package
- Prompter
- cleanParts
- .Render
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
- containerart/kubernetes
- render
- runnertest_test.go
- R3a: `Spec`, its value types and its checks
- go-deploy-utility
- secretSource
- 7. Coverage of what A and B write today
- 19. One shape for the platform sections of the env file
- 3. One step order for deploy and remove on every platform
- 7. One atomic write for files a tool installs
- nsgate.go
- 3. Alternatives
- E25. The list of inherent differences

## God Nodes (most connected - your core abstractions)
1. `Package layout and build order` - 187 edges
2. `6.3 Inventory` - 154 edges
3. `No decision needed` - 118 edges
4. `Exported names` - 83 edges
5. `FieldError` - 78 edges
6. `R5 tests` - 76 edges
7. `Cmd` - 68 edges
8. `Str()` - 64 edges
9. `KV()` - 62 edges
10. `Plan R5: the Kubernetes renderer` - 58 edges

## Surprising Connections (you probably didn't know these)
- `Why this step fourth` --references--> `Spec`  [INFERRED]
  docs/design/2026-12-05-plan-r4-quadlet.md → containerart/workload/spec.go
- `R3b not in this step` --references--> `Ulimit`  [INFERRED]
  docs/design/2026-11-28-plan-r3-spec-compose.md → containerart/workload/limits.go
- `6. Release and tests` --references--> `Fake`  [INFERRED]
  docs/design/2026-11-15-shared-deploy-api.md → runner/runnertest/runnertest.go
- `Not in this step` --references--> `Mount`  [INFERRED]
  docs/design/2026-11-27-plan-r2-writer.md → containercli/inspect/inspect.go
- `3.3 Rules for an executor` --references--> `Echo`  [INFERRED]
  docs/design/2026-11-15-shared-deploy-api.md → runner/echo.go

## Import Cycles
- 2-file cycle: `containerart/artifacttest/artifacttest_test.go -> containerart/compose/file_test.go -> containerart/artifacttest/artifacttest_test.go`
- 2-file cycle: `containerart/compose/compose.go -> internal/posture/posture_test.go -> containerart/compose/compose.go`
- 2-file cycle: `containerart/compose/file.go -> internal/posture/posture_test.go -> containerart/compose/file.go`
- 2-file cycle: `containerart/compose/file_test.go -> containerart/compose/fixtures_test.go -> containerart/compose/file_test.go`
- 2-file cycle: `containerart/compose/file_test.go -> internal/posture/posture_test.go -> containerart/compose/file_test.go`
- 2-file cycle: `containerart/quadlet/digest_test.go -> containerart/quadlet/fixtures_test.go -> containerart/quadlet/digest_test.go`
- 2-file cycle: `containerart/quadlet/digest_test.go -> containerart/quadlet/extras_test.go -> containerart/quadlet/digest_test.go`
- 2-file cycle: `containerart/quadlet/digest_test.go -> containerart/quadlet/unit_test.go -> containerart/quadlet/digest_test.go`
- 2-file cycle: `containerart/quadlet/quadlet.go -> internal/posture/posture_test.go -> containerart/quadlet/quadlet.go`
- 2-file cycle: `containerart/kubernetes/deployment_test.go -> containerart/kubernetes/pod_test.go -> containerart/kubernetes/deployment_test.go`
- 2-file cycle: `containerart/kubernetes/deployment_test.go -> containerart/kubernetes/statefulset_test.go -> containerart/kubernetes/deployment_test.go`
- 2-file cycle: `containerart/kubernetes/deployment_test.go -> containerart/kubernetes/fixtures_test.go -> containerart/kubernetes/deployment_test.go`
- 2-file cycle: `containerart/kubernetes/deployment_test.go -> containerart/kubernetes/jobs_test.go -> containerart/kubernetes/deployment_test.go`
- 2-file cycle: `containerart/kubernetes/deployment_test.go -> containerart/kubernetes/manifest_test.go -> containerart/kubernetes/deployment_test.go`
- 2-file cycle: `containerart/kubernetes/deployment_test.go -> containerart/kubernetes/workloads_test.go -> containerart/kubernetes/deployment_test.go`
- 2-file cycle: `containerart/kubernetes/meta_test.go -> containerart/kubernetes/objects_list_test.go -> containerart/kubernetes/meta_test.go`
- 2-file cycle: `containerart/kubernetes/meta_test.go -> containerart/kubernetes/objects_test.go -> containerart/kubernetes/meta_test.go`
- 2-file cycle: `containerart/kubernetes/meta_test.go -> containerart/kubernetes/refs_test.go -> containerart/kubernetes/meta_test.go`
- 2-file cycle: `containerart/kubernetes/meta_test.go -> containerart/kubernetes/secret_test.go -> containerart/kubernetes/meta_test.go`
- 2-file cycle: `containerart/kubernetes/cross_test.go -> containerart/kubernetes/pod_test.go -> containerart/kubernetes/cross_test.go`

## Communities (131 total, 8 thin omitted)

### Community 0 - "dev.sh"
Cohesion: 0.19
Nodes (19): c(), expand(), finish(), log_begin(), NO_COLOR, run(), dev.sh script, die() (+11 more)

### Community 1 - "3. The description (Go sketch)"
Cohesion: 0.13
Nodes (29): validAPIVersion(), selectorProblems(), checkSchedule(), scheduleMacros(), flatten(), prefixed(), annotationProblems(), fail() (+21 more)

### Community 2 - "runner_test.go"
Cohesion: 0.11
Nodes (61): N2. The three capture helpers `Combined`, `Split`, `Output`, runner, runner_test.go, Runner seams, Combined(), Output(), Split(), attachFiles(), captureStdout() (+53 more)

### Community 3 - "quadlet/fixtures_test.go"
Cohesion: 0.16
Nodes (18): brokerIdentity(), brokerImage(), brokerMount(), brokerSecrets(), brokerUlimits(), connectorIdentity(), connectorImage(), fixtureAFull() (+10 more)

### Community 4 - "dev.ps1"
Cohesion: 0.22
Nodes (12): Get-Log(), Get-Now(), Invoke-Logged(), Task-build(), Task-cov(), Task-graphify(), Task-scan(), Task-test() (+4 more)

### Community 5 - "noticetest_test.go"
Cohesion: 0.06
Nodes (71): 2. State at export, 3. House rules that bind the next session, 4. Decisions already taken, 5.1 Same in both (the contract), 5.2 Different by policy, 5. Exact similarities and differences, 6.1 Repo A, solmq-conn-util, 6.3 Not scanned or not verified (+63 more)

### Community 6 - "prompter_test.go"
Cohesion: 0.17
Nodes (20): TestLineReusesBufferedReader(), TestPromptYes(), TestPromptYesNo(), IsNotTerminal(), New(), TestAskNonTerminalNeverWrites(), TestAskUnansweredIsNotAnError(), TestGateCustomNoPromptFlagAndDoing() (+12 more)

### Community 7 - "abbrev_test.go"
Cohesion: 0.24
Nodes (20): checkShort(), New(), mustPanic(), sample(), TestAccessorsReturnCopies(), TestDigitsAreAllowed(), TestEntriesCloneKeepsNilShort(), TestExpandResolvesBothSpellings() (+12 more)

### Community 8 - "To do"
Cohesion: 0.05
Nodes (47): EscapePercent(), ComposeDigest(), 1. Facts this review settled, 2.1 Across the three plans, 2.3 gdu 10, deploy digest, 2.5 gdu 6, 7, 9, 11 to 14, 17, 2.6 Dev scripts and init-devops, 2.7 A's file (+39 more)

### Community 12 - "exitcode_test.go"
Cohesion: 0.06
Nodes (52): A.1 Facts that shape the answer, A.2 Enforcement options, weakest to strongest, A.3 Key format and verification (options 1 and 2), A.4 Where the key comes from, A.5 Where the gate plugs in, A.6 Shared module, A.7 Code the two repos could share (synergy), A.8 Shared module: layout and GitHub mechanics (+44 more)

### Community 13 - "Str"
Cohesion: 0.14
Nodes (42): block(), TestBlockComposeMarkers(), TestBlockEmptyLinesCarryNoIndent(), TestBlockIndentIndicator(), TestBlockKubernetesNoKeep(), TestBlockRefusals(), TestBlockRefusalsMatchCheckInlineText(), expectRefusal() (+34 more)

### Community 14 - "Runner"
Cohesion: 0.09
Nodes (25): Options, 1. What this is, 5.3 Runner seams (why nothing is shared yet), 6.2 Repo B, solace-util, A.7.1 Runtime layer: docker, podman, kubectl, Stage 1: B runner seam, minimum for stdin plus env, N17. Keeping the tool alive on Ctrl-C while a shell is attached, N72. Test helpers beyond `Fake` (+17 more)

### Community 16 - "execguard_test.go"
Cohesion: 0.15
Nodes (43): N13. `IsControl` and U+0085 (NEL), execguard, execguard_test.go, Approvals, Approve(), base(), Check(), checkBinary(), checkFlagShape() (+35 more)

### Community 17 - "4. One table per field"
Cohesion: 0.11
Nodes (18): nfsServer(), ValidHostName(), 4. One table per field, compose.File.Project, Entrypoint and command (not fields, P4), quadlet.Unit.Description, Rootful, Spec.Env, Spec.HostName (+10 more)

### Community 18 - "artifacttest.go"
Cohesion: 0.14
Nodes (32): unitLine, CheckAbsent(), checkComposeSecret(), CheckQuadletKeys(), CheckQuadletPosture(), CheckSecretTargets(), composeSecretItems(), HostNetwork() (+24 more)

### Community 19 - "nsgate_test.go"
Cohesion: 0.40
Nodes (14): kube/nsgate, nsgate_test.go, listing(), obj(), occupants(), TestDeleteProbe(), TestListArgv(), TestOccupantsCountsForeignObjects(), TestOccupantsDiscountsClusterDefaults() (+6 more)

### Community 20 - "3. Renderers"
Cohesion: 0.12
Nodes (16): 3.1 compose, 3.3 kubernetes, 3. Renderers, compose: census notes, compose: differences, compose: extras, compose: model, compose: owner questions (+8 more)

### Community 21 - "R3b tests"
Cohesion: 0.10
Nodes (53): File, golden, CheckComposePosture(), TestExtrasAEntrypointCommandTmpfs(), TestExtrasAllowed(), TestExtrasDenied(), TestExtrasDuplicateKey(), TestExtrasEmptyAndBadNodes() (+45 more)

### Community 22 - "6.3 Inventory"
Cohesion: 0.11
Nodes (41): 3.4 Catalogue, 2.4 gdu 2, 3, 4, N60. Where `MissingNamespace` goes, kube, kube_test.go, 12. A bound on every delete, Decided, Goal, Scope (+33 more)

### Community 23 - "consuming.md"
Cohesion: 0.16
Nodes (11): Consuming go-deploy-utility, Develop against a local checkout, Pin an exact version, Release and merge order, Adding a package, Dev tasks, Developer guide, Coverage (+3 more)

### Community 24 - "Package layout and build order"
Cohesion: 0.13
Nodes (64): CheckKubernetesOwnership(), CheckKubernetesPosture(), KubernetesWidening(), typedKinds(), CheckContainerPath(), ValidDataKey(), ValidKubeCPU(), Join() (+56 more)

### Community 25 - "watch_test.go"
Cohesion: 0.06
Nodes (57): build, cicd, conventions, correctness, CR-0001 [minor] [new] Exported API with no consumer in either tool, CR-0002 [minor] [new] execguard accepts a flag value that makes the allowed binary run a file beside the env file, CR-0003 [major] [new] Namespace gate lists only all, PVCs, Secrets and ConfigMaps, so a namespace holding other kinds is offered for deletion, CR-0007 [nit] [new] cmd, stdin, shQuote and Upload are duplicated across the builder packages (+49 more)

### Community 26 - "Plan review findings, 2026-11-13"
Cohesion: 0.06
Nodes (31): Answers, Answers, Answers, Answers, Answers, Answers, Answers, Dev scripts, CI and init-devops; gdu 15 (+23 more)

### Community 27 - "No decision needed"
Cohesion: 0.09
Nodes (22): Entry, Set, countingReader, Remove(), CR-0023 [nit] [new] Builders in one package disagree on whether an empty name is refused, 2.2 Labels: gdu 1, 16, 18, N15. `envref.ValidName`, N42. `CheckIDMap`: typed error, and both maps in one call (+14 more)

### Community 28 - "dev-all.sh"
Cohesion: 0.41
Nodes (12): is_tag(), known(), name(), notice(), notice_end(), pin(), required(), resolve() (+4 more)

### Community 29 - "quadlet/unit_test.go"
Cohesion: 0.24
Nodes (23): TestExtrasPosition(), fixtureLeanRootful(), refuse(), rep(), sectionKeys(), TestFileMode(), TestRenderCollectsEveryProblem(), TestRenderDescription() (+15 more)

### Community 30 - "deployManifest"
Cohesion: 0.13
Nodes (36): configured(), TestCrossDocumentConfigMap(), TestCrossDocumentIdentity(), TestWorkloadPodLabelsInMetadata(), initSpec(), inOrder(), TestDeploymentCollectsEveryProblem(), TestDeploymentErrorPrefix() (+28 more)

### Community 31 - "containercli.go"
Cohesion: 0.09
Nodes (46): ByImage(), composeCmd(), ComposeDown(), ComposeUp(), EngineHint(), Exec(), HasName(), Info() (+38 more)

### Community 32 - "dev-all.ps1"
Cohesion: 0.38
Nodes (9): Get-Name(), Get-NoticeEnd(), Get-Required(), Invoke-Pin(), Invoke-Resolve(), Die(), Sync-Parity(), Show-Notice() (+1 more)

### Community 33 - "posture_test.go"
Cohesion: 0.14
Nodes (32): `internal/posture` and `artifacttest` edits, internal/posture, posture_test.go, composeEntries(), kubernetesContainerEntries(), KubernetesContainerExtra(), KubernetesContainerExtraKeys(), kubernetesExtra(), kubernetesPodEntries() (+24 more)

### Community 34 - "docInfo"
Cohesion: 0.12
Nodes (16): identProblems(), validKind(), controller(), replicaProblems(), runProblems(), typed(), pathed(), configData() (+8 more)

### Community 35 - "Exported names"
Cohesion: 0.04
Nodes (46): TestValidName(), ValidName(), Printable(), Spec.Name, Exported names, Group: confirm, abbrev, watch and platform words, Group: containercli, inspect, the compose and quadlet helpers and artifacttest, Group: kube, nsgate and rbac (+38 more)

### Community 36 - "R3a tests"
Cohesion: 0.08
Nodes (52): configsAt(), mountsAt(), secretsAt(), TestCheckContainerPath(), TestCheckTargets(), TestCheckTargetsNoPathEchoed(), TestConfigCheck(), TestMountCheck() (+44 more)

### Community 37 - "systemd.go"
Cohesion: 0.14
Nodes (29): 10. Rulings after the surface review, 7. Open points, Rules for shared code, 2. Rulings needed, in order, 4. Defects found on the way, N46. Typed unit state for `Active` and `Stopped`, systemd, systemd_test.go, ParseNamespace() (+21 more)

### Community 38 - "quadlet/extras_test.go"
Cohesion: 0.26
Nodes (12): TestExtrasAllowed(), TestExtrasDenied(), TestExtrasKeyGrammar(), TestExtrasTmpfsAndRepeats(), TestExtrasValueGrammar(), withExtras(), checkExtras(), flatten() (+4 more)

### Community 39 - "rbac.go"
Cohesion: 0.17
Nodes (18): N51. The delete check asks about one namespace, not all of them, kube/rbac, rbac_test.go, DeleteProbe(), Answer(), CanI(), Check(), ClusterScoped(), Probe (+10 more)

### Community 40 - "3. The description (Go sketch)"
Cohesion: 0.09
Nodes (49): kubeQuantity(), kubeSuffixes(), limitValue(), sizeCheck(), ValidCPUSet(), ValidMemory(), ValidShmSize(), configKey() (+41 more)

### Community 41 - "Tests by package"
Cohesion: 0.36
Nodes (13): envref, envref_test.go, env(), ref(), TestCheckBothSet(), TestCheckInvalidName(), TestCheckReferenceForm(), TestMessagesNeverCarryTheValue(), TestRefWiringErrors() (+5 more)

### Community 42 - "R5 tests"
Cohesion: 0.14
Nodes (43): rawDoc(), TestCustomBody(), TestCustomGrammar(), TestCustomRefusesTypedKinds(), TestRawInRender(), TestRawText(), typedKindNames(), widget() (+35 more)

### Community 43 - "TestAssertPassesQuietly"
Cohesion: 0.24
Nodes (18): recorder, AssertAbsent(), AssertComposePosture(), AssertKubernetesOwnership(), AssertKubernetesPosture(), AssertQuadletKeys(), AssertQuadletPosture(), AssertSecretTargets() (+10 more)

### Community 44 - "Env-file keys"
Cohesion: 0.08
Nodes (25): E10. B's operator pull Secret when the broker's is "existing", E11. B's admin password together with "existing", E12. Memory and CPU: one key name, two unit grammars, E13. Placement keys on Kubernetes, E14. Spread and B's always-on anti-affinity, E15. The Service block on Kubernetes, E16. A gains `docker.compose`; command keys take a list, E17. Which programs `docker.command` and `docker.compose` may name (+17 more)

### Community 45 - "Quote"
Cohesion: 0.23
Nodes (8): Quote(), TestQuote(), blockProblem(), dataKeyProblem(), dotted(), keywordKeyProblem(), validVarName(), emitter

### Community 46 - "kubernetes/fixtures_test.go"
Cohesion: 0.29
Nodes (7): kubeDoc, kubeDocs(), kubeScalar(), parseKubeDoc(), dockerAuth, targetRef, Error

### Community 47 - "Manifest"
Cohesion: 0.17
Nodes (33): aConfigs(), brokerIdentity(), deploymentGoldens(), fixtureADeployment(), fixtureAImageUser(), fixtureASecrets(), fixtureAStorage(), fixtureBarePod() (+25 more)

### Community 48 - "11. Resolve and pin the kube context"
Cohesion: 0.33
Nodes (6): 11. Resolve and pin the kube context, Decided, Goal, Scope, Today, Undecided

### Community 49 - "testing.T"
Cohesion: 0.11
Nodes (39): sinkSize(), TestParseLimitRefuses(), TestUlimitCheck(), TestUlimitNames(), TestValidCPUSet(), TestValidKubeCPU(), TestValidMemory(), TestValidMemoryAndShmSize() (+31 more)

### Community 50 - "14. One check for the log tail count"
Cohesion: 0.33
Nodes (6): 14. One check for the log tail count, Decided, Goal, Scope, Today, Undecided

### Community 51 - "Check"
Cohesion: 0.07
Nodes (46): Conventions, go-deploy-utility, Process, Checks the owner runs, Decided 2026-11-15, Decisions on the 2026-11-11 critical review, Decisions on the findings, Decisions on the plan review (+38 more)

### Community 52 - "KV"
Cohesion: 0.14
Nodes (34): topNodes(), antiAffinity(), brokerSpec(), jobEntries(), noBody(), writeWord(), metaEntry(), nameEntries() (+26 more)

### Community 53 - "18. Kubernetes objects a config no longer names are removed"
Cohesion: 0.33
Nodes (6): 18. Kubernetes objects a config no longer names are removed, Decided, Goal, Scope, Today, Undecided

### Community 54 - "Surface review findings, 2026-11-15"
Cohesion: 0.18
Nodes (11): 4.1 Alignment, 4.2 Owner questions, 4.3 Notes, 4.4 Verifier, 4. Env keys (gdu 19), 5. Critic, Contradictions, Gaps (+3 more)

### Community 55 - "okCronJob"
Cohesion: 0.36
Nodes (11): jobTemplate(), okCronJob(), okJob(), TestCronJobConcurrency(), TestCronJobSchedule(), TestCronJobShape(), TestJobLiveness(), TestJobName() (+3 more)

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

### Community 63 - "Part 1: package `containerart/writer`"
Cohesion: 0.05
Nodes (70): Secret, Escape(), FlowList(), Quote(), ServiceSecrets(), goldenSecrets(), TestComposeQuoteEscapes(), TestEscape() (+62 more)

### Community 64 - "Shared deployment API (design note)"
Cohesion: 0.12
Nodes (17): 1. Direction, 2. What each tool repeats today, 3.1 One client per command family, 3.2 Output and results, 3.3 Rules for an executor, 3.5 What stays in each tool, 3.6 Example, 3. Shape (+9 more)

### Community 66 - "3. The description (Go sketch)"
Cohesion: 0.09
Nodes (31): CheckTargets(), targetProblems(), under(), ReservedLabelPrefixes(), CheckComposeVar(), ValidTimezone(), health(), 3. The description (Go sketch) (+23 more)

### Community 67 - "2.2 containercli.Client (docker, podman, nerdctl engines and compose)"
Cohesion: 0.12
Nodes (16): 2.2 containercli.Client (docker, podman, nerdctl engines and compose), ComposeDown, ComposeUp, ComposeVersion (new, ruling 6), CopyTo, CopyFrom (new, ruling 6), Exec, ExecOutput, Attach (ruling 5), Info, Inspect (+8 more)

### Community 68 - "2. One table per secret type"
Cohesion: 0.14
Nodes (14): 1. Purpose and the proposed rule, 2.1 Kubernetes credentials (A connection credentials; B admin, monitor, psk), 2.2 Kubernetes image pull (broker or connector namespace), 2.3 B operator `regcred` (A has no operator), 2.4 TLS (A stores Secret and per-store existing Secrets; B server TLS), 2.5 B additional users, 2.6 Docker compose secrets (both), 2.7 Podman secrets (both) (+6 more)

### Community 69 - "FieldError"
Cohesion: 0.08
Nodes (33): ParseSeconds(), seconds(), TestParseSeconds(), ParseImage(), validDigest(), validRegistry(), validRepository(), validTag() (+25 more)

### Community 70 - "The compose file"
Cohesion: 0.14
Nodes (14): C10. Inline text that does not end in exactly one newline, C11. One service per file, C12. Named volumes and other networks, C1. One order of keys in the file, C2. B's word "bridge" would move every deploy to docker's shared bridge, C3. Read-only root and how compose hands over secrets, C4. Does the project network carry labels, C5. A secret or config target must not sit under a mount (+6 more)

### Community 71 - "The quadlet unit"
Cohesion: 0.13
Nodes (15): No decision needed, Q10. First line of the unit, Q11. `WantedBy` follows rootful or rootless, Q1. How B gets its `[Service]` limit lines, Q2. The compare of the installed unit stays beside the digest label, Q3. Line order inside the unit, Q4. Which lines are written quoted, and what is escaped where, Q5. File mode of the installed unit: 0600 or 0644 (+7 more)

### Community 72 - "Shared by all three renderers"
Cohesion: 0.14
Nodes (14): S10. Check at load as well as at render, S11. How `generate` writes its output file, S12. What a host name may contain, S13. What a time zone may contain, S2. Which settings get their own field, S3. A stated root user against a forgotten one, S4. The `solution` and `developed-by` labels, S5. Quotes on keys that are data (+6 more)

### Community 73 - "1. Tool A: solmq-conn-util"
Cohesion: 0.13
Nodes (14): 1. Tool A: solmq-conn-util, 2. Tool B: solace-util, 3. Moves, 4. The owner's answers (2026-11-18), 5. Still open, A: docker, A: image, A: kubernetes (+6 more)

### Community 74 - "Tests by package"
Cohesion: 0.19
Nodes (18): Decode(), TestContainersArgv(), TestDecodeDocker(), TestDecodeHealthSpellings(), TestDecodeNeverReadsEnv(), TestDecodePartial(), TestDecodePodman(), TestDecodePodmanTopLevelSecrets() (+10 more)

### Community 75 - "fixtureRefs"
Cohesion: 0.16
Nodes (20): marker(), topLevel(), fixtureBOperator(), fixtureRefs(), lines(), rawCRD(), rawDeployment(), rawNamespace() (+12 more)

### Community 76 - "8.1 Settled since the first draft"
Cohesion: 0.09
Nodes (37): quadletKeySince(), limitValue(), mountLine(), checkObjectName(), checkTarget(), quadletTarget(), TestQuadletTargets(), CheckMountSource() (+29 more)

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
Cohesion: 0.11
Nodes (26): Setting, TestWideningKeysAreDenied(), checkExtras(), flatten(), labelsNode(), mountLine(), plainKey(), serviceNode() (+18 more)

### Community 83 - "rootless.go"
Cohesion: 0.10
Nodes (37): N41. The sub-id refusal: one function, and the range size, N43. The core-limit checks: common or solace-util's own, N44. Reading `/proc/self/limits` through a command or in Go, N47. A single call that resolves the whole podman scope, rootless, rootless_test.go, CheckCore(), CheckIDMap(), CheckLinger() (+29 more)

### Community 84 - "Docker delivery of tool-created TLS stores: is the script still the right way"
Cohesion: 0.15
Nodes (12): 1. Purpose, 2.1 Where the store comes from, 2.2 The docker mechanism, 2.3 Who reads the stores in this connector, 2.4 The other platforms, 2.5 Facts that matter for the comparison, 2. Today, 4. Side by side (+4 more)

### Community 85 - "One catalogue (consolidation draft, 2026-11-17)"
Cohesion: 0.29
Nodes (6): 1. Purpose, 3. The 13 gap operations (findings 2.2), 4. Methods neither tool needs today (findings 2.3), 5. Host facts (ruling 7), 6. Exported names that go private, move or change, One catalogue (consolidation draft, 2026-11-17)

### Community 86 - "3.2 quadlet"
Cohesion: 0.33
Nodes (6): 3.2 quadlet, quadlet: census notes, quadlet: differences, quadlet: extras, quadlet: model, quadlet: owner questions

### Community 87 - "Smoke checks"
Cohesion: 0.20
Nodes (10): Environment, R3: the compose renderer (not yet run), R4: the quadlet renderer (not yet run), R5: the Kubernetes renderer (not yet run), Runs, S7: redeploy asks before any write (not yet run), S8: the shared watch loop (not yet run), S9: kube, rbac and the namespace gate (not yet run) (+2 more)

### Community 88 - "2. Per client (conventions, then each client)"
Cohesion: 0.33
Nodes (6): 2.1.1 Method counts, 2.1 Set-up, writers, Run and Output (rulings 1 to 3), 2.6 kube/rbac and kube/nsgate, 2. Per client (conventions, then each client), nsgate.Read, rbac.Run

### Community 89 - "Plan R1: the workload package and its core checks"
Cohesion: 0.33
Nodes (6): Docs in the same step, Gates (the owner runs them), Package, Plan R1: the workload package and its core checks, Tests, Why this step first

### Community 90 - "os.File"
Cohesion: 0.13
Nodes (14): IsCharDevice(), StdinIsTerminal(), swapStdin(), TestIsCharDeviceDevNull(), TestIsCharDeviceReportsAPipe(), TestStdinIsTerminalFalseForPipeFileAndClosed(), N16. One home for the terminal facts, and the Windows console switch for attached sessions, watch, vt_windows_test.go (+6 more)

### Community 91 - "Tests by package"
Cohesion: 0.21
Nodes (18): N48. Does `QuadletDir` stay in `podman`, podman, podman_test.go, QuadletDir(), env(), homeAt(), TestCreateSecretEmptyValueIsNonNil(), TestCreateSecretLabelOrder(), TestCreateSecretReplaceIsOneCall() (+10 more)

### Community 92 - "Prompter"
Cohesion: 0.14
Nodes (20): Form, Line(), Yes(), YesNo(), NotTerminalError, Prompter, Unanswered(), Containers() (+12 more)

### Community 93 - "cleanParts"
Cohesion: 0.35
Nodes (10): podParts, checkContainers(), checkPod(), countLine(), indented(), indentOf(), pad(), cleanParts() (+2 more)

### Community 94 - ".Render"
Cohesion: 0.29
Nodes (5): brokerCR(), render(), TestObjectLimit(), TestObjects(), objects_list_test.go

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

### Community 117 - "containerart/kubernetes"
Cohesion: 0.18
Nodes (14): TestDeploymentGolden(), readGolden(), boolInt(), TestKindGoldens(), TestRenderGolden(), okStatefulSet(), TestStatefulSetClaimMountable(), TestStatefulSetName() (+6 more)

### Community 118 - "render"
Cohesion: 0.24
Nodes (13): hashWithout(), TestDigestDeterministic(), TestDigestIndependentOfKeyAndEnvVar(), TestDigestIsHashOfUnitWithoutDigestLine(), TestDigestMovesWithEveryInput(), TestDigestOfGolden(), TestDigestWithoutKey(), readGolden() (+5 more)

### Community 119 - "runnertest_test.go"
Cohesion: 0.26
Nodes (15): runner/runnertest, runnertest_test.go, Seq(), cmd(), files(), TestCallHasAndString(), TestFakeAttach(), TestFakeConcurrentUse(), TestFakeCopiesItsInputs() (+7 more)

### Community 120 - "R3a: `Spec`, its value types and its checks"
Cohesion: 0.33
Nodes (6): R3a coverage, R3a docs, in the same step, R3a effect on the tools, R3a not in this step, R3a: `Spec`, its value types and its checks, R3a verification (the owner runs them)

### Community 121 - "go-deploy-utility"
Cohesion: 0.33
Nodes (6): Development, go-deploy-utility, Licence, Packages, Status, Using it

### Community 123 - "secretSource"
Cohesion: 0.67
Nodes (3): secretItem, secretSource, secretVolume

### Community 124 - "7. Coverage of what A and B write today"
Cohesion: 0.33
Nodes (6): 7.1 A, compose (internal/dockergen/dockergen.go), 7.2 A, quadlet (internal/podmangen/podmangen.go), 7.4 B, compose (internal/render/render.go), 7.5 B, quadlet (internal/render/render.go), 7.7 Lines no field covers, 7. Coverage of what A and B write today

### Community 125 - "19. One shape for the platform sections of the env file"
Cohesion: 0.33
Nodes (6): 19. One shape for the platform sections of the env file, Decided, Goal, Scope, Today, Undecided

### Community 127 - "3. One step order for deploy and remove on every platform"
Cohesion: 0.33
Nodes (6): 3. One step order for deploy and remove on every platform, Decided, Goal, Scope, Today, Undecided

### Community 128 - "7. One atomic write for files a tool installs"
Cohesion: 0.33
Nodes (6): 7. One atomic write for files a tool installs, Decided, Goal, Scope, Today, Undecided

### Community 132 - "nsgate.go"
Cohesion: 0.11
Nodes (25): Adoption order, N49. How the namespace check lists what is in a namespace, N52. The module refuses to delete a protected namespace itself, N55. `Object` moves to `kube`, and `Occupants` takes and returns `Object`, N75. A drift-check helper for generated files, Settled by the rulings, 1. Ownership labels on every artifact, Decided (+17 more)

### Community 135 - "3. Alternatives"
Cohesion: 0.25
Nodes (8): 3.1 Keep today's script (baseline), 3.2 One-shot init service decoding into a tmpfs-backed named volume, 3.3 PEM instead of PKCS12, 3.4 `secrets:` with `file:` from an in-memory host location, 3.5 Newer Docker Compose features that carry binary, 3.6 Letting Spring decode base64 itself, 3.7 Variants of the baseline (mine), 3. Alternatives

### Community 137 - "E25. The list of inherent differences"
Cohesion: 0.67
Nodes (3): E25. The list of inherent differences, No decision needed, Settled by the rulings

## Knowledge Gaps
- **3 isolated node(s):** `NO_COLOR`, `github.com/hafio/go-deploy-utility`, `github.com/hafio/go-deploy-utility/docs/review`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 595 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **8 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Package layout and build order` connect `Package layout and build order` to `3. The description (Go sketch)`, `runner_test.go`, `quadlet/fixtures_test.go`, `nsgate.go`, `noticetest_test.go`, `To do`, `exitcode_test.go`, `Str`, `Runner`, `execguard_test.go`, `artifacttest.go`, `R3b tests`, `6.3 Inventory`, `consuming.md`, `watch_test.go`, `No decision needed`, `quadlet/unit_test.go`, `containercli.go`, `posture_test.go`, `docInfo`, `Exported names`, `R3a tests`, `systemd.go`, `rbac.go`, `3. The description (Go sketch)`, `TestAssertPassesQuietly`, `Quote`, `Manifest`, `Check`, `KV`, `Part 1: package `containerart/writer``, `3. The description (Go sketch)`, `Tests by package`, `8.1 Settled since the first draft`, `.Render`, `rootless.go`, `os.File`, `Tests by package`, `Prompter`, `.Render`?**
  _High betweenness centrality (0.150) - this node is a cross-community bridge._
- **Are the 186 inferred relationships involving `Package layout and build order` (e.g. with `File` and `.Render()`) actually correct?**
  _`Package layout and build order` has 186 INFERRED edges - model-reasoned connections that need verification._
- **What connects `NO_COLOR`, `github.com/hafio/go-deploy-utility`, `github.com/hafio/go-deploy-utility/docs/review` to the rest of the system?**
  _3 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `3. The description (Go sketch)` be split into smaller, more focused modules?**
  _Cohesion score 0.12773109243697478 - nodes in this community are weakly interconnected._
- **Why does `Runner` connect `Runner` to `Shared deployment API (design note)`, `runner_test.go`, `nsgate.go`, `systemd.go`, `noticetest_test.go`, `rbac.go`, `To do`, `exitcode_test.go`, `kubernetes/fixtures_test.go`, `Check`, `rootless.go`, `runnertest_test.go`, `Package layout and build order`, `watch_test.go`, `os.File`, `No decision needed`, `Prompter`, `containercli.go`?**
  _High betweenness centrality (0.116) - this node is a cross-community bridge._
- **Are the 153 inferred relationships involving `6.3 Inventory` (e.g. with `.Entries()` and `.Expand()`) actually correct?**
  _`6.3 Inventory` has 153 INFERRED edges - model-reasoned connections that need verification._
- **Should `runner_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.1125 - nodes in this community are weakly interconnected._