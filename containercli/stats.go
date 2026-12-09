package containercli

import (
	"context"
	"errors"
	"strings"

	"github.com/hafio/go-deploy-utility/internal/clientcore"
	"github.com/hafio/go-deploy-utility/runner"
)

// statsFormat is the stats template both engines render the same way: name, CPU
// percentage, memory usage and memory percentage, separated by tabs.
const statsFormat = "{{.Name}}\t{{.CPUPerc}}\t{{.MemUsage}}\t{{.MemPerc}}"

// StatRow is one container's resource sample, every field as the engine printed it:
// nothing is converted, so a percentage stays "0.52%" and a usage "12.3MiB / 1GiB".
type StatRow struct{ Name, CPUPerc, MemUsage, MemPerc string }

// Stats is `stats --no-stream --format <template> <names...>`: one sample of each named
// container, in the order the engine printed them. Each name is held to ValidName before
// anything runs, and no name is runner.ErrNotStarted. The answer is read one line at a
// time, split on tabs and trimmed; a line with fewer than four fields or an empty name is
// skipped. A failure is the core's plain failure, which a tool turns into a note.
func (c *Client) Stats(ctx context.Context, names ...string) ([]StatRow, runner.Result, error) {
	op := c.op("stats")
	if len(names) == 0 {
		res, err := refused(op, errors.New("no container name; name at least one"))
		return nil, res, err
	}
	for _, n := range names {
		if err := checkContainerName(op, n); err != nil {
			return nil, notRun(), err
		}
	}
	out, res, err := c.core.Answer(ctx, op, clientcore.Cmd{
		Args: append([]string{"stats", "--no-stream", "--format", statsFormat}, names...)})
	if err != nil {
		return nil, res, err
	}
	return parseStats(string(out)), res, nil
}

// parseStats reads the stats answer, in the order printed.
func parseStats(out string) []StatRow {
	var rows []StatRow
	for _, line := range strings.Split(out, "\n") {
		f := strings.Split(strings.TrimRight(line, "\r"), "\t")
		if len(f) < 4 {
			continue
		}
		name := strings.TrimSpace(f[0])
		if name == "" {
			continue
		}
		rows = append(rows, StatRow{Name: name, CPUPerc: strings.TrimSpace(f[1]),
			MemUsage: strings.TrimSpace(f[2]), MemPerc: strings.TrimSpace(f[3])})
	}
	return rows
}
