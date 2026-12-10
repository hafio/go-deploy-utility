package kube_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/kube"
	"github.com/hafio/go-deploy-utility/runner"
	"github.com/hafio/go-deploy-utility/runner/runnertest"
)

// TestClientGet: the argv is the builder's, the bytes come back as they are, and the options
// the method allows are written in their order.
func TestClientGet(t *testing.T) {
	for _, tt := range []struct {
		name string
		o    kube.GetOptions
		what []string
		want []string
	}{
		{"list in a namespace", kube.GetOptions{Namespace: "solace", Output: "wide"}, []string{"pods"},
			kc("get", "pods", "-n", "solace", "-o", "wide")},
		{"all namespaces outrank one", kube.GetOptions{Namespace: "solace", AllNamespaces: true, Output: "json"},
			[]string{"pods"}, kc("get", "pods", "--all-namespaces", "-o", "json")},
		{"no output", kube.GetOptions{}, []string{"nodes"}, kc("get", "nodes")},
		{"named, ignore not found", kube.GetOptions{Namespace: "n", IgnoreNotFound: true, Output: "name"},
			[]string{"configmap", "cm"}, kc("get", "configmap", "cm", "-n", "n", "--ignore-not-found", "-o", "name")},
		{"kind/name", kube.GetOptions{IgnoreNotFound: true, Output: "json"}, []string{"deployment/web"},
			kc("get", "deployment/web", "--ignore-not-found", "-o", "json")},
		{"jsonpath", kube.GetOptions{Output: "jsonpath={.items[*].metadata.name}"}, []string{"pods"},
			kc("get", "pods", "-o", "jsonpath={.items[*].metadata.name}")},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t, kube.Config{}, always(runnertest.Reply{Stdout: "a\nb"}))
			out, res, err := r.client.Get(context.Background(), tt.o, tt.what...)
			if err != nil {
				t.Fatalf("Get: %v", err)
			}
			if string(out) != "a\nb" {
				t.Errorf("out = %q, want the bytes as they are", out)
			}
			assertArgvs(t, r, res, tt.want)
		})
	}
}

// TestGetCarriesTheFlags: oc, the kubeconfig and the context come before the words.
func TestGetCarriesTheFlags(t *testing.T) {
	r := newRig(t, kube.Config{CLI: "oc", ContextFile: "/k/c", Context: "prod"}, nil)
	_, res, err := r.client.Get(context.Background(), kube.GetOptions{Namespace: "n"}, "pods")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	assertArgvs(t, r, res, []string{"oc", "--kubeconfig=/k/c", "--context=prod", "get", "pods", "-n", "n"})
}

// TestGetErrorKinds: a NotFound line is ErrNotFound, a Forbidden one ErrRefused, any other
// failure is plain; the stderr is kept, and an empty answer with exit 0 is no error.
func TestGetErrorKinds(t *testing.T) {
	ctx := context.Background()
	notFound := "Error from server (NotFound): configmaps \"x\" not found\n"
	r := newRig(t, kube.Config{}, always(runnertest.Reply{Stderr: notFound, Code: 1}))
	out, _, err := r.client.Get(ctx, kube.GetOptions{}, "configmap", "x")
	if !errors.Is(err, runner.ErrNotFound) || errors.Is(err, runner.ErrRefused) || asError(t, err).Stderr != notFound {
		t.Errorf("err = %v, want ErrNotFound with the stderr kept", err)
	}
	if len(out) != 0 {
		t.Errorf("out = %q, want none on a failure", out)
	}
	r = newRig(t, kube.Config{}, always(runnertest.Reply{Stderr: forbidden, Code: 1}))
	if _, _, err := r.client.Get(ctx, kube.GetOptions{}, "pods"); !errors.Is(err, runner.ErrRefused) {
		t.Errorf("err = %v, want ErrRefused", err)
	}
	r = newRig(t, kube.Config{}, always(runnertest.Reply{Stderr: "boom\n", Code: 1}))
	if _, _, err := r.client.Get(ctx, kube.GetOptions{}, "pods"); asError(t, err).Kind != nil {
		t.Errorf("err = %v, want the plain failure", err)
	}
	r = newRig(t, kube.Config{}, nil)
	if out, _, err := r.client.Get(ctx, kube.GetOptions{IgnoreNotFound: true}, "configmap", "x"); err != nil || len(out) != 0 {
		t.Errorf("Get = %q, %v, want an empty answer and a nil error", out, err)
	}
}

