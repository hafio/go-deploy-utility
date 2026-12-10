// Package rbac asks kubectl whether this identity may do something before a tool
// does it (`auth can-i`), and reads the answer the way solmq-conn-util and
// solace-util both do: the last line is the verdict, a refusal is told apart from no
// answer at all, and a refusal says what to ask for.
//
// Run asks the question on a kube.Client and reads the answer; CanI and Check build the
// command and read the result for a caller that runs it itself.
//
// A tool probes only what it is about to write, and only what that write needs: the
// lowest permission that does the job. A step taken only for convenience is not
// probed as a requirement, and a refusal of one is a warning, never a failure.
package rbac

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/hafio/go-deploy-utility/charset"
	"github.com/hafio/go-deploy-utility/kube"
	"github.com/hafio/go-deploy-utility/runner"
)

// Probe is one permission question: may this identity Verb the Resource (a plural
// resource name, such as deployments or namespaces), optionally the one object Name
// or its Subresource (log, exec), in Namespace. AllNamespaces asks cluster-wide, as
// does any cluster-scoped resource, with one exception: a probe of namespaces that
// names one (Name) is asked in that namespace, since the API server gives a request on
// namespaces/<name> the namespace <name>, and --all-namespaces asks about every
// namespace and so refuses an identity that may act on this one alone.
type Probe struct {
	Verb, Resource, Subresource, Name, Namespace string
	AllNamespaces                                bool
}

// what is the resource as a message names it: resource[/name][/subresource].
func (p Probe) what() string {
	s := p.Resource
	if p.Name != "" {
		s += "/" + p.Name
	}
	if p.Subresource != "" {
		s += "/" + p.Subresource
	}
	return s
}

// String is the permission as a message names it, such as "get pods/log" or
// "bind clusterroles/operator-role".
func (p Probe) String() string { return p.Verb + " " + p.what() }

// namedNamespace reports whether the probe is about one named namespace (the resource
// namespaces, in any case, with a Name), which is asked in that namespace.
func (p Probe) namedNamespace() bool {
	return strings.EqualFold(p.Resource, "namespaces") && p.Name != ""
}

// clusterWide reports whether the question is asked of the whole cluster: a
// cluster-wide or cluster-scoped one, except a probe of one named namespace, which is
// asked in that namespace (the API server gives namespaces/<name> the namespace <name>,
// and --all-namespaces asks about every namespace).
func (p Probe) clusterWide() bool {
	return !p.namedNamespace() && (p.AllNamespaces || ClusterScoped(p.Resource))
}

// where is where the permission applies, and the kind of binding that grants it
// there. A role binding cannot grant anything outside its own namespace, so a
// cluster-wide question names a cluster role binding. A named namespace is asked in
// itself, so it names that namespace and a role binding.
func (p Probe) where() (where, binding string) {
	switch {
	case p.namedNamespace():
		return fmt.Sprintf("namespace %q", p.Name), "role binding"
	case p.clusterWide():
		return "the cluster", "cluster role binding"
	case p.Namespace != "":
		return fmt.Sprintf("namespace %q", p.Namespace), "role binding"
	}
	return "the current namespace", "role binding"
}

// ClusterScoped reports whether resource (a plural resource name, in any case) lives
// outside every namespace. A namespace on such a question is at best ignored and at
// worst fails with a NotFound that has nothing to do with the permission. A probe
// of one named namespace is the exception, and is asked in that namespace (see Probe).
func ClusterScoped(resource string) bool {
	switch strings.ToLower(resource) {
	case "customresourcedefinitions", "namespaces", "nodes", "clusterroles", "clusterrolebindings",
		"storageclasses", "persistentvolumes":
		return true
	}
	return false
}

// CanI asks the question: `auth can-i <verb> <resource>[/<name>] [--subresource
// <s>]`, then --all-namespaces for a cluster-wide question, else -n <namespace>, or
// nothing for the context's namespace. The subresource is a flag because
// `pods/log` would read as a pod named log. base is the guarded kubectl argv, and
// it is copied.
//
// A probe of namespaces that names one is asked in that namespace, `auth can-i <verb>
// namespaces/<name> -n <name>`, not cluster-wide: the API server gives a request on
// namespaces/<name> the namespace <name>, and --all-namespaces asks about every
// namespace. Replaced by Run.
func CanI(base []string, p Probe) runner.Cmd {
	return runner.Cmd{Argv: append(append(make([]string, 0, len(base)+8), base...), probeArgs(p)...)}
}

