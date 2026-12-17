# Deny lists

> [!WARNING]
> **Not a supported Solace product.** `go-deploy-utility` was created by Solace
> Professional Services and is supported only by Solace Professional Services --
> not by Solace Support. For help with this module, contact your Solace
> Professional Services representative rather than opening a Solace Support
> case. This notice covers this module only, not the Solace products that the
> tools built on it deploy.

These are the keys a tool may not pass as extras to a renderer: the keys M writes itself and the
keys that reach the host, another workload or the cluster. A refused key is reported with its
reason. A deny list is complete only for the release it was checked against: a key a later
engine release adds passes until it is listed, so each list names its release and the lists are
read again on every compose, podman and Kubernetes release. The root test
`TestTheDenyListPageMatchesTheLists` holds this page to `internal/posture`.

## Compose service extras

Checked against Docker Compose 2.40.

| Key | Why it is refused |
| --- | --- |
| `image` | is a key M writes itself |
| `pull_policy` | is a key M writes itself |
| `container_name` | is a key M writes itself |
| `hostname` | is a key M writes itself |
| `user` | is a key M writes itself |
| `restart` | is a key M writes itself |
| `privileged` | is a key M writes itself |
| `cap_drop` | is a key M writes itself |
| `security_opt` | is a key M writes itself |
| `read_only` | is a key M writes itself |
| `mem_limit` | is a key M writes itself |
| `cpus` | is a key M writes itself |
| `cpuset` | is a key M writes itself |
| `shm_size` | is a key M writes itself |
| `ulimits` | is a key M writes itself |
| `networks` | is a key M writes itself |
| `network_mode` | is a key M writes itself |
| `ports` | is a key M writes itself |
| `extra_hosts` | is a key M writes itself |
| `environment` | is a key M writes itself |
| `secrets` | is a key M writes itself |
| `volumes` | is a key M writes itself |
| `healthcheck` | is a key M writes itself |
| `labels` | is a key M writes itself |
| `configs` | puts the text of a file in the document, where a Config keeps it in a secret |
| `cap_add` | reaches the host or another container |
| `devices` | reaches the host or another container |
| `device_cgroup_rules` | reaches the host or another container |
| `sysctls` | reaches the host or another container |
| `pid` | reaches the host or another container |
| `ipc` | reaches the host or another container |
| `uts` | reaches the host or another container |
| `userns_mode` | reaches the host or another container |
| `cgroup` | reaches the host or another container |
| `cgroup_parent` | reaches the host or another container |
| `group_add` | reaches the host or another container |
| `runtime` | reaches the host or another container |
| `gpus` | reaches the host or another container |
| `volumes_from` | reaches the host or another container |
| `use_api_socket` | reaches the host or another container |
| `storage_opt` | reaches the host or another container |
| `oom_kill_disable` | reaches the host or another container |
| `links` | reaches the host or another container |
| `external_links` | reaches the host or another container |
| `annotations` | reaches the host or another container |
| `logging` | reaches the host or another container |
| `oom_score_adj` | reaches the host or another container |
| `cpu_rt_runtime` | reaches the host or another container |
| `cpu_rt_period` | reaches the host or another container |
| `credential_spec` | reaches the host or another container |
| `build` | pulls in files or services |
| `extends` | pulls in files or services |
| `env_file` | pulls in files or services |
| `label_file` | pulls in files or services |
| `depends_on` | pulls in files or services |
| `post_start` | pulls in files or services |
| `pre_stop` | pulls in files or services |
| `deploy` | pulls in files or services |
| `provider` | pulls in files or services |
| `develop` | pulls in files or services |
| `models` | pulls in files or services |
| `profiles` | pulls in files or services |
| `scale` | pulls in files or services |

A compose key is matched exactly, in lower case.

## Quadlet container extras

Checked against Podman 5.6.

