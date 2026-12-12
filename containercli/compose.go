package containercli

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/hafio/go-deploy-utility/charset"
	"github.com/hafio/go-deploy-utility/containerart/compose"
	"github.com/hafio/go-deploy-utility/envref"
	"github.com/hafio/go-deploy-utility/internal/clientcore"
	"github.com/hafio/go-deploy-utility/runner"
)

// ComposeOptions are what ComposeUp and ComposeDown run on.
type ComposeOptions struct {
	// File is the compose file. It travels on stdin and is never written to disk.
	File []byte

	// Project is the project name, written `-p <project>`. It is the name the tool gave
	// the renderer, so `-p` and the file's `name:` agree. It is held to compose.ValidProject.
	Project string

	// Dir anchors the file's relative paths (`--project-directory`). It is a host path
	// that is not empty, does not start with '-' and passes charset.CheckHostPath.
	Dir string

	// Env holds KEY=VALUE entries for the compose child alone, the secrets and the
	// deploy digest the file interpolates. They go through the command's environment, so
	// a Result names the keys and no value, and no error shows an entry.
	Env []string

	// Recreate adds --force-recreate to ComposeUp. ComposeDown ignores it.
	Recreate bool
}

// ComposeUp is `<compose> -f - -p <project> --project-directory <dir> up -d
// [--force-recreate]` with the file on stdin. The compose command is `docker compose`
// or the standalone `docker-compose`, as Config.Compose says. Refused before anything
// runs, as runner.ErrNotStarted that never shows the value: an empty file, a project
// that fails compose.ValidProject, a directory that is empty, starts with '-' or fails
// charset.CheckHostPath, and an environment entry that is not KEY=VALUE with a
// variable name envref.ValidName takes. On Podman it is runner.ErrUnsupported before
// any run, and before any argument check. A failed command is the plain failure with
// the engine's stderr.
func (c *Client) ComposeUp(ctx context.Context, o ComposeOptions) (runner.Result, error) {
	return c.composeRun(ctx, "up", o, upArgs(o.Recreate)...)
}

// ComposeDown is ComposeUp's command with `down` for `up -d`, under the same refusals;
// Recreate is ignored.
func (c *Client) ComposeDown(ctx context.Context, o ComposeOptions) (runner.Result, error) {
	return c.composeRun(ctx, "down", o, "down")
}

// composeRun is the one place a compose verb runs: the core first (Podman is
// unsupported before anything else), then the options, then the command with the file
// on stdin and the environment on the command.
func (c *Client) composeRun(ctx context.Context, verb string, o ComposeOptions, tail ...string) (runner.Result, error) {
	core, op, err := c.composeCore(verb)
	if err != nil {
		return notRun(), err
	}
	if err := checkCompose(op, o); err != nil {
		return notRun(), err
	}
	return core.Act(ctx, op, clientcore.Cmd{Args: composeArgs(o.Project, o.Dir, tail...), Stdin: o.File, Env: o.Env})
}

// checkCompose holds the options to their rules before anything runs. No message shows
// a value: the project, the directory and the environment entries are all kept out.
func checkCompose(op string, o ComposeOptions) error {
	if len(o.File) == 0 {
		return notStarted(op, errors.New("the compose file is empty; pass the rendered file"))
	}
	if !compose.ValidProject(o.Project) {
		return notStarted(op, errors.New("the compose project is not a compose project name: lower-case letters, "+
			"digits, '_' and '-', starting with a letter or digit (the value is not shown)"))
	}
	switch {
	case o.Dir == "":
		return notStarted(op, errors.New("the project directory is empty; pass the directory the file's "+
			"relative paths start from"))
	case strings.HasPrefix(o.Dir, "-"):
		return notStarted(op, errors.New("the project directory starts with '-', which compose would read as a "+
			"flag (the value is not shown)"))
	}
	if err := charset.CheckHostPath("the project directory", o.Dir); err != nil {
		return notStarted(op, err)
	}
	for i, e := range o.Env {
		if key, _, ok := strings.Cut(e, "="); !ok || !envref.ValidName(key) {
			return notStarted(op, fmt.Errorf("compose environment entry %d is not KEY=VALUE with a variable "+
				"name of letters, digits and '_' that does not start with a digit (the entry is not shown)", i))
		}
	}
	return nil
}

// ComposeDigestEntry is ComposeDigest of file and env, and the entry `envVar=digest` a
// tool adds to the compose child's environment. envVar is the DigestLabel.EnvVar the tool
// gave the renderer, so the label the file interpolates carries the digest. env must not
// hold envVar itself: the digest is taken without it.
func ComposeDigestEntry(file []byte, env []string, envVar string) (digest, entry string) {
	digest = ComposeDigest(file, env)
	return digest, envVar + "=" + digest
}
