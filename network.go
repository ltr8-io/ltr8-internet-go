package internet

import (
	"net/netip"
	"slices"
	"strconv"
)

// IPv4NetworkOptions are what an [IPv4NetworkFormat] is made of: the bounds of a prefix length, the
// networks a network is held to, and the two refusals. The zero IPv4NetworkOptions are the rule of
// no host bit alone, with the library's errors, which is [StandardIPv4Network]. A nil pointer is
// unset, as is a nil list, which admits every network; a Within that is empty and not nil admits
// none, and is refused. A bound is written new(int64(24)). A refusal is nil only where the field
// is: a nil pointer of the caller's type in it is the caller's refusal, and is called, as Go calls
// a method of a nil pointer. A write never asks the ReadRefusal, nor a read the WriteRefusal.
type IPv4NetworkOptions struct {
	// MinPrefix admits a prefix length of at least this, in 0 to 32.
	MinPrefix *int64
	// MaxPrefix admits a prefix length of at most this, in 0 to 32.
	MaxPrefix *int64
	// Within admits a subnet of one of these networks, each of IPv4.
	Within []netip.Prefix
	// Excluding admits a network that overlaps none of these, each of IPv4. An empty list excludes
	// nothing.
	Excluding []netip.Prefix
	// ReadRefusal makes the error that a refused read returns. Where it is nil a read returns the
	// library's own, a [*NetworkSyntaxError] or a [*NetworkConstraintError].
	ReadRefusal IPv4NetworkReadRefusal
	// WriteRefusal makes the error that a refused write returns. Where it is nil a write returns
	// the library's own, a [*NetworkSyntaxError], a [*NetworkConstraintError] or a [*TextError].
	WriteRefusal IPv4NetworkWriteRefusal
}

// IPv6NetworkOptions are what an [IPv6NetworkFormat] is made of, as [IPv4NetworkOptions] are of an
// IPv4 one, with prefix lengths of 0 to 128 and networks of IPv6. A refusal is nil only where the
// field is: a nil pointer of the caller's type in it is the caller's refusal, and is called, as Go
// calls a method of a nil pointer. A write never asks the ReadRefusal, nor a read the WriteRefusal.
type IPv6NetworkOptions struct {
	// MinPrefix admits a prefix length of at least this, in 0 to 128.
	MinPrefix *int64
	// MaxPrefix admits a prefix length of at most this, in 0 to 128.
	MaxPrefix *int64
	// Within admits a subnet of one of these networks, each of IPv6.
	Within []netip.Prefix
	// Excluding admits a network that overlaps none of these, each of IPv6. An empty list excludes
	// nothing.
	Excluding []netip.Prefix
	// ReadRefusal makes the error that a refused read returns. Where it is nil a read returns the
	// library's own, a [*NetworkSyntaxError] or a [*NetworkConstraintError].
	ReadRefusal IPv6NetworkReadRefusal
	// WriteRefusal makes the error that a refused write returns. Where it is nil a write returns
	// the library's own, a [*NetworkSyntaxError], a [*NetworkConstraintError] or a [*TextError].
	WriteRefusal IPv6NetworkWriteRefusal
}

// An IPv4NetworkFormat reads an IPv4 network, RFC 4632's dotted quad, "/" and a prefix length of
// one to three digits with no leading zero, at most 32, whose bits past its prefix are zero, to a
// [netip.Prefix], and writes one, under the options it was made of. It is immutable and keeps
// nothing of what it reads or writes, so any number of goroutines may share one, as they may share
// its refusals: the library's own are safe. [ParseIPv4Network] reads a network with host bits,
// which a format refuses.
//
// [NewIPv4NetworkFormat] makes one, and [StandardIPv4Network] is the format of no option. The zero
// IPv4NetworkFormat is none that a caller made, and panics where it is used. Two cannot be compared
// with ==, which does not compile; two *IPv4NetworkFormat are equal where they are the same format.
type IPv4NetworkFormat struct {
	_ [0]func()
	networkRules
	made  bool
	read  IPv4NetworkReadRefusal
	write IPv4NetworkWriteRefusal
}

