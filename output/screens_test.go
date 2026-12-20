package output_test

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/goldentest"
	"github.com/hafio/go-deploy-utility/output"
	"github.com/hafio/go-deploy-utility/rootless"
)

// TestTheFiveScreensRenderAsPlanned renders each screen of the plan through Sink calls into
// one buffer, writes a command's own lines straight to the same buffer between the calls, and
// compares the bytes with the screen. Every screen is plain ASCII.
func TestTheFiveScreensRenderAsPlanned(t *testing.T) {
	// The first line of a summary: "--- summary " filled with dashes to 60 columns.
	dashes := "--- summary " + strings.Repeat("-", 48)
	for _, tc := range []struct {
		name   string
		render func(s *output.Sink, buf *bytes.Buffer)
		want   string
	}{
		{"1 a deploy that works", func(s *output.Sink, buf *bytes.Buffer) {
			s.Step("env file: %s", "./env.yaml")
			s.Step("platform: %s", "podman")
			s.OK("podman %s, rootless", "5.2.1")
			s.Warn("tls.stores.client: the certificate expires in %d days", 20)
			s.Step("writing the unit and starting the service")
			buf.WriteString("Created symlink /home/ops/.config/systemd/user/default.target.wants/connector.service\n")
			s.Result("deploy podman", nil)
		}, text(
			"    :: env file: ./env.yaml",
			"    :: platform: podman",
			"[ ok ] podman 5.2.1, rootless",
			"[warn] tls.stores.client: the certificate expires in 20 days",
			"    :: writing the unit and starting the service",
			"Created symlink /home/ops/.config/systemd/user/default.target.wants/connector.service",
			"[ ok ] deploy podman",
		)},
		{"2 a deploy that fails", func(s *output.Sink, buf *bytes.Buffer) {
			s.Step("env file: %s", "./env.yaml")
			s.Step("platform: %s (context %s)", "kubernetes", "prod")
			s.Step("applying %d objects to namespace %s", 4, "solace")
			buf.WriteString("configmap/connector-config unchanged\n")
			buf.WriteString("deployment.apps/connector configured\n")
			s.Step("waiting for the rollout (up to %ds)", 300)
			buf.WriteString("error: timed out waiting for the condition\n")
			s.Result("deploy kubernetes",
				errors.New("the rollout did not finish in 300s; run status to see the pods"))
		}, text(
			"    :: env file: ./env.yaml",
			"    :: platform: kubernetes (context prod)",
			"    :: applying 4 objects to namespace solace",
			"configmap/connector-config unchanged",
			"deployment.apps/connector configured",
			"    :: waiting for the rollout (up to 300s)",
			"error: timed out waiting for the condition",
			"[fail] deploy kubernetes: the rollout did not finish in 300s; run status to see the pods",
		)},
		{"3 a list of checks", func(s *output.Sink, buf *bytes.Buffer) {
			var tally output.Tally
			c := s.Counting(&tally)
			c.OK("user session: XDG_RUNTIME_DIR=%s (derived)", "/run/user/1000")
			c.OK("subuid range: %d ids", 65536)
			c.Fail("nr_open: %d (need %d)", 65536, 1048576)
			c.Skip("operator: not checked; this identity may not list deployments cluster-wide")
			c.Info("image: %s (from the env file)", "solace/connector:3.1")
			_ = c.Summary("validate", &tally)
		}, text(
			"[ ok ] user session: XDG_RUNTIME_DIR=/run/user/1000 (derived)",
			"[ ok ] subuid range: 65536 ids",
			"[fail] nr_open: 65536 (need 1048576)",
			"[skip] operator: not checked; this identity may not list deployments cluster-wide",
			"[info] image: solace/connector:3.1 (from the env file)",
			dashes,
			"[fail] validate: 2 ok, 0 warn, 1 skip, 1 fail",
		)},
		{"4 a report", func(s *output.Sink, buf *bytes.Buffer) {
			var tally output.Tally
			c := s.Counting(&tally)
			c.Section("connector")
			c.KVRowAt(output.LevelNone, 10, "platform", "kubernetes")
			c.KVRowAt(output.LevelNone, 10, "namespace", "solace")
			c.KVRowAt(output.LevelOK, 10, "deployment", "2/2 ready")
			c.KVRowAt(output.LevelWarn, 10, "service",
				"LoadBalancer has no address yet\nrun status again in a minute")
			c.Line("")
			c.TaggedTable([]string{"NAME", "STATE", "READY", "RESTARTS", "AGE"}, []output.Row{
				{Level: output.LevelOK, Cells: []string{"connector-7d9f8c6b5-k8m1r", "running", "yes", "0", "3d7h"}},
				{Level: output.LevelFail, Cells: []string{"connector-7d9f8c6b5-x2n4q", "waiting", "no", "7", ""}},
			})
			_ = c.Summary("status", &tally)
		}, text(
			"=== connector ==============================================",
			"       platform   : kubernetes",
			"       namespace  : solace",
			"[ ok ] deployment : 2/2 ready",
			"[warn] service    : LoadBalancer has no address yet",
			"     >              run status again in a minute",
			"",
			"       NAME                       STATE    READY  RESTARTS  AGE",
			"[ ok ] connector-7d9f8c6b5-k8m1r  running  yes    0         3d7h",
			"[fail] connector-7d9f8c6b5-x2n4q  waiting  no     7         -",
			dashes,
			"[fail] status: 2 ok, 1 warn, 0 skip, 1 fail",
		)},
		{"5 messages with further lines", func(s *output.Sink, buf *bytes.Buffer) {
			s.Step("env file: %s", "./env.yaml")
			s.Step("platform: %s", "podman")
			s.OK("podman %s, rootless", "5.2.1")
			s.Step("pulling the image\nthis can take a few minutes the first time")
			buf.WriteString("Trying to pull registry.example.com/solace/connector:3.1...\n")
			buf.WriteString("Error: unauthorized: authentication required\n")
			s.Result("deploy podman", errors.New("the image could not be pulled.\n"+
				"log in to the registry:\npodman login registry.example.com\nthen run deploy again"))
		}, text(
			"    :: env file: ./env.yaml",
			"    :: platform: podman",
			"[ ok ] podman 5.2.1, rootless",
			"    :: pulling the image",
			"     > this can take a few minutes the first time",
			"Trying to pull registry.example.com/solace/connector:3.1...",
			"Error: unauthorized: authentication required",
			"[fail] deploy podman: the image could not be pulled.",
			"     > log in to the registry:",
			"     > podman login registry.example.com",
			"     > then run deploy again",
		)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, buf := newSink()
			tc.render(s, buf)
			if got := buf.String(); got != tc.want {
				t.Errorf("screen =\n%s\nwant\n%s", got, tc.want)
			}
			if err := goldentest.CheckASCII(buf.Bytes()); err != nil {
				t.Errorf("screen is not plain ASCII: %v", err)
			}
		})
	}
}

