# Exit codes of both tools, as read on 2026-12-11

An appendix to [plan AD](2026-12-11-plan-edit-lists.md), asked for by the owner with ruling
D1 c ("add to plan all exit codes"). It lists every exit path found in solmq-conn-util (A,
branch `adopt/go-deploy-utility`) and solace-util (B, `main`). Both pin M v0.1.3.

Read by two read-only passes and spot-checked. Nothing was run. A row marked (inferred) was
not read to the end. Paths: `M` is `cmd/solmq-conn-util/main.go`, `L` `lifecycle.go`, `G`
`logs.go`, `S` `status.go`, `H` `shell.go`, `N` `namespace.go`, `I` `instances.go`, `R`
`internal/runner/runner.go` in A; B's paths are under `internal/` unless they start with
`main.go`.

## How each tool reaches its code

- **M.** `exitcode` (v0.1.3): 0 success, 1 failure, 2 usage error. `Code(err)` gives 2 for an
  error marked with `Usagef` or `AsUsage`, the child's own status for a session marked with
  `ChildExit`, and 1 for anything else.
- **A.** Handlers return an int; the one `os.Exit` is `M:133`. `errExit` (`M:1825`) prints
  `error: ...` and returns `Code(err)`. `usageExit` (`M:1832`) returns 2. `report` (`M:1783`)
  prints `ok: <action> <platform>` or `error: <action> <platform> failed: ...`.
- **B.** `main.go:21-26` prints `Error: <err>` and calls `os.Exit(exitcode.Code(err))`, the
  one exit. Usage marks come from the flag-error hook (`cli/root.go:62`), a wrap of every
  argument validator (`cli/root.go:93`), `prepare` (`cli/platform.go:172-204`) and single
  `Usagef` calls.

## A: solmq-conn-util

| Command | Situation | Exit | Where |
| --- | --- | --- | --- |
| (none) | no arguments | 2 | M:266-269 |
| any | `-h`, `--help`, `<verb> -h` | 0 | M:270-273, M:285-288, M:333-336 |
| any | unknown command | 2 | M:275-280 |
| help | `help`, `help <verb>` | 0 | M:302-313 |
| help | `help <unknown>` | 2 | M:306-311 |
| version | always | 0 | M:1189-1197 |
| any | unknown flag, bad value, missing flag argument | 2 | M:337-338 |
| any | `--allow-command` value refused | 2 | M:1600-1602 |
| generate | success | 0 | M:1771-1779 |
| generate | old-grammar or unknown positional | 2 | M:440-446 |
| generate | env file unreadable or invalid; platform not resolvable; spec errors | 2 | M:449-508 |
| generate | writing `-o` fails | 1 | M:1776-1778 |
| deploy, remove | positional argument; no section for the platform; env file or platform errors | 2 | M:571-587, M:653 |
| deploy | `--no-prompt` on a Kubernetes deploy | 2 | M:590-592 |
| remove | question answered no | 0 | M:601-606 |
| remove | no terminal and no `--no-prompt`, or input ended | 1 | M:596-600 |
| deploy, remove (kubernetes) | `command:` refused by the guard; manifest errors | 2 | M:667-675 |
| deploy, remove (kubernetes) | probe refused, cluster unreachable | 1 | M:683-685 |
| deploy (kubernetes) | secret probe, namespace create, apply or rollout fails | 1 | M:686-706, L:129-141 |
| deploy (kubernetes) | rollout wait refused | 0, with a warning | L:136-138 |
| remove (kubernetes) | namespace kept for any reason | 0, with a line | N:92-150 |
| deploy, remove (docker) | generation errors; credential variable unset; TLS store unresolved | 2 | M:729-762 |
| deploy (docker) | host checks fail; engine unreachable; image check or pull fails | 1 | M:744-771 |
| deploy (docker, podman) | redeploy question answered no | 0 | M:819-821, M:1004-1006 |
| deploy (docker, podman) | redeploy question, no terminal, no `--no-prompt` | 1 | M:814-817; podman (inferred) |
| deploy, remove (docker) | compose fails | 1 | M:791-792 |
| deploy, remove (podman) | rootless rule or quadlet directory refused; generation; credentials | 2 | M:876-930 |
| deploy, remove (podman) | session not repairable; engine; linger or subid; secrets; systemctl | 1 | M:877-1055 |
| start, stop, restart | flag, positional, env file, platform, name errors | 2 | L:45-106 |
| start, stop, restart | `--no-prompt` | 2 (no such flag) | L:37-46 |
| start, stop, restart | probe refused, engine unreachable, command or rollout fails | 1 | L:86-117 |
| validate | env file unreadable or invalid; spec errors | 2 | M:1208-1228 |
| validate | host checks fail, and nothing else | 1 | M:1229 |
| validate | spec errors and host failures together | 2 | M:1226-1228 |
| validate | warnings only | 0 | M:1231-1232 |
| status | bad target, flag combination, interval, env file, platform, token | 2 | S:223-336 |
| status | engine check, enumeration or collection fails; instance missing | 1 | S:353-455, I:229-238 |
| status | a workflow connection is not UP | 1 | S:880-882, S:1047-1049 |
| status | status script missing and not installed (no terminal, or declined) | 1 | S:954-972 |
| status | healthy, or a standby instance | 0 | S:1050 |
| status | container view, container stopped | 0 (inferred) | S:461-462 |
| status -w | Ctrl-C | 0 | S:1122 |
| status -w | a refresh fails or an instance is unhealthy | no exit; the loop goes on | S:1112-1116 |
| logs | flag, positional, `--follow` with `--previous`, env file, platform | 2 | G:127-208 |
| logs | `--previous` on docker or podman | 2 | G:210-213 |
| logs | nothing to discover from and no instance named | 2 | I:220, I:284, I:289 |
| logs | no pods, no match, named instance missing, engine check fails | 1 | G:218-308 |
| logs | several instances and none named: a picker is printed | 0 | G:226-229 |
| logs --follow | Ctrl-C | 0 | G:290-306 |
| cli | flag, positional, `--` with no command, unsafe token, env file, platform | 2 | H:85-184 |
| cli | interactive form and stdin is not a terminal | 1 | H:168-170 |
| cli | several instances and none named: a picker is printed | 0 | H:197-201 |
| cli | engine check fails; the program cannot start | 1 | H:189-191, H:256-274 |
| cli | the session or the command ends with status N | N | H:271-275 |
| cli | the child is killed by a signal | 1 | shared `runner` |
| examples | flag error 2; write fails 1; success 0 | 2, 1, 0 | M:1286-1306 |
| download | flag or target error; explicit `-e` unreadable | 2 | M:1356-1422 |
| download | a download fails | 1 | M:1434-1517 |
| auto-complete | flag error, missing or unknown shell | 2 | M:1539-1552 |

