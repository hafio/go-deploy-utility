package workload

import (
	"errors"
	"strings"
	"testing"
	"time"
)

// allSinks lists the three sinks, for rows that must hold on each.
func allSinks() []Sink { return []Sink{SinkCompose, SinkQuadlet, SinkKubernetes} }

// validSpec is a description that passes on all three sinks: the fields a sink
// cannot express (host name, CPU list, shared memory, ulimits, mounts, network and
// the digest) are left out, and each row of spec_test.go changes one field of it.
// Every call returns fresh slices, so a row may change them freely.
func validSpec() Spec {
	return Spec{
		Identity: Identity{
			Tool:        "solmq-conn-util",
			Instance:    "primary",
			Solution:    "messaging",
			DevelopedBy: "professional-services",
			Version:     "1.2.3",
		},
		Name:     "solace-primary",
		Image:    Image{Registry: "ghcr.io", Repository: "solace/pubsubplus-standard", Tag: "10.26.0"},
		Root:     RootReadOnly,
		Timezone: "Europe/Paris",
		Env:      []EnvVar{{Name: "JAVA_TOOL_OPTIONS", Value: "-Xmx1g -Dkey=value"}},
		Ports:    []Port{{Host: "8080", Container: "8080"}},
		Memory:   "512M",
		Secrets: []Secret{{
			Name: "mq-password", Target: "/run/secrets/mq-password", EnvVar: "MQ_PASSWORD", Key: "password", Volume: "secrets",
		}},
		Configs: []Config{{
			Name: "app-config", Target: "/etc/app/app.yml", EnvVar: "APP_CONFIG", Key: "app.yml", Content: "port: 8080\n",
		}},
		Health: &Health{
			Test:        []string{"curl", "-fs", "http://localhost:5550/health-check/readiness"},
			Interval:    30 * time.Second,
			Timeout:     5 * time.Second,
			StartPeriod: 60 * time.Second,
			Retries:     3,
		},
		Labels: []Label{{Key: "solace-connector/le-mode", Value: "standalone"}},
	}
}

// wantField fails unless f is nil exactly when field is empty, names field when it
// is not, and holds no marker. name labels the row.
func wantField(t *testing.T, name string, f *FieldError, field string) {
	t.Helper()
	if field == "" {
		if f != nil {
			t.Errorf("%s: refused: %v", name, f)
		}
		return
	}
	if f == nil {
		t.Errorf("%s: accepted, want a refusal at %s", name, field)
		return
	}
	if f.Field != field || f.Rule == "" {
		t.Errorf("%s: refused at %q with rule %q, want a refusal at %q", name, f.Field, f.Rule, field)
	}
	if strings.Contains(f.Error(), marker) {
		t.Errorf("%s: the error echoed the marker: %q", name, f.Error())
	}
}

// fieldsOf returns the Field of every *FieldError in err, in order, looking inside
// an errors.Join. It returns nil for a nil error.
func fieldsOf(err error) []string {
	if err == nil {
		return nil
	}
	if j, ok := err.(interface{ Unwrap() []error }); ok {
		var out []string
		for _, e := range j.Unwrap() {
			out = append(out, fieldsOf(e)...)
		}
		return out
	}
	var f *FieldError
	if errors.As(err, &f) {
		return []string{f.Field}
	}
	return []string{"not a FieldError: " + err.Error()}
}
