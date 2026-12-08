package podman

import (
	"context"
	"sync"

	"github.com/hafio/go-deploy-utility/internal/clientcore"
)

// versionCache is what a Client and every copy With makes share: whether podman is 4.7
// or newer, read once. The Once makes the first caller read it and any other, on any
// goroutine, wait for that read and then see it. It is state per client, not a global.
type versionCache struct {
	once    sync.Once
	replace bool
}

// supportsReplace reports whether podman is 4.7 or newer (`secret create --replace` and
// `secret inspect --showsecret` exist), reading the version on the first use and never
// again for this Client. Any error counts as below 4.7 and stays cached, so a failed read
// degrades to remove-then-create and is not reported: an unanswered read (under Echo), a
// failure, a podman that never started and a cancel are all alike here.
func (c *Client) supportsReplace(ctx context.Context) bool {
	c.ver.once.Do(func() {
		out, _, err := c.core.Answer(ctx, "podman version", clientcore.Cmd{
			Args: []string{"version", "--format", "{{.Client.Version}}"}})
		c.ver.replace = err == nil && SupportsReplace(string(out))
	})
	return c.ver.replace
}
