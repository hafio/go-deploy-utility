package workload

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

// secretsAt, configsAt and mountsAt build lists that differ only in their targets.
func secretsAt(targets ...string) []Secret {
	var out []Secret
	for _, p := range targets {
		out = append(out, Secret{Target: p})
	}
	return out
}

func configsAt(targets ...string) []Config {
	var out []Config
	for _, p := range targets {
		out = append(out, Config{Target: p})
	}
	return out
}

func mountsAt(targets ...string) []Mount {
	var out []Mount
	for _, p := range targets {
		out = append(out, Mount{Target: p})
	}
	return out
}

// TestValidDataKey: a Secret or ConfigMap key is 1 to 253 letters, digits, '-', '_' and
// '.', and not "." or "..".
func TestValidDataKey(t *testing.T) {
	for in, want := range map[string]bool{
		"password": true, "tls.crt": true, ".dockerconfigjson": true, "a-b_c.d": true, "123": true, "true": true,
		"A": true, strings.Repeat("a", 253): true, "...": true, ".a": true,
		"": false, ".": false, "..": false, strings.Repeat("a", 254): false, "a/b": false, "a b": false, "a:b": false,
		"a=b": false, "caf\u00e9": false, "a\n": false,
	} {
		if got := ValidDataKey(in); got != want {
			t.Errorf("ValidDataKey(%q) = %v, want %v", in, got, want)
		}
	}
}

// TestCheckSecretName: the store name is the rule a Secret's Name passes, per sink, an
// unset sink is refused, and the name is never echoed.
func TestCheckSecretName(t *testing.T) {
	for _, tt := range []struct {
		name string
		sink Sink
		in   string
		ok   bool
	}{
		{"plain", SinkQuadlet, "mq-conn-1-password", true},
		{"dot, underscore and dash", SinkQuadlet, "a.b_c-d", true},
		{"253 characters", SinkQuadlet, strings.Repeat("a", 253), true},
		{"254 characters", SinkQuadlet, strings.Repeat("a", 254), false},
		{"empty", SinkQuadlet, "", false},
		{"starts with a dash", SinkQuadlet, "-a", false},
		{"starts with a dot", SinkQuadlet, ".a", false},
		{"space", SinkQuadlet, "a b", false},
		{"slash", SinkQuadlet, "a/b", false},
		{"control character", SinkQuadlet, "a\x07b", false},
		{"non-ASCII", SinkQuadlet, "caf\u00e9", false},
		{"underscore on compose", SinkCompose, "a_b", true},
		{"starts with an underscore on compose", SinkCompose, "_GEN_SOLACE_PASSWORD", true},
		{"starts with a dot on compose", SinkCompose, ".a", true},
		{"starts with a dash on compose", SinkCompose, "-a", true},
		{"starts with an underscore on quadlet", SinkQuadlet, "_a", false},
		{"starts with an underscore on kubernetes", SinkKubernetes, "_a", false},
		{"starts with a dash on kubernetes", SinkKubernetes, "-a", false},
		{"empty on compose", SinkCompose, "", false},
		{"254 characters on compose", SinkCompose, "_" + strings.Repeat("a", 253), false},
		{"253 characters on compose", SinkCompose, "_" + strings.Repeat("a", 252), true},
		{"space on compose", SinkCompose, "_a b", false},
		{"slash on compose", SinkCompose, "_a/b", false},
		{"colon on compose", SinkCompose, "_a:b", false},
		{"non-ASCII on compose", SinkCompose, "_caf\u00e9", false},
		{"underscore on kubernetes", SinkKubernetes, "a_b", false},
		{"upper case on kubernetes", SinkKubernetes, "Abc", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := CheckSecretName(tt.sink, tt.in)
			if tt.ok != (f == nil) {
				t.Fatalf("CheckSecretName(%v, %q) = %v, want ok %v", tt.sink, tt.in, f, tt.ok)
			}
			if f != nil && (f.Field != "secret name" || f.Value != "" || tt.in != "" && strings.Contains(f.Error(), tt.in)) {
				t.Errorf("error %q must name the field and not echo the value", f)
			}
		})
	}
	if f := CheckSecretName(Sink(0), "a"); f == nil || f.Field != "secret name" {
		t.Errorf("an unset sink: got %v, want a refusal naming the field", f)
	}
}

