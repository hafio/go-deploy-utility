package podman

import (
	"context"
	"strings"
	"sync"

	"github.com/hafio/go-deploy-utility/internal/clientcore"
)

// versionCache is what a Client and every copy With makes share: the client version,
// read once. The Once makes the first caller read it and any other, on any goroutine, wait
// for that read and then see it. It is state per client, not a global.
type versionCache struct {
	once    sync.Once
	version string
	err     error
}

// read asks podman for its client version on the first use and never again for this
// Client, whatever the answer was: a failed read stays failed, and is not repeated.
func (c *Client) read(ctx context.Context) (string, error) {
	c.ver.once.Do(func() {
		out, _, err := c.core.Answer(ctx, "podman version", clientcore.Cmd{
			Args: []string{"version", "--format", "{{.Client.Version}}"}})
		c.ver.version, c.ver.err = strings.TrimSpace(string(out)), err
	})
	return c.ver.version, c.ver.err
}

// Version returns the client version as podman prints it, trimmed of surrounding space
// (for example 5.8.2), for CheckFloor. It is read on the first use of the Client and shared
// with every copy With makes and with the 4.7 question of the secrets, so one `podman
// version` call answers all of them. A failed read (a failure, a podman that never
// started, a cancel, no answer under Echo) is returned on every call and never repeated.
func (c *Client) Version(ctx context.Context) (string, error) {
	return c.read(ctx)
}

// supportsReplace reports whether podman is 4.7 or newer (`secret create --replace` and
// `secret inspect --showsecret` exist). Any error counts as below 4.7, so a failed read
// degrades to remove-then-create and is not reported here: an unanswered read (under Echo),
// a failure, a podman that never started and a cancel are all alike. Version reports it.
func (c *Client) supportsReplace(ctx context.Context) bool {
	version, err := c.read(ctx)
	return err == nil && supportsReplace(version)
}
