package nsgate

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/kube"
	"github.com/hafio/go-deploy-utility/runner"
	"github.com/hafio/go-deploy-utility/runner/runnertest"
)

// The seven TestNamespaceOccupants tests below carry solace-cnt-scripts's tests of the
// same names (internal/k8s/namespace_test.go), each over Read and Listing.Occupants. Where
// that tool's premise has no equivalent here the test says so.

// tokenSecret is the default service account's token Secret.
func tokenSecret() string {
	return fxv1("Secret", "default-token-x7k2p", `"annotations": {"kubernetes.io/service-account.name": "default"}`,
		`"type": "kubernetes.io/service-account-token"`)
}

// TestNamespaceOccupantsDiscountsWhatKubernetesPutsThere is the test without which the
// prompt could never appear at all: the default ServiceAccount, the kube-root-ca.crt
// ConfigMap and the default service account's token Secret are in every namespace, so
// counting any means no namespace is ever empty.
func TestNamespaceOccupantsDiscountsWhatKubernetesPutsThere(t *testing.T) {
	got := occupantsOf(t, listing(fxv1("ServiceAccount", "default", "", ""),
		fxv1("ConfigMap", "kube-root-ca.crt", "", ""), tokenSecret()), nil)
	if len(got) != 0 {
		t.Errorf("occupants = %v, want empty: a namespace holding only what Kubernetes puts in every "+
			"namespace is empty, or the prompt never appears at all", got)
	}
}

// TestNamespaceOccupantsIgnoresClusterPolicyObjects: a LimitRange or ResourceQuota is
// stamped on by cluster policy without anyone asking, and an Event is only a record, so
// none keeps a namespace.
func TestNamespaceOccupantsIgnoresClusterPolicyObjects(t *testing.T) {
	got := occupantsOf(t, listing(fxv1("LimitRange", "mem-default", "", ""), fxv1("ResourceQuota", "compute", "", ""),
		fxv1("Event", "something.17", "", ""), fx("events.k8s.io/v1", "Event", "something.17", "", "")), nil)
	if len(got) != 0 {
		t.Errorf("occupants = %v, want empty", got)
	}
}

// TestNamespaceOccupantsReportsRealOccupants covers the branch that keeps the namespace:
// another team's objects count, named as lower-case kind/name.
func TestNamespaceOccupantsReportsRealOccupants(t *testing.T) {
	got := occupantsOf(t, listing(fx("apps/v1", "Deployment", "someone-elses-app", "", ""),
		fxv1("Secret", "their-token", "", `"type": "Opaque"`), fxv1("ServiceAccount", "default", "", "")), nil)
	if want := "deployment/someone-elses-app,secret/their-token"; strings.Join(got, ",") != want {
		t.Errorf("occupants = %v, want %s", got, want)
	}
}

// TestNamespaceOccupantsDiscountsTheBrokerAndWhatItOwns: the broker custom resource is the
// root of what the operator builds, so its StatefulSet, Pods and Service (ownerReferences,
// followed to the end) are the deployment's own leftovers, and so are the Secrets the tool
// builds. Another team's Deployment in the same namespace still keeps it. The tool passes
// the custom resource and the Secret as owned objects, here as kube.Object values.
func TestNamespaceOccupantsDiscountsTheBrokerAndWhatItOwns(t *testing.T) {
	owned := []kube.Object{{Kind: "PubSubPlusEventBroker", Name: "dev-broker"}, {Kind: "Secret", Name: "dev-broker-admin"}}
	const crd = "pubsubplus.solace.com/v1beta1"
	got := occupantsOf(t, listing(
		fx(crd, "PubSubPlusEventBroker", "dev-broker", "", ""),
		fx("apps/v1", "StatefulSet", "dev-broker-pubsubplus-p", withOwners("PubSubPlusEventBroker/dev-broker"), ""),
		fxv1("Pod", "dev-broker-pubsubplus-p-0", withOwners("StatefulSet/dev-broker-pubsubplus-p"), ""),
		fxv1("Service", "dev-broker-pubsubplus", withOwners("PubSubPlusEventBroker/dev-broker"), ""),
		fxv1("Secret", "dev-broker-admin", "", `"type": "Opaque"`),
		fx("apps/v1", "Deployment", "someone-elses-app", "", ""),
	), owned)
	if want := []string{"deployment/someone-elses-app"}; !slices.Equal(got, want) {
		t.Errorf("occupants = %v, want only the foreign Deployment", got)
	}

	// A second broker's objects are not this one's: its Pod names another root.
	got = occupantsOf(t, listing(
		fx(crd, "PubSubPlusEventBroker", "other-broker", "", ""),
		fxv1("Pod", "other-broker-pubsubplus-p-0", withOwners("StatefulSet/other-broker-pubsubplus-p"), ""),
	), owned)
	if len(got) != 2 {
		t.Errorf("occupants = %v, want a second broker's objects to keep the namespace", got)
	}
}

