package internet

import (
	"strings"
)

// HostNameOptions are the options of a [HostNameFormat]. The zero HostNameOptions are the
// standard's reading, which is [StandardHostName]. A refusal is nil only where the field is: a nil
// pointer of the caller's type in it is the caller's refusal, and is called, as Go calls a method
// of a nil pointer. A write never asks the ReadRefusal, nor a read the WriteRefusal.
type HostNameOptions struct {
	// RefuseIDN, where true, refuses a name with an internationalized label: one that begins
	// "xn--", in any case, or holds a character beyond ASCII, an octet of no UTF-8 among them. It
	// is refused as syntax, [ReasonInternationalizedLabel] at the label's start, after the label's
	// size and before IDNA's rules.
	RefuseIDN bool
	// ReadRefusal makes the error of a refused read, and is the library's own where nil.
	ReadRefusal HostNameReadRefusal
	// WriteRefusal makes the error of a refused write, and is the library's own where nil.
	WriteRefusal HostNameWriteRefusal
}

// A HostNameFormat reads and writes host names under its options. It is made by
// [NewHostNameFormat] and never changes. Its zero value reads nothing, and panics where it is used.
type HostNameFormat struct {
	_         [0]func()
	made      bool
	refuseIDN bool
	read      HostNameReadRefusal
	write     HostNameWriteRefusal
}

// StandardHostName is the format of no option.
var StandardHostName = must(NewHostNameFormat(HostNameOptions{}))

// NewHostNameFormat makes the format of the options. No option of a host name is refused, and the
// error is nil.
func NewHostNameFormat(o HostNameOptions) (*HostNameFormat, error) {
	return &HostNameFormat{made: true, refuseIDN: o.RefuseIDN, read: o.ReadRefusal, write: o.WriteRefusal},
		nil
}

func (f *HostNameFormat) check() { madeCheck(f.made, "NewHostNameFormat") }

// RefuseIDN reports whether the format refuses a name with an internationalized label: false until
// given.
func (f *HostNameFormat) RefuseIDN() bool { f.check(); return f.refuseIDN }

// A HostNameReadRefusal makes the error that a refused read of a [HostNameFormat] returns, and the
// read returns it as it is. A method is called only where a read refuses: never by a TryParse or a
// Valid. Each is handed the very string the read was given, and the range read; a read of a []byte
// hands a new string of the array's octets up to the range's end, made for the call alone. Then the
// format that refused, and why. An error answered must not be nil: a nil one panics.
type HostNameReadRefusal interface {
	// Syntax is the error for text[from:to], which is no host name under the format's options:
	// why, and where, as a byte index into text, counted from its start and not from from, or -1.
	Syntax(text string, from, to int, f *HostNameFormat, reason Reason, index int) error
}

// A HostNameWriteRefusal makes the error that a refused write of a [HostNameFormat] returns, and
// the write returns it as it is, with the destination unchanged. A method is called only where a
// write refuses: never by a Writable. Each is handed text and never the value: the caller's own
// string, or the text the write would have appended. An error answered must not be nil: a nil one
// panics.
type HostNameWriteRefusal interface {
	// Syntax is the error for text, which the format's read refuses for the reason at the byte
	// index into text: the caller's own string, the empty text of the zero HostName, or the
	// Unicode form of a name with an internationalized label that RefuseIDN refuses, for
	// [ReasonInternationalizedLabel] at the start of its first such label in that text.
	Syntax(text string, f *HostNameFormat, reason Reason, index int) error
}

// nameRead is what a read of a host name found: the name, where it was built, and whether a label
// is an A-label or a U-label.
type nameRead struct {
	n   HostName
	idn bool
}

func judgeHostName[T text](f *HostNameFormat, part T, build bool) (nameRead, judged) {
	f.check()
	a, u, idn, r := scanName(part, build, f.refuseIDN)
	if r.reason != "" {
		return nameRead{}, syntaxOf(r)
	}
	if !build {
		return nameRead{idn: idn}, judged{}
	}
	return nameRead{HostName{strings.Clone(a), strings.Clone(u)}, idn}, judged{}
}

func refuseHostNameRead[T text](f *HostNameFormat, text T, from, to int, j judged) error {
	if f.read == nil {
		return &HostSyntaxError{j.reason, j.at(from)}
	}
	return answered(f.read.Syntax(handed(text, to), from, to, f, j.reason, j.at(from)),
		"HostNameReadRefusal", "Syntax")
}

// hasIDN reports whether a label of the name's A-label form is an A-label. It allocates nothing.
func (n HostName) hasIDN() bool {
	return strings.HasPrefix(n.ascii, "xn--") || strings.Contains(n.ascii, ".xn--")
}

