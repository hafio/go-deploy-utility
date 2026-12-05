package compose_test

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/containerart/compose"
	"github.com/hafio/go-deploy-utility/containerart/writer"
	"github.com/hafio/go-deploy-utility/internal/posture"
)

// withExtras returns the lean fixture carrying the given extras.
func withExtras(extra ...compose.Setting) compose.File {
	f := fixtureBridgeLean()
	f.Extra = extra
	return f
}

// TestExtrasPosition: the extras come after ulimits and before networks (or network_mode),
// in the order given, with the value written through the writer.
func TestExtrasPosition(t *testing.T) {
	for _, network := range []string{"", "host"} {
		f := allFields()
		f.Service.Network = network
		f.Extra = []compose.Setting{
			{Key: "x-b", Value: writer.Str("1")},
			{Key: "x-a", Value: writer.Str("2")},
		}
		keys := serviceKeys(render(t, f))
		at := slices.Index(keys, "x-b")
		next := "networks"
		if network != "" {
			next = "network_mode"
		}
		if at < 1 || keys[at-1] != "ulimits" || keys[at+1] != "x-a" || keys[at+2] != next {
			t.Errorf("Network %q: keys = %v, want ulimits, x-b, x-a, %s in a row", network, keys, next)
		}
	}
}

// TestExtrasAEntrypointCommandTmpfs: A's three keys as the R3 plan shows them (P4): the flow
// lists equal the bytes compose.FlowList writes, the tmpfs is a list, and a '$' is doubled.
func TestExtrasAEntrypointCommandTmpfs(t *testing.T) {
	out := render(t, fixtureAFull())
	for _, want := range []string{
		"\n    entrypoint: " + compose.FlowList([]string{"/bin/sh", "/app/external/stores-init.sh"}) + "\n",
		"\n    command: " + compose.FlowList([]string{"java", "-jar", "/app/app.jar"}) + "\n",
		"\n    tmpfs:\n      - \"/app/external/stores:mode=0700,uid=1000,gid=0,size=1m\"\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("want %q in\n%s", want, out)
		}
	}

	dollar := render(t, withExtras(
		compose.Setting{Key: "entrypoint", Value: writer.Flow(writer.Str("echo $HOME"), writer.Str("${X}"))},
		compose.Setting{Key: "tmpfs", Value: writer.Seq(writer.Str("/run$x:size=1m"))},
	))
	for _, want := range []string{
		"\n    entrypoint: " + compose.FlowList([]string{"echo $HOME", "${X}"}) + "\n",
		"\n    entrypoint: [\"echo $$HOME\", \"$${X}\"]\n",
		"\n    tmpfs:\n      - \"/run$$x:size=1m\"\n",
	} {
		if !strings.Contains(dollar, want) {
			t.Errorf("want %q in\n%s", want, dollar)
		}
	}
}

// TestExtrasDenied: every key of posture.ComposeExtraKeys is refused with the sentence of
// its group, and echoed; shm_size and ulimits are on the list; a Spec field and an extra of
// the same name are one clear error, not the writer's duplicate-key error.
func TestExtrasDenied(t *testing.T) {
	keys := posture.ComposeExtraKeys()
	for _, k := range []string{"shm_size", "ulimits"} {
		if !slices.Contains(keys, k) {
			t.Errorf("%s is not on the deny list, though M writes it from the Spec", k)
		}
	}
	for _, k := range keys {
		reason, _ := posture.ComposeExtra(k)
		err := refuse(t, k, withExtras(compose.Setting{Key: k, Value: writer.Str("x")}))
		want := fmt.Sprintf("compose: service \"solace-lean\": extra key %q %s", k, reason)
		if got := err.Error(); got != want {
			t.Errorf("extra %s: message = %q, want %q", k, got, want)
		}
	}

	f := withExtras(compose.Setting{Key: "shm_size", Value: writer.Str("2g")})
	f.Service.ShmSize = "1g"
	err := refuse(t, "field and extra", f)
	var we *writer.Error
	if errors.As(err, &we) {
		t.Errorf("the pair gave the writer's duplicate-key error: %v", err)
	}
	if got := errLines(err); len(got) != 1 || !strings.Contains(got[0], `extra key "shm_size" is a key M writes itself`) {
		t.Errorf("message = %v, want one line naming shm_size as a key M writes itself", got)
	}
}

// TestExtrasAllowed: keys that are not on the list pass, x- keys among them, and are
// written bare with their value.
func TestExtrasAllowed(t *testing.T) {
	for _, k := range []string{"x-note", "x-anything.else", "working_dir", "stop_grace_period", "entrypoint", "command", "tmpfs", "init"} {
		out := render(t, withExtras(compose.Setting{Key: k, Value: writer.Str("v")}))
		if want := "\n    " + k + ": \"v\"\n"; !strings.Contains(out, want) {
			t.Errorf("extra %s: want %q in\n%s", k, want, out)
		}
	}
}

