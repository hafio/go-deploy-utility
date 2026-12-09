package containercli

import (
	"context"
	"strings"

	"github.com/hafio/go-deploy-utility/internal/clientcore"
	"github.com/hafio/go-deploy-utility/runner"
)

// endpointFormat is the template that reads a docker context's engine endpoint.
const endpointFormat = "{{.Endpoints.docker.Host}}"

// Endpoint is the address the engine is reached at. On Docker it is `context inspect
// [<Context>] --format {{.Endpoints.docker.Host}}` (without a Context, the current one),
// trimmed; an empty answer is runner.ErrUnanswered, and any other failure the core's.
// On Podman nothing runs and the answer is empty with a nil error and the not-run
// Result, since podman is local only. Remote tells a local address from another host's.
func (c *Client) Endpoint(ctx context.Context) (string, runner.Result, error) {
	if c.engine != Docker {
		return "", notRun(), nil
	}
	op := c.op("context inspect")
	args := []string{"context", "inspect"}
	if c.dockerContext != "" {
		args = append(args, c.dockerContext)
	}
	out, res, err := c.core.Answer(ctx, op, clientcore.Cmd{Args: append(args, "--format", endpointFormat)})
	if err != nil {
		return "", res, err
	}
	endpoint := strings.TrimSpace(string(out))
	if endpoint == "" {
		return "", res, unanswered(op, nil, "docker printed no endpoint for the context",
			"check `docker context ls`")
	}
	return endpoint, res, nil
}

// Remote reports whether endpoint is another host's engine: it is non-empty and starts
// with neither unix:// nor npipe://. A tool that bind-mounts a path from the machine it
// runs on refuses to when it is true, since the engine would read the path on the other
// host.
func Remote(endpoint string) bool {
	return endpoint != "" && !strings.HasPrefix(endpoint, "unix://") && !strings.HasPrefix(endpoint, "npipe://")
}
