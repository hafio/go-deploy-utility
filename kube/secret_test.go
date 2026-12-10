package kube_test

import (
	"context"
	"encoding/base64"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/kube"
	"github.com/hafio/go-deploy-utility/runner"
	"github.com/hafio/go-deploy-utility/runner/runnertest"
)

// keysTemplate is the go-template of SecretKeys as it is written on the argv.
const keysTemplate = `go-template={{range $k, $v := .data}}{{$k}}{{"\n"}}{{end}}`

// TestSecretKeysNamesOnly: the argv is get secret with a constant template that prints
// key names and no value, the names come back in the order printed, a carriage return and
// blank lines are dropped, and a Secret with no data is an empty list.
func TestSecretKeysNamesOnly(t *testing.T) {
	ctx := context.Background()
	r := newRig(t, kube.Config{}, always(runnertest.Reply{Stdout: "tls.crt\r\n\ntls.key\nca_bundle-1\n"}))
	got, res, err := r.client.SecretKeys(ctx, "solace", "operator-tls")
	if err != nil {
		t.Fatalf("SecretKeys: %v", err)
	}
	if want := []string{"tls.crt", "tls.key", "ca_bundle-1"}; !slices.Equal(got, want) {
		t.Errorf("SecretKeys = %q, want %q", got, want)
	}
	assertArgvs(t, r, res, kc("get", "secret", "operator-tls", "-n", "solace", "-o", keysTemplate))
	for _, a := range r.fake.Calls()[0].Argv {
		if strings.Contains(a, "--ignore-not-found") || strings.Contains(a, "jsonpath") {
			t.Errorf("argv word %q reads a value or hides a missing Secret", a)
		}
	}

	r = newRig(t, kube.Config{}, nil)
	if got, _, err = r.client.SecretKeys(ctx, "solace", "operator-tls"); err != nil || got != nil {
		t.Errorf("SecretKeys = %q, %v, want a nil list and a nil error", got, err)
	}

	r = newRig(t, kube.Config{CLI: "oc", ContextFile: "/k/c", Context: "prod"}, nil)
	_, res, err = r.client.SecretKeys(ctx, "solace", "operator-tls")
	if err != nil {
		t.Fatalf("SecretKeys: %v", err)
	}
	assertArgvs(t, r, res, []string{"oc", "--kubeconfig=/k/c", "--context=prod", "get", "secret", "operator-tls",
		"-n", "solace", "-o", keysTemplate})
}

// TestSecretKeysKinds: a refused read is ErrRefused, a NotFound line is ErrNotFound, any
// other failure is plain, and a context that has ended starts nothing.
func TestSecretKeysKinds(t *testing.T) {
	ctx := context.Background()
	notFound := "Error from server (NotFound): secrets \"x\" not found\n"
	r := newRig(t, kube.Config{}, always(runnertest.Reply{Stderr: forbidden, Code: 1}))
	if got, _, err := r.client.SecretKeys(ctx, "solace", "x"); !errors.Is(err, runner.ErrRefused) || got != nil {
		t.Errorf("SecretKeys = %q, %v, want ErrRefused and no list", got, err)
	}
	r = newRig(t, kube.Config{}, always(runnertest.Reply{Stderr: notFound, Code: 1}))
	if got, _, err := r.client.SecretKeys(ctx, "solace", "x"); !errors.Is(err, runner.ErrNotFound) || got != nil {
		t.Errorf("SecretKeys = %q, %v, want ErrNotFound and no list", got, err)
	}
	r = newRig(t, kube.Config{}, always(runnertest.Reply{Stderr: "boom\n", Code: 1}))
	if _, _, err := r.client.SecretKeys(ctx, "solace", "x"); asError(t, err).Kind != nil {
		t.Errorf("err = %v, want the plain failure", err)
	}
	done, cancel := context.WithCancel(ctx)
	cancel()
	r = newRig(t, kube.Config{}, nil)
	_, _, err := r.client.SecretKeys(done, "solace", "x")
	assertDoneContext(t, r, err)
}

