package internet

import (
	"encoding/binary"
	"net/netip"
	"slices"
)

// IPv4AddressOptions are what an [IPv4AddressFormat] is made of: the networks an address is held
// to, and the two refusals. The zero IPv4AddressOptions are the standard's reading with the
// library's errors, which is [StandardIPv4Address]. A nil list is unset and admits every address; a
// Within that is empty and not nil admits none, and is refused. A refusal is nil only where the
// field is: a nil pointer of the caller's type in it is the caller's refusal, and is called, as Go
// calls a method of a nil pointer. A write never asks the ReadRefusal, nor a read the WriteRefusal.
type IPv4AddressOptions struct {
	// Within admits an address inside one of these networks, each of IPv4.
	Within []netip.Prefix
	// Excluding admits an address inside none of these networks, each of IPv4. An empty list
	// excludes nothing.
	Excluding []netip.Prefix
	// ReadRefusal makes the error that a refused read returns. Where it is nil a read returns the
	// library's own, an [*AddressSyntaxError] or an [*AddressConstraintError].
	ReadRefusal IPv4AddressReadRefusal
	// WriteRefusal makes the error that a refused write returns. Where it is nil a write returns
	// the library's own, an [*AddressSyntaxError], an [*AddressConstraintError] or a [*TextError].
	WriteRefusal IPv4AddressWriteRefusal
}

// IPv6AddressOptions are what an [IPv6AddressFormat] is made of, as [IPv4AddressOptions] are of an
// IPv4 one, with networks of IPv6. A refusal is nil only where the field is: a nil pointer of the
// caller's type in it is the caller's refusal, and is called, as Go calls a method of a nil
// pointer. A write never asks the ReadRefusal, nor a read the WriteRefusal.
type IPv6AddressOptions struct {
	// Within admits an address inside one of these networks, each of IPv6.
	Within []netip.Prefix
	// Excluding admits an address inside none of these networks, each of IPv6. An empty list
	// excludes nothing.
	Excluding []netip.Prefix
	// ReadRefusal makes the error that a refused read returns. Where it is nil a read returns the
	// library's own, an [*AddressSyntaxError] or an [*AddressConstraintError].
	ReadRefusal IPv6AddressReadRefusal
	// WriteRefusal makes the error that a refused write returns. Where it is nil a write returns
	// the library's own, an [*AddressSyntaxError], an [*AddressConstraintError] or a [*TextError].
	WriteRefusal IPv6AddressWriteRefusal
}

// An IPv4AddressFormat reads an IPv4 address in RFC 3986's dotted quad to a [netip.Addr], and
// writes one, under the options it was made of. It is immutable and keeps nothing of what it reads
// or writes, so any number of goroutines may share one, as they may share its refusals: the
// library's own are safe.
//
// [NewIPv4AddressFormat] makes one, and [StandardIPv4Address] is the format of no option. The zero
// IPv4AddressFormat is none that a caller made, and panics where it is used. Two cannot be compared
// with ==, which does not compile; two *IPv4AddressFormat are equal where they are the same format.
type IPv4AddressFormat struct {
	_ [0]func()
	addressRules
	made  bool
	read  IPv4AddressReadRefusal
	write IPv4AddressWriteRefusal
}

// An IPv6AddressFormat reads an IPv6 address in RFC 4291 section 2.2's text forms, with no zone,
// to a [netip.Addr], and writes one in RFC 5952's form, under the options it was made of. It is as
// an [IPv4AddressFormat] is in all else.
type IPv6AddressFormat struct {
	_ [0]func()
	addressRules
	made  bool
	read  IPv6AddressReadRefusal
	write IPv6AddressWriteRefusal
}

// StandardIPv4Address is the format of an IPv4 address of no option, with the library's errors.
var StandardIPv4Address = must(NewIPv4AddressFormat(IPv4AddressOptions{}))

// StandardIPv6Address is the format of an IPv6 address of no option, with the library's errors.
var StandardIPv6Address = must(NewIPv6AddressFormat(IPv6AddressOptions{}))

func must[F any](f *F, err error) *F {
	if err != nil {
		panic(err)
	}
	return f
}

type addressRules struct{ within, excluding []netip.Prefix }

