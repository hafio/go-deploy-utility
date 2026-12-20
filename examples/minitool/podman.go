package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/hafio/go-deploy-utility/atomicfile"
	"github.com/hafio/go-deploy-utility/containerart/quadlet"
	"github.com/hafio/go-deploy-utility/containercli"
	"github.com/hafio/go-deploy-utility/exitcode"
	"github.com/hafio/go-deploy-utility/podman"
	"github.com/hafio/go-deploy-utility/runner"
	"github.com/hafio/go-deploy-utility/systemd"
)

// podmanClients are the clients of a podman run, each built from the tool's one runner.Setup:
// the engine for the preflight and the container check, podman for the version and the
// secret, systemd for the unit. Rootless podman runs the user's manager, rootful the system's.
type podmanClients struct {
	engine  *containercli.Client
	podman  *podman.Client
	systemd *systemd.Client
	dir     string
}

// podmanClients builds the three clients and finds the directory the unit goes to.
func (a *app) podmanClients(art unitArtifact) (podmanClients, error) {
	var c podmanClients
	var err error
	if c.engine, err = containercli.New(a.setup, art.Engine); err != nil {
		return c, exitcode.AsUsage(err)
	}
	if c.podman, err = podman.New(a.setup, art.Podman); err != nil {
		return c, exitcode.AsUsage(err)
	}
	if c.systemd, err = systemd.New(a.setup, systemd.Config{User: !art.Rootful}); err != nil {
		return c, err
	}
	if c.dir, err = podman.QuadletDir(!art.Rootful, a.d.getenv, a.d.home); err != nil {
		return c, err
	}
	if n := art.Podman.Notice(); n != "" {
		a.prog.Info("podman.cli: %s", n)
	}
	return c, nil
}

// preflightPodman reads, and changes nothing: the engine answers, and a unit that writes
// AddHost= is held to podman.Floor. A deploy changes the host, so a version below the floor,
// or one that cannot be read, is a warning and the deploy goes on; `generate` and a file that
// states no extra host never ask.
func (a *app) preflightPodman(ctx context.Context, c podmanClients, art unitArtifact) error {
	a.prog.Step("checking that the podman engine answers")
	if _, err := c.engine.Info(ctx); err != nil {
		return err
	}
	a.prog.OK("the podman engine answers")
	if !art.Hosts {
		return nil
	}
	v, err := c.podman.Version(ctx)
	if err != nil {
		a.prog.Warn("podman's version could not be read, so extraHosts was not held to podman %s: %v", podman.Floor, err)
		return nil
	}
	if err := podman.CheckFloor(v, podman.Floor); err != nil {
		a.prog.Warn("extraHosts needs podman %s: %v", podman.Floor, err)
	}
	return nil
}

// deployPodman writes the unit, has systemd load it, stores the greeting as a podman secret
// and restarts the service, which starts it when it is stopped. The unit goes first and the
// secret before the start, since the unit mounts the secret by name. Nothing is written
// before the preflight has passed.
func (a *app) deployPodman(e *Env) error {
	art, err := e.unitArtifact(a.d.version)
	if err != nil {
		return err
	}
	a.prog.OK("quadlet unit rendered for %s", art.Unit.Service)
	c, err := a.podmanClients(art)
	if err != nil {
		return err
	}
	ctx := a.d.ctx
	if err := a.preflightPodman(ctx, c, art); err != nil {
		return err
	}
	path := filepath.Join(c.dir, art.Unit.Name)
	a.prog.Step("writing %s", path)
	if err := atomicfile.Install(path, art.Unit.Content, quadlet.FileMode); err != nil {
		return fmt.Errorf("writing the quadlet unit: %w", err)
	}
	if _, err := c.systemd.DaemonReload(ctx); err != nil {
		return err
	}
	a.prog.Step("storing the secret %s", art.Secret)
	if _, err := c.podman.CreateSecret(ctx, art.Secret, art.Value, art.Owner); err != nil {
		return err
	}
	a.prog.Step("restarting %s", art.Unit.Service)
	if _, err := c.systemd.Restart(ctx, art.Unit.Service); err != nil {
		return fmt.Errorf("deploy podman: %w", err)
	}
	return a.waitUnit(ctx, c.systemd, art)
}

