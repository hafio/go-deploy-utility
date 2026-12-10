package kube_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/kube"
	"github.com/hafio/go-deploy-utility/runner/runnertest"
)

// TestClientMissingNamespace: the shipped wording, with the Client's own program and the
// flags its commands carry in the `create namespace` line, and the refusal wrapped.
func TestClientMissingNamespace(t *testing.T) {
	cause := errors.New("not allowed to create namespaces in the cluster")
	for _, tt := range []struct {
		name string
		cfg  kube.Config
		want string
	}{
		{"no flags", kube.Config{}, "kubectl create namespace solace"},
		{"oc", kube.Config{CLI: "oc"}, "oc create namespace solace"},
		{"kubeconfig", kube.Config{ContextFile: "/k/c"}, "kubectl --kubeconfig=/k/c create namespace solace"},
		{"context", kube.Config{Context: "prod"}, "kubectl --context=prod create namespace solace"},
		{"all", kube.Config{CLI: "oc", ContextFile: "/k/c", Context: "prod"},
			"oc --kubeconfig=/k/c --context=prod create namespace solace"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			err := newRig(t, tt.cfg, nil).client.MissingNamespace("solace", cause)
			if !errors.Is(err, cause) {
				t.Errorf("the refusal must be wrapped: %v", err)
			}
			for _, want := range []string{`namespace "solace" does not exist`, "may not create it", tt.want} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("err = %v, want it to say %q", err, want)
				}
			}
		})
	}
}

// TestClientMissingNamespaceAfterPin: a pinned Client words the command with the context it
// found, as its commands carry it.
func TestClientMissingNamespaceAfterPin(t *testing.T) {
	r := newRig(t, kube.Config{}, always(runnertest.Reply{Stdout: "found\n"}))
	pinned, _, err := r.client.Pin(context.Background())
	if err != nil {
		t.Fatalf("Pin: %v", err)
	}
	got := pinned.MissingNamespace("solace", errors.New("no")).Error()
	if !strings.Contains(got, "kubectl --context=found create namespace solace") {
		t.Errorf("err = %q, want the pinned context in the create line", got)
	}
}
