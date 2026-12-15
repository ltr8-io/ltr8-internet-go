package internet

import (
	"strings"

	units "ltr8.io/unicode-units"
)

// The lengths of a mailbox whose domain is any dot-atom, in code points. The default is the
// library's, and the upper bound is eight times it.
const (
	DefaultMailboxMaxLength = 1024
	UpperMailboxMaxLength   = 8192
	maxLocalPartOctets      = 64
)

func isAtext(c byte) bool {
	return 'a' <= c|0x20 && c|0x20 <= 'z' || isDigit(c) || strings.IndexByte("!#$%&'*+-/=?^_`{|}~", c) >= 0
}

// scanAtoms reads dot-atom-text from the left from i, until stop, which is '@' or the end, and
// answers where it stopped. i is the index of its first byte; an empty atom is refused at the
// place the contract names. Atoms are read as RFC 5322 section 3.2.3's, and as RFC 6532 section
// 3.1's where international is true.
func scanAtoms(s string, i int, international, domain bool) (int, refusal) {
	atoms := 0 // atoms read since the last dot
	afterDot := false
	for i < len(s) {
		c := s[i]
		switch {
		case c == '@':
			if afterDot {
				if domain {
					return i, refusal{ReasonSecondAt, i}
				}
				return i, refusal{ReasonEmptyAtom, i}
			}
			return i, refusal{}
		case c == '.':
			if atoms == 0 {
				return i, refusal{ReasonEmptyAtom, i}
			}
			atoms, afterDot = 0, true
			i++
		case c < 0x80 && isAtext(c):
			atoms++
			afterDot = false
			i++
		case c >= 0x80 && international:
			r, n := decode(s, i)
			if r == noChar {
				return i, refusal{ReasonCharacter, i}
			}
			atoms++
			afterDot = false
			i += n
		default:
			return i, refusal{ReasonCharacter, i}
		}
	}
	if afterDot && domain {
		return i, refusal{ReasonEmptyAtom, len(s)}
	}
	return i, refusal{}
}

type mailboxMode struct{ dotAtom, international bool }

func scanMailbox(s string, m mailboxMode) (int, refusal) {
	if len(s) > 0 && s[0] == '@' {
		return 0, refusal{ReasonEmptyLocalPart, 0}
	}
	at, r := scanAtoms(s, 0, m.international, false)
	if r.reason != "" {
		return 0, r
	}
	if at == len(s) {
		return 0, refusal{ReasonMissingAt, len(s)}
	}
	if !m.dotAtom && at > maxLocalPartOctets {
		return 0, refusal{ReasonLocalPartTooLong, -1}
	}
	if at+1 == len(s) {
		return 0, refusal{ReasonEmptyDomain, len(s)}
	}
	domain := s[at+1:]
	if m.dotAtom {
		end, r := scanAtoms(s, at+1, m.international, true)
		if r.reason != "" {
			return 0, r
		}
		if end < len(s) {
			return 0, refusal{ReasonSecondAt, end}
		}
		return at, refusal{}
	}
	if k := strings.IndexByte(domain, '@'); k >= 0 {
		return 0, refusal{ReasonSecondAt, at + 1 + k}
	}
	if !m.international {
		for i := 0; i < len(domain); i++ {
			if domain[i] >= 0x80 {
				return 0, refusal{ReasonCharacter, at + 1 + i}
			}
		}
	}
	if _, _, f := scanName(domain, false); f.reason != "" {
		if f.reason == ReasonNameTooLong {
			return 0, refusal{ReasonDomainTooLong, -1}
		}
		return 0, refusal{ReasonDomain, at + 1 + f.index}
	}
	return at, refusal{}
}

// A Mailbox is a local part and a domain: RFC 5321 section 4.1.2's mailbox, with RFC 5322's
// dot-atom-text for the local part, which RFC 6531 widens to any character beyond ASCII where the
// parser allows it. Quoted local parts, comments, folding white space, obsolete forms and address
// literals are refused in every mode. Its zero value is no mailbox: both parts are empty.
type Mailbox struct {
	text string
	at   int
}

// LocalPart is the text before the first "@", as written.
func (m Mailbox) LocalPart() string { return m.text[:m.at] }

// Domain is the text after the first "@", as written, with no case folded.
func (m Mailbox) Domain() string {
	if m.text == "" {
		return ""
	}
	return m.text[m.at+1:]
}

// String is the mailbox as written.
func (m Mailbox) String() string { return m.text }

// ParseMailbox reads a mailbox whose domain is a host name of ASCII, with the local part at most 64
// octets. It refuses with a *MailboxParseError.
func ParseMailbox(text string) (Mailbox, error) {
	return MailboxParser{}.Parse(text)
}

// ValidMailbox reports whether text is a mailbox, as ParseMailbox reads it.
func ValidMailbox(text string) bool { _, r := scanMailbox(text, mailboxMode{}); return r.reason == "" }

