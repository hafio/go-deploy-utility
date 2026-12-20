package main

import (
	"fmt"

	"github.com/hafio/go-deploy-utility/atomicfile"
	"github.com/hafio/go-deploy-utility/confirm"
)

// render returns the artifact of platform: the compose file, the quadlet unit or the
// Kubernetes stream, as the module renders it after the env file is checked.
func (e *Env) render(platform, version string) ([]byte, error) {
	switch platform {
	case platformDocker:
		art, err := e.composeArtifact(version)
		return art.File, err
	case platformPodman:
		art, err := e.unitArtifact(version)
		return art.Unit.Content, err
	}
	art, err := e.kubeArtifact(version)
	return art.Stream, err
}

// generate renders the artifact and prints it to stdout, or with --output writes it through
// atomicfile. A file that is there is replaced only after a yes: atomicfile checks, the tool
// asks, atomicfile writes. A Kubernetes stream holds the greeting, base64 in a Secret, so the
// file is written 0600; compose and the unit hold no greeting and keep the umask mode.
func (a *app) generate(e *Env, o options) error {
	content, err := e.render(o.platform, a.d.version)
	if err != nil {
		return err
	}
	a.prog.OK("%s artifact rendered", o.platform)
	if o.output == "" {
		_, err := a.d.stdout.Write(content)
		return err
	}
	path, err := resolvePath("--output", o.output, a.d.home)
	if err != nil {
		return err
	}
	exists, err := atomicfile.Check(path)
	if err != nil {
		return err
	}
	if exists {
		yes, err := a.ask.Confirm("overwrite "+path+"? [y/N] ", confirm.Lenient, o.noPrompt,
			"overwriting "+path, "pass --no-prompt")
		if err != nil {
			return err
		}
		if !yes {
			a.prog.Skip("%s not written: the file is left as it was", path)
			return nil
		}
	}
	write := func() error { return atomicfile.Output(path, content) }
	if o.platform == platformKubernetes {
		// The manifest holds the greeting in a Secret, so its file is the owner's alone.
		write = func() error { return atomicfile.Install(path, content, 0o600) }
	}
	if err := write(); err != nil {
		return fmt.Errorf("writing the %s artifact: %w", o.platform, err)
	}
	a.prog.OK("%s written to %s", o.platform, path)
	return nil
}
