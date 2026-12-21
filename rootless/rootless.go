// Package rootless holds the rules and host checks for running podman as an ordinary
// user that solmq-conn-util and solace-util share: rootless unless rootful is asked
// for, the user session systemctl --user needs, linger, the session's core limit, and
// whether the container's ids fit the user's subordinate ranges.
//
// The reads (the two sub-id files, /proc/self/limits, the runtime directory, the
// account lookup and the environment) go through the injected Host, so a test fake
// sees every one and no child process is started for them; OSHost is the real one.
// The pure checks still take what was read and return an error that says what is
// wrong and how to fix it. A tool may append its own remedy, such as a config key or
// a drop-in file it writes, to an error from here. A tool that embeds the shared
// env blocks names the rootful setting by envblock.KeyRootful ("podman.rootful").
package rootless

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

const (
	runtimeDirKey  = "XDG_RUNTIME_DIR"
	busKey         = "DBUS_SESSION_BUS_ADDRESS"
	runtimeDirBase = "/run/user/"

	// subIDFloor and subIDBlock are shadow-utils' own SUB_UID_MIN and SUB_UID_COUNT
	// defaults, where a range would start and how wide it would be had useradd
	// allocated one.
	subIDFloor = 100000
	subIDBlock = 65536
)

// Decide applies the rootless rule both tools follow and reports whether to deploy
// rootless. Rootless is the default: rootful podman is deployed only when asked for.
// rootful is the tool's setting that asks for it, false when unset, and key is how
// the tool names that setting in its config, such as "podman.rootful", for the
// refusals; for a tool that embeds the shared blocks it is envblock.KeyRootful. euid is
// the effective uid, or -1 where the host has no effective uid.
//
// An ordinary user deploys rootless as itself, and asking for rootful as one is
// refused, since rootful needs root. Root deploys rootful only when asked; root
// without it is refused, because deploying on behalf of a rootless user is not built
// yet and rootful is never assumed. With no euid to compare against, the setting
// stands, so an artifact still renders. The bool is meaningless when the error is not
// nil.
func Decide(euid int, rootful bool, key string) (bool, error) {
	switch {
	case euid < 0:
		return !rootful, nil
	case rootful && euid != 0:
		return false, fmt.Errorf("%s=true requires root, but running as euid %d; re-run with sudo -- or "+
			"remove %s to deploy rootless as this user", key, euid, key)
	case !rootful && euid == 0:
		return false, fmt.Errorf("running as root (euid 0), and rootful podman is deployed only when asked "+
			"for: set %s=true to deploy the rootful engine -- or run as the rootless user itself, without sudo",
			key)
	}
	return !rootful, nil
}

// Session is the user session `systemctl --user` and loginctl talk through: the
// runtime directory and the D-Bus address in it. A Derived field marks a value
// UserSession made up because the environment did not carry it; the others were
// inherited and are left as they are.
type Session struct {
	// RuntimeDir is XDG_RUNTIME_DIR, /run/user/<euid> when derived.
	RuntimeDir        string
	RuntimeDirDerived bool

	// Bus is DBUS_SESSION_BUS_ADDRESS, unix:path=<RuntimeDir>/bus when derived.
	Bus        string
	BusDerived bool
}

