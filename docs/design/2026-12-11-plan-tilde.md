# Plan Z: the `tilde` package

Road piece 7a of "Road to the breaking tag"
([plan T](2026-12-06-plan-t-clients.md)). Drafted 2026-12-11. Approved by the owner
2026-12-11 ("build now").

It builds docs/todo.md item 2: one shared expansion of a leading `~`, and the written rule
for what a tool expands in a config value.

## Decided before this plan

- Both tools expand only a leading `~`; a `${VAR}` in a value is passed on as written, with
  no warning, and a field with a grammar refuses it with its normal error (2026-11-13,
  2026-11-14).
- The code is lifted from solace-util into a new package, `tilde`, which takes the home
  directory as an argument. Each tool keeps its own list of path keys (2026-11-14).
- E24 (2026-11-18): the free-form `command` keys are replaced by structured keys at
  adoption (`kubernetes.cli`, `kubernetes.contextFile`, `docker.cli` and the like).
- N11 and N14 (2026-11-18): a check refuses a leading `~` that reaches it; an embedded `~`
  passes.

## Owner's answers (2026-12-11)

- "there should only be 1 tilde expansion function, and this should be used every where
  applicable (directory fields only)". One exported function. It is for path keys only:
  files and directories. Nothing else is expanded: not a command word, a name, an image or
  any other value. The decision of 2026-11-14 named two functions to lift (`expandTilde`
  and `expandTildeToken`); the second is not built.
- "for question 2, where should it sit? fix it now". The owner asked for the session's
  pick and for the move at once. The pick was `charset`, beside `CheckValue`: both check
  whether a value may be written as it is, on the same character set. `CheckHostPath` was
  moved there the same day, as its own step before this plan's build (see "Done before Z").

## Found in the tools (read only)

- B, `internal/config/hostpath.go`: `expandTilde` for 11 path keys, `expandTildeToken` for
  every word but the first of 5 command keys, both over the private `tildeHome`. The home
  directory is a function seam (`os.UserHomeDir`), called only when a value starts with `~`.
- A, branch `adopt/go-deploy-utility`: no `~` expansion. It expands `${VAR}` and
  `${VAR:default}` through `spec.Expand`, called once (`internal/gen/gen.go`).
- Module: no expansion code. `charset.CheckHostPath`, `charset.CheckValue` and the command
  guard refuse a leading `~`.

## Z files and names

| File | Holds |
| --- | --- |
| `tilde/tilde.go` | the package comment and `Expand` |
| `tilde/tilde_test.go` | the tests below |

`func Expand(field, p string, home func() (string, error)) (string, error)`

The package imports `charset` (for `PathSeparators` and `IsSpace`), `fmt` and `strings`.
Nothing in the module imports it. It reads no environment and no home directory: the tool
passes `os.UserHomeDir`.

## Settled at drafting (build notes, no owner decision)

1. The name is `Expand`: the package has one function, so `tilde.Expand` says all of it.
2. `home` is a function, as `podman.QuadletDir` takes it, and is called only when `p` starts
   with `~`. A config with no `~` loads where the home cannot be resolved, as in B.
3. An empty `p`, or one that does not start with `~`, is returned unchanged with a nil
   error. An embedded `~` (`C:\Users\RUNNER~1`) is untouched.
4. `~` alone, or `~` followed by `/` or `\` (`charset.PathSeparators`), becomes the home
   directory plus the rest, joined as text and with every backslash of the result turned
   into `/`. No `filepath` call: the answer is the same on every machine.
5. `~` followed by anything else is refused. It is the `~user` form, which names another
   account's home.
6. A home function that fails is an error that keeps the cause in the chain (`%w`). A home
   that is empty or all whitespace is an error.
7. A home directory that holds whitespace (`charset.IsSpace`) is refused, and the message
   shows the home directory. Whitespace in the part the operator typed is not tested here:
   the tool's path check refuses it in words that fit.
8. `field` names the value in every message. No message shows `p`: the module's checks
   never show a value ("may be a secret pasted into the wrong key"). Every message ends
   with the remedy: write the path out in full (and set HOME where that is the cause).
   The four messages, with `F` for the field:
   - `F starts with '~' followed by something other than a path separator; that is the
     ~user form, another account's home directory, which is not supported -- write the
     path out in full`
   - `F starts with '~', and the home directory of the user running this tool cannot be
     resolved: <cause> -- set HOME, or write the path out in full`
   - `F starts with '~', and the home directory of the user running this tool is empty --
     set HOME, or write the path out in full`
   - `F starts with '~', and the home directory "<home>" contains whitespace, which a
     mount line cannot carry -- write the path out in full`
9. Not changed from B: a relative home is not refused, and a home of `/` gives `//certs`.
10. The order a tool follows is expand, then check (`charset.CheckHostPath`), then rebase a
    relative path. The comment on `CheckHostPath` said it runs "before any expansion"; the
    move corrected it to say after the `~` step and before any rebasing.

## Z tests

