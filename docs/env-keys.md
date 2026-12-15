# Shared env keys

> [!WARNING]
> **Not a supported Solace product.** `go-deploy-utility` was created by Solace
> Professional Services and is supported only by Solace Professional Services --
> not by Solace Support. For help with this module, contact your Solace
> Professional Services representative rather than opening a Solace Support
> case. This notice covers this module only, not the Solace products that the
> tools built on it deploy.

These are the keys of the env file that both tools share. The package `envblock` holds them as
typed blocks a tool embeds in its own structs, with one check and one mapping per platform, and
`envblock.Tree()` lists them in file order. A tool adds keys of its own, fills its own defaults
before the check and runs its own rules after it; the module fills no default. The plan is
[plan AF](design/2026-12-12-plan-env-blocks.md); `resources.cpu` and `extraHosts` came with
[plan AG](design/2026-12-12-plan-module-gaps.md). The root test `TestTheEnvKeysPageMatchesTheTree`
holds the key, type and common-or-optional columns of every table below to `envblock.Tree()`.

A common key is in every tool. An optional key is one a tool may leave out; the keys of a
`healthCheck` block are all in a tool or none of them is, and so are the two keys of an
`extraHosts` entry. A list entry's keys are written with `[]` after the list. A problem names the
key with the index of the entry, such as `kubernetes.service.ports[1].name`.

## Image and timezone

| Key | Type | Common or optional | Rule |
| --- | --- | --- | --- |
| `image.registry` | string | common | a host with an optional port; empty means Docker Hub |
| `image.name` | string | common | the repository: a lower-case path with no registry host |
| `image.tag` | string | common | a tag, or a sha256 digest; one of them is required |
| `image.user` | string | common | the registry user; not together with `image.userEnv` |
| `image.userEnv` | string | common | the name of the variable that holds the user; a bare variable name |
| `image.pass` | string | common | the registry password; not together with `image.passEnv` |
| `image.passEnv` | string | common | the name of the variable that holds the password; a bare variable name |
| `timezone` | string | common | an IANA name such as Europe/Paris; empty writes none |

## Extra hosts

A top-level list of host entries, written to the container's /etc/hosts. Every problem of every
entry is reported, each on the key of the entry in the file.

| Key | Type | Common or optional | Rule |
| --- | --- | --- | --- |
| `extraHosts` | list | optional | the host entries, one each with the two keys below; may be empty |
| `extraHosts[].ip` | string | optional | an IPv4 or IPv6 address with no zone and no brackets; on docker and podman also `host-gateway` |
| `extraHosts[].hostnames` | list of strings | optional | one or more DNS host names such as `mq1.internal`; a name is listed once in the whole list |

On Kubernetes an entry whose `ip` is `host-gateway` has no form (a pod's `hostAliases` takes an
address only): `KubernetesEnv.Check` does not report it and `KubernetesEnv.Spec` leaves it out.
`KubernetesEnv.Unwritten` returns such entries as problems, at `extraHosts[i].ip`: a tool's
`validate` fails on them and every other command leaves them out without a word. Its names are
still checked and still count for the once-only rule.

## Docker

| Key | Type | Common or optional | Rule |
| --- | --- | --- | --- |
| `docker.cli` | string | common | empty for `docker`, or one program: a bare name, or an absolute path; another program than `docker` is named in an info line; never a privilege-escalation wrapper |
| `docker.compose` | string | common | empty, `plugin` or `standalone` |
| `docker.context` | string | common | a docker context name, not starting with `-`; not with standalone compose |
| `docker.projectName` | string | common | required; lower-case letters, digits, `_` and `-`, starting with a letter or digit |
| `docker.name` | string | common | required; a DNS label |
| `docker.restart` | string | common | a compose restart word such as `always`; empty writes always |
| `docker.imagePullPolicy` | string | common | a compose pull policy such as `missing`; empty writes none |
| `docker.runAs` | string | common | `uid:gid`; empty or `default` states no user |
| `docker.readOnlyRoot` | bool or unset | common | `true` or `false`; must be stated |
| `docker.network.mode` | string | common | `bridge`, `host` or `none`; empty is the default |
| `docker.network.ports` | list of strings | common | `[ip:]host:container` with an optional `/tcp` or `/udp`, one string each; refused when `docker.network.mode` is `host` or `none`, which publish no port |
| `docker.resources.memory` | string | common | a number with a unit (b, k, m or g), such as 512m; empty writes none |
| `docker.resources.cpu` | string | optional | a number of CPUs such as 1.5 (1 to 6 digits, no leading zero, an optional fraction), not zero; empty writes none; may be stated beside `cpuset` |
| `docker.resources.cpuset` | string | common | a CPU list such as 0-3,5; empty writes none |
| `docker.healthCheck.enabled` | bool | optional | switches the probe on; the keys below are required only when true |
| `docker.healthCheck.cmd` | list of strings | optional | the probe as an argument list, run with no shell; required when enabled |
| `docker.healthCheck.interval` | string | optional | whole seconds such as 30s; required when enabled |
| `docker.healthCheck.timeout` | string | optional | whole seconds such as 5s; required when enabled |
| `docker.healthCheck.startPeriod` | string | optional | whole seconds, 0 or more; empty is 0 |
| `docker.healthCheck.retries` | int | optional | 1 or more; required when enabled |

