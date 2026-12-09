package containercli

import (
	"context"
	"errors"
	"strings"

	"github.com/hafio/go-deploy-utility/charset"
	"github.com/hafio/go-deploy-utility/containercli/inspect"
	"github.com/hafio/go-deploy-utility/internal/clientcore"
	"github.com/hafio/go-deploy-utility/runner"
)

// Inspect is `container inspect <names...>`: each name is a container name, not an ID,
// and is held to ValidName before anything runs. No name is runner.ErrNotStarted. The
// verdict comes from the printed array, whatever the exit code (which the Result keeps),
// because both engines print the containers they found and fail for the ones they did
// not: a name is missing when no decoded container carries it.
//
//   - Every name found: the containers and a nil error.
//   - One name asked and missing, or several asked and none found: runner.ErrNotFound.
//   - Several asked and some missing: the containers found and runner.ErrPartial, whose
//     text lists the missing names.
//   - A non-zero exit whose stdout is not a list is the core's plain failure, so an
//     engine that is down is never read as "not found".
//   - A zero exit with an answer that is not a list is runner.ErrUnanswered.
func (c *Client) Inspect(ctx context.Context, names ...string) ([]inspect.Container, runner.Result, error) {
	op := c.op("container inspect")
	if len(names) == 0 {
		return nil, notRun(), notStarted(op, errors.New("no container name; name at least one"))
	}
	for _, n := range names {
		if err := checkContainerName(op, n); err != nil {
			return nil, notRun(), err
		}
	}
	out, res, err := c.core.Answer(ctx, op, clientcore.Cmd{
		Args:    append([]string{"container", "inspect"}, names...),
		AnyExit: true})
	cs, derr := inspect.Decode(string(out))
	if derr != nil {
		if err != nil {
			return nil, res, err
		}
		return nil, res, unanswered(op, nil, runner.Printable(derr.Error()),
			"check that the engine is reachable and that its version answers `container inspect` in JSON")
	}
	var missing []string
	for _, n := range names {
		if _, ok := inspect.Find(cs, n); !ok && !containsName(missing, n) {
			missing = append(missing, n)
		}
	}
	if len(missing) == 0 {
		return cs, res, nil
	}
	// Only a container asked for by name is an answer: what the engine printed for an ID
	// is left out, so an ID alone is "not found".
	var found []inspect.Container
	for _, c := range cs {
		if containsName(names, c.Name) {
			found = append(found, c)
		}
	}
	switch {
	case len(found) == 0 && len(missing) == 1:
		return nil, res, ended(op, runner.ErrNotFound, err, "no container is named "+missing[0])
	case len(found) == 0:
		return nil, res, ended(op, runner.ErrNotFound, err, "none of the containers asked about exist: "+
			strings.Join(missing, ", "))
	}
	return found, res, ended(op, runner.ErrPartial, err, "the engine did not report "+strings.Join(missing, ", "))
}

// containsName reports whether s holds name.
func containsName(s []string, name string) bool {
	for _, v := range s {
		if v == name {
			return true
		}
	}
	return false
}

// InspectImage is `image inspect <ref>`, decoded by inspect.DecodeImages. ref may be a
// reference the engine itself reported (a container's inspect gives one a tag or a
// digest may be missing from), so it is held to charset.CheckValue and a leading '-',
// not to the rules of a reference a tool writes; a refusal is runner.ErrNotStarted and
// never shows it. An empty list is runner.ErrNotFound on either exit code; a non-zero
// exit without a list is the plain failure; a zero exit with an answer that is not a
// list is runner.ErrUnanswered.
func (c *Client) InspectImage(ctx context.Context, ref string) (inspect.Image, runner.Result, error) {
	op := c.op("image inspect")
	if err := charset.CheckValue("image reference", ref); err != nil {
		return inspect.Image{}, notRun(), notStarted(op, err)
	}
	if strings.HasPrefix(ref, "-") {
		return inspect.Image{}, notRun(), notStarted(op, errors.New("image reference starts with '-', "+
			"which the engine would read as a flag (the value is not shown)"))
	}
	out, res, err := c.core.Answer(ctx, op, clientcore.Cmd{Args: []string{"image", "inspect", ref}, AnyExit: true})
	is, derr := inspect.DecodeImages(string(out))
	switch {
	case derr != nil && err != nil:
		return inspect.Image{}, res, err
	case derr != nil:
		return inspect.Image{}, res, unanswered(op, nil, runner.Printable(derr.Error()),
			"check that the engine is reachable and that its version answers `image inspect` in JSON")
	case len(is) == 0:
		return inspect.Image{}, res, ended(op, runner.ErrNotFound, err, "the image is not on this host")
	}
	return is[0], res, nil
}
