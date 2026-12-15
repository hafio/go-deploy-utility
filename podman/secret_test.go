package podman_test

import (
	"bytes"
	"context"
	"errors"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/hafio/go-deploy-utility/containerart/workload"
	"github.com/hafio/go-deploy-utility/podman"
	"github.com/hafio/go-deploy-utility/runner"
	"github.com/hafio/go-deploy-utility/runner/runnertest"
)

// threeLabels and fiveLabels are the --label arguments of minID and fullID, in the order
// Identity.Labels gives them.
var (
	threeLabels = []string{"--label", "app.kubernetes.io/managed-by=solace-util",
		"--label", "services.solace.com/product=solace-util", "--label", "deploy.solace.com/instance=edge"}
	fiveLabels = []string{"--label", "app.kubernetes.io/managed-by=solmq-conn-util",
		"--label", "services.solace.com/product=solmq-conn-util", "--label", "services.solace.com/solution=messaging",
		"--label", "services.solace.com/developed-by=professional-services",
		"--label", "deploy.solace.com/instance=primary"}
)

// createArgv is the argv of a `secret create` with labels, for a secret named name.
func createArgv(replace bool, labels []string, name string) []string {
	argv := podmanArgv("secret", "create")
	if replace {
		argv = append(argv, "--replace")
	}
	return append(append(argv, labels...), name, "-")
}

// rmArgv is the argv of the remove-first step.
func rmArgv(names ...string) []string {
	return append(podmanArgv("secret", "rm", "--ignore"), names...)
}

// inspectArgv is the argv of the stored-value read.
func inspectArgv(name string) []string {
	return podmanArgv("secret", "inspect", "--showsecret", "--format", "{{.SecretData}}", name)
}

func TestPodmanSecretCreateRemovesThenCreatesValueOnStdin(t *testing.T) {
	const value = "s3cr3t"
	r := newRig(t, runnertest.Seq(v46))
	res, err := r.client.CreateSecret(context.Background(), secretName, []byte(value), minID())
	if err != nil {
		t.Fatal(err)
	}
	assertArgvs(t, r, res, versionArgv(), rmArgv(secretName), createArgv(false, threeLabels, secretName))
	calls := r.fake.Calls()
	if calls[1].Stdin != nil {
		t.Errorf("rm must not carry stdin, got %q", calls[1].Stdin)
	}
	if string(calls[2].Stdin) != value {
		t.Errorf("create stdin = %q, want %q", calls[2].Stdin, value)
	}
	for i, c := range calls {
		for _, a := range c.Argv {
			if strings.Contains(a, value) {
				t.Errorf("call %d: secret value must never appear in argv, found in %q", i, a)
			}
		}
	}
}

// With podman 4.7+ a secret is replaced in one create --replace, the value on stdin, so a
// failed create leaves the previous one in place.
func TestPodmanSecretCreateReplacesInOneCall(t *testing.T) {
	r := newRig(t, runnertest.Seq(v47))
	res, err := r.client.CreateSecret(context.Background(), "c-tls-ts", []byte("bytes"), minID())
	if err != nil {
		t.Fatal(err)
	}
	assertArgvs(t, r, res, versionArgv(), createArgv(true, threeLabels, "c-tls-ts"))
	if got := r.fake.Calls()[1].Stdin; string(got) != "bytes" {
		t.Errorf("create stdin = %q, want the value", got)
	}

	failing := newRig(t, runnertest.Seq(v47, runnertest.Reply{Stderr: "boom\n", Code: 125}))
	_, err = failing.client.CreateSecret(context.Background(), "c-tls-ts", []byte("bytes"), minID())
	e := asError(t, err)
	if e.Op != "podman secret create" || e.Code != 125 || e.Stderr != "boom\n" {
		t.Errorf("Error = %+v, want op podman secret create, code 125 and the stderr", e)
	}
	if strings.Contains(err.Error(), "stays gone") {
		t.Errorf("err = %q: a failed --replace leaves the old secret, so it must not say it is gone", err)
	}
}

