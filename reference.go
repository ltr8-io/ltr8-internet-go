package internet

import (
	"slices"
	"strings"
)

// The lengths of a URI, an IRI and a URI Template, in code points. The default is the
// library's, above the 8,000 octets that RFC 9110 section 4.1 recommends a URI be read to, and the
// upper bound is eight times it. A length counts the text's code points, each ill-formed subpart of
// UTF-8 as one.
const (
	DefaultReferenceMaxLength = 8192
	UpperReferenceMaxLength   = 65536
)

// ucschar and iprivate are RFC 3987 section 2.2's.
func isUCSChar(r rune) bool {
	switch {
	case 0xa0 <= r && r <= 0xd7ff, 0xf900 <= r && r <= 0xfdcf, 0xfdf0 <= r && r <= 0xffef:
		return true
	case 0x10000 <= r && r <= 0xdffff:
		return r&0xffff <= 0xfffd
	case 0xe1000 <= r && r <= 0xefffd:
		return true
	}
	return false
}

func isIPrivate(r rune) bool {
	return 0xe000 <= r && r <= 0xf8ff || 0xf0000 <= r && r <= 0xffffd || 0x100000 <= r && r <= 0x10fffd
}

func isUnreserved(c byte) bool {
	return isALPHA(c) || isDigit(c) || c == '-' || c == '.' || c == '_' || c == '~'
}

func isSubDelim(c byte) bool { return strings.IndexByte("!$&'()*+,;=", c) >= 0 }

type charSet func(c byte) bool

func userinfoChar(c byte) bool { return isUnreserved(c) || isSubDelim(c) || c == ':' }
func regNameChar(c byte) bool  { return isUnreserved(c) || isSubDelim(c) }
func pathChar(c byte) bool {
	return isUnreserved(c) || isSubDelim(c) || c == ':' || c == '@' || c == '/'
}
func queryChar(c byte) bool { return pathChar(c) || c == '?' }

// span judges s[from:to] by a set of ASCII characters, with percent-encoded triplets and, under the
// IRI grammar, ucschar, and iprivate where the component is the query. onColon, where not nil, is
// asked of a ':' before it is judged.
func span[T text](s T, from, to int, set charSet, iri, query bool) refusal {
	for i := from; i < to; {
		c := s[i]
		switch {
		case c == '%':
			if i+2 >= to || hexValue(s[i+1]) < 0 || hexValue(s[i+2]) < 0 {
				return refusal{ReasonPercentEncoding, i}
			}
			i += 3
		case c < 0x80:
			if !set(c) {
				return refusal{ReasonCharacter, i}
			}
			i++
		default:
			r, n := decode(s, i)
			switch {
			case r == noChar || !isUCSChar(r) && !isIPrivate(r):
				return refusal{ReasonNotUCSChar, i}
			case isIPrivate(r) && !query:
				return refusal{ReasonPrivateUse, i}
			}
			i += n
		}
	}
	return refusal{}
}

// A reference's parts, as offsets into its text; -1 where a part is absent.
type refParts struct {
	authStart             int
	schemeEnd             int // the end of the scheme, before ":"
	userinfoEnd           int // the end of the userinfo, before "@"
	hostStart, hostEnd    int
	portStart             int
	pathStart, pathEnd    int
	queryStart, fragStart int
	hasAuthority, bracket bool
	kind                  uint8 // hostReg, hostIPv4, hostIPv6, hostFuture
}

const (
	hostReg uint8 = iota
	hostIPv4
	hostIPv6
	hostFuture
)

func isIPFuture[T text](s T) bool {
	if len(s) < 4 || s[0] != 'v' && s[0] != 'V' {
		return false
	}
	i := 1
	for i < len(s) && hexValue(s[i]) >= 0 {
		i++
	}
	if i == 1 || i >= len(s) || s[i] != '.' {
		return false
	}
	i++
	if i == len(s) {
		return false
	}
	for ; i < len(s); i++ {
		if !(isUnreserved(s[i]) || isSubDelim(s[i]) || s[i] == ':') {
			return false
		}
	}
	return true
}