func makeAddressRules(within, excluding []netip.Prefix, v6 bool) (addressRules, error) {
	if err := checkNetworks(within, v6, "Within"); err != nil {
		return addressRules{}, err
	}
	if err := checkNetworks(excluding, v6, "Excluding"); err != nil {
		return addressRules{}, err
	}
	r := addressRules{within: sortedSet(within)}
	if len(excluding) > 0 {
		r.excluding = sortedSet(excluding)
	}
	return r, nil
}

// NewIPv4AddressFormat makes the format of the options, or refuses them with an [*OptionError]
// that names the first field that admits nothing: a Within that is empty, or a network of IPv6 or
// the zero Prefix in either list. The format holds a copy of each list, as a set in order. Beside
// an error it is nil.
func NewIPv4AddressFormat(o IPv4AddressOptions) (*IPv4AddressFormat, error) {
	r, err := makeAddressRules(o.Within, o.Excluding, false)
	if err != nil {
		return nil, err
	}
	return &IPv4AddressFormat{addressRules: r, made: true, read: o.ReadRefusal, write: o.WriteRefusal}, nil
}

// NewIPv6AddressFormat is [NewIPv4AddressFormat] for IPv6, whose networks are of IPv6.
func NewIPv6AddressFormat(o IPv6AddressOptions) (*IPv6AddressFormat, error) {
	r, err := makeAddressRules(o.Within, o.Excluding, true)
	if err != nil {
		return nil, err
	}
	return &IPv6AddressFormat{addressRules: r, made: true, read: o.ReadRefusal, write: o.WriteRefusal}, nil
}

func (f *IPv4AddressFormat) check() { madeCheck(f.made, "NewIPv4AddressFormat") }

func (f *IPv6AddressFormat) check() { madeCheck(f.made, "NewIPv6AddressFormat") }

// Within answers the networks an address must be inside one of, as a set in order, copied, and
// false where the option was not given.
func (f *IPv4AddressFormat) Within() ([]netip.Prefix, bool) {
	f.check()
	return slices.Clone(f.within), f.within != nil
}

// Excluding answers the networks an address must be inside none of, as a set in order, copied,
// and false where the option was not given or was empty.
func (f *IPv4AddressFormat) Excluding() ([]netip.Prefix, bool) {
	f.check()
	return slices.Clone(f.excluding), f.excluding != nil
}

// Within answers the networks an address must be inside one of, as a set in order, copied, and
// false where the option was not given.
func (f *IPv6AddressFormat) Within() ([]netip.Prefix, bool) {
	f.check()
	return slices.Clone(f.within), f.within != nil
}

// Excluding answers the networks an address must be inside none of, as a set in order, copied,
// and false where the option was not given or was empty.
func (f *IPv6AddressFormat) Excluding() ([]netip.Prefix, bool) {
	f.check()
	return slices.Clone(f.excluding), f.excluding != nil
}

// violation is the option that an address of the format's family breaks, Within before
// Excluding.
func (r addressRules) violation(a netip.Addr) (Constraint, bool) {
	if r.within != nil && !contains(r.within, a) {
		return ConstraintWithin, true
	}
	if contains(r.excluding, a) {
		return ConstraintExcluding, true
	}
	return "", false
}

// An IPv4AddressReadRefusal makes the error that a refused read of an [IPv4AddressFormat] returns,
// and the read returns it as it is. A format is made with one, or with nil for the library's own. A
// method is called only where a read refuses: never by a TryParse or a Valid. Each is handed the
// very string the read was given, the same string, and the range read; a read of a []byte hands a
// new string of the array's octets up to the range's end, made for the call alone. Then the format
// that refused, and why. An error answered must not be nil: a nil one panics.
type IPv4AddressReadRefusal interface {
	// Syntax is the error for text[from:to], which is no IPv4 address: why, and where, as a byte
	// index into text, counted from its start and not from from.
	Syntax(text string, from, to int, f *IPv4AddressFormat, reason Reason, index int) error
	// Constraint is the error for text[from:to], an address that the option names refuses:
	// ConstraintWithin or ConstraintExcluding.
	Constraint(text string, from, to int, f *IPv4AddressFormat, constraint Constraint) error
}