// waitUnit reads the state of the service after the restart. Reading it is a convenience: a
// state that cannot be read is a warning, since the restart itself succeeded. A service that
// is not running and not starting failed, and the command says where to read why.
func (a *app) waitUnit(ctx context.Context, sd *systemd.Client, art unitArtifact) error {
	state, _, err := sd.State(ctx, art.Unit.Service)
	switch {
	case err != nil:
		a.prog.Warn("the state of %s could not be read, so it was not watched: %v", art.Unit.Service, err)
	case state.Active():
		a.prog.OK("%s is %s", art.Unit.Service, state)
	case state == "activating":
		a.prog.Warn("%s is still activating: check it with systemctl status %s", art.Unit.Service, art.Unit.Service)
	default:
		return fmt.Errorf("%s is %s after the restart: read why with journalctl -u %s", art.Unit.Service, state,
			art.Unit.Service)
	}
	return nil
}

// removePodman asks, stops the service, deletes the unit, has systemd forget it, checks the
// container is gone and then deletes the secret: the secret goes last, and only once nothing
// can still mount it. A remove can be repeated: a unit systemd does not know is not stopped,
// and a secret already gone is no error.
func (a *app) removePodman(e *Env, o options) error {
	art, err := e.unitArtifact(a.d.version)
	if err != nil {
		return err
	}
	c, err := a.podmanClients(art)
	if err != nil {
		return err
	}
	yes, err := a.confirmRemove("podman "+art.Unit.Service, " and the podman secret that holds its greeting", o)
	if err != nil || !yes {
		return err
	}
	ctx := a.d.ctx
	a.prog.Step("checking that the podman engine answers")
	if _, err := c.engine.Info(ctx); err != nil {
		return err
	}
	a.prog.OK("the podman engine answers")
	load, _, err := c.systemd.LoadState(ctx, art.Unit.Service)
	if err != nil {
		return err
	}
	known := load != "not-found"
	if known {
		a.prog.Step("stopping %s", art.Unit.Service)
		if _, err := c.systemd.Stop(ctx, art.Unit.Service); err != nil {
			return fmt.Errorf("remove podman: %w", err)
		}
	} else {
		a.prog.Info("%s is not loaded: nothing to stop", art.Unit.Service)
	}
	path := filepath.Join(c.dir, art.Unit.Name)
	rerr := os.Remove(path)
	if rerr != nil && !errors.Is(rerr, fs.ErrNotExist) {
		return fmt.Errorf("removing the quadlet unit %s: %w", path, rerr)
	}
	if known || rerr == nil {
		if _, err := c.systemd.DaemonReload(ctx); err != nil {
			return err
		}
	}
	if err := a.containerGone(ctx, c.engine, art.Name); err != nil {
		return err
	}
	a.prog.Step("removing the secret %s", art.Secret)
	if _, err := c.podman.RemoveSecrets(ctx, art.Secret); err != nil {
		return err
	}
	a.prog.OK("%s is removed", art.Unit.Service)
	return nil
}

// containerGone asks the engine whether the container is gone after the unit is: nil when it
// is, and an error that says what to do when it is still there or the engine cannot say.
func (a *app) containerGone(ctx context.Context, c *containercli.Client, name string) error {
	_, _, err := c.With(nil, nil).Inspect(ctx, name)
	switch {
	case err == nil:
		return fmt.Errorf("container %s is still there after the remove: remove it with the engine "+
			"(podman rm -f %s), then run remove again", name, name)
	case errors.Is(err, runner.ErrNotFound):
		return nil
	}
	return fmt.Errorf("could not check that container %s is gone: %w", name, err)
}
