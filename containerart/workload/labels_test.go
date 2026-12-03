package workload

import (
	"slices"
	"strings"
	"testing"
)

// TestIdentityCheck: Tool and Instance are required, Solution and DevelopedBy are
// optional (S4), every value is a 63-character label value on every sink, and
// Version is read on Kubernetes only (D2).
func TestIdentityCheck(t *testing.T) {
	full := Identity{Tool: "solmq-conn-util", Instance: "primary", Solution: "messaging", DevelopedBy: "ps", Version: "1.2.3"}
	tests := []struct {
		name   string
		sink   Sink
		mutate func(*Identity)
		field  string
	}{
		{"full compose", SinkCompose, func(*Identity) {}, ""},
		{"full quadlet", SinkQuadlet, func(*Identity) {}, ""},
		{"full kubernetes", SinkKubernetes, func(*Identity) {}, ""},
		{"required only", SinkCompose, func(i *Identity) { *i = Identity{Tool: "a", Instance: "b"} }, ""},
		{"63 characters", SinkCompose, func(i *Identity) { i.Tool = strings.Repeat("a", 63) }, ""},
		{"dots and underscores inside", SinkQuadlet, func(i *Identity) { i.Instance = "a.b_c-d" }, ""},
		{"tool empty", SinkCompose, func(i *Identity) { i.Tool = "" }, "identity.tool"},
		{"instance empty", SinkQuadlet, func(i *Identity) { i.Instance = "" }, "identity.instance"},
		{"tool 64 characters", SinkCompose, func(i *Identity) { i.Tool = strings.Repeat("a", 64) }, "identity.tool"},
		{"instance 64 characters on compose", SinkCompose, func(i *Identity) { i.Instance = strings.Repeat("a", 64) }, "identity.instance"},
		{"tool starts with dash", SinkCompose, func(i *Identity) { i.Tool = "-a" }, "identity.tool"},
		{"tool ends with underscore", SinkCompose, func(i *Identity) { i.Tool = "a_" }, "identity.tool"},
		{"tool starts with dot", SinkQuadlet, func(i *Identity) { i.Tool = ".a" }, "identity.tool"},
		{"tool holds the marker", SinkCompose, func(i *Identity) { i.Tool = "ps " + marker }, "identity.tool"},
		{"instance holds a slash", SinkKubernetes, func(i *Identity) { i.Instance = "a/" + marker }, "identity.instance"},
		{"solution bad", SinkCompose, func(i *Identity) { i.Solution = "two words " + marker }, "identity.solution"},
		{"developed by bad", SinkKubernetes, func(i *Identity) { i.DevelopedBy = "caf\u00e9 " + marker }, "identity.developedBy"},
		{"version bad on kubernetes", SinkKubernetes, func(i *Identity) { i.Version = "1 2 " + marker }, "identity.version"},
		{"version 64 characters on kubernetes", SinkKubernetes, func(i *Identity) { i.Version = strings.Repeat("1", 64) }, "identity.version"},
		{"version bad is ignored on compose", SinkCompose, func(i *Identity) { i.Version = "1 2 " + marker }, ""},
		{"version bad is ignored on quadlet", SinkQuadlet, func(i *Identity) { i.Version = "1 2 " + marker }, ""},
		{"zero sink", Sink(0), func(*Identity) {}, "identity"},
	}
	for _, tc := range tests {
		id := full
		tc.mutate(&id)
		wantField(t, tc.name, id.Check(tc.sink), tc.field)
	}
}

