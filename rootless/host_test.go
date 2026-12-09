package rootless

import (
	"errors"
	"io/fs"
	"os/user"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// fakeInfo is the fs.FileInfo a fakeMachine's Stat answers with.
type fakeInfo struct{ dir bool }

func (fakeInfo) Name() string       { return "fake" }
func (fakeInfo) Size() int64        { return 0 }
func (fakeInfo) ModTime() time.Time { return time.Time{} }
func (fakeInfo) Sys() any           { return nil }
func (f fakeInfo) IsDir() bool      { return f.dir }

func (f fakeInfo) Mode() fs.FileMode {
	if f.dir {
		return fs.ModeDir | 0o755
	}
	return 0o644
}

// fakeMachine is the machine a test Host reads, built once here and reused: files by
// path (a missing one is fs.ErrNotExist), dirs by path (true a directory, false a
// file), the environment and the account database. readErr and statErr force an error
// for a path. It records every read so a test can say what was and was not touched.
type fakeMachine struct {
	files, env       map[string]string
	readErr, statErr map[string]error
	dirs             map[string]bool
	names            map[int]string
	linux            bool

	reads, stats []string
	lookups      []int
}

func (m *fakeMachine) host() Host {
	return Host{
		ReadFile: func(name string) ([]byte, error) {
			m.reads = append(m.reads, name)
			if err := m.readErr[name]; err != nil {
				return nil, err
			}
			s, ok := m.files[name]
			if !ok {
				return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
			}
			return []byte(s), nil
		},
		Stat: func(name string) (fs.FileInfo, error) {
			m.stats = append(m.stats, name)
			if err := m.statErr[name]; err != nil {
				return nil, err
			}
			isDir, ok := m.dirs[name]
			if !ok {
				return nil, &fs.PathError{Op: "stat", Path: name, Err: fs.ErrNotExist}
			}
			return fakeInfo{isDir}, nil
		},
		Getenv: func(key string) string { return m.env[key] },
		LookupID: func(uid int) (string, error) {
			m.lookups = append(m.lookups, uid)
			name, ok := m.names[uid]
			if !ok {
				return "", errors.New("user: unknown userid " + strconv.Itoa(uid))
			}
			return name, nil
		},
		Linux: m.linux,
	}
}

func TestHostSubIDsUnreadableSetsReadableFalse(t *testing.T) {
	denied := errors.New("permission denied")
	for _, c := range []struct {
		name string
		m    fakeMachine
		want SubIDs
	}{
		{"both read", fakeMachine{files: map[string]string{"/etc/subuid": "a:100000:65536\n", "/etc/subgid": "b:1:2\n"}},
			SubIDs{"a:100000:65536\n", "b:1:2\n", true}},
		{"subuid unreadable keeps subgid", fakeMachine{readErr: map[string]error{"/etc/subuid": denied},
			files: map[string]string{"/etc/subgid": "b:1:2\n"}}, SubIDs{"", "b:1:2\n", false}},
		{"subgid unreadable keeps subuid", fakeMachine{readErr: map[string]error{"/etc/subgid": denied},
			files: map[string]string{"/etc/subuid": "a:100000:65536\n"}}, SubIDs{"a:100000:65536\n", "", false}},
		{"a missing file is unreadable", fakeMachine{files: map[string]string{"/etc/subuid": "a:1:2\n"}},
			SubIDs{"a:1:2\n", "", false}},
		{"both missing", fakeMachine{}, SubIDs{}},
	} {
		if got := c.m.host().SubIDs(); got != c.want {
			t.Errorf("%s: SubIDs = %+v, want %+v", c.name, got, c.want)
		}
	}
}

func TestHostRuntimeDirMissingIsNotAnError(t *testing.T) {
	m := &fakeMachine{}
	dir, exists, err := m.host().RuntimeDir(1000)
	if dir != "/run/user/1000" || exists || err != nil {
		t.Errorf("RuntimeDir = %q, %v, %v; want /run/user/1000, false, nil", dir, exists, err)
	}
	if want := []string{"/run/user/1000"}; !slices.Equal(m.stats, want) {
		t.Errorf("stat calls = %v, want %v", m.stats, want)
	}
}

// TestHostRuntimeDirKeepsAnInheritedValueAndRefusesAFile: an inherited value is used as
// it is, a directory exists, and a path that is not a directory does not.
func TestHostRuntimeDirKeepsAnInheritedValueAndRefusesAFile(t *testing.T) {
	for _, c := range []struct {
		name   string
		isDir  bool
		exists bool
	}{{"a directory", true, true}, {"a file", false, false}} {
		m := &fakeMachine{env: map[string]string{"XDG_RUNTIME_DIR": "/custom/run"},
			dirs: map[string]bool{"/custom/run": c.isDir}}
		dir, exists, err := m.host().RuntimeDir(1000)
		if dir != "/custom/run" || exists != c.exists || err != nil {
			t.Errorf("%s: RuntimeDir = %q, %v, %v; want /custom/run, %v, nil", c.name, dir, exists, err, c.exists)
		}
	}
}

func TestHostRuntimeDirStatErrorReturned(t *testing.T) {
	m := &fakeMachine{statErr: map[string]error{"/run/user/1000": fs.ErrPermission}}
	dir, exists, err := m.host().RuntimeDir(1000)
	if exists || !errors.Is(err, fs.ErrPermission) {
		t.Fatalf("RuntimeDir = %q, %v, %v; want false and the Stat error wrapped", dir, exists, err)
	}
	for _, want := range []string{"/run/user/1000", "cannot tell", "run again"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("err = %v, want it to name %q", err, want)
		}
	}
}

