package kube_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/kube"
)

// podsRow is one case of TestPodsOf: the pods given are the ones the workload is
// expected to keep, in the order of want.
type podsRow struct {
	desc string
	kind string
	name string
	pods []string
	want []string
}

// TestPodsOf: each kind keeps the names of its own shape and nothing else, and the result is
// sorted. A Deployment's pods are not another workload's (myapp against myapp-web and the
// reverse), a StatefulSet's are not a Deployment's, an indexed Job and a CronJob keep their
// digits, a segment of another alphabet or a final segment of another length does not fit,
// and an empty input keeps nothing.
func TestPodsOf(t *testing.T) {
	const hash17, hash16 = "0123456789abcdefg", "0123456789abcdef"
	n40 := strings.Repeat("n", 40)
	long := n40 + "." + strings.Repeat("m", 30) // 71 characters
	rows := []podsRow{
		{"deployment fits", "deployment", "myapp",
			[]string{"myapp-7d9f8c6b5-x2k4q", "myapp-7d9f8c6b5-abcde", "other-7d9f8c6b5-abcde"},
			[]string{"myapp-7d9f8c6b5-abcde", "myapp-7d9f8c6b5-x2k4q"}},
		{"deployment, wrong final length", "deployment", "myapp",
			[]string{"myapp-7d9f8c6b5-abcd", "myapp-7d9f8c6b5-abcdef", "myapp-7d9f8c6b5-"}, nil},
		{"deployment, upper case in a segment", "deployment", "myapp",
			[]string{"myapp-7D9f8c6b5-abcde", "myapp-7d9f8c6b5-abcdE", "myapp-7d9f_c6b5-abcde"}, nil},
		{"deployment, no hash", "deployment", "myapp", []string{"myapp--abcde", "myapp-7d9f8c6b5"}, nil},
		{"deployment myapp-web pods asked as myapp", "deployment", "myapp",
			[]string{"myapp-web-7d9f8c6b5-x2k4q"}, nil},
		{"deployment myapp pods asked as myapp-web", "deployment", "myapp-web",
			[]string{"myapp-7d9f8c6b5-x2k4q"}, nil},
		{"deployment myapp-web pods asked as myapp-web", "deployment", "myapp-web",
			[]string{"myapp-web-7d9f8c6b5-x2k4q"}, []string{"myapp-web-7d9f8c6b5-x2k4q"}},
		{"daemonset myapp-web pod fits a deployment myapp by shape", "deployment", "myapp",
			[]string{"myapp-web-abcde"}, []string{"myapp-web-abcde"}},
		{"statefulset fits", "statefulset", "myapp",
			[]string{"myapp-0", "myapp-12", "myapp-web-0", "myapp-", "myapp-a", "myapp-1-2", "myapp"},
			[]string{"myapp-0", "myapp-12"}},
		{"statefulset pod asked as a deployment", "deployment", "myapp", []string{"myapp-0", "myapp-12"}, nil},
		{"deployment pod asked as a statefulset", "statefulset", "myapp", []string{"myapp-7d9f8c6b5-abcde"}, nil},
		{"statefulset is never cut", "statefulset", long, []string{long + "-0", long + "-x"}, []string{long + "-0"}},
		{"daemonset fits", "daemonset", "myapp",
			[]string{"myapp-abcde", "myapp-7d9f8c6b5-abcde", "myapp-abcd", "myapp-ABCDE", "myapp-abc-e"},
			[]string{"myapp-abcde"}},
		{"replicaset fits", "replicaset", "myapp-7d9f8c6b5",
			[]string{"myapp-7d9f8c6b5-abcde", "myapp-7d9f8c6b5-abcdef"}, []string{"myapp-7d9f8c6b5-abcde"}},
		{"replicaset does not keep its deployment's name", "replicaset", "myapp",
			[]string{"myapp-7d9f8c6b5-abcde"}, nil},
		{"job fits", "job", "myapp", []string{"myapp-abcde", "myapp-abcd"}, []string{"myapp-abcde"}},
		{"indexed job fits", "job", "myapp",
			[]string{"myapp-3-abcde", "myapp-x-abcde", "myapp-3-4-abcde", "myapp--abcde"}, []string{"myapp-3-abcde"}},
		{"cronjob fits", "cronjob", "myapp",
			[]string{"myapp-28391822-abcde", "myapp-abcde", "myapp-x1-abcde", "myapp-12", "myapp-2839-abcd"},
			[]string{"myapp-28391822-abcde"}},
		{"cronjob, non-digit middle", "cronjob", "myapp", []string{"myapp-7d9f8c6b5-abcde"}, nil},
		{"63 characters, cut inside or right after the hash, no final dash", "deployment", n40,
			[]string{n40 + "-" + hash17 + "xyz12"}, []string{n40 + "-" + hash17 + "xyz12"}},
		{"63 characters, whole with the final dash", "deployment", n40,
			[]string{n40 + "-" + hash16 + "-xyz12"}, []string{n40 + "-" + hash16 + "-xyz12"}},
		{"63 characters, the cut leaves a dash and no hash", "deployment", n40,
			[]string{n40 + "-" + strings.Repeat("-", 17) + "xyz12", n40 + "--" + hash16 + "xyz12"}, nil},
		{"63 characters, cut inside the name", "daemonset", long,
			[]string{(long + "-")[:58] + "abcde"}, []string{(long + "-")[:58] + "abcde"}},
		{"63 characters, cut inside the name, other head", "daemonset", long,
			[]string{(long + "-")[:57] + "xabcde"}, nil},
		{"63 characters, cut right after the name's dash", "deployment", strings.Repeat("a", 57),
			[]string{strings.Repeat("a", 57) + "-fghij"}, []string{strings.Repeat("a", 57) + "-fghij"}},
		{"63 characters, last five upper case", "deployment", n40,
			[]string{n40 + "-" + hash17 + "XYZ12"}, nil},
		{"63 characters, a dash in the last five", "deployment", n40,
			[]string{n40 + "-" + hash17 + "xy-12"}, nil},
		{"63 characters, cut in the digits of a cronjob", "cronjob", n40,
			[]string{n40 + "-12345678901234567abcde", n40 + "-1234567890123456aabcde"},
			[]string{n40 + "-12345678901234567abcde"}},
		{"63 characters, cut in the digits of an indexed job", "job", n40,
			[]string{n40 + "-12345678901234567abcde"}, []string{n40 + "-12345678901234567abcde"}},
		{"62 characters that fit only if cut", "daemonset", strings.Repeat("a", 60),
			[]string{strings.Repeat("a", 62)}, nil},
		{"63 characters of the same name are cut", "daemonset", strings.Repeat("a", 60),
			[]string{strings.Repeat("a", 63)}, []string{strings.Repeat("a", 63)}},
		{"63 characters of another workload are not a cut of this name", "deployment", "myapp",
			[]string{"other-" + strings.Repeat("b", 52) + "abcde"}, nil},
		{"64 characters never fit", "deployment", n40,
			[]string{n40 + "-" + hash17 + "xyz12z"}, nil},
		{"result is sorted", "statefulset", "myapp",
			[]string{"myapp-2", "myapp-10", "myapp-1"}, []string{"myapp-1", "myapp-10", "myapp-2"}},
		{"empty input", "deployment", "myapp", []string{}, nil},
		{"nil input", "statefulset", "myapp", nil, nil},
	}
	for _, r := range rows {
		got, err := kube.PodsOf(r.kind, r.name, r.pods)
		if err != nil {
			t.Errorf("%s: PodsOf refused: %v", r.desc, err)
			continue
		}
		if !slices.Equal(got, r.want) {
			t.Errorf("%s: PodsOf(%q, %q, %q) = %q, want %q", r.desc, r.kind, r.name, r.pods, got, r.want)
		}
	}
}

