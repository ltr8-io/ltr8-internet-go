package internet

import (
	"net/netip"
	"slices"
	"strconv"
	"strings"
)

// A HostPort is a host and an optional port: RFC 3986 sections 3.2.2 and 3.2.3's host [ ":" port ].
// Its zero value is no host and no port: Host answers the zero Host, and String the empty text.
type HostPort struct {
	host    Host
	port    uint16
	hasPort bool
}

// Host is the host.
func (h HostPort) Host() Host { return h.host }

// Port is the port, and whether there is one.
func (h HostPort) Port() (uint16, bool) { return h.port, h.hasPort }

// String is the host's text, an IPv6 address in brackets, then ":" and the port in decimal where
// there is one.
func (h HostPort) String() string {
	s := h.host.String()
	if h.host.addr.Is6() {
		s = "[" + s + "]"
	}
	if h.hasPort {
		s += ":" + strconv.Itoa(int(h.port))
	}
	return s
}

// NewHostPort makes a HostPort of a host and a port. It answers an error for the zero Host.
func NewHostPort(host Host, port uint16) (HostPort, error) {
	if host.IsZero() {
		return HostPort{}, &notAValueError{"the host"}
	}
	return HostPort{host, port, true}, nil
}

// NewHostNoPort makes a HostPort of a host and no port. It answers an error for the zero Host.
func NewHostNoPort(host Host) (HostPort, error) {
	if host.IsZero() {
		return HostPort{}, &notAValueError{"the host"}
	}
	return HostPort{host: host}, nil
}

type hostPortFault struct {
	refusal
	cause refusal
}

func scanHostPort(text string) (HostPort, hostPortFault) {
	var hostText string
	portAt := -1
	switch {
	case strings.HasPrefix(text, "["):
		end := strings.IndexByte(text, ']')
		if end < 0 {
			return HostPort{}, hostPortFault{refusal: refusal{ReasonUnclosedIPLiteral, 0}}
		}
		hostText = text[:end+1]
		if end+1 < len(text) {
			if text[end+1] != ':' {
				return HostPort{}, hostPortFault{refusal: refusal{ReasonAfterIPLiteral, end + 1}}
			}
			portAt = end + 2
		}
	default:
		colon := strings.IndexByte(text, ':')
		if colon < 0 {
			hostText = text
		} else {
			if second := strings.IndexByte(text[colon+1:], ':'); second >= 0 {
				return HostPort{}, hostPortFault{refusal: refusal{ReasonUnbracketedIPv6, colon + 1 + second}}
			}
			hostText, portAt = text[:colon], colon+1
		}
	}
	host, r := scanHost(hostText)
	if r.reason != "" {
		if r.reason == ReasonNameTooLong {
			return HostPort{}, hostPortFault{refusal{ReasonHostTooLong, -1}, r}
		}
		return HostPort{}, hostPortFault{refusal{ReasonHost, r.index}, r}
	}
	// A host that is an IPv6 address is bracketed alone.
	if host.addr.Is6() && !strings.HasPrefix(text, "[") {
		return HostPort{}, hostPortFault{refusal: refusal{ReasonUnbracketedIPv6, strings.IndexByte(text, ':')}}
	}
	out := HostPort{host: host}
	if portAt < 0 || portAt == len(text) {
		return out, hostPortFault{}
	}
	port := 0
	for i := portAt; i < len(text); i++ {
		if !isDigit(text[i]) {
			return HostPort{}, hostPortFault{refusal: refusal{ReasonPort, i}}
		}
	}
	digits := strings.TrimLeft(text[portAt:], "0")
	if len(digits) > 5 {
		return HostPort{}, hostPortFault{refusal: refusal{ReasonPortRange, portAt}}
	}
	for i := 0; i < len(digits); i++ {
		port = port*10 + int(digits[i]-'0')
	}
	if port > 65535 {
		return HostPort{}, hostPortFault{refusal: refusal{ReasonPortRange, portAt}}
	}
	out.port, out.hasPort = uint16(port), true
	return out, hostPortFault{}
}

func hostPortError(f hostPortFault) *HostPortParseError {
	e := &HostPortParseError{Reason: f.reason, Index: f.index}
	if f.cause.reason != "" {
		e.cause = &HostParseError{f.cause.reason, f.cause.index}
	}
	return e
}

// ParseHostPort reads a host and a port. The delimiters are found first: a text that begins "[" has
// its host to the first "]", which only ":" or the end may follow; any other has its host to the
// first ":", and a second ":" is an IPv6 address written without brackets. The host is then read as
// ParseHost reads it, and the port is digits alone, 0 to 65535, with leading zeros read as the
// number. An empty port is no port. A host that is empty, an IPvFuture literal and a zone
// identifier are refused. It refuses with a *HostPortParseError.
func ParseHostPort(text string) (HostPort, error) {
	h, f := scanHostPort(text)
	if f.reason != "" {
		return HostPort{}, hostPortError(f)
	}
	return h, nil
}

