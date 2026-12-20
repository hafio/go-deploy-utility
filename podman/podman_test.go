package podman

import (
	"errors"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

// TestSupportsReplace holds the version to 4.7, where `secret create --replace`
// exists, whatever the distribution suffix.
func TestSupportsReplace(t *testing.T) {
	for v, want := range map[string]bool{
		"5.8.2": true, "4.7.0": true, "4.9.4-rhel": true, "v4.7.1": true, "5.8.2\n": true,
		"4.6.2": false, "4.5": false, "3.4.4": false, "": false, "out": false, "4": false, "4.x": false,
	} {
		if got := supportsReplace(v); got != want {
			t.Errorf("supportsReplace(%q) = %v, want %v", v, got, want)
		}
	}
}

// TestCheckFloor holds a version to a floor: at or above passes whatever the patch level,
// prefix, suffix or space, a newer major passes whatever its minor, and an older major
// fails whatever its minor.
func TestCheckFloor(t *testing.T) {
	for name, tt := range map[string]struct {
		version string
		pass    bool
	}{
		"below":              {"5.2", false},
		"below with patch":   {"5.2.9", false},
		"at":                 {"5.3", true},
		"at with patch":      {"5.3.1", true},
		"above":              {"5.8.2", true},
		"v prefix":           {"v5.3.0", true},
		"rc suffix":          {"5.3.0-rc1", true},
		"dev suffix":         {"5.3-dev", true},
		"space and newline":  {"  5.3.2\n", true},
		"newer major":        {"6.0", true},
		"older major":        {"4.9.4", false},
		"older major suffix": {"4.9.4-rhel", false},
	} {
		t.Run(name, func(t *testing.T) {
			err := CheckFloor(tt.version, "5.3")
			var fe *FloorError
			switch {
			case tt.pass && err != nil:
				t.Errorf("CheckFloor(%q, 5.3) = %v, want nil", tt.version, err)
			case !tt.pass && !errors.As(err, &fe):
				t.Errorf("CheckFloor(%q, 5.3) = %v, want a *FloorError", tt.version, err)
			}
		})
	}
}

// TestCheckFloorBelowNamesBothReleases: the error holds the release found and the floor,
// as MAJOR.MINOR, and says what to do.
func TestCheckFloorBelowNamesBothReleases(t *testing.T) {
	err := CheckFloor("5.2.1-rc1", "5.3")
	var fe *FloorError
	if !errors.As(err, &fe) {
		t.Fatalf("err = %v, want a *FloorError", err)
	}
	if fe.Version != "5.2" || fe.Floor != "5.3" {
		t.Errorf("FloorError = %+v, want Version 5.2 and Floor 5.3", fe)
	}
	for _, want := range []string{"5.2", "5.3", "may not load", "upgrade podman"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not hold %q", err, want)
		}
	}
	if strings.Contains(err.Error(), "rc1") || strings.Contains(err.Error(), "5.2.1") {
		t.Errorf("error %q holds more of the version than MAJOR.MINOR", err)
	}
}

// TestCheckFloorUnreadable: a version or a floor that is no release is not a FloorError.
// The floor is checked first, and the text for a version never echoes it, since it is
// command output.
func TestCheckFloorUnreadable(t *testing.T) {
	for _, v := range []string{"", "abc", "5", "hunter2 not-a-version"} {
		err := CheckFloor(v, "5.3")
		var fe *FloorError
		if err == nil || errors.As(err, &fe) {
			t.Errorf("CheckFloor(%q, 5.3) = %v, want a plain error", v, err)
			continue
		}
		if !strings.Contains(err.Error(), "could not be read") || !strings.Contains(err.Error(), "podman version") {
			t.Errorf("CheckFloor(%q, 5.3) = %q, want what failed and what to check", v, err)
		}
		if strings.Contains(err.Error(), "hunter2") || (v != "" && strings.Contains(err.Error(), v)) {
			t.Errorf("CheckFloor(%q, 5.3) = %q echoes the version text", v, err)
		}
	}
	for _, f := range []string{"", "five", "5"} {
		err := CheckFloor("5.8.2", f)
		var fe *FloorError
		if err == nil || errors.As(err, &fe) {
			t.Errorf("CheckFloor(5.8.2, %q) = %v, want a plain error", f, err)
			continue
		}
		if !strings.Contains(err.Error(), "not MAJOR.MINOR") || !strings.Contains(err.Error(), "podman.Floor") ||
			!strings.Contains(err.Error(), strconv.Quote(f)) {
			t.Errorf("CheckFloor(5.8.2, %q) = %q, want the floor quoted and what to pass", f, err)
		}
	}
	if err := CheckFloor("abc", ""); err == nil || !strings.Contains(err.Error(), "floor") ||
		strings.Contains(err.Error(), "version could not") {
		t.Errorf("both unreadable = %v, want the floor reported", err)
	}
}

