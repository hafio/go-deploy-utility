package envblock

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/containerart/workload"
	"github.com/hafio/go-deploy-utility/internal/clientcore"
)

// TestProblemTextAndUnwrap: a problem reads as its error, and errors.As finds the FieldError
// behind it, with the key as its field and the value only where the check showed one.
func TestProblemTextAndUnwrap(t *testing.T) {
	var ps probs
	ps.rule("docker.name", "is empty")
	ps.value("kubernetes.replicas", "0", "must be 1 or more")
	for i, want := range []string{"docker.name: is empty", `kubernetes.replicas "0": must be 1 or more`} {
		p := ps.list[i]
		if p.Error() != want {
			t.Errorf("Error() = %q, want %q", p.Error(), want)
		}
		var fe *workload.FieldError
		if !errors.As(p, &fe) || fe.Field != p.Key {
			t.Errorf("errors.As(%v) = %v, want a FieldError named %q", p, fe, p.Key)
		}
		if errors.Unwrap(p) != p.Err {
			t.Errorf("Unwrap() = %v, want Err", errors.Unwrap(p))
		}
	}
}

// TestProbsRenameAndSkipNil: add renames the check's field to the key and keeps a value the check
// showed; add, err and when record nothing for a nil result or an empty value.
func TestProbsRenameAndSkipNil(t *testing.T) {
	var ps probs
	ps.add("a.b", nil)
	ps.err("a.c", nil)
	ps.when("a.d", "", func(string) *workload.FieldError { return workload.CheckName("Bad") })
	if len(ps.list) != 0 {
		t.Fatalf("nil or empty recorded %v", ps.list)
	}
	_, f := workload.ParsePort("70000:80")
	ps.add("docker.network.ports[0]", f)
	ps.add("docker.name", workload.CheckName("Bad"))
	ps.when("timezone", "x y", workload.ValidTimezone)
	cause := fmt.Errorf("image.userEnv is wrong")
	ps.err("image.userEnv", cause)
	got := keysOf(ps.list)
	if want := []string{"docker.network.ports[0]", "docker.name", "timezone", "image.userEnv"}; strings.Join(got, ",") !=
		strings.Join(want, ",") {
		t.Fatalf("keys = %v, want %v", got, want)
	}
	if text := ps.list[0].Error(); text != `docker.network.ports[0] "70000": is outside 1 to 65535` {
		t.Errorf("a shown value was lost: %q", text)
	}
	if text := ps.list[1].Error(); !strings.HasPrefix(text, "docker.name: must be a DNS label") {
		t.Errorf("name = %q", text)
	}
	if ps.list[3].Err != cause {
		t.Errorf("err changed the error: %v", ps.list[3].Err)
	}
}

// TestRequired: an empty required key is recorded and reported unset, a set one is not.
func TestRequired(t *testing.T) {
	var ps probs
	if !ps.required("docker.name", "app") || len(ps.list) != 0 {
		t.Fatalf("a set key was refused: %v", ps.list)
	}
	if ps.required("docker.name", "") {
		t.Error("an empty key was reported set")
	}
	wantOne(t, ps.list, "docker.name", "is empty: state it; a tool that has a default fills it in before this check", "")
}

// TestConfigProblem: a client's ConfigError gives its rule under the key of its field, with no
// "Config." text, and any other error is kept whole under the key for the empty field.
func TestConfigProblem(t *testing.T) {
	keyOf := func(f string) string { return "k." + f }
	var ps probs
	ps.config(keyOf, &clientcore.ConfigError{Field: "CLI", Rule: "must be empty or docker"})
	ps.config(keyOf, fmt.Errorf("wrapped: %w", &clientcore.ConfigError{Field: "Context", Rule: "is odd"}))
	ps.config(keyOf, errors.New("plain failure"))
	for i, want := range []string{"k.CLI: must be empty or docker", "k.Context: is odd", "k.: plain failure"} {
		if got := ps.list[i].Error(); got != want {
			t.Errorf("problem %d = %q, want %q", i, got, want)
		}
	}
}

// TestFirstUnder: the first problem under a key prefix comes back as an error, or nil.
func TestFirstUnder(t *testing.T) {
	if firstUnder(nil, "a.") != nil {
		t.Error("no problems must give a nil error")
	}
	ps := []Problem{{Key: "a.x", Err: errors.New("a.x: one")}, {Key: "b.y", Err: errors.New("b.y: two")}}
	if got := firstUnder(ps, "a."); got == nil || got.Error() != "a.x: one" {
		t.Errorf("firstUnder(a.) = %v", got)
	}
	if got := firstUnder(ps, "b."); got == nil || got.Error() != "b.y: two" {
		t.Errorf("firstUnder(b.) = %v", got)
	}
	if got := firstUnder(ps, "c."); got != nil {
		t.Errorf("firstUnder(c.) = %v, want nil", got)
	}
}
