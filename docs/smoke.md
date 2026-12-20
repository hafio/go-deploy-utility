# Smoke checks

> [!IMPORTANT]
> **Supported by Solace Professional Services only.** `go-deploy-utility` was
> created by Solace Professional Services, who support it. For help with this
> module, contact your Solace Professional Services representative.

Hand checks for each adoption step, run against real engines once the gates pass. Unit tests mock
the engines, so only a real host proves this behaviour. Tick a box when it holds, and record the
host and versions under "Runs" below.

## Environment

- A Linux host with docker and compose v2 (`docker compose version`).
- Rootless podman 4.7 or later (`podman version`): 4.7 brings `secret inspect --showsecret`,
  which the secret comparison relies on.
- Optional: `docker-compose` v1 and nerdctl, for the compose-from-stdin check.
- Both tools built from `adopt/go-deploy-utility`, linked to this checkout through `go.work`
  (docs/consuming.md).
- A working env file for each tool, with at least one credential you can rotate.

## S7: redeploy asks before any write (not yet run)

Run once per tool and per platform: `solmq-conn-util deploy --platform docker|podman` and
`solace-util broker deploy`. Docker plus rootless podman for one tool covers most of the shared
code.

Baseline: deploy once and let the container come up. Note its start time with
`docker inspect -f '{{.State.StartedAt}}' <name>` (or `podman inspect`). On podman, also note the
UPDATED column of `podman secret ls` and the mtime of the quadlet file.

| Check | solmq-conn-util docker | solmq-conn-util podman | solace-util docker | solace-util podman |
| --- | --- | --- | --- | --- |
| 1. Unchanged redeploy: no question; start time, secrets and unit file unchanged | [ ] | [ ] | [ ] | [ ] |
| 2. Rotated credential: asks before restarting or recreating anything | [ ] | [ ] | [ ] | [ ] |
| 3. Check 2 with `< /dev/null`: exits 1, names `--no-prompt`, nothing changed | [ ] | [ ] | [ ] | [ ] |
| 4. Check 2, answered "n": unit, secrets and container untouched | [ ] | [ ] | [ ] | [ ] |
| 5. Check 2 with `--no-prompt`: applies and restarts without asking | [ ] | [ ] | [ ] | [ ] |

Compose from stdin (docker only; the compose file now goes in through `-f -`):

- [ ] `docker compose` v2 (covered by the checks above)
- [ ] `docker-compose` v1, if installed: one deploy succeeds
- [ ] nerdctl, if installed: one deploy succeeds

## S8: the shared watch loop (not yet run)

- [ ] `solmq-conn-util status all -w` on a terminal: redraws in place under
      `Every 5s: solmq-conn-util status all   <date time>   Ctrl-C to stop`.
- [ ] `solmq-conn-util status all -w | cat`: a `=== <time> ===` section line before each refresh,
      and no escape bytes (`| cat -v` shows no `^[`).
- [ ] Ctrl-C on either: exits 0 (`echo $?`), with no trailing blank line.
- [ ] `solace-util broker status --watch` on a terminal and piped: the same two shapes, with the
      title `solace-util broker status`.
- [ ] `solace-util broker status --watch --interval 2h`: exits 2 with "is above 1h".

## S9: kube, rbac and the namespace gate (not yet run)

Needs a cluster (kind, or OpenShift with `oc`) and two identities: a cluster admin, and one
bound only to `edit` (plus the broker resource for solace-util) in an existing namespace.

| Check | solmq-conn-util | solace-util |
| --- | --- | --- |
| 1. Namespace-scoped identity deploys into an existing namespace: no namespace probe, no create | [ ] | [ ] |
| 2. Admin deploys into an absent namespace: it is created on its own, then the deploy | [ ] | [ ] |
| 3. Namespace-scoped identity, absent namespace: refused, names `create namespace`, nothing applied | [ ] | [ ] |
| 4. Identity without `get` on the rollout target: start or restart warns about the wait and exits 0 | [ ] | [ ] |
| 5. Remove with a foreign object in the namespace: kept, the object named | [ ] | [ ] |
| 6. Remove at a terminal, Ctrl-D at the namespace question: kept, exit 0 | [ ] | [ ] |
| 7. Remove with `--no-prompt` on an emptied namespace: deleted | [ ] | [ ] |
| 8. Remove as the namespace-scoped identity: `delete namespaces` refused, kept with a warning, exit 0 | [ ] | [ ] |
| 9. `status`, `logs` and the shell or cli run with a read-only identity (no probes) | [ ] | [ ] |

solace-util only:

- [ ] `broker deploy` by an identity that may create but not get the broker resource: warns that
      the read-back was refused, exits 0.
- [ ] `broker remove --delete-data` with retained claims of another broker: kept.

## v0.1.3: two fixes settled from source (not yet run)

Both fixes follow podman's and quadlet's source; neither has been seen on a host.

- [ ] Secret rows on podman: deploy solmq-conn-util with `--platform podman` and a credential,
      then run `solmq-conn-util status`. Each mounted secret has a `secret ... attached` row, and
      `podman container inspect <name>` lists them under `Config.Secrets`.
- [ ] A `$` in a quadlet environment value: deploy on podman with a value that holds a `$`, in a key
      the tool accepts one in. `podman exec <name> printenv <VAR>` prints the value exactly as
      written, and `systemctl --user cat <service>` shows it with the `$` doubled.

## R3: the compose renderer (not yet run)

`compose.File.Render` has no tool calling it yet (docs/design/2026-11-28-plan-r3-spec-compose.md,
part R3b), so these checks write a file from the goldens in `containerart/compose/testdata` (copy
one to a scratch directory and edit the values) and feed it to a real compose. Docker Compose
2.40 is the release the deny list was written against; Compose 2.23.1 or later is needed for the
environment provider.

- [ ] C3: take `a_minimal.golden` (`read_only: true`, two configs read from variables) and add one
      secret from `a_full.golden`, with its variable and the two config variables
      (`_GEN_APPLICATION_YML`, `_GEN_STATUS_SCRIPT`) set in the shell.
      `docker compose -f <file> up -d` starts the container, and
      `docker exec <name> touch /x` fails on the read-only root. The
      status script runs from its config, and the secret file is readable at its absolute target.