// TestFloorIsReadByCheckFloor: the module's own constant is a release CheckFloor reads.
func TestFloorIsReadByCheckFloor(t *testing.T) {
	if err := CheckFloor(Floor, Floor); err != nil {
		t.Errorf("CheckFloor(Floor, Floor) = %v, want nil", err)
	}
	var fe *FloorError
	if err := CheckFloor("5.2.9", Floor); !errors.As(err, &fe) {
		t.Errorf("CheckFloor(5.2.9, Floor) = %v, want a *FloorError", err)
	}
}

// TestIDMapArgv pins solace-util's template, one call per map.
func TestIDMapArgv(t *testing.T) {
	for gid, want := range map[bool]string{
		false: "{{range .Host.IDMappings.UIDMap}}{{.ContainerID}}:{{.Size}} {{end}}",
		true:  "{{range .Host.IDMappings.GIDMap}}{{.ContainerID}}:{{.Size}} {{end}}",
	} {
		c := idMap([]string{"podman"}, gid)
		if w := []string{"podman", "info", "--format", want}; !reflect.DeepEqual(c.Argv, w) {
			t.Errorf("idMap(gid=%v) argv = %v, want %v", gid, c.Argv, w)
		}
	}
}

// env is a fixed getenv for the seams.
func env(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

// homeAt is a home seam that always answers dir.
func homeAt(dir string) func() (string, error) {
	return func() (string, error) { return dir, nil }
}

// abs is the slash path p made absolute on the OS running the test. Windows calls
// a path absolute only with a drive, so it gains "C:" there, as an
// XDG_CONFIG_HOME set on that host would carry.
func abs(p string) string {
	if runtime.GOOS == "windows" {
		return "C:" + filepath.FromSlash(p)
	}
	return p
}

// TestQuadletDir: rootful is fixed; rootless follows XDG_CONFIG_HOME and falls back
// to <home>/.config (cases from solmq-conn-util's TestResolveQuadletScope and
// solace-util's TestApplyDefaultsPodmanRootlessXDG and ...HomeDir).
func TestQuadletDir(t *testing.T) {
	for _, c := range []struct {
		name     string
		rootless bool
		env      map[string]string
		want     string
	}{
		{"rootful", false, nil, "/etc/containers/systemd"},
		{"rootful ignores XDG", false, map[string]string{"XDG_CONFIG_HOME": "/x"}, "/etc/containers/systemd"},
		{"rootless under home", true, nil, "/home/deployer/.config/containers/systemd"},
		{"rootless under XDG", true, map[string]string{"XDG_CONFIG_HOME": abs("/srv/cfg")}, filepath.ToSlash(abs("/srv/cfg")) + "/containers/systemd"},
		{"an empty XDG is unset", true, map[string]string{"XDG_CONFIG_HOME": ""}, "/home/deployer/.config/containers/systemd"},
		{"XDG is cleaned", true, map[string]string{"XDG_CONFIG_HOME": abs("/srv/cfg/")}, filepath.ToSlash(abs("/srv/cfg")) + "/containers/systemd"},
	} {
		got, err := QuadletDir(c.rootless, env(c.env), homeAt("/home/deployer"))
		if err != nil || got != c.want {
			t.Errorf("%s: QuadletDir = %q, %v; want %q", c.name, got, err, c.want)
		}
	}
}

func TestQuadletDirRefusesRelativeXDG(t *testing.T) {
	_, err := QuadletDir(true, env(map[string]string{"XDG_CONFIG_HOME": "cfg"}), homeAt("/home/deployer"))
	if err == nil {
		t.Fatal("a relative XDG_CONFIG_HOME must be refused, since podman cannot use it")
	}
	for _, want := range []string{`"cfg"`, "absolute", "unset it"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("err = %v, want it to name %q", err, want)
		}
	}
}

func TestQuadletDirHomeErrors(t *testing.T) {
	cause := errors.New("$HOME is not defined")
	_, err := QuadletDir(true, env(nil), func() (string, error) { return "", cause })
	if !errors.Is(err, cause) || !strings.Contains(err.Error(), "set HOME") {
		t.Errorf("err = %v, want the cause wrapped and the fix named", err)
	}
	_, err = QuadletDir(true, env(nil), homeAt(""))
	if err == nil || !strings.Contains(err.Error(), "empty") {
		t.Errorf("an empty home must be refused, got %v", err)
	}
	if _, err := QuadletDir(true, env(map[string]string{"XDG_CONFIG_HOME": abs("/x")}), func() (string, error) {
		return "", cause
	}); err != nil {
		t.Errorf("with XDG set the home is never asked for, got %v", err)
	}
}