// An IPv6NetworkFormat reads an IPv6 network, RFC 4291 section 2.3's address, "/" and a prefix
// length of at most 128, whose bits past its prefix are zero, to a [netip.Prefix], and writes one
// with its address in RFC 5952's form. It is as an [IPv4NetworkFormat] is in all else.
type IPv6NetworkFormat struct {
	_ [0]func()
	networkRules
	made  bool
	read  IPv6NetworkReadRefusal
	write IPv6NetworkWriteRefusal
}

// StandardIPv4Network is the format of an IPv4 network of no option, with the library's errors.
var StandardIPv4Network = must(NewIPv4NetworkFormat(IPv4NetworkOptions{}))

// StandardIPv6Network is the format of an IPv6 network of no option, with the library's errors.
var StandardIPv6Network = must(NewIPv6NetworkFormat(IPv6NetworkOptions{}))

type networkRules struct {
	// min and max are the bounds in force, 0 and the width where not given; minSet and maxSet say
	// whether they were given.
	min, max          int64
	minSet, maxSet    bool
	within, excluding []netip.Prefix
}

func makeNetworkRules(minPrefix, maxPrefix *int64, within, excluding []netip.Prefix, v6 bool) (
	networkRules, error) {
	width := int64(32)
	if v6 {
		width = 128
	}
	r := networkRules{max: width}
	for _, b := range []struct {
		name string
		v    *int64
		dst  *int64
		set  *bool
	}{{"MinPrefix", minPrefix, &r.min, &r.minSet}, {"MaxPrefix", maxPrefix, &r.max, &r.maxSet}} {
		if b.v == nil {
			continue
		}
		if *b.v < 0 || *b.v > width {
			return networkRules{}, &OptionError{b.name}
		}
		*b.dst, *b.set = *b.v, true
	}
	if r.min > r.max {
		return networkRules{}, &OptionError{"MinPrefix"}
	}
	if err := checkNetworks(within, v6, "Within"); err != nil {
		return networkRules{}, err
	}
	if err := checkNetworks(excluding, v6, "Excluding"); err != nil {
		return networkRules{}, err
	}
	r.within = sortedSet(within)
	if len(excluding) > 0 {
		r.excluding = sortedSet(excluding)
	}
	return r, nil
}

// NewIPv4NetworkFormat makes the format of the options, or refuses them with an [*OptionError]
// that names the first field at fault: a prefix length outside 0 to 32, MinPrefix above MaxPrefix,
// a Within that is empty, or a network of IPv6 or the zero Prefix in either list. The format holds
// a copy of each list, as a set in order. Beside an error it is nil.
func NewIPv4NetworkFormat(o IPv4NetworkOptions) (*IPv4NetworkFormat, error) {
	r, err := makeNetworkRules(o.MinPrefix, o.MaxPrefix, o.Within, o.Excluding, false)
	if err != nil {
		return nil, err
	}
	return &IPv4NetworkFormat{networkRules: r, made: true, read: o.ReadRefusal, write: o.WriteRefusal}, nil
}

// NewIPv6NetworkFormat is [NewIPv4NetworkFormat] for IPv6, whose prefix lengths are 0 to 128 and
// whose networks are of IPv6.
func NewIPv6NetworkFormat(o IPv6NetworkOptions) (*IPv6NetworkFormat, error) {
	r, err := makeNetworkRules(o.MinPrefix, o.MaxPrefix, o.Within, o.Excluding, true)
	if err != nil {
		return nil, err
	}
	return &IPv6NetworkFormat{networkRules: r, made: true, read: o.ReadRefusal, write: o.WriteRefusal}, nil
}

func (f *IPv4NetworkFormat) check() { madeCheck(f.made, "NewIPv4NetworkFormat") }