// An IPv4AddressWriteRefusal makes the error that a refused write of an [IPv4AddressFormat]
// returns, and the write returns it as it is, with the destination unchanged. A format is made
// with one, or with nil for the library's own. A method is called only where a write refuses:
// never by a Writable. Each is handed text and never the value, then the format that refused, and
// why. An error answered must not be nil: a nil one panics.
type IPv4AddressWriteRefusal interface {
	// Syntax is the error for text, which the format's read refuses for the reason at the byte
	// index into text. Of [IPv4AddressFormat.AppendString] it is the caller's own string. Of
	// [IPv4AddressFormat.Append] it is the text of an IPv6 address, made for the call alone: a
	// netip.Addr holds either family, and one of IPv6 is refused for what its text is.
	Syntax(text string, f *IPv4AddressFormat, reason Reason, index int) error
	// Constraint is the error for an address that the option names refuses, handed the text the
	// write would have appended, made for the call alone, or the caller's own string.
	Constraint(text string, f *IPv4AddressFormat, constraint Constraint) error
	// Unwritable is the error for a value that no text spells: the zero Addr, or an IPv6 address
	// with a zone. It is handed nothing of the value.
	Unwritable(f *IPv4AddressFormat, reason TextReason) error
}

// An IPv6AddressReadRefusal is [IPv4AddressReadRefusal] for an [IPv6AddressFormat].
type IPv6AddressReadRefusal interface {
	// Syntax is the error for text[from:to], which is no IPv6 address: why, and where, as a byte
	// index into text, counted from its start and not from from.
	Syntax(text string, from, to int, f *IPv6AddressFormat, reason Reason, index int) error
	// Constraint is the error for text[from:to], an address that the option names refuses:
	// ConstraintWithin or ConstraintExcluding.
	Constraint(text string, from, to int, f *IPv6AddressFormat, constraint Constraint) error
}

// An IPv6AddressWriteRefusal is [IPv4AddressWriteRefusal] for an [IPv6AddressFormat]. Its Syntax
// is handed, of [IPv6AddressFormat.Append], the text of an IPv4 address.
type IPv6AddressWriteRefusal interface {
	// Syntax is the error for text, which the format's read refuses for the reason at the byte
	// index into text: the caller's own string, or the text of an IPv4 address.
	Syntax(text string, f *IPv6AddressFormat, reason Reason, index int) error
	// Constraint is the error for an address that the option names refuses, handed the text the
	// write would have appended, made for the call alone, or the caller's own string.
	Constraint(text string, f *IPv6AddressFormat, constraint Constraint) error
	// Unwritable is the error for a value that no text spells: the zero Addr, or an IPv6 address
	// with a zone. It is handed nothing of the value.
	Unwritable(f *IPv6AddressFormat, reason TextReason) error
}

func judgeIPv4Address[T text](f *IPv4AddressFormat, part T, _ bool) ([4]byte, judged) {
	f.check()
	quad, r := scanIPv4(part)
	if r.reason != "" {
		return quad, syntaxOf(r)
	}
	if c, bad := f.violation(netip.AddrFrom4(quad)); bad {
		return quad, constraintOf(c)
	}
	return quad, judged{}
}

func judgeIPv6Address[T text](f *IPv6AddressFormat, part T, _ bool) ([16]byte, judged) {
	f.check()
	octets, r := scanIPv6(part)
	if r.reason != "" {
		return octets, syntaxOf(r)
	}
	if c, bad := f.violation(netip.AddrFrom16(octets)); bad {
		return octets, constraintOf(c)
	}
	return octets, judged{}
}

func refuseIPv4AddressRead[T text](f *IPv4AddressFormat, text T, from, to int, j judged) error {
	if f.read == nil {
		if j.kind == kindConstraint {
			return &AddressConstraintError{j.constraint, -1}
		}
		return &AddressSyntaxError{j.reason, j.at(from)}
	}
	whole := handed(text, to)
	if j.kind == kindConstraint {
		return answered(f.read.Constraint(whole, from, to, f, j.constraint), "IPv4AddressReadRefusal",
			"Constraint")
	}
	return answered(f.read.Syntax(whole, from, to, f, j.reason, j.at(from)), "IPv4AddressReadRefusal",
		"Syntax")
}

func refuseIPv6AddressRead[T text](f *IPv6AddressFormat, text T, from, to int, j judged) error {
	if f.read == nil {
		if j.kind == kindConstraint {
			return &AddressConstraintError{j.constraint, -1}
		}
		return &AddressSyntaxError{j.reason, j.at(from)}
	}
	whole := handed(text, to)
	if j.kind == kindConstraint {
		return answered(f.read.Constraint(whole, from, to, f, j.constraint), "IPv6AddressReadRefusal",
			"Constraint")
	}
	return answered(f.read.Syntax(whole, from, to, f, j.reason, j.at(from)), "IPv6AddressReadRefusal",
		"Syntax")
}

