package main

import (
	"context"
	"errors"
	"flag"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"slices"

	"github.com/hafio/go-deploy-utility/charset"
	"github.com/hafio/go-deploy-utility/confirm"
	"github.com/hafio/go-deploy-utility/exitcode"
	"github.com/hafio/go-deploy-utility/notice"
	"github.com/hafio/go-deploy-utility/output"
	"github.com/hafio/go-deploy-utility/runner"
	"github.com/hafio/go-deploy-utility/tilde"
)

// version is the tool's version, "devel" in an unstamped build. It is the one variable of the
// program: only a linker flag can put a tag into a binary, so the build task passes
// -ldflags "-X main.version=<tag>", as the real tools do for theirs.
var version = "devel"

// usage is the text of -h and of help.
const usage = `usage: minitool <command> [flags]

commands:
  generate  render the artifact of a platform and print it, or write it with --output
  deploy    apply the artifact of a platform through its clients
  remove    remove what deploy created, after a question
  version   print the version
  help      print this text

flags of generate, deploy and remove:
  --platform docker|podman|kubernetes   the platform to act on (required)
  --env FILE                            the env file (default env.yaml)
  --output FILE                         generate: write the artifact to FILE, not stdout
  --no-prompt                           generate, remove: do not ask, answer yes

exit codes: 0 done, 1 the command ran and failed, 2 the request or the env file is wrong
`

// commands are the words that take --platform.
var commands = []string{"generate", "deploy", "remove"}

// deps is everything run takes from the process, so a test hands in fakes and nothing else
// reaches the real streams, environment, runner or clock.
type deps struct {
	ctx        context.Context
	stdin      io.Reader
	stdout     io.Writer
	stderr     io.Writer
	runner     runner.Runner
	getenv     func(string) string
	home       func() (string, error)
	isTerminal func() bool
	version    string
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	code := run(os.Args[1:], realDeps(ctx))
	stop()
	os.Exit(code)
}

// realDeps is the process: its streams, its environment and runner.Exec, which starts the
// real programs.
func realDeps(ctx context.Context) deps {
	return deps{ctx: ctx, stdin: os.Stdin, stdout: os.Stdout, stderr: os.Stderr, runner: runner.Exec{},
		getenv: os.Getenv, home: os.UserHomeDir, version: version}
}

// app is one run: the sinks it prints through, the prompter that holds its one reader and
// the runner.Setup every client is built from.
type app struct {
	d     deps
	prog  *output.Sink // progress on stderr, counted for the summary
	rep   *output.Sink // reports on stdout
	tally *output.Tally
	ask   *confirm.Prompter
	setup runner.Setup
}

func newApp(d deps) *app {
	t := &output.Tally{}
	return &app{
		d:     d,
		prog:  output.New(d.stderr).Counting(t),
		rep:   output.New(d.stdout),
		tally: t,
		ask:   confirm.New(confirm.Options{IsTerminal: d.isTerminal, In: d.stdin, Out: d.stderr}),
		// A client writes the child's output straight to these writers, unwrapped.
		setup: runner.Setup{Runner: d.runner, Stdout: d.stderr, Stderr: d.stderr},
	}
}

// run runs the tool with args (the program name left out) and returns the exit code.
func run(args []string, d deps) int {
	a := newApp(d)
	if len(args) == 0 {
		return a.usageFail(exitcode.Usagef("no command given"))
	}
	cmd, rest := args[0], args[1:]
	switch {
	case cmd == "-h" || cmd == "--help":
		return a.help(nil)
	case cmd == "help":
		return a.help(rest)
	case cmd == "version":
		if len(rest) != 0 {
			return a.usageFail(exitcode.Usagef("version takes no argument, got %d", len(rest)))
		}
		for _, l := range notice.VersionBlock("minitool", d.version) {
			a.rep.Line("%s", l)
		}
		return exitcode.OK
	case slices.Contains(commands, cmd):
		return a.operate(cmd, rest)
	}
	return a.usageFail(exitcode.Usagef("unknown command %q", cmd))
}

// help prints the usage, for -h, help and help <command>. A word that is no command is a
// usage error.
func (a *app) help(args []string) int {
	switch {
	case len(args) == 0,
		len(args) == 1 && (slices.Contains(commands, args[0]) || args[0] == "version" || args[0] == "help"):
		_, _ = io.WriteString(a.d.stdout, usage)
		return exitcode.OK
	case len(args) == 1:
		return a.usageFail(exitcode.Usagef("no help for %q: it is not a command", args[0]))
	}
	return a.usageFail(exitcode.Usagef("help takes at most one command, got %d", len(args)))
}

