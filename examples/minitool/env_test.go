package main

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/envblock/envblocktest"
	"github.com/hafio/go-deploy-utility/exitcode"
	"github.com/hafio/go-deploy-utility/filetest"
	"gopkg.in/yaml.v3"
)

func TestEnvFollowsSharedKeys(t *testing.T) {
	envblocktest.Assert(t, envblocktest.Tool{
		New:    func() any { return new(Env) },
		Decode: decodeEnv,
	})
}

func TestLoadEnvSample(t *testing.T) {
	e := sample(t)
	if e.Greeting != "hello from minitool" || e.Docker.Name != "hello" || e.Kubernetes.Namespace != "apps" {
		t.Errorf("the keys did not land where they belong: %+v", e)
	}
	if got := e.Kubernetes.Service.Ports; len(got) != 1 || got[0].Port != 8080 {
		t.Errorf("service ports = %+v, want the one port 8080", got)
	}
	if len(e.ExtraHosts) != 1 || e.ExtraHosts[0].Hostnames[0] != "db.internal" {
		t.Errorf("extraHosts = %+v", e.ExtraHosts)
	}
}

func TestLoadEnvFillsDefaults(t *testing.T) {
	dir := t.TempDir()
	path := filetest.Write(t, dir, "env.yaml", "greeting: \"hi\"\n"+
		"kubernetes:\n  service:\n    ports:\n    - port: 80\n")
	e, err := loadEnv(path, testHome)
	if err != nil {
		t.Fatalf("loadEnv: %v", err)
	}
	if e.GreetingPath != defaultGreetingPath {
		t.Errorf("greetingPath = %q, want the default %q", e.GreetingPath, defaultGreetingPath)
	}
	for name, p := range map[string]*bool{"docker": e.Docker.ReadOnlyRoot, "podman": e.Podman.ReadOnlyRoot,
		"kubernetes": e.Kubernetes.ContainerSecurity.ReadOnlyRootFilesystem} {
		if p == nil || !*p {
			t.Errorf("%s root file system is not read-only by default", name)
		}
	}
	if e.Kubernetes.Service.Type != "ClusterIP" {
		t.Errorf("service type = %q, want ClusterIP once a port is listed", e.Kubernetes.Service.Type)
	}
}

func TestLoadEnvKeepsWhatTheFileStates(t *testing.T) {
	dir := t.TempDir()
	path := filetest.Write(t, dir, "env.yaml", "greeting: \"hi\"\ngreetingPath: /etc/hi.txt\n"+
		"docker:\n  readOnlyRoot: false\n")
	e, err := loadEnv(path, testHome)
	if err != nil {
		t.Fatalf("loadEnv: %v", err)
	}
	if e.GreetingPath != "/etc/hi.txt" || *e.Docker.ReadOnlyRoot {
		t.Errorf("a stated key was replaced by a default: %q, readOnlyRoot %v", e.GreetingPath, *e.Docker.ReadOnlyRoot)
	}
	if e.Kubernetes.Service.Type != "" {
		t.Errorf("service type = %q, want none while no port is listed", e.Kubernetes.Service.Type)
	}
}

func TestLoadEnvMissingFileIsUsage(t *testing.T) {
	_, err := loadEnv(filepath.Join(t.TempDir(), "absent.yaml"), testHome)
	if !exitcode.IsUsage(err) || !strings.Contains(err.Error(), "--env") {
		t.Errorf("err = %v, want a usage error that names --env", err)
	}
}

func TestLoadEnvRefusesWhatItCannotRead(t *testing.T) {
	cases := map[string]struct{ body, want, hide string }{
		"unknown key":            {"greeting: x\nzzTypo: 1\n", `line 2: unknown key "zzTypo"`, ""},
		"unknown key in a block": {"docker:\n  nmae: hello\n", `unknown key "nmae"`, ""},
		"wrong type":             {"docker:\n  readOnlyRoot: hunter2-secret\n", "line 2: the value has the wrong type", "hunter2"},
		"list for a string":      {"greeting:\n- hunter2-secret\n", "the wrong type", "hunter2"},
		"syntax":                 {"greeting: [unclosed\n", "line", ""},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			path := filetest.Write(t, t.TempDir(), "env.yaml", c.body)
			_, err := loadEnv(path, testHome)
			if !exitcode.IsUsage(err) {
				t.Fatalf("err = %v, want a usage error", err)
			}
			if !strings.Contains(err.Error(), c.want) {
				t.Errorf("err = %q, want it to hold %q", err, c.want)
			}
			if c.hide != "" && strings.Contains(err.Error(), c.hide) {
				t.Errorf("err = %q shows the value %q", err, c.hide)
			}
		})
	}
}

func TestLoadEnvEmptyFileDecodes(t *testing.T) {
	path := filetest.Write(t, t.TempDir(), "env.yaml", "# nothing yet\n")
	e, err := loadEnv(path, testHome)
	if err != nil || e.Greeting != "" || e.GreetingPath != defaultGreetingPath {
		t.Errorf("an empty file = %+v, %v; want the zero Env with its defaults", e, err)
	}
}

func TestLoadEnvExpandsContextFile(t *testing.T) {
	path := filetest.Write(t, t.TempDir(), "env.yaml", "kubernetes:\n  contextFile: \"~/kube/config\"\n")
	e, err := loadEnv(path, testHome)
	if err != nil || e.Kubernetes.ContextFile != "/home/tester/kube/config" {
		t.Errorf("contextFile = %q, %v; want the home directory in front", e.Kubernetes.ContextFile, err)
	}
	failing := func() (string, error) { return "", errors.New("no home") }
	if _, err := loadEnv(path, failing); !exitcode.IsUsage(err) {
		t.Errorf("err = %v, want a usage error when the home directory cannot be resolved", err)
	}
	plain := filetest.Write(t, t.TempDir(), "env.yaml", "kubernetes:\n  contextFile: \"/etc/kube/config\"\n")
	if e, err := loadEnv(plain, failing); err != nil || e.Kubernetes.ContextFile != "/etc/kube/config" {
		t.Errorf("a path with no '~' = %q, %v; want it unchanged and no home lookup", e.Kubernetes.ContextFile, err)
	}
}

func TestDescribeDecodeOtherLines(t *testing.T) {
	te := &yaml.TypeError{Errors: []string{
		`line 3: mapping key "greeting" already defined at line 1`,
		"something with no line",
	}}
	got := describeDecode(te).Error()
	for _, want := range []string{"line 3: the line is not valid here", "the document is not valid"} {
		if !strings.Contains(got, want) {
			t.Errorf("describeDecode = %q, want it to hold %q", got, want)
		}
	}
	if strings.Contains(got, "already defined") {
		t.Errorf("describeDecode = %q passes yaml's own text on", got)
	}
}
