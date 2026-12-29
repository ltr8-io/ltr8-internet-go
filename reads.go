package internet

// The reads of every format, which are the same fifteen of each: a whole text, a range of one and
// a range of octets, by Parse, TryParse, ParseString, TryParseString and Valid, and a read to a
// second host type in the same forms where a format answers one. The read by a value function is a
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
func ParseIPv6AddressValue[V any](f *IPv6AddressFormat, text string, value func(high,
	low uint64) V) (V, error) {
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
func TryParseIPv6AddressValue[V any](f *IPv6AddressFormat, text string, value func(high,
	low uint64) V) (V, bool) {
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
func ParseIPv4NetworkValue[V any](f *IPv4NetworkFormat, text string, value func(bits uint32,
	prefixLength int) V) (V, error) {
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
func TryParseIPv4NetworkValue[V any](f *IPv4NetworkFormat, text string, value func(bits uint32,
	prefixLength int) V) (V, bool) {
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
func ParseIPv6NetworkValue[V any](f *IPv6NetworkFormat, text string, value func(high, low uint64,
	prefixLength int) V) (V, error) {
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
func TryParseIPv6NetworkValue[V any](f *IPv6NetworkFormat, text string, value func(high,
	low uint64, prefixLength int) V) (V, bool) {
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