// TestCheckObjectNameMessagePerSink: the refusal of a name says what its own sink takes: compose
// asks for no first character, quadlet and Kubernetes ask for a letter or digit, and only
// Kubernetes names the DNS subdomain.
func TestCheckObjectNameMessagePerSink(t *testing.T) {
	c := CheckSecretName(SinkCompose, "a b")
	if c == nil || strings.Contains(c.Error(), "starting") || strings.Contains(c.Error(), "Kubernetes") {
		t.Errorf("compose refusal = %v, want no first-character or Kubernetes rule", c)
	}
	for _, sink := range []Sink{SinkQuadlet, SinkKubernetes} {
		f := CheckSecretName(sink, "_a")
		if f == nil || !strings.Contains(f.Error(), "starting with a letter or digit") {
			t.Errorf("%v refusal = %v, want the first-character rule", sink, f)
		}
	}
}

// TestMountCheck: the source per sink, a clean absolute target with no ':', the
// relabel option, and Kubernetes refusing every mount.
func TestMountCheck(t *testing.T) {
	base := Mount{Source: "/opt/libs", Target: "/app/libs"}
	tests := []struct {
		name   string
		sink   Sink
		mutate func(*Mount)
		field  string
	}{
		{"compose", SinkCompose, func(*Mount) {}, ""},
		{"quadlet", SinkQuadlet, func(*Mount) {}, ""},
		{"writable", SinkCompose, func(m *Mount) { m.Writable = true }, ""},
		{"shared relabel", SinkQuadlet, func(m *Mount) { m.Relabel = RelabelShared }, ""},
		{"private relabel", SinkCompose, func(m *Mount) { m.Relabel = RelabelPrivate }, ""},
		{"drive root on compose", SinkCompose, func(m *Mount) { m.Source = `C:\x` }, "mount.source"},
		{"drive root on quadlet", SinkQuadlet, func(m *Mount) { m.Source = `C:\x` }, "mount.source"},
		{"kubernetes", SinkKubernetes, func(*Mount) {}, "mount.source"},
		{"relative source", SinkCompose, func(m *Mount) { m.Source = "libs " + marker }, "mount.source"},
		{"source with a dollar on quadlet", SinkQuadlet, func(m *Mount) { m.Source = "/opt/$" + marker }, "mount.source"},
		{"source with a quote on quadlet", SinkQuadlet, func(m *Mount) { m.Source = `/opt/"` + marker }, "mount.source"},
		{"source with a newline", SinkCompose, func(m *Mount) { m.Source = "/opt/\n" + marker }, "mount.source"},
		{"empty target", SinkCompose, func(m *Mount) { m.Target = "" }, "mount.target"},
		{"relative target", SinkCompose, func(m *Mount) { m.Target = "app/" + marker }, "mount.target"},
		{"target with a colon", SinkQuadlet, func(m *Mount) { m.Target = "/app:ro/" + marker }, "mount.target"},
		{"unclean target", SinkCompose, func(m *Mount) { m.Target = "/app/../" + marker }, "mount.target"},
		{"trailing slash", SinkCompose, func(m *Mount) { m.Target = "/app/" + marker + "/" }, "mount.target"},
		{"doubled slash", SinkQuadlet, func(m *Mount) { m.Target = "//app/" + marker }, "mount.target"},
		{"target with a control character", SinkCompose, func(m *Mount) { m.Target = "/app\x00" + marker }, "mount.target"},
		{"relabel above the range", SinkCompose, func(m *Mount) { m.Relabel = 3 }, "mount.relabel"},
		{"relabel below the range", SinkQuadlet, func(m *Mount) { m.Relabel = -1 }, "mount.relabel"},
		{"zero sink", Sink(0), func(*Mount) {}, "mount.source"},
	}
	for _, tc := range tests {
		m := base
		tc.mutate(&m)
		f := m.Check(tc.sink)
		wantField(t, tc.name, f, tc.field)
		if f != nil && (strings.Contains(f.Error(), m.Source) && len(m.Source) >= 6 || strings.Contains(f.Error(), m.Target) && len(m.Target) >= 6) {
			t.Errorf("%s: the error repeats a path: %q", tc.name, f.Error())
		}
	}
	if (Mount{}).Relabel != RelabelNone {
		t.Error("the zero Mount is not RelabelNone")
	}
}

