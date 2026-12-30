package internet

// The reads of every format, which are the same fifteen of each: a whole text, a range of one and
// a range of octets, by Parse, TryParse, ParseString, TryParseString and Valid, and a read to a
// second host type in the same forms where a format answers one. A template's format reads no
// octets, and has ten. The read by a value function is a
// function of the package, since a method takes no type parameter in the Go that go.mod admits.
// This file is written by a program, from one pattern for every format.

import (
	"net/netip"
)

// ---- the reads of an IPv4 address ----

func parseIPv4Address[T text](f *IPv4AddressFormat, text T, from, to int) (netip.Addr, error) {
	part := rangeOf(text, from, to)
	r, j := judgeIPv4Address(f, part, true)
	if !j.ok() {
		return netip.Addr{}, refuseIPv4AddressRead(f, text, from, to, j)
	}
	return netip.AddrFrom4(r), nil
}

func tryParseIPv4Address[T text](f *IPv4AddressFormat, text T, from, to int) (netip.Addr, bool) {
	part := rangeOf(text, from, to)
	r, j := judgeIPv4Address(f, part, true)
	if !j.ok() {
		return netip.Addr{}, false
	}
	return netip.AddrFrom4(r), true
}

func parseIPv4AddressString[T text](f *IPv4AddressFormat, text T, from, to int) (string, error) {
	part := rangeOf(text, from, to)
	if _, j := judgeIPv4Address(f, part, false); !j.ok() {
		return "", refuseIPv4AddressRead(f, text, from, to, j)
	}
	return stringOf(part), nil
}

func tryParseIPv4AddressString[T text](f *IPv4AddressFormat, text T, from, to int) (string, bool) {
	part := rangeOf(text, from, to)
	if _, j := judgeIPv4Address(f, part, false); !j.ok() {
		return "", false
	}
	return stringOf(part), true
}

func validIPv4Address[T text](f *IPv4AddressFormat, part T) bool {
	_, j := judgeIPv4Address(f, part, false)
	return j.ok()
}

// Parse reads text as RFC 3986's IPv4address, the dotted quad of four dec-octets with no leading
// zero, and holds the address to the format's options, Within before Excluding. A text that is no
// address is refused for the first fault from the left. The refusal is the format's
// IPv4AddressReadRefusal's, by default an [*AddressSyntaxError] or an [*AddressConstraintError],
// and the Addr beside it is the zero one. A text is read as the octets that it holds, whether or
// not they are UTF-8, and an index counts them.
func (f *IPv4AddressFormat) Parse(text string) (netip.Addr, error) {
	return parseIPv4Address(f, text, 0, len(text))
}

// ParseRange reads text[from:to] as [IPv4AddressFormat.Parse] reads a text. An index of a refusal
// counts from the start of text, and not from from. A range out of the text panics.
func (f *IPv4AddressFormat) ParseRange(text string, from, to int) (netip.Addr, error) {
	return parseIPv4Address(f, text, from, to)
}

// ParseBytes reads text[from:to] as [IPv4AddressFormat.Parse] reads a text. It judges the octets
// where they are, with no copy. An index counts octets from the start of text. A range past
// the array's length panics, whatever its capacity.
func (f *IPv4AddressFormat) ParseBytes(text []byte, from, to int) (netip.Addr, error) {
	return parseIPv4Address(f, text, from, to)
}

// TryParse reads text as [IPv4AddressFormat.Parse] does, and answers false where Parse refuses,
// with the zero Addr. It calls no refusal and makes no error.
func (f *IPv4AddressFormat) TryParse(text string) (netip.Addr, bool) {
	return tryParseIPv4Address(f, text, 0, len(text))
}

// TryParseRange reads text[from:to] as [IPv4AddressFormat.ParseRange] does, and answers false where
// it refuses.
func (f *IPv4AddressFormat) TryParseRange(text string, from, to int) (netip.Addr, bool) {
	return tryParseIPv4Address(f, text, from, to)
}

// TryParseBytes reads text[from:to] as [IPv4AddressFormat.ParseBytes] does, and answers false where
// it refuses.
func (f *IPv4AddressFormat) TryParseBytes(text []byte, from, to int) (netip.Addr, bool) {
	return tryParseIPv4Address(f, text, from, to)
}

// ParseString reads text as [IPv4AddressFormat.Parse] does, judged by every option alike, and
// answers the text as it was given, the same string.
func (f *IPv4AddressFormat) ParseString(text string) (string, error) {
	return parseIPv4AddressString(f, text, 0, len(text))
}

// ParseStringRange reads text[from:to] as [IPv4AddressFormat.ParseString] does, and answers that
// slice of the text.
func (f *IPv4AddressFormat) ParseStringRange(text string, from, to int) (string, error) {
	return parseIPv4AddressString(f, text, from, to)
}

// ParseStringBytes reads text[from:to] as [IPv4AddressFormat.ParseString] does, and answers its
// octets as a new string.
func (f *IPv4AddressFormat) ParseStringBytes(text []byte, from, to int) (string, error) {
	return parseIPv4AddressString(f, text, from, to)
}

// TryParseString reads text as [IPv4AddressFormat.ParseString] does, and answers false where it
// refuses.
func (f *IPv4AddressFormat) TryParseString(text string) (string, bool) {
	return tryParseIPv4AddressString(f, text, 0, len(text))
}

// TryParseStringRange reads text[from:to] as [IPv4AddressFormat.ParseStringRange] does, and answers
// false where it refuses.
func (f *IPv4AddressFormat) TryParseStringRange(text string, from, to int) (string, bool) {
	return tryParseIPv4AddressString(f, text, from, to)
}

// TryParseStringBytes reads text[from:to] as [IPv4AddressFormat.ParseStringBytes] does, and answers
// false where it refuses.
func (f *IPv4AddressFormat) TryParseStringBytes(text []byte, from, to int) (string, bool) {
	return tryParseIPv4AddressString(f, text, from, to)
}

// Valid reports whether [IPv4AddressFormat.Parse] reads text. It calls no refusal and makes no
// error, and allocates nothing.
func (f *IPv4AddressFormat) Valid(text string) bool { return validIPv4Address(f, text) }

// ValidRange reports whether [IPv4AddressFormat.ParseRange] reads text[from:to].
func (f *IPv4AddressFormat) ValidRange(text string, from, to int) bool {
	return validIPv4Address(f, rangeOf(text, from, to))
}

// ValidBytes reports whether [IPv4AddressFormat.ParseBytes] reads text[from:to].
func (f *IPv4AddressFormat) ValidBytes(text []byte, from, to int) bool {
	return validIPv4Address(f, rangeOf(text, from, to))
}

func parseIPv4AddressValue[T text, V any](f *IPv4AddressFormat, text T, from, to int,
	value func(bits uint32) V) (V, error) {
	if value == nil {
		panic("internet: a value function is nil")
	}
	part := rangeOf(text, from, to)
	r, j := judgeIPv4Address(f, part, false)
	if !j.ok() {
		var zero V
		return zero, refuseIPv4AddressRead(f, text, from, to, j)
	}
	return value(ipv4Bits(r)), nil
}

func tryParseIPv4AddressValue[T text, V any](f *IPv4AddressFormat, text T, from, to int,
	value func(bits uint32) V) (V, bool) {
	if value == nil {
		panic("internet: a value function is nil")
	}
	part := rangeOf(text, from, to)
	r, j := judgeIPv4Address(f, part, false)
	if !j.ok() {
		var zero V
		return zero, false
	}
	return value(ipv4Bits(r)), true
}

// ParseIPv4AddressValue reads text as [IPv4AddressFormat.Parse] does, and answers what the value
// function makes of what the read found, the address's 32 bits, the first octet in the highest, as
// [IPv4AddressFormat.AppendBits] takes them. A refusal is the format's, and the function is not
// called; a function answered is returned as it is. A nil function panics.
func ParseIPv4AddressValue[V any](f *IPv4AddressFormat, text string,
	value func(bits uint32) V) (V, error) {
	return parseIPv4AddressValue(f, text, 0, len(text), value)
}

// ParseIPv4AddressValueRange reads text[from:to] as [ParseIPv4AddressValue] reads a text, an index
// counted from the start of text.
func ParseIPv4AddressValueRange[V any](f *IPv4AddressFormat, text string, from, to int,
	value func(bits uint32) V) (V, error) {
	return parseIPv4AddressValue(f, text, from, to, value)
}

// ParseIPv4AddressValueBytes reads text[from:to] as [IPv4AddressFormat.ParseBytes] does, and
// answers as [ParseIPv4AddressValue] does.
func ParseIPv4AddressValueBytes[V any](f *IPv4AddressFormat, text []byte, from, to int,
	value func(bits uint32) V) (V, error) {
	return parseIPv4AddressValue(f, text, from, to, value)
}

// TryParseIPv4AddressValue reads text as [ParseIPv4AddressValue] does, and answers false where it
// refuses, without calling a refusal or the value function.
func TryParseIPv4AddressValue[V any](f *IPv4AddressFormat, text string,
	value func(bits uint32) V) (V, bool) {
	return tryParseIPv4AddressValue(f, text, 0, len(text), value)
}

// TryParseIPv4AddressValueRange reads text[from:to] as [ParseIPv4AddressValueRange] does, and
// answers false where it refuses.
func TryParseIPv4AddressValueRange[V any](f *IPv4AddressFormat, text string, from, to int,
	value func(bits uint32) V) (V, bool) {
	return tryParseIPv4AddressValue(f, text, from, to, value)
}

// TryParseIPv4AddressValueBytes reads text[from:to] as [ParseIPv4AddressValueBytes] does, and
// answers false where it refuses.
func TryParseIPv4AddressValueBytes[V any](f *IPv4AddressFormat, text []byte, from, to int,
	value func(bits uint32) V) (V, bool) {
	return tryParseIPv4AddressValue(f, text, from, to, value)
}

// ---- the reads of an IPv6 address ----

func parseIPv6Address[T text](f *IPv6AddressFormat, text T, from, to int) (netip.Addr, error) {
	part := rangeOf(text, from, to)
	r, j := judgeIPv6Address(f, part, true)
	if !j.ok() {
		return netip.Addr{}, refuseIPv6AddressRead(f, text, from, to, j)
	}
	return netip.AddrFrom16(r), nil
}

func tryParseIPv6Address[T text](f *IPv6AddressFormat, text T, from, to int) (netip.Addr, bool) {
	part := rangeOf(text, from, to)
	r, j := judgeIPv6Address(f, part, true)
	if !j.ok() {
		return netip.Addr{}, false
	}
	return netip.AddrFrom16(r), true
}

func parseIPv6AddressString[T text](f *IPv6AddressFormat, text T, from, to int) (string, error) {
	part := rangeOf(text, from, to)
	if _, j := judgeIPv6Address(f, part, false); !j.ok() {
		return "", refuseIPv6AddressRead(f, text, from, to, j)
	}
	return stringOf(part), nil
}

func tryParseIPv6AddressString[T text](f *IPv6AddressFormat, text T, from, to int) (string, bool) {
	part := rangeOf(text, from, to)
	if _, j := judgeIPv6Address(f, part, false); !j.ok() {
		return "", false
	}
	return stringOf(part), true
}

func validIPv6Address[T text](f *IPv6AddressFormat, part T) bool {
	_, j := judgeIPv6Address(f, part, false)
	return j.ok()
}

// Parse reads text in RFC 4291 section 2.2's text forms, with no zone, and holds the address to the
// format's options, Within before Excluding. A text that is no address is refused for the first
// fault from the left. An address with an IPv4 address in its last 32 bits under ::ffff:0:0/96 is
// an Addr for which Is4In6 holds. The refusal is the format's IPv6AddressReadRefusal's, by default
// an [*AddressSyntaxError] or an [*AddressConstraintError], and the Addr beside it is the zero one.
// A text is read as the octets that it holds, whether or not they are UTF-8, and an index counts
// them.
func (f *IPv6AddressFormat) Parse(text string) (netip.Addr, error) {
	return parseIPv6Address(f, text, 0, len(text))
}

// ParseRange reads text[from:to] as [IPv6AddressFormat.Parse] reads a text. An index of a refusal
// counts from the start of text, and not from from. A range out of the text panics.
func (f *IPv6AddressFormat) ParseRange(text string, from, to int) (netip.Addr, error) {
	return parseIPv6Address(f, text, from, to)
}

// ParseBytes reads text[from:to] as [IPv6AddressFormat.Parse] reads a text. It judges the octets
// where they are, with no copy. An index counts octets from the start of text. A range past
// the array's length panics, whatever its capacity.
func (f *IPv6AddressFormat) ParseBytes(text []byte, from, to int) (netip.Addr, error) {
	return parseIPv6Address(f, text, from, to)
}

