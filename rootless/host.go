package rootless

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/user"
	"runtime"
	"strconv"
	"strings"
)

const (
	subuidPath     = "/etc/subuid"
	subgidPath     = "/etc/subgid"
	procLimitsPath = "/proc/self/limits"

	// loginMax is the longest login name the grammar accepts.
	loginMax = 256
)

// ErrNoLimits marks a /proc/self/limits that could not be read or came back empty,
// as on a host with no /proc. Host.HardLimit wraps it, and the cause when there is
// one, so a caller can skip the check and still find what stopped the read.
var ErrNoLimits = errors.New("rootless: no limits to read from /proc/self/limits")

// Host is what the rootless reads go through: the two sub-id files, /proc/self/limits,
// the runtime directory, the account lookup and the environment. No read starts a
// child process. Every field is required and none is checked for nil; OSHost fills
// them all, and a test fills the ones its test reads.
type Host struct {
	// ReadFile is os.ReadFile.
	ReadFile func(name string) ([]byte, error)

	// Stat is os.Stat.
	Stat func(name string) (fs.FileInfo, error)

	// Getenv is os.Getenv.
	Getenv func(key string) string

	// LookupID names the account of uid, as the system's account database knows it.
	LookupID func(uid int) (name string, err error)

	// Linux is true where the user session repair applies: on Linux. UserSession
	// reads nothing and repairs nothing when it is false.
	Linux bool
}

// OSHost is the real Host: os.ReadFile, os.Stat, os.Getenv, user.LookupId and
// runtime.GOOS. user.LookupId reads /etc/passwd only when cgo is off, so a directory
// (LDAP or AD) account is not found by it; AccountName and Login allow for that.
func OSHost() Host {
	return Host{
		ReadFile: os.ReadFile,
		Stat:     os.Stat,
		Getenv:   os.Getenv,
		LookupID: lookupName(user.LookupId),
		Linux:    runtime.GOOS == "linux",
	}
}

// lookupName builds Host.LookupID from a user.LookupId, which takes the uid as text.
func lookupName(find func(string) (*user.User, error)) func(int) (string, error) {
	return func(uid int) (string, error) {
		u, err := find(strconv.Itoa(uid))
		if err != nil {
			return "", err
		}
		return u.Username, nil
	}
}

// SubIDs is the text of /etc/subuid and /etc/subgid. Readable is true only when both
// were read; a file that was read keeps its text when the other was not.
type SubIDs struct {
	Subuid, Subgid string
	Readable       bool
}

// SubIDs reads /etc/subuid and /etc/subgid. A file that cannot be read, a missing one
// included, is a fact and not a failure: Readable is false, and the refusal that
// uses it says so. Ranges an NSS source (such as SSSD) grants are not in the files.
func (h Host) SubIDs() SubIDs {
	read := func(name string) (string, bool) {
		b, err := h.ReadFile(name)
		if err != nil {
			return "", false
		}
		return string(b), true
	}
	uids, okU := read(subuidPath)
	gids, okG := read(subgidPath)
	return SubIDs{Subuid: uids, Subgid: gids, Readable: okU && okG}
}

// statDir reports whether name is a directory. A missing path is false with no error;
// any other Stat error is returned as it is.
func statDir(stat func(string) (fs.FileInfo, error), name string) (bool, error) {
	fi, err := stat(name)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return fi.IsDir(), nil
}

// RuntimeDir is the user runtime directory, $XDG_RUNTIME_DIR or else /run/user/<euid>,
// and whether it is a directory. A missing path is false with a nil error, and so is
// one that is not a directory; any other Stat error is returned, since a probe that
// could not run says nothing about the directory. An inherited value is kept as it is.
func (h Host) RuntimeDir(euid int) (dir string, exists bool, err error) {
	dir = h.Getenv(runtimeDirKey)
	if dir == "" {
		dir = runtimeDirBase + strconv.Itoa(euid)
	}
	exists, err = statDir(h.Stat, dir)
	if err != nil {
		return dir, false, fmt.Errorf("rootless: cannot tell whether the user runtime directory %s exists: %w; "+
			"fix what stopped the stat, then run again", dir, err)
	}
	return dir, exists, nil
}

// UserSession is the package's UserSession read through h: the same Session and the
// same errors, with one difference. Where h.Linux is false or euid is negative there
// is nothing to repair, and the Session is empty and nothing is read.
func (h Host) UserSession(euid int) (Session, error) {
	if !h.Linux || euid < 0 {
		return Session{}, nil
	}
	return UserSession(euid, h.Getenv, func(dir string) (bool, error) { return statDir(h.Stat, dir) })
}

// HardLimit is the hard limit named name (such as "Max core file size") in
// /proc/self/limits. A read that fails, or returns nothing, is ErrNoLimits (wrapping
// the cause when there is one); a missing or malformed line is the plain error of
// the package's HardLimit, which this calls.
func (h Host) HardLimit(name string) (int, error) {
	b, err := h.ReadFile(procLimitsPath)
	if err != nil {
		return 0, fmt.Errorf("%w: %w; read it on the Linux host that runs podman", ErrNoLimits, err)
	}
	if strings.TrimSpace(string(b)) == "" {
		return 0, fmt.Errorf("%w: the file is empty; read it on the Linux host that runs podman", ErrNoLimits)
	}
	return HardLimit(string(b), name)
}

// AccountName is the login name of uid when the lookup finds one inside the login
// grammar, and the uid in decimal otherwise. The number serves where a number works,
// such as `loginctl enable-linger`, and in matching /etc/subuid lines; for a usermod
// line use Login, since usermod takes a login name and not a uid.
func (h Host) AccountName(uid int) string {
	if name, err := h.LookupID(uid); err == nil && validLogin(name) {
		return name
	}
	return strconv.Itoa(uid)
}

// Login is the account of a uid as a usermod line names it. UID is always set. Name
// is its login name, empty when none is known. From is empty when Name is the account
// database's, and "LOGNAME" or "USER" when Name is that variable's value.
type Login struct {
	UID        int
	Name, From string
}

// Login finds the login name of uid: the lookup's name when it is inside the login
// grammar, else $LOGNAME, then $USER, the first that is. A name from the environment
// is not checked against the account database, since the lookup has already failed
// to find one; From says so, and SubIDRefusal asks the administrator to check it.
func (h Host) Login(uid int) Login {
	l := Login{UID: uid}
	if name, err := h.LookupID(uid); err == nil && validLogin(name) {
		l.Name = name
		return l
	}
	for _, key := range []string{"LOGNAME", "USER"} {
		if v := h.Getenv(key); validLogin(v) {
			l.Name, l.From = v, key
			return l
		}
	}
	return l
}

// validLogin is the login-name grammar: 1 to 256 bytes, each an ASCII letter, digit,
// '_', '.', '-' or '@'; the first a letter, digit or '_'; and not all digits, since
// usermod reads a number as a name. Nothing a shell reads as syntax passes, and a
// DOMAIN\user name does not either, so it is never printed into a command.
func validLogin(s string) bool {
	if s == "" || len(s) > loginMax {
		return false
	}
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c >= '0' && c <= '9', c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c == '_':
		case c == '.' || c == '-' || c == '@':
			if i == 0 {
				return false
			}
		default:
			return false
		}
	}
	return !isNumber(s)
}

// isNumber reports whether s is one or more ASCII digits.
func isNumber(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}
