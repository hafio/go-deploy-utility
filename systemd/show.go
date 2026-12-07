package systemd

import (
	"context"
	"fmt"
	"strings"

	"github.com/hafio/go-deploy-utility/internal/clientcore"
	"github.com/hafio/go-deploy-utility/runner"
)

// ShowOptions are the extras of Show.
type ShowOptions struct {
	// System reads the system manager, as the caller and never as root, instead of the
	// manager the Client was built for.
	System bool
}

// Show is `systemctl [--user] show <unit> -p <prop>...`, decoded from its K=V lines, each
// split at the first '='. At least one property is required and each is held to
// ValidProperty. Unit "" reads the manager itself (`show -p Version`); any other unit is
// held to ValidUnit. Nothing printed is runner.ErrUnanswered.
func (c *Client) Show(ctx context.Context, unit string, o ShowOptions, props ...string) (map[string]string,
	runner.Result, error) {
	const op = "systemctl show"
	if unit != "" {
		if err := ValidUnit(unit); err != nil {
			res, e := refused(op, err)
			return nil, res, e
		}
	}
	if len(props) == 0 {
		res, e := refused(op, fmt.Errorf("no property named; name at least one, such as NRestarts"))
		return nil, res, e
	}
	args := []string{"show"}
	if unit != "" {
		args = append(args, unit)
	}
	for _, p := range props {
		if err := ValidProperty(p); err != nil {
			res, e := refused(op, err)
			return nil, res, e
		}
		args = append(args, "-p", p)
	}
	core := c.mgr
	if o.System {
		core = c.sys
	}
	out, res, err := core.Answer(ctx, op, clientcore.Cmd{Args: args})
	if err != nil {
		return nil, res, err
	}
	m := make(map[string]string, len(props))
	for _, line := range strings.Split(string(out), "\n") {
		if k, v, ok := strings.Cut(strings.TrimRight(line, "\r"), "="); ok && k != "" {
			m[k] = v
		}
	}
	if len(m) == 0 {
		return nil, res, answerless(op, nil, "systemctl show printed no property",
			"check the unit name and that the manager is reachable")
	}
	return m, res, nil
}

// LoadState is the unit's LoadState ("loaded", "not-found", "masked" and so on), a Show
// of that one property. An empty word is runner.ErrUnanswered.
func (c *Client) LoadState(ctx context.Context, unit string) (string, runner.Result, error) {
	const op = "systemctl show"
	if err := ValidUnit(unit); err != nil {
		res, e := refused(op, err)
		return "", res, e
	}
	m, res, err := c.Show(ctx, unit, ShowOptions{}, "LoadState")
	if err != nil {
		return "", res, err
	}
	if m["LoadState"] == "" {
		return "", res, answerless(op, nil, "systemctl show printed an empty LoadState",
			"check the unit name and that the manager is reachable")
	}
	return m["LoadState"], res, nil
}

// NRestarts is how many times systemd has restarted unit, which on podman is the restart
// count because systemd restarts the container. LoadState and NRestarts come in one
// call, and the answer is runner.ErrUnanswered when the unit is not loaded or the count is
// empty, negative or not a number, so a caller can fall back to the engine's count
// whatever systemd prints for a unit it does not have.
func (c *Client) NRestarts(ctx context.Context, unit string) (int, runner.Result, error) {
	const (
		op   = "systemctl show"
		hint = "check the unit name and that the unit is loaded"
	)
	if err := ValidUnit(unit); err != nil {
		res, e := refused(op, err)
		return 0, res, e
	}
	m, res, err := c.Show(ctx, unit, ShowOptions{}, "LoadState", "NRestarts")
	if err != nil {
		return 0, res, err
	}
	if m["LoadState"] != "loaded" {
		return 0, res, answerless(op, nil, fmt.Sprintf("the unit is not loaded (LoadState=%q)", m["LoadState"]), hint)
	}
	n, perr := ParseNRestarts(m["NRestarts"])
	if perr != nil {
		return 0, res, answerless(op, nil, fmt.Sprintf("NRestarts is %q, not a restart count", m["NRestarts"]), hint)
	}
	return n, res, nil
}
