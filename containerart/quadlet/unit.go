package quadlet

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/hafio/go-deploy-utility/containerart/workload"
	"github.com/hafio/go-deploy-utility/containerart/writer"
	"github.com/hafio/go-deploy-utility/internal/posture"
)

// FileMode is the mode of the installed unit (Q5): readable by its owner only. The
// renderer writes no file; the tool's write helper applies it.
const FileMode os.FileMode = 0o600

// Unit is one podman quadlet .container unit. One Unit is one container. The zero
// value of an optional field of Spec writes nothing, except where the unit states a
// word: an empty Restart writes always and an empty Network writes private. The
// Description is required: it is the one line of [Unit] that tells an operator what
// the unit is.
type Unit struct {
	// Spec is the container, checked with Spec.Check(SinkQuadlet).
	Spec workload.Spec

	// Description is the text of Description=, one line with no control character. A
	// '%' is doubled; '$' and a trailing backslash are refused.
	Description string

	// Rootful false writes WantedBy=default.target, the target of a user unit; true
	// writes multi-user.target, the target of a system unit (Q11).
	Rootful bool

	// Extra holds the [Container] keys M does not model, written after Health*, in
	// the given order. [Unit], [Service] and [Install] take none (Q1).
	Extra []Setting
}

// Setting is one extra [Container] line of a unit: a text line, not a tree. A tool
// passes a key M does not model, such as Tmpfs=, here. The key may repeat, since
// many quadlet keys are lists (Tmpfs=, DNS=, DNSSearch=), and the given order is kept.
// A key M writes itself, or one that reaches the host (internal/posture, S1), is
// refused, and the value is held to the writer's grammar for an extra: no
// whitespace, quote, backslash or '$'; '%' is doubled.
type Setting struct {
	Key   string
	Value string
}

// File is one rendered unit.
type File struct {
	// Name is the file name, Spec.Name plus ".container". It has no directory: the
	// tool joins one.
	Name string

	// Service is the unit quadlet generates from the file, Spec.Name plus ".service".
	Service string

	// Content is the unit text, LF line ends and one final LF.
	Content []byte

	// Digest is the lower-case hexadecimal SHA-256 of Content with the digest label
	// line left out, or of Content itself when no digest label is asked for. It does
	// not depend on the label's key.
	Digest string
}