// TestSecretCheck: the name grammar and its Kubernetes DNS form, the target, the
// compose variable, the Kubernetes key and volume, and the fields a sink ignores (D2).
func TestSecretCheck(t *testing.T) {
	label63 := strings.Repeat("a", 63)
	name253 := strings.Join([]string{label63, label63, label63, strings.Repeat("a", 61)}, ".")
	base := Secret{Name: "mq-password", Target: "/run/secrets/mq-password", EnvVar: "MQ_PASSWORD", Key: "password", Volume: "secrets"}
	tests := []struct {
		name   string
		sink   Sink
		mutate func(*Secret)
		field  string
	}{
		{"compose", SinkCompose, func(*Secret) {}, ""},
		{"quadlet", SinkQuadlet, func(*Secret) {}, ""},
		{"kubernetes", SinkKubernetes, func(*Secret) {}, ""},
		{"name empty", SinkCompose, func(s *Secret) { s.Name = "" }, "secret.name"},
		{"name starts with a dash", SinkQuadlet, func(s *Secret) { s.Name = "-a" }, "secret.name"},
		{"name with a space", SinkCompose, func(s *Secret) { s.Name = "a b " + marker }, "secret.name"},
		{"name with a slash", SinkQuadlet, func(s *Secret) { s.Name = "a/" + marker }, "secret.name"},
		{"name of 253 characters on compose", SinkCompose, func(s *Secret) { s.Name = strings.Repeat("a", 253) }, ""},
		{"name of 254 characters on compose", SinkCompose, func(s *Secret) { s.Name = strings.Repeat("a", 254) }, "secret.name"},
		{"name of 253 characters on kubernetes", SinkKubernetes, func(s *Secret) { s.Name = name253 }, ""},
		{"name of 254 characters on kubernetes", SinkKubernetes, func(s *Secret) { s.Name = name253 + "a" }, "secret.name"},
		{"underscore on compose", SinkCompose, func(s *Secret) { s.Name = "a_b" }, ""},
		{"name starts with an underscore on compose", SinkCompose, func(s *Secret) { s.Name = "_GEN_PASSWORD" }, ""},
		{"name starts with an underscore on quadlet", SinkQuadlet, func(s *Secret) { s.Name = "_GEN_PASSWORD" }, "secret.name"},
		{"name starts with an underscore on kubernetes", SinkKubernetes, func(s *Secret) { s.Name = "_gen" }, "secret.name"},
		{"underscore on kubernetes", SinkKubernetes, func(s *Secret) { s.Name = "a_b" }, "secret.name"},
		{"upper case on kubernetes", SinkKubernetes, func(s *Secret) { s.Name = "Abc" }, "secret.name"},
		{"empty dot part on kubernetes", SinkKubernetes, func(s *Secret) { s.Name = "a..b" }, "secret.name"},
		{"empty dot part on compose", SinkCompose, func(s *Secret) { s.Name = "a..b" }, ""},
		{"long dot part on kubernetes", SinkKubernetes, func(s *Secret) { s.Name = "a." + strings.Repeat("b", 64) }, "secret.name"},
		{"relative target", SinkCompose, func(s *Secret) { s.Target = "run/" + marker }, "secret.target"},
		{"target with a colon", SinkQuadlet, func(s *Secret) { s.Target = "/run:" + marker }, "secret.target"},
		{"compose without a variable", SinkCompose, func(s *Secret) { s.EnvVar = "" }, "secret.envVar"},
		{"compose variable PATH", SinkCompose, func(s *Secret) { s.EnvVar = "PATH" }, "secret.envVar"},
		{"compose variable not a name", SinkCompose, func(s *Secret) { s.EnvVar = "a b " + marker }, "secret.envVar"},
		{"quadlet ignores the variable", SinkQuadlet, func(s *Secret) { s.EnvVar = "PATH" }, ""},
		{"kubernetes ignores the variable", SinkKubernetes, func(s *Secret) { s.EnvVar = "a b" }, ""},
		{"kubernetes without a key", SinkKubernetes, func(s *Secret) { s.Key = "" }, "secret.key"},
		{"kubernetes key with a dot", SinkKubernetes, func(s *Secret) { s.Key = "tls.crt" }, ""},
		{"kubernetes key with a space", SinkKubernetes, func(s *Secret) { s.Key = "a b " + marker }, "secret.key"},
		{"kubernetes key of dots", SinkKubernetes, func(s *Secret) { s.Key = ".." }, "secret.key"},
		{"kubernetes key of 254 characters", SinkKubernetes, func(s *Secret) { s.Key = strings.Repeat("k", 254) }, "secret.key"},
		{"kubernetes without a volume", SinkKubernetes, func(s *Secret) { s.Volume = "" }, "secret.volume"},
		{"kubernetes volume upper case", SinkKubernetes, func(s *Secret) { s.Volume = "Secrets" }, "secret.volume"},
		{"kubernetes volume underscore", SinkKubernetes, func(s *Secret) { s.Volume = "a_b" }, "secret.volume"},
		{"compose ignores key and volume", SinkCompose, func(s *Secret) { s.Key, s.Volume = "a b", "A_B" }, ""},
		{"quadlet ignores key and volume", SinkQuadlet, func(s *Secret) { s.Key, s.Volume = "", "" }, ""},
		{"zero sink", Sink(0), func(*Secret) {}, "secret"},
	}
	for _, tc := range tests {
		s := base
		tc.mutate(&s)
		wantField(t, tc.name, s.Check(tc.sink), tc.field)
	}
}

