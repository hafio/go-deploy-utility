package compose

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/hafio/go-deploy-utility/containerart/workload"
	"github.com/hafio/go-deploy-utility/containerart/writer"
	"github.com/hafio/go-deploy-utility/internal/posture"
)

// File is one docker compose file: one service (C11) under one project. Render writes
// the bytes of docker-compose.yml, `name:` first. Project is required.
type File struct {
	// Project is the compose project name, held to ValidProject. It is never folded
	// and never left out (C9).
	Project string

	// Service is the one container the file runs. Render checks it for SinkCompose.
	Service workload.Spec

	// Extra holds the service keys M does not model, written after ulimits and
	// before the network (draft 5.3), in the given order. A key M writes itself, or
	// one that reaches the host, is refused (internal/posture, S1 and S2). A tool
	// passes entrypoint, command and tmpfs here (P4), for example
	// writer.Seq(writer.Str(shell), writer.Str(path)) for entrypoint.
	Extra []Setting
}

// Setting is one service key of a compose file that the description does not model.
// The key is a compose keyword, written bare, and the value is any writer node but
// an Interp: an extra cannot interpolate a variable, since only the two
// interpolations M writes (a label's Var and the digest) are allowed. Keys inside a
// map value are the tool's data and are written with writer.DataKV, so they are
// quoted.
type Setting struct {
	Key   string
	Value writer.Node
}

// ValidProject reports whether s is a compose project name: lower-case letters, digits,
// '_' and '-', starting with a letter or digit (C9).
func ValidProject(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		ok := c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || i > 0 && (c == '_' || c == '-')
		if !ok {
			return false
		}
	}
	return s != ""
}

// Render checks the file and writes it. It checks, in order, the project, the service
// with Spec.Check(SinkCompose) and the extras, collects every problem and returns them
// joined with errors.Join; nothing partial is returned. The tree is built and written
// only when nothing was found, so a value of the Spec is never reported twice. Every
// problem reads `compose: service "NAME": ...`, or `compose: service: ...` when the
// name itself is bad, or `compose: project: ...`, and wraps its cause with %w, so
// errors.As reaches the *workload.FieldError and the *writer.Error. No message holds
// free text (S8).
//
// Render replaces the helpers of this package that a tool called to write its own
// file: Quote, Escape, FlowList, Secret, ServiceSecrets, TopSecrets and Posture. The
// service keys come in the order of draft 5.3: image, pull_policy, container_name,
// hostname, user, restart, the posture block, read_only, mem_limit, cpus, cpuset,
// shm_size, ulimits, the extras, networks or network_mode, ports, extra_hosts,
// environment, secrets, volumes, healthcheck and labels. A config is written as a
// secret after the Spec's secrets, read from its EnvVar like them, and the text of a
// config is never in the document. The top level is name, services, networks (only
// when Network is empty) and secrets, each left out when empty. Ports are left out
// under the host and none networks, which publish nothing; extra_hosts is written under
// every network. A stated RunAs writes user, a stated 0:0 included. cpus is a bare
// number, and each extra host is one "name:ip" item per host name.
func (f File) Render() ([]byte, error) {
	s := f.Service
	prefix := "compose: service: "
	if workload.CheckName(s.Name) == nil {
		prefix = "compose: service " + strconv.Quote(s.Name) + ": "
	}
	var errs []error
	add := func(err error) {
		for _, e := range flatten(err) {
			errs = append(errs, fmt.Errorf("%s%w", prefix, e))
		}
	}
	if !ValidProject(f.Project) {
		errs = append(errs, fmt.Errorf("compose: %w", &workload.FieldError{
			Field: "project",
			Rule: "not a compose project name (lower-case letters, digits, '_' and '-', starting with a letter or " +
				"digit); the value is not shown",
		}))
	}
	add(s.Check(workload.SinkCompose))
	add(errors.Join(checkExtras(f.Extra)...))

	var out []byte
	if len(errs) == 0 {
		var err error
		out, err = writer.Marshal(writer.Map(topNodes(f)...), writer.Compose)
		add(err)
	}
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	return out, nil
}

// flatten returns the errors an errors.Join holds, looking inside nested joins, or the
// error itself when it is not one. It returns nothing for a nil error.
func flatten(err error) []error {
	if err == nil {
		return nil
	}
	if j, ok := err.(interface{ Unwrap() []error }); ok {
		var out []error
		for _, e := range j.Unwrap() {
			out = append(out, flatten(e)...)
		}
		return out
	}
	return []error{err}
}