// TestSecretKeysUnreadableLine: a line that is no key name is ErrUnanswered, and the
// error does not show it.
func TestSecretKeysUnreadableLine(t *testing.T) {
	for _, tt := range []struct{ name, stdout string }{
		{"a space", "tls.crt\n" + marker + " x\n"},
		{"a leading space", " " + marker + "\n"},
		{"a shell character", marker + ";x\n"},
		{"a key that is too long", strings.Repeat("a", 254) + "\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t, kube.Config{}, always(runnertest.Reply{Stdout: tt.stdout}))
			got, _, err := r.client.SecretKeys(context.Background(), "solace", "x")
			if !errors.Is(err, runner.ErrUnanswered) || got != nil {
				t.Errorf("SecretKeys = %q, %v, want ErrUnanswered and no list", got, err)
			}
			assertNoMarker(t, err)
		})
	}
}

// TestMissingKeys: the keys of want that are not in have, in want's order, each once, and
// nil when none is missing.
func TestMissingKeys(t *testing.T) {
	for _, tt := range []struct {
		name       string
		have, want []string
		missing    []string
	}{
		{"none missing", []string{"a", "b"}, []string{"b", "a"}, nil},
		{"one missing", []string{"a"}, []string{"a", "b"}, []string{"b"}},
		{"want's order, each once", []string{"a"}, []string{"d", "a", "c", "d", "c"}, []string{"d", "c"}},
		{"nothing wanted", []string{"a"}, nil, nil},
		{"nothing there", nil, []string{"a"}, []string{"a"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := kube.MissingKeys(tt.have, tt.want)
			if !slices.Equal(got, tt.missing) || (tt.missing == nil && got != nil) {
				t.Errorf("MissingKeys = %q, want %q", got, tt.missing)
			}
		})
	}
}

// TestCheckSecretKeysMissingNamesKeysOnly: every key present is no error; a missing key is
// ErrNotFound naming the Secret, the namespace and the missing keys and no key that is
// there; the kinds of SecretKeys are kept.
func TestCheckSecretKeysMissingNamesKeysOnly(t *testing.T) {
	ctx := context.Background()
	stdout := "present-key\nother-key\n"
	r := newRig(t, kube.Config{}, always(runnertest.Reply{Stdout: stdout}))
	res, err := r.client.CheckSecretKeys(ctx, "solace", "creds", "other-key", "present-key")
	if err != nil {
		t.Fatalf("CheckSecretKeys: %v", err)
	}
	assertArgvs(t, r, res, kc("get", "secret", "creds", "-n", "solace", "-o", keysTemplate))

	r = newRig(t, kube.Config{}, always(runnertest.Reply{Stdout: stdout}))
	res, err = r.client.CheckSecretKeys(ctx, "solace", "creds", "present-key", "gone-1", "gone.2", "gone-1")
	if !errors.Is(err, runner.ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
	for _, want := range []string{`"creds"`, `"solace"`, "gone-1, gone.2"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("err = %q, want it to name %s", err, want)
		}
	}
	for _, not := range []string{"present-key", "other-key"} {
		if strings.Contains(err.Error(), not) {
			t.Errorf("err = %q, which names the key %s that is there", err, not)
		}
	}
	assertArgvs(t, r, res, kc("get", "secret", "creds", "-n", "solace", "-o", keysTemplate))

	notFound := "Error from server (NotFound): secrets \"creds\" not found\n"
	r = newRig(t, kube.Config{}, always(runnertest.Reply{Stderr: notFound, Code: 1}))
	if _, err = r.client.CheckSecretKeys(ctx, "solace", "creds", "a"); !errors.Is(err, runner.ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound for a missing Secret", err)
	}
	r = newRig(t, kube.Config{}, always(runnertest.Reply{Stderr: forbidden, Code: 1}))
	if _, err = r.client.CheckSecretKeys(ctx, "solace", "creds", "a"); !errors.Is(err, runner.ErrRefused) {
		t.Errorf("err = %v, want ErrRefused", err)
	}
	r = newRig(t, kube.Config{}, always(runnertest.Reply{Stdout: marker + " x\n"}))
	if _, err = r.client.CheckSecretKeys(ctx, "solace", "creds", "a"); !errors.Is(err, runner.ErrUnanswered) {
		t.Errorf("err = %v, want ErrUnanswered", err)
	}
	assertNoMarker(t, err)
	done, cancel := context.WithCancel(ctx)
	cancel()
	r = newRig(t, kube.Config{}, nil)
	_, err = r.client.CheckSecretKeys(done, "solace", "creds", "a")
	assertDoneContext(t, r, err)
}