// TestConfigCheck: name and target as for a secret, a content that is not empty and
// passes CheckInlineText with an offset only, EnvVar on compose alone and Key on
// Kubernetes alone.
func TestConfigCheck(t *testing.T) {
	base := Config{Name: "app-config", Target: "/etc/app/app.yml", EnvVar: "APP_CONFIG", Key: "app.yml", Content: "port: 8080\n"}
	tests := []struct {
		name   string
		sink   Sink
		mutate func(*Config)
		field  string
	}{
		{"compose", SinkCompose, func(*Config) {}, ""},
		{"quadlet", SinkQuadlet, func(*Config) {}, ""},
		{"kubernetes", SinkKubernetes, func(*Config) {}, ""},
		{"content with tab and newlines", SinkCompose, func(c *Config) { c.Content = "a:\n\tb\n" }, ""},
		{"name empty", SinkCompose, func(c *Config) { c.Name = "" }, "config.name"},
		{"name with a space", SinkQuadlet, func(c *Config) { c.Name = "a b " + marker }, "config.name"},
		{"name underscore on kubernetes", SinkKubernetes, func(c *Config) { c.Name = "a_b" }, "config.name"},
		{"name starts with an underscore on compose", SinkCompose, func(c *Config) { c.Name = "_GEN_CONFIG" }, ""},
		{"name starts with an underscore on quadlet", SinkQuadlet, func(c *Config) { c.Name = "_GEN_CONFIG" }, "config.name"},
		{"name starts with a dot on kubernetes", SinkKubernetes, func(c *Config) { c.Name = ".gen" }, "config.name"},
		{"relative target", SinkCompose, func(c *Config) { c.Target = "etc/" + marker }, "config.target"},
		{"empty content", SinkCompose, func(c *Config) { c.Content = "" }, "config.content"},
		{"empty content on kubernetes", SinkKubernetes, func(c *Config) { c.Content = "" }, "config.content"},
		{"carriage return", SinkCompose, func(c *Config) { c.Content = "ab\rcd " + marker }, "config.content"},
		{"env var empty on compose", SinkCompose, func(c *Config) { c.EnvVar = "" }, "config.envVar"},
		{"env var with a space on compose", SinkCompose, func(c *Config) { c.EnvVar = "A B " + marker }, "config.envVar"},
		{"env var empty on quadlet is ignored", SinkQuadlet, func(c *Config) { c.EnvVar = "" }, ""},
		{"env var empty on kubernetes is ignored", SinkKubernetes, func(c *Config) { c.EnvVar = "" }, ""},
		{"key on compose is ignored", SinkCompose, func(c *Config) { c.Key = "a b" }, ""},
		{"key on quadlet is ignored", SinkQuadlet, func(c *Config) { c.Key = "a b" }, ""},
		{"empty key on kubernetes", SinkKubernetes, func(c *Config) { c.Key = "" }, ""},
		{"key with a space on kubernetes", SinkKubernetes, func(c *Config) { c.Key = "a b " + marker }, "config.key"},
		{"key of one dot on kubernetes", SinkKubernetes, func(c *Config) { c.Key = "." }, "config.key"},
		{"key of 253 characters on kubernetes", SinkKubernetes, func(c *Config) { c.Key = strings.Repeat("k", 253) }, ""},
		{"key of 254 characters on kubernetes", SinkKubernetes, func(c *Config) { c.Key = strings.Repeat("k", 254) }, "config.key"},
		{"zero sink", Sink(0), func(*Config) {}, "config"},
	}
	for _, tc := range tests {
		c := base
		tc.mutate(&c)
		wantField(t, tc.name, c.Check(tc.sink), tc.field)
	}
	for _, sink := range allSinks() {
		for _, ch := range []string{"\r", "\u0085", "\u2028", "\u2029", "\x00", "\x1b", "\x7f", "\u009b", "\ufeff", "\xff"} {
			c := base
			c.Content = "ab" + ch + "cd " + marker
			f := c.Check(sink)
			wantField(t, "content with a refused character", f, "config.content")
			if f != nil && !strings.Contains(f.Rule, "byte offset 2") {
				t.Errorf("Config.Check(%v) with %q = %q, want the offset 2 and no text", sink, ch, f.Rule)
			}
		}
	}
}

