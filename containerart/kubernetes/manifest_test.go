package kubernetes_test

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/containerart/kubernetes"
	"github.com/hafio/go-deploy-utility/containerart/workload"
	"github.com/hafio/go-deploy-utility/containerart/writer"
	"github.com/hafio/go-deploy-utility/goldentest"
)

// TestRenderGolden: each of the seventeen fixtures is written to its file byte for byte, twice
// to the same bytes, the stream ends in exactly one LF, has LF line ends, and holds one
// "---" line between its documents and none before the first or after the last.
func TestRenderGolden(t *testing.T) {
	for _, g := range goldens() {
		got := string(g.output(t))
		if err := goldentest.File(filepath.Join("testdata", g.name+".golden"), []byte(got), false); err != nil {
			t.Error(err)
		}
		if again := string(g.output(t)); again != got {
			t.Errorf("%s: a second write gave other bytes", g.name)
		}
		if !strings.HasSuffix(got, "\n") || strings.HasSuffix(got, "\n\n") || strings.Contains(got, "\r") {
			t.Errorf("%s: want LF line ends and exactly one final LF", g.name)
		}
		if n := strings.Count(got, "\n---\n"); n != g.docs-1 || strings.HasPrefix(got, "---") {
			t.Errorf("%s: %d separators, want %d and none first", g.name, n, g.docs-1)
		}
	}
}

// TestRenderConfigsAreSecrets: no golden holds a configMap volume or a ConfigMap document, and a
// config volume is a secret volume of mode 0400 beside a mount by subPath, readOnly.
func TestRenderConfigsAreSecrets(t *testing.T) {
	var mounted bool
	for _, g := range goldens() {
		out := string(g.output(t))
		for _, key := range []string{"configMap:", "kind: ConfigMap"} {
			if strings.Contains(out, key) {
				t.Errorf("%s: the stream holds %q", g.name, key)
			}
		}
		if strings.Contains(out, "subPath:") {
			mounted = true
			if !strings.Contains(out, "        secret:\n          secretName: ") || !strings.Contains(out, "          defaultMode: 0400\n") {
				t.Errorf("%s: a subPath mount without a secret volume of mode 0400:\n%s", g.name, out)
			}
		}
	}
	if !mounted {
		t.Error("no golden mounts a config by subPath")
	}
}

// TestRenderOrderAndJoin: the given order is kept, documents are joined with one "---"
// line, a single document has none, and a manifest with no document is refused.
func TestRenderOrderAndJoin(t *testing.T) {
	ns := func(name string) kubernetes.Doc { return kubernetes.Namespace{Meta: meta(name, "")} }
	m := kubernetes.Manifest{Owner: connectorIdentity(), Docs: []kubernetes.Doc{ns("zeta"), ns("alpha"), ns("mid")}}
	out := text(t, m)
	z, a, mid := strings.Index(out, `name: "zeta"`), strings.Index(out, `name: "alpha"`), strings.Index(out, `name: "mid"`)
	if !(z >= 0 && z < a && a < mid) {
		t.Errorf("documents are not in the given order (zeta %d, alpha %d, mid %d):\n%s", z, a, mid, out)
	}
	if n := strings.Count(out, "\n---\n"); n != 2 {
		t.Errorf("%d separators for three documents, want 2", n)
	}
	if single := text(t, one(ns("only"))); strings.Contains(single, "---") {
		t.Errorf("a single document carries a separator:\n%s", single)
	}
	for name, docs := range map[string][]kubernetes.Doc{"nil list": nil, "empty list": {}} {
		err := refuse(t, name, kubernetes.Manifest{Owner: connectorIdentity(), Docs: docs})
		if !strings.Contains(err.Error(), "has no document") {
			t.Errorf("%s: err = %v, want it to say there is no document", name, err)
		}
	}
}

