package internet

import (
	"net/netip"
	"strings"
	"unicode"

	identifier "github.com/ltr8-io/ltr8-unicode-identifier-go"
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
type judged struct{ ascii, unicode string }

func isMark(r rune) bool { return unicode.In(r, unicode.Mn, unicode.Mc, unicode.Me) }

func isLDH(c byte) bool { return 'a' <= c && c <= 'z' || '0' <= c && c <= '9' || c == '-' }

// uLabelFault runs the checks of a U-label, in the order the contract gives. at is where a
// refusal of the label's start stands; where whole is false the label is the text itself, and a
// character's refusal is at the character.
func uLabelFault(label string, at int, whole bool) *refusal {
	if !identifier.NFC.IsNormalized(label) {
		return &refusal{NotNFC, at}
	}
	l := runesOf(label)
	if len(l) >= 4 && l[2] == '-' && l[3] == '-' {
		return &refusal{ReservedHyphens, at + indexIf(whole, label, 2)}
	}
	if l[0] == '-' {
		return &refusal{LabelHyphen, at}
	}
	if l[len(l)-1] == '-' {
		return &refusal{LabelHyphen, at + indexIf(whole, label, len(l)-1)}
	}
	if l[0] != noChar && isMark(l[0]) {
		return &refusal{LeadingCombiningMark, at}
	}
	if v := characterViolation(l); v >= 0 {
		return &refusal{CharacterNotPermitted, at + indexIf(whole, label, v)}
	}
	return nil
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

func judgeLabel(label string, start int) (judged, *refusal) {
	chars, beyond := 0, false
	for i := 0; i < len(label); chars++ {
		r, n := decode(label, i)
		if r == noChar || r >= 0x80 {
			beyond = true
		}
		i += n
	}
	if chars > maxLabelOctets || beyond && chars > maxULabelChars {
		return judged{}, &refusal{LabelTooLong, start}
	}
	if !beyond {
		if strings.HasPrefix(label, "xn--") {
			points, f := decodePunycode(label[4:])
			if f != nil {
				return judged{}, &refusal{NotAnALabel, start}
			}
			ascii := true
			for _, r := range points {
				ascii = ascii && r < 0x80
			}
			if ascii {
				return judged{}, &refusal{NotAnALabel, start}
			}
			if back, f := encodePunycode(points); f != nil || back != label[4:] {
				return judged{}, &refusal{NotAnALabel, start}
			}
			u := string(points)
			if f := uLabelFault(u, start, false); f != nil {
				return judged{}, f
			}
			return judged{label, u}, nil
		}
		for i := 0; i < len(label); i++ {
			if !isLDH(label[i]) {
				return judged{}, &refusal{LabelCharacter, start + i}
			}
		}
		if label[0] == '-' {
			return judged{}, &refusal{LabelHyphen, start}
		}
		if label[len(label)-1] == '-' {
			return judged{}, &refusal{LabelHyphen, start + len(label) - 1}
		}
		if len(label) >= 4 && label[2] == '-' && label[3] == '-' {
			return judged{}, &refusal{ReservedHyphens, start + 2}
		}
		return judged{label, label}, nil
	}
	if f := uLabelFault(label, start, true); f != nil {
		return judged{}, f
	}
	puny, f := encodePunycode(runesOf(label))
	if f != nil || len("xn--")+len(puny) > maxLabelOctets {
		return judged{}, &refusal{LabelTooLong, start}
	}
	return judged{"xn--" + puny, label}, nil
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
// U-label forms, both in lower case.
func scanName(text string) (ascii, uni string, f *refusal) {
	if text == "" {
		return "", "", &refusal{Empty, 0}
	}
	if i := strings.IndexByte(text, '%'); i >= 0 {
		return "", "", &refusal{PercentEncoded, i}
	}
	if text[len(text)-1] == '.' {
		return "", "", &refusal{TrailingDot, len(text) - 1}
	}
	text = lowerASCII(text)
	var as, us strings.Builder
	lastStart := 0
	var lastU string
	var labels []judged
	var starts []int
	rtl := false
	for start := 0; start <= len(text); {
		end := strings.IndexByte(text[start:], '.')
		if end < 0 {
			end = len(text)
		} else {
			end += start
		}
		if end == start {
			return "", "", &refusal{EmptyLabel, start}
		}
		j, f := judgeLabel(text[start:end], start)
		if f != nil {
			return "", "", f
		}
		labels = append(labels, j)
		starts = append(starts, start)
		rtl = rtl || IDNAHasRightToLeft(j.unicode)
		lastStart, lastU = start, j.unicode
		start = end + 1
	}
	if r, _ := firstRune(lastU); unicode.Is(unicode.Nd, r) {
		return "", "", &refusal{LastLabelDigit, lastStart}
	}
	if rtl {
		for k, j := range labels {
			if bidiViolation(runesOf(j.unicode)) != 0 {
				return "", "", &refusal{BidiRule, starts[k]}
			}
		}
	}
	size := len(labels) - 1
	for k, j := range labels {
		if k > 0 {
			as.WriteByte('.')
			us.WriteByte('.')
		}
		as.WriteString(j.ascii)
		us.WriteString(j.unicode)
		size += len(j.ascii)
	}
	if size > maxNameOctets {
		return "", "", &refusal{NameTooLong, -1}
	}
	return as.String(), us.String(), nil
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

// ParseHostName reads a host name. ASCII letters are folded to lower case first, and nothing else is
// mapped: UTS #46 is not applied. A label of ASCII is letters, digits and hyphens, an A-label where
// it begins "xn--"; a label beyond ASCII is a U-label of RFC 5892's code points. It refuses with a
// *HostParseError. The name is judged by the Unicode of the Go that builds the program, and by
// ltr8-unicode-identifier's answers.
func ParseHostName(text string) (HostName, error) {
	a, u, f := scanName(text)
	if f != nil {
		return HostName{}, &HostParseError{f.reason, f.index}
	}
	return HostName{strings.Clone(a), strings.Clone(u)}, nil
}

// ValidHostName reports whether text is a host name.
func ValidHostName(text string) bool { _, _, f := scanName(text); return f == nil }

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
		return NotAValue, true
	case p.noIDN && n.hasIDN():
		return AllowIDN, true
	}
	return "", false
}

// Parse reads a host name and holds it to the options. It refuses with a *HostParseError, or a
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

func scanHost(text string) (Host, *refusal) {
	if text != "" && (text[0] == '[' || strings.IndexByte(text, ':') >= 0) {
		return scanHostV6(text)
	}
	if v4, r := scanIPv4(text); r == nil {
		return Host{addr: netip.AddrFrom4(v4)}, nil
	} else if text != "" && onlyDigitsAndDots(text) {
		return Host{}, &refusal{NotIPv4, r.index}
	}
	a, u, f := scanName(text)
	if f != nil {
		return Host{}, f
	}
	return Host{name: HostName{strings.Clone(a), strings.Clone(u)}}, nil
}

func onlyDigitsAndDots(s string) bool {
	for i := 0; i < len(s); i++ {
		if !isDigit(s[i]) && s[i] != '.' {
			return false
		}
	}
	return true
}

func scanHostV6(text string) (Host, *refusal) {
	if i := strings.IndexByte(text, '%'); i >= 0 {
		return Host{}, &refusal{ZoneIdentifier, i}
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
	if r != nil {
		return Host{}, &refusal{NotIPv6, r.index + offset}
	}
	if text[0] == '[' && (closed < 0 || closed+1 < len(text)) {
		if closed < 0 {
			return Host{}, &refusal{NotIPv6, len(text)}
		}
		return Host{}, &refusal{NotIPv6, closed + 1}
	}
	return Host{addr: netip.AddrFrom16(o)}, nil
}

// ParseHost reads a host: a text that begins "[" or holds ":" is an IPv6 address, bracketed or bare;
// otherwise an IPv4 address; otherwise, where it is digits and dots, it is refused as no IPv4
// address; otherwise a host name. A zone identifier is refused. It refuses with a *HostParseError.
func ParseHost(text string) (Host, error) {
	h, f := scanHost(text)
	if f != nil {
		return Host{}, &HostParseError{f.reason, f.index}
	}
	return h, nil
}

// ValidHost reports whether text is a host.
func ValidHost(text string) bool { _, f := scanHost(text); return f == nil }