// TestIdentityLabelsOrder: the five ownership labels in the decided order, an empty
// solution or developed-by left out, and a fresh slice each call.
func TestIdentityLabelsOrder(t *testing.T) {
	keys := func(ls []Label) []string {
		var out []string
		for _, l := range ls {
			out = append(out, l.Key)
		}
		return out
	}
	full := Identity{Tool: "tool", Instance: "inst", Solution: "sol", DevelopedBy: "dev", Version: "9"}
	got := full.Labels()
	wantKeys := []string{
		"app.kubernetes.io/managed-by", "services.solace.com/product", "services.solace.com/solution",
		"services.solace.com/developed-by", "deploy.solace.com/instance",
	}
	if !slices.Equal(keys(got), wantKeys) {
		t.Errorf("Labels() keys = %v, want %v", keys(got), wantKeys)
	}
	for i, want := range []string{"tool", "tool", "sol", "dev", "inst"} {
		if got[i].Value != want || got[i].Var != "" {
			t.Errorf("Labels()[%d] = %+v, want value %q and no variable", i, got[i], want)
		}
	}
	tests := []struct {
		name string
		id   Identity
		want []string
	}{
		{"no solution", Identity{Tool: "t", Instance: "i", DevelopedBy: "d"},
			[]string{wantKeys[0], wantKeys[1], wantKeys[3], wantKeys[4]}},
		{"no developed-by", Identity{Tool: "t", Instance: "i", Solution: "s"},
			[]string{wantKeys[0], wantKeys[1], wantKeys[2], wantKeys[4]}},
		{"neither", Identity{Tool: "t", Instance: "i"}, []string{wantKeys[0], wantKeys[1], wantKeys[4]}},
	}
	for _, tc := range tests {
		if got := keys(tc.id.Labels()); !slices.Equal(got, tc.want) {
			t.Errorf("%s: Labels() keys = %v, want %v", tc.name, got, tc.want)
		}
	}
	got[0].Value = marker
	if full.Labels()[0].Value == marker {
		t.Error("Labels shares its slice between calls")
	}
}

// TestCheckLabelKey: D3, one rule per sink. A and B's real keys pass everywhere; a
// key valid on compose and quadlet may be refused on Kubernetes.
func TestCheckLabelKey(t *testing.T) {
	label63 := strings.Repeat("a", 63)
	prefix253 := strings.Join([]string{label63, label63, label63, strings.Repeat("a", 61)}, ".")
	tests := []struct {
		name    string
		key     string
		compose bool
		quadlet bool
		kube    bool
	}{
		{"A's key", "solace-connector/le-mode", true, true, true},
		{"B's key", "solace-util.deploy-sha256", true, true, true},
		{"qualified name", "example.com/role", true, true, true},
		{"a name of 63 characters", strings.Repeat("k", 63), true, true, true},
		{"two slashes", "a/b/c", true, true, false},
		{"a name of 64 characters", strings.Repeat("k", 64), true, true, false},
		{"upper-case prefix", "Example.COM/role", true, true, false},
		{"prefix of 253 characters", prefix253 + "/x", true, true, true},
		{"prefix of 254 characters", prefix253 + "a/x", true, true, false},
		{"name ends with a dash", "example.com/role-", true, true, false},
		{"character outside the grammar", "example.com/ro!le", true, true, false},
		{"non-ASCII letter", "example.com/caf\u00e9", true, true, false},
		{"empty prefix", "/role", true, true, false},
		{"space", "role name " + marker, false, false, false},
		{"tab", "role\tname " + marker, false, false, false},
		{"no-break space", "role\u00a0name " + marker, false, false, false},
		{"equals sign", "role=name " + marker, false, false, false},
		{"dollar", "role$name " + marker, false, false, false},
		{"control character", "role\x00name " + marker, false, false, false},
		{"invisible character", "role\u200bname " + marker, false, false, false},
		{"invalid UTF-8", "role\xffname " + marker, false, false, false},
		{"empty", "", false, false, false},
	}
	for _, tc := range tests {
		for sink, ok := range map[Sink]bool{SinkCompose: tc.compose, SinkQuadlet: tc.quadlet, SinkKubernetes: tc.kube} {
			f := CheckLabelKey(sink, tc.key)
			if ok {
				if f != nil {
					t.Errorf("%s: CheckLabelKey(%v) refused: %v", tc.name, sink, f)
				}
				continue
			}
			expectRefusal(t, "CheckLabelKey("+sink.String()+") "+tc.name, tc.key, f, true)
		}
	}
	for _, sink := range []Sink{0, 4, -1} {
		f := CheckLabelKey(sink, "example.com/role")
		wantField(t, "invalid sink", f, "label key")
	}
}

