package containercli

import (
	"context"
	"errors"
	"strings"

	"github.com/hafio/go-deploy-utility/internal/clientcore"
	"github.com/hafio/go-deploy-utility/runner"
)

// ListOptions are the extras of List. There is no label field: List finds containers by
// name, never through a label. Find is the read-only carve-out for --all.
type ListOptions struct {
	// RunningOnly leaves out containers that are not running.
	RunningOnly bool
}

// List lists the containers the engine knows about, stopped ones included unless
// o.RunningOnly is set, as rows in listing order: the argv is the one the List builder
// shows and the answer is read by parseList. Match a name in Go (FindRow, HasName), since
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
	return parseList(string(out)), res, nil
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

// Find is what a find for --all matches on: a label, a part of a name, and the image's own
// name. A row that matches any key is kept. At least one key must be set.
type Find struct {
	// Label is a label key or key=value, matched by the engine's label filter. The key is
	// letters, digits, '_', '.', '-' and '/', starting with a letter or digit; a value is
	// one word that passes charset.CheckValue.
	Label string

	// NameContains matches a container whose name holds it (strings.Contains, in Go).
	NameContains string

	// ImageNames match a container when ImageName of its image equals one of them.
	ImageNames []string

	// RunningOnly leaves out containers that are not running.
	RunningOnly bool
}

// Find returns the containers that match any key of f, read-only, as rows without repeats:
// first the rows of one `ps -a` listing (List's) that match NameContains or ImageNames, in
// listing order, then, when f.Label is set, the rows of a second listing with the engine's
// `--filter label=<Label>` that are not already there. A listing that gives no name key
// to match is skipped. A Find with no key set, and a Label that is no key or key=value,
// are refused before anything runs (runner.ErrNotStarted, the value never shown). A
// listing that ran and failed is runner.ErrUnanswered, as in List; the Result is the last
// listing's.
func (c *Client) Find(ctx context.Context, f Find) ([]Row, runner.Result, error) {
	op := c.op("ps")
	images := make([]string, 0, len(f.ImageNames))
	for _, n := range f.ImageNames {
		if n != "" {
			images = append(images, n)
		}
	}
	if f.Label == "" && f.NameContains == "" && len(images) == 0 {
		return nil, notRun(), notStarted(op, errors.New("a find needs a key: set a label, a part of a name "+
			"or an image name"))
	}
	if f.Label != "" {
		if err := clientcore.CheckLabel(f.Label); err != nil {
			return nil, notRun(), notStarted(op, err)
		}
	}
	var (
		rows []Row
		res  runner.Result
	)
	seen := map[string]bool{}
	hint := "check that the engine is reachable (" + c.program + " info says why not)"
	if f.NameContains != "" || len(images) > 0 {
		all, r, err := c.listing(ctx, op, listArgs(f.RunningOnly), hint)
		if err != nil {
			return nil, r, err
		}
		res = r
		for _, row := range all {
			if findMatches(row, f.NameContains, images) && !seen[row.Name] {
				seen[row.Name] = true
				rows = append(rows, row)
			}
		}
	}
	if f.Label != "" {
		args := listArgs(f.RunningOnly)
		args = append(args[:len(args)-2:len(args)-2], "--filter", "label="+f.Label, args[len(args)-2], args[len(args)-1])
		labelled, r, err := c.listing(ctx, op, args, hint)
		if err != nil {
			return nil, r, err
		}
		res = r
		for _, row := range labelled {
			if !seen[row.Name] {
				seen[row.Name] = true
				rows = append(rows, row)
			}
		}
	}
	return rows, res, nil
}

// listing runs one ps listing and reads it, with List's failure.
func (c *Client) listing(ctx context.Context, op string, args []string, hint string) ([]Row, runner.Result, error) {
	out, res, err := c.core.Answer(ctx, op, clientcore.Cmd{Args: args})
	if err != nil {
		return nil, res, answerless(op, err, "the container listing failed", hint)
	}
	return parseList(string(out)), res, nil
}

// findMatches reports whether row matches the name part or any image name.
func findMatches(row Row, nameContains string, images []string) bool {
	if nameContains != "" && strings.Contains(row.Name, nameContains) {
		return true
	}
	if len(images) > 0 {
		n := ImageName(row.Image)
		for _, i := range images {
			if n == i {
				return true
			}
		}
	}
	return false
}

// ImageName is the name of an image reference with its registry, path, tag and digest
// removed: the last path element before any '@' digest and any ':' tag, so
// "docker.io/solace/solace-pubsub-standard:10.8@sha256:ab" is "solace-pubsub-standard" and
// "localhost:5000/x" is "x" (a registry port is not a tag).
func ImageName(ref string) string { return clientcore.ImageName(ref) }
