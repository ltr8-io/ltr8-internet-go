package internet

import (
	"net/netip"
	"strings"
	"unicode"

	identifier "ltr8.io/unicode-identifier"
	units "ltr8.io/unicode-units"
)

// Limits of a host name, which RFC 1035 section 2.3.4 sets and no option changes.
const (
	maxLabelOctets = 63
	maxNameOctets  = 253
	// maxULabelChars is the most characters a U-label can have and still make an A-label of 63
	// octets: "xn--" and a Punycode of at least one octet a character.
	maxULabelChars = 59
)

// labelFault judges one label, which is the span of text from start. It answers the label's A-label
// and U-label forms.
type labelForms struct{ ascii, unicode string }

func isMark(r rune) bool { return unicode.In(r, unicode.Mn, unicode.Mc, unicode.Me) }

func isLDH(c byte) bool { return 'a' <= c && c <= 'z' || '0' <= c && c <= '9' || c == '-' }

// uLabelFault runs the checks of a U-label, in the order the contract gives. at is where a
// refusal of the label's start stands; where whole is false the label is the text itself, and a
// character's refusal is at the character.
func uLabelFault(label string, at int, whole bool) refusal {
	// A label that NFKC_Casefold leaves as it is is in NFC, since the form is: the second question
	// is asked of a label that the first changes.
	stable := identifier.NFKCCasefold.Apply(label) == label
	if !stable && !identifier.NFC.IsNormalized(label) {
		return refusal{ReasonNotNFC, at}
	}
	l := runesOf(label)
	if len(l) >= 4 && l[2] == '-' && l[3] == '-' {
		return refusal{ReasonReservedHyphens, at + indexIf(whole, label, 2)}
	}
	if l[0] == '-' {
		return refusal{ReasonLabelHyphen, at}
	}
	if l[len(l)-1] == '-' {
		return refusal{ReasonLabelHyphen, at + indexIf(whole, label, len(l)-1)}
	}
	if l[0] != noChar && isMark(l[0]) {
		return refusal{ReasonLeadingCombiningMark, at}
	}
	if v := characterViolation(l, stable); v >= 0 {
		return refusal{ReasonCharacterNotPermitted, at + indexIf(whole, label, v)}
	}
	return refusal{}
}

// indexIf is the byte index of the n-th character of label, where whole, and 0 otherwise.
func indexIf(whole bool, label string, n int) int {
	if !whole {
		return 0
	}
	i := 0
	for ; n > 0; n-- {
		_, size := decode(label, i)
		i += size
	}
	return i
}

func judgeLabel(label string, start int) (labelForms, refusal) {
	// A label of ASCII is as many characters as octets. Another is labelForms by
	// ltr8-unicode-units, which counts each ill-formed subpart of UTF-8 as one and settles most
	// labels by their size.
	beyond := false
	for i := 0; i < len(label); i++ {
		if label[i] >= 0x80 {
			beyond = true
			break
		}
	}
	if beyond && units.LongerThanCodePoints(label, maxULabelChars) ||
		!beyond && len(label) > maxLabelOctets {
		return labelForms{}, refusal{ReasonLabelTooLong, start}
	}
	if !beyond {
		if strings.HasPrefix(label, "xn--") {
			points, f := decodePunycode(label[4:])
			if f.reason != "" {
				return labelForms{}, refusal{ReasonNotAnALabel, start}
			}
			ascii := true
			for _, r := range points {
				ascii = ascii && r < 0x80
			}
			if ascii {
				return labelForms{}, refusal{ReasonNotAnALabel, start}
			}
			u := string(points)
			if f := uLabelFault(u, start, false); f.reason != "" {
				return labelForms{}, f
			}
			return labelForms{label, u}, refusal{}
		}
		for i := 0; i < len(label); i++ {
			if !isLDH(label[i]) {
				return labelForms{}, refusal{ReasonLabelCharacter, start + i}
			}
		}
		if label[0] == '-' {
			return labelForms{}, refusal{ReasonLabelHyphen, start}
		}
		if label[len(label)-1] == '-' {
			return labelForms{}, refusal{ReasonLabelHyphen, start + len(label) - 1}
		}
		if len(label) >= 4 && label[2] == '-' && label[3] == '-' {
			return labelForms{}, refusal{ReasonReservedHyphens, start + 2}
		}
		return labelForms{label, label}, refusal{}
	}
	if f := uLabelFault(label, start, true); f.reason != "" {
		return labelForms{}, f
	}
	puny, f := encodePunycode(runesOf(label))
	if f.reason != "" || len("xn--")+len(puny) > maxLabelOctets {
		return labelForms{}, refusal{ReasonLabelTooLong, start}
	}
	return labelForms{"xn--" + puny, label}, refusal{}
}