## Podman

| Key | Type | Common or optional | Rule |
| --- | --- | --- | --- |
| `podman.cli` | string | common | empty for `podman`, or one program as `docker.cli` takes it; another program than `podman` is named in an info line |
| `podman.rootful` | bool | common | true asks for a system unit run as root; the tool decides whether to allow it |
| `podman.name` | string | common | required; a DNS label |
| `podman.restart` | string | common | a quadlet restart word such as `always`; empty writes always |
| `podman.imagePullPolicy` | string | common | a quadlet pull policy such as `missing`; empty writes none |
| `podman.runAs` | string | common | `uid:gid`; empty or `default` states no user |
| `podman.readOnlyRoot` | bool or unset | common | `true` or `false`; must be stated |
| `podman.network.mode` | string | common | `private`, `bridge`, `pasta`, `slirp4netns`, `host` or `none`; empty is the default |
| `podman.network.ports` | list of strings | common | `[ip:]host:container` with an optional `/tcp` or `/udp`, one string each; refused when `podman.network.mode` is `host` or `none`, which publish no port |
| `podman.resources.memory` | string | common | a number with a unit (b, k, m or g), such as 512m; empty writes none |
| `podman.resources.cpu` | string | optional | a number of CPUs such as 1.5 (1 to 6 digits, no leading zero, an optional fraction), not zero; empty writes none; may be stated beside `cpuset` |
| `podman.resources.cpuset` | string | common | a CPU list such as 0-3,5; empty writes none |
| `podman.healthCheck.enabled` | bool | optional | switches the probe on; the keys below are required only when true |
| `podman.healthCheck.cmd` | list of strings | optional | the probe as an argument list, run with no shell; required when enabled; no token holds whitespace or a shell character |
| `podman.healthCheck.interval` | string | optional | whole seconds such as 30s; required when enabled |
| `podman.healthCheck.timeout` | string | optional | whole seconds such as 5s; required when enabled |
| `podman.healthCheck.startPeriod` | string | optional | whole seconds, 0 or more; empty is 0 |
| `podman.healthCheck.retries` | int | optional | 1 or more; required when enabled |

## Kubernetes

| Key | Type | Common or optional | Rule |
| --- | --- | --- | --- |
| `kubernetes.cli` | string | common | empty for `kubectl`, or one program as `docker.cli` takes it; a program other than `kubectl` or `oc` is named in an info line |
| `kubernetes.contextFile` | string | common | a kubeconfig path with no leading `~` (the tool expands it), not starting with `-` |
| `kubernetes.context` | string | common | a kubeconfig context name, one word, not starting with `-` |
| `kubernetes.name` | string | common | required; a DNS label |
| `kubernetes.namespace` | string | common | required; a DNS label |
| `kubernetes.imagePullPolicy` | string | common | `Always`, `IfNotPresent` or `Never`; empty writes none |
| `kubernetes.replicas` | int | optional | 1 or more when stated |
| `kubernetes.resources.memory` | string | common | a Kubernetes quantity such as 512Mi; empty writes none |
| `kubernetes.resources.cpu` | string | optional | a CPU quantity such as 2, 0.5 or 500m, not zero; empty writes none |
| `kubernetes.secrets.credentials.existing` | string | common | the name of an existing Secret; empty names none |
| `kubernetes.secrets.imagePull.existing` | string | common | the name of an existing Secret; empty names none; not with a registry account in the image keys |
| `kubernetes.securityContext.runAsUser` | string | common | a plain id from 0 to 2147483647, or empty or `default`; with `fsGroup`, both or neither |
| `kubernetes.securityContext.fsGroup` | string | common | a plain id from 0 to 2147483647, or empty or `default`; with `runAsUser`, both or neither |
| `kubernetes.containerSecurity.runAsUser` | string | common | a plain id from 0 to 2147483647, or empty or `default`; with `runAsGroup`, both or neither |
| `kubernetes.containerSecurity.runAsGroup` | string | common | a plain id from 0 to 2147483647, or empty or `default`; with `runAsUser`, both or neither |
| `kubernetes.containerSecurity.readOnlyRootFilesystem` | bool or unset | optional | `true` or `false`; absent writes nothing |
| `kubernetes.placement.spread` | string | common | empty, `none`, `preferred` or `required`; the tool turns it into affinity |
| `kubernetes.service.type` | string | common | `ClusterIP`, `NodePort` or `LoadBalancer`, checked when set |
| `kubernetes.service.ports` | list | common | the Service's ports, one entry each with the four keys below; may be empty |
| `kubernetes.service.ports[].name` | string | common | a DNS label; required when there are several entries, never repeated |
| `kubernetes.service.ports[].port` | int | common | 1 to 65535; no two entries share a port and protocol (empty is TCP) |
| `kubernetes.service.ports[].targetPort` | int | common | 0 (the port) or 1 to 65535 |
| `kubernetes.service.ports[].protocol` | string | common | empty, `TCP` or `UDP` |
