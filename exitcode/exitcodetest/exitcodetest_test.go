package exitcodetest

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/exitcode"
)

// goodCases is one argument list for every situation, two for UnknownCommand.
func goodCases() Cases {
	return Cases{
		NoCommand:          {{"-"}},
		UnknownCommand:     {{"depoy"}, {"depoy", "broker"}},
		UnknownFlag:        {{"deploy", "--no-such-flag"}},
		UnknownValue:       {{"deploy", "--platform", "nope"}},
		WrongArgCount:      {{"deploy", "one", "two"}},
		HelpUnknownCommand: {{"help", "depoy"}},
		Help:               {{"help"}, {"--help"}},
		EnvFileMissing:     {{"validate", "-e", "absent.yaml"}},
	}
}

// fakeRun answers from a map of the joined arguments to a code, and 2 for anything it does not
// know, as a tool that follows the contract does for a wrong command line. It records every
// argument list it was run with, and whether it was handed a nil one.
type fakeRun struct {
	codes map[string]int
	calls []string
	nils  int
}

func (f *fakeRun) run(args []string) int {
	if args == nil {
		f.nils++
	}
	key := strings.Join(args, " ")
	f.calls = append(f.calls, key)
	if code, ok := f.codes[key]; ok {
		return code
	}
	return exitcode.Usage
}

// TestTheTableHoldsTheContract pins the eight rows, their order and their codes, and that
// every call hands out a slice of its own.
func TestTheTableHoldsTheContract(t *testing.T) {
	want := []Row{
		{NoCommand, 2},
		{UnknownCommand, 2},
		{UnknownFlag, 2},
		{UnknownValue, 2},
		{WrongArgCount, 2},
		{HelpUnknownCommand, 2},
		{Help, 0},
		{EnvFileMissing, 2},
	}
	got := Table()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Table = %v, want %v", got, want)
	}
	for i, text := range []string{"no command", "an unknown command", "an unknown flag",
		"an unknown value for a flag", "a wrong number of arguments", "help for an unknown command",
		"help was asked for", "the env file is missing"} {
		if string(got[i].Situation) != text {
			t.Errorf("row %d situation = %q, want %q", i, got[i].Situation, text)
		}
	}
	got[0].Want = 99
	if again := Table(); again[0].Want != exitcode.Usage {
		t.Errorf("Table shares its slice between calls: row 0 = %v", again[0])
	}
}

// TestCheckPassesAToolThatFollowsTheContract: a fake that answers as the table says gets nil,
// and each list was run exactly once, in table order and then in the order given, the empty
// list of NoCommand first.
func TestCheckPassesAToolThatFollowsTheContract(t *testing.T) {
	f := &fakeRun{codes: map[string]int{"help": 0, "--help": 0}}
	if err := Check(f.run, goodCases()); err != nil {
		t.Errorf("Check = %v, want nil", err)
	}
	want := []string{"", "-", "depoy", "depoy broker", "deploy --no-such-flag",
		"deploy --platform nope", "deploy one two", "help depoy", "help", "--help",
		"validate -e absent.yaml"}
	if !reflect.DeepEqual(f.calls, want) {
		t.Errorf("run was called with %q, want %q", f.calls, want)
	}
}

// TestCheckNamesEveryWrongCodeInTheOrderRun: every wrong code is one finding line, in table
// order and then the order run, with each argument quoted and the first line fixed.
func TestCheckNamesEveryWrongCodeInTheOrderRun(t *testing.T) {
	f := &fakeRun{codes: map[string]int{
		"depoy broker": 1,
		"zzz":          1,
		"help":         2,
		"a\"b":         0,
	}}
	err := Check(f.run, Cases{
		NoCommand:          {{"-"}},
		UnknownCommand:     {{"depoy", "broker"}, {"zzz"}},
		UnknownFlag:        {{"--x"}},
		UnknownValue:       {{"--y"}},
		WrongArgCount:      {{"a"}},
		HelpUnknownCommand: {{"help", "x"}},
		Help:               {{"help"}},
		EnvFileMissing:     {{"a\"b"}},
	})
	want := strings.Join([]string{
		"exitcodetest: the exit codes do not follow the contract:",
		`  an unknown command: ["depoy" "broker"]: exit 1, want 2`,
		`  an unknown command: ["zzz"]: exit 1, want 2`,
		`  help was asked for: ["help"]: exit 2, want 0`,
		`  the env file is missing: ["a\"b"]: exit 0, want 2`,
	}, "\n")
	if err == nil || err.Error() != want {
		t.Errorf("Check = %v, want\n%s", err, want)
	}
}