// scanReference reads a reference: under the URI grammar a character beyond ASCII first, then the
// delimiters, then under refuseRelative a reference with no scheme, then each component from the
// left, and under refuseFragment a fragment in the fragment's place, after the query and before its
// characters.
func scanReference[T text](s T, iri, refuseRelative, refuseFragment bool) (refParts, refusal) {
	p := refParts{authStart: -1, schemeEnd: -1, userinfoEnd: -1, hostStart: -1, hostEnd: -1, portStart: -1, queryStart: -1, fragStart: -1}
	if !iri {
		for i := 0; i < len(s); i++ {
			if s[i] >= 0x80 {
				return p, refusal{ReasonNonASCII, i}
			}
		}
	}
	end := len(s)
	if h := indexByte(s, '#'); h >= 0 {
		p.fragStart, end = h, h
	}
	if q := indexByte(s[:end], '?'); q >= 0 {
		p.queryStart = q
		end = q
	}
	pos := 0
	if len(s) > 0 && isALPHA(s[0]) {
		k := 1
		for k < end && (isALPHA(s[k]) || isDigit(s[k]) || s[k] == '+' || s[k] == '-' || s[k] == '.') {
			k++
		}
		if k < end && s[k] == ':' {
			p.schemeEnd, pos = k, k+1
		}
	}
	// The fault is an absence, and the family puts a refusal of no exact place at the start.
	if refuseRelative && p.schemeEnd < 0 {
		return p, refusal{ReasonMissingScheme, 0}
	}
	if hasPrefix(s[pos:end], "//") {
		p.hasAuthority = true
		aStart := pos + 2
		p.authStart = aStart
		aEnd := aStart
		for aEnd < end && s[aEnd] != '/' {
			aEnd++
		}
		if r := scanAuthority(s, aStart, aEnd, iri, &p); r.reason != "" {
			return p, r
		}
		pos = aEnd
	}
	p.pathStart, p.pathEnd = pos, end
	noScheme := p.schemeEnd < 0 && !p.hasAuthority
	if noScheme {
		first := p.pathEnd
		if k := indexByte(s[pos:end], '/'); k >= 0 {
			first = pos + k
		}
		// The colon of the first segment is refused where it stands, before a character that comes
		// earlier in the segment.
		if k := indexByte(s[pos:first], ':'); k >= 0 {
			return p, refusal{ReasonColonInFirstSegment, pos + k}
		}
	}
	if r := span(s, p.pathStart, p.pathEnd, pathChar, iri, false); r.reason != "" {
		return p, r
	}
	if p.queryStart >= 0 {
		qEnd := len(s)
		if p.fragStart >= 0 {
			qEnd = p.fragStart
		}
		if r := span(s, p.queryStart+1, qEnd, queryChar, iri, true); r.reason != "" {
			return p, r
		}
	}
	if p.fragStart >= 0 {
		if refuseFragment {
			return p, refusal{ReasonFragment, p.fragStart}
		}
		if r := span(s, p.fragStart+1, len(s), queryChar, iri, false); r.reason != "" {
			return p, r
		}
	}
	return p, refusal{}
}