// TestCheckTargets: C5 and the duplicate rule across the three lists. Each error is
// a *FieldError at the later field, naming the earlier one by index.
func TestCheckTargets(t *testing.T) {
	tests := []struct {
		name    string
		secrets []Secret
		configs []Config
		mounts  []Mount
		want    []string
	}{
		{"no overlap", secretsAt("/run/secrets/a"), configsAt("/etc/app.yml"), mountsAt("/data"), nil},
		{"nothing at all", nil, nil, nil, nil},
		{"two secrets alike", secretsAt("/run/a", "/run/a"), nil, nil, []string{"secrets[1].target"}},
		{"secret and config alike", secretsAt("/etc/a"), configsAt("/etc/a"), nil, []string{"configs[0].target"}},
		{"config and mount alike", nil, configsAt("/etc/a"), mountsAt("/etc/a"), []string{"mounts[0].target"}},
		{"secret and mount alike", secretsAt("/data"), nil, mountsAt("/data"), []string{"mounts[0].target"}},
		{"two mounts alike", nil, nil, mountsAt("/data", "/data"), []string{"mounts[1].target"}},
		{"secret under a mount", secretsAt("/data/key"), nil, mountsAt("/data"), []string{"mounts[0].target"}},
		{"config under a mount", nil, configsAt("/data/app.yml"), mountsAt("/data"), []string{"mounts[0].target"}},
		{"mount under a secret", secretsAt("/run/secrets"), nil, mountsAt("/run/secrets/x"), []string{"mounts[0].target"}},
		{"mount under a config", nil, configsAt("/etc/app"), mountsAt("/etc/app/x"), []string{"mounts[0].target"}},
		{"under a mount at the root", secretsAt("/run/s"), nil, mountsAt("/"), []string{"mounts[0].target"}},
		{"mount inside a mount", nil, nil, mountsAt("/data", "/data/sub"), nil},
		{"secret inside a secret", secretsAt("/run/a", "/run/a/b"), nil, nil, nil},
		{"data against database", secretsAt("/database"), nil, mountsAt("/data"), nil},
		{"database against data", nil, configsAt("/data"), mountsAt("/database"), nil},
		{"every problem is collected", secretsAt("/run/a", "/run/a"), nil, mountsAt("/run"),
			[]string{"secrets[1].target", "mounts[0].target", "mounts[0].target"}},
	}
	for _, tc := range tests {
		err := CheckTargets(tc.secrets, tc.configs, tc.mounts)
		if got := fieldsOf(err); !slices.Equal(got, tc.want) {
			t.Errorf("%s: CheckTargets fields = %v, want %v (%v)", tc.name, got, tc.want, err)
		}
		if len(tc.want) == 0 && err != nil {
			t.Errorf("%s: CheckTargets returned a non-nil error for no problem: %v", tc.name, err)
		}
	}
	err := CheckTargets(nil, configsAt("/etc/a"), mountsAt("/etc/a"))
	var f *FieldError
	if !errors.As(err, &f) || f.Field != "mounts[0].target" || !strings.Contains(f.Rule, "configs[0].target") {
		t.Errorf("CheckTargets = %v, want a *FieldError at mounts[0].target that names configs[0].target", err)
	}
}