// MailboxOptions are the options of a mailbox parser. A nil pointer is unset.
type MailboxOptions struct {
	// AllowDotAtomDomain, where true, admits a domain of any dot-atom-text, and neither side's own
	// limit. MinLength and MaxLength need it.
	AllowDotAtomDomain *bool
	// AllowInternationalized, where true, reads RFC 6531's mailbox: any character beyond ASCII but
	// a surrogate is atext, and a host-name domain may have U-labels.
	AllowInternationalized *bool
	// MinLength admits a text of at least this many code points.
	MinLength *int
	// MaxLength admits a text of at most this many code points, 1 to 8,192. It is 1,024 where
	// unset.
	MaxLength *int
}

// A MailboxParser reads mailboxes held to options. Its zero value is the parser of no option.
type MailboxParser struct {
	_ [0]func()
	mailboxMode
	min, max int // 0 where unset; the maximum is held only where it is not the default
}

// NewMailboxParser makes a parser of the options, or refuses them with an *OptionError that names
// the first at fault: MinLength or MaxLength without AllowDotAtomDomain, MinLength below 0,
// MaxLength outside 1 to 8,192, or MinLength above the greatest length, set or by default.
func NewMailboxParser(o MailboxOptions) (MailboxParser, error) {
	p := MailboxParser{mailboxMode: mailboxMode{
		dotAtom:       o.AllowDotAtomDomain != nil && *o.AllowDotAtomDomain,
		international: o.AllowInternationalized != nil && *o.AllowInternationalized,
	}}
	if o.MinLength != nil || o.MaxLength != nil {
		if !p.dotAtom {
			if o.MinLength != nil {
				return MailboxParser{}, &OptionError{"MinLength"}
			}
			return MailboxParser{}, &OptionError{"MaxLength"}
		}
	}
	hi := DefaultMailboxMaxLength
	if o.MinLength != nil {
		if *o.MinLength < 0 {
			return MailboxParser{}, &OptionError{"MinLength"}
		}
		p.min = *o.MinLength
	}
	if o.MaxLength != nil {
		if *o.MaxLength < 1 || *o.MaxLength > UpperMailboxMaxLength {
			return MailboxParser{}, &OptionError{"MaxLength"}
		}
		hi = *o.MaxLength
		if hi != DefaultMailboxMaxLength {
			p.max = hi
		}
	}
	if p.min > hi {
		return MailboxParser{}, &OptionError{"MinLength"}
	}
	return p, nil
}

// Options answers the options the parser was made from, a default as unset.
func (p MailboxParser) Options() MailboxOptions {
	var o MailboxOptions
	if p.dotAtom {
		t := true
		o.AllowDotAtomDomain = &t
	}
	if p.international {
		t := true
		o.AllowInternationalized = &t
	}
	if p.min > 0 {
		v := p.min
		o.MinLength = &v
	}
	if p.max > 0 {
		v := p.max
		o.MaxLength = &v
	}
	return o
}

// Equal reports whether two parsers are made of the same options, once resolved.
func (p MailboxParser) Equal(o MailboxParser) bool {
	return p.mailboxMode == o.mailboxMode && p.min == o.min && p.max == o.max
}

// MaxLength is the greatest length of a mailbox that the parser admits, in octets, where its
// domain is any dot-atom; a parser without AllowDotAtomDomain has no such length.
func (p MailboxParser) MaxLength() int {
	if p.max > 0 {
		return p.max
	}
	return DefaultMailboxMaxLength
}

// Violation names the constraint of length that a mailbox breaks, MinLength or MaxLength, and
// whether it breaks one. A parser without AllowDotAtomDomain has no length option, and the zero
// Mailbox breaks NotAValue.
func (p MailboxParser) Violation(m Mailbox) (Constraint, bool) {
	if m.text == "" {
		return ConstraintNotAValue, true
	}
	if !p.dotAtom {
		return "", false
	}
	if units.ShorterThanCodePoints(m.text, int64(p.min)) {
		return ConstraintMinLength, true
	}
	if units.LongerThanCodePoints(m.text, int64(p.MaxLength())) {
		return ConstraintMaxLength, true
	}
	return "", false
}

// Parse reads a mailbox. Where the parser has AllowDotAtomDomain its length is judged first,
// before a character is read, and refused with a *MailboxConstraintError. Any other refusal is a
// *MailboxParseError.
func (p MailboxParser) Parse(text string) (Mailbox, error) {
	if p.dotAtom {
		if units.ShorterThanCodePoints(text, int64(p.min)) {
			return Mailbox{}, &MailboxConstraintError{ConstraintMinLength, limitOf(p.min)}
		}
		if units.LongerThanCodePoints(text, int64(p.MaxLength())) {
			return Mailbox{}, &MailboxConstraintError{ConstraintMaxLength, limitOf(p.MaxLength())}
		}
	}
	at, r := scanMailbox(text, p.mailboxMode)
	if r.reason != "" {
		return Mailbox{}, &MailboxParseError{r.reason, r.index}
	}
	return Mailbox{strings.Clone(text), at}, nil
}

// Valid reports whether the parser reads text.
func (p MailboxParser) Valid(text string) bool {
	if p.dotAtom && (units.ShorterThanCodePoints(text, int64(p.min)) ||
		units.LongerThanCodePoints(text, int64(p.MaxLength()))) {
		return false
	}
	_, r := scanMailbox(text, p.mailboxMode)
	return r.reason == ""
}
