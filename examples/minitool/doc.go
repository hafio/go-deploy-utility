// Command minitool is the smallest tool that still shows the whole flow of a deploy tool
// built on github.com/hafio/go-deploy-utility: it deploys one container to docker, podman
// or Kubernetes from one env file.
//
//	minitool generate --platform docker|podman|kubernetes [--env FILE] [--output FILE] [--no-prompt]
//	minitool deploy   --platform docker|podman|kubernetes [--env FILE]
//	minitool remove   --platform docker|podman|kubernetes [--env FILE] [--no-prompt]
//	minitool version
//
// The env file holds the module's shared keys (package envblock) and the tool's own two:
// greeting, the text of a file the container reads, and greetingPath, where the container
// finds it. The greeting stands for any file a tool keeps in a secret: compose reads it from
// the environment of the compose child, podman holds it in a podman secret and Kubernetes in
// a Secret the pod mounts.
//
// The order of operations, as the commands run it:
//
//  1. load the env file and refuse what cannot be applied (loadEnv, Env.check);
//  2. render the artifact through the module (composeArtifact, unitArtifact, kubeArtifact);
//  3. build each client from one runner.Setup (app.docker, app.podmanClients, app.kubeClient);
//  4. ask before a remove, then a read-only preflight;
//  5. apply through the clients;
//  6. wait for the result, and on remove clean up what the tool created.
//
// The tool is a model, not a product: it has no status, logs, exec or watch command, no
// registry login and no comparison with what runs. The guide (docs/user-guide.md of the
// module) says where each of those lives in the module.
package main