// TryParse reads text as [IPv6AddressFormat.Parse] does, and answers false where Parse refuses,
// with the zero Addr. It calls no refusal and makes no error.
func (f *IPv6AddressFormat) TryParse(text string) (netip.Addr, bool) {
	return tryParseIPv6Address(f, text, 0, len(text))
}

// TryParseRange reads text[from:to] as [IPv6AddressFormat.ParseRange] does, and answers false where
// it refuses.
func (f *IPv6AddressFormat) TryParseRange(text string, from, to int) (netip.Addr, bool) {
	return tryParseIPv6Address(f, text, from, to)
}

// TryParseBytes reads text[from:to] as [IPv6AddressFormat.ParseBytes] does, and answers false where
// it refuses.
func (f *IPv6AddressFormat) TryParseBytes(text []byte, from, to int) (netip.Addr, bool) {
	return tryParseIPv6Address(f, text, from, to)
}

// ParseString reads text as [IPv6AddressFormat.Parse] does, judged by every option alike, and
// answers the text as it was given, the same string.
func (f *IPv6AddressFormat) ParseString(text string) (string, error) {
	return parseIPv6AddressString(f, text, 0, len(text))
}

// ParseStringRange reads text[from:to] as [IPv6AddressFormat.ParseString] does, and answers that
// slice of the text.
func (f *IPv6AddressFormat) ParseStringRange(text string, from, to int) (string, error) {
	return parseIPv6AddressString(f, text, from, to)
}

// ParseStringBytes reads text[from:to] as [IPv6AddressFormat.ParseString] does, and answers its
// octets as a new string.
func (f *IPv6AddressFormat) ParseStringBytes(text []byte, from, to int) (string, error) {
	return parseIPv6AddressString(f, text, from, to)
}

// TryParseString reads text as [IPv6AddressFormat.ParseString] does, and answers false where it
// refuses.
func (f *IPv6AddressFormat) TryParseString(text string) (string, bool) {
	return tryParseIPv6AddressString(f, text, 0, len(text))
}

// TryParseStringRange reads text[from:to] as [IPv6AddressFormat.ParseStringRange] does, and answers
// false where it refuses.
func (f *IPv6AddressFormat) TryParseStringRange(text string, from, to int) (string, bool) {
	return tryParseIPv6AddressString(f, text, from, to)
}

// TryParseStringBytes reads text[from:to] as [IPv6AddressFormat.ParseStringBytes] does, and answers
// false where it refuses.
func (f *IPv6AddressFormat) TryParseStringBytes(text []byte, from, to int) (string, bool) {
	return tryParseIPv6AddressString(f, text, from, to)
}

// Valid reports whether [IPv6AddressFormat.Parse] reads text. It calls no refusal and makes no
// error, and allocates nothing.
func (f *IPv6AddressFormat) Valid(text string) bool { return validIPv6Address(f, text) }

// ValidRange reports whether [IPv6AddressFormat.ParseRange] reads text[from:to].
func (f *IPv6AddressFormat) ValidRange(text string, from, to int) bool {
	return validIPv6Address(f, rangeOf(text, from, to))
}

// ValidBytes reports whether [IPv6AddressFormat.ParseBytes] reads text[from:to].
func (f *IPv6AddressFormat) ValidBytes(text []byte, from, to int) bool {
	return validIPv6Address(f, rangeOf(text, from, to))
}

func parseIPv6AddressValue[T text, V any](f *IPv6AddressFormat, text T, from, to int,
	value func(high, low uint64) V) (V, error) {
	if value == nil {
		panic("internet: a value function is nil")
	}
	part := rangeOf(text, from, to)
	r, j := judgeIPv6Address(f, part, false)
	if !j.ok() {
		var zero V
		return zero, refuseIPv6AddressRead(f, text, from, to, j)
	}
	return value(ipv6Halves(r)), nil
}

func tryParseIPv6AddressValue[T text, V any](f *IPv6AddressFormat, text T, from, to int,
	value func(high, low uint64) V) (V, bool) {
	if value == nil {
		panic("internet: a value function is nil")
	}
	part := rangeOf(text, from, to)
	r, j := judgeIPv6Address(f, part, false)
	if !j.ok() {
		var zero V
		return zero, false
	}
	return value(ipv6Halves(r)), true
}

// ParseIPv6AddressValue reads text as [IPv6AddressFormat.Parse] does, and answers what the value
// function makes of what the read found, the two halves of the address's 128 bits, the high first,
// as [IPv6AddressFormat.AppendBits] takes them. A refusal is the format's, and the function is not
// called; a function answered is returned as it is. A nil function panics.
func ParseIPv6AddressValue[V any](f *IPv6AddressFormat, text string,
	value func(high, low uint64) V) (V, error) {
	return parseIPv6AddressValue(f, text, 0, len(text), value)
}

// ParseIPv6AddressValueRange reads text[from:to] as [ParseIPv6AddressValue] reads a text, an index
// counted from the start of text.
func ParseIPv6AddressValueRange[V any](f *IPv6AddressFormat, text string, from, to int,
	value func(high, low uint64) V) (V, error) {
	return parseIPv6AddressValue(f, text, from, to, value)
}

// ParseIPv6AddressValueBytes reads text[from:to] as [IPv6AddressFormat.ParseBytes] does, and
// answers as [ParseIPv6AddressValue] does.
func ParseIPv6AddressValueBytes[V any](f *IPv6AddressFormat, text []byte, from, to int,
	value func(high, low uint64) V) (V, error) {
	return parseIPv6AddressValue(f, text, from, to, value)
}

// TryParseIPv6AddressValue reads text as [ParseIPv6AddressValue] does, and answers false where it
// refuses, without calling a refusal or the value function.
func TryParseIPv6AddressValue[V any](f *IPv6AddressFormat, text string,
	value func(high, low uint64) V) (V, bool) {
	return tryParseIPv6AddressValue(f, text, 0, len(text), value)
}

// TryParseIPv6AddressValueRange reads text[from:to] as [ParseIPv6AddressValueRange] does, and
// answers false where it refuses.
func TryParseIPv6AddressValueRange[V any](f *IPv6AddressFormat, text string, from, to int,
	value func(high, low uint64) V) (V, bool) {
	return tryParseIPv6AddressValue(f, text, from, to, value)
}

// TryParseIPv6AddressValueBytes reads text[from:to] as [ParseIPv6AddressValueBytes] does, and
// answers false where it refuses.
func TryParseIPv6AddressValueBytes[V any](f *IPv6AddressFormat, text []byte, from, to int,
	value func(high, low uint64) V) (V, bool) {
	return tryParseIPv6AddressValue(f, text, from, to, value)
}

// ---- the reads of an IPv4 network ----

func parseIPv4Network[T text](f *IPv4NetworkFormat, text T, from, to int) (netip.Prefix, error) {
	part := rangeOf(text, from, to)
	r, j := judgeIPv4Network(f, part, true)
	if !j.ok() {
		return netip.Prefix{}, refuseIPv4NetworkRead(f, text, from, to, j)
	}
	return r, nil
}

func tryParseIPv4Network[T text](f *IPv4NetworkFormat, text T, from, to int) (netip.Prefix, bool) {
	part := rangeOf(text, from, to)
	r, j := judgeIPv4Network(f, part, true)
	if !j.ok() {
		return netip.Prefix{}, false
	}
	return r, true
}

func parseIPv4NetworkString[T text](f *IPv4NetworkFormat, text T, from, to int) (string, error) {
	part := rangeOf(text, from, to)
	if _, j := judgeIPv4Network(f, part, false); !j.ok() {
		return "", refuseIPv4NetworkRead(f, text, from, to, j)
	}
	return stringOf(part), nil
}

func tryParseIPv4NetworkString[T text](f *IPv4NetworkFormat, text T, from, to int) (string, bool) {
	part := rangeOf(text, from, to)
	if _, j := judgeIPv4Network(f, part, false); !j.ok() {
		return "", false
	}
	return stringOf(part), true
}

func validIPv4Network[T text](f *IPv4NetworkFormat, part T) bool {
	_, j := judgeIPv4Network(f, part, false)
	return j.ok()
}

// Parse reads text as an IPv4 network, the dotted quad, "/" and a prefix length, and holds it to
// the rule that the bits past the prefix are zero, then to the format's options in the order of
// their fields. A text that is no network is refused for the first fault from the left. The refusal
// is the format's IPv4NetworkReadRefusal's, by default a [*NetworkSyntaxError] or a
// [*NetworkConstraintError] of ConstraintZeroHostBits or of the option, and the Prefix beside it is
// the zero one.
func (f *IPv4NetworkFormat) Parse(text string) (netip.Prefix, error) {
	return parseIPv4Network(f, text, 0, len(text))
}

// ParseRange reads text[from:to] as [IPv4NetworkFormat.Parse] reads a text. An index of a refusal
// counts from the start of text, and not from from. A range out of the text panics.
func (f *IPv4NetworkFormat) ParseRange(text string, from, to int) (netip.Prefix, error) {
	return parseIPv4Network(f, text, from, to)
}

// ParseBytes reads text[from:to] as [IPv4NetworkFormat.Parse] reads a text. It judges the octets
// where they are, with no copy. An index counts octets from the start of text. A range past
// the array's length panics, whatever its capacity.
func (f *IPv4NetworkFormat) ParseBytes(text []byte, from, to int) (netip.Prefix, error) {
	return parseIPv4Network(f, text, from, to)
}

// TryParse reads text as [IPv4NetworkFormat.Parse] does, and answers false where Parse refuses,
// with the zero Prefix. It calls no refusal and makes no error.
func (f *IPv4NetworkFormat) TryParse(text string) (netip.Prefix, bool) {
	return tryParseIPv4Network(f, text, 0, len(text))
}

// TryParseRange reads text[from:to] as [IPv4NetworkFormat.ParseRange] does, and answers false where
// it refuses.
func (f *IPv4NetworkFormat) TryParseRange(text string, from, to int) (netip.Prefix, bool) {
	return tryParseIPv4Network(f, text, from, to)
}

// TryParseBytes reads text[from:to] as [IPv4NetworkFormat.ParseBytes] does, and answers false where
// it refuses.
func (f *IPv4NetworkFormat) TryParseBytes(text []byte, from, to int) (netip.Prefix, bool) {
	return tryParseIPv4Network(f, text, from, to)
}

// ParseString reads text as [IPv4NetworkFormat.Parse] does, judged by every option alike, and
// answers the text as it was given, the same string.
func (f *IPv4NetworkFormat) ParseString(text string) (string, error) {
	return parseIPv4NetworkString(f, text, 0, len(text))
}

// ParseStringRange reads text[from:to] as [IPv4NetworkFormat.ParseString] does, and answers that
// slice of the text.
func (f *IPv4NetworkFormat) ParseStringRange(text string, from, to int) (string, error) {
	return parseIPv4NetworkString(f, text, from, to)
}

// ParseStringBytes reads text[from:to] as [IPv4NetworkFormat.ParseString] does, and answers its
// octets as a new string.
func (f *IPv4NetworkFormat) ParseStringBytes(text []byte, from, to int) (string, error) {
	return parseIPv4NetworkString(f, text, from, to)
}

// TryParseString reads text as [IPv4NetworkFormat.ParseString] does, and answers false where it
// refuses.
func (f *IPv4NetworkFormat) TryParseString(text string) (string, bool) {
	return tryParseIPv4NetworkString(f, text, 0, len(text))
}

// TryParseStringRange reads text[from:to] as [IPv4NetworkFormat.ParseStringRange] does, and answers
// false where it refuses.
func (f *IPv4NetworkFormat) TryParseStringRange(text string, from, to int) (string, bool) {
	return tryParseIPv4NetworkString(f, text, from, to)
}

// TryParseStringBytes reads text[from:to] as [IPv4NetworkFormat.ParseStringBytes] does, and answers
// false where it refuses.
func (f *IPv4NetworkFormat) TryParseStringBytes(text []byte, from, to int) (string, bool) {
	return tryParseIPv4NetworkString(f, text, from, to)
}

// Valid reports whether [IPv4NetworkFormat.Parse] reads text. It calls no refusal and makes no
// error, and allocates nothing.
func (f *IPv4NetworkFormat) Valid(text string) bool { return validIPv4Network(f, text) }

// ValidRange reports whether [IPv4NetworkFormat.ParseRange] reads text[from:to].
func (f *IPv4NetworkFormat) ValidRange(text string, from, to int) bool {
	return validIPv4Network(f, rangeOf(text, from, to))
}

// ValidBytes reports whether [IPv4NetworkFormat.ParseBytes] reads text[from:to].
func (f *IPv4NetworkFormat) ValidBytes(text []byte, from, to int) bool {
	return validIPv4Network(f, rangeOf(text, from, to))
}