// usageFail prints a usage error and returns its exit code.
func (a *app) usageFail(err error) int {
	a.prog.Fail("%v", err)
	a.prog.Info("run minitool help for the usage")
	return exitcode.Code(err)
}

// end closes a command that did work: it prints the failure, if there is one, and the
// summary, and returns the exit code. A row that failed with no error returned still fails
// the command, through the summary.
func (a *app) end(what string, err error) int {
	if err != nil {
		a.prog.Fail("%v", err)
	}
	if sum := a.prog.Summary(what, a.tally); err == nil {
		err = sum
	}
	return exitcode.Code(err)
}

// options are the flags of generate, deploy and remove.
type options struct {
	platform string
	env      string
	output   string
	noPrompt bool
}

// parseFlags reads the flags of command cmd. A wrong flag, a wrong value and a stray
// argument are usage errors; -h is flag.ErrHelp.
func parseFlags(cmd string, args []string) (options, error) {
	var o options
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.StringVar(&o.platform, "platform", "", "")
	fs.StringVar(&o.env, "env", defaultEnvFile, "")
	if cmd == "generate" {
		fs.StringVar(&o.output, "output", "", "")
	}
	if cmd != "deploy" {
		fs.BoolVar(&o.noPrompt, confirm.NoPromptName, false, "")
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return o, err
		}
		return o, exitcode.Usagef("%s: %w", cmd, err)
	}
	if fs.NArg() != 0 {
		return o, exitcode.Usagef("%s takes flags only, got %d argument(s)", cmd, fs.NArg())
	}
	if !slices.Contains(platforms(), o.platform) {
		return o, exitcode.Usagef("%s: --platform is %q: write docker, podman or kubernetes", cmd, o.platform)
	}
	return o, nil
}

// resolvePath expands a leading '~' of a path flag and holds the path to the module's host
// path gate. The flag is named in every error and the path never is.
func resolvePath(flagName, p string, home func() (string, error)) (string, error) {
	if p == "" {
		return "", exitcode.Usagef("%s is empty: give a path", flagName)
	}
	p, err := tilde.Expand(flagName, p, home)
	if err != nil {
		return "", exitcode.AsUsage(err)
	}
	if err := charset.CheckHostPath(flagName, p); err != nil {
		return "", exitcode.AsUsage(err)
	}
	return p, nil
}

// operate runs generate, deploy or remove: parse, load and refuse, then the command.
func (a *app) operate(cmd string, args []string) int {
	o, err := parseFlags(cmd, args)
	if errors.Is(err, flag.ErrHelp) {
		return a.help(nil)
	}
	if err != nil {
		return a.usageFail(err)
	}
	return a.end(cmd+" "+o.platform, a.execute(cmd, o))
}

// execute is the order of operations of the three commands up to the platform's own: the
// env file is loaded and refused first, so nothing runs for a file that cannot be applied.
func (a *app) execute(cmd string, o options) error {
	envPath, err := resolvePath("--env", o.env, a.d.home)
	if err != nil {
		return err
	}
	e, err := loadEnv(envPath, a.d.home)
	if err != nil {
		return err
	}
	if cmd == "generate" {
		return a.generate(e, o)
	}
	dir, err := filepath.Abs(filepath.Dir(envPath))
	if err != nil {
		return exitcode.AsUsage(err)
	}
	switch {
	case cmd == "deploy" && o.platform == platformDocker:
		return a.deployDocker(e, dir)
	case cmd == "deploy" && o.platform == platformPodman:
		return a.deployPodman(e)
	case cmd == "deploy":
		return a.deployKube(e)
	case o.platform == platformDocker:
		return a.removeDocker(e, dir, o)
	case o.platform == platformPodman:
		return a.removePodman(e, o)
	}
	return a.removeKube(e, o)
}

// confirmRemove asks before a remove, which cannot be undone: the answer must be yes. what is
// the thing removed and alsoRemoved the clause naming what goes with it, if anything. With
// --no-prompt the question is answered already. A declined remove changes nothing and is
// not a failure.
func (a *app) confirmRemove(what, alsoRemoved string, o options) (bool, error) {
	yes, err := a.ask.Confirm("remove "+what+alsoRemoved+"? type yes to continue: ",
		confirm.Strict, o.noPrompt, "the remove", "pass --no-prompt")
	if err == nil && !yes {
		a.prog.Skip("remove declined: nothing was changed")
	}
	return yes, err
}
