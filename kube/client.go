package kube

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/hafio/go-deploy-utility/charset"
	"github.com/hafio/go-deploy-utility/containerart/kubernetes"
	"github.com/hafio/go-deploy-utility/containerart/workload"
	"github.com/hafio/go-deploy-utility/internal/clientcore"
	"github.com/hafio/go-deploy-utility/runner"
)

// DefaultDeleteTimeout is how long Delete, DeleteNamespace and DeleteNamed wait for
// kubectl when given no timeout, until a real broker remove has been timed.
const DefaultDeleteTimeout = 300 * time.Second

// programKubectl is the standard program of a Client.
const programKubectl = "kubectl"

// Config is what a Client is built from.
type Config struct {
	// CLI is the program: empty means `kubectl`; otherwise one program, a bare name
	// resolved on PATH (`kubectl`, `oc`) or an absolute path (Windows ones too), run
	// directly. It does not start with '-' and is no privilege-escalation wrapper.
	CLI string

	// ContextFile, when set, is the kubeconfig file every command uses, written
	// `--kubeconfig=<file>`. It passes charset.CheckHostPath, so a leading `~` is
	// refused (the tool expands it), and it does not start with `-`.
	ContextFile string

	// Context, when set, is the kubeconfig context every command runs against,
	// written `--context=<name>`. It passes ValidContext.
	Context string
}

// Client runs the kubectl (or oc, or another program) commands one operation at a time,
// through the runner.Runner of the runner.Setup it was built from. The program is
// Config.CLI, or kubectl resolved on PATH. A Client is safe for concurrent use and caches nothing; With
// returns a copy for one call, and Pin a new Client that carries the context.
type Client struct {
	program     string
	contextFile string
	context     string
	core        clientcore.Core
}

// Check holds the Config fields to the rules New holds, in the order CLI, ContextFile,
// Context. A refusal of the CLI, of a ContextFile that starts with '-' and of the Context
// is a *clientcore.ConfigError; a ContextFile refused by charset.CheckHostPath is that
// check's plain error. No error shows a value (a path, a context). It builds nothing and
// runs nothing.
func (cfg Config) Check() error {
	if err := clientcore.CheckProgram(cfg.CLI); err != nil {
		return err
	}
	if cfg.ContextFile != "" {
		if err := charset.CheckHostPath("Config.ContextFile", cfg.ContextFile); err != nil {
			return err
		}
		if strings.HasPrefix(cfg.ContextFile, "-") {
			return &clientcore.ConfigError{Field: "ContextFile", Rule: "starts with '-', which kubectl would read as a flag " +
				"(the value is not shown)"}
		}
	}
	if cfg.Context != "" && !ValidContext(cfg.Context) {
		return &clientcore.ConfigError{Field: "Context", Rule: "is not a context name: one word with no whitespace, control " +
			"or shell character, not starting with '-' (the value is not shown)"}
	}
	return nil
}

// Notice is the sentence a tool prints when the program is not a standard one: "running
// <CLI> in place of kubectl". It is "" for an empty CLI and for the bare names kubectl and
// oc; an absolute path to either gets the sentence.
func (cfg Config) Notice() string {
	if cfg.CLI == "oc" {
		return ""
	}
	return clientcore.Notice(cfg.CLI, programKubectl)
}

// New builds a Client. The error is Config.Check's, or the plain check's of the Setup.
// Each flag is one argv token, so no value can add a flag.
func New(s runner.Setup, cfg Config) (*Client, error) {
	if err := cfg.Check(); err != nil {
		return nil, err
	}
	cli := cfg.CLI
	if cli == "" {
		cli = programKubectl
	}
	cl := &Client{program: clientcore.ProgramName(cli), contextFile: cfg.ContextFile, context: cfg.Context}
	var flags []string
	if cfg.ContextFile != "" {
		flags = append(flags, "--kubeconfig="+cfg.ContextFile)
	}
	if cfg.Context != "" {
		flags = append(flags, "--context="+cfg.Context)
	}
	core, err := clientcore.New(s, cli, flags, nil)
	if err != nil {
		return nil, err
	}
	cl.core = core
	return cl, nil
}

