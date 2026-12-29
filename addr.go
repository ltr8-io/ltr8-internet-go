package internet

import (
	"net/netip"
	"slices"
	"strconv"
)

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

func contains(list []netip.Prefix, a netip.Addr) bool {
	for _, p := range list {
		if p.Masked().Contains(a) {
			return true
		}
	}
	return false
}

// Networks.

func scanNetwork[T text](text T, v6 bool) (netip.Prefix, refusal) {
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
	if len(digits) == 0 {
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

// EUIs.

func scanEUI[T text](text T, n int) ([8]byte, refusal) {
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