func ipv4Bits(quad [4]byte) uint32 { return binary.BigEndian.Uint32(quad[:]) }

func ipv6Halves(o [16]byte) (high, low uint64) {
	return binary.BigEndian.Uint64(o[:8]), binary.BigEndian.Uint64(o[8:])
}

func ipv4Of(bits uint32) netip.Addr {
	var quad [4]byte
	binary.BigEndian.PutUint32(quad[:], bits)
	return netip.AddrFrom4(quad)
}

func ipv6Of(high, low uint64) netip.Addr {
	var o [16]byte
	binary.BigEndian.PutUint64(o[:8], high)
	binary.BigEndian.PutUint64(o[8:], low)
	return netip.AddrFrom16(o)
}

// judgeAddr judges an address to write by a format of the family v6: whether it has a text, then
// whether it is of the family, then the options. The syntax of an address of the other family is
// judged in its text, which a write spells only where wantIndex is true.
func (r addressRules) judgeAddr(a netip.Addr, v6, wantIndex bool) judged {
	switch {
	case !a.IsValid():
		return unwritable(TextReasonZeroAddress)
	case a.Zone() != "":
		return unwritable(TextReasonScopedAddress)
	case a.Is6() != v6:
		if !wantIndex {
			return judged{kind: kindSyntax}
		}
		return otherFamily(a, v6)
	}
	if c, bad := r.violation(a); bad {
		return constraintOf(c)
	}
	return judged{}
}

// otherFamily is the refusal of an address of the other family than v6's, read as its text.
func otherFamily(a netip.Addr, v6 bool) judged {
	var buf [64]byte
	t := a.AppendTo(buf[:0])
	if v6 {
		_, r := scanIPv6(t)
		return syntaxOf(r)
	}
	_, r := scanIPv4(t)
	return syntaxOf(r)
}

// Append appends the address in the dotted quad, and answers the destination. It refuses an
// address that the format's read would refuse in its text, for the same reason, and one that has
// no text: the zero Addr, and an IPv6 address with a zone, are [TextReasonZeroAddress] and
// [TextReasonScopedAddress]; an IPv6 address is refused as its text is read, for the reason at its
// index; an address the options refuse is refused for the option. The refusal is the format's
// IPv4AddressWriteRefusal's, by default a [*TextError], an [*AddressSyntaxError] or an
// [*AddressConstraintError], and beside it the destination is as it was given: nothing is appended.
func (f *IPv4AddressFormat) Append(dst []byte, a netip.Addr) ([]byte, error) {
	f.check()
	if j := f.judgeAddr(a, false, true); !j.ok() {
		return dst, f.refuseWrite(a, j)
	}
	return a.AppendTo(dst), nil
}

// AppendBits appends the address of the 32 bits, the first octet in the highest, as
// [IPv4AddressFormat.Append] does. It refuses an address the options refuse alone.
func (f *IPv4AddressFormat) AppendBits(dst []byte, bits uint32) ([]byte, error) {
	return f.Append(dst, ipv4Of(bits))
}

// AppendString appends text as it is given, where [IPv4AddressFormat.ParseString] reads it, and
// refuses it otherwise, as that read does, handing the refusal the caller's own string.
func (f *IPv4AddressFormat) AppendString(dst []byte, text string) ([]byte, error) {
	if _, j := judgeIPv4Address(f, text, false); !j.ok() {
		if f.write == nil {
			return dst, addressError(j)
		}
		if j.kind == kindConstraint {
			return dst, answered(f.write.Constraint(text, f, j.constraint), "IPv4AddressWriteRefusal",
				"Constraint")
		}
		return dst, answered(f.write.Syntax(text, f, j.reason, j.index), "IPv4AddressWriteRefusal",
			"Syntax")
	}
	return append(dst, text...), nil
}

// Writable reports whether [IPv4AddressFormat.Append] writes the address. It allocates nothing and
// calls no refusal.
func (f *IPv4AddressFormat) Writable(a netip.Addr) bool {
	f.check()
	return f.judgeAddr(a, false, false).ok()
}

// WritableBits reports whether [IPv4AddressFormat.AppendBits] writes the address of the bits.
func (f *IPv4AddressFormat) WritableBits(bits uint32) bool { return f.Writable(ipv4Of(bits)) }