func scanAuthority[T text](s T, from, to int, iri bool, p *refParts) refusal {
	hostFrom := from
	if at := indexByte(s[from:to], '@'); at >= 0 {
		p.userinfoEnd = from + at
		if r := span(s, from, p.userinfoEnd, userinfoChar, iri, false); r.reason != "" {
			return r
		}
		hostFrom = p.userinfoEnd + 1
	}
	p.hostStart = hostFrom
	portAt := -1
	if hostFrom < to && s[hostFrom] == '[' {
		p.bracket = true
		close := indexByte(s[hostFrom:to], ']')
		if close < 0 {
			return refusal{ReasonUnclosedIPLiteral, hostFrom}
		}
		close += hostFrom
		inner := s[hostFrom+1 : close]
		if len(inner) > 0 && (inner[0] == 'v' || inner[0] == 'V') {
			if !isIPFuture(inner) {
				return refusal{ReasonIPFuture, hostFrom + 1}
			}
			p.kind = hostFuture
		} else {
			if _, r := scanIPv6(inner); r.reason != "" {
				return refusal{ReasonIPv6Address, hostFrom + 1}
			}
			p.kind = hostIPv6
		}
		// The literal is the host and is judged first; what follows its "]" is judged after.
		if close+1 < to {
			if s[close+1] != ':' {
				return refusal{ReasonAfterIPLiteral, close + 1}
			}
			portAt = close + 1
		}
		p.hostStart, p.hostEnd = hostFrom+1, close
	} else {
		colon := indexByte(s[hostFrom:to], ':')
		hostTo := to
		if colon >= 0 {
			hostTo = hostFrom + colon
			portAt = hostTo
		}
		if r := span(s, hostFrom, hostTo, regNameChar, iri, false); r.reason != "" {
			return r
		}
		p.hostEnd = hostTo
		if _, r := scanIPv4(s[hostFrom:hostTo]); r.reason == "" {
			p.kind = hostIPv4
		}
	}
	if portAt >= 0 {
		p.portStart = portAt + 1
		for i := portAt + 1; i < to; {
			if !isDigit(s[i]) {
				return refusal{ReasonPort, i}
			}
			i++
		}
	}
	return refusal{}
}

// An IRI is a URI reference or an IRI reference, which RFC 3986 section 4.1 and RFC 3987 section
// 2.2 define: the text as written and where its parts stand. Nothing is resolved, normalised,
// case-folded or percent-decoded, so a part is the substring that the text holds, and an empty part
// that is present, such as the query of "?", is told from one that is absent. A reference is a
// value that does not change, and holds its own copy of its text. Its zero value is the empty
// relative reference, which every read of the empty text gives.
type IRI struct {
	text string
	// The parts, as offsets plus one, so that the zero value holds none. They fit an int32, as a
	// text of at most 65,536 octets does.
	authStart, schemeEnd, userinfoEnd, hostStart, hostEnd, portStart, pathStart, pathEnd, queryStart, fragStart int32
	kind                                                                                                        uint8
	hasAuthority                                                                                                bool
}

// makeIRI holds the text itself, and no copy of it.
func makeIRI(text string, p refParts) IRI {
	o := func(n int) int32 { return int32(n + 1) }
	return IRI{text: text, authStart: o(p.authStart), schemeEnd: o(p.schemeEnd), userinfoEnd: o(p.userinfoEnd),
		hostStart: o(p.hostStart), hostEnd: o(p.hostEnd), portStart: o(p.portStart), pathStart: o(p.pathStart),
		pathEnd: o(p.pathEnd), queryStart: o(p.queryStart), fragStart: o(p.fragStart), kind: p.kind,
		hasAuthority: p.hasAuthority}
}

func (r IRI) part(from, to int32) (string, bool) {
	if from == 0 || to == 0 {
		return "", false
	}
	return r.text[from-1 : to-1], true
}

// String is the reference as written.
func (r IRI) String() string { return r.text }

// Scheme is the scheme, without its ":", and whether there is one.
func (r IRI) Scheme() (string, bool) { return r.part(1, r.schemeEnd) }

// Userinfo is the userinfo, without its "@", and whether there is one.
func (r IRI) Userinfo() (string, bool) {
	if r.userinfoEnd == 0 {
		return "", false
	}
	return r.text[r.authStart-1 : r.userinfoEnd-1], true
}

// Host is the host, without the brackets of an IP literal, and whether there is one. An authority
// with no host text has the empty host.
func (r IRI) Host() (string, bool) { return r.part(r.hostStart, r.hostEnd) }

// HostKind is "reg-name", "ipv4", "ipv6" or "ip-future", and whether there is a host.
func (r IRI) HostKind() (string, bool) {
	if r.hostStart == 0 {
		return "", false
	}
	return [...]string{"reg-name", "ipv4", "ipv6", "ip-future"}[r.kind], true
}