// TestHostUserSessionOffLinuxReadsNothing: where the repair does not apply nothing is
// read, not the environment, not the directory, not the account.
func TestHostUserSessionOffLinuxReadsNothing(t *testing.T) {
	m := &fakeMachine{env: map[string]string{"XDG_RUNTIME_DIR": "/custom/run"}, dirs: map[string]bool{"/custom/run": true}}
	h := m.host()
	h.Getenv = func(key string) string {
		t.Errorf("Getenv(%q): nothing may be read off Linux", key)
		return ""
	}
	got, err := h.UserSession(1000)
	if err != nil || got != (Session{}) {
		t.Errorf("UserSession off Linux = %+v, %v; want an empty Session", got, err)
	}
	if len(m.reads)+len(m.stats)+len(m.lookups) != 0 {
		t.Errorf("read %v, statted %v, looked up %v; want nothing", m.reads, m.stats, m.lookups)
	}
}

func TestUserSessionNoNeedToRepairOnNegativeEuid(t *testing.T) {
	m := &fakeMachine{linux: true}
	got, err := m.host().UserSession(-1)
	if err != nil || got != (Session{}) {
		t.Errorf("UserSession(-1) = %+v, %v; want an empty Session", got, err)
	}
	if len(m.reads)+len(m.stats)+len(m.lookups) != 0 {
		t.Errorf("read %v, statted %v, looked up %v; want nothing", m.reads, m.stats, m.lookups)
	}
}

// TestHostUserSessionMatchesTheOldFunction: on Linux the method gives the Session and the
// words of the function it shares its core with, for a derived and an inherited value
// and for a directory that is missing, is a file, or could not be statted.
func TestHostUserSessionMatchesTheOldFunction(t *testing.T) {
	denied := errors.New("permission denied")
	for _, c := range []struct {
		name string
		env  map[string]string
		dirs map[string]bool
		stat map[string]error
		dir  string
	}{
		{"derives both", nil, map[string]bool{"/run/user/1000": true}, nil, "/run/user/1000"},
		{"inherits both", map[string]string{"XDG_RUNTIME_DIR": "/custom/run", "DBUS_SESSION_BUS_ADDRESS": "unix:path=/custom/bus"},
			map[string]bool{"/custom/run": true}, nil, "/custom/run"},
		{"derives the bus from the inherited dir", map[string]string{"XDG_RUNTIME_DIR": "/custom/run"},
			map[string]bool{"/custom/run": true}, nil, "/custom/run"},
		{"missing directory", nil, nil, nil, "/run/user/1000"},
		{"a file, not a directory", nil, map[string]bool{"/run/user/1000": false}, nil, "/run/user/1000"},
		{"stat error", nil, nil, map[string]error{"/run/user/1000": denied}, "/run/user/1000"},
	} {
		m := &fakeMachine{linux: true, env: c.env, dirs: c.dirs, statErr: c.stat}
		got, err := m.host().UserSession(1000)
		isDir := func(d string) (bool, error) {
			if e := c.stat[d]; e != nil {
				return false, e
			}
			return c.dirs[d], nil
		}
		want, wantErr := UserSession(1000, env(c.env), isDir)
		if got != want {
			t.Errorf("%s: Session = %+v, want %+v", c.name, got, want)
		}
		if (err == nil) != (wantErr == nil) || (err != nil && err.Error() != wantErr.Error()) {
			t.Errorf("%s: err = %v, want %v", c.name, err, wantErr)
		}
		if !slices.Equal(m.stats, []string{c.dir}) {
			t.Errorf("%s: stat calls = %v, want only %s", c.name, m.stats, c.dir)
		}
	}
}