- [ ] C2 and C4: with `a_minimal.golden` (empty network), `up` creates the project network named
      `<project>_default` and no other. `docker network inspect` shows no labels from the file,
      and `docker compose down` removes the network. With `bridge_lean.golden`
      (`network_mode: bridge`), `up` puts the container on docker's shared bridge and creates no
      project network.
- [ ] `environment: "VAR"` and a quoted `target`: with `b_primary.golden`, the environment provider
      reads each quoted variable, and each secret mounts at its quoted absolute target
      (`docker exec <name> cat /run/secrets/username_admin_password`).
- [ ] `shm_size` and `ulimits`: with `b_primary.golden`, `docker inspect -f '{{.HostConfig.ShmSize}}'`
      shows the quoted size, and `docker exec <name> sh -c 'ulimit -n; ulimit -l; ulimit -c'`
      shows the map form for `nofile` (soft 2448, hard 38048) and `unlimited` for `memlock` and
      `core`, which the single-integer form `-1` wrote.
- [ ] `:ro,Z` on a real engine: a bind mount written `"<src>:<dst>:ro,Z"` (edit one line of
      `a_full.golden`) starts on an SELinux host, the content is relabelled private, and the mount
      is read-only. Check `:Z` and `:z` the same way with `b_primary.golden` and `bridge_lean.golden`.
- [ ] `pull_policy`: `"if_not_present"` in `bridge_lean.golden` and `"every_1d"` are both
      accepted by Compose 2.40 (`docker compose config` prints them back), and a second `up`
      with the first behaves as the word says.
- [ ] `network_mode: host` in `b_host.golden`: `up` starts the container on the host network
      and publishes nothing (the ports of the spec are not in the file).
- [ ] Block text: `edges.golden` accepted by `docker compose config`, and the four configs, each
      a secret read from its variable, read back in the container as the text set in the variable
      (the `|-`, `|`, `|+` and `|2` shapes of the fixture text), with the file holding `$` as set.

## R4: the quadlet renderer (not yet run)

`quadlet.Unit.Render` has no tool calling it yet (docs/design/2026-12-05-plan-r4-quadlet.md), so
these checks write a unit from the goldens in `containerart/quadlet/testdata` (copy one to a scratch
directory and edit the values) and give it to a real podman. Podman 5.6 is the release the deny list
was written against; run each row on the oldest podman each tool supports too (A 4.5, B 4.7).

- [ ] `Label="k=v"` read like `Environment="k=v"` (Q4): `podman inspect` shows the label value
      with `%` and `$` as written (`edges.golden`), at 4.5.
- [ ] `Network=private` (R4 open 1, plan AG): the unit starts on 4.5 and 4.7, rootless and rootful,
      and `podman inspect` shows the network podman picks for each mode; `Network=pasta` on 5.x
      (`lean_rootful.golden`).
- [ ] `Pull=` and `ReadOnly=true` accepted at the releases the table gives (4.6 and 4.4);
      `touch /x` fails on the read-only root (`ReadOnly` in `a_full.golden`, `Pull` in
      `lean_rootful.golden`).
- [ ] Two `PodmanArgs=` lines both apply (`b_primary.golden`): `HostConfig.Memory` and
      `CpusetCpus` in `podman inspect`.
- [ ] `Ulimit=` and `Limit*=` together (`b_primary.golden`): `ulimit -n -l -c` inside the
      container shows soft 2448 and hard 1048576, `unlimited` for `memlock` and `core`;
      `systemctl show` shows `LimitNOFILE`.
- [ ] A Config as `Secret=`: the tool creates the podman secret first, the file reads at the
      absolute target, `mode` is podman's default (`a_full.golden`).
- [ ] `Volume=...:ro,Z` and `:z` on an SELinux host; `HealthCmd=` without a shell and
      `HealthStartPeriod=` omitted at 0 (`lean_rootful.golden`).
- [ ] A 0600 unit under `/etc/containers/systemd` loads for a rootful unit, and under the user's
      directory for a rootless one (Q5, reasoned and not run).
- [ ] `WantedBy=multi-user.target` for a rootful unit starts at boot (Q11, not run).
- [ ] The digest: `podman inspect -f '{{index .Config.Labels "<key>"}}'` equals `File.Digest`, and
      `sha256sum` of the file without the digest line equals it (`a_full.golden`).
- [ ] `Tmpfs=` extra accepted (`edges.golden`); a description with `%` shows as written in
      `systemctl status`.

## R5: the Kubernetes renderer (not yet run)

`kubernetes.Manifest.Render` has no tool calling it yet (docs/design/2026-12-05-plan-r5-kubernetes.md),
so these checks apply the goldens in `containerart/kubernetes/testdata` (copy one to a scratch
directory and edit the namespace) to a real cluster with `kubectl apply --dry-run=server -f`, then
for real in a scratch namespace. Parts R5a and R5b (the R5c rows are folded into R5b). Kubernetes 1.30
is the release the pod deny lists are checked against; run each row on the oldest cluster each tool
supports as well.

- [ ] `a_secrets.golden`: the three Secrets apply, `kubectl get secret -o yaml` shows the labels
      and the lib and version annotations, and `type` is `Opaque` and `kubernetes.io/dockerconfigjson`.
- [ ] `a_storage.golden`: the config Secret's `application.yml`, `flag`, `indented.txt` and
      `status` keys read back, base64-decoded, as the text the fixture holds
      (`kubectl get secret -o jsonpath`); the PersistentVolume has no namespace; the claim with
      `storageClassName: ""` binds to the volume by `volumeName`; the Service takes its name.
- [ ] `b_secrets.golden`: a `kubernetes.io/tls` Secret with a real certificate and key is
      accepted by the API server; the registry Secret pulls an image from a private registry.
