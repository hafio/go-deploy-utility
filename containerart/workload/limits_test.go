package workload

import (
	"slices"
	"strings"
	"testing"
)

// TestUlimitNames: the 16 Linux names, as a fresh slice.
func TestUlimitNames(t *testing.T) {
	names := UlimitNames()
	if len(names) != 16 {
		t.Errorf("UlimitNames() has %d names, want 16: %v", len(names), names)
	}
	for _, want := range []string{"nofile", "nproc", "memlock", "core", "rtprio", "rttime", "nice"} {
		if !slices.Contains(names, want) {
			t.Errorf("UlimitNames() lacks %q", want)
		}
	}
	names[0] = marker
	if UlimitNames()[0] == marker {
		t.Error("UlimitNames shares its slice between calls")
	}
}

// TestParseLimit: S2. A number or -1, soft not above hard, a single value for both.
func TestParseLimit(t *testing.T) {
	tests := []struct {
		in   string
		want Ulimit
	}{
		{"nofile=65536:65536", Ulimit{"nofile", 65536, 65536}},
		{"nofile=1024", Ulimit{"nofile", 1024, 1024}},
		{"nofile=0:0", Ulimit{"nofile", 0, 0}},
		{"memlock=-1", Ulimit{"memlock", -1, -1}},
		{"memlock=-1:-1", Ulimit{"memlock", -1, -1}},
		{"core=0", Ulimit{"core", 0, 0}},
		{"nproc=4096:-1", Ulimit{"nproc", 4096, -1}},
		{"as=1:2", Ulimit{"as", 1, 2}},
	}
	for _, tc := range tests {
		got, f := ParseLimit(tc.in)
		if f != nil || got != tc.want {
			t.Errorf("ParseLimit(%q) = %+v, %v; want %+v", tc.in, got, f, tc.want)
		}
	}
	for _, name := range UlimitNames() {
		_, f := ParseLimit(name + "=1")
		refused := name == "nice" || name == "rtprio" || name == "rttime"
		if refused != (f != nil) {
			t.Errorf("ParseLimit(%q) = %v, refused should be %v", name+"=1", f, refused)
		}
	}
}

// TestParseLimitRefuses: bad shape, names, values and order. A name from the fixed
// list is echoed when refused; nothing else is.
func TestParseLimitRefuses(t *testing.T) {
	for _, in := range []string{
		"", "nofile 1024", "nofile=", "nofile=abc " + marker, "bogus=1", marker + "=1", "NOFILE=1", "nofile=2:1",
		"nofile=-1:5", "nofile=-2", "nofile=1:2:3", "nofile=+1", "nofile=1.5", "nofile=99999999999999999999",
		"nofile=1:", "nofile=:1", "nofile=1k", "nofile=infinity", "nofile=" + marker, "nofile=0x10", "=1",
	} {
		_, f := ParseLimit(in)
		expectRefusal(t, "ParseLimit", in, f, true)
	}
	for _, name := range []string{"nice", "rtprio", "rttime"} {
		_, f := ParseLimit(name + "=1")
		if f == nil || f.Value != name {
			t.Errorf("ParseLimit(%q) = %v, want a refusal naming the limit", name+"=1", f)
		}
	}
	_, f := ParseLimit("nofile=2:1")
	if f == nil || f.Value != "nofile" || !strings.Contains(f.Rule, "soft") {
		t.Errorf("ParseLimit(nofile=2:1) = %v, want the name and the soft-above-hard rule", f)
	}
}