func parseIPv4NetworkValue[T text, V any](f *IPv4NetworkFormat, text T, from, to int,
	value func(bits uint32, prefixLength int) V) (V, error) {
	if value == nil {
		panic("internet: a value function is nil")
	}
	part := rangeOf(text, from, to)
	r, j := judgeIPv4Network(f, part, false)
	if !j.ok() {
		var zero V
		return zero, refuseIPv4NetworkRead(f, text, from, to, j)
	}
	return value(ipv4Bits(r.Addr().As4()), r.Bits()), nil
}

func tryParseIPv4NetworkValue[T text, V any](f *IPv4NetworkFormat, text T, from, to int,
	value func(bits uint32, prefixLength int) V) (V, bool) {
	if value == nil {
		panic("internet: a value function is nil")
	}
	part := rangeOf(text, from, to)
	r, j := judgeIPv4Network(f, part, false)
	if !j.ok() {
		var zero V
		return zero, false
	}
	return value(ipv4Bits(r.Addr().As4()), r.Bits()), true
}

// ParseIPv4NetworkValue reads text as [IPv4NetworkFormat.Parse] does, and answers what the value
// function makes of what the read found, the address's 32 bits, the first octet in the highest, and
// the prefix length, as [IPv4NetworkFormat.AppendBits] takes them. A refusal is the format's, and
// the function is not called; a function answered is returned as it is. A nil function panics.
func ParseIPv4NetworkValue[V any](f *IPv4NetworkFormat, text string,
	value func(bits uint32, prefixLength int) V) (V, error) {
	return parseIPv4NetworkValue(f, text, 0, len(text), value)
}

// ParseIPv4NetworkValueRange reads text[from:to] as [ParseIPv4NetworkValue] reads a text, an index
// counted from the start of text.
func ParseIPv4NetworkValueRange[V any](f *IPv4NetworkFormat, text string, from, to int,
	value func(bits uint32, prefixLength int) V) (V, error) {
	return parseIPv4NetworkValue(f, text, from, to, value)
}

// ParseIPv4NetworkValueBytes reads text[from:to] as [IPv4NetworkFormat.ParseBytes] does, and
// answers as [ParseIPv4NetworkValue] does.
func ParseIPv4NetworkValueBytes[V any](f *IPv4NetworkFormat, text []byte, from, to int,
	value func(bits uint32, prefixLength int) V) (V, error) {
	return parseIPv4NetworkValue(f, text, from, to, value)
}

// TryParseIPv4NetworkValue reads text as [ParseIPv4NetworkValue] does, and answers false where it
// refuses, without calling a refusal or the value function.
func TryParseIPv4NetworkValue[V any](f *IPv4NetworkFormat, text string,
	value func(bits uint32, prefixLength int) V) (V, bool) {
	return tryParseIPv4NetworkValue(f, text, 0, len(text), value)
}

// TryParseIPv4NetworkValueRange reads text[from:to] as [ParseIPv4NetworkValueRange] does, and
// answers false where it refuses.
func TryParseIPv4NetworkValueRange[V any](f *IPv4NetworkFormat, text string, from, to int,
	value func(bits uint32, prefixLength int) V) (V, bool) {
	return tryParseIPv4NetworkValue(f, text, from, to, value)
}

// TryParseIPv4NetworkValueBytes reads text[from:to] as [ParseIPv4NetworkValueBytes] does, and
// answers false where it refuses.
func TryParseIPv4NetworkValueBytes[V any](f *IPv4NetworkFormat, text []byte, from, to int,
	value func(bits uint32, prefixLength int) V) (V, bool) {
	return tryParseIPv4NetworkValue(f, text, from, to, value)
}

// ---- the reads of an IPv6 network ----

func parseIPv6Network[T text](f *IPv6NetworkFormat, text T, from, to int) (netip.Prefix, error) {
	part := rangeOf(text, from, to)
	r, j := judgeIPv6Network(f, part, true)
	if !j.ok() {
		return netip.Prefix{}, refuseIPv6NetworkRead(f, text, from, to, j)
	}
	return r, nil
}

func tryParseIPv6Network[T text](f *IPv6NetworkFormat, text T, from, to int) (netip.Prefix, bool) {
	part := rangeOf(text, from, to)
	r, j := judgeIPv6Network(f, part, true)
	if !j.ok() {
		return netip.Prefix{}, false
	}
	return r, true
}

func parseIPv6NetworkString[T text](f *IPv6NetworkFormat, text T, from, to int) (string, error) {
	part := rangeOf(text, from, to)
	if _, j := judgeIPv6Network(f, part, false); !j.ok() {
		return "", refuseIPv6NetworkRead(f, text, from, to, j)
	}
	return stringOf(part), nil
}

func tryParseIPv6NetworkString[T text](f *IPv6NetworkFormat, text T, from, to int) (string, bool) {
	part := rangeOf(text, from, to)
	if _, j := judgeIPv6Network(f, part, false); !j.ok() {
		return "", false
	}
	return stringOf(part), true
}

func validIPv6Network[T text](f *IPv6NetworkFormat, part T) bool {
	_, j := judgeIPv6Network(f, part, false)
	return j.ok()
}

// Parse reads text as an IPv6 network, RFC 4291 section 2.3's address, "/" and a prefix length, and
// holds it to the rule that the bits past the prefix are zero, then to the format's options in the
// order of their fields. A text that is no network is refused for the first fault from the left.
// The refusal is the format's IPv6NetworkReadRefusal's, by default a [*NetworkSyntaxError] or a
// [*NetworkConstraintError] of ConstraintZeroHostBits or of the option, and the Prefix beside it
// is the zero one.
func (f *IPv6NetworkFormat) Parse(text string) (netip.Prefix, error) {
	return parseIPv6Network(f, text, 0, len(text))
}

// ParseRange reads text[from:to] as [IPv6NetworkFormat.Parse] reads a text. An index of a refusal
// counts from the start of text, and not from from. A range out of the text panics.
func (f *IPv6NetworkFormat) ParseRange(text string, from, to int) (netip.Prefix, error) {
	return parseIPv6Network(f, text, from, to)
}

// ParseBytes reads text[from:to] as [IPv6NetworkFormat.Parse] reads a text. It judges the octets
// where they are, with no copy. An index counts octets from the start of text. A range past
// the array's length panics, whatever its capacity.
func (f *IPv6NetworkFormat) ParseBytes(text []byte, from, to int) (netip.Prefix, error) {
	return parseIPv6Network(f, text, from, to)
}

// TryParse reads text as [IPv6NetworkFormat.Parse] does, and answers false where Parse refuses,
// with the zero Prefix. It calls no refusal and makes no error.
func (f *IPv6NetworkFormat) TryParse(text string) (netip.Prefix, bool) {
	return tryParseIPv6Network(f, text, 0, len(text))
}

// TryParseRange reads text[from:to] as [IPv6NetworkFormat.ParseRange] does, and answers false where
// it refuses.
func (f *IPv6NetworkFormat) TryParseRange(text string, from, to int) (netip.Prefix, bool) {
	return tryParseIPv6Network(f, text, from, to)
}

// TryParseBytes reads text[from:to] as [IPv6NetworkFormat.ParseBytes] does, and answers false where
// it refuses.
func (f *IPv6NetworkFormat) TryParseBytes(text []byte, from, to int) (netip.Prefix, bool) {
	return tryParseIPv6Network(f, text, from, to)
}

// ParseString reads text as [IPv6NetworkFormat.Parse] does, judged by every option alike, and
// answers the text as it was given, the same string.
func (f *IPv6NetworkFormat) ParseString(text string) (string, error) {
	return parseIPv6NetworkString(f, text, 0, len(text))
}

// ParseStringRange reads text[from:to] as [IPv6NetworkFormat.ParseString] does, and answers that
// slice of the text.
func (f *IPv6NetworkFormat) ParseStringRange(text string, from, to int) (string, error) {
	return parseIPv6NetworkString(f, text, from, to)
}

// ParseStringBytes reads text[from:to] as [IPv6NetworkFormat.ParseString] does, and answers its
// octets as a new string.
func (f *IPv6NetworkFormat) ParseStringBytes(text []byte, from, to int) (string, error) {
	return parseIPv6NetworkString(f, text, from, to)
}

// TryParseString reads text as [IPv6NetworkFormat.ParseString] does, and answers false where it
// refuses.
func (f *IPv6NetworkFormat) TryParseString(text string) (string, bool) {
	return tryParseIPv6NetworkString(f, text, 0, len(text))
}

// TryParseStringRange reads text[from:to] as [IPv6NetworkFormat.ParseStringRange] does, and answers
// false where it refuses.
func (f *IPv6NetworkFormat) TryParseStringRange(text string, from, to int) (string, bool) {
	return tryParseIPv6NetworkString(f, text, from, to)
}

// TryParseStringBytes reads text[from:to] as [IPv6NetworkFormat.ParseStringBytes] does, and answers
// false where it refuses.
func (f *IPv6NetworkFormat) TryParseStringBytes(text []byte, from, to int) (string, bool) {
	return tryParseIPv6NetworkString(f, text, from, to)
}

// Valid reports whether [IPv6NetworkFormat.Parse] reads text. It calls no refusal and makes no
// error, and allocates nothing.
func (f *IPv6NetworkFormat) Valid(text string) bool { return validIPv6Network(f, text) }

// ValidRange reports whether [IPv6NetworkFormat.ParseRange] reads text[from:to].
func (f *IPv6NetworkFormat) ValidRange(text string, from, to int) bool {
	return validIPv6Network(f, rangeOf(text, from, to))
}

// ValidBytes reports whether [IPv6NetworkFormat.ParseBytes] reads text[from:to].
func (f *IPv6NetworkFormat) ValidBytes(text []byte, from, to int) bool {
	return validIPv6Network(f, rangeOf(text, from, to))
}

func parseIPv6NetworkValue[T text, V any](f *IPv6NetworkFormat, text T, from, to int,
	value func(high, low uint64, prefixLength int) V) (V, error) {
	if value == nil {
		panic("internet: a value function is nil")
	}
	part := rangeOf(text, from, to)
	r, j := judgeIPv6Network(f, part, false)
	if !j.ok() {
		var zero V
		return zero, refuseIPv6NetworkRead(f, text, from, to, j)
	}
	return valueOfIPv6Network(r, value), nil
}

func tryParseIPv6NetworkValue[T text, V any](f *IPv6NetworkFormat, text T, from, to int,
	value func(high, low uint64, prefixLength int) V) (V, bool) {
	if value == nil {
		panic("internet: a value function is nil")
	}
	part := rangeOf(text, from, to)
	r, j := judgeIPv6Network(f, part, false)
	if !j.ok() {
		var zero V
		return zero, false
	}
	return valueOfIPv6Network(r, value), true
}

// ParseIPv6NetworkValue reads text as [IPv6NetworkFormat.Parse] does, and answers what the value
// function makes of what the read found, the two halves of the address's 128 bits, the high first,
// and the prefix length, as [IPv6NetworkFormat.AppendBits] takes them. A refusal is the format's,
// and the function is not called; a function answered is returned as it is. A nil function panics.
func ParseIPv6NetworkValue[V any](f *IPv6NetworkFormat, text string,
	value func(high, low uint64, prefixLength int) V) (V, error) {
	return parseIPv6NetworkValue(f, text, 0, len(text), value)
}

// ParseIPv6NetworkValueRange reads text[from:to] as [ParseIPv6NetworkValue] reads a text, an index
// counted from the start of text.
func ParseIPv6NetworkValueRange[V any](f *IPv6NetworkFormat, text string, from, to int,
	value func(high, low uint64, prefixLength int) V) (V, error) {
	return parseIPv6NetworkValue(f, text, from, to, value)
}

// ParseIPv6NetworkValueBytes reads text[from:to] as [IPv6NetworkFormat.ParseBytes] does, and
// answers as [ParseIPv6NetworkValue] does.
func ParseIPv6NetworkValueBytes[V any](f *IPv6NetworkFormat, text []byte, from, to int,
	value func(high, low uint64, prefixLength int) V) (V, error) {
	return parseIPv6NetworkValue(f, text, from, to, value)
}

// TryParseIPv6NetworkValue reads text as [ParseIPv6NetworkValue] does, and answers false where it
// refuses, without calling a refusal or the value function.
func TryParseIPv6NetworkValue[V any](f *IPv6NetworkFormat, text string,
	value func(high, low uint64, prefixLength int) V) (V, bool) {
	return tryParseIPv6NetworkValue(f, text, 0, len(text), value)
}

// TryParseIPv6NetworkValueRange reads text[from:to] as [ParseIPv6NetworkValueRange] does, and
// answers false where it refuses.
func TryParseIPv6NetworkValueRange[V any](f *IPv6NetworkFormat, text string, from, to int,
	value func(high, low uint64, prefixLength int) V) (V, bool) {
	return tryParseIPv6NetworkValue(f, text, from, to, value)
}

