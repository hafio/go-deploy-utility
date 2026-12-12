package workload

import (
	"strings"
	"testing"
)

// TestParsePort: E7. A bare port or range means N:N, a bind address needs both
// sides, IPv6 is bracketed, and String always writes both sides.
func TestParsePort(t *testing.T) {
	tests := []struct {
		in   string
		want Port
		str  string
	}{
		{"8080", Port{"", "8080", "8080", "", ""}, "8080:8080"},
		{"1", Port{"", "1", "1", "", ""}, "1:1"},
		{"65535", Port{"", "65535", "65535", "", ""}, "65535:65535"},
		{"8000-8010", Port{"", "8000-8010", "8000-8010", "", ""}, "8000-8010:8000-8010"},
		{"8080/udp", Port{"", "8080", "8080", "udp", ""}, "8080:8080/udp"},
		{"8080/tcp", Port{"", "8080", "8080", "tcp", ""}, "8080:8080/tcp"},
		{"80:8080", Port{"", "80", "8080", "", ""}, "80:8080"},
		{"127.0.0.1:80:8080/tcp", Port{"127.0.0.1", "80", "8080", "tcp", ""}, "127.0.0.1:80:8080/tcp"},
		{"0.0.0.0:80:80", Port{"0.0.0.0", "80", "80", "", ""}, "0.0.0.0:80:80"},
		{"[::1]:80:8080", Port{"::1", "80", "8080", "", ""}, "[::1]:80:8080"},
		{"[2001:db8::1]:8000-8010:9000-9010/udp", Port{"2001:db8::1", "8000-8010", "9000-9010", "udp", ""}, "[2001:db8::1]:8000-8010:9000-9010/udp"},
		{"8000-8010:9000-9010", Port{"", "8000-8010", "9000-9010", "", ""}, "8000-8010:9000-9010"},
		{"8000-8010:9000", Port{"", "8000-8010", "9000", "", ""}, "8000-8010:9000"},
		{"8000-8000:9000-9000", Port{"", "8000-8000", "9000-9000", "", ""}, "8000-8000:9000-9000"},
	}
	for _, tc := range tests {
		got, f := ParsePort(tc.in)
		if f != nil {
			t.Errorf("ParsePort(%q) refused: %v", tc.in, f)
			continue
		}
		if got != tc.want {
			t.Errorf("ParsePort(%q) = %+v, want %+v", tc.in, got, tc.want)
		}
		if got.String() != tc.str {
			t.Errorf("Port.String() for %q = %q, want %q", tc.in, got.String(), tc.str)
		}
	}
}

// TestParsePortRefuses: the boundary rows, ranges of unequal size, bad addresses
// and protocols. The marker is never echoed.
func TestParsePortRefuses(t *testing.T) {
	for _, in := range []string{
		"", "0", "65536", "99999999999", "abc", "80:", ":80", "8080:80:70:60", "::1:80:80", "[::1]:80", "[::1:80:80",
		"[1.2.3.4]:80:80", "1.2.3.4.5:80:80", marker + ":80:80", "127.0.0.1:80:80/sctp", "8080/", "8080/" + marker,
		"8010-8000", "8000-8010:9000-9005", "8000-8005:9000-9010", "8000:9000-9010", "08080", "+80", "80-", "-80",
		"1-2-3", "80:" + marker, "[fe80::1%eth0]:80:80", ":80:80", "1.2.3.4::80",
	} {
		_, f := ParsePort(in)
		expectRefusal(t, "ParsePort", in, f, false)
	}
}

// TestParsePortEchoesOnlyNumbers: an out-of-range number is the one value the
// error prints.
func TestParsePortEchoesOnlyNumbers(t *testing.T) {
	_, f := ParsePort("65536")
	if f == nil || f.Value != "65536" {
		t.Errorf("ParsePort(65536) = %v, want the number echoed", f)
	}
	_, f = ParsePort("0")
	if f == nil || f.Value != "0" {
		t.Errorf("ParsePort(0) = %v, want the number echoed", f)
	}
	_, f = ParsePort("80:" + marker)
	if f == nil || f.Value != "" {
		t.Errorf("ParsePort with text = %v, want no value", f)
	}
}