// judgeName judges a name to write: the zero HostName as the read judges the empty text, and a
// name as the read judges its Unicode form, the text the write makes, which RefuseIDN alone can
// refuse. The read stops at the first internationalized label, before IDNA's rules, so it
// allocates nothing.
func (f *HostNameFormat) judgeName(n HostName) judged {
	f.check()
	if n.IsZero() {
		_, j := judgeHostName(f, "", false)
		return j
	}
	if f.refuseIDN && n.hasIDN() {
		_, j := judgeHostName(f, n.unicode, false)
		return j
	}
	return judged{}
}

// Append appends the name's Unicode form, which the format's read reads back to an equal name, and
// answers the destination. It refuses a name with an internationalized label where RefuseIDN,
// whatever spelling it was read from, as the read refuses the Unicode form it would write:
// [ReasonInternationalizedLabel] at the start of the first such label in that text. It refuses the
// zero HostName as the read refuses the empty text, ReasonEmpty at 0. The refusal is the format's
// HostNameWriteRefusal's, by default a [*HostSyntaxError], and beside it the destination is as it
// was given.
func (f *HostNameFormat) Append(dst []byte, n HostName) ([]byte, error) {
	if j := f.judgeName(n); !j.ok() {
		return dst, f.refuseWrite(n.unicode, j)
	}
	return append(dst, n.unicode...), nil
}

// AppendString appends text as it is given, where [HostNameFormat.ParseString] reads it, and
// refuses it otherwise, as that read does, handing the refusal the caller's own string. A name's
// A-label form is written so.
func (f *HostNameFormat) AppendString(dst []byte, text string) ([]byte, error) {
	if _, j := judgeHostName(f, text, false); !j.ok() {
		return dst, f.refuseWrite(text, j)
	}
	return append(dst, text...), nil
}

// Writable reports whether [HostNameFormat.Append] writes the name. It allocates nothing and calls
// no refusal.
func (f *HostNameFormat) Writable(n HostName) bool { return f.judgeName(n).ok() }

// WritableString reports whether [HostNameFormat.AppendString] writes text.
func (f *HostNameFormat) WritableString(text string) bool { return f.Valid(text) }

func (f *HostNameFormat) refuseWrite(text string, j judged) error {
	if f.write == nil {
		return &HostSyntaxError{j.reason, j.index}
	}
	return answered(f.write.Syntax(text, f, j.reason, j.index), "HostNameWriteRefusal", "Syntax")
}

// HostOptions are the options of a [HostFormat]: its refusals alone, since a host has no option. A
// refusal is nil only where the field is: a nil pointer of the caller's type in it is the caller's
// refusal, and is called, as Go calls a method of a nil pointer. A write never asks the
// ReadRefusal, nor a read the WriteRefusal.
type HostOptions struct {
	// ReadRefusal makes the error of a refused read, and is the library's own where nil.
	ReadRefusal HostReadRefusal
	// WriteRefusal makes the error of a refused write, and is the library's own where nil.
	WriteRefusal HostWriteRefusal
}

// A HostFormat reads and writes hosts: a host name, an IPv4 address or an IPv6 address. It is
// made by [NewHostFormat] and never changes. Its zero value reads nothing, and panics where it is
// used.
type HostFormat struct {
	_     [0]func()
	made  bool
	read  HostReadRefusal
	write HostWriteRefusal
}

// StandardHost is the format of no option.
var StandardHost = must(NewHostFormat(HostOptions{}))

// NewHostFormat makes the format of the options. No option of a host is refused, and the error is
// nil.
func NewHostFormat(o HostOptions) (*HostFormat, error) {
	return &HostFormat{made: true, read: o.ReadRefusal, write: o.WriteRefusal}, nil
}

func (f *HostFormat) check() { madeCheck(f.made, "NewHostFormat") }

// A HostReadRefusal makes the error that a refused read of a [HostFormat] returns, as a
// [HostNameReadRefusal] does of a name.
type HostReadRefusal interface {
	// Syntax is the error for text[from:to], which is no host: why, and where, as a byte index
	// into text, counted from its start and not from from, or -1.
	Syntax(text string, from, to int, f *HostFormat, reason Reason, index int) error
}

// A HostWriteRefusal makes the error that a refused write of a [HostFormat] returns, as a
// [HostNameWriteRefusal] does of a name.
type HostWriteRefusal interface {
	// Syntax is the error for text, which the format's read refuses for the reason at the byte
	// index into text: the caller's own string, or the empty text of the zero Host.
	Syntax(text string, f *HostFormat, reason Reason, index int) error
}

