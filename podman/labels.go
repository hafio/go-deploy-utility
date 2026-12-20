package podman

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/hafio/go-deploy-utility/internal/clientcore"
	"github.com/hafio/go-deploy-utility/runner"
)

// secretNotFound is the stderr podman prints for a secret that is not in the store.
const secretNotFound = "no such secret"

// notFoundRule is the Rule that reads podman's "no such secret" as runner.ErrNotFound.
func notFoundRule() clientcore.Rule {
	return clientcore.Rule{Kind: runner.ErrNotFound, Match: func(code int, stderr string) bool {
		return code > 0 && strings.Contains(strings.ToLower(stderr), secretNotFound)
	}}
}

// partial is the error of a read that returned some of what it was asked for: kind
// runner.ErrPartial with msg as the cause, keeping the code and the stderr of the
// failure e that ended the read (nil when the command exited 0).
func partial(op string, e error, msg string) *runner.Error {
	p := &runner.Error{Op: op, Kind: runner.ErrPartial, Err: errors.New(msg)}
	var re *runner.Error
	if errors.As(e, &re) {
		p.Code, p.Stderr = re.Code, re.Stderr
		p.Err = fmt.Errorf("%s: %w", msg, re.Err)
	}
	return p
}

// SecretIDs reads the ID of each named secret in one `secret inspect`, as a map from name
// to ID. Each name is held to workload.CheckSecretName before anything runs. Every name
// found is the map and a nil error, whatever the exit code, which the Result keeps. Some
// missing is runner.ErrPartial with the ones found,
// the message naming the missing. None found with a non-zero exit is runner.ErrNotFound
// when podman said "no such secret", otherwise a plain failure; none found with a zero
// exit is runner.ErrUnanswered. A caller counts any error as a changed secret. With no
// names nothing runs: an empty map, the not-run Result and a nil error.
func (c *Client) SecretIDs(ctx context.Context, names ...string) (map[string]string, runner.Result, error) {
	const op = "podman secret inspect"
	for _, n := range names {
		if err := checkName(op, n); err != nil {
			return nil, notRun(), err
		}
	}
	if len(names) == 0 {
		return map[string]string{}, notRun(), nil
	}
	out, res, err := c.core.Answer(ctx, op, clientcore.Cmd{
		Args:    append([]string{"secret", "inspect", "--format", "{{.Spec.Name}} {{.ID}}"}, names...),
		Rules:   []clientcore.Rule{notFoundRule()},
		AnyExit: true})
	got := map[string]string{}
	for _, line := range strings.Split(string(out), "\n") {
		name, id, ok := strings.Cut(strings.TrimSpace(line), " ")
		if ok && id != "" && slices.Contains(names, name) {
			got[name] = id
		}
	}
	var missing []string
	for _, n := range names {
		if _, ok := got[n]; !ok && !slices.Contains(missing, n) {
			missing = append(missing, n)
		}
	}
	switch {
	case len(missing) == 0:
		return got, res, nil
	case len(got) == 0 && err != nil:
		return nil, res, err
	case len(got) == 0:
		return nil, res, unanswered(op, nil, "podman printed no ID for the secrets asked about",
			"check that the secret store is readable")
	}
	return got, res, partial(op, err, "no ID was read for "+strings.Join(missing, ", "))
}
