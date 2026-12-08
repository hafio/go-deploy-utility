package podman

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/hafio/go-deploy-utility/containerart/workload"
	"github.com/hafio/go-deploy-utility/internal/clientcore"
	"github.com/hafio/go-deploy-utility/runner"
)

// Labels are a secret's labels as podman reads them back. The pure compare against an
// identity is Owned.
type Labels map[string]string

// Owned reports whether the secret with labels l was deployed by id: the product label
// equals id.Tool and the instance label equals id.Instance (gdu 16). An identity with an
// empty Tool or Instance, and a nil l, own nothing, so a secret made by hand or by
// another tool is never owned.
func Owned(l Labels, id workload.Identity) bool {
	return id.Tool != "" && id.Instance != "" &&
		l["services.solace.com/product"] == id.Tool && l["deploy.solace.com/instance"] == id.Instance
}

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

// SecretLabels reads the labels of every secret in the store: `secret ls --format
// {{.Name}}` (ls cannot filter on a label), then one `secret inspect` of all the names.
// No secrets is an empty map and no inspect runs. A listed name that fails
// workload.CheckSecretName is left out (it is never put back on argv) and makes the
// answer runner.ErrPartial; so do fewer rows than names (a secret vanished between the two
// commands). The answer decides from the rows printed, so the map holds every row read
// even when the error is ErrPartial. No row at all from a failed inspect is a plain
// failure keeping the code and the stderr; a row for every name is the answer whatever
// the exit code, which the Result keeps. A secret with no labels has an empty Labels.
// The Result is the last command that ran.
func (c *Client) SecretLabels(ctx context.Context) (map[string]Labels, runner.Result, error) {
	const (
		op     = "podman secret inspect"
		lsOp   = "podman secret ls"
		format = "{{.Spec.Name}} {{json .Spec.Labels}}"
	)
	out, res, err := c.core.Answer(ctx, lsOp, clientcore.Cmd{Args: []string{"secret", "ls", "--format", "{{.Name}}"}})
	if err != nil {
		return nil, res, err
	}
	var names []string
	dropped := 0
	for _, line := range strings.Split(string(out), "\n") {
		switch name := strings.TrimSpace(line); {
		case name == "":
		case workload.CheckSecretName(workload.SinkQuadlet, name) != nil:
			dropped++
		default:
			names = append(names, name)
		}
	}
	got := map[string]Labels{}
	if len(names) > 0 {
		var ierr error
		out, res, ierr = c.core.Answer(ctx, op, clientcore.Cmd{
			Args:    append([]string{"secret", "inspect", "--format", format}, names...),
			AnyExit: true})
		for _, line := range strings.Split(string(out), "\n") {
			name, js, ok := strings.Cut(strings.TrimSpace(line), " ")
			var l Labels
			if !ok || !slices.Contains(names, name) || json.Unmarshal([]byte(js), &l) != nil {
				continue
			}
			if l == nil {
				l = Labels{}
			}
			got[name] = l
		}
		switch {
		case len(got) == 0 && ierr != nil:
			return nil, res, ierr
		case len(got) == 0:
			return nil, res, unanswered(op, nil, "podman printed no label row for the secrets it listed",
				"check that the secret store is readable")
		case len(got) < len(names):
			return got, res, partial(op, ierr, fmt.Sprintf("read %d of %d listed secrets; the rest vanished or could not be "+
				"read between the two commands", len(got), len(names)))
		}
	}
	if dropped > 0 {
		return got, res, partial(lsOp, nil, fmt.Sprintf("%d listed secret names are not valid store names and were left "+
			"out (the names are not shown)", dropped))
	}
	return got, res, nil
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
