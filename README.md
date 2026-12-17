# go-deploy-utility

> [!WARNING]
> **Not a supported Solace product.** `go-deploy-utility` was created by Solace
> Professional Services and is supported only by Solace Professional Services --
> not by Solace Support. For help with this module, contact your Solace
> Professional Services representative rather than opening a Solace Support
> case. This notice covers this module only, not the Solace products that the
> tools built on it deploy.

`go-deploy-utility` is the shared Go module behind two Solace Professional
Services tools. `solmq-conn-util` deploys the Solace PubSub+ Connector for IBM
MQ, and `solace-util` deploys the Solace PubSub+ Event Broker. Both drive Docker,
Podman and Kubernetes with the same external commands. This module holds the
code they share.

Import path: `github.com/hafio/go-deploy-utility`.

## Status

The module is at v0. The first packages are available, and the rest land one at
a time in the order [docs/developer.md](docs/developer.md) lists. Any v0 release
may change the API.

## Packages

| Package | Purpose | Status |
| --- | --- | --- |
| `exitcode`, `exitcode/exitcodetest` | Exit codes 0, 1 and 2, usage and child-exit markers, and the check each tool's tests run on the rows of the contract that need no engine | available |
| `envblock`, `envblock/envblocktest` | The env keys both tools share as typed blocks a tool embeds, with one check and one mapping per platform (docker, podman, Kubernetes), the problem that names a key by its path, the pinned tree of keys, and the check each tool's tests run on its own structs and strict decoder | available |
| `notice`, `notice/noticetest` | Support notice text, the lines of a `version` command and the doc gate that checks the notice | available |
| `paritydoc` | Canonical `docs/parity.md` body and the check both tools run against it | available |
| `abbrev` | Short forms for commands, platforms and roles, and the error for a word that is none of them | available |
| `confirm` | Confirmation prompts for destructive commands, a prompt answered by typing a name, and a numbered menu | available |
| `charset` | The character rules (control, invisible and unsafe characters), the check for a plain value and the host-path check | available |
| `tilde` | The leading-`~` expansion for a path key, with the home directory handed in | available |
| `execguard`, `envref` | Command allowlist and token checks; environment-name references | available |
| `runner`, `runner/runnertest` | The command runner seam and its test fake, with scripts that match on whole tokens and a recorder for the two streams | available |
| `containerart/workload` | The shared container description: value types and the checks that decide whether a value may be written into a compose file, a quadlet unit or a Kubernetes Deployment | available |
| `containerart/writer` | The text of the renderers' artifacts: quoted scalars, a small YAML tree and the lines of a quadlet unit | available |
| `containerart/compose`, `containerart/quadlet`, `containerart/artifacttest` | Compose and quadlet escaping and quoting, hardening lines, secret wiring, posture checks | available |
| `containerart/kubernetes`, `internal/libver` | Kubernetes documents (Secret, TLS and registry Secret, Namespace, config Secret, volume, claim, Service, custom and raw) and the workloads (Deployment, StatefulSet, ReplicaSet, DaemonSet, Job, CronJob, Pod) with hardening stated, ownership labels and the lib annotation | available |
| `podman`, `systemd`, `rootless` | Podman and systemd commands, rootless rules, host checks | available |
| `containercli`, `containercli/inspect`, `watch`, `watch/watchtest` | Docker and compose commands, inspect decoding, the watch loop (a failed refresh is retried, a usage error ends it) and a variant that collects before it clears, and a test pause that stops the loop | available |
| `kube`, `kube/rbac`, `kube/nsgate`, `kube/kubetest` | kubectl (or oc) commands and the `Client` that runs them (pods as a `runner.Target`, Secret key reads, top, server version), pod names by naming convention, permission probes (`rbac.Run`), the namespace gate (a metadata-only listing and the question table), and a test script that answers permission probes | available |
| `atomicfile` | The module's one file-writing helper: writes through a temporary file and a rename; `Output` for a `generate` output (mode by umask), `Install` and `InstallFrom` for an installed file (exact mode), `Check` before a tool's "overwrite?" question | available |
| `goldentest` | Where two texts first part: the first differing line with three lines of context, for a golden-file test's message; the drift check against a committed golden file, with the update switch passed in; the plain-ASCII check | available |
| `output` | The one definition of what a tool prints: bracket tags (`[ ok ]`, `[warn]`, `[fail]`, `[info]`, `[skip]`), the step mark `::`, further lines behind `>`, key and value rows, tables, section headers and indented groups of rows, a tally of the tagged rows and the closing summary of a list or a report, with control characters shown escaped | available |
| `cataloguetest` | The test-catalogue gate: checks `docs/test.md` against the test functions that exist | available |

## Using it

Pin an exact version in `go.mod`. [docs/consuming.md](docs/consuming.md)
covers local development against a checkout and the release order.

## Development

[docs/developer.md](docs/developer.md) describes the rules for shared code and
how to add a package. [docs/test.md](docs/test.md) lists every test and where it
came from. [docs/deny-lists.md](docs/deny-lists.md) lists the keys a renderer refuses as
extras and why. [docs/env-keys.md](docs/env-keys.md) lists the env keys both tools share.
Gates run through `./scripts/dev.sh` or `./scripts/dev.ps1`.

## Licence

GNU General Public License v3.0. See [LICENSE](LICENSE).
