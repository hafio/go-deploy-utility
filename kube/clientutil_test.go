package kube

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/hafio/go-deploy-utility/runner"
)

// TestCommandKeepsStderr: every command of a Client is built by command, which sets
// KeepStderr (so a rule can name a refusal at a terminal), puts the Forbidden rule first
// and carries the stdin and the extra rules after it.
func TestCommandKeepsStderr(t *testing.T) {
	k := command([]string{"get", "pods"}, []byte("in"), notFoundRule(), timedOutRule())
	if !k.KeepStderr || !slices.Equal(k.Args, []string{"get", "pods"}) || string(k.Stdin) != "in" || k.Bounded {
		t.Errorf("command = %+v, want KeepStderr, the args and the stdin, and no Bounded", k)
	}
	if len(k.Rules) != 3 {
		t.Fatalf("%d rules, want the refusal and two extras", len(k.Rules))
	}
	for i, tt := range []struct {
		kind   error
		stderr string
	}{
		{runner.ErrRefused, "Error from server (Forbidden): x"},
		{runner.ErrNotFound, "Error from server (NotFound): x"},
		{runner.ErrTimedOut, "error: timed out waiting for the condition"},
	} {
		if k.Rules[i].Kind != tt.kind || !k.Rules[i].Match(1, tt.stderr) {
			t.Errorf("rule %d is %v, want it to match %q as %v", i, k.Rules[i].Kind, tt.stderr, tt.kind)
		}
		if k.Rules[i].Match(1, "something else entirely") {
			t.Errorf("rule %d matches an unrelated stderr", i)
		}
	}
}

// TestWholeSeconds: whole seconds, rounded up, zero is the default, a negative is an error.
func TestWholeSeconds(t *testing.T) {
	for _, tt := range []struct {
		d, def time.Duration
		want   string
	}{
		{0, 300 * time.Second, "300s"}, {0, time.Minute, "60s"}, {1, time.Minute, "1s"},
		{time.Second, 0, "1s"}, {1001 * time.Millisecond, 0, "2s"}, {time.Hour, 0, "3600s"},
	} {
		if got, err := wholeSeconds(tt.d, tt.def); err != nil || got != tt.want {
			t.Errorf("wholeSeconds(%v, %v) = %q, %v, want %q", tt.d, tt.def, got, err, tt.want)
		}
	}
	if got, err := wholeSeconds(-1, time.Minute); err == nil || got != "" {
		t.Errorf("wholeSeconds(-1) = %q, %v, want an error", got, err)
	}
}

// TestChecks: each check is nil for a good value and a refusal of kind ErrNotStarted that
// does not show the value for a bad one.
func TestChecks(t *testing.T) {
	const bad = "Bad-hunter2"
	for name, tt := range map[string]struct {
		check func(op, v string) error
		good  string
	}{
		"namespace":     {checkNamespace, "solace"},
		"optionalns":    {checkOptionalNamespace, ""},
		"optionalns ok": {checkOptionalNamespace, "solace"},
		"object name":   {checkObjectName, "a.b-c"},
		"kind":          {checkKind, "statefulset.apps"},
	} {
		if err := tt.check("op", tt.good); err != nil {
			t.Errorf("%s: check(%q) = %v, want nil", name, tt.good, err)
		}
		if name == "optionalns" || name == "optionalns ok" {
			continue
		}
		err := tt.check("op", bad)
		var e *runner.Error
		if !errors.As(err, &e) || !errors.Is(err, runner.ErrNotStarted) || e.Code != -1 {
			t.Errorf("%s: check(bad) = %v, want an ErrNotStarted refusal", name, err)
		} else if strings.Contains(err.Error(), "hunter2") {
			t.Errorf("%s: err = %q, which shows the value", name, err)
		}
	}
	if err := checkOptionalNamespace("op", bad); !errors.Is(err, runner.ErrNotStarted) {
		t.Errorf("checkOptionalNamespace(bad) = %v, want a refusal", err)
	}
}

// TestBuildersShareTheClientsArgv: the builders and the Client's helpers write the same
// words, so a change to one cannot leave the other behind.
func TestBuildersShareTheClientsArgv(t *testing.T) {
	base := []string{"kubectl"}
	for _, tt := range []struct {
		name    string
		builder []string
		helper  []string
	}{
		{"apply", Apply(base, nil).Argv, append(slices.Clone(base), applyArgs()...)},
		{"delete", Delete(base, nil).Argv, append(slices.Clone(base), deleteManifestArgs("")...)},
		{"get namespace", GetNamespace(base, "n").Argv, append(slices.Clone(base), getNamespaceArgs("n")...)},
		{"delete namespace", DeleteNamespace(base, "n").Argv, append(slices.Clone(base), deleteNamespaceArgs("n", "")...)},
		{"scale", Scale(base, "deployment", "d", "n", 2).Argv, append(slices.Clone(base), scaleArgs("deployment", "d", "n", 2)...)},
		{"restart", RolloutRestart(base, "deployment", "d", "n").Argv, append(slices.Clone(base), rolloutRestartArgs("deployment", "d", "n")...)},
		{"status", RolloutStatus(base, "deployment", "d", "n", "9s").Argv, append(slices.Clone(base), rolloutStatusArgs("deployment", "d", "n", "9s")...)},
		{"get", Get(base, GetOptions{Namespace: "n", Output: "name"}, "pods").Argv, append(slices.Clone(base), getArgs(GetOptions{Namespace: "n", Output: "name"}, "pods")...)},
	} {
		if !slices.Equal(tt.builder, tt.helper) {
			t.Errorf("%s: builder %q, helper %q", tt.name, tt.builder, tt.helper)
		}
	}
	if got := deleteNamedArgs("pod", []string{"a", "b"}, "n", "5s"); !slices.Equal(got,
		[]string{"delete", "pod", "a", "b", "-n", "n", "--ignore-not-found", "--timeout=5s"}) {
		t.Errorf("deleteNamedArgs = %q", got)
	}
}