// Port is the port as written, digits that may be none, and whether there is one.
func (r IRI) Port() (string, bool) {
	if r.portStart == 0 {
		return "", false
	}
	end := r.pathStart - 1
	return r.text[r.portStart-1 : end], true
}

// Path is the path, which every reference has, and may be empty.
func (r IRI) Path() string { s, _ := r.part(r.pathStart, r.pathEnd); return s }

// Query is the query, without its "?", and whether there is one.
func (r IRI) Query() (string, bool) {
	if r.queryStart == 0 {
		return "", false
	}
	end := int32(len(r.text))
	if r.fragStart > 0 {
		end = r.fragStart - 1
	}
	return r.text[r.queryStart:end], true
}

// Fragment is the fragment, without its "#", and whether there is one.
func (r IRI) Fragment() (string, bool) {
	if r.fragStart == 0 {
		return "", false
	}
	return r.text[r.fragStart:], true
}

// IsRelative reports whether the reference has no scheme.
func (r IRI) IsRelative() bool { return r.schemeEnd == 0 }

// A Grammar is the RFC a reference is read under. The zero Grammar is RFC 3987's, the standard's
// reading of the library.
type Grammar uint8

const (
	// GrammarIRI is RFC 3987 section 2.2's IRI-reference, which adds ucschar where unreserved
	// stands and iprivate in the query. Section 4's bidirectional rules are not checked.
	GrammarIRI Grammar = iota
	// GrammarURI is RFC 3986 Appendix A's URI-reference, US-ASCII throughout: a character beyond
	// ASCII is refused first, wherever it is.
	GrammarURI
)

// IRIOptions are what an [IRIFormat] is made of. The zero IRIOptions are the standard's reading of
// an IRI reference with the library's errors, which is [StandardIRI]. A nil pointer is unset. A nil
// list is unset and admits everything; one that is empty and not nil admits nothing, and is
// refused. A length is an option where it is not nil, since 0 is a number that a caller sets; a
// caller writes one as new(int64(64)). A refusal is nil only where the field is: a nil pointer of
// the caller's type in it is the caller's refusal, and is called, as Go calls a method of a nil
// pointer. A write never asks the ReadRefusal, nor a read the WriteRefusal.
type IRIOptions struct {
	// Grammar is the RFC a reference is read under: GrammarIRI where it is not set.
	Grammar Grammar
	// MinLength admits a text of at least this many code points.
	MinLength *int64
	// MaxLength admits a text of at most this many code points, 0 to 65,536. It is 8,192 where
	// unset.
	MaxLength *int64
	// Schemes admits a reference whose scheme is one of these, compared with ASCII letters folded.
	// A relative reference has none.
	Schemes []string
	// RefuseRelative, where true, refuses a reference with no scheme: as syntax,
	// [ReasonMissingScheme] at 0, once the delimiters are found and before every component, and
	// under GrammarURI after [ReasonNonASCII].
	RefuseRelative bool
	// RefuseFragment, where true, refuses a reference with a fragment, an empty one among them: as
	// syntax, [ReasonFragment] at the first "#", after every fault before it and before every other
	// after it, and under GrammarURI after [ReasonNonASCII] wherever that stands.
	RefuseFragment bool
	// ReadRefusal makes the error of a refused read, and is the library's own where nil.
	ReadRefusal IRIReadRefusal
	// WriteRefusal makes the error of a refused write, and is the library's own where nil.
	WriteRefusal IRIWriteRefusal
}