// TryParseIPv6NetworkValueBytes reads text[from:to] as [ParseIPv6NetworkValueBytes] does, and
// answers false where it refuses.
func TryParseIPv6NetworkValueBytes[V any](f *IPv6NetworkFormat, text []byte, from, to int,
	value func(high, low uint64, prefixLength int) V) (V, bool) {
	return tryParseIPv6NetworkValue(f, text, from, to, value)
}

// ---- the reads of an EUI ----

func parseEUI[T text](f *EUIFormat, text T, from, to int) ([]byte, error) {
	part := rangeOf(text, from, to)
	r, j := judgeEUI(f, part, true)
	if !j.ok() {
		return nil, refuseEUIRead(f, text, from, to, j)
	}
	return f.euiOctets(r), nil
}

func tryParseEUI[T text](f *EUIFormat, text T, from, to int) ([]byte, bool) {
	part := rangeOf(text, from, to)
	r, j := judgeEUI(f, part, true)
	if !j.ok() {
		return nil, false
	}
	return f.euiOctets(r), true
}

func parseEUIUint64[T text](f *EUIFormat, text T, from, to int) (uint64, error) {
	r, j := judgeEUI(f, rangeOf(text, from, to), false)
	if !j.ok() {
		return 0, refuseEUIRead(f, text, from, to, j)
	}
	return f.euiNumber(r), nil
}

func tryParseEUIUint64[T text](f *EUIFormat, text T, from, to int) (uint64, bool) {
	r, j := judgeEUI(f, rangeOf(text, from, to), false)
	if !j.ok() {
		return 0, false
	}
	return f.euiNumber(r), true
}

func parseEUIString[T text](f *EUIFormat, text T, from, to int) (string, error) {
	part := rangeOf(text, from, to)
	if _, j := judgeEUI(f, part, false); !j.ok() {
		return "", refuseEUIRead(f, text, from, to, j)
	}
	return stringOf(part), nil
}

func tryParseEUIString[T text](f *EUIFormat, text T, from, to int) (string, bool) {
	part := rangeOf(text, from, to)
	if _, j := judgeEUI(f, part, false); !j.ok() {
		return "", false
	}
	return stringOf(part), true
}

func validEUI[T text](f *EUIFormat, part T) bool {
	_, j := judgeEUI(f, part, false)
	return j.ok()
}

// Parse reads text as an EUI of the format's width, and answers its octets, a new slice of six or
// eight. A text that is not one is refused for the first fault from the left: a character that is
// no hexadecimal digit where one stands, a separator that is not the first one, or a length that is
// not the width's. The refusal is the format's EUIReadRefusal's, by default an [*EUISyntaxError],
// and the slice beside it is nil.
func (f *EUIFormat) Parse(text string) ([]byte, error) { return parseEUI(f, text, 0, len(text)) }

// ParseRange reads text[from:to] as [EUIFormat.Parse] reads a text. An index of a refusal counts
// from the start of text, and not from from. A range out of the text panics.
func (f *EUIFormat) ParseRange(text string, from, to int) ([]byte, error) {
	return parseEUI(f, text, from, to)
}

// ParseBytes reads text[from:to] as [EUIFormat.Parse] reads a text. It judges the octets where they
// are, with no copy. An index counts octets from the start of text. A range past the
// array's length panics, whatever its capacity.
func (f *EUIFormat) ParseBytes(text []byte, from, to int) ([]byte, error) {
	return parseEUI(f, text, from, to)
}

// TryParse reads text as [EUIFormat.Parse] does, and answers false where Parse refuses, with
// nil. It calls no refusal and makes no error.
func (f *EUIFormat) TryParse(text string) ([]byte, bool) { return tryParseEUI(f, text, 0, len(text)) }

// TryParseRange reads text[from:to] as [EUIFormat.ParseRange] does, and answers false where it
// refuses.
func (f *EUIFormat) TryParseRange(text string, from, to int) ([]byte, bool) {
	return tryParseEUI(f, text, from, to)
}

// TryParseBytes reads text[from:to] as [EUIFormat.ParseBytes] does, and answers false where it
// refuses.
func (f *EUIFormat) TryParseBytes(text []byte, from, to int) ([]byte, bool) {
	return tryParseEUI(f, text, from, to)
}

// ParseUint64 reads text as [EUIFormat.Parse] does, and answers the EUI as a number, its first
// octet in the highest place of the width, which allocates nothing.
func (f *EUIFormat) ParseUint64(text string) (uint64, error) {
	return parseEUIUint64(f, text, 0, len(text))
}

// ParseUint64Range reads text[from:to] as [EUIFormat.ParseUint64] reads a text, an index counted
// from the start of text.
func (f *EUIFormat) ParseUint64Range(text string, from, to int) (uint64, error) {
	return parseEUIUint64(f, text, from, to)
}

// ParseUint64Bytes reads text[from:to] as [EUIFormat.ParseBytes] does, and answers what
// [EUIFormat.ParseUint64] answers.
func (f *EUIFormat) ParseUint64Bytes(text []byte, from, to int) (uint64, error) {
	return parseEUIUint64(f, text, from, to)
}

// TryParseUint64 reads text as [EUIFormat.ParseUint64] does, and answers false where it refuses.
func (f *EUIFormat) TryParseUint64(text string) (uint64, bool) {
	return tryParseEUIUint64(f, text, 0, len(text))
}

// TryParseUint64Range reads text[from:to] as [EUIFormat.ParseUint64Range] does, and answers false
// where it refuses.
func (f *EUIFormat) TryParseUint64Range(text string, from, to int) (uint64, bool) {
	return tryParseEUIUint64(f, text, from, to)
}

// TryParseUint64Bytes reads text[from:to] as [EUIFormat.ParseUint64Bytes] does, and answers false
// where it refuses.
func (f *EUIFormat) TryParseUint64Bytes(text []byte, from, to int) (uint64, bool) {
	return tryParseEUIUint64(f, text, from, to)
}

// ParseString reads text as [EUIFormat.Parse] does, judged by every option alike, and answers the
// text as it was given, the same string.
func (f *EUIFormat) ParseString(text string) (string, error) {
	return parseEUIString(f, text, 0, len(text))
}

// ParseStringRange reads text[from:to] as [EUIFormat.ParseString] does, and answers that slice of
// the text.
func (f *EUIFormat) ParseStringRange(text string, from, to int) (string, error) {
	return parseEUIString(f, text, from, to)
}

// ParseStringBytes reads text[from:to] as [EUIFormat.ParseString] does, and answers its octets as a
// new string.
func (f *EUIFormat) ParseStringBytes(text []byte, from, to int) (string, error) {
	return parseEUIString(f, text, from, to)
}

// TryParseString reads text as [EUIFormat.ParseString] does, and answers false where it refuses.
func (f *EUIFormat) TryParseString(text string) (string, bool) {
	return tryParseEUIString(f, text, 0, len(text))
}

// TryParseStringRange reads text[from:to] as [EUIFormat.ParseStringRange] does, and answers false
// where it refuses.
func (f *EUIFormat) TryParseStringRange(text string, from, to int) (string, bool) {
	return tryParseEUIString(f, text, from, to)
}

// TryParseStringBytes reads text[from:to] as [EUIFormat.ParseStringBytes] does, and answers false
// where it refuses.
func (f *EUIFormat) TryParseStringBytes(text []byte, from, to int) (string, bool) {
	return tryParseEUIString(f, text, from, to)
}

// Valid reports whether [EUIFormat.Parse] reads text. It calls no refusal and makes no error, and
// allocates nothing.
func (f *EUIFormat) Valid(text string) bool { return validEUI(f, text) }

// ValidRange reports whether [EUIFormat.ParseRange] reads text[from:to].
func (f *EUIFormat) ValidRange(text string, from, to int) bool {
	return validEUI(f, rangeOf(text, from, to))
}

// ValidBytes reports whether [EUIFormat.ParseBytes] reads text[from:to].
func (f *EUIFormat) ValidBytes(text []byte, from, to int) bool {
	return validEUI(f, rangeOf(text, from, to))
}

func parseEUIValue[T text, V any](f *EUIFormat, text T, from, to int,
	value func(eui uint64) V) (V, error) {
	if value == nil {
		panic("internet: a value function is nil")
	}
	part := rangeOf(text, from, to)
	r, j := judgeEUI(f, part, false)
	if !j.ok() {
		var zero V
		return zero, refuseEUIRead(f, text, from, to, j)
	}
	return value(f.euiNumber(r)), nil
}

func tryParseEUIValue[T text, V any](f *EUIFormat, text T, from, to int,
	value func(eui uint64) V) (V, bool) {
	if value == nil {
		panic("internet: a value function is nil")
	}
	part := rangeOf(text, from, to)
	r, j := judgeEUI(f, part, false)
	if !j.ok() {
		var zero V
		return zero, false
	}
	return value(f.euiNumber(r)), true
}

// ParseEUIValue reads text as [EUIFormat.Parse] does, and answers what the value function makes of
// what the read found, the EUI as a number, its first octet in the highest place of the width, as
// [EUIFormat.AppendUint64] takes it. A refusal is the format's, and the function is not called; a
// function answered is returned as it is. A nil function panics.
func ParseEUIValue[V any](f *EUIFormat, text string, value func(eui uint64) V) (V, error) {
	return parseEUIValue(f, text, 0, len(text), value)
}

// ParseEUIValueRange reads text[from:to] as [ParseEUIValue] reads a text, an index counted from
// the start of text.
func ParseEUIValueRange[V any](f *EUIFormat, text string, from, to int,
	value func(eui uint64) V) (V, error) {
	return parseEUIValue(f, text, from, to, value)
}

// ParseEUIValueBytes reads text[from:to] as [EUIFormat.ParseBytes] does, and answers as
// [ParseEUIValue] does.
func ParseEUIValueBytes[V any](f *EUIFormat, text []byte, from, to int,
	value func(eui uint64) V) (V, error) {
	return parseEUIValue(f, text, from, to, value)
}

// TryParseEUIValue reads text as [ParseEUIValue] does, and answers false where it refuses,
// without calling a refusal or the value function.
func TryParseEUIValue[V any](f *EUIFormat, text string, value func(eui uint64) V) (V, bool) {
	return tryParseEUIValue(f, text, 0, len(text), value)
}

// TryParseEUIValueRange reads text[from:to] as [ParseEUIValueRange] does, and answers false where
// it refuses.
func TryParseEUIValueRange[V any](f *EUIFormat, text string, from, to int,
	value func(eui uint64) V) (V, bool) {
	return tryParseEUIValue(f, text, from, to, value)
}

// TryParseEUIValueBytes reads text[from:to] as [ParseEUIValueBytes] does, and answers false where
// it refuses.
func TryParseEUIValueBytes[V any](f *EUIFormat, text []byte, from, to int,
	value func(eui uint64) V) (V, bool) {
	return tryParseEUIValue(f, text, from, to, value)
}

// ---- the reads of a host name ----

func parseHostName[T text](f *HostNameFormat, text T, from, to int) (HostName, error) {
	part := rangeOf(text, from, to)
	r, j := judgeHostName(f, part, true)
	if !j.ok() {
		return HostName{}, refuseHostNameRead(f, text, from, to, j)
	}
	return r.n, nil
}

func tryParseHostName[T text](f *HostNameFormat, text T, from, to int) (HostName, bool) {
	part := rangeOf(text, from, to)
	r, j := judgeHostName(f, part, true)
	if !j.ok() {
		return HostName{}, false
	}
	return r.n, true
}

func parseHostNameString[T text](f *HostNameFormat, text T, from, to int) (string, error) {
	part := rangeOf(text, from, to)
	if _, j := judgeHostName(f, part, false); !j.ok() {
		return "", refuseHostNameRead(f, text, from, to, j)
	}
	return stringOf(part), nil
}

func tryParseHostNameString[T text](f *HostNameFormat, text T, from, to int) (string, bool) {
	part := rangeOf(text, from, to)
	if _, j := judgeHostName(f, part, false); !j.ok() {
		return "", false
	}
	return stringOf(part), true
}

func validHostName[T text](f *HostNameFormat, part T) bool {
	_, j := judgeHostName(f, part, false)
	return j.ok()
}

// Parse reads text as a host name by RFC 1123 section 2.1 and IDNA2008, under RefuseIDN where it is
// set. ASCII letters are folded to lower case first, and nothing else is mapped: UTS #46 is not
// applied. A label of ASCII is letters, digits and hyphens, an A-label where it begins "xn--"; a
// label beyond ASCII is a U-label of RFC 5892's code points. The name is judged by the Unicode of
// the Go that builds the program, and by ltr8-unicode-identifier's answers. The refusal is the
// format's HostNameReadRefusal's, by default a [*HostSyntaxError], and the HostName beside it is
// the zero one.
func (f *HostNameFormat) Parse(text string) (HostName, error) {
	return parseHostName(f, text, 0, len(text))
}

