# Tests

> [!WARNING]
> **Not a supported Solace product.** `go-deploy-utility` was created by Solace
> Professional Services and is supported only by Solace Professional Services --
> not by Solace Support. For help with this module, contact your Solace
> Professional Services representative rather than opening a Solace Support
> case. This notice covers this module only, not the Solace products that the
> tools built on it deploy.

Every test in this module is listed here by file and name. A test lifted from
one of the tools keeps its original name, and its row names the source.

## Running

The user runs the gates: `./scripts/dev.sh all scan` for the fast loop and
`./scripts/dev.sh full` before a tag. `DEV_RACE=1` adds the race detector, which
needs cgo. `./scripts/dev.ps1` takes the same tasks.
`./scripts/dev-all.sh regen all scan cov` runs the gates across this repo and
both tools ([consuming.md](consuming.md)).

## Summary

162 test files, 1395 test functions. Two are not tests, and both are os/exec
helper-process shims that the tests re-execute as a child:

- `TestHelperExitProcess` in `exitcode` is a no-op unless
  `GO_DEPLOY_UTILITY_TEST_CHILD_EXIT_CODE` is set. It exists because a real
  `*exec.ExitError` cannot be built by hand.
- `TestHelperProcess` in `runner` is a no-op unless
  `GO_DEPLOY_UTILITY_TEST_RUNNER_HELPER=1` is set. Its modes stand in for
  external commands.

| Package | Files | Tests |
| --- | --- | --- |
| root (`deployutility`) | 3 | 9 |
| exitcode | 1 | 12 |
| exitcode/exitcodetest | 1 | 8 |
| abbrev | 1 | 15 |
| notice | 1 | 10 |
| notice/noticetest | 1 | 15 |
| paritydoc | 1 | 9 |
| charset | 2 | 9 |
| tilde | 1 | 8 |
| confirm | 3 | 39 |
| execguard | 2 | 27 |
| envref | 1 | 10 |
| runner | 6 | 73 |
| runner/runnertest | 1 | 38 |
| containerart/compose | 5 | 35 |
| containerart/quadlet | 6 | 41 |
| containerart/artifacttest | 1 | 26 |
| containerart/kubernetes | 17 | 81 |
| containerart/workload | 12 | 80 |
| containerart/writer | 6 | 32 |
| podman | 9 | 74 |
| podman/podmantest | 1 | 6 |
| systemd | 6 | 45 |
| systemd/systemdtest | 1 | 2 |
| rootless | 3 | 44 |
| containercli | 12 | 116 |
| containercli/inspect | 1 | 14 |
| watch | 2 | 23 |
| watch/watchtest | 1 | 4 |
| kube | 16 | 139 |
| kube/rbac | 2 | 18 |
| kube/nsgate | 5 | 44 |
| kube/kubetest | 1 | 15 |
| atomicfile | 2 | 31 |
| goldentest | 1 | 9 |
| capturetest | 1 | 6 |
| filetest | 1 | 5 |
| cataloguetest | 1 | 37 |
| output | 3 | 51 |
| internal/build | 1 | 4 |
| internal/clientcore | 6 | 48 |
| envblock | 7 | 38 |
| envblock/envblocktest | 2 | 22 |
| internal/terminal | 3 | 7 |
| internal/posture | 1 | 14 |
| internal/libver | 1 | 2 |
| **Total** | **162** | **1395** |

`internal/clientcore` has five files: `core_test.go`, `state_test.go`, `attach_test.go` and
`configerror_test.go` hold the tests, and `export_test.go` holds no test, only the seams the external test package
reaches (the clock, the terminal test, the console and Ctrl-C seams of an attached session, and
the two private buffers).

`envblock` has seven files: `image_test.go`, `engine_test.go`, `kubernetes_test.go`,
`extrahosts_test.go`, `problem_test.go` and `tree_test.go` hold the tests, and `fixtures_test.go` holds no test, only the good sets the other
files spoil one key at a time.

`internal/terminal` has three files: `terminal_test.go` (every platform), `terminal_linux_test.go`
(built on Linux only) and `console_windows_test.go` (built on Windows only); the table counts the
functions of all three.

The confirm tests always inject `Options.IsTerminal`. Under `go test` the real
stdin is `/dev/null`, which counts as a character device, so the default
detector would give a host-shaped answer.

## Tests by package

Source "new" means the test was written here. A lifted test names its origin
as repo and file: A is solmq-conn-util, B is solace-util.

### root, docs_test.go, imports_test.go and yamllayout_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestEveryDocCarriesTheSupportNotice` | README.md and every `docs/*.md` open with this module's notice directly under the H1; `docs/handoff/` is not checked | B `internal/cli/commanddoc_test.go`, re-targeted |
| `TestTheCatalogueMatchesTheTests` | `docs/test.md` lists every test by name, and its summary sentence and package table match the tree, checked by `cataloguetest.Assert` | new |
| `TestThePackageTableMatchesTheImports` | The table "Packages and imports" in `docs/developer.md` matches the imports of every Go file in the module: a package with no row, a row for no package and a differing cell all fail | new |
| `TestTheDenyListPageMatchesTheLists` | `docs/deny-lists.md` has one section per deny list of `internal/posture`, each with the code's "Checked against" release and a table with one row per key, in the code's order, giving the reason the code returns; a missing, extra, repeated or reordered key, a differing reason and a wrong release all fail | new, plan AD |
| `TestTheDenyListComparisonFindsWhatIsWrong` | A page built from a list and spoiled one way at a time (no section, wrong or missing release line, no table, missing, extra, repeated and reordered key, wrong reason, short row, key without backticks) draws the matching finding, and the good page draws none | new, plan AD |
| `TestTheEnvKeysPageMatchesTheTree` | `docs/env-keys.md` has a row for every key of `envblock.Tree`, once, whose Type cell is the key's kind and whose Common or optional cell is the word for it, and a row for no key the tree lacks; the Rule column is prose and is not compared | new, plan AF |
| `TestTheEnvKeysComparisonFindsWhatIsWrong` | A page built from a small tree and spoiled one way at a time (no table, missing, extra and repeated key, wrong type, wrong word, short row, key without backticks) draws the matching finding, and the good page draws none | new, plan AF |
| `TestYAMLGoldensKeepTheLayout` | Every `.golden`, `.yaml` and `.yml` file under `containerart/compose/testdata`, `containerart/kubernetes/testdata` and `envblock/envblocktest/testdata` holds no flow list, no flow map but `{}` and no dash indented past its key; a directory with no YAML file fails | new; plan AG |
| `TestTheYAMLLayoutCheckFindsWhatIsWrong` | A flow list, a flow map and a dash past its key (30 sample rows) are each found with their line, whether at the top, as a list item, after a block scalar, in a second document or with CRLF; `{}` for an empty map, brackets inside quotes or a plain scalar, block scalar text, comments and `---` are not | new; plan AG |

### exitcode, exitcode_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestChildExitFallsBackWhenThereIsNoStatus` | A marked error with no exit status is a failure, and a usage marker beats a child status | B `internal/cli/exit_test.go` |
| `TestChildExitKeepsItsMessage` | The child-exit marker keeps the message and the cause | B `internal/cli/exit_test.go` |
| `TestExitCodeIsNeverNegative` | A killed child never yields a negative status | B `internal/cli/exit_test.go` |
| `TestUsageErrorKeepsItsMessage` | The usage marker keeps the message and the cause, marking twice is marking once, nil stays nil | B `internal/cli/exit_test.go` |
| `TestHelperExitProcess` | Not a test: the child process the two tests above start | B `internal/cli/exit_test.go` |
| `TestCodeClassifiesEveryBranch` | Every outcome of `Code`, including status passthrough and an unmarked status staying a failure | new |
| `TestChildStatusReportsOnlyMarkedRealStatus` | Each early return of `ChildStatus` | new |
| `TestExitedCarriesTheStatus` | `Exited` is nil for 0, reads as os/exec words the same status, is a failure unmarked, passes its code through once marked, loses to a usage marker, and never reports a negative code | new |
| `TestUsagefWrapsWithPercentW` | `Usagef` with `%w` keeps the cause and reads like `fmt.Errorf` | new |
| `TestIsUsageAcrossWrapping` | The marker is found through `%w` and `errors.Join` | new |
| `TestExitValuesAreTheContract` | The values are 0, 1 and 2 | new |
| `TestAsUsageNeverDoubleWraps` | Marking a marked error returns the same value | new |

### exitcode/exitcodetest, exitcodetest_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestTheTableHoldsTheContract` | The eight rows, their order and their codes | new (AE) |
| `TestCheckPassesAToolThatFollowsTheContract` | A fake that answers as the table says gives nil | new (AE) |
| `TestCheckNamesEveryWrongCodeInTheOrderRun` | The first line, one finding line per wrong code in the order run, and the quoting of the argument list | new (AE) |
| `TestCheckAlwaysRunsTheEmptyArgumentList` | `NoCommand` runs the empty argument list although no case was handed in | new (AE) |
| `TestCheckRefusesAMissingSituation` | One finding for each situation left without an argument list | new (AE) |
| `TestCheckRefusesAnUnknownSituation` | A key that is not a situation of the table is a finding | new (AE) |
| `TestCheckRefusesANilRun` | A nil `run` is the one error returned alone | new (AE) |
| `TestAssertFailsTheTestWithTheFindings` | Through a recording `testing.TB`, `Assert` fails the test with the findings and passes when there are none | new (AE) |

### abbrev, abbrev_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestExpandResolvesBothSpellings` | Canonical and short words resolve; anything else is unknown | B `internal/abbrev/abbrev_test.go` |
| `TestOrderIsDeclarationOrder` | Names, shorts and entries keep declaration order | B `internal/abbrev/abbrev_test.go` |
| `TestAccessorsReturnCopies` | Returned slices cannot change the set | B `internal/abbrev/abbrev_test.go` |
| `TestShortOfUnknownWord` | An undeclared word has no short forms | B `internal/abbrev/abbrev_test.go` |
| `TestList` | The error-sentence rendering | B `internal/abbrev/abbrev_test.go` |
| `TestKind` | The set's kind | B `internal/abbrev/abbrev_test.go` |
| `TestNewPanicsOnAWiringBug` | Every construction rule panics with a message naming it | B `internal/abbrev/abbrev_test.go` |
| `TestDigitsAreAllowed` | Digits are legal in a short form | B `internal/abbrev/abbrev_test.go` |
| `TestNewPanicsOnShadowedCanonicalDeclaredFirst` | The shadow rule holds in the other declaration order | new |
| `TestNewPanicsOnShortFormRepeatedWithinOneEntry` | A short form listed twice by one word is a duplicate claim | new |
| `TestNewPanicMessagesSayWhatToDo` | Every panic ends with the fix | new |
| `TestEntriesCloneKeepsNilShort` | A word with no short form keeps a nil slice | new |
| `TestSetIsIndependentOfInputSlice` | Changing New's input afterwards does not change the set | new |
| `TestToolAliasDeclarationsConstruct` | A's command, platform and target aliases build and resolve | new |
| `TestResolve` | A canonical word and a short form give the canonical spelling; an unknown word gives `invalid <kind> "<word>": expected <list>` with the short forms beside their words, or bare for a set with none | new (AB) |

### notice, notice_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestNoticeMatchesCommittedBlocks` | The renderer reproduces the A, B and M notices byte for byte | new |
| `TestNoticeLineWidth` | Lines fit 80 columns, are quoted, and an over-long word gets its own line | new |
| `TestNewRejectsBadInput` | Every invalid name, kind and covers value is refused with the field and value named | new |
| `TestRenderedFormsAreASCII` | Every rendered form is printable ASCII | new, from A `support_test.go` |
| `TestPlainStripsMarkup` | The words-only form A compares its generator page against | new |
| `TestShortMatchesVersionForm` | The one line a `version` prints under its blank line, `Supported by Solace Professional Services only` | new, changed (AG) |
| `TestLinesReturnsFreshSlice` | Returned slices are not shared | new |
| `TestZeroNoticeRendersNothing` | A Notice built without New renders nothing | new |
| `TestVersionBlockIsTheVersionLines` | The first line is name, version, the Go version and `os/arch`, then an empty line, then `Short()`, and editing the result does not change the next call's | new (AB), changed (AG) |
| `TestMustReturnsWhatNewReturnsAndPanicsOnABadName` | `Must` returns what `New` returns and panics with `notice.Must: ` and `New`'s error on a bad name | new (AB) |

### notice/noticetest, noticetest_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestCheckAcceptsBothToolShapes` | B's strict placement and A's generated-doc placement | new |
| `TestCheckCRLF` | CRLF and mixed line endings pass | new, from A `normLF` |
| `TestCheckRejectsMissingNotice` | The error carries the block to paste | new |
| `TestCheckRejectsAlteredNotice` | A changed line is named with got and want; a truncated notice is reported | new |
| `TestCheckRequiresBlankLines` | A blank line is required before and after the notice | new, from A `assertNoticeAtTop` |
| `TestCheckNoticeBelowFirstSection` | The notice must come before the first section heading | new, from A `assertNoticeAtTop` |
| `TestCheckRequiresH1` | Line 1 must be the title | new, from B |
| `TestCheckZeroNotice` | An unbuilt notice is refused | new |
| `TestCheckDocsGlobExcludesHandoff` | The default glob does not descend into `docs/` subfolders | new |
| `TestCheckDocsNoDocs` | An empty glob is an error naming the pattern | new |
| `TestCheckDocsAllExcluded` | An `Exclude` that removes every selected doc, from the glob or an explicit list, is the same no-docs error; with one doc left, that doc is checked | new |
| `TestCheckDocsExplicitFilesAndExclude` | An explicit list, an exclusion, and a read failure that keeps its cause | new |
| `TestCheckDocsReportsEveryFailure` | All failing docs are reported in one run | new |
| `TestAssertHelpers` | The test helpers report each failure once and an empty tree fatally | new |
| `TestAssertASCIIRejectsControlAndNonASCII` | Tab, DEL and multi-byte text are reported with offsets | new, from A `support_test.go` |

### paritydoc, paritydoc_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestBodyShape` | The embedded body is plain ASCII with LF endings and one final newline, and opens with its intro paragraph | new |
| `TestBodyIsACopy` | Callers get a copy | new |
| `TestCheckAcceptsEitherToolsNotice` | Both tools' notices pass; a longer notice is the notice gate's concern | new |
| `TestCheckCRLF` | A CRLF page passes | new |
| `TestCheckTitle` | A changed or padded title fails with both shown | new |
| `TestCheckBoundaryStructure` | Each break in the frame around the body is named | new |
| `TestCheckReportsFirstDifference` | Body mismatches give doc and body line numbers, both texts and the fix | new |
| `TestCheckEmptyAndNil` | Empty input is reported without a panic | new |
| `TestComposeRoundTrip` | Composed pages pass; a bad notice block is refused | new |

### charset, charset_test.go

External package. The rows of the first four tests come from `execguard.TestExportedCharset`,
which stays where it is; no test of these names existed in `execguard`.

| Test | What it covers | Source |
| --- | --- | --- |
| `TestIsControl` | C0, DEL and C1 are control characters; the runes either side are not | new (T1), rows from `execguard.TestExportedCharset` |
| `TestIsControlNEL` | NEL (U+0085) is a control character here (N13) | new (T1) |
| `TestIsInvisible` | Unicode format characters are invisible; a hair space and NEL are not | new (T1), rows from `execguard.TestExportedCharset` |
| `TestIsSpace` | The whole Unicode White_Space property, NEL and no-break spaces included | new (T1) |
| `TestUnsafeChars` | The unsafe set as written, no tilde in it, the two path separators | new (T1), rows from `execguard.TestExportedCharset` |
| `TestCheckValue` | Plain, leading dash, embedded tilde and a literal U+FFFD pass; empty, control, C1, NEL, whitespace, invisible, invalid UTF-8, a leading tilde and every unsafe character are refused with the rule and offset | new (T1) |
| `TestCheckValueNoEcho` | Refusals built around `hunter2` name the field and show neither the marker nor the whole input | new (T1) |

### charset, hostpath_test.go

External package.

| Test | What it covers | Source |
| --- | --- | --- |
| `TestCheckHostPath` | Relative, absolute, drive-root, backslash, 8.3 and empty paths pass; a leading tilde, controls, invisible and whitespace characters, invalid UTF-8 and every unsafe character but the backslash are refused with the rule and offset | new (T1) in `execguard`, moved to `charset` 2026-12-11 |
| `TestCheckHostPathNoEcho` | Refusals built around `hunter2` name the field and show neither the marker nor the whole path | new (T1) in `execguard`, moved to `charset` 2026-12-11 |

### tilde, tilde_test.go

External package.

| Test | What it covers | Source |
| --- | --- | --- |
| `TestExpandTilde` | Empty, no tilde, bare `~`, `~/x`, `~\x` and an embedded `~` pass; `~bob` is refused as another account's home; a home that cannot be resolved and a home with whitespace are errors | lifted from B `internal/config/hostpath_test.go` `TestExpandTilde` |
| `TestExpandDoesNotAskForTheHomeWithoutALeadingTilde` | The home function is not called for an empty path, a plain or absolute one or an embedded `~` | new (Z) |
| `TestExpandBlankHome` | An empty home and an all-whitespace home are refused, and the message says the home is empty | new (Z) |
| `TestExpandKeepsTheHomeErrorInTheChain` | `errors.Is` finds the home function's error, and the message names the field | new (Z) |
| `TestExpandErrorsNameTheFieldAndNeverTheValue` | Each of the four refusals starts with the field and holds no part of the path; the whitespace error holds the home | new (Z) |
| `TestExpandNormalisesTheBackslashesOfTheHome` | A Windows home gives forward slashes, for `~` alone and for `~\x` | new (Z) |
| `TestExpandLeavesWhitespaceAfterTheTildeToTheCaller` | `~/my certs` expands with no error: the tool's path check refuses the space | new (Z) |
| `TestExpandedPathPassesTheHostPathCheck` | `charset.CheckHostPath` refuses `~/x` as written and passes the expanded value (expand, then check) | new (Z) |

### confirm, terminal_test.go, line_test.go, prompter_test.go

Since T2 `confirm.IsCharDevice` delegates to `internal/terminal`; its three tests keep their
names and rows unchanged.

| Test | What it covers | Source |
| --- | --- | --- |
| `TestIsCharDeviceReportsAPipe` | A pipe and a nil file are not terminals | new |
| `TestStdinIsTerminalFalseForPipeFileAndClosed` | Pipe, regular file and closed file stdins are not terminals | new |
| `TestIsCharDeviceDevNull` | `/dev/null` counts as a character device | new |
| `TestPromptYesNo` | The lenient answer form and answered versus unanswered | B `internal/cli/cli_test.go` |
| `TestPromptYes` | The strict answer form | B `internal/cli/cli_test.go` |
| `TestLineReusesBufferedReader` | A buffered reader keeps later answers; end of input ends the prompt line | new |
| `TestPromptKeepsBufferedAnswersForLaterQuestions` | Two answers in one write serve two questions | B `internal/cli/cli_test.go`, over a Prompter |
| `TestPromptSeamsBeatStdin` | Seams are used and the real stdin is never read | B `internal/cli/cli_test.go`, over a Prompter |
| `TestPrompterDefaultsFromZeroOptions` | Empty options and a nil Prompter fall back to the defaults | new |
| `TestGateNoPromptSkipsEverything` | `--no-prompt` confirms without probing, asking or reading | new |
| `TestGateNonTerminalFailsNamingTheFlag` | A non-terminal fails with A's exact wording and nothing is read | new |
| `TestGateCustomNoPromptFlagAndDoing` | The tool's flag and action text appear in the error | new |
| `TestGateTerminalMatrix` | Each reply on a terminal, in both forms | new |
| `TestGateUnansweredOnTerminalErrors` | End of input at the question is an error naming the flag | new |
| `TestAskNonTerminalNeverWrites` | Ask and ReadLine refuse a non-terminal before writing or reading | new |
| `TestAskUnansweredIsNotAnError` | Ask reports end of input as unanswered | new |
| `TestReadLineReturnsTrimmedText` | A free-text reply comes back trimmed | new |
| `TestNotTerminalErrorMessage` | The cause text tools embed | new |
| `TestIsNotTerminalThroughWrapping` | The check sees through wrapping | new |
| `TestUnansweredWrapsEOF` | The end-of-input error wraps `io.EOF` | new |
| `TestNoPromptName` | `NoPromptName` is `no-prompt` and `DefaultNoPromptFlag` is that name with the dashes | new (T1) |
| `TestAskNameMatchesOnlyTheExactName` | The typed name must equal the wanted one byte for byte, case included; white space around the reply is trimmed; an empty `want` never matches, even an empty reply; the prompt is written | new (T9) |
| `TestAskNameOnANonTerminalNeitherWritesNorReads` | No terminal is a `*NotTerminalError`, with no prompt written and nothing read | new (T9) |
| `TestAskNameEndOfInputIsUnanswered` | Input that ends before a reply is not answered and not an error, and the next message starts on a new line | new (T9) |
| `TestAskNameFollowsAnAskOnTheSameInput` | One write answers an `Ask` and then `AskName`, since both read through the run's one buffered reader | new (T9) |
| `TestChooseWritesTheMenuInOneWrite` | The heading, the numbered lines and the `Choose [1-N]: ` prompt go out in one write | new (AB) |
| `TestChooseWithoutAHeadingWritesNoHeadingLine` | An empty heading writes no heading line, and one choice reads `[1-1]` | new (AB) |
| `TestChooseReturnsTheZeroBasedIndex` | A good reply, with spaces around it, gives its zero-based index, answered, no error | new (AB) |
| `TestChooseRefusesAReplyThatIsNotAChoice` | `0`, N+1, a word and an empty reply are a `*ChoiceError` carrying the reply and the count, worded as the plan gives, and are answered | new (AB) |
| `TestChooseEndOfInputIsUnanswered` | Input that ends before a reply is index 0, not answered and not an error, and the next message starts on a new line | new (AB) |
| `TestChooseOnANonTerminalNeitherWritesNorReads` | No terminal is a `*NotTerminalError`, with no menu written and nothing read | new (AB) |
| `TestChooseWithNoChoicesIsAnErrorBeforeAnything` | No choices is an error that is not a `*NotTerminalError`, with nothing written or read even off a terminal | new (AB) |
| `TestChooseFollowsAnAskOnTheSameInput` | One write answers an `Ask` and then `Choose`, since both read through the run's one buffered reader | new (AB) |
| `TestChoiceErrorIsFoundThroughWrapping` | `errors.As` finds a wrapped `*ChoiceError` | new (AB) |
| `TestConfirmApprovedSkipsEverything` | An approval the tool already holds confirms without probing, asking or reading | new (step 3) |
| `TestConfirmTerminalMatrix` | On a terminal yes, no, blank and the strict form give their answer, the question written once; a decline is (false, nil) | new (step 3) |
| `TestConfirmNonTerminalNamesTheWayOut` | No terminal and no approval fails at once with the exact wording naming the tool's own way out; `IsNotTerminal` holds and nothing is read | new (step 3) |
| `TestConfirmUnansweredOnTerminalErrors` | Ctrl-D at the question is an error naming the way out, wrapping `io.EOF` | new (step 3) |
| `TestConfirmEmptyInsteadFallsBackToGateWording` | An empty way out names the no-prompt flag as `Gate` does, a custom flag included | new (step 3) |

### execguard, execguard_test.go

B's tests drove `*Config` accessors; here they drive `Check` and `Approve` with
rules fixtures that mirror B's four command fields. B's Config-bound guard tests
(validator and executor agreement, compose derivation, tilde expansion, schema
keys) stay in B.

| Test | What it covers | Source |
| --- | --- | --- |
| `TestCheckCommandAccepts` | Bare binaries, flag profiles, the compose subword, 8.3 names, `.exe`, approved chained runners | B `internal/config/execguard_test.go` |
| `TestCheckCommandRejects` | About 70 rejects, each with its message; the escalator rows now say "never permitted" | B `internal/config/execguard_test.go` |
| `TestEscalationFloorFoldsCaseBothWays` | The deny list folds case at both doors; the allowlist stays exact | B `internal/config/execguard_test.go` |
| `TestFlagValuePositionIsNotGuaranteed` | The accepted flag-value limit, and the charset still applying there | B `internal/config/execguard_test.go` |
| `TestFlagValueCanNameAFileToLoad` | A relative path after `docker --config` or `kubectl --kubeconfig` passes, although the binary loads and runs what it holds; the accepted limit stays visible | new |
| `TestCharsetAgreesAcrossBothYAMLForms` | The string form's split and the list form's refusal agree on Unicode spaces | B `internal/config/execguard_test.go`, without YAML |
| `TestGuardErrorsAreActionable` | Every message is one line, names the field and a remedy | B `internal/config/execguard_test.go` |
| `TestAllowCommandsAccepts` | Approvals record names with `.exe` folded | B `internal/config/execguard_test.go`, over `Approve` |
| `TestAllowCommandsRejects` | Bad approval values are refused naming the flag | B `internal/config/execguard_test.go`, over `Approve` |
| `TestAllowCommandsRejectsEscalation` | Escalators are never approved, and the message names `<escalator> <tool> ...` | B `internal/config/execguard_test.go`, over `Approve` |
| `TestEscalationCannotBeAllowedByAnyRoute` | Forced approvals and `Rules.Allowed` cannot carry an escalator | B `internal/config/execguard_test.go` |
| `TestAllowedBinaryIsNotGloballyAllowed` | An approval belongs to its own Approvals value | B `internal/config/execguard_test.go` |
| `TestCheckDeployCommandAcceptReject` | A's matrix over `strings.Fields`; `sudo podman` with approval is now refused | A `internal/validate/validate_deploycommand_test.go` |
| `TestCheckDeployCommandEndOfFlagsMarkerMidCommand` | `--` after an allowed binary is refused | A `internal/validate/validate_deploycommand_test.go` |
| `TestTokenCharsetRows` | A's safe-token rows in a flag-value position; `a~b` now passes | new, rows from A `TestSafeToken` |
| `TestCheckRejectsC1Controls` | C1 controls are refused with the code point; NEL stays whitespace | new |
| `TestCheckRejectsInvalidUTF8` | A bad byte is refused; a literal U+FFFD is not | new |
| `TestEscalatorRefusedInEveryBarePosition` | argv[0] and subcommand position say "never permitted"; a flag value named sudo passes | new |
| `TestEscalatorListCoversTheCategory` | All 22 names, upper case and `.exe`, through both doors | new |
| `TestExeSuffixFoldsAnyCase` | `.exe` folds in any case; the name does not | new |
| `TestSubwordOnlyLast` | The subword passes only in last place | new |
| `TestRulesWiringErrors` | An empty `Field` or `Allowed`, or a `Subword` that names an escalator or is not a plain word, is a wiring error | new |
| `TestApproveWiring` | Empty tool, no values, partial failure, repeats | new |
| `TestScopeOmitted` | The allowlist message with and without a scope | new |
| `TestExportedCharset` | `UnsafeChars`, `PathSeparators`, `IsControl`, `IsInvisible`, `ApproveFlag` | new |

### execguard, charset_test.go

External package. T1 adds the `charset` re-exports.

| Test | What it covers | Source |
| --- | --- | --- |
| `TestCharsetReexport` | Each re-exported name equals its `charset` twin over the basic plane, `IsControl` on NEL excepted | new (T1) |
| `TestIsControlNELStaysUntilAdoption` | `execguard.IsControl` still leaves NEL out while `charset.IsControl` includes it; the last adoption step makes them one | new (T1) |
### envref, envref_test.go

Neither tool tests its resolver on its own: B through `Load`, A through
`checkCred` callbacks. These tests are new, with rows from A `TestCheckCredRules`
and B `TestLoadSecretRefErrors`.

| Test | What it covers | Source |
| --- | --- | --- |
| `TestValidName` | The portable name shape | new |
| `TestCheckBothSet` | Both keys set is an error naming both | new |
| `TestCheckReferenceForm` | `${FOO}`, `$FOO` and an embedded reference get the bare-name message | new |
| `TestCheckInvalidName` | A bad name names which key takes the name and which the value | new |
| `TestRefWiringErrors` | A Ref without its key names is a wiring error | new |
| `TestResolveLiteralSkipsLookup` | A literal never consults the environment | new |
| `TestResolveFromEnv` | A set variable resolves; a literal `${X}` stays verbatim | new |
| `TestResolveUnsetAndEmpty` | Both are an `*UnsetError`, told apart; a lookup that reports a variable unset is believed even when it returns a value | new |
| `TestResolveNoEnvironmentAccess` | A nil lookup is its own error, not an unset variable | new |
| `TestMessagesNeverCarryTheValue` | No error path prints the literal, a resolved value, or a name that fails the name rules | new |

