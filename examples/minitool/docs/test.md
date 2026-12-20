# Tests

> [!IMPORTANT]
> **Supported by Solace Professional Services only.** `minitool` was created by
> Solace Professional Services, who support it. For help with this tool, contact
> your Solace Professional Services representative.

Every test in this example is listed here by file and name. `fixtures_test.go` holds the
shared rig and no test. The catalogue is held to the tree by `TestCatalogueMatchesTheTests`.

## Running

`./scripts/dev.sh test` runs this module along with the root. The goldens are rewritten
with `MINITOOL_UPDATE_GOLDEN=1 ./scripts/dev.sh test`; read the diff before keeping it.
Every client call goes to a `runnertest.Fake`; no test starts a container engine or
kubectl.

## Summary

10 test files, 70 test functions.

| Package | Files | Tests |
| --- | --- | --- |
| root (`minitool`) | 10 | 70 |
| **Total** | **10** | **70** |

## check_test.go

| Test | What it pins |
| --- | --- |
| `TestCheckAcceptsTheSampleOnEveryPlatform` | the sample env file passes the load checks of docker, podman and kubernetes |
| `TestCheckRefuses` | one row per refused key: the key is named, the platform is named, nothing is shown of the value |
| `TestCheckHostGatewayIsAppliedElsewhere` | extraHosts with host-gateway is refused on kubernetes only |
| `TestCheckReportsEveryProblemAtOnce` | several wrong keys come back in one usage error |
| `TestCheckLooksAtOnePlatform` | a key wrong for another platform is not an error here |
| `TestProblemNamesItsKey` | a problem carries its key and reads as a usage error |

## docker_test.go

| Test | What it pins |
| --- | --- |
| `TestDeployDocker` | order of calls, the file on stdin, the greeting and digest in the compose environment, no secret in any stream |
| `TestDeployDockerFailures` | an engine that does not answer stops before compose; a failed compose is exit 1 |
| `TestDeployDockerNamesAnotherProgram` | docker.cli is used and announced |
| `TestDeployDockerRefusesBeforeAnyCall` | a file that cannot be applied runs no client |
| `TestClientsRefuseASetupWithNoRunner` | every platform and command refuses a Setup with no runner |
| `TestRemoveDocker` | the teardown file on stdin, no environment, the question and the closing row |
| `TestRemoveAsks` | yes, y, no, --no-prompt, no terminal and no answer on every platform; nothing is changed unless approved (the podman unit file stays on a no), and each platform asks its own question |
| `TestRemoveDockerFailures` | an engine that does not answer and a failed compose down |

## docs_test.go