// TestNamespaceOccupantsErrorMeansOccupied is the safety direction stated directly: being
// unable to see what is in a namespace, or to read the answer, is not permission to delete
// it. Here the error says the namespace is kept and the Listing is the zero value, so a
// caller that checks the error first has nothing to misjudge. (The B test also wanted the
// namespace's name in the text; the value of a refusal is never shown here.)
func TestNamespaceOccupantsErrorMeansOccupied(t *testing.T) {
	r := newRig(t, func(_ int, c runnertest.Call) runnertest.Reply {
		if c.Argv[1] == "api-resources" {
			return runnertest.Reply{Stdout: "pods\nsecrets\n"}
		}
		return runnertest.Reply{Stderr: forbidden, Code: 1}
	})
	l, _, err := Read(context.Background(), r.client, "solace")
	if !errors.Is(err, runner.ErrPartial) || !strings.Contains(err.Error(), "kept") {
		t.Errorf("a failed enumeration: err = %v, want ErrPartial saying the namespace is kept", err)
	}
	assertZero(t, l)

	r = newRig(t, func(_ int, c runnertest.Call) runnertest.Reply {
		if c.Argv[1] == "api-resources" {
			return runnertest.Reply{Stdout: "pods\n"}
		}
		return runnertest.Reply{Stdout: "NAME  READY\npod/x  1/1\n"}
	})
	l, _, err = Read(context.Background(), r.client, "solace")
	if !errors.Is(err, runner.ErrUnanswered) || !strings.Contains(err.Error(), "kept") {
		t.Errorf("an answer that is not the listing: err = %v, want ErrUnanswered saying the namespace is kept", err)
	}
	assertZero(t, l)
}