| Key | Why it is refused |
| --- | --- |
| `podmanargs` | carries any podman flag, including privilege |
| `globalargs` | carries any podman flag, including privilege |
| `containersconfmodule` | carries any podman flag, including privilege |
| `addcapability` | reaches the host or another container |
| `adddevice` | reaches the host or another container |
| `sysctl` | reaches the host or another container |
| `securitylabeldisable` | reaches the host or another container |
| `securitylabeltype` | reaches the host or another container |
| `securitylabellevel` | reaches the host or another container |
| `securitylabelfiletype` | reaches the host or another container |
| `securitylabelnested` | reaches the host or another container |
| `seccompprofile` | reaches the host or another container |
| `unmask` | reaches the host or another container |
| `userns` | reaches the host or another container |
| `uidmap` | reaches the host or another container |
| `gidmap` | reaches the host or another container |
| `subuidmap` | reaches the host or another container |
| `subgidmap` | reaches the host or another container |
| `groupadd` | reaches the host or another container |
| `mount` | reaches the host or another container |
| `environmenthost` | reaches the host or another container |
| `rootfs` | reaches the host or another container |
| `annotation` | reaches the host or another container |
| `cgroupsmode` | reaches the host or another container |
| `logdriver` | reaches the host or another container |
| `logopt` | reaches the host or another container |
| `healthlogdestination` | reaches the host or another container |
| `remapusers` | reaches the host or another container |
| `remapuid` | reaches the host or another container |
| `remapgid` | reaches the host or another container |
| `remapuidsize` | reaches the host or another container |
| `environmentfile` | pulls in files or services |
| `pod` | pulls in files or services |
| `image` | is a key M writes itself |
| `pull` | is a key M writes itself |
| `containername` | is a key M writes itself |
| `hostname` | is a key M writes itself |
| `label` | is a key M writes itself |
| `user` | is a key M writes itself |
| `group` | is a key M writes itself |
| `nonewprivileges` | is a key M writes itself |
| `dropcapability` | is a key M writes itself |
| `readonly` | is a key M writes itself |
| `network` | is a key M writes itself |
| `publishport` | is a key M writes itself |
| `environment` | is a key M writes itself |
| `secret` | is a key M writes itself |
| `volume` | is a key M writes itself |
| `timezone` | is a key M writes itself |
| `memory` | is a key M writes itself |
| `addhost` | is a key M writes itself |
| `shmsize` | is a key M writes itself |
| `ulimit` | is a key M writes itself |
| `healthcmd` | is a key M writes itself |
| `healthinterval` | is a key M writes itself |
| `healthtimeout` | is a key M writes itself |
| `healthretries` | is a key M writes itself |
| `healthstartperiod` | is a key M writes itself |
| `servicename` | renames the service quadlet generates, which the tool reads from the file it was given |
| `autoupdate` | makes podman replace the image outside the tool and its redeploy question |

A quadlet key is matched without regard to case, so the keys are listed in lower case.

## Kubernetes pod extras

Checked against Kubernetes 1.30.

| Key | Why it is refused |
| --- | --- |
| `containers` | is a key M writes itself |
| `initContainers` | is a key M writes itself |
| `volumes` | is a key M writes itself |
| `securityContext` | is a key M writes itself |
| `automountServiceAccountToken` | is a key M writes itself |
| `restartPolicy` | is a key M writes itself |
| `imagePullSecrets` | is a key M writes itself |
| `nodeSelector` | is a key M writes itself |
| `affinity` | is a key M writes itself |
| `tolerations` | is a key M writes itself |
| `hostAliases` | is a key M writes itself |
| `hostNetwork` | reaches the host or another container |
| `hostPID` | reaches the host or another container |
| `hostIPC` | reaches the host or another container |
| `hostUsers` | reaches the host or another container |
| `shareProcessNamespace` | reaches the host or another container |
| `ephemeralContainers` | reaches the host or another container |
| `nodeName` | reaches the host or another container |
| `runtimeClassName` | reaches the host or another container |
| `priorityClassName` | reaches the host or another container |
| `serviceAccountName` | reaches the host or another container |
| `serviceAccount` | reaches the host or another container |
| `schedulerName` | reaches the host or another container |
| `resourceClaims` | reaches the host or another container |
| `resources` | reaches the host or another container |
| `os` | reaches the host or another container |
| `schedulingGates` | reaches the host or another container |
| `activeDeadlineSeconds` | reaches the host or another container |
| `priority` | reaches the host or another container |

A Kubernetes key is matched exactly, with its case.

## Kubernetes container extras

Checked against Kubernetes 1.30.

| Key | Why it is refused |
| --- | --- |
| `name` | is a key M writes itself |
| `image` | is a key M writes itself |
| `imagePullPolicy` | is a key M writes itself |
| `command` | is a key M writes itself |
| `args` | is a key M writes itself |
| `resources` | is a key M writes itself |
| `securityContext` | is a key M writes itself |
| `ports` | is a key M writes itself |
| `env` | is a key M writes itself |
| `volumeMounts` | is a key M writes itself |
| `livenessProbe` | is a key M writes itself |
| `readinessProbe` | is a key M writes itself |
| `startupProbe` | is a key M writes itself |
| `envFrom` | pulls in files or services |
| `volumeDevices` | reaches the host or another container |
| `lifecycle` | reaches the host or another container |
| `restartPolicy` | reaches the host or another container |

A Kubernetes key is matched exactly, with its case.

## Keys that are not plain keys

A key that is empty or not a plain key is refused as well, with one of two reasons.

- A quadlet key that is empty or holds `=`, white space or a control character: "is not a plain
  key: it is empty or holds '=', whitespace or a control character".
- A Kubernetes pod or container key that is empty: "is an empty key".

The compose list has no reason for an empty key: the compose renderer refuses one itself.
