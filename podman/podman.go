// Package podman builds the podman commands solmq-conn-util and solace-util run the
// same way: the client version, secrets on stdin, the user's id mappings, and where
// a quadlet unit is written.
//
// Client is the way to run these commands: one method per operation, run through the
// runner.Runner of a runner.Setup, which reads podman's version once, picks replace or
// remove-then-create for a secret, and reads the answers for the caller. It runs
// Config.CLI, `podman` when empty, resolved on PATH unless it is an absolute path, and
// decides nothing about a command a tool supplies. What stays exported here is what a
// tool reads or checks without running anything: CheckFloor, QuadletDir and
// SystemQuadletDir.
//
// Every builder takes base, the engine argv the tool has already built and checked
// (["podman"], or the operator's configured command), and copies it,
// so appending never writes into the caller's slice. The builders and parsers here
// execute nothing: a tool runs the returned Cmd through its Runner, or calls the
// Client, which runs it.
package podman

import (
	"errors"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/hafio/go-deploy-utility/internal/build"
	"github.com/hafio/go-deploy-utility/runner"
)

// SystemQuadletDir is where rootful podman's quadlet generator reads units from.
const SystemQuadletDir = "/etc/containers/systemd"

// Floor is the oldest podman release the module's artifacts are written for when every
// shared key is used. What sets it is the quadlet key AddHost= (extra hosts), which
// quadlet takes from podman 5.3.0. A tool may hold its hosts to a lower floor of its own
// when it writes no such key, and proves that with artifacttest.CheckQuadletKeys. Raising
// it is a change of its own.
const Floor = "5.3"

// FloorError says that the podman found is older than the floor it was checked against.
// Version and Floor are both MAJOR.MINOR, never the raw text podman printed. A tool tests
// for it with errors.As and a *FloorError.
type FloorError struct {
	Version string
	Floor   string
}

func (e *FloorError) Error() string {
	return fmt.Sprintf("podman %s is older than %s: a unit written for %s may not load on this host; "+
		"upgrade podman to %s or newer", e.Version, e.Floor, e.Floor, e.Floor)
}

// CheckFloor holds version, as Version prints it, to floor, a MAJOR.MINOR release such as
// Floor. It is pure and runs nothing. It returns nil when version is at or above floor
// (the major is compared first, so a newer major passes whatever its minor), and a
// *FloorError when it is below. Surrounding space, a leading v and any suffix after the
// minor (-rc1, -rhel) are ignored.
//
// Anything other than a *FloorError means "could not tell": the floor is not a release, or
// the version could not be read. The floor is checked first, so a mistake in the caller's
// own constant shows even on a host without podman. The text for an unreadable version
// does not carry it, since it is command output. M decides nothing further: the tool words
// the result as an error or as a warning.
func CheckFloor(version, floor string) error {
	fmaj, fmin, ok := release(floor)
	if !ok {
		return fmt.Errorf("podman: the floor %q is not MAJOR.MINOR; pass podman.Floor or the release "+
			"the tool documents", floor)
	}
	vmaj, vmin, ok := release(version)
	if !ok {
		return errors.New("podman: the podman version could not be read as MAJOR.MINOR, so the floor " +
			"could not be checked; check that `podman version` works for this user")
	}
	if vmaj > fmaj || vmaj == fmaj && vmin >= fmin {
		return nil
	}
	return &FloorError{Version: fmt.Sprintf("%d.%d", vmaj, vmin), Floor: fmt.Sprintf("%d.%d", fmaj, fmin)}
}

// release reads the major and minor numbers of a podman version: surrounding space and one
// leading v are ignored, and each of the first two dot-separated parts is read as its
// leading digits (so 5.3.0-rc1 and 4.9.4-rhel parse). Every question the module asks of a
// version goes through it, so the rule is in one place.
func release(version string) (major, minor int, ok bool) {
	num := func(s string) (int, bool) {
		end := 0
		for end < len(s) && s[end] >= '0' && s[end] <= '9' {
			end++
		}
		n, err := strconv.Atoi(s[:end])
		return n, err == nil
	}
	parts := strings.SplitN(strings.TrimPrefix(strings.TrimSpace(version), "v"), ".", 3)
	if len(parts) < 2 {
		return 0, 0, false
	}
	major, ok1 := num(parts[0])
	minor, ok2 := num(parts[1])
	return major, minor, ok1 && ok2
}

// supportsReplace reports whether version, as Version prints it, is podman 4.7 or
// newer, where `secret create --replace` exists. Surrounding space and a leading v
// are ignored. A version that does not parse is not, so the caller keeps to
// removing the secret and then creating it. Client.CreateSecret asks it of the version
// it reads.
func supportsReplace(version string) bool {
	major, minor, ok := release(version)
	return ok && (major > 4 || major == 4 && minor >= 7)
}

// idMap asks podman for the invoking user's uid map, or its gid map when gid is
// set, as space-separated containerID:size pairs ("0:1 1:65536 "). This is what
// podman will actually map, whichever backend granted the ranges (the files, or an
// NSS source such as SSSD), and rootless.CheckIDMaps reads it. Rootful podman
// reports no mappings, so ask only when deploying rootless. Client.IDMap reads both maps
// in one call.
func idMap(base []string, gid bool) runner.Cmd {
	field := "UIDMap"
	if gid {
		field = "GIDMap"
	}
	return build.Cmd(base, "info", "--format", "{{range .Host.IDMappings."+field+"}}{{.ContainerID}}:{{.Size}} {{end}}")
}

// QuadletDir is the directory a tool writes a quadlet unit to: SystemQuadletDir for
// rootful podman, and for rootless the user's config directory followed by
// containers/systemd. The config directory is $XDG_CONFIG_HOME when it is set,
// else <home>/.config, which is how os.UserConfigDir, and so podman's own generator,
// resolves it on Linux. getenv is os.Getenv and home is os.UserHomeDir. The result
// uses forward slashes, since the unit is for a Linux host.
//
// It is the directory written, not every directory podman reads. The generator
// runs under the user's systemd manager and reads that manager's environment, so an
// XDG_CONFIG_HOME set only in a shell profile is not seen there.
//
// A relative XDG_CONFIG_HOME is an error, since podman cannot use it either, and so
// are a home directory that cannot be resolved and an empty one.
func QuadletDir(rootless bool, getenv func(string) string, home func() (string, error)) (string, error) {
	if !rootless {
		return SystemQuadletDir, nil
	}
	dir := getenv("XDG_CONFIG_HOME")
	if dir != "" && !filepath.IsAbs(dir) {
		return "", fmt.Errorf("podman: XDG_CONFIG_HOME is %q, which is not an absolute path, and podman's "+
			"quadlet generator cannot use it either; set it to an absolute path, or unset it to use "+
			"$HOME/.config", dir)
	}
	if dir == "" {
		h, err := home()
		if err != nil {
			return "", fmt.Errorf("podman: the rootless quadlet directory needs this user's home directory, "+
				"which cannot be resolved: %w; set HOME, or set XDG_CONFIG_HOME to an absolute path", err)
		}
		if h == "" {
			return "", errors.New("podman: the rootless quadlet directory needs this user's home directory, " +
				"which is empty; set HOME, or set XDG_CONFIG_HOME to an absolute path")
		}
		dir = filepath.Join(h, ".config")
	}
	return filepath.ToSlash(filepath.Join(dir, "containers", "systemd")), nil
}
