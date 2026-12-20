// Package systemd runs the systemctl and loginctl commands solmq-conn-util and
// solace-util use to drive a podman quadlet unit, and reads their answers.
//
// Client is the way to run these commands: one method per operation, run through the
// runner.Runner of a runner.Setup, with the answers read for the caller. user selects
// the per-user manager (systemctl --user), which a rootless deployment uses; the
// system manager is used otherwise. What stays exported here is the two parsers the
// client reads answers with, ParseNRestarts and ParseLinger.
package systemd

import (
	"fmt"
	"strconv"
	"strings"
)

// ParseNRestarts reads NRestarts's answer. Anything but a non-negative decimal is an
// error. systemd answers a unit it does not know with an empty value rather than a
// failure, which is reported here so the caller can fall back to the engine's count.
func ParseNRestarts(out string) (int, error) {
	s := strings.TrimSpace(out)
	n, err := strconv.Atoi(s)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("systemd: NRestarts answered %q, which is not a restart count; systemd answers "+
			"nothing for a unit it does not know, so check the unit name and that the unit is loaded", s)
	}
	return n, nil
}

// ParseLinger is the value ShowLinger printed after Linger=: "yes", "no", or
// whatever else logind said. Client.Linger returns this word.
func ParseLinger(out string) string {
	return strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(out), "Linger="))
}