// probeArgs is the argv of the question after the program: see CanI for its shape. Run
// and CanI both write it, so the two cannot drift.
func probeArgs(p Probe) []string {
	target := p.Resource
	if p.Name != "" {
		target += "/" + p.Name
	}
	args := []string{"auth", "can-i", p.Verb, target}
	if p.Subresource != "" {
		args = append(args, "--subresource", p.Subresource)
	}
	switch {
	case p.namedNamespace():
		args = append(args, "-n", p.Name)
	case p.clusterWide():
		args = append(args, "--all-namespaces")
	case p.Namespace != "":
		args = append(args, "-n", p.Namespace)
	}
	return args
}

// Answer is the verdict in can-i's stdout: its last non-empty line, trimmed, so a
// warning printed above it, or a CRLF, does not hide it. "" when there is none.
func Answer(out string) string {
	lines := strings.Split(out, "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		if line := strings.TrimSpace(lines[i]); line != "" {
			return line
		}
	}
	return ""
}

// Refused reports whether answer is a refusal, in any of kubectl's three spellings:
// "no", "no - <reason>" and "no (<evaluation error>)". Something that merely starts
// with "no", such as "no such host", is not one.
func Refused(answer string) bool {
	return answer == "no" || strings.HasPrefix(answer, "no - ") || strings.HasPrefix(answer, "no (")
}

// Verdict reads a probe without failing on it, for a caller choosing between two
// paths: allowed when the probe exited 0 and answered yes; answered when the API
// server gave a verdict at all. kubectl exits 1 on a refusal, so a refusal counts as
// answered whatever the exit status.
func Verdict(stdout string, runErr error) (allowed, answered bool) {
	a := Answer(stdout)
	switch {
	case runErr == nil && a == "yes":
		return true, true
	case Refused(a):
		return false, true
	}
	return false, false
}

// RefusedError is a refusal the API server actually answered: this is RBAC, not a
// login problem. Find it with errors.As; it also answers errors.Is(err,
// runner.ErrRefused).
type RefusedError struct {
	Probe  Probe
	Answer string
}

// Is reports whether target is runner.ErrRefused, the kind of a refusal.
func (e *RefusedError) Is(target error) bool { return target == runner.ErrRefused }

func (e *RefusedError) Error() string {
	where, binding := e.Probe.where()
	return fmt.Sprintf("not allowed to %s in %s (auth can-i answered %q): ask a cluster admin for a %s "+
		"granting %s on %s there, or select a context that has it, then re-run",
		e.Probe, where, e.Answer, binding, e.Probe.Verb, e.Probe.what())
}

// Check turns a probe's result into nil, or an error that says what to do. Pass
// stdout alone (runner.Split or runner.Output), since a warning on stderr after the
// verdict would otherwise hide it, and stderr when it was captured ("" when it already
// reached the terminal).
//
// A refusal is a *RefusedError. No verdict at all (an expired login, no context, an
// unreachable server) wraps runErr with kubectl's own words and the login hint. An
// exit 0 without "yes" means a wrapper changed the output, and is refused rather than
// taken for a permission nobody confirmed. Replaced by Run, which shares its wording.
func Check(p Probe, stdout, stderr string, runErr error) error {
	a := Answer(stdout)
	switch {
	case runErr == nil && a == "yes":
		return nil
	case Refused(a):
		return &RefusedError{Probe: p, Answer: a}
	case runErr != nil:
		said := ""
		if s := strings.TrimSpace(stderr); s != "" {
			said = "\n" + s
		}
		return noVerdict(p, runErr, said)
	}
	return unreadable(p, a)
}

// loginHint is the advice that ends the error of a probe nobody answered.
const loginHint = "  log in or select a working context first (kubectl: `kubectl config use-context <context>`; " +
	"OpenShift: `oc login <server>`), or point the configured command at the right profile"

// noVerdict is the error of a probe that gave no verdict: cause (kubectl's own error,
// wrapped), said (its stderr after a newline, or "") and the login hint.
func noVerdict(p Probe, cause error, said string) error {
	where, _ := p.where()
	return fmt.Errorf("cannot check permission to %s in %s: %w%s\n%s", p, where, cause, said, loginHint)
}

// unreadable is the error of an exit 0 whose answer is not yes: a wrapper changed the
// output.
func unreadable(p Probe, answer string) error {
	return fmt.Errorf("could not read the answer to `auth can-i %s` (got %q); if the configured command "+
		"wraps kubectl, make sure it passes stdout through unchanged", p, answer)
}

// opRun is the Op of every error Run builds itself.
const opRun = "auth can-i"