func TestAccountNameFallsBackToNumber(t *testing.T) {
	for _, c := range []struct {
		name  string
		names map[int]string
		want  string
	}{
		{"a name in the database", map[int]string{1000: "svc"}, "svc"},
		{"the lookup fails", nil, "1000"},
		{"an empty name", map[int]string{1000: ""}, "1000"},
		{"a name outside the grammar", map[int]string{1000: "DOMAIN\\user"}, "1000"},
		{"a command substitution", map[int]string{1000: "$(id -un)"}, "1000"},
	} {
		m := &fakeMachine{names: c.names}
		if got := m.host().AccountName(1000); got != c.want {
			t.Errorf("%s: AccountName = %q, want %q", c.name, got, c.want)
		}
	}
}

func TestHostLogin(t *testing.T) {
	for _, c := range []struct {
		name  string
		names map[int]string
		env   map[string]string
		want  Login
	}{
		{"the database first", map[int]string{1000: "svc"}, map[string]string{"LOGNAME": "other", "USER": "other"},
			Login{1000, "svc", ""}},
		{"LOGNAME when the lookup fails", nil, map[string]string{"LOGNAME": "jdoe", "USER": "other"},
			Login{1000, "jdoe", "LOGNAME"}},
		{"USER when LOGNAME is unset", nil, map[string]string{"USER": "jdoe"}, Login{1000, "jdoe", "USER"}},
		{"a LOGNAME outside the grammar is skipped", nil, map[string]string{"LOGNAME": "a;b", "USER": "jdoe"},
			Login{1000, "jdoe", "USER"}},
		{"nothing known", nil, nil, Login{UID: 1000}},
		{"neither variable is usable", nil, map[string]string{"LOGNAME": "1000", "USER": "DOMAIN\\user"},
			Login{UID: 1000}},
		{"a database name outside the grammar falls through", map[int]string{1000: "a b"},
			map[string]string{"LOGNAME": "jdoe"}, Login{1000, "jdoe", "LOGNAME"}},
	} {
		m := &fakeMachine{names: c.names, env: c.env}
		if got := m.host().Login(1000); got != c.want {
			t.Errorf("%s: Login = %+v, want %+v", c.name, got, c.want)
		}
	}
}

func TestHostHardLimitReadsProcSelfLimits(t *testing.T) {
	m := &fakeMachine{files: map[string]string{"/proc/self/limits": procLimits()}}
	for name, want := range map[string]int{"Max core file size": 0, "Max open files": 524288, "Max cpu time": Unbounded} {
		if got, err := m.host().HardLimit(name); err != nil || got != want {
			t.Errorf("HardLimit(%q) = %d, %v; want %d", name, got, err, want)
		}
	}
	for _, r := range m.reads {
		if r != "/proc/self/limits" {
			t.Errorf("read %q, want only /proc/self/limits", r)
		}
	}
	if len(m.reads) != 3 {
		t.Errorf("reads = %v, want one per call", m.reads)
	}
}

