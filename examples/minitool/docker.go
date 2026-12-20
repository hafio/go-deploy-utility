package main

import (
	"fmt"

	"github.com/hafio/go-deploy-utility/containerart/compose"
	"github.com/hafio/go-deploy-utility/containercli"
	"github.com/hafio/go-deploy-utility/exitcode"
)

// docker builds the engine client from the tool's one runner.Setup. A refusal of the
// configuration came from the env file, so it is a usage error.
func (a *app) docker(cfg containercli.Config) (*containercli.Client, error) {
	c, err := containercli.New(a.setup, cfg)
	if err != nil {
		return nil, exitcode.AsUsage(err)
	}
	if n := cfg.Notice(); n != "" {
		a.prog.Info("docker.cli: %s", n)
	}
	return c, nil
}

// deployDocker renders, builds the client, checks that the engine answers and runs
// `compose up`. The greeting reaches compose in the environment of the child alone; the file
// on stdin names the variable and never holds the text. compose up -d returns when the
// container is created, so there is nothing to wait for.
func (a *app) deployDocker(e *Env, dir string) error {
	art, err := e.composeArtifact(a.d.version)
	if err != nil {
		return err
	}
	a.prog.OK("compose file rendered for %s", art.Service)
	c, err := a.docker(art.Client)
	if err != nil {
		return err
	}
	a.prog.Step("checking that the docker engine answers")
	if _, err := c.Info(a.d.ctx); err != nil {
		return err
	}
	a.prog.OK("the docker engine answers")
	a.prog.Step("compose up %s", art.Project)
	if _, err := c.ComposeUp(a.d.ctx, containercli.ComposeOptions{File: art.File, Project: art.Project, Dir: dir,
		Env: art.Env}); err != nil {
		return fmt.Errorf("deploy docker: %w", err)
	}
	a.prog.OK("%s is deployed", art.Service)
	return nil
}

// removeDocker asks, checks the engine and runs `compose down` with the smallest file the
// module writes for it: the project and the service name. The network and the container go
// with the project; the greeting never reached the engine as a stored object, so there is
// no secret to remove.
func (a *app) removeDocker(e *Env, dir string, o options) error {
	art, err := e.composeArtifact(a.d.version)
	if err != nil {
		return err
	}
	c, err := a.docker(art.Client)
	if err != nil {
		return err
	}
	yes, err := a.confirmRemove("docker "+art.Service, "", o)
	if err != nil || !yes {
		return err
	}
	a.prog.Step("checking that the docker engine answers")
	if _, err := c.Info(a.d.ctx); err != nil {
		return err
	}
	a.prog.OK("the docker engine answers")
	down, err := compose.Teardown(art.Project, art.Service)
	if err != nil {
		return err
	}
	a.prog.Step("compose down %s", art.Project)
	if _, err := c.ComposeDown(a.d.ctx, containercli.ComposeOptions{File: down, Project: art.Project,
		Dir: dir}); err != nil {
		return fmt.Errorf("remove docker: %w", err)
	}
	a.prog.OK("%s is removed", art.Service)
	return nil
}
