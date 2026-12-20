package rootless

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/podman"
)

// refuse is the refusal a tool builds: the first failing map as the cause, the fix
// after it.
func refuse(t *testing.T, maps podman.IDMaps, login Login, uid, gid int, ids SubIDs) error {
	t.Helper()
	e := CheckIDMaps(maps, uid, gid)
	if e == nil {
		t.Fatalf("CheckIDMaps(%+v, %d, %d) = nil, want a refusal", maps, uid, gid)
	}
	return SubIDRefusal(e, login, uid, gid, ids)
}

func fixLines(header, who, caveat string) string {
	return header + "\n" +
		"    sudo usermod --add-subuids 100000-165535 --add-subgids 100000-165535 " + who + caveat + "\n" +
		"  then, as this user:\n" +
		"    podman system migrate"
}

const overlapNote = "   # /etc/subuid unreadable: check this does not overlap"

// TestCheckIDMappingRefusesAnUnmappedRunUser: a run-as uid past a range that stops well
// below it is refused, with the diagnosis and the command and not the mechanism.
func TestCheckIDMappingRefusesAnUnmappedRunUser(t *testing.T) {
	maps := podman.IDMaps{UID: "0:1 1:10 ", GID: "0:1 1:10 "}
	e := CheckIDMaps(maps, 1000, 0)
	if e == nil || *e != (IDMapError{File: "subuid", ID: 1000, Ranges: "0:1 1:10"}) {
		t.Fatalf("CheckIDMaps = %+v, want subuid 1000 with the trimmed ranges", e)
	}
	err := refuse(t, maps, Login{UID: 1000, Name: "svc"}, 1000, 0, SubIDs{Readable: true})
	for _, want := range []string{"1000", "subuid", "container uid", "usermod --add-subuids", "podman system migrate"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the error must mention %q, got: %v", want, err)
		}
	}
}

// TestCheckIDMappingPassesGidZeroWithAnEmptyGIDMap: container gid 0 is the invoking
// user's own primary group, so it needs no subgid allocation, and a user with none
// (the usual useradd account has a subuid range only) must not be refused for it.
func TestCheckIDMappingPassesGidZeroWithAnEmptyGIDMap(t *testing.T) {
	if e := CheckIDMaps(podman.IDMaps{UID: "0:1 1:65536 ", GID: ""}, 1000, 0); e != nil {
		t.Fatalf("run-as 1000:0 needs no subgid allocation: %v", e)
	}
}

// TestCheckIDMappingRefusesWhenNothingIsAllocated is the case a useradd --system or a
// directory (LDAP or AD) account arrives in: an empty map is an answer about this
// account, and every non-zero id is unusable.
func TestCheckIDMappingRefusesWhenNothingIsAllocated(t *testing.T) {
	err := refuse(t, podman.IDMaps{}, Login{UID: 1000, Name: "svc"}, 1000, 0, SubIDs{Readable: true})
	for _, want := range []string{"no subuid allocation", "usermod --add-subuids", "podman system migrate"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the error must mention %q, got: %v", want, err)
		}
	}
}

// TestIDMappingCommandsNameTheAccountLiterally: the privileged line is meant to be
// forwarded to an administrator, so a $(id -un) in it would resolve to whoever ends up
// running it rather than to the account that needs the range.
func TestIDMappingCommandsNameTheAccountLiterally(t *testing.T) {
	small := podman.IDMaps{UID: "0:1 1:10 ", GID: "0:1 1:10 "}
	err := refuse(t, small, Login{UID: 1000, Name: "solace-svc"}, 1000, 0, SubIDs{Readable: true})
	if !strings.Contains(err.Error(), "--add-subgids 100000-165535 solace-svc") {
		t.Errorf("the handed-over command must name the account literally, got: %v", err)
	}
	err = refuse(t, small, Login{UID: 1000, Name: "$(id -un)"}, 1000, 0, SubIDs{Readable: true})
	if strings.Contains(err.Error(), "$(id -un)") {
		t.Errorf("a command substitution would resolve to whoever runs it: %v", err)
	}
}