// TestCheckTargetsNoPathEchoed: a path is a name here and is shown only as a list
// index, so no error holds it.
func TestCheckTargetsNoPathEchoed(t *testing.T) {
	path := "/run/" + marker
	for name, err := range map[string]error{
		"equal":  CheckTargets(secretsAt(path), configsAt(path), nil),
		"nested": CheckTargets(secretsAt(path+"/key"), nil, mountsAt(path)),
		"holds":  CheckTargets(nil, configsAt(path), mountsAt(path+"/sub")),
	} {
		if err == nil {
			t.Errorf("%s: CheckTargets accepted", name)
			continue
		}
		if strings.Contains(err.Error(), marker) || strings.Contains(err.Error(), "/run/") {
			t.Errorf("%s: CheckTargets echoed a path: %q", name, err.Error())
		}
	}
}

// TestQuadletTargets: a container path with whitespace, a quote, a backtick, a backslash,
// '$' or ',' is refused on quadlet for a mount, a secret and a config, where the unit
// line cannot carry it, and the path is not echoed. Compose and Kubernetes, where those
// kinds exist, take every one of them.
func TestQuadletTargets(t *testing.T) {
	for _, c := range []struct{ name, tail string }{
		{"space", " x"}, {"double quote", `"x`}, {"single quote", "'x"}, {"backtick", "`x"}, {"backslash", `\x`},
		{"trailing backslash", `\`}, {"dollar", "$x"}, {"comma", ",type=mount,mode=0777"},
	} {
		target := "/app/" + marker + c.tail
		mount := Mount{Source: "/opt/libs", Target: target}
		secret := Secret{Name: "mq-password", Target: target, EnvVar: "MQ_PASSWORD", Key: "password", Volume: "secrets"}
		config := Config{Name: "app-config", Target: target, EnvVar: "APP_CONFIG", Key: "app.yml", Content: "x"}
		wantField(t, c.name+" mount", mount.Check(SinkQuadlet), "mount.target")
		wantField(t, c.name+" secret", secret.Check(SinkQuadlet), "secret.target")
		wantField(t, c.name+" config", config.Check(SinkQuadlet), "config.target")
		wantField(t, c.name+" mount on compose", mount.Check(SinkCompose), "")
		for _, sink := range []Sink{SinkCompose, SinkKubernetes} {
			wantField(t, c.name+" secret on "+sink.String(), secret.Check(sink), "")
			wantField(t, c.name+" config on "+sink.String(), config.Check(sink), "")
		}
	}
	for _, target := range []string{"/app/a-b_c.d", "/app/100%", "/app/a@b"} {
		wantField(t, "mount "+target, Mount{Source: "/opt/libs", Target: target}.Check(SinkQuadlet), "")
		wantField(t, "secret "+target, Secret{Name: "mq-password", Target: target}.Check(SinkQuadlet), "")
		wantField(t, "config "+target, Config{Name: "app-config", Target: target, Content: "x"}.Check(SinkQuadlet), "")
	}
}

// TestCheckContainerPath: the rule of a mount, secret and config target under a field the
// caller names: a clean absolute path with no ':', valid text, never echoed.
func TestCheckContainerPath(t *testing.T) {
	for _, p := range []string{"/", "/opt/app", "/etc/app/app.yml", "/a b", "/opt/%s"} {
		if f := CheckContainerPath("mounts[0].path", p); f != nil {
			t.Errorf("CheckContainerPath(%q) refused: %v", p, f)
		}
	}
	for _, p := range []string{"", "opt/app", "/opt/../app", "/opt//app", "/opt/app/", "/opt/./app", "/a:b", "/a\x00" + marker, "rel/" + marker} {
		f := CheckContainerPath("mounts[0].path", p)
		expectRefusal(t, "CheckContainerPath", p, f, true)
		if f != nil && f.Field != "mounts[0].path" {
			t.Errorf("CheckContainerPath(%q) names %q, want the caller's field", p, f.Field)
		}
	}
}