// TestCheckAlwaysRunsTheEmptyArgumentList: NoCommand runs [] whether or not the tool gave a
// list for it, hands in a non-nil list, and is never reported as missing.
func TestCheckAlwaysRunsTheEmptyArgumentList(t *testing.T) {
	c := goodCases()
	delete(c, NoCommand)
	f := &fakeRun{codes: map[string]int{"": 0, "help": 0, "--help": 0}}
	err := Check(f.run, c)
	want := "exitcodetest: the exit codes do not follow the contract:\n" +
		"  no command: []: exit 0, want 2"
	if err == nil || err.Error() != want {
		t.Errorf("Check = %v, want\n%s", err, want)
	}
	if len(f.calls) == 0 || f.calls[0] != "" {
		t.Errorf("first call = %q, want the empty argument list", f.calls)
	}
	if f.nils != 0 {
		t.Errorf("run was handed a nil list %d times, want an empty one", f.nils)
	}
	c[NoCommand] = [][]string{{"broker"}}
	f = &fakeRun{codes: map[string]int{"help": 0, "--help": 0}}
	if err := Check(f.run, c); err != nil {
		t.Errorf("Check with a NoCommand list = %v, want nil", err)
	}
	if len(f.calls) < 2 || f.calls[0] != "" || f.calls[1] != "broker" {
		t.Errorf("calls = %q, want the empty list and then broker", f.calls)
	}
}

// TestCheckRefusesAMissingSituation: each situation left without a list is one finding, in
// table order, and nothing is run for it. NoCommand is never one of them.
func TestCheckRefusesAMissingSituation(t *testing.T) {
	want := strings.Join([]string{
		"exitcodetest: the exit codes do not follow the contract:",
		"  an unknown command: no argument list was given",
		"  an unknown flag: no argument list was given",
		"  an unknown value for a flag: no argument list was given",
		"  a wrong number of arguments: no argument list was given",
		"  help for an unknown command: no argument list was given",
		"  help was asked for: no argument list was given",
		"  the env file is missing: no argument list was given",
	}, "\n")
	for name, c := range map[string]Cases{"empty": {}, "nil": nil} {
		f := &fakeRun{}
		err := Check(f.run, c)
		if err == nil || err.Error() != want {
			t.Errorf("%s: Check = %v, want\n%s", name, err, want)
		}
		if !reflect.DeepEqual(f.calls, []string{""}) {
			t.Errorf("%s: run was called with %q, want only the empty list", name, f.calls)
		}
	}
}

// TestCheckRefusesAnUnknownSituation: a key that is not in the table is a finding after every
// table finding, sorted by key and quoted, and its lists are never run.
func TestCheckRefusesAnUnknownSituation(t *testing.T) {
	c := goodCases()
	c["b typo"] = [][]string{{"never"}}
	c["a \"typo\""] = [][]string{{"never"}}
	delete(c, UnknownFlag)
	f := &fakeRun{codes: map[string]int{"help": 0, "--help": 0}}
	err := Check(f.run, c)
	want := strings.Join([]string{
		"exitcodetest: the exit codes do not follow the contract:",
		"  an unknown flag: no argument list was given",
		`  "a \"typo\"": not a situation of the contract`,
		`  "b typo": not a situation of the contract`,
	}, "\n")
	if err == nil || err.Error() != want {
		t.Errorf("Check = %v, want\n%s", err, want)
	}
	for _, call := range f.calls {
		if call == "never" {
			t.Error("run was called with a list of a situation that is not in the table")
		}
	}
}

// TestCheckRefusesANilRun: a nil run is the one error returned alone, whatever else is wrong.
func TestCheckRefusesANilRun(t *testing.T) {
	err := Check(nil, Cases{"a typo": {{"x"}}})
	if err == nil || err.Error() != "exitcodetest: run is nil" {
		t.Errorf("Check(nil, ...) = %v, want \"exitcodetest: run is nil\" alone", err)
	}
}

// recorder stands in for *testing.T so Assert's failure path can be observed without failing
// this test.
type recorder struct {
	testing.TB
	errs []string
}

func (r *recorder) Helper() {}

func (r *recorder) Errorf(format string, args ...any) {
	r.errs = append(r.errs, fmt.Sprintf(format, args...))
}

// TestAssertFailsTheTestWithTheFindings: a tool that follows the contract records nothing, and
// one that does not records one report holding every finding.
func TestAssertFailsTheTestWithTheFindings(t *testing.T) {
	f := &fakeRun{codes: map[string]int{"help": 0, "--help": 0}}
	r := &recorder{TB: t}
	Assert(r, f.run, goodCases())
	if len(r.errs) != 0 {
		t.Errorf("Assert on a passing tool recorded %q", r.errs)
	}
	bad := &fakeRun{codes: map[string]int{"depoy": 0, "help": 2}}
	r = &recorder{TB: t}
	Assert(r, bad.run, goodCases())
	if len(r.errs) != 1 || !strings.Contains(r.errs[0], `an unknown command: ["depoy"]: exit 0, want 2`) ||
		!strings.Contains(r.errs[0], `help was asked for: ["help"]: exit 2, want 0`) {
		t.Errorf("Assert recorded %q, want one report naming both findings", r.errs)
	}
}
