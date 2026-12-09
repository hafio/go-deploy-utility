package containercli

import (
	"context"

	"github.com/hafio/go-deploy-utility/internal/clientcore"
	"github.com/hafio/go-deploy-utility/runner"
)

// ListOptions are the extras of List. There is no label field: containers are found by
// name, never through a label.
type ListOptions struct {
	// RunningOnly leaves out containers that are not running.
	RunningOnly bool
}

// List lists the containers the engine knows about, stopped ones included unless
// o.RunningOnly is set, as rows in listing order: the argv is the one the List builder
// shows and the answer is read by ParseList. Match a name in Go (FindRow, HasName), since
// the engines' name filter is an unanchored expression. A listing that ran and failed
// is runner.ErrUnanswered, keeping the exit code and the stderr; no container is an
// empty list and a nil error.
func (c *Client) List(ctx context.Context, o ListOptions) ([]Row, runner.Result, error) {
	op := c.op("ps")
	out, res, err := c.core.Answer(ctx, op, clientcore.Cmd{Args: listArgs(o.RunningOnly)})
	if err != nil {
		return nil, res, answerless(op, err, "the container listing failed",
			"check that the engine is reachable ("+c.program+" info says why not)")
	}
	return ParseList(string(out)), res, nil
}

// SafeNames splits rows into the names that pass ValidName, in listing order, and the
// rows that do not. A name the engine reported that fails ValidName is not put back on
// an argv.
func SafeNames(rows []Row) (names []string, unsafe []Row) {
	for _, r := range rows {
		if ValidName(r.Name) {
			names = append(names, r.Name)
		} else {
			unsafe = append(unsafe, r)
		}
	}
	return names, unsafe
}

// FindRow is the row named exactly name, as HasName matches: a sibling such as
// solace-edge is not solace, and an empty name matches nothing.
func FindRow(rows []Row, name string) (Row, bool) {
	if name != "" {
		for _, r := range rows {
			if r.Name == name {
				return r, true
			}
		}
	}
	return Row{}, false
}
