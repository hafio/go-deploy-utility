# minitool

> [!IMPORTANT]
> **Supported by Solace Professional Services only.** `minitool` was created by
> Solace Professional Services, who support it. For help with this tool, contact
> your Solace Professional Services representative.

minitool is the smallest real tool built on `go-deploy-utility`. It reads one env file
and, for docker, podman or Kubernetes, renders a deployment artifact, deploys it and
removes it again. It holds one idea of its own, a greeting that the container reads from a
file, and takes everything else from the module. It is a model to copy when starting a
tool, not a product, and it has no parity page.

It is a nested module, `github.com/hafio/go-deploy-utility/examples/minitool`. Its
`go.mod` points the module at `../..` with a `replace`, so it always builds against the
checkout it sits in. A tool of your own drops the `replace` and pins a tag.

## Commands

```
minitool generate --platform docker|podman|kubernetes [--env FILE] [--output FILE] [--no-prompt]
minitool deploy   --platform docker|podman|kubernetes [--env FILE]
minitool remove   --platform docker|podman|kubernetes [--env FILE] [--no-prompt]
minitool version
minitool help [command]
```

- `generate` prints the artifact to stdout, or writes it to `--output` after asking
  before it replaces a file. It runs no client.
- `deploy` renders, checks that the engine or cluster answers, applies and waits.
- `remove` asks (the answer must be `yes`), then undoes what `deploy` made.
- Exit codes: 0 done, 1 the command ran and failed, 2 the request or the env file is
  wrong. A usage error prints nothing to stdout.

## The env file

`testdata/env.yaml` is a sample that is valid on all three platforms. The keys minitool
adds are `greeting` (required) and `greetingPath` (where the container finds it,
default `/config/greeting.txt`). The rest are the module's shared keys:
`image`, `timezone`, `extraHosts`, and a `docker`, `podman` and `kubernetes` section.

minitool refuses at load what it cannot apply, one usage error naming every key: a
registry login (`image.user`), `kubernetes.secrets.credentials.existing`,
`kubernetes.placement.spread` other than empty or `none`, and `extraHosts` with
`host-gateway` on Kubernetes. It fills its own defaults after the file is read.

The greeting is a secret on every platform: the environment of the compose child on
docker, a podman secret on podman, a Secret mounted by subPath on Kubernetes. It is never
on a command line. It is in no compose file and no unit; the Kubernetes manifest carries
it in a Secret, so `generate --output` writes that file 0600. The Kubernetes namespace must
exist; minitool does not create or delete it.

## What deploy and remove do

- docker: `docker info`, then `compose up -d` with the file on stdin; remove runs
  `compose down` on a teardown file.
- podman: `podman info`, a quadlet unit written to the user's config directory, `daemon-reload`,
  the secret, `restart`, then a look at the unit's state. Remove stops the unit, deletes
  it, reloads, checks the container is gone and only then removes the secret.
- kubernetes: one pinned kubeconfig context, `version`, `apply`, `rollout status`; remove
  deletes the objects by kind and name and leaves the namespace.

`doc.go` states the order of operations; the source files are short and meant to be read.

## Build and test

The module's dev script covers this tree: `./scripts/dev.sh build`, `vet`, `test` and
`scan` run here as well as in the root, and `cov` covers the root only. A release stamps
the version with `-ldflags "-X main.version=<tag>"`. The goldens under `testdata/golden`
are rewritten with `MINITOOL_UPDATE_GOLDEN=1 ./scripts/dev.sh test`; read the diff before
keeping it. [docs/test.md](docs/test.md) lists every test.