func TestPodmanSecretCreateSkipsCreateWhenRmFails(t *testing.T) {
	r := newRig(t, runnertest.Seq(v46, runnertest.Reply{Stderr: "boom\n", Code: 125}))
	res, err := r.client.CreateSecret(context.Background(), secretName, []byte("s3cr3t"), minID())
	if err == nil {
		t.Fatal("a failed rm must surface as an error")
	}
	if e := asError(t, err); e.Op != "podman secret rm" || e.Code != 125 || e.Stderr != "boom\n" {
		t.Errorf("Error = %+v, want it to name the failed rm, with its code and stderr", e)
	}
	assertArgvs(t, r, res, versionArgv(), rmArgv(secretName))
}

func TestPodmanSecretCreateReportsCreateFailure(t *testing.T) {
	r := newRig(t, runnertest.Seq(v46, runnertest.Reply{}, runnertest.Reply{Stderr: "boom\n", Code: 125}))
	res, err := r.client.CreateSecret(context.Background(), secretName, []byte("s3cr3t"), minID())
	if err == nil {
		t.Fatal("a failed create must surface as an error")
	}
	if e := asError(t, err); e.Op != "podman secret create" || e.Code != 125 || e.Stderr != "boom\n" {
		t.Errorf("Error = %+v, want it to name the failed create, with its code and stderr", e)
	}
	assertArgvs(t, r, res, versionArgv(), rmArgv(secretName), createArgv(false, threeLabels, secretName))
}

// TestCreateSecretFailureMessageSaysSecretGone: a create that fails after the remove says
// the old secret stays gone until the next deploy, and keeps its kind, code and cause.
func TestCreateSecretFailureMessageSaysSecretGone(t *testing.T) {
	cause := errors.New("podman: executable file not found")
	for _, tt := range []struct {
		name  string
		reply runnertest.Reply
		kind  error
		code  int
	}{
		{"exit 125", runnertest.Reply{Stderr: "boom\n", Code: 125}, nil, 125},
		{"never started", runnertest.Reply{Err: cause}, runner.ErrNotStarted, -1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t, runnertest.Seq(v46, runnertest.Reply{}, tt.reply))
			_, err := r.client.CreateSecret(context.Background(), secretName, []byte("v"), minID())
			e := asError(t, err)
			if e.Kind != tt.kind || e.Code != tt.code || e.Stderr != tt.reply.Stderr {
				t.Errorf("Error = %+v, want kind %v, code %d and stderr %q kept", e, tt.kind, tt.code, tt.reply.Stderr)
			}
			if !strings.Contains(err.Error(), "stays gone until the next deploy") {
				t.Errorf("err = %q, want it to say the secret stays gone until the next deploy", err)
			}
			if tt.reply.Err != nil && !errors.Is(err, cause) {
				t.Errorf("err = %q, want the cause kept in the chain", err)
			}
			if strings.Contains(err.Error(), secretName) {
				t.Errorf("err = %q, which shows the secret name", err)
			}
		})
	}
}

// TestCreateSecretVersionReadOnce: two creates read the version once, and a copy made by
// With shares the cache.
func TestCreateSecretVersionReadOnce(t *testing.T) {
	ctx := context.Background()
	r := newRig(t, runnertest.Seq(v47))
	if _, err := r.client.CreateSecret(ctx, "a", []byte("1"), minID()); err != nil {
		t.Fatal(err)
	}
	if _, err := r.client.CreateSecret(ctx, "b", []byte("2"), minID()); err != nil {
		t.Fatal(err)
	}
	if _, err := r.client.With(nil, nil).CreateSecret(ctx, "c", []byte("3"), minID()); err != nil {
		t.Fatal(err)
	}
	if _, _, err := r.client.With(nil, nil).SecretMatches(ctx, "c", []byte("3")); err != nil {
		t.Fatal(err)
	}
	versions := 0
	for _, c := range r.fake.Calls() {
		if c.Argv[1] == "version" {
			versions++
		}
	}
	if versions != 1 || len(r.fake.Calls()) != 5 {
		t.Errorf("%d version reads in %d commands, want 1 in 5", versions, len(r.fake.Calls()))
	}
}