// TestUlimitCheck: the sink rules, and a struct built by hand is held to the same
// rules as a parsed one.
func TestUlimitCheck(t *testing.T) {
	ok := Ulimit{Name: "nofile", Soft: 1024, Hard: 4096}
	for _, sink := range []Sink{SinkCompose, SinkQuadlet} {
		if f := ok.Check(sink); f != nil {
			t.Errorf("Check(%v) refused: %v", sink, f)
		}
	}
	if f := ok.Check(SinkKubernetes); f == nil || f.Field != "ulimit" || !strings.Contains(f.Rule, "Kubernetes") {
		t.Errorf("Check(Kubernetes) = %v, want a refusal naming Kubernetes", f)
	}
	for _, bad := range []Ulimit{
		{"nofile", 4096, 1024},
		{"nofile", -1, 1024},
		{"nofile", -2, -1},
		{"nofile", 1, -2},
		{"rtprio", 1, 1},
		{"", 1, 1},
		{marker, 1, 1},
	} {
		expectRefusal(t, "Ulimit.Check", bad.Name, bad.Check(SinkCompose), false)
	}
}

// sinkSize wraps ValidMemory and ValidShmSize at one sink for the shared rows.
func sinkSize(check func(Sink, string) *FieldError, sink Sink) func(string) *FieldError {
	return func(s string) *FieldError { return check(sink, s) }
}

// TestValidMemoryAndShmSize: S2. A number with an optional b, k, m or g in either
// case on compose and quadlet; Kubernetes has no shm-size field. Both take the same
// grammar; only memory has a floor.
func TestValidMemoryAndShmSize(t *testing.T) {
	accept := []string{"6898m", "8g", "8G", "7168k", "7168K", "007m", "6m", "6M", "6144k", "6291456", "6291456b", "1g"}
	reject := []string{
		"", "g", "8gb", "-1", "+1", "1.5g", "8 g", " 8g", "0x10", marker, "8g " + marker, "8t", "1" + strings.Repeat("0", 18),
	}
	// Below the memory floor of 6m, a valid size for shm-size but not for memory.
	small := []string{"512", "64b", "64B", "1M", "0", "5m", "6898", "6291455b", "6143k", "5M", "1k", "1024k", "1024K"}
	// A count too large to multiply is far above the floor.
	huge := []string{"999999999999999999g", "999999999999999999k", "999999999999999999"}
	for name, check := range map[string]func(Sink, string) *FieldError{"ValidMemory": ValidMemory, "ValidShmSize": ValidShmSize} {
		for _, sink := range []Sink{SinkCompose, SinkQuadlet} {
			if name == "ValidShmSize" {
				rows(t, name, sinkSize(check, sink), append(append(append([]string{}, accept...), small...), huge...), reject)
				continue
			}
			rows(t, name, sinkSize(check, sink), append(append([]string{}, accept...), huge...), reject)
			for _, in := range small {
				f := check(sink, in)
				if f == nil || f.Field != "memory" || !strings.Contains(f.Rule, "is below 6m") || f.Value != "" {
					t.Errorf("%s(%v, %q) = %v, want the below-6m message", name, sink, in, f)
				}
			}
		}
	}
	f := ValidShmSize(SinkKubernetes, "8g")
	if f == nil || f.Field != "shm-size" || !strings.Contains(f.Rule, "Kubernetes") {
		t.Errorf("ValidShmSize on Kubernetes = %v, want a refusal naming Kubernetes", f)
	}
}

// TestValidMemory: E12. On Kubernetes the quantity grammar: digits with an optional
// single fraction, then nothing, a decimal or binary suffix, or an exponent.
func TestValidMemory(t *testing.T) {
	rows(t, "ValidMemory(Kubernetes)", sinkSize(ValidMemory, SinkKubernetes),
		[]string{
			"512Mi", "2G", "1.5Gi", "129e6", "4096", "1k", "1M", "1T", "1P", "1E", "1Ki", "1Ti", "1Pi", "1Ei", "0", "007Mi",
			"1e0", "1.25M",
		},
		[]string{
			"512m", "1m", "5u", "5n", "Mi", "1Ti5", "", "m", "1.", ".5", "1.5.2", "1e", "1e123", "1E6", "1K", "1g", "1mi",
			"-1", "+1", "8 Mi", " 8Mi", "8Mi ", "8MiB", marker, "512Mi " + marker, "1" + strings.Repeat("0", 18) + "Mi",
		})
}