// TestCheckLabelKeyReservedPrefixes: each of the ten prefixes is refused on every
// sink and shown as a prefix, never with the rest of the key; a look-alike passes,
// and the match is on the start and in letter case.
func TestCheckLabelKeyReservedPrefixes(t *testing.T) {
	prefixes := ReservedLabelPrefixes()
	if len(prefixes) != 10 {
		t.Fatalf("ReservedLabelPrefixes() has %d prefixes, want 10: %v", len(prefixes), prefixes)
	}
	for _, p := range prefixes {
		for _, sink := range allSinks() {
			for _, key := range []string{p, p + "x", p + marker} {
				f := CheckLabelKey(sink, key)
				if f == nil || f.Field != "label key" || f.Value != p {
					t.Errorf("CheckLabelKey(%v, %q) = %v, want a refusal that shows the prefix %q", sink, key, f, p)
					continue
				}
				if !strings.Contains(f.Error(), p) || strings.Contains(f.Error(), marker) {
					t.Errorf("CheckLabelKey(%v, %q) = %q, want the prefix shown and the key not", sink, key, f.Error())
				}
			}
		}
	}
	for _, key := range []string{
		"services.solace.com", "deploy.solace.com", "app.kubernetes.io/name", "x.services.solace.com/y", "io.podman",
	} {
		for _, sink := range allSinks() {
			if f := CheckLabelKey(sink, key); f != nil {
				t.Errorf("CheckLabelKey(%v, %q) refused: %v", sink, key, f)
			}
		}
	}
	for _, sink := range []Sink{SinkCompose, SinkQuadlet} {
		if f := CheckLabelKey(sink, "Services.Solace.Com/x"); f != nil {
			t.Errorf("CheckLabelKey(%v) matched a prefix in another letter case: %v", sink, f)
		}
	}
}

// TestCheckLabelValue: any CheckText text on compose and quadlet; on Kubernetes the
// 63-character label-value grammar. The value is never echoed.
func TestCheckLabelValue(t *testing.T) {
	rows(t, "CheckLabelValue(compose)", func(s string) *FieldError { return CheckLabelValue(SinkCompose, s) },
		[]string{"", "standalone", "two words", "caf\u00e9 \U0001F600", strings.Repeat("a", 200), "a=b $c"},
		[]string{"x\x00" + marker, "x\n" + marker, "\u200b" + marker, "\xff" + marker})
	rows(t, "CheckLabelValue(quadlet)", func(s string) *FieldError { return CheckLabelValue(SinkQuadlet, s) },
		[]string{"", "standalone", "two words", strings.Repeat("a", 200)},
		[]string{"x\x00" + marker, "\u202e" + marker})
	rows(t, "CheckLabelValue(Kubernetes)", func(s string) *FieldError { return CheckLabelValue(SinkKubernetes, s) },
		[]string{"", "a", "standalone", "a.b_c-d", strings.Repeat("a", 63)},
		[]string{
			strings.Repeat("a", 64), "-a", "a-", "a b " + marker, "caf\u00e9 " + marker, "a/" + marker, "a=b " + marker,
			"x\x00" + marker,
		})
	for _, sink := range []Sink{0, 4} {
		wantField(t, "invalid sink", CheckLabelValue(sink, "x"), "label value")
	}
}

// TestReservedLabelPrefixesAreFresh: the list is built per call.
func TestReservedLabelPrefixesAreFresh(t *testing.T) {
	prefixes := ReservedLabelPrefixes()
	prefixes[0] = marker
	if ReservedLabelPrefixes()[0] == marker {
		t.Error("ReservedLabelPrefixes shares its slice between calls")
	}
}