// An IRIFormat reads and writes URI or IRI references under its options. It is made by
// [NewIRIFormat] and never changes. Its zero value reads nothing, and panics where it is used.
//
// A reference is its text as written, and two are equal exactly when their texts are: RFC 3986
// section 6.2.1's simple string comparison. Nothing is normalised, so a write appends the text a
// reference holds, where the format's read admits it. An authority's host is RFC 3986's host, and
// a registered name is judged as its reg-name and not as a host name: "http://a_b.example/" is
// read, though [StandardHostName] refuses "a_b.example".
type IRIFormat struct {
	_                              [0]func()
	made                           bool
	uri                            bool
	min, max                       int64
	schemes                        []string
	refuseRelative, refuseFragment bool
	read                           IRIReadRefusal
	write                          IRIWriteRefusal
}

// StandardIRI is the format of no option: an IRI reference of up to 8,192 code points, and the
// library's errors.
var StandardIRI = must(NewIRIFormat(IRIOptions{}))

// StandardURI is the format of a URI reference of no other option.
var StandardURI = must(NewIRIFormat(IRIOptions{Grammar: GrammarURI}))

func foldScheme(s string) string { return lowerASCII(s) }

// NewIRIFormat makes the format of the options, or refuses them with an *OptionError that names
// the first field at fault, and a nil format: a Grammar that is neither, MinLength below 0,
// MaxLength outside 0 to 65,536, MinLength above the greatest length, set or by default, or
// Schemes that is empty.
func NewIRIFormat(o IRIOptions) (*IRIFormat, error) {
	if o.Grammar > GrammarURI {
		return nil, &OptionError{"Grammar"}
	}
	f := &IRIFormat{made: true, uri: o.Grammar == GrammarURI, max: DefaultReferenceMaxLength,
		refuseRelative: o.RefuseRelative, refuseFragment: o.RefuseFragment, read: o.ReadRefusal,
		write: o.WriteRefusal}
	if o.MinLength != nil {
		if *o.MinLength < 0 {
			return nil, &OptionError{"MinLength"}
		}
		f.min = *o.MinLength
	}
	if o.MaxLength != nil {
		if *o.MaxLength < 0 || *o.MaxLength > UpperReferenceMaxLength {
			return nil, &OptionError{"MaxLength"}
		}
		f.max = *o.MaxLength
	}
	if f.min > f.max {
		return nil, &OptionError{"MinLength"}
	}
	if o.Schemes != nil {
		if len(o.Schemes) == 0 {
			return nil, &OptionError{"Schemes"}
		}
		for _, s := range o.Schemes {
			f.schemes = append(f.schemes, foldScheme(s))
		}
		slices.Sort(f.schemes)
		f.schemes = slices.Compact(f.schemes)
	}
	return f, nil
}

func (f *IRIFormat) check() { madeCheck(f.made, "NewIRIFormat") }

// Grammar answers the RFC the format reads under: GrammarIRI until given.
func (f *IRIFormat) Grammar() Grammar {
	f.check()
	if f.uri {
		return GrammarURI
	}
	return GrammarIRI
}

// MinLength answers the least length of a text the format reads, in code points: 0 until given.
func (f *IRIFormat) MinLength() int64 { f.check(); return f.min }

// MaxLength answers the greatest length of a text the format reads, in code points: 8,192 until
// given.
func (f *IRIFormat) MaxLength() int64 { f.check(); return f.max }

// Schemes answers the schemes the format admits, folded to lower case, in order, each once, in a
// new slice, and true; or nil and false where every scheme is admitted.
func (f *IRIFormat) Schemes() ([]string, bool) {
	f.check()
	return slices.Clone(f.schemes), f.schemes != nil
}

// RefuseRelative reports whether the format refuses a reference with no scheme: false until given.
func (f *IRIFormat) RefuseRelative() bool { f.check(); return f.refuseRelative }

// RefuseFragment reports whether the format refuses a reference with a fragment: false until given.
func (f *IRIFormat) RefuseFragment() bool { f.check(); return f.refuseFragment }