// b64 is s as kubectl prints a Secret value.
func b64(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }

// TestSecretValueNeverLeaks: the decoded bytes are the value, and neither the value nor its
// base64 form is on any argv, in a Result, in either writer or in any error of any
// failing case.
func TestSecretValueNeverLeaks(t *testing.T) {
	ctx := context.Background()
	enc := b64(marker)
	check := func(t *testing.T, r rig, res runner.Result, err error) {
		t.Helper()
		var seen []string
		for _, c := range r.fake.Calls() {
			seen = append(seen, c.Argv...)
		}
		seen = append(seen, res.String(), r.stdout.String(), r.stderr.String())
		if err != nil {
			seen = append(seen, err.Error(), asError(t, err).Stderr)
		}
		for _, s := range seen {
			if strings.Contains(s, marker) || strings.Contains(s, enc) {
				t.Errorf("%q shows the value or its base64 form", s)
			}
		}
	}

	t.Run("a good read", func(t *testing.T) {
		r := newRig(t, kube.Config{}, always(runnertest.Reply{Stdout: enc + "\n"}))
		got, res, err := r.client.SecretValue(ctx, "solace", "creds", "password")
		if err != nil {
			t.Fatalf("SecretValue: %v", err)
		}
		if string(got) != marker {
			t.Errorf("SecretValue = %q, want the value", got)
		}
		check(t, r, res, nil)
	})
	for _, tt := range []struct {
		name  string
		reply runnertest.Reply
		kind  error
	}{
		{"a refused read with the value on stdout", runnertest.Reply{Stdout: enc, Stderr: forbidden, Code: 1}, nil},
		{"a plain failure with the value on stdout", runnertest.Reply{Stdout: enc, Stderr: "boom\n", Code: 1}, nil},
		{"base64 that does not decode", runnertest.Reply{Stdout: marker + "!!"}, runner.ErrUnanswered},
		{"an empty reading", runnertest.Reply{}, runner.ErrNotFound},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t, kube.Config{}, always(tt.reply))
			got, res, err := r.client.SecretValue(ctx, "solace", "creds", "password")
			if err == nil || got != nil {
				t.Fatalf("SecretValue = %q, %v, want no bytes and an error", got, err)
			}
			if tt.kind != nil && !errors.Is(err, tt.kind) {
				t.Errorf("err = %v, want kind %v", err, tt.kind)
			}
			check(t, r, res, err)
		})
	}
	t.Run("refusals", func(t *testing.T) {
		r := newRig(t, kube.Config{}, nil)
		got, res, err := r.client.SecretValue(ctx, "solace", "creds", marker+";x")
		assertRefused(t, r, res, err)
		check(t, r, res, err)
		if got != nil {
			t.Errorf("SecretValue = %q, want nil", got)
		}
	})
}

// TestReadSecretKeyArgvAndDecoding carries solace-util's (B) TestReadSecretKeyArgvAndDecoding:
// the argv names the key in a jsonpath, the base64 answer is decoded into a new slice, and
// the bytes come back exactly as they are (a final line break and a null stay).
func TestReadSecretKeyArgvAndDecoding(t *testing.T) {
	ctx := context.Background()
	value := "line one\nline two\n\x00tail"
	r := newRig(t, kube.Config{}, always(runnertest.Reply{Stdout: "  " + b64(value) + "\r\n"}))
	got, res, err := r.client.SecretValue(ctx, "solace", "admin", "password")
	if err != nil {
		t.Fatalf("SecretValue: %v", err)
	}
	if string(got) != value {
		t.Errorf("SecretValue = %q, want %q exactly", got, value)
	}
	assertArgvs(t, r, res, kc("get", "secret", "admin", "-n", "solace", "--ignore-not-found", "-o",
		"jsonpath={.data.password}"))

	r = newRig(t, kube.Config{CLI: "oc", ContextFile: "/k/c", Context: "prod"}, always(runnertest.Reply{Stdout: b64("v")}))
	_, res, err = r.client.SecretValue(ctx, "solace", "admin", "password")
	if err != nil {
		t.Fatalf("SecretValue: %v", err)
	}
	assertArgvs(t, r, res, []string{"oc", "--kubeconfig=/k/c", "--context=prod", "get", "secret", "admin", "-n",
		"solace", "--ignore-not-found", "-o", "jsonpath={.data.password}"})
}

