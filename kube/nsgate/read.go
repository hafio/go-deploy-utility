package nsgate

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/hafio/go-deploy-utility/containerart/workload"
	"github.com/hafio/go-deploy-utility/kube"
	"github.com/hafio/go-deploy-utility/runner"
)

// listTemplate is the go-template of Read's second call. When a template fails to execute,
// kubectl prints the raw objects, Secret values included, to stdout, so this one cannot
// fail on an absent field: it uses only range, with, `if eq` on a range key, printf "%q"
// and string constants, reaches .metadata fields only inside `with .metadata`, and holds no
// control character (a newline is {{"\n"}} and a tab {{"\t"}}).
//
// The first line is the top kind, then one line of tab-separated, %q-quoted values for
// each item, then the fixed last line `end`, so a cut answer is told from an empty
// namespace. An item is its apiVersion and kind, then marked groups: `n` with the name,
// uid and deletionTimestamp; `o` with the kind, name and uid of each owner; `a` with the
// value of the one annotation kubernetes.io/service-account.name; `t` with the top-level
// type. A value that is absent prints as %!q(<nil>), which the reader takes as empty. It
// never names data, stringData, binaryData or any other annotation.
const listTemplate = `{{printf "%q" .kind}}{{"\n"}}` +
	`{{range .items}}{{printf "%q" .apiVersion}}{{"\t"}}{{printf "%q" .kind}}` +
	`{{with .metadata}}{{"\t"}}n{{"\t"}}{{printf "%q" .name}}{{"\t"}}{{printf "%q" .uid}}` +
	`{{"\t"}}{{printf "%q" .deletionTimestamp}}` +
	`{{range .ownerReferences}}{{"\t"}}o{{"\t"}}{{printf "%q" .kind}}{{"\t"}}{{printf "%q" .name}}` +
	`{{"\t"}}{{printf "%q" .uid}}{{end}}` +
	`{{range $k, $v := .annotations}}{{if eq $k "kubernetes.io/service-account.name"}}` +
	`{{"\t"}}a{{"\t"}}{{printf "%q" $v}}{{end}}{{end}}{{end}}` +
	`{{with .type}}{{"\t"}}t{{"\t"}}{{printf "%q" .}}{{end}}{{"\n"}}{{end}}end{{"\n"}}`

// The API groups of the built-in rows of Listing.Occupants.
const (
	groupEvents  = "events.k8s.io"
	groupMetrics = "metrics.k8s.io"
)

// entry is one object of a listing: what the template prints of it, and no more. group is
// the API group of the apiVersion (empty for v1) and core says the apiVersion is v1; deleted
// is the deletionTimestamp, typ the top-level type and saName the annotation
// kubernetes.io/service-account.name.
type entry struct {
	group, kind, name, uid, deleted, typ, saName string
	core                                         bool
	owners                                       []ref
}

// Listing is what Read found in a namespace: the metadata of every object of every listable
// namespaced kind, and no value of any Secret or ConfigMap. It is opaque; its one use is
// Occupants. The zero value is "nothing read", which Occupants reports as no occupants, so
// a tool never builds a Listing itself: it keeps the namespace on any Read error.
type Listing struct{ items []entry }

// Read lists what is in the namespace ns, in two quiet calls (neither stream reaches the
// client's writers):
//
//   - `api-resources --verbs=list --namespaced -o name`: the listable namespaced kinds,
//     each line a kube.ValidResource, repeats dropped. No line, or one that is no resource
//     name, is runner.ErrUnanswered;
//   - `get <those kinds, comma-joined> -n <ns> --allow-missing-template-keys=true -o
//     go-template=<a constant template>`: the apiVersion, kind, name, uid, deletionTimestamp,
//     owners, the default service account's annotation and the type of every object. The
//     template names no Secret or ConfigMap value, so none leaves kubectl. A first line
//     that is not the quoted List, no last `end` line, a line that does not parse, or an
//     object with no kind or name is runner.ErrUnanswered, and the answer is never shown.
//
// ns is a DNS label, and a nil client or a bad ns is refused before anything runs
// (runner.ErrNotStarted, the value not shown). A command that did not run to a non-zero exit
// (never started, cancelled, or runner.Echo, which is runner.ErrUnanswered) returns the
// client's error unchanged. A command that exited non-zero, even after it printed
// something (kubectl prints what it could read when one kind is refused or one API group is
// down), is runner.ErrPartial, keeping the code and stderr: the listing is incomplete, so
// the namespace is kept.
//
// Any error returns the zero Listing, so a partial listing is never judged; the Result is
// that of the last call made. The answer is wiped on every path once parsed.
//
// The listing needs `list` on every listable namespaced kind in the one namespace, more
// than the delete itself, so run it only when Decide does not keep.
func Read(ctx context.Context, kc *kube.Client, ns string) (Listing, runner.Result, error) {
	if kc == nil {
		return Listing{}, notRun(), notStarted("get", errors.New("no kube client was given"))
	}
	if !workload.ValidDNSLabel(ns) {
		return Listing{}, notRun(), notStarted("get", errors.New("the namespace must be a DNS label: 1 to 63 "+
			"lower-case letters, digits and '-', starting and ending with a letter or digit (the value is "+
			"not shown)"))
	}
	q := kc.With(nil, nil)
	opts := kube.RunOptions{AnyExit: true}

	out, res, err := q.Output(ctx, []string{"api-resources", "--verbs=list", "--namespaced", "-o", "name"}, opts)
	if err != nil {
		return Listing{}, res, incomplete("api-resources", res, err)
	}
	kinds, err := parseKinds(out)
	if err != nil {
		return Listing{}, res, &runner.Error{Op: "api-resources", Kind: runner.ErrUnanswered, Err: err}
	}

	out, res, err = q.Output(ctx, []string{"get", strings.Join(kinds, ","), "-n", ns,
		"--allow-missing-template-keys=true", "-o", "go-template=" + listTemplate}, opts)
	defer clear(out)
	if err != nil {
		return Listing{}, res, incomplete("get", res, err)
	}
	items, ok := parseItems(out)
	if !ok {
		return Listing{}, res, &runner.Error{Op: "get", Kind: runner.ErrUnanswered,
			Err: errors.New("the answer is not the namespace listing (it is not shown), so what is in the " +
				"namespace is unknown, and the namespace is kept")}
	}
	return Listing{items: items}, res, nil
}