Signals in A: only Ctrl-C is handled, in `logs --follow` (G:290-306), `status -w`
(S:379-381) and, ignored, while a `cli` session is attached (H:310-314). Anywhere else Ctrl-C
or SIGTERM ends the process by the signal, so the tool sets no code (a shell shows 130 or
143). An unrecovered panic exits 2 from the Go runtime.

## B: solace-util

| Command | Situation | Exit | Where |
| --- | --- | --- | --- |
| root, a bare group | no arguments | 0, help | `cli/commands.go:66-69` |
| any | `--help`, `-h` | 0 | `cli/exit_test.go:70` |
| root | mistyped top-level command | 1 (known gap) | `cli/exit.go:10-18` |
| a group | unknown word under it | 2 | `cli/commands.go:70-71` |
| any | unknown flag, flag without its value | 2 | `cli/root.go:62` |
| help | `help <unknown>` | 0 (inferred) | cobra's own command |
| any leaf | extra or missing positional | 2 | `cli/commands.go:912-922`, `cli/root.go:93` |
| any | env file missing, unreadable or invalid; a variable it names missing | 2 | `cli/platform.go:182-196` |
| any | no platform section; bad `--platform`; several sections and no choice | 2 | `cli/platform.go:224-288` |
| any | a command or flag that does not apply to the platform | 2 | `cli/platform.go:89-131` |
| any | `podman.rootful` disagrees with the account | 2 | `cli/platform.go:203` |
| any | bad `--pod`, `--since`, `--interval`, or flag pair | 2 | `cli/flags.go:78-195` |
| broker deploy, assert-leader (kubernetes) | `--no-prompt` | 2 | `cli/commands.go:146,543` |
| validate | a row tagged fail | 1 | `k8s/checkreport.go:224-226` |
| validate | warnings or skipped rows only | 0 | `k8s/checkreport.go:224` |
| validate (docker, podman) | engine unreachable; limits, DNS or host checks fail | 1 | `container/manager.go:215-340` |
| generate, convert, examples, export-config | `-o` target is a link | 1 | `cli/helpers.go:149-152` |
| same | `-o` target exists, answered no | 1 | `cli/helpers.go:152-160` |
| same | `-o` target exists, no terminal, no `--no-prompt` | 1 | `cli/helpers.go:152` |
| convert | bad `--platform`; source unreadable | 2 | `cli/convert.go:53-60` |
| convert | the source does not convert | 1 | `cli/convert.go:62-65` |
| examples | bad `--platform`, no such template | 2 | `cli/examples.go:76,82` |
| version | normal 0; extra argument 2 | 0, 2 | `cli/version.go:34-40` |
| auto-complete | a shell named | 0 | `cli/completion.go:119-121` |
| auto-complete | bare | 1 | `cli/completion.go:48-50` |
| auto-complete | unknown shell | 2 (inferred) | `cli/completion.go:40` |
| broker deploy | preflight, namespace, apply, read-back or any step fails | 1 | `cli/ops_k8s.go:75-113`, `cli/ops_container.go:76-86` |
| broker deploy (kubernetes) | restart offer declined or no terminal | 0, two warnings | `cli/ops_k8s.go:125-132` |
| broker deploy (docker, podman) | redeploy question answered no | 0 | `container/manager.go:819-822` |
| broker deploy (docker, podman) | redeploy question, no terminal, no flag | 1 | `cli/confirm.go:112` |
| remove, restart, operator stop, configure, import-config | question answered no | 0, nothing printed | `cli/ops_k8s.go:197-200,551,640` |
| same | no terminal and no `--no-prompt` | 1 | shared `confirm` |
| broker remove | namespace kept for any reason | 0, with a warning | `cli/ops_k8s.go:790-823` |
| operator deploy | downgrade declined | 1 | `k8s/operatorversion.go:162` |
| operator deploy | watching every namespace declined, or no terminal | 1 | `k8s/operator.go:254`, `cli/confirm.go:148-158` |
| import-config | the check after import is not clean | 1 | `cli/exportconfig.go:92-104` |
| semp-login-check | login rejected | 1 | `cli/ops_k8s.go:438-440` |
| copy from, copy into | any file failed | 1 | `k8s/ops.go:96-98` |
| cli-script, shell-script | bad name or file | 2 | `cli/helpers.go:103-131` |
| cli-script, shell-script | the script failed | 1 | `cli/ops_k8s.go:509-512` |
| broker status | broker missing, stopped or unhealthy | 0 | `k8s/statusreport.go`, `container/manager.go:1324-1349` |
| broker status | the cluster or the listing cannot be read | 1 | `k8s/statusreport.go:64-67`, `container/manager.go:1334` |
| broker status | a read refused by RBAC | 0, a skipped row | `k8s/statusreport.go:132-145` |
| operator status | not installed, or not readable | 0 | `k8s/statusreport.go:387-398` |
| status --watch | Ctrl-C | 0 | `cli/watch.go:63` |
| status --watch | a refresh fails | no exit; the loop goes on | shared `watch` |
| logs | pod or container missing | 1 | `k8s/ops.go:41-44`, `container/manager.go:1397-1402` |
| logs (docker, podman) | `--previous` | 2 | `cli/platform.go` flag check |
| logs -f | Ctrl-C | the process ends by the signal | `cli/ops_k8s.go:43` |
| cli, shell | the session ends with status N | N | `cli/ops_k8s.go:513-519`, `cli/ops_container.go:366-367` |
| cli, shell | the child is killed by a signal; the session never starts | 1 | shared `runner` |
| cli, shell | no terminal | not checked by the tool; the engine's code (inferred) | `cli/ops_k8s.go:513` |