// With returns a copy of c that writes to stdout and stderr; nil discards a stream. The
// original is unchanged.
func (c *Client) With(stdout, stderr io.Writer) *Client {
	cp := *c
	cp.core = c.core.With(stdout, stderr)
	return &cp
}

// Context is the context name the Client's commands carry: the configured one, or the
// one Pin found. It is empty when they carry none.
func (c *Client) Context() string { return c.context }

// RunOptions are the extras of Run and Output.
type RunOptions struct {
	// Stdin, when non-nil, is fed to the command.
	Stdin []byte

	// AnyExit is read by Output only, for a command whose stdout is its answer whatever
	// its exit code is (`auth can-i` exits 1 on "no"). When the command started and
	// exited non-zero, Output returns the stdout it wrote together with the error. A
	// command that never started or was cancelled returns nil bytes. Run ignores it.
	AnyExit bool
}

// Run is `<program> <args...>` for arguments a tool supplies, with both streams on the
// writers. The arguments are checked first (none, or a control character, is refused)
// and nothing starts when one is refused.
func (c *Client) Run(ctx context.Context, args []string, o RunOptions) (runner.Result, error) {
	return c.core.Run(ctx, c.op("(Run)"), command(args, o.Stdin))
}

// Output is Run for a command whose stdout the caller wants back; stderr goes to the
// writer. The arguments are checked the same way. With o.AnyExit a command that exited
// non-zero returns what it wrote to stdout together with the error.
func (c *Client) Output(ctx context.Context, args []string, o RunOptions) ([]byte, runner.Result, error) {
	k := command(args, o.Stdin)
	k.AnyExit = o.AnyExit
	return c.core.Output(ctx, c.op("(Output)"), k)
}

// Pin returns a Client whose every command carries --context=<name>, so a context that
// changes under the tool cannot move a later command to another cluster. With
// Config.Context set it returns c and runs nothing. Otherwise it runs `config
// current-context`: the trimmed answer, which must pass ValidContext, names the context.
//
// "current-context is not set" (kubectl inside a pod) is runner.ErrNoContext, and an
// answer that is empty or is no context name is runner.ErrUnanswered; any other failure
// is the core's. With an error Pin returns c itself, so a tool carries on unpinned. The
// returned Client shares nothing with c.
func (c *Client) Pin(ctx context.Context) (*Client, runner.Result, error) {
	if c.context != "" {
		return c, notRun(), nil
	}
	op := c.op("config current-context")
	noContext := clientcore.Rule{Kind: runner.ErrNoContext, Match: func(_ int, stderr string) bool {
		return strings.Contains(stderr, "current-context is not set")
	}}
	out, res, err := c.core.Answer(ctx, op, command([]string{"config", "current-context"}, nil, noContext))
	if err != nil {
		return c, res, err
	}
	name := strings.TrimSpace(string(out))
	switch {
	case name == "":
		return c, res, &runner.Error{Op: op, Kind: runner.ErrUnanswered,
			Err: errors.New("the command printed no current context; set one, or pass Config.Context")}
	case !ValidContext(name):
		return c, res, &runner.Error{Op: op, Kind: runner.ErrUnanswered,
			Err: errors.New("the current context is not a name that can be written as --context=<name> " +
				"(the value is not shown); pass Config.Context")}
	}
	cp := *c
	cp.context = name
	cp.core = c.core.WithFlags("--context=" + name)
	return &cp, res, nil
}