// TestPortCheck: every TestParsePort row, as a struct built by hand, is accepted, and
// so is a port with a name, which Check does not read. A struct that does not read back
// as itself, or that ParsePort refuses, is not, and only an out-of-range number is
// echoed.
func TestPortCheck(t *testing.T) {
	for _, p := range []Port{
		{"", "8080", "8080", "", ""},
		{"", "8080", "8080", "", "management"},
		{"", "8080", "8080", "tcp", "Not A Port Name"},
		{"", "1", "1", "", ""},
		{"", "65535", "65535", "", ""},
		{"", "8000-8010", "8000-8010", "", ""},
		{"", "8080", "8080", "udp", ""},
		{"", "8080", "8080", "tcp", ""},
		{"", "80", "8080", "", ""},
		{"127.0.0.1", "80", "8080", "tcp", ""},
		{"0.0.0.0", "80", "80", "", ""},
		{"::1", "80", "8080", "", ""},
		{"2001:db8::1", "8000-8010", "9000-9010", "udp", ""},
		{"", "8000-8010", "9000-9010", "", ""},
		{"", "8000-8010", "9000", "", ""},
		{"", "8000-8000", "9000-9000", "", ""},
	} {
		if f := p.Check(); f != nil {
			t.Errorf("Port{%+v}.Check() refused: %v", p, f)
		}
	}
	for _, p := range []Port{
		{},
		{"", "80", "", "", ""},
		{"", "", "80", "", ""},
		{"", "8000-8010", "9000-9005", "", ""},
		{"", "8010-8000", "8010-8000", "", ""},
		{"[::1]", "80", "80", "", ""},
		{"::1%eth0", "80", "80", "", ""},
		{"1.2.3.4", "80", "80", "sctp", ""},
		{"1.2.3.4", "80", "80", "TCP", ""},
		{marker, "80", "80", "", ""},
		{"", marker, "80", "", ""},
		{"", "80", marker, "", ""},
		{"", "80", "80", "tcp " + marker, ""},
		{"", "80:" + marker, "80", "", ""},
		{"", "1.2.3.4:80", "80", "", ""},
	} {
		expectRefusal(t, "Port.Check", p.String(), p.Check(), false)
	}
	for _, p := range []Port{{"", "0", "80", "", ""}, {"", "80", "65536", "", ""}} {
		f := p.Check()
		if f == nil || f.Value == "" || f.Field != "port" {
			t.Errorf("Port{%+v}.Check() = %v, want the out-of-range number echoed", p, f)
		}
	}
	if f := (Port{"", "1.2.3.4:80", "80", "", ""}).Check(); f == nil || !strings.Contains(f.Rule, "read back") {
		t.Errorf("a port that does not round-trip = %v, want the read-back refusal", f)
	}
}

// TestValidPortName: Kubernetes' own rule for a container port name. Empty passes (no
// name is written); 16 characters, upper case, a '-' at either end, "--", digits only
// and any other character are refused, and the name is not echoed.
func TestValidPortName(t *testing.T) {
	rows(t, "ValidPortName", ValidPortName,
		[]string{"", "management", "a", "web-1", "1a", "a-b-c", "smf", "abcdefghijklmno"},
		[]string{
			"abcdefghijklmnop", "Management", "-web", "web-", "we--b", "8080", "1-2", "-", "web_1", "web.1", "a b",
			"web_" + marker, "mgmt\n",
		})
	if f := ValidPortName("Mgmt"); f == nil || f.Field != "port name" || f.Value != "" {
		t.Errorf("ValidPortName(Mgmt) = %+v, want a refusal at port name with no value", f)
	}
}

