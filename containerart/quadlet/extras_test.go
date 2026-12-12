package quadlet_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/containerart/quadlet"
	"github.com/hafio/go-deploy-utility/internal/posture"
)

// withExtras returns the lean fixture carrying the given extras.
func withExtras(extra ...quadlet.Setting) quadlet.Unit {
	u := fixtureLeanRootful()
	u.Extra = extra
	return u
}

// TestExtrasPosition: the extras are the last [Container] lines, after the Health keys, in
// the order given.
func TestExtrasPosition(t *testing.T) {
	u := allFields()
	u.Extra = []quadlet.Setting{{Key: "Notify", Value: "healthy"}, {Key: "Exec", Value: "run"}}
	keys := sectionKeys(text(t, u), "Container")
	at := slices.Index(keys, "Notify")
	if at < 1 || keys[at-1] != "HealthStartPeriod" || keys[at+1] != "Exec" || at+2 != len(keys) {
		t.Errorf("keys = %v, want HealthStartPeriod, Notify, Exec as the last three", keys)
	}
}

// TestExtrasTmpfsAndRepeats: Tmpfs= passes, and a repeated key is written each time, in
// the order given, with other keys between kept in place.
func TestExtrasTmpfsAndRepeats(t *testing.T) {
	out := text(t, withExtras(
		quadlet.Setting{Key: "Tmpfs", Value: "/tmp:rw,size=64m"},
		quadlet.Setting{Key: "DNS", Value: "10.0.0.53"},
		quadlet.Setting{Key: "Tmpfs", Value: "/run/app%x:size=1m"},
	))
	want := "\nTmpfs=/tmp:rw,size=64m\nDNS=10.0.0.53\nTmpfs=/run/app%%x:size=1m\n"
	if !strings.Contains(out, want) {
		t.Errorf("want %q in\n%s", want, out)
	}
	if n := strings.Count(out, "\nTmpfs="); n != 2 {
		t.Errorf("Tmpfs written %d times, want 2", n)
	}
}

// TestExtrasDenied: every key of posture.QuadletExtraKeys is refused with the sentence of its
// group and echoed, in lower case, in upper case and as PodmanArgs-style mixed case;
// ShmSize, Ulimit, ServiceName and AddHost are on the list; a Spec field and an extra of
// one name give one clear error, not a duplicate line.
func TestExtrasDenied(t *testing.T) {
	keys := posture.QuadletExtraKeys()
	for _, k := range []string{"shmsize", "ulimit", "servicename", "podmanargs", "memory", "addhost"} {
		if !slices.Contains(keys, k) {
			t.Errorf("%s is not on the deny list", k)
		}
	}
	for _, k := range keys {
		reason, _ := posture.QuadletExtra(k)
		for _, spelled := range []string{k, strings.ToUpper(k), strings.ToUpper(k[:1]) + k[1:]} {
			err := refuse(t, spelled, withExtras(quadlet.Setting{Key: spelled, Value: "v"}))
			if want := fmt.Sprintf("extra key %q %s", spelled, reason); !strings.Contains(err.Error(), want) {
				t.Errorf("key %q: message = %q, want it to contain %q", spelled, err, want)
			}
		}
	}
	for _, spelled := range []string{"PodmanArgs", "ShmSize", "Ulimit", "ServiceName", "AddHost"} {
		refuse(t, spelled, withExtras(quadlet.Setting{Key: spelled, Value: "v"}))
	}
	hostErr := refuse(t, "an AddHost extra", withExtras(quadlet.Setting{Key: "AddHost", Value: "db:10.0.0.5"}))
	if got := errLines(hostErr); len(got) != 1 || !strings.Contains(got[0], `extra key "AddHost" is a key M writes itself`) {
		t.Errorf("message = %v, want one line naming the key", got)
	}

	u := withExtras(quadlet.Setting{Key: "Network", Value: "host"})
	err := refuse(t, "a field and an extra of one name", u)
	if got := errLines(err); len(got) != 1 || !strings.Contains(got[0], `extra key "Network" is a key M writes itself`) {
		t.Errorf("message = %v, want one line naming the key", got)
	}
}

// TestExtrasAllowed: keys that are not on the list pass and are written.
func TestExtrasAllowed(t *testing.T) {
	for _, k := range []string{"Tmpfs", "Exec", "Entrypoint", "Notify"} {
		out := text(t, withExtras(quadlet.Setting{Key: k, Value: "v"}))
		if !strings.Contains(out, "\n"+k+"=v\n") {
			t.Errorf("%s is not written:\n%s", k, out)
		}
	}
}

// TestExtrasKeyGrammar: an empty key and a key with '=', whitespace (a no-break space
// included) or a control character are refused, and the key is not shown.
func TestExtrasKeyGrammar(t *testing.T) {
	for _, k := range []string{
		"", "A=B" + marker, "A B " + marker, "A\nB" + marker, "A\x00" + marker, "A\tB" + marker, "A\u00a0B" + marker,
	} {
		err := refuse(t, "key", withExtras(quadlet.Setting{Key: k, Value: "v"}))
		if !strings.Contains(err.Error(), "the key is not shown") {
			t.Errorf("key %q: message = %q, want it to say the key is not shown", k, err)
		}
	}
}

// TestExtrasValueGrammar: whitespace, a quote, a backslash or '$' is refused with the key
// named and the value not; a line break cannot start another key or section; '%' is doubled.
func TestExtrasValueGrammar(t *testing.T) {
	for _, v := range []string{
		"a b " + marker, "a\tb " + marker, `a"b ` + marker, `a\b ` + marker, "a$b " + marker,
		"x\n[Service]\nExecStartPre=" + marker,
	} {
		err := refuse(t, "value", withExtras(quadlet.Setting{Key: "Tmpfs", Value: v}))
		if !strings.Contains(err.Error(), "extra[0]: Container.Tmpfs: ") {
			t.Errorf("value %q: message = %q, want the extra and the key named", v, err)
		}
	}
	if out := text(t, withExtras(quadlet.Setting{Key: "Tmpfs", Value: "/run/%t"})); !strings.Contains(out, "\nTmpfs=/run/%%t\n") {
		t.Errorf("'%%' in an extra is not doubled:\n%s", out)
	}
}