- [ ] `b_operator.golden`: the Raw documents apply as given and carry no ownership labels.
- [ ] `b_custom.golden`: the custom resource is accepted by a cluster that has the operator's
      CRD, and the quoted keys under `systemScaling` reach the operator unchanged.
- [ ] `refs.golden`: `kubectl delete` of the objects in that order removes them without error
      and leaves the namespace and the CRD in place.
- [ ] `ObjectLimit` (258048 bytes, `Objects` size): an object just under it applies with
      `kubectl apply`, and one just over it is refused because its last-applied annotation would
      pass 262144 bytes (K16).
- [ ] `defaultMode: 0400` (K14): a Secret mounted by `a_deployment_full.golden` shows mode 0440 and
      group `fsGroup` in `kubectl exec ... stat` (the kubelet adds group read for `fsGroup`), and the
      run-as user reads it.
- [ ] The config Secret (`a_deployment_full.golden`, volume `config`): each file is mounted by
      `subPath` from a `secret:` volume of `defaultMode: 0400`, `kubectl exec ... stat` shows the
      mode and group, and the container's user reads it (a `subPath` file may keep mode 0400 and
      owner root, so run it as the pod's `runAsUser` and revisit before any tag if it cannot). A
      changed Secret does not change the file in a running pod.
- [ ] `$$` in an exec readiness probe (K13): `edges_deployment.golden` writes `exit $${UNSET:-0}`. The pod
      turns Ready only if the kubelet reads `$$` as one `$`; a failing probe means the rule is
      revisited before any tag. The same holds for `cp $$SRC /dst` in the init container.
- [ ] A projected volume with two Secrets as sources and one directory mount
      (`a_deployment_full.golden`, volume `stores`) shows each item under its path, and a key a Secret
      lacks fails the pod at start.
- [ ] A read-only root: a container starts with the image's writable paths declared as volumes, and
      a write to the root file system fails; `a_deployment_image_user.golden` (writable root) can write.
- [ ] `a_deployment_full.golden`: the init container copies into the `libs` claim, the main container
      mounts it read-only, the `subPath` config mounts read back as written, the liveness probe
      restarts a container whose port stops answering, and the anti-affinity tree is accepted.
- [ ] `edges_deployment.golden`: `runAsUser: 0` with `runAsGroup: 0` and no `runAsNonRoot` starts; the
      keys `123`, `true` and `.token` of the projected Secret read back as files; the UDP port is
      accepted.
- [ ] R5c, folded into R5b: apply each of `statefulset.golden`, `replicaset.golden`, `daemonset.golden`,
      `job.golden`, `cronjob.golden` and `pod.golden` (an image the tool runs, edited values) to a
      scratch namespace. The StatefulSet creates one claim per template per replica and each pod mounts
      its own, with and without `storageClassName`; the ReplicaSet and DaemonSet start their pods; a
      pod of each is read-only-rooted and posture-clean (`kubectl get -o yaml` shows the constants).
- [ ] A Job's template with `restartPolicy` left out is refused by the API, and `job.golden` completes
      with `OnFailure`; `backoffLimit: 0` fails the Job on the first failed pod;
      `ttlSecondsAfterFinished` removes the finished Job.
- [ ] `cronjob.golden` with a one-minute schedule creates Jobs; `concurrencyPolicy: Forbid` skips an
      overlapping run; the 52-character name limit is the API's.
- [ ] A bare `pod.golden` with a readiness probe becomes Ready, and a Service selecting its tool label
      routes to it.
- [ ] A StatefulSet with no `serviceName`: the API server accepts or refuses it at the oldest supported
      release (M leaves the field optional; the apps/v1 type lists it as required).

## T1: the client core (not yet run)

Run on a Linux host with a cluster context for the first row; each row drives `runner.Exec` through the
core from a scratch program until the first client lands.

- [ ] A bare `kubectl apply -f -` through `Act` with `os.Stdout` and `os.Stderr` shows kubectl's own output
      live, in order.
- [ ] `docker compose up -d` through `Act` with a buffer as stderr: the pull progress is piped (no bars)
      and the compose child still finishes; with `os.Stderr` as a terminal the bars are drawn, and
      `Error.Stderr` is empty if it fails.
- [ ] `Exec.Run` of a command that exits 3: `Result.ExitCode` is 3; of one killed by `kill -9`: 1.
- [ ] A command that exits 0 while a grandchild holds stdout open: the call returns after the grace period
      with `ExitCode` 0 (runner.go, the held-pipe case).

## T2: the attach session (not yet run)

Run on a Linux host with docker, podman and a cluster context; each row drives `Core.Attach` over
`runner.Exec` from a scratch program until the first client lands.

- [ ] Attach `docker exec -it`, `podman exec -it` and `kubectl exec -it` to a shell on Linux; type
      Ctrl-C inside: the shell sees it, the tool does not exit; `exit 5` returns `Result.ExitCode` 5
      with a nil error.
- [ ] The same on Windows Terminal and `cmd.exe`: colours and line editing work (console mode set),
      and the mode is back after the session.
- [ ] A session whose terminal is closed under it ends with a code, not a hang.
- [x] `GOOS=darwin go vet ./internal/terminal/` compiles `isterm_other.go`, which no gate here builds;
      the owner runs it once before the tag, and B's darwin build compiles it at adoption. Passed
      2026-12-07 at T2 (with `GOOS=windows go vet ./internal/terminal/ ./watch/`); run again before
      the tag if `isterm_other.go` changes.

## T3: `systemd.Client` (not yet run)

Run on a Linux host with systemd and a rootless podman quadlet unit; each row drives the `Client`
over `runner.Exec` from a scratch program until the first tool adopts it.

