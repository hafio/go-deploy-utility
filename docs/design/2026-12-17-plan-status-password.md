# Plan AJ: every generated file moves into a secret

A small step of its own after step 4 of [plan AH](2026-12-12-plan-adoption.md). A is
solmq-conn-util, M is this module. B does not change. Approved 2026-12-17, with the answer on the
old ConfigMap below.

It began as "the status account's password moves to a secret" (owner, 2026-12-17: "ok to move to
secret"). The first draft moved the password alone and asked three choices. The owner answered the
same day: "everything goes into secret, no need to handle multiple artifacts". Read here as: the
whole `application.yml` and the files that travel with it go into a secret on every platform, and
the ConfigMap goes away. The credentials Secret and the stores Secret stay as they are, since the
human can own either of them (`existing`).

The owner's copy is `erika-fb-tmp/road11-status-password/01-choices.md`.

## What is there today

Read at A 1ecd39b.

- The tool generates up to four files: `application.yml`, the status script, the logback config
  (with syslog) and the stores script (docker, with created stores).
- `application.yml` holds the password of the reserved account `solmq-status` as a literal
  (`internal/consolidate/consolidate.go`, `applyStatusAccess`).
- Kubernetes: the files are keys of the ConfigMap `<name>-config`, mounted by `subPath`. Anyone who
  may read ConfigMaps can read the password.
- docker: the files are inline `configs:` of the compose document, so `generate` prints the
  password.
- podman: each file is already a podman secret. Nothing changes there.

## Design

### M

- `workload.Config` becomes a file held in a secret on every platform. It gains the compose
  variable its text is read from, as `workload.Secret` has.
- `containerart/compose`: a config is written under `secrets:` with `environment:`. The `configs:`
  block is no longer written.
- `containerart/kubernetes`: the ConfigMap document is replaced by a Secret document made from the
  same configs (one key for each file, base64, sorted). `Template.ConfigMap` becomes
  `Template.ConfigSecret`. The volume is a Secret volume with mode 0400, and each file is still
  mounted by `subPath`. The check that a workload's file source is in the manifest with the same
  keys stays.
- A is the only caller of these, so nothing is kept beside them.

### A

- **Kubernetes:** one Secret `<name>-config` in place of the ConfigMap of that name. `deploy` asks
  for `create secrets` and never for `configmaps`; `remove` asks for `delete secrets` and never for
  `configmaps`.
- **docker:** each file is a compose secret read from a variable with the reserved prefix `_GEN_`,
  set only in the environment `docker compose` runs with, as the created stores are. The deploy
  digest already covers that environment, so a changed file is still noticed.
- **podman:** no change.
- **The password:** how it is chosen does not change, it stays a literal inside `application.yml`,
  and the status script reads it there as today. No placeholder and no second directory.
- **`generate config`** prints `application.yml` as today, password included.
- **A finding of 2026-12-17, in the same step:** on Kubernetes `start` and `stop` ask for `patch`
  on `deployments/scale`, which is what `kubectl scale` needs, in place of `patch` on
  `deployments`. `restart` keeps `patch` on `deployments`.

### Why the mount stays `subPath`

Kubernetes refreshes a mounted Secret in a running pod unless it is mounted by `subPath`. The
connector reads its config only at start, and the password is new on every Kubernetes deploy. A
refreshed file would make the readiness probe log in with a password the connector does not have.

## What a user sees

- The first deploy after the upgrade restarts each docker and Kubernetes instance once. docker
  asks first; Kubernetes rolls the Deployment.
- `generate` for docker shows the names of the files and not their text; for Kubernetes it shows
  them as base64. `generate config` is the way to read the config.
- On Kubernetes `deploy` always needs `create secrets`. Today a deployment with
  `secrets.credentials.existing`, no stores and no image-pull Secret does not.
- A compose file from `generate` can no longer be started by hand without the `_GEN_` variables.
  Today that holds only for one with credentials or created stores.
- Smaller limits, refused by `validate` and `deploy` with the file named:
  - Kubernetes: the files together may hold about 189 KiB, in place of 252 KiB, because a Secret is
    base64.
  - docker: each file must fit one environment variable, 131072 bytes on Linux and 32767 characters
    on Windows.

## The old ConfigMap: nothing is done (owner, 2026-12-17)

`kubectl apply` does not delete what a manifest no longer holds, so the ConfigMap `<name>-config`
of an earlier deploy stays in the namespace. The owner: "ignore, old config map. no need for
migration. will be handled manually". So neither `deploy` nor `remove` looks at it, and
`docs/migration.md` gets no entry for it.

## Tests and docs

- M: goldens for the compose secret and the Kubernetes Secret volume; the posture checks (mode 0400,
  no `configMap:` and no `configs:` in what A renders); the cross-document check renamed.
- A: no file text and no password in the compose document or outside a Secret; the size refusals at
  and over each limit; the `_GEN_` variables in the child environment only; the probes of `deploy`,
  `remove`, `start` and `stop`; the names `remove` deletes.
- A docs: configuration, operations, DESIGN, troubleshooting, commands (regen), test.
- M docs: developer.md, README.md, test.md, and a smoke row for the Secret mount.

## As built (2026-12-17)

One Sonnet agent for M, then one for A; the session reviewed both and ran regen and the gates.
Build, vet, test and scan pass in both. Coverage: M 99.9% (158 files, 1350 functions), A 96.5%
(1134 functions, 1583 case rows). B builds and its tests pass against the changed M.

- **M:** as designed. `kubernetes.ConfigSecret` and `Template.ConfigSecret` replace the two
  ConfigMap names, and `workload.Config.EnvVar` is new. On compose a config and a secret may not
  share a name or a variable. A compose extra named `configs` is still refused, with a reason of
  its own.
- **M, left over:** no renderer calls `writer.Block` any more. It is in
  [docs/todo.md](../todo.md) item 21 with the six unused Kubernetes kinds.
- **A, the size rule:** it is in `GenerateDocker`, so `generate` and `deploy` both refuse, and
  `validate` runs the same check. `validate` builds with the password `deploy` would use, so the
  three agree at the limit (`sizingPassword`, `internal/gen/gen.go`).
- **A, the variables:** `_GEN_APPLICATION_YML`, `_GEN_STATUS_SCRIPT`, `_GEN_LOGBACK` and
  `_GEN_STORES_INIT` (`internal/dockergen/dockergen.go`).
- **Found, and built the same day as a change of its own in A:** an `existing:` Secret named like
  one the tool writes (`<name>-config`, and `<name>-stores` before this step) was not refused.
  `deploy` added its keys to that Secret, and `remove` spared it because the human owns it, so the
  generated files stayed behind in it. The owner: "for A existing secret, fail and ask user to
  remove it before running again". `validate`, `generate` and `deploy` now refuse the name and say
  what to do (`checkOwnSecretNames`, `internal/validate/targets.go`). Only names in env.yaml are
  checked: a Secret that is merely in the cluster is not looked up.

## Not in this step

- The password is still derived on docker and podman, and still a file in the container.
- A changed config still reaches a running pod only through a restart.
