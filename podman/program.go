package podman

import (
	"fmt"
	"path/filepath"

	"github.com/hafio/go-deploy-utility/runner"
)

// Resolver turns a program as written (a bare name, or a path) into the real file it runs:
// a bare name found on PATH, then every link followed. OSResolver is the real one; a test
// gives its own so the comparison needs no files.
type Resolver func(program string) (string, error)

// OSResolver is the real Resolver: runner.Resolve (a bare name on PATH, a match in the
// current directory and a relative result refused in its words, so a program is found by
// one rule) and then filepath.EvalSymlinks. It lives here, beside the check that uses it,
// because it reads the host and runs nothing, and both tools must resolve alike.
func OSResolver() Resolver {
	return func(program string) (string, error) {
		found, err := runner.Resolve(program)
		if err != nil {
			return "", err
		}
		return filepath.EvalSymlinks(found)
	}
}

// CheckSameProgram holds podman.cli and the program systemd runs for the quadlet unit
// (systemd.Client.UnitProgram) to being the same file, since a secret one creates is not
// seen by the other unless both share a store. cli is Config.CLI as given, "" meaning
// `podman`. Both go through resolve; they match when the real files are the same path. A
// failure to resolve either side is an error naming that side and why, and a mismatch names
// both resolved paths and the fix. A wrapper script differs from the program it runs, so it
// is refused too. It runs nothing and reads only through resolve.
func CheckSameProgram(cli, unitProgram string, resolve Resolver) error {
	if cli == "" {
		cli = "podman"
	}
	mine, err := resolve(cli)
	if err != nil {
		return fmt.Errorf("podman.cli %q cannot be resolved to a program: %w; set podman.cli to "+
			"the podman systemd runs, or leave it out", cli, err)
	}
	theirs, err := resolve(unitProgram)
	if err != nil {
		return fmt.Errorf("the program systemd runs for the units, %q, cannot be resolved: %w; "+
			"check that the program exists and is executable", unitProgram, err)
	}
	if mine != theirs {
		return fmt.Errorf("podman.cli runs %s, but systemd runs %s for the units; a secret one "+
			"creates is not seen by the other unless both share a store; set podman.cli to %s, "+
			"or leave it out", mine, theirs, theirs)
	}
	return nil
}
