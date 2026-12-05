package kubernetes_test

import (
	"encoding/base64"
	"strconv"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/containerart/kubernetes"
)

// dataValue returns the decoded value of the data key in a rendered Secret.
func dataValue(t *testing.T, out, key string) string {
	t.Helper()
	prefix := "  " + strconv.Quote(key) + ": "
	for _, l := range lines(out) {
		if v, ok := strings.CutPrefix(l, prefix); ok {
			s, err := strconv.Unquote(v)
			if err != nil {
				t.Fatalf("the value of %s is not a quoted string: %q", key, v)
			}
			dec, err := base64.StdEncoding.DecodeString(s)
			if err != nil {
				t.Fatalf("the value of %s is not standard base64: %v", key, err)
			}
			return string(dec)
		}
	}
	t.Fatalf("no data key %s in:\n%s", key, out)
	return ""
}

// TestSecretDataOnly: a Secret writes data and never stringData, its keys sorted by byte
// value and each quoted, so 123, true and NO stay text, with the standard base64 of the
// raw bytes (K2, S5).
func TestSecretDataOnly(t *testing.T) {
	data := map[string][]byte{"b": []byte("2"), "a": []byte("1"), "123": []byte("x"), "true": []byte("y"), "NO": []byte("z")}
	out := text(t, one(kubernetes.Secret{Meta: meta("s", "ns"), Data: data}))
	if strings.Contains(out, "stringData") {
		t.Errorf("a Secret wrote stringData:\n%s", out)
	}
	want := "type: Opaque\ndata:\n"
	for _, k := range []string{"123", "NO", "a", "b", "true"} {
		want += "  " + strconv.Quote(k) + ": " + strconv.Quote(base64.StdEncoding.EncodeToString(data[k])) + "\n"
	}
	if !strings.HasSuffix(out, want) {
		t.Errorf("the body is not the sorted quoted keys with their base64:\n%s\nwant it to end with:\n%s", out, want)
	}
	if got := dataValue(t, out, "a"); got != "1" {
		t.Errorf("the value of a decodes to %q, want 1", got)
	}
}

// TestSecretRefusals: no data, and a key that is not a Secret key (empty, '.', '..', a
// slash, a space, over 253 characters), are refused; the count is reported and no key is
// shown.
func TestSecretRefusals(t *testing.T) {
	v := []byte("v")
	for _, c := range []struct {
		name string
		data map[string][]byte
		want string
	}{
		{"nil data", nil, "data: is empty"},
		{"empty data", map[string][]byte{}, "data: is empty"},
		{"empty key", map[string][]byte{"": v}, "holds 1 key(s)"},
		{"dot", map[string][]byte{".": v}, "holds 1 key(s)"},
		{"dot dot", map[string][]byte{"..": v}, "holds 1 key(s)"},
		{"slash", map[string][]byte{"a/b": v}, "holds 1 key(s)"},
		{"space", map[string][]byte{"a b " + marker: v, "good": v}, "holds 1 key(s)"},
		{"too long", map[string][]byte{strings.Repeat("k", 254): v}, "holds 1 key(s)"},
		{"two bad", map[string][]byte{"a/b": v, "c d": v, "ok": v}, "holds 2 key(s)"},
	} {
		err := refuse(t, c.name, one(kubernetes.Secret{Meta: meta("s", "ns"), Data: c.data}))
		if !strings.Contains(err.Error(), c.want) || strings.Contains(err.Error(), "a/b") {
			t.Errorf("%s: err = %v, want it to contain %q and show no key", c.name, err, c.want)
		}
	}
}