- [ ] `State` on a real unit in each state (active, inactive, failed, activating) and on a unit that
      does not exist: the word is returned and `Result.ExitCode` is the code systemd gave (todo
      item 9; systemd source exit codes 5, 3, 4 are not run on a host). Record whether this systemd
      prints `unknown` or `inactive` for a unit it does not have. `Stop` of an unloaded unit exits 5
      (from systemd's source, not run on a host): the row records the code and the stderr phrase
      before `NotFound` is mapped.
- [ ] The bare host check from todo item 9: `systemctl --user stop <absent>.service; echo $?` on
      a podman host with systemd, for a unit name that no unit file has. Record the exit code and
      the message systemd prints, the same as the `Stop` row above but without the client.
- [ ] `Show` of `Version` with `System` true works for a user without privileges, and
      `user@<uid>.service` limits are read (B limits.go:182-190).
- [ ] `Linger` and `EnableLinger` on a host without logind: `ErrUnanswered` carries the hint, no
      escalation attempted.
- [ ] `NRestarts` on a unit that has restarted twice: 2. On a unit systemd does not have, record
      what `show -p LoadState -p NRestarts` prints (the client reads it as unanswered unless
      `LoadState` is `loaded`).

## T4: `podman.Client` (not yet run)

Run on a Linux host with rootless podman, on a 4.7 or later and a pre-4.7 host (and a 4.5 host for row
1); each row drives the `Client` over `runner.Exec` from a scratch program until the first tool adopts it.

- [ ] 4.7 and a pre-4.7 host: `CreateSecret` twice leaves one secret with the identity's labels, and
      `secret ls` shows UPDATED. On a 4.5 host, record that `secret create --label` and `secret rm
      --ignore` exist (both tools document 4.5 as their floor; not verified on a host).
- [ ] `SecretMatches` after `CreateSecret` is true; after changing the value false; on 4.6 false with
      no `--showsecret` run (no error on stderr).
- [ ] `SecretIDs` against a secret created by hand with no labels. Record
      whether `secret ls --format {{.Name}}` prints a header line, and what `secret inspect --format
      "{{.Spec.Name}} {{.ID}}"` prints before it fails on a missing name (the client reads the rows
      printed and keeps `ErrNotFound` for podman's "no such secret").
- [ ] The id map's one-call template
      (`{{range .Host.IDMappings.UIDMap}}...|{{range ...GIDMap}}...`) on podman, rootless and
      rootful; the output matches `podman info` by hand, and rootful gives empty
      halves.
- [ ] `Unshare` `test -w` on a bind source owned by a mapped uid.
- [ ] A remote podman machine (macOS or Windows): `CreateSecret` works, the quadlet path does not
      apply.

## T5: `rootless.Host` (not yet run)

Run on a Linux host with rootless podman, as an ordinary user; each row drives `OSHost()` and the
refusals from a scratch program until the first tool adopts them.

- [ ] An account that is not in /etc/passwd (a directory account, from LDAP or AD):
      `AccountName` gives the uid, and `LingerFix` prints it, so `sudo loginctl enable-linger
      <uid>` runs on a real host. `Login` finds the `$LOGNAME` name, and `SubIDRefusal` prints the
      usermod line under its "after checking that ... is the login name of uid ... (it is the
      value of $LOGNAME)" header. With `LOGNAME` and `USER` both unset the line ends in `<login
      name of uid N>` under the "with the login name of uid N in its place" header. Run the
      usermod line with a directory account's name on a real host, and record whether it is
      accepted.
- [ ] `HardLimit("Max core file size")` on a container host (no /proc, or a read-only one): record
      whether the read fails or returns nothing, and that either is `ErrNoLimits`.
- [ ] `RuntimeDir` after `su` (no `XDG_RUNTIME_DIR`, no `/run/user/<euid>`): false with a nil
      error, and `UserSession` refuses with the sudo/su/linger words.
- [ ] `SubIDs` as an ordinary user: `/etc/subuid` and `/etc/subgid` are read (Readable true), and
      with one made unreadable the other's text is kept and Readable is false.

## T6: `containercli.Client` (not yet run)

Run on a Linux host with docker (24 or later, the compose plugin) and on a host with podman; each row
drives the `Client` over `runner.Exec` from a scratch program until the first tool adopts it. No row
runs nerdctl: it waits until after v1.0.0 (owner, 2026-12-10).

- [ ] `inspect` of a container that does not exist, on docker 24 or later and on podman: record the
      exit code and what stdout holds (`[]` or nothing). `Inspect` reads the printed array, so one
      name asked and missing must be `ErrNotFound` on both, and an engine that is down must stay a
      plain failure, never "not found". With two names, one present, `ErrPartial` carries the one
      found.
- [ ] `image inspect` of an image the host does not have, on both engines: record the exit code and
      stdout (`[]`, or nothing with a message on stderr). `InspectImage` must give `ErrNotFound` on
      either; `Pull` with `missing` pulls only then.
- [ ] `image inspect` of a local-only image (built or loaded, never pulled): `RepoDigests` is empty
      and the call still answers.
- [ ] Piped compose and pull output (`ComposeUp`, `ComposeDown` and `Pull` with stdout and stderr as
      pipes, then at a terminal): progress is readable in both, and at a terminal no stderr is kept,
      so a failed pull there stays a plain failure.
- [ ] `stats --no-stream` with the four-field template on both engines: the fields are the engine's
      own strings, the name has no leading slash, and a stopped container gives a line or none
      (record which).
- [ ] `ComposeUp` on the compose plugin and on the standalone `docker-compose`: `-f -`, `-p` and
      `--project-directory` are accepted, `-p` agrees with the file's `name:`, and a secret passed in
      `Env` reaches the file's `${VAR}` without appearing in `ps` output.
- [ ] `Pull` of a private image without a login: the failure reads as `ErrRefused` and names
      `docker login <registry>`; record the exact stderr on docker and on podman, and whether Docker
      Hub's "denied" text for a missing repository matches the classifier. A wrong tag reads as
      `ErrNotFound`; with the registry down or unresolvable, `ErrUnanswered`. No login runs.
- [ ] Compose plugin missing (a docker with no `compose` subcommand): `ComposeVersion` is
      `ErrUnsupported` with the install hint, and the message names no config key.
- [ ] `Endpoint` with `DOCKER_HOST` set and no `Context`, then with a named context: `context
      inspect --format "{{.Endpoints.docker.Host}}"` answers the host in both, and `Remote` is true for
      a `tcp://` or `ssh://` one. Record what an unset `DOCKER_HOST` prints.
- [ ] `Logs` with `Tail` and `Since` on both engines (`--since 90s`, `--tail 20`); `Previous` is
      refused before any run. `CopyTo` and `CopyFrom` with a `./` local that holds a colon.
- [ ] `Attach` with `Stdin` and `TTY` to a running container, then `exit 5`: the `Result` carries 5
      and the error is nil; Ctrl-C reaches the child and not the tool.

## T7: `kube.Client` part 1 (not yet run)

Run on a cluster with kubectl and, for the rows that say so, with oc (OpenShift or OKD), and once
inside a pod; each row drives the `Client` over `runner.Exec` from a scratch program until the first tool
adopts it. Use a namespace of your own and an identity that can be refused (a read-only one) for the
refusal rows.

- [ ] `Pin` inside a pod (kubectl with only the in-cluster service account): `config current-context`
      prints "current-context is not set" and `Pin` is `ErrNoContext` with the receiver returned.
      Outside a pod, with the context unset in `Config`, the client it returns carries
      `--context=<name>` and a context switched afterwards in another shell does not move it.
- [ ] A `Delete` the identity may not make (read-only identity): the failure reads as `ErrRefused`,
      with kubectl's Forbidden line kept in `Error.Stderr`. Then `Delete` of a stream of a deployed
      set, `Delete(Refs())` (K3, R5's smoke row): every object goes and a second delete of the same
      stream is a no-op because of `--ignore-not-found`.
- [ ] A `Delete` that kubectl gives up waiting for (an object with a finalizer, a one-second
      `Timeout`): record the wording kubectl prints and that it is read as `ErrTimedOut`; the cluster
      goes on deleting after the call returns. Same for a `RolloutStatus` of a workload that cannot
      become ready: `error: timed out waiting for the condition` is `ErrTimedOut`, and a refused
      wait (a read-only identity) is `ErrRefused`.
- [ ] kubectl's stderr through a pipe at a terminal: `Apply` and `RolloutStatus` with the tool's
      stderr on the terminal lose only the colour of kubectl's warnings; the rollout progress, which
      kubectl draws on stdout, is still readable, and a refused wait at a terminal is `ErrRefused`.
- [ ] `config current-context` inside a pod, and `get namespace <ns> --ignore-not-found -o name` for
      a namespace that exists, one that does not, and one the identity may not read
      (`NamespaceUnknown` with `ErrRefused`).
- [ ] `StreamObjects` over B's operator bundle: it lists the same documents, names and sizes as the
      bundle holds, and a `---` inside a block scalar does not split a document.
- [ ] `Apply` of a manifest with a document just over `kubernetes.ObjectLimit` is refused before
      anything runs; the same document just under it is stored. Confirm the limit against the API
      server's own refusal text.
- [ ] `DeleteNamed` of a pod, a Secret and a claim by name; a name that is absent is no error; a
      cluster-wide kind (a PersistentVolume) with no namespace. `Delete` of a stream with a
      CustomResourceDefinition is refused, and with `DeleteOptions.CRDs` it deletes it.
- [ ] `Scale` to zero and back, `RolloutRestart` and `RolloutStatus` on a Deployment and a
      StatefulSet, under kubectl and under oc: the argv is accepted and the answers read as in the
      rows above.
- [ ] `get pods -o name` prints `pod/<name>` per line under kubectl and under oc, and `Get` with
      `Output: "name"` of a Secret lists names only; `Get` of a named object that is absent
      without `IgnoreNotFound` is `ErrNotFound` by kubectl's `Error from server (NotFound)` line on
      both.
- [ ] The naming convention on a real cluster, for each of the six kinds (Deployment, StatefulSet,
      DaemonSet, ReplicaSet, Job, CronJob) and an indexed Job (`completionMode: Indexed`): record
      the pod names the cluster gives each, and that `Pods` keeps all of them and none from a
      neighbour.
- [ ] The pod names of a Deployment whose name is 50 characters long: record what the cluster gives
      and that `Pods` keeps them.
- [ ] A mixed namespace: two Deployments `myapp` and `myapp-web`, a StatefulSet `myapp` and a Job
      `myapp-db`; `Pods` of the Deployment `myapp` returns its own pods and, as recorded in
      `PodsOf`, also the Job's (the accepted limit of a name).

## T8: `kube.Client` part 2 (not yet run)

Run on a cluster with kubectl and, for the rows that say so, with oc, with a metrics API on one
cluster and none on another; each row drives the `Client` over `runner.Exec` from a scratch program
until the first tool adopts it. Use a namespace of your own and an identity that can be refused (a
read-only one) for the refusal rows.

- [ ] `SecretKeys` of a Secret with several keys: the key names are listed and no value appears in
      any output, on kubectl and on oc (the go-template is accepted by both); a Secret with no
      data is an empty list; a missing Secret is `ErrNotFound` and a read-only identity gets
      `ErrRefused`, and kubectl prints nothing of the Secret on either.
- [ ] `SecretValue` of a key with a dot and of one with a dash: the escaped jsonpath reads each and
      the decoded bytes are right; a missing Secret, a missing key and an empty value are each
      `ErrNotFound`; a refused read is the plain failure with kubectl's reason on the stderr
      writer, and the Secret's value is on no writer.
- [ ] `CheckSecretKeys` with one key present and one absent: `ErrNotFound` names the Secret and
      the missing key only.
- [ ] `Top` on a cluster with a metrics API, under kubectl and under oc: the rows of two pods and
      of a pod with two containers read as kubectl prints them (`12m`, `34Mi`). On a cluster with
      no metrics API: `Metrics API not available` is `ErrUnsupported`. A pod with no sample yet
      has no row. A read-only identity gets `ErrRefused`.
- [ ] `ServerVersion` under kubectl and under oc: both versions are read from `version -o json`;
      with the API server away (a wrong server address) kubectl prints its own version and exits
      1, which is `ErrUnanswered` with the hint.
- [ ] `Exec` of a command that exits 1 against a pod that is unreachable (deleted, or a node
      down): record that kubectl gives both the same status and that no `ErrNotFound` is
      promised; a command exiting 5 on a live pod carries 5 in the `Result`.
- [ ] `ExecOutput` with stdin to `sh -c 'cat'`, and `Upload` of a file with `mkdir`: the body
      arrives intact, including under oc and with `-c` for a multi-container pod.
- [ ] `Attach` with `Stdin` and `TTY` to a pod, then `exit 5`: the `Result` carries 5 and the
      error is nil; Ctrl-C reaches the child and not the tool.
- [ ] `CopyTo` and `CopyFrom` of a file and of a directory, with `-c`: what kubectl says for a
      local path with a colon (`./a:b`, and `C:\x` on Windows), to confirm the refusal is right
      to make; a colon in the path inside the pod works.
- [ ] `Logs` with `FromNow` and `Follow` (`logs -f --tail 0`) on kubectl, docker and podman:
      no line already logged is printed and a line logged afterwards is.
- [ ] `WorkloadLogs` for each of the five kinds (Deployment, StatefulSet, DaemonSet, ReplicaSet,
      Job): the log of one pod is printed. Record what kubectl says for a workload with two pods
      (the note naming the pod it chose, on stderr) and for a CronJob (refused by M before any
      run; record kubectl's own wording).

## T9: `rbac.Run` and `nsgate.Read` (not yet run)

Run on a cluster with kubectl and, for the rows that say so, with oc; each row drives `rbac.Run`,
`nsgate.Read` or the gate over `runner.Exec` from a scratch program until the first tool adopts
them. Use a namespace of your own, one identity with a role binding in it and nothing else, one
with no grant, and a cluster that holds custom resources and a Secret in the namespace.

- [ ] `can-i delete namespaces/<ns> -n <ns>` for an identity with a role binding in the namespace
      only: kubectl answers `yes` and exits 0, `Run` returns nil, and the stderr warning
      "resource 'namespaces' is not namespace scoped" does not reach the terminal. Record whether
      `-n` is sent as it is and whether oc words it the same way.
- [ ] The same probe for an identity with no grant: `Run` returns a `*RefusedError` that
      `errors.Is` reads as `runner.ErrRefused`, and the text names the namespace and a role
      binding.
- [ ] `Run` with an expired login (an expired token, or a wrong server address): the error is
      `ErrUnanswered` with the code and stderr kept and the login hint, and no `ErrRefused`.
- [ ] The listing template on a namespace with custom resources and a Secret that holds values (and
      a ConfigMap with data and a last-applied annotation): no Secret or ConfigMap value appears in
      the answer, the `Listing`, the `Result` or either writer, and every object is one line,
      under kubectl and under oc.
- [ ] A fresh namespace under the wider listing: record what `Occupants` reports on plain
      Kubernetes (expected: nothing) and what OpenShift adds (builder, deployer and image-puller
      service accounts and their role bindings, and whatever else); correct the discount list
      against it, since a wrong guess keeps a namespace and never deletes one.
- [ ] One kind the identity may not list (a role that lacks `list` on one resource): `Read` is
      `ErrPartial`, the `Listing` is the zero value and the gate keeps the namespace.
- [ ] `api-resources` with an API group down (an unavailable aggregated API such as the metrics
      API): kubectl prints the groups it found and exits non-zero, which is `ErrPartial` with no
      second call.
- [ ] The line format of `api-resources --verbs=list --namespaced -o name`: each line is `name` or
      `name.group` and passes `kube.ValidResource`, under kubectl and under oc; record a line
      that does not.
- [ ] The gate end to end at a terminal, in an empty namespace of your own: a yes and then the typed
      name deletes it; a yes and then a wrong name (or the name in another case) keeps it with a
      warning; no to the first question keeps it.
- [ ] `--no-prompt` alone keeps the namespace and says so; `--no-prompt --delete-namespace` deletes
      it without a question; the `Keep` makes no `api-resources`, `get` or `can-i` call.

## W: `atomicfile` (not yet run)

Run each row from a scratch program that calls the entry until the first tool adopts the package.
Use rootless and rootful podman for the quadlet rows, and a Windows host for the Windows rows; the
first Windows run of the package's tests is the tag pipeline's Windows runner.

- [ ] `Install` of a unit into the real quadlet directory, rootless and rootful: the file is 0600,
      the directory it created is 0755, the quadlet generator still reads the unit after
      `daemon-reload`, and on an SELinux host the label of the renamed file is the directory's
      default.
- [ ] `Install` over an existing 0644 unit: it becomes 0600 and the unit still loads.
- [ ] `Output` under umask 022 and under umask 077: the file is 0644 and 0600. Over an existing 0600
      file the new file takes the umask's mode.
- [ ] `Output` to a path that is a symbolic link, and `-o /dev/stdout`: both are refused and the
      destination is untouched.
- [ ] `Output` into a directory the user may not write, with the file itself writable: refused,
      since a rename needs the directory.
- [ ] On Windows, each of `Output`, `Install` and `InstallFrom`: a plain write works (in particular
      `Chmod` on the open temporary file), and a target open in another program fails at once with
      the hint, the previous file whole and no `.atomicfile-*.tmp` left.
- [ ] On Windows, where creating a link needs a privilege, the link rows skip rather than fail.
- [ ] An interrupted write (kill the process during a large `InstallFrom`) leaves the previous file
      whole and at most one `.atomicfile-*.tmp` beside it, which no directory reader picks up.

## X: the watch loop's usage error and the golden diff (not yet run)

Run each row on a real terminal with both tools built from this workspace through the untracked
`go.work`. Both tools already call `watch.LoopFrames`, so the watch rows can be run now; the
last row waits until a tool has adopted `goldentest.Diff`.

- [ ] solace-util on a Kubernetes env, `broker status --watch --pod nope`: the usage error is
      printed, no header and no cleared screen are drawn, and the exit code is 2.
- [ ] The same command with its output piped to a file: no section line is written and the exit
      code is 2.
- [ ] solmq-conn-util, `status -w` with `--platform kubernetes --container <name>` and no
      kubernetes section in env.yaml: it ends with the usage error and exit code 2, nothing drawn.
- [ ] In either tool, a watch whose engine goes away mid-run still warns "-- trying again in
      <interval>" and carries on, and Ctrl-C exits 0.
- [ ] A usage error on a later pass, if one can be provoked: the last complete frame stays on
      screen above the error.
- [ ] A golden mismatch forced in one tool's test after adoption reads as the plan's example: the
      header, three lines of context, then the got and want lines.

## AC: the `output` package (not yet run)

Run on a Linux terminal and in a PowerShell 5.1 console, from a scratch program that prints the
five screens of docs/design/2026-12-11-plan-output.md ("The look") through `output.Sink`, until
the first tool adopts the package. Compare each screen with the plan, once per terminal.

- [ ] Screen 1, 2 and 5 (stderr): the tags line up in one column, a `::` step ends under the `]`
      of the tags above it, and the further lines of a marked row sit behind `>`.
- [ ] Screens 3 and 4 (stdout): the tagged rows, the key and value rows and the table columns
      line up; a body cell with nothing in it shows `-`; the section line is 60 characters wide.
      Each ends with the two summary lines: `--- summary ` filled with dashes to 60 characters,
      then `[fail] validate: 2 ok, 0 warn, 1 skip, 1 fail` (screen 3) or
      `[fail] status: 2 ok, 1 warn, 0 skip, 1 fail` (screen 4), with the tag lined up.
- [ ] No stray characters on either console: no question marks or boxes, no ANSI sequences, and
      no trailing spaces when the output is selected and copied.
- [ ] A control character in a value (an escape, a tab, a carriage return) is printed escaped, not
      acted on: the screen is not cleared and the cursor does not move.
- [ ] A line break inside a key, a cell or a title is printed as `\n`, and the line still obeys
      the eight rules.

## AB: `Prompter.Choose` (not yet run)

Run from a scratch program that calls `Choose` with three choices, until the first tool adopts it.

- [ ] At a real terminal: the heading, the three numbered lines and `Choose [1-3]: ` appear in one
      block; `2` returns index 1; a reply of `0`, `4` or `x` is a `*ChoiceError` that names the
      reply; Ctrl-D is `confirm.ErrNoReply`.
- [ ] Under a mintty-style shell (Git Bash), where stdin is a pipe: record whether the terminal
      test sees a terminal. If it does not, `Choose` returns an error that answers
      `errors.Is(err, confirm.ErrNotTerminal)` and writes and reads nothing; if it does, the reply is read as at a real terminal.
- [ ] A `Choose` right after an `Ask` in the same run reads the next line, not a line the first
      read lost, at a real terminal and under the mintty-style shell.

## AF: a Service with two named ports (not yet run)

`kubernetes.Service` takes `Ports` (docs/design/2026-12-12-plan-env-blocks.md), so this check
renders a Service with two named ports from a scratch program, until the first tool adopts it.

- [ ] A Service with two named ports (for example `amqp` 5672 to 5672 and `metrics` 9100 to 9101),
      applied to a scratch namespace of a real cluster with `kubectl apply -f`, is accepted;
      `kubectl get service` lists both ports, and each one is reachable (`kubectl port-forward`
      or a pod in the namespace) and reaches its own target port.

## AG: CPU count, extra hosts, port names, readiness delay and the YAML layout (not yet run)

Plan AG (docs/design/2026-12-12-plan-module-gaps.md) has no tool calling it yet, so these checks
use the goldens `hosts_cpu` in `containerart/compose/testdata` and `containerart/quadlet/testdata`
and `hosts_deployment` in `containerart/kubernetes/testdata` (copy one to a scratch directory and
edit the values).

- [ ] Docker: `cpus: 1.5` beside `cpuset` (`hosts_cpu.golden`); `docker inspect` shows `NanoCpus`
      and `CpusetCpus` both set.
- [ ] Docker: `extra_hosts` with an IPv4 address, an IPv6 address and `host-gateway` all land in
      `/etc/hosts` inside the container, and the two names of one address both resolve.
- [ ] Podman: `PodmanArgs=--cpus=` is accepted on 4.5 and 4.7, rootless and rootful;
      `podman inspect` shows the CPU quota.
- [ ] Podman: `AddHost=` (`hosts_cpu.golden`) is accepted on 5.3, rootless and rootful, with an
      IPv4 address, an IPv6 address and `host-gateway`; `podman exec` shows the `/etc/hosts`
      lines.
- [ ] Podman: the same unit on a podman below 5.3: record what `systemctl --user daemon-reload`
      and the quadlet generator (`/usr/libexec/podman/quadlet --dryrun`) report. A unit with
      extra hosts has 5.3 as its oldest podman.
- [ ] Podman: `Network=private` (an empty network) starts on 4.5 and 4.7, rootless and rootful.
- [ ] Extra hosts under the `host` and `none` networks (compose and quadlet): the lines are
      written and the container starts; note what each engine does with them.
- [ ] Environment names with `-` and `.` (`redundancy_group_node_solace-primary_connectvia`,
      `logging.level`) are visible inside the container (`env`) on compose, quadlet and
      Kubernetes.
- [ ] Kubernetes: `hostAliases` appear in `/etc/hosts` of the pod, the port named `management` is
      accepted, and `initialDelaySeconds: 15` delays the pod's Ready by about 15 seconds
      (`hosts_deployment.golden`, `kubectl apply -f`).
- [ ] The new layout (dashes at the key's indent, no flow list) is read by `docker compose config`
      for each compose golden and by `kubectl apply --dry-run=server -f` for each Kubernetes
      golden, with the same result as before the change.
- [ ] After adoption, `version` in both tools: the first line, an empty line, then
      `Supported by Solace Professional Services only`.
- [ ] After adoption, an env file with `resources.cpu: 1.5` and an `extraHosts` entry at
      `host-gateway` on docker and on podman: the container has the CPU limit and the
      `/etc/hosts` line.
- [ ] After adoption, the same `extraHosts` list on Kubernetes in solmq-conn-util: `validate`
      fails on the `host-gateway` entry, `deploy` leaves it out without a word, and the pod's
      `hostAliases` hold only the other entries. solace-util refuses `extraHosts` on Kubernetes
      at load.

## AH: the adoption round, steps 2 and 3 (not yet run)

Plan AH (docs/design/2026-12-12-plan-adoption.md) moves both tools onto the module. Step 2
(docs/design/2026-12-14-plan-adoption-step-2.md) changed every artifact; step 3
(docs/design/2026-12-15-plan-adoption-step-3.md) every engine call. Run each row with both
tools from the `adopt/go-deploy-utility` branch; step 1 (the env file) has no engine row.

- [ ] Step 2, solmq-conn-util: the connector starts under a read-only root filesystem on
      docker, podman and Kubernetes.
- [ ] Step 2, solmq-conn-util on Kubernetes: the init container's `wget` writes only to its
      mounted volume and the connector starts.
- [ ] Step 2, solace-util: the ownership labels and the digest are on a running broker
      (`docker inspect`, `podman inspect`).
- [ ] Step 2, solace-util on Kubernetes: whether the operator copies the broker resource's
      labels onto the pods and the StatefulSet. Record what it copies.
- [ ] Step 3, podman: `podman.Changed` against a real store. A redeploy with nothing changed
      restarts nothing; replacing one secret by hand (`podman secret rm` and `create`) is
      reported as "secret NAME replaced" and asks before the restart.
- [ ] Step 3, podman: `podman.cli` set to a program other than the one systemd runs (a second
      podman, or a symlink to it under another name): deploy refuses after writing the unit and
      before any secret, and names both programs. With the same program under a symlink it
      passes.
- [ ] Step 3, podman: a redeploy whose env file drops a TLS store or a credential removes that
      secret (`podman secret ls`) and the container starts; `remove` deletes every secret the
      deployed unit names.
- [ ] Step 3, Kubernetes: `remove` on a namespace holding only the release: with a terminal it
      asks a yes and then the namespace's name; `--no-prompt` alone keeps it;
      `--no-prompt --delete-namespace` removes it. `--delete-namespace` on docker or podman is
      exit 2.
- [ ] Step 3, `status --all` on each platform finds an instance by its label, one renamed to
      hold the name part only, and one found only by its image name; on Kubernetes with a user
      allowed one namespace only, it falls back to the env file's namespace with a note.
- [ ] Step 3, a `cli` key naming a program other than the standard one (`podman-remote`, an
      absolute path): the info line names it, and every command runs through it.

## AH: the adoption round, step 6 (not yet run)

Both tools, unless one is named.

- [ ] `systemctl --user stop <absent>.service; echo $?` on a host: record the exit code (5 is
      expected for a unit that is not loaded).
- [ ] Podman: `remove` twice. The second run prints `[info] <unit> is not installed; nothing
      to stop`, removes the secrets the env file names and exits 0.
- [ ] Podman: write a unit file by hand without `daemon-reload`, then `remove`: `[info] <unit>
      is not loaded; nothing to stop`, the file is removed and the remove exits 0.
- [ ] Kubernetes: time one real broker `remove` (solace-util) against the 300s bound. Hold a
      PVC with a finalizer so the delete reaches its bound: `[fail] the deletion was asked for
      and goes on in the cluster: kubectl stopped waiting after 300s`, the namespace is kept,
      exit 1; a second `remove` after the finalizer is cleared finishes with exit 0.
- [ ] Kubernetes: switch the kubeconfig's current context in another terminal while `remove`
      waits at its question; every call still reaches the context on the platform line.
- [ ] Kubernetes: run from a pod with a service account and no kubeconfig context: the platform
      line says `no kubeconfig context; acting as the pod's service account` and the run goes
      on. With an unreadable kubeconfig the run stops before anything runs, exit 1.
- [ ] solace-util: a replication site with its own cluster: its mate channel and secret read
      carry that cluster's context.
- [ ] Docker: `stop`, then restart the docker daemon: with `docker.restart: always` the
      container starts again. Podman: `stop`, then reboot: the unit starts again at boot (a
      rootless unit with linger).
- [ ] solmq-conn-util, rootless podman with linger off: decline the deploy question; linger
      stays off. Answer yes; linger is enabled before the unit is written.

## AH: the adoption round, the last step (not yet run)

Both tools, from the `adopt/go-deploy-utility` branch.

- [ ] Kubernetes: the Namespace a deploy creates carries the ownership labels
      (`kubectl get namespace <ns> --show-labels`), in solmq-conn-util and in solace-util.

## AL: `dev-all pin` checks before it writes (not yet run)

Use two throwaway git checkouts, each with a committed `go.mod`, a `docs/parity.md` with a
support notice, a `go.work` and an executable `scripts/dev.sh`, on branch
`adopt/go-deploy-utility`, named by `DEV_ALL_SOLMQ_DIR` and `DEV_ALL_SOLACE_UTIL_DIR`.
Run each check with `dev-all.sh` and with `dev-all.ps1`.

- [ ] An unrelated uncommitted line in one tool's `go.mod`: `pin v1.9.9` exits 2 naming that tool
      and file, and `git status` in both tools shows nothing more than before.
- [ ] An edit to the title or support notice of one tool's `docs/parity.md`: refused the same way.
- [ ] Both tools clean: `pin v1.9.9` changes the `require` line and the parity body.
- [ ] The same `pin v1.9.9` again: exits 0 and `git diff` in both tools is byte-identical.
- [ ] One tool on another branch: a `warning:` line names it and `pin` still runs.
- [ ] A `go.mod` that `go mod edit` rejects in the second tool: the message says nothing is
      restored and lists the first tool's two files as written.

## Runs

| Date | Host | docker / compose | podman | Steps | Result |
| --- | --- | --- | --- | --- | --- |
