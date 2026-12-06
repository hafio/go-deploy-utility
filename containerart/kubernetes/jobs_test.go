package kubernetes_test

import (
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/containerart/kubernetes"
	"github.com/hafio/go-deploy-utility/containerart/workload"
)

// jobTemplate is the template of a valid Job pod: the restart word is stated.
func jobTemplate() kubernetes.Template {
	s := podSpec(brokerIdentity(), "j", "solace/j", "1.0")
	s.Restart = "Never"
	return kubernetes.Template{Spec: s}
}

// okJob is the smallest valid Job.
func okJob() kubernetes.Job { return kubernetes.Job{Meta: meta("j", "ns"), Template: jobTemplate()} }

// okCronJob is the smallest valid CronJob.
func okCronJob() kubernetes.CronJob {
	return kubernetes.CronJob{Meta: meta("j", "ns"), Schedule: "0 3 * * *", Template: jobTemplate()}
}

// TestJobRunPolicy: a nil run policy writes nothing, a stated 0 is written, and a negative
// number is refused on a Job and on a CronJob.
func TestJobRunPolicy(t *testing.T) {
	out := text(t, kindManifest(okJob()))
	if strings.Contains(out, "backoffLimit") || strings.Contains(out, "ttlSecondsAfterFinished") {
		t.Errorf("a Job with no run policy wrote one:\n%s", out)
	}
	zero := 0
	j := okJob()
	j.BackoffLimit, j.TTLSecondsAfterFinished = &zero, &zero
	out = text(t, kindManifest(j))
	if !strings.Contains(out, "  backoffLimit: 0\n  ttlSecondsAfterFinished: 0\n  template:\n") {
		t.Errorf("a stated 0 is not written:\n%s", out)
	}
	neg := -1
	for _, field := range []string{"backoffLimit", "ttlSecondsAfterFinished"} {
		j, c := okJob(), okCronJob()
		if field == "backoffLimit" {
			j.BackoffLimit, c.BackoffLimit = &neg, &neg
		} else {
			j.TTLSecondsAfterFinished, c.TTLSecondsAfterFinished = &neg, &neg
		}
		for kind, m := range map[string]kubernetes.Manifest{"Job": kindManifest(j), "CronJob": kindManifest(c)} {
			if err := refuse(t, kind+" "+field, m); !strings.Contains(err.Error(), field+" \"-1\": must be 0 or more") {
				t.Errorf("%s %s: %v", kind, field, err)
			}
		}
	}
}

// TestJobRestartAndHealth: the pod of a Job or CronJob states OnFailure or Never; an empty
// word and Always are refused with the reason, and Health is refused.
func TestJobRestartAndHealth(t *testing.T) {
	for _, word := range []string{"OnFailure", "Never"} {
		j := okJob()
		j.Template.Spec.Restart = word
		if out := text(t, kindManifest(j)); !strings.Contains(out, "      restartPolicy: "+word+"\n") {
			t.Errorf("Job restart %s:\n%s", word, out)
		}
	}
	for _, word := range []string{"", "Always", "Sometimes"} {
		j, c := okJob(), okCronJob()
		j.Template.Spec.Restart, c.Template.Spec.Restart = word, word
		refuse(t, "job restart "+word, kindManifest(j))
		refuse(t, "cronjob restart "+word, kindManifest(c))
	}
	j := okJob()
	j.Template.Spec.Restart = ""
	if err := refuse(t, "empty", kindManifest(j)); !strings.Contains(err.Error(), "restart") {
		t.Errorf("empty restart: %v", err)
	}
	h := &workload.Health{Test: []string{"x"}, Interval: 1, Timeout: 1, Retries: 1}
	j, c := okJob(), okCronJob()
	j.Template.Spec.Health, c.Template.Spec.Health = h, h
	for kind, m := range map[string]kubernetes.Manifest{"Job": kindManifest(j), "CronJob": kindManifest(c)} {
		if err := refuse(t, kind+" health", m); !strings.Contains(err.Error(), "health: is set on a "+kind) {
			t.Errorf("%s health: %v", kind, err)
		}
	}
}

// TestJobLiveness: a liveness probe is accepted on a Job and written.
func TestJobLiveness(t *testing.T) {
	j := okJob()
	j.Template.Liveness = &kubernetes.TCPProbe{Port: 80, PeriodSeconds: 5}
	if out := text(t, kindManifest(j)); !strings.Contains(out, "livenessProbe:") {
		t.Errorf("no liveness probe:\n%s", out)
	}
}