func (f *IPv6NetworkFormat) check() { madeCheck(f.made, "NewIPv6NetworkFormat") }

// MinPrefix answers the least prefix length admitted, and false where the option was not given.
func (f *IPv4NetworkFormat) MinPrefix() (int64, bool) { f.check(); return f.min, f.minSet }

// MaxPrefix answers the greatest prefix length admitted, and false where the option was not given.
func (f *IPv4NetworkFormat) MaxPrefix() (int64, bool) { f.check(); return f.max, f.maxSet }

// Within answers the networks a network must be a subnet of one of, as a set in order, copied, and
// false where the option was not given.
func (f *IPv4NetworkFormat) Within() ([]netip.Prefix, bool) {
	f.check()
	return slices.Clone(f.within), f.within != nil
}

// Excluding answers the networks a network must overlap none of, as a set in order, copied, and
// false where the option was not given or was empty.
func (f *IPv4NetworkFormat) Excluding() ([]netip.Prefix, bool) {
	f.check()
	return slices.Clone(f.excluding), f.excluding != nil
}

// MinPrefix answers the least prefix length admitted, and false where the option was not given.
func (f *IPv6NetworkFormat) MinPrefix() (int64, bool) { f.check(); return f.min, f.minSet }

// MaxPrefix answers the greatest prefix length admitted, and false where the option was not given.
func (f *IPv6NetworkFormat) MaxPrefix() (int64, bool) { f.check(); return f.max, f.maxSet }

// Within answers the networks a network must be a subnet of one of, as a set in order, copied, and
// false where the option was not given.
func (f *IPv6NetworkFormat) Within() ([]netip.Prefix, bool) {
	f.check()
	return slices.Clone(f.within), f.within != nil
}

// Excluding answers the networks a network must overlap none of, as a set in order, copied, and
// false where the option was not given or was empty.
func (f *IPv6NetworkFormat) Excluding() ([]netip.Prefix, bool) {
	f.check()
	return slices.Clone(f.excluding), f.excluding != nil
}

// violation judges a network of the format's family: its host bits first, then the options in the
// order of their fields.
func (r networkRules) violation(p netip.Prefix) judged {
	switch bits := int64(p.Bits()); {
	case p.Masked().Addr() != p.Addr():
		return judged{kind: kindHostBits, constraint: ConstraintZeroHostBits, figure: bits}
	case bits < r.min:
		return judged{kind: kindBound, constraint: ConstraintMinPrefix, figure: bits}
	case bits > r.max:
		return judged{kind: kindBound, constraint: ConstraintMaxPrefix, figure: bits}
	}
	if r.within != nil {
		ok := false
		for _, w := range r.within {
			if p.Bits() >= w.Bits() && w.Masked().Contains(p.Addr()) {
				ok = true
				break
			}
		}
		if !ok {
			return constraintOf(ConstraintWithin)
		}
	}
	for _, x := range r.excluding {
		if x.Masked().Overlaps(p.Masked()) {
			return constraintOf(ConstraintExcluding)
		}
	}
	return judged{}
}

func (r networkRules) bound(c Constraint) int64 {
	if c == ConstraintMinPrefix {
		return r.min
	}
	return r.max
}

// An IPv4NetworkReadRefusal makes the error that a refused read of an [IPv4NetworkFormat] returns,
// and the read returns it as it is. A format is made with one, or with nil for the library's own. A
// method is called only where a read refuses: never by a TryParse or a Valid. Each is handed the
// very string the read was given, the same string, and the range read; a read of a []byte hands a
// new string of the array's octets up to the range's end, made for the call alone. Then the format
// that refused, and why. An error answered must not be nil: a nil one panics.
type IPv4NetworkReadRefusal interface {
	// Syntax is the error for text[from:to], which is no IPv4 network: why, and where, as a byte
	// index into text, counted from its start and not from from.
	Syntax(text string, from, to int, f *IPv4NetworkFormat, reason Reason, index int) error
	// Constraint is the error for text[from:to], a network that Within or Excluding refuses.
	Constraint(text string, from, to int, f *IPv4NetworkFormat, constraint Constraint) error
	// HostBits is the error for text[from:to], a network with a bit set past its prefix length.
	// Host bits break no bound, so none is handed.
	HostBits(text string, from, to int, f *IPv4NetworkFormat, prefixLength int64) error
	// Bound is the error for text[from:to], whose prefix length MinPrefix or MaxPrefix refuses,
	// with the bound it broke.
	Bound(text string, from, to int, f *IPv4NetworkFormat, constraint Constraint, prefixLength,
		bound int64) error
}