// TestSuggestSubIDRangeAvoidsExistingAllocations is why the range is computed rather
// than hardcoded: two accounts sharing a range map to the same host ids.
func TestSuggestSubIDRangeAvoidsExistingAllocations(t *testing.T) {
	for _, tc := range []struct {
		name       string
		etc        string
		uid        int
		start, end int
	}{
		{"empty host starts at the floor", "", 1000, 100000, 165535},
		{"next block after one account", "alice:100000:65536\nalice:100000:65536", 1000, 165536, 231071},
		{
			"highest wins regardless of order",
			"bob:200000:65536\nalice:100000:65536\ncarol:165536:65536",
			1000, 265536, 331071,
		},
		{"junk lines are skipped", "not-a-range\nalice:abc:65536\nalice:100000:65536", 1000, 165536, 231071},
		{"a large need widens the block", "", 1000001, 100000, 1100001},
	} {
		err := SubIDRefusal(errors.New("refused"), Login{UID: 1000, Name: "svc"}, tc.uid, 0,
			SubIDs{Subuid: tc.etc, Readable: true})
		want := fmt.Sprintf("--add-subuids %d-%d --add-subgids %d-%d svc", tc.start, tc.end, tc.start, tc.end)
		if !strings.Contains(err.Error(), want) {
			t.Errorf("%s: want %q in:\n%v", tc.name, want, err)
		}
		if tc.end-tc.start+1 < tc.uid+1 {
			t.Errorf("%s: range covers %d ids, need %d", tc.name, tc.end-tc.start+1, tc.uid+1)
		}
	}
}

// TestSuggestSubIDRangeSaysWhenItIsGuessing: files that could not be read mean the
// proposal is a convention rather than an answer, and the refusal has to say so.
func TestSuggestSubIDRangeSaysWhenItIsGuessing(t *testing.T) {
	err := SubIDRefusal(errors.New("refused"), Login{UID: 1000, Name: "svc"}, 1000, 0, SubIDs{})
	if !strings.Contains(err.Error(), "unreadable") || !strings.Contains(err.Error(), "overlap") {
		t.Errorf("an uncomputed range must be flagged as one to check, got: %v", err)
	}
	if !strings.Contains(err.Error(), "100000-165535") {
		t.Errorf("the guess starts at the floor, got: %v", err)
	}
}

// TestIDMappingErrProposesTheNextFreeBlock ties the computation to the message an
// operator actually forwards.
func TestIDMappingErrProposesTheNextFreeBlock(t *testing.T) {
	err := refuse(t, podman.IDMaps{}, Login{UID: 1000, Name: "solace-svc"}, 1000, 0,
		SubIDs{Subuid: "alice:100000:65536\n", Readable: true})
	if !strings.Contains(err.Error(), "--add-subuids 165536-231071 --add-subgids 165536-231071 solace-svc") {
		t.Errorf("the command must propose the next free block for this account, got: %v", err)
	}
	if strings.Contains(err.Error(), "overlap") {
		t.Errorf("a computed range needs no overlap caveat, got: %v", err)
	}
}

// TestCheckLingerRefusesWhenDisabled: the shared refusal names the consequence and the
// command, no broker, and LingerFix names the account for the administrator.
func TestCheckLingerRefusesWhenDisabled(t *testing.T) {
	err := CheckLinger(1000, "no")
	if err == nil {
		t.Fatal("linger off must refuse: systemd stops the user's units at logout")
	}
	for _, want := range []string{"linger is not enabled", "logout", "start at boot", "loginctl enable-linger"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the error must mention %q, got: %v", want, err)
		}
	}
	if strings.Contains(err.Error(), "broker") {
		t.Errorf("the shared refusal names no broker, got: %v", err)
	}
	if fix := LingerFix("svc"); !strings.Contains(fix, "sudo loginctl enable-linger svc") {
		t.Errorf("the fix must name the account, got: %s", fix)
	}
}

