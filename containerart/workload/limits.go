package workload

import (
	"slices"
	"strconv"
	"strings"
)

// UlimitNames returns the 16 Linux resource limit names, as a fresh slice. Three of
// them, nice, rtprio and rttime, are listed but refused by the checks (S2): they
// let a container out-prioritise the host.
func UlimitNames() []string {
	return []string{
		"as", "core", "cpu", "data", "fsize", "locks", "memlock", "msgqueue",
		"nice", "nofile", "nproc", "rss", "rtprio", "rttime", "sigpending", "stack",
	}
}

func refusedLimits() []string { return []string{"nice", "rtprio", "rttime"} }

// Ulimit is one typed resource limit (S2). Soft and Hard are a number or -1 for
// unlimited, and Soft is not above Hard.
type Ulimit struct {
	// Name is one of UlimitNames, less the three refused ones.
	Name string

	// Soft is the limit the kernel enforces, a number from 0 or -1.
	Soft int64

	// Hard is the ceiling Soft may be raised to, a number from 0 or -1.
	Hard int64
}

// ParseLimit reads `name=soft` or `name=soft:hard`, the docker spelling, where a
// single value sets both. Each value is digits or -1. It applies the rules of
// Ulimit.Check that do not depend on a sink. Only a name from the fixed list is
// echoed.
func ParseLimit(s string) (Ulimit, *FieldError) {
	const field = "ulimit"
	name, vals, ok := strings.Cut(s, "=")
	if !ok {
		return Ulimit{}, fail(field, "must be name=soft or name=soft:hard, for example core=-1 "+
			"(the value is not shown)")
	}
	softS, hardS, two := strings.Cut(vals, ":")
	soft, sok := limitValue(softS)
	hard, hok := soft, sok
	if two {
		hard, hok = limitValue(hardS)
	}
	if !sok || !hok {
		return Ulimit{}, fail(field, "a limit is digits or -1 for unlimited, with no sign, fraction or unit "+
			"(the value is not shown): write core=-1 or a soft:hard pair of numbers")
	}
	u := Ulimit{Name: name, Soft: soft, Hard: hard}
	if f := u.check(); f != nil {
		return Ulimit{}, f
	}
	return u, nil
}

// limitValue reads digits or -1.
func limitValue(s string) (int64, bool) {
	if s == "-1" {
		return -1, true
	}
	if !isDigits(s) || len(s) > 18 {
		return 0, false
	}
	n, err := strconv.ParseInt(s, 10, 64)
	return n, err == nil
}

// Check applies the S2 rules for a sink: the name is one of the 16 and not nice,
// rtprio or rttime, each value is 0 or more or -1, and soft is not above hard,
// where -1 is unlimited and so is above every number. Kubernetes has no ulimit
// field and is refused.
func (u Ulimit) Check(sink Sink) *FieldError {
	if f := checkSink("ulimit", sink); f != nil {
		return f
	}
	if sink == SinkKubernetes {
		return fail("ulimit", "has no Kubernetes form: a Deployment cannot set resource limits; remove the ulimit")
	}
	return u.check()
}

func (u Ulimit) check() *FieldError {
	const field = "ulimit"
	if !slices.Contains(UlimitNames(), u.Name) {
		return fail(field, "the name is not a Linux limit (the value is not shown): use one of "+
			strings.Join(UlimitNames(), ", "))
	}
	if slices.Contains(refusedLimits(), u.Name) {
		return failValue(field, u.Name, "is refused because it lets a container out-prioritise the host: remove it")
	}
	if u.Soft < -1 || u.Hard < -1 {
		return failValue(field, u.Name, "has a value below -1: write a number from 0, or -1 for unlimited")
	}
	if u.Hard != -1 && (u.Soft == -1 || u.Soft > u.Hard) {
		return failValue(field, u.Name, "has a soft limit above its hard limit: lower the soft limit or raise the hard limit")
	}
	return nil
}

