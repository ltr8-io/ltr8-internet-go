package internet

import (
	"net/netip"
	"slices"
	"strconv"
)

// ParseIPv4 reads an IPv4 address in RFC 3986's dotted quad: four dec-octets with no leading zero.
// It refuses with an *AddressSyntaxError, and answers the zero Addr beside it.
func ParseIPv4(text string) (netip.Addr, error) {
	quad, r := scanIPv4(text)
	if r.reason != "" {
		return netip.Addr{}, &AddressSyntaxError{r.reason, r.index}
	}
	return netip.AddrFrom4(quad), nil
}

// ParseIPv6 reads an IPv6 address in RFC 4291 section 2.2's text forms, with no zone. It refuses
// with an *AddressSyntaxError, and answers the zero Addr beside it. An address with an IPv4 address
// in its last 32 bits under ::ffff:0:0/96 is an Addr for which Is4In6 holds.
func ParseIPv6(text string) (netip.Addr, error) {
	octets, r := scanIPv6(text)
	if r.reason != "" {
		return netip.Addr{}, &AddressSyntaxError{r.reason, r.index}
	}
	return netip.AddrFrom16(octets), nil
}

// ValidIPv4 reports whether text is an IPv4 address. It allocates nothing.
func ValidIPv4(text string) bool { _, r := scanIPv4(text); return r.reason == "" }

// ValidIPv6 reports whether text is an IPv6 address. It allocates nothing.
func ValidIPv6(text string) bool { _, r := scanIPv6(text); return r.reason == "" }

// errNotAValue is what the writes answer for a value that is no address or network of the library:
// the zero value, or an address with a zone.
type notAValueError struct{ what string }

func (e *notAValueError) Error() string {
	return "internet: " + e.what + " is the zero value or has a zone"
}

// AddrText writes an address as the library reads it: the dotted quad, or RFC 5952 section 4's
// text, with the dotted quad under ::ffff:0:0/96 alone. It answers an error for the zero Addr and
// for one with a zone, which no format here holds.
func AddrText(a netip.Addr) (string, error) {
	if !a.IsValid() || a.Zone() != "" {
		return "", &notAValueError{"the address"}
	}
	return a.String(), nil
}

// NetworkText writes a network as its address's text, "/", and its length. It answers an error for
// the zero Prefix and for one whose address has a zone.
func NetworkText(p netip.Prefix) (string, error) {
	if !p.IsValid() || p.Addr().Zone() != "" {
		return "", &notAValueError{"the network"}
	}
	return p.Addr().String() + "/" + strconv.Itoa(p.Bits()), nil
}

// NetworkContains reports whether inner lies wholly inside outer: the same family, a prefix as long
// or longer, and its address inside outer. Host bits mean nothing. A network of the other family,
// and the zero Prefix, are inside none; an IPv4-mapped IPv6 network is of IPv6.
func NetworkContains(outer, inner netip.Prefix) bool {
	return outer.IsValid() && inner.IsValid() && outer.Addr().BitLen() == inner.Addr().BitLen() &&
		inner.Bits() >= outer.Bits() && outer.Contains(inner.Addr())
}

// NetworkHalves answers the two networks of one more bit of prefix that p is made of, the lower
// first, each with no host bit set. It answers false for the zero Prefix and for a network of the
// family's width, which is one address and has no halves.
func NetworkHalves(p netip.Prefix) (lower, upper netip.Prefix, ok bool) {
	if !p.IsValid() || p.Bits() == p.Addr().BitLen() {
		return netip.Prefix{}, netip.Prefix{}, false
	}
	lo := p.Masked()
	octets := lo.Addr().As16()
	// The bit that p's prefix leaves, counted in the 128 bits of As16.
	bit := p.Bits() + 128 - p.Addr().BitLen()
	octets[bit>>3] |= 0x80 >> (bit & 7)
	hi := netip.AddrFrom16(octets)
	if p.Addr().Is4() {
		hi = hi.Unmap()
	}
	return netip.PrefixFrom(lo.Addr(), p.Bits()+1), netip.PrefixFrom(hi, p.Bits()+1), true
}

// AddressOptions are the options of an address parser. A nil list is unset and admits everything;
// one that is empty and not nil admits nothing, and is refused.
type AddressOptions struct {
	// Within admits an address inside one of these networks.
	Within []netip.Prefix
	// Excluding admits an address inside none of them.
	Excluding []netip.Prefix
}

// An IPv4Parser reads IPv4 addresses held to options. Its zero value is the parser of no option.
type IPv4Parser struct {
	_ [0]func()
	addressRules
}

