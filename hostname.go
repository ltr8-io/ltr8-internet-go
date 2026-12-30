package internet

import (
	"net/netip"
	"strings"
	"unicode"

	identifier "ltr8.io/unicode-identifier"
)

// Limits of a host name, which RFC 1035 section 2.3.4 sets and no option changes.
const (
	maxLabelOctets = 63
	maxNameOctets  = 253
	// maxULabelChars is the most characters a U-label can have and still make an A-label of 63
	// octets: "xn--" and a Punycode of at least one octet a character.
	maxULabelChars = 59
)

// labelForms are a label's A-label and U-label forms.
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

// judgeLabel judges one label, the span of text from start, and answers its A-label and U-label
// forms. A label of letters, digits and hyphens is plain, its own two forms, and they are not
// made. A label that is not plain is made a string to be judged, since the Unicode library reads
// strings: such a label allocates by its forms in any case. Where refuseIDN, a label that begins
// "xn--" or holds an octet beyond ASCII is refused once its size is judged, before IDNA's rules.
func judgeLabel[T text](label T, start int, refuseIDN bool) (forms labelForms, plain bool, f refusal) {
	// A label of ASCII is as many characters as octets. Another is counted by ltr8-unicode-units,
	// which counts each ill-formed subpart of UTF-8 as one and settles most labels by their size.
	beyond := false
	for i := 0; i < len(label); i++ {
		if label[i] >= 0x80 {
			beyond = true
			break
		}
	}
	if beyond && longerThan(label, maxULabelChars) || !beyond && len(label) > maxLabelOctets {
		return labelForms{}, false, refusal{ReasonLabelTooLong, start}
	}
	// The label is in lower case, so "XN--" is met as "xn--"; and an octet of no UTF-8 is beyond
	// ASCII as a character is.
	if refuseIDN && (beyond || hasPrefix(label, "xn--")) {
		return labelForms{}, false, refusal{ReasonInternationalizedLabel, start}
	}
	if !beyond {
		if hasPrefix(label, "xn--") {
			points, f := decodePunycode(stringOf(label[4:]))
			if f.reason != "" {
				return labelForms{}, false, refusal{ReasonNotAnALabel, start}
			}
			ascii := true
			for _, r := range points {
				ascii = ascii && r < 0x80
			}
			if ascii {
				return labelForms{}, false, refusal{ReasonNotAnALabel, start}
			}
			u := string(points)
			if f := uLabelFault(u, start, false); f.reason != "" {
				return labelForms{}, false, f
			}
			return labelForms{stringOf(label), u}, false, refusal{}
		}
		for i := 0; i < len(label); i++ {
			if !isLDH(label[i]) {
				return labelForms{}, false, refusal{ReasonLabelCharacter, start + i}
			}
		}
		if label[0] == '-' {
			return labelForms{}, false, refusal{ReasonLabelHyphen, start}
		}
		if label[len(label)-1] == '-' {
			return labelForms{}, false, refusal{ReasonLabelHyphen, start + len(label) - 1}
		}
		if len(label) >= 4 && label[2] == '-' && label[3] == '-' {
			return labelForms{}, false, refusal{ReasonReservedHyphens, start + 2}
		}
		return labelForms{}, true, refusal{}
	}
	u := stringOf(label)
	if f := uLabelFault(u, start, true); f.reason != "" {
		return labelForms{}, false, f
	}
	puny, f := encodePunycode(runesOf(u))
	if f.reason != "" || len("xn--")+len(puny) > maxLabelOctets {
		return labelForms{}, false, refusal{ReasonLabelTooLong, start}
	}
	return labelForms{"xn--" + puny, u}, false, refusal{}
}

// lowerASCII is s with ASCII's letters in lower case: s itself where it has none, and a copy
// otherwise, so that a caller's octets are never changed.
func lowerASCII[T text](s T) T {
	for i := 0; i < len(s); i++ {
		if 'A' <= s[i] && s[i] <= 'Z' {
			b := append([]byte(nil), s...)
			for j := i; j < len(b); j++ {
				if 'A' <= b[j] && b[j] <= 'Z' {
					b[j] += 'a' - 'A'
				}
			}
			return T(b)
		}
	}
	return s
}

// writeText appends a text to a builder.
func writeText[T text](b *strings.Builder, t T) {
	if s, ok := any(t).(string); ok {
		b.WriteString(s)
		return
	}
	b.Write(any(t).([]byte))
}

// nextDot is the end of the label that begins at start: the next ".", or the text's end.
func nextDot[T text](text T, start int) int {
	end := indexByte(text[start:], '.')
	if end < 0 {
		return len(text)
	}
	return end + start
}