// ParseRange reads text[from:to] as [HostNameFormat.Parse] reads a text. An index of a refusal
// counts from the start of text, and not from from. A range out of the text panics.
func (f *HostNameFormat) ParseRange(text string, from, to int) (HostName, error) {
	return parseHostName(f, text, from, to)
}

// ParseBytes reads text[from:to] as [HostNameFormat.Parse] reads a text. A label beyond ASCII, or
// an A-label, is made a string to be judged. An index counts octets from the start of text. A range
// out of the array panics.
func (f *HostNameFormat) ParseBytes(text []byte, from, to int) (HostName, error) {
	return parseHostName(f, text, from, to)
}

// TryParse reads text as [HostNameFormat.Parse] does, and answers false where Parse refuses, with
// the zero HostName. It calls no refusal and makes no error.
func (f *HostNameFormat) TryParse(text string) (HostName, bool) {
	return tryParseHostName(f, text, 0, len(text))
}

// TryParseRange reads text[from:to] as [HostNameFormat.ParseRange] does, and answers false where it
// refuses.
func (f *HostNameFormat) TryParseRange(text string, from, to int) (HostName, bool) {
	return tryParseHostName(f, text, from, to)
}

// TryParseBytes reads text[from:to] as [HostNameFormat.ParseBytes] does, and answers false where it
// refuses.
func (f *HostNameFormat) TryParseBytes(text []byte, from, to int) (HostName, bool) {
	return tryParseHostName(f, text, from, to)
}

// ParseString reads text as [HostNameFormat.Parse] does, judged by every option alike, and answers
// the text as it was given, the same string.
func (f *HostNameFormat) ParseString(text string) (string, error) {
	return parseHostNameString(f, text, 0, len(text))
}

// ParseStringRange reads text[from:to] as [HostNameFormat.ParseString] does, and answers that slice
// of the text.
func (f *HostNameFormat) ParseStringRange(text string, from, to int) (string, error) {
	return parseHostNameString(f, text, from, to)
}

// ParseStringBytes reads text[from:to] as [HostNameFormat.ParseString] does, and answers its octets
// as a new string.
func (f *HostNameFormat) ParseStringBytes(text []byte, from, to int) (string, error) {
	return parseHostNameString(f, text, from, to)
}

// TryParseString reads text as [HostNameFormat.ParseString] does, and answers false where it
// refuses.
func (f *HostNameFormat) TryParseString(text string) (string, bool) {
	return tryParseHostNameString(f, text, 0, len(text))
}

// TryParseStringRange reads text[from:to] as [HostNameFormat.ParseStringRange] does, and answers
// false where it refuses.
func (f *HostNameFormat) TryParseStringRange(text string, from, to int) (string, bool) {
	return tryParseHostNameString(f, text, from, to)
}

// TryParseStringBytes reads text[from:to] as [HostNameFormat.ParseStringBytes] does, and answers
// false where it refuses.
func (f *HostNameFormat) TryParseStringBytes(text []byte, from, to int) (string, bool) {
	return tryParseHostNameString(f, text, from, to)
}

// Valid reports whether [HostNameFormat.Parse] reads text. It calls no refusal and makes no error,
// and allocates nothing for a name of ASCII in lower case with no A-label.
func (f *HostNameFormat) Valid(text string) bool { return validHostName(f, text) }

// ValidRange reports whether [HostNameFormat.ParseRange] reads text[from:to].
func (f *HostNameFormat) ValidRange(text string, from, to int) bool {
	return validHostName(f, rangeOf(text, from, to))
}

// ValidBytes reports whether [HostNameFormat.ParseBytes] reads text[from:to].
func (f *HostNameFormat) ValidBytes(text []byte, from, to int) bool {
	return validHostName(f, rangeOf(text, from, to))
}

func parseHostNameValue[T text, V any](f *HostNameFormat, text T, from, to int,
	value func(name string, idn bool) V) (V, error) {
	if value == nil {
		panic("internet: a value function is nil")
	}
	part := rangeOf(text, from, to)
	r, j := judgeHostName(f, part, false)
	if !j.ok() {
		var zero V
		return zero, refuseHostNameRead(f, text, from, to, j)
	}
	return value(stringOf(part), r.idn), nil
}

func tryParseHostNameValue[T text, V any](f *HostNameFormat, text T, from, to int,
	value func(name string, idn bool) V) (V, bool) {
	if value == nil {
		panic("internet: a value function is nil")
	}
	part := rangeOf(text, from, to)
	r, j := judgeHostName(f, part, false)
	if !j.ok() {
		var zero V
		return zero, false
	}
	return value(stringOf(part), r.idn), true
}

// ParseHostNameValue reads text as [HostNameFormat.Parse] does, and answers what the value function
// makes of what the read found, the name's text as it was read, and whether a label is an A-label
// or a U-label, without making the name's two forms. A refusal is the format's, and the function is
// not called; a function answered is returned as it is. A nil function panics.
func ParseHostNameValue[V any](f *HostNameFormat, text string,
	value func(name string, idn bool) V) (V, error) {
	return parseHostNameValue(f, text, 0, len(text), value)
}

// ParseHostNameValueRange reads text[from:to] as [ParseHostNameValue] reads a text, an index
// counted from the start of text.
func ParseHostNameValueRange[V any](f *HostNameFormat, text string, from, to int,
	value func(name string, idn bool) V) (V, error) {
	return parseHostNameValue(f, text, from, to, value)
}

// ParseHostNameValueBytes reads text[from:to] as [HostNameFormat.ParseBytes] does, and answers as
// [ParseHostNameValue] does.
func ParseHostNameValueBytes[V any](f *HostNameFormat, text []byte, from, to int,
	value func(name string, idn bool) V) (V, error) {
	return parseHostNameValue(f, text, from, to, value)
}

// TryParseHostNameValue reads text as [ParseHostNameValue] does, and answers false where it
// refuses, without calling a refusal or the value function.
func TryParseHostNameValue[V any](f *HostNameFormat, text string,
	value func(name string, idn bool) V) (V, bool) {
	return tryParseHostNameValue(f, text, 0, len(text), value)
}

// TryParseHostNameValueRange reads text[from:to] as [ParseHostNameValueRange] does, and answers
// false where it refuses.
func TryParseHostNameValueRange[V any](f *HostNameFormat, text string, from, to int,
	value func(name string, idn bool) V) (V, bool) {
	return tryParseHostNameValue(f, text, from, to, value)
}

// TryParseHostNameValueBytes reads text[from:to] as [ParseHostNameValueBytes] does, and answers
// false where it refuses.
func TryParseHostNameValueBytes[V any](f *HostNameFormat, text []byte, from, to int,
	value func(name string, idn bool) V) (V, bool) {
	return tryParseHostNameValue(f, text, from, to, value)
}

// ---- the reads of a host ----

func parseHost[T text](f *HostFormat, text T, from, to int) (Host, error) {
	part := rangeOf(text, from, to)
	r, j := judgeHost(f, part, true)
	if !j.ok() {
		return Host{}, refuseHostRead(f, text, from, to, j)
	}
	return r.h, nil
}

func tryParseHost[T text](f *HostFormat, text T, from, to int) (Host, bool) {
	part := rangeOf(text, from, to)
	r, j := judgeHost(f, part, true)
	if !j.ok() {
		return Host{}, false
	}
	return r.h, true
}

func parseHostString[T text](f *HostFormat, text T, from, to int) (string, error) {
	part := rangeOf(text, from, to)
	if _, j := judgeHost(f, part, false); !j.ok() {
		return "", refuseHostRead(f, text, from, to, j)
	}
	return stringOf(part), nil
}

func tryParseHostString[T text](f *HostFormat, text T, from, to int) (string, bool) {
	part := rangeOf(text, from, to)
	if _, j := judgeHost(f, part, false); !j.ok() {
		return "", false
	}
	return stringOf(part), true
}

func validHost[T text](f *HostFormat, part T) bool {
	_, j := judgeHost(f, part, false)
	return j.ok()
}

// Parse reads text as a host: a text that begins "[" or holds ":" is an IPv6 address, bracketed or
// bare; otherwise an IPv4 address; otherwise, where it is digits and dots, it is refused as no IPv4
// address; otherwise a host name, read as [StandardHostName] reads it. A zone identifier is
// refused. The refusal is the format's HostReadRefusal's, by default a [*HostSyntaxError], and the
// Host beside it is the zero one.
func (f *HostFormat) Parse(text string) (Host, error) { return parseHost(f, text, 0, len(text)) }

// ParseRange reads text[from:to] as [HostFormat.Parse] reads a text. An index of a refusal counts
// from the start of text, and not from from. A range out of the text panics.
func (f *HostFormat) ParseRange(text string, from, to int) (Host, error) {
	return parseHost(f, text, from, to)
}

// ParseBytes reads text[from:to] as [HostFormat.Parse] reads a text. A label beyond ASCII, or an
// A-label, is made a string to be judged. An index counts octets from the start of text. A range
// out of the array panics.
func (f *HostFormat) ParseBytes(text []byte, from, to int) (Host, error) {
	return parseHost(f, text, from, to)
}

// TryParse reads text as [HostFormat.Parse] does, and answers false where Parse refuses, with
// the zero Host. It calls no refusal and makes no error.
func (f *HostFormat) TryParse(text string) (Host, bool) { return tryParseHost(f, text, 0, len(text)) }

// TryParseRange reads text[from:to] as [HostFormat.ParseRange] does, and answers false where it
// refuses.
func (f *HostFormat) TryParseRange(text string, from, to int) (Host, bool) {
	return tryParseHost(f, text, from, to)
}

// TryParseBytes reads text[from:to] as [HostFormat.ParseBytes] does, and answers false where it
// refuses.
func (f *HostFormat) TryParseBytes(text []byte, from, to int) (Host, bool) {
	return tryParseHost(f, text, from, to)
}

// ParseString reads text as [HostFormat.Parse] does, judged by every option alike, and answers the
// text as it was given, the same string.
func (f *HostFormat) ParseString(text string) (string, error) {
	return parseHostString(f, text, 0, len(text))
}

// ParseStringRange reads text[from:to] as [HostFormat.ParseString] does, and answers that slice of
// the text.
func (f *HostFormat) ParseStringRange(text string, from, to int) (string, error) {
	return parseHostString(f, text, from, to)
}

// ParseStringBytes reads text[from:to] as [HostFormat.ParseString] does, and answers its octets as
// a new string.
func (f *HostFormat) ParseStringBytes(text []byte, from, to int) (string, error) {
	return parseHostString(f, text, from, to)
}

// TryParseString reads text as [HostFormat.ParseString] does, and answers false where it refuses.
func (f *HostFormat) TryParseString(text string) (string, bool) {
	return tryParseHostString(f, text, 0, len(text))
}

// TryParseStringRange reads text[from:to] as [HostFormat.ParseStringRange] does, and answers false
// where it refuses.
func (f *HostFormat) TryParseStringRange(text string, from, to int) (string, bool) {
	return tryParseHostString(f, text, from, to)
}

// TryParseStringBytes reads text[from:to] as [HostFormat.ParseStringBytes] does, and answers false
// where it refuses.
func (f *HostFormat) TryParseStringBytes(text []byte, from, to int) (string, bool) {
	return tryParseHostString(f, text, from, to)
}

// Valid reports whether [HostFormat.Parse] reads text. It calls no refusal and makes no error, and
// allocates nothing for an address, or a name of ASCII in lower case with no A-label.
func (f *HostFormat) Valid(text string) bool { return validHost(f, text) }

// ValidRange reports whether [HostFormat.ParseRange] reads text[from:to].
func (f *HostFormat) ValidRange(text string, from, to int) bool {
	return validHost(f, rangeOf(text, from, to))
}

// ValidBytes reports whether [HostFormat.ParseBytes] reads text[from:to].
func (f *HostFormat) ValidBytes(text []byte, from, to int) bool {
	return validHost(f, rangeOf(text, from, to))
}

func parseHostValue[T text, V any](f *HostFormat, text T, from, to int,
	name func(name string, idn bool) V, ipv4 func(bits uint32) V,
	ipv6 func(high, low uint64) V) (V, error) {
	if name == nil || ipv4 == nil || ipv6 == nil {
		panic("internet: a value function is nil")
	}
	part := rangeOf(text, from, to)
	r, j := judgeHost(f, part, false)
	if !j.ok() {
		var zero V
		return zero, refuseHostRead(f, text, from, to, j)
	}
	return valueOfHost(r, part, name, ipv4, ipv6), nil
}