func lowerASCII(s string) string {
	for i := 0; i < len(s); i++ {
		if 'A' <= s[i] && s[i] <= 'Z' {
			b := []byte(s)
			for j := i; j < len(b); j++ {
				if 'A' <= b[j] && b[j] <= 'Z' {
					b[j] += 'a' - 'A'
				}
			}
			return string(b)
		}
	}
	return s
}

// scanName reads a host name by RFC 1123 section 2.1 and IDNA2008, and answers its A-label and
// U-label forms, both in lower case. Where build is false it answers neither, and allocates
// nothing for a name of ASCII.
func scanName(text string, build bool) (ascii, uni string, f refusal) {
	if text == "" {
		return "", "", refusal{ReasonEmpty, 0}
	}
	if i := strings.IndexByte(text, '%'); i >= 0 {
		return "", "", refusal{ReasonPercentEncoded, i}
	}
	if text[len(text)-1] == '.' {
		return "", "", refusal{ReasonTrailingDot, len(text) - 1}
	}
	text = lowerASCII(text)
	lastStart := 0
	var lastU string
	rtl := false
	size := -1
	// A label of ASCII that is no A-label is its own two forms, and is not kept. The rest are kept
	// as they were labelForms, so that no label is labelForms twice.
	var kept []keptLabel
	for start := 0; start <= len(text); {
		end := strings.IndexByte(text[start:], '.')
		if end < 0 {
			end = len(text)
		} else {
			end += start
		}
		if end == start {
			return "", "", refusal{ReasonEmptyLabel, start}
		}
		j, f := judgeLabel(text[start:end], start)
		if f.reason != "" {
			return "", "", f
		}
		if j.ascii != text[start:end] || j.unicode != text[start:end] {
			kept = append(kept, keptLabel{start, end, j})
		}
		rtl = rtl || IDNAHasRightToLeft(j.unicode)
		lastStart, lastU = start, j.unicode
		size += 1 + len(j.ascii)
		start = end + 1
	}
	if r, _ := firstRune(lastU); unicode.Is(unicode.Nd, r) {
		return "", "", refusal{ReasonLastLabelDigit, lastStart}
	}
	if rtl {
		k := 0
		for start := 0; start <= len(text); {
			end := strings.IndexByte(text[start:], '.')
			if end < 0 {
				end = len(text)
			} else {
				end += start
			}
			u := text[start:end]
			if k < len(kept) && kept[k].start == start {
				u = kept[k].j.unicode
				k++
			}
			if bidiViolation(runesOf(u)) != 0 {
				return "", "", refusal{ReasonBidiRule, start}
			}
			start = end + 1
		}
	}
	if size > maxNameOctets {
		return "", "", refusal{ReasonNameTooLong, -1}
	}
	if !build {
		return "", "", refusal{}
	}
	var as, us strings.Builder
	as.Grow(size)
	k := 0
	for start := 0; start <= len(text); {
		end := strings.IndexByte(text[start:], '.')
		if end < 0 {
			end = len(text)
		} else {
			end += start
		}
		j := labelForms{text[start:end], text[start:end]}
		if k < len(kept) && kept[k].start == start {
			j = kept[k].j
			k++
		}
		if start > 0 {
			as.WriteByte('.')
			us.WriteByte('.')
		}
		as.WriteString(j.ascii)
		us.WriteString(j.unicode)
		start = end + 1
	}
	return as.String(), us.String(), refusal{}
}