// An IPv4NetworkWriteRefusal makes the error that a refused write of an [IPv4NetworkFormat]
// returns, and the write returns it as it is, with the destination unchanged. A format is made
// with one, or with nil for the library's own. A method is called only where a write refuses:
// never by a Writable. Each is handed text and never the value: the caller's own string, or the
// text the write would have appended, made for the call alone. Then the format that refused, and
// why. An error answered must not be nil: a nil one panics.
type IPv4NetworkWriteRefusal interface {
	// Syntax is the error for text, which the format's read refuses for the reason at the byte
	// index into text: the caller's own string, or the text of a network of IPv6.
	Syntax(text string, f *IPv4NetworkFormat, reason Reason, index int) error
	// Constraint is the error for a network that Within or Excluding refuses.
	Constraint(text string, f *IPv4NetworkFormat, constraint Constraint) error
	// HostBits is the error for a network with a bit set past its prefix length.
	HostBits(text string, f *IPv4NetworkFormat, prefixLength int64) error
	// Bound is the error for a network whose prefix length MinPrefix or MaxPrefix refuses.
	Bound(text string, f *IPv4NetworkFormat, constraint Constraint, prefixLength, bound int64) error
	// Unwritable is the error for a value that no text spells: the zero Prefix, or one whose
	// prefix length is outside 0 to the width. It is handed nothing of the value.
	Unwritable(f *IPv4NetworkFormat, reason TextReason) error
}

// An IPv6NetworkReadRefusal is [IPv4NetworkReadRefusal] for an [IPv6NetworkFormat].
type IPv6NetworkReadRefusal interface {
	// Syntax is the error for text[from:to], which is no IPv6 network: why, and where, as a byte
	// index into text, counted from its start and not from from.
	Syntax(text string, from, to int, f *IPv6NetworkFormat, reason Reason, index int) error
	// Constraint is the error for text[from:to], a network that Within or Excluding refuses.
	Constraint(text string, from, to int, f *IPv6NetworkFormat, constraint Constraint) error
	// HostBits is the error for text[from:to], a network with a bit set past its prefix length.
	HostBits(text string, from, to int, f *IPv6NetworkFormat, prefixLength int64) error
	// Bound is the error for text[from:to], whose prefix length MinPrefix or MaxPrefix refuses,
	// with the bound it broke.
	Bound(text string, from, to int, f *IPv6NetworkFormat, constraint Constraint, prefixLength,
		bound int64) error
}

// An IPv6NetworkWriteRefusal is [IPv4NetworkWriteRefusal] for an [IPv6NetworkFormat]. Its Syntax
// is handed, of [IPv6NetworkFormat.Append], the text of a network of IPv4.
type IPv6NetworkWriteRefusal interface {
	// Syntax is the error for text, which the format's read refuses for the reason at the byte
	// index into text: the caller's own string, or the text of a network of IPv4.
	Syntax(text string, f *IPv6NetworkFormat, reason Reason, index int) error
	// Constraint is the error for a network that Within or Excluding refuses.
	Constraint(text string, f *IPv6NetworkFormat, constraint Constraint) error
	// HostBits is the error for a network with a bit set past its prefix length.
	HostBits(text string, f *IPv6NetworkFormat, prefixLength int64) error
	// Bound is the error for a network whose prefix length MinPrefix or MaxPrefix refuses.
	Bound(text string, f *IPv6NetworkFormat, constraint Constraint, prefixLength, bound int64) error
	// Unwritable is the error for a value that no text spells: the zero Prefix, or one whose
	// prefix length is outside 0 to the width. It is handed nothing of the value.
	Unwritable(f *IPv6NetworkFormat, reason TextReason) error
}