// TestJobName: a Job name is a DNS label, so a dot is refused; a CronJob name is a DNS
// subdomain of at most 52.
func TestJobName(t *testing.T) {
	j := okJob()
	j.Meta.Name = "a.b"
	if err := refuse(t, "job name", kindManifest(j)); !strings.Contains(err.Error(), "name: must be a DNS label") {
		t.Errorf("Job name: %v", err)
	}
	for name, ok := range map[string]bool{
		strings.Repeat("a", 52): true, strings.Repeat("a", 53): false, "a.b": true, "A": false, "a..b": false,
	} {
		c := okCronJob()
		c.Meta.Name = name
		if ok {
			text(t, kindManifest(c))
			continue
		}
		if err := refuse(t, "cronjob name "+name, kindManifest(c)); !strings.Contains(err.Error(), "name: must be a DNS subdomain of at most 52") {
			t.Errorf("CronJob name %q: %v", name, err)
		}
	}
}

// TestCronJobSchedule: five fields or a macro are accepted; empty, a control character, a
// time zone prefix, the wrong field count, an empty field and a stray character are refused,
// and the schedule is never echoed.
func TestCronJobSchedule(t *testing.T) {
	for _, s := range []string{"0 3 * * *", "*/5 0-6 1,15 JAN MON", "0 3 ? * 1", "@yearly", "@annually", "@monthly", "@weekly", "@daily", "@midnight", "@hourly"} {
		c := okCronJob()
		c.Schedule = s
		if out := text(t, kindManifest(c)); !strings.Contains(out, "  schedule: \""+s+"\"\n") {
			t.Errorf("schedule %q is not written first in the spec:\n%s", s, out)
		}
	}
	for _, s := range []string{
		"", marker + "\x00", "TZ=UTC 0 3 * * *", "CRON_TZ=UTC 0 3 * * *", "0 3 * *", "0 3 * * * *", "0  3 * * *", "0 3 * * $" + marker,
		"@sometimes", " 0 3 * * *",
	} {
		c := okCronJob()
		c.Schedule = s
		if err := refuse(t, "schedule "+s, kindManifest(c)); !strings.Contains(err.Error(), "schedule") {
			t.Errorf("schedule %q: %v", s, err)
		}
	}
}

// TestCronJobConcurrency: Allow, Forbid and Replace are written, empty writes nothing and any
// other word is refused.
func TestCronJobConcurrency(t *testing.T) {
	for _, p := range []string{"Allow", "Forbid", "Replace"} {
		c := okCronJob()
		c.ConcurrencyPolicy = p
		if out := text(t, kindManifest(c)); !strings.Contains(out, "  concurrencyPolicy: "+p+"\n") {
			t.Errorf("policy %s:\n%s", p, out)
		}
	}
	if out := text(t, kindManifest(okCronJob())); strings.Contains(out, "concurrencyPolicy") {
		t.Errorf("an empty policy wrote a line")
	}
	c := okCronJob()
	c.ConcurrencyPolicy = "Maybe"
	if err := refuse(t, "policy", kindManifest(c)); !strings.Contains(err.Error(), "concurrencyPolicy") {
		t.Errorf("policy: %v", err)
	}
}

// TestCronJobShape: the job template is nested under jobTemplate, the pod spec sits at depth
// ten, and the template has no metadata unless the Spec has labels.
func TestCronJobShape(t *testing.T) {
	out := readGolden(t, "cronjob")
	inOrder(t, "cronjob", out, []string{
		"spec:\n  schedule: ", "  concurrencyPolicy: Forbid\n", "  jobTemplate:\n    spec:\n      backoffLimit: 2\n",
		"      ttlSecondsAfterFinished: 3600\n", "      template:\n        spec:\n          automountServiceAccountToken: false\n",
		"          restartPolicy: Never\n",
	})
	if strings.Contains(out, "metadata:\n        labels") {
		t.Errorf("a CronJob with no labels has template metadata")
	}
	c := okCronJob()
	c.Template.Spec.Labels = []workload.Label{{Key: "k", Value: "v"}}
	if out := text(t, kindManifest(c)); !strings.Contains(out, "      template:\n        metadata:\n          labels:\n            \"k\": \"v\"\n") {
		t.Errorf("template labels:\n%s", out)
	}
}
