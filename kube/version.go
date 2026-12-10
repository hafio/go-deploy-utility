package kube

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/hafio/go-deploy-utility/runner"
)

// Versions are the versions kubectl (or oc) reports: its own and the API server's, as
// the gitVersion strings it prints.
type Versions struct {
	Client, Server string
}

// versionJSON is the part of `version -o json` that is read; every other field (oc adds
// some) is ignored.
type versionJSON struct {
	ClientVersion versionInfo `json:"clientVersion"`
	ServerVersion versionInfo `json:"serverVersion"`
}

// versionInfo is the gitVersion of one side.
type versionInfo struct {
	GitVersion string `json:"gitVersion"`
}

// ServerVersion reads the versions of the client and the API server: `version -o json`.
// kubectl prints its own version and exits 1 when the server is away, so a command that
// ran and failed is runner.ErrUnanswered, keeping the code and stderr: "the API server did
// not answer (<the command> failed): <cause>; check the kubeconfig and the context". A
// refused read (runner.ErrRefused), a command that never started and a cancelled one keep
// the core's error. Exit 0 with an answer that is not JSON, or that has no
// serverVersion.gitVersion, is runner.ErrUnanswered too.
func (c *Client) ServerVersion(ctx context.Context) (Versions, runner.Result, error) {
	op := c.op("version")
	out, res, err := c.core.Answer(ctx, op, command([]string{"version", "-o", "json"}, nil))
	if err != nil {
		var e *runner.Error
		if errors.As(err, &e) && e.Kind == nil && !errors.Is(err, context.Canceled) &&
			!errors.Is(err, context.DeadlineExceeded) {
			return Versions{}, res, &runner.Error{Op: op, Kind: runner.ErrUnanswered, Code: e.Code, Stderr: e.Stderr,
				Err: fmt.Errorf("the API server did not answer (%s failed): %w; check the kubeconfig and the context",
					strings.Join(res.Argv, " "), e.Err)}
		}
		return Versions{}, res, err
	}
	var v versionJSON
	if json.Unmarshal(out, &v) != nil {
		return Versions{}, res, &runner.Error{Op: op, Kind: runner.ErrUnanswered,
			Err: errors.New("the answer is not JSON")}
	}
	if v.ServerVersion.GitVersion == "" {
		return Versions{}, res, &runner.Error{Op: op, Kind: runner.ErrUnanswered,
			Err: errors.New("the answer has no serverVersion.gitVersion, so the API server's version is unknown")}
	}
	return Versions{Client: v.ClientVersion.GitVersion, Server: v.ServerVersion.GitVersion}, res, nil
}