// TestCreateSecretVersionReadOnceConcurrent: CreateSecret from several goroutines reads
// the version once, and every one of them sees its answer (run under the race detector).
func TestCreateSecretVersionReadOnceConcurrent(t *testing.T) {
	const workers = 16
	fake := &runnertest.Fake{Script: func(_ int, c runnertest.Call) runnertest.Reply {
		if c.Argv[1] == "version" {
			return v47
		}
		return runnertest.Reply{}
	}}
	c, err := podman.New(fake.Setup(nil, nil), podman.Config{})
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := c.With(nil, nil).CreateSecret(context.Background(), secretName, []byte("v"), minID()); err != nil {
				t.Errorf("CreateSecret: %v", err)
			}
		}()
	}
	wg.Wait()
	versions, replaces := 0, 0
	for _, call := range fake.Calls() {
		switch {
		case call.Argv[1] == "version":
			versions++
		case call.Argv[2] == "create" && call.Argv[3] == "--replace":
			replaces++
		}
	}
	if versions != 1 || replaces != workers {
		t.Errorf("%d version reads and %d --replace creates, want 1 and %d", versions, replaces, workers)
	}
}

// TestCreateSecretUnansweredVersionFallsBack: a version that cannot be read (a failure, no
// output, a word that is no version, a program that never started, nothing run under
// Echo) counts as below 4.7, so the secret is removed then created, and the answer is
// cached.
func TestCreateSecretUnansweredVersionFallsBack(t *testing.T) {
	ctx := context.Background()
	for name, reply := range map[string]runnertest.Reply{
		"exit 1":        {Stderr: "boom\n", Code: 1},
		"empty":         {},
		"not a version": {Stdout: "out\n"},
		"not started":   {Err: errors.New("podman: executable file not found")},
	} {
		t.Run(name, func(t *testing.T) {
			r := newRig(t, runnertest.Seq(reply))
			res, err := r.client.CreateSecret(ctx, secretName, []byte("v"), minID())
			if err != nil {
				t.Fatalf("CreateSecret: %v; a failed version read is not reported", err)
			}
			assertArgvs(t, r, res, versionArgv(), rmArgv(secretName), createArgv(false, threeLabels, secretName))
			if _, err := r.client.CreateSecret(ctx, secretName, []byte("v"), minID()); err != nil {
				t.Fatal(err)
			}
			if n := len(r.fake.Calls()); n != 5 {
				t.Errorf("%d commands ran, want 5: the failed read is cached", n)
			}
		})
	}

	var printed bytes.Buffer
	c, err := podman.New(runner.Setup{Runner: runner.Echo{W: &printed}}, podman.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.CreateSecret(ctx, secretName, []byte("hunter2"), minID()); err != nil {
		t.Fatalf("CreateSecret under Echo: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(printed.String()), "\n")
	if len(lines) != 3 || !strings.Contains(lines[0], "version") || !strings.Contains(lines[1], "secret rm") ||
		!strings.Contains(lines[2], "secret create") || strings.Contains(printed.String(), "hunter2") {
		t.Errorf("Echo printed %q, want the version line, then rm and create, and no value", printed.String())
	}
}

// TestCreateSecretLabelsAreIdentity: five and three labels, in Identity.Labels order, after
// --replace and before the name.
func TestCreateSecretLabelsAreIdentity(t *testing.T) {
	for name, tt := range map[string]struct {
		id     workload.Identity
		labels []string
	}{
		"five":  {fullID(), fiveLabels},
		"three": {minID(), threeLabels},
	} {
		t.Run(name, func(t *testing.T) {
			r := newRig(t, runnertest.Seq(v47))
			res, err := r.client.CreateSecret(context.Background(), secretName, []byte("v"), tt.id)
			if err != nil {
				t.Fatal(err)
			}
			assertArgvs(t, r, res, versionArgv(), createArgv(true, tt.labels, secretName))
		})
	}
}

// TestCreateSecretRefusesBadLabelValue: an identity Identity.Check refuses, and a name the
// store rule refuses, run no command (not even the version read), show no value, and are
// ErrNotStarted.
func TestCreateSecretRefusesBadLabelValue(t *testing.T) {
	ctx := context.Background()
	with := func(base workload.Identity, set func(*workload.Identity)) workload.Identity {
		set(&base)
		return base
	}
	bad := map[string]workload.Identity{
		"tool empty":            with(minID(), func(i *workload.Identity) { i.Tool = "" }),
		"instance empty":        with(minID(), func(i *workload.Identity) { i.Instance = "" }),
		"tool with space":       with(minID(), func(i *workload.Identity) { i.Tool = "hunter2 x" }),
		"solution with control": with(fullID(), func(i *workload.Identity) { i.Solution = "hunter2\x07" }),
		"developedBy too long":  with(fullID(), func(i *workload.Identity) { i.DevelopedBy = strings.Repeat("hunter2", 10) }),
	}
	for name, id := range bad {
		t.Run(name, func(t *testing.T) {
			r := newRig(t, nil)
			res, err := r.client.CreateSecret(ctx, secretName, []byte("v"), id)
			assertRefused(t, r, res, err)
			if strings.Contains(err.Error(), "hunter2") {
				t.Errorf("err = %q, which shows the value", err)
			}
		})
	}
	for name, n := range badNames() {
		t.Run("name "+name, func(t *testing.T) {
			r := newRig(t, nil)
			res, err := r.client.CreateSecret(ctx, n, []byte("v"), minID())
			assertRefused(t, r, res, err)
			if strings.Contains(err.Error(), "hunter2") {
				t.Errorf("err = %q, which shows the name", err)
			}
		})
	}
}

// TestCreateSecretStdinIsNonNilCopy: nil Stdin means "no input" to a runner, so a nil or
// empty value is still an empty, non-nil slice, and the value is fed as it is.
func TestCreateSecretStdinIsNonNilCopy(t *testing.T) {
	for name, v := range map[string][]byte{"nil": nil, "empty": {}} {
		r := newRig(t, runnertest.Seq(v47))
		if _, err := r.client.CreateSecret(context.Background(), "n", v, minID()); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if got := r.fake.Calls()[1].Stdin; got == nil || len(got) != 0 {
			t.Errorf("%s value: stdin = %#v, want an empty non-nil slice", name, got)
		}
	}
}

// TestCreateSecretValueNeverOnArgv: the marker value is on stdin alone: absent from every
// argv, from Result.String and from the error of a failed create.
func TestCreateSecretValueNeverOnArgv(t *testing.T) {
	const marker = "hunter2"
	for name, script := range map[string]func(int, runnertest.Call) runnertest.Reply{
		"replace":            runnertest.Seq(v47),
		"remove then create": runnertest.Seq(v46),
		"failed create":      runnertest.Seq(v47, runnertest.Reply{Stderr: "denied\n", Code: 1}),
	} {
		t.Run(name, func(t *testing.T) {
			r := newRig(t, script)
			res, err := r.client.CreateSecret(context.Background(), secretName, []byte(marker), fullID())
			if res.Stdin != len(marker) {
				t.Errorf("Result.Stdin = %d, want the byte count %d", res.Stdin, len(marker))
			}
			texts := []string{res.String(), r.stdout.String(), r.stderr.String()}
			if err != nil {
				texts = append(texts, err.Error(), asError(t, err).Stderr)
			}
			for _, c := range r.fake.Calls() {
				texts = append(texts, c.Argv...)
				texts = append(texts, strings.Join(c.Env, " "))
			}
			for _, s := range texts {
				if strings.Contains(s, marker) {
					t.Errorf("%q shows the secret value", s)
				}
			}
			if !strings.Contains(res.String(), "<<< (7 bytes on stdin)") {
				t.Errorf("Result.String = %q, want the stdin byte count", res.String())
			}
		})
	}
}

func TestPodmanSecretRemoveBatchesNames(t *testing.T) {
	r := newRig(t, nil)
	names := []string{"mq-conn-1-user", "mq-conn-1-password", "truststore-password"}
	res, err := r.client.RemoveSecrets(context.Background(), names...)
	if err != nil {
		t.Fatal(err)
	}
	assertArgvs(t, r, res, rmArgv(names...))
}

// TestPodmanSecretRemoveNoNamesIsNoop: no names runs nothing, and the Result says so
// (ExitCode 0 would say a command ran).
func TestPodmanSecretRemoveNoNamesIsNoop(t *testing.T) {
	r := newRig(t, nil)
	res, err := r.client.RemoveSecrets(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if want := (runner.Result{Stdin: -1, ExitCode: -1}); !reflect.DeepEqual(res, want) {
		t.Errorf("Result = %+v, want the not-run %+v", res, want)
	}
	if len(r.fake.Calls()) != 0 {
		t.Fatal("no names must not invoke the runner")
	}
}

func TestPodmanSecretRemoveReportsFailure(t *testing.T) {
	r := newRig(t, runnertest.Seq(runnertest.Reply{Stderr: "boom\n", Code: 125}))
	res, err := r.client.RemoveSecrets(context.Background(), "name")
	if err == nil {
		t.Fatal("a failed rm must surface as an error")
	}
	if e := asError(t, err); e.Op != "podman secret rm" || e.Code != 125 || e.Stderr != "boom\n" {
		t.Errorf("Error = %+v, want the failed operation with its code and stderr", e)
	}
	assertArgvs(t, r, res, rmArgv("name"))
}

// TestRemoveSecretsRefusesBadName: one bad name among good ones runs nothing, and is not shown.
func TestRemoveSecretsRefusesBadName(t *testing.T) {
	for name, bad := range badNames() {
		t.Run(name, func(t *testing.T) {
			r := newRig(t, nil)
			res, err := r.client.RemoveSecrets(context.Background(), "good", bad)
			assertRefused(t, r, res, err)
			if strings.Contains(err.Error(), "hunter2") {
				t.Errorf("err = %q, which shows the name", err)
			}
		})
	}
}

// TestRemoveStaleSecrets: one secret rm of the previous unit's secrets the next one does
// not mount, the names returned; a first deploy or an unchanged set runs nothing; a bad
// name in the previous unit is refused with nothing run.
func TestRemoveStaleSecrets(t *testing.T) {
	ctx := context.Background()
	unit := func(names ...string) []byte {
		s := "[Container]\nImage=x\n"
		for _, n := range names {
			s += "Secret=" + n + ",type=mount,target=/run/app/" + n + "\n"
		}
		return []byte(s)
	}
	r := newRig(t, nil)
	names, res, err := r.client.RemoveStaleSecrets(ctx, unit("app-a", "app-b", "app-c"), unit("app-b"))
	if err != nil || !slices.Equal(names, []string{"app-a", "app-c"}) {
		t.Errorf("RemoveStaleSecrets = %q, %v; want app-a and app-c, nil", names, err)
	}
	assertArgvs(t, r, res, rmArgv("app-a", "app-c"))

	for _, tc := range []struct {
		name           string
		previous, next []byte
	}{{"first deploy", nil, unit("app-a")}, {"unchanged", unit("app-a"), unit("app-a")}} {
		r := newRig(t, nil)
		names, res, err := r.client.RemoveStaleSecrets(ctx, tc.previous, tc.next)
		if err != nil || names != nil || len(r.fake.Calls()) != 0 || res.ExitCode != -1 {
			t.Errorf("%s: = %q, %+v, %v; want nothing run", tc.name, names, res, err)
		}
	}

	r = newRig(t, nil)
	_, res, err = r.client.RemoveStaleSecrets(ctx, unit("bad name"), unit())
	assertRefused(t, r, res, err)
}

// PodmanSecretMatches reads the stored value back from stdout alone and compares it
// exactly. Anything that is not a clear match reads as false: the caller counts that as a
// change. The value never appears in an argv.
func TestPodmanSecretMatches(t *testing.T) {
	const value = "s3cr3t"
	ctx := context.Background()
	r := newRig(t, runnertest.Seq(v47, runnertest.Reply{Stdout: value + "\n", Stderr: "WARN[0000] a warning\n"}))
	ok, res, err := r.client.SecretMatches(ctx, "solmq-conn-app", []byte(value))
	if err != nil || !ok {
		t.Errorf("SecretMatches = %v, %v; the stored value equal to the new one matches, despite a warning on stderr", ok, err)
	}
	assertArgvs(t, r, res, versionArgv(), inspectArgv("solmq-conn-app"))
	if r.stderr.String() != "WARN[0000] a warning\n" {
		t.Errorf("stderr writer = %q, want the warning", r.stderr)
	}
	for _, a := range r.fake.Calls()[1].Argv {
		if strings.Contains(a, value) {
			t.Errorf("the value reached argv: %q", a)
		}
	}
	for name, reply := range map[string]runnertest.Reply{
		"a different value":   {Stdout: "other\n"},
		"no trailing newline": {Stdout: value},
		"an extra newline":    {Stdout: value + "\n\n"},
		"a failed probe":      {Stdout: value + "\n", Stderr: "no such secret\n", Code: 125},
		"nothing printed":     {},
	} {
		rr := newRig(t, runnertest.Seq(v47, reply))
		if ok, _, err := rr.client.SecretMatches(ctx, "n", []byte(value)); ok || err != nil {
			t.Errorf("%s: SecretMatches = %v, %v; must read as a change with a nil error", name, ok, err)
		}
	}
	empty := newRig(t, nil)
	ok, res, err = empty.client.SecretMatches(ctx, "", []byte(value))
	if ok {
		t.Error("an empty name must not match")
	}
	assertRefused(t, empty, res, err)
}

// TestSecretMatchesSame: the stored value followed by podman's one newline matches, with
// the exact bytes of the value (a trailing newline of its own, an empty value).
func TestSecretMatchesSame(t *testing.T) {
	for name, tt := range map[string]struct{ stored, value string }{
		"plain":                   {"v\n", "v"},
		"value ends in a newline": {"-----PEM-----\n\n", "-----PEM-----\n"},
		"empty value":             {"\n", ""},
		"binary bytes":            {"\x00\xff\n", "\x00\xff"},
	} {
		r := newRig(t, runnertest.Seq(v47, runnertest.Reply{Stdout: tt.stored}))
		ok, res, err := r.client.SecretMatches(context.Background(), "n", []byte(tt.value))
		if err != nil || !ok {
			t.Errorf("%s: SecretMatches = %v, %v; want true", name, ok, err)
		}
		assertArgvs(t, r, res, versionArgv(), inspectArgv("n"))
	}
	r := newRig(t, runnertest.Seq(v47, runnertest.Reply{Stdout: "\n"}))
	if ok, _, err := r.client.SecretMatches(context.Background(), "n", nil); err != nil || !ok {
		t.Errorf("a nil value against an empty stored value: %v, %v; want true", ok, err)
	}
}

// TestSecretMatchesDifferentAbsentBelow47IsFalseNilError: every outcome of a run is false
// with the Result and a nil error: a different value, an absent secret, an unreadable one,
// a program that never started, a cancel, and a podman below 4.7.
func TestSecretMatchesDifferentAbsentBelow47IsFalseNilError(t *testing.T) {
	for name, tt := range map[string]struct {
		script func(int, runnertest.Call) runnertest.Reply
		code   int
		ran    bool
	}{
		"different":      {runnertest.Seq(v47, runnertest.Reply{Stdout: "other\n"}), 0, true},
		"absent":         {runnertest.Seq(v47, runnertest.Reply{Stderr: "no such secret\n", Code: 125}), 125, true},
		"unreadable":     {runnertest.Seq(v47, runnertest.Reply{Stderr: "permission denied\n", Code: 1}), 1, true},
		"not started":    {runnertest.Seq(v47, runnertest.Reply{Err: errors.New("exec failed")}), -1, true},
		"cancelled":      {runnertest.Seq(v47, runnertest.Reply{Err: context.Canceled}), 1, true},
		"below 4.7":      {runnertest.Seq(v46), -1, false},
		"unread version": {runnertest.Seq(runnertest.Reply{Code: 1}), -1, false},
	} {
		t.Run(name, func(t *testing.T) {
			r := newRig(t, tt.script)
			ok, res, err := r.client.SecretMatches(context.Background(), "n", []byte("v"))
			if ok || err != nil {
				t.Fatalf("SecretMatches = %v, %v; want false and a nil error", ok, err)
			}
			if res.ExitCode != tt.code {
				t.Errorf("Result.ExitCode = %d, want %d", res.ExitCode, tt.code)
			}
			if got := len(r.fake.Calls()); tt.ran != (got == 2) {
				t.Errorf("%d commands ran, want the inspect to run: %v", got, tt.ran)
			}
		})
	}
}

// TestSecretMatchesBelow47RunsNothing: below 4.7 only the version is read, no
// --showsecret command runs, nothing reaches stderr, and the Result is the not-run one.
func TestSecretMatchesBelow47RunsNothing(t *testing.T) {
	r := newRig(t, runnertest.Seq(v46))
	ok, res, err := r.client.SecretMatches(context.Background(), "n", []byte("v"))
	if ok || err != nil {
		t.Fatalf("SecretMatches = %v, %v; want false and a nil error", ok, err)
	}
	if want := (runner.Result{Stdin: -1, ExitCode: -1}); !reflect.DeepEqual(res, want) {
		t.Errorf("Result = %+v, want the not-run %+v", res, want)
	}
	calls := r.fake.Calls()
	if len(calls) != 1 || calls[0].Argv[1] != "version" {
		t.Errorf("commands = %v, want only the version read", calls)
	}
	if r.stderr.Len() != 0 || r.stdout.Len() != 0 {
		t.Errorf("writers hold %q and %q, want nothing", r.stdout, r.stderr)
	}
}

// TestSecretMatchesValueNeverLeaks: a stored value carrying the marker reaches no writer,
// Result or error, whether the read matched, differed or failed after printing it.
func TestSecretMatchesValueNeverLeaks(t *testing.T) {
	const marker = "hunter2"
	for name, reply := range map[string]runnertest.Reply{
		"different":     {Stdout: marker + "\n"},
		"failed":        {Stdout: marker + "\n", Stderr: "denied\n", Code: 1},
		"echoed stderr": {Stdout: marker + "\n", Stderr: "WARN a warning\n"},
		"cancelled":     {Stdout: marker + "\n", Err: context.Canceled},
	} {
		t.Run(name, func(t *testing.T) {
			r := newRig(t, runnertest.Seq(v47, reply))
			ok, res, err := r.client.SecretMatches(context.Background(), "n", []byte("other"))
			if ok || err != nil {
				t.Fatalf("SecretMatches = %v, %v; want false and a nil error", ok, err)
			}
			for _, s := range []string{res.String(), r.stdout.String(), r.stderr.String(), strings.Join(res.EnvKeys, " ")} {
				if strings.Contains(s, marker) {
					t.Errorf("%q shows the stored value", s)
				}
			}
			for _, c := range r.fake.Calls() {
				if strings.Contains(strings.Join(c.Argv, " "), marker) {
					t.Errorf("%v shows the stored value on argv", c)
				}
			}
		})
	}
}