// An IRIReadRefusal makes the error that a refused read of an [IRIFormat] returns, and the read
// returns it as it is. A method is called only where a read refuses: never by a TryParse or a
// Valid. Each is handed the very string the read was given, and the range read; a read of a []byte
// hands a new string of the array's octets up to the range's end, made for the call alone. Then the
// format that refused, and why. An error answered must not be nil: a nil one panics.
type IRIReadRefusal interface {
	// Syntax is the error for text[from:to], which is no reference under the format's grammar: why,
	// and where, as a byte index into text, counted from its start and not from from.
	Syntax(text string, from, to int, f *IRIFormat, reason Reason, index int) error
	// Length is the error for text[from:to], whose length in code points, count, is outside bound,
	// the MinLength or the MaxLength that constraint names. It is judged before the grammar, and
	// the range is counted whole only once it is refused.
	Length(text string, from, to int, f *IRIFormat, constraint Constraint, count, bound int64) error
	// Constraint is the error for text[from:to], a reference whose scheme ends at schemeEnd, a byte
	// index into text of its ":", or -1 where it has none, which Schemes refuses.
	Constraint(text string, from, to int, f *IRIFormat, constraint Constraint, schemeEnd int) error
}

// An IRIWriteRefusal makes the error that a refused write of an [IRIFormat] returns, and the write
// returns it as it is, with the destination unchanged. A method is called only where a write
// refuses: never by a Writable. An error answered must not be nil: a nil one panics.
type IRIWriteRefusal interface {
	// Syntax is the error for text, which the format's read refuses for the reason at the byte
	// index into text: the caller's own string, or the text an IRI holds.
	Syntax(text string, f *IRIFormat, reason Reason, index int) error
	// Length is the error for a text whose length in code points, count, is outside bound, the
	// MinLength or the MaxLength that constraint names. It is handed no text, since a reference
	// may be long.
	Length(f *IRIFormat, constraint Constraint, count, bound int64) error
	// Constraint is the error for text, whose scheme ends at schemeEnd, -1 where it has none, which
	// breaks constraint, as [IRIReadRefusal] is handed it.
	Constraint(text string, f *IRIFormat, constraint Constraint, schemeEnd int) error
}

// judgeIRI judges the length first, then the grammar under RefuseRelative and RefuseFragment, then
// Schemes.
func judgeIRI[T text](f *IRIFormat, part T, _ bool) (refParts, judged) {
	f.check()
	if shorterThan(part, f.min) {
		return refParts{}, judged{kind: kindLength, constraint: ConstraintMinLength}
	}
	if longerThan(part, f.max) {
		return refParts{}, judged{kind: kindLength, constraint: ConstraintMaxLength}
	}
	p, r := scanReference(part, !f.uri, f.refuseRelative, f.refuseFragment)
	if r.reason != "" {
		return refParts{}, syntaxOf(r)
	}
	if c := iriViolation(f, part, p); c != "" {
		return refParts{}, judged{kind: kindConstraint, constraint: c, schemeEnd: p.schemeEnd}
	}
	return p, judged{}
}

func iriViolation[T text](f *IRIFormat, part T, p refParts) Constraint {
	if f.schemes != nil && (p.schemeEnd < 0 || !admitsScheme(f, part[:p.schemeEnd])) {
		return ConstraintSchemes
	}
	return ""
}

// admitsScheme compares the scheme with each admitted, ASCII letters folded, and allocates nothing.
func admitsScheme[T text](f *IRIFormat, scheme T) bool {
	for _, s := range f.schemes {
		if len(s) == len(scheme) && foldsTo(scheme, s) {
			return true
		}
	}
	return false
}

// foldsTo reports whether t, its ASCII letters folded to lower case, is s, of the same length.
func foldsTo[T text](t T, s string) bool {
	for i := 0; i < len(s); i++ {
		c := t[i]
		if 'A' <= c && c <= 'Z' {
			c += 'a' - 'A'
		}
		if c != s[i] {
			return false
		}
	}
	return true
}

func (f *IRIFormat) bound(c Constraint) int64 {
	if c == ConstraintMinLength {
		return f.min
	}
	return f.max
}