// TestNamespaceOccupantsSkipsWhenTheRunnerAnswersNothing: Echo and a silent runner return
// no listing at all. B reports that as a skipped check with no error; here it is an error
// (runner.ErrUnanswered) and the zero Listing, so the caller keeps the namespace all the
// same, and nothing reads as an empty namespace.
func TestNamespaceOccupantsSkipsWhenTheRunnerAnswersNothing(t *testing.T) {
	var echoed strings.Builder
	c, err := kube.New(runner.Setup{Runner: runner.Echo{W: &echoed}}, kube.Config{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	l, _, err := Read(context.Background(), c, "solace")
	if !errors.Is(err, runner.ErrUnanswered) {
		t.Errorf("Echo: err = %v, want ErrUnanswered", err)
	}
	assertZero(t, l)

	r := newRig(t, nil)
	l, _, err = Read(context.Background(), r.client, "solace")
	if !errors.Is(err, runner.ErrUnanswered) {
		t.Errorf("a silent runner: err = %v, want ErrUnanswered", err)
	}
	assertZero(t, l)
}

// TestNamespaceOccupantsAsksOneQuestion pins the calls themselves. B asks one call over a
// fixed kind list, as JSON; here the first call discovers the listable kinds (so custom
// kinds are seen) and the second reads them with a template, never as JSON, so no Secret
// value leaves kubectl, and never with --ignore-not-found, with which kubectl prints
// nothing at all for an empty list. Two calls, not one, is M's equivalent.
func TestNamespaceOccupantsAsksOneQuestion(t *testing.T) {
	r := newRig(t, answers(t, "configmaps\nsecrets\npods\n", listing()))
	if _, _, err := Read(context.Background(), r.client, "solace"); err != nil {
		t.Fatalf("Read: %v", err)
	}
	calls := r.fake.Calls()
	if len(calls) != 2 {
		t.Fatalf("made %d calls, want exactly 2", len(calls))
	}
	if !slices.Equal(calls[0].Argv, kindsArgv()) || !slices.Equal(calls[1].Argv, getArgv("configmaps,secrets,pods", "solace")) {
		t.Errorf("argvs = %q and %q", calls[0].Argv, calls[1].Argv)
	}
	for _, c := range calls {
		for _, a := range c.Argv {
			if strings.Contains(a, "json") || a == "--ignore-not-found" {
				t.Errorf("argv %q holds %q", c.Argv[:3], a)
			}
		}
	}
}

// TestListingOccupantsRows: each row of the built-in list leaves an object out, and each is
// held to its API group, so the same kind and name in another group counts.
func TestListingOccupantsRows(t *testing.T) {
	const deleted = `"deletionTimestamp": "2026-12-10T01:00:00Z"`
	const token = "kubernetes.io/service-account-token"
	sa := func(name string) string {
		return `"annotations": {"kubernetes.io/service-account.name": "` + name + `"}`
	}
	for _, c := range []struct {
		name string
		item string
		want []string
	}{
		{"a terminating object", fx("apps/v1", "Deployment", "d", deleted, ""), nil},
		{"a v1 Event", fxv1("Event", "e", "", ""), nil},
		{"an events.k8s.io Event", fx("events.k8s.io/v1", "Event", "e", "", ""), nil},
		{"an Event of a custom group", fx("example.com/v1", "Event", "e", "", ""), []string{"event/e"}},
		{"an Event with no apiVersion", fx("", "Event", "e", "", ""), []string{"event/e"}},
		{"a v1 LimitRange", fxv1("LimitRange", "l", "", ""), nil},
		{"a LimitRange of a custom group", fx("example.com/v1", "LimitRange", "l", "", ""), []string{"limitrange/l"}},
		{"a v1 ResourceQuota", fxv1("ResourceQuota", "q", "", ""), nil},
		{"a ResourceQuota of a custom group", fx("example.com/v1", "ResourceQuota", "q", "", ""),
			[]string{"resourcequota/q"}},
		{"kube-root-ca.crt", fxv1("ConfigMap", "kube-root-ca.crt", "", ""), nil},
		{"another ConfigMap", fxv1("ConfigMap", "kube-root-ca.crt-copy", "", ""), []string{"configmap/kube-root-ca.crt-copy"}},
		{"a custom ConfigMap kube-root-ca.crt", fx("example.com/v1", "ConfigMap", "kube-root-ca.crt", "", ""),
			[]string{"configmap/kube-root-ca.crt"}},
		{"the default ServiceAccount", fxv1("ServiceAccount", "default", "", ""), nil},
		{"another ServiceAccount", fxv1("ServiceAccount", "builder", "", ""), []string{"serviceaccount/builder"}},
		{"the default token", fxv1("Secret", "t", sa("default"), `"type": "`+token+`"`), nil},
		{"another account's token", fxv1("Secret", "t", sa("builder"), `"type": "`+token+`"`), []string{"secret/t"}},
		{"a default-annotated Secret of another type", fxv1("Secret", "t", sa("default"), `"type": "Opaque"`),
			[]string{"secret/t"}},
		{"a token with no annotation", fxv1("Secret", "t", "", `"type": "`+token+`"`), []string{"secret/t"}},
		{"a PodMetrics", fx("metrics.k8s.io/v1beta1", "PodMetrics", "p", "", ""), nil},
		{"a PodMetrics of another group", fx("example.com/v1", "PodMetrics", "p", "", ""), []string{"podmetrics/p"}},
		{"a v1 PodMetrics", fxv1("PodMetrics", "p", "", ""), []string{"podmetrics/p"}},
	} {
		if got := occupantsOf(t, listing(c.item), nil); !slices.Equal(got, c.want) {
			t.Errorf("%s: occupants = %v, want %v", c.name, got, c.want)
		}
	}
}

// TestListingOccupantsEndpoints: an Endpoints follows its Service. It is left out when the
// Service is in owned (listed or not) or is listed and left out itself, and it counts when
// no such Service does.
func TestListingOccupantsEndpoints(t *testing.T) {
	app := []kube.Object{{Kind: "Deployment", Name: "app"}}
	svc := []kube.Object{{Kind: "Service", Name: "web"}}
	for _, c := range []struct {
		name  string
		items []string
		owned []kube.Object
		want  []string
	}{
		{"an owned Service that is not listed", []string{fxv1("Endpoints", "web", "", "")}, svc, nil},
		{"an owned Service that is listed", []string{fxv1("Service", "web", "", ""), fxv1("Endpoints", "web", "", "")}, svc, nil},
		{"a listed Service left out by the chain",
			[]string{fxv1("Service", "web", withOwners("Deployment/app"), ""), fxv1("Endpoints", "web", "", "")}, app, nil},
		{"a Service that counts", []string{fxv1("Service", "db", "", ""), fxv1("Endpoints", "db", "", "")}, app,
			[]string{"endpoints/db", "service/db"}},
		{"no such Service", []string{fxv1("Service", "web", withOwners("Deployment/app"), ""),
			fxv1("Endpoints", "orphan", "", "")}, app, []string{"endpoints/orphan"}},
		{"a Service in another group", []string{fx("example.com/v1", "Service", "web", "", ""),
			fxv1("Endpoints", "web", "", "")}, nil, []string{"endpoints/web", "service/web"}},
		{"an Endpoints of another group", []string{fx("example.com/v1", "Endpoints", "web", "", "")}, svc,
			[]string{"endpoints/web"}},
	} {
		if got := occupantsOf(t, listing(c.items...), c.owned); !slices.Equal(got, c.want) {
			t.Errorf("%s: occupants = %v, want %v", c.name, got, c.want)
		}
	}
}

// TestListingOccupantsOwnedInAnyGroup: an owned object is left out by kind (any case) and
// name whatever its API group, and what it owns goes with it.
func TestListingOccupantsOwnedInAnyGroup(t *testing.T) {
	got := occupantsOf(t, listing(
		fx("apps/v1", "Deployment", "web", `"uid": "d1"`, ""),
		fx("extensions/v1beta1", "Deployment", "web", "", ""),
		fx("apps/v1", "ReplicaSet", "web-1", `"uid": "r1", "ownerReferences": [{"kind": "Deployment", "name": "web", "uid": "d1"}]`, ""),
		fxv1("Pod", "web-1-x", `"ownerReferences": [{"kind": "ReplicaSet", "name": "web-1", "uid": "r1"}]`, ""),
		fxv1("Pod", "stray", "", ""),
	), []kube.Object{{Kind: "deployment", Name: "web"}})
	if want := []string{"pod/stray"}; !slices.Equal(got, want) {
		t.Errorf("occupants = %v, want %v", got, want)
	}
}

// TestListingOccupantsRepeatsAndOrder: the same kind and name listed under two API groups
// counts once; the result is sorted by kind/name, then by the kind as written; and the Kind
// of an Object is the kind as listed.
func TestListingOccupantsRepeatsAndOrder(t *testing.T) {
	got := occupantObjects(t, listing(
		fxv1("Pod", "a", "", ""),
		fx("networking.k8s.io/v1", "Ingress", "x", "", ""),
		fx("extensions/v1beta1", "Ingress", "x", "", ""),
		fx("example.com/v1", "ingress", "x", "", ""),
		fx("apps/v1", "Deployment", "b", "", ""),
		fxv1("ConfigMap", "a", "", ""),
		fxv1("Event", "e", "", ""),
		fx("events.k8s.io/v1", "Event", "e", "", ""),
	), nil)
	want := []kube.Object{{Kind: "ConfigMap", Name: "a"}, {Kind: "Deployment", Name: "b"},
		{Kind: "Ingress", Name: "x"}, {Kind: "ingress", Name: "x"}, {Kind: "Pod", Name: "a"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("occupants = %v, want %v", got, want)
	}
}

// TestListingOccupantsNilOwned: with no owned objects a deployment's own leftovers count
// too, and so does what they own.
func TestListingOccupantsNilOwned(t *testing.T) {
	got := occupantsOf(t, listing(fx("apps/v1", "Deployment", "web", `"uid": "d1"`, ""),
		fx("apps/v1", "ReplicaSet", "web-1", `"ownerReferences": [{"kind": "Deployment", "name": "web", "uid": "d1"}]`, "")), nil)
	if want := []string{"deployment/web", "replicaset/web-1"}; !slices.Equal(got, want) {
		t.Errorf("occupants = %v, want %v", got, want)
	}
}

// TestListingOccupantsZeroListing: nothing read is no occupant, with or without owned
// objects; it is why a caller checks Read's error first.
func TestListingOccupantsZeroListing(t *testing.T) {
	for _, owned := range [][]kube.Object{nil, {{Kind: "Deployment", Name: "web"}}} {
		if got := (Listing{}).Occupants(owned); len(got) != 0 {
			t.Errorf("Listing{}.Occupants(%v) = %v, want none", owned, got)
		}
	}
}