// checkExtras returns every problem of the extras. A key is checked for being empty,
// then for the deny list, then for a repeat; the value must not interpolate, and each
// extra that passes is given to the writer alone, so its verdict on the key and the
// value is reported here and the full tree is only written when nothing is wrong. A
// key is echoed only when it is a name from the deny list or a plain keyword key.
func checkExtras(extra []Setting) []error {
	var errs []error
	seen := map[string]int{}
	for i, x := range extra {
		if x.Key == "" {
			errs = append(errs, fmt.Errorf("extra[%d]: the key is empty: name a compose service key, for example x-note", i))
			continue
		}
		if reason, denied := posture.ComposeExtra(x.Key); denied {
			errs = append(errs, fmt.Errorf("extra key %q %s", x.Key, reason))
			continue
		}
		if first, dup := seen[x.Key]; dup {
			if plainKey(x.Key) {
				errs = append(errs, fmt.Errorf("extra key %q is given twice, as extra[%d] and extra[%d]: keep one", x.Key, first, i))
			} else {
				errs = append(errs, fmt.Errorf("extra[%d] repeats the key of extra[%d] (the key is not shown): keep one", i, first))
			}
			continue
		}
		seen[x.Key] = i
		if writer.Interpolates(x.Value) {
			errs = append(errs, fmt.Errorf("extra[%d]: an extra cannot interpolate a variable; only the two interpolations "+
				"M writes are allowed", i))
			continue
		}
		_, err := writer.Marshal(writer.Map(writer.KV(x.Key, x.Value)), writer.Compose)
		for _, e := range flatten(err) {
			errs = append(errs, fmt.Errorf("extra[%d]: %w", i, e))
		}
	}
	return errs
}

// plainKey reports whether the writer takes key as a bare compose keyword key.
func plainKey(key string) bool {
	_, err := writer.Marshal(writer.Map(writer.KV(key, writer.Int(0))), writer.Compose)
	return err == nil
}

// topNodes returns the entries of the document: name, services, networks and secrets,
// the last two only when they hold something. A config is a secret after the Spec's.
func topNodes(f File) []writer.Entry {
	s := f.Service
	top := []writer.Entry{
		writer.KV("name", writer.Str(f.Project)),
		writer.KV("services", writer.Map(writer.DataKV(s.Name, serviceNode(s, f.Extra)))),
	}
	if s.Network == "" {
		// No labels on the network (C4); the project owns it and down removes it.
		top = append(top, writer.KV("networks", writer.Map(writer.KV("default",
			writer.Map(writer.KV("driver", writer.Word([]string{"bridge"}, "bridge")))))))
	}
	if len(s.Secrets)+len(s.Configs) > 0 {
		secrets := make([]writer.Entry, 0, len(s.Secrets)+len(s.Configs))
		for _, sec := range s.Secrets {
			secrets = append(secrets, writer.DataKV(sec.Name, writer.Map(writer.KV("environment", writer.Str(sec.EnvVar)))))
		}
		for _, c := range s.Configs {
			secrets = append(secrets, writer.DataKV(c.Name, writer.Map(writer.KV("environment", writer.Str(c.EnvVar)))))
		}
		top = append(top, writer.KV("secrets", writer.Map(secrets...)))
	}
	return top
}

