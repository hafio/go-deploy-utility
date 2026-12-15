package podman

import (
	"bytes"
	"context"
	"errors"
	"fmt"

	"github.com/hafio/go-deploy-utility/containerart/quadlet"
	"github.com/hafio/go-deploy-utility/containerart/workload"
	"github.com/hafio/go-deploy-utility/internal/clientcore"
	"github.com/hafio/go-deploy-utility/runner"
)

// CreateSecret stores value in podman's secret store under name, labelled with the
// identity's labels (`--label key=value`, three to five, in Identity.Labels order). The
// value goes to the child on stdin only, as a non-nil copy even for a nil or empty
// value, and never onto argv, into a label, a Result or an error. name is held to
// workload.CheckSecretName and id to Identity.Check for the quadlet sink, so a refusal
// is runner.ErrNotStarted, runs nothing and shows no value.
//
// On podman 4.7 or later one `secret create --replace` does it. Below that (or when the
// version cannot be read) the secret is removed first (`secret rm --ignore`) and then
// created: a failed remove runs no create, and a failed create after the remove keeps
// its kind, code and stderr and says the secret stays gone until the next deploy. The
// Result is the last command that ran.
func (c *Client) CreateSecret(ctx context.Context, name string, value []byte, id workload.Identity) (runner.Result, error) {
	const op = "podman secret create"
	if err := checkName(op, name); err != nil {
		return notRun(), err
	}
	if f := id.Check(workload.SinkQuadlet); f != nil {
		return refused(op, f)
	}
	replace := c.supportsReplace(ctx)
	args := []string{"secret", "create"}
	if replace {
		args = append(args, "--replace")
	}
	for _, l := range id.Labels() {
		args = append(args, "--label", l.Key+"="+l.Value)
	}
	args = append(args, name, "-")
	if !replace {
		if res, err := c.core.Act(ctx, "podman secret rm", clientcore.Cmd{
			Args: []string{"secret", "rm", "--ignore", name}}); err != nil {
			return res, err
		}
	}
	stdin := value // the core feeds its own copy, the only one made
	if stdin == nil {
		stdin = []byte{}
	}
	res, err := c.core.Act(ctx, op, clientcore.Cmd{Args: args, Stdin: stdin})
	if !replace {
		err = secretGone(err)
	}
	return res, err
}

// secretGone adds to the error of a create that followed a remove that any earlier
// secret of the name is gone, keeping the kind, the code and the stderr. A nil error
// stays nil.
func secretGone(err error) error {
	var e *runner.Error
	if !errors.As(err, &e) {
		return err
	}
	g := *e
	g.Err = fmt.Errorf("%w; any earlier secret of this name was removed first (podman below 4.7 has no --replace), "+
		"so it stays gone until the next deploy creates it", e.Err)
	return &g
}

// RemoveSecrets removes every named secret in one call, `secret rm --ignore <names...>`,
// so a name that is already gone is not an error. Each name is held to
// workload.CheckSecretName before anything runs. With no names there is nothing to run:
// the Result is the not-run one (Stdin and ExitCode -1) and the error is nil.
func (c *Client) RemoveSecrets(ctx context.Context, names ...string) (runner.Result, error) {
	const op = "podman secret rm"
	if len(names) == 0 {
		return notRun(), nil
	}
	for _, n := range names {
		if err := checkName(op, n); err != nil {
			return notRun(), err
		}
	}
	return c.core.Act(ctx, op, clientcore.Cmd{Args: append([]string{"secret", "rm", "--ignore"}, names...)})
}

// RemoveStaleSecrets removes from podman's store the secrets the previous unit mounts that
// the next one does not (quadlet.StaleSecrets), so a redeploy leaves the store holding what
// the running unit uses. The previous unit is the one the tool deployed, read from disk
// before the next one replaces it; nil (a first deploy) removes nothing. It is one
// RemoveSecrets call, idempotent and by name: the names it removed (or tried to) are
// returned with its Result and error, and with none it runs nothing.
func (c *Client) RemoveStaleSecrets(ctx context.Context, previous, next []byte) ([]string, runner.Result, error) {
	names := quadlet.StaleSecrets(previous, next)
	res, err := c.RemoveSecrets(ctx, names...)
	return names, res, err
}

// SecretMatches reports whether the value stored under name is exactly value, so an
// unchanged secret is neither replaced nor counted as a change. It reads the stored
// value with `secret inspect --showsecret`, which exists from podman 4.7: below that, or
// when the version cannot be read, it runs nothing and returns false with the not-run
// Result. Every outcome of a run (absent, unreadable, different, a command that never
// started, a cancel) is false with the Result and a nil error; only a bad name is an
// error, and it runs nothing. The stored value reaches no writer, Result or error: it is
// compared as bytes (podman prints it followed by one newline) and the slice is cleared.
// stderr goes to the writer; pass With(stdout, nil) to drop it.
func (c *Client) SecretMatches(ctx context.Context, name string, value []byte) (bool, runner.Result, error) {
	const op = "podman secret inspect"
	if err := checkName(op, name); err != nil {
		return false, notRun(), err
	}
	if !c.supportsReplace(ctx) {
		return false, notRun(), nil
	}
	out, res, err := c.core.Secret(ctx, op, clientcore.Cmd{
		Args: []string{"secret", "inspect", "--showsecret", "--format", "{{.SecretData}}", name}})
	defer clear(out)
	if err != nil {
		return false, res, nil
	}
	n := len(value)
	return len(out) == n+1 && out[n] == '\n' && bytes.Equal(out[:n], value), res, nil
}