// userSession repairs the session sudo, su and cron strip: each of
// XDG_RUNTIME_DIR and DBUS_SESSION_BUS_ADDRESS is kept when set and derived when
// not. The runtime directory, inherited or derived, must exist before anything is
// exported, or the failure would surface later as an obscure systemctl error;
// isDir reports whether it does, and an error from it is a probe that could not
// run, not a missing directory. getenv is os.Getenv.
//
// Export the result with Env before the first `systemctl --user`, and memoise it per
// run. With no POSIX euid (-1) there is nothing to repair, and the Session is empty.
// Host.UserSession reads it through the Host and repairs nothing off Linux.
func userSession(euid int, getenv func(string) string, isDir func(string) (bool, error)) (Session, error) {
	if euid < 0 {
		return Session{}, nil
	}
	s := Session{RuntimeDir: getenv(runtimeDirKey)}
	if s.RuntimeDir == "" {
		s.RuntimeDir, s.RuntimeDirDerived = runtimeDirBase+strconv.Itoa(euid), true
	}
	ok, err := isDir(s.RuntimeDir)
	if err != nil {
		return Session{}, fmt.Errorf("rootless: cannot tell whether the user runtime directory %s exists: %w; "+
			"fix what stopped the probe, then run again", s.RuntimeDir, err)
	}
	if !ok {
		return Session{}, fmt.Errorf("the user runtime directory %s does not exist, so `systemctl --user` and "+
			"`loginctl` have no bus to talk to.\n"+
			"  Either this process is running under sudo/su/cron (which strip %s -- run as the rootless "+
			"user's own login session instead), or that user has no session at all "+
			"(`loginctl enable-linger <user>` is what makes %s%d persist without one)",
			s.RuntimeDir, runtimeDirKey, runtimeDirBase, euid)
	}
	s.Bus = getenv(busKey)
	if s.Bus == "" {
		s.Bus, s.BusDerived = "unix:path="+s.RuntimeDir+"/bus", true
	}
	return s, nil
}

// Env is the derived values as KEY=VALUE entries, for os.Setenv or runner.Cmd.Env.
// An inherited value is not repeated, so exporting these never overwrites one.
func (s Session) Env() []string {
	var env []string
	if s.RuntimeDirDerived {
		env = append(env, runtimeDirKey+"="+s.RuntimeDir)
	}
	if s.BusDerived {
		env = append(env, busKey+"="+s.Bus)
	}
	return env
}

// String reports both values and where each came from, such as
// "XDG_RUNTIME_DIR=/run/user/1000 (derived) DBUS_SESSION_BUS_ADDRESS=unix:path=/run/user/1000/bus (derived)".
func (s Session) String() string {
	return fmt.Sprintf("%s=%s (%s) %s=%s (%s)",
		runtimeDirKey, s.RuntimeDir, origin(s.RuntimeDirDerived), busKey, s.Bus, origin(s.BusDerived))
}

func origin(derived bool) string {
	if derived {
		return "derived"
	}
	return "inherited"
}

// CheckLinger refuses a user whose linger state, as systemd.ParseLinger read it, is
// not "yes". Without linger, systemd stops the user's manager at logout, taking a
// rootless unit with it, and starts nothing at boot, whatever the unit's WantedBy
// says.
func CheckLinger(uid int, state string) error {
	if state == "yes" {
		return nil
	}
	return fmt.Errorf("linger is not enabled for uid %d (Linger=%s), so its user units stop at logout and "+
		"do not start at boot.\n"+
		"  Run:\n"+
		"    loginctl enable-linger", uid, state)
}

// Unbounded is a limit with no ceiling: systemd's "infinity", the shell's
// "unlimited".
const Unbounded = math.MaxInt

// ParseLimit reads one limit value: a decimal, or "infinity" or "unlimited" for
// Unbounded. source names where v came from, for the error.
func ParseLimit(v, source string) (int, error) {
	switch v {
	case "infinity", "unlimited":
		return Unbounded, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("cannot parse the limit %q from %s: %w", v, source, err)
	}
	return n, nil
}

// LimitText writes a limit for a message, with Unbounded as "infinity" rather than
// an implausible number.
func LimitText(v int) string {
	if v == Unbounded {
		return "infinity"
	}
	return strconv.Itoa(v)
}

