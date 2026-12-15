package internet

import (
	"unicode"

	identifier "ltr8.io/unicode-identifier"
)

// An IDNAProperty is RFC 5892's derived property of a code point.
type IDNAProperty uint8

// The values of RFC 5892 section 3.
const (
	// IDNADisallowed is the zero value: the property of most code points a label may not hold.
	IDNADisallowed IDNAProperty = iota
	// IDNAUnassigned is a code point that the Go's Unicode does not assign.
	IDNAUnassigned
	// IDNAPValid is a code point that a label may hold wherever it stands.
	IDNAPValid
	// IDNAContextJ is U+200C and U+200D, which a label holds where Appendix A.1 and A.2 say.
	IDNAContextJ
	// IDNAContextO is a code point that a label holds where Appendix A.3 to A.9 say.
	IDNAContextO
)

var idnaNames = [...]string{"DISALLOWED", "UNASSIGNED", "PVALID", "CONTEXTJ", "CONTEXTO"}

// String is RFC 5892's name of the property, "PVALID".
func (p IDNAProperty) String() string {
	if int(p) < len(idnaNames) {
		return idnaNames[p]
	}
	return "IDNAProperty(" + itoa(int(p)) + ")"
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	neg := n < 0
	if neg {
		n = -n
	}
	for ; n > 0; n /= 10 {
		i--
		b[i] = byte('0' + n%10)
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}

func inRanges(r rune, ranges ...rune) bool {
	for i := 0; i+1 < len(ranges); i += 2 {
		if ranges[i] <= r && r <= ranges[i+1] {
			return true
		}
	}
	return false
}

func isNoncharacter(r rune) bool { return 0xfdd0 <= r && r <= 0xfdef || r&0xfffe == 0xfffe }

// assigned reports whether the Go's Unicode gives r a General_Category other than Cn.
func assigned(r rune) bool {
	return unicode.In(r, unicode.L, unicode.M, unicode.N, unicode.P, unicode.S, unicode.Z, unicode.Cc, unicode.Cf, unicode.Co, unicode.Cs)
}

// IDNAPropertyOf is RFC 5892 section 3's derived property of r, calculated from the Exceptions of
// section 2.6, the properties of the Go's Unicode, and what ltr8-unicode-identifier answers:
// NFKC_Casefold, Default_Ignorable_Code_Point and White_Space. A rune that is no code point is
// IDNADisallowed. It is of the Unicode that the Go carries.
func IDNAPropertyOf(r rune) IDNAProperty { return propertyOf(r, false) }

// propertyOf is IDNAPropertyOf. Where stable is true the caller has seen that NFKC_Casefold leaves
// the whole label as it is, which it does only where it leaves each code point as it is, and the
// question is not asked of r alone: it is the one question that allocates for each code point.
func propertyOf(r rune, stable bool) IDNAProperty {
	switch r {
	case 0x00df, 0x03c2, 0x06fd, 0x06fe, 0x0f0b, 0x3007:
		return IDNAPValid
	case 0x00b7, 0x0375, 0x05f3, 0x05f4, 0x30fb:
		return IDNAContextO
	case 0x0640, 0x07fa, 0x302e, 0x302f, 0x3031, 0x3032, 0x3033, 0x3034, 0x3035, 0x303b:
		return IDNADisallowed
	}
	if 0x0660 <= r && r <= 0x0669 || 0x06f0 <= r && r <= 0x06f9 {
		return IDNAContextO
	}
	if r < 0 || r > unicode.MaxRune {
		return IDNADisallowed
	}
	if !assigned(r) && !isNoncharacter(r) {
		return IDNAUnassigned
	}
	if r == '-' || '0' <= r && r <= '9' || 'a' <= r && r <= 'z' {
		return IDNAPValid
	}
	if r == 0x200c || r == 0x200d {
		return IDNAContextJ
	}
	if !stable && identifier.NFKCCasefold.Apply(string(r)) != string(r) {
		return IDNADisallowed
	}
	if identifier.IsDefaultIgnorable(r) || identifier.IsWhitespace(r) || isNoncharacter(r) {
		return IDNADisallowed
	}
	if inRanges(r, 0x20d0, 0x20ff, 0x1d100, 0x1d1ff, 0x1d200, 0x1d24f) {
		return IDNADisallowed
	}
	// Hangul_Syllable_Type L, V and T: the conjoining jamo.
	if inRanges(r, 0x1100, 0x11ff, 0xa960, 0xa97c, 0xd7b0, 0xd7c6, 0xd7cb, 0xd7fb) {
		return IDNADisallowed
	}
	if unicode.In(r, unicode.Ll, unicode.Lu, unicode.Lo, unicode.Nd, unicode.Lm, unicode.Mn, unicode.Mc) {
		return IDNAPValid
	}
	return IDNADisallowed
}

// A label is judged as runes, with an octet of no character as noChar, which no property holds.
type runeLabel []rune

func scripted(r rune, names ...string) bool {
	s := identifier.ScriptOf(r)
	for _, n := range names {
		if string(s) == n {
			return true
		}
	}
	return false
}

// contextOK evaluates RFC 5892 Appendix A's rule for the code point at i of the label.
func contextOK(l []rune, i int) bool {
	r := l[i]
	before := func() rune {
		if i == 0 {
			return noChar
		}
		return l[i-1]
	}
	after := func() rune {
		if i+1 >= len(l) {
			return noChar
		}
		return l[i+1]
	}
	switch {
	case r == 0x200c:
		if b := before(); b != noChar && identifier.IsVirama(b) {
			return true
		}
		j := i - 1
		for j >= 0 && joiningOf(l[j]) == identifier.Transparent {
			j--
		}
		if j < 0 {
			return false
		}
		if t := joiningOf(l[j]); t != identifier.LeftJoining && t != identifier.DualJoining {
			return false
		}
		k := i + 1
		for k < len(l) && joiningOf(l[k]) == identifier.Transparent {
			k++
		}
		if k >= len(l) {
			return false
		}
		t := joiningOf(l[k])
		return t == identifier.RightJoining || t == identifier.DualJoining
	case r == 0x200d:
		b := before()
		return b != noChar && identifier.IsVirama(b)
	case r == 0x00b7:
		return before() == 'l' && after() == 'l'
	case r == 0x0375:
		a := after()
		return a != noChar && scripted(a, "Greek")
	case r == 0x05f3 || r == 0x05f4:
		b := before()
		return b != noChar && scripted(b, "Hebrew")
	case r == 0x30fb:
		for _, c := range l {
			if c != noChar && scripted(c, "Hiragana", "Katakana", "Han") {
				return true
			}
		}
		return false
	case 0x0660 <= r && r <= 0x0669:
		for _, c := range l {
			if 0x06f0 <= c && c <= 0x06f9 {
				return false
			}
		}
		return true
	case 0x06f0 <= r && r <= 0x06f9:
		for _, c := range l {
			if 0x0660 <= c && c <= 0x0669 {
				return false
			}
		}
		return true
	}
	return false
}

// characterViolation is the index in runes of the first code point of l that RFC 5892 does not
// permit where it stands, or -1.
func characterViolation(l []rune, stable bool) int {
	for i, r := range l {
		if r == noChar {
			return i
		}
		switch propertyOf(r, stable) {
		case IDNAPValid:
		case IDNAContextJ, IDNAContextO:
			if !contextOK(l, i) {
				return i
			}
		default:
			return i
		}
	}
	return -1
}

func runesOf(label string) []rune {
	out := make([]rune, 0, len(label))
	for i := 0; i < len(label); {
		r, n := decode(label, i)
		out = append(out, r)
		i += n
	}
	return out
}

// IDNACharacterViolation answers the byte index of the first character of a label that RFC 5892
// does not permit where it stands, and whether there is one. A label is a U-label, and an octet of
// no UTF-8 character is one that no label holds.
func IDNACharacterViolation(label string) (int, bool) {
	l := runesOf(label)
	v := characterViolation(l, false)
	if v < 0 {
		return -1, false
	}
	at := 0
	for i := 0; i < v; i++ {
		if l[i] == noChar {
			at++
		} else {
			at += len(string(l[i]))
		}
	}
	return at, true
}

// bidiOf is the Bidi_Class of r. An octet of no character has the class of a paragraph separator,
// which no condition of the rule admits.
func bidiOf(r rune) identifier.BidiClass {
	if r == noChar {
		return identifier.ParagraphSeparator
	}
	return identifier.BidiClassOf(r)
}

// joiningOf is the Joining_Type of r, and none for an octet of no character.
func joiningOf(r rune) identifier.JoiningType {
	if r == noChar {
		return identifier.NonJoining
	}
	return identifier.JoiningTypeOf(r)
}

func isRTLClass(c identifier.BidiClass) bool {
	return c == identifier.RightToLeft || c == identifier.ArabicLetter || c == identifier.ArabicNumber
}

// IDNAHasRightToLeft reports whether a label holds a character of Bidi_Class R, AL or AN, which
// makes the name that holds it a bidi domain name (RFC 5893 section 1.4).
func IDNAHasRightToLeft(label string) bool {
	for i := 0; i < len(label); {
		r, n := decode(label, i)
		if r != noChar && isRTLClass(bidiOf(r)) {
			return true
		}
		i += n
	}
	return false
}

// bidiViolation is the number, 1 to 6, of the first condition of RFC 5893 section 2 that the label
// breaks, or 0.
func bidiViolation(l []rune) int {
	if len(l) == 0 {
		return 1
	}
	first := bidiOf(l[0])
	rtl := first == identifier.RightToLeft || first == identifier.ArabicLetter
	if !rtl && first != identifier.LeftToRight {
		return 1
	}
	var hasEN, hasAN bool
	for _, r := range l {
		c := bidiOf(r)
		if c == identifier.EuropeanNumber {
			hasEN = true
		}
		if c == identifier.ArabicNumber {
			hasAN = true
		}
		if rtl {
			switch c {
			case identifier.RightToLeft, identifier.ArabicLetter, identifier.ArabicNumber, identifier.EuropeanNumber,
				identifier.EuropeanSeparator, identifier.CommonSeparator, identifier.EuropeanTerminator,
				identifier.OtherNeutral, identifier.BoundaryNeutral, identifier.NonspacingMark:
			default:
				return 2
			}
		} else {
			switch c {
			case identifier.LeftToRight, identifier.EuropeanNumber, identifier.EuropeanSeparator,
				identifier.CommonSeparator, identifier.EuropeanTerminator, identifier.OtherNeutral,
				identifier.BoundaryNeutral, identifier.NonspacingMark:
			default:
				return 5
			}
		}
	}
	end := len(l) - 1
	for end > 0 && bidiOf(l[end]) == identifier.NonspacingMark {
		end--
	}
	c := bidiOf(l[end])
	if rtl {
		if c != identifier.RightToLeft && c != identifier.ArabicLetter && c != identifier.EuropeanNumber &&
			c != identifier.ArabicNumber {
			return 3
		}
		if hasEN && hasAN {
			return 4
		}
		return 0
	}
	if c != identifier.LeftToRight && c != identifier.EuropeanNumber {
		return 6
	}
	return 0
}

// IDNABidiViolation answers the number, 1 to 6, of the first condition of RFC 5893 section 2's Bidi
// rule that a label breaks, and whether it breaks one. It judges the label whether or not the
// rule applies to it: IDNAHasRightToLeft says whether it does.
func IDNABidiViolation(label string) (int, bool) {
	n := bidiViolation(runesOf(label))
	return n, n != 0
}