// An IPv6Parser reads IPv6 addresses held to options. Its zero value is the parser of no option.
type IPv6Parser struct {
	_ [0]func()
	addressRules
}

type addressRules struct{ within, excluding []netip.Prefix }

// sortedSet answers the list as a set, in order, with no repeat, copied.
func sortedSet(list []netip.Prefix) []netip.Prefix {
	if list == nil {
		return nil
	}
	out := slices.Clone(list)
	slices.SortFunc(out, func(a, b netip.Prefix) int {
		if c := a.Addr().Compare(b.Addr()); c != 0 {
			return c
		}
		return a.Bits() - b.Bits()
	})
	return slices.Compact(out)
}

func checkNetworks(list []netip.Prefix, v6 bool, name string) error {
	if list != nil && len(list) == 0 && name == "Within" {
		return &OptionError{name}
	}
	for _, p := range list {
		if !p.IsValid() || p.Addr().Zone() != "" || p.Addr().Is6() != v6 {
			return &OptionError{name}
		}
	}
	return nil
}

func makeAddressRules(o AddressOptions, v6 bool) (addressRules, error) {
	if err := checkNetworks(o.Within, v6, "Within"); err != nil {
		return addressRules{}, err
	}
	if err := checkNetworks(o.Excluding, v6, "Excluding"); err != nil {
		return addressRules{}, err
	}
	return addressRules{sortedSet(o.Within), sortedSet(o.Excluding)}, nil
}

// NewIPv4Parser makes a parser of the options, or refuses them with an *OptionError that names the
// first field that admits nothing: an empty Within, or a network of IPv6 or the zero Prefix.
func NewIPv4Parser(o AddressOptions) (IPv4Parser, error) {
	r, err := makeAddressRules(o, false)
	if err != nil {
		return IPv4Parser{}, err
	}
	return IPv4Parser{addressRules: r}, nil
}

// NewIPv6Parser is NewIPv4Parser for IPv6, whose networks are of IPv6.
func NewIPv6Parser(o AddressOptions) (IPv6Parser, error) {
	r, err := makeAddressRules(o, true)
	if err != nil {
		return IPv6Parser{}, err
	}
	return IPv6Parser{addressRules: r}, nil
}

func contains(list []netip.Prefix, a netip.Addr) bool {
	for _, p := range list {
		if p.Masked().Contains(a) {
			return true
		}
	}
	return false
}

func (r addressRules) violation(a netip.Addr, v6 bool) (Constraint, bool) {
	if !a.IsValid() || a.Zone() != "" || a.Is6() != v6 {
		return ConstraintNotAValue, true
	}
	if r.within != nil && !contains(r.within, a) {
		return ConstraintWithin, true
	}
	if contains(r.excluding, a) {
		return ConstraintExcluding, true
	}
	return "", false
}

func (r addressRules) options() AddressOptions {
	return AddressOptions{slices.Clone(r.within), slices.Clone(r.excluding)}
}

func (r addressRules) equal(o addressRules) bool {
	return slices.Equal(r.within, o.within) && slices.Equal(r.excluding, o.excluding) &&
		(r.within == nil) == (o.within == nil)
}

// Violation names the constraint that an address breaks, Within before Excluding, and whether there
// is one. A value that is no IPv4 address, the zero Addr, one with a zone or an IPv6 one, breaks
// NotAValue.
func (p IPv4Parser) Violation(a netip.Addr) (Constraint, bool) { return p.violation(a, false) }

// Violation is IPv4Parser.Violation for IPv6.
func (p IPv6Parser) Violation(a netip.Addr) (Constraint, bool) { return p.violation(a, true) }

// Options answers the options the parser was made from, as a set in order, copied.
func (p IPv4Parser) Options() AddressOptions { return p.options() }

// Options answers the options the parser was made from, as a set in order, copied.
func (p IPv6Parser) Options() AddressOptions { return p.options() }

// Equal reports whether two parsers are made of the same options, once resolved.
func (p IPv4Parser) Equal(o IPv4Parser) bool { return p.equal(o.addressRules) }

// Equal reports whether two parsers are made of the same options, once resolved.
func (p IPv6Parser) Equal(o IPv6Parser) bool { return p.equal(o.addressRules) }