// hardLimit is the hard limit on the line of procLimits named name, such as
// "Max core file size". The kernel pads each name to a wide column, so the name is
// everything before the first run of two spaces, and is matched whole. After it
// come the soft limit, the hard limit and, on most lines, the units. Host.HardLimit
// reads /proc/self/limits and then does this.
func hardLimit(procLimits, name string) (int, error) {
	for _, line := range strings.Split(procLimits, "\n") {
		label, rest, ok := strings.Cut(line, "  ")
		if !ok || strings.TrimSpace(label) != name {
			continue
		}
		f := strings.Fields(rest)
		if len(f) < 2 {
			return 0, fmt.Errorf("rootless: /proc/self/limits line %q has no hard limit; read it on the Linux "+
				"host that runs podman", line)
		}
		return ParseLimit(f[1], "/proc/self/limits "+name)
	}
	return 0, fmt.Errorf("rootless: /proc/self/limits has no %q line; read it on the Linux host that runs podman",
		name)
}

// CheckCore refuses a session whose hard core limit is below need, the core ulimit
// the container asks for. `podman exec` gives the process it starts the container's
// limits from this session, and an unprivileged runtime cannot raise a hard limit,
// so the container starts but every command run inside it fails.
func CheckCore(hard, need int) error {
	if hard >= need {
		return nil
	}
	return fmt.Errorf("session core is %s, needs %s: podman exec, and so every command run inside the "+
		"container, would fail with `setrlimit RLIMIT_CORE: Operation not permitted`. Raise this user's hard "+
		"core limit to %s, or lower the container's core ulimit to %s or less",
		LimitText(hard), LimitText(need), LimitText(need), LimitText(hard))
}

// idMapGap decides one map for CheckIDMaps: id 0 passes, an empty map
// refuses with no ranges, and a map that does not reach id refuses with its trimmed
// text.
func idMapGap(out string, id int) (ranges string, refused bool) {
	if id == 0 {
		return "", false
	}
	ranges = strings.TrimSpace(out)
	return ranges, ranges == "" || !covers(ranges, id)
}

// covers reports whether id falls inside any containerID:size range of ranges. A
// pair that does not parse is skipped rather than refused: podman owns the format.
func covers(ranges string, id int) bool {
	for _, pair := range strings.Fields(ranges) {
		first, size, found := strings.Cut(pair, ":")
		if !found {
			continue
		}
		start, err := strconv.Atoi(first)
		if err != nil {
			continue
		}
		n, err := strconv.Atoi(size)
		if err != nil {
			continue
		}
		if id >= start && id < start+n {
			return true
		}
	}
	return false
}

// nextFreeRange proposes a subordinate range for a user that needs need ids (a
// container id N needs N+1): max(65536, need) ids, starting at 100000 or past the
// end of every range in subids, the contents of /etc/subuid and /etc/subgid
// together. Two users sharing a range map to the same host ids, which is why it is
// computed rather than fixed. A line that is not name:start:count is skipped. With
// the files unreadable, pass "" and report the result as not computed to subIDFix.
// Ranges an NSS source (such as SSSD) grants are not in the files, so the proposal
// is still worth checking on such a host. SubIDRefusal computes the range itself from a
// SubIDs.
func nextFreeRange(subids string, need int) (start, end int) {
	size := max(subIDBlock, need)
	highest := subIDFloor
	for line := range strings.SplitSeq(strings.TrimSpace(subids), "\n") {
		f := strings.Split(strings.TrimSpace(line), ":")
		if len(f) != 3 {
			continue
		}
		first, err1 := strconv.Atoi(f[1])
		count, err2 := strconv.Atoi(f[2])
		if err1 != nil || err2 != nil {
			continue
		}
		if first+count > highest {
			highest = first + count
		}
	}
	return highest, highest + size - 1
}

// subIDFix is the fix text for SubIDRefusal: header, the usermod line
// naming who, and the migrate line.
func subIDFix(header, who string, start, end int, computed bool) string {
	caveat := ""
	if !computed {
		caveat = "   # /etc/subuid unreadable: check this does not overlap"
	}
	return fmt.Sprintf("%s\n"+
		"    sudo usermod --add-subuids %d-%d --add-subgids %d-%d %s%s\n"+
		"  then, as this user:\n"+
		"    podman system migrate", header, start, end, start, end, who, caveat)
}