func TestSubIDRefusalRangeSizedFromLargerOfUIDAndGID(t *testing.T) {
	login := Login{UID: 1000, Name: "svc"}
	for _, c := range []struct {
		name     string
		uid, gid int
		want     string
	}{
		{"the gid is larger", 10, 2000000, "100000-2100000"},
		{"the uid is larger", 2000000, 10, "100000-2100000"},
		{"both small keeps the standard block", 1000, 1000, "100000-165535"},
	} {
		err := SubIDRefusal(errors.New("refused"), login, c.uid, c.gid, SubIDs{Readable: true})
		want := fmt.Sprintf("--add-subuids %s --add-subgids %s svc", c.want, c.want)
		if !strings.Contains(err.Error(), want) {
			t.Errorf("%s: want %q in:\n%v", c.name, want, err)
		}
	}
}

func TestCheckIDMapErrorType(t *testing.T) {
	maps := podman.IDMaps{UID: "0:1 1:10 ", GID: "0:1 1:10 "}
	// The uid is checked first, so a pair that fails both reports the uid.
	e := CheckIDMaps(maps, 1000, 1000)
	if e == nil || e.File != "subuid" || e.ID != 1000 || e.Ranges != "0:1 1:10" {
		t.Fatalf("CheckIDMaps = %+v, want the subuid failure first", e)
	}
	if g := CheckIDMaps(podman.IDMaps{UID: "0:1 1:65536 ", GID: maps.GID}, 1000, 1000); g == nil || g.File != "subgid" {
		t.Errorf("CheckIDMaps with only the gid short = %+v, want subgid", g)
	}
	if n := CheckIDMaps(podman.IDMaps{UID: "0:1 1:65536 ", GID: "0:1 1:65536 "}, 1000, 1000); n != nil {
		t.Errorf("CheckIDMaps with both covered = %+v, want nil", n)
	}

	// errors.As finds it through the refusal, which wraps the cause.
	err := SubIDRefusal(e, Login{UID: 1000, Name: "svc"}, 1000, 1000, SubIDs{Readable: true})
	var got *IDMapError
	if !errors.As(err, &got) || got != e {
		t.Errorf("errors.As found %v, want the cause", got)
	}
	if !strings.HasPrefix(err.Error(), e.Error()+".\n  Ask an administrator") {
		t.Errorf("refusal = %q, want the cause, a period, a newline and the fix", err)
	}

	for _, c := range []struct {
		e    IDMapError
		want string
	}{
		{IDMapError{"subuid", 1000, ""}, "this user has no subuid allocation, so container uid 1000 cannot be mapped"},
		{IDMapError{"subgid", 7, ""}, "this user has no subgid allocation, so container gid 7 cannot be mapped"},
		{IDMapError{"subuid", 1000, "0:1 1:10"}, "container uid 1000 is outside this user's subuid ranges (0:1 1:10)"},
		{IDMapError{"subgid", 7, "0:1"}, "container gid 7 is outside this user's subgid ranges (0:1)"},
	} {
		if got := c.e.Error(); got != c.want {
			t.Errorf("Error = %q, want %q", got, c.want)
		}
	}
}

// TestSubIDRefusalThreeTexts: whole lines for each of the three fixes, and the first
// is what subIDFix prints for the same values.
func TestSubIDRefusalThreeTexts(t *testing.T) {
	cause := errors.New("refused")
	ids := SubIDs{Readable: true}
	const (
		plain       = "  Ask an administrator to run:"
		placeholder = "<login name of uid 1000>"
	)
	checked := func(from string) string {
		return "  Ask an administrator to run, after checking that svc is the login name of uid 1000 " +
			"(it is the value of $" + from + "):"
	}
	const unnamed = "  Ask an administrator to run, with the login name of uid 1000 in its place " +
		"(usermod takes a login name, not a uid):"
	for _, c := range []struct {
		name  string
		login Login
		want  string
	}{
		{"the database name", Login{1000, "svc", ""}, fixLines(plain, "svc", "")},
		{"LOGNAME", Login{1000, "svc", "LOGNAME"}, fixLines(checked("LOGNAME"), "svc", "")},
		{"USER", Login{1000, "svc", "USER"}, fixLines(checked("USER"), "svc", "")},
		{"no name", Login{UID: 1000}, fixLines(unnamed, placeholder, "")},
	} {
		err := SubIDRefusal(cause, c.login, 1000, 0, ids)
		if want := "refused.\n" + c.want; err.Error() != want {
			t.Errorf("%s: refusal =\n%s\nwant\n%s", c.name, err, want)
		}
		if !errors.Is(err, cause) {
			t.Errorf("%s: the cause must stay reachable", c.name)
		}
	}
	if got, want := SubIDRefusal(cause, Login{1000, "svc", ""}, 1000, 0, ids).Error(),
		"refused.\n"+subIDFix(adminHeader, "svc", 100000, 165535, true); got != want {
		t.Errorf("text 1 must equal subIDFix, got\n%s\nwant\n%s", got, want)
	}
}

