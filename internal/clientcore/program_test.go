package clientcore_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/internal/clientcore"
)

// TestCheckProgram: empty, bare names and absolute POSIX paths pass; each other shape, a
// drive-letter or UNC path included, is a *ConfigError for CLI that names its rule and the
// remedy and never the value.
func TestCheckProgram(t *testing.T) {
	const marker = "hunter2"
	for _, cli := range []string{"", "docker", "oc", "podman.real", "kubectl.exe", "/usr/bin/docker",
		"/opt/Program Files (x86)/docker", "/opt/with space/docker"} {
		if err := clientcore.CheckProgram(cli); err != nil {
			t.Errorf("CheckProgram(%q) = %v, want nil", cli, err)
		}
	}
	for _, tt := range []struct{ name, cli, want string }{
		{"leading dash", "-" + marker, "starts with '-'"},
		{"relative path", "./" + marker, "relative path"},
		{"backslash relative", `bin\` + marker, "relative path"},
		{"drive relative", "C:" + marker, "':'"},
		{"drive letter with backslash", `C:\` + marker + `\docker.exe`, "drive-letter or UNC path"},
		{"drive letter with slash", "c:/" + marker + "/kubectl", "give an absolute path that starts with '/'"},
		{"UNC", `\\host\` + marker + `\kubectl.exe`, "drive-letter or UNC path"},
		{"path with a backslash", "/opt/" + marker + `\x`, "write the path with forward slashes"},
		{"whitespace", marker + " x", "not one word"},
		{"shell character", marker + "$x", "not one word"},
		{"leading tilde", "~" + marker, "not one word"},
		{"control character", marker + "\x07", "not one word"},
		{"path with a shell character", "/opt/" + marker + ";x/docker", "shell character"},
		{"path with a tab", "/opt/" + marker + "\tx", "control character"},
		{"path with a newline-like space", "/opt/" + marker + "\u00a0x", "whitespace other than a space"},
		{"path with an invisible character", "/opt/" + marker + "\u200bx", "invisible"},
		{"path with bad UTF-8", "/opt/" + marker + "\xff", "UTF-8"},
		{"sudo", "sudo", "privilege-escalation"},
		{"sudo upper with exe", "SUDO.EXE", "privilege-escalation"},
		{"doas by path", "/usr/bin/doas", "privilege-escalation"},
		{"gsudo", "/usr/bin/gsudo", "privilege-escalation"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			err := clientcore.CheckProgram(tt.cli)
			var ce *clientcore.ConfigError
			if !errors.As(err, &ce) || ce.Field != "CLI" || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("CheckProgram = %v, want a ConfigError for CLI saying %q", err, tt.want)
			}
			if strings.Contains(err.Error(), marker) {
				t.Errorf("err = %q, which shows the value", err)
			}
		})
	}
}

// TestProgramNameEscalatorNotice: the base name drops the directory and one .exe; Escalator
// folds case; Notice is empty for the standard name.
func TestProgramNameEscalatorNotice(t *testing.T) {
	for _, tt := range [][2]string{{"docker", "docker"}, {"/a/b/oc", "oc"}, {"/x y/kubectl.EXE", "kubectl"},
		{"a.exe.exe", "a.exe"}} {
		if got := clientcore.ProgramName(tt[0]); got != tt[1] {
			t.Errorf("ProgramName(%q) = %q, want %q", tt[0], got, tt[1])
		}
	}
	if clientcore.Escalator("Sudo") != "sudo" || clientcore.Escalator("docker") != "" {
		t.Errorf("Escalator: Sudo = %q, docker = %q", clientcore.Escalator("Sudo"), clientcore.Escalator("docker"))
	}
	if got := clientcore.Notice("", "docker"); got != "" {
		t.Errorf("Notice(empty) = %q", got)
	}
	if got := clientcore.Notice("docker", "docker"); got != "" {
		t.Errorf("Notice(standard) = %q", got)
	}
	if got, want := clientcore.Notice("/opt/bin/docker", "docker"), "running /opt/bin/docker in place of docker"; got != want {
		t.Errorf("Notice = %q, want %q", got, want)
	}
}

// TestCheckLabel: key and key=value pass; an empty or malformed key, an empty value and a
// value with whitespace or a shell character are refused without showing the label.
func TestCheckLabel(t *testing.T) {
	for _, ok := range []string{"app", "deploy.solace.com/tool", "a_b-c.d", "k=v", "k=a/b:1"} {
		if err := clientcore.CheckLabel(ok); err != nil {
			t.Errorf("CheckLabel(%q) = %v, want nil", ok, err)
		}
	}
	for _, bad := range []string{"", "=v", "-k", ".k", "k k", "k;x", "k=", "k=a b", "k=a;b", "k=a\x07", "k$=v"} {
		err := clientcore.CheckLabel(bad)
		if err == nil {
			t.Errorf("CheckLabel(%q) = nil, want a refusal", bad)
		} else if strings.Contains(err.Error(), bad) && bad != "" {
			t.Errorf("CheckLabel(%q) = %q, which shows the label", bad, err)
		}
	}
}

// TestImageName: the last path element without tag or digest; a registry port is no tag.
func TestImageName(t *testing.T) {
	for _, tt := range [][2]string{
		{"docker.io/solace/solace-pubsub-standard:10.8@sha256:ab", "solace-pubsub-standard"},
		{"localhost:5000/x", "x"}, {"localhost:5000/ns/x:1.2", "x"}, {"x", "x"}, {"x:latest", "x"},
		{"x@sha256:ab", "x"}, {"", ""},
	} {
		if got := clientcore.ImageName(tt[0]); got != tt[1] {
			t.Errorf("ImageName(%q) = %q, want %q", tt[0], got, tt[1])
		}
	}
}