// sizeCheck is the grammar of a memory or shared-memory size on compose and
// quadlet: digits with an optional unit of b, k, m or g in either case. Kubernetes
// has no shared-memory size field, so it is refused for shm-size; Kubernetes memory
// is ValidMemory's own quantity grammar and does not come here.
func sizeCheck(field string, sink Sink, s string) *FieldError {
	if f := checkSink(field, sink); f != nil {
		return f
	}
	if sink == SinkKubernetes {
		return fail(field, "has no Kubernetes form: a Deployment has no shared-memory size field; remove the field")
	}
	n := s
	if n != "" && strings.IndexByte("bBkKmMgG", n[len(n)-1]) >= 0 {
		n = n[:len(n)-1]
	}
	if !isDigits(n) || len(n) > 18 {
		return fail(field, "must be a number with an optional unit b, k, m or g, such as 512m or 8g (the value is not shown)")
	}
	return nil
}

// kubeQuantity checks a Kubernetes quantity (E12): digits with an optional single
// fraction, then nothing, a decimal suffix k, M, G, T, P or E, a binary suffix Ki,
// Mi, Gi, Ti, Pi or Ei, or an exponent such as e6. A bare m, u or n is a milli, micro
// or nano quantity, which reads as milli-bytes for memory, so it is refused with its
// own sentence.
func kubeQuantity(field, s string) *FieldError {
	i := 0
	for i < len(s) && (s[i] >= '0' && s[i] <= '9' || s[i] == '.') {
		i++
	}
	num, suffix := s[:i], s[i:]
	whole, frac, dot := strings.Cut(num, ".")
	okNum := isDigits(whole) && (!dot || isDigits(frac)) && len(num) <= 18
	okSuffix := suffix == "" || slices.Contains(kubeSuffixes(), suffix)
	if exp, ok := strings.CutPrefix(suffix, "e"); ok && isDigits(exp) && len(exp) <= 2 {
		okSuffix = true
	}
	if okNum && (suffix == "m" || suffix == "u" || suffix == "n") {
		return fail(field, "is a milli, micro or nano quantity, which reads as milli-bytes for memory: "+
			"write Mi or M, not m (the value is not shown)")
	}
	if !okNum || !okSuffix {
		return fail(field, "must be a number with an optional fraction, then nothing, k, M, G, T, P, E, Ki, Mi, Gi, Ti, Pi, Ei "+
			"or an exponent such as e6, for example 512Mi or 2G (the value is not shown)")
	}
	return nil
}

// kubeSuffixes returns the decimal and binary suffixes of a Kubernetes quantity,
// as a fresh slice.
func kubeSuffixes() []string {
	return []string{"k", "M", "G", "T", "P", "E", "Ki", "Mi", "Gi", "Ti", "Pi", "Ei"}
}

// memoryFloor is the least memory limit docker and podman accept for a container, 6m.
const memoryFloor = 6 << 20

// ValidMemory checks a memory limit. Compose and quadlet take a number with an
// optional b, k, m or g in either case, binary multiples (k is 1024), and refuse a
// limit below 6m, 6291456 bytes, the least docker and podman accept for a container.
// A bare number is a byte count, so 6898 is refused and 6291456 passes. Kubernetes
// takes the quantity grammar (E12): digits with an optional single fraction, then
// nothing, k, M, G, T, P, E, Ki, Mi, Gi, Ti, Pi, Ei or an exponent such as e6, and has
// no floor here. A bare m, u or n is refused on Kubernetes with a message that says to
// write Mi or M, since m would be milli-bytes. The value is not echoed.
func ValidMemory(sink Sink, s string) *FieldError {
	if sink == SinkKubernetes {
		return kubeQuantity("memory", s)
	}
	if f := sizeCheck("memory", sink, s); f != nil {
		return f
	}
	if sizeBytes(s) < memoryFloor {
		return fail("memory", "is below 6m, the least docker and podman accept for a container: write at "+
			"least 6m, or leave the field empty (the value is not shown)")
	}
	return nil
}