// hostRead is what a read of a host found: the host, a name among it where it was built, and
// whether a name's label is an A-label or a U-label.
type hostRead struct {
	h   Host
	idn bool
}

func judgeHost[T text](f *HostFormat, part T, build bool) (hostRead, judged) {
	f.check()
	h, idn, r := scanHost(part, build, false)
	if r.reason != "" {
		return hostRead{}, syntaxOf(r)
	}
	return hostRead{h, idn}, judged{}
}

func refuseHostRead[T text](f *HostFormat, text T, from, to int, j judged) error {
	if f.read == nil {
		return &HostSyntaxError{j.reason, j.at(from)}
	}
	return answered(f.read.Syntax(handed(text, to), from, to, f, j.reason, j.at(from)), "HostReadRefusal",
		"Syntax")
}

// valueOfHost is what the value functions make of a host read: of an address its bits, and of a
// name its text as read and whether it is an IDN.
func valueOfHost[T text, V any](r hostRead, part T, name func(name string, idn bool) V,
	ipv4 func(bits uint32) V, ipv6 func(high, low uint64) V) V {
	switch a := r.h.addr; {
	case a.Is4():
		return ipv4(ipv4Bits(a.As4()))
	case a.Is6():
		return ipv6(ipv6Halves(a.As16()))
	}
	return name(stringOf(part), r.idn)
}

// appendHost appends a host's text: a name's Unicode form, an IPv4 address's dotted quad, or an
// IPv6 address in RFC 5952's text, never bracketed.
func appendHost(dst []byte, h Host) []byte {
	if h.addr.IsValid() {
		return h.addr.AppendTo(dst)
	}
	return append(dst, h.name.unicode...)
}

// Append appends the host as [Host.String] writes it: a name's Unicode form, an IPv4 address's
// dotted quad, or an IPv6 address in RFC 5952's text, never bracketed, which the format's read
// reads back to an equal host. It refuses the zero Host alone, as the read refuses the empty text,
// ReasonEmpty at 0. The refusal is the format's HostWriteRefusal's, by default a
// [*HostSyntaxError], and beside it the destination is as it was given.
func (f *HostFormat) Append(dst []byte, h Host) ([]byte, error) {
	f.check()
	if h.IsZero() {
		_, j := judgeHost(f, "", false)
		return dst, f.refuseWrite("", j)
	}
	return appendHost(dst, h), nil
}

// AppendIPv4Bits appends the IPv4 address of the 32 bits, the first octet in the highest, as its
// dotted quad. Every value is an address, and none is refused.
func (f *HostFormat) AppendIPv4Bits(dst []byte, bits uint32) ([]byte, error) {
	f.check()
	return ipv4Of(bits).AppendTo(dst), nil
}

// AppendIPv6Bits appends the IPv6 address of the two halves of its 128 bits, the high first, in
// RFC 5952's text, never bracketed. Every value is an address, and none is refused.
func (f *HostFormat) AppendIPv6Bits(dst []byte, high, low uint64) ([]byte, error) {
	f.check()
	return ipv6Of(high, low).AppendTo(dst), nil
}

// AppendString appends text as it is given, where [HostFormat.ParseString] reads it, and refuses it
// otherwise, as that read does, handing the refusal the caller's own string.
func (f *HostFormat) AppendString(dst []byte, text string) ([]byte, error) {
	if _, j := judgeHost(f, text, false); !j.ok() {
		return dst, f.refuseWrite(text, j)
	}
	return append(dst, text...), nil
}

// Writable reports whether [HostFormat.Append] writes the host: whether it is not the zero Host.
func (f *HostFormat) Writable(h Host) bool { f.check(); return !h.IsZero() }

// WritableIPv4Bits reports whether [HostFormat.AppendIPv4Bits] writes the bits, which it always
// does.
func (f *HostFormat) WritableIPv4Bits(bits uint32) bool { f.check(); return true }

// WritableIPv6Bits reports whether [HostFormat.AppendIPv6Bits] writes the halves, which it always
// does.
func (f *HostFormat) WritableIPv6Bits(high, low uint64) bool { f.check(); return true }

// WritableString reports whether [HostFormat.AppendString] writes text.
func (f *HostFormat) WritableString(text string) bool { return f.Valid(text) }

func (f *HostFormat) refuseWrite(text string, j judged) error {
	if f.write == nil {
		return &HostSyntaxError{j.reason, j.index}
	}
	return answered(f.write.Syntax(text, f, j.reason, j.index), "HostWriteRefusal", "Syntax")
}