// Apply creates or updates what manifest describes: `apply -f -`, the manifest on
// stdin and never on argv or in a Result or an error. There is no -n, since the
// documents carry their namespaces. Before anything runs the manifest must hold a
// document, and each document must be within kubernetes.ObjectLimit, which kubectl
// cannot store beyond (the refusal names the object and its size).
func (c *Client) Apply(ctx context.Context, manifest []byte) (runner.Result, error) {
	op := c.op("apply")
	objs := kubernetes.StreamObjects(manifest)
	if len(objs) == 0 {
		return refused(op, errors.New("the manifest holds no document; give it at least one"))
	}
	for i, o := range objs {
		if o.Size > kubernetes.ObjectLimit {
			return refused(op, fmt.Errorf("%s is %d bytes, over the %d a stored object may hold; split it or "+
				"trim it", objectLabel(i, o), o.Size, kubernetes.ObjectLimit))
		}
	}
	return c.core.Act(ctx, op, command(applyArgs(), manifest))
}

// DeleteOptions are Delete's choices.
type DeleteOptions struct {
	// Timeout is how long kubectl waits for the deletion, in whole seconds rounded up;
	// zero is DefaultDeleteTimeout and a negative one is refused.
	Timeout time.Duration

	// CRDs lets the stream hold a CustomResourceDefinition, which Delete refuses
	// otherwise: deleting one deletes every object of its kind in the cluster.
	CRDs bool
}

// Delete removes what manifest describes, and is no error for what is already gone:
// `delete -f - --ignore-not-found --timeout=<n>s`, the manifest on stdin. A delete that
// kubectl gave up waiting for is runner.ErrTimedOut, and the cluster goes on deleting.
//
// Refused before anything runs: a negative timeout; a manifest with no document; a
// Namespace document, always (DeleteNamespace does that); a CustomResourceDefinition
// unless o.CRDs; a List, whose items the scan cannot see; and a document whose kind
// cannot be read. The size is not checked.
func (c *Client) Delete(ctx context.Context, manifest []byte, o DeleteOptions) (runner.Result, error) {
	op := c.op("delete")
	timeout, err := wholeSeconds(o.Timeout, DefaultDeleteTimeout)
	if err != nil {
		return refused(op, err)
	}
	objs := kubernetes.StreamObjects(manifest)
	if len(objs) == 0 {
		return refused(op, errors.New("the manifest holds no document; give it at least one"))
	}
	for i, d := range objs {
		kind, doc := strings.Trim(d.Kind, `"'`), fmt.Sprintf("document %d", i+1)
		switch {
		case kind == "":
			return refused(op, fmt.Errorf("%s has no kind that can be read, so what it deletes is unknown", doc))
		case strings.EqualFold(kind, "Namespace"):
			return refused(op, fmt.Errorf("%s is a Namespace, which a manifest delete never removes; use "+
				"DeleteNamespace", doc))
		case strings.EqualFold(kind, "CustomResourceDefinition") && !o.CRDs:
			return refused(op, fmt.Errorf("%s is a CustomResourceDefinition, and deleting one deletes every "+
				"object of its kind; set DeleteOptions.CRDs to allow it", doc))
		case strings.EqualFold(kind, "List"):
			return refused(op, fmt.Errorf("%s is a List, whose items cannot be checked; delete them as "+
				"separate documents", doc))
		}
	}
	k := command(deleteManifestArgs(timeout), manifest, timedOutRule())
	k.Bounded = true
	return c.core.Act(ctx, op, k)
}

// NamespaceState reads whether ns exists: `get namespace <ns> --ignore-not-found -o
// name`, read by ParseNamespace. Exists and absent (an empty answer with exit 0) have a
// nil error. Any other outcome is NamespaceUnknown with an error: runner.ErrRefused when
// the identity may not read namespaces, the plain failure for another, and
// runner.ErrUnanswered for an answer that is neither, so the tool decides by its create
// probe.
func (c *Client) NamespaceState(ctx context.Context, ns string) (NamespaceState, runner.Result, error) {
	op := c.op("get namespace")
	if err := checkNamespace(op, ns); err != nil {
		return NamespaceUnknown, notRun(), err
	}
	out, res, err := c.core.Answer(ctx, op, command(getNamespaceArgs(ns), nil))
	if err != nil {
		return NamespaceUnknown, res, err
	}
	state := ParseNamespace(string(out), ns)
	if state == NamespaceUnknown {
		return NamespaceUnknown, res, &runner.Error{Op: op, Kind: runner.ErrUnanswered,
			Err: errors.New("the answer is neither the namespace nor nothing, so whether it exists is unknown")}
	}
	return state, res, nil
}