// Render checks the unit and writes it. It checks, in order, Spec with
// Spec.Check(SinkQuadlet), the description and the extras, collects every problem and
// returns them joined with errors.Join, with the zero File; nothing partial is
// returned. The text is built, and written twice for the digest, only when nothing
// was found, so a value of the Spec is never reported twice. Every problem reads
// `quadlet: unit "NAME": ...`, or `quadlet: unit: ...` when the name itself is bad,
// and wraps its cause with %w, so errors.As reaches the *workload.FieldError and the
// *writer.Error. No message holds free text (S8).
//
// The [Container] keys come in 19 positions, the 18 of the R4 plan and AddHost: Image, Pull,
// ContainerName, HostName, the labels (five of identity, the tool's own, the digest),
// User and Group, the posture, ReadOnly, Network, PublishPort, the PodmanArgs (memory,
// the CPU count, cpuset), AddHost (one per extra host name), ShmSize, Ulimit,
// Environment, Secret (secrets, then configs), Volume, Health* and the extras.
// [Service] holds Restart and one Limit* per ulimit. Ports are left out under the host
// and none networks, which publish nothing; the extra hosts are written under every
// network. A stated RunAs writes User and Group, a stated 0:0 included. Memory, the CPU
// count and the CPU list ride PodmanArgs=, since quadlet has no key for a CPU count or a
// cpuset and Memory= needs podman 5.5. The extra hosts are AddHost=, which needs podman
// 5.3 (podman.Floor); a unit without them loads on the older podman the tool supports.
//
// The digest label, when Spec.Digest.Key is set, is the last label, holding File.Digest:
// the unit is built once without it, hashed, and built again with it. The hashed bytes
// are exactly Content with that one line removed. DigestLabel.EnvVar is ignored.
//
// Render replaces the helpers of this package that a tool called to write its own
// unit: Escape, EscapePercent, Environment, Secret and Posture.
func (u Unit) Render() (File, error) {
	s := u.Spec
	prefix := "quadlet: unit: "
	if workload.CheckName(s.Name) == nil {
		prefix = "quadlet: unit " + strconv.Quote(s.Name) + ": "
	}
	var errs []error
	add := func(err error) {
		for _, e := range flatten(err) {
			errs = append(errs, fmt.Errorf("%s%w", prefix, e))
		}
	}
	add(s.Check(workload.SinkQuadlet))
	add(checkDescription(u.Description))
	add(errors.Join(checkExtras(u.Extra)...))

	var f File
	if len(errs) == 0 {
		plain, err := u.build("")
		add(err)
		sum := sha256.Sum256(plain)
		f = File{
			Name:    s.Name + ".container",
			Service: s.Name + ".service",
			Content: plain,
			Digest:  hex.EncodeToString(sum[:]),
		}
		if s.Digest.Key != "" {
			f.Content, err = u.build(s.Digest.Key + "=" + f.Digest)
			add(err)
		}
	}
	if len(errs) > 0 {
		return File{}, errors.Join(errs...)
	}
	return f, nil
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

// checkDescription returns the problem of the description, or nil: it is required,
// passes workload.CheckText (which refuses a line break) and then the writer's verdict
// on a bare value, given by writing it alone. The text is never echoed.
func checkDescription(d string) error {
	if d == "" {
		return &workload.FieldError{Field: "description", Rule: "is empty: write one line that says what the unit runs, " +
			"for example Solace PubSub+ Event Broker (solace-primary)"}
	}
	if f := workload.CheckText(d); f != nil {
		return f.At("description")
	}
	w := writer.NewUnit()
	w.Section("Unit")
	w.Bare("Description", d)
	_, err := w.Bytes()
	return err
}

// checkExtras returns every problem of the extras. A key is checked against the deny
// list, which also refuses an empty key or one that holds '=', whitespace or a control
// character, and each extra that passes is given to the writer alone, so its verdict on
// the key and the value is reported here. A key is echoed only when its lower-case form
// is a name from the deny list.
func checkExtras(extra []Setting) []error {
	var errs []error
	for i, x := range extra {
		if reason, denied := posture.QuadletExtra(x.Key); denied {
			if slices.Contains(posture.QuadletExtraKeys(), strings.ToLower(x.Key)) {
				errs = append(errs, fmt.Errorf("extra key %q %s", x.Key, reason))
			} else {
				errs = append(errs, fmt.Errorf("extra[%d]: the key %s (the key is not shown)", i, reason))
			}
			continue
		}
		w := writer.NewUnit()
		w.Section("Container")
		w.Extra(x.Key, x.Value)
		_, err := w.Bytes()
		for _, e := range flatten(err) {
			errs = append(errs, fmt.Errorf("extra[%d]: %w", i, e))
		}
	}
	return errs
}

// build writes the unit. digestLabel is the whole assignment of the digest label, or
// empty for none; it is written as the last label.
func (u Unit) build(digestLabel string) ([]byte, error) {
	s := u.Spec
	w := writer.NewUnit()
	w.Comment("Generated by " + s.Identity.Tool + ". Do not edit: a deploy overwrites this file.")

	w.Section("Unit")
	w.Bare("Description", u.Description)
	w.Bare("Wants", "network-online.target")
	w.Bare("After", "network-online.target")

	w.Section("Container")
	w.Bare("Image", s.Image.String())
	if s.PullPolicy != "" {
		w.Bare("Pull", s.PullPolicy)
	}
	w.Bare("ContainerName", s.Name)
	if s.HostName != "" {
		w.Bare("HostName", s.HostName)
	}
	for _, l := range append(s.Identity.Labels(), s.Labels...) {
		w.Quoted("Label", l.Key+"="+l.Value)
	}
	if digestLabel != "" {
		w.Quoted("Label", digestLabel)
	}
	if s.RunAs.Stated() {
		w.Bare("User", strconv.FormatUint(uint64(s.RunAs.UID()), 10))
		w.Bare("Group", strconv.FormatUint(uint64(s.RunAs.GID()), 10))
	}
	// The posture lines are the one copy in internal/posture; a test pins the bytes.
	for _, line := range strings.Split(strings.TrimSuffix(posture.QuadletLines, "\n"), "\n") {
		key, value, _ := strings.Cut(line, "=")
		w.Bare(key, value)
	}
	if s.Root == workload.RootReadOnly {
		w.Bare("ReadOnly", "true")
	}
	network := s.Network
	if network == "" {
		network = "private"
	}
	w.Bare("Network", network)
	if network != "host" && network != "none" {
		for _, p := range s.Ports {
			w.Bare("PublishPort", p.String())
		}
	}
	if s.Memory != "" {
		w.Bare("PodmanArgs", "--memory="+s.Memory)
	}
	if s.CPU != "" {
		w.Bare("PodmanArgs", "--cpus="+s.CPU)
	}
	if s.CPUSet != "" {
		w.Bare("PodmanArgs", "--cpuset-cpus="+s.CPUSet)
	}
	for _, h := range s.ExtraHosts {
		for _, n := range h.Hostnames {
			w.Bare("AddHost", n+":"+h.IP)
		}
	}
	if s.ShmSize != "" {
		w.Bare("ShmSize", s.ShmSize)
	}
	for _, l := range s.Ulimits {
		w.Bare("Ulimit", l.Name+"="+limitValue(l, "-1"))
	}
	if s.Timezone != "" {
		w.Quoted("Environment", "TZ="+s.Timezone)
	}
	for _, e := range s.Env {
		w.Quoted("Environment", e.Name+"="+e.Value)
	}
	for _, sec := range s.Secrets {
		w.Bare("Secret", sec.Name+",type=mount,target="+sec.Target)
	}
	for _, c := range s.Configs {
		w.Bare("Secret", c.Name+",type=mount,target="+c.Target)
	}
	for _, m := range s.Mounts {
		w.Bare("Volume", mountLine(m))
	}
	if h := s.Health; h != nil {
		w.Bare("HealthCmd", strings.Join(h.Test, " "))
		w.Bare("HealthInterval", strconv.Itoa(int(h.Interval.Seconds()))+"s")
		w.Bare("HealthTimeout", strconv.Itoa(int(h.Timeout.Seconds()))+"s")
		w.Bare("HealthRetries", strconv.Itoa(h.Retries))
		// podman's default is 0s, so a zero value writes nothing.
		if h.StartPeriod > 0 {
			w.Bare("HealthStartPeriod", strconv.Itoa(int(h.StartPeriod.Seconds()))+"s")
		}
	}
	for _, x := range u.Extra {
		w.Extra(x.Key, x.Value)
	}

	w.Section("Service")
	restart := s.Restart
	if restart == "" {
		restart = "always"
	}
	w.Bare("Restart", restart)
	for _, l := range s.Ulimits {
		w.Bare("Limit"+strings.ToUpper(l.Name), limitValue(l, "infinity"))
	}

	w.Section("Install")
	target := "default.target"
	if u.Rootful {
		target = "multi-user.target"
	}
	w.Bare("WantedBy", target)
	return w.Bytes()
}

// limitValue writes a limit as one value when soft equals hard, else soft:hard, with
// -1 spelled unlimited: "-1" for podman's Ulimit=, "infinity" for systemd's Limit*=.
func limitValue(l workload.Ulimit, unlimited string) string {
	one := func(n int64) string {
		if n == -1 {
			return unlimited
		}
		return strconv.FormatInt(n, 10)
	}
	if l.Soft == l.Hard {
		return one(l.Soft)
	}
	return one(l.Soft) + ":" + one(l.Hard)
}

// mountLine writes a bind mount as source:target, then the options joined with a
// comma after one colon: ro unless Writable, then the relabel letter, and no colon
// when there is none.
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
