package main

import (
	"errors"
	"fmt"

	"github.com/hafio/go-deploy-utility/exitcode"
	"github.com/hafio/go-deploy-utility/kube"
	"github.com/hafio/go-deploy-utility/runner"
)

// kubeClient builds the kubectl client from the tool's one runner.Setup and pins the run to
// one context, so a kubeconfig that changes under the tool cannot move a later command to
// another cluster. A kubeconfig with no current context, as inside a pod, is no error: the
// run goes on unpinned.
func (a *app) kubeClient(art kubeArtifact) (*kube.Client, error) {
	c, err := kube.New(a.setup, art.Client)
	if err != nil {
		return nil, exitcode.AsUsage(err)
	}
	if n := art.Client.Notice(); n != "" {
		a.prog.Info("kubernetes.cli: %s", n)
	}
	pinned, _, err := c.Pin(a.d.ctx)
	switch {
	case errors.Is(err, runner.ErrNoContext):
		a.prog.Info("no current kubeconfig context, so kubectl runs unpinned (in a pod that is its service account)")
		return c, nil
	case err != nil:
		return nil, fmt.Errorf("the kubeconfig context could not be read: %w; set kubernetes.context in the env "+
			"file, or fix the kubeconfig", err)
	}
	a.prog.Info("kubernetes context: %s", pinned.Context())
	return pinned, nil
}

// preflightKube reads, and changes nothing: the API server answers.
func (a *app) preflightKube(c *kube.Client) error {
	a.prog.Step("checking that the cluster answers")
	v, _, err := c.ServerVersion(a.d.ctx)
	if err != nil {
		return err
	}
	a.prog.OK("the cluster answers: server %s", v.Server)
	return nil
}

// deployKube applies the manifest and waits for the Deployment to roll out. The manifest goes
// to kubectl on stdin, never to a file or argv. The wait is a convenience: when the cluster
// refuses it the change is applied all the same, so it is a warning; a rollout that does not
// finish is an error.
func (a *app) deployKube(e *Env) error {
	art, err := e.kubeArtifact(a.d.version)
	if err != nil {
		return err
	}
	a.prog.OK("manifest rendered for deployment/%s", art.Name)
	c, err := a.kubeClient(art)
	if err != nil {
		return err
	}
	if err := a.preflightKube(c); err != nil {
		return err
	}
	a.prog.Step("applying the manifest to namespace %s", art.Namespace)
	if _, err := c.Apply(a.d.ctx, art.Stream); err != nil {
		return fmt.Errorf("deploy kubernetes: %w", err)
	}
	a.prog.Step("waiting for deployment/%s to roll out", art.Name)
	_, err = c.RolloutStatus(a.d.ctx, "deployment", art.Name, art.Namespace, kube.DefaultRolloutTimeout)
	switch {
	case err == nil:
		a.prog.OK("deployment/%s is rolled out", art.Name)
	case errors.Is(err, runner.ErrRefused):
		a.prog.Warn("the wait for deployment/%s to roll out was refused, so it was not watched: the change "+
			"was applied", art.Name)
	default:
		return fmt.Errorf("deployment/%s did not finish rolling out: %w", art.Name, err)
	}
	return nil
}

// removeKube asks, then deletes the objects the manifest names, by kind and name alone: the
// stream a remove sends holds no data of any Secret. The namespace is never deleted.
func (a *app) removeKube(e *Env, o options) error {
	art, err := e.kubeArtifact(a.d.version)
	if err != nil {
		return err
	}
	refs, err := art.Manifest.Refs()
	if err != nil {
		return exitcode.AsUsage(err)
	}
	c, err := a.kubeClient(art)
	if err != nil {
		return err
	}
	yes, err := a.confirmRemove("deployment/"+art.Name+" in "+art.Namespace, " and the Secret that holds its greeting", o)
	if err != nil || !yes {
		return err
	}
	if err := a.preflightKube(c); err != nil {
		return err
	}
	a.prog.Step("deleting the objects of %s", art.Name)
	if _, err := c.Delete(a.d.ctx, refs, kube.DeleteOptions{}); err != nil {
		return fmt.Errorf("remove kubernetes: %w", err)
	}
	a.prog.OK("%s is removed; namespace %s is left as it was", art.Name, art.Namespace)
	return nil
}