// DeleteNamespace deletes ns and everything left in it: `delete namespace <ns>
// --ignore-not-found --timeout=<n>s`, the timeout as in Delete. A name that is no DNS
// label, or that Protected lists, is refused before anything runs. Run it only through
// the gate in kube/nsgate.
func (c *Client) DeleteNamespace(ctx context.Context, ns string, timeout time.Duration) (runner.Result, error) {
	op := c.op("delete namespace")
	if err := checkNamespace(op, ns); err != nil {
		return notRun(), err
	}
	if Protected(ns) {
		return refused(op, errors.New("the namespace is one the cluster owns and is never deleted "+
			"(the value is not shown)"))
	}
	t, err := wholeSeconds(timeout, DefaultDeleteTimeout)
	if err != nil {
		return refused(op, err)
	}
	k := command(deleteNamespaceArgs(ns, t), nil, timedOutRule())
	k.Bounded = true
	return c.core.Act(ctx, op, k)
}

// DeleteNamed deletes the objects of one kind by name: `delete <kind> <names...> [-n
// <ns>] --ignore-not-found --timeout=<n>s`, the timeout as in Delete. kind passes
// ValidKind and is no namespace or CustomResourceDefinition in any spelling (namespace,
// namespaces, ns, customresourcedefinition, customresourcedefinitions, crd, crds, with
// or without a group). There must be at least one name, each a DNS subdomain; ns is a
// DNS label, or empty for a cluster-wide kind.
func (c *Client) DeleteNamed(ctx context.Context, kind string, names []string, ns string,
	timeout time.Duration) (runner.Result, error) {
	op := c.op("delete (named)")
	if err := checkKind(op, kind); err != nil {
		return notRun(), err
	}
	if kindIsNamespaceOrCRD(kind) {
		return refused(op, errors.New("the kind is a namespace or a CustomResourceDefinition, which DeleteNamed "+
			"never deletes: use DeleteNamespace, or Delete with DeleteOptions.CRDs (the value is not shown)"))
	}
	if len(names) == 0 {
		return refused(op, errors.New("no object name; give at least one"))
	}
	for i, n := range names {
		if !workload.ValidDNSSubdomain(n) {
			return refused(op, fmt.Errorf("name %d is not a DNS subdomain: lower-case letters, digits, '-' and "+
				"'.', at most 253 characters (the value is not shown)", i+1))
		}
	}
	if err := checkOptionalNamespace(op, ns); err != nil {
		return notRun(), err
	}
	t, err := wholeSeconds(timeout, DefaultDeleteTimeout)
	if err != nil {
		return refused(op, err)
	}
	k := command(deleteNamedArgs(kind, names, ns, t), nil, timedOutRule())
	k.Bounded = true
	return c.core.Act(ctx, op, k)
}

// kindIsNamespaceOrCRD reports whether kind, a ValidKind, names a namespace or a
// CustomResourceDefinition in one of its spellings, with or without a group (the part
// after the first '.').
func kindIsNamespaceOrCRD(kind string) bool {
	word, _, _ := strings.Cut(kind, ".")
	switch word {
	case "namespace", "namespaces", "ns", "customresourcedefinition", "customresourcedefinitions", "crd", "crds":
		return true
	}
	return false
}

// objectLabel names document i (zero-based) of a stream for an error: Kind/Name, quoted,
// or its 1-based position when the scan could not read both.
func objectLabel(i int, o kubernetes.Object) string {
	if o.Kind == "" || o.Name == "" {
		return fmt.Sprintf("document %d", i+1)
	}
	return fmt.Sprintf("document %d (%q)", i+1, o.Kind+"/"+o.Name)
}
