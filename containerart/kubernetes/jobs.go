package kubernetes

import (
	"slices"
	"strings"

	"github.com/hafio/go-deploy-utility/containerart/workload"
	"github.com/hafio/go-deploy-utility/containerart/writer"
)

// Job is a batch/v1 Job: a pod that runs to completion. It has no selector (the API
// generates one and adds its own labels to the pod), so the pod template labels are
// Spec.Labels alone. The name is a DNS label, since it becomes the pod's `job-name` label
// value. The restart word must be OnFailure or Never: the API refuses the default Always
// for a Job, so M refuses an empty word instead of leaving it out. Spec.Health is refused,
// since a Job's pod is no Service endpoint and a readiness probe gates nothing; a liveness
// probe is accepted.
type Job struct {
	Meta Meta

	// BackoffLimit is the number of retries before the Job fails. Nil writes nothing and
	// leaves the cluster's default (6); a stated 0 is written and means no retry.
	BackoffLimit *int

	// TTLSecondsAfterFinished deletes the finished Job and its pods after that many
	// seconds. Nil writes nothing, which keeps them until someone deletes them; a stated
	// 0 deletes them at once.
	TTLSecondsAfterFinished *int

	Template Template
}

// CronJob is a batch/v1 CronJob: a Job on a schedule. The name is a DNS subdomain of at
// most 52 characters, since the API refuses a longer one (the Job names it derives add
// 11). Its job template follows the rules of a Job.
type CronJob struct {
	Meta Meta

	// Schedule is required: five space-separated cron fields, or one of @yearly,
	// @annually, @monthly, @weekly, @daily, @midnight and @hourly. A CRON_TZ= or TZ=
	// prefix is refused (a time zone is a spec.timeZone field, which M does not write).
	// M checks the shape; the API checks the ranges.
	Schedule string

	// ConcurrencyPolicy is Allow, Forbid or Replace. Empty writes nothing, which leaves
	// the cluster's default (Allow, which lets runs overlap).
	ConcurrencyPolicy string

	// BackoffLimit and TTLSecondsAfterFinished are the Job's, written in the job template.
	BackoffLimit            *int
	TTLSecondsAfterFinished *int

	Template Template
}

// scheduleMacros are the macros a schedule may be.
func scheduleMacros() []string {
	return []string{"@yearly", "@annually", "@monthly", "@weekly", "@daily", "@midnight", "@hourly"}
}

// checkSchedule checks the shape of a cron schedule. The value is not echoed.
func checkSchedule(s string) *workload.FieldError {
	const field = "schedule"
	if s == "" {
		return fail(field, "is empty: a CronJob needs a schedule, for example \"0 3 * * *\"")
	}
	if f := workload.CheckText(s); f != nil {
		return f.At(field)
	}
	if strings.HasPrefix(s, "CRON_TZ=") || strings.HasPrefix(s, "TZ=") {
		return fail(field, "starts with a time zone, which belongs in spec.timeZone and M does not write it: remove the "+
			"prefix")
	}
	if slices.Contains(scheduleMacros(), s) {
		return nil
	}
	fields := strings.Split(s, " ")
	ok := len(fields) == 5
	for _, f := range fields {
		ok = ok && f != "" && strings.Trim(f, "0123456789*/,-?abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ") == ""
	}
	if !ok {
		return fail(field, "must be five cron fields separated by single spaces, such as \"0 3 * * *\", or one of "+
			strings.Join(scheduleMacros(), ", ")+" (the value is not shown)")
	}
	return nil
}

// runProblems checks the run-policy numbers of a Job: each, when set, is 0 or more.
func runProblems(backoff, ttl *int) []error {
	var errs []error
	for _, n := range []struct {
		field string
		value *int
	}{{"backoffLimit", backoff}, {"ttlSecondsAfterFinished", ttl}} {
		if n.value != nil && *n.value < 0 {
			errs = append(errs, failNum(n.field, *n.value, "must be 0 or more: leave it out for the cluster's default"))
		}
	}
	return errs
}

// jobEntries returns the lines of a JobSpec: the run policy when set, then the template.
func jobEntries(kind templateKind, backoff, ttl *int, t Template) []writer.Entry {
	var es []writer.Entry
	if backoff != nil {
		es = append(es, writer.KV("backoffLimit", writer.Int(int64(*backoff))))
	}
	if ttl != nil {
		es = append(es, writer.KV("ttlSecondsAfterFinished", writer.Int(int64(*ttl))))
	}
	return append(es, writer.KV("template", t.templateNode(kind, nil)))
}

func (j Job) doc() docInfo {
	d := j.Template.info(kindJob, "batch/v1", nameLabel, j.Meta)
	d.check = func() []error {
		return slices.Concat(runProblems(j.BackoffLimit, j.TTLSecondsAfterFinished), j.Template.problems(kindJob, nil))
	}
	d.body = func() ([]writer.Entry, error) {
		return []writer.Entry{writer.KV("spec", writer.Map(jobEntries(kindJob, j.BackoffLimit, j.TTLSecondsAfterFinished, j.Template)...))}, nil
	}
	return d
}

func (c CronJob) doc() docInfo {
	d := c.Template.info(kindCronJob, "batch/v1", nameSubdomain52, c.Meta)
	d.check = func() []error {
		var errs []error
		if f := checkSchedule(c.Schedule); f != nil {
			errs = append(errs, f)
		}
		if !slices.Contains([]string{"", "Allow", "Forbid", "Replace"}, c.ConcurrencyPolicy) {
			errs = append(errs, fail("concurrencyPolicy", "must be Allow, Forbid or Replace, or empty for the cluster's "+
				"default (the value is not shown)"))
		}
		return slices.Concat(errs, runProblems(c.BackoffLimit, c.TTLSecondsAfterFinished),
			c.Template.problems(kindCronJob, nil))
	}
	d.body = func() ([]writer.Entry, error) {
		es := []writer.Entry{writer.KV("schedule", writer.Str(c.Schedule))}
		if c.ConcurrencyPolicy != "" {
			es = append(es, writer.KV("concurrencyPolicy", writer.Word([]string{"Allow", "Forbid", "Replace"}, c.ConcurrencyPolicy)))
		}
		job := writer.Map(jobEntries(kindCronJob, c.BackoffLimit, c.TTLSecondsAfterFinished, c.Template)...)
		es = append(es, writer.KV("jobTemplate", writer.Map(writer.KV("spec", job))))
		return []writer.Entry{writer.KV("spec", writer.Map(es...))}, nil
	}
	return d
}
