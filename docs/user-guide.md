# Building a tool on go-deploy-utility

> [!IMPORTANT]
> **Supported by Solace Professional Services only.** `go-deploy-utility` was
> created by Solace Professional Services, who support it. For help with this
> module, contact your Solace Professional Services representative.

This page is for a team that writes a new deployment tool on the module at v1.0.0. The
worked case is `examples/minitool`, a small tool that deploys one container to docker,
podman or Kubernetes. Its files are short and meant to be read next to this page, and
`examples/minitool/README.md` says what it does.

The module renders artifacts and runs one operation per client. The tool describes its
application, decides the order of operations, asks the questions and prints the result.

## The order of operations

Every command of the example runs in this order. `execute` in `examples/minitool/main.go`
is the spine; each step names the function that does it.

1. **Parse and resolve.** `parseFlags` and `resolvePath` in `examples/minitool/main.go`
   read the flags and hold every path to the module's host-path check. Nothing is read
   before a path passes.
2. **Load and refuse.** `loadEnv` in `examples/minitool/env.go` decodes the env file
   strictly (an unknown key is an error that never echoes a value), expands a leading
   `~`, and fills the tool's own defaults. The module fills no default.
3. **Check for the platform.** `check` in `examples/minitool/check.go` runs the module's
   checks for the chosen platform (`envblock`), then the tool's own rules, and returns one
   usage error that lists every problem. A key the tool cannot apply on a platform is
   refused here, never dropped, so no client runs for a file that cannot be applied.
4. **Render.** `composeArtifact`, `unitArtifact` and `kubeArtifact` in
   `examples/minitool/build.go` turn the env into a `compose.File`, a `quadlet.Unit` or a
   `kubernetes.Manifest`. `generate` stops here: `examples/minitool/generate.go` prints
   the artifact, or writes it with `atomicfile` after asking before it replaces a file.
5. **Build the clients from one `runner.Setup`.** `newApp` in `examples/minitool/main.go`
   makes the one Setup; `docker`, `podmanClients` and `kubeClient` build each client
   from it.
6. **Preflight, read only.** `preflightPodman` and `preflightKube` (and the engine
   check in `deployDocker`) prove the engine or cluster answers before anything changes.
7. **Ask.** `confirmRemove` in `examples/minitool/main.go` asks before a remove; the
   answer must be `yes`, and `--no-prompt` answers it.
8. **Apply.** `deployDocker` in `examples/minitool/docker.go`, `deployPodman` in
   `examples/minitool/podman.go` and `deployKube` in `examples/minitool/kube.go`.
9. **Wait.** `waitUnit` reads the unit's state; `deployKube` waits for the rollout. A wait
   the identity may not run is a warning, since the change is already applied.
10. **Clean up on remove.** `removePodman` stops the unit, deletes it, reloads, checks the
    container is gone and only then removes the secret. `removeKube` deletes by kind and
    name and leaves the namespace. `removeDocker` runs `compose down` on a teardown file.
11. **End.** `end` in `examples/minitool/main.go` prints the failure, the summary and
    returns the exit code: 0 done, 1 the command ran and failed, 2 the request or the env
    file is wrong (`exitcode`).

The example mirrors the parity rules for the points a new tool is most likely to get
wrong: refuse at load (rule 26), pin one kubeconfig context (rule 22), a refused rollout
wait is a warning (rule 16) and the secret goes last on remove (rule 21). The text of
every rule is the body in `paritydoc/body.md`.

## The rules

The rules for shared code and the build rules are in [developer.md](developer.md), and the
env keys both shipped tools share are in [env-keys.md](env-keys.md). Read "Rules for shared
code" before the first line. In short: the module builds and parses and never executes on
its own; a client runs one operation through the `runner.Runner` in the Setup the tool hands
in; the tool never reaches around a client; inputs are validated at the boundary; errors say
what failed, why and what to do; secrets arrive as files or on stdin and are never printed.

## Pinning and release

- `require` one exact tag, such as `v1.0.0`. Never a pseudo-version.
- A shipped tool has no `replace` line. The example carries one so it builds against the
  checkout it sits in.
- A new module version means a rebuild and a redeploy of every tool built on it. Stamp the
  version in the tool's build task with `-ldflags`, as the example does for
  `main.version`.
- The module is GPLv3, so a tool built on it must be GPL-compatible.
- The release order across repositories, and local development against a checkout, are in
  [consuming.md](consuming.md).

## The tests a tool runs

The example's tests are the worked case; each file is listed in
`examples/minitool/docs/test.md`.

| Package | What it holds a tool to | Example |
| --- | --- | --- |
| `containerart/artifacttest` | posture, widening tokens, secret targets and ownership of every rendered file | `examples/minitool/render_test.go` |
| `goldentest` | each artifact against a committed golden, with the update switch passed in | `examples/minitool/render_test.go` |
| `runner/runnertest` | every client call, on every platform, with a fake that never starts a program | `examples/minitool/docker_test.go`, `examples/minitool/podman_test.go`, `examples/minitool/kubernetes_test.go` |
| `envblock/envblocktest` | the tool's env structs accept every common key | `examples/minitool/env_test.go` |
| `exitcode/exitcodetest` | the eight situations of the exit-code contract | `examples/minitool/main_test.go` |
| `notice/noticetest` | the support notice under the H1 of README and every doc | `examples/minitool/docs_test.go` |
| `cataloguetest` | the tool's own `docs/test.md` matches its test functions | `examples/minitool/docs_test.go` |

The example's goldens are rewritten with `MINITOOL_UPDATE_GOLDEN=1`; the tool owns that
switch, because `goldentest.File` takes it as a parameter. Read the diff before keeping it.

## What a third tool leaves out

A third tool carries no parity page and does not use `paritydoc`; that package binds the
two tools that shipped first.

## What the example does not cover

- `status`: `containercli`, `podman`, `systemd` and `kube` read state; `containercli/inspect`
  decodes it; `output` prints the report and its summary.
- `logs`: the `Logs` methods of the clients and `runner.LogOptions`.
- `exec`: `Attach` on the clients, with `runner.AttachOptions`.
- `watch`: the `watch` package, with `watch/watchtest` for tests.

## Starting from the example

1. Copy `examples/minitool` to a new repository and rename the directory and the binary.
2. Change the module path in `go.mod` and the import of its own packages, if any.
3. Delete the `replace` line.
4. Pin the tag: `require github.com/hafio/go-deploy-utility v1.0.0`, then run
   `go mod tidy`.
5. Replace the greeting with the tool's own application: its keys in `env.go`, its rules in
   `check.go`, its artifact in `build.go`. Keep the order above.
6. Change the notice name (`notice.New("<tool>", "tool")`), keep README and docs under it,
   and run the tests of the previous section.