// TestLabelCheck: key and value per sink, and the variable rules: compose only, never
// beside a value, and a name the compose process does not read for itself.
func TestLabelCheck(t *testing.T) {
	tests := []struct {
		name  string
		sink  Sink
		label Label
		field string
	}{
		{"value compose", SinkCompose, Label{Key: "solace-connector/le-mode", Value: "standalone"}, ""},
		{"value quadlet", SinkQuadlet, Label{Key: "solace-connector/le-mode", Value: "standalone"}, ""},
		{"value kubernetes", SinkKubernetes, Label{Key: "solace-connector/le-mode", Value: "standalone"}, ""},
		{"empty value", SinkKubernetes, Label{Key: "solace-connector/le-mode"}, ""},
		{"variable on compose", SinkCompose, Label{Key: "example.com/role", Var: "ROLE"}, ""},
		{"variable beside a value", SinkCompose, Label{Key: "example.com/role", Value: "x", Var: "ROLE"}, "label.var"},
		{"variable on quadlet", SinkQuadlet, Label{Key: "example.com/role", Var: "ROLE"}, "label.var"},
		{"variable on kubernetes", SinkKubernetes, Label{Key: "example.com/role", Var: "ROLE"}, "label.var"},
		{"variable PATH", SinkCompose, Label{Key: "example.com/role", Var: "PATH"}, "label.var"},
		{"variable DOCKER_X", SinkCompose, Label{Key: "example.com/role", Var: "DOCKER_X"}, "label.var"},
		{"variable not a name", SinkCompose, Label{Key: "example.com/role", Var: "a b " + marker}, "label.var"},
		{"key with a space", SinkCompose, Label{Key: "a b " + marker, Value: "x"}, "label.key"},
		{"key under a reserved prefix", SinkQuadlet, Label{Key: "io.podman.x", Value: "x"}, "label.key"},
		{"key refused on kubernetes only", SinkKubernetes, Label{Key: "a/b/c", Value: "x"}, "label.key"},
		{"key accepted on compose", SinkCompose, Label{Key: "a/b/c", Value: "x"}, ""},
		{"value with a control character", SinkCompose, Label{Key: "example.com/role", Value: "x\x00" + marker}, "label.value"},
		{"value outside the grammar on kubernetes", SinkKubernetes, Label{Key: "example.com/role", Value: "a b " + marker}, "label.value"},
		{"value outside the grammar on compose", SinkCompose, Label{Key: "example.com/role", Value: "a b"}, ""},
		{"zero sink", Sink(0), Label{Key: "example.com/role", Value: "x"}, "label.key"},
	}
	for _, tc := range tests {
		wantField(t, tc.name, tc.label.Check(tc.sink), tc.field)
	}
	if f := (Label{Key: "example.com/role", Var: "PATH"}).Check(SinkCompose); f == nil || f.Value != "PATH" {
		t.Errorf("Label.Check with PATH = %v, want the variable named", f)
	}
}

// TestDigestLabelCheck: the zero value is no digest; a compose digest needs its
// variable; quadlet ignores the variable; Kubernetes refuses a set digest.
func TestDigestLabelCheck(t *testing.T) {
	key := "solace-util.deploy-sha256"
	tests := []struct {
		name   string
		sink   Sink
		digest DigestLabel
		field  string
	}{
		{"zero compose", SinkCompose, DigestLabel{}, ""},
		{"zero quadlet", SinkQuadlet, DigestLabel{}, ""},
		{"zero kubernetes", SinkKubernetes, DigestLabel{}, ""},
		{"variable alone is ignored", SinkCompose, DigestLabel{EnvVar: "DEPLOY_SHA"}, ""},
		{"compose", SinkCompose, DigestLabel{Key: key, EnvVar: "DEPLOY_SHA"}, ""},
		{"compose without a variable", SinkCompose, DigestLabel{Key: key}, "digest.envVar"},
		{"compose variable PATH", SinkCompose, DigestLabel{Key: key, EnvVar: "PATH"}, "digest.envVar"},
		{"compose variable not a name", SinkCompose, DigestLabel{Key: key, EnvVar: "a b " + marker}, "digest.envVar"},
		{"quadlet without a variable", SinkQuadlet, DigestLabel{Key: key}, ""},
		{"quadlet ignores a bad variable", SinkQuadlet, DigestLabel{Key: key, EnvVar: "a b " + marker}, ""},
		{"kubernetes refuses a digest", SinkKubernetes, DigestLabel{Key: key, EnvVar: "DEPLOY_SHA"}, "digest.key"},
		{"bad key on compose", SinkCompose, DigestLabel{Key: "a b " + marker, EnvVar: "DEPLOY_SHA"}, "digest.key"},
		{"reserved key on quadlet", SinkQuadlet, DigestLabel{Key: "services.solace.com/x"}, "digest.key"},
		{"zero sink", Sink(0), DigestLabel{}, "digest"},
	}
	for _, tc := range tests {
		wantField(t, tc.name, tc.digest.Check(tc.sink), tc.field)
	}
}