| Test | What it pins |
| --- | --- |
| `TestDocsCarryTheSupportNotice` | README.md and docs/*.md carry the notice under the H1 |
| `TestCatalogueMatchesTheTests` | this catalogue matches the test functions of the tree |

## env_test.go

| Test | What it pins |
| --- | --- |
| `TestEnvFollowsSharedKeys` | the Env struct accepts every common key of the module (envblocktest) |
| `TestLoadEnvSample` | the sample file loads |
| `TestLoadEnvFillsDefaults` | the tool fills its own defaults after the decode |
| `TestLoadEnvKeepsWhatTheFileStates` | a stated value is never replaced by a default |
| `TestLoadEnvMissingFileIsUsage` | a missing file is a usage error naming --env |
| `TestLoadEnvRefusesWhatItCannotRead` | unknown key, wrong type, bad syntax: usage errors that never echo a value |
| `TestLoadEnvEmptyFileDecodes` | an empty file decodes and is refused later by the checks |
| `TestLoadEnvExpandsContextFile` | a leading tilde of kubernetes.contextFile is expanded |
| `TestDescribeDecodeOtherLines` | decode errors without a line, and with another line, are described without values |

## generate_test.go

| Test | What it pins |
| --- | --- |
| `TestGeneratePrintsTheArtifact` | stdout holds the artifact (the greeting only as base64, only on kubernetes), stderr the rows and the summary, no client runs |
| `TestGenerateWritesAFile` | --output on each platform: the umask mode for compose and the unit, 0600 for the manifest, nothing on stdout |
| `TestGenerateAsksBeforeOverwriting` | the overwrite question: yes, no, --no-prompt, no terminal, no answer |
| `TestGenerateFailures` | directory, missing directory and unsafe paths are refused with the flag named |
| `TestGenerateRefusesABrokenFileBeforeWriting` | nothing is written for a file that fails its checks |
| `TestGenerateExpandsTilde` | ~ in --env expands, and an unresolvable home is a usage error |
| `TestGenerateStdoutFailure` | a stdout that refuses writes is exit 1 with the cause |

## kubernetes_test.go

| Test | What it pins |
| --- | --- |
| `TestDeployKubernetes` | order of calls, the manifest on stdin only, one pinned context, the namespace on the wait |
| `TestDeployKubernetesWithoutAContext` | no current context goes on unpinned with an info row |
| `TestDeployKubernetesNamesAContext` | kubernetes.context is used and no context is read |
| `TestDeployKubernetesWaitRefusedIsAWarning` | a refused rollout wait is a warning, exit 0 |
| `TestDeployKubernetesFailures` | unreadable context, no answer, failed apply, unfinished rollout |
| `TestDeployKubernetesRefusesBeforeAnyCall` | host-gateway on kubernetes is refused with no call |
| `TestRemoveKubernetes` | delete by kind and name with no Secret data, the namespace left alone |
| `TestRemoveKubernetesFailures` | unreadable context, no answer, failed delete |

## main_test.go

| Test | What it pins |
| --- | --- |
| `TestExitCodes` | the eight situations of the exit contract (exitcodetest) |
| `TestVersionPrintsTheVersionBlock` | version prints the module version block in ASCII on stdout |
| `TestHelpGoesToStdout` | help and -h print the usage on stdout and exit 0 |
| `TestUsageErrorsPointAtHelp` | a usage error prints a fail row and the help pointer, nothing on stdout |
| `TestParseFlags` | flags per command, defaults, -h, and every usage error |
| `TestResolvePath` | tilde, empty and unsafe paths; the error names the flag and never the path |
| `TestEndCountsAFailedRowEvenWithoutAnError` | a failed row fails the command through the summary |
| `TestRealDeps` | the process dependencies and the unstamped version |

## podman_test.go

| Test | What it pins |
| --- | --- |
| `TestDeployPodman` | order of calls, the unit on disk with mode 0600, the secret on stdin only, rootless --user |
| `TestDeployPodmanHoldsExtraHostsToTheFloor` | a warning below podman 5.3 or with an unreadable version, none without extraHosts, and the preflight reads the version only when extraHosts is used |
| `TestDeployPodmanFailures` | engine, reload, secret, restart and a failed unit stop the deploy at the right step |
| `TestDeployPodmanWaitIsAConvenience` | an activating or unreadable unit state is a warning |
| `TestDeployPodmanWritesNothingBeforeThePreflight` | no unit is written when the engine does not answer |
| `TestDeployPodmanCannotWriteTheUnit` | an unwritable unit directory stops before daemon-reload |
| `TestDeployPodmanNeedsAnAbsoluteConfigDirectory` | a relative XDG_CONFIG_HOME is refused before any call |
| `TestDeployPodmanNamesAnotherProgram` | podman.cli is used and announced |
| `TestRemovePodman` | stop, delete the unit, reload, check the container, then the secret |
| `TestRemovePodmanCanBeRepeated` | a unit systemd does not know is not stopped; a second remove succeeds |
| `TestRemovePodmanFailures` | each failing step stops the remove, and the secret is kept until the container is gone |
| `TestRemovePodmanCannotRemoveTheUnit` | a unit that cannot be deleted stops before the secret |
| `TestRemovePodmanNeedsAnAbsoluteConfigDirectory` | a relative XDG_CONFIG_HOME is refused on remove, naming the variable, with nothing changed |

## render_test.go

| Test | What it pins |
| --- | --- |
| `TestRenderMatchesGolden` | the three artifacts equal testdata/golden and are ASCII (goldentest) |
| `TestArtifactsKeepThePosture` | posture, widening tokens, secret targets and ownership on five variants (artifacttest) |
| `TestArtifactsStateTheNetwork` | compose and quadlet state their network |
| `TestOnlyKubernetesCarriesTheGreeting` | the greeting is in no compose file or unit, and in the manifest only as base64 |
| `TestComposeArtifactEnvironment` | the compose environment, and a digest that follows the greeting |
| `TestUnitArtifact` | unit name, secret name, value, hosts flag and rootless engine |
| `TestKubeArtifactDocuments` | config Secret, Deployment and Service; no Service without a port; an existing pull Secret |
| `TestRenderRefusesWhatTheRendererRefuses` | a target the unit cannot carry and a version that is no label value |
| `TestEveryArtifactRefusesABrokenFile` | each builder checks the file first |
