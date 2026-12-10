package nsgate

import (
	"strings"
	"testing"
)

// TestDecideTable: every row of the table, all eight combinations of the three facts.
func TestDecideTable(t *testing.T) {
	for _, c := range []struct {
		f    Facts
		want Action
	}{
		{Facts{NoPrompt: true, DeleteNamespace: true, Terminal: true}, Delete},
		{Facts{NoPrompt: true, DeleteNamespace: true}, Delete},
		{Facts{NoPrompt: true, Terminal: true}, Keep},
		{Facts{NoPrompt: true}, Keep},
		{Facts{DeleteNamespace: true, Terminal: true}, Ask},
		{Facts{Terminal: true}, Ask},
		{Facts{DeleteNamespace: true}, Keep},
		{Facts{}, Keep},
	} {
		got, reason := Decide(c.f)
		if got != c.want {
			t.Errorf("Decide(%+v) = %v, want %v", c.f, got, c.want)
		}
		if (got == Keep) != (reason != "") {
			t.Errorf("Decide(%+v) = %v with reason %q, want a reason for a Keep and for nothing else", c.f, got, reason)
		}
	}
}

// TestDecideReasonsNameBothFlags: a Keep says in one sentence which flags delete the
// namespace, so the operator is told what to pass.
func TestDecideReasonsNameBothFlags(t *testing.T) {
	for name, f := range map[string]Facts{
		"--no-prompt alone": {NoPrompt: true, Terminal: true},
		"no terminal":       {},
	} {
		_, reason := Decide(f)
		for _, flag := range []string{"--no-prompt", "--delete-namespace"} {
			if !strings.Contains(reason, flag) {
				t.Errorf("%s: reason = %q, want it to name %s", name, reason, flag)
			}
		}
		if strings.ContainsAny(reason, "\r\n") {
			t.Errorf("%s: reason = %q, want one line", name, reason)
		}
	}
	if _, reason := Decide(Facts{NoPrompt: true}); !strings.Contains(reason, "alone never deletes") {
		t.Errorf("reason = %q, want --no-prompt alone named as never deleting", reason)
	}
	if _, reason := Decide(Facts{}); !strings.Contains(reason, "no terminal") {
		t.Errorf("reason = %q, want the missing terminal named", reason)
	}
}

// TestDecideZeroActionIsKeep: the zero Action keeps the namespace, so a gate that forgot to
// set one never deletes.
func TestDecideZeroActionIsKeep(t *testing.T) {
	var a Action
	if a != Keep {
		t.Errorf("the zero Action = %v, want Keep", a)
	}
	if Keep == Delete || Keep == Ask || Delete == Ask {
		t.Errorf("Keep, Delete and Ask = %d, %d, %d, want three different values", Keep, Delete, Ask)
	}
}

// TestDeleteNamespaceName: the bare flag name, as confirm.NoPromptName is for --no-prompt.
func TestDeleteNamespaceName(t *testing.T) {
	if DeleteNamespaceName != "delete-namespace" {
		t.Errorf("DeleteNamespaceName = %q, want delete-namespace", DeleteNamespaceName)
	}
}

// TestDeleteProbeFor: the delete of the one namespace, named, and with no namespace of its
// own, which rbac asks in the namespace itself.
func TestDeleteProbeFor(t *testing.T) {
	p := DeleteProbeFor("prod")
	if p.Verb != "delete" || p.Resource != "namespaces" || p.Name != "prod" || p.Namespace != "" ||
		p.Subresource != "" || p.AllNamespaces {
		t.Errorf("DeleteProbeFor = %+v", p)
	}
}