// TestTheModulesOwnMultiLineErrorsComeOutEven prints the errors of the kube client's missing-namespace refusal and
// rootless.SubIDRefusal through Fail: each carries further lines with their own leading
// spaces, and each further line must start with the arrow and a non-space character.
func TestTheModulesOwnMultiLineErrorsComeOutEven(t *testing.T) {
	cause := errors.New("forbidden")
	login := rootless.Login{UID: 1000, Name: "ops"}
	ids := rootless.SubIDs{Subuid: "other:100000:65536", Subgid: "other:100000:65536", Readable: true}
	for _, tc := range []struct {
		name    string
		err     error
		further int
	}{
		{"a missing namespace", fmt.Errorf("namespace \"solace\" does not exist, and this identity may not create it (%w).\n"+
			"  Or have a cluster admin create it: kubectl --context prod create namespace solace", cause), 1},
		{"rootless.SubIDRefusal", rootless.SubIDRefusal(cause, login, 1000, 1000, ids), 3},
	} {
		s, buf := newSink()
		s.Fail("%v", tc.err)
		lines := strings.Split(strings.TrimSuffix(buf.String(), "\n"), "\n")
		if !strings.HasPrefix(lines[0], "[fail] ") {
			t.Errorf("%s: first line = %q, want it behind the fail tag", tc.name, lines[0])
		}
		if len(lines)-1 < tc.further {
			t.Errorf("%s: %d further lines, want at least %d:\n%s", tc.name, len(lines)-1, tc.further, buf.String())
		}
		for _, l := range lines[1:] {
			if !strings.HasPrefix(l, "     > ") || len(l) == 7 || l[7] == ' ' {
				t.Errorf("%s: further line %q, want the arrow and a non-space character", tc.name, l)
			}
		}
	}
}