// ValidHostPort reports whether text is a host and a port.
func ValidHostPort(text string) bool { _, f := scanHostPort(text); return f.reason == "" }

// HostPortOptions are the options of a host and port parser. A nil pointer is unset.
type HostPortOptions struct {
	// AllowIDN, where false, refuses a host that is a name with an A-label or a U-label. True where
	// unset.
	AllowIDN *bool
	// AllowNoPort, where false, refuses a text with no port, an empty port among them. True where
	// unset.
	AllowNoPort *bool
	// MinPort admits no port, or a port of at least this, in 0 to 65535.
	MinPort *int
	// MaxPort admits no port, or a port of at most this, in 0 to 65535.
	MaxPort *int
}

// A HostPortParser reads hosts and ports held to options. Its zero value is the parser of no
// option.
type HostPortParser struct {
	_ [0]func()
	// noIDN and noNoPort hold a default as false; the ports are the bound plus 1, and 0 where
	// unset.
	noIDN, noNoPort bool
	min, max        int
}

// NewHostPortParser makes a parser of the options, or refuses them with an *OptionError that names
// the first at fault: MinPort or MaxPort outside 0 to 65535, or MinPort above MaxPort.
func NewHostPortParser(o HostPortOptions) (HostPortParser, error) {
	p := HostPortParser{noIDN: o.AllowIDN != nil && !*o.AllowIDN, noNoPort: o.AllowNoPort != nil && !*o.AllowNoPort}
	for _, b := range []struct {
		name string
		v    *int
		dst  *int
		dflt int
	}{{"MinPort", o.MinPort, &p.min, 0}, {"MaxPort", o.MaxPort, &p.max, 65535}} {
		if b.v == nil {
			continue
		}
		if *b.v < 0 || *b.v > 65535 {
			return HostPortParser{}, &OptionError{b.name}
		}
		if *b.v != b.dflt {
			*b.dst = *b.v + 1
		}
	}
	hi := 65535
	if p.max > 0 {
		hi = p.max - 1
	}
	if max(p.min-1, 0) > hi {
		return HostPortParser{}, &OptionError{"MinPort"}
	}
	return p, nil
}

// Options answers the options the parser was made from, a default as unset.
func (p HostPortParser) Options() HostPortOptions {
	var o HostPortOptions
	f := false
	if p.noIDN {
		o.AllowIDN = &f
	}
	if p.noNoPort {
		g := false
		o.AllowNoPort = &g
	}
	if p.min > 0 {
		v := p.min - 1
		o.MinPort = &v
	}
	if p.max > 0 {
		v := p.max - 1
		o.MaxPort = &v
	}
	return o
}

// Equal reports whether two parsers are made of the same options, once resolved.
func (p HostPortParser) Equal(o HostPortParser) bool {
	return p.noIDN == o.noIDN && p.noNoPort == o.noNoPort && p.min == o.min && p.max == o.max
}

// Violation names the constraint that a host and port breaks, in the order AllowIDN, AllowNoPort,
// MinPort, MaxPort, and whether it breaks one. The zero HostPort breaks NotAValue.
func (p HostPortParser) Violation(h HostPort) (Constraint, bool) {
	if h.host.IsZero() {
		return ConstraintNotAValue, true
	}
	if n, ok := h.host.Name(); p.noIDN && ok && n.hasIDN() {
		return ConstraintAllowIDN, true
	}
	if p.noNoPort && !h.hasPort {
		return ConstraintAllowNoPort, true
	}
	if h.hasPort {
		if p.min > 0 && int(h.port) < p.min-1 {
			return ConstraintMinPort, true
		}
		if p.max > 0 && int(h.port) > p.max-1 {
			return ConstraintMaxPort, true
		}
	}
	return "", false
}

// Parse reads a host and a port and holds them to the options. It refuses with a
// *HostPortParseError, or a *HostPortConstraintError.
func (p HostPortParser) Parse(text string) (HostPort, error) {
	h, err := ParseHostPort(text)
	if err != nil {
		return HostPort{}, err
	}
	if c, bad := p.Violation(h); bad {
		return HostPort{}, &HostPortConstraintError{c}
	}
	return h, nil
}

// Valid reports whether the parser reads text.
func (p HostPortParser) Valid(text string) bool { _, err := p.Parse(text); return err == nil }

var _ = slices.Equal[[]int]
var _ netip.Addr