// TestSubIDRefusalRejectsALoginOutsideTheRules: a Login built by hand, with a Name
// outside the grammar or a From that is not one of the three values, is treated as
// no name known and never printed.
func TestSubIDRefusalRejectsALoginOutsideTheRules(t *testing.T) {
	for _, c := range []struct {
		name  string
		login Login
		never []string
	}{
		{"a bad name", Login{1000, "a;rm -rf /", ""}, []string{"a;rm", "rm -rf"}},
		{"a bad name with a good From", Login{1000, "$(id -un)", "USER"}, []string{"$(id", "USER"}},
		{"all digits", Login{1000, "1000", ""}, []string{"--add-subgids 100000-165535 1000"}},
		{"a bad From", Login{1000, "svc", "HOME"}, []string{"svc", "HOME"}},
		{"a lower-case From", Login{1000, "svc", "user"}, []string{"svc", "$user"}},
	} {
		err := SubIDRefusal(errors.New("refused"), c.login, 1000, 0, SubIDs{Readable: true})
		want := "refused.\n" + fixLines("  Ask an administrator to run, with the login name of uid 1000 in its place "+
			"(usermod takes a login name, not a uid):", "<login name of uid 1000>", "")
		if err.Error() != want {
			t.Errorf("%s: refusal =\n%s\nwant\n%s", c.name, err, want)
		}
		for _, n := range c.never {
			if strings.Contains(err.Error(), n) {
				t.Errorf("%s: %q must never be printed:\n%s", c.name, n, err)
			}
		}
	}
}

// TestSubIDRefusalSaysWhenTheFilesWereNotRead: the overlap note is in all three texts
// when Readable is false, and in none when it is true.
func TestSubIDRefusalSaysWhenTheFilesWereNotRead(t *testing.T) {
	for _, login := range []Login{{1000, "svc", ""}, {1000, "svc", "LOGNAME"}, {1000, "", ""}} {
		unread := SubIDRefusal(errors.New("refused"), login, 1000, 0, SubIDs{})
		if !strings.Contains(unread.Error(), overlapNote+"\n") {
			t.Errorf("%+v: want the overlap note on the usermod line, got:\n%s", login, unread)
		}
		read := SubIDRefusal(errors.New("refused"), login, 1000, 0, SubIDs{Readable: true})
		if strings.Contains(read.Error(), "overlap") {
			t.Errorf("%+v: a computed range needs no note, got:\n%s", login, read)
		}
	}
}

func TestLingerFixNamesTheAccount(t *testing.T) {
	const placeholder = "  Ask an administrator to run:\n    sudo loginctl enable-linger <login name or uid>"
	for _, c := range []struct {
		name, user, want string
	}{
		{"a name", "svc", "  Ask an administrator to run:\n    sudo loginctl enable-linger svc"},
		{"a number", "12345", "  Ask an administrator to run:\n    sudo loginctl enable-linger 12345"},
		{"a domain name outside the grammar", "DOMAIN\\user", placeholder},
		{"a command substitution", "$(id -un)", placeholder},
		{"a name with a space", "a b", placeholder},
		{"nothing", "", placeholder},
	} {
		got := LingerFix(c.user)
		if got != c.want {
			t.Errorf("%s: LingerFix(%q) =\n%s\nwant\n%s", c.name, c.user, got, c.want)
		}
		if c.want == placeholder && c.user != "" && strings.Contains(got, c.user) {
			t.Errorf("%s: %q must never be printed", c.name, c.user)
		}
	}
}