func tryParseHostValue[T text, V any](f *HostFormat, text T, from, to int,
	name func(name string, idn bool) V, ipv4 func(bits uint32) V,
	ipv6 func(high, low uint64) V) (V, bool) {
	if name == nil || ipv4 == nil || ipv6 == nil {
		panic("internet: a value function is nil")
	}
	part := rangeOf(text, from, to)
	r, j := judgeHost(f, part, false)
	if !j.ok() {
		var zero V
		return zero, false
	}
	return valueOfHost(r, part, name, ipv4, ipv6), true
}

// ParseHostValue reads text as [HostFormat.Parse] does, and answers what the value function makes
// of what the read found, by the function of its kind: a name's text as it was read and whether it
// is an IDN, an IPv4 address's 32 bits, or an IPv6 address's two halves. A refusal is the format's,
// and the function is not called; a function answered is returned as it is. A nil function panics.
func ParseHostValue[V any](f *HostFormat, text string, name func(name string, idn bool) V,
	ipv4 func(bits uint32) V, ipv6 func(high, low uint64) V) (V, error) {
	return parseHostValue(f, text, 0, len(text), name, ipv4, ipv6)
}

// ParseHostValueRange reads text[from:to] as [ParseHostValue] reads a text, an index counted from
// the start of text.
func ParseHostValueRange[V any](f *HostFormat, text string, from, to int,
	name func(name string, idn bool) V, ipv4 func(bits uint32) V,
	ipv6 func(high, low uint64) V) (V, error) {
	return parseHostValue(f, text, from, to, name, ipv4, ipv6)
}

// ParseHostValueBytes reads text[from:to] as [HostFormat.ParseBytes] does, and answers as
// [ParseHostValue] does.
func ParseHostValueBytes[V any](f *HostFormat, text []byte, from, to int,
	name func(name string, idn bool) V, ipv4 func(bits uint32) V,
	ipv6 func(high, low uint64) V) (V, error) {
	return parseHostValue(f, text, from, to, name, ipv4, ipv6)
}

// TryParseHostValue reads text as [ParseHostValue] does, and answers false where it refuses,
// without calling a refusal or the value function.
func TryParseHostValue[V any](f *HostFormat, text string, name func(name string, idn bool) V,
	ipv4 func(bits uint32) V, ipv6 func(high, low uint64) V) (V, bool) {
	return tryParseHostValue(f, text, 0, len(text), name, ipv4, ipv6)
}

// TryParseHostValueRange reads text[from:to] as [ParseHostValueRange] does, and answers false where
// it refuses.
func TryParseHostValueRange[V any](f *HostFormat, text string, from, to int,
	name func(name string, idn bool) V, ipv4 func(bits uint32) V,
	ipv6 func(high, low uint64) V) (V, bool) {
	return tryParseHostValue(f, text, from, to, name, ipv4, ipv6)
}

// TryParseHostValueBytes reads text[from:to] as [ParseHostValueBytes] does, and answers false where
// it refuses.
func TryParseHostValueBytes[V any](f *HostFormat, text []byte, from, to int,
	name func(name string, idn bool) V, ipv4 func(bits uint32) V,
	ipv6 func(high, low uint64) V) (V, bool) {
	return tryParseHostValue(f, text, from, to, name, ipv4, ipv6)
}

// ---- the reads of a host and port ----

func parseHostPort[T text](f *HostPortFormat, text T, from, to int) (HostPort, error) {
	part := rangeOf(text, from, to)
	r, j := judgeHostPort(f, part, true)
	if !j.ok() {
		return HostPort{}, refuseHostPortRead(f, text, from, to, j)
	}
	return r.hp, nil
}

func tryParseHostPort[T text](f *HostPortFormat, text T, from, to int) (HostPort, bool) {
	part := rangeOf(text, from, to)
	r, j := judgeHostPort(f, part, true)
	if !j.ok() {
		return HostPort{}, false
	}
	return r.hp, true
}

func parseHostPortString[T text](f *HostPortFormat, text T, from, to int) (string, error) {
	part := rangeOf(text, from, to)
	if _, j := judgeHostPort(f, part, false); !j.ok() {
		return "", refuseHostPortRead(f, text, from, to, j)
	}
	return stringOf(part), nil
}

func tryParseHostPortString[T text](f *HostPortFormat, text T, from, to int) (string, bool) {
	part := rangeOf(text, from, to)
	if _, j := judgeHostPort(f, part, false); !j.ok() {
		return "", false
	}
	return stringOf(part), true
}

func validHostPort[T text](f *HostPortFormat, part T) bool {
	_, j := judgeHostPort(f, part, false)
	return j.ok()
}

// Parse reads text as a host and an optional port, and holds them to the options in the order of
// their fields. The delimiters are found first: a text that begins "[" has its host to the first
// "]", which only ":" or the end may follow; any other has its host to the first ":", and a second
// ":" is an IPv6 address written without brackets. The host is then read as [StandardHost] reads
// it, a name under RefuseIDN where it is set; then under RefuseNoPort a port's absence is refused;
// and the port is digits alone, 0 to 65535, with leading zeros read as the number. An empty port is
// no port. MinPort and MaxPort are judged last. The refusal is the format's HostPortReadRefusal's,
// by default a [*HostPortSyntaxError], which unwraps to the host's refusal, or a
// [*HostPortConstraintError], and the HostPort beside it is the zero one.
func (f *HostPortFormat) Parse(text string) (HostPort, error) {
	return parseHostPort(f, text, 0, len(text))
}

// ParseRange reads text[from:to] as [HostPortFormat.Parse] reads a text. An index of a refusal
// counts from the start of text, and not from from. A range out of the text panics.
func (f *HostPortFormat) ParseRange(text string, from, to int) (HostPort, error) {
	return parseHostPort(f, text, from, to)
}

// ParseBytes reads text[from:to] as [HostPortFormat.Parse] reads a text. A label beyond ASCII, or
// an A-label, is made a string to be judged. An index counts octets from the start of text. A range
// out of the array panics.
func (f *HostPortFormat) ParseBytes(text []byte, from, to int) (HostPort, error) {
	return parseHostPort(f, text, from, to)
}

// TryParse reads text as [HostPortFormat.Parse] does, and answers false where Parse refuses, with
// the zero HostPort. It calls no refusal and makes no error.
func (f *HostPortFormat) TryParse(text string) (HostPort, bool) {
	return tryParseHostPort(f, text, 0, len(text))
}

// TryParseRange reads text[from:to] as [HostPortFormat.ParseRange] does, and answers false where it
// refuses.
func (f *HostPortFormat) TryParseRange(text string, from, to int) (HostPort, bool) {
	return tryParseHostPort(f, text, from, to)
}

// TryParseBytes reads text[from:to] as [HostPortFormat.ParseBytes] does, and answers false where it
// refuses.
func (f *HostPortFormat) TryParseBytes(text []byte, from, to int) (HostPort, bool) {
	return tryParseHostPort(f, text, from, to)
}

// ParseString reads text as [HostPortFormat.Parse] does, judged by every option alike, and answers
// the text as it was given, the same string.
func (f *HostPortFormat) ParseString(text string) (string, error) {
	return parseHostPortString(f, text, 0, len(text))
}

// ParseStringRange reads text[from:to] as [HostPortFormat.ParseString] does, and answers that slice
// of the text.
func (f *HostPortFormat) ParseStringRange(text string, from, to int) (string, error) {
	return parseHostPortString(f, text, from, to)
}

// ParseStringBytes reads text[from:to] as [HostPortFormat.ParseString] does, and answers its octets
// as a new string.
func (f *HostPortFormat) ParseStringBytes(text []byte, from, to int) (string, error) {
	return parseHostPortString(f, text, from, to)
}

// TryParseString reads text as [HostPortFormat.ParseString] does, and answers false where it
// refuses.
func (f *HostPortFormat) TryParseString(text string) (string, bool) {
	return tryParseHostPortString(f, text, 0, len(text))
}

// TryParseStringRange reads text[from:to] as [HostPortFormat.ParseStringRange] does, and answers
// false where it refuses.
func (f *HostPortFormat) TryParseStringRange(text string, from, to int) (string, bool) {
	return tryParseHostPortString(f, text, from, to)
}

// TryParseStringBytes reads text[from:to] as [HostPortFormat.ParseStringBytes] does, and answers
// false where it refuses.
func (f *HostPortFormat) TryParseStringBytes(text []byte, from, to int) (string, bool) {
	return tryParseHostPortString(f, text, from, to)
}

// Valid reports whether [HostPortFormat.Parse] reads text. It calls no refusal and makes no error,
// and allocates nothing for an address, or a name of ASCII in lower case with no A-label.
func (f *HostPortFormat) Valid(text string) bool { return validHostPort(f, text) }

// ValidRange reports whether [HostPortFormat.ParseRange] reads text[from:to].
func (f *HostPortFormat) ValidRange(text string, from, to int) bool {
	return validHostPort(f, rangeOf(text, from, to))
}

// ValidBytes reports whether [HostPortFormat.ParseBytes] reads text[from:to].
func (f *HostPortFormat) ValidBytes(text []byte, from, to int) bool {
	return validHostPort(f, rangeOf(text, from, to))
}

func parseHostPortValue[T text, V any](f *HostPortFormat, text T, from, to int,
	name func(name string, idn bool, port int) V, ipv4 func(bits uint32, port int) V,
	ipv6 func(high, low uint64, port int) V) (V, error) {
	if name == nil || ipv4 == nil || ipv6 == nil {
		panic("internet: a value function is nil")
	}
	part := rangeOf(text, from, to)
	r, j := judgeHostPort(f, part, false)
	if !j.ok() {
		var zero V
		return zero, refuseHostPortRead(f, text, from, to, j)
	}
	return valueOfHostPort(r, part, name, ipv4, ipv6), nil
}

func tryParseHostPortValue[T text, V any](f *HostPortFormat, text T, from, to int,
	name func(name string, idn bool, port int) V, ipv4 func(bits uint32, port int) V,
	ipv6 func(high, low uint64, port int) V) (V, bool) {
	if name == nil || ipv4 == nil || ipv6 == nil {
		panic("internet: a value function is nil")
	}
	part := rangeOf(text, from, to)
	r, j := judgeHostPort(f, part, false)
	if !j.ok() {
		var zero V
		return zero, false
	}
	return valueOfHostPort(r, part, name, ipv4, ipv6), true
}

// ParseHostPortValue reads text as [HostPortFormat.Parse] does, and answers what the value function
// makes of what the read found, by the function of its host's kind, as [ParseHostValue] hands them,
// with the port, or -1 for none, as [HostPortFormat.AppendIPv4Bits] takes it. A refusal is the
// format's, and the function is not called; a function answered is returned as it is. A nil
// function panics.
func ParseHostPortValue[V any](f *HostPortFormat, text string,
	name func(name string, idn bool, port int) V, ipv4 func(bits uint32, port int) V,
	ipv6 func(high, low uint64, port int) V) (V, error) {
	return parseHostPortValue(f, text, 0, len(text), name, ipv4, ipv6)
}

// ParseHostPortValueRange reads text[from:to] as [ParseHostPortValue] reads a text, an index
// counted from the start of text.
func ParseHostPortValueRange[V any](f *HostPortFormat, text string, from, to int,
	name func(name string, idn bool, port int) V, ipv4 func(bits uint32, port int) V,
	ipv6 func(high, low uint64, port int) V) (V, error) {
	return parseHostPortValue(f, text, from, to, name, ipv4, ipv6)
}

// ParseHostPortValueBytes reads text[from:to] as [HostPortFormat.ParseBytes] does, and answers as
// [ParseHostPortValue] does.
func ParseHostPortValueBytes[V any](f *HostPortFormat, text []byte, from, to int,
	name func(name string, idn bool, port int) V, ipv4 func(bits uint32, port int) V,
	ipv6 func(high, low uint64, port int) V) (V, error) {
	return parseHostPortValue(f, text, from, to, name, ipv4, ipv6)
}

// TryParseHostPortValue reads text as [ParseHostPortValue] does, and answers false where it
// refuses, without calling a refusal or the value function.
func TryParseHostPortValue[V any](f *HostPortFormat, text string,
	name func(name string, idn bool, port int) V, ipv4 func(bits uint32, port int) V,
	ipv6 func(high, low uint64, port int) V) (V, bool) {
	return tryParseHostPortValue(f, text, 0, len(text), name, ipv4, ipv6)
}

// TryParseHostPortValueRange reads text[from:to] as [ParseHostPortValueRange] does, and answers
// false where it refuses.
func TryParseHostPortValueRange[V any](f *HostPortFormat, text string, from, to int,
	name func(name string, idn bool, port int) V, ipv4 func(bits uint32, port int) V,
	ipv6 func(high, low uint64, port int) V) (V, bool) {
	return tryParseHostPortValue(f, text, from, to, name, ipv4, ipv6)
}

