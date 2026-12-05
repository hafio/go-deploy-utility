package kubernetes_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/containerart/kubernetes"
	"github.com/hafio/go-deploy-utility/containerart/writer"
)

// widget is a custom resource with the body spec.
func widget(spec writer.Node) kubernetes.Custom {
	return kubernetes.Custom{Meta: meta("w", "ns"), APIVersion: "example.com/v1", Kind: "Widget", Spec: spec}
}

// TestCustomBody: the tree is written under spec with its numbers bare and its text quoted;
// apiVersion and kind are quoted; an empty or missing body is refused as the writer says.
func TestCustomBody(t *testing.T) {
	spec := writer.Map(
		writer.KV("count", writer.Int(3)),
		writer.KV("enabled", writer.Bool(true)),
		writer.KV("mode", writer.Str("fast")),
		writer.KV("list", writer.Seq(writer.Str("a"), writer.Str("b"))),
	)
	got := text(t, one(widget(spec)))
	want := "apiVersion: \"example.com/v1\"\nkind: \"Widget\"\n"
	if !strings.HasPrefix(got, want) {
		t.Errorf("apiVersion and kind are not written first and quoted:\n%s", got)
	}
	body := "spec:\n  count: 3\n  enabled: true\n  mode: \"fast\"\n  list:\n    - \"a\"\n    - \"b\"\n"
	if !strings.HasSuffix(got, body) {
		t.Errorf("the body is not the tree of the fixture:\n%s", got)
	}
	for name, spec := range map[string]writer.Node{"empty map": writer.Map(), "no body": nil} {
		err := refuse(t, name, one(widget(spec)))
		var w *writer.Error
		if !strings.Contains(err.Error(), `kubernetes: Widget "w": spec`) || !errors.As(err, &w) {
			t.Errorf("%s: err = %v, want a writer error under spec", name, err)
		}
	}
}

// typedKindNames are the kinds M types, built or not, as the R5 plan lists them: the six of
// this part, the seven workload kinds and the eleven others of K6.
func typedKindNames() []string {
	return []string{
		"Namespace", "Secret", "ConfigMap", "PersistentVolume", "PersistentVolumeClaim", "Service",
		"Deployment", "StatefulSet", "ReplicaSet", "DaemonSet", "Job", "CronJob", "Pod",
		"Ingress", "NetworkPolicy", "PodDisruptionBudget", "HorizontalPodAutoscaler", "ServiceAccount", "Role",
		"RoleBinding", "ResourceQuota", "LimitRange", "PriorityClass", "StorageClass",
	}
}

// TestCustomRefusesTypedKinds: every kind M types, built or not, and CustomResourceDefinition,
// ClusterRole and ClusterRoleBinding are refused, and the kind is shown, being a fixed word.
func TestCustomRefusesTypedKinds(t *testing.T) {
	kinds := append(typedKindNames(), "CustomResourceDefinition", "ClusterRole", "ClusterRoleBinding")
	for _, kind := range kinds {
		c := widget(writer.Map(writer.KV("a", writer.Int(1))))
		c.Kind = kind
		err := refuse(t, kind, one(c))
		if !strings.Contains(err.Error(), `kind "`+kind+`": is `) {
			t.Errorf("%s: err = %v, want the kind shown and refused", kind, err)
		}
	}
	if !slices.Contains(kinds, "Deployment") || len(kinds) != 27 {
		t.Errorf("the refused list holds %d kinds, want 27 (24 typed and three never modelled)", len(kinds))
	}
}

// TestCustomGrammar: the api version is group/version or a version, the group a DNS
// subdomain and the version a lower-case label that starts with a letter; the kind is an
// upper-camel name of at most 63 letters and digits. Nothing refused is shown.
func TestCustomGrammar(t *testing.T) {
	spec := writer.Map(writer.KV("a", writer.Int(1)))
	with := func(apiVersion, kind string) kubernetes.Manifest {
		c := widget(spec)
		c.APIVersion, c.Kind = apiVersion, kind
		return one(c)
	}
	for _, v := range []string{"pubsubplus.solace.com/v1beta1", "example.com/v1", "v1", "example.com/stable", "a.b.c/v2alpha1"} {
		render(t, with(v, "Widget"))
	}
	for _, k := range []string{"Widget", "W", "W" + strings.Repeat("a", 62), "PubSubPlusEventBroker", "Kind2"} {
		render(t, with("example.com/v1", k))
	}
	for _, v := range []string{"", "Example.com/v1", "example.com/", "/v1", "example.com/V1", "example.com/1v", "example.com/v1/x",
		"a b/v1", "example.com/v" + marker + "_", marker + "/", "1"} {
		err := refuse(t, "api version "+v, with(v, "Widget"))
		if !strings.Contains(err.Error(), "apiVersion: must be group/version") {
			t.Errorf("api version %q: err = %v, want the apiVersion refusal", v, err)
		}
	}
	for _, k := range []string{"", "widget", "Wid get", "Wid-get", "W" + strings.Repeat("a", 63), "1Widget", "Wid\u00e9"} {
		err := refuse(t, "kind "+k, with("example.com/v1", k))
		if !strings.Contains(err.Error(), "kind: must be an upper-camel kind name") {
			t.Errorf("kind %q: err = %v, want the kind refusal", k, err)
		}
	}
}