// scanName reads a host name by RFC 1123 section 2.1 and IDNA2008, and answers its A-label and
// U-label forms, both in lower case, and whether a label is an A-label or a U-label. Where build is
// false it answers neither form, and allocates nothing for a name of ASCII in lower case. Where
// refuseIDN, an internationalized label is refused in its place among the labels.
func scanName[T text](text T, build, refuseIDN bool) (ascii, uni string, idn bool, f refusal) {
	if len(text) == 0 {
		return "", "", false, refusal{ReasonEmpty, 0}
	}
	if i := indexByte(text, '%'); i >= 0 {
		return "", "", false, refusal{ReasonPercentEncoded, i}
	}
	if text[len(text)-1] == '.' {
		return "", "", false, refusal{ReasonTrailingDot, len(text) - 1}
	}
	text = lowerASCII(text)
	lastStart := 0
	lastDigit := false
	rtl := false
	size := -1
	// A plain label is its own two forms, and is not kept. The rest are kept as they were judged,
	// so that no label is judged twice.
	var kept []keptLabel
	for start := 0; start <= len(text); {
		end := nextDot(text, start)
		if end == start {
			return "", "", false, refusal{ReasonEmptyLabel, start}
		}
		j, plain, f := judgeLabel(text[start:end], start, refuseIDN)
		if f.reason != "" {
			return "", "", false, f
		}
		if plain {
			lastDigit = isDigit(text[start])
			size += 1 + end - start
		} else {
			kept = append(kept, keptLabel{start, end, j})
			rtl = rtl || IDNAHasRightToLeft(j.unicode)
			r, _ := firstRune(j.unicode)
			lastDigit = unicode.Is(unicode.Nd, r)
			size += 1 + len(j.ascii)
		}
		lastStart = start
		start = end + 1
	}
	if lastDigit {
		return "", "", false, refusal{ReasonLastLabelDigit, lastStart}
	}
	if rtl {
		k := 0
		for start := 0; start <= len(text); {
			end := nextDot(text, start)
			var u string
			if k < len(kept) && kept[k].start == start {
				u = kept[k].j.unicode
				k++
			} else {
				u = stringOf(text[start:end])
			}
			if bidiViolation(runesOf(u)) != 0 {
				return "", "", false, refusal{ReasonBidiRule, start}
			}
			start = end + 1
		}
	}
	if size > maxNameOctets {
		return "", "", false, refusal{ReasonNameTooLong, -1}
	}
	idn = len(kept) > 0
	if !build {
		return "", "", idn, refusal{}
	}
	var as, us strings.Builder
	as.Grow(size)
	k := 0
	for start := 0; start <= len(text); {
		end := nextDot(text, start)
		if start > 0 {
			as.WriteByte('.')
			us.WriteByte('.')
		}
		if k < len(kept) && kept[k].start == start {
			as.WriteString(kept[k].j.ascii)
			us.WriteString(kept[k].j.unicode)
			k++
		} else {
			writeText(&as, text[start:end])
			writeText(&us, text[start:end])
		}
		start = end + 1
	}
	return as.String(), us.String(), idn, refusal{}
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

// scanHost reads a host. Where build is false it answers no name, but whether it is an IDN. Where
// refuseIDN, a name is read as [HostNameOptions.RefuseIDN] reads it.
func scanHost[T text](text T, build, refuseIDN bool) (Host, bool, refusal) {
	if len(text) != 0 && (text[0] == '[' || indexByte(text, ':') >= 0) {
		h, r := scanHostV6(text)
		return h, false, r
	}
	if v4, r := scanIPv4(text); r.reason == "" {
		return Host{addr: netip.AddrFrom4(v4)}, false, refusal{}
	} else if len(text) != 0 && onlyDigitsAndDots(text) {
		return Host{}, false, refusal{ReasonNotIPv4, r.index}
	}
	a, u, idn, f := scanName(text, build, refuseIDN)
	if f.reason != "" {
		return Host{}, false, f
	}
	if !build {
		return Host{}, idn, refusal{}
	}
	return Host{name: HostName{strings.Clone(a), strings.Clone(u)}}, idn, refusal{}
}

func onlyDigitsAndDots[T text](s T) bool {
	for i := 0; i < len(s); i++ {
		if !isDigit(s[i]) && s[i] != '.' {
			return false
		}
	}
	return true
}

func scanHostV6[T text](text T) (Host, refusal) {
	if i := indexByte(text, '%'); i >= 0 {
		return Host{}, refusal{ReasonZoneIdentifier, i}
	}
	body, offset := text, 0
	closed := -1
	if text[0] == '[' {
		offset = 1
		closed = indexByte(text, ']')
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