// Run asks the question through kc, reads the verdict and says what to do: `auth can-i
// <verb> <resource>[/<name>] [--subresource <s>]`, then --all-namespaces for a
// cluster-wide question, else -n <namespace>, or nothing for the context's namespace; a
// probe of one named namespace is asked in it (see CanI). kubectl prints the verdict on
// stdout and exits 1 on "no", so the run keeps stdout on a non-zero exit. Neither stream
// reaches a writer: the verdict is read here and kubectl's last stderr line stays in the
// error.
//
// Refused before anything runs, as a *runner.Error of kind runner.ErrNotStarted with code
// -1 and the value never shown: a nil kc; a Verb that is not lower-case ASCII letters; a
// Resource that fails kube.ValidResource; a Name that is set and fails charset.CheckValue,
// holds a '/' or starts with '-'; a Subresource that is set and is not lower-case ASCII
// letters; a Namespace that is set and fails kube.ValidLabel.
//
// The verdict is the last non-empty line of stdout (Answer):
//   - nil for an exit 0 that answered yes;
//   - a *RefusedError for a refusal (Refused), whatever the exit code; it also answers
//     errors.Is(err, runner.ErrRefused);
//   - the client's error unchanged when the command did not run to a non-zero exit: it
//     never started, the context ended, or the runner only echoes (runner.ErrUnanswered);
//   - a *runner.Error of kind runner.ErrUnanswered for a command that exited non-zero with
//     no verdict (an expired login, an unreachable server), keeping the code and stderr,
//     whatever kind the client gave the failure, worded as Check words it with the login
//     hint;
//   - a *runner.Error of kind runner.ErrUnanswered for an exit 0 that is not yes.
//
// runner.ErrNoContext is not promised: kubectl has no dependable wording for it here.
//
// Least privilege: the question needs only the right to create a self subject access
// review, which every authenticated identity has.
func Run(ctx context.Context, kc *kube.Client, p Probe) (runner.Result, error) {
	notRun := runner.Result{Stdin: -1, ExitCode: -1}
	if err := checkProbe(kc, p); err != nil {
		return notRun, err
	}
	out, res, err := kc.With(nil, nil).Output(ctx, probeArgs(p), kube.RunOptions{AnyExit: true})
	a := Answer(string(out))
	switch {
	case err == nil && a == "yes":
		return res, nil
	case Refused(a):
		return res, &RefusedError{Probe: p, Answer: a}
	case err != nil:
		if res.ExitCode <= 0 {
			return res, err
		}
		e := &runner.Error{Op: opRun, Kind: runner.ErrUnanswered, Code: res.ExitCode}
		cause := err
		var ce *runner.Error
		if errors.As(err, &ce) {
			e.Code, e.Stderr = ce.Code, ce.Stderr
			if ce.Err != nil {
				cause = ce.Err
			}
		}
		e.Err = noVerdict(p, cause, "")
		return res, e
	}
	return res, &runner.Error{Op: opRun, Kind: runner.ErrUnanswered, Err: unreadable(p, a)}
}

// checkProbe refuses what Run must not start with: the error is nil, or a *runner.Error
// of kind runner.ErrNotStarted that names the field and the rule and never shows the
// value.
func checkProbe(kc *kube.Client, p Probe) error {
	refuse := func(msg string) error {
		return &runner.Error{Op: opRun, Kind: runner.ErrNotStarted, Code: -1, Err: errors.New(msg)}
	}
	switch {
	case kc == nil:
		return refuse("no kube.Client; pass the client the question is asked through")
	case !lowerLetters(p.Verb):
		return refuse("Probe.Verb must be one or more lower-case ASCII letters (the value is not shown)")
	case !kube.ValidResource(p.Resource):
		return refuse("Probe.Resource must be a resource name: lower-case letters, digits, '-' and '.', at most " +
			"253 characters, starting and ending with a letter or digit (the value is not shown)")
	case p.Subresource != "" && !lowerLetters(p.Subresource):
		return refuse("Probe.Subresource must be one or more lower-case ASCII letters (the value is not shown)")
	case p.Namespace != "" && !kube.ValidLabel(p.Namespace):
		return refuse("Probe.Namespace must be a DNS label: 1 to 63 lower-case letters, digits and '-', starting " +
			"and ending with a letter or digit (the value is not shown)")
	}
	if p.Name != "" {
		if charset.CheckValue("Probe.Name", p.Name) != nil || strings.Contains(p.Name, "/") ||
			strings.HasPrefix(p.Name, "-") {
			return refuse("Probe.Name must be one word with no whitespace, control or shell character, no '/', " +
				"not starting with '-' (the value is not shown)")
		}
	}
	return nil
}

// lowerLetters reports whether s is one or more lower-case ASCII letters.
func lowerLetters(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < 'a' || s[i] > 'z' {
			return false
		}
	}
	return true
}
