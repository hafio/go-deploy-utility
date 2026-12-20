package podman

import (
	"context"
	"strings"

	"github.com/hafio/go-deploy-utility/internal/clientcore"
	"github.com/hafio/go-deploy-utility/runner"
)

// IDMaps are the invoking user's id mappings as podman prints them: space-separated
// containerID:size pairs, trailing space included ("0:1 1:65536 "). A half is empty when
// podman reports none, which is what rootful podman does.
type IDMaps struct {
	UID, GID string
}

// IDMap asks podman for the invoking user's uid map and gid map in one `podman info`
// call, the two templates of the idMap builder joined by '|' (the map text is digits,
// ':' and spaces, so no newline goes on argv), and splits the answer at that one '|'.
// An empty half is an answer. This is what podman will actually map, whichever backend
// granted the ranges, and rootless.CheckIDMaps reads it; ask only when deploying rootless.
//
// A read that ran and failed, and output without exactly one '|', are
// runner.ErrUnanswered keeping the exit code, the stderr and the cause; a podman that
// never started stays runner.ErrNotStarted and a cancel passes through.
func (c *Client) IDMap(ctx context.Context) (IDMaps, runner.Result, error) {
	const (
		op   = "podman info"
		hint = "check that podman runs for this user and that its ranges are granted (see the subuid and subgid setup)"
	)
	template := func(gid bool) string {
		argv := idMap([]string{"podman"}, gid).Argv
		return argv[len(argv)-1]
	}
	out, res, err := c.core.Answer(ctx, op, clientcore.Cmd{
		Args: []string{"info", "--format", template(false) + "|" + template(true)}})
	if err != nil {
		return IDMaps{}, res, answerless(op, err, "podman could not read the user's id mappings", hint)
	}
	uid, gid, ok := strings.Cut(strings.TrimSuffix(string(out), "\n"), "|")
	if !ok || strings.Contains(gid, "|") {
		return IDMaps{}, res, answerless(op, nil, "podman info did not print the uid map and the gid map "+
			"as one line with a single '|' between them", hint)
	}
	return IDMaps{UID: uid, GID: gid}, res, nil
}