// Parse reads an IPv4 address, and holds it to the options. It refuses with an
// *AddressSyntaxError, or with an *AddressConstraintError that names the option.
func (p IPv4Parser) Parse(text string) (netip.Addr, error) {
	a, err := ParseIPv4(text)
	if err != nil {
		return netip.Addr{}, err
	}
	if c, bad := p.violation(a, false); bad {
		return netip.Addr{}, &AddressConstraintError{c}
	}
	return a, nil
}

// Parse reads an IPv6 address, and holds it to the options.
func (p IPv6Parser) Parse(text string) (netip.Addr, error) {
	a, err := ParseIPv6(text)
	if err != nil {
		return netip.Addr{}, err
	}
	if c, bad := p.violation(a, true); bad {
		return netip.Addr{}, &AddressConstraintError{c}
	}
	return a, nil
}

// Valid reports whether the parser reads text.
func (p IPv4Parser) Valid(text string) bool { _, err := p.Parse(text); return err == nil }

// Valid reports whether the parser reads text.
func (p IPv6Parser) Valid(text string) bool { _, err := p.Parse(text); return err == nil }

// Networks.

func scanNetwork(text string, v6 bool) (netip.Prefix, refusal) {
	slash := -1
	for i := 0; i < len(text); i++ {
		if text[i] == '/' {
			if slash >= 0 {
				return netip.Prefix{}, refusal{ReasonSlash, i}
			}
			slash = i
		}
	}
	if slash < 0 {
		return netip.Prefix{}, refusal{ReasonSlash, len(text)}
	}
	digits := text[slash+1:]
	if digits == "" {
		return netip.Prefix{}, refusal{ReasonPrefixLength, len(text)}
	}
	length := 0
	for i := 0; i < len(digits); i++ {
		c := digits[i]
		if !isDigit(c) || i == 3 {
			return netip.Prefix{}, refusal{ReasonPrefixLength, slash + 1 + i}
		}
		if i == 1 && digits[0] == '0' {
			return netip.Prefix{}, refusal{ReasonPrefixLength, slash + 1 + i}
		}
		length = length*10 + int(c-'0')
	}
	width := 32
	if v6 {
		width = 128
	}
	if length > width {
		return netip.Prefix{}, refusal{ReasonPrefixAboveWidth, slash + 1}
	}
	var a netip.Addr
	var r refusal
	if v6 {
		var o [16]byte
		o, r = scanIPv6(text[:slash])
		a = netip.AddrFrom16(o)
	} else {
		var o [4]byte
		o, r = scanIPv4(text[:slash])
		a = netip.AddrFrom4(o)
	}
	if r.reason != "" {
		return netip.Prefix{}, refusal{ReasonAddress, r.index}
	}
	return netip.PrefixFrom(a, length), refusal{}
}

// ParseIPv4Network reads an IPv4 network, RFC 4632's dotted quad, "/" and a length of one to three
// digits with no leading zero, at most 32. The host bits are kept. It refuses with a
// *NetworkSyntaxError.
func ParseIPv4Network(text string) (netip.Prefix, error) {
	p, r := scanNetwork(text, false)
	if r.reason != "" {
		return netip.Prefix{}, &NetworkSyntaxError{r.reason, r.index}
	}
	return p, nil
}

// ParseIPv6Network reads an IPv6 network, RFC 4291 section 2.3's address, "/" and a length of at
// most 128. The host bits are kept. It refuses with a *NetworkSyntaxError.
func ParseIPv6Network(text string) (netip.Prefix, error) {
	p, r := scanNetwork(text, true)
	if r.reason != "" {
		return netip.Prefix{}, &NetworkSyntaxError{r.reason, r.index}
	}
	return p, nil
}

// ValidIPv4Network reports whether text is an IPv4 network. It allocates nothing.
func ValidIPv4Network(text string) bool { _, r := scanNetwork(text, false); return r.reason == "" }

// ValidIPv6Network reports whether text is an IPv6 network. It allocates nothing.
func ValidIPv6Network(text string) bool { _, r := scanNetwork(text, true); return r.reason == "" }

// NetworkOptions are the options of a network parser. A nil pointer is unset. A nil list is unset
// and admits everything; one that is empty and not nil admits nothing, and is refused.
type NetworkOptions struct {
	// MinPrefix admits a prefix length of at least this, in 0 to the family's width.
	MinPrefix *int
	// MaxPrefix admits a prefix length of at most this, in 0 to the family's width.
	MaxPrefix *int
	// Within admits a subnet of one of these networks.
	Within []netip.Prefix
	// Excluding admits a network that overlaps none of them.
	Excluding []netip.Prefix
}

type networkRules struct {
	min, max          int // the bound plus 1, and 0 where unset
	within, excluding []netip.Prefix
}