// WritableString reports whether [IPv4AddressFormat.AppendString] writes text.
func (f *IPv4AddressFormat) WritableString(text string) bool { return f.Valid(text) }

func (f *IPv4AddressFormat) refuseWrite(a netip.Addr, j judged) error {
	if f.write == nil {
		return addressError(j)
	}
	switch j.kind {
	case kindUnwritable:
		return answered(f.write.Unwritable(f, j.text), "IPv4AddressWriteRefusal", "Unwritable")
	case kindConstraint:
		return answered(f.write.Constraint(a.String(), f, j.constraint), "IPv4AddressWriteRefusal",
			"Constraint")
	}
	return answered(f.write.Syntax(a.String(), f, j.reason, j.index), "IPv4AddressWriteRefusal", "Syntax")
}

// Append appends the address in RFC 5952 section 4's text, with the dotted quad under
// ::ffff:0:0/96 alone, and answers the destination. It refuses as [IPv4AddressFormat.Append]
// does, an IPv4 address for the reason its text is refused at its index. The refusal is the
// format's IPv6AddressWriteRefusal's, by default a [*TextError], an [*AddressSyntaxError] or an
// [*AddressConstraintError], and beside it the destination is as it was given.
func (f *IPv6AddressFormat) Append(dst []byte, a netip.Addr) ([]byte, error) {
	f.check()
	if j := f.judgeAddr(a, true, true); !j.ok() {
		return dst, f.refuseWrite(a, j)
	}
	return a.AppendTo(dst), nil
}

// AppendBits appends the address of the two halves of its 128 bits, the high first, as
// [IPv6AddressFormat.Append] does. It refuses an address the options refuse alone.
func (f *IPv6AddressFormat) AppendBits(dst []byte, high, low uint64) ([]byte, error) {
	return f.Append(dst, ipv6Of(high, low))
}

// AppendString appends text as it is given, where [IPv6AddressFormat.ParseString] reads it, and
// refuses it otherwise, as that read does, handing the refusal the caller's own string.
func (f *IPv6AddressFormat) AppendString(dst []byte, text string) ([]byte, error) {
	if _, j := judgeIPv6Address(f, text, false); !j.ok() {
		if f.write == nil {
			return dst, addressError(j)
		}
		if j.kind == kindConstraint {
			return dst, answered(f.write.Constraint(text, f, j.constraint), "IPv6AddressWriteRefusal",
				"Constraint")
		}
		return dst, answered(f.write.Syntax(text, f, j.reason, j.index), "IPv6AddressWriteRefusal",
			"Syntax")
	}
	return append(dst, text...), nil
}

// Writable reports whether [IPv6AddressFormat.Append] writes the address. It allocates nothing and
// calls no refusal.
func (f *IPv6AddressFormat) Writable(a netip.Addr) bool {
	f.check()
	return f.judgeAddr(a, true, false).ok()
}

// WritableBits reports whether [IPv6AddressFormat.AppendBits] writes the address of the halves.
func (f *IPv6AddressFormat) WritableBits(high, low uint64) bool { return f.Writable(ipv6Of(high, low)) }

// WritableString reports whether [IPv6AddressFormat.AppendString] writes text.
func (f *IPv6AddressFormat) WritableString(text string) bool { return f.Valid(text) }

func (f *IPv6AddressFormat) refuseWrite(a netip.Addr, j judged) error {
	if f.write == nil {
		return addressError(j)
	}
	switch j.kind {
	case kindUnwritable:
		return answered(f.write.Unwritable(f, j.text), "IPv6AddressWriteRefusal", "Unwritable")
	case kindConstraint:
		return answered(f.write.Constraint(a.String(), f, j.constraint), "IPv6AddressWriteRefusal",
			"Constraint")
	}
	return answered(f.write.Syntax(a.String(), f, j.reason, j.index), "IPv6AddressWriteRefusal", "Syntax")
}

// addressError is the library's own refusal of a write of an address, made where a format has no
// WriteRefusal. A format's ReadRefusal is never asked of a write.
func addressError(j judged) error {
	switch j.kind {
	case kindUnwritable:
		return &TextError{j.text}
	case kindConstraint:
		return &AddressConstraintError{j.constraint, -1}
	}
	return &AddressSyntaxError{j.reason, j.index}
}
