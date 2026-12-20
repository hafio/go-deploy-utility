// Package inspect decodes what docker or podman answers about containers and images
// into the fields solmq-conn-util and solace-util read, smoothing over where the two
// engines differ: docker's leading slash on the name, and the health block that
// older podman spells Healthcheck.
//
// The container's environment is never decoded, because it holds secrets, so no
// report built from a Container can print one.
package inspect

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
)

// Container is one container as the engine reported it.
type Container struct {
	// Name is the container's name, without docker's leading slash.
	Name string

	// Created is when the container was created, as the engine wrote it.
	Created string

	// Image is the image the container was configured with (Config.Image).
	Image string

	// Labels are the container's labels (Config.Labels).
	Labels map[string]string

	State State

	// RestartCount is the engine's own count. On podman, systemd restarts the
	// container, so a tool takes the count from systemd.Client.NRestarts instead.
	RestartCount int

	// NanoCPUs and Memory are the CPU and memory limits (HostConfig), 0 when unset.
	NanoCPUs, Memory int64

	Mounts []Mount

	// Networks are the names of the networks the container is attached to, sorted.
	Networks []string

	// SecretRefs are the secrets podman created the container with, each with its ID,
	// in the order the engine listed them. Docker reports none.
	SecretRefs []Secret
}

// Secret is one secret a container was created with: its name and its ID, which is
// what tells a secret of that name replaced since the container was made.
type Secret struct{ Name, ID string }

// State is the container's run state.
type State struct {
	Status                                 string
	Running, Restarting, Paused, OOMKilled bool
	ExitCode                               int
	StartedAt, FinishedAt, Error           string

	// Health is the healthcheck's verdict, zero when the container has none.
	Health Health
}

// Health is a healthcheck's verdict.
type Health struct {
	Status        string
	FailingStreak int
}

// Mount is one of the container's mounts.
type Mount struct {
	Type, Name, Source, Destination string
	RW                              bool
}

// wire is the shape of one element of the engine's answer. encoding/json matches
// the engine's keys to these field names without regard to case.
type wire struct {
	Name, Created string
	State         struct {
		Status                                 string
		Running, Restarting, Paused, OOMKilled bool
		ExitCode                               int
		StartedAt, FinishedAt, Error           string
		Health, Healthcheck                    *Health
	}
	RestartCount int
	Config       struct {
		Image   string
		Labels  map[string]string
		Secrets []wireSecret
	}
	HostConfig struct {
		NanoCpus, Memory int64
	}
	Mounts          []Mount
	NetworkSettings struct {
		Networks map[string]json.RawMessage
	}
	// Secrets is a fallback for an answer that lists them outside Config. Podman
	// reports them under Config (libpod's InspectContainerConfig).
	Secrets []wireSecret
}

// wireSecret is one secret of the engine's answer.
type wireSecret struct{ Name, ID string }

// Decode reads Containers' answer, a JSON array, in the order the engine returned
// it. An empty answer, one that is not JSON and one that is not an array are errors;
// an empty array is no containers.
func Decode(out string) ([]Container, error) {
	out = strings.TrimSpace(out)
	if out == "" {
		return nil, errors.New("inspect: the engine answered nothing; check that the container names " +
			"exist and that the engine is reachable")
	}
	var ws []wire
	if err := json.Unmarshal([]byte(out), &ws); err != nil {
		return nil, fmt.Errorf("inspect: the engine's answer is not a list of containers: %w", err)
	}
	cs := make([]Container, 0, len(ws))
	for _, w := range ws {
		c := Container{
			Name:         strings.TrimPrefix(w.Name, "/"),
			Created:      w.Created,
			Image:        w.Config.Image,
			Labels:       w.Config.Labels,
			RestartCount: w.RestartCount,
			NanoCPUs:     w.HostConfig.NanoCpus,
			Memory:       w.HostConfig.Memory,
			Mounts:       w.Mounts,
			State: State{
				Status:     w.State.Status,
				Running:    w.State.Running,
				Restarting: w.State.Restarting,
				Paused:     w.State.Paused,
				OOMKilled:  w.State.OOMKilled,
				ExitCode:   w.State.ExitCode,
				StartedAt:  w.State.StartedAt,
				FinishedAt: w.State.FinishedAt,
				Error:      w.State.Error,
				Health:     health(w.State.Health, w.State.Healthcheck),
			},
		}
		for n := range w.NetworkSettings.Networks {
			c.Networks = append(c.Networks, n)
		}
		sort.Strings(c.Networks)
		secrets := w.Config.Secrets
		if len(secrets) == 0 {
			secrets = w.Secrets
		}
		for _, s := range secrets {
			c.SecretRefs = append(c.SecretRefs, Secret{Name: s.Name, ID: s.ID})
		}
		cs = append(cs, c)
	}
	return cs, nil
}

// health is the first of the two spellings that carries a status. An empty Health
// block beside a populated Healthcheck must not read as "no healthcheck".
func health(spellings ...*Health) Health {
	for _, h := range spellings {
		if h != nil && h.Status != "" {
			return *h
		}
	}
	return Health{}
}

// Find picks the container named exactly name out of cs, as Decode reported it (docker's
// leading slash already gone). An empty name matches nothing, and an ID is not a name.
func Find(cs []Container, name string) (Container, bool) {
	if name != "" {
		for _, c := range cs {
			if c.Name == name {
				return c, true
			}
		}
	}
	return Container{}, false
}

// Image is one image as the engine reported it: the fields a tool reads to decide
// whether a container's image command is its own.
type Image struct {
	// RepoDigests are the digests the image is known by, as the engine wrote them
	// (name@sha256:...), empty for an image built or loaded locally.
	RepoDigests []string

	// Entrypoint and Cmd are the image's own (Config.Entrypoint and Config.Cmd), empty
	// when the image sets none.
	Entrypoint, Cmd []string
}

// imageWire is the shape of one element of `image inspect`.
type imageWire struct {
	RepoDigests []string
	Config      struct {
		Entrypoint, Cmd []string
	}
}

// DecodeImages reads `image inspect`'s answer, a JSON array, in the order the engine
// returned it, under Decode's rules: an empty answer, one that is not JSON and one that
// is not an array are errors; an empty array is no images.
func DecodeImages(out string) ([]Image, error) {
	out = strings.TrimSpace(out)
	if out == "" {
		return nil, errors.New("inspect: the engine answered nothing; check that the image exists " +
			"and that the engine is reachable")
	}
	var ws []imageWire
	if err := json.Unmarshal([]byte(out), &ws); err != nil {
		return nil, fmt.Errorf("inspect: the engine's answer is not a list of images: %w", err)
	}
	is := make([]Image, 0, len(ws))
	for _, w := range ws {
		is = append(is, Image{RepoDigests: w.RepoDigests, Entrypoint: w.Config.Entrypoint, Cmd: w.Config.Cmd})
	}
	return is, nil
}
