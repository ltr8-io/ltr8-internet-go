package internet

import (
	"strings"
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
func scanAtoms[T text](s T, i int, international, domain bool) (int, refusal) {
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

func scanMailbox[T text](s T, m mailboxMode) (int, refusal) {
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
	if k := indexByte(domain, '@'); k >= 0 {
		return 0, refusal{ReasonSecondAt, at + 1 + k}
	}
	if !m.international {
		for i := 0; i < len(domain); i++ {
			if domain[i] >= 0x80 {
				return 0, refusal{ReasonCharacter, at + 1 + i}
			}
		}
	}
	if _, _, _, f := scanName(domain, false, false); f.reason != "" {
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

// MailboxOptions are the options of a [MailboxFormat]. A nil pointer is unset. A refusal is nil
// only where the field is: a nil pointer of the caller's type in it is the caller's refusal, and is
// called, as Go calls a method of a nil pointer. A write never asks the ReadRefusal, nor a read the
// WriteRefusal.
type MailboxOptions struct {
	// AllowDotAtomDomain, where true, admits a domain of any dot-atom-text, and neither side's own
	// limit. MinLength and MaxLength need it.
	AllowDotAtomDomain bool
	// AllowInternationalized, where true, reads RFC 6531's mailbox: any character beyond ASCII but
	// a surrogate is atext, and a host-name domain may have U-labels.
	AllowInternationalized bool
	// MinLength admits a text of at least this many code points.
	MinLength *int64
	// MaxLength admits a text of at most this many code points, 1 to 8,192. It is 1,024 where
	// unset.
	MaxLength *int64
	// ReadRefusal makes the error of a refused read, and is the library's own where nil.
	ReadRefusal MailboxReadRefusal
	// WriteRefusal makes the error of a refused write, and is the library's own where nil.
	WriteRefusal MailboxWriteRefusal
}

// A MailboxFormat reads and writes mailboxes under its options. It is made by [NewMailboxFormat]
// and never changes. Its zero value reads nothing, and panics where it is used.
type MailboxFormat struct {
	_ [0]func()
	mailboxMode
	made     bool
	min, max int64
	read     MailboxReadRefusal
	write    MailboxWriteRefusal
}

// StandardMailbox is the format of no option: RFC 5321's mailbox, with a domain that is a host
// name of ASCII.
var StandardMailbox = must(NewMailboxFormat(MailboxOptions{}))

// NewMailboxFormat makes the format of the options, or refuses them with an *OptionError that
// names the first at fault, and a nil format: MinLength or MaxLength without AllowDotAtomDomain,
// MinLength below 0, MaxLength outside 1 to 8,192, or MinLength above the greatest length, set or
// by default.
func NewMailboxFormat(o MailboxOptions) (*MailboxFormat, error) {
	f := &MailboxFormat{mailboxMode: mailboxMode{dotAtom: o.AllowDotAtomDomain,
		international: o.AllowInternationalized}, made: true, max: DefaultMailboxMaxLength,
		read: o.ReadRefusal, write: o.WriteRefusal}
	if (o.MinLength != nil || o.MaxLength != nil) && !f.dotAtom {
		if o.MinLength != nil {
			return nil, &OptionError{"MinLength"}
		}
		return nil, &OptionError{"MaxLength"}
	}
	if o.MinLength != nil {
		if *o.MinLength < 0 {
			return nil, &OptionError{"MinLength"}
		}
		f.min = *o.MinLength
	}
	if o.MaxLength != nil {
		if *o.MaxLength < 1 || *o.MaxLength > UpperMailboxMaxLength {
			return nil, &OptionError{"MaxLength"}
		}
		f.max = *o.MaxLength
	}
	if f.min > f.max {
		return nil, &OptionError{"MinLength"}
	}
	return f, nil
}

func (f *MailboxFormat) check() { madeCheck(f.made, "NewMailboxFormat") }

// AllowDotAtomDomain reports whether the format reads a domain of any dot-atom-text.
func (f *MailboxFormat) AllowDotAtomDomain() bool { f.check(); return f.dotAtom }

// AllowInternationalized reports whether the format reads RFC 6531's mailbox.
func (f *MailboxFormat) AllowInternationalized() bool { f.check(); return f.international }

// MinLength answers the least length of a text the format reads, in code points: 0 until given.
func (f *MailboxFormat) MinLength() int64 { f.check(); return f.min }

// MaxLength answers the greatest length of a text the format reads, in code points: 1,024 until
// given, in every mode. Without AllowDotAtomDomain the sides' own limits keep a mailbox within
// it, and it is never reached.
func (f *MailboxFormat) MaxLength() int64 { f.check(); return f.max }

// A MailboxReadRefusal makes the error that a refused read of a [MailboxFormat] returns, and the
// read returns it as it is. A method is called only where a read refuses: never by a TryParse or a
// Valid. Each is handed the very string the read was given, and the range read; a read of a []byte
// hands a new string of the array's octets up to the range's end, made for the call alone. Then the
// format that refused, and why. An error answered must not be nil: a nil one panics.
type MailboxReadRefusal interface {
	// Syntax is the error for text[from:to], which is no mailbox: why, and where, as a byte index
	// into text, counted from its start and not from from, or -1.
	Syntax(text string, from, to int, f *MailboxFormat, reason Reason, index int) error
	// Length is the error for text[from:to], whose length in code points, count, is outside bound,
	// the MinLength or the MaxLength that constraint names. The range is counted whole only once
	// it is refused.
	Length(text string, from, to int, f *MailboxFormat, constraint Constraint, count, bound int64) error
}

// A MailboxWriteRefusal makes the error that a refused write of a [MailboxFormat] returns, and the
// write returns it as it is, with the destination unchanged. A method is called only where a
// write refuses: never by a Writable. An error answered must not be nil: a nil one panics.
type MailboxWriteRefusal interface {
	// Syntax is the error for text, which the format's read refuses for the reason at the byte
	// index into text: the caller's own string, or the text a Mailbox holds.
	Syntax(text string, f *MailboxFormat, reason Reason, index int) error
	// Length is the error for a text whose length in code points, count, is outside bound, the
	// MinLength or the MaxLength that constraint names. It is handed no text, since a mailbox may
	// be long.
	Length(f *MailboxFormat, constraint Constraint, count, bound int64) error
}

func judgeMailbox[T text](f *MailboxFormat, part T, _ bool) (int, judged) {
	f.check()
	if f.dotAtom {
		if shorterThan(part, f.min) {
			return 0, judged{kind: kindLength, constraint: ConstraintMinLength}
		}
		if longerThan(part, f.max) {
			return 0, judged{kind: kindLength, constraint: ConstraintMaxLength}
		}
	}
	at, r := scanMailbox(part, f.mailboxMode)
	if r.reason != "" {
		return 0, syntaxOf(r)
	}
	return at, judged{}
}

func (f *MailboxFormat) bound(c Constraint) int64 {
	if c == ConstraintMinLength {
		return f.min
	}
	return f.max
}

func refuseMailboxRead[T text](f *MailboxFormat, text T, from, to int, j judged) error {
	if j.kind == kindLength {
		count := codePoints(text[from:to])
		if f.read == nil {
			return &MailboxConstraintError{j.constraint, count, f.bound(j.constraint)}
		}
		return answered(f.read.Length(handed(text, to), from, to, f, j.constraint, count, f.bound(j.constraint)),
			"MailboxReadRefusal", "Length")
	}
	if f.read == nil {
		return &MailboxSyntaxError{j.reason, j.at(from)}
	}
	return answered(f.read.Syntax(handed(text, to), from, to, f, j.reason, j.at(from)), "MailboxReadRefusal",
		"Syntax")
}

// mailboxError is the library's own refusal of a write of text, made where a format has no
// WriteRefusal. A format's ReadRefusal is never asked of a write.
func (f *MailboxFormat) mailboxError(text string, j judged) error {
	if j.kind == kindLength {
		return &MailboxConstraintError{Constraint: j.constraint, Bound: f.bound(j.constraint),
			Count: codePoints(text)}
	}
	return &MailboxSyntaxError{j.reason, j.index}
}

// ownString is a string of the text's own: a copy of a string, so that a value keeps none of a
// larger text, and the octets as a string.
func ownString[T text](t T) string {
	if s, ok := any(t).(string); ok {
		return strings.Clone(s)
	}
	return string(any(t).([]byte))
}

// Append appends the mailbox as written, and answers the destination. It refuses a mailbox that
// the format's read would refuse in its text, for the same reason at the same index, or for its
// length: one read under other options, and the zero Mailbox as the read refuses the empty text.
// The refusal is the format's MailboxWriteRefusal's, by default a [*MailboxSyntaxError] or a
// [*MailboxConstraintError], and beside it the destination is as it was given.
func (f *MailboxFormat) Append(dst []byte, m Mailbox) ([]byte, error) {
	return f.AppendString(dst, m.text)
}

// AppendString appends text as it is given, where [MailboxFormat.ParseString] reads it, and
// refuses it otherwise, as that read does, handing the refusal the caller's own string.
func (f *MailboxFormat) AppendString(dst []byte, text string) ([]byte, error) {
	if _, j := judgeMailbox(f, text, false); !j.ok() {
		if f.write == nil {
			return dst, f.mailboxError(text, j)
		}
		if j.kind == kindLength {
			return dst, answered(f.write.Length(f, j.constraint, codePoints(text), f.bound(j.constraint)),
				"MailboxWriteRefusal", "Length")
		}
		return dst, answered(f.write.Syntax(text, f, j.reason, j.index), "MailboxWriteRefusal", "Syntax")
	}
	return append(dst, text...), nil
}

// Writable reports whether [MailboxFormat.Append] writes the mailbox. It calls no refusal.
func (f *MailboxFormat) Writable(m Mailbox) bool { return f.Valid(m.text) }

// WritableString reports whether [MailboxFormat.AppendString] writes text.
func (f *MailboxFormat) WritableString(text string) bool { return f.Valid(text) }