// TestHostHardLimitWithoutProcIsErrNoLimits: a read that fails or returns nothing is
// ErrNoLimits (the cause still reachable), and a missing line is a plain error that a
// caller must not treat as a host with no /proc.
func TestHostHardLimitWithoutProcIsErrNoLimits(t *testing.T) {
	cause := errors.New("read failed")
	for _, c := range []struct {
		name  string
		m     fakeMachine
		cause error
	}{
		{"a missing file", fakeMachine{}, fs.ErrNotExist},
		{"a failed read", fakeMachine{readErr: map[string]error{"/proc/self/limits": cause}}, cause},
		{"an empty read", fakeMachine{files: map[string]string{"/proc/self/limits": " \n"}}, nil},
	} {
		_, err := c.m.host().HardLimit("Max core file size")
		if !errors.Is(err, ErrNoLimits) {
			t.Errorf("%s: err = %v, want ErrNoLimits", c.name, err)
		}
		if c.cause != nil && !errors.Is(err, c.cause) {
			t.Errorf("%s: err = %v, want the cause wrapped", c.name, err)
		}
	}
	m := &fakeMachine{files: map[string]string{"/proc/self/limits": procLimits()}}
	_, err := m.host().HardLimit("Max bogus")
	if err == nil || errors.Is(err, ErrNoLimits) || !strings.Contains(err.Error(), `"Max bogus"`) {
		t.Errorf("a missing line must be a plain error naming it, got %v", err)
	}
}

func TestOSHostFieldsAreSet(t *testing.T) {
	h := OSHost()
	if h.ReadFile == nil || h.Stat == nil || h.Getenv == nil || h.LookupID == nil {
		t.Error("OSHost left a field nil")
	}
	if h.Linux != (runtime.GOOS == "linux") {
		t.Errorf("Linux = %v on %s", h.Linux, runtime.GOOS)
	}
}

func TestLookupNameReturnsTheUsernameAndPassesTheErrorOn(t *testing.T) {
	var asked []string
	lookup := lookupName(func(id string) (*user.User, error) {
		asked = append(asked, id)
		return &user.User{Username: "svc"}, nil
	})
	if name, err := lookup(1000); name != "svc" || err != nil || !slices.Equal(asked, []string{"1000"}) {
		t.Errorf("lookup(1000) = %q, %v after asking %v; want svc, nil after asking 1000", name, err, asked)
	}
	cause := errors.New("unknown userid 7")
	lookup = lookupName(func(string) (*user.User, error) { return nil, cause })
	if name, err := lookup(7); name != "" || !errors.Is(err, cause) {
		t.Errorf("lookup(7) = %q, %v; want no name and the error", name, err)
	}
}

// TestLoginGrammar is the grammar every printed account name is held to.
func TestLoginGrammar(t *testing.T) {
	for _, c := range []struct {
		in string
		ok bool
	}{
		{"svc", true}, {"_svc", true}, {"j.doe", true}, {"jdoe@example.com", true}, {"1abc", true},
		{"A-B_c", true}, {strings.Repeat("a", 256), true},
		{"", false}, {"12345", false}, {"-svc", false}, {".svc", false}, {"@svc", false}, {"a b", false},
		{"a;b", false}, {"$(id -un)", false}, {"a`id`", false}, {"a\nb", false}, {"DOMAIN\\user", false},
		{"j\u00f6e", false}, {strings.Repeat("a", 257), false},
	} {
		if got := validLogin(c.in); got != c.ok {
			t.Errorf("validLogin(%q) = %v, want %v", c.in, got, c.ok)
		}
	}
}

// TestHostNeverTouchesTheMachine: every method reads only what it names, through the
// injected Host, and an unrelated path is never asked for.
func TestHostNeverTouchesTheMachine(t *testing.T) {
	m := &fakeMachine{linux: true, files: map[string]string{"/proc/self/limits": procLimits()},
		dirs: map[string]bool{"/run/user/1000": true}, names: map[int]string{1000: "svc"}}
	h := m.host()
	h.SubIDs()
	if _, err := h.HardLimit("Max open files"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := h.RuntimeDir(1000); err != nil {
		t.Fatal(err)
	}
	if _, err := h.UserSession(1000); err != nil {
		t.Fatal(err)
	}
	h.AccountName(1000)
	h.Login(1000)
	if want := []string{"/etc/subuid", "/etc/subgid", "/proc/self/limits"}; !slices.Equal(m.reads, want) {
		t.Errorf("read %v, want %v", m.reads, want)
	}
	if want := []string{"/run/user/1000", "/run/user/1000"}; !slices.Equal(m.stats, want) {
		t.Errorf("statted %v, want only the runtime directory %v", m.stats, want)
	}
	if want := []int{1000, 1000}; !slices.Equal(m.lookups, want) {
		t.Errorf("looked up %v, want only uid 1000 %v", m.lookups, want)
	}
}