// TestValidMemoryKubernetesRefusesBareM: a bare m, u or n is milli-bytes, so the
// message says what to write instead.
func TestValidMemoryKubernetesRefusesBareM(t *testing.T) {
	for _, in := range []string{"512m", "1m", "5u", "5n"} {
		f := ValidMemory(SinkKubernetes, in)
		if f == nil || f.Field != "memory" || !strings.Contains(f.Rule, "write Mi or M, not m") {
			t.Errorf("ValidMemory(Kubernetes, %q) = %v, want the write-Mi-or-M message", in, f)
		}
	}
}

// TestValidCPUSet: lists of CPUs and ranges.
func TestValidCPUSet(t *testing.T) {
	rows(t, "ValidCPUSet", ValidCPUSet,
		[]string{"0", "0-3", "0-3,5", "0,2,4", "1-1", "0-3,8-11", "12"},
		[]string{
			"", "3-0", "0-", "-1", ",1", "1,", "1,,2", "0 - 3", "a", "0-3," + marker, "1-2-3", "1234567", "0-1234567",
			"+1", "0.5", marker,
		})
}

// TestValidKubeCPU: digits with an optional fraction, then nothing or a single m. Zero in
// any spelling, a bare unit and anything else are refused, and the value is not echoed.
func TestValidKubeCPU(t *testing.T) {
	rows(t, "ValidKubeCPU", ValidKubeCPU,
		[]string{"500m", "2", "0.5", "1.25", "100m", "0.5m", "007", "1" + strings.Repeat("0", 17)},
		[]string{
			"m", "0", "0m", "0.0", "00", "1x", "", "1.", ".5", "1.5.2", "1e3", "1M", "1Mi", "-1", "+1", "1 m", " 1", "500mm",
			marker, "500m " + marker, "1" + strings.Repeat("0", 18),
		})
}

// TestValidCPU: compose and quadlet take a plain count of 1 to 6 digits with an
// optional fraction of 1 to 6 digits and refuse zero, a leading zero, a Kubernetes
// quantity and anything else; Kubernetes takes ValidKubeCPU's quantity. The value is
// not echoed, and a sink that is not set is refused.
func TestValidCPU(t *testing.T) {
	for _, sink := range []Sink{SinkCompose, SinkQuadlet} {
		rows(t, "ValidCPU "+sink.String(), func(s string) *FieldError { return ValidCPU(sink, s) },
			[]string{"1", "1.5", "0.25", "0.5", "2", "16", "123456", "123456.123456", "0.000001", "1.0"},
			[]string{
				"", "0", "0.0", "00", "000002", "010", "01.5", "1.", ".5", "1.2.3", "1234567", "1.1234567", "500m", "-1",
				"+1", "1e3", " 1", "1 ", "1,5", "1\nprivileged: true", "${CPUS}", marker, "1.5 " + marker,
			})
	}
	rows(t, "ValidCPU Kubernetes", func(s string) *FieldError { return ValidCPU(SinkKubernetes, s) },
		[]string{"500m", "2", "0.5", "007"},
		[]string{"0", "0m", "lots", "1Mi", "", marker})
	for _, in := range []string{"0", "0.000"} {
		if f := ValidCPU(SinkCompose, in); f == nil || !strings.Contains(f.Rule, "is zero") {
			t.Errorf("ValidCPU(compose, %q) = %v, want the zero sentence", in, f)
		}
	}
	if f := ValidCPU(SinkQuadlet, "500m"); f == nil || f.Field != "cpu" || !strings.Contains(f.Rule, "500m is not taken") {
		t.Errorf("ValidCPU(quadlet, 500m) = %v, want the count rule naming the Kubernetes quantity", f)
	}
	if f := ValidCPU(0, "1"); f == nil || f.Field != "cpu" {
		t.Errorf("ValidCPU(0, 1) = %v, want the sink refused", f)
	}
}
