package containercli

import (
	"reflect"
	"strings"
	"testing"
)

// TestEngineHintPerEngine carries both tools' preflight cases (solace-util's
// preflight_test.go, solmq-conn-util's TestPreflightFailureWrapsPlatformHint): the hint is
// the next step for that engine, and a rootless operator is never sent to sudo.
func TestEngineHintPerEngine(t *testing.T) {
	for _, c := range []struct {
		engine   Engine
		rootless bool
		want     []string
	}{
		{Docker, false, []string{"start the daemon", "docker context use", "`docker` group"}},
		{Podman, false, []string{"sudo systemctl start podman.socket", "podman machine start"}},
		{Podman, true, []string{"systemctl --user start podman.socket", "loginctl enable-linger",
			"do NOT use sudo for podman itself"}},
		{"nerdctl", false, []string{"check that nerdctl is installed"}},
		{"", false, []string{"check that container is installed"}},
	} {
		hint := engineHint(c.engine, c.rootless)
		for _, w := range c.want {
			if !strings.Contains(hint, w) {
				t.Errorf("%s rootless=%v: hint = %q, want it to name %q", c.engine, c.rootless, hint, w)
			}
		}
	}
	if strings.Contains(engineHint(Podman, true), "sudo systemctl") {
		t.Errorf("the rootless hint must not start the rootful engine: %s", engineHint(Podman, true))
	}
}

func TestParseList(t *testing.T) {
	out := "solace\tsolace/solace-pubsub-standard:10.10\tUp 5 minutes\r\n" +
		"\n" +
		"short\tonly-two\n" +
		"  edge \t solace/solace-pubsub-standard:10.9 \t Exited (0) 2 days ago \n"
	want := []Row{
		{"solace", "solace/solace-pubsub-standard:10.10", "Up 5 minutes"},
		{"edge", "solace/solace-pubsub-standard:10.9", "Exited (0) 2 days ago"},
	}
	if got := parseList(out); !reflect.DeepEqual(got, want) {
		t.Errorf("parseList = %+v, want %+v", got, want)
	}
	if got := parseList(""); got != nil {
		t.Errorf("parseList(\"\") = %+v, want none", got)
	}
}

// TestHasNameIsExact carries solace-util's TestContainerRunningMatchesNameExactly
// listings: a sibling or a prefix is not the container.
func TestHasNameIsExact(t *testing.T) {
	row := func(name string) string { return name + "\timg\tUp" }
	for _, c := range []struct {
		name    string
		listing string
		want    bool
	}{
		{"exact", row("solace"), true},
		{"among others", row("other") + "\n" + row("solace") + "\n" + row("x"), true},
		{"sibling only", row("solace-edge"), false},
		{"prefix only", row("sol"), false},
		{"empty", "", false},
		{"padded", row("  solace  "), true},
	} {
		if got := HasName(parseList(c.listing), "solace"); got != c.want {
			t.Errorf("%s: HasName = %v, want %v", c.name, got, c.want)
		}
	}
	if HasName(parseList("\timg\tUp"), "") {
		t.Error("an empty name matches nothing")
	}
}

// TestByImage carries solmq-conn-util's TestEngineNamesByImage cases, now over
// three-column rows.
func TestByImage(t *testing.T) {
	rows := parseList("conn-a\tsolace/solace-pubsub-connector-ibmmq:2.14\tUp\n" +
		"web\tnginx:1.27\tUp\n" +
		"conn-b\tregistry.local/solace-pubsub-connector-ibmmq@sha256:ab\tExited (1)\n")
	got := ByImage(rows, "solace-pubsub-connector-ibmmq")
	if len(got) != 2 || got[0].Name != "conn-a" || got[1].Name != "conn-b" {
		t.Errorf("ByImage = %+v, want conn-a then conn-b", got)
	}
	if got := ByImage(rows, "no-such-image"); got != nil {
		t.Errorf("no match = %+v, want none", got)
	}
}

func TestValidName(t *testing.T) {
	for name, want := range map[string]bool{
		"solace": true, "s": true, "sol_pod.1-a": true, "9lives": true,
		"": false, "-x": false, "_x": false, ".x": false, "a b": false, "a/b": false, "a;b": false,
		"a\x1b": false, "caf\xc3\xa9": false,
	} {
		if got := ValidName(name); got != want {
			t.Errorf("ValidName(%q) = %v, want %v", name, got, want)
		}
	}
}

func TestNoPrevious(t *testing.T) {
	err := noPrevious(Podman)
	for _, want := range []string{"--previous", "kubernetes", "Podman", "leave it off"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("err = %v, want it to name %q", err, want)
		}
	}
}

// TestComposeDigest: the digest is a property of the deploy, not of how the tool
// happened to order its environment; any change to the file or to one value moves
// it; entries cannot run into each other or into the file; and the caller's slice
// keeps its order.
func TestComposeDigest(t *testing.T) {
	file := []byte("name: \"solace\"\n")
	env := []string{"B=2", "A=1"}
	d := ComposeDigest(file, env)
	if len(d) != 64 || strings.Trim(d, "0123456789abcdef") != "" {
		t.Fatalf("digest = %q, want 64 lower-case hex digits", d)
	}
	if env[0] != "B=2" {
		t.Errorf("env = %v; the caller's slice must not be sorted", env)
	}
	if got := ComposeDigest(file, []string{"A=1", "B=2"}); got != d {
		t.Error("the digest must not depend on the environment's order")
	}
	for _, c := range []struct {
		name string
		file []byte
		env  []string
	}{
		{"file", []byte("name: \"solace2\"\n"), env},
		{"value", file, []string{"A=1", "B=3"}},
		{"extra entry", file, []string{"A=1", "B=2", "C="}},
		{"entries merged", file, []string{"A=1B=2"}},
		{"entry moved into the file", append(append([]byte(nil), file...), "A=1"...), []string{"B=2"}},
		{"no env", file, nil},
	} {
		if ComposeDigest(c.file, c.env) == d {
			t.Errorf("%s: the digest did not change", c.name)
		}
	}
	if ComposeDigest(nil, []string{"a=b", "c"}) == ComposeDigest(nil, []string{"a=bc"}) {
		t.Error("entry boundaries must be part of the digest")
	}
}
