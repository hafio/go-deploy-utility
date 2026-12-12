package workload

import (
	"net/netip"
	"strings"
)

// Port is one published port: `[ip:]host:container[/tcp|/udp]` (E7). Host and
// Container are a port or a lo-hi range, kept as written. IP is empty or an IP
// literal, an IPv6 one without its brackets. Name is the name of a Kubernetes
// container port, checked by ValidPortName; E7 has no name, so ParsePort reads none
// and String writes none.
type Port struct {
	IP        string
	Host      string
	Container string
	Protocol  string
	Name      string
}

// ValidPortName checks the name of a Kubernetes container port by Kubernetes' own
// rule for it (an IANA service name): 1 to 15 lower-case letters, digits and '-', at
// least one letter, no '-' at either end and no "--". A Service port name is a DNS
// label, another rule, which this one does not replace. Empty passes: the port has no
// name and none is written. The name is not echoed, since a refused one may not be
// one.
func ValidPortName(s string) *FieldError {
	if s == "" {
		return nil
	}
	ok := len(s) <= 15 && s[0] != '-' && s[len(s)-1] != '-' && !strings.Contains(s, "--")
	letter := false
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c >= 'a' && c <= 'z':
			letter = true
		case c >= '0' && c <= '9', c == '-':
		default:
			ok = false
		}
	}
	if ok && letter {
		return nil
	}
	return fail("port name", "must be a Kubernetes port name: 1 to 15 lower-case letters, digits and '-', with at least "+
		"one letter, no '-' at either end and no \"--\" (the value is not shown); for example management")
}

// ParsePort reads the E7 grammar. A bare port or range means the same on both
// sides, so `8080` is `8080:8080`. With a bind address both sides are written, and
// an IPv6 address is in brackets. The protocol is /tcp or /udp, or none. Ports run
// 1 to 65535 with no sign or leading zero. A container range needs a host range of
// the same size. Only an out-of-range number is echoed.
func ParsePort(s string) (Port, *FieldError) {
	const field = "port"
	var p Port
	body := s
	if i := strings.LastIndexByte(body, '/'); i >= 0 {
		proto := body[i+1:]
		if proto != "tcp" && proto != "udp" {
			return Port{}, fail(field, "the protocol must be /tcp or /udp, or left out (the value is not shown)")
		}
		p.Protocol = proto
		body = body[:i]
	}
	var parts []string
	if rest, ok := strings.CutPrefix(body, "["); ok {
		ip, tail, found := strings.Cut(rest, "]:")
		addr, err := netip.ParseAddr(ip)
		if !found || err != nil || !addr.Is6() || addr.Zone() != "" {
			return Port{}, fail(field, "a bracketed bind address must be an IPv6 literal followed by "+
				":host:container, for example [::1]:8080:8080 (the value is not shown)")
		}
		p.IP = ip
		parts = strings.Split(tail, ":")
		if len(parts) != 2 {
			return Port{}, fail(field, "a bind address needs both sides, [ip]:host:container (the value is not shown)")
		}
	} else {
		parts = strings.Split(body, ":")
		switch len(parts) {
		case 1:
			parts = []string{parts[0], parts[0]}
		case 2:
		case 3:
			addr, err := netip.ParseAddr(parts[0])
			if err != nil || !addr.Is4() {
				return Port{}, fail(field, "a bind address before host:container must be an IPv4 literal; write an "+
					"IPv6 address in brackets, [::1]:8080:8080 (the value is not shown)")
			}
			p.IP = parts[0]
			parts = parts[1:]
		default:
			return Port{}, fail(field, "has too many ':' parts: write [ip:]host:container, with IPv6 in brackets "+
				"(the value is not shown)")
		}
	}
	p.Host, p.Container = parts[0], parts[1]
	hlo, hhi, f := portRange(field, p.Host)
	if f != nil {
		return Port{}, f
	}
	clo, chi, f := portRange(field, p.Container)
	if f != nil {
		return Port{}, f
	}
	if chi > clo && hhi-hlo != chi-clo {
		return Port{}, fail(field, "a container range needs a host range of the same size, for example "+
			"8000-8010:9000-9010 (the value is not shown)")
	}
	return p, nil
}