// TestExtrasKeyGrammar: an empty key says so, and a key outside the writer's keyword
// grammar (a space, '$', a control character, a YAML boolean word, a leading digit) is
// refused by the writer with the key not shown.
func TestExtrasKeyGrammar(t *testing.T) {
	err := refuse(t, "empty key", withExtras(compose.Setting{Key: "", Value: writer.Str("v")}))
	if got := err.Error(); !strings.Contains(got, "extra[0]: the key is empty") {
		t.Errorf("empty key: message = %q", got)
	}
	for _, key := range []string{marker + " x", marker + "$", marker + "\x01", "1" + marker, "yes"} {
		err := refuse(t, "key "+key, withExtras(compose.Setting{Key: key, Value: writer.Str("v")}))
		var we *writer.Error
		if !errors.As(err, &we) || !strings.HasPrefix(err.Error(), `compose: service "solace-lean": extra[0]: ?: `) {
			t.Errorf("key %q: error = %v, want the writer's refusal at extra[0] with the key shown as ?", key, err)
		}
		if strings.Contains(err.Error(), "extra key") {
			t.Errorf("key %q: the message treats the key as a name from the list: %v", key, err)
		}
	}
}

// TestExtrasDuplicateKey: the same plain key twice is one problem that names the key and
// both positions; a key the writer refuses, given twice, is reported without the key; a
// denied key given twice is two denials, not a duplicate.
func TestExtrasDuplicateKey(t *testing.T) {
	err := refuse(t, "twice", withExtras(
		compose.Setting{Key: "x-a", Value: writer.Str("1")},
		compose.Setting{Key: "x-a", Value: writer.Str("2")},
	))
	if got := err.Error(); !strings.Contains(got, `extra key "x-a" is given twice, as extra[0] and extra[1]: keep one`) {
		t.Errorf("message = %q", got)
	}
	var we *writer.Error
	if errors.As(err, &we) {
		t.Errorf("the repeat reached the writer's duplicate-key error: %v", err)
	}

	bad := marker + " k"
	err = refuse(t, "bad key twice", withExtras(
		compose.Setting{Key: bad, Value: writer.Str("1")},
		compose.Setting{Key: bad, Value: writer.Str("2")},
	))
	lines := errLines(err)
	if len(lines) != 2 || !strings.Contains(lines[1], "extra[1] repeats the key of extra[0] (the key is not shown): keep one") {
		t.Errorf("messages = %v, want the writer's refusal of extra[0], then the repeat of extra[1] without the key", lines)
	}

	err = refuse(t, "denied twice", withExtras(
		compose.Setting{Key: "cap_add", Value: writer.Str("1")},
		compose.Setting{Key: "cap_add", Value: writer.Str("2")},
	))
	if got := errLines(err); len(got) != 2 || strings.Contains(err.Error(), "twice") {
		t.Errorf("messages = %v, want two denials and no repeat", got)
	}
}

// TestExtrasRefuseInterpolation: an Interp node, bare and nested in a map, a list and a
// flow list, is refused; text that holds ${...} is not an interpolation and is written
// with its '$' doubled.
func TestExtrasRefuseInterpolation(t *testing.T) {
	in := writer.Interp("VAR")
	for name, v := range map[string]writer.Node{
		"bare":    in,
		"in map":  writer.Map(writer.DataKV("k", in)),
		"in seq":  writer.Seq(writer.Str("a"), in),
		"in flow": writer.Flow(writer.Str("a"), in),
	} {
		err := refuse(t, name, withExtras(compose.Setting{Key: "x-a", Value: v}))
		want := "extra[0]: an extra cannot interpolate a variable; only the two interpolations M writes are allowed"
		if got := err.Error(); !strings.Contains(got, want) {
			t.Errorf("%s: message = %q, want %q", name, got, want)
		}
	}
	out := render(t, withExtras(compose.Setting{Key: "x-a", Value: writer.Str("${VAR:-}")}))
	if want := "\n    x-a: \"$${VAR:-}\"\n"; !strings.Contains(out, want) {
		t.Errorf("want %q in\n%s", want, out)
	}
}

// TestExtrasEmptyAndBadNodes: an empty map, an empty list, a missing value, invalid
// UTF-8 and a list in a list are each refused by the writer, and a good extra beside
// them does not leave a partial file.
func TestExtrasEmptyAndBadNodes(t *testing.T) {
	for name, v := range map[string]writer.Node{
		"empty map":     writer.Map(),
		"empty list":    writer.Seq(),
		"empty flow":    writer.Flow(),
		"nil value":     nil,
		"invalid UTF-8": writer.Str(marker + "\xff"),
		"list in list":  writer.Seq(writer.Seq(writer.Str("a"))),
	} {
		err := refuse(t, name, withExtras(
			compose.Setting{Key: "x-good", Value: writer.Str("ok")},
			compose.Setting{Key: "x-bad", Value: v},
		))
		var we *writer.Error
		if !errors.As(err, &we) || !strings.Contains(err.Error(), "extra[1]: ") {
			t.Errorf("%s: error = %v, want the writer's refusal of extra[1]", name, err)
		}
	}
}