// TestGetRefuses: each refusal runs nothing, is ErrNotStarted, and never shows the value.
func TestGetRefuses(t *testing.T) {
	bad := marker + ";x"
	for _, tt := range []struct {
		name string
		o    kube.GetOptions
		what []string
	}{
		{"no word", kube.GetOptions{}, nil},
		{"word with a shell character", kube.GetOptions{}, []string{"pods", bad}},
		{"word with a space", kube.GetOptions{}, []string{"pods", marker + " x"}},
		{"word with a control character", kube.GetOptions{}, []string{marker + "\n"}},
		{"word that is a flag", kube.GetOptions{}, []string{"pods", "-" + marker}},
		{"empty word", kube.GetOptions{}, []string{""}},
		{"output outside the list", kube.GetOptions{Output: "yaml" + marker}, []string{"pods"}},
		{"output jsonpath with a control character", kube.GetOptions{Output: "jsonpath={." + marker + "}\n"}, []string{"pods"}},
		{"output custom-columns", kube.GetOptions{Output: "custom-columns=" + marker}, []string{"pods"}},
		{"selector", kube.GetOptions{Selector: "app=" + marker}, []string{"pods"}},
		{"ignore not found on a list", kube.GetOptions{IgnoreNotFound: true}, []string{"pods"}},
		{"ignore not found on a list in json", kube.GetOptions{IgnoreNotFound: true, Output: "json"}, []string{"pods"}},
		{"a secret as json", kube.GetOptions{Output: "json"}, []string{"secret", marker}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t, kube.Config{}, nil)
			out, res, err := r.client.Get(context.Background(), tt.o, tt.what...)
			assertRefused(t, r, res, err)
			assertNoMarker(t, err)
			if out != nil {
				t.Errorf("out = %q, want nil", out)
			}
		})
	}
	t.Run("the selector refusal points to Pods", func(t *testing.T) {
		r := newRig(t, kube.Config{}, nil)
		_, _, err := r.client.Get(context.Background(), kube.GetOptions{Selector: "app=x"}, "pods")
		if err == nil || !strings.Contains(err.Error(), "Pods") {
			t.Errorf("err = %v, want it to say that the pods of a workload come from Pods", err)
		}
	})
}

// TestGetRefusesSecretJSON: a Secret is read only with -o name, in every spelling: alone,
// in either case, with a version or a group, in a comma list, before a '/', or as one of
// several words; the refusal runs nothing. -o name is allowed for each of them, and a word
// that only starts like the kind is no Secret.
func TestGetRefusesSecretJSON(t *testing.T) {
	spellings := [][]string{
		{"secret"}, {"secrets"}, {"Secret"}, {"SECRETS"}, {"secrets.v1"}, {"secret.v1.core"},
		{"pods,secrets"}, {"secrets,pods"}, {"pods,Secret.v1,nodes"}, {"secret/x"}, {"Secrets/x"},
		{"secrets.v1/x"}, {"pods", "secret"}, {"secret", "x"}, {"secrets", "a", "b"},
	}
	for _, what := range spellings {
		for _, out := range []string{"", "json", "wide", "jsonpath={.data}"} {
			t.Run(what[0]+"/"+out, func(t *testing.T) {
				r := newRig(t, kube.Config{}, nil)
				_, res, err := r.client.Get(context.Background(), kube.GetOptions{Output: out}, what...)
				assertRefused(t, r, res, err)
			})
		}
		t.Run(what[0]+"/name", func(t *testing.T) {
			r := newRig(t, kube.Config{}, nil)
			_, res, err := r.client.Get(context.Background(), kube.GetOptions{Output: "name"}, what...)
			if err != nil {
				t.Fatalf("Get(-o name): %v", err)
			}
			assertArgvs(t, r, res, append(append(kc("get"), what...), "-o", "name"))
		})
	}
	for _, what := range [][]string{{"secretstore.example.com"}, {"mysecret/x"}, {"pods/secret"}, {"secretary"},
		{"pods,configmaps"}, {"configmap", "secrets-config"}} {
		r := newRig(t, kube.Config{}, nil)
		if _, _, err := r.client.Get(context.Background(), kube.GetOptions{Output: "json"}, what...); err != nil {
			t.Errorf("Get(%q, json) = %v, want it allowed", what, err)
		}
	}
}