// TestTLSSecret: the type, the two keys in the order tls.crt then tls.key, base64 of the
// raw bytes, and each part required.
func TestTLSSecret(t *testing.T) {
	out := text(t, one(kubernetes.TLSSecret{Meta: meta("tls", "ns"), Cert: []byte("C"), Key: []byte("K")}))
	want := "type: kubernetes.io/tls\ndata:\n  \"tls.crt\": \"Qw==\"\n  \"tls.key\": \"Sw==\"\n"
	if !strings.HasSuffix(out, want) {
		t.Errorf("the body is not the type and the two keys in order:\n%s\nwant it to end with:\n%s", out, want)
	}
	for _, c := range []struct {
		name      string
		cert, key []byte
		want      []string
	}{
		{"no certificate", nil, []byte("K"), []string{`Secret "tls": cert: is empty`}},
		{"no key", []byte("C"), nil, []string{`Secret "tls": key: is empty`}},
		{"neither", nil, nil, []string{"cert: is empty", "key: is empty"}},
	} {
		err := refuse(t, c.name, one(kubernetes.TLSSecret{Meta: meta("tls", "ns"), Cert: c.cert, Key: c.key}))
		for _, w := range c.want {
			if !strings.Contains(err.Error(), w) {
				t.Errorf("%s: err = %v, want it to contain %q", c.name, err, w)
			}
		}
	}
}

// TestRegistrySecret: the payload is the JSON of one auths entry with the standard base64
// of user:password, recomputed here; each of the three parts is required; DockerHubKey is
// written as given; a username with a colon and text with a control character are refused.
func TestRegistrySecret(t *testing.T) {
	auth := base64.StdEncoding.EncodeToString([]byte("repo-user:CHANGE-ME-registry"))
	for _, c := range []struct{ registry, want string }{
		{"registry.example.com", `{"auths":{"registry.example.com":{"username":"repo-user","password":"CHANGE-ME-registry","auth":"` + auth + `"}}}`},
		{kubernetes.DockerHubKey, `{"auths":{"https://index.docker.io/v1/":{"username":"repo-user","password":"CHANGE-ME-registry","auth":"` + auth + `"}}}`},
	} {
		registry, want := c.registry, c.want
		r := kubernetes.RegistrySecret{Meta: meta("pull", "ns"), Registry: registry, Username: "repo-user", Password: "CHANGE-ME-registry"}
		out := text(t, one(r))
		if got := dataValue(t, out, ".dockerconfigjson"); got != want {
			t.Errorf("payload for %s = %s, want %s", registry, got, want)
		}
		if !strings.Contains(out, "type: kubernetes.io/dockerconfigjson\ndata:\n") {
			t.Errorf("the type or the data key is wrong:\n%s", out)
		}
	}
	base := kubernetes.RegistrySecret{Meta: meta("pull", "ns"), Registry: "r.example.com", Username: "u", Password: "p"}
	for _, c := range []struct {
		name   string
		change func(*kubernetes.RegistrySecret)
		want   string
	}{
		{"no registry", func(r *kubernetes.RegistrySecret) { r.Registry = "" }, "registry: is empty"},
		{"no username", func(r *kubernetes.RegistrySecret) { r.Username = "" }, "username: is empty"},
		{"no password", func(r *kubernetes.RegistrySecret) { r.Password = "" }, "password: is empty"},
		{"colon in the username", func(r *kubernetes.RegistrySecret) { r.Username = "a:" + marker }, "username: holds a ':'"},
		{"control character in the password", func(r *kubernetes.RegistrySecret) { r.Password = marker + "\x00" }, "password: "},
		{"control character in the registry", func(r *kubernetes.RegistrySecret) { r.Registry = "r\n" + marker }, "registry: "},
	} {
		r := base
		c.change(&r)
		err := refuse(t, c.name, one(r))
		if !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, want it to contain %q", c.name, err, c.want)
		}
	}
	unowned := base
	unowned.Unowned = true
	if out := text(t, one(unowned)); strings.Contains(out, "labels:") || strings.Contains(out, "annotations:") {
		t.Errorf("an Unowned image-pull Secret carries ownership:\n%s", out)
	}
}

// TestDockerHubKey: the registry key of Docker Hub (K11).
func TestDockerHubKey(t *testing.T) {
	if kubernetes.DockerHubKey != "https://index.docker.io/v1/" {
		t.Errorf("DockerHubKey = %q", kubernetes.DockerHubKey)
	}
}