// sizeBytes reads a size that sizeCheck passed, as bytes. A count of memoryFloor or
// more is returned as it is, since any unit only raises it, which keeps the
// multiplication from overflowing.
func sizeBytes(s string) uint64 {
	mult := uint64(1)
	n := s
	if n != "" && strings.IndexByte("bBkKmMgG", n[len(n)-1]) >= 0 {
		switch n[len(n)-1] {
		case 'k', 'K':
			mult = 1 << 10
		case 'm', 'M':
			mult = 1 << 20
		case 'g', 'G':
			mult = 1 << 30
		}
		n = n[:len(n)-1]
	}
	v, err := strconv.ParseUint(n, 10, 64)
	if err != nil || v >= memoryFloor {
		return memoryFloor
	}
	return v * mult
}

// ValidKubeCPU checks a Kubernetes CPU quantity: digits with an optional fraction, then
// nothing or a single m (milli-CPUs), so 2, 0.5 and 500m pass. Zero, in any spelling, is
// refused, since a request of nothing is a mistake, and so is a bare m. The value is not
// echoed.
func ValidKubeCPU(s string) *FieldError {
	const field = "cpu"
	num := strings.TrimSuffix(s, "m")
	whole, frac, dot := strings.Cut(num, ".")
	if !isDigits(whole) || (dot && !isDigits(frac)) || len(num) > 18 {
		return fail(field, "must be a number with an optional fraction, then nothing or m, for example 2, 0.5 or 500m "+
			"(the value is not shown)")
	}
	if strings.Trim(num, "0.") == "" {
		return fail(field, "is zero: a CPU quantity of nothing is a mistake; write 500m or 1, or leave the field empty")
	}
	return nil
}

// ValidCPU checks a CPU count for a sink. Compose and quadlet take a plain number of
// CPUs: 1 to 6 digits, then an optional '.' and 1 to 6 digits, so 1, 1.5 and 0.25 pass.
// Zero, in any spelling, is refused, and so is a whole part of two or more digits that
// starts with 0, since compose writes the count bare and a YAML reader takes 010 for
// the octal 8. Kubernetes takes ValidKubeCPU's quantity, such as 500m. The value is not
// echoed.
func ValidCPU(sink Sink, s string) *FieldError {
	const field = "cpu"
	if f := checkSink(field, sink); f != nil {
		return f
	}
	if sink == SinkKubernetes {
		return ValidKubeCPU(s)
	}
	whole, frac, dot := strings.Cut(s, ".")
	okWhole := isDigits(whole) && len(whole) <= 6 && (len(whole) == 1 || whole[0] != '0')
	okFrac := !dot || isDigits(frac) && len(frac) <= 6
	if !okWhole || !okFrac {
		return fail(field, "must be a number of CPUs: 1 to 6 digits with no leading zero, then an optional '.' and 1 to "+
			"6 digits, for example 1.5 or 0.25; a Kubernetes quantity such as 500m is not taken here (the value is "+
			"not shown)")
	}
	if strings.Trim(s, "0.") == "" {
		return fail(field, "is zero: a CPU count of nothing is a mistake; write 0.5 or 1, or leave the field empty")
	}
	return nil
}

// ValidShmSize checks a shared-memory size by the same grammar as ValidMemory on
// compose and quadlet. Kubernetes has no such field and is refused. The value is
// not echoed.
func ValidShmSize(sink Sink, s string) *FieldError { return sizeCheck("shm-size", sink, s) }

// ValidCPUSet checks a CPU list of numbers and ranges, such as 0-3,5. It checks the
// grammar only: a renderer refuses the field for Kubernetes, which has no CPU
// list, by naming it. The value is not echoed.
func ValidCPUSet(s string) *FieldError {
	ok := s != ""
	for _, item := range strings.Split(s, ",") {
		loS, hiS, isRange := strings.Cut(item, "-")
		if !isDigits(loS) || len(loS) > 6 {
			ok = false
			break
		}
		if !isRange {
			continue
		}
		lo, _ := strconv.Atoi(loS)
		hi, err := strconv.Atoi(hiS)
		if !isDigits(hiS) || len(hiS) > 6 || err != nil || lo > hi {
			ok = false
			break
		}
	}
	if ok {
		return nil
	}
	return fail("cpu-set", "must be a list of CPU numbers and ranges such as 0-3,5, with no spaces and each range "+
		"running low to high (the value is not shown)")
}