func judgeNetwork[T text](r networkRules, part T, v6 bool) (netip.Prefix, judged) {
	p, rf := scanNetwork(part, v6)
	if rf.reason != "" {
		return p, syntaxOf(rf)
	}
	return p, r.violation(p)
}

func judgeIPv4Network[T text](f *IPv4NetworkFormat, part T, _ bool) (netip.Prefix, judged) {
	f.check()
	return judgeNetwork(f.networkRules, part, false)
}

func judgeIPv6Network[T text](f *IPv6NetworkFormat, part T, _ bool) (netip.Prefix, judged) {
	f.check()
	return judgeNetwork(f.networkRules, part, true)
}

// networkError is the library's own refusal of a network: of MinPrefix or MaxPrefix, with the
// option's figure as its Bound, and of any other constraint with -1.
func (r networkRules) networkError(j judged, from int) error {
	switch j.kind {
	case kindSyntax:
		return &NetworkSyntaxError{j.reason, j.at(from)}
	case kindBound:
		return &NetworkConstraintError{j.constraint, r.bound(j.constraint)}
	}
	return &NetworkConstraintError{j.constraint, -1}
}

func refuseIPv4NetworkRead[T text](f *IPv4NetworkFormat, text T, from, to int, j judged) error {
	if f.read == nil {
		return f.networkError(j, from)
	}
	whole := handed(text, to)
	const name = "IPv4NetworkReadRefusal"
	switch j.kind {
	case kindConstraint:
		return answered(f.read.Constraint(whole, from, to, f, j.constraint), name, "Constraint")
	case kindHostBits:
		return answered(f.read.HostBits(whole, from, to, f, j.figure), name, "HostBits")
	case kindBound:
		return answered(f.read.Bound(whole, from, to, f, j.constraint, j.figure, f.bound(j.constraint)),
			name, "Bound")
	}
	return answered(f.read.Syntax(whole, from, to, f, j.reason, j.at(from)), name, "Syntax")
}

func refuseIPv6NetworkRead[T text](f *IPv6NetworkFormat, text T, from, to int, j judged) error {
	if f.read == nil {
		return f.networkError(j, from)
	}
	whole := handed(text, to)
	const name = "IPv6NetworkReadRefusal"
	switch j.kind {
	case kindConstraint:
		return answered(f.read.Constraint(whole, from, to, f, j.constraint), name, "Constraint")
	case kindHostBits:
		return answered(f.read.HostBits(whole, from, to, f, j.figure), name, "HostBits")
	case kindBound:
		return answered(f.read.Bound(whole, from, to, f, j.constraint, j.figure, f.bound(j.constraint)),
			name, "Bound")
	}
	return answered(f.read.Syntax(whole, from, to, f, j.reason, j.at(from)), name, "Syntax")
}

// judgePrefix judges a network to write by a format of the family v6: whether it has a text, then
// whether it is of the family, then the rule and the options.
func (r networkRules) judgePrefix(p netip.Prefix, v6, wantIndex bool) judged {
	switch {
	case !p.Addr().IsValid():
		return unwritable(TextReasonZeroAddress)
	case !p.IsValid():
		return unwritable(TextReasonPrefixLength)
	case p.Addr().Is6() != v6:
		if !wantIndex {
			return judged{kind: kindSyntax}
		}
		var buf [64]byte
		_, rf := scanNetwork(appendNetwork(buf[:0], p), v6)
		return syntaxOf(rf)
	}
	return r.violation(p)
}

