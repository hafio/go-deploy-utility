package rootless

import (
	"fmt"

	"github.com/hafio/go-deploy-utility/podman"
)

// IDMapError is a container id the user's mapping does not reach. File is "subuid"
// for a uid and "subgid" for a gid, ID is the container id, and Ranges is the map as
// podman printed it, trimmed, empty when the user has no allocation. Its text names
// no config key: a tool puts its own key in front, or words its report from the
// fields.
type IDMapError struct {
	File   string
	ID     int
	Ranges string
}

func (e *IDMapError) Error() string {
	kind := "gid"
	if e.File == "subuid" {
		kind = "uid"
	}
	if e.Ranges == "" {
		return fmt.Sprintf("this user has no %s allocation, so container %s %d cannot be mapped",
			e.File, kind, e.ID)
	}
	return fmt.Sprintf("container %s %d is outside this user's %s ranges (%s)", kind, e.ID, e.File, e.Ranges)
}

// CheckIDMaps refuses a run-as uid or gid that the user's mapping does not reach:
// uid against maps.UID, then gid against maps.GID, and the first that fails is
// returned. It is nil when both pass. Id 0 always passes, since it is the invoking
// user itself. Call it only when deploying rootless, since rootful podman reports no
// mappings.
//
// The result is a *IDMapError, so compare it with nil before assigning it to an
// error variable: a nil *IDMapError inside an error is not nil. Pass it to
// SubIDRefusal for how to fix it.
func CheckIDMaps(maps podman.IDMaps, uid, gid int) *IDMapError {
	for _, c := range []struct {
		file, out string
		id        int
	}{
		{"subuid", maps.UID, uid},
		{"subgid", maps.GID, gid},
	} {
		if ranges, refused := idMapGap(c.out, c.id); refused {
			return &IDMapError{File: c.file, ID: c.id, Ranges: ranges}
		}
	}
	return nil
}

// SubIDRefusal is cause, a period, a newline, then how to fix it: the usermod line an
// administrator runs, and the `podman system migrate` the user runs after. It is
// pure. uid and gid are the container's run-as ids; the range starts past every range
// in both files, at 100000 or above, and holds max(65536, max(uid, gid)+1) ids, so
// one command fixes both maps. With ids.Readable false the line says to check that
// the range does not overlap. cause is wrapped, so errors.As still finds an
// *IDMapError in it. A tool appends only its own alternative.
//
// login is held to the login-name grammar here, since a tool can build one by hand.
// The fix has three texts:
//   - a Name inside the grammar with no From: the account database's name, in the
//     lines SubIDFix prints;
//   - a Name inside the grammar with From "LOGNAME" or "USER": the same command under
//     a header that asks the administrator to check that Name is the login name of
//     the uid;
//   - anything else: a placeholder in the Name's place, under a header saying usermod
//     takes a login name and not a uid. A rejected Name or From is never printed.
func SubIDRefusal(cause error, login Login, uid, gid int, ids SubIDs) error {
	start, end := NextFreeRange(ids.Subuid+"\n"+ids.Subgid, max(uid, gid)+1)
	return fmt.Errorf("%w.\n%s", cause, loginFix(login, start, end, ids.Readable))
}

// loginFix is the fix text for login, in the three forms SubIDRefusal documents.
func loginFix(login Login, start, end int, computed bool) string {
	const run = "  Ask an administrator to run"
	if validLogin(login.Name) {
		switch login.From {
		case "":
			return subIDFix(run+":", login.Name, start, end, computed)
		case "LOGNAME", "USER":
			header := fmt.Sprintf("%s, after checking that %s is the login name of uid %d (it is the value of $%s):",
				run, login.Name, login.UID, login.From)
			return subIDFix(header, login.Name, start, end, computed)
		}
	}
	header := fmt.Sprintf("%s, with the login name of uid %d in its place (usermod takes a login name, not a uid):",
		run, login.UID)
	return subIDFix(header, fmt.Sprintf("<login name of uid %d>", login.UID), start, end, computed)
}

// LingerFix is how to fix a CheckLinger refusal: the loginctl line an administrator
// runs for user. loginctl takes a login name or a numeric uid, so user is printed
// when it is all digits or inside the login-name grammar; any other text is never
// printed, and the line ends in a placeholder.
func LingerFix(user string) string {
	if !isNumber(user) && !validLogin(user) {
		user = "<login name or uid>"
	}
	return "  Ask an administrator to run:\n" +
		"    sudo loginctl enable-linger " + user
}