// serviceNode builds the service in the order of draft 5.3, with cpus after mem_limit
// and extra_hosts after ports (plan AG).
func serviceNode(s workload.Spec, extra []Setting) writer.Node {
	var e []writer.Entry
	add := func(key string, v writer.Node) { e = append(e, writer.KV(key, v)) }

	add("image", writer.Str(s.Image.String()))
	if s.PullPolicy != "" {
		add("pull_policy", writer.Str(s.PullPolicy))
	}
	add("container_name", writer.Str(s.Name))
	if s.HostName != "" {
		add("hostname", writer.Str(s.HostName))
	}
	if s.RunAs.Stated() {
		add("user", writer.Str(s.RunAs.String()))
	}
	restart := s.Restart
	if restart == "" {
		restart = "always"
	}
	add("restart", writer.Str(restart))

	// The posture block; the bytes equal posture.ComposeLines, and a test pins it.
	add("privileged", writer.Bool(false))
	add("cap_drop", writer.Seq(writer.Word([]string{"ALL"}, "ALL")))
	add("security_opt", writer.Seq(writer.Word([]string{"no-new-privileges=true"}, "no-new-privileges=true")))
	if s.Root == workload.RootReadOnly {
		add("read_only", writer.Bool(true))
	}
	if s.Memory != "" {
		add("mem_limit", writer.Str(s.Memory))
	}
	if s.CPU != "" {
		// Spec.Check held the count to workload.ValidCPU, digits and one '.', which a
		// reader takes as the number it is, so it is written bare, as compose's own
		// spelling cpus: 1.5.
		add("cpus", writer.Word([]string{s.CPU}, s.CPU))
	}
	for _, v := range [...]struct{ key, value string }{{"cpuset", s.CPUSet}, {"shm_size", s.ShmSize}} {
		if v.value != "" {
			add(v.key, writer.Str(v.value))
		}
	}
	if len(s.Ulimits) > 0 {
		limits := make([]writer.Entry, len(s.Ulimits))
		for i, u := range s.Ulimits {
			v := writer.Int(u.Soft)
			if u.Soft != u.Hard {
				v = writer.Map(writer.KV("soft", writer.Int(u.Soft)), writer.KV("hard", writer.Int(u.Hard)))
			}
			limits[i] = writer.KV(u.Name, v)
		}
		add("ulimits", writer.Map(limits...))
	}
	for _, x := range extra {
		add(x.Key, x.Value)
	}

	if s.Network == "" {
		add("networks", writer.Seq(writer.Word([]string{"default"}, "default")))
	} else {
		add("network_mode", writer.Word([]string{"bridge", "host", "none"}, s.Network))
	}
	if len(s.Ports) > 0 && s.Network != "host" && s.Network != "none" {
		ports := make([]writer.Node, len(s.Ports))
		for i, p := range s.Ports {
			ports[i] = writer.Str(p.String())
		}
		add("ports", writer.Seq(ports...))
	}
	if len(s.ExtraHosts) > 0 {
		// One "name:ip" per host name; Spec.Check gave every entry one name at least.
		var hosts []writer.Node
		for _, h := range s.ExtraHosts {
			for _, n := range h.Hostnames {
				hosts = append(hosts, writer.Str(n+":"+h.IP))
			}
		}
		add("extra_hosts", writer.Seq(hosts...))
	}

	var env []writer.Entry
	if s.Timezone != "" {
		env = append(env, writer.DataKV("TZ", writer.Str(s.Timezone)))
	}
	for _, v := range s.Env {
		env = append(env, writer.DataKV(v.Name, writer.Str(v.Value)))
	}
	if len(env) > 0 {
		add("environment", writer.Map(env...))
	}

	if len(s.Secrets)+len(s.Configs) > 0 {
		items := make([]writer.Node, 0, len(s.Secrets)+len(s.Configs))
		for _, sec := range s.Secrets {
			items = append(items, writer.Map(writer.KV("source", writer.Str(sec.Name)), writer.KV("target", writer.Str(sec.Target))))
		}
		for _, c := range s.Configs {
			items = append(items, writer.Map(writer.KV("source", writer.Str(c.Name)), writer.KV("target", writer.Str(c.Target))))
		}
		add("secrets", writer.Seq(items...))
	}
	if len(s.Mounts) > 0 {
		items := make([]writer.Node, len(s.Mounts))
		for i, m := range s.Mounts {
			items[i] = writer.Str(mountLine(m))
		}
		add("volumes", writer.Seq(items...))
	}

	if h := s.Health; h != nil {
		test := []writer.Node{writer.Str("CMD")}
		for _, tok := range h.Test {
			test = append(test, writer.Str(tok))
		}
		hc := []writer.Entry{
			writer.KV("test", writer.Seq(test...)),
			writer.KV("interval", writer.Str(strconv.Itoa(int(h.Interval.Seconds()))+"s")),
			writer.KV("timeout", writer.Str(strconv.Itoa(int(h.Timeout.Seconds()))+"s")),
			writer.KV("retries", writer.Int(int64(h.Retries))),
		}
		// compose's default is 0s, so a zero value writes nothing.
		if h.StartPeriod > 0 {
			hc = append(hc, writer.KV("start_period", writer.Str(strconv.Itoa(int(h.StartPeriod.Seconds()))+"s")))
		}
		add("healthcheck", writer.Map(hc...))
	}

	add("labels", labelsNode(s))
	return writer.Map(e...)
}

// mountLine writes a bind mount in the short syntax: source and target, then the
// options joined with a comma after one colon: ro unless Writable, then the relabel
// letter, and no colon when there is none.
func mountLine(m workload.Mount) string {
	var opts []string
	if !m.Writable {
		opts = append(opts, "ro")
	}
	switch m.Relabel {
	case workload.RelabelShared:
		opts = append(opts, "z")
	case workload.RelabelPrivate:
		opts = append(opts, "Z")
	}
	line := m.Source + ":" + m.Target
	if len(opts) > 0 {
		line += ":" + strings.Join(opts, ",")
	}
	return line
}

// labelsNode builds the labels: the identity labels, the tool's own in order (a Var
// reads its value from the environment) and the deploy digest last, which closes the
// service. Keys are data and are quoted.
func labelsNode(s workload.Spec) writer.Node {
	var labels []writer.Entry
	for _, l := range append(s.Identity.Labels(), s.Labels...) {
		v := writer.Str(l.Value)
		if l.Var != "" {
			v = writer.Interp(l.Var)
		}
		labels = append(labels, writer.DataKV(l.Key, v))
	}
	if s.Digest.Key != "" {
		labels = append(labels, writer.DataKV(s.Digest.Key, writer.Interp(s.Digest.EnvVar)))
	}
	return writer.Map(labels...)
}
