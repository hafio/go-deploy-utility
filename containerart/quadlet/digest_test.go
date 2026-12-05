package quadlet_test

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/containerart/quadlet"
	"github.com/hafio/go-deploy-utility/containerart/workload"
)

// hashWithout returns the hex SHA-256 of unit with every line that starts with prefix
// removed, and the number of lines removed.
func hashWithout(unit, prefix string) (string, int) {
	var kept []string
	removed := 0
	for _, l := range strings.SplitAfter(unit, "\n") {
		if strings.HasPrefix(l, prefix) {
			removed++
			continue
		}
		kept = append(kept, l)
	}
	sum := sha256.Sum256([]byte(strings.Join(kept, "")))
	return hex.EncodeToString(sum[:]), removed
}

// TestDigestIsHashOfUnitWithoutDigestLine: removing the one digest Label line from Content
// and hashing the rest gives File.Digest, 64 lower-case hex characters, and the line holds
// that digest.
func TestDigestIsHashOfUnitWithoutDigestLine(t *testing.T) {
	f := render(t, fixtureAFull())
	prefix := `Label="solace-connector/deploy-sha256=`
	got, removed := hashWithout(string(f.Content), prefix)
	if removed != 1 {
		t.Fatalf("digest lines = %d, want 1", removed)
	}
	if got != f.Digest {
		t.Errorf("hash without the digest line = %s, want File.Digest %s", got, f.Digest)
	}
	if len(f.Digest) != 64 || f.Digest != strings.ToLower(f.Digest) {
		t.Errorf("Digest = %q, want 64 lower-case hex characters", f.Digest)
	}
	if _, err := hex.DecodeString(f.Digest); err != nil {
		t.Errorf("Digest %q is not hex: %v", f.Digest, err)
	}
	if !strings.Contains(string(f.Content), "\n"+prefix+f.Digest+"\"\n") {
		t.Errorf("the digest line does not hold File.Digest:\n%s", f.Content)
	}
}

// TestDigestWithoutKey: with no digest key there is no digest line, and Digest is the hash
// of Content itself.
func TestDigestWithoutKey(t *testing.T) {
	f := render(t, fixtureLeanRootful())
	if strings.Contains(string(f.Content), "deploy-sha256") {
		t.Errorf("a digest line is written with no key:\n%s", f.Content)
	}
	sum := sha256.Sum256(f.Content)
	if want := hex.EncodeToString(sum[:]); f.Digest != want {
		t.Errorf("Digest = %s, want the hash of Content %s", f.Digest, want)
	}
}

// TestDigestIndependentOfKeyAndEnvVar: two keys, and DigestLabel.EnvVar set and empty, give
// one Digest; the digest line is the last label and the only line that differs.
func TestDigestIndependentOfKeyAndEnvVar(t *testing.T) {
	base := fixtureAFull()
	other := fixtureAFull()
	other.Spec.Digest = workload.DigestLabel{Key: "other.deploy-sha256"}
	a, b := render(t, base), render(t, other)
	if a.Digest != b.Digest {
		t.Errorf("Digest depends on the key: %s and %s", a.Digest, b.Digest)
	}
	envVar := fixtureAFull()
	envVar.Spec.Digest.EnvVar = ""
	if c := render(t, envVar); c.Digest != a.Digest || string(c.Content) != string(a.Content) {
		t.Errorf("EnvVar changes the unit or the digest")
	}

	strip := func(f quadlet.File, key string) string {
		var lines []string
		for _, l := range strings.Split(string(f.Content), "\n") {
			if !strings.HasPrefix(l, `Label="`+key+"=") {
				lines = append(lines, l)
			}
		}
		return strings.Join(lines, "\n")
	}
	if strip(a, "solace-connector/deploy-sha256") != strip(b, "other.deploy-sha256") {
		t.Errorf("the units differ in more than the digest line")
	}
	lines := strings.Split(string(b.Content), "\n")
	last := ""
	for _, l := range lines {
		if strings.HasPrefix(l, "Label=") {
			last = l
		}
	}
	if last != `Label="other.deploy-sha256=`+b.Digest+`"` {
		t.Errorf("the last label = %s, want the digest label", last)
	}
}

// TestDigestMovesWithEveryInput: changing the image tag, an environment value, a secret
// name, a mount, a label value, an extra, the description or Rootful each changes Digest;
// the same Unit twice gives the same bytes and digest.
func TestDigestMovesWithEveryInput(t *testing.T) {
	base := render(t, fixtureAFull())
	again := render(t, fixtureAFull())
	if string(again.Content) != string(base.Content) || again.Digest != base.Digest {
		t.Errorf("the same unit rendered twice gave other bytes")
	}
	for _, c := range []struct {
		name   string
		change func(*quadlet.Unit)
	}{
		{"image tag", func(u *quadlet.Unit) { u.Spec.Image.Tag = "2.13.1" }},
		{"env value", func(u *quadlet.Unit) { u.Spec.Env[0].Value = "-Dx=y" }},
		{"secret name", func(u *quadlet.Unit) { u.Spec.Secrets[0].Name = "other-name" }},
		{"mount", func(u *quadlet.Unit) { u.Spec.Mounts[0].Source = "/abs/other" }},
		{"label value", func(u *quadlet.Unit) { u.Spec.Labels[0].Value = "standalone" }},
		{"extra", func(u *quadlet.Unit) { u.Extra = []quadlet.Setting{{Key: "Tmpfs", Value: "/run"}} }},
		{"description", func(u *quadlet.Unit) { u.Description = "another unit" }},
		{"rootful", func(u *quadlet.Unit) { u.Rootful = true }},
	} {
		u := fixtureAFull()
		c.change(&u)
		if got := render(t, u); got.Digest == base.Digest {
			t.Errorf("%s: Digest did not change", c.name)
		}
	}
}

// TestDigestDeterministic: 20 renders give one byte string, and a changed TZ in the
// environment between two renders changes nothing.
func TestDigestDeterministic(t *testing.T) {
	u := fixtureBPrimary()
	first := render(t, u)
	for i := 0; i < 20; i++ {
		if again := render(t, u); string(again.Content) != string(first.Content) || again.Digest != first.Digest {
			t.Fatalf("render %d gave other bytes", i)
		}
	}
	t.Setenv("TZ", "Pacific/Auckland")
	if after := render(t, u); string(after.Content) != string(first.Content) || after.Digest != first.Digest {
		t.Errorf("a changed TZ changed the unit")
	}
}

// TestDigestOfGolden: for a_full, a_minimal and b_primary, the digest line in the file
// equals the hash of the file without that line, computed here.
func TestDigestOfGolden(t *testing.T) {
	for name, key := range map[string]string{
		"a_full":    "solace-connector/deploy-sha256",
		"a_minimal": "solace-connector/deploy-sha256",
		"b_primary": "solace-util.deploy-sha256",
	} {
		file := readGolden(t, name)
		prefix := `Label="` + key + "="
		want, removed := hashWithout(file, prefix)
		if removed != 1 {
			t.Errorf("%s: %d digest lines, want 1", name, removed)
			continue
		}
		if line := prefix + want + "\"\n"; !strings.Contains(file, "\n"+line) {
			t.Errorf("%s: the digest line is not %s", name, line)
		}
	}
}