### runner, runner_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestHelperProcess` | Not a test: the child process, in modes `echo`, `stdin`/`cat`, `both`, `fail`, `drip`, `env`, `stdiokind`, `trapint`, `ignoreint`, `orphan`, `sleep` and `killself` | A and B, merged; five modes new |
| `TestOSRunWiresStdinToChild` | Stdin bytes, including NUL, CR and invalid UTF-8, reach the child unchanged | A `internal/runner/runner_test.go` |
| `TestOSRunCombinesStdoutAndStderr` | `Combined` carries both streams | A `internal/runner/runner_test.go` |
| `TestOSRunNonZeroExitReturnsErrorWithOutput` | A non-zero exit is an error wrapping `*exec.ExitError`, and the output before it is kept | A `internal/runner/runner_test.go` |
| `TestOSRunEnvReachesChildAndAmbientInherited` | Env reaches the child, the ambient environment is inherited, and a supplied entry wins | A `internal/runner/runner_test.go` |
| `TestOSRunAcceptsAbsolutePathArgv0` | An absolute argv[0] resolves and runs | A `internal/runner/runner_test.go` |
| `TestOSRunWritesNothingToStderr` | A run prints nothing of its own | A `internal/runner/runner_test.go` |
| `TestOSRunRejectsUnresolvableArgv0` | A binary not on PATH is an error | A `internal/runner/runner_test.go` |
| `TestOSStreamDeliversOutputBeforeExitAndCancelIsReported` | Output arrives while the child runs; a cancel is an error wrapping `context.Canceled` | A `internal/runner/runner_test.go`, renamed from `...AndCancelIsCleanEnd`: a cancel is no longer swallowed |
| `TestOSStreamKeepsStdoutAndStderrApart` | Two writers each get only their own stream | A `internal/runner/runner_test.go` |
| `TestOSStreamReportsAFailureThatWasNotCancelled` | An uncancelled failure is an error, not a cancellation, and its output still arrives | A `internal/runner/runner_test.go` |
| `TestOSStreamRejectsEmptyAndUnresolvableArgv` | An empty argv and a missing binary are refused, the latter as "not found on PATH" | A `internal/runner/runner_test.go` |
| `TestOSAttachHandsTheChildTheCallersFilesNotPipes` | Attach hands over the files themselves, never pipes | A `internal/runner/runner_test.go` |
| `TestOSAttachStdinIsTheHandedFile` | The child reads the handed stdin file | A `internal/runner/runner_test.go` |
| `TestOSAttachReportsTheChildExitStatus` | A non-zero session is its status with a nil error | A `internal/runner/runner_test.go` |
| `TestOSAttachEnvReachesChild` | Env behaves as under Run | A `internal/runner/runner_test.go` |
| `TestOSAttachRefusesACmdCarryingStdinText` | Stdin bytes with Attach are refused, naming `Cmd.Stdin` | A `internal/runner/runner_test.go` |
| `TestOSAttachRefusesANilFile` | Each nil file is refused | A `internal/runner/runner_test.go` |
| `TestOSAttachRejectsEmptyAndUnresolvableArgv` | An empty argv and a missing binary are refused | A `internal/runner/runner_test.go` |
| `TestOSRunSplitKeepsTheStreamsApart` | `Split` keeps a stderr warning out of stdout | A `internal/runner/runner_test.go` |
| `TestOSRunSplitWiresStdinAndEnv` | `Split` feeds stdin and env like any run | A `internal/runner/runner_test.go` |
| `TestOSRunSplitRejectsEmptyAndUnresolvableArgv` | `Split` refuses what Run refuses | A `internal/runner/runner_test.go` |
| `TestExecOutput` | `Output` returns the captured stdout | B `internal/engine/runner_test.go` |
| `TestExecOutputFail` | A failing `Output` names the program | B `internal/engine/runner_test.go` |
| `TestExecRun` | A streamed run succeeds; a failing one names the program | B `internal/engine/runner_test.go` |
| `TestExecRunInput` | Stdin reaches a streamed run; a failing one names the program | B `internal/engine/runner_test.go` |
| `TestExecRunEnv` | Env reaches a streamed run and the environment is inherited; a failing one names the program | B `internal/engine/runner_test.go` |
| `TestExecRunInteractive` | An attached session runs; a failing one reports status 3 with a nil error | B `internal/engine/runner_test.go`, `RunInteractive` now Attach |
| `TestExecOutputInput` | `Output` with stdin returns the captured stdout | B `internal/engine/runner_test.go` |
| `TestExecOutputInputFail` | A failing `Output` with stdin names the program | B `internal/engine/runner_test.go` |
| `TestExecEchoesOnEveryMethod` | Announce gets the absolute path and the arguments on Run, Attach, `Combined`, `Split` and `Output` | B `internal/engine/resolve_test.go` |
| `TestResolveMissingBinaryIsActionable` | A missing binary names itself and "not found on PATH", through `Resolve` and Run | B `internal/engine/resolve_test.go` |
| `TestResolveRefusesCurrentDirectory` | A probe in the working directory never runs; where Go reports ErrDot the message says "current directory" | B `internal/engine/resolve_test.go` |
| `TestCmdCheck` | An empty argv, an empty program and an Env entry without `KEY=` are refused; the entry is never printed | new |
| `TestRunnerImplementations` | Exec and Echo satisfy `Runner`, pinned inside a test body | new |
| `TestRunStdinAndEnvTogether` | One call feeds stdin and adds env | new |
| `TestErrorsNeverCarryArgsStdinOrEnv` | No error carries an argument, the stdin bytes or an env value | new |
| `TestTypedNilFileWriterIsRefused` | A typed-nil `*os.File` writer is refused by Exec and Echo, naming the stream | new |
| `TestResolveRefusesARelativeResult` | An explicit `./name` and `.` on PATH are both refused | new |
| `TestCancelInterruptsBeforeKill` | A cancel interrupts first and the child can stop cleanly; skipped on Windows | new |
| `TestCancelKillsAfterGrace` | A child that ignores the interrupt is killed after the grace period | new |
| `TestDeadlineIsReportedAsDeadline` | A deadline is reported as `context.DeadlineExceeded`, "stopped" | new |
| `TestCancelledBeforeStartRunsAndAnnouncesNothing` | A done context starts nothing and announces nothing | new |
| `TestSuccessfulExitWithAHeldPipeSucceeds` | Exit 0 with a grandchild holding the pipe succeeds after the grace period, not after the grandchild | new |
| `TestSplitAndOutputKeepBytesOnFailure` | `Split` and `Output` return the output with the error | new |
| `TestOutputStreamsStderrLive` | `Output` captures stdout and sends stderr to the given writer | new |
| `TestOSAttachSignalledChildIsFailure` | A session killed by a signal reports `exitcode.Failure` | new |
| `TestAttachStartFailureIsAnError` | A file that resolves but cannot start is an error, not a status | new |

### runner, echo_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestQuoteTok` | Token quoting; rows added for backtick, `\`, `#`, `!`, `)`, a leading and an embedded `~`, and printable non-ASCII | B `internal/engine/runner_test.go`, rows added |
| `TestQuote` | Whole command lines | B `internal/engine/runner_test.go` |
| `TestEchoRun` | The plain echoed line | B `internal/engine/runner_test.go` |
| `TestEchoRunInteractive` | Attach echoes the same line | B `internal/engine/runner_test.go`, `RunInteractive` now Attach |
| `TestEchoRunInput` | Stdin shows as its byte count | B `internal/engine/runner_test.go` |
| `TestEchoRunEnv` | Env keys show, every value masked | B `internal/engine/runner_test.go` |
| `TestEchoRunEnvNoEnv` | No env, no annotation | B `internal/engine/runner_test.go` |
| `TestMaskEnv` | Masking, including a malformed entry shown as the quoted key `'<malformed>'` | B `internal/engine/runner_test.go` |
| `TestEchoOutput` | `Output` over Echo returns nil and echoes the line | B `internal/engine/runner_test.go` |
| `TestEchoDefaultWriter` | A nil W writes to os.Stdout | B `internal/engine/runner_test.go` |
| `TestEchoOutputInput` | The stdin body never reaches echoed output | B `internal/engine/runner_test.go` |
| `TestEchoStdinAndEnvTogether` | Stdin and env annotate one line; an empty non-nil stdin shows 0 bytes | new |
| `TestEchoRefusesWhatExecRefuses` | Echo refuses what Exec refuses, a done context included, and prints nothing | new |
| `TestQuoteEscapesUnprintable` | CR, ESC, DEL, C1, NEL, U+2028, NBSP, zero-width and bidi runes and invalid UTF-8 are Go-escaped; tab stays quoted | new |

`Quote` now calls `DisplayQuote` (T1); `TestQuoteTok` and `TestQuote` keep their rows and names.

### runner, setup_test.go, result_test.go, error_test.go, print_test.go

External package (`runner_test`). The tests of an `Error` that depend on a command having
run (no stdout, no argument value, stderr kept exact) are in `internal/clientcore`, which
is where the command runs.

| Test | What it covers | Source |
| --- | --- | --- |
| `TestSetupCheck` | A nil runner and a typed-nil `*os.File` stdout or stderr are refused naming the field; nil writers, a file and a buffer pass | new (T1) |
| `TestSetupWritersDirect` | A file stays the same `*os.File`, a buffer the same buffer, through `Fake.Setup` and into the recorded call | new (T1) |
| `TestResultStringMasksEnv` | Env shows as keys with every value masked, a key needing quotes is quoted, no keys prints no env part | new (T1) |
| `TestResultStringStdinIsACount` | Stdin shows as a byte count, 0 for an empty body, nothing for -1; no argv, and stdin with env | new (T1) |
| `TestErrorIsKind` | `errors.Is` matches an `Error`'s kind and no other, through wrapping; a plain failure matches none | new (T1) |
| `TestErrorUnwrapKeepsCause` | `context.Canceled` and a `*fs.PathError` stay reachable through an `Error`; no cause unwraps to nil | new (T1) |
| `TestErrorExitCodeFeedsChildStatus` | A marked `Error` passes its code through `exitcode.ChildStatus`; unmarked it is a failure; -1 passes nothing | new (T1) |
| `TestErrorTextForms` | `Op: cause`, `Op: kind` and the op alone | new (T1) |
| `TestDisplayQuoteIsQuote` | `DisplayQuote` and `Quote` agree on plain, spaced, shell-syntax, tilde, embedded-quote, unprintable and empty tokens | new (T1) |
| `TestPrintable` | Controls (C0, DEL, C1, NEL, CR, newline) and format characters are dropped, text kept | `inspect.TestPrintable` (containercli/inspect), rows kept, NEL, CR and newline added |
| `TestPrintableLines` | The same, with newline and tab kept | new (T1) |

### runner/runnertest, runnertest_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestFakeZeroValue` | A zero Fake answers with the zero Reply, records, and is a `runner.Runner` | new |
| `TestFakeRecordsCallsInOrder` | Argv, stdin, env, the writers and the Attach flag are recorded in order | new |
| `TestFakeCopiesItsInputs` | The record survives the caller reusing its slices and a test editing `Calls`; empty stdin stays non-nil | new |
| `TestFakeWritesScriptedStreams` | Scripted output reaches `Combined`, `Split` and `Output`; nil writers discard | new |
| `TestFakeSeq` | Replies by position, the zero Reply past the end, immune to later edits | new |
| `TestFakeFailOn` | Fails a call by argv token, not by stdin | new |
| `TestFakeFailOnMatchesWholeTokens` | `FailOn("rm")` fails a call with an `rm` token and leaves a call whose token only contains it (`--format`, `--format=rm`) alone | new (AB) |
| `TestScriptTakesAFunctionLiteral` | The named `Script` type assigns from and to a plain function literal, and `Seq`, `FailOn` and `Match` results are `Script`s | new (AB) |
| `TestFakeContextScript` | `ContextScript` answers `Run` in place of `Script`, sees the call's context (a value and a cancel), runs outside the lock, and is not asked for `Attach`, which still goes to `Script` | new (AB) |
| `TestFakeNoAttach` | With `NoAttach` set, `Attach` records the call and fails with an error naming it, without asking `Script` and whatever files it was handed; `Run` is unaffected | new (AB) |
| `TestCallHasTokenAndHasTokens` | Whole tokens only, a fragment does not match; `HasTokens` wants the order but not adjacency; no tokens is true; a repeated token needs two matches | new (AB) |
| `TestMatch` | The first matching rule answers, a call no rule matches goes to `rest`, a nil `rest` gives the zero `Reply`, and the rules are copied | new (AB) |
| `TestRecorder` | Each stream is kept apart, `All` joins them in the order of the writes, the zero value is ready, a `Write` copies its bytes, and a `Fake` writes to it in order | new (AB) |
| `TestRecorderConcurrentStreams` | Two goroutines write the two streams at once and every byte is accounted for; meaningful under `DEV_RACE=1` | new (AB) |
| `TestFakeAttach` | Attach returns the scripted code and error | new |
| `TestFakeRefusesWhatExecRefuses` | Refused calls, including a done context, reach neither the record nor the Script | new |
| `TestFakeScriptMayReadCalls` | A Script may call `Calls` without deadlock | new |
| `TestFakeConcurrentUse` | Concurrent calls are each recorded once; meaningful under `DEV_RACE=1` | new |
| `TestCallHasAndString` | `Has` matches inside tokens; `String` quotes as Echo does | new |
| `TestFakeRunReplyCodeIsExitStatus` | A `Run` reply with a `Code` and no `Err` fails with an error carrying `ExitCode()`, read by `exitcode.ChildStatus`; `Err` wins over `Code`; a zero `Code` succeeds | new (T1) |
| `TestFakeSetup` | `Setup` passes the fake and the two writers through unchanged, passes `Check`, and the call records the same writers | new (T1) |
| `TestAssertResult` | A matching `Result` passes; a different argv fails once and shows both | new (T1) |
| `TestSeqThen` | Call n gets `replies[n]`; a call past the end goes to `rest` with the same n and call; a nil `rest`, or no replies, gives the zero `Reply`; the replies are copied | new (step 5, Part M) |
| `TestCallStreamed` | A call recorded with `os.Stdout` is streamed, also when read after `os.Stdout` was swapped for a pipe and back; a buffer, no writer, `os.Stderr`, an attached call and a hand-built `Call` are not | new (step 5, Part M) |
| `TestByKind` | Captured, streamed and attached calls go to their own script, each counting from zero whatever n the caller passes; a nil script gives the zero `Reply` | new (step 5, Part M) |
| `TestByKindOnAFake` | A `Fake` sends `Run` with a buffer, `Run` with `os.Stdout` and `Attach` to the three scripts, and `Call.Streamed` reads the record the same way | new (step 5, Part M) |
| `TestByKindConcurrent` | Concurrent calls of one kind each get a distinct count; meaningful under `DEV_RACE=1` | new (step 5, Part M) |
| `TestCallNameAndArgs` | The program and its arguments; nothing for a call with no argv, and no arguments for a call with only a program | new (step 5 follow-up, Part M) |
| `TestCallKindAndCaptured` | A `Fake` records every way a call can run, and `Kind` names it (`captured`, `captured+stdin`, `streamed`, `streamed+stdin`, `streamed+env`, `streamed+stdin+env`, `captured+env`, `attached`, `attached+env`; an empty stdin counts); `Captured` is true for a `Run` neither streamed nor attached; a hand-built `Call` is captured | new (step 5 follow-up, Part M) |
| `TestCallHasPrefix` | The argv starts with the tokens, whole tokens only; no tokens is true; more tokens than the argv is false | new (step 5 follow-up, Part M) |
| `TestFakeLast` | The last recorded call as a copy, the zero `Call` when none | new (step 5 follow-up, Part M) |
| `TestFakeDump` | One numbered line per call from 0 with its kind and quoted argv; stdin and env are never shown; no calls give an empty text | new (step 5 follow-up, Part M) |
| `TestSameCalls` | `Argv`, `Stdin` and `Env` are compared in order, the writers and the kind are not; another length, order, argv, stdin or env differs; nil and empty are alike | new (step 5 follow-up, Part M) |
| `TestExit` | The error has the test's message and the status, read by `exitcode.ChildStatus` once marked and by `errors.As` through a wrapper | new (step 5 follow-up, Part M) |
| `TestAsExit` | nil stays nil; an error that carries a status, from `Exit` or `exitcode.Exited`, wrapped or not, is returned as it is; any other is exit 1 with its text that wraps it, so `errors.Is` and `Unwrap` reach the cause, and `Exit` wraps nothing | new (step 5 follow-up, Part M) |
| `TestFail` | The text goes to both streams and the error carries a status; a plain error is exit 1 and keeps its cause for `errors.Is`; a nil error is a failure by `Code` 1 | new (step 5 follow-up, Part M) |
| `TestFailFrom` | Calls before `from` answer as `rest` does (the zero `Reply` with a nil `rest`), every call from `from` on fails with the text of `err` | new (step 5 follow-up, Part M) |
| `TestFakeCallsWith` | The recorded calls that hold every token in order, in arrival order; no match gives none and no tokens gives every call; the result is a copy | new (step 5, Part M) |

### containerart/compose

#### compose_test.go

An internal test package, for the shipped helpers.

| Test | What it covers | Source |
| --- | --- | --- |
| `TestComposeQuoteEscapes` | `$` doubled, quotes and backslashes escaped | A `internal/dockergen/dockergen_test.go`, re-targeted from `composeQuote` to `Quote` |
| `TestEscape` | Every `$` doubled, `$$` included; text with no `$` unchanged | new |
| `TestQuoteMatchesBothTools` | Byte-identical to both tools' old forms, kept as inline copies (B's `%q` of `composeEscape`, A's `composeQuote`); YAML 1.1 names such as `yes` and `0123` come out quoted | new |
| `TestQuoteEscapesUnprintable` | Newline, tab, ESC, U+2028 and U+FEFF are written as YAML escapes; printable non-ASCII stays as it is | new |
| `TestFlowList` | Empty, a healthcheck probe, and a `$` and quotes escaped | new |
| `TestPostureBytes` | The posture block is the five lines both tools write today | new |
| `TestServiceSecrets` | B's golden long-syntax lines; nothing for no secrets | new |
| `TestTopSecrets` | B's golden environment-provider lines; nothing for no secrets | new |

#### fixtures_test.go, testdata

No test of its own. `fixtures_test.go` holds the seven `compose.File` fixtures (`fixtureAFull`, `fixtureAMinimal`, `fixtureBPrimary`, `fixtureBHost`, `fixtureEdges`, `fixtureBridgeLean`, `fixtureHostsCPU`), the marker `hunter2` and the golden reader. The seven goldens in `testdata/` (`a_full`, `a_minimal`, `b_primary`, `b_host`, `edges`, `bridge_lean`, `hosts_cpu`) are written by hand from the plan's tables and reviewed in the diff; there is no update switch. They are shaped like the files of A (`solmq-conn-util`) and B (`solace-util`), with no import of either tool.

#### file_test.go

An external test package (`compose_test`), so it can import `artifacttest`. Each refusal row is built around the marker `hunter2` and asserts the message holds neither it nor the whole input (S8), except for echoed names and fixed-list words.

| Test | What it covers | Source |
| --- | --- | --- |
| `TestRenderGolden` | The seven fixtures render to their goldens byte for byte, twice to the same bytes, ending in exactly one LF with no CR | new (R3b); goldens shaped like A `internal/dockergen` and B `internal/render` files |
| `TestRenderArtifactChecks` | Each golden passes `CheckComposePosture`, `CheckSecretTargets`, `CheckAbsent` over `Widening()` and over `HostNetwork()` (`b_host` asserts its one `network_mode: host` line instead), and holds `posture.ComposeLines` exactly once | new (R3b) |
| `TestRenderConfigsAreSecrets` | Every compose fixture writes each config as a `secrets:` entry read from its variable, after the Spec's secrets, at the top level and in the service; no `configs:` key at either level, no `content:` and no config text in any document | new (plan AJ) |
| `TestRenderKeyOrder` | With every field set the service keys come in the order of draft 5.3, with `cpus` after `mem_limit` and `extra_hosts` after `ports`, and the document keys in the order `name`, `services`, `networks`, `secrets` | new (R3b); plan AG; changed (plan AJ) |
| `TestRenderZeroValuesWriteNothing` | Each optional field at its zero value leaves its key out, `cpus` and `extra_hosts` included; no `TZ`, digest label, `start_period`, top-level `secrets:` (which holds the configs too); an empty `Network` writes the project network | new (R3b); plan AG; changed (plan AJ) |
| `TestRenderPortsLeftOutUnderHostAndNone` | `host` and `none` drop the ports with no error, `bridge` and empty keep them; each writes its network line, and only the empty network writes the project network | new (R3b) |
| `TestRenderMountOptions` | `ro`, `ro,Z`, `ro,z`, `Z`, `z` and no suffix, joined with a comma after one colon | new (R3b) |
| `TestRenderUlimits` | Equal soft and hard writes the integer (`-1` included), unequal writes the `soft` and `hard` map, order kept; a soft above a hard is a `*workload.FieldError` at `ulimits[0]` | new (R3b) |
| `TestRenderCPUAndExtraHosts` | `cpus` is a bare number right after `mem_limit`; `extra_hosts` follows `ports` with one quoted `name:ip` per host name, an IPv6 address bare and `host-gateway` as the word, and stays under the host network, which drops the ports; a Kubernetes quantity or a leading zero for the CPU count, a bad address, a host name listed twice and a port name are refused at their field and nothing is written | new; plan AG |
| `TestRenderRestartWords` | Empty writes `"always"`; `"no"`, `"unless-stopped"` and `"on-failure:3"` are quoted; a bad word is refused and not echoed | new (R3b) |
| `TestRenderLabels` | Five identity labels, the tool's labels, a `Var` label as `"${VAR:-}"` with a single `$`, the digest last and closing the service, keys quoted (`"123"`), `$` doubled in values | new (R3b) |
| `TestRenderCollectsEveryProblem` | A bad project, image, environment name, denied extra and writer-refused extra come back as five lines of one joined error with nothing partial; `errors.As` reaches a `*workload.FieldError` and a `*writer.Error` | new (R3b) |
| `TestRenderErrorPrefix` | `compose: service "NAME": ...` for a good name, `compose: service: ...` for a bad one (name not shown), `compose: project: ...` for the project | new (R3b) |
| `TestRenderRefusesNeverEchoesFreeText` | The marker in an environment value, config text, label value, image part, pull policy, project, an extra's text and an extra's key is refused and absent from every message | new (R3b) |
| `TestRenderNamesFollowTheComposeSpec` | Secret and config names starting with `_`, `.` or `-` (such as `_GEN_SOLACE_PASSWORD`) render as quoted secrets keys and read as absolute targets; 254 characters, a space, a slash, a colon and an empty name are refused for both with nothing rendered and no name echoed | new (step 2) |
| `TestValidProject` | Lower-case letters, digits, `_` and `-`; empty, a leading `-` or `_`, upper case, a dot, a space, `/`, `$`, a line break and non-ASCII refused | new (R3b) |
| `TestRenderProjectErrorNotEchoed` | An empty project and one holding the marker are one `*workload.FieldError` at `project` that says the value is not shown | new (R3b) |

#### extras_test.go

An external test package (`compose_test`), as `file_test.go`.

| Test | What it covers | Source |
| --- | --- | --- |
| `TestExtrasPosition` | Extras sit after `ulimits` and before `networks` (or `network_mode`), in the order given | new (R3b) |
| `TestExtrasAEntrypointCommandTmpfs` | A's three keys as P4 shows them: `entrypoint`, `command` and `tmpfs` are block lists with their dashes at the key's indent, `$` doubled | new (R3b); A `internal/dockergen` `entrypoint`, `command`, `tmpfs` |
| `TestExtrasDenied` | Every key of `posture.ComposeExtraKeys()` refused with its group sentence and echoed, `shm_size` and `ulimits` included; a Spec field and an extra of one name are one clear error, not the writer's duplicate-key error | new (R3b) |
| `TestExtrasAllowed` | Keys not on the list pass, `x-` keys and A's `entrypoint`, `command` and `tmpfs` among them | new (R3b) |
| `TestExtrasKeyGrammar` | An empty key says so; a key with a space, `$`, a control character, a leading digit or a YAML boolean word is refused by the writer with the key shown as `?` | new (R3b) |
| `TestExtrasDuplicateKey` | A plain key twice names the key and both positions; a refused key twice is reported without the key; a denied key twice is two denials | new (R3b) |
| `TestExtrasRefuseInterpolation` | An `Interp` bare and nested in a map and a list is refused; text holding `${...}` is written with `$` doubled | new (R3b) |
| `TestExtrasEmptyAndBadNodes` | An empty map or list, a nil value, invalid UTF-8 and a list in a list are refused by the writer, with nothing partial beside a good extra | new (R3b) |

#### teardown_test.go

Package `compose`; the golden is `testdata/teardown.golden`.

| Test | What it covers | Source |
| --- | --- | --- |
| `TestTeardownGolden` | The project and one service by name, byte for byte; the same bytes twice, one final LF, no CR | new (step 3) |
| `TestTeardownRefusals` | A bad project, a bad service or both are refused with nothing written, each problem named once, no value echoed | new (step 3) |

### containerart/quadlet

#### quadlet_test.go

An internal test package, for the shipped helpers.

| Test | What it covers | Source |
| --- | --- | --- |
| `TestSystemdEnvEscapes` | `%` and `$` doubled, the whole assignment quoted, quotes and backslashes escaped; the plain `-Xmx1g` row now expects the quoted form, since A adopts B's always-quote policy | A `internal/podmangen/podmangen_test.go`, re-targeted from `systemdEnv` to `Environment` |
| `TestQuadletEscape` | Backslash, quote, percent and dollar escaping | B `internal/render/render_test.go`, re-targeted from `quadletEscape` to `Escape` |
| `TestEscapePercent` | Only `%` is doubled | new |
| `TestEscapeWritesControlsAsCEscapes` | Newline, CR, NUL, ESC and DEL become C escapes; tab and UTF-8 pass through; a newline cannot add keys to the unit | new |
| `TestEnvironmentIsAlwaysQuoted` | B's golden lines; an empty value stays an assignment | new |
| `TestSecretLine` | The mount line, with `%` doubled in the name and the target | new |
| `TestPostureBytes` | The two lines both tools write today | new |

#### fixtures_test.go, testdata

No test of its own. `fixtures_test.go` holds the seven `quadlet.Unit` fixtures (`fixtureAFull`, `fixtureAMinimal`, `fixtureBPrimary`, `fixtureBHost`, `fixtureEdges`, `fixtureLeanRootful`, `fixtureHostsCPU`), each with the podman release its keys are held to, the marker `hunter2` and the golden reader. The seven goldens in `testdata/` (`a_full`, `a_minimal`, `b_primary`, `b_host`, `edges`, `lean_rootful`, `hosts_cpu`) are written by hand from the plan's tables and reviewed in the diff; there is no update switch. The digest line of `a_full`, `a_minimal` and `b_primary` was computed once with `sha256sum` over the file with that line removed, and `TestDigestOfGolden` recomputes it. They are shaped like the units of A (`solmq-conn-util`) and B (`solace-util`), with no import of either tool.

#### unit_test.go

An external test package (`quadlet_test`), so it can import `artifacttest`. Each refusal row is built around the marker `hunter2` and asserts the message holds neither it nor the whole input (S8), except for echoed names and fixed-list words.

| Test | What it covers | Source |
| --- | --- | --- |
| `TestRenderGolden` | The seven fixtures render to their goldens byte for byte, twice to the same bytes, ending in exactly one LF with no CR; `File.Name` and `File.Service` | new (R4); goldens shaped like A `internal/podmangen` and B `internal/render` units |
| `TestRenderArtifactChecks` | Each golden passes `CheckQuadletPosture`, `CheckSecretTargets`, `CheckQuadletKeys` at its floor, `CheckAbsent` over `Widening()` and over `HostNetwork()` (`b_host` asserts its one `Network=host` line instead), and holds `posture.QuadletLines` exactly once in `[Container]` | new (R4) |
| `TestRenderLineOrder` | With every field set the `[Container]` keys come in 19 positions, the 18 of the R4 plan and `AddHost` (`PodmanArgs` is one position of three lines: memory, `--cpus`, CPU list; `AddHost`, one per host name, is the next), `[Unit]` and `[Service]` and `[Install]` keys in order, sections in order, labels as identity, tool, digest | new (R4); plan AG; changed (plan AI) |
| `TestRenderZeroValuesWriteNothing` | Each optional field at its zero value removes exactly its keys, `--cpus` and `AddHost=` included; an empty `Restart` writes `always` and an empty `Network` writes `private` | new (R4); plan AG; changed (plan AI) |
| `TestRenderNetwork` | Empty writes `private`, each of the six words is written as it is; `host` and `none` drop the ports with no error; an unknown word is refused | new (R4) |
| `TestRenderPostureAndReadOnly` | The posture lines, then `ReadOnly=true` for `RootReadOnly`; `RootWritable` writes no `ReadOnly`; `RootUnset` is a `*workload.FieldError` at `root` | new (R4) |
| `TestRenderResources` | `PodmanArgs` memory, then `--cpus`, then cpuset, each alone, then `ShmSize`; no `Memory=` key in any output or golden; a bad memory, a bad CPU list and a CPU count that is a Kubernetes quantity, zero or holds text refused at `cpu` | new (R4); B `podman_quadlet_primary.golden`; plan AG |
| `TestRenderExtraHosts` | One `AddHost=name:ip` per host name, in the given order, after the CPU list and before `ShmSize`, IPv6 bare and `host-gateway` as the word, also under the host network; a bad address, a host name listed twice and a port name are refused at their field and nothing is written | new; plan AG; changed (plan AI) |
| `TestRenderUlimits` | One value when soft equals hard, `-1` as `-1` in `Ulimit=` and `infinity` in `Limit*=`, `soft:hard`, `1024:-1` and `1024:infinity`; the 13 accepted names against an explicit `Limit*` list; given order; `nice`, `rtprio` and `rttime` refused | new (R4) |
| `TestRenderMountOptions` | `:ro`, `:ro,Z`, `:ro,z`, `:Z`, `:z` and no suffix; `%` doubled in the source | new (R4) |
| `TestRenderSecretsAndConfigs` | Secrets then configs in order, `%` doubled in the target, no `mode=`, the config content in neither the unit nor an error, a shared Secret and Config name and a target with a comma refused | new (R4) |
| `TestRenderRefusesANameThatStartsWithAnUnderscore` | A secret or config named `_GEN_...` is refused on quadlet at `secrets[0].name` or `configs[0].name`, with the zero File | new (step 2) |
| `TestRenderHealth` | Argv joined by one space, `<n>s` times, start period only above 0, `%` doubled, a token with whitespace or a shell character refused at `health.test[N]` and not echoed | new (R4) |
| `TestRenderEnvironmentAndLabels` | `TZ` first; each assignment quoted whole with `\`, `"`, `%` and `$` escaped; three labels when `Solution` and `DevelopedBy` are empty; `Label.Var` refused on quadlet | new (R4) |
| `TestRenderHeaderAndSections` | The header names `Identity.Tool`, has no version and no blank line before `[Unit]`; `Rootful` false and true; `[Service]` written with no limits | new (R4) |
| `TestRenderDescription` | Empty, a line break and another control character are a `*workload.FieldError` at `description`; `$` and a trailing backslash a `*writer.Error`; `%` doubled | new (R4) |
| `TestRenderCollectsEveryProblem` | A bad image, description, denied extra and writer-refused extra come back as four lines of one joined error with the zero `File`; `errors.As` reaches both error types | new (R4) |
| `TestRenderErrorPrefix` | `quadlet: unit "NAME": ...` for a good name, `quadlet: unit: ...` for a bad one, the name not shown | new (R4) |
| `TestRenderRefusesNeverEchoesFreeText` | The marker in an environment value, config text, label value, image part, pull policy, health token, description, an extra's value and an extra's key is refused and absent from every message | new (R4) |
| `TestFileMode` | `quadlet.FileMode` is `0o600` | new (R4) |

#### extras_test.go

An external test package (`quadlet_test`), as `unit_test.go`.

| Test | What it covers | Source |
| --- | --- | --- |
| `TestExtrasPosition` | Extras are the last `[Container]` lines, after the `Health*` keys, in the order given | new (R4) |
| `TestExtrasTmpfsAndRepeats` | `Tmpfs=` passes; a repeated key (`Tmpfs=`, `DNS=`) is written each time in order with another key between; `%` doubled | new (R4); changed (plan AG) |
| `TestExtrasDenied` | Every key of `posture.QuadletExtraKeys()` refused with its group sentence and echoed, in lower, upper and mixed case, `ShmSize`, `Ulimit` and `ServiceName` included, and `addhost` among the keys on the list; a Spec field and an extra of one name are one clear error, and an `AddHost` extra is one clear error with nothing rendered | new (R4); changed (plan AG) |
| `TestExtrasAllowed` | `Tmpfs`, `Exec`, `Entrypoint` and `Notify` pass and are written | new (R4) |
| `TestExtrasKeyGrammar` | An empty key and a key with `=`, whitespace (a no-break space included) or a control character are refused and the key is not shown | new (R4) |
| `TestExtrasValueGrammar` | Whitespace, a quote, a backslash or `$` refused with the key named and the value not; a line break cannot start another key or section; `%` doubled | new (R4) |

#### digest_test.go

An external test package (`quadlet_test`).