// An IPv4NetworkParser reads IPv4 networks whose host bits are zero, held to options. Its zero
// value is the parser of no option, which holds the rule alone.
type IPv4NetworkParser struct {
	_ [0]func()
	networkRules
}

// An IPv6NetworkParser reads IPv6 networks whose host bits are zero, held to options.
type IPv6NetworkParser struct {
	_ [0]func()
	networkRules
}

func makeNetworkRules(o NetworkOptions, v6 bool) (networkRules, error) {
	width := 32
	if v6 {
		width = 128
	}
	var r networkRules
	for _, b := range []struct {
		name string
		v    *int
		dst  *int
		dflt int
	}{{"MinPrefix", o.MinPrefix, &r.min, 0}, {"MaxPrefix", o.MaxPrefix, &r.max, width}} {
		if b.v == nil {
			continue
		}
		if *b.v < 0 || *b.v > width {
			return networkRules{}, &OptionError{b.name}
		}
		if *b.v != b.dflt {
			*b.dst = *b.v + 1
		}
	}
	lo, hi := max(r.min-1, 0), width
	if r.max > 0 {
		hi = r.max - 1
	}
	if lo > hi {
		return networkRules{}, &OptionError{"MinPrefix"}
	}
	if err := checkNetworks(o.Within, v6, "Within"); err != nil {
		return networkRules{}, err
	}
	if err := checkNetworks(o.Excluding, v6, "Excluding"); err != nil {
		return networkRules{}, err
	}
	r.within, r.excluding = sortedSet(o.Within), sortedSet(o.Excluding)
	return r, nil
}

// NewIPv4NetworkParser makes a parser of the options, or refuses them with an *OptionError that
// names the first field at fault: a prefix length outside 0 to 32, MinPrefix above MaxPrefix, a
// list that is empty (Within), or a network that is of IPv6 or the zero Prefix.
func NewIPv4NetworkParser(o NetworkOptions) (IPv4NetworkParser, error) {
	r, err := makeNetworkRules(o, false)
	if err != nil {
		return IPv4NetworkParser{}, err
	}
	return IPv4NetworkParser{networkRules: r}, nil
}

// NewIPv6NetworkParser is NewIPv4NetworkParser for IPv6, whose lengths are 0 to 128.
func NewIPv6NetworkParser(o NetworkOptions) (IPv6NetworkParser, error) {
	r, err := makeNetworkRules(o, true)
	if err != nil {
		return IPv6NetworkParser{}, err
	}
	return IPv6NetworkParser{networkRules: r}, nil
}

func (r networkRules) violation(p netip.Prefix, v6 bool) (Constraint, bool) {
	if !p.IsValid() || p.Addr().Zone() != "" || p.Addr().Is6() != v6 {
		return ConstraintNotAValue, true
	}
	if p.Masked().Addr() != p.Addr() {
		return ConstraintZeroHostBits, true
	}
	if r.min > 0 && p.Bits() < r.min-1 {
		return ConstraintMinPrefix, true
	}
	if r.max > 0 && p.Bits() > r.max-1 {
		return ConstraintMaxPrefix, true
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
			return ConstraintWithin, true
		}
	}
	for _, x := range r.excluding {
		if x.Masked().Overlaps(p.Masked()) {
			return ConstraintExcluding, true
		}
	}
	return "", false
}

func (r networkRules) options(v6 bool) NetworkOptions {
	o := NetworkOptions{Within: slices.Clone(r.within), Excluding: slices.Clone(r.excluding)}
	if r.min > 0 {
		v := r.min - 1
		o.MinPrefix = &v
	}
	if r.max > 0 {
		v := r.max - 1
		o.MaxPrefix = &v
	}
	return o
}

func (r networkRules) equal(o networkRules) bool {
	return r.min == o.min && r.max == o.max && slices.Equal(r.within, o.within) &&
		slices.Equal(r.excluding, o.excluding) && (r.within == nil) == (o.within == nil)
}

// Violation names the constraint that a network breaks, ZeroHostBits first and then the options in
// the order of their fields, and whether there is one. A value that is no IPv4 network breaks
// NotAValue.
func (p IPv4NetworkParser) Violation(n netip.Prefix) (Constraint, bool) {
	return p.violation(n, false)
}

// Violation is IPv4NetworkParser.Violation for IPv6.
func (p IPv6NetworkParser) Violation(n netip.Prefix) (Constraint, bool) {
	return p.violation(n, true)
}

