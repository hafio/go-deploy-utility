package envblock

import (
	"strings"

	"github.com/hafio/go-deploy-utility/containerart/workload"
	"github.com/hafio/go-deploy-utility/envref"
)

// Check holds the three parts of the reference to the rules of workload.Image: the registry,
// the repository (key at.name) and the tag. A tag that starts with sha256: is held as a digest.
// at is the key of the image node, such as image. It returns the first refused part.
func (r ImageRef) Check(at string) []Problem {
	_, ps := r.build(at)
	return ps
}

// Workload returns the reference as a workload.Image, or the first problem Check finds.
func (r ImageRef) Workload(at string) (workload.Image, error) {
	img, ps := r.build(at)
	if len(ps) > 0 {
		return workload.Image{}, ps[0]
	}
	return img, nil
}

// build reads the three keys once into the image and the problem found.
func (r ImageRef) build(at string) (workload.Image, []Problem) {
	img := workload.Image{Registry: r.Registry, Repository: r.Name}
	if strings.HasPrefix(r.Tag, "sha256:") {
		img.Digest = r.Tag
	} else {
		img.Tag = r.Tag
	}
	var ps probs
	part, f := img.CheckPart()
	key := at + ".tag"
	switch part {
	case "registry":
		key = at + ".registry"
	case "repository":
		key = at + ".name"
	}
	ps.add(key, f)
	return img, ps.list
}

// Refs returns the two credential pairs of the image node at: the user and the password, each
// with its literal key and its environment-variable key. The caller adds the lookup.
func (i Image) Refs(at string) (user, pass envref.Ref) {
	user = envref.Ref{Field: at + ".user", EnvKey: at + ".userEnv", Literal: i.User, Name: i.UserEnv}
	pass = envref.Ref{Field: at + ".pass", EnvKey: at + ".passEnv", Literal: i.Pass, Name: i.PassEnv}
	return user, pass
}

// Check holds the reference (see ImageRef.Check) and the two credential pairs to their rules:
// a variable name is a bare valid name, and a literal and a name are not both set. A problem
// of a pair is on the key its text starts with, and never shows a literal or a name that is
// not a valid one.
func (i Image) Check(at string) []Problem {
	_, ps := i.build(at)
	return ps
}

// build reads the image node once into the image and every problem found.
func (i Image) build(at string) (workload.Image, []Problem) {
	img, list := i.ImageRef.build(at)
	ps := probs{list: list}
	user, pass := i.Refs(at)
	for _, r := range [2]envref.Ref{user, pass} {
		key := r.EnvKey
		err := r.Check()
		if err != nil && strings.HasPrefix(err.Error(), r.Field+" ") {
			key = r.Field
		}
		ps.err(key, err)
	}
	return img, ps.list
}