| Test | What it covers | Source |
| --- | --- | --- |
| `TestDigestIsHashOfUnitWithoutDigestLine` | Removing the one digest `Label` line from `Content` and hashing the rest gives `File.Digest`, 64 lower-case hex characters, and the line holds it | new (R4) |
| `TestDigestWithoutKey` | No key, no digest line, and `Digest` is the hash of `Content` | new (R4) |
| `TestDigestIndependentOfKeyAndEnvVar` | Two keys, and `DigestLabel.EnvVar` set and empty, give one `Digest`; the digest line is the last label and the only line that differs | new (R4) |
| `TestDigestMovesWithEveryInput` | The image tag, an environment value, a secret name, a mount, a label value, an extra, the description and `Rootful` each change `Digest`; the same unit twice gives the same bytes | new (R4) |
| `TestDigestDeterministic` | 20 renders give one byte string, and a changed `TZ` between two renders changes nothing | new (R4) |
| `TestDigestOfGolden` | For `a_full`, `a_minimal` and `b_primary` the digest line in the file equals the hash of the file without that line | new (R4) |

#### read_test.go

Package `quadlet`.

| Test | What it covers | Source |
| --- | --- | --- |
| `TestSecretNames` | The names of the `[Container]` section's `Secret=` lines in unit order, once each, `%%` read back; comments, other sections, other keys and an empty name skipped; none gives nil | new (step 3) |
| `TestStaleSecrets` | The previous unit's secrets the next one does not mount, in the previous unit's order; nothing for a first deploy, the same unit, or a next unit that only adds | new (step 3) |