Signals in B: only `status --watch` handles Ctrl-C (`cli/watch.go:63`). Anywhere else Ctrl-C
or SIGTERM ends the process by the signal. An unrecovered panic exits 2 from the Go runtime.

## Where the two tools differ, or one differs from itself

| # | Situation | A | B |
| --- | --- | --- | --- |
| 1 | No arguments | 2, usage on stderr | 0, help on stdout |
| 2 | A mistyped top-level command | 2 | 1 (ruled D1 c: becomes 2) |
| 3 | `help <unknown>` | 2 | 0 (inferred) |
| 4 | A question answered no | 0 everywhere | 0, but 1 for the operator downgrade, the every-namespace watch and the `-o` overwrite |
| 5 | A declined question prints a line | yes (`remove: cancelled`) | not always |
| 6 | Status of a missing, stopped or unhealthy instance | 1 in the application view; 0 in the container view (inferred) | 0 always |
| 7 | Several instances and none named | 0, a picker is printed | does not arise |
| 8 | A log follow ended by Ctrl-C | 0 | ends by the signal |
| 9 | `auto-complete` with no shell | 2 | 1 |
| 10 | An input file that is wrong (`convert` source) | does not arise | 1 when it does not convert, 2 when unreadable |
| 11 | `-o` names an existing file | overwritten without a question | asks; no is 1 |
| 12 | Interactive session and no terminal | 1, with a hint to use `cli -- <command>` | not checked |

Rows 2, 3, 9 and 10 are usage errors by the contract's own definition and become adoption
lines for B. Row 11 is already set for road piece 11 (plan AA). Rows 1, 4 with 5, 6, 7 and 8
were ruled by the owner on 2026-12-12 (plan AD, "Exit codes": both tools behave the same), and
row 12 follows A.

## Not read

Cobra's own behaviour for `help <unknown>` and for a flag before a stray word; what
`kubectl exec -it` and `docker exec -it` return without a terminal; A's
`runner.PodmanDeploy` approve path; A's container view of a stopped container; the tests and
operations guides of both tools; Windows console signals.