// appendNetwork appends a valid network's text: its address's, "/", and its prefix length.
func appendNetwork(dst []byte, p netip.Prefix) []byte {
	dst = p.Addr().AppendTo(dst)
	dst = append(dst, '/')
	return strconv.AppendInt(dst, int64(p.Bits()), 10)
}

func networkTextOf(p netip.Prefix) string { return string(appendNetwork(nil, p)) }

// Append appends the network as its address's dotted quad, "/" and its prefix length in decimal,
// and answers the destination. It refuses a network that the format's read would refuse in its
// text, for the same reason, and one that has no text: the zero Prefix is
// [TextReasonZeroAddress], and a Prefix of a length outside 0 to 32 [TextReasonPrefixLength]; a
// network of IPv6 is refused as its text is read, for the reason at its index; a network with
// host bits, or one that the options refuse, is refused for that. The refusal is the format's
// IPv4NetworkWriteRefusal's, by default a [*TextError], a [*NetworkSyntaxError] or a
// [*NetworkConstraintError], and beside it the destination is as it was given.
func (f *IPv4NetworkFormat) Append(dst []byte, p netip.Prefix) ([]byte, error) {
	f.check()
	if j := f.judgePrefix(p, false, true); !j.ok() {
		return dst, f.refuseWrite(p, j)
	}
	return appendNetwork(dst, p), nil
}

// AppendBits appends the network of the address's 32 bits, the first octet in the highest, and
// the prefix length, as [IPv4NetworkFormat.Append] does. A prefix length outside 0 to 32 is
// [TextReasonPrefixLength].
func (f *IPv4NetworkFormat) AppendBits(dst []byte, bits uint32, prefixLength int) ([]byte, error) {
	return f.Append(dst, netip.PrefixFrom(ipv4Of(bits), prefixLength))
}

// AppendString appends text as it is given, where [IPv4NetworkFormat.ParseString] reads it, and
// refuses it otherwise, as that read does, handing the refusal the caller's own string.
func (f *IPv4NetworkFormat) AppendString(dst []byte, text string) ([]byte, error) {
	if _, j := judgeIPv4Network(f, text, false); !j.ok() {
		if f.write == nil {
			return dst, f.networkError(j, 0)
		}
		return dst, f.refuseWriteOf(text, j)
	}
	return append(dst, text...), nil
}

// Writable reports whether [IPv4NetworkFormat.Append] writes the network. It allocates nothing and
// calls no refusal.
func (f *IPv4NetworkFormat) Writable(p netip.Prefix) bool {
	f.check()
	return f.judgePrefix(p, false, false).ok()
}

// WritableBits reports whether [IPv4NetworkFormat.AppendBits] writes the network of the parts.
func (f *IPv4NetworkFormat) WritableBits(bits uint32, prefixLength int) bool {
	return f.Writable(netip.PrefixFrom(ipv4Of(bits), prefixLength))
}

// WritableString reports whether [IPv4NetworkFormat.AppendString] writes text.
func (f *IPv4NetworkFormat) WritableString(text string) bool { return f.Valid(text) }

func (f *IPv4NetworkFormat) refuseWrite(p netip.Prefix, j judged) error {
	if f.write == nil {
		if j.kind == kindUnwritable {
			return &TextError{j.text}
		}
		return f.networkError(j, 0)
	}
	if j.kind == kindUnwritable {
		return answered(f.write.Unwritable(f, j.text), "IPv4NetworkWriteRefusal", "Unwritable")
	}
	return f.refuseWriteOf(networkTextOf(p), j)
}

func (f *IPv4NetworkFormat) refuseWriteOf(text string, j judged) error {
	const name = "IPv4NetworkWriteRefusal"
	switch j.kind {
	case kindConstraint:
		return answered(f.write.Constraint(text, f, j.constraint), name, "Constraint")
	case kindHostBits:
		return answered(f.write.HostBits(text, f, j.figure), name, "HostBits")
	case kindBound:
		return answered(f.write.Bound(text, f, j.constraint, j.figure, f.bound(j.constraint)), name,
			"Bound")
	}
	return answered(f.write.Syntax(text, f, j.reason, j.index), name, "Syntax")
}