// incomplete turns the failure of a listing call into what Read returns. A command that
// did not run to a non-zero exit keeps the core's error; one that exited non-zero is
// runner.ErrPartial, keeping the code and stderr and wrapping the cause.
func incomplete(op string, res runner.Result, err error) error {
	var e *runner.Error
	if res.ExitCode <= 0 || !errors.As(err, &e) {
		return err
	}
	var cause error = e
	if e.Err != nil {
		cause = e.Err
	}
	return &runner.Error{Op: op, Kind: runner.ErrPartial, Code: e.Code, Stderr: e.Stderr,
		Err: fmt.Errorf("%s failed (%w): the namespace listing is incomplete, so the namespace is kept", op, cause)}
}

// parseKinds reads the answer of `api-resources -o name`: each non-empty trimmed line is a
// resource name, repeats are dropped and the order is kept. A line that is no resource
// name, or no line at all, is an error that shows neither.
func parseKinds(out []byte) ([]string, error) {
	var kinds []string
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if !kube.ValidResource(line) {
			return nil, errors.New("a line of the answer is not a resource name (the line is not shown), so " +
				"the kinds to list are unknown, and the namespace is kept")
		}
		if !slices.Contains(kinds, line) {
			kinds = append(kinds, line)
		}
	}
	if len(kinds) == 0 {
		return nil, errors.New("the answer names no resource, so the kinds to list are unknown, and the " +
			"namespace is kept")
	}
	return kinds, nil
}

// parseItems reads the answer of listTemplate. It is false for anything but the quoted
// List line, one line for each object, and the line `end`. It holds no copy of the answer
// but the values it parses, so the caller can wipe the bytes.
func parseItems(out []byte) ([]entry, bool) {
	lines := bytes.Split(bytes.TrimRight(out, "\r\n"), []byte{'\n'})
	if len(lines) < 2 || unquote(lines[0]) != "List" || string(lines[len(lines)-1]) != "end" {
		return nil, false
	}
	var items []entry
	for _, line := range lines[1 : len(lines)-1] {
		e, ok := parseItem(line)
		if !ok {
			return nil, false
		}
		items = append(items, e)
	}
	return items, true
}

// parseItem reads one object's line: apiVersion and kind, then marked groups. The object
// must have a kind and a name.
func parseItem(line []byte) (entry, bool) {
	f := bytes.Split(line, []byte{'\t'})
	if len(f) < 2 {
		return entry{}, false
	}
	var e entry
	e.group, e.core = splitVersion(unquote(f[0]))
	e.kind = unquote(f[1])
	for rest := f[2:]; len(rest) > 0; {
		var size int
		switch string(rest[0]) {
		case "n", "o":
			size = 3
		case "a", "t":
			size = 1
		default:
			return entry{}, false
		}
		if len(rest) < 1+size {
			return entry{}, false
		}
		marker, v := string(rest[0]), rest[1:1+size]
		rest = rest[1+size:]
		switch marker {
		case "n":
			e.name, e.uid, e.deleted = unquote(v[0]), unquote(v[1]), unquote(v[2])
		case "o":
			e.owners = append(e.owners, ref{Kind: unquote(v[0]), Name: unquote(v[1]), UID: unquote(v[2])})
		case "a":
			e.saName = unquote(v[0])
		case "t":
			e.typ = unquote(v[0])
		}
	}
	return e, e.kind != "" && e.name != ""
}

// unquote reads one %q-quoted value. What strconv.Unquote rejects, such as the
// %!q(<nil>) of an absent field, is absent: empty.
func unquote(f []byte) string {
	s, err := strconv.Unquote(string(f))
	if err != nil {
		return ""
	}
	return s
}

// splitVersion is the API group of an apiVersion, the part before the '/' and empty for
// v1, and whether the apiVersion is v1.
func splitVersion(apiVersion string) (group string, core bool) {
	if i := strings.IndexByte(apiVersion, '/'); i >= 0 {
		return apiVersion[:i], false
	}
	return "", apiVersion == "v1"
}

// notRun is the Result of a call that ran no command: no stdin and no exit code.
func notRun() runner.Result { return runner.Result{Stdin: -1, ExitCode: -1} }

// notStarted is a refusal that ran nothing: kind ErrNotStarted, code -1, the cause saying
// which rule refused the argument and never showing it.
func notStarted(op string, cause error) *runner.Error {
	return &runner.Error{Op: op, Kind: runner.ErrNotStarted, Code: -1, Err: cause}
}