// TryParseHostPortValueBytes reads text[from:to] as [ParseHostPortValueBytes] does, and answers
// false where it refuses.
func TryParseHostPortValueBytes[V any](f *HostPortFormat, text []byte, from, to int,
	name func(name string, idn bool, port int) V, ipv4 func(bits uint32, port int) V,
	ipv6 func(high, low uint64, port int) V) (V, bool) {
	return tryParseHostPortValue(f, text, from, to, name, ipv4, ipv6)
}

// ---- the reads of a mailbox ----

func parseMailbox[T text](f *MailboxFormat, text T, from, to int) (Mailbox, error) {
	part := rangeOf(text, from, to)
	r, j := judgeMailbox(f, part, true)
	if !j.ok() {
		return Mailbox{}, refuseMailboxRead(f, text, from, to, j)
	}
	return Mailbox{ownString(part), r}, nil
}

func tryParseMailbox[T text](f *MailboxFormat, text T, from, to int) (Mailbox, bool) {
	part := rangeOf(text, from, to)
	r, j := judgeMailbox(f, part, true)
	if !j.ok() {
		return Mailbox{}, false
	}
	return Mailbox{ownString(part), r}, true
}

func parseMailboxString[T text](f *MailboxFormat, text T, from, to int) (string, error) {
	part := rangeOf(text, from, to)
	if _, j := judgeMailbox(f, part, false); !j.ok() {
		return "", refuseMailboxRead(f, text, from, to, j)
	}
	return stringOf(part), nil
}

func tryParseMailboxString[T text](f *MailboxFormat, text T, from, to int) (string, bool) {
	part := rangeOf(text, from, to)
	if _, j := judgeMailbox(f, part, false); !j.ok() {
		return "", false
	}
	return stringOf(part), true
}

func validMailbox[T text](f *MailboxFormat, part T) bool {
	_, j := judgeMailbox(f, part, false)
	return j.ok()
}

// Parse reads text as a mailbox: by default RFC 5321's, a local part of dot-atom-text of at most 64
// octets and a domain that is a host name of ASCII. AllowDotAtomDomain reads the domain as
// dot-atom-text too, and judges the length first, before a character is read;
// AllowInternationalized admits UTF-8 beyond ASCII on both sides. The refusal is the format's
// MailboxReadRefusal's, by default a [*MailboxSyntaxError] or a [*MailboxConstraintError], and
// the Mailbox beside it is the zero one.
func (f *MailboxFormat) Parse(text string) (Mailbox, error) {
	return parseMailbox(f, text, 0, len(text))
}

// ParseRange reads text[from:to] as [MailboxFormat.Parse] reads a text. An index of a refusal
// counts from the start of text, and not from from. A range out of the text panics.
func (f *MailboxFormat) ParseRange(text string, from, to int) (Mailbox, error) {
	return parseMailbox(f, text, from, to)
}

// ParseBytes reads text[from:to] as [MailboxFormat.Parse] reads a text. It judges the octets where
// they are, and copies them for the Mailbox alone. An index counts octets from the start of text. A
// range out of the array panics.
func (f *MailboxFormat) ParseBytes(text []byte, from, to int) (Mailbox, error) {
	return parseMailbox(f, text, from, to)
}

// TryParse reads text as [MailboxFormat.Parse] does, and answers false where Parse refuses, with
// the zero Mailbox. It calls no refusal and makes no error.
func (f *MailboxFormat) TryParse(text string) (Mailbox, bool) {
	return tryParseMailbox(f, text, 0, len(text))
}

// TryParseRange reads text[from:to] as [MailboxFormat.ParseRange] does, and answers false where it
// refuses.
func (f *MailboxFormat) TryParseRange(text string, from, to int) (Mailbox, bool) {
	return tryParseMailbox(f, text, from, to)
}

// TryParseBytes reads text[from:to] as [MailboxFormat.ParseBytes] does, and answers false where it
// refuses.
func (f *MailboxFormat) TryParseBytes(text []byte, from, to int) (Mailbox, bool) {
	return tryParseMailbox(f, text, from, to)
}

// ParseString reads text as [MailboxFormat.Parse] does, judged by every option alike, and answers
// the text as it was given, the same string.
func (f *MailboxFormat) ParseString(text string) (string, error) {
	return parseMailboxString(f, text, 0, len(text))
}

// ParseStringRange reads text[from:to] as [MailboxFormat.ParseString] does, and answers that slice
// of the text.
func (f *MailboxFormat) ParseStringRange(text string, from, to int) (string, error) {
	return parseMailboxString(f, text, from, to)
}

// ParseStringBytes reads text[from:to] as [MailboxFormat.ParseString] does, and answers its octets
// as a new string.
func (f *MailboxFormat) ParseStringBytes(text []byte, from, to int) (string, error) {
	return parseMailboxString(f, text, from, to)
}

// TryParseString reads text as [MailboxFormat.ParseString] does, and answers false where it
// refuses.
func (f *MailboxFormat) TryParseString(text string) (string, bool) {
	return tryParseMailboxString(f, text, 0, len(text))
}

// TryParseStringRange reads text[from:to] as [MailboxFormat.ParseStringRange] does, and answers
// false where it refuses.
func (f *MailboxFormat) TryParseStringRange(text string, from, to int) (string, bool) {
	return tryParseMailboxString(f, text, from, to)
}

// TryParseStringBytes reads text[from:to] as [MailboxFormat.ParseStringBytes] does, and answers
// false where it refuses.
func (f *MailboxFormat) TryParseStringBytes(text []byte, from, to int) (string, bool) {
	return tryParseMailboxString(f, text, from, to)
}

// Valid reports whether [MailboxFormat.Parse] reads text. It calls no refusal and makes no error,
// and allocates nothing for a mailbox of ASCII.
func (f *MailboxFormat) Valid(text string) bool { return validMailbox(f, text) }

// ValidRange reports whether [MailboxFormat.ParseRange] reads text[from:to].
func (f *MailboxFormat) ValidRange(text string, from, to int) bool {
	return validMailbox(f, rangeOf(text, from, to))
}

// ValidBytes reports whether [MailboxFormat.ParseBytes] reads text[from:to].
func (f *MailboxFormat) ValidBytes(text []byte, from, to int) bool {
	return validMailbox(f, rangeOf(text, from, to))
}

func parseMailboxValue[T text, V any](f *MailboxFormat, text T, from, to int,
	value func(mailbox string, at int) V) (V, error) {
	if value == nil {
		panic("internet: a value function is nil")
	}
	part := rangeOf(text, from, to)
	r, j := judgeMailbox(f, part, false)
	if !j.ok() {
		var zero V
		return zero, refuseMailboxRead(f, text, from, to, j)
	}
	return value(stringOf(part), r), nil
}

func tryParseMailboxValue[T text, V any](f *MailboxFormat, text T, from, to int,
	value func(mailbox string, at int) V) (V, bool) {
	if value == nil {
		panic("internet: a value function is nil")
	}
	part := rangeOf(text, from, to)
	r, j := judgeMailbox(f, part, false)
	if !j.ok() {
		var zero V
		return zero, false
	}
	return value(stringOf(part), r), true
}

// ParseMailboxValue reads text as [MailboxFormat.Parse] does, and answers what the value function
// makes of what the read found, the mailbox's text as it was read, and the index in it of the "@"
// between its local part and its domain. A refusal is the format's, and the function is not called;
// a function answered is returned as it is. A nil function panics.
func ParseMailboxValue[V any](f *MailboxFormat, text string,
	value func(mailbox string, at int) V) (V, error) {
	return parseMailboxValue(f, text, 0, len(text), value)
}

// ParseMailboxValueRange reads text[from:to] as [ParseMailboxValue] reads a text, an index counted
// from the start of text.
func ParseMailboxValueRange[V any](f *MailboxFormat, text string, from, to int,
	value func(mailbox string, at int) V) (V, error) {
	return parseMailboxValue(f, text, from, to, value)
}

// ParseMailboxValueBytes reads text[from:to] as [MailboxFormat.ParseBytes] does, and answers as
// [ParseMailboxValue] does.
func ParseMailboxValueBytes[V any](f *MailboxFormat, text []byte, from, to int,
	value func(mailbox string, at int) V) (V, error) {
	return parseMailboxValue(f, text, from, to, value)
}

// TryParseMailboxValue reads text as [ParseMailboxValue] does, and answers false where it refuses,
// without calling a refusal or the value function.
func TryParseMailboxValue[V any](f *MailboxFormat, text string,
	value func(mailbox string, at int) V) (V, bool) {
	return tryParseMailboxValue(f, text, 0, len(text), value)
}

// TryParseMailboxValueRange reads text[from:to] as [ParseMailboxValueRange] does, and answers false
// where it refuses.
func TryParseMailboxValueRange[V any](f *MailboxFormat, text string, from, to int,
	value func(mailbox string, at int) V) (V, bool) {
	return tryParseMailboxValue(f, text, from, to, value)
}

// TryParseMailboxValueBytes reads text[from:to] as [ParseMailboxValueBytes] does, and answers false
// where it refuses.
func TryParseMailboxValueBytes[V any](f *MailboxFormat, text []byte, from, to int,
	value func(mailbox string, at int) V) (V, bool) {
	return tryParseMailboxValue(f, text, from, to, value)
}

// ---- the reads of a reference ----

func parseIRI[T text](f *IRIFormat, text T, from, to int) (IRI, error) {
	part := rangeOf(text, from, to)
	r, j := judgeIRI(f, part, true)
	if !j.ok() {
		return IRI{}, refuseIRIRead(f, text, from, to, j)
	}
	return makeIRI(ownString(part), r), nil
}

func tryParseIRI[T text](f *IRIFormat, text T, from, to int) (IRI, bool) {
	part := rangeOf(text, from, to)
	r, j := judgeIRI(f, part, true)
	if !j.ok() {
		return IRI{}, false
	}
	return makeIRI(ownString(part), r), true
}

func parseIRIString[T text](f *IRIFormat, text T, from, to int) (string, error) {
	part := rangeOf(text, from, to)
	if _, j := judgeIRI(f, part, false); !j.ok() {
		return "", refuseIRIRead(f, text, from, to, j)
	}
	return stringOf(part), nil
}

func tryParseIRIString[T text](f *IRIFormat, text T, from, to int) (string, bool) {
	part := rangeOf(text, from, to)
	if _, j := judgeIRI(f, part, false); !j.ok() {
		return "", false
	}
	return stringOf(part), true
}

func validIRI[T text](f *IRIFormat, part T) bool {
	_, j := judgeIRI(f, part, false)
	return j.ok()
}

// Parse reads text as a reference under the format's grammar, RFC 3987's IRI-reference or RFC
// 3986's URI-reference. The length is judged first, in code points, before a character is read;
// then the grammar, under RefuseRelative and RefuseFragment, a text that is no reference refused
// for its first fault; then Schemes. Nothing is resolved, normalised, case-folded or
// percent-decoded. The refusal is the format's IRIReadRefusal's, by default an [*IRISyntaxError]
// or an [*IRIConstraintError], and the IRI beside it is the zero one.
func (f *IRIFormat) Parse(text string) (IRI, error) { return parseIRI(f, text, 0, len(text)) }

// ParseRange reads text[from:to] as [IRIFormat.Parse] reads a text. An index of a refusal counts
// from the start of text, and not from from. A range out of the text panics.
func (f *IRIFormat) ParseRange(text string, from, to int) (IRI, error) {
	return parseIRI(f, text, from, to)
}

// ParseBytes reads text[from:to] as [IRIFormat.Parse] reads a text. It judges the octets where they
// are, with no copy, and copies them once into the IRI. An index counts octets from the start of
// text. A range out of the array panics.
func (f *IRIFormat) ParseBytes(text []byte, from, to int) (IRI, error) {
	return parseIRI(f, text, from, to)
}

// TryParse reads text as [IRIFormat.Parse] does, and answers false where Parse refuses, with
// the zero IRI. It calls no refusal and makes no error.
func (f *IRIFormat) TryParse(text string) (IRI, bool) { return tryParseIRI(f, text, 0, len(text)) }

// TryParseRange reads text[from:to] as [IRIFormat.ParseRange] does, and answers false where it
// refuses.
func (f *IRIFormat) TryParseRange(text string, from, to int) (IRI, bool) {
	return tryParseIRI(f, text, from, to)
}

// TryParseBytes reads text[from:to] as [IRIFormat.ParseBytes] does, and answers false where it
// refuses.
func (f *IRIFormat) TryParseBytes(text []byte, from, to int) (IRI, bool) {
	return tryParseIRI(f, text, from, to)
}

// ParseString reads text as [IRIFormat.Parse] does, judged by every option alike, and answers the
// text as it was given, the same string.
func (f *IRIFormat) ParseString(text string) (string, error) {
	return parseIRIString(f, text, 0, len(text))
}

