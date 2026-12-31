package internet

import (
	"strconv"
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

// hostPortRead is what a read of a host and a port found: the host and port, a name among it where
// it was built, whether a name's label is an A-label or a U-label, and where the host's text ends.
type hostPortRead struct {
	hp     HostPort
	idn    bool
	hostTo int
}

// scanHostPort reads a host and a port in the contract's order: the delimiters, the host, under
// refuseNoPort the port's absence, the port's characters, the port's value. Under refuseIDN the
// host is read as a name under it, and its refusal is ReasonHost at the label's start.
func scanHostPort[T text](text T, build, refuseIDN, refuseNoPort bool) (hostPortRead, hostPortFault) {
	var hostText T
	portAt := -1
	switch {
	case hasPrefix(text, "["):
		end := indexByte(text, ']')
		if end < 0 {
			return hostPortRead{}, hostPortFault{refusal: refusal{ReasonUnclosedIPLiteral, 0}}
		}
		hostText = text[:end+1]
		if end+1 < len(text) {
			if text[end+1] != ':' {
				return hostPortRead{}, hostPortFault{refusal: refusal{ReasonAfterIPLiteral, end + 1}}
			}
			portAt = end + 2
		}
	default:
		colon := indexByte(text, ':')
		if colon < 0 {
			hostText = text
		} else {
			if second := indexByte(text[colon+1:], ':'); second >= 0 {
				return hostPortRead{}, hostPortFault{refusal: refusal{ReasonUnbracketedIPv6, colon + 1 + second}}
			}
			hostText, portAt = text[:colon], colon+1
		}
	}
	host, idn, r := scanHost(hostText, build, refuseIDN)
	if r.reason != "" {
		if r.reason == ReasonNameTooLong {
			return hostPortRead{}, hostPortFault{refusal{ReasonHostTooLong, -1}, r}
		}
		return hostPortRead{}, hostPortFault{refusal{ReasonHost, r.index}, r}
	}
	out := hostPortRead{hp: HostPort{host: host}, idn: idn, hostTo: len(hostText)}
	if portAt < 0 || portAt == len(text) {
		if refuseNoPort {
			return hostPortRead{}, hostPortFault{refusal: refusal{ReasonMissingPort, len(text)}}
		}
		return out, hostPortFault{}
	}
	for i := portAt; i < len(text); i++ {
		if !isDigit(text[i]) {
			return hostPortRead{}, hostPortFault{refusal: refusal{ReasonPort, i}}
		}
	}
	first := portAt
	for first < len(text) && text[first] == '0' {
		first++
	}
	if len(text)-first > 5 {
		return hostPortRead{}, hostPortFault{refusal: refusal{ReasonPortRange, portAt}}
	}
	port := 0
	for i := first; i < len(text); i++ {
		port = port*10 + int(text[i]-'0')
	}
	if port > 65535 {
		return hostPortRead{}, hostPortFault{refusal: refusal{ReasonPortRange, portAt}}
	}
	out.hp.port, out.hp.hasPort = uint16(port), true
	return out, hostPortFault{}
}

func hostPortError(f hostPortFault, from int) *HostPortSyntaxError {
	e := &HostPortSyntaxError{Reason: f.reason, Index: f.at(from)}
	if f.cause.reason != "" {
		c := f.cause
		if c.index >= 0 {
			c.index += from
		}
		e.cause = &HostSyntaxError{c.reason, c.index}
	}
	return e
}

func (f hostPortFault) at(from int) int {
	if f.index < 0 {
		return f.index
	}
	return from + f.index
}

// HostPortOptions are the options of a [HostPortFormat]. The zero HostPortOptions are the
// standard's reading, which is [StandardHostPort]. A nil pointer is unset. A refusal is nil only
// where the field is: a nil pointer of the caller's type in it is the caller's refusal, and is
// called, as Go calls a method of a nil pointer. A write never asks the ReadRefusal, nor a read the
// WriteRefusal.
type HostPortOptions struct {
	// RefuseIDN, where true, refuses a host that is a name with an internationalized label, as
	// [HostNameOptions.RefuseIDN] does: as syntax, [ReasonHost] at the label's start, whose cause
	// is the host's [ReasonInternationalizedLabel].
	RefuseIDN bool
	// RefuseNoPort, where true, refuses a text with no ":" after the host, or nothing after the
	// ":": as syntax, [ReasonMissingPort] at the text's length, after the host's own refusal.
	RefuseNoPort bool
	// MinPort admits no port, or a port of at least this, in 0 to 65535.
	MinPort *int
	// MaxPort admits no port, or a port of at most this, in 0 to 65535.
	MaxPort *int
	// ReadRefusal makes the error of a refused read, and is the library's own where nil.
	ReadRefusal HostPortReadRefusal
	// WriteRefusal makes the error of a refused write, and is the library's own where nil.
	WriteRefusal HostPortWriteRefusal
}

// A HostPortFormat reads and writes a host and an optional port under its options. It is made by
// [NewHostPortFormat] and never changes. Its zero value reads nothing, and panics where it is used.
type HostPortFormat struct {
	_                       [0]func()
	made                    bool
	refuseIDN, refuseNoPort bool
	min, max                int
	minSet, maxSet          bool
	read                    HostPortReadRefusal
	write                   HostPortWriteRefusal
}

// StandardHostPort is the format of no option.
var StandardHostPort = must(NewHostPortFormat(HostPortOptions{}))

// NewHostPortFormat makes the format of the options, or refuses them with an *OptionError that
// names the first at fault, and a nil format: MinPort or MaxPort outside 0 to 65535, or MinPort
// above MaxPort.
func NewHostPortFormat(o HostPortOptions) (*HostPortFormat, error) {
	f := &HostPortFormat{made: true, refuseIDN: o.RefuseIDN, refuseNoPort: o.RefuseNoPort, max: 65535,
		read: o.ReadRefusal, write: o.WriteRefusal}
	if o.MinPort != nil {
		if *o.MinPort < 0 || *o.MinPort > 65535 {
			return nil, &OptionError{"MinPort"}
		}
		f.min, f.minSet = *o.MinPort, true
	}
	if o.MaxPort != nil {
		if *o.MaxPort < 0 || *o.MaxPort > 65535 {
			return nil, &OptionError{"MaxPort"}
		}
		f.max, f.maxSet = *o.MaxPort, true
	}
	if f.min > f.max {
		return nil, &OptionError{"MinPort"}
	}
	return f, nil
}

func (f *HostPortFormat) check() { madeCheck(f.made, "NewHostPortFormat") }

// RefuseIDN reports whether the format refuses a host that is a name with an internationalized
// label: false until given.
func (f *HostPortFormat) RefuseIDN() bool { f.check(); return f.refuseIDN }

// RefuseNoPort reports whether the format refuses a text with no port: false until given.
func (f *HostPortFormat) RefuseNoPort() bool { f.check(); return f.refuseNoPort }

// MinPort answers the least port the format reads, 0 where unset, and whether it was given.
func (f *HostPortFormat) MinPort() (int, bool) { f.check(); return f.min, f.minSet }

// MaxPort answers the greatest port the format reads, 65535 where unset, and whether it was given.
func (f *HostPortFormat) MaxPort() (int, bool) { f.check(); return f.max, f.maxSet }

// A HostPortReadRefusal makes the error that a refused read of a [HostPortFormat] returns, and the
// read returns it as it is. A method is called only where a read refuses: never by a TryParse or a
// Valid. Each is handed the very string the read was given, and the range read; a read of a []byte
// hands a new string of the array's octets up to the range's end, made for the call alone. Then the
// format that refused, and why. An error answered must not be nil: a nil one panics.
type HostPortReadRefusal interface {
	// Syntax is the error for text[from:to], which is no host and port under the format's options:
	// why, and where, as a byte index into text, counted from its start and not from from, or -1.
	// For [ReasonHost] and [ReasonHostTooLong], whose refusal holds the host's, hostReason is the
	// reason the host is refused for under the format's options, RefuseIDN among them, the reason
	// of the library's own refusal's cause; for every other reason it is "", which is no reason.
	Syntax(text string, from, to int, f *HostPortFormat, reason Reason, index int, hostReason Reason) error
	// Bound is the error for text[from:to], whose port MinPort or MaxPort refuses, with the bound
	// it broke.
	Bound(text string, from, to int, f *HostPortFormat, constraint Constraint, port, bound int) error
}

// A HostPortWriteRefusal makes the error that a refused write of a [HostPortFormat] returns, and
// the write returns it as it is, with the destination unchanged. A method is called only where a
// write refuses: never by a Writable. Each is handed text and never the value: the caller's own
// string, or the text the write would have appended, made for the call alone. An error answered
// must not be nil: a nil one panics.
type HostPortWriteRefusal interface {
	// Syntax is the error for text, which the format's read refuses for the reason at the byte
	// index into text: the caller's own string, the empty text of a HostPort of the zero Host, or,
	// of a value that RefuseIDN or RefuseNoPort refuses, the text the write would have appended,
	// with the index the read of that text gives: [ReasonHost] at the start of the name's first
	// internationalized label, or [ReasonMissingPort] at the text's length. hostReason is as
	// [HostPortReadRefusal]'s Syntax is handed: the host's reason for [ReasonHost] and
	// [ReasonHostTooLong], and "" for every other reason.
	Syntax(text string, f *HostPortFormat, reason Reason, index int, hostReason Reason) error
	// Bound is the error for a port that MinPort or MaxPort refuses.
	Bound(text string, f *HostPortFormat, constraint Constraint, port, bound int) error
	// Unwritable is the error for a port outside -1 to 65535, which a write by parts may be given.
	// It is handed nothing of the value.
	Unwritable(f *HostPortFormat, reason TextReason) error
}

// violation judges a port by the bounds, which admit no port.
func (f *HostPortFormat) violation(hasPort bool, port int) judged {
	switch {
	case hasPort && port < f.min:
		return judged{kind: kindBound, constraint: ConstraintMinPort, figure: int64(port)}
	case hasPort && port > f.max:
		return judged{kind: kindBound, constraint: ConstraintMaxPort, figure: int64(port)}
	}
	return judged{}
}

func (f *HostPortFormat) bound(c Constraint) int {
	if c == ConstraintMinPort {
		return f.min
	}
	return f.max
}

func judgeHostPort[T text](f *HostPortFormat, part T, build bool) (hostPortRead, judged) {
	f.check()
	r, fault := scanHostPort(part, build, f.refuseIDN, f.refuseNoPort)
	if fault.reason != "" {
		j := syntaxOf(fault.refusal)
		j.cause = fault.cause
		return hostPortRead{}, j
	}
	return r, f.violation(r.hp.hasPort, int(r.hp.port))
}

// hostPortError is the library's own refusal of a host and port.
func (f *HostPortFormat) hostPortError(j judged, from int) error {
	if j.kind == kindSyntax {
		return hostPortError(hostPortFault{refusal{j.reason, j.index}, j.cause}, from)
	}
	return &HostPortConstraintError{j.constraint, int64(f.bound(j.constraint))}
}

func refuseHostPortRead[T text](f *HostPortFormat, text T, from, to int, j judged) error {
	if f.read == nil {
		return f.hostPortError(j, from)
	}
	whole := handed(text, to)
	const name = "HostPortReadRefusal"
	if j.kind == kindBound {
		return answered(f.read.Bound(whole, from, to, f, j.constraint, int(j.figure), f.bound(j.constraint)),
			name, "Bound")
	}
	return answered(f.read.Syntax(whole, from, to, f, j.reason, j.at(from), j.cause.reason), name, "Syntax")
}

// valueOfHostPort is what the value functions make of a host and port read: of an address its
// bits, and of a name its text as read and whether it is an IDN, with the port, or -1 for none.
func valueOfHostPort[T text, V any](r hostPortRead, part T, name func(name string, idn bool, port int) V,
	ipv4 func(bits uint32, port int) V, ipv6 func(high, low uint64, port int) V) V {
	port := -1
	if r.hp.hasPort {
		port = int(r.hp.port)
	}
	switch a := r.hp.host.addr; {
	case a.Is4():
		return ipv4(ipv4Bits(a.As4()), port)
	case a.Is6():
		high, low := ipv6Halves(a.As16())
		return ipv6(high, low, port)
	}
	return name(stringOf(part[:r.hostTo]), r.idn, port)
}

// appendHostPort appends a host and port's text: the host's, an IPv6 address in brackets, then ":"
// and the port in its fewest digits where there is one.
func appendHostPort(dst []byte, h Host, port int) []byte {
	if h.addr.Is6() {
		dst = append(dst, '[')
		dst = h.addr.AppendTo(dst)
		dst = append(dst, ']')
	} else {
		dst = appendHost(dst, h)
	}
	if port >= 0 {
		dst = append(dst, ':')
		dst = strconv.AppendInt(dst, int64(port), 10)
	}
	return dst
}

// judgeValue judges a host and port to write: a port outside -1 to 65535 has no text, the zero
// Host is judged as the read judges the empty text, and the rest as the read judges the text it
// would write: RefuseIDN, then RefuseNoPort, then the bounds. Each refusal is at the index that
// read gives, and HOST's cause at its own: the host's text begins the written text, so the name's
// refusal is at the same index in both. None allocates.
func (f *HostPortFormat) judgeValue(h Host, port int) judged {
	f.check()
	switch {
	case port < -1 || port > 65535:
		return unwritable(TextReasonPort)
	case h.IsZero():
		_, j := judgeHostPort(f, "", false)
		return j
	case f.refuseIDN && h.name.hasIDN():
		_, _, _, r := scanName(h.name.unicode, false, true)
		j := syntaxOf(refusal{ReasonHost, r.index})
		j.cause = r
		return j
	case f.refuseNoPort && port < 0:
		var b [len("[ffff:ffff:ffff:ffff:ffff:ffff:255.255.255.255]")]byte
		return syntaxOf(refusal{ReasonMissingPort, hostTextLength(b[:0], h)})
	}
	return f.violation(port >= 0, port)
}

// hostTextLength is the length of the host's text as a host and port writes it, a name's Unicode
// form or an address's text, an IPv6 address in brackets: the text's length where it has no port.
// An address is written into buf, which is large enough for any, so that nothing is allocated.
func hostTextLength(buf []byte, h Host) int {
	if !h.addr.IsValid() {
		return len(h.name.unicode)
	}
	return len(appendHostPort(buf, h, -1))
}

func portOf(h HostPort) int {
	if h.hasPort {
		return int(h.port)
	}
	return -1
}

// Append appends the host and port as [HostPort.String] writes it, which the format's read reads
// back to an equal value, and answers the destination. It refuses what the options refuse, and a
// HostPort of the zero Host as the read refuses the empty text, ReasonHost at 0. Under RefuseIDN a
// host that is a name with an internationalized label is refused whatever spelling it was read
// from, and under RefuseNoPort a value with no port, each as the read refuses the text the write
// would make: ReasonHost at the start of the name's first internationalized label, its cause
// ReasonInternationalizedLabel there, and ReasonMissingPort at the text's length. The refusal is
// the format's HostPortWriteRefusal's, by default a [*HostPortSyntaxError] or a
// [*HostPortConstraintError], and beside it the destination is as it was given.
func (f *HostPortFormat) Append(dst []byte, h HostPort) ([]byte, error) {
	return f.appendParts(dst, h.host, portOf(h))
}

// AppendIPv4Bits appends the host of the IPv4 address of the 32 bits, the first octet in the
// highest, and the port, or none where port is -1, as [HostPortFormat.Append] does. A port outside
// -1 to 65535 is [TextReasonPort].
func (f *HostPortFormat) AppendIPv4Bits(dst []byte, bits uint32, port int) ([]byte, error) {
	return f.appendParts(dst, Host{addr: ipv4Of(bits)}, port)
}

// AppendIPv6Bits appends the host of the IPv6 address of the two halves of its 128 bits, the high
// first, in brackets, and the port, or none where port is -1, as [HostPortFormat.Append] does. A
// port outside -1 to 65535 is [TextReasonPort].
func (f *HostPortFormat) AppendIPv6Bits(dst []byte, high, low uint64, port int) ([]byte, error) {
	return f.appendParts(dst, Host{addr: ipv6Of(high, low)}, port)
}

func (f *HostPortFormat) appendParts(dst []byte, h Host, port int) ([]byte, error) {
	if j := f.judgeValue(h, port); !j.ok() {
		if j.kind == kindUnwritable {
			if f.write == nil {
				return dst, &TextError{j.text}
			}
			return dst, answered(f.write.Unwritable(f, j.text), "HostPortWriteRefusal", "Unwritable")
		}
		text := ""
		if !h.IsZero() {
			text = string(appendHostPort(nil, h, port))
		}
		return dst, f.refuseWrite(text, j)
	}
	return appendHostPort(dst, h, port), nil
}

// AppendString appends text as it is given, where [HostPortFormat.ParseString] reads it, and
// refuses it otherwise, as that read does, handing the refusal the caller's own string.
func (f *HostPortFormat) AppendString(dst []byte, text string) ([]byte, error) {
	if _, j := judgeHostPort(f, text, false); !j.ok() {
		return dst, f.refuseWrite(text, j)
	}
	return append(dst, text...), nil
}

// Writable reports whether [HostPortFormat.Append] writes the host and port. It allocates nothing
// and calls no refusal.
func (f *HostPortFormat) Writable(h HostPort) bool { return f.judgeValue(h.host, portOf(h)).ok() }

// WritableIPv4Bits reports whether [HostPortFormat.AppendIPv4Bits] writes the parts.
func (f *HostPortFormat) WritableIPv4Bits(bits uint32, port int) bool {
	return f.judgeValue(Host{addr: ipv4Of(bits)}, port).ok()
}

// WritableIPv6Bits reports whether [HostPortFormat.AppendIPv6Bits] writes the parts.
func (f *HostPortFormat) WritableIPv6Bits(high, low uint64, port int) bool {
	return f.judgeValue(Host{addr: ipv6Of(high, low)}, port).ok()
}

// WritableString reports whether [HostPortFormat.AppendString] writes text.
func (f *HostPortFormat) WritableString(text string) bool { return f.Valid(text) }

func (f *HostPortFormat) refuseWrite(text string, j judged) error {
	if f.write == nil {
		return f.hostPortError(j, 0)
	}
	const name = "HostPortWriteRefusal"
	if j.kind == kindBound {
		return answered(f.write.Bound(text, f, j.constraint, int(j.figure), f.bound(j.constraint)), name,
			"Bound")
	}
	return answered(f.write.Syntax(text, f, j.reason, j.index, j.cause.reason), name, "Syntax")
}
