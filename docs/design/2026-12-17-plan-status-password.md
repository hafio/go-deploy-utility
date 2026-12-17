# Plan AJ: the status account's password moves to a secret

A small step of its own after step 4 of [plan AH](2026-12-12-plan-adoption.md). The owner,
2026-12-17: "ok to move to secret". Drafted the same day. Not approved: three choices are open
below. A is solmq-conn-util, M is this module. B has no such account.

The owner's copy, with samples, is `erika-fb-tmp/road11-status-password/01-choices.md`.

## What is there today

Read at A abd465f.

- Every generated `application.yml` carries the reserved read-only account `solmq-status`
  (`internal/consolidate/consolidate.go`, `applyStatusAccess`). Its password is the one credential
  written as a literal; every other one is a `${NAME}` whose file sits in
  `/app/external/var/secrets`.
- Kubernetes: the file is in the ConfigMap. Anyone who may read ConfigMaps can read the password.
- docker: the file is inline in the compose document, so `generate` prints the password.
- podman: the whole file is already a podman secret. Nothing is exposed there.
- The value: `SECURITY_USER_SOLMQ_STATUS_PASSWORD` when set; else derived from the credentials on
  docker and podman; else random, which is every Kubernetes deploy
  (`internal/gen/gen.go`, `resolveStatusPassword`).
- The status script already follows a `${NAME}` to its file
  (`internal/statusscript/statusscript.go`), so old and new configs both work with it.

## The trap on Kubernetes

M writes Secrets as a projected volume, and Kubernetes refreshes those files in a running pod. The
connector reads them only at start. With a new password on every deploy, the file would change
under a connector that still has the old one: the status script, and the readiness probe that runs
it, would get a 401, and a healthy pod would go not ready. Today that cannot happen, since the
ConfigMap is mounted with `subPath`, which is never refreshed.

So the password's file is mounted with `subPath` too. A `subPath` file cannot sit inside the
projected directory of the credentials, which is mounted read-only, so it gets a directory of its
own: `/app/external/var/status`. The generated config imports both directories, on every platform,
since `generate config` takes no platform.

## Design (with the recommended answers)

- **M:** `workload.Secret` gains a way to say that the file keeps the value the pod started with
  (Kubernetes only: the Secret is mounted by `subPath`). Compose and quadlet already behave so.
  A golden and the posture checks follow.
- **A, all platforms:** the account's password is `${SECURITY_USER_SOLMQ_STATUS_PASSWORD}`, the
  name of the variable that sets it today. Its file is
  `/app/external/var/status/SECURITY_USER_SOLMQ_STATUS_PASSWORD`. How the value is chosen does not
  change: the variable, else derived on docker and podman, else random.
- **A, Kubernetes:** one more Secret, `<name>-status`, with that one key. It is in the list of
  names `remove` deletes and the namespace gate discounts.
- **A, docker:** one more compose secret, read from the environment `docker compose` runs with, as
  the credentials are. The deploy digest already covers secret values.
- **A, podman:** one more podman secret, `<name>-SECURITY_USER_SOLMQ_STATUS_PASSWORD`.
- **A, the script:** looks in both directories.

## What a user sees

- The first deploy after the upgrade restarts each instance once: the docker and podman deploys
  ask, and Kubernetes rolls the Deployment.
- No artifact but a Secret holds the password.
- On Kubernetes `deploy` always writes a Secret, so it always needs `create secrets`. Today a
  deployment with `secrets.credentials.existing` and no stores does not (choice 2).

## Choices for the owner

1. **What moves.** (a) the password alone (recommended); (b) the whole `application.yml` as a
   secret on docker and Kubernetes too, as podman has it.
2. **Where on Kubernetes.** (a) a Secret of its own, `<name>-status` (recommended); (b) a key in
   the credentials Secret, which the human then adds by hand when that Secret is theirs.
3. **`generate config`.** (a) prints `${SECURITY_USER_SOLMQ_STATUS_PASSWORD}`, as it does for every
   other credential (recommended); (b) keeps a literal random password.

## Not in this step

- The password is still a file in the container and still derived on docker and podman.
- A rotated credential still reaches a running pod only through a restart.