// ParseStringRange reads text[from:to] as [IRIFormat.ParseString] does, and answers that slice of
// the text.
func (f *IRIFormat) ParseStringRange(text string, from, to int) (string, error) {
	return parseIRIString(f, text, from, to)
}

// ParseStringBytes reads text[from:to] as [IRIFormat.ParseString] does, and answers its octets as a
// new string.
func (f *IRIFormat) ParseStringBytes(text []byte, from, to int) (string, error) {
	return parseIRIString(f, text, from, to)
}

// TryParseString reads text as [IRIFormat.ParseString] does, and answers false where it refuses.
func (f *IRIFormat) TryParseString(text string) (string, bool) {
	return tryParseIRIString(f, text, 0, len(text))
}

// TryParseStringRange reads text[from:to] as [IRIFormat.ParseStringRange] does, and answers false
// where it refuses.
func (f *IRIFormat) TryParseStringRange(text string, from, to int) (string, bool) {
	return tryParseIRIString(f, text, from, to)
}

// TryParseStringBytes reads text[from:to] as [IRIFormat.ParseStringBytes] does, and answers false
// where it refuses.
func (f *IRIFormat) TryParseStringBytes(text []byte, from, to int) (string, bool) {
	return tryParseIRIString(f, text, from, to)
}

// Valid reports whether [IRIFormat.Parse] reads text. It calls no refusal and makes no error, and
// allocates nothing.
func (f *IRIFormat) Valid(text string) bool { return validIRI(f, text) }

// ValidRange reports whether [IRIFormat.ParseRange] reads text[from:to].
func (f *IRIFormat) ValidRange(text string, from, to int) bool {
	return validIRI(f, rangeOf(text, from, to))
}

// ValidBytes reports whether [IRIFormat.ParseBytes] reads text[from:to].
func (f *IRIFormat) ValidBytes(text []byte, from, to int) bool {
	return validIRI(f, rangeOf(text, from, to))
}

func parseIRIValue[T text, V any](f *IRIFormat, text T, from, to int,
	value func(reference string, schemeEnd, userinfoEnd, hostFrom, hostTo int, hostKind string,
		portAt, pathFrom, queryAt, fragmentAt int) V) (V, error) {
	if value == nil {
		panic("internet: a value function is nil")
	}
	part := rangeOf(text, from, to)
	r, j := judgeIRI(f, part, false)
	if !j.ok() {
		var zero V
		return zero, refuseIRIRead(f, text, from, to, j)
	}
	return valueOfIRI(part, r, value), nil
}

func tryParseIRIValue[T text, V any](f *IRIFormat, text T, from, to int,
	value func(reference string, schemeEnd, userinfoEnd, hostFrom, hostTo int, hostKind string,
		portAt, pathFrom, queryAt, fragmentAt int) V) (V, bool) {
	if value == nil {
		panic("internet: a value function is nil")
	}
	part := rangeOf(text, from, to)
	r, j := judgeIRI(f, part, false)
	if !j.ok() {
		var zero V
		return zero, false
	}
	return valueOfIRI(part, r, value), true
}

// ParseIRIValue reads text as [IRIFormat.Parse] does, and answers what the value function makes of
// what the read found, the reference's text and where its parts stand in it, each a byte index into
// that text, or -1 where the part is absent: the scheme's ":", the userinfo's "@", the host without
// the brackets of an IP literal and its kind, "reg-name", "ipv4", "ipv6" or "ip-future", or ""
// where there is no authority, the port's ":", the path's start, the query's "?" and the fragment's
// "#", as an [IRI] holds them. A refusal is the format's, and the function is not called; a
// function answered is returned as it is. A nil function panics.
func ParseIRIValue[V any](f *IRIFormat, text string,
	value func(reference string, schemeEnd, userinfoEnd, hostFrom, hostTo int, hostKind string,
		portAt, pathFrom, queryAt, fragmentAt int) V) (V, error) {
	return parseIRIValue(f, text, 0, len(text), value)
}

// ParseIRIValueRange reads text[from:to] as [ParseIRIValue] reads a text, an index counted from
// the start of text.
func ParseIRIValueRange[V any](f *IRIFormat, text string, from, to int,
	value func(reference string, schemeEnd, userinfoEnd, hostFrom, hostTo int, hostKind string,
		portAt, pathFrom, queryAt, fragmentAt int) V) (V, error) {
	return parseIRIValue(f, text, from, to, value)
}

// ParseIRIValueBytes reads text[from:to] as [IRIFormat.ParseBytes] does, and answers as
// [ParseIRIValue] does.
func ParseIRIValueBytes[V any](f *IRIFormat, text []byte, from, to int,
	value func(reference string, schemeEnd, userinfoEnd, hostFrom, hostTo int, hostKind string,
		portAt, pathFrom, queryAt, fragmentAt int) V) (V, error) {
	return parseIRIValue(f, text, from, to, value)
}

// TryParseIRIValue reads text as [ParseIRIValue] does, and answers false where it refuses,
// without calling a refusal or the value function.
func TryParseIRIValue[V any](f *IRIFormat, text string,
	value func(reference string, schemeEnd, userinfoEnd, hostFrom, hostTo int, hostKind string,
		portAt, pathFrom, queryAt, fragmentAt int) V) (V, bool) {
	return tryParseIRIValue(f, text, 0, len(text), value)
}

// TryParseIRIValueRange reads text[from:to] as [ParseIRIValueRange] does, and answers false where
// it refuses.
func TryParseIRIValueRange[V any](f *IRIFormat, text string, from, to int,
	value func(reference string, schemeEnd, userinfoEnd, hostFrom, hostTo int, hostKind string,
		portAt, pathFrom, queryAt, fragmentAt int) V) (V, bool) {
	return tryParseIRIValue(f, text, from, to, value)
}

// TryParseIRIValueBytes reads text[from:to] as [ParseIRIValueBytes] does, and answers false where
// it refuses.
func TryParseIRIValueBytes[V any](f *IRIFormat, text []byte, from, to int,
	value func(reference string, schemeEnd, userinfoEnd, hostFrom, hostTo int, hostKind string,
		portAt, pathFrom, queryAt, fragmentAt int) V) (V, bool) {
	return tryParseIRIValue(f, text, from, to, value)
}

// ---- the reads of a URI Template ----

func parseURITemplate[T text](f *URITemplateFormat, text T, from, to int) (URITemplate, error) {
	part := rangeOf(text, from, to)
	r, j := judgeURITemplate(f, part, true)
	if !j.ok() {
		return URITemplate{}, refuseURITemplateRead(f, text, from, to, j)
	}
	return URITemplate{ownString(part), uint8(r)}, nil
}

func tryParseURITemplate[T text](f *URITemplateFormat, text T, from, to int) (URITemplate, bool) {
	part := rangeOf(text, from, to)
	r, j := judgeURITemplate(f, part, true)
	if !j.ok() {
		return URITemplate{}, false
	}
	return URITemplate{ownString(part), uint8(r)}, true
}

func parseURITemplateString[T text](f *URITemplateFormat, text T, from, to int) (string, error) {
	part := rangeOf(text, from, to)
	if _, j := judgeURITemplate(f, part, false); !j.ok() {
		return "", refuseURITemplateRead(f, text, from, to, j)
	}
	return stringOf(part), nil
}

func tryParseURITemplateString[T text](f *URITemplateFormat, text T, from, to int) (string, bool) {
	part := rangeOf(text, from, to)
	if _, j := judgeURITemplate(f, part, false); !j.ok() {
		return "", false
	}
	return stringOf(part), true
}

func validURITemplate[T text](f *URITemplateFormat, part T) bool {
	_, j := judgeURITemplate(f, part, false)
	return j.ok()
}

// Parse reads text as a URI Template by RFC 6570 section 2's grammar, Level 4's. The length is
// judged first, in code points, before a character is read; then the grammar, a text that is no
// template refused for its first fault; then MaxLevel. The refusal is the format's
// URITemplateReadRefusal's, by default a [*URITemplateSyntaxError] or a
// [*URITemplateConstraintError], and the URITemplate beside it is the zero one.
func (f *URITemplateFormat) Parse(text string) (URITemplate, error) {
	return parseURITemplate(f, text, 0, len(text))
}

// ParseRange reads text[from:to] as [URITemplateFormat.Parse] reads a text. An index of a refusal
// counts from the start of text, and not from from. A range out of the text panics.
func (f *URITemplateFormat) ParseRange(text string, from, to int) (URITemplate, error) {
	return parseURITemplate(f, text, from, to)
}

// TryParse reads text as [URITemplateFormat.Parse] does, and answers false where Parse refuses,
// with the zero URITemplate. It calls no refusal and makes no error.
func (f *URITemplateFormat) TryParse(text string) (URITemplate, bool) {
	return tryParseURITemplate(f, text, 0, len(text))
}

// TryParseRange reads text[from:to] as [URITemplateFormat.ParseRange] does, and answers false where
// it refuses.
func (f *URITemplateFormat) TryParseRange(text string, from, to int) (URITemplate, bool) {
	return tryParseURITemplate(f, text, from, to)
}

// ParseString reads text as [URITemplateFormat.Parse] does, judged by every option alike, and
// answers the text as it was given, the same string.
func (f *URITemplateFormat) ParseString(text string) (string, error) {
	return parseURITemplateString(f, text, 0, len(text))
}

// ParseStringRange reads text[from:to] as [URITemplateFormat.ParseString] does, and answers that
// slice of the text.
func (f *URITemplateFormat) ParseStringRange(text string, from, to int) (string, error) {
	return parseURITemplateString(f, text, from, to)
}

// TryParseString reads text as [URITemplateFormat.ParseString] does, and answers false where it
// refuses.
func (f *URITemplateFormat) TryParseString(text string) (string, bool) {
	return tryParseURITemplateString(f, text, 0, len(text))
}

// TryParseStringRange reads text[from:to] as [URITemplateFormat.ParseStringRange] does, and answers
// false where it refuses.
func (f *URITemplateFormat) TryParseStringRange(text string, from, to int) (string, bool) {
	return tryParseURITemplateString(f, text, from, to)
}

// Valid reports whether [URITemplateFormat.Parse] reads text. It calls no refusal and makes no
// error, and allocates nothing.
func (f *URITemplateFormat) Valid(text string) bool { return validURITemplate(f, text) }

// ValidRange reports whether [URITemplateFormat.ParseRange] reads text[from:to].
func (f *URITemplateFormat) ValidRange(text string, from, to int) bool {
	return validURITemplate(f, rangeOf(text, from, to))
}

func parseURITemplateValue[T text, V any](f *URITemplateFormat, text T, from, to int,
	value func(template string, level int) V) (V, error) {
	if value == nil {
		panic("internet: a value function is nil")
	}
	part := rangeOf(text, from, to)
	r, j := judgeURITemplate(f, part, false)
	if !j.ok() {
		var zero V
		return zero, refuseURITemplateRead(f, text, from, to, j)
	}
	return value(stringOf(part), r), nil
}

func tryParseURITemplateValue[T text, V any](f *URITemplateFormat, text T, from, to int,
	value func(template string, level int) V) (V, bool) {
	if value == nil {
		panic("internet: a value function is nil")
	}
	part := rangeOf(text, from, to)
	r, j := judgeURITemplate(f, part, false)
	if !j.ok() {
		var zero V
		return zero, false
	}
	return value(stringOf(part), r), true
}

// ParseURITemplateValue reads text as [URITemplateFormat.Parse] does, and answers what the value
// function makes of what the read found, the template's text and its level, as [URITemplate.Level]
// answers it. A refusal is the format's, and the function is not called; a function answered is
// returned as it is. A nil function panics.
func ParseURITemplateValue[V any](f *URITemplateFormat, text string,
	value func(template string, level int) V) (V, error) {
	return parseURITemplateValue(f, text, 0, len(text), value)
}

// ParseURITemplateValueRange reads text[from:to] as [ParseURITemplateValue] reads a text, an index
// counted from the start of text.
func ParseURITemplateValueRange[V any](f *URITemplateFormat, text string, from, to int,
	value func(template string, level int) V) (V, error) {
	return parseURITemplateValue(f, text, from, to, value)
}

// TryParseURITemplateValue reads text as [ParseURITemplateValue] does, and answers false where it
// refuses, without calling a refusal or the value function.
func TryParseURITemplateValue[V any](f *URITemplateFormat, text string,
	value func(template string, level int) V) (V, bool) {
	return tryParseURITemplateValue(f, text, 0, len(text), value)
}

// TryParseURITemplateValueRange reads text[from:to] as [ParseURITemplateValueRange] does, and
// answers false where it refuses.
func TryParseURITemplateValueRange[V any](f *URITemplateFormat, text string, from, to int,
	value func(template string, level int) V) (V, bool) {
	return tryParseURITemplateValue(f, text, from, to, value)
}