func refuseIRIRead[T text](f *IRIFormat, text T, from, to int, j judged) error {
	switch j.kind {
	case kindLength:
		count := codePoints(text[from:to])
		if f.read == nil {
			return &IRIConstraintError{j.constraint, count, f.bound(j.constraint)}
		}
		return answered(f.read.Length(handed(text, to), from, to, f, j.constraint, count, f.bound(j.constraint)),
			"IRIReadRefusal", "Length")
	case kindConstraint:
		if f.read == nil {
			return &IRIConstraintError{j.constraint, -1, -1}
		}
		end := j.schemeEnd
		if end >= 0 {
			end += from
		}
		return answered(f.read.Constraint(handed(text, to), from, to, f, j.constraint, end), "IRIReadRefusal",
			"Constraint")
	}
	if f.read == nil {
		return &IRISyntaxError{j.reason, j.at(from)}
	}
	return answered(f.read.Syntax(handed(text, to), from, to, f, j.reason, j.at(from)), "IRIReadRefusal", "Syntax")
}

// valueOfIRI hands a value function the reference's text and where its parts stand in it.
func valueOfIRI[T text, V any](part T, p refParts, value func(reference string, schemeEnd, userinfoEnd,
	hostFrom, hostTo int, hostKind string, portAt, pathFrom, queryAt, fragmentAt int) V) V {
	kind, portAt := "", -1
	if p.hasAuthority {
		kind = [...]string{"reg-name", "ipv4", "ipv6", "ip-future"}[p.kind]
	}
	if p.portStart >= 0 {
		portAt = p.portStart - 1
	}
	return value(stringOf(part), p.schemeEnd, p.userinfoEnd, p.hostStart, p.hostEnd, kind, portAt,
		p.pathStart, p.queryStart, p.fragStart)
}

// Append appends the reference as written, and answers the destination. It refuses a reference
// that the format's read would refuse in its text, for the same reason, index or constraint: one
// read under another grammar or other options. The zero IRI is the empty relative reference, and
// is written where the format reads the empty text. The refusal is the format's IRIWriteRefusal's,
// by default an [*IRISyntaxError] or an [*IRIConstraintError], and beside it the destination is as
// it was given.
func (f *IRIFormat) Append(dst []byte, r IRI) ([]byte, error) { return f.AppendString(dst, r.text) }

// iriError is the library's own refusal of a write of text, made where a format has no
// WriteRefusal. A format's ReadRefusal is never asked of a write.
func (f *IRIFormat) iriError(text string, j judged) error {
	switch j.kind {
	case kindLength:
		return &IRIConstraintError{Constraint: j.constraint, Count: codePoints(text),
			Bound: f.bound(j.constraint)}
	case kindConstraint:
		return &IRIConstraintError{Constraint: j.constraint, Count: -1, Bound: -1}
	}
	return &IRISyntaxError{j.reason, j.index}
}

// AppendString appends text as it is given, where [IRIFormat.ParseString] reads it, and refuses it
// otherwise, as that read does, handing the refusal the caller's own string.
func (f *IRIFormat) AppendString(dst []byte, text string) ([]byte, error) {
	if _, j := judgeIRI(f, text, false); !j.ok() {
		if f.write == nil {
			return dst, f.iriError(text, j)
		}
		switch j.kind {
		case kindLength:
			return dst, answered(f.write.Length(f, j.constraint, codePoints(text), f.bound(j.constraint)),
				"IRIWriteRefusal", "Length")
		case kindConstraint:
			return dst, answered(f.write.Constraint(text, f, j.constraint, j.schemeEnd), "IRIWriteRefusal",
				"Constraint")
		}
		return dst, answered(f.write.Syntax(text, f, j.reason, j.index), "IRIWriteRefusal", "Syntax")
	}
	return append(dst, text...), nil
}

// Writable reports whether [IRIFormat.Append] writes the reference. It calls no refusal.
func (f *IRIFormat) Writable(r IRI) bool { return f.Valid(r.text) }

// WritableString reports whether [IRIFormat.AppendString] writes text.
func (f *IRIFormat) WritableString(text string) bool { return f.Valid(text) }
