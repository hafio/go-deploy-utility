// Package containercli runs the docker and podman engine commands that
// solmq-conn-util and solace-util run the same way, and reads their answers: the
// engine preflight, compose with its file on stdin, the lifecycle verbs, the
// container listing, exec, upload and logs.
//
// Client is the way to run these commands: its methods build, run and read each one
// through a runner.Setup, check what a tool supplies, and name a failure by kind.
// The argument builders are private to the package. What stays exported is what a
// tool reads or checks without running anything: ComposeDigest, the listing rows and
// their lookups, and ValidName.
package containercli

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
)

// Engine names a container engine, for messages and hints.
type Engine string

const (
	Docker Engine = "docker"
	Podman Engine = "podman"
)

// Title is the engine's name as a message spells it: Docker, Podman, "container" for
// the empty Engine, and any other word as it is.
func (e Engine) Title() string {
	switch e {
	case Docker:
		return "Docker"
	case Podman:
		return "Podman"
	case "":
		return "container"
	}
	return string(e)
}

// title is Title.
func (e Engine) title() string { return e.Title() }

// engineHint is the one thing to try next when the engine cannot be reached. A
// rootless podman engine gets its own hint: its usual failure is a missing user
// session, and starting the system service with sudo would start the rootful engine
// the deployment is not using. Client.Info calls it.
func engineHint(engine Engine, rootless bool) string {
	switch {
	case engine == Docker:
		return "start the daemon (`sudo systemctl start docker`) or select a working context " +
			"(`docker context use <name>`), and check this user is in the `docker` group " +
			"(`newgrp docker` applies a fresh membership without logging out)"
	case engine == Podman && rootless:
		return "start the rootless user service: `systemctl --user start podman.socket` " +
			"(and `loginctl enable-linger` so it survives logout); if podman named /etc/subuid, " +
			"this account has no subuid range and an administrator has to allocate one " +
			"(`sudo usermod --add-subuids 100000-165535 --add-subgids 100000-165535 $(id -un)`, " +
			"then `podman system migrate`) -- do NOT use sudo for podman itself; " +
			"a rootless deployment runs as this user"
	case engine == Podman:
		return "start the engine: `sudo systemctl start podman.socket`, and re-run with the privileges " +
			"rootful podman needs; on macOS or Windows, start the podman machine instead " +
			"(`podman machine start`)"
	}
	return fmt.Sprintf("check that %s is installed and its service is running, then re-run", engine.title())
}

// composeArgs is the arguments after the compose command: `-f - [-p <project>]
// --project-directory <dir> <args...>`. An empty project leaves -p out, as the builders
// do. Shared with Client.ComposeUp and Client.ComposeDown.
func composeArgs(project, projectDir string, args ...string) []string {
	head := []string{"-f", "-"}
	if project != "" {
		head = append(head, "-p", project)
	}
	return append(append(head, "--project-directory", projectDir), args...)
}

// upArgs is the verb of ComposeUp: `up -d`, plus --force-recreate when recreate is set.
func upArgs(recreate bool) []string {
	if recreate {
		return []string{"up", "-d", "--force-recreate"}
	}
	return []string{"up", "-d"}
}

// ComposeDigest is the hex sha256 of a compose deploy: the file, prefixed with its
// length, then every entry of env (the compose child's environment, secret values
// included), sorted, each preceded by a NUL. An environment entry cannot hold a
// NUL, so no two different deploys hash the same bytes. env is not modified.
//
// Compose recreates a container when its service configuration changes, but a
// secret's content is not part of that configuration. A tool therefore writes a
// label whose value the file interpolates from an environment variable ("${VAR}"),
// sets that variable to this digest, and lets compose decide: any change to the
// file or to a value changes the label, so compose recreates, and an unchanged
// deploy changes nothing. Before `up`, the tool compares the digest with the
// running container's label (inspect.Container.Labels) to know whether compose is
// about to recreate it, and so whether to ask first. The digest is computed with
// the variable itself absent from env.
func ComposeDigest(file []byte, env []string) string {
	sorted := append([]string(nil), env...)
	sort.Strings(sorted)
	h := sha256.New()
	fmt.Fprintf(h, "%d\n", len(file))
	h.Write(file)
	for _, e := range sorted {
		h.Write([]byte{0})
		h.Write([]byte(e))
	}
	return hex.EncodeToString(h.Sum(nil))
}

// listFormat is the ps template: name, image and status, separated by tabs.
const listFormat = "{{.Names}}\t{{.Image}}\t{{.Status}}"

// listArgs is List's arguments after the engine argv, shared with Client.List.
func listArgs(running bool) []string {
	args := []string{"ps", "--all", "--no-trunc"}
	if running {
		args = append(args, "--filter", "status=running")
	}
	return append(args, "--format", listFormat)
}

// Row is one container in List's answer.
type Row struct{ Name, Image, Status string }

// parseList reads the container listing, in listing order. Each field is trimmed, and a
// blank line or one with fewer than three fields is skipped.
func parseList(out string) []Row {
	var rows []Row
	for _, line := range strings.Split(out, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) < 3 {
			continue
		}
		rows = append(rows, Row{
			Name:   strings.TrimSpace(f[0]),
			Image:  strings.TrimSpace(f[1]),
			Status: strings.TrimSpace(f[2]),
		})
	}
	return rows
}

// HasName reports whether a row is named exactly name: a sibling such as
// solace-edge is not solace.
func HasName(rows []Row, name string) bool {
	for _, r := range rows {
		if name != "" && r.Name == name {
			return true
		}
	}
	return false
}

// ByImage is the rows whose image contains substr, in listing order.
func ByImage(rows []Row, substr string) []Row {
	var out []Row
	for _, r := range rows {
		if strings.Contains(r.Image, substr) {
			out = append(out, r)
		}
	}
	return out
}

// ValidName reports whether name is a container name both engines accept,
// [A-Za-z0-9][A-Za-z0-9_.-]*. A name read from the engine that fails it is reported
// rather than passed back to the engine on argv.
func ValidName(name string) bool {
	for i := 0; i < len(name); i++ {
		c := name[i]
		alnum := c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
		if !alnum && (i == 0 || c != '_' && c != '.' && c != '-') {
			return false
		}
	}
	return name != ""
}

// execArgs is exec's arguments after the engine argv, shared with Client.Exec: `exec
// [-i] [-t] <name> <argv...>`.
func execArgs(stdin, tty bool, name string, argv []string) []string {
	args := []string{"exec"}
	if stdin {
		args = append(args, "-i")
	}
	if tty {
		args = append(args, "-t")
	}
	return append(append(args, name), argv...)
}

// logsArgs is logs' arguments after the engine argv, shared with Client.Logs; an empty
// tail or since leaves its flag out.
func logsArgs(follow, timestamps bool, tail, since, name string) []string {
	args := []string{"logs"}
	if follow {
		args = append(args, "-f")
	}
	if timestamps {
		args = append(args, "--timestamps")
	}
	if tail != "" {
		args = append(args, "--tail", tail)
	}
	if since != "" {
		args = append(args, "--since", since)
	}
	return append(args, name)
}

// noPrevious is the refusal for --previous on an engine: it is a Kubernetes option,
// and neither engine keeps a previous container's log. Client.Logs refuses
// runner.LogOptions.Previous in these words.
func noPrevious(engine Engine) error {
	return fmt.Errorf("--previous is a kubernetes option: %s keeps no previous container's log, so there "+
		"is nothing to read; leave it off", engine.title())
}
