package systemd

import (
	"context"
	"fmt"
	"strconv"

	"github.com/hafio/go-deploy-utility/internal/clientcore"
	"github.com/hafio/go-deploy-utility/runner"
)

// lingerHint is what both tools tell an operator whose linger read got no answer.
const lingerHint = "rootless quadlet units need logind, so run on a systemd host, in the user's own login session"

// Linger asks logind whether uid lingers (`loginctl show-user <uid> --property=Linger`)
// and returns the word it printed after Linger=: "yes", "no", or whatever else logind
// said, for the tool to judge. A negative uid is refused before anything runs. A read
// that ran and failed, and an empty answer, are runner.ErrUnanswered keeping the exit
// code, the stderr and the cause, with the logind hint; a loginctl that is missing stays
// runner.ErrNotStarted.
func (c *Client) Linger(ctx context.Context, uid int) (string, runner.Result, error) {
	const op = "loginctl show-user"
	if uid < 0 {
		res, e := refused(op, fmt.Errorf("uid %d is negative; give the account's numeric uid", uid))
		return "", res, e
	}
	out, res, err := c.login.Answer(ctx, op, clientcore.Cmd{
		Args: []string{"show-user", strconv.Itoa(uid), "--property=Linger"}})
	if err != nil {
		return "", res, answerless(op, err, "loginctl could not read the linger state", lingerHint)
	}
	if state := ParseLinger(string(out)); state != "" {
		return state, res, nil
	}
	return "", res, answerless(op, nil, "loginctl printed no linger state", lingerHint)
}

// EnableLinger turns linger on for the account running it, naming no user: naming one is
// the form that needs an administrator, while a user's own account is normally allowed to
// enable its own. A refusal (polkit) is a plain failure with the cause and the stderr
// kept; the tool warns and prints the administrator's form.
func (c *Client) EnableLinger(ctx context.Context) (runner.Result, error) {
	return c.login.Act(ctx, "loginctl enable-linger", clientcore.Cmd{Args: []string{"enable-linger"}})
}