| Test | Covers | Source |
| --- | --- | --- |
| `TestExpandTilde` | empty, no tilde, bare `~`, `~/x`, `~\x`, an embedded `~`; `~bob` refused; a home that cannot be resolved; a home with whitespace | B `internal/config/hostpath_test.go` |
| `TestExpandDoesNotAskForTheHomeWithoutALeadingTilde` | the home function is not called for "", a plain path or an embedded `~` | new |
| `TestExpandBlankHome` | an empty home and an all-whitespace home are refused | new |
| `TestExpandKeepsTheHomeErrorInTheChain` | `errors.Is` finds the home function's error | new |
| `TestExpandErrorsNameTheFieldAndNeverTheValue` | every error holds the field and not the path; the whitespace error holds the home | new |
| `TestExpandNormalisesTheBackslashesOfTheHome` | a Windows home gives forward slashes, for `~` alone and `~\x` | new |
| `TestExpandLeavesWhitespaceAfterTheTildeToTheCaller` | `~/my certs` expands with no error | new |
| `TestExpandedPathPassesTheHostPathCheck` | `CheckHostPath` refuses `~/x` and passes the expanded value (the order of point 10) | new |

The last test calls `charset.CheckHostPath`, which the package imports already, so the
package table row is `tilde`, `charset`, none.

## Z docs, in the same step

- docs/developer.md, "Rules for shared code": the expansion rule. A tool expands a leading
  `~` in its path keys only, through `tilde.Expand`, with the home of the user running the
  tool. Nothing else is expanded. A secret never expands; a reference key names its
  variable (`envref`). The order is expand, check, rebase. A `$` that is passed on: compose
  doubles it in every value; quadlet doubles it in a quoted value and a mount source
  refuses it; a Kubernetes manifest doubles it in an env value, an init container's
  command and an exec probe's command, and writes it as it is elsewhere; the application's
  own config file is the tool's sink. The sentence "Leading-`~` expansion stays in each
  tool" is rewritten.
- docs/developer.md: the build-order row Z, the row in "Packages and imports" and the
  sentence that lists the packages nothing in the module imports.
- README.md: the package row.
- docs/test.md: the eight rows, the package row and the totals.
- docs/todo.md item 2 and the road table (rows 7a, 10 and 11): by the session, after the
  build.

## For road piece 10 (the parity body)

The parity body gains its row for the expansion rule there. It cannot change before
adoption: both tools check their parity doc against the body.

## For road piece 11 (the adoption plan; no tool changes now)

- B: `expandTilde`, `expandTildeToken` and `tildeHome` go. Its path keys call
  `tilde.Expand`; its key list stays. Its messages lose the quoted path. `TestExpandTilde`
  lives in the module; B's pipeline tests stay.
- B: the three `command` keys go by E24, and with them the expansion of a `~` in a command
  word. `--kubeconfig ~/x` becomes `kubernetes.contextFile`, a path key.
- B: `replication.sites[].via.kubernetes.command` (the mate site) is a fourth command key,
  which E24 does not name. By the owner's ruling of 2026-12-11 it gets no `~` expansion. Put
  to the owner in piece 11: it takes the structured keys of E24.
- A: gains the `~` step at the one place every loader passes through, for its path keys,
  and loses `spec.Expand`. It owes its table of fields (error or literal); its documented
  `-Xmx${CONNECTOR_HEAP:1g}` becomes a validate error.
- `execguard` after the last adoption step: with `CheckHostPath` moved out, the command
  guard removed by E24 and the character names read from `charset`, the package holds
  nothing. Put to the owner in piece 11: delete it.

## Done before Z (2026-12-11): `CheckHostPath` moved to `charset`

N14 (accepted 2026-11-18) said the host-path gate is kept beside `tilde` and that
`execguard` does not take it. Plan T built it in `execguard`, because neither `tilde` nor a
place for it existed then. On the owner's word it moved to `charset`: the function and its
two tests, the two callers (`containercli`, `kube`, which no longer import `execguard`) and
the docs. No message changed, and no tool called it.

## Z not in this step

- No change to A or B.
- No change to `paritydoc/body.md`.

## Z verification

`./scripts/dev.sh all scan`, `DEV_RACE=1 ./scripts/dev.sh test` and `./scripts/dev.sh cov`
against the 99.9% floor.

## Z as built (2026-12-11)

- Built by a Sonnet agent from this plan, reviewed by the session. `tilde/tilde.go` holds
  `Expand` and nothing else exported; it imports `fmt`, `strings` and `charset`.
- Eight tests in `tilde/tilde_test.go` (external package). `TestExpandTilde` keeps B's rows
  and its three subtest names; its assertions read this package's messages. The catalogue
  is now 133 test files and 1108 test functions.
- One correction at the build. The plan and the owner note said a Kubernetes manifest
  doubles a `$` in "env values, command and args". The renderer writes no `args`: it
  doubles a `$` in an env value, an init container's command and an exec probe's command
  (K13). docs/developer.md says that, and points at the parked hand check in docs/smoke.md.
- docs/developer.md also says, in the sentence on what nothing in the module imports, that
  `tilde` is one such package.
- Gates on go1.27.5: build, vet, test, scan, the race test and cov passed. The total is
  99.9%; `Expand` is covered in full, and the seven functions below 100% are the same
  older ones as after Y.
- Not run on Windows or on a real engine. The function is text only and has no smoke row.