// TestReadSecretKeyEscapesADottedKey carries solace-util's (B) TestReadSecretKeyEscapesADottedKey:
// every '.' of the key is written as a backslash and a dot in the jsonpath, and a key with a
// dash or an underscore is written as it is.
func TestReadSecretKeyEscapesADottedKey(t *testing.T) {
	for _, tt := range []struct{ key, path string }{
		{"tls.crt", `jsonpath={.data.tls\.crt}`},
		{"a.b.c", `jsonpath={.data.a\.b\.c}`},
		{"admin-password", "jsonpath={.data.admin-password}"},
		{"admin_password", "jsonpath={.data.admin_password}"},
		{"Key9", "jsonpath={.data.Key9}"},
	} {
		t.Run(tt.key, func(t *testing.T) {
			r := newRig(t, kube.Config{}, always(runnertest.Reply{Stdout: b64("v")}))
			_, res, err := r.client.SecretValue(context.Background(), "solace", "s", tt.key)
			if err != nil {
				t.Fatalf("SecretValue: %v", err)
			}
			assertArgvs(t, r, res, kc("get", "secret", "s", "-n", "solace", "--ignore-not-found", "-o", tt.path))
		})
	}
}

// TestReadSecretKeyRefusesAnEmptyReading carries solace-util's (B) TestReadSecretKeyRefusesAnEmptyReading:
// an empty answer, or one of white space alone, is ErrNotFound (no such Secret, no such key or
// an empty key), and no bytes come back.
func TestReadSecretKeyRefusesAnEmptyReading(t *testing.T) {
	for _, stdout := range []string{"", "\n", " \t\r\n "} {
		r := newRig(t, kube.Config{}, always(runnertest.Reply{Stdout: stdout}))
		got, _, err := r.client.SecretValue(context.Background(), "solace", "s", "k")
		if !errors.Is(err, runner.ErrNotFound) || got != nil {
			t.Errorf("answer %q: SecretValue = %q, %v, want ErrNotFound and no bytes", stdout, got, err)
		}
	}
}

// TestReadSecretKeyRefusesNonBase64 carries solace-util's (B) TestReadSecretKeyRefusesNonBase64:
// an answer that is not base64 is ErrUnanswered and the error does not show it.
func TestReadSecretKeyRefusesNonBase64(t *testing.T) {
	for _, stdout := range []string{marker + "!!", "ab", "a b c", "====", marker + "\nxx"} {
		r := newRig(t, kube.Config{}, always(runnertest.Reply{Stdout: stdout}))
		got, _, err := r.client.SecretValue(context.Background(), "solace", "s", "k")
		if !errors.Is(err, runner.ErrUnanswered) || got != nil {
			t.Errorf("answer %q: SecretValue = %q, %v, want ErrUnanswered and no bytes", stdout, got, err)
			continue
		}
		assertNoMarker(t, err)
		if strings.Contains(err.Error(), stdout) {
			t.Errorf("err = %q, which shows the answer", err)
		}
	}
}