// portRange parses a port or a lo-hi range and returns its ends.
func portRange(field, s string) (int, int, *FieldError) {
	loS, hiS, isRange := strings.Cut(s, "-")
	lo, f := portNumber(field, loS)
	if f != nil {
		return 0, 0, f
	}
	if !isRange {
		return lo, lo, nil
	}
	hi, f := portNumber(field, hiS)
	if f != nil {
		return 0, 0, f
	}
	if lo > hi {
		return 0, 0, fail(field, "a range must run from the lower port to the higher, lo-hi (the value is not shown)")
	}
	return lo, hi, nil
}

func portNumber(field, s string) (int, *FieldError) {
	n, ok := decimal(s)
	if !ok {
		return 0, fail(field, "a port is a decimal number from 1 to 65535 with no sign or leading zero, and a range "+
			"is lo-hi (the value is not shown)")
	}
	if n < 1 || n > 65535 {
		return 0, failValue(field, s, "is outside 1 to 65535")
	}
	return int(n), nil
}

// Check applies the grammar ParsePort applies, to a Port built by hand. It writes
// the port with String and reads it back with ParsePort, and a Port that does not
// read back as itself is refused: a host range with a container range of another
// size, an address in brackets, a part that holds a ':' and the like. Only an
// out-of-range number is echoed. The name is not read here: whether a sink takes one
// is Spec.Check's rule.
func (p Port) Check() *FieldError {
	got, f := ParsePort(p.String())
	if f != nil {
		return f
	}
	got.Name = p.Name
	if got != p {
		return fail("port", "does not read back as the same port from its written form (the value is not shown): "+
			"write the bind address without brackets, and keep each of host and container to one port or one lo-hi range")
	}
	return nil
}

// String writes both sides, `[ip:]host:container[/protocol]`, with an IPv6
// address in brackets. A bare port never comes out bare.
func (p Port) String() string {
	s := p.Host + ":" + p.Container
	if p.IP != "" {
		ip := p.IP
		if strings.Contains(ip, ":") {
			ip = "[" + ip + "]"
		}
		s = ip + ":" + s
	}
	if p.Protocol != "" {
		s += "/" + p.Protocol
	}
	return s
}

// HostGateway is the address docker and podman resolve to the host itself, written as
// an ExtraHost's IP. A pod has no such address, so Kubernetes refuses it.
const HostGateway = "host-gateway"

// ExtraHost is one entry of the container's /etc/hosts: an address and the host names
// that resolve to it.
type ExtraHost struct {
	// IP is an IPv4 or IPv6 literal with no zone, an IPv6 one without brackets, or
	// HostGateway on compose and quadlet.
	IP string

	// Hostnames are one or more DNS subdomains (ValidDNSSubdomain), such as
	// mq1.internal.
	Hostnames []string
}

// Check applies the rules of one entry for a sink and returns the first problem: the
// address is an IP literal with no zone, or HostGateway on compose and quadlet, and
// there is at least one host name, each a DNS subdomain. A host name listed twice is
// found by Spec.Check, across the whole list. The fields are extraHost.ip,
// extraHost.hostnames and extraHost.hostnames[j]. Neither the address nor a refused
// host name is echoed; HostGateway, a fixed word, is.
func (h ExtraHost) Check(sink Sink) *FieldError {
	if f := checkSink("extraHost", sink); f != nil {
		return f
	}
	addr, err := netip.ParseAddr(h.IP)
	switch {
	case h.IP == "":
		return fail("extraHost.ip", "is empty: give the address the names resolve to, such as 10.0.0.5, or "+
			HostGateway+" on compose and quadlet")
	case h.IP == HostGateway:
		if sink == SinkKubernetes {
			return failValue("extraHost.ip", h.IP, "has no Kubernetes form: a pod's hostAliases takes an address only; "+
				"give the node's IP address, or leave the entry out")
		}
	case err != nil:
		return fail("extraHost.ip", "is not an IPv4 or IPv6 address (the value is not shown): write one such as 10.0.0.5 "+
			"or 2001:db8::5, IPv6 without brackets, or "+HostGateway+" on compose and quadlet")
	case addr.Zone() != "":
		return fail("extraHost.ip", "carries a zone such as %eth0, which a hosts entry cannot hold (the value is not "+
			"shown): remove the zone")
	}
	if len(h.Hostnames) == 0 {
		return fail("extraHost.hostnames", "is empty: list at least one host name that resolves to the address")
	}
	for j, n := range h.Hostnames {
		if !ValidDNSSubdomain(n) {
			return fail(index("extraHost.hostnames", j), "must be a DNS-1123 host name: lower-case labels of letters, "+
				"digits and '-' joined by '.', 253 characters in all (the value is not shown); for example mq1.internal")
		}
	}
	return nil
}
