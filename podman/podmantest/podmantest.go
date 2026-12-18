// Package podmantest holds what a podman test needs in place of the host. Version is the
// script that answers the read of the client version the podman client sends on its own, so
// a tool's tests clear the podman floor without writing the reply twice. Resolver stands in
// for the program resolver (podman.Resolver), so a program check needs no files.
//
// The script reads the command by whole tokens and ignores whatever the client puts in
// front of it. The package imports runner/runnertest and the standard library only. It
// does not answer any other call: those go to the script the caller passes as rest.
package podmantest

import (
	"fmt"
	"maps"
	"os/exec"
	"slices"

	"github.com/hafio/go-deploy-utility/runner/runnertest"
)

// defaultVersion is the version Version answers for an empty one, above every floor the
// module holds.
const defaultVersion = "5.8.2"

// Version answers `podman version --format {{.Client.Version}}` with version and exit 0;
// an empty version means 5.8.2. Every other call goes to rest, and with a nil rest gets
// the zero Reply.
func Version(rest runnertest.Script, version string) runnertest.Script {
	if version == "" {
		version = defaultVersion
	}
	return func(n int, c runnertest.Call) runnertest.Reply {
		if isVersionRead(c.Argv) {
			return runnertest.Reply{Stdout: version + "\n"}
		}
		if rest == nil {
			return runnertest.Reply{}
		}
		return rest(n, c)
	}
}

// isVersionRead reports whether argv ends in `version --format {{.Client.Version}}`, the
// program and its flags in front of it being ignored.
func isVersionRead(argv []string) bool {
	want := []string{"version", "--format", "{{.Client.Version}}"}
	return len(argv) >= len(want) && slices.Equal(argv[len(argv)-len(want):], want)
}

// Resolver returns a stand-in for podman.Resolver, the function that turns a program as
// written into the real file it runs. A program listed in links resolves to its value; one
// listed with an empty value is not found, an error that names the program and wraps
// exec.ErrNotFound, as runner.Resolve's does; any other program resolves to itself. links
// is copied.
func Resolver(links map[string]string) func(string) (string, error) {
	links = maps.Clone(links)
	return func(program string) (string, error) {
		target, listed := links[program]
		switch {
		case !listed:
			return program, nil
		case target == "":
			return "", fmt.Errorf("%s: not found on PATH: %w", program, exec.ErrNotFound)
		}
		return target, nil
	}
}