// Append appends the network as its address in RFC 5952's text, "/" and its prefix length in
// decimal, and answers the destination. It refuses as [IPv4NetworkFormat.Append] does, a network
// of IPv4 for the reason its text is refused at its index, and a prefix length outside 0 to 128
// as [TextReasonPrefixLength]. The refusal is the format's IPv6NetworkWriteRefusal's, by default
// a [*TextError], a [*NetworkSyntaxError] or a [*NetworkConstraintError], and beside it the
// destination is as it was given.
func (f *IPv6NetworkFormat) Append(dst []byte, p netip.Prefix) ([]byte, error) {
	f.check()
	if j := f.judgePrefix(p, true, true); !j.ok() {
		return dst, f.refuseWrite(p, j)
	}
	return appendNetwork(dst, p), nil
}

// AppendBits appends the network of the two halves of the address's 128 bits, the high first, and
// the prefix length, as [IPv6NetworkFormat.Append] does. A prefix length outside 0 to 128 is
// [TextReasonPrefixLength].
func (f *IPv6NetworkFormat) AppendBits(dst []byte, high, low uint64, prefixLength int) ([]byte, error) {
	return f.Append(dst, netip.PrefixFrom(ipv6Of(high, low), prefixLength))
}

// AppendString appends text as it is given, where [IPv6NetworkFormat.ParseString] reads it, and
// refuses it otherwise, as that read does, handing the refusal the caller's own string.
func (f *IPv6NetworkFormat) AppendString(dst []byte, text string) ([]byte, error) {
	if _, j := judgeIPv6Network(f, text, false); !j.ok() {
		if f.write == nil {
			return dst, f.networkError(j, 0)
		}
		return dst, f.refuseWriteOf(text, j)
	}
	return append(dst, text...), nil
}

// Writable reports whether [IPv6NetworkFormat.Append] writes the network. It allocates nothing and
// calls no refusal.
func (f *IPv6NetworkFormat) Writable(p netip.Prefix) bool {
	f.check()
	return f.judgePrefix(p, true, false).ok()
}

// WritableBits reports whether [IPv6NetworkFormat.AppendBits] writes the network of the parts.
func (f *IPv6NetworkFormat) WritableBits(high, low uint64, prefixLength int) bool {
	return f.Writable(netip.PrefixFrom(ipv6Of(high, low), prefixLength))
}

// WritableString reports whether [IPv6NetworkFormat.AppendString] writes text.
func (f *IPv6NetworkFormat) WritableString(text string) bool { return f.Valid(text) }

func (f *IPv6NetworkFormat) refuseWrite(p netip.Prefix, j judged) error {
	if f.write == nil {
		if j.kind == kindUnwritable {
			return &TextError{j.text}
		}
		return f.networkError(j, 0)
	}
	if j.kind == kindUnwritable {
		return answered(f.write.Unwritable(f, j.text), "IPv6NetworkWriteRefusal", "Unwritable")
	}
	return f.refuseWriteOf(networkTextOf(p), j)
}

func (f *IPv6NetworkFormat) refuseWriteOf(text string, j judged) error {
	const name = "IPv6NetworkWriteRefusal"
	switch j.kind {
	case kindConstraint:
		return answered(f.write.Constraint(text, f, j.constraint), name, "Constraint")
	case kindHostBits:
		return answered(f.write.HostBits(text, f, j.figure), name, "HostBits")
	case kindBound:
		return answered(f.write.Bound(text, f, j.constraint, j.figure, f.bound(j.constraint)), name,
			"Bound")
	}
	return answered(f.write.Syntax(text, f, j.reason, j.index), name, "Syntax")
}

func valueOfIPv6Network[V any](p netip.Prefix, value func(high, low uint64, prefixLength int) V) V {
	high, low := ipv6Halves(p.Addr().As16())
	return value(high, low, p.Bits())
}