// keptLabel is a label that is not its own two forms, and where it stands.
type keptLabel struct {
	start, end int
	j          labelForms
}

func firstRune(s string) (rune, int) {
	if s == "" {
		return noChar, 0
	}
	return decode(s, 0)
}

// A HostName is a host name read by RFC 1123 section 2.1 and IDNA2008, in lower case: its A-label
// form and its U-label form. Its zero value is no host name: both forms are empty, and it answers
// the empty text.
type HostName struct{ ascii, unicode string }

// Unicode is the name with each internationalized label as its U-label, which String is.
func (n HostName) Unicode() string { return n.unicode }

// ASCII is the name with each internationalized label as its A-label.
func (n HostName) ASCII() string { return n.ascii }

// String is Unicode.
func (n HostName) String() string { return n.unicode }

// IsZero reports whether n is the zero HostName, which is no host name.
func (n HostName) IsZero() bool { return n.ascii == "" }

// ParseHostName reads a host name. ASCII letters are folded to lower case first, and nothing else
// is mapped: UTS #46 is not applied. A label of ASCII is letters, digits and hyphens, an A-label
// where it begins "xn--"; a label beyond ASCII is a U-label of RFC 5892's code points. It refuses
// with a *HostSyntaxError. The name is labelForms by the Unicode of the Go that builds the program,
// and by ltr8-unicode-identifier's answers.
func ParseHostName(text string) (HostName, error) {
	a, u, f := scanName(text, true)
	if f.reason != "" {
		return HostName{}, &HostSyntaxError{f.reason, f.index}
	}
	return HostName{strings.Clone(a), strings.Clone(u)}, nil
}

// ValidHostName reports whether text is a host name.
func ValidHostName(text string) bool { _, _, f := scanName(text, false); return f.reason == "" }

func (n HostName) hasIDN() bool {
	for _, l := range strings.Split(n.ascii, ".") {
		if strings.HasPrefix(l, "xn--") {
			return true
		}
	}
	return false
}

// HostNameOptions are the options of a host name parser. A nil pointer is unset.
type HostNameOptions struct {
	// AllowIDN, where false, refuses a name with an A-label or a U-label. It is true where unset.
	AllowIDN *bool
}

// A HostNameParser reads host names held to options. Its zero value is the parser of no option.
type HostNameParser struct {
	_     [0]func()
	noIDN bool
}

// NewHostNameParser makes a parser of the options. It cannot refuse them, and answers a nil error.
func NewHostNameParser(o HostNameOptions) (HostNameParser, error) {
	return HostNameParser{noIDN: o.AllowIDN != nil && !*o.AllowIDN}, nil
}

// Options answers the options the parser was made from, a default as unset.
func (p HostNameParser) Options() HostNameOptions {
	if p.noIDN {
		f := false
		return HostNameOptions{AllowIDN: &f}
	}
	return HostNameOptions{}
}

// Equal reports whether two parsers are made of the same options, once resolved.
func (p HostNameParser) Equal(o HostNameParser) bool { return p.noIDN == o.noIDN }

// Violation names the constraint that a name breaks, AllowIDN, and whether it breaks one. The zero
// HostName breaks NotAValue.
func (p HostNameParser) Violation(n HostName) (Constraint, bool) {
	switch {
	case n.IsZero():
		return ConstraintNotAValue, true
	case p.noIDN && n.hasIDN():
		return ConstraintAllowIDN, true
	}
	return "", false
}

// Parse reads a host name and holds it to the options. It refuses with a *HostSyntaxError, or a
// *HostNameConstraintError.
func (p HostNameParser) Parse(text string) (HostName, error) {
	n, err := ParseHostName(text)
	if err != nil {
		return HostName{}, err
	}
	if c, bad := p.Violation(n); bad {
		return HostName{}, &HostNameConstraintError{c}
	}
	return n, nil
}