// Options answers the options the parser was made from, with a default as unset, copied.
func (p IPv4NetworkParser) Options() NetworkOptions { return p.options(false) }

// Options answers the options the parser was made from, with a default as unset, copied.
func (p IPv6NetworkParser) Options() NetworkOptions { return p.options(true) }

// Equal reports whether two parsers are made of the same options, once resolved.
func (p IPv4NetworkParser) Equal(o IPv4NetworkParser) bool { return p.equal(o.networkRules) }

// Equal reports whether two parsers are made of the same options, once resolved.
func (p IPv6NetworkParser) Equal(o IPv6NetworkParser) bool { return p.equal(o.networkRules) }

func (r networkRules) parse(text string, v6 bool) (netip.Prefix, error) {
	p, rf := scanNetwork(text, v6)
	if rf.reason != "" {
		return netip.Prefix{}, &NetworkSyntaxError{rf.reason, rf.index}
	}
	if c, bad := r.violation(p, v6); bad {
		return netip.Prefix{}, &NetworkConstraintError{c}
	}
	return p, nil
}

// Parse reads an IPv4 network whose bits past its prefix are zero, and holds it to the options.
// It refuses with a *NetworkSyntaxError, or with a *NetworkConstraintError that names ZeroHostBits
// or the option.
func (p IPv4NetworkParser) Parse(text string) (netip.Prefix, error) { return p.parse(text, false) }

// Parse is IPv4NetworkParser.Parse for IPv6.
func (p IPv6NetworkParser) Parse(text string) (netip.Prefix, error) { return p.parse(text, true) }

// Valid reports whether the parser reads text.
func (p IPv4NetworkParser) Valid(text string) bool { _, err := p.Parse(text); return err == nil }

// Valid reports whether the parser reads text.
func (p IPv6NetworkParser) Valid(text string) bool { _, err := p.Parse(text); return err == nil }

// EUIs.

func scanEUI(text string, n int) ([8]byte, refusal) {
	var out [8]byte
	form := 3*n - 1
	var sep byte
	for i := 0; i < len(text) && i < form; i++ {
		c := text[i]
		if i%3 == 2 {
			if i == 2 && c != '-' && c != ':' || i != 2 && c != sep {
				return out, refusal{ReasonSeparator, i}
			}
			sep = c
			continue
		}
		if hexValue(c) < 0 {
			return out, refusal{ReasonDigit, i}
		}
		if i%3 == 0 {
			out[i/3] = byte(hexValue(c) << 4)
		} else {
			out[i/3] |= byte(hexValue(c))
		}
	}
	if len(text) < form {
		return out, refusal{ReasonLength, len(text)}
	}
	if len(text) > form {
		return out, refusal{ReasonLength, form}
	}
	return out, refusal{}
}

// ParseEUI48 reads an EUI-48: six octets of two hexadecimal digits in either case, separated by
// "-" throughout or by ":" throughout. It refuses with an *EUISyntaxError.
func ParseEUI48(text string) ([6]byte, error) {
	o, r := scanEUI(text, 6)
	if r.reason != "" {
		return [6]byte{}, &EUISyntaxError{r.reason, r.index}
	}
	return [6]byte(o[:6]), nil
}

// ParseEUI64 reads an EUI-64 as ParseEUI48 reads an EUI-48, with eight octets.
func ParseEUI64(text string) ([8]byte, error) {
	o, r := scanEUI(text, 8)
	if r.reason != "" {
		return [8]byte{}, &EUISyntaxError{r.reason, r.index}
	}
	return o, nil
}

// ValidEUI48 reports whether text is an EUI-48.
func ValidEUI48(text string) bool { _, r := scanEUI(text, 6); return r.reason == "" }

// ValidEUI64 reports whether text is an EUI-64.
func ValidEUI64(text string) bool { _, r := scanEUI(text, 8); return r.reason == "" }

const upperHex = "0123456789ABCDEF"

func euiText(o []byte) string {
	b := make([]byte, 0, 3*len(o))
	for i, c := range o {
		if i > 0 {
			b = append(b, '-')
		}
		b = append(b, upperHex[c>>4], upperHex[c&15])
	}
	return string(b)
}

// EUI48Text writes an EUI-48 in RFC 9542 section 1.1's form: two upper-case hexadecimal digits an
// octet, separated by "-".
func EUI48Text(o [6]byte) string { return euiText(o[:]) }

// EUI64Text writes an EUI-64 in RFC 9542 section 1.1's form.
func EUI64Text(o [8]byte) string { return euiText(o[:]) }
