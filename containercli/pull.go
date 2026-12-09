package containercli

import (
	"context"
	"errors"
	"strings"

	"github.com/hafio/go-deploy-utility/containerart/workload"
	"github.com/hafio/go-deploy-utility/internal/clientcore"
	"github.com/hafio/go-deploy-utility/runner"
)

// Pull applies the pull policy to the image ref and runs `<engine> pull <ref>` when the
// policy asks for it. ref passes workload.ParseImage, so it names a tag or a digest;
// policy passes workload.ValidPullPolicy for the sink of the engine (the compose words on
// Docker, the quadlet words on Podman). A refusal is runner.ErrNotStarted before anything
// runs and never shows the value.
//
//   - always pulls.
//   - Empty, missing and if_not_present (compose's other spelling of missing) inspect the
//     image first (InspectImage) and pull only when it is absent
//     (runner.ErrNotFound). Any other inspect failure is returned and nothing is pulled.
//   - never inspects, pulls nothing, and is runner.ErrNotFound when the image is absent:
//     "the image is not on this host and the policy is never".
//   - newer, daily, weekly and every_<d> run nothing and leave the engine to decide: the
//     Result is the not-run one (ExitCode -1) and the error is nil.
//
// The Result is that of the last command run. A failed pull is read from the stderr kept
// for the error (see classifyPull): runner.ErrNotFound when the registry has no such
// image, runner.ErrUnanswered when it cannot be reached, runner.ErrRefused when it wants a
// login, and otherwise the plain failure. When stderr is a live terminal no text is kept,
// so the failure stays plain. Nothing is retried and no login is ever run; the text names
// the login command for the tool's user to run.
func (c *Client) Pull(ctx context.Context, ref, policy string) (runner.Result, error) {
	op := c.op("pull")
	img, f := workload.ParseImage(ref)
	if f != nil {
		return refused(op, f)
	}
	sink := workload.SinkCompose
	if c.engine == Podman {
		sink = workload.SinkQuadlet
	}
	if f := workload.ValidPullPolicy(sink, policy); f != nil {
		return refused(op, f)
	}
	switch policy {
	case "always":
		return c.pullImage(ctx, op, ref, img)
	case "", "missing", "if_not_present":
		_, res, err := c.InspectImage(ctx, ref)
		if errors.Is(err, runner.ErrNotFound) {
			return c.pullImage(ctx, op, ref, img)
		}
		return res, err
	case "never":
		_, res, err := c.InspectImage(ctx, ref)
		if errors.Is(err, runner.ErrNotFound) {
			e := ended(op, runner.ErrNotFound, nil, "the image is not on this host and the policy is never")
			var ie *runner.Error
			if errors.As(err, &ie) {
				e.Code, e.Stderr = ie.Code, ie.Stderr
			}
			return res, e
		}
		return res, err
	}
	// newer, daily, weekly and every_<d>: the engine decides when to pull.
	return notRun(), nil
}

// pullImage runs the pull and reads its failure.
func (c *Client) pullImage(ctx context.Context, op, ref string, img workload.Image) (runner.Result, error) {
	res, err := c.core.Act(ctx, op, clientcore.Cmd{Args: []string{"pull", ref}})
	e := ranAndFailed(err)
	if e == nil {
		return res, err
	}
	kind, what, hint := classifyPull(c.program, img, e.Stderr)
	if kind == nil {
		return res, err
	}
	return res, failedAs(kind, op, e, what, hint)
}

// classifyPull reads the stderr kept from a failed pull, a pure function over text. The
// first bucket whose wording is in it wins, case ignored:
//
//   - image, runner.ErrNotFound: "manifest unknown", "name unknown", "manifest for ... not found".
//   - unreachable, runner.ErrUnanswered: "no such host", "connection refused", "i/o
//     timeout", "network is unreachable".
//   - login, runner.ErrRefused: "unauthorized", "authentication required", "denied". The
//     text names `<cli> login <registry>` with the registry of img; Docker Hub (no
//     registry) is `docker login`, and a podman short name is told to log in to the
//     registry it resolves to. When the engine said "denied" the text also says that a
//     registry answers so for a repository that does not exist, so both causes are named.
//
// Anything else, and empty text (nothing was kept), is a nil kind: the failure stays plain.
// cli is the engine program, `docker` or `podman`.
func classifyPull(cli string, img workload.Image, stderr string) (kind error, what, hint string) {
	s := strings.ToLower(stderr)
	has := func(words ...string) bool {
		for _, w := range words {
			if strings.Contains(s, w) {
				return true
			}
		}
		return false
	}
	switch {
	case has("manifest unknown", "name unknown") || (has("manifest for ") && has(" not found")):
		return runner.ErrNotFound, "the registry has no such image",
			"check the repository and the tag or digest, then pull again"
	case has("no such host", "connection refused", "i/o timeout", "network is unreachable"):
		return runner.ErrUnanswered, "the registry or the engine could not be reached",
			"check the network, the registry host name and that the engine is running, then pull again"
	case has("unauthorized", "authentication required", "denied"):
		login, note := cli+" login "+img.Registry, ""
		if img.Registry == "" {
			login = cli + " login"
			if cli != string(Docker) {
				login, note = cli+" login <registry>", " (<registry> is the registry the short image name resolves to)"
			}
		}
		hint := "log in with `" + login + "`" + note + " and pull again (no login is run here)"
		if has("denied") {
			hint = "either the registry wants a login or the repository does not exist, since a registry " +
				"answers \"denied\" for a repository it does not have; check the repository name, then " +
				"log in with `" + login + "`" + note + " and pull again (no login is run here)"
		}
		return runner.ErrRefused, "the registry refused the pull", hint
	}
	return nil, "", ""
}