// Valid reports whether the parser reads text.
func (p HostNameParser) Valid(text string) bool { _, err := p.Parse(text); return err == nil }

// A Host is a host name, an IPv4 address or an IPv6 address. Its zero value is no host.
type Host struct {
	name HostName
	addr netip.Addr
}

// Name is the host as a name, and whether it is one.
func (h Host) Name() (HostName, bool) { return h.name, !h.name.IsZero() }

// Addr is the host as an address, and whether it is one. An IPv6 address is one for which Is6
// holds.
func (h Host) Addr() (netip.Addr, bool) { return h.addr, h.addr.IsValid() }

// IsZero reports whether h is the zero Host, which is no host.
func (h Host) IsZero() bool { return h.name.IsZero() && !h.addr.IsValid() }

// String is the name's Unicode form, or the address's text without brackets. The zero Host's is
// empty.
func (h Host) String() string {
	if h.addr.IsValid() {
		return h.addr.String()
	}
	return h.name.unicode
}

// HostOfName makes a Host of a name. It answers an error for the zero HostName.
func HostOfName(n HostName) (Host, error) {
	if n.IsZero() {
		return Host{}, &notAValueError{"the host name"}
	}
	return Host{name: n}, nil
}

// HostOfAddr makes a Host of an address. It answers an error for the zero Addr and for an address
// with a zone.
func HostOfAddr(a netip.Addr) (Host, error) {
	if !a.IsValid() || a.Zone() != "" {
		return Host{}, &notAValueError{"the address"}
	}
	return Host{addr: a}, nil
}

func scanHost(text string) (Host, refusal) {
	if text != "" && (text[0] == '[' || strings.IndexByte(text, ':') >= 0) {
		return scanHostV6(text)
	}
	if v4, r := scanIPv4(text); r.reason == "" {
		return Host{addr: netip.AddrFrom4(v4)}, refusal{}
	} else if text != "" && onlyDigitsAndDots(text) {
		return Host{}, refusal{ReasonNotIPv4, r.index}
	}
	a, u, f := scanName(text, true)
	if f.reason != "" {
		return Host{}, f
	}
	return Host{name: HostName{strings.Clone(a), strings.Clone(u)}}, refusal{}
}

func onlyDigitsAndDots(s string) bool {
	for i := 0; i < len(s); i++ {
		if !isDigit(s[i]) && s[i] != '.' {
			return false
		}
	}
	return true
}

func scanHostV6(text string) (Host, refusal) {
	if i := strings.IndexByte(text, '%'); i >= 0 {
		return Host{}, refusal{ReasonZoneIdentifier, i}
	}
	body, offset := text, 0
	closed := -1
	if text[0] == '[' {
		offset = 1
		closed = strings.IndexByte(text, ']')
		if closed < 0 {
			body = text[1:]
		} else {
			body = text[1:closed]
		}
	}
	o, r := scanIPv6(body)
	if r.reason != "" {
		return Host{}, refusal{ReasonNotIPv6, r.index + offset}
	}
	if text[0] == '[' && (closed < 0 || closed+1 < len(text)) {
		if closed < 0 {
			return Host{}, refusal{ReasonNotIPv6, len(text)}
		}
		return Host{}, refusal{ReasonNotIPv6, closed + 1}
	}
	return Host{addr: netip.AddrFrom16(o)}, refusal{}
}

// ParseHost reads a host: a text that begins "[" or holds ":" is an IPv6 address, bracketed or
// bare; otherwise an IPv4 address; otherwise, where it is digits and dots, it is refused as no IPv4
// address; otherwise a host name. A zone identifier is refused. It refuses with a *HostSyntaxError.
func ParseHost(text string) (Host, error) {
	h, f := scanHost(text)
	if f.reason != "" {
		return Host{}, &HostSyntaxError{f.reason, f.index}
	}
	return h, nil
}

// ValidHost reports whether text is a host.
func ValidHost(text string) bool { _, f := scanHost(text); return f.reason == "" }