// TestRenderCollectsEveryProblem: an owner, a Secret with no data, a nil document, a
// repeated Namespace and a custom body the writer refuses are reported together, one per
// line and in document order, and errors.As reaches a *workload.FieldError and a
// *writer.Error.
func TestRenderCollectsEveryProblem(t *testing.T) {
	m := kubernetes.Manifest{
		Docs: []kubernetes.Doc{
			kubernetes.Secret{Meta: meta("creds", "ns")},
			nil,
			kubernetes.Namespace{Meta: meta("ns", "")},
			kubernetes.Namespace{Meta: meta("ns", "")},
			kubernetes.Custom{Meta: meta("w", "ns"), APIVersion: "example.com/v1", Kind: "Widget", Spec: writer.Map()},
		},
	}
	err := refuse(t, "five problems", m)
	got := errLines(err)
	for i, prefix := range []string{
		"kubernetes: owner: ",
		`kubernetes: Secret "creds": data: `,
		"kubernetes: docs[1]: ",
		`kubernetes: Namespace "ns": docs[3] repeats docs[2]`,
		`kubernetes: Widget "w": spec: `,
	} {
		if len(got) != 5 || !strings.HasPrefix(got[i], prefix) {
			t.Fatalf("line %d of the error is not %q; the error is:\n%v", i, prefix, err)
		}
	}
	var f *workload.FieldError
	var w *writer.Error
	if !errors.As(err, &f) || !errors.As(err, &w) {
		t.Errorf("errors.As reaches a FieldError: %v, a writer.Error: %v, want both", errors.As(err, &f), errors.As(err, &w))
	}
}

// TestRenderErrorPrefix: every problem names its document as the settled form says: kind
// and quoted name, kind alone when the name failed its check (and the name is not shown),
// owner, and docs[N] for a nil document.
func TestRenderErrorPrefix(t *testing.T) {
	badName := "Bad_" + marker
	for _, c := range []struct {
		name string
		m    kubernetes.Manifest
		want string
	}{
		{"owner", kubernetes.Manifest{Docs: []kubernetes.Doc{okSecret(meta("s", "ns"))}}, "kubernetes: owner: identity.tool: is empty"},
		{"nil document", one(nil), "kubernetes: docs[0]: is nil"},
		{"named", one(kubernetes.Secret{Meta: meta("creds", "ns")}), `kubernetes: Secret "creds": data: is empty`},
		{"bad name", one(okSecret(meta(badName, "ns"))), "kubernetes: Secret: name: must be a DNS subdomain"},
		{"TLS", one(kubernetes.TLSSecret{Meta: meta("tls", "ns")}), `kubernetes: Secret "tls": cert: is empty`},
		{"custom kind not shown", one(kubernetes.Custom{Meta: meta("w", "ns"), APIVersion: "example.com/v1", Kind: marker}),
			`kubernetes: Custom "w": kind: must be an upper-camel kind name`},
		{"custom name not shown", one(kubernetes.Custom{Meta: meta(badName, "ns"), APIVersion: "example.com/v1", Kind: marker}),
			"kubernetes: Custom: name: must be a DNS subdomain"},
		{"raw", one(kubernetes.Raw{APIVersion: "v1", Kind: "bad kind", Name: "n"}), `kubernetes: Raw "n": kind: must be an upper-camel`},
	} {
		err := refuse(t, c.name, c.m)
		if first := errLines(err)[0]; !strings.HasPrefix(first, c.want) {
			t.Errorf("%s: first line = %q, want it to start with %q", c.name, first, c.want)
		}
		if strings.Contains(err.Error(), badName) {
			t.Errorf("%s: the bad name was shown: %v", c.name, err)
		}
	}
}

// TestRenderDuplicates: two documents of one kind, namespace and name are refused and
// name both by index; the same name in two namespaces, or under two kinds, is accepted;
// a cluster-wide kind repeats by name alone; a Namespace and a Raw Namespace repeat.
func TestRenderDuplicates(t *testing.T) {
	pv := func(name string) kubernetes.Doc {
		return kubernetes.PersistentVolume{Meta: meta(name, ""), Storage: "1Gi", NFSServer: "nfs1", NFSPath: "/x"}
	}
	manifest := func(docs ...kubernetes.Doc) kubernetes.Manifest {
		return kubernetes.Manifest{Owner: connectorIdentity(), Docs: docs}
	}
	for _, c := range []struct {
		name string
		m    kubernetes.Manifest
		want string
	}{
		{"two Secrets", manifest(okSecret(meta("s", "ns")), okSecret(meta("t", "ns")), okSecret(meta("s", "ns"))),
			`kubernetes: Secret "s": docs[2] repeats docs[0]`},
		{"a Secret and a ConfigSecret", manifest(okSecret(meta("s", "ns")),
			kubernetes.ConfigSecret{Meta: meta("s", "ns"), Configs: aConfigs()[:1]}),
			`kubernetes: Secret "s": docs[1] repeats docs[0]`},
		{"two PersistentVolumes", manifest(pv("a"), pv("a")), `kubernetes: PersistentVolume "a": docs[1] repeats docs[0]`},
		{"a Namespace and a vendor Namespace", manifest(rawNamespace(), kubernetes.Namespace{Meta: meta(operatorNS, "")}),
			`docs[1] repeats docs[0]`},
	} {
		err := refuse(t, c.name, c.m)
		if !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, want it to contain %q", c.name, err, c.want)
		}
	}
	for _, m := range []kubernetes.Manifest{
		manifest(okSecret(meta("s", "one")), okSecret(meta("s", "two"))),
		manifest(okSecret(meta("s", "ns")), kubernetes.ConfigSecret{Meta: meta("c", "ns"), Configs: aConfigs()[:1]}),
	} {
		render(t, m)
	}
}