// rawDoc is a Raw whose text is given, for a Namespace-less kind.
func rawDoc(text string) kubernetes.Raw {
	return kubernetes.Raw{APIVersion: "v1", Kind: "Thing", Name: "t", Text: []byte(text)}
}

// TestRawText: the text is written as given, with a final newline added when it has none;
// a nested kind line, quotes and a trailing comment on the top-level lines are read; an
// empty text, a document marker, no or two apiVersion or kind lines, a mismatch and an
// invalid character are refused, and the text is never echoed.
func TestRawText(t *testing.T) {
	for _, in := range []string{
		"apiVersion: v1\nkind: Thing\nmetadata:\n  name: t\n",
		"apiVersion: v1\nkind: Thing",
		"apiVersion: \"v1\"  # core\nkind: 'Thing'\nspec:\n  kind: Other\n  apiVersion: v2\n",
		"# leading comment\napiVersion: v1\nkind: Thing\nnote: a---b ...x\n",
		"apiVersion: v1\nkind: Thing\ndata: |\n  ---x\n  ...y\n",
	} {
		got := text(t, one(rawDoc(in)))
		if want := strings.TrimSuffix(in, "\n") + "\n"; got != want {
			t.Errorf("Raw text %q written as %q, want %q", in, got, want)
		}
	}
	for _, c := range []struct {
		name, text, want string
	}{
		{"empty", "", "text: is empty"},
		{"separator", "apiVersion: v1\nkind: Thing\n---\n" + marker + "\n", "text: line 3 starts or ends a YAML document"},
		{"separator with a comment", "apiVersion: v1\nkind: Thing\n--- # next\n", "text: line 3 starts"},
		{"document end", "apiVersion: v1\nkind: Thing\n...\n", "text: line 3 starts"},
		{"no apiVersion", "kind: Thing\n", "text: holds 0 apiVersion lines at column 0"},
		{"two kinds", "apiVersion: v1\nkind: Thing\nkind: Thing\n", "text: holds 2 kind lines at column 0"},
		{"other apiVersion", "apiVersion: v2\nkind: Thing\n", "text: its apiVersion line differs"},
		{"other kind", "apiVersion: v1\nkind: Other " + marker + "\n", "text: its kind line differs"},
		{"indented only", "  apiVersion: v1\n  kind: Thing\n", "text: holds 0 apiVersion lines"},
		{"carriage return", "apiVersion: v1\r\nkind: Thing\r\n", "text: byte offset"},
		{"control character", "apiVersion: v1\nkind: Thing\nx: \x00" + marker + "\n", "text: byte offset"},
	} {
		err := refuse(t, c.name, one(rawDoc(c.text)))
		if !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, want it to contain %q", c.name, err, c.want)
		}
	}
}

// TestRawInRender: a Raw carries no label and no annotation among owned documents, is
// joined to them with one separator, and its name, namespace and kind take the vendor
// grammar.
func TestRawInRender(t *testing.T) {
	m := kubernetes.Manifest{Owner: connectorIdentity(), Docs: []kubernetes.Doc{okSecret(meta("s", "ns")), rawServiceAccount("ns")}}
	got := text(t, m)
	raw := string(rawServiceAccount("ns").Text)
	if !strings.HasSuffix(got, "\n---\n"+raw) || strings.Count(got, "deploy.solace.com/lib") != 1 {
		t.Errorf("the Raw is not the last document as given, or carries ownership:\n%s", got)
	}
	vendor := rawDoc("apiVersion: v1\nkind: Thing\n")
	vendor.Name = "system:node-proxier.v1_x"
	render(t, one(vendor))
	for _, name := range []string{"", ".", "..", "a b", "a/b", "a%b", strings.Repeat("a", 254), "caf\u00e9"} {
		vendor.Name = name
		err := refuse(t, "name "+name, one(vendor))
		if !strings.Contains(err.Error(), "name: must be 1 to 253 letters") || strings.Contains(err.Error(), "a/b") {
			t.Errorf("name %q: err = %v, want the vendor name refusal without the name", name, err)
		}
	}
	vendor.Name, vendor.Namespace = "t", "Bad_"+marker
	if err := refuse(t, "namespace", one(vendor)); !strings.Contains(err.Error(), "namespace: must be a DNS label") {
		t.Errorf("err = %v, want the namespace refusal", err)
	}
	vendor.Namespace, vendor.Kind = "kube-system", "Thing"
	render(t, one(vendor))
}
