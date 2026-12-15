package internet

import (
	"slices"
	"strings"

	units "ltr8.io/unicode-units"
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
func span(s string, from, to int, set charSet, iri, query bool) refusal {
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

func isIPFuture(s string) bool {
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

func scanReference(s string, iri bool) (refParts, refusal) {
	p := refParts{authStart: -1, schemeEnd: -1, userinfoEnd: -1, hostStart: -1, hostEnd: -1, portStart: -1, queryStart: -1, fragStart: -1}
	if !iri {
		for i := 0; i < len(s); i++ {
			if s[i] >= 0x80 {
				return p, refusal{ReasonNonASCII, i}
			}
		}
	}
	end := len(s)
	if h := strings.IndexByte(s, '#'); h >= 0 {
		p.fragStart, end = h, h
	}
	if q := strings.IndexByte(s[:end], '?'); q >= 0 {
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
	if strings.HasPrefix(s[pos:end], "//") {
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
		if k := strings.IndexByte(s[pos:end], '/'); k >= 0 {
			first = pos + k
		}
		// The colon of the first segment is refused where it stands, before a character that comes
		// earlier in the segment.
		if k := strings.IndexByte(s[pos:first], ':'); k >= 0 {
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
		if r := span(s, p.fragStart+1, len(s), queryChar, iri, false); r.reason != "" {
			return p, r
		}
	}
	return p, refusal{}
}

func scanAuthority(s string, from, to int, iri bool, p *refParts) refusal {
	hostFrom := from
	if at := strings.IndexByte(s[from:to], '@'); at >= 0 {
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
		close := strings.IndexByte(s[hostFrom:to], ']')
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
		colon := strings.IndexByte(s[hostFrom:to], ':')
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

func makeIRI(text string, p refParts) IRI { return makeIRIOf(strings.Clone(text), p) }

// makeIRIOf holds the text itself, and no copy of it.
func makeIRIOf(text string, p refParts) IRI {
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

// ParseURI reads a URI reference by RFC 3986 Appendix A's URI-reference. A character beyond ASCII
// is refused first. It refuses with an *IRIParseError.
func ParseURI(text string) (IRI, error) { return IRIParser{}.parse(text, false) }

// ParseIRI reads an IRI reference by RFC 3987 section 2.2's IRI-reference, which adds ucschar where
// unreserved stands and iprivate in the query. RFC 3987 section 4's bidirectional rules are not
// checked. It refuses with an *IRIParseError.
func ParseIRI(text string) (IRI, error) { return IRIParser{iri: true}.parse(text, true) }

// ValidURI reports whether text is a URI reference of at most 8,192 octets.
func ValidURI(text string) bool { return IRIParser{}.Valid(text) }

// ValidIRI reports whether text is an IRI reference of at most 8,192 octets.
func ValidIRI(text string) bool { return IRIParser{iri: true}.Valid(text) }

// IRIOptions are the options of a URI or an IRI parser. A nil pointer is unset. A nil list is unset
// and admits everything; one that is empty and not nil admits nothing, and is refused.
type IRIOptions struct {
	// MinLength admits a text of at least this many code points.
	MinLength *int
	// MaxLength admits a text of at most this many code points, 0 to 65,536. It is 8,192 where
	// unset.
	MaxLength *int
	// Schemes admits a reference whose scheme is one of these, compared with ASCII letters folded.
	// A relative reference has none.
	Schemes []string
	// AllowRelative, where false, refuses a reference with no scheme. True where unset.
	AllowRelative *bool
	// AllowFragment, where false, refuses a reference with a fragment. True where unset.
	AllowFragment *bool
}

// An IRIParser reads URI references or IRI references held to options. The zero value is the URI
// parser of no option.
type IRIParser struct {
	_                      [0]func()
	iri                    bool
	min, max               int // the bound plus 1, and 0 where unset
	schemes                []string
	noRelative, noFragment bool
}

func foldScheme(s string) string { return lowerASCII(s) }

// NewURIParser makes a parser of URI references, or refuses the options with an *OptionError that
// names the first field at fault: MinLength below 0, MaxLength outside 0 to 65,536, MinLength
// above the greatest length, set or by default, or Schemes that is empty.
func NewURIParser(o IRIOptions) (IRIParser, error) { return newReferenceParser(o, false) }

// NewIRIParser is NewURIParser for IRI references.
func NewIRIParser(o IRIOptions) (IRIParser, error) { return newReferenceParser(o, true) }

func newReferenceParser(o IRIOptions, iri bool) (IRIParser, error) {
	p := IRIParser{iri: iri, noRelative: o.AllowRelative != nil && !*o.AllowRelative,
		noFragment: o.AllowFragment != nil && !*o.AllowFragment}
	hi := DefaultReferenceMaxLength
	if o.MinLength != nil {
		if *o.MinLength < 0 {
			return IRIParser{}, &OptionError{"MinLength"}
		}
		if *o.MinLength > 0 {
			p.min = *o.MinLength + 1
		}
	}
	if o.MaxLength != nil {
		if *o.MaxLength < 0 || *o.MaxLength > UpperReferenceMaxLength {
			return IRIParser{}, &OptionError{"MaxLength"}
		}
		hi = *o.MaxLength
		if hi != DefaultReferenceMaxLength {
			p.max = hi + 1
		}
	}
	if p.min-1 > hi {
		return IRIParser{}, &OptionError{"MinLength"}
	}
	if o.Schemes != nil {
		if len(o.Schemes) == 0 {
			return IRIParser{}, &OptionError{"Schemes"}
		}
		for _, s := range o.Schemes {
			p.schemes = append(p.schemes, foldScheme(s))
		}
		slices.Sort(p.schemes)
		p.schemes = slices.Compact(p.schemes)
	}
	return p, nil
}

// MaxLength is the greatest length that the parser admits, in code points.
func (p IRIParser) MaxLength() int {
	if p.max > 0 {
		return p.max - 1
	}
	return DefaultReferenceMaxLength
}

// Options answers the options the parser was made from, a default as unset, with Schemes folded to
// lower case, in order, and copied.
func (p IRIParser) Options() IRIOptions {
	var o IRIOptions
	if p.min > 0 {
		v := p.min - 1
		o.MinLength = &v
	}
	if p.max > 0 {
		v := p.max - 1
		o.MaxLength = &v
	}
	o.Schemes = slices.Clone(p.schemes)
	if p.noRelative {
		f := false
		o.AllowRelative = &f
	}
	if p.noFragment {
		f := false
		o.AllowFragment = &f
	}
	return o
}

// Equal reports whether two parsers are made of the same options, once resolved, and read the same
// grammar.
func (p IRIParser) Equal(o IRIParser) bool {
	return p.iri == o.iri && p.min == o.min && p.max == o.max && p.noRelative == o.noRelative &&
		p.noFragment == o.noFragment && slices.Equal(p.schemes, o.schemes) && (p.schemes == nil) == (o.schemes == nil)
}

// Violation names the constraint that a reference breaks, in the order MinLength, MaxLength,
// AllowRelative, Schemes, AllowFragment, and whether it breaks one. The length is the reference's
// text in code points.
func (p IRIParser) Violation(r IRI) (Constraint, bool) {
	if p.min > 0 && units.ShorterThanCodePoints(r.text, int64(p.min-1)) {
		return ConstraintMinLength, true
	}
	if units.LongerThanCodePoints(r.text, int64(p.MaxLength())) {
		return ConstraintMaxLength, true
	}
	return p.optionViolation(r)
}

// optionViolation is Violation without the length, which Parse and Valid have judged already, so
// that a text is counted once.
func (p IRIParser) optionViolation(r IRI) (Constraint, bool) {
	if p.noRelative && r.IsRelative() {
		return ConstraintAllowRelative, true
	}
	if p.schemes != nil {
		s, ok := r.Scheme()
		if !ok {
			return ConstraintSchemes, true
		}
		if _, found := slices.BinarySearch(p.schemes, foldScheme(s)); !found {
			return ConstraintSchemes, true
		}
	}
	if p.noFragment {
		if _, ok := r.Fragment(); ok {
			return ConstraintAllowFragment, true
		}
	}
	return "", false
}

// limit is the limit that a length constraint broke, for the message of the refusal.
func (p IRIParser) limit(c Constraint) bound {
	switch c {
	case ConstraintMinLength:
		return limitOf(p.min - 1)
	case ConstraintMaxLength:
		return limitOf(p.MaxLength())
	}
	return bound{}
}

func (p IRIParser) parse(text string, iri bool) (IRI, error) {
	if p.min > 0 && units.ShorterThanCodePoints(text, int64(p.min-1)) {
		return IRI{}, &IRIConstraintError{ConstraintMinLength, limitOf(p.min - 1)}
	}
	if units.LongerThanCodePoints(text, int64(p.MaxLength())) {
		return IRI{}, &IRIConstraintError{ConstraintMaxLength, limitOf(p.MaxLength())}
	}
	return p.read(text, iri)
}

// read is parse after the length, which the caller has judged.
func (p IRIParser) read(text string, iri bool) (IRI, error) {
	parts, f := scanReference(text, iri)
	if f.reason != "" {
		return IRI{}, &IRIParseError{f.reason, f.index}
	}
	r := makeIRI(text, parts)
	if c, bad := p.optionViolation(r); bad {
		return IRI{}, &IRIConstraintError{c, p.limit(c)}
	}
	return r, nil
}

// Parse reads a reference of the parser's grammar. The length is judged first, before a character
// is read, and refused with an *IRIConstraintError, as every other option is once the text is a
// reference. A text that is no reference is refused with an *IRIParseError.
func (p IRIParser) Parse(text string) (IRI, error) { return p.parse(text, p.iri) }

// Valid reports whether the parser reads text.
func (p IRIParser) Valid(text string) bool {
	if p.min > 0 && units.ShorterThanCodePoints(text, int64(p.min-1)) ||
		units.LongerThanCodePoints(text, int64(p.MaxLength())) {
		return false
	}
	parts, f := scanReference(text, p.iri)
	if f.reason != "" {
		return false
	}
	_, bad := p.optionViolation(makeIRIOf(text, parts))
	return !bad
}
