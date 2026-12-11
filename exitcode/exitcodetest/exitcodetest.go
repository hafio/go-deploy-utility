// Package exitcodetest checks that a tool ends with the exit codes of package exitcode for the
// rows of the contract it reaches with nothing real behind it: a wrong command line, a help
// request, an env file that is not there. Each tool's tests run it, so both tools answer the
// same way and a tool cannot leave a row out.
//
// Check is pure and returns one error; Assert wraps it for a test. Nothing here owns a flag,
// reads the environment or starts a process. run is the tool's own function: it runs the tool
// with an argument list, over the tool's fakes, and returns the exit code. The module cannot
// see what stands behind it, so a tool's test must hand in a function that reaches no engine
// and no cluster.
//
// # The table
//
//	no command                      2
//	an unknown command              2
//	an unknown flag                 2
//	an unknown value for a flag     2
//	a wrong number of arguments     2
//	help for an unknown command     2
//	help was asked for              0
//	the env file is missing         2
//
// Table returns the rows in this order. The text of a situation is what a finding prints.
//
// # The rules
//
// Every situation needs at least one argument list; a missing one is a finding. NoCommand
// always runs the empty argument list first, whatever the tool hands in, and then any lists
// the tool gave for it. A key of Cases that is not in the table is a finding. Each list is run
// once, in table order and then in the order given.
//
// # Findings and their order
//
// Check collects every finding and returns them in one error: a first line
// "exitcodetest: the exit codes do not follow the contract:" and then one finding per line,
// indented by two spaces. Findings come in table order, and within a situation in the order
// run; the keys that are not in the table follow, sorted by their text. A wrong code reads
// `an unknown command: ["depoy" "broker"]: exit 1, want 2`, a situation left out reads
// `an unknown flag: no argument list was given`, and a key that is not in the table reads
// `"a typo": not a situation of the contract`. A nil run is refused alone.
package exitcodetest

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/exitcode"
)

// Situation is one row of the contract a tool reaches with nothing real behind it. Its text is
// what a finding prints.
type Situation string

// The situations of the contract, in the order of Table.
const (
	NoCommand          Situation = "no command"
	UnknownCommand     Situation = "an unknown command"
	UnknownFlag        Situation = "an unknown flag"
	UnknownValue       Situation = "an unknown value for a flag"
	WrongArgCount      Situation = "a wrong number of arguments"
	HelpUnknownCommand Situation = "help for an unknown command"
	Help               Situation = "help was asked for"
	EnvFileMissing     Situation = "the env file is missing"
)

// Row is a situation and the exit code it must end with.
type Row struct {
	Situation Situation
	Want      int
}

// Table returns the rows of the contract in order. Each call returns a fresh slice.
func Table() []Row {
	return []Row{
		{NoCommand, exitcode.Usage},
		{UnknownCommand, exitcode.Usage},
		{UnknownFlag, exitcode.Usage},
		{UnknownValue, exitcode.Usage},
		{WrongArgCount, exitcode.Usage},
		{HelpUnknownCommand, exitcode.Usage},
		{Help, exitcode.OK},
		{EnvFileMissing, exitcode.Usage},
	}
}

// Cases holds a tool's own argument lists for each situation, without the program name.
type Cases map[Situation][][]string

// Check runs every case through run and returns one error naming each wrong code, each
// situation left without a list and each key that is not a situation of the contract. It
// returns nil when every code is as the table says.
func Check(run func(args []string) int, c Cases) error {
	if run == nil {
		return errors.New("exitcodetest: run is nil")
	}
	var found []string
	known := make(map[Situation]bool)
	for _, row := range Table() {
		known[row.Situation] = true
		lists := c[row.Situation]
		if row.Situation == NoCommand {
			lists = append([][]string{{}}, lists...)
		}
		if len(lists) == 0 {
			found = append(found, fmt.Sprintf("%s: no argument list was given", row.Situation))
			continue
		}
		for _, args := range lists {
			if got := run(args); got != row.Want {
				found = append(found, fmt.Sprintf("%s: %s: exit %d, want %d",
					row.Situation, quoteArgs(args), got, row.Want))
			}
		}
	}
	var unknown []string
	for s := range c {
		if !known[s] {
			unknown = append(unknown, string(s))
		}
	}
	sort.Strings(unknown)
	for _, s := range unknown {
		found = append(found, fmt.Sprintf("%q: not a situation of the contract", s))
	}
	if len(found) == 0 {
		return nil
	}
	return errors.New("exitcodetest: the exit codes do not follow the contract:\n  " +
		strings.Join(found, "\n  "))
}

// quoteArgs shows an argument list with each argument quoted, as ["a" "b"].
func quoteArgs(args []string) string {
	q := make([]string, len(args))
	for i, a := range args {
		q[i] = fmt.Sprintf("%q", a)
	}
	return "[" + strings.Join(q, " ") + "]"
}

// Assert fails the test once when a code does not follow the contract.
func Assert(t testing.TB, run func(args []string) int, c Cases) {
	t.Helper()
	if err := Check(run, c); err != nil {
		t.Errorf("%v", err)
	}
}
