package nsgate

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"text/template"

	"github.com/hafio/go-deploy-utility/kube"
	"github.com/hafio/go-deploy-utility/runner/runnertest"
)

// rig is a kube.Client over a fake with two buffers as its writers, as kube's tests build
// one (that helper is in package kube_test and cannot be imported).
type rig struct {
	client *kube.Client
	fake   *runnertest.Fake
	stdout *bytes.Buffer
	stderr *bytes.Buffer
}

// newRig builds a Client over a fake that answers from script (nil answers every call with
// exit 0 and no output).
func newRig(t *testing.T, script func(int, runnertest.Call) runnertest.Reply) rig {
	t.Helper()
	r := rig{fake: &runnertest.Fake{Script: script}, stdout: &bytes.Buffer{}, stderr: &bytes.Buffer{}}
	c, err := kube.New(r.fake.Setup(r.stdout, r.stderr), kube.Config{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	r.client = c
	return r
}

// kubectl is the argv of a kubectl call.
func kubectl(tail ...string) []string { return append([]string{"kubectl"}, tail...) }

// kindsArgv is the argv of Read's first call.
func kindsArgv() []string {
	return kubectl("api-resources", "--verbs=list", "--namespaced", "-o", "name")
}

// getArgv is the argv of Read's second call for kinds (comma-joined) in ns.
func getArgv(kinds, ns string) []string {
	return kubectl("get", kinds, "-n", ns, "--allow-missing-template-keys=true", "-o",
		"go-template="+listTemplate)
}

// execTemplate runs the listing template over doc the way kubectl does: the JSON decoded
// into maps, missingkey=default and no function but the built-in ones. A failure here is
// the failure after which kubectl prints the raw objects.
func execTemplate(t *testing.T, doc string) string {
	t.Helper()
	var data map[string]interface{}
	if err := json.Unmarshal([]byte(doc), &data); err != nil {
		t.Fatalf("fixture is not JSON: %v", err)
	}
	tpl, err := template.New("list").Option("missingkey=default").Parse(listTemplate)
	if err != nil {
		t.Fatalf("the template does not parse: %v", err)
	}
	var out strings.Builder
	if err := tpl.Execute(&out, data); err != nil {
		t.Fatalf("the template failed on the fixture (kubectl would print the objects): %v", err)
	}
	return out.String()
}

// answers is a script that answers the two calls of Read: kinds for api-resources, and the
// template executed over doc for get.
func answers(t *testing.T, kinds, doc string) func(int, runnertest.Call) runnertest.Reply {
	t.Helper()
	out := execTemplate(t, doc)
	return func(_ int, c runnertest.Call) runnertest.Reply {
		if c.Argv[1] == "api-resources" {
			return runnertest.Reply{Stdout: kinds}
		}
		return runnertest.Reply{Stdout: out}
	}
}

// fx is one listing item as JSON: apiVersion (left out when empty), kind, name, then extra
// metadata or top-level fields as raw JSON fragments.
func fx(apiVersion, kind, name, metadata, top string) string {
	if apiVersion != "" {
		apiVersion = fmt.Sprintf(`"apiVersion": %q, `, apiVersion)
	}
	if metadata != "" {
		metadata = ", " + metadata
	}
	if top != "" {
		top = ", " + top
	}
	return fmt.Sprintf(`{%s"kind": %q, "metadata": {"name": %q%s}%s}`, apiVersion, kind, name, metadata, top)
}

// fxv1 is fx for a v1 object.
func fxv1(kind, name, metadata, top string) string { return fx("v1", kind, name, metadata, top) }

// occupantObjects reads doc (a List) through Read and returns its occupants.
func occupantObjects(t *testing.T, doc string, owned []kube.Object) []kube.Object {
	t.Helper()
	r := newRig(t, answers(t, "pods\nsecrets\n", doc))
	l, _, err := Read(t.Context(), r.client, "prod")
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	return l.Occupants(owned)
}

// occupantsOf is occupantObjects as kind/name, in order; it is nil for none.
func occupantsOf(t *testing.T, doc string, owned []kube.Object) []string {
	t.Helper()
	return strs(occupantObjects(t, doc, owned))
}

// withOwners is the metadata fragment of an object owned by each "Kind/name" given.
func withOwners(owners ...string) string {
	refs := make([]string, 0, len(owners))
	for _, o := range owners {
		k, n, _ := strings.Cut(o, "/")
		refs = append(refs, fmt.Sprintf(`{"kind": %q, "name": %q}`, k, n))
	}
	return `"ownerReferences": [` + strings.Join(refs, ", ") + `]`
}

// strs is objs as kind/name, in order; it is nil for none.
func strs(objs []kube.Object) []string {
	var out []string
	for _, o := range objs {
		out = append(out, o.String())
	}
	return out
}