### containerart/artifacttest, artifacttest_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestWideningIsTheUnionOfBothTools` | Every token either tool forbade (inline copies of both lists) is still caught; the compose and quadlet spellings of host networking are not; each call returns a new slice | new; changed (step 2) |
| `TestWideningKeysAreDenied` | Every `Widening()` token that is a compose or quadlet key name is denied by `internal/posture`, and every other token (the host-network flags included) is named as a value, a flag or a spelling with no key, so a new token must be placed | new (R2); changed (step 2) |
| `TestHostNetwork` | Every spelling is caught, the `PodmanArgs=` flags and a case variant included; the compose and quadlet spellings stay first and second; the clean shapes carry no widening or host-network token | new |
| `TestWideningCatchesHostNetworkFlags` | `--network=host`, `--network host`, `--net=host`, `--net host` and a case variant on a `PodmanArgs=` line are caught by `Widening()`; `Network=host`, `Network=pasta` and `--network=bridge` are not | new (step 2) |
| `TestCheckAbsent` | Spacing, quoting and case variants and the podman flags a `PodmanArgs=` line can carry are caught, every token found is named once, and an empty token is refused | new |
| `TestCheckComposePosture` | Missing, doubled (counted by the first line, so adjacent copies are caught), deeper-indented, incomplete and the deprecated `:` spelling fail; the whole block must appear exactly once, which is stricter than B's `Contains` check on `security_opt` | new |
| `TestCheckQuadletPosture` | A line in `[Service]`, after `[Install]` when there is no `[Service]`, doubled or missing fails | new |
| `TestCheckQuadletKeys` | Each tool's shape passes at its own floor; a newer key, an unknown key and a line with no `=` fail; `ReadOnly`, `Tmpfs` and `Pull` pass at 4.4, 4.5 and 4.6 and fail one release below; comments, blank lines and other sections are not read | new; changed (R4); the release table is B's `quadletKeysByRelease` (`internal/render/render_test.go`) plus `Label`, and `ReadOnly`, `Tmpfs` and `Pull` read from podman's source |
| `TestCheckQuadletKeysAddHost` | A unit with an `AddHost=` line is refused at 5.2, naming `AddHost` and 5.3, and passes at 5.3 | new; plan AI |
| `TestCheckQuadletKeysBadFloor` | A floor that is not MAJOR.MINOR is an error | new |
| `TestCheckSecretTargetsCompose` | Relative, missing and short-syntax targets fail; a quoted absolute target passes; a content block is not read; a flow list and a block with no item fail rather than pass unread; items at the key's own indent are read like items at indent 6, so a relative or short-syntax target there fails, and a line between `source:` and `target:` is passed over; CRLF is read | new; changed (plan AG) |
| `TestCheckSecretTargetsQuadlet` | No `target=`, a bare name and a relative target fail, with LF or CRLF endings | new |
| `TestCheckKubernetesOwnership` | The five labels in `Identity.Labels` order and the lib annotation (then version when set) are required on every document; a missing, extra, reordered or wrong label or annotation, an empty stream and an unmatched `Kind/name` exemption fail; an exempt document must carry none; a Pod may carry more labels after the five, a controller may not | new (R5a); changed (R5b) |
| `TestCheckKubernetesOwnershipReadsMetadataOnly` | Label-like and annotation-like text in a block scalar or deeper in a spec is not read as metadata | new (R5a) |
| `TestAssertReportsWithTheName` | Each Assert fails once, naming and showing the artifact | new; changed (R5b, step 2) |
| `TestAssertPassesQuietly` | The clean shapes report nothing, `AssertNetwork` and the compose and quadlet ownership asserts on M's goldens included | new; changed (R5b, step 2) |
| `TestCheckNetworkComposeGoldens` | Every compose golden states the network it was built with (the default, `bridge`, `host`, and `none` from `b_host` with its mode swapped) and no other word | new (step 2) |
| `TestCheckNetworkQuadletGoldens` | Every quadlet golden states its network (`Network=private` is the default and the word `private`, `host`, `pasta`), and `bridge`, `slirp4netns` and `none` come from `a_full` with its line swapped; no other word passes | new (step 2) |
| `TestCheckNetworkFailures` | No network, two (both compose forms, two modes, two `Network=` lines), a flow `networks:` list, another or longer list, a mode for the default, a list for a word, a `Network=` outside `[Container]`, the top-level `networks:` alone, and a want that is not a word of the sink are reported; CRLF is read | new (step 2) |
| `TestCheckOwnershipGoldens` | Every compose and quadlet golden carries the ownership of the identity it was rendered for (full and lean, with the tool's own labels after); another identity fails each | new (step 2) |
| `TestCheckComposeOwnershipFailures` | No labels, a changed value, swapped labels, a missing label, a later label under `app.kubernetes.io/managed-by`, `services.solace.com/` or `deploy.solace.com/` and two `labels:` blocks fail naming keys and never a value; a later tool label, CRLF pass; labels below service indent are not read | new (step 2) |
| `TestCheckQuadletOwnershipFailures` | The same rows for `Label=` lines: none, a changed value (quoted and bare), swapped, missing, a later `deploy.solace.com/` label, and `Label=` outside `[Container]`; CRLF passes | new (step 2) |
| `TestOwnedLabelPrefixesAreMs` | The prefixes refused in a later label are the first three of `workload.ReservedLabelPrefixes()` and cover every identity label | new (step 2) |
| `TestCheckKubernetesPosture` | Per pod spec: the automount line at its depth, the pod security context ending with seccomp, and one container security context beginning with the container lines in every `containers` and `initContainers` item; a missing, doubled, shifted, incomplete or misplaced block fails, the first of two containers in one list included, and a stream with no `containers:` line is reported; two documents are read separately | new (R5b) |
| `TestCheckKubernetesPostureDepths` | A hand-written Deployment, CronJob and Pod pass at depths 6, 10 and 2 and fail with the block shifted by two | new (R5b) |
| `TestKubernetesWidening` | Every Kubernetes widening token is caught in a document carrying it and none appears in a clean one; each call returns a new slice | new (R5b) |

### containerart/kubernetes

External test package (`kubernetes_test`). Every refused value is built around
the marker `hunter2`. The goldens are hand-written and assume an unstamped
`internal/libver`, so the lib annotation reads `go-deploy-devel`.

#### fixtures_test.go, testdata

Shared fixtures and helpers, no tests. Goldens: `a_secrets`, `a_storage`,
`b_secrets`, `b_operator`, `b_custom` and `refs` (R5a), then `a_deployment_full`,
`a_deployment_minimal`, `a_deployment_image_user`, `edges_deployment`, `statefulset`,
`replicaset`, `daemonset`, `job`, `cronjob` and `pod` (R5b), and `hosts_deployment` (plan AG),
each `.golden`. R5b goldens were derived by hand from the plan tables, not from the builder.

#### manifest_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestRenderGolden` | Each of the seventeen manifests matches its golden byte for byte, twice, with the right number of documents | new (R5a); changed (R5b, plan AG) |
| `TestRenderConfigsAreSecrets` | No golden holds a `configMap` volume or a ConfigMap document; each config volume is a `secret` volume of mode 0400 beside a `subPath` mount | new (plan AJ) |
| `TestRenderOrderAndJoin` | Documents come out in the order given, joined by `---`, with one final newline | new (R5a) |
| `TestRenderCollectsEveryProblem` | Problems in several documents are all reported and nothing is rendered | new (R5a) |
| `TestRenderErrorPrefix` | Each message starts `kubernetes: KIND "NAME": ` | new (R5a) |
| `TestRenderDuplicates` | The same kind, namespace and name twice is refused, Raw and Custom included | new (R5a) |
| `TestRenderRefusesNeverEchoesFreeText` | An empty manifest, a bad owner and a nil document are refused, and the marker is never shown | new (R5a) |

#### meta_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestMetaOrder` | name, namespace, labels, annotations in that order | new (R5a) |
| `TestOwnershipLabels` | The five labels, then the lib and version annotations, then the tool's own | new (R5a) |
| `TestAnnotations` | Label-key grammar, a repeated key, a bad value and a reserved prefix refused | new (R5a) |
| `TestUnownedWritesNothing` | An unowned document carries no labels or annotations | new (R5a) |
| `TestNameRules` | Subdomain, label, service and vendor name rules, and cluster against namespaced scope | new (R5a) |

#### secret_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestSecretDataOnly` | Data only, keys sorted and quoted, values base64 | new (R5a) |
| `TestSecretRefusals` | An empty name, a bad data key and an oversize value refused | new (R5a) |
| `TestTLSSecret` | Type `kubernetes.io/tls`, `tls.crt` and `tls.key` | new (R5a) |
| `TestRegistrySecret` | The dockerconfigjson payload, a named registry, `Unowned`, and a username with a colon refused | new (R5a) |
| `TestDockerHubKey` | The Docker Hub registry key | new (R5a) |

#### objects_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestNamespace` | Name only, owned labels and annotations | new (R5a) |
| `TestConfigSecret` | The config Secret is an Opaque Secret with `data` only: sorted keys, base64 values, no text and no `Config.Name` in the clear; duplicate keys, an unusable basename, a bad config and no config refused | new (R5a); changed (plan AJ) |
| `TestPersistentVolume` | Cluster scope, Retain, NFS and its refusals | new (R5a) |
| `TestPersistentVolumeClaim` | `storageClassName: ""`, volume name, access modes, quantity | new (R5a) |
| `TestService` | Type words, selector, ports, and no name line when none is set | new (R5a) |
| `TestServicePortsGolden` | A Service with two named ports writes each entry as name, port, targetPort and then the protocol when stated, byte for byte as `testdata/service_ports.golden` | new (plan AF) |

#### custom_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestCustomBody` | A custom resource's spec written under `spec`, keys quoted where needed | new (R5a) |
| `TestCustomRefusesTypedKinds` | The typed kinds, CustomResourceDefinition, ClusterRole and ClusterRoleBinding refused | new (R5a) |
| `TestCustomGrammar` | apiVersion and kind grammar | new (R5a) |
| `TestRawText` | A Raw document must start at its own kind and name | new (R5a) |
| `TestRawInRender` | Raw carries no owner and is joined like the rest | new (R5a) |

#### refs_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestRefsReverseOrder` | Removal order is the reverse of install | new (R5a) |
| `TestRefsNameOnly` | Name and namespace only, nothing else is checked | new (R5a) |
| `TestRefsLeavesOutNamespace` | A Namespace, typed or Raw, is left out | new (R5a) |
| `TestRefsLeavesOutCRD` | A Raw CustomResourceDefinition is left out | new (R5a) |
| `TestRefsAcceptsEmptySecret` | A Secret with no data is accepted | new (R5a) |
| `TestRefsClusterWide` | A PersistentVolume has no namespace | new (R5a) |
| `TestRefsRefusals` | A manifest with nothing left to remove is refused | new (R5a) |

#### objects_list_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestObjects` | Kind, name, namespace, cluster-wide flag and size per document | new (R5a) |
| `TestObjectLimit` | `ObjectLimit` against a document at and above it | new (R5a) |

#### golden_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestGoldenArtifactChecks` | Every golden passes `artifacttest.CheckKubernetesOwnership` with its unowned exemptions; each of the ten workload goldens also passes `CheckKubernetesPosture`, carries no `KubernetesWidening()` token and no `defaultMode: 400` | new (R5a); changed (R5b) |

#### deployment_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestDeploymentGolden` | The five Deployment goldens each hold one apps/v1 Deployment with the owner's labels | new (R5b) |
| `TestPostureBytes` | The smallest Deployment carries the posture lines at the depth of its pod spec, byte for byte | new (R5b) |
| `TestDeploymentLineOrder` | Pod spec, container and Deployment spec keys come in the order of the plan tables | new (R5b) |
| `TestDeploymentZeroValues` | Every optional field at its zero value writes no line | new (R5b) |
| `TestDeploymentRestart` | An empty word and `Always` write no line; `Never`, `OnFailure` and an unknown word are refused | new (R5b) |
| `TestDeploymentReplicasAndSelector` | Replicas below 1, an empty selector, a bad selector key or value and a label repeating a selector key | new (R5b) |
| `TestDeploymentErrorPrefix` | `kubernetes: Deployment "NAME": field` and `errors.As` reaches the `*workload.FieldError` and the `*writer.Error` | new (R5b) |
| `TestDeploymentCollectsEveryProblem` | Replicas, selector, a Spec problem and the CPU are reported together | new (R5b) |
| `TestDeploymentRefusesNeverEchoesFreeText` | The marker in an env value, label, image tag, selector, node selector, init command, health token, extra key, toleration, pull secret and config Secret name is refused and never shown | new (R5b) |

#### pod_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestTemplateConfigRefusals` | Config Secret and volume required with configs and refused without; each name checked; the volume name unique | new (R5b) |
| `TestTemplateVolumeRefusals` | A volume name that is no label, repeats or equals a Secret volume; a bad claim | new (R5b) |
| `TestTemplateMountRefusals` | Unknown volume, relative path, repeated path, a Secret directory and a config target | new (R5b) |
| `TestTemplateCPUAndLiveness` | The CPU quantity of `Spec.CPU` and each liveness bound; a valid probe is written and a zero delay writes no line | new (R5b); changed (plan AG) |
| `TestTemplateReadinessDelay` | A readiness delay above 0 writes `initialDelaySeconds` right after the probe's `exec`, 0 writes no line, and a negative delay or a delay with no health check is refused at `readinessInitialDelaySeconds` | new; plan AG |
| `TestTemplateHostAliasesAndPortNames` | The extra hosts are the pod's `hostAliases`, after `imagePullSecrets` and before `nodeSelector`, an `ip` and its `hostnames` per entry; a port `name` is the first line of its port and an unnamed port writes none; `host-gateway`, a host name listed twice, a port name that breaks Kubernetes' rule and a port name used twice are refused at their field | new; plan AG |
| `TestPlacementRefusals` | Pull secrets, node selector, every toleration branch and an affinity the writer refuses; `Equal` is written for an empty operator | new (R5b) |
| `TestPlacementRunAs` | A stated 0:0 writes `runAsUser` and `fsGroup` | new (R5b) |
| `TestTolerationSecondsZero` | A stated 0 is written | new (R5b) |
| `TestInitRefusals` | Identity, bad Spec, the nine fields with no init form (`cpu` and `extraHosts` among them), a command token, repeated container name and unknown mount volume; a bad Template identity reported once | new (R5b) |
| `TestExtras` | Empty, denied, repeated and writer-refused keys on both lists; extras are written last, a denied key alone is echoed | new (R5b) |
| `TestSecretVolumesProjected` | Secrets of one volume are one projected volume with `defaultMode: 0400` bare and one source per Secret | new (R5b) |
| `TestSecretFailingItsCheckIsLeftOut` | A Secret that fails its own check is reported at its field and declares no volume or directory, so a mount at its directory is not refused too | new (R5b) |
| `TestInitEnv` | An init container writes its own `env:` list, `TZ` first, `$` doubled, before `containers:` | new (R5b) |

#### statefulset_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestStatefulSetOptionalFields` | No `serviceName` or claim when unset; the order of service name, template and claims; a claim with no class writes no `storageClassName` | new (R5b) |
| `TestStatefulSetRefusals` | Service name, each claim field, a repeated claim or one named like a placement, Secret or config volume, a restart word, replicas, selector, an unknown mount volume | new (R5b) |
| `TestStatefulSetName` | A DNS label of at most 52 | new (R5b) |
| `TestStatefulSetClaimMountable` | A mount may name a claim template | new (R5b) |

#### workloads_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestReplicaSetAndDaemonSet` | Replicas on a ReplicaSet and none on a DaemonSet; shared refusals; no `restartPolicy` | new (R5b) |
| `TestPod` | `spec` is the pod spec, restart words as stated, labels after the ownership labels | new (R5b) |
| `TestPodLabelsRefused` | A label repeating an ownership key and a bad label value | new (R5b) |

#### jobs_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestJobRunPolicy` | Nil writes nothing, a stated 0 is written, a negative is refused on both kinds | new (R5b) |
| `TestJobRestartAndHealth` | OnFailure and Never pass; empty, Always and unknown are refused; Health is refused on both kinds | new (R5b) |
| `TestJobLiveness` | A liveness probe is written on a Job | new (R5b) |
| `TestJobName` | A Job name is a DNS label; a CronJob name a DNS subdomain of at most 52 | new (R5b) |
| `TestCronJobSchedule` | Five fields and the seven macros pass; empty, control character, time zone prefix, wrong shape and a stray character are refused and never shown | new (R5b) |
| `TestCronJobConcurrency` | The three policies are written, empty writes none, another is refused | new (R5b) |
| `TestCronJobShape` | `jobTemplate` nesting, the pod spec at depth ten, template metadata only with labels | new (R5b) |

#### cross_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestCrossDocumentConfigSecret` | A workload's config Secret must be a `ConfigSecret` in the manifest, in its namespace, with its keys, and an ordinary Secret of that name does not count; neither an unclean `ConfigSecret` nor an unclean workload is reported twice | new (R5b); changed (plan AJ) |
| `TestCrossDocumentIdentity` | A Spec identity that differs from the owner is refused; a failed owner adds no second report | new (R5b) |
| `TestWorkloadPodLabelsInMetadata` | A controller's Spec labels sit in the template, not in its metadata | new (R5b) |

#### kinds_golden_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestKindGoldens` | The six goldens of the other kinds: bytes, kind, ownership, posture at depths 6, 10 and 2, and the facts each fixture was built for | new (R5b) |

#### stream_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestStreamObjects` | The scan splits at `---` lines at column 0 only, reads `kind:` and the `name:` and `namespace:` under a column-0 `metadata:`, leaves a field it cannot read empty, and counts each document's bytes with its final newline and without the separator | new (T7) |
| `TestStreamObjectsAgreesWithObjects` | For every fixture manifest with no Raw, the scan of the stream `Render` wrote returns the Kind, Name, Namespace and Size, in order, that `Manifest.Objects` returns, with ClusterWide left false | new (T7) |

### containerart/workload

Every refused value in these tests is built around the marker `hunter2`, and each
refusal row asserts the error text repeats neither the marker nor the whole input
(S8). The exceptions are ports, run-as ids and retries, where an out-of-range
number is echoed on purpose and the tests pin that.

#### workload_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestFieldErrorText` | `Error()` reads `field: rule`, and `field "value": rule` when a value is set | new |
| `TestFieldErrorAt` | `At` renames on a copy, leaves the receiver alone and keeps nil nil | new |
| `TestSinkString` | The names the messages use, and an unknown sink | new |
| `TestInvalidSinkIsRefused` | The zero sink, an unknown one and a negative one fail every check that takes a sink | new |
| `TestCheckText` | Control, invisible and invalid UTF-8 refused with an offset and no text | new |
| `TestCheckInlineText` | CR, U+0085, U+2028, U+2029, controls, DEL, C1, U+FEFF and invalid UTF-8 refused; newline, tab and U+FFFD pass; the offset is named | new |

#### image_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestParseImage` | Every accepted form splits into registry, repository, tag and digest and writes back as it came, a 128-character tag included | new |
| `TestParseImageRefuses` | No tag or digest, a host in the repository, bad grammar in each part, a 129-character tag; the reference is never echoed | new |
| `TestImageCheck` | The `TestParseImage` forms built by hand are accepted; a missing tag and digest, an empty repository and a bad part in each of the four are refused with the field `image`, and a part holding the marker is not shown | new (R3a) |
| `TestImageCheckPart` | The part named for each refusal (`registry`, `repository`, `tag`, `digest`; none for a good image), the same verdict and text as `Check`, and no value shown | new (plan AF) |

#### runas_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestParseRunAs` | `uid:gid` including `0:0` and the largest ids; the empty string is not stated | new |
| `TestParseRunAsRefuses` | A bare uid, names, signs, leading zeros, `default`, `image`; an out-of-range number is the only value echoed | new |
| `TestParseID` | One plain decimal id from 0 to 2147483647 | new (plan AF) |
| `TestParseIDRefuses` | Empty, names, signs, leading zeros, spaces, a colon pair and a number too long are refused under field `id` with the value kept out; a number above 2147483647 is refused and is the one value echoed | new (plan AF) |
| `TestRunAsIDs` | Numbers in range are stated, one above 2147483647 is refused | new |
| `TestRunAsRootIsStatedNotEmpty` | A stated `0:0` differs from the zero value (S3) | new |

#### port_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestParsePort` | Bare port and range mean `N:N`, protocols, IPv4 and bracketed IPv6 bind addresses, ports 1 and 65535, a host range with one container port; `String` writes both sides | new |
| `TestParsePortRefuses` | Port 0, 65536, an unequal range size, a container range with one host port, backwards ranges, unbracketed IPv6, bad protocols, signs and leading zeros | new |
| `TestParsePortEchoesOnlyNumbers` | 65536 and 0 are echoed as numbers; text is not | new |
| `TestPortCheck` | Every `TestParsePort` row as a struct is accepted; an empty side, an unequal or backwards range, a bracketed or zoned address, a bad protocol and the marker in each part are refused; a port with a `Name` is accepted, since `Check` does not read the name; a struct that does not read back as itself is refused with its own sentence; only an out-of-range number is echoed | new (R3a); changed (plan AG) |
| `TestValidPortName` | Kubernetes' rule for a container port name: empty passes (no name is written); 16 characters, upper case, a `-` at either end, `--`, digits only and any other character are refused; the name is never echoed | new; plan AG |
| `TestExtraHostCheck` | An IPv4 or IPv6 address with one or several names passes on every sink, `host-gateway` on compose and quadlet; an empty, bad, bracketed or zoned address, no host name and a name that is no DNS subdomain are refused at their field, neither shown; `host-gateway` is refused on Kubernetes by name; an unset sink is refused | new; plan AG; rows modelled on A `internal/validate/validate_resources_test.go` `TestExtraHostsAccepted` and `TestExtraHostsRejected` |

#### words_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestValidRestart` | The words of each sink, `on-failure:N`, the empty word, and Kubernetes taking `Always`, `OnFailure` and `Never` as a union with `always`, `no` and `on-failure` refused (changed in R2: the R1 Kubernetes rows are replaced) | new |
| `TestValidKubeRestart` | P9: every kind against every word, the empty word, the kind named in a refusal, and an unknown kind refused naming the seven kinds | new (R2) |
| `TestValidPullPolicy` | The words of each sink in exact case, the `every_` grammar and its boundaries, `build`, a wrong case and an invalid sink | new (R2) |
| `TestValidPullPolicyEchoes` | `build` is echoed on compose with its own sentence; any other refused word is not | new (R2) |
| `TestValidServiceType` | The three types, `ExternalName` with its own sentence, a wrong case, the empty word as an error, and the marker not echoed | new (R2) |
| `TestValidNetwork` | The words of each sink, the empty word, and Kubernetes refusing every word | new |
| `TestWordListsAreFresh` | The word lists, including the Kubernetes kinds, restart words, quantity suffixes, pull words and Service types, are built per call and cannot be changed through a returned slice | new (R2 adds the new lists) |
| `TestValidKubeRestartEmptyPerKind` | An empty restart word is refused for a Job and a CronJob with the sentence that the API refuses its default for this kind, and accepted for the other five kinds | new (R5b) |

#### names_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestValidDNSLabel` | The label grammar at 63 and 64 characters | new |
| `TestCheckName` | The container name is a DNS label and is not echoed | new |
| `TestValidHostName` | RFC 1123 at the 63 and 253 character limits, underscores and bad labels refused | new |
| `TestValidTimezone` | IANA names, 14 and 15 character parts, POSIX rule strings refused | new |
| `TestCheckComposeVar` | The six names and three prefixes refused in any case and named; an invalid name is not echoed | new |
| `TestValidDNSSubdomain` | Dot-joined DNS labels up to 253 characters; an empty label, a leading or trailing dot, an upper-case letter, an underscore and 254 characters refused | new (R5a) |
| `TestCheckMountSource` | Absolute paths per sink, `C:\x` accepted and `C:\x:y` refused on compose, quadlet's grammar, Kubernetes refused | new |

#### health_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestParseSeconds` | `1m30s` is 90 and `1.5s` is refused; milliseconds, bare numbers and text refused without echo | new |
| `TestHealthCheck` | Each time, retries and token rule per sink, with the field named | new |
| `TestHealthRetriesEchoesTheNumber` | A refused retries count is echoed as a number | new |
| `TestHealthQuadletRefusesShellCharacters` | Every character of Q6's list and whitespace refuse on quadlet and pass elsewhere | new |

#### limits_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestUlimitNames` | The 16 names, as a fresh slice | new |
| `TestParseLimit` | A number, -1, one value for both, soft equal to or below hard; `nice`, `rtprio` and `rttime` refused | new |
| `TestParseLimitRefuses` | Bad shape, unknown names, signs, fractions, `soft > hard` and a soft -1 under a finite hard; only a listed name is echoed | new |
| `TestUlimitCheck` | Kubernetes refused, and a hand-built value is held to the parsed rules | new |
| `TestValidMemoryAndShmSize` | A number with an optional unit in either case on compose and quadlet; `ValidShmSize` still refuses Kubernetes, which has no field (changed in R2: the E12 refusal row goes) | new |
| `TestValidMemory` | E12: the Kubernetes quantity grammar. `512Mi`, `2G`, `1.5Gi`, `129e6` and `4096` pass; `512m`, `1m`, `5u`, `5n`, `Mi`, `1Ti5`, an empty value and the marker are refused | new (R2) |
| `TestValidMemoryKubernetesRefusesBareM` | A bare `m`, `u` or `n` is refused with the message that says to write Mi or M, not m | new (R2) |
| `TestValidCPUSet` | Lists and ranges; backwards ranges, empty items and spaces refused | new |
| `TestValidCPU` | On compose and quadlet a count of 1 to 6 digits with an optional fraction of 1 to 6 digits; zero, a leading zero, a Kubernetes quantity such as `500m` and anything else refused, the value not echoed; on Kubernetes `ValidKubeCPU`'s quantity; an unset sink refused | new; plan AG; rows modelled on A `TestContainerResourcesAccepted` and `TestContainerResourcesRejected` |
| `TestValidKubeCPU` | A whole or fractional CPU count and a millicpu value pass; an empty, signed, exponent, over-long, all-zero or malformed value is refused with the field `cpu` and never shown | new (R5b) |

#### fixtures_test.go

No test functions. It holds the shared fixtures of the R3a tests: `validSpec` (a description that passes on all three sinks, which each row of `spec_test.go` changes one field of), `allSinks`, `wantField` (a refusal names the expected field and never holds the marker) and `fieldsOf` (the `Field` of every `*FieldError` inside an `errors.Join`).

#### labels_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestIdentityCheck` | `Tool` and `Instance` required, `Solution` and `DevelopedBy` optional, 63 and 64 characters, bad edge characters, the marker, `Version` checked on Kubernetes only (D2) and a zero sink | new (R3a) |
| `TestIdentityLabelsOrder` | The five ownership labels in the decided order with their values; an empty solution, developed-by or both left out; a fresh slice | new (R3a) |
| `TestCheckLabelKey` | D3 per sink: A's and B's real keys pass everywhere; two slashes, a 64-character name, an upper-case prefix, a 254-character prefix and a name ending in a dash pass compose and quadlet and are refused on Kubernetes; a space, tab, no-break space, `=`, `$`, control, invisible character, invalid UTF-8 and the empty key are refused; an invalid sink; the key is not echoed | new (R3a) |
| `TestCheckLabelKeyReservedPrefixes` | Each of the ten prefixes, alone, with a suffix and with the marker, is refused on every sink and shown as the prefix only; look-alikes pass; the match is case-sensitive | new (R3a) |
| `TestCheckLabelValue` | Compose and quadlet take any `CheckText` text; Kubernetes takes the 63-character grammar, empty included; the value is not echoed; an invalid sink | new (R3a) |
| `TestReservedLabelPrefixesAreFresh` | The prefix list is built per call | new (R3a) |
| `TestLabelCheck` | Key and value per sink; `Var` with `Value`, `Var` on quadlet and Kubernetes, `PATH`, `DOCKER_X` and a bad name refused; a zero sink | new (R3a) |
| `TestDigestLabelCheck` | The zero value is no digest; compose needs a vetted variable; quadlet ignores it; Kubernetes refuses a set digest; a bad or reserved key; a zero sink | new (R3a) |

#### files_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestMountCheck` | Source per sink, a drive root on compose only, a target that is relative, unclean, has a trailing or doubled slash or a `:`, a relabel outside the three, Kubernetes refusing every mount, no path echoed | new (R3a) |
| `TestSecretCheck` | The name grammar at 253 and 254 characters (a compose name may start with `_`, `.` or `-`, a quadlet or Kubernetes name may not), the Kubernetes DNS parts, the target, the compose `EnvVar` required and vetted, the Kubernetes `Key` and `Volume`, and the fields each other sink ignores (D2) | new (R3a) |
| `TestConfigCheck` | Name (a compose name may start with `_`) and target as for a secret, empty content refused, each `CheckInlineText` character refused with the offset only, `EnvVar` required on compose alone, `Key` on Kubernetes alone | new (R3a); changed (plan AJ) |
| `TestCheckTargets` | Equal targets across the three lists, a secret or config under a mount, a mount under a secret or config, the root mount, a mount inside a mount allowed, `/data` against `/database`, every problem collected and each error naming both fields by index | new (R3a) |
| `TestCheckTargetsNoPathEchoed` | No error holds a path | new (R3a) |
| `TestValidDataKey` | The Secret data key grammar, exported in R5a; `.`, `..`, a slash, a space and 254 characters refused | new (R5a) |
| `TestCheckSecretName` | The store name rule per sink (253 characters, letters, digits, `.`, `_`, `-`; a letter or digit first on quadlet and Kubernetes, any of them first on compose, as the compose spec's key pattern allows; Kubernetes also a DNS subdomain); an unset sink is refused naming the field; the name is never echoed | new (T4); changed (step 2) |
| `TestCheckObjectNameMessagePerSink` | The compose refusal names no first-character or Kubernetes rule; the quadlet and Kubernetes refusals of `_a` name the letter-or-digit rule | new (step 2) |
| `TestQuadletTargets` | A container path with whitespace, a quote, a backtick, a backslash (also trailing), `$` or `,` is refused on quadlet for a mount, a secret and a config at its `.target` field with the path not echoed, and taken on compose and Kubernetes; plain paths, `%` and `@` pass | new (R4) |
| `TestCheckContainerPath` | A clean absolute path with no `:` passes; a relative, unclean, colon or control-character path is refused naming the field it was given, never shown | new (R5b) |

#### spec_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestSpecCheckValid` | The fixture passes on compose, quadlet and Kubernetes | new (R3a) |
| `TestSpecCheckRequired` | An empty identity, name, image, an unset or out-of-range root, each refused on every sink; both root values pass | new (R3a) |
| `TestSpecCheckField` | One row per field and sink, each changing one field of the fixture and naming the one field refused: the Kubernetes refusals of host name, CPU list, shared memory, ulimits, mounts, network, `Var` and digest, the sink-specific words, and a label key that passes compose and quadlet and is refused on Kubernetes; plan AG adds rows for env names with `-` and `.`, a port name on each sink, `cpu` on each sink and beside a CPU list, and extra hosts on each sink (`host-gateway` refused on Kubernetes) | new (R3a); changed (plan AG) |
| `TestSpecCheckDuplicates` | Environment names, `TZ` against `Timezone`, ulimit names, label keys against the digest key and the reserved identity keys, secret and config names (on Kubernetes one Secret with two keys passes and one key twice is refused), a Secret and a Config of one name (refused on quadlet and compose at `configs[N].name` naming the secret by index, accepted on Kubernetes), and the compose variable namespace, which a config variable shares with the secret, digest and label variables; plan AG adds an env name with `.` twice, a port name used twice on Kubernetes, and a host name listed twice across entries or within one (an address may repeat) | new (R3a); changed (R4, plan AG, plan AJ) |
| `TestSpecCheckCollectsEveryProblem` | Several bad fields give one `errors.Join` in order, `errors.As` reaches a `*FieldError`, and no message holds the marker | new (R3a) |
| `TestSpecCheckNoTypedNil` | A good spec returns a nil error interface on every sink | new (R3a) |
| `TestSpecCheckInvalidSink` | A zero, unknown or negative sink is one error and nothing else is checked | new (R3a) |
| `TestSpecCheckNeverEchoesFreeText` | The marker in an environment name or value, an image part, config content, a label key or value, a host name, an identity value, a secret or mount path, a health token, a time zone, a memory value or a port is in no message; plan AG adds a port name, a CPU count, an extra host address and an extra host name | new (R3a); changed (plan AG) |
| `TestSpecCheckFieldPaths` | `identity.tool`, `pullPolicy`, `env["NAME"]`, `secrets[1].target` and `health.startPeriod`, while a direct call keeps `pull-policy`, `shm-size` and `env` | new (R3a) |
| `TestValidEnvName` | The rule for a variable set inside the container takes letters, digits, `_`, `-` and `.`, not starting with a digit, and refuses `.` and a leading `..`; a refused name gets the new rule's hint at `env` and is not shown; `envref.ValidName`, the host-side rule, still refuses `-` and `.` | new; plan AG |
| `TestSpecCheckKubernetesFiles` | On Kubernetes only: a container port with a bind address or a range, a config key empty with an invalid basename or repeated, secrets of one volume in two directories, two volumes in one directory and a secret directory equal to a config target are refused at their own field; each row passes compose and quadlet where it is valid there | new (R5b) |

### containerart/writer

Every refused value in these tests is built around the marker `hunter2`, and each
refusal row asserts the error text repeats neither the marker nor the whole input
(S8). The tests are external (`package writer_test`) and use no network, clock,
environment or file system.

#### error_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestErrorText` | `Error()` reads `path: rule` | new |

#### quote_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestQuote` | Escapes, quotes, tabs, `\u` for a non-printing rune, `$` left alone, invalid UTF-8 as `\xNN` | new |
| `TestQuoteDollar` | Every `$` doubled and none left single | new |
| `TestQuoteMatchesComposeQuote` | `QuoteDollar` writes the bytes `compose.Quote` writes, over a fixed table of vectors | `compose_test.go` `TestComposeQuoteEscapes`, `TestQuoteMatchesBothTools`, `TestQuoteEscapesUnprintable` (inline copies) |

#### node_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestNodeScalars` | `Str`, `StrDollar`, `Int` and `Bool` per dialect, an empty string, a control character | new |
| `TestWord` | A bare word is written only from the closed list; a refused word is not echoed | new |
| `TestInterp` | `"${NAME:-}"` with a single `$`, a bad name refused, Kubernetes refused | new |
| `TestDataKeyQuoting` | S5: `123`, `true`, `NO`, `1e3` and M's own label keys are quoted; Kubernetes data keys may hold a space or `$` | new |
| `TestKeywordKeyKubernetes` | A bare key is plain letters and digits starting with a letter; `yes`, `null`, `Y` and `123` refused | new |
| `TestKeywordKeyCompose` | A bare compose key adds `_`, `-` and `.`; booleans, a leading digit or `_` and `$` refused | new |
| `TestComposeKeyRefusals` | A data key with `$`, a space or a control character refused on compose; empty, control and invalid UTF-8 on both | new |
| `TestEmptyNodes` | An empty map, list or nil value is an error; `EmptyMap` writes `{}`; an empty string is `""` | new |
| `TestMisplacedNodesRefused` | A list in a list, a block as a list item, a bad word as a list item and a key written twice are refused, `image` beside `"image"` included | new |
| `TestInvalidUTF8Refused` | Invalid UTF-8 in `Str`, `StrDollar`, `Seq` and `Block` refused on both dialects | new |
| `TestInterpolates` | A bare `Interp`, and one nested in `Map`, `Seq` and a map inside a list, is found; scalars, `Block`, `EmptyMap`, a tree with none, a nil node and a nil item are not | new (R3b) |

#### yaml_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestMarshalLayout` | Indent, a list's dashes at the indent of its key, a map in a list item with a list or map under its first key, no flow list (a list of scalars, including the health `test`, is a block list), LF only, one final newline; a pod-spec tree on Kubernetes | new |
| `TestMarshalIsDeterministic` | The same tree writes the same bytes, and writing does not change it | new |
| `TestJoin` | One `---` line between documents, one final newline, an empty document and no document | new |
| `TestMarshalCollectsEveryProblem` | Six bad nodes give one joined error of six `*Error` values and no output | new |
| `TestErrorPaths` | The path is built from keys, `["KEY"]`, `[N]` and `document`; a refused key is `?`; no value | new |
| `TestMarshalRootAndDialect` | An unset dialect and a root that is not a Map with an entry are refused | new |

#### block_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestBlockComposeMarkers` | C10: `|-`, `|`, `|+`, a text of newlines only, an empty text, `$` doubled | new |
| `TestBlockIndentIndicator` | `|2`, `|2-` and `|2+` when the first non-empty line starts with a space | new |
| `TestBlockEmptyLinesCarryNoIndent` | An empty line is empty in the file, nested too | new |
| `TestBlockKubernetesNoKeep` | Two or more final newlines become a quoted string; `|` and `|-` as on compose; never `|+` | new |
| `TestBlockRefusals` | Each `CheckInlineText` character refused on both dialects without an offset; newline, tab and U+FFFD pass | new |
| `TestBlockRefusalsMatchCheckInlineText` | The writer's copy of the refused set agrees with `workload.CheckInlineText` on every rune to U+3000, the edges above it and invalid bytes | new |

#### unit_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestUnitQuoted` | `Quoted` writes the bytes of `quadlet.Environment` and `quadlet.Escape`; a newline cannot add a key | `quadlet_test.go` `TestSystemdEnvEscapes`, `TestEscapeWritesControlsAsCEscapes`, `TestEnvironmentIsAlwaysQuoted` (inline copies) |
| `TestUnitBare` | `%` doubled, quotes and backslashes kept (a mid-value backslash passes); a line break, another control character, `$`, a trailing backslash and a bad key refused | new; changed (R4) |
| `TestUnitExtra` | Whitespace, a quote, a backslash or `$` refused with the key named and the value not; a bad key refused and not named | new |
| `TestUnitSections` | Section order whatever the call order, one blank line, none after the last, `[Service]` always, the header comment first and replaceable | new |
| `TestUnitCollectsEveryProblem` | Six problems come back joined with no output and no value | new |

### podman, podman_test.go, client_test.go, secret_test.go, version_test.go, labels_test.go, idmap_test.go, unshare_test.go, compare_test.go, program_test.go

The builder tests (`podman_test.go`) are in package `podman`; the floor tests of plan AI are
added there. The client tests are an external package (`podman_test`, as `systemd`'s are): a
rig is a `Client` over a fake with two buffers as
writers, carrying a rootless session environment. `v47` and `v46` are the fake's replies to the version
read. Lifted names are kept; A's two `...RejectsUnsafeCommand` tests are not lifted, since an unsafe
command no longer reaches the module.

| Test | What it covers | Source |
| --- | --- | --- |
| `TestSupportsReplace` | 4.7 and later, with a `v`, a distribution suffix or a newline; older, short and unparsable versions are not | new; cases from A `internal/runner/runner_test.go` `TestPodmanVersion` |
| `TestCheckFloor` | A version below, at and above the floor 5.3, with a patch level, a `v`, an `-rc` or `-dev` suffix and surrounding space; a newer major passes whatever its minor and an older one fails whatever its minor | new; plan AI |
| `TestCheckFloorBelowNamesBothReleases` | The `*FloorError` holds `5.2` and `5.3` as MAJOR.MINOR only (`5.2.1-rc1` shows no patch or suffix), and its text says the unit may not load and to upgrade podman | new; plan AI |
| `TestCheckFloorUnreadable` | A version that is empty, a word, one number or marker text, and a floor that is empty, a word or one number, are plain errors and no `*FloorError`; the floor is quoted and checked first, and the version text is never echoed | new; plan AI |
| `TestFloorIsReadByCheckFloor` | `podman.Floor` is a release `CheckFloor` reads: it passes itself and refuses 5.2.9 | new; plan AI |
| `TestVersionArgv` | `version --format {{.Client.Version}}`, no stdin or env | new; argv from A `TestPodmanVersion` |
| `TestCreateSecretValueOnlyOnStdin` | Below 4.7: `secret rm --ignore`, then `secret create <name> -` with the value on stdin only and never on argv | new; cases from A `TestPodmanSecretCreateRemovesThenCreatesValueOnStdin` |
| `TestCreateSecretReplaceIsOneCall` | 4.7 and later: one `secret create --replace` with the value on stdin | new; cases from A `TestPodmanSecretCreateReplacesInOneCall` |
| `TestCreateSecretLabelOrder` | `--replace` leads, then the labels in the order given (B's digest label) | new |
| `TestCreateSecretEmptyValueIsNonNil` | An empty or nil value is an empty non-nil stdin, and the stdin is a copy | new |
| `TestSecretData` | `secret inspect --showsecret --format {{.SecretData}} <name>`, with no stdin or env and the base not written through; an empty name is refused | new |
| `TestSecretMatches` | Only the value followed by podman's one newline matches; a trailing newline in the value or the store is never trimmed into a false match | new |
| `TestRemoveSecrets` | All names in one `secret rm --ignore`; no names is nothing to run | new; cases from A `TestPodmanSecretRemoveBatchesNames` and `TestPodmanSecretRemoveNoNamesIsNoop` |
| `TestBuildersCopyBase` | A base with spare capacity is never written through; a multi-token base leads the argv | new |
| `TestIDMapArgv` | B's `podman info` IDMappings template, for the uid and the gid map | new; template from B `internal/container/rootless.go` |
| `TestQuadletDir` | Rootful is fixed; rootless follows an absolute `XDG_CONFIG_HOME` (with a drive on Windows) or falls back to `<home>/.config` | new; cases from A `TestResolveQuadletScope` and B `internal/config/config_test.go` `TestApplyDefaultsPodmanRootlessXDG` and `TestApplyDefaultsPodmanRootlessHomeDir` |
| `TestQuadletDirRefusesRelativeXDG` | A relative `XDG_CONFIG_HOME` is refused, naming it and the fix | new |
| `TestQuadletDirHomeErrors` | A home lookup error is wrapped and an empty home refused; with XDG set the home is never asked for | new |
| `TestNewChecksEnv` | An env entry that is not `KEY=VALUE` is refused with the plain, unmarked error and is not shown; no Client is returned | new (T4) |
| `TestNewNilRunner` | A `Setup` with no `Runner` is refused and nothing is built | new (T4) |
| `TestEnvOnEveryCommand` | Every command of every method carries the Config's environment; the `Result` names its keys | new (T4) |
| `TestRunOutputProgram` | Arguments follow `podman`, stdin is fed, `Output` returns stdout and writes none; none and a control character are refused with no command, naming the ops `podman (Run)` and `podman (Output)` and showing no argument | new (T4) |
| `TestWithMovesWritersAndLeavesTheOriginal` | `With` moves an `Act`'s and a read's streams to the new writers and leaves the original alone | new (T4) |
| `TestNeverEscalates` | Every command runs `podman` directly and no token is one of the escalation wrappers `execguard` refuses (`unshare` only as podman's own second word) | new (T4) |
| `TestErrorsNameOpAndNoValue` | Every method's failure names its op, keeps the code and stderr, and shows no env value or stdin byte in the error, stderr or `Result`; refusals name the op and not the name | new (T4) |
| `TestClientVersionTrimmed` | `Client.Version` returns the version without the newline, from one `version --format` call | new; plan AI |
| `TestClientVersionSharedWithSecrets` | One `podman version` call answers `Version` and the 4.7 question of a secret, in either order and through a copy made by `With` | new; plan AI |
| `TestClientVersionFailedReadIsReturnedNotRepeated` | A failed read is the error of every `Version` call, runs once, and still counts as below 4.7 for the secret | new; plan AI |
| `TestClientVersionUnansweredUnderEcho` | Under Echo `Version` returns no version and `ErrUnanswered`, and the secret still falls back to remove-then-create | new; plan AI |
| `TestPodmanSecretCreateRemovesThenCreatesValueOnStdin` | Below 4.7: the version, `secret rm --ignore`, then `secret create` with the labels and the value on stdin only, never on argv | A `internal/runner/runner_test.go`, carried onto the client |
| `TestPodmanSecretCreateReplacesInOneCall` | 4.7 and later: one `secret create --replace` with the value on stdin; a failed create keeps its code and stderr and does not say the secret is gone | A `internal/runner/runner_test.go`, carried onto the client |
| `TestPodmanSecretCreateSkipsCreateWhenRmFails` | A failed remove runs no create and the error names `podman secret rm`, keeping the code and stderr | A `internal/runner/runner_test.go`, carried onto the client |
| `TestPodmanSecretCreateReportsCreateFailure` | A failed create after the remove names `podman secret create`, keeps the code and stderr, and the `Result` is the create | A `internal/runner/runner_test.go`, carried onto the client |
| `TestCreateSecretFailureMessageSaysSecretGone` | A create that fails after the remove (exit 125, or never started) keeps its kind, code, stderr and cause, says any earlier secret stays gone until the next deploy, and does not show the name | new (T4) |
| `TestCreateSecretVersionReadOnce` | Creates, a `With` copy and `SecretMatches` read the version once and share the answer | new (T4) |
| `TestCreateSecretVersionReadOnceConcurrent` | `CreateSecret` from 16 goroutines (copies made by `With`) makes one `version` call, and every one takes the replace path; meant for the race detector | new (T4) |
| `TestCreateSecretUnansweredVersionFallsBack` | A failed, empty, non-version or never-started version read counts as below 4.7, is not reported and stays cached; under `Echo` the preview is the version line, then rm and create, with no value | new (T4) |
| `TestCreateSecretLabelsAreIdentity` | Five and three labels in `Identity.Labels` order, after `--replace` and before the name | new (T4) |
| `TestCreateSecretRefusesBadLabelValue` | An identity `Identity.Check` refuses (tool or instance empty, a space, a control character, over 63) and each bad name are `ErrNotStarted`, code -1, no command (not even the version read) and nothing shown | new (T4) |
| `TestCreateSecretStdinIsNonNilCopy` | A nil and an empty value are fed as an empty, non-nil stdin | new (T4) |
| `TestCreateSecretValueNeverOnArgv` | The marker value is absent from every argv and env, `Result.String`, the writers and a failed create's error on each path; `Result.Stdin` is its byte count | new (T4) |
| `TestPodmanSecretRemoveBatchesNames` | All names in one `secret rm --ignore` | A `internal/runner/runner_test.go`, carried onto the client |
| `TestPodmanSecretRemoveNoNamesIsNoop` | No names runs nothing and returns the not-run `Result` (`Stdin` and `ExitCode` -1) with a nil error | A `internal/runner/runner_test.go`, carried onto the client |
| `TestPodmanSecretRemoveReportsFailure` | A failed remove names `podman secret rm` and keeps the code and stderr | A `internal/runner/runner_test.go`, carried onto the client |
| `TestRemoveSecretsRefusesBadName` | One bad name among good ones is `ErrNotStarted`, runs nothing and is not shown | new (T4) |
| `TestPodmanSecretMatches` | The stored value plus one newline matches despite a warning on stderr (which goes to the writer); the argv is the `--showsecret` read; a different value, no trailing newline, an extra newline, a failed probe and nothing printed are false with a nil error; an empty name runs nothing | A `internal/runner/runner_test.go` (`TestPodmanSecretMatches`), carried onto the client |
| `TestSecretMatchesSame` | Match on the exact bytes: plain, a value with its own trailing newline, an empty and a nil value, binary bytes | new (T4) |
| `TestSecretMatchesDifferentAbsentBelow47IsFalseNilError` | A different value, an absent or unreadable secret, a program that never started, a cancel, below 4.7 and an unread version are all false with a nil error and the right `ExitCode`; the inspect runs only at 4.7 or later | new (T4) |
| `TestSecretMatchesBelow47RunsNothing` | Below 4.7 only the version is read, no `--showsecret` runs, the writers stay empty and the `Result` is the not-run one | new (T4) |
| `TestSecretMatchesValueNeverLeaks` | A stored value carrying the marker reaches no writer, `Result` or argv, whether the read differed, failed after printing it, or was cancelled | new (T4) |
| `TestSecretLabelsDecodes` | `secret ls --format {{.Name}}` then one `secret inspect` of every name; each row decoded at its first space, `null` as an empty non-nil `Labels`, blank lines ignored; the `Result` is the inspect; a row for every name at exit 1 is the answer with a nil error and the code in the `Result` | new (T4) |
| `TestSecretLabelsNoSecrets` | An empty or blank listing is an empty map, the ls `Result` and no inspect | new (T4) |
| `TestSecretLabelsPartial` | Fewer rows than names (exit 1, or exit 0), an undecodable row, a row with no space, a label that is not a string and a row for an unlisted name are `ErrPartial` with the rows read and the code and stderr kept | new (T4) |
| `TestSecretLabelsDropsInvalidName` | A listed name that fails the store rule is left out, never put back on argv or shown, and makes the answer `ErrPartial` counting them; with none left no inspect runs | new (T4) |
| `TestSecretLabelsFailures` | A failed or never-started ls, a failed inspect with no row (plain failure, code kept), an inspect that printed nothing (`ErrUnanswered`) and `Echo` give no rows and an error naming the op | new (T4) |
| `TestOwned` | Product and instance compare; another instance or tool, one label only, a third-party secret, no labels, an empty identity and nil `Labels` are not owned; `managed-by` is not read; the labels `Identity.Labels` writes for an identity own it, so the keys cannot drift apart | new (T4) |
| `TestSecretIDs` | One `secret inspect --format {{.Spec.Name}} {{.ID}}` of every name; a row for a name not asked about is ignored and a row with no ID makes `ErrPartial`; every ID read at exit 1 is the map with a nil error and the code in the `Result` | new (T4) |
| `TestSecretIDsPartial` | Some missing is `ErrPartial` with the ones found, each missing name once in the message, and the code and stderr kept | new (T4) |
| `TestSecretIDsNoneFound` | None found with "no such secret" is `ErrNotFound`; another stderr, no stderr and a cancel are plain failures; nothing printed with exit 0 is `ErrUnanswered`; a missing program stays `ErrNotStarted` | new (T4) |
| `TestSecretIDsNoNamesRunsNothing` | No names is an empty map and the not-run `Result` | new (T4) |
| `TestSecretIDsRefusesBadName` | One bad name among good ones is `ErrNotStarted`, runs nothing and is not shown | new (T4) |
| `TestPodmanIDMap` | One `podman info` call with the uid and gid templates of the shipped builder joined by one pipe character, no newline or tab on argv; both halves come back as printed, trailing space included, stderr goes to the writer; a failed query keeps the cause | A `internal/runner/runner_test.go` (`TestPodmanIDMap`), carried onto the client |
| `TestIDMapEmptyIsAnAnswer` | Empty halves (rootful), one empty half and no final newline are answers; only one newline is dropped | new (T4) |
| `TestIDMapUnanswered` | Nothing printed, no pipe, two pipes and a failed read are `ErrUnanswered` keeping the code, stderr and cause, with a hint; a missing program stays `ErrNotStarted` and a cancel passes through | new (T4) |
| `TestUnshareArgv` | `podman unshare` then the arguments in order, both streams on the writers | new (T4) |
| `TestUnshareExitCodeInResult` | A non-zero exit is a plain failure of op `podman unshare` with its code and stderr, and `Result.ExitCode` has it | new (T4) |
| `TestUnshareRefusesEmpty` | No arguments and a control character are `ErrNotStarted` with no command and no argument shown | new (T4) |
| `TestCLIRunsTheProgram` | `Config.CLI` is `Argv[0]` of every command, a Windows path with a space included; `Notice` is empty only for an empty CLI or `podman` | new (step 3) |
| `TestCLIRefusals` | A leading dash, a relative path, two words and an escalation wrapper are refused by `New` and `Config.Check`, no command run, the value never shown | new (step 3) |
| `TestRemoveStaleSecrets` | One `secret rm` of the previous unit's secrets the next one does not mount, the names returned; a first deploy or an unchanged set runs nothing; a bad name is refused with nothing run | new (step 3) |
| `TestChanged` | Every branch of the running-container compare with its reason: no store read, no unit digest, the digest label missing or different, a secret missing or replaced (sorted), unchanged | new (step 3) |
| `TestCheckSameProgram` | The same path, a link to the same file, a bare name on PATH and an empty `cli` pass; different files and a wrapper are refused with both paths and the fix; a resolve failure on either side names that side | new (step 3) |
| `TestCheckSameProgramWrapsCause` | A resolve failure keeps its cause for `errors.Is` | new (step 3) |
| `TestOSResolver` | A real file and a link resolve to the same file; a bare name is found on PATH; a missing file and a program found only in the current directory are refused, the last with `runner.Resolve`'s own words | new (step 3); row added (step 4) |

### systemd, systemd_test.go, client_test.go, state_test.go, show_test.go, linger_test.go, grammar_test.go

The builder tests (`systemd_test.go`) are in package `systemd` and are unchanged. The client tests are
an external package (`systemd_test`, as `internal/clientcore`'s are): a rig is a `Client` over a fake with
two buffers as writers, carrying the session environment from `rootless.Session.Env`.

| Test | What it covers | Source |
| --- | --- | --- |
| `TestUserFlagOnEveryBuilder` | `--user` follows `systemctl` on every builder, and the system manager gets none | new |
| `TestStateWords` | `State` trims and marks no answer; `Active` is active or reloading; `Stopped` is inactive, failed or unknown; no answer is neither | new; the stopped words are B's `stoppedStates` (`internal/container/manager.go`) |
| `TestNRestarts` | `show <unit> -p NRestarts --value` for each manager; counts parse | new; cases from A `internal/runner/runner_test.go` `TestSystemctlNRestarts` |
| `TestParseNRestartsRefuses` | Empty, negative and non-numeric answers fail and say what to check | new |
| `TestLingerArgv` | `loginctl show-user <uid> --property=Linger`; `loginctl enable-linger` names no user | new; argv from B `internal/container/rootless.go` |
| `TestParseLinger` | `Linger=yes`, `no`, empty and other answers | new |
| `TestNewChecksEnv` | An env entry that is not `KEY=VALUE` is refused with the plain, unmarked error and is not shown; no Client is returned | new (T3) |
| `TestNewNilRunner` | A `Setup` with no `Runner` is refused and nothing is built | new (T3) |
| `TestDaemonReloadUserAndSystem` | `daemon-reload` follows `--user` on the user manager and has none on the system manager; the `Result` has the argv | new (T3) |
| `TestStartStopRestartArgv` | Verb, then the unit last, behind `--user` for the user manager | new (T3) |
| `TestStartRefusesBadUnit` | A leading dash, a control character, whitespace, an empty and an over-long name are `ErrNotStarted` for `Start`, `Stop` and `Restart`, code -1, and no command runs | new (T3) |
| `TestRunOutput` | Arguments follow the program and `--user`, stdin is fed, `Output` returns stdout; no arguments and a control character are refused with no command and nothing shown | new (T3) |
| `TestSessionEnvOnEveryCommand` | All 13 commands, on either manager and loginctl, carry the session environment; the `Result` names its keys | new (T3) |
| `TestNeverEscalates` | Every command runs `systemctl` or `loginctl` directly and no token is one of the 22 escalation wrappers `execguard` refuses | new (T3) |
| `TestErrorsNameOpAndNoValue` | Every method's failure names its op, keeps the code and stderr, and shows no env value or stdin byte in the error, stderr or `Result`; refusals name the op and not the value | new (T3) |
| `TestWithCopiesAllThreeCores` | `With` moves stderr of the configured manager, the system manager and loginctl, and an `Act`'s stdout, to the new writers and leaves the original alone | new (T3) |
| `TestStateReadsStdoutIgnoresExit` | A printed word is the `UnitState`, trimmed, with a nil error whatever the exit code; `Result.ExitCode` carries it; stderr goes to its writer and is no state | new (T3) |
| `TestStateEmptyIsUnanswered` | Nothing printed (exit 3, blank stdout, exit 0) is `ErrUnanswered`, never a state word, keeping the code, the stderr and the cause, with a hint | new (T3) |
| `TestStateNeverStartedIsNotAnAnswer` | A missing `systemctl` and a done context stay `ErrNotStarted`, a run cancelled midway keeps the core's error (not `ErrUnanswered`, no hint blaming the manager), `Echo` stays `ErrUnanswered` and prints the line; none is a state | new (T3) |
| `TestStateUnknownIsStopped` | `unknown` with exit 4 is `Stopped`, not `Active`, a nil error | new (T3); replaces the plan's `TestStateUnknownIsNotStopped` (point 3) |
| `TestStateRefusesBadUnit` | Each bad unit name is `ErrNotStarted` with no command and no state | new (T3) |
| `TestUnitStateActive` | Active and reloading are active; activating, deactivating, the stopped words and empty are not | new (T3); words from `TestStateWords` |
| `TestUnitStateStopped` | Inactive, failed and unknown are stopped; every other word and empty are not | new (T3); words from `TestStateWords` |
| `TestShowDecodesProperties` | `K=V` lines split at the first `=`; a value holding `=`, an empty value and CRLF survive; lines with no `=` or no key are skipped; the argv is `show <unit> -p <prop>...` | new (T3) |
| `TestShowSystemDropsUser` | `System` reads the system manager with no `--user`, on either client; without it the client's own manager | new (T3) |
| `TestShowEmptyManagerUnit` | Unit "" is `show -p Version`, with and without `System` | new (T3) |
| `TestShowNothingPrintedIsUnanswered` | No output, blank lines and lines that are no `K=V` are `ErrUnanswered` with code 0 and a hint | new (T3) |
| `TestShowRefusesBadProperty` | No property, an empty one and one outside `[A-Za-z0-9]` are `ErrNotStarted`, no command, the property not shown | new (T3) |
| `TestReadsRefuseBadUnit` | `Show` (named unit), `LoadState` and `NRestarts` refuse each bad unit name, an empty one too for the last two, with no command | new (T3) |
| `TestShowFailureIsAPlainFailure` | A show that exits 1 is a plain failure (no kind) with code, stderr and cause, in `Show`, `LoadState` and `NRestarts` | new (T3) |
| `TestLoadStateWrapsShow` | `show <unit> -p LoadState` returns the word; an empty, missing or absent word is `ErrUnanswered` | new (T3) |
| `TestSystemctlNRestarts` | `show <unit> -p LoadState -p NRestarts` for each manager; 7, 0 and 12 (CRLF, reordered lines) parse | new (T3); cases from A `internal/runner/runner_test.go` `TestSystemctlNRestarts`, kept under its name |
| `TestNRestartsParses` | A count behind a loaded unit parses; not loaded, a missing line and an empty, negative or non-numeric count are `ErrUnanswered`, replacing the `known` flag | new (T3) |
| `TestLingerReadsYesNo` | The word after `Linger=` comes back as it is, odd answers too; `loginctl show-user <uid> --property=Linger` with no `--user` | new (T3) |
| `TestLingerNegativeUIDRefused` | A negative uid is `ErrNotStarted` with no command | new (T3) |
| `TestLingerUnansweredCarriesLogindHint` | A read that exited 1, an empty answer and `Linger=` with no value are `ErrUnanswered` keeping the code, stderr and cause, and the hint names logind, a systemd host and the login session | new (T3) |
| `TestLingerNeverStartedIsNotAnAnswer` | A missing `loginctl` stays `ErrNotStarted`; a run cancelled midway keeps the core's error without the logind hint; `Echo` is `ErrUnanswered` | new (T3) |
| `TestEnableLingerArgv` | `loginctl enable-linger` names no user, for either manager | new (T3) |
| `TestEnableLingerFailure` | A refusal is a plain failure with code 1, the stderr and the cause kept | new (T3) |
| `TestValidUnit` | Plain, templated, escaped and 255-byte names pass; empty, 256 bytes, a leading dash, control, whitespace and NBSP are refused naming the rule and never the value | new (T3) |
| `TestValidProperty` | Letters and digits pass; empty and any other character are refused with the offset and never the value | new (T3) |
| `TestExecStartPath` | The `path=` of the first `ExecStart` group: one entry, several, a path with a space, surrounding space; a missing or empty path, a malformed and an empty value give false | new (step 3) |
| `TestUnitProgram` | `show -p ExecStart` for the user manager, for a system unit asked of a user client and for a system client, and the path returned | new (step 3) |
| `TestUnitProgramUnanswered` | A Show with no readable path is `runner.ErrUnanswered` with the daemon-reload hint | new (step 3) |
| `TestUnitProgramFailureAndRefusal` | A failed Show keeps its error; a bad unit name is refused with nothing run | new (step 3) |

### rootless, rootless_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestDecide` | Rootless by default; rootful only when asked for, by root; a user asking for it, and root without it, fail; with no euid the setting stands | new; the rule rows from B `internal/container/manager_test.go` `TestGuardPodmanEUID` |
| `TestDecideMessagesNameTheKeyAndTheFix` | Each refusal names the caller's key (two spellings), the account and both ways out | new; substrings from B `TestGuardPodmanEUIDMessagesNameTheKeyAndTheFix` |
| `TestUserSession` | Both values derived when unset, inherited ones kept, each half independent, and only the runtime dir probed | new; cases from B `internal/container/rootless_test.go` `TestEnsureUserSessionDerivesBothWhenUnset`, `...NeverOverwritesInherited` and `...DerivesEachHalfIndependently` |
| `TestUserSessionMissingDir` | A missing runtime dir exports nothing and names sudo and linger | new; from B `TestEnsureUserSessionExportsNothingWhenTheDirIsMissing` |
| `TestUserSessionProbeError` | A probe that could not run is wrapped, not reported as a missing dir | new |
| `TestUserSessionWithoutAnEUID` | No POSIX euid: nothing probed, an empty Session | new |
| `TestSessionEnvAndString` | `Env` holds only derived entries; `String` names each origin | new |
| `TestCheckLinger` | Anything but `yes` fails, naming the uid, the state, logout and `loginctl enable-linger` | new; substrings from B `TestCheckLingerRefusesWhenDisabled` |
| `TestParseLimit` | Decimals, `infinity` and `unlimited`; empty and junk fail | B `internal/container/limits_test.go`, re-targeted from `parseLimit` to `ParseLimit` |
| `TestLimitText` | Unbounded is written as `infinity` | new |
| `TestHardLimit` | The hard column of `/proc/self/limits`, including a line with no units; a partial name, an empty answer, a short line and an unparsable value fail | new |
| `TestCheckCore` | A hard limit below the need fails, naming both, the crun error and the fix | new |
| `TestCheckIDMap` | Inside, at the edge and past the range; no allocation; id 0; malformed pairs skipped; a second range | new; diagnoses from B `internal/container/rootless.go` `checkIDMapping` |
| `TestNextFreeRange` | Past every allocation in any order, junk skipped, widened for a large need | new; cases from B `TestSuggestSubIDRangeAvoidsExistingAllocations` |
| `TestSubIDFix` | The usermod line for the next free block, named literally, and the caveat only when not computed | new; from B `TestIDMappingErrProposesTheNextFreeBlock` and `TestSuggestSubIDRangeSaysWhenItIsGuessing` |

### rootless, host_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestHostSubIDsUnreadableSetsReadableFalse` | Both files read; one unreadable keeps the other's text and `Readable` false; a missing file is unreadable; both missing | new |
| `TestHostRuntimeDirMissingIsNotAnError` | A missing runtime directory is false with a nil error, and only `/run/user/<euid>` is statted | new |
| `TestHostRuntimeDirKeepsAnInheritedValueAndRefusesAFile` | An inherited `XDG_RUNTIME_DIR` is kept as it is; a directory exists and a file does not | new |
| `TestHostRuntimeDirStatErrorReturned` | Any other `Stat` error is returned, wrapped, naming the directory | new |
| `TestHostUserSessionOffLinuxReadsNothing` | `Linux` false: an empty Session, no error, and not the environment, a stat, a read or a lookup | new |
| `TestUserSessionNoNeedToRepairOnNegativeEuid` | A negative euid on Linux: an empty Session and nothing read | new |
| `TestHostUserSessionMatchesTheOldFunction` | On Linux the Session and the error words equal the package's `UserSession` for derived, inherited, missing, not-a-directory and stat-error cases, with one stat of the runtime directory | new |
| `TestAccountNameFallsBackToNumber` | The database name when inside the grammar; the uid in decimal on a lookup error, an empty name, a name outside the grammar or a command substitution | new; from B `internal/container/rootless_test.go` `TestHostUserNameFallsBackToTheUID`, which says usermod takes a number and is corrected here |
| `TestHostLogin` | The database first, then `$LOGNAME`, then `$USER`, a LOGNAME outside the grammar skipped, nothing known, and a database name outside the grammar falling through to the environment | new |
| `TestHostHardLimitReadsProcSelfLimits` | The hard column of `/proc/self/limits`, read through `ReadFile` once per call and nothing else | new |
| `TestHostHardLimitWithoutProcIsErrNoLimits` | A missing file, a failed read and an empty read are `ErrNoLimits` with the cause reachable; a missing line is a plain error that is not `ErrNoLimits` | new |
| `TestOSHostFieldsAreSet` | `OSHost` fills every field, and `Linux` matches `runtime.GOOS`; none is called | new |
| `TestLookupNameReturnsTheUsernameAndPassesTheErrorOn` | The lookup helper asks `user.LookupId` for the uid in decimal, returns the username, and passes an error on | new |
| `TestLoginGrammar` | The grammar as a table: accepted names up to 256 bytes; empty, all digits, a leading `-`, `.` or `@`, a space, `;`, a command substitution, a backtick, a newline, `DOMAIN\user`, a non-ASCII letter and 257 bytes refused | new |
| `TestHostNeverTouchesTheMachine` | Every method reads only the two sub-id files, `/proc/self/limits`, the runtime directory and the uid asked for, through the injected Host | new |

### rootless, refusal_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestCheckIDMappingRefusesAnUnmappedRunUser` | A run-as uid past the map is a `subuid` `IDMapError` with the trimmed ranges, and the refusal names the id, the command and the migrate step | lifted from B `internal/container/rootless_test.go` `TestCheckIDMappingRefusesAnUnmappedRunUser` |
| `TestCheckIDMappingPassesGidZeroWithAnEmptyGIDMap` | Container gid 0 needs no subgid allocation | lifted from B `internal/container/rootless_test.go` `TestCheckIDMappingPassesGidZeroWithAnEmptyGIDMap` |
| `TestCheckIDMappingRefusesWhenNothingIsAllocated` | An empty map is refused as no allocation, with the usermod and migrate lines | lifted from B `internal/container/rootless_test.go` `TestCheckIDMappingRefusesWhenNothingIsAllocated` |
| `TestSuggestSubIDRangeAvoidsExistingAllocations` | The range starts past every allocation in any order, skips junk, and widens for a large id | lifted from B `internal/container/rootless_test.go` `TestSuggestSubIDRangeAvoidsExistingAllocations`, through `SubIDRefusal` |
| `TestSuggestSubIDRangeSaysWhenItIsGuessing` | Files not read: the floor range with the overlap note | lifted from B `internal/container/rootless_test.go` `TestSuggestSubIDRangeSaysWhenItIsGuessing` |
| `TestIDMappingErrProposesTheNextFreeBlock` | The next free block for the named account, and no note when computed | lifted from B `internal/container/rootless_test.go` `TestIDMappingErrProposesTheNextFreeBlock` |
| `TestCheckLingerRefusesWhenDisabled` | The linger refusal names the consequence and the command and no broker, and `LingerFix` names the account | lifted from B `internal/container/rootless_test.go` `TestCheckLingerRefusesWhenDisabled` |
| `TestIDMappingCommandsNameTheAccountLiterally` | The usermod line names the account literally, and a command substitution as a name is never printed | lifted from B `internal/container/rootless_test.go` `TestIDMappingCommandsNameTheAccountLiterally` |
| `TestSubIDRefusalRangeSizedFromLargerOfUIDAndGID` | The block holds max(65536, the larger of uid and gid, plus 1) ids | new |
| `TestCheckIDMapErrorType` | The uid is checked before the gid, a pass is nil, `errors.As` finds the error through `SubIDRefusal`, the refusal is cause, period, newline, fix, and all four texts of `Error` | new |
| `TestSubIDRefusalThreeTexts` | The three fixes as whole lines (database name, name from `$LOGNAME` or `$USER` under its check header, placeholder), the first equal to `SubIDFix` | new |
| `TestSubIDRefusalRejectsALoginOutsideTheRules` | A hand-built `Login` with a bad Name or a From that is not one of the three gets the placeholder, and the rejected text is never printed | new |
| `TestSubIDRefusalSaysWhenTheFilesWereNotRead` | The overlap note is on the usermod line of all three texts when `Readable` is false, and absent when true | new |
| `TestLingerFixNamesTheAccount` | A name or a number is printed; text outside the grammar, a command substitution and nothing give the placeholder and are never printed | new |

### containercli, containercli_test.go, client_test.go, list_test.go, inspect_client_test.go, stats_test.go, endpoint_test.go, compose_test.go, lifecycle_test.go, exec_test.go, target_test.go, pull_test.go, find_test.go

The builder tests (`containercli_test.go`) are in package `containercli` and are unchanged, except that
the `Remove` row is gone with the function. The client tests are an external package (`containercli_test`,
as `podman`'s and `systemd`'s are): a rig is a `Client` over a fake with two buffers as writers, carrying a
session environment, and the `bothEngines` table runs a row on Docker and Podman. Every refusal row asserts that no
command ran and that the refused value (a name, a path, an env entry, a reference, `marker`) is absent from
the error text. A failed pull is tested through `Client.Pull` with captured engine messages, since the
classifier is private. Lifted names are kept. `TestListLabelFilterMatchesInGo` is not written: the owner
ruled label lookups out (2026-12-09).

| Test | What it covers | Source |
| --- | --- | --- |
| `TestInfoArgv` | `<base> info`, the base's own flags first | new |
| `TestInfoErrorPerEngine` | The cause is wrapped; the engine, the command and the hint are named for docker, rootful and rootless podman, another engine and none | new; cases from B `internal/container/preflight_test.go` `TestPreflightFailureStopsTheDeploy` and `TestPreflightHintIsPlatformShaped`, and A `internal/runner/runner_test.go` `TestPreflightFailureWrapsPlatformHint` |
| `TestInfoErrorCarriesTheEngineOutput` | Captured engine output sits between the cause and the hint | new |
| `TestComposeUpAndDown` | `-f - --project-directory <dir> up -d [--force-recreate]` and `down`, the file on stdin, the secrets in env | new; cases from A `TestDockerUpAndDown` |
| `TestLifecycleArgv` | `start`, `stop` and `restart` on the container, after the base's flags | new; cases from A `TestLifecycleArgv` |
| `TestListArgvAndTabs` | The `ps` argv, plain and running-only, with real tab bytes in the template | new |
| `TestParseList` | Fields trimmed, blank and short rows skipped, a CR dropped | new |
| `TestHasNameIsExact` | An exact name only: a sibling, a prefix and an empty name do not match | new; listings from B `internal/container/manager_test.go` `TestContainerRunningMatchesNameExactly`, as three-column rows |
| `TestByImage` | Substring match on the image, in listing order | new; cases from A `internal/statusreport/parse_test.go` `TestEngineNamesByImage` |
| `TestValidName` | The name grammar both engines accept; separators, controls and non-ASCII refused | new; the grammar is B's `engineNameRE` |
| `TestExec` | `exec [-i] [-t] <name> <argv...>`, no `--`, no stdin set | new; cases from A `TestExecArgvPerPlatform` |
| `TestExecRefuses` | An empty name, an empty command and a terminal without stdin | new; from A `TestExecArgvRefusesATTYWithoutStdin` |
| `TestUpload` | The destination single-quoted (a quote inside it too), `mkdir -p` of its directory, the body on stdin | new; cases from B `internal/container/transport_test.go` `TestTransportUploadQuotesDest` and A `TestInstallScriptArgv` |
| `TestUploadRefuses` | An empty name or destination | new |
| `TestLogsFlagOrder` | `-f`, `--timestamps`, `--tail`, `--since`, then the container; empty values leave flags out | new; cases from A `TestLogsArgvPerPlatform` |
| `TestNoPrevious` | The `--previous` refusal names the flag, Kubernetes and the engine | new |
| `TestBuildersCopyInputs` | No builder writes through the base or keeps the caller's file or env | new |
| `TestComposeDigest` | 64 hex digits; independent of env order; moved by the file, a value, an extra entry, merged entries or an entry moved into the file; the caller's slice keeps its order | new |
| `TestNewRefusesWordsOutsideTheirList` | Each `Config` word outside its rule (a CLI that is no program, an escalation wrapper) and each Docker word on Podman is the plain error naming the field, with no `Client` and no value shown | new, changed (step 3) |
| `TestConfigCheck` | Each row of `Config.Check` per engine: a refusal of one field is a `*clientcore.ConfigError` with the field and the whole text `New` returns, the Podman words are one plain error, an accepted Config is nil, and no value is shown | new (plan AF) |
| `TestNewChecksEnv` | An env entry that is not `KEY=VALUE` is refused on both engines and not shown | new |
| `TestNewNilRunner` | A `Setup` with no `Runner` is refused and nothing is built | new |
| `TestNewAcceptsEachWord` | `docker`, its CLI word, another program and both compose words build a `Client` | new, changed (step 3) |
| `TestComposeCores` | The plugin core is the engine core with `compose` first (after the context flag), the standalone binary a core of its own with no flags; both carry the env | new; cases from B `internal/container/manager_test.go` `TestManagerDockerComposeCommandOverride` |
| `TestContextFlagOnEveryEngineCommand` | A `Context` is `--context=<name>` after the program on every engine command | new |
| `TestComposeVersionOnPodmanIsUnsupportedBeforeAnyRun` | Podman has no compose: `ErrUnsupported`, code -1, nothing runs | new |
| `TestComposeVersionFailureIsUnsupported` | A compose probe that ran and failed is `ErrUnsupported` with the command, the cause and the install hint, no config key, and the code and stderr kept; a missing binary and a cancelled run keep the core's error | new; cases from B `TestManagerDockerCheckFailsWhenComposeMissing` |
| `TestEnvOnEveryCommand` | The `Config` env reaches every command of both cores and the `Result` names keys only | new |
| `TestRunOutputProgram` | The arguments follow the program, stdin is fed, `Output` returns stdout unwritten, and none or a control character is refused with nothing run | new |
| `TestWithMovesWritersOfBothCores` | `With` moves the streams of an engine command and a compose command, on both compose forms, and leaves the original alone | new |
| `TestPreflightDockerArgvIsInfo` | `docker info`, behind the context flag when there is a context | A `internal/runner/runner_test.go` `TestPreflightDockerArgvIsInfo` |
| `TestPreflightPodmanArgvIsInfo` | `podman info` | A `internal/runner/runner_test.go` `TestPreflightPodmanArgvIsInfo` |
| `TestPreflightFailureWrapsPlatformHint` | A failed info is `ErrUnanswered` naming the engine, keeping the cause, the code and the stderr, and ending in the engine's hint | A `internal/runner/runner_test.go` `TestPreflightFailureWrapsPlatformHint` |
| `TestPreflightFailureDropsControlCharactersFromEngineOutput` | An escape in the engine's output does not reach the message | A `internal/runner/runner_test.go` `TestPreflightFailureDropsControlCharactersFromEngineOutput` |
| `TestInfoNeverStartedAndCancelledKeepTheCoreError` | A missing binary, a done context and a cancelled run are not "cannot talk to the engine" | new |
| `TestCheckName` | A DNS label passes; anything else is refused by `workload.CheckName`'s rule without echoing the name | new |
| `TestNeverEscalates` | Every command runs `docker`, `docker-compose` or `podman` directly, and no argv token is an escalation wrapper | new |
| `TestErrorsShowNoEnvValue` | A failure's error text, stderr and `Result` show no env value | new |
| `TestEngineTitle` | `Title` is the engine's name as a message spells it | new |
| `TestListArgvAndRows` | The `List` argv on each engine, all or running only, read by `ParseList` in listing order, nothing on stdout | new |
| `TestListNoContainersIsAnEmptyList` | An engine that prints nothing and exits 0 has no containers: an empty list and a nil error | new |
| `TestListFailureIsUnanswered` | A failed listing is `ErrUnanswered` with the code and stderr and a pointer at `Info`; a missing binary or a cancelled run keeps the core's error | new |
| `TestSafeNames` | Names that pass `ValidName` in listing order, and the rows that do not, whole | new |
| `TestFindRow` | The row named exactly, never a sibling or a prefix, never for an empty name | new |
| `TestInspectContainerArgv` | `container inspect <name>` on both engines | B `internal/container/inspect_test.go` `TestInspectContainerArgv` |
| `TestEngineInspectJSONArgv` | Every target in one invocation, in the order asked | A `internal/runner/runner_test.go` `TestEngineInspectJSONArgv` |
| `TestEngineInspectJSONNoNamesIsAnErrorAndRunsNothing` | No name, or one the grammar refuses, asks nothing of the engine and is not shown | A `internal/runner/runner_test.go` `TestEngineInspectJSONNoNamesIsAnErrorAndRunsNothing` |
| `TestEngineInspectJSONFailureNamesTheTargets` | None found is `ErrNotFound` naming them and keeping code and stderr; a failure without a list is plain, never "not found" | A `internal/runner/runner_test.go` `TestEngineInspectJSONFailureNamesTheTargets` |
| `TestInspectDecodesPartialOutput` | A field the engine stopped emitting is unknown, not a failure | B `internal/container/inspect_test.go` `TestInspectDecodesPartialOutput` |
| `TestInspectVerdicts` | The verdict comes from the printed array, whatever the exit code | new |
| `TestInspectPartialListsMissing` | Some asked and missing: the containers found with `ErrPartial`, whose text lists exactly the missing names in order | new |
| `TestInspectNotStartedAndCancelledKeepTheCoreError` | A missing binary and a cancelled run are neither "not found" nor "unanswered" | new |
| `TestEngineImageInspectJSONArgv` | `image inspect <ref>` on podman and docker | A `internal/runner/runner_test.go` `TestEngineImageInspectJSONArgv` |
| `TestInspectImageDecodes` | The digests, entrypoint and command of the first image; a non-zero exit with a list is still the answer; no env value | new |
| `TestInspectImageVerdicts` | An empty list is `ErrNotFound` on either exit code; a non-zero exit without a list is plain; a zero exit without one is `ErrUnanswered` | new |
| `TestInspectImageRefusesBeforeAnyRun` | An empty reference, a control character, whitespace, a metacharacter or a leading `-` is refused unshown; a bare ID and a digest reference pass | new |
| `TestEngineStatsArgv` | `stats --no-stream --format <template> <names...>`, template and `--no-stream` pinned | A `internal/runner/runner_test.go` `TestEngineStatsArgv` |
| `TestStatsParsing` | One line at a time, split on tabs and trimmed; short lines, empty names and blanks skipped; the strings stay the engine's | new; loop from A `internal/statusreport/parse.go` `ApplyStats` |
| `TestStatsRefusesBeforeAnyRun` | No name, and a name that is not a container name, run nothing and are not shown | new |
| `TestStatsFailureIsPlain` | A failed sample is the plain failure with its code and stderr | new |
| `TestEndpointDocker` | The current context, or the named one; the answer trimmed; stdout kept off the writer | new |
| `TestEndpointDockerFailures` | An empty answer is `ErrUnanswered`; a failed command is the plain failure | new |
| `TestEndpointPodmanRunsNothing` | Podman is local only: an empty endpoint, no error, no command | new |
| `TestRemote` | An endpoint is another host's unless it is empty or a `unix://` or `npipe://` one | new |
| `TestComposeUpProjectFlag` | `-f - -p <project> --project-directory <dir> up -d [--force-recreate]` and `down` on the plugin (with and without a context) and the standalone binary, the file on stdin, both streams on the writers | new; cases from A `TestDockerUpAndDown` |
| `TestComposeProjectAcceptsUnderscore` | A project with `_` is a compose project name and runs as `-p <project>`; the DNS label rule refused it before | new (plan AF) |
| `TestManagerDeployDockerFeedsComposeOnStdin` | The file goes to compose on stdin, nothing else is on stdin, and the secret and the digest entry ride the child's env, never argv | B `internal/container/manager_test.go` `TestManagerDeployDockerFeedsComposeOnStdin` |
| `TestComposeUpEnvMaskedInResult` | The `Result` names env keys only; neither it, the error of a failed call nor the `Echo` of a dry run shows a value or the file | new |
| `TestComposeRefusals` | An empty file, a bad project, a directory that is empty, leads with `-`, or fails `CheckHostPath`, and a bad env entry are refused on both verbs and both cores, unshown | new |
| `TestComposePodmanIsUnsupportedBeforeAnyRun` | `ErrUnsupported` on all three compose methods before any run and before any argument check | new |
| `TestComposeFailureIsPlain` | A failed compose is the plain failure with its code and stderr; a done context never starts it | new |
| `TestComposeDigestEntry` | The digest is `ComposeDigest`'s and the entry is `<var>=<digest>`; order-independent, value-sensitive, `env` untouched | new |
| `TestStartStopRestartArgv` | `<engine> <verb> <name>` on both engines and behind a context, both streams on the writers | new; cases from A `TestLifecycleArgv` |
| `TestStartStopRestartFailureIsPlain` | A failed verb is the plain failure with its code, op and stderr; a done context never starts it | new |
| `TestStartStopRestartRefuseABadName` | A name failing `ValidName` is refused unshown before anything runs | new |
| `TestLogsArgv` | `logs [-f] [--timestamps] [--tail <n>] [--since <n>s] <name>` in order on both engines; zero leaves a flag out; `Since` in whole seconds rounded up; `FromNow` is `--tail 0`, alone or with `-f` | new; cases from A `TestLogsArgvPerPlatform` |
| `TestLogsPreviousRefusedBeforeAnyRun` | `Previous` is `ErrUnsupported` before any run, in `NoPrevious`'s words with no flag spelled | new |
| `TestLogsRefusals` | A bad name, a negative `Tail` or `Since` and `FromNow` with a `Tail` are refused unshown before anything runs | new |
| `TestLogsFailureIsPlain` | A failed `logs` is the plain failure; the stream was not kept, so no stderr is | new |
| `TestExecArgvPerPlatform` | `exec [-i] [-t] <name> <argv...>` for `Exec`, `ExecOutput` with and without stdin and `Attach` with each flag, on both engines, no `--` or `-c`, env carried | A `internal/runner/runner_test.go` `TestExecArgvPerPlatform` (docker and podman rows) |
| `TestExecArgvRefusesAnEmptyCommand` | No command is refused on `Exec`, `ExecOutput` and `Attach` on both engines | A `internal/runner/runner_test.go` `TestExecArgvRefusesAnEmptyCommand` |
| `TestExecArgvRefusesATTYWithoutStdin` | A terminal without input is `ErrNotStarted` and nothing runs | A `internal/runner/runner_test.go` `TestExecArgvRefusesATTYWithoutStdin` |
| `TestExecRefusals` | A NUL byte in any argument, and a bad or empty name, are refused on all three methods unshown | new |
| `TestExecPassesAMultiLineScriptAsOneArgument` | A script with newlines, a tab and a carriage return reaches `sh -c` as one untouched argument on all three methods | new; scenario from B `internal/container/transport_test.go` `TestTransportEchoHidesUploadBody` |
| `TestExecWritersAndFailures` | `Exec` streams both streams and keeps a failure's stderr; `ExecOutput` returns stdout unwritten, and on a failure that ran the stdout beside the error | new, changed (step 3) |
| `TestExecOutputFeedsStdin` | Non-nil stdin (empty included) adds `-i` and is fed; nil adds neither; `Result.Stdin` counts it | new |
| `TestTransportExecArgs` | `exec [-i] <name> argv...` with no `--`, stdin on the command | B `internal/container/transport_test.go` `TestTransportExecArgs` |
| `TestAttachRunsASessionOnTheFiles` | A session that ran is a nil error with its exit code; the runner attaches with the session env and no stdin bytes; one that never ran, or has no files, is `ErrNotStarted` | new |
| `TestTransportUpload` | The body goes on stdin through `sh -c 'cat > <dest>'`, never argv, a `Result` or an error | B `internal/container/transport_test.go` `TestTransportUpload` |
| `TestTransportUploadQuotesDest` | A quote in the destination cannot break out of the redirect | B `internal/container/transport_test.go` `TestTransportUploadQuotesDest` |
| `TestTransportEchoHidesUploadBody` | Over `runner.Echo` the upload is a byte count and the exec line is shown; the body is not | B `internal/container/transport_test.go` `TestTransportEchoHidesUploadBody` |
| `TestUploadMkdirAndEmptyBody` | `mkdir -p` of the parent first when asked; a nil or empty body is still stdin | new |
| `TestUploadRefusals` | A bad name, a destination that is empty, relative, `~` or holds a control character, refused unshown | new |
| `TestCopyArgv` | `cp <local> <name>:<dest>` and `cp <name>:<remote> <local>` on both engines; a failed copy is plain | new; cases from B `internal/container/transport_test.go` `TestTransportCopy` |
| `TestCopyColonRule` | A relative local with a colon that does not start with `.` is refused with the `./` advice; `./a:b`, `../a:b`, `.x:y`, `/abs/a:b` and a plain name pass | new |
| `TestCopyRefusals` | A bad name, an empty local, a leading `-`, a control character and an empty remote are refused on both methods unshown | new |
| `TestContainerTargetIsATarget` | The `Container` value satisfies `runner.Target`, and its seven methods run the client's commands with the name bound | new |
| `TestContainerTargetChecksTheNameWhenItRuns` | `Container` returns no error; each method refuses a bad name as `ErrNotStarted` before anything runs, unshown | new |
| `TestContainerTargetFollowsWith` | A target of the client `With` returns writes to the new writers | new |
| `TestPullAlways` | `always` is one `pull <ref>` with both streams on the writers, on both engines | new |
| `TestPullMissingInspectsFirst` | The empty word, `missing` and `if_not_present` inspect first and pull only when the image is absent; another inspect failure is returned and nothing is pulled | new |
| `TestPullNeverStopsWhenAbsent` | `never` inspects and pulls nothing; absent is `ErrNotFound` naming the policy; another failure is returned | new |
| `TestPullLeavesTheEngineToDecide` | `newer`, `daily`, `weekly` and `every_<d>` run nothing and return the not-run `Result` and a nil error | new |
| `TestPullRefusals` | A reference that is not one, and a word the engine's sink does not take (compose words on Docker, quadlet words on Podman), are refused unshown | new |
| `TestPullClassifiesLoginImageUnreachable` | Captured docker and podman messages read as image (`ErrNotFound`), unreachable (`ErrUnanswered`), login (`ErrRefused`) or plain, with the code and stderr kept; image wins over login; no kept text stays plain | new |
| `TestPullClassifierLeavesOtherFailuresAlone` | A pull that never started, or was cancelled, keeps the core's error | new |
| `TestPullNoLoginEver` | For every captured failure exactly one command runs (two behind an inspect), none is a login, `sudo` or `--config`, and the last is the pull | new |
| `TestPullHubDeniedNamesBothCauses` | A login failure names `<cli> login <registry>` of the reference (`docker login` for Docker Hub, `podman login <registry>` for a short name); "denied" also says the repository may not exist, "unauthorized" does not | new |
| `TestImageName` | The exported name is the last path element without tag or digest | new (step 3) |
| `TestFindUnionAndDedup` | The first listing matches a part of the name and the image names in listing order; the labelled listing adds the rows not there; no name repeats | new (step 3) |
| `TestFindSingleKeys` | A name part or an image name alone runs one listing; a label alone runs only the filtered listing; image names compare exactly; `RunningOnly` adds the status filter to each listing | new (step 3) |
| `TestFindRefusals` | No key, a bad label and a cancelled context run nothing; the label is never shown | new (step 3) |
| `TestFindFailures` | A listing that ran and failed is `runner.ErrUnanswered` with the code and stderr, in either listing, and no rows | new (step 3) |
| `TestConfigNotice` | Empty and the engine's own name give no notice; any other program, a path included, gives the one sentence | new (step 3) |
| `TestCLIRunsTheProgram` | On both engines every command runs `Config.CLI`, a Windows path with a space included; the plugin runs `<cli> compose`, standalone stays `docker-compose`; ops name the base name | new (step 3) |
| `TestExecOutputKeepsStdoutOnFailure` | A command that ran and exited non-zero returns its stdout beside the error, on the client and the bound target; a refusal returns none | new (step 3) |

### containercli/inspect, inspect_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestContainersArgv` | `container inspect <names...>`; no names is nothing to run; the base is copied | new |
| `TestDecodeDocker` | Every field from a docker answer, the name without its slash, networks sorted | new; fixture from A `internal/statusreport/parse_test.go` `dockerInspectJSON` |
| `TestDecodePodman` | A podman answer: the Healthcheck spelling, OOM and error state, secret names read from `Config.Secrets` | new; fixture from B `internal/container/inspect_test.go` `podmanInspect`, its secrets moved under `Config` as libpod defines them |
| `TestDecodePodmanTopLevelSecrets` | Secrets listed beside `Config` are still read; listed in both places, `Config` wins | new |
| `TestDecodeHealthSpellings` | The first spelling with a status wins; an empty Health does not hide a Healthcheck; no healthcheck is zero | new; cases from B `TestInspectHealthReadsBothSpellings` and `TestInspectDistinguishesNoHealthcheckFromUnknown` |
| `TestDecodeNeverReadsEnv` | No field can hold the environment, and a secret in `Config.Env` reaches nothing decoded | new |
| `TestDecodeRefuses` | Empty, blank, invalid, object and mistyped answers fail; `[]` and `null` are no containers | new; cases from B `TestInspectRejectsAnEmptyReply` and A `TestParseInspectFilterAndErrors` |
| `TestDecodePartial` | Missing fields decode as zero values | new; from B `TestInspectDecodesPartialOutput` |
| `TestPrintable` | C0, DEL and C1 controls and format characters (a bidi override, a zero-width space, a BOM) dropped; printable text, UTF-8 included, kept | new; cases from B `TestPrintableStripsControlCharacters` |
| `TestDecodeSecretRefs` | Podman's secrets come back with their IDs beside the shipped names, in the engine's order; a listing without IDs gives empty ones; docker gives none | new |
| `TestFind` | The container named exactly, never a prefix or an ID, never for an empty name | new |
| `TestDecodeImages` | The digests, entrypoint and command of each image in the engine's order; missing fields empty; no env field | new |
| `TestDecodeImagesRefuses` | Under `Decode`'s rules: no answer, a broken one and a single object are errors; an empty array is none | new |
| `TestPrintableIsRunnerPrintable` | `Printable` gives `runner.Printable`'s answer for every character class the package ever dropped | new |

### watch, watch_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestLoopRedraws` | Clear, header with the pass's time, refresh, pause; each refresh gets its own time | new; from B `internal/cli/watch_test.go` `TestWatchRedrawsInPlaceOnATerminal` |
| `TestLoopAppendsSections` | No escape bytes; one 60-column section line per refresh; a long title is not padded | new; from B `TestWatchAppendsWhenNotATerminal` and `TestWatchNeverRedrawsIntoAPipe` |
| `TestLoopRetriesAfterAFailedRefresh` | The failure goes to Warn with the retry interval, and the next refresh runs | new; from B `TestWatchKeepsGoingAfterAFailedRefresh` |
| `TestLoopTrimsTheFailureBeforeTheRetry` | An error ending in a newline, as one carrying a command's stderr does, is trimmed so the retry stays on its line | new; found adopting `LoopFrames` in A |
| `TestLoopEndsQuietlyOnCancel` | A refresh cut short by the cancel ends the loop with nil, no warning and nothing more written | new; from B `TestWatchEndsQuietlyWhenInterrupted` |
| `TestDefaultSleepHonoursCancel` | The default pause ends at once on cancel and runs out otherwise; Loop uses it when no Sleep is given | new; from B `TestWatchSleepHonoursCtrlC` |
| `TestLoopRefusesBadOptions` | An interval below 1s, no Out, no Warn or no refresh fails before anything is written | new |
| `TestCheckInterval` | 1s to 1h inclusive; the error names the range | new |
| `TestLoopFramesRedraws` | Each frame is the clear, the header with the time its pass started and the report, in one write; each refresh gets its own time | new; mirrors `TestLoopRedraws` |
| `TestLoopFramesAppendsSections` | Off a terminal each write is the 60-column section line and the report, with no escape byte | new; mirrors `TestLoopAppendsSections` |
| `TestLoopFramesKeepsTheLastFrameUntilTheNextIsCollected` | Nothing is written before the first refresh returns; during the second, Out holds exactly the first frame | new; from A `cmd/solmq-conn-util/main_test.go` `TestWatchStatusKeepsTheLastReportUntilTheNextIsCollected` |
| `TestLoopFramesWarnsAfterTheHeader` | A failed refresh writes its header and partial frame, then warns with the retry interval; the next refresh runs | new; mirrors `TestLoopRetriesAfterAFailedRefresh` |
| `TestLoopFramesDrawsNothingForARefreshCutShort` | A refresh that returns once the context is done, with nil or an error, writes nothing, warns nothing and ends with nil without another pause | new; from A `TestWatchStatusDrawsNothingForARefreshCutShort`, mirrors `TestLoopEndsQuietlyOnCancel` |
| `TestLoopFramesRefusesBadOptions` | An interval below 1s, no Out, no Warn or no refresh fails before anything is written | new; mirrors `TestLoopRefusesBadOptions` |
| `TestCanRedraw` | A regular file, no file and an unreadable file are not redrawn; a character device is, except the Windows null device, which is no console | new |
| `TestLoopEndsOnAUsageError` | A usage error from the refresh ends Loop after one pass and is returned as it is, with no Warn and no pause | new |
| `TestLoopEndsOnAWrappedUsageError` | A usage error wrapped with `%w` is still one and ends Loop the same way | new |
| `TestLoopFramesDrawsNothingForAUsageError` | After one good frame, a refresh that writes to its frame and returns a usage error draws nothing, so Out holds exactly the first frame; the error comes back and nothing is warned | new |
| `TestLoopFramesWritesNothingForAUsageErrorOnTheFirstPass` | With no earlier frame, a usage error leaves Out empty: no clear, no header, no frame | new |
| `TestAUsageErrorAfterCtrlCEndsBothFormsWithNil` | A usage error returned once the context is done is not returned; Ctrl-C wins and both forms end with nil | new |
| `TestLoopFramesTakesWritesFromSeveralGoroutines` | Two goroutines write many small chunks to the frame inside one refresh, as a command's two stream copiers do, and the frame that reaches Out holds every byte; meaningful under `DEV_RACE=1` | new (AB) |
| `TestLoopFramesDropsAWriteAfterTheRefreshReturned` | A write made to a refresh's frame writer after its pass, from the next refresh or after `LoopFrames` returned, is in no frame and is still reported as taken | new (AB) |

### watch, vt_windows_test.go

Built only on Windows.

| Test | What it covers | Source |
| --- | --- | --- |
| `TestEnableVTOnAConsole` | On a real console, `enableVT` reports whether escape processing is on once it returns, `CanRedraw` agrees, and the console's mode is restored; skipped where the process has no console | new |

`enableVT` is in `watch.go` since T2 and calls `terminal.EnableVT`; the console code
it reaches is `internal/terminal/console_windows.go`, built only on Windows, so its
lines are outside the recorded total, which is measured on Linux. `TestEnableVTOnAConsole`
runs its console branch only when the Windows gate runs in a real console window, which a
hosted runner is not; smoke S8 is the other check.

### watch/watchtest, watchtest_test.go

External package.

| Test | What it covers | Source |
| --- | --- | --- |
| `TestStopAfterRecordsPauses` | The pauses are recorded in order, nil is returned before the nth, the nth and every later pause end the loop with the context's error, and the slice read is a copy | new (AB) |
| `TestStopAfterEndsLoopFrames` | With a cancel, `LoopFrames` makes n passes and ends with nil, and each pause is the interval | new (AB) |
| `TestStopAfterNilCancel` | Without a cancel the nth pause returns `context.Canceled` and the loop ends the same way | new (AB) |
| `TestStopAfterCancelOfAnotherContext` | A cancel that belongs to another context is called and still ends the loop, since the nth pause returns `context.Canceled` | new (AB) |

### internal/build, build_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestCmdCopiesBase` | The argv is base then args, in a slice of its own; nothing else is set | new; the helper was copied in `containercli`, `kube` and `podman` |
| `TestStdinIsNeverNil` | An empty body is a non-nil slice, and the copy shares nothing | new |
| `TestShQuote` | One sh word with nothing expanded, a single quote included | new |
| `TestUploadScript` | The cat, and the quoted mkdir of the destination's directory first when asked | new |

### kube, kube_test.go, clientutil_test.go, client_test.go, pods_test.go, rollout_test.go, get_test.go, pods_client_test.go, namespace_test.go, pod_test.go, logs_test.go, target_test.go, secret_test.go, top_test.go, version_test.go, object_test.go, find_test.go

The builder tests (`kube_test.go`) are in package `kube`; `clientutil_test.go` is too, since it reaches private helpers. The client tests are an external package (`kube_test`): a rig (`client_test.go`) is a `Client` over a fake with two buffers as writers. Every refusal row asserts the error kind, that no command ran and that the refused value (`marker`) is absent from the error text; the Secret rule of `Get` is run in each spelling. A test that carries a lifted name keeps it, and `docs/design/2026-12-06-plan-t-clients.md` parts T7 and T8 list the rest. The T8 files (`pod_test.go`, `logs_test.go`, `target_test.go`, `secret_test.go`, `top_test.go`, `version_test.go`) are external too; a pod-target method carries no rule, so its tests assert the plain failure. `object_test.go` (T9) is external too. `NamespaceLabels`, `WhoAmI` and `ListLabelled` are not built, so no test names them.

| Test | What it covers | Source |
| --- | --- | --- |
| `TestApplyAndDelete` | `apply -f -` and `delete -f - --ignore-not-found` after the base, the manifest on stdin as a copy, never nil | new; cases from A `internal/runner/runner_test.go` `TestKubernetesDeployApplyOnStdin` and `TestKubernetesRemoveUsesDeleteVerb`, B `internal/k8s/cluster_test.go` `TestApplyOnStdin` and `TestDeleteStdin` |
| `TestNamespaceManifest` | The four lines both tools write; a name that is not a DNS-1123 label is refused | new |
| `TestParseNamespace` | `get namespace <ns> --ignore-not-found -o name`; exists, absent, unknown; the zero value is unknown | new; cases from B `internal/k8s/prep_test.go` `TestCreateNamespaceSkipsANamespaceThatExists`, `TestCreateNamespaceCreatesAnAbsentNamespace` and `TestCreateNamespaceDecidesByTheProbeWhenTheReadFails` |
| `TestMissingNamespace` | The refusal wrapped, what is missing, and the create command with the configured base | new; wording from B `TestCreateNamespaceStopsOnPreflightFailure` |
| `TestDeleteNamespace` | `delete namespace <ns> --ignore-not-found` | new; from B `TestDeleteNamespace` |
| `TestScaleAndRollout` | `scale`, `rollout restart` and `rollout status` with the namespace after the target; the 300s default | new; cases from A `TestLifecycleArgv`, B `internal/k8s/ops_test.go` `TestRestartPod` and `TestReplicasStart` |
| `TestForbidden` | Both kubectl refusal spellings are refusals; NotFound, a timeout and a refused connection are not | new |
| `TestGet` | Pods by selector, by name across all namespaces, one object, a name read with `--ignore-not-found`, jsonpath, nothing extra | new; cases from A `TestKubernetesPodsJSONArgv` and `TestKubernetesGetJSONArgv` |
| `TestExec` | `exec [-i] [-t] <pod> [-n ns] [-c container] -- <argv>`, no stdin set | new; cases from A `TestExecArgvPerPlatform` and B `internal/k8s/transport_test.go` `TestTransportExecArgs` |
| `TestExecRefuses` | An empty pod, an empty command and a terminal without stdin | new; from A `TestExecArgvRefusesATTYWithoutStdin` |
| `TestUpload` | The body on stdin only, the destination one quoted word, `mkdir -p` of its directory, an empty pod or destination refused | new; cases from B `TestTransportUpload` and `TestTransportUploadQuotesDest` |
| `TestLogs` | The target, namespace and container, then `-p`, `-f`, `--timestamps`, `--tail`, `--since`; `--tail 0` survives | new; cases from A `TestLogsArgvPerPlatform` and B `TestLogsPassthrough` |
| `TestValidLabel` | The DNS-1123 label rule, 63 characters at most | new; the rule is A's `lifecycleNameRE` (`cmd/solmq-conn-util/lifecycle.go`) |
| `TestBuildersCopyInputs` | No builder writes through the base | new |
| `TestValidKind` | Lower-case letters, digits, `.` and `-`, starting with a letter | new (T7) |
| `TestValidResource` | A resource name as `api-resources -o name` prints it (`pods`, `deployments.apps`, a long group), a letter or digit at each end, 253 characters at most; an empty name, an upper-case one, a leading or trailing `-` or `.`, a space, a comma, a `/`, a `_` and a newline are refused | new (T9) |
| `TestValidContext` | One word `charset.CheckValue` accepts and not starting with `-`, so cloud contexts with `:`, `/`, `@` and `_` pass | new (T7) |
| `TestProtected` | The cluster's own namespaces and an empty name; `nsgate.Protected` is this function | new (T7) |
| `TestCommandKeepsStderr` | Every command of a Client sets `KeepStderr`, puts the Forbidden rule first and carries the stdin and the extra rules after it | new (T7) |
| `TestWholeSeconds` | Whole seconds rounded up, zero is the default, a negative is an error | new (T7) |
| `TestChecks` | Each check is nil for a good value and an `ErrNotStarted` refusal that does not show the value for a bad one | new (T7) |
| `TestBuildersShareTheClientsArgv` | The builders and the Client's helpers write the same words | new (T7) |
| `TestNewRefusesBadConfig` | Each Config field outside its rule is refused with the plain error, no Client and no value shown | new (T7) |
| `TestConfigCheck` | Each row of `Config.Check`: the CLI, a `ContextFile` with a leading dash and the Context are a `*clientcore.ConfigError` with the field and the text `New` returns, a `ContextFile` refused by `charset.CheckHostPath` stays that check's plain error, an accepted Config is nil, and no value is shown | new (plan AF) |
| `TestNewRefusesABadSetup` | A Setup with no Runner is refused with the plain check's error | new (T7) |
| `TestNewRefusesNamespaceFlagInContext` | A context cannot carry a namespace flag or any second token into the argv | new (T7) |
| `TestNewFlagsAreOneTokenEach` | The program, the kubeconfig and the context are single argv tokens before the method's own arguments | new (T7) |
| `TestContextAccessor` | `Context` is the configured name, or empty | new (T7) |
| `TestPinWins` | With `Config.Context` set, `Pin` returns the receiver and runs nothing | new (T7) |
| `TestPinCurrentContext` | `Pin` reads `current-context`; the client it returns carries `--context` on every command, the receiver carries none and nothing is shared | new (T7) |
| `TestPinKeepsTheWriters` | A client made by `With` and then pinned writes where `With` said | new (T7) |
| `TestPinNoContextReturnsReceiver` | "current-context is not set" is `ErrNoContext` with the receiver returned | new (T7) |
| `TestPinRefusesBadContextName` | An empty answer or one that is no context name is `ErrUnanswered` with the receiver and the name never shown; any other failure is plain | new (T7) |
| `TestPinUnderEchoIsUnanswered` | A runner that only echoes gives no context, so `Pin` is `ErrUnanswered` with the receiver | new (T7) |
| `TestKubernetesDeployApplyOnStdin` | A deploy is one `kubectl --context prod apply -f -` with the manifest on stdin and nowhere else | A `internal/runner/runner_test.go` |
| `TestApplyOnStdin` | Apply is `apply -f -` with the manifest on stdin | B `internal/k8s/cluster_test.go` |
| `TestDeployBrokerApply` | The rendered custom resource is applied in one call with the broker's name in the stdin | B `internal/k8s/deploy_test.go` |
| `TestApplyNoNamespaceFlag` | The documents carry their namespaces, so apply never adds `-n` | new (T7) |
| `TestApplyRefusesAnEmptyManifest` | A manifest with no document is refused and nothing runs | new (T7) |
| `TestApplySizeRefusalNamesObjectAndSize` | A document over `kubernetes.ObjectLimit` is refused naming the object and its size and never its content; one of exactly the limit is applied; an object the scan cannot name is named by position | new (T7) |
| `TestApplyCancelIsNotTimedOut` | Apply waits on no deadline, so a context that ended while it ran is the plain failure wrapping the context's error; one done before it started is `ErrNotStarted` | new (T7) |
| `TestRefusedKindFromForbidden` | A Forbidden on the kept stderr is `ErrRefused` from every method, with the stderr and exit code kept; NotFound and any other failure are plain | new (T7) |
| `TestDeleteTimeout` | The timeout in whole seconds rounded up, zero is the default, a negative is refused with nothing run; a wait that ran out, by kubectl's line or by the context, is `ErrTimedOut` | new (T7) |
| `TestDeleteRefusesCRDAndNamespace` | A Namespace document always, a CustomResourceDefinition unless `CRDs`, a List, an unreadable kind and an empty manifest are refused naming the position, never a value | new (T7) |
| `TestNamespaceState` | Exists and absent have a nil error; every other outcome is `NamespaceUnknown` with the kind that says why; nothing runs for a bad name | new (T7) |
| `TestNamespaceStateUnknownWithTypedError` | The zero value `NamespaceUnknown` comes back with a typed error | new (T7) |
| `TestEmptyAnswerIsAbsent` | An empty answer with exit 0 is a namespace that does not exist, with a nil error | new (T7) |
| `TestNamespaceStateUnderEchoIsUnanswered` | A runner that only echoes has no answer | new (T7) |
| `TestDeleteNamespaceProtected` | The cluster's own namespaces, an empty name and a name that is no label are refused with nothing run and no name shown; any other is deleted with the timeout | new (T7) |
| `TestDeleteNamedRefusesNamespaceAndCRD` | A namespace or CustomResourceDefinition kind in every spelling, with or without a group, a kind outside the grammar, no name, a bad name or namespace and a negative timeout are refused with nothing run | new (T7) |
| `TestDeleteNamed` | The argv with the names in order, `-n` only for a namespaced kind, the timeout in whole seconds, `ErrTimedOut` for a wait that ran out | new (T7) |
| `TestRunAndOutput` | Arguments follow the program and flags, stdin is fed, `Run` writes both streams to the writers and `Output` returns stdout; none, or a control character, is refused with nothing run | new (T7) |
| `TestWithRedirectsOutput` | `With` returns a copy that writes to its own writers and leaves the original's alone; nil discards a stream | new (T7) |
| `TestOutputAnyExitKeepsStdoutOnANonZeroExit` | With `AnyExit`, `Output` returns the stdout of a command that exited 1 together with the error (code and stderr kept); without it the bytes are dropped; `Run` ignores the option | new (T9) |
| `TestOutputAnyExitReturnsNothingWhenNotRun` | A command that never started because the context had ended returns nil bytes whatever `AnyExit` says | new (T9) |
| `TestPodsOf` | Each kind keeps the names of its own shape and nothing else, sorted: `myapp` against `myapp-web`, a StatefulSet against a Deployment, an indexed Job, a CronJob, the 63-character cut, an empty input | new (T7) |
| `TestPodsOfRefusals` | A kind outside the six words and a name that is no subdomain are refused with no pod kept and the value not shown | new (T7) |
| `TestScale` | `scale <kind>/<name> [-n <ns>] --replicas=<n>`; zero is a count; no namespace leaves `-n` out | new (T7) |
| `TestScaleRefuses` | A kind, name or namespace outside its rule and a negative count are refused with nothing run and no value shown | new (T7) |
| `TestReplicasStop` | The three StatefulSets of a high-availability set are scaled to zero one after the other with the namespace after the target; a failing scale is the plain failure | B `internal/k8s/ops_test.go` |
| `TestRolloutRestart` | `rollout restart <kind>/<name> [-n <ns>]`; a bad kind, name or namespace is refused with nothing run | new (T7) |
| `TestRolloutStatusZeroIsDefault` | Zero is 300s, a given timeout is whole seconds rounded up, a negative is refused, a bad kind, name or namespace is refused with nothing run | new (T7) |
| `TestRestartPodWarnsWhenTheRolloutWaitIsRefused` | A refused wait is `ErrRefused` with the stderr kept (the warning stays in the tool); a wait that ran out, by kubectl's line or the context, is `ErrTimedOut` and not a refusal | B `internal/k8s/ops_test.go`; the policy half stays in the tool |
| `TestRolloutAndScaleCarryTheFlags` | `oc`, the kubeconfig and the context come before the words on `Scale`, `RolloutRestart` and `RolloutStatus` | new (T7) |
| `TestClientGet` | The builder's argv for each option, the bytes returned as they are | new (T7); cases from `TestGet` above |
| `TestGetCarriesTheFlags` | `oc`, the kubeconfig and the context come before the words | new (T7) |
| `TestGetErrorKinds` | NotFound is `ErrNotFound`, Forbidden `ErrRefused`, another failure plain, with the stderr kept; an empty answer with exit 0 is no error | new (T7) |
| `TestGetRefuses` | No word, a word with a shell, space or control character or a leading `-`, an output outside the list, a selector (pointing to `Pods`), `IgnoreNotFound` with no object name: refused with nothing run and no value shown | new (T7) |
| `TestGetRefusesSecretJSON` | A Secret read is refused unless `Output` is `name`, in every spelling (`secret`, `secrets`, `Secret`, `secrets.v1`, `pods,secrets`, `secret/x`, among several words); `-o name` is allowed, and a kind that only starts like it is no Secret | new (T7) |
| `TestPods` | One `get pods -n <ns> -o name`; only the workload's pods come back, sorted, out of a namespace that holds others | new (T7) |
| `TestPodsCarriesTheFlags` | `oc`, the kubeconfig and the context come before the words | new (T7) |
| `TestPodsEmptyAnswer` | No output, blank lines or no pod that fits is an empty list and a nil error | new (T7) |
| `TestPodsUnanswered` | A line that is not `pod/<name>` with a subdomain name is `ErrUnanswered`, the line not shown, no list | new (T7) |
| `TestPodsReadFailures` | A refused read is `ErrRefused`; another failure is plain | new (T7) |
| `TestPodsRefuses` | A kind `PodsOf` does not list, a name that is no subdomain and a namespace that is no label or is empty are refused with nothing run | new (T7) |
| `TestClientMissingNamespace` | The shipped wording with the Client's own program and its `--kubeconfig=` and `--context=` tokens in the `create namespace` line; the refusal wrapped | new (T7) |
| `TestClientMissingNamespaceAfterPin` | A pinned Client words the line with the context it found | new (T7) |
| `TestExecArgvPerPlatform` | `exec [-i] [-t] <pod> [-n <ns>] [-c <c>] -- <argv...>` for `Exec`, `ExecOutput` (with and without stdin) and `Attach`, with the defaults and under `oc` with the kubeconfig and the context | new (T8); cases from A `TestExecArgvPerPlatform` |
| `TestExecArgvRefusesAnEmptyCommand` | An exec with nothing to run is refused on every method before anything runs | A `TestExecArgvRefusesAnEmptyCommand` |
| `TestExecArgvRefusesATTYWithoutStdin` | A terminal the child cannot read from is refused and not run | A `TestExecArgvRefusesATTYWithoutStdin` |
| `TestExecRefusals` | An argument holding a NUL byte is refused on `Exec`, `ExecOutput` and `Attach` before anything runs and the error shows none of it; any other control character is no refusal | new (T8) |
| `TestExecPassesAMultiLineScriptAsOneArgument` | A script of several lines, with tabs and a carriage return, reaches `sh -c` as one argument after `--`, untouched, on every method | new (T8) |
| `TestExecWritersAndFailures` | `Exec` streams both streams and keeps the stderr of a failure; `ExecOutput` returns stdout without writing it, and on a failure that ran the stdout beside the error | new (T8), changed (step 3) |
| `TestExecNoRuleNamesARefusal` | An RBAC line on stderr is the plain failure with its code, never `ErrRefused`, on every method that runs a command | new (T8) |
| `TestExecOutputFeedsStdin` | Stdin is fed and adds `-i` when non-nil, an empty slice included; nil adds no flag; the `Result` keeps the byte count and nothing more | new (T8) |
| `TestTransportExecArgs` | The pod exec is `exec [-i] <pod> -n <ns> -- argv...`, stdin rides on the command and not on argv, and both writers see what the command printed | B `TestTransportExecArgs` |
| `TestCLIAndShellAreInteractive` | The broker CLI and a shell are sessions with stdin and a terminal, `exec -i -t <pod> -n <ns> -- cli -A` and `-- bash` | B `TestCLIAndShellAreInteractive` |
| `TestAttachRunsASessionOnTheFiles` | A session that ran is a nil error whatever its exit code, which is the `Result`'s; the runner is asked to attach with no stdin bytes; one that never ran is `ErrNotStarted` | new (T8) |
| `TestInstallScriptArgv` | The status script goes to the connector container of pod-0 as `exec -i <pod> -n <ns> -c <c> -- sh -c <script>`, with the parent directory made first | A `TestInstallScriptArgv` |
| `TestInstallScriptPassesScriptOnStdinNotArgv` | The script body is stdin, never an argument, a `Result` or an error | A `TestInstallScriptPassesScriptOnStdinNotArgv` |
| `TestTransportUpload` | The body goes on stdin through `sh -c 'cat > <dest>'` and never into argv, a `Result` or an error | B `TestTransportUpload` |
| `TestTransportUploadQuotesDest` | A quote in the destination cannot break out of the `cat >` redirect | B `TestTransportUploadQuotesDest` |
| `TestTransportEchoHidesUploadBody` | Over `runner.Echo` the upload shows as a byte count and the exec line as a normal command against the pod; the body is never printed | B `TestTransportEchoHidesUploadBody` |
| `TestUploadMkdirAndEmptyBody` | `mkdir` makes the parent directory first; an empty or nil body is still stdin, so the file is created empty | new (T8) |
| `TestUploadRefusals` | A destination that is not absolute or holds a control character is refused before anything runs and the error shows neither | new (T8) |
| `TestTransportCopy` | `cp [-n <ns>] [-c <c>] <local> <pod>:<dest>` and `cp [-n <ns>] [-c <c>] <pod>:<remote> <local>`, with the client's flags in front and both streams on the writers | B `TestTransportCopy` |
| `TestCopyColonRule` | A local path with a colon is refused whatever its form (no `./` remedy), with the advice to give a path without one; a colon in the path inside the pod is no refusal | new (T8) |
| `TestCopyRefusals` | Every other copy refusal happens before anything runs on both methods, and none shows the refused value | new (T8) |
| `TestPodRefusals` | A `Pod` outside its rules is refused on every method that takes one before anything runs, naming the field and never showing the value | new (T8) |
| `TestPodMethodsStopOnADoneContext` | A context that had already ended stops each method that takes one before its command starts, as `ErrNotStarted` | new (T8) |
| `TestLogsArgvPerPlatform` | `logs <pod> [-n <ns>] [-c <c>] [-p] [-f] [--timestamps] [--tail <n>] [--since <n>s]` in a fixed order, streamed; zero `Tail` or `Since` leaves its flag out and `Since` is whole seconds rounded up; with the defaults and under `oc` | new (T8); cases from A `TestLogsArgvPerPlatform` and B `TestLogs` |
| `TestLogsFromNow` | `FromNow` is `--tail 0` where `--tail <n>` stands, alone, with `Follow` and with `Since`, on a pod and on a workload; a zero `Tail` beside it is no conflict; with a `Tail` it is refused before anything runs, naming the two options and showing no value | new (T8) |
| `TestLogsRefusals` | A negative `Tail` or `Since` and `FromNow` with a `Tail` are refused before anything runs, as `ErrNotStarted`, on a pod and on a workload | new (T8) |
| `TestWorkloadLogsArgv` | `logs <kind>/<name> -n <ns>` with `Logs`' flags for each of the five kinds, no container; the log and kubectl's note of the pod it chose both reach the writers | new (T8) |
| `TestWorkloadLogsRefusals` | Each of the five kinds is accepted; any other word, a cronjob, a capital, an empty kind, a kind with a group and a bad name or namespace are refused with nothing run and no value shown | new (T8) |
| `TestPodTargetIsATarget` | The value of `Pod` satisfies `runner.Target` (pinned by `var _`), and each of its seven methods runs the command of the client's own method with the pod bound, namespace and container included | new (T8) |
| `TestPodTargetChecksThePodWhenItRuns` | `Pod` takes any value and returns no error; each method refuses a bad pod as `ErrNotStarted` before anything runs and does not show it | new (T8) |
| `TestPodTargetFollowsWith` | A target of the client `With` returns writes to the new writers and the original's stay empty | new (T8) |
| `TestSecretKeysNamesOnly` | `get secret` with a constant template that prints key names and no value; names in the order printed, a carriage return and blank lines dropped, a Secret with no data is an empty list | new (T8) |
| `TestSecretKeysKinds` | A refused read is `ErrRefused`, a NotFound line `ErrNotFound`, any other failure plain, and a context that has ended starts nothing | new (T8) |
| `TestSecretKeysUnreadableLine` | A line that is no key name is `ErrUnanswered` and the error does not show it | new (T8) |
| `TestMissingKeys` | The keys of `want` that are not in `have`, in `want`'s order, each once; nil when none is missing | new (T8) |
| `TestCheckSecretKeysMissingNamesKeysOnly` | Every key present is no error; a missing key is `ErrNotFound` naming the Secret, the namespace and the missing keys and no key that is there; the kinds of `SecretKeys` are kept | new (T8) |
| `TestSecretValueNeverLeaks` | The decoded bytes are the value, and neither it nor its base64 form is on any argv, in a `Result`, in either writer or in any error of any failing case | new (T8) |
| `TestReadSecretKeyArgvAndDecoding` | The argv names the key in a jsonpath, the base64 answer is decoded into a new slice, and the bytes come back as they are (a final line break and a null stay) | B `TestReadSecretKeyArgvAndDecoding` |
| `TestReadSecretKeyEscapesADottedKey` | Every `.` of the key is written as a backslash and a dot in the jsonpath; a key with a dash or an underscore is written as it is | B `TestReadSecretKeyEscapesADottedKey` |
| `TestReadSecretKeyRefusesAnEmptyReading` | An empty answer, or one of white space alone, is `ErrNotFound` and no bytes come back | B `TestReadSecretKeyRefusesAnEmptyReading` |
| `TestReadSecretKeyRefusesNonBase64` | An answer that is not base64 is `ErrUnanswered` and the error does not show it | B `TestReadSecretKeyRefusesNonBase64` |
| `TestSecretValuePlainFailureOnARefusedRead` | The Secret class keeps no stderr, so kubectl's Forbidden text is the plain failure and not `ErrRefused`; the reason still reaches the stderr writer | new (T8) |
| `TestSecretRefusals` | A namespace that is no label, a name that is no subdomain, a key that is no key name and a missing or bad key list are refused with nothing run and no value shown, by each of the three methods | new (T8) |
| `TestKubernetesTopArgv` | One `top pod -n <ns> --containers --no-headers` whatever the number of pod names, which are not on the argv; rows come back as kubectl printed them; `oc` and the flags come before the words | A `TestKubernetesTopArgv` |
| `TestKubernetesTopWithoutMetricsAPIWraps` | "Metrics API not available" on stderr is `ErrUnsupported`, with the stderr kept | A `TestKubernetesTopWithoutMetricsAPIWraps` |
| `TestTopRows` | A line with fewer than four fields is skipped, a row of a pod not asked for is dropped, a pod with no row has none, two containers are two rows, the order printed is kept, extra fields and blank lines are ignored | new (T8) |
| `TestTopKinds` | A refused read is `ErrRefused`, the metrics text is `ErrUnsupported` only on stderr, any other failure is plain, and a context that has ended starts nothing | new (T8) |
| `TestTopRefusals` | A namespace that is no label or is empty, no pod name and a pod name that is no subdomain are refused with nothing run and no value shown | new (T8) |
| `TestReachable` | `version -o json` is the argv, with `oc` and the flags before it, and a good answer is both versions and a nil error | B `TestReachable` |
| `TestServerVersionAnswers` | kubectl's shape, `oc`'s shape with its extra fields, and the answers that are no version: no `serverVersion`, an empty one, and text that is not JSON | new (T8) |
| `TestServerVersionNoAnswer` | kubectl prints its own version and exits 1 when the server is away: `ErrUnanswered` with the hint, the code and the stderr kept, and no versions | new (T8) |
| `TestServerVersionKeepsOtherKinds` | A refused read stays `ErrRefused` and a context that has ended starts nothing, so neither is blamed on the API server | new (T8) |
| `TestObjectString` | The lower-case kind, a slash and the name | new (T9) |
| `TestFindMatches` | Each key keeps what matches it, in listing order without repeats; image names read the pod spec of a Pod, a Deployment and a CronJob, init containers included, and nothing of other kinds; labels match in Go | new (step 3) |
| `TestFindSkipsItemsItCannotRead` | An item that is not an object, a workload without a pod template and a pod whose containers are not a list match no image and are left out, with no error | new (step 3) |
| `TestFindKeepsItemsUnchangedAndReadsOneNamespace` | The matched items are the answer's own bytes in a List document; a namespace gives `-n` and no `--all-namespaces`; no selector is passed | new (step 3) |
| `TestFindRefusals` | A Secret kind in any spelling, a bad kind, no key, a bad label and a bad namespace are refused before anything runs, none shown | new (step 3) |
| `TestFindFailures` | A refused read is `runner.ErrRefused` and `IsForbidden`; an answer that is not JSON is `ErrUnanswered` with no text shown; another failure is plain | new (step 3) |
| `TestIsForbidden` | An RBAC refusal in the kept stderr, or the kind `ErrRefused`, is forbidden, through a wrap too; any other error and nil are not | new (step 3) |
| `TestConfigNotice` | Empty, `kubectl` and `oc` give no notice; any other program, an absolute path to kubectl included, gives the one sentence | new (step 3) |
| `TestCLIRunsTheProgram` | `Config.CLI` is `Argv[0]` of every command, a Windows path with a space included; ops name its base name | new (step 3) |
| `TestExecOutputKeepsStdoutOnFailure` | A pod command that ran and exited non-zero returns its stdout beside the error, on the client and the bound target; a refusal returns none | new (step 3) |

### kube/rbac, rbac_test.go, run_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestCanIArgv` | Cluster-scoped and all-namespaces questions asked cluster-wide, namespaced ones in their namespace, a named probe, a subresource flag, the context's namespace when none is given, any case, and one named namespace asked in itself (`namespaces/<name> -n <name>`, whatever `Namespace` and `AllNamespaces` say) | new; cases from B `internal/k8s/preflight_test.go` `TestCanIArgsScopesByResourceKind` and A `TestPreflightReadVerbsAskOnlyWhatTheyUse` |
| `TestClusterScoped` | The cluster-scoped resources, in any case | new; the table is B's `clusterScoped` |
| `TestAnswer` | The last non-empty line, past warnings, blank lines and CRLF | new; cases from B `TestCanIAnswerReadsTheLastLine` |
| `TestRefused` | `no`, `no - ...` and `no (...)`; `nope`, `no such host`, empty and `yes` are not | new; cases from B `TestCanIRefusedReadsEveryRefusalSpelling` |
| `TestVerdict` | A refusal under exit 1 is answered; a yes with an error is not trusted | new; cases from B `TestCanIAnswersWithoutFailing` |
| `TestCheck` | A warned yes passes; refusals name the permission, the place (a namespace, the current namespace, the cluster) and the binding to ask for; no verdict wraps the cause with kubectl's words and the login hint; an unreadable answer is refused; a named namespace is refused as `namespace "<name>"` with a role binding | new; cases from B `TestPreflightRefusalIsNotAllowed`, `TestPreflightAcceptsAWarnedYes` and `TestPreflightRefusesAnUnreadableAnswer`, A `TestPreflightRefusalNamesThePermission` |
| `TestProbeString` | `get pods/log`, `bind clusterroles/<name>` | new |
| `TestRunArgv` | Each probe shape is asked as `CanI` asks it, after the program, a named namespace in itself, and the `Result` names the command | new (T9) |
| `TestRunReadsTheVerdict` | A yes passes, also under a warning printed above it; a warning above a refusal does not hide it | new (T9) |
| `TestRunDeniedIsRefusedBothWays` | kubectl exits 1 on `no`, which is still an answer: a `*RefusedError` that `errors.As` finds and `errors.Is` reads as `runner.ErrRefused`, in each of kubectl's spellings | new (T9) |
| `TestPreflightRefusalIsARefusedError` | A refusal, in any spelling and with a non-zero exit, is a `*RefusedError`; a probe nobody could answer is not and keeps its log-in advice; the advice names a role binding for a namespaced kind, a cluster role binding for a cluster-scoped one, and a role binding for a named namespace | B `internal/k8s/preflight_test.go`, same name, carried onto `Run` |
| `TestRunRefusesBeforeRunning` | A nil client and each argument outside its rule (verb, resource, name, subresource, namespace) is `ErrNotStarted` with code -1 and the not-run `Result`; nothing runs and the value is not shown | new (T9) |
| `TestRunNoVerdictIsUnanswered` | A command that exited non-zero with no verdict (an expired login) is `ErrUnanswered` with the code and stderr kept, the login hint and kubectl's words once, whatever kind the client gave the failure | new (T9) |
| `TestRunExitZeroWithoutAYesIsUnanswered` | An exit 0 that is not `yes` is `ErrUnanswered`: a wrapper changed the output | new (T9) |
| `TestRunEchoIsReturnedUnchanged` | Under `runner.Echo` the client's `ErrUnanswered` comes back as it is, with no login hint | new (T9) |
| `TestRunCancelledContextIsReturnedUnchanged` | A context that has ended starts nothing, and the client's error is not blamed on the login | new (T9) |
| `TestRunKeepsBothStreamsOffTheWriters` | The verdict is read, never printed, and kubectl's "not namespace scoped" warning does not reach the client's writers | new (T9) |
| `TestRefusedErrorIs` | A `*RefusedError` is `runner.ErrRefused`, also wrapped, and no other kind | new (T9) |

### kube/nsgate, nsgate_test.go, rig_test.go, read_test.go, occupants_test.go, decide_test.go

`rig_test.go` holds no test, only the rig (a `Client` over a fake with two buffers as writers), the argv helpers and `execTemplate`, which runs the listing template with Go's `text/template` over JSON fixtures decoded the way kubectl decodes them. The nsgate tests are in package `nsgate`, since they reach the template constant.

| Test | What it covers | Source |
| --- | --- | --- |
| `TestProtected` | The cluster's own namespaces and an empty name | new; the list is both tools' |
| `TestListArgv` | One JSON query and no `--ignore-not-found`; the base is copied | new; from A `TestRemoveNamespaceProbeArgvIsOneQuery` and B `internal/k8s/namespace_test.go` `TestNamespaceContentsAsksOneQuestion` |
| `TestDeleteProbe` | `delete namespaces`, cluster-wide | new |
| `TestOccupantsCountsForeignObjects` | Foreign objects count, sorted, lower-case kinds; an empty list has none | new; cases from A `cmd/solmq-conn-util/main_test.go` `TestNamespaceOccupantsRules` and `TestNamespaceOccupantsAreSortedAndLabelled`, B `TestNamespaceContentsReportsRealOccupants` |
| `TestOccupantsDiscountsClusterDefaults` | Both tools' defaults are left out; another service account's token and a look-alike name count | new; cases from A `TestNamespaceOccupantsRules`, B `TestNamespaceContentsDiscountsWhatKubernetesPutsThere` and `TestNamespaceContentsIgnoresClusterPolicyObjects` |
| `TestOccupantsDiscountsOwnedAndTerminating` | Owned objects by kind and name; a uid chain; a custom resource root that is not listed; a terminating owner and its child; a uid that does not match keeps counting | new |
| `TestOccupantsNameCollisionAcrossKinds` | Owning a Deployment says nothing about a claim of the same name or what it owns | new |
| `TestOccupantsStatefulSetPVCsCount` | A StatefulSet's claims keep the namespace | new; from B `TestRetainedPVCsKeepTheNamespace` |
| `TestOccupantsOwnershipBlind` | With no owned objects, a deployment's own leftovers count | new |
| `TestOccupantsRefusesUnreadable` | Empty, blank, not JSON, no items, null items, a single object, an item with no kind or name: each keeps the namespace | new; cases from A `TestNamespaceOccupantsRejectsUnreadableOutput` and B `TestNamespaceContentsErrorMeansOccupied` |
| `TestNamespaceOccupantsDiscountsWhatKubernetesPutsThere` | The default ServiceAccount, `kube-root-ca.crt` and the default service account's token Secret are in every namespace and do not count | B `internal/k8s/namespace_test.go`, same name, over `Read` and `Listing.Occupants` |
| `TestNamespaceOccupantsIgnoresClusterPolicyObjects` | A LimitRange, a ResourceQuota and an Event do not keep a namespace | B `internal/k8s/namespace_test.go`, same name, over `Read` and `Listing.Occupants` |
| `TestNamespaceOccupantsReportsRealOccupants` | Another team's objects count, named as lower-case kind/name | B `internal/k8s/namespace_test.go`, same name, over `Read` and `Listing.Occupants` |
| `TestNamespaceOccupantsDiscountsTheBrokerAndWhatItOwns` | The broker custom resource and what it owns by `ownerReferences`, and the Secrets the tool builds, do not count; a foreign Deployment does; the tool's objects are `kube.Object` values | B `internal/k8s/namespace_test.go`, same name, with `kube.Object` and the `Listing` |
| `TestNamespaceOccupantsErrorMeansOccupied` | A listing that cannot be read is an error that says the namespace is kept, with the zero `Listing`; the namespace's name is not in the text (B also wanted it) | B `internal/k8s/namespace_test.go`, same name, adapted to `Read`'s errors |
| `TestNamespaceOccupantsSkipsWhenTheRunnerAnswersNothing` | `Echo` and a silent runner give no listing: B's skipped check is `runner.ErrUnanswered` and the zero `Listing` here, so the namespace is kept | B `internal/k8s/namespace_test.go`, same name, adapted: an error instead of a skip |
| `TestNamespaceOccupantsAsksOneQuestion` | Two quiet calls, not B's one: `api-resources` to find the listable kinds, then a template read, never `-o json` and never `--ignore-not-found` | B `internal/k8s/namespace_test.go`, same name, adapted to the two calls |
| `TestListingOccupantsRows` | Each row of the built-in discount list leaves an object out, held to its API group, so the same kind and name in another group counts | new (T9) |
| `TestListingOccupantsEndpoints` | An Endpoints follows its Service: left out when the Service is owned or itself left out, counted when no such Service does | new (T9) |
| `TestListingOccupantsOwnedInAnyGroup` | An owned object is left out by kind (any case) and name in any API group, and what it owns goes with it | new (T9) |
| `TestListingOccupantsRepeatsAndOrder` | One kind and name listed under two API groups counts once; the result is sorted | new (T9) |
| `TestListingOccupantsNilOwned` | With no owned objects a deployment's own leftovers count too, and so does what they own | new (T9) |
| `TestListingOccupantsZeroListing` | Nothing read is no occupant, with or without owned objects | new (T9) |
| `TestListTemplateRoundTrip` | A usual list, run through the template the way kubectl does, reads back as the objects it holds, with the group, owners, type and the one annotation | new (T9) |
| `TestListTemplateOptionalFields` | An item missing any optional field, or holding it as null, still executes and reads back as empty | new (T9) |
| `TestListTemplateNeverPrintsValues` | A Secret's `data` and `stringData`, a ConfigMap's `data` and `binaryData`, the last-applied annotation and any other annotation are not in the output | new (T9) |
| `TestListTemplateKeepsHostileNamesOnOneLine` | A name, uid or owner holding a tab, a newline or a quote stays one field on one line and reads back as it was | new (T9) |
| `TestListTemplateText` | The template is plain ASCII with no control character and names no field that holds a value | new (T9) |
| `TestReadMetadataOnly` | The `get` call carries the template and `--allow-missing-template-keys`, never `-o json`, and no Secret or ConfigMap value shows in the `Listing`, `Result`, error or either writer | new (T9) |
| `TestReadArgv` | The exact argv of both calls, and the `Result` is the last call's | new (T9) |
| `TestReadKindsDropRepeatsKeepOrder` | Repeated kinds in the `api-resources` answer are dropped and the order of first sightings is kept | new (T9) |
| `TestReadRefusals` | A nil client and a namespace that is no DNS label run nothing, and the value is not shown | new (T9) |
| `TestReadKindsGrammar` | An `api-resources` line that is no resource name, or no line at all, is `ErrUnanswered`, no second call is made and the line is not shown | new (T9) |
| `TestReadRefusesUnreadableListing` | A `get` answer that is not exactly the template's output is `ErrUnanswered` with the zero `Listing` and none of it in the text: no first line, a top kind that is not `List`, no last line, a line that does not parse, an object with no name or kind, the raw object kubectl prints when a template fails | new (T9) |
| `TestReadEmptyNamespace` | The template's output for an empty namespace is a listing with no occupant, not an error | new (T9) |
| `TestReadPartialKeepsNamespace` | A command that exited non-zero, even after printing the rest, is `ErrPartial` with the code and stderr kept, the zero `Listing` and a text that says the namespace is kept; a failing `api-resources` makes no second call | new (T9) |
| `TestReadEchoUnchanged` | A runner that only echoes gives the client's `ErrUnanswered` as it is, never `ErrPartial`, after the first call alone | new (T9) |
| `TestReadCancelledContext` | A context that has ended stops the first command before it starts, and the client's error comes back as it is | new (T9) |
| `TestReadKeepsBothStreamsOffTheWriters` | Both calls are quiet: no stdout or stderr of either reaches the client's writers | new (T9) |
| `TestDecideTable` | Every row of the question table, all eight combinations of terminal, `--no-prompt` and `--delete-namespace` | new (T9) |
| `TestDecideReasonsNameBothFlags` | A `Keep` says in one sentence which flags delete the namespace | new (T9) |
| `TestDecideZeroActionIsKeep` | The zero `Action` keeps the namespace, so a gate that set none never deletes | new (T9) |
| `TestDeleteNamespaceName` | The bare flag name `delete-namespace` | new (T9) |
| `TestDeleteProbeFor` | `delete namespaces` of the one named namespace, with no namespace of its own | new (T9) |

### kube/kubetest, kubetest_test.go

External package.

| Test | What it covers | Source |
| --- | --- | --- |
| `TestCanI` | A probe is answered `yes` unless an entry refuses it; an entry matches on its verb, its resource, both, or neither when a field is empty, and a resource is compared up to a slash | new (AB) |
| `TestCanINoRefusalsAndFlags` | With nothing to refuse every probe is `yes`, and the probe is found after the program and ahead of flags | new (AB) |
| `TestCanIPassesOtherCallsToRest` | A call that is no probe, `auth can-i` with too few tokens after it included, goes to `rest`, or gets the zero `Reply` with a nil `rest` | new (AB) |
| `TestCanICopiesRefuse` | Editing the `refuse` slice after the call does not change the script | new (AB) |
| `TestCanIThroughRbacRun` | The answers are the ones `rbac.Run` reads: an allowed probe is nil and a refused one is a `*rbac.RefusedError` that answers `runner.ErrRefused` | new (AB) |
| `TestVersionThroughServerVersion` | The answer is the one `kube.Client.ServerVersion` reads: `v1.30.0` on both sides, with and without a context flag in front of the command | new (step 5, Part M) |
| `TestVersionPassesOtherCallsToRest` | A call that is no `version -o json`, `version` with other words included, goes to `rest`, or gets the zero `Reply` with a nil `rest` | new (step 5, Part M) |
| `TestNamespacesThroughNamespaceState` | The answer is the one `kube.Client.NamespaceState` reads as `NamespaceExists`, with and without a context flag in front of the command | new (step 5, Part M) |
| `TestNamespacesPassesOtherCallsToRest` | A call that is no namespace read (another kind, no `--ignore-not-found`, another output, no name, a delete) goes to `rest`, or gets the zero `Reply` with a nil `rest` | new (step 5, Part M) |
| `TestAskedByThroughRbacRun` | The probes `rbac.Run` sends are read back in the order made: verb, resource before a slash, the name after it (empty when none), the namespace of `-n` and the cluster-wide flag | new (step 5 follow-up, Part M) |
| `TestAskedBySkipsOtherCalls` | A call that is no probe is skipped wherever it stands, a trailing `-n` gives no namespace, and no probes give nil | new (step 5 follow-up, Part M) |
| `TestAfterThroughRbacRun` | The calls after the leading probes `rbac.Run` made are the ones that came next, a late probe stays, and the result is a copy | new (step 5 follow-up, Part M) |
| `TestAfterEdges` | Only probes give none, no leading probe gives every call, and no calls give none | new (step 5 follow-up, Part M) |
| `TestFailThroughClient` | A `Fail` reply is a command that ran and failed to the kube client: `ServerVersion` answers `ErrUnanswered` and keeps the exit code and the text | new (step 5 follow-up, Part M) |
| `TestScriptsChain` | `CanI`, `Namespaces` and `Version` chained answer each their own command through the real client, and any other call reaches the last `rest` | new (step 5, Part M) |

### capturetest, capturetest_test.go

External package. The streams are process-wide, so none of these tests runs in parallel.

| Test | What it covers | Source |
| --- | --- | --- |
| `TestStdout` | What the function writes to `os.Stdout` comes back | new (step 5 follow-up, Part M) |
| `TestStderr` | What the function writes to `os.Stderr` comes back | new (step 5 follow-up, Part M) |
| `TestBoth` | The two streams come back apart, and a stream nothing was written to is empty | new (step 5 follow-up, Part M) |
| `TestRestoresTheStreams` | Both streams are replaced while the function runs and are the same files after it | new (step 5 follow-up, Part M) |
| `TestLargeOutputDoesNotBlock` | More output than a pipe holds is drained as it is written | new (step 5 follow-up, Part M) |
| `TestRestoresOnPanic` | A panic in the function goes on, and both streams are put back first | new (step 5 follow-up, Part M) |

### filetest, filetest_test.go

External package; a recording `testing.TB` stands in for a test so a failure can be read.

| Test | What it covers | Source |
| --- | --- | --- |
| `TestWrite` | The file is made in the directory with the body and mode 0600, the path is returned, and a second write replaces it | new (step 5 follow-up, Part M) |
| `TestWriteFileModeAndFailure` | The mode asked for is set (under the umask), an empty body is written, and a missing directory fails the test at once with the path | new (step 5 follow-up, Part M) |
| `TestAssertMode` | A matching mode passes, a different one fails once and shows both, a missing file fails the test at once; nothing is checked on Windows | new (step 5 follow-up, Part M) |
| `TestUmaskMode` | The mode is that of a 0666 file made here, holds no bit 0666 lacks, and is the same on a second call | new (step 5 follow-up, Part M) |
| `TestUmaskModeFailure` | A directory that cannot be written fails the test at once | new (step 5 follow-up, Part M) |

### podman/podmantest, podmantest_test.go

External package.

| Test | What it covers | Source |
| --- | --- | --- |
| `TestVersionThroughClient` | The answer is the one `podman.Client.Version` returns: the default `5.8.2`, and a named version as given | new (step 5, Part M) |
| `TestVersionDefaultClearsTheFloor` | The default version passes `podman.CheckFloor` against `podman.Floor` | new (step 5, Part M) |
| `TestVersionPassesOtherCallsToRest` | A call that is no read of the client version goes to `rest`, or gets the zero `Reply` with a nil `rest` | new (step 5, Part M) |
| `TestResolverAnswers` | A listed program resolves to its value, one listed with "" is not found (an error naming it that wraps `exec.ErrNotFound`), any other resolves to itself | new (step 5 follow-up, Part M) |
| `TestResolverCopiesLinks` | Editing the map after the call does not change the resolver | new (step 5 follow-up, Part M) |
| `TestResolverThroughCheckSameProgram` | The stand-in is a `podman.Resolver`: `CheckSameProgram` accepts two names of one file, refuses two files with both paths, and names the side that is not found | new (step 5 follow-up, Part M) |

### systemd/systemdtest, systemdtest_test.go

External package.

| Test | What it covers | Source |
| --- | --- | --- |
| `TestUnitProgramThroughClient` | The answer is the one `systemd.Client.UnitProgram` reads back as the program: the default, a named program and one with a space, on the configured, user and system managers | new (step 5, Part M) |
| `TestUnitProgramPassesOtherCallsToRest` | A call that is no read of `ExecStart` alone (another property, two properties, no unit, another verb, another program with the same words) goes to `rest`, or gets the zero `Reply` with a nil `rest` | new (step 5, Part M) |

### atomicfile, atomicfile_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestOutputWritesNewFile` | Output creates the file with exactly the content | new |
| `TestOutputReplacesFile` | Output over an existing file leaves the new content whole, as a new file, with no temporary file beside it | new |
| `TestOutputMissingDirectory` | Output into a missing directory is an error that says to create it, and the directory is not created | new |
| `TestInstallWritesAndCreatesDirectories` | Install writes the content and creates the directories above the file | new |
| `TestInstallReplacesFile` | Install over an existing file leaves the new content whole and no temporary file | new |
| `TestInstallFromReadsContent` | InstallFrom writes what the reader gives, for a reader that is not a byte slice | new |
| `TestInstallFromReaderErrors` | A reader that fails half way, and one that fails at its end instead of io.EOF, leave the previous file whole and no temporary file; the reader's own error is found by errors.Is | new |
| `TestInstallFromNilReader` | A nil reader is refused before anything is created, the directory included | new |
| `TestEmptyPathRefused` | An empty path is refused by every entry and by Check | new |
| `TestDirectoryTargetRefused` | A directory as the target is refused by every entry and by Check, and stays a directory | new |
| `TestCheckReportsRegularFileAndNothing` | Check says true for a regular file and false, with no error, for nothing there | new |
| `TestCheckLstatError` | An lstat error that is not "does not exist" is returned, wrapped, with the path | new |
| `TestInstallRefusedModes` | Each refused mode is an error that shows the mode in octal, and nothing is created, the directory included | new |
| `TestTargetRefusalsThroughSeam` | A target that lstat reports as a link, a pipe, a device or a directory is refused by check, output and install, and no file is created | new |
| `TestSequenceInstall` | An install runs lstat, mkdir, create 0600, chmod before the first write, then sync, close, rename in that order, in the target's directory under a name of the `.atomicfile-<16 hex>.tmp` pattern, and ends with the mode set | new |
| `TestSequenceOutput` | Output creates the temporary file with 0666 and never calls chmod | new |
| `TestCreateRetriesTakenName` | A create that reports fs.ErrExist is tried again under different digits, and the write then succeeds | new |
| `TestCreateGivesUpWhenAllNamesTaken` | A create that always reports fs.ErrExist is tried `tmpTries` times and then fails with the path and the cause; the previous file is whole | new |
| `TestRandomFailure` | A failing random source is an error that names the path and wraps the cause, and creates nothing | new |
| `TestFailingSteps` | Each failing step returns an error that names the step and the path and wraps the cause, leaves the previous file whole, closes the temporary file once and removes it once it exists | new |
| `TestWindowsHint` | A rename error carries the hint about another program only when the seam says windows | new |
| `TestConcurrentWritesLeaveOneWholeContent` | Two goroutines writing one path at once end with one of the two contents, whole, and no temporary file | new |

### atomicfile, unix_test.go

Built on unix only.

| Test | What it covers | Source |
| --- | --- | --- |
| `TestOutputModeFollowsUmask` | Output's file is 0666 less the umask, with no chmod, for umask 022, 077 and 002 | new |
| `TestInstallModeIsExact` | Install's file has exactly the mode asked, under a umask that would narrow it (077) and one that would not (0) | new |
| `TestInstallNarrowsExistingFile` | An existing 0644 file becomes 0600 after Install, as a new file | new |
| `TestInstallCreatesDirectoriesWith0755` | The directories Install creates are 0755 under umask 022 | new |
| `TestSymbolicLinkTargetRefused` | A link as the target is refused by every entry and by Check, and its destination is untouched | new |
| `TestDanglingSymbolicLinkRefused` | A link to nothing is refused by every entry and by Check, and the destination is not created | new |
| `TestFIFOTargetRefused` | A named pipe as the target is refused by every entry and by Check, rather than opened | new |
| `TestLinkPlantedBeforeRenameIsReplaced` | A link at the target that the check did not see (lstat reports nothing there) is replaced by the rename, and its destination is untouched, for both the output and the install form | new |
| `TestTakenTemporaryNameIsNotFollowed` | A symbolic link already at the first temporary name is not opened (O_EXCL): the create fails with fs.ErrExist, another name is used, and the link's destination is untouched | new |

### goldentest, goldentest_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestDiffEqualTextsReportNothing` | Equal texts, empty ones included, give an empty report | new |
| `TestDiffReports` | Every report shape in full: zero to three context lines, which text ends first, an empty text, the final newline alone, characters the quoting makes visible, a character outside ASCII shown as its escape, and a long line printed whole | new |
| `TestFileEqual` | A matching file is nil with update off and on, and an update leaves it alone | new (AB) |
| `TestFileDifferent` | With update off the error names the path and carries the `Diff` report, and nothing is written | new (AB) |
| `TestFileMissing` | A missing file is an error that names the path and wraps `fs.ErrNotExist`; with update off nothing is created | new (AB) |
| `TestFileCRLFInCommittedFile` | A CRLF in the committed file reads as LF so the LF text matches; a CR in `got` is not folded; an update leaves a file that matches after folding alone | new (AB) |
| `TestFileUpdate` | Update writes a changed file with `got` as it is, makes a missing file in missing directories, and refuses a link without writing through it | new (AB) |
| `TestFileUnreadable` | A path that exists and cannot be read as a file (a directory) is the read error, with update off and on, and nothing is written over it | new (AB) |
| `TestCheckASCII` | Clean text (empty, newlines, no final newline) passes; the first offending byte is reported with its line, offset and the whole line for a high byte, a tab, a carriage return and DEL, and a later offence is not reported | new (AB) |

### cataloguetest, cataloguetest_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestMatchingTreeLayoutM` | Backticked names, Test / What it covers / Source columns, "### pkg, file_test.go" headings, several tables for one directory, a root row that carries the module name and bold Total numbers all pass | new |
| `TestMatchingTreeLayoutB` | Backticked names under "## internal/x" and "### file_test.go" headings, one table per file, a directory that is not the root | new |
| `TestMatchingTreeLayoutA` | Bare names under Test / Case / Verifies columns, with one name repeated down a single table once per case, count as one listing | new |
| `TestTestWithNoRow` | A test function that no table lists is named with its directory and told to get a row | new |
| `TestRowWithNoTest` | A row for a name that no test file defines is reported with its line and told to be removed or corrected | new |
| `TestRenamedTestReportsBothFindings` | A renamed test is one row with no test and one test with no row, reported together, the row first because it has a line | new |
| `TestTwinRemovedFromOnePackage` | A name defined in two directories passes with two tables, and fails once one of the functions is removed | new |
| `TestNameListedInMoreTablesThanFunctions` | A second table that lists a name one function carries is reported with both lines | new |
| `TestNameListedInFewerTablesThanFunctions` | A name that two directories define and one table lists is reported with both directories | new |
| `TestTwoNamesInOneCellRefused` | A first cell that starts with a name and holds more, outside its backticks or inside them, is refused with its line, and the name it dropped has no row | new |
| `TestHeaderCellAndProseAreNotNames` | The header cell Test is never read, and a first cell that is prose, Tests, a lower-case continuation, an unclosed backtick or an indented line is not a test row | new |
| `TestWhatCountsAsATest` | Test alone, Test_x, Test1, TestX with a named, unnamed or blank parameter and a dot-imported *T are tests; TestMain, a method, two parameters, a result, a lower-case continuation, a type parameter and a parameter that is not a pointer to T are not | new |
| `TestBuildConstrainedFileIsCounted` | A file behind //go:build windows is read and counted, so the catalogue does not depend on the host | new |
| `TestWhatIsNotWalked` | Testdata, vendor, a dot directory, an underscore directory, a nested module and a Skip entry are left out at any depth, and other directories and non-test files are read as usual | new |
| `TestSkipEntries` | An Options.Skip entry, also one written with a trailing slash or a leading ./, keeps its directory out, and one that does not exist is not an error | new |
| `TestRootWithoutGoModRefused` | A root with no go.mod is the wrong directory, and the error names it | new |
| `TestMissingCatalogueRefused` | A catalogue that does not exist stops the check, naming the default path and a custom one | new |
| `TestInvalidDocPathRefused` | A catalogue path that is absolute or climbs out of the root is refused before anything is read | new |
| `TestUnparsableTestFileRefused` | A test file that does not parse stops the check, names the file and keeps the parser's error | new |
| `TestFailedReadsRefused` | A test file or the catalogue that cannot be read stops the check, names the path and keeps the cause | new |
| `TestWalkErrorRefused` | A directory that cannot be listed stops the check, naming it and keeping the cause | new |
| `TestSummarySentenceWrong` | A wrong file count or function count is reported at its line with both pairs of numbers | new |
| `TestSummarySentenceMissing` | A catalogue without the sentence is told to add it, with the tree's numbers | new |
| `TestPackageTableMissing` | A catalogue whose table is not headed Package, Files, Tests is told to add one | new |
| `TestPackageRowWrongNumbers` | A row whose numbers differ from its directory's is reported with both pairs | new |
| `TestPackageRowMissing` | A directory with a test file and no row is reported with its two numbers and the row to add | new |
| `TestPackageRowForDirectoryWithoutTests` | A row for a directory that holds no _test.go file is reported | new |
| `TestPackageDirectoryNamedTwice` | A directory named by two rows is reported at the second, with the line of the first | new |
| `TestTotalRowWrongOrMissing` | A Total row that differs from the tree is reported with both pairs, and a table with no Total row is told to add one | new |
| `TestPackageNumberNotANumber` | A Files or Tests cell that is not a decimal number, or is missing, is reported with its line and the other checks on that row are left out | new |
| `TestPackageRowWithoutDirectoryName` | A row whose first cell is only bold marks or backticks names no directory | new |
| `TestFileWithoutTestFunctionCounts` | A _test.go file with no test function is a file in its directory's row, and adds nothing to Tests | new |
| `TestCRLFCatalogue` | A catalogue with CRLF line ends passes | new |
| `TestFindingsComeTogetherInOrder` | Every finding comes back in one error under one header, those with a catalogue line first by line, then the rest by text | new |
| `TestCheckOnARealDirectory` | Check reads a directory on disk, passes when the catalogue matches and names the mismatch when it does not | new |
| `TestCustomDocPath` | Options.Doc points at another catalogue under the root, and the findings name that path | new |
| `TestAssertReportsOnce` | A matching catalogue reports nothing, and a mismatch is reported once with every finding in that one report | new |

### output, output_test.go, screens_test.go, summary_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestTagsShareOneWidth` | Every tag is six columns and every message starts in column 8, across all five levels | lifted from B `internal/output/output_test.go`, expectations moved to the new marks |
| `TestStepKeepsTheArrowPrefix` | A step is four spaces, two colons and a space, then the text | lifted from B `internal/output/output_test.go`, expectations moved to the new marks |
| `TestLeveledLinesCarryTheTagAndNoArrow` | Each leveled method prints its own lower-case tag and never the step mark | lifted from B `internal/output/output_test.go`, expectations moved to the new marks |
| `TestLineAddsNoPrefix` | `Line` prints the text as given, with no mark | lifted from B `internal/output/output_test.go`, expectations moved to the new marks |
| `TestNewFuncRoutesThroughTheGivenLineSink` | A sink built over another sink's `Line` adds its own marks exactly once | lifted from B `internal/output/output_test.go`, expectations moved to the new marks |
| `TestNilSinksDiscard` | A nil `*Sink`, a sink over a nil writer and a sink over a nil function stay silent for every method | lifted from B `internal/output/output_test.go`, expectations moved to the new marks |
| `TestSectionPadsToWidth` | A header is padded with `=` to `SectionWidth` and a title that fills the width is printed whole | lifted from B `internal/output/output_test.go`, expectations moved to the new marks |
| `TestKVBlockAlignsOnTheLongestKey` | Keys are padded to the longest in the block and the separator is ` : ` | lifted from B `internal/output/output_test.go`, expectations moved to the new marks |
| `TestKVRowHonorsAnExplicitWidth` | Rows from different calls line up on one named width, and a longer key is printed whole | lifted from B `internal/output/output_test.go`, expectations moved to the new marks |
| `TestTableComputesColumnWidths` | Column widths come from header and rows together, two spaces apart, the last cell unpadded | lifted from B `internal/output/output_test.go`, expectations moved to the new marks |
| `TestLevelTagsMapToTheHouseTags` | Each level prints its tag through a tagged row | lifted from B `internal/output/output_test.go`, expectations moved to the new marks |
| `TestLevelOrderKeepsSkipBelowFail` | Skip ranks above warn and below fail, and `LevelNone` ranks below all, for the worst-of idiom | lifted from B `internal/output/output_test.go`, expectations moved to the new marks |
| `TestKVRowAtLeadsWithTheTag` | The tag leads, the key column still aligns and the separator stays ` : ` | lifted from B `internal/output/output_test.go`, expectations moved to the new marks |
| `TestTaggedTableAlignsUnderTheTagColumn` | The header sits over the cells, not over the tags, and each row leads with its tag | lifted from B `internal/output/output_test.go`, expectations moved to the new marks |
| `TestAStepEndsInTheColumnOfATagBracket` | The two colons of a step end in the column of a tag's `]`, and the message after a step and after a tag starts in the same column | new (AC) |
| `TestResultClosesACommand` | `Result` prints `[ ok ] <what>` for nil, `[fail] <what>: <err>` for an error, the error's further lines behind `>`, `[fail] <err>` with no subject, and treats `what` and the error as data, not a format | new (AC) |
| `TestOneMessageIsOneWrite` | Rule 1: the writes per method (one per message, one per row for the block and the tables) and the calls per line for the function form | new (AC) |
| `TestFurtherLinesOfAMarkedRowFollowTheArrowColumn` | Rule 2: two, three and four lines through `Step`, each level, `Result` and a tagged value; further lines that start with spaces or a tab lose them and an empty one is the `>` alone | new (AC) |
| `TestFurtherLinesOfAValueAlignInTheValueColumn` | Rule 3: an untagged row indents the further lines of a value to the value column, with no `>`, through `KVRow`, `KVBlock` and `KVRowAt` with `LevelNone` | new (AC) |
| `TestLineSplitsAtLineBreaksAndKeepsLeadingSpaces` | Rule 4: `Line` starts a new line at the left edge for a line break, keeps leading spaces and still escapes control characters | new (AC) |
| `TestAValueCannotForgeATag` | An argument holding a line break and a tag text gives exactly one line that starts with a tag | new (AC) |
| `TestALineBreakInAKeyACellOrATitleIsShownEscaped` | Rule 5: a line break in a key, a table cell or a section title is shown as `\n` | new (AC) |
| `TestControlCharactersAreShownEscaped` | Rule 6: ESC, a lone CR, a tab, DEL, U+009B, U+202E and an invalid byte are shown escaped in a message, a key, a cell, a header cell and a title | new (AC) |
| `TestAPercentSignIsNotAVerb` | The function form hands over each finished line as the argument of `%s`, so `100%` is never read as a format | new (AC) |
| `TestNoLineEndsInASpace` | Rule 7: an empty message, an empty value, an empty further line, trailing spaces in the last cell and an empty last header cell leave no trailing space | new (AC) |
| `TestWidthsCountCharactersNotBytes` | Rule 8: a column holding a two-byte character still aligns | new (AC) |
| `TestEmptyValuesAndCellsPrintADashAndRowsAreFilled` | An empty value and an empty cell, or one of white space only, print `-`, a short row is filled with `-`, a long row widens the table, and an empty header cell stays empty | new (AC) |
| `TestNoHeaderMeansNoHeaderLine` | `Table` and `TaggedTable` print no header line for a nil or an empty header | new (AC) |
| `TestAnUntaggedRowIsIndentedByTheWidthOfATag` | `LevelNone` in `KVRowAt` and `TaggedTable` prints no tag and indents the row by the width of one | new (AC) |
| `TestAnUnknownLevelPrintsAsInfo` | `Level(99)` prints as `[info]`, never as a pass | new (AC) |
| `TestGroupPrintsTheExample` | A report of a plain row and two groups, byte for byte: the heading a tag wide, the tags in their column, the rows two columns further in | new (step 4) |
| `TestGroupsNestTwoColumnsEach` | A group of a group moves its heading by the first indent and its rows by both, an untagged row too; the outer sink does not move | new (step 4) |
| `TestTaggedTableInAGroup` | The header, a tagged row and a `LevelNone` row of a tagged table start two columns further in, the tags staying put | new (step 4) |
| `TestFurtherLinesOfAValueInAGroup` | The `>` of a tagged row stays in its column and the value continues in the moved value column; an untagged row has no `>` | new (step 4) |
| `TestOtherMethodsAreUnchangedOnAGroupedSink` | `Line`, `Step`, the five tags, `Section`, `KVRow`, `KVBlock`, `Table`, `Result` and `Summary` print on a grouped sink what they print on a plain one | new (step 4) |
| `TestGroupCounting` | The heading is not counted, the rows count into the shared tally, `Counting` after `Group` keeps the indent, and a discarding sink (writer, nil sink) still counts through `Group` | new (step 4) |
| `TestGroupTitleIsShownEscaped` | A line break, a control character and a trailing space in a title: shown escaped, one line, no trailing space | new (step 4) |
| `TestNilSinkGroup` | A nil sink and a sink over a nil writer discard a group and its rows, including a nested one and a table, without panicking | new (step 4) |
| `TestTheFiveScreensRenderAsPlanned` | The five screens of the plan, a command's own lines written between the calls, equal the screen text held in the test, byte for byte, and pass `goldentest.CheckASCII`; screens 3 and 4 now end with the two summary lines through a counting sink and `Summary` | new (AC); changed (AE) |
| `TestTheModulesOwnMultiLineErrorsComeOutEven` | The errors of `rootless.SubIDRefusal` and `kube.MissingNamespace` through `Fail` give further lines that each start with `>` and a non-space | new (AC) |
| `TestSummaryPrintsTheDashedLineAndEveryTally` | Both lines, the dashed one 60 columns wide, the four tallies in the order ok, warn, skip, fail | new (AE) |
| `TestSummaryIsTaggedFailAndReturnsTheFailureWhenARowFailed` | The `[fail]` tag, the `*FailedError` type and its text for one failed row and for several | new (AE) |
| `TestSummaryIsOneWrite` | One `Write` for the two lines on a writer sink, one call per line through `NewFunc` | new (AE) |
| `TestSummaryEscapesWhatAndTakesAnEmptyOne` | A control character in `what` is shown escaped; an empty `what` leaves the closing line without a subject | new (AE) |
| `TestCountingCountsEveryTaggedRow` | `OK`, `Warn`, `Skip`, `Fail`, `KVRowAt` and the rows of `TaggedTable` with a tagged level are counted under their tag | new (AE) |
| `TestCountingLeavesOutWhatIsNotARow` | `Info`, `LevelNone`, `Line`, `Step`, `Section`, `KVBlock`, `KVRow`, `Table`, `Result`, the summary's own line and an unknown level are not counted | new (AE) |
| `TestASinkThatDiscardsStillCounts` | A nil `*Sink`, a sink over a nil writer and a sink over a nil function print nothing and still count; `Summary` on one still returns the failure | new (AE) |
| `TestSeveralSinksCountIntoOneTally` | A writer sink and a function sink counting into one tally add up | new (AE) |
| `TestANilTallyCountsNothing` | `Counting(nil)` returns the sink unchanged; `Summary(what, nil)` prints four zeros under `[ ok ]` and returns nil | new (AE) |
| `TestPrintedKnowsTheSummaryFailure` | `Printed` is true for a `*FailedError` direct or wrapped, false for another error and for nil | new (AE) |
| `TestTheTallyCountsFromSeveralGoroutines` | Rows printed from several goroutines are each counted once; meaningful under `DEV_RACE=1` | new (AE) |

### internal/clientcore, core_test.go, state_test.go, configerror_test.go, program_test.go

External package (`clientcore_test`); `export_test.go` carries the seams. A rig is a core over
a fake with two buffers as writers; the clock steps by a fixed amount per reading.

| Test | What it covers | Source |
| --- | --- | --- |
| `TestNewRefusesABadSetupProgramOrEnv` | A nil runner, a typed-nil writer, an empty program and an env entry without `=` are refused with the plain, unmarked error; the entry is not shown | new (T1) |
| `TestNewUsesTheRealClockAndTerminalTest` | `New` with no seams measures a non-negative `Duration` and keeps stderr for a regular file | new (T1) |
| `TestActWritesBothStreams` | Both streams reach the writers, the argv is program, flags and args, the `Result` describes it, the writer reaches the runner as it is | new (T1) |
| `TestActPassesAFileDirect` | A file stdout reaches the runner as that file; a file stderr does only when the terminal test says it is one, else it is piped and kept | new (T1) |
| `TestAnswerReturnsStdoutOnly` | The answer is stdout's bytes, the stdout writer gets nothing, stderr goes to its writer | new (T1) |
| `TestAnswerEmptyIsNilNotUnansweredOnARealRun` | A real run that prints nothing is a nil answer and no error | new (T1) |
| `TestAnswerFailureHasNoAnswer` | A failed command returns no bytes | new (T1) |
| `TestAnswerUnderEchoIsUnanswered` | Under `Echo`, value or pointer, and behind one or two wrappers that name it through `Unwrap() runner.Runner` (as B's `engine.NoEnv` will at adoption), `Answer` is `ErrUnanswered`, code 0, and the line is printed | new (T1) |
| `TestAnswerThroughAWrapperIsAnAnswer` | A wrapper around a real runner, and a broken one whose `Unwrap` names itself, still answer: the walk through `Unwrap` is bounded and never hangs | new (T1) |
| `TestProbeDropsStdout` | The runner is handed no stdout; stderr goes to its writer | new (T1) |
| `TestStreamKeepsNoCopy` | 8 MiB per stream pass to the writers, which the runner gets as they are; a failure keeps no stderr | new (T1) |
| `TestSecretNeverReachesAWriterResultOrError` | The marker is returned and is in no writer, `Result`, error text or `Error.Stderr`, on success and failure | new (T1) |
| `TestSecretBufferZeroed` | `Take` wipes the array, growing wipes the array left behind, an empty buffer gives nil | new (T1) |
| `TestResultOnFailure` | A failure returns the argv, code, `Duration` and an `Error` with the op and the same code | new (T1) |
| `TestExitCodeNeverNegativeAfterRun` | A code read from the error, a signalled child and a cancel are never negative; only an error with no exit status is -1 and `ErrNotStarted` | new (T1) |
| `TestDurationMeasured` | `Duration` is the injected clock's two readings around the runner call, on success and failure | new (T1) |
| `TestCancelIsNotSuccess` | A cancel wraps the context error with code 1, a plain failure unless bounded, then `ErrTimedOut` that still wraps it | new (T1) |
| `TestCancelBeforeStartIsNotStarted` | A done context starts nothing: no call, `ErrNotStarted`, code -1, the context's error | new (T1) |
| `TestStderrTeeBounded` | The last 64 KiB are kept, from several writes and from one large one; the writer gets all | new (T1) |
| `TestErrorStderrKeptExact` | CRLF, escapes, a bell and invalid UTF-8 are kept byte for byte | new (T1) |
| `TestStderrTeeSkippedForTerminal` | A stderr file the terminal test accepts is not teed; one it refuses is | new (T1) |
| `TestErrorTextHasNoStdout` | A marker written to stdout is in no error text or `Error.Stderr`, in `Act`, `Answer` and `Probe` | new (T1) |
| `TestErrorTextHasNoArgumentValue` | A secret argument, stdin and an env value are in no error text | new (T1) |
| `TestErrorTextShowsTheLastStderrLineOnlyWithoutAWriter` | Without a stderr writer the last line, cleaned and cut at 512, ends the text; with a writer, for a secret, blank or empty it does not; the exit status stays reachable | new (T1) |
| `TestWithCopies` | `With` writes elsewhere, leaves the original, shares the `State` | new (T1) |
| `TestConcurrentCalls` | Sixteen `With` copies at once each get their own output and the shared read runs once; meaningful under `DEV_RACE=1` | new (T1) |
| `TestClassifyRules` | First matching rule wins, none is a plain failure, rules see code and stderr, a never-started run tries none | new (T1) |
| `TestRunRefusesControlCharacter` | C0, DEL, C1 and NEL arguments are refused by `Run` and `Output` with no call and nothing shown; spaces and braces pass | new (T1) |
| `TestRunRefusesEmptyArgs` | No arguments is refused by both with no call | new (T1) |
| `TestPrecheckRefusals` | A typed-nil stderr set through `With` and a bad per-call env entry start nothing and show nothing of the entry | new (T1) |
| `TestEnvAndStdinAreDescribedNotKept` | Client env then call env reach the runner; the `Result` has keys and a stdin count and no value; nil stdin is -1, empty is 0 | new (T1) |
| `TestResultArgvIsACopy` | Editing the `Result`'s argv or the caller's args changes neither the record nor a later `Result` | new (T1) |
| `TestStateOnce` | One `Once` per key, the zero `State` works, many goroutines run the read once | new (T1) |
| `TestStderrRedirectedToNullIsKept` | `New` with the real terminal test and the null device as stderr (a `2>/dev/null` redirect) still keeps the tail: the failing run's stderr is in `Error.Stderr` and a `Rule` reading it sets the kind | new (T2) |
| `TestKeepStderrAtATerminal` | At a live terminal the core keeps no stderr, so no rule can name a refusal; with `Cmd.KeepStderr` set it does, in each of the three classes that keep stderr, and stderr still reaches the terminal writer either way | new (T7) |
| `TestWithFlagsSharesNothing` | `WithFlags` carries the extra flags after the old ones and has a `State` of its own; the original keeps its flags and its `State` | new (T7) |
| `TestAttachSuccessCarriesCode` | Codes 0 and 7 are a nil error and `Result.ExitCode`; the `Result` has the argv, the env key, stdin -1 and the measured `Duration`; the runner gets one Attach call with the argv and env | new (T2) |
| `TestAttachRefusesTTYWithoutStdin` | A terminal without input is `ErrNotStarted` with code -1 and the op; no runner call, no console change, no signal sink | new (T2) |
| `TestAttachRefusesMissingFile` | A missing In, Out or Err, and stdin bytes on the `Cmd` (never shown), are `ErrNotStarted` with no runner call and no seam called | new (T2) |
| `TestAttachNeverStartedIsErrNotStarted` | An error from `Runner.Attach` is `ErrNotStarted` with code -1, the cause reachable and the `Duration` measured | new (T2) |
| `TestAttachRestoresInterruptAndConsole` | Console, then Ctrl-C catcher, then the runner; the catcher is removed before the console is put back, on the error path too; without a terminal the console seam is not called, and with one it gets the Out file | new (T2), the seam order from A `cmd/solmq-conn-util/shell.go` |
| `TestAttachUnderEchoTouchesNothing` | Under `Echo` (value, pointer, behind a wrapper) the line is printed, the code is 0 and neither seam is called | new (T2) |
| `TestAnswerAnyExitKeepsStdout` | With `AnyExit`, a command that exited non-zero returns its stdout (or nil) with the classified error, rules still applied; a zero exit is as before, a never-started or cancelled run and `Echo` are as before, and `Secret` returns nil on a failure with the marker nowhere | new (T3) |
| `TestConfigErrorText` | The text is `Config.`, the field and the rule, and `errors.As` reaches the two parts through a wrap | new (plan AF) |
| `TestCheckProgram` | Empty, bare names and absolute paths (POSIX, Windows drive, UNC) pass; each other shape is a `*ConfigError` for `CLI` naming its rule, never the value | new (step 3) |
| `TestProgramNameEscalatorNotice` | The base name drops the directory and one `.exe`; `Escalator` folds case; `Notice` is empty for the standard name | new (step 3) |
| `TestCheckLabel` | `key` and `key=value` pass; an empty or malformed key, an empty value and a value with whitespace or a shell character are refused, the label not shown | new (step 3) |
| `TestImageName` | The last path element without tag or digest; a registry port is no tag | new (step 3) |

### envblock, image_test.go, engine_test.go, kubernetes_test.go, extrahosts_test.go, problem_test.go, tree_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestImageCheckPartsAndPairs` | Each refused image part is reported on the key the plan names (repository on `name`, a tag or a digest on `tag`), a credential pair on the key its text starts with, a good image has no problem, and no message shows the part or the credential | new, plan AF |
| `TestImageCheckAtAnotherKey` | The keys follow the node the caller names, and problems come in the order of the tree: the parts, the user pair, the password pair | new, plan AF |
| `TestImageRefWorkload` | A good reference becomes a `workload.Image`, a digest in the tag goes to `Digest`, a bad one returns the first problem | new, plan AF |
| `TestImageRefs` | The two credential pairs carry their keys, the literal and the variable name | new, plan AF |
| `TestDockerAndPodmanCheck` | A good set has no problem on either platform; each table row gives exactly one problem on the key it names with the platform's word, and `Spec` returns that problem as its error; includes `network.ports` with `host` and with `none` | new, plan AF; changed (step 2) |
| `TestEngineWordsFollowTheSink` | Compose and quadlet take different words, so one value is refused on one platform and not the other, and each message names its own sink | new, plan AF |
| `TestPortsAreRefusedOnlyWithHostOrNone` | `network.ports` with mode `host` or `none` is one problem at `<platform>.network.ports` naming both keys and the mode, ports not shown, and Spec returns it; no ports under them, and ports under `bridge`, the empty mode and `pasta` pass | new (step 2) |
| `TestRunAsDefaultStatesNothing` | The empty string and the word `default` state no user; any other good value is stated | new, plan AF |
| `TestDockerCheckClientAndProject` | Each client key is refused with the rule of `containercli`, only the first refusal of the three is reported, and the project name is required and a compose project name that allows `_` | new, plan AF |
| `TestDockerClient` | The three client keys are written as given, as a Docker engine config | new, plan AF |
| `TestDockerSpec` | Every field the plan lists from a good set, `CPU` and `ExtraHosts` included, with `CPU` and `CPUSet` both stated; the health check only when enabled; a digest in the tag; a false `readOnlyRoot` | new, plan AF, changed (AG) |
| `TestCPUAndExtraHostsAreOptional` | A nil or empty cpu states none, cpu and cpuset may both be stated, no extra hosts (nil or empty) gives no list, and the Spec's list is a copy of the tool's | new, plan AG |
| `TestSpecOfABadSetIsTheFirstProblem` | A set with problems has no `Spec`, and the error is the first problem of `Check` as a `Problem` | new, plan AF |
| `TestEngineCheckOrder` | With every key wrong, the problems come in the order of `Tree` | new, plan AF |
| `TestKubernetesCheck` | A good set has no problem, and each table row gives exactly one problem on the key it names | new, plan AF |
| `TestKubernetesStatesNothing` | The empty string and `default` state no id on both keys of a pair; a pair, a single unnamed port, the same port with another protocol, targetPort 0, an empty cpu, a pull Secret alone, an image account alone and the absent optional keys are fine | new, plan AF |
| `TestKubernetesClient` | The three client keys are written as given | new, plan AF |
| `TestKubernetesSpec` | The mapped fields, `CPU` and `ExtraHosts` included; the container pair as `RunAs`; `Root` only when the optional key is there; a nil or empty cpu states none | new, plan AF, changed (AG) |
| `TestKubernetesHostGatewayEntries` | An entry at `host-gateway` is not reported and is left out of the Spec wherever it stands, a list of only such entries gives no list, its names are still checked and count for the once-only rule, and an entry with no address is not one | new, plan AG |
| `TestKubernetesUnwrittenNothingWithoutGateway` | No entry, and entries at plain addresses (IPv4, IPv6, `host-gateway2`), leave `Unwritten` nil | new; plan AI |
| `TestKubernetesUnwrittenOneProblemPerGatewayEntry` | One problem per `host-gateway` entry at its own `extraHosts[i].ip`, in order, starting with the key and naming `host-gateway`, `hostAliases` and the fix; for the same set `Check` has no problem and `Spec` holds the address entry only | new; plan AI |
| `TestKubernetesRunAs` | The pod pair is runAsUser and fsGroup, the container pair runAsUser and runAsGroup, and each returns the problems of its own keys only | new, plan AF |
| `TestKubernetesServicePorts` | Each entry becomes a `kubernetes.ServicePort` with a targetPort of 0 filled in by the port; the error is the first problem of the entries and nothing else | new, plan AF |
| `TestKubernetesCheckOrder` | With every key wrong, the problems come in the order of `Tree` | new, plan AF |
| `TestExtraHostsReportEveryProblem` | On docker, podman and Kubernetes each wrong address, entry with no names, refused name and repeated name is reported on the key of its entry (`extraHosts[1].hostnames[2]`), in the order of the entries and of `Tree`, the repeat at the later entry; `Spec` returns the first problem and no list | new, plan AG |
| `TestExtraHostsHostGatewayFollowsTheSink` | `host-gateway` is an address on docker and podman and stays in the Spec; a word that only starts like it is refused | new, plan AG |
| `TestProblemTextAndUnwrap` | A problem reads as its error, and `errors.As` finds the `FieldError` behind it, with the key as its field and the value only where the check showed one | new, plan AF |
| `TestProbsRenameAndSkipNil` | `add` renames the check's field to the key and keeps a value the check showed; `add`, `err` and `when` record nothing for a nil result or an empty value | new, plan AF |
| `TestRequired` | An empty required key is recorded and reported unset; a set one is not | new, plan AF |
| `TestConfigProblem` | A client's `ConfigError` gives its rule under the key of its field with no `Config.` text; any other error is kept whole under the key for the empty field | new, plan AF |
| `TestFirstUnder` | The first problem under a key prefix comes back as an error, or nil | new, plan AF |
| `TestKindString` | Each kind has the word the page writes, and an unknown one says so | new, plan AF |
| `TestTreeCountsAndOrder` | 52 common keys (`podman.cli` added in step 3) and 20 optional ones, no path twice, in file order (the extra hosts after the time zone), with the keys of an optional block together; `extraHosts` and the two `resources.cpu` keys are optional | new, plan AF, changed (AG) |
| `TestTreeIsFresh` | Changing the slice a call returned does not change the next one | new, plan AF |
| `TestBlockTagsMatchTheTree` | The yaml tags of the blocks, composed as a tool composes them, name exactly the paths of `Tree` with its kinds; a plain name on every key, and the inline tag only on a block it holds | new, plan AF |
| `TestBlocksHaveNoUnmarshaler` | No block has an `UnmarshalYAML` method, on the value or the pointer, since it would make yaml.v3 refuse the other keys of every struct that inlines it | new, plan AF |
| `TestRootfulKey` | The key `rootless.Decide` is given is the one in the tree | new, plan AF |
| `TestPodmanClient` | `podman.cli` is written as a Podman engine config and held to the program rule under its own key; empty, `podman` and an absolute path pass | new (step 3) |

### envblock/envblocktest, document_test.go, envblocktest_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestSampleMatchesTheGolden` | `Sample` is the committed file `testdata/sample.yaml`, and is plain ASCII | new, plan AF |
| `TestSampleHoldsEveryCommonKey` | The sample document has a line for each common key and none for an optional one | new, plan AF |
| `TestSampleValuesMatchTheTree` | The table has a value for every key of the tree except a list and for nothing else, each of the key's kind, each string using only characters that need no escaping in a double-quoted YAML string | new, plan AF |
| `TestSampleValuesPassTheChecks` | The sets built from the sample values have no problem and a `Spec`, so a tool's own checks accept the sample | new, plan AF |
| `TestDocumentWithOptionalKeys` | The optional keys (the extra hosts and the two `cpu` keys among them) come out in their nodes, in the tree's order, in the same plain style, a list's dashes at the column of its key | new, plan AF, changed (AG) |
| `TestStrictDoc` | The document of the top level is the bare key, a node nests it in block style and a list entry (`extraHosts[]`, the Service ports, and an entry with a nested node) puts it in a one-entry list whose dash sits at the column of its key | new, plan AF, changed (AG) |
| `TestNodes` | A node is listed once, parents first, in the order of the tree, and only for keys the tool has | new, plan AF |
| `TestShapeAndValuesLookThroughPointersAndLists` | `shape` sees the keys behind a pointer, a list of pointers and a pointer inline block; `values` reads the first entry of a list and nothing behind a nil pointer or in an empty list | new, plan AF |
| `TestShapeStopsAtAStructThatHoldsItself` | A tool key of a type that holds itself ends the walk instead of running for ever, and the keys after it are still read | new, plan AF |
| `TestTypeOKAndDescribe` | A list wants a slice of structs, an optional key may be a pointer, a `*bool` key may not be anything else, and the wanted type is described accordingly | new, plan AF |
| `TestCheckPassesATool` | A tool with every key, one with pointer optional keys (pointer extra host entries too), one with no healthCheck block and one with the common keys only pass | new, plan AF, changed (AG) |
| `TestCheckRefusesAToolWithoutTheFunctions` | A nil `New` or `Decode`, and a `New` that does not return a pointer to a struct, are refused alone and call nothing | new, plan AF |
| `TestCheckFindsMissingCommonKeys` | A root with one key says what else is missing and ends the check there, so `Decode` is never called | new, plan AF |
| `TestCheckFindsAWrongType` | A common key and an optional key of the wrong type are named with the type the tree wants; a pointer to an optional key's type is fine | new, plan AF |
| `TestCheckFindsAHalfOptionalBlock` | A healthCheck with some of its keys names what it has and what it lacks, once | new, plan AF |
| `TestCheckFindsAHalfExtraHostEntry` | An `extraHosts` entry with one of its two keys names what it has and what it lacks, once | new, plan AG |
| `TestCheckFindsASampleThatDoesNotDecode` | A `Decode` that fails on the sample says so, wraps the cause, and is not blamed for strictness, since an error is a refusal | new, plan AF |
| `TestCheckFindsAValueThatDoesNotLand` | A value that lands elsewhere, a `*bool` left nil, an empty list (the Service ports and the extra hosts), a `cpu` left empty and a decoder that fills nothing are each found at their path | new, plan AF, changed (AG) |
| `TestCheckFindsALenientDecoder` | A decoder that accepts the unknown key is named at every node the tool has, in the order of nodes, the optional healthCheck blocks and the `extraHosts[]` entry counted | new, plan AF, changed (AG) |
| `TestCheckCatchesAPanic` | A `Decode` that panics is one finding with the hint, whether it panics on every document or only on the first strictness document, and the panic does not escape | new, plan AF |
| `TestAssertRecordsTheFindings` | A good tool records nothing; a bad one records one report that holds every finding | new, plan AF |
| `TestYamlFields` | A field with no tag has the lower-cased name, a tag's options other than inline are ignored, `-` and an unexported field are skipped, and a non-struct has no fields | new, plan AF |

### internal/terminal, terminal_test.go, terminal_linux_test.go, console_windows_test.go

Internal test package, since `TestCatchInterruptRestores` reaches the unexported `catchInterrupt`.
`terminal_linux_test.go` and `console_windows_test.go` are built on their platform only.

| Test | What it covers | Source |
| --- | --- | --- |
| `TestIsCharDevice` | A regular file, both ends of a pipe, a closed file and a nil file are not character devices; the null device is (skipped there on Windows) | new (T2), moved from `confirm.IsCharDevice` |
| `TestIsTerminalFile` | A regular file, both ends of a pipe, the null device, a closed file and a nil file are no terminal on any platform | new (T2) |
| `TestEnableVTReturnsRestore` | Off Windows `on` is true; on Windows a file that is no console is false; the restore is callable twice either way | new (T2) |
| `TestCatchInterruptRestores` | Through the two seams: notify got `os.Interrupt` alone on a buffered channel, nothing is stopped before the restore, the restore stops that same channel, and a second call is harmless | new (T2), the catcher lifted from A `cmd/solmq-conn-util/shell.go` `ignoreInterruptWhileAttached` |
| `TestCatchInterruptReturnsRestore` | The real catcher returns a restore that can be called twice; no signal is sent | new (T2), lifted from A `cmd/solmq-conn-util/shell.go` |
| `TestIsTerminalFileLinux` | `/dev/zero` is a character device and no terminal; a pty master opened from `/dev/ptmx` is one; skipped where either cannot be opened | new (T2) |
| `TestEnableVTRestoresTheConsoleMode` | Windows only: on a real console `IsTerminal` is true, `EnableVT` turns escape processing on, and the restore puts back the mode it found; skipped without a console | new (T2), from A `cmd/solmq-conn-util/vt_windows.go` |

`console_windows.go` is built only on Windows and `isterm_other.go` only off Linux and Windows, so
neither is in the recorded total, which is measured on Linux; `GOOS=windows go vet
./internal/terminal/` and `GOOS=darwin go vet ./internal/terminal/` check that they compile
([smoke.md](smoke.md)). `TestEnableVTRestoresTheConsoleMode` runs its console branch only when the
Windows gate runs in a real console window, which a hosted runner is not.

### internal/posture, posture_test.go

An external test package, since `compose` and `quadlet` import `internal/posture`.

| Test | What it covers | Source |
| --- | --- | --- |
| `TestComposeLinesMatchRenderer` | The posture text is the five lines both tools write, and `compose.Posture` is that text | `compose_test.go` `TestPostureBytes` (inline copy) |
| `TestQuadletLinesMatchRenderer` | The posture text is the two lines both tools write, and `quadlet.Posture` is that text | `quadlet_test.go` `TestPostureBytes` (inline copy) |
| `TestComposeExtraDenied` | Every listed compose key is denied with the sentence of its group, and the exported list holds exactly those keys; `shm_size` and `ulimits` joined the "keys M writes" group in R3b, and `configs` has a sentence of its own since M writes no config text | new; changed (R3b, plan AJ) |
| `TestComposeExtraAllowed` | A's `entrypoint`, `command` and `tmpfs` (P4) and other keys not on the list pass; the match is exact and lower case; `shm_size` and `ulimits` left this test in R3b | new; changed (R3b) |
| `TestQuadletExtraDenied` | Every listed quadlet key is denied with the sentence of its group, `shmsize`, `ulimit` and `addhost` in the "keys M writes" group and `servicename` in its own, `remapusers`, `remapuid`, `remapgid` and `remapuidsize` in the host group; `Tmpfs`, `Exec`, `Entrypoint` and `Notify` pass | new; changed (R4) |
| `TestQuadletExtraCase` | Quadlet keys are matched without regard to case, `ShmSize`, `ULIMIT`, `ServiceName`, `AddHost` and `ADDHOST` included | new; changed (R4, plan AG) |
| `TestQuadletExtraKeyGrammar` | A key with `=`, a space, a line break or a control character, or empty, is denied with its own reason and not echoed | new |
| `TestExtraListsAreFresh` | An edit to a returned list does not change the next call or a lookup | new |
| `TestCheckedAgainstNamesVersions` | Each list names the engine release it was written against | new |
| `TestKubernetesLines` | The Kubernetes posture constants (automount line, container lines, seccomp lines) are written relative and exactly as the plan states them | new (R5b) |
| `TestKubernetesPodExtra` | Every pod deny-list key is denied with the sentence of its group (ten keys M writes, eighteen that reach the host); an empty key is denied as an empty key; keys off the list pass and the match is exact | new (R5b) |
| `TestKubernetesContainerExtra` | Every container deny-list key is denied with the sentence of its group (the thirteen keys M writes, `envFrom`, and the host keys); `workingDir` and `stdin` pass | new (R5b) |
| `TestKubernetesKeys` | The exported key lists hold exactly the denied keys and a returned list is a fresh copy | new (R5b) |
| `TestKubernetesCheckedAgainst` | `KubernetesCheckedAgainst` names Kubernetes 1.30 | new (R5b) |

### internal/libver, libver_test.go

| Test | What it covers | Source |
| --- | --- | --- |
| `TestUnstampedIsDevel` | An unstamped build annotates `go-deploy-devel` | new (R5a) |
| `TestStampedValue` | A stamped value is prefixed `go-deploy-` | new (R5a) |

## Coverage

The last recorded total is 99.9%, from AI, the podman floor and `AddHost=` of plan AI (2026-12-13; AG was 99.9%, AF was 99.9%, AE was 99.9%, AD was 99.9%, AC was 99.9%, AB was 99.9%, Z was 99.9%, Y was 99.9%, X was 99.9%, W was 99.9%, T9 99.9%, T8 99.9%, T7 99.9%, T6 99.9%, T5 99.9%, T4 99.9%, T3 99.9%, T2 99.9%, T1 99.9%, R5b 99.9%, R5a 99.8%, R4 99.8%, R3b 99.8%, R3a 99.8%, R2 99.8%, R1 99.8%, B7 99.7%, B6 and B5
99.6%, B4 and B3 99.5%, B2 99.3%, B1 99.1%, the scaffold 0.0%). The `cov` task prints the total into `scripts/logs/cov.log`, and the previous total
there is the floor for the next change. The total is measured on Linux, so a file
built only on Windows or only off Linux and Windows (`internal/terminal/console_windows.go`,
`internal/terminal/isterm_other.go`) is outside it.