// TestPodsOfRefusals: a kind outside the six words and a name that is not a subdomain are
// refused with no pod kept, and the message names the rule and does not show the value.
func TestPodsOfRefusals(t *testing.T) {
	pods := []string{"myapp-0"}
	for _, r := range []struct{ desc, kind, name, shown, want string }{
		{"unknown kind", "Deploy-MARKER", "myapp", "Deploy-MARKER", "deployment, statefulset, daemonset, replicaset, job and cronjob"},
		{"empty kind", "", "myapp", "", "deployment, statefulset, daemonset, replicaset, job and cronjob"},
		{"upper-case kind", "Deployment", "myapp", "Deployment", "use one of those words"},
		{"bad name", "deployment", "Bad_MARKER", "Bad_MARKER", "DNS-1123 subdomain"},
		{"empty name", "statefulset", "", "", "DNS-1123 subdomain"},
		{"name with a flag", "job", "-MARKER", "-MARKER", "DNS-1123 subdomain"},
	} {
		got, err := kube.PodsOf(r.kind, r.name, pods)
		if err == nil {
			t.Errorf("%s: PodsOf accepted, want a refusal", r.desc)
			continue
		}
		if len(got) != 0 {
			t.Errorf("%s: a refusal returned %q, want none", r.desc, got)
		}
		if !strings.Contains(err.Error(), r.want) {
			t.Errorf("%s: err = %q, want it to hold %q", r.desc, err, r.want)
		}
		if r.shown != "" && strings.Contains(err.Error(), r.shown) {
			t.Errorf("%s: err = %q shows the value given", r.desc, err)
		}
	}
}