// TestExtraHostCheck: an IPv4 or IPv6 address, several names to one address and a
// single-label name pass on every sink, and host-gateway on compose and quadlet. An
// empty, bad or zoned address, a bracketed IPv6 one, no host name and a host name that
// is no DNS subdomain are each refused at their field, with neither the address nor the
// name shown; host-gateway is refused on Kubernetes by name. A sink that is not set is
// refused.
func TestExtraHostCheck(t *testing.T) {
	for _, sink := range allSinks() {
		for _, h := range []ExtraHost{
			{IP: "10.0.0.5", Hostnames: []string{"mq1.internal", "mq1"}},
			{IP: "::1", Hostnames: []string{"loop6"}},
			{IP: "2001:db8::5", Hostnames: []string{"mq2.example.com"}},
		} {
			wantField(t, sink.String()+" "+h.IP, h.Check(sink), "")
		}
	}
	gateway := ExtraHost{IP: HostGateway, Hostnames: []string{"host.docker.internal"}}
	wantField(t, "host-gateway on compose", gateway.Check(SinkCompose), "")
	wantField(t, "host-gateway on quadlet", gateway.Check(SinkQuadlet), "")
	f := gateway.Check(SinkKubernetes)
	wantField(t, "host-gateway on kubernetes", f, "extraHost.ip")
	if f == nil || f.Value != HostGateway || !strings.Contains(f.Rule, "node's IP address") {
		t.Errorf("host-gateway on kubernetes = %v, want the word echoed and the node's address named", f)
	}
	long := strings.Repeat("a", 64)
	for _, c := range []struct {
		name  string
		host  ExtraHost
		field string
	}{
		{"empty ip", ExtraHost{Hostnames: []string{"a"}}, "extraHost.ip"},
		{"bad ip", ExtraHost{IP: "10.0.0.300", Hostnames: []string{"a"}}, "extraHost.ip"},
		{"ip is a name", ExtraHost{IP: "mq1.internal", Hostnames: []string{"a"}}, "extraHost.ip"},
		{"ip with text", ExtraHost{IP: "10.0.0.5 " + marker, Hostnames: []string{"a"}}, "extraHost.ip"},
		{"ip newline", ExtraHost{IP: "10.0.0.5\nprivileged: true", Hostnames: []string{"a"}}, "extraHost.ip"},
		{"ip in brackets", ExtraHost{IP: "[::1]", Hostnames: []string{"a"}}, "extraHost.ip"},
		{"ip zone", ExtraHost{IP: "fe80::1%eth0", Hostnames: []string{"a"}}, "extraHost.ip"},
		{"gateway in upper case", ExtraHost{IP: "HOST-GATEWAY", Hostnames: []string{"a"}}, "extraHost.ip"},
		{"no hostnames", ExtraHost{IP: "10.0.0.5"}, "extraHost.hostnames"},
		{"empty hostname", ExtraHost{IP: "10.0.0.5", Hostnames: []string{"mq1", ""}}, "extraHost.hostnames[1]"},
		{"upper-case hostname", ExtraHost{IP: "10.0.0.5", Hostnames: []string{"MQ1"}}, "extraHost.hostnames[0]"},
		{"underscore hostname", ExtraHost{IP: "10.0.0.5", Hostnames: []string{"mq_1"}}, "extraHost.hostnames[0]"},
		{"hostname with a colon", ExtraHost{IP: "10.0.0.5", Hostnames: []string{"a:b"}}, "extraHost.hostnames[0]"},
		{"hostname with text", ExtraHost{IP: "10.0.0.5", Hostnames: []string{"a " + marker}}, "extraHost.hostnames[0]"},
		{"hostname label too long", ExtraHost{IP: "10.0.0.5", Hostnames: []string{long + ".internal"}}, "extraHost.hostnames[0]"},
		{"hostname too long", ExtraHost{IP: "10.0.0.5", Hostnames: []string{strings.Repeat("a.", 127) + "a"}}, "extraHost.hostnames[0]"},
	} {
		for _, sink := range allSinks() {
			f := c.host.Check(sink)
			wantField(t, c.name+" on "+sink.String(), f, c.field)
			if f != nil && f.Value != "" {
				t.Errorf("%s on %v: echoed %q", c.name, sink, f.Value)
			}
		}
	}
	if f := gateway.Check(0); f == nil || f.Field != "extraHost" {
		t.Errorf("Check(0) = %v, want the sink refused", f)
	}
}