// TestRenderRefusesNeverEchoesFreeText: the marker rides in a Secret key and value, a
// registry password, a config Secret text, an annotation key and value, a custom body scalar,
// a custom kind and api version, a Raw text and name, an NFS server, and a Service
// selector, port and type; every refusal is built around it and none echoes it (refuse
// asserts that), nor the whole input.
func TestRenderRefusesNeverEchoesFreeText(t *testing.T) {
	good := meta("n", "ns")
	annotated := good
	annotated.Annotations = []kubernetes.Annotation{{Key: "bad key " + marker, Value: "v\x00" + marker}}
	for _, c := range []struct {
		name string
		d    kubernetes.Doc
	}{
		{"secret key", kubernetes.Secret{Meta: good, Data: map[string][]byte{"bad key " + marker: []byte(marker)}}},
		{"secret name", kubernetes.Secret{Meta: meta("Bad "+marker, "Bad "+marker), Data: map[string][]byte{"k": []byte(marker)}}},
		{"annotations", kubernetes.Secret{Meta: annotated, Data: map[string][]byte{"k": []byte(marker)}}},
		{"tls", kubernetes.TLSSecret{Meta: meta("t", "ns"), Cert: []byte(marker)}},
		{"registry", kubernetes.RegistrySecret{Meta: good, Username: "u:" + marker, Password: marker + "\x00"}},
		{"config text", kubernetes.ConfigSecret{Meta: good, Configs: []workload.Config{
			{Name: "c", Target: "x/" + marker, Content: "a\rb " + marker}}}},
		{"config key", kubernetes.ConfigSecret{Meta: good, Configs: []workload.Config{
			{Name: "c", Target: "/etc/" + marker + " x", Content: marker}}}},
		{"volume", kubernetes.PersistentVolume{Meta: meta("v", ""), Storage: marker, NFSServer: marker + " x", NFSPath: marker}},
		{"claim", kubernetes.PersistentVolumeClaim{Meta: good, Storage: marker, VolumeName: "Bad " + marker}},
		{"service", kubernetes.Service{Meta: good, Type: marker, Selector: map[string]string{"bad key " + marker: marker},
			Ports: []kubernetes.ServicePort{{Name: "Bad " + marker, Port: 80, TargetPort: 80, Protocol: marker}}}},
		{"custom scalar", kubernetes.Custom{Meta: good, APIVersion: marker, Kind: "Widget",
			Spec: writer.Map(writer.KV("bad key", writer.Str(marker)), writer.KV("empty", writer.Map()))}},
		{"custom kind", kubernetes.Custom{Meta: good, APIVersion: "example.com/v1", Kind: marker}},
		{"raw text", kubernetes.Raw{APIVersion: "v1", Kind: "Other", Name: "n",
			Text: []byte("apiVersion: v1\nkind: Mismatch\ndata: " + marker + "\n---\n")}},
		{"raw name", kubernetes.Raw{APIVersion: "v1", Kind: "Other", Name: "bad name " + marker, Namespace: "Bad " + marker}},
	} {
		name := c.name
		err := refuse(t, name, one(c.d))
		if strings.Contains(err.Error(), "bad key") || strings.Contains(err.Error(), "Bad ") {
			t.Errorf("%s: the error echoed a refused name or key: %v", name, err)
		}
	}
}