// TestSecretValuePlainFailureOnARefusedRead: the Secret class keeps no stderr, so kubectl's
// Forbidden text is not ErrRefused: the failure is plain, and the reason still reaches the
// stderr writer.
func TestSecretValuePlainFailureOnARefusedRead(t *testing.T) {
	ctx := context.Background()
	r := newRig(t, kube.Config{}, always(runnertest.Reply{Stderr: forbidden, Code: 1}))
	got, _, err := r.client.SecretValue(ctx, "solace", "s", "k")
	if got != nil || errors.Is(err, runner.ErrRefused) || asError(t, err).Kind != nil {
		t.Errorf("SecretValue = %q, %v, want the plain failure", got, err)
	}
	if !strings.Contains(r.stderr.String(), "Forbidden") {
		t.Errorf("stderr writer = %q, want kubectl's reason", r.stderr.String())
	}
	done, cancel := context.WithCancel(ctx)
	cancel()
	r = newRig(t, kube.Config{}, nil)
	_, _, err = r.client.SecretValue(done, "solace", "s", "k")
	assertDoneContext(t, r, err)
}

// TestSecretRefusals: a namespace that is no label, a name that is no subdomain, a key that
// is no key name and a missing or bad key list are refused with nothing run and no value
// shown, by each of the three methods.
func TestSecretRefusals(t *testing.T) {
	ctx := context.Background()
	bad := marker + ";x"
	long := strings.Repeat("a", 254)
	for _, tt := range []struct {
		name string
		call func(c *kube.Client) (runner.Result, error)
	}{
		{"keys: bad namespace", func(c *kube.Client) (runner.Result, error) {
			_, res, err := c.SecretKeys(ctx, bad, "s")
			return res, err
		}},
		{"keys: empty namespace", func(c *kube.Client) (runner.Result, error) {
			_, res, err := c.SecretKeys(ctx, "", "s")
			return res, err
		}},
		{"keys: bad name", func(c *kube.Client) (runner.Result, error) {
			_, res, err := c.SecretKeys(ctx, "solace", bad)
			return res, err
		}},
		{"keys: empty name", func(c *kube.Client) (runner.Result, error) {
			_, res, err := c.SecretKeys(ctx, "solace", "")
			return res, err
		}},
		{"check: no key", func(c *kube.Client) (runner.Result, error) {
			return c.CheckSecretKeys(ctx, "solace", "s")
		}},
		{"check: bad key", func(c *kube.Client) (runner.Result, error) {
			return c.CheckSecretKeys(ctx, "solace", "s", "a", bad)
		}},
		{"check: empty key", func(c *kube.Client) (runner.Result, error) {
			return c.CheckSecretKeys(ctx, "solace", "s", "")
		}},
		{"check: bad namespace", func(c *kube.Client) (runner.Result, error) {
			return c.CheckSecretKeys(ctx, bad, "s", "a")
		}},
		{"check: bad name", func(c *kube.Client) (runner.Result, error) {
			return c.CheckSecretKeys(ctx, "solace", bad, "a")
		}},
		{"value: bad namespace", func(c *kube.Client) (runner.Result, error) {
			_, res, err := c.SecretValue(ctx, bad, "s", "k")
			return res, err
		}},
		{"value: bad name", func(c *kube.Client) (runner.Result, error) {
			_, res, err := c.SecretValue(ctx, "solace", bad, "k")
			return res, err
		}},
		{"value: bad key", func(c *kube.Client) (runner.Result, error) {
			_, res, err := c.SecretValue(ctx, "solace", "s", bad)
			return res, err
		}},
		{"value: key with a space", func(c *kube.Client) (runner.Result, error) {
			_, res, err := c.SecretValue(ctx, "solace", "s", marker+" x")
			return res, err
		}},
		{"value: key that is a brace", func(c *kube.Client) (runner.Result, error) {
			_, res, err := c.SecretValue(ctx, "solace", "s", marker+"}")
			return res, err
		}},
		{"value: empty key", func(c *kube.Client) (runner.Result, error) {
			_, res, err := c.SecretValue(ctx, "solace", "s", "")
			return res, err
		}},
		{"value: key too long", func(c *kube.Client) (runner.Result, error) {
			_, res, err := c.SecretValue(ctx, "solace", "s", long)
			return res, err
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t, kube.Config{}, nil)
			res, err := tt.call(r.client)
			assertRefused(t, r, res, err)
			assertNoMarker(t, err)
		})
	}
}
