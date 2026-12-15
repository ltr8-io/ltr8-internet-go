package internet

import (
	"strings"

	units "ltr8.io/unicode-units"
)

func isLiteralASCII(c byte) bool {
	switch {
	case c == '!', c == '#', c == '$', c == '&', 0x28 <= c && c <= 0x3b, c == '=', 0x3f <= c && c <= 0x5b,
		c == ']', c == '_', 0x61 <= c && c <= 0x7a, c == '~':
		return true
	}
	return false
}

func isVarchar(c byte) bool { return isALPHA(c) || isDigit(c) || c == '_' }

// A varspec is one variable of an expression: where its name stands in the template, its prefix
// length or 0, and whether it is exploded.
type varspec struct {
	start, end int
	prefix     int
	explode    bool
}

func isOperator(c byte) bool { return strings.IndexByte("+#./;?&", c) >= 0 }

// scanExpression reads the expression whose "{" is at open, and answers where it ends, after its
// "}", its operator or 0, its level, and the refusal where it is none. Where specs is not nil the
// varspecs are appended to it.
func scanExpression(s string, open int, specs *[]varspec) (end int, op byte, level int, r refusal) {
	closeAt := strings.IndexByte(s[open:], '}')
	if closeAt < 0 {
		return 0, 0, 0, refusal{ReasonUnclosedExpression, open}
	}
	closeAt += open
	i := open + 1
	level = 1
	if i < closeAt {
		switch c := s[i]; {
		case isOperator(c):
			op = c
			i++
			if c == '+' || c == '#' {
				level = 2
			} else {
				level = 3
			}
		case c == '=' || c == ',' || c == '!' || c == '@' || c == '|':
			return 0, 0, 0, refusal{ReasonReservedOperator, i}
		}
	}
	for {
		start := i
		prevDot := true // a '.' may not be first
		for i < closeAt {
			c := s[i]
			switch {
			case isVarchar(c):
				prevDot = false
				i++
			case c == '%':
				if i+2 >= closeAt || hexValue(s[i+1]) < 0 || hexValue(s[i+2]) < 0 {
					return 0, 0, 0, refusal{ReasonPercentEncoding, i}
				}
				prevDot = false
				i += 3
			case c == '.':
				if prevDot {
					return 0, 0, 0, refusal{ReasonVariableName, i}
				}
				prevDot = true
				i++
			default:
				goto nameEnd
			}
		}
	nameEnd:
		if i == start {
			return 0, 0, 0, refusal{ReasonVariableName, i}
		}
		if prevDot {
			return 0, 0, 0, refusal{ReasonVariableName, i - 1}
		}
		vs := varspec{start: start, end: i}
		if i < closeAt {
			switch s[i] {
			case ':':
				i++
				if i >= closeAt || s[i] < '1' || s[i] > '9' {
					return 0, 0, 0, refusal{ReasonModifier, i}
				}
				n := 0
				for digits := 0; i < closeAt && isDigit(s[i]); i++ {
					if digits == 4 {
						return 0, 0, 0, refusal{ReasonModifier, i}
					}
					n = n*10 + int(s[i]-'0')
					digits++
				}
				vs.prefix = n
				level = 4
			case '*':
				i++
				vs.explode = true
				level = 4
			case ',':
			default:
				return 0, 0, 0, refusal{ReasonVariableName, i}
			}
		}
		if i < closeAt && s[i] != ',' {
			return 0, 0, 0, refusal{ReasonModifier, i}
		}
		if specs != nil {
			*specs = append(*specs, vs)
		}
		if i >= closeAt {
			break
		}
		i++ // the comma
		level = max(level, 3)
	}
	return closeAt + 1, op, level, refusal{}
}

// scanTemplate reads RFC 6570 section 2's URI-Template, Level 4's grammar, and answers its level.
func scanTemplate(s string) (int, refusal) {
	level := 1
	for i := 0; i < len(s); {
		c := s[i]
		switch {
		case c == '{':
			end, _, l, r := scanExpression(s, i, nil)
			if r.reason != "" {
				return 0, r
			}
			level = max(level, l)
			i = end
		case c == '%':
			if i+2 >= len(s) || hexValue(s[i+1]) < 0 || hexValue(s[i+2]) < 0 {
				return 0, refusal{ReasonPercentEncoding, i}
			}
			i += 3
		case c < 0x80:
			if !isLiteralASCII(c) {
				return 0, refusal{ReasonLiteral, i}
			}
			i++
		default:
			r, n := decode(s, i)
			if r == noChar || !isUCSChar(r) && !isIPrivate(r) {
				return 0, refusal{ReasonNotUCSChar, i}
			}
			i += n
		}
	}
	return level, refusal{}
}

// A URITemplate is a URI Template of RFC 6570, read by section 2's grammar, Level 4's, and held as
// its text, which makes two equal. It holds its own copy of the text, and its zero value is the
// empty template, which has level 1 and no variable.
type URITemplate struct {
	text  string
	level uint8
}

// String is the template as written.
func (t URITemplate) String() string { return t.text }

// Level is the lowest of RFC 6570 section 1.2's levels that holds the template: 1 for expressions
// of no operator and one name with no modifier, and for a template of no expression; 2 where "+" or
// "#" is used; 3 for the other operators and more than one name in an expression; 4 for a modifier.
func (t URITemplate) Level() int {
	if t.level == 0 {
		return 1
	}
	return int(t.level)
}

// Variables answers the names of the template's variables in the order of their first use, each
// once, as written. A percent-encoded triplet in a name is part of it. The slice is new, and the
// caller's own.
func (t URITemplate) Variables() []string {
	out := []string{}
	seen := map[string]struct{}{}
	var specs []varspec
	for i := 0; i < len(t.text); {
		if t.text[i] != '{' {
			i++
			continue
		}
		specs = specs[:0]
		end, _, _, _ := scanExpression(t.text, i, &specs)
		for _, v := range specs {
			name := t.text[v.start:v.end]
			if _, ok := seen[name]; !ok {
				seen[name] = struct{}{}
				out = append(out, name)
			}
		}
		i = end
	}
	return out
}

// ParseURITemplate reads a template of at most 8,192 octets. It refuses with a
// *URITemplateParseError, or, for its length, a *URITemplateConstraintError.
func ParseURITemplate(text string) (URITemplate, error) { return URITemplateParser{}.Parse(text) }

// ValidURITemplate reports whether text is a template of at most 8,192 octets.
func ValidURITemplate(text string) bool { return URITemplateParser{}.Valid(text) }

// The lengths of a URI Template, as a reference's.
const (
	DefaultTemplateMaxLength = DefaultReferenceMaxLength
	UpperTemplateMaxLength   = UpperReferenceMaxLength
)

// URITemplateOptions are the options of a template parser. A nil pointer is unset.
type URITemplateOptions struct {
	// MinLength admits a text of at least this many code points.
	MinLength *int
	// MaxLength admits a text of at most this many code points, 0 to 65,536. It is 8,192 where
	// unset.
	MaxLength *int
	// MaxLevel admits a template of this level or below, 1 to 4. It is 4 where unset.
	MaxLevel *int
}

// A URITemplateParser reads templates held to options. Its zero value is the parser of no option.
type URITemplateParser struct {
	_        [0]func()
	min, max int // the bound plus 1, and 0 where unset
	level    int // 0 where unset
}

// NewURITemplateParser makes a parser of the options, or refuses them with an *OptionError that
// names the first field at fault: MinLength below 0, MaxLength outside 0 to 65,536, MaxLevel
// outside 1 to 4, or MinLength above the greatest length, set or by default.
func NewURITemplateParser(o URITemplateOptions) (URITemplateParser, error) {
	var p URITemplateParser
	hi := DefaultTemplateMaxLength
	if o.MinLength != nil {
		if *o.MinLength < 0 {
			return URITemplateParser{}, &OptionError{"MinLength"}
		}
		if *o.MinLength > 0 {
			p.min = *o.MinLength + 1
		}
	}
	if o.MaxLength != nil {
		if *o.MaxLength < 0 || *o.MaxLength > UpperTemplateMaxLength {
			return URITemplateParser{}, &OptionError{"MaxLength"}
		}
		hi = *o.MaxLength
		if hi != DefaultTemplateMaxLength {
			p.max = hi + 1
		}
	}
	if o.MaxLevel != nil {
		if *o.MaxLevel < 1 || *o.MaxLevel > 4 {
			return URITemplateParser{}, &OptionError{"MaxLevel"}
		}
		if *o.MaxLevel != 4 {
			p.level = *o.MaxLevel
		}
	}
	if p.min-1 > hi {
		return URITemplateParser{}, &OptionError{"MinLength"}
	}
	return p, nil
}

// MaxLength is the greatest length that the parser admits, in code points.
func (p URITemplateParser) MaxLength() int {
	if p.max > 0 {
		return p.max - 1
	}
	return DefaultTemplateMaxLength
}

// Options answers the options the parser was made from, a default as unset.
func (p URITemplateParser) Options() URITemplateOptions {
	var o URITemplateOptions
	if p.min > 0 {
		v := p.min - 1
		o.MinLength = &v
	}
	if p.max > 0 {
		v := p.max - 1
		o.MaxLength = &v
	}
	if p.level > 0 {
		v := p.level
		o.MaxLevel = &v
	}
	return o
}

// Equal reports whether two parsers are made of the same options, once resolved.
func (p URITemplateParser) Equal(o URITemplateParser) bool {
	return p.min == o.min && p.max == o.max && p.level == o.level
}

// limit is the limit that a length constraint broke, for the message of the refusal.
func (p URITemplateParser) limit(c Constraint) bound {
	switch c {
	case ConstraintMinLength:
		return limitOf(p.min - 1)
	case ConstraintMaxLength:
		return limitOf(p.MaxLength())
	}
	return bound{}
}

// Violation names the constraint that a template breaks, in the order MinLength, MaxLength,
// MaxLevel, and whether it breaks one. The zero URITemplate, the empty one, is a value.
func (p URITemplateParser) Violation(t URITemplate) (Constraint, bool) {
	if p.min > 0 && units.ShorterThanCodePoints(t.text, int64(p.min-1)) {
		return ConstraintMinLength, true
	}
	if units.LongerThanCodePoints(t.text, int64(p.MaxLength())) {
		return ConstraintMaxLength, true
	}
	return p.optionViolation(t)
}

// optionViolation is Violation without the length, which Parse and Valid have judged already, so
// that a text is counted once.
func (p URITemplateParser) optionViolation(t URITemplate) (Constraint, bool) {
	if p.level > 0 && t.Level() > p.level {
		return ConstraintMaxLevel, true
	}
	return "", false
}

// Parse reads a template. The length is judged first, before a character is read, and MaxLevel
// once the text is a template.
func (p URITemplateParser) Parse(text string) (URITemplate, error) {
	if p.min > 0 && units.ShorterThanCodePoints(text, int64(p.min-1)) {
		return URITemplate{}, &URITemplateConstraintError{ConstraintMinLength, limitOf(p.min - 1)}
	}
	if units.LongerThanCodePoints(text, int64(p.MaxLength())) {
		return URITemplate{}, &URITemplateConstraintError{ConstraintMaxLength, limitOf(p.MaxLength())}
	}
	return p.read(text)
}

// read is Parse after the length, which the caller has judged.
func (p URITemplateParser) read(text string) (URITemplate, error) {
	level, r := scanTemplate(text)
	if r.reason != "" {
		return URITemplate{}, &URITemplateParseError{r.reason, r.index}
	}
	t := URITemplate{strings.Clone(text), uint8(level)}
	if c, bad := p.optionViolation(t); bad {
		return URITemplate{}, &URITemplateConstraintError{c, p.limit(c)}
	}
	return t, nil
}

// Valid reports whether the parser reads text.
func (p URITemplateParser) Valid(text string) bool {
	if p.min > 0 && units.ShorterThanCodePoints(text, int64(p.min-1)) ||
		units.LongerThanCodePoints(text, int64(p.MaxLength())) {
		return false
	}
	level, r := scanTemplate(text)
	return r.reason == "" && (p.level == 0 || level <= p.level)
}

// A Value is what a variable stands for in an expansion: a string, a list of strings, or a map of
// strings in the order the caller gives, which RFC 6570 section 2.4.2 leaves to the caller. A Value
// holds its own copy of what it is made of. Its zero value is the empty string, which is defined.
// A list or a map with no member is not defined, as section 2.3 has it.
type Value struct {
	kind  uint8
	s     string
	list  []string
	pairs []Pair
}

// A Pair is a name and a value of a map.
type Pair struct{ Name, Value string }

const (
	kindString uint8 = iota
	kindList
	kindPairs
)

// StringValue is a variable that is a string.
func StringValue(s string) Value { return Value{s: strings.Clone(s)} }

// ListValue is a variable that is a list. The strings are copied.
func ListValue(items ...string) Value {
	l := make([]string, len(items))
	for i, s := range items {
		l[i] = strings.Clone(s)
	}
	return Value{kind: kindList, list: l}
}

// PairsValue is a variable that is a map, in the order of its pairs, which are copied.
func PairsValue(pairs ...Pair) Value {
	p := make([]Pair, len(pairs))
	for i, q := range pairs {
		p[i] = Pair{strings.Clone(q.Name), strings.Clone(q.Value)}
	}
	return Value{kind: kindPairs, pairs: p}
}

func (v Value) defined() bool {
	switch v.kind {
	case kindList:
		return len(v.list) > 0
	case kindPairs:
		return len(v.pairs) > 0
	}
	return true
}

type opRule struct {
	first, sep, ifemp string
	named, reserved   bool
}

func ruleOf(op byte) opRule {
	switch op {
	case '+':
		return opRule{"", ",", "", false, true}
	case '#':
		return opRule{"#", ",", "", false, true}
	case '.':
		return opRule{".", ".", "", false, false}
	case '/':
		return opRule{"/", "/", "", false, false}
	case ';':
		return opRule{";", ";", "", true, false}
	case '?':
		return opRule{"?", "&", "=", true, false}
	case '&':
		return opRule{"&", "&", "=", true, false}
	}
	return opRule{"", ",", "", false, false}
}

const hexUpper = "0123456789ABCDEF"

func isReserved(c byte) bool { return strings.IndexByte(":/?#[]@!$&'()*+,;=", c) >= 0 }

// encode appends s to b as RFC 6570 section 3.2.1 says: all but unreserved characters
// percent-encoded as UTF-8, and under reserved also the reserved characters and percent-encoded
// triplets left. A prefix, in code points, cuts s first. It answers false where an octet that is no
// UTF-8 is within what is expanded.
func encode(b []byte, s string, prefix int, reserved bool) ([]byte, bool) {
	points := 0
	for i := 0; i < len(s); {
		if prefix > 0 && points == prefix {
			break
		}
		points++
		c := s[i]
		switch {
		case c < 0x80:
			if isUnreserved(c) || reserved && isReserved(c) {
				b = append(b, c)
			} else if c == '%' && reserved && i+2 < len(s) && hexValue(s[i+1]) >= 0 && hexValue(s[i+2]) >= 0 &&
				(prefix == 0 || points+2 <= prefix) {
				b = append(b, '%', s[i+1], s[i+2])
				i += 3
				points += 2
				continue
			} else {
				b = append(b, '%', hexUpper[c>>4], hexUpper[c&15])
			}
			i++
		default:
			r, n := decode(s, i)
			if r == noChar {
				return b, false
			}
			for _, o := range []byte(s[i : i+n]) {
				b = append(b, '%', hexUpper[o>>4], hexUpper[o&15])
			}
			i += n
		}
	}
	return b, true
}

// Expand expands the template, RFC 6570 section 3. The function is asked of each variable of the
// template in its order, once for each use, and answers its value and whether it is defined. A
// variable that is not defined, or whose list or map has no member, is left out. The writer is not
// limited: an expansion is as long as its values make it. It refuses with an *ExpansionError whose
// reason is PrefixOfComposite, for a prefix on a defined list or map, or NotUnicode, for an octet
// of no UTF-8 character in what is expanded, and whose index is where the variable's name stands in
// the template.
func (t URITemplate) Expand(vars func(name string) (Value, bool)) (string, error) {
	var out []byte
	var specs []varspec
	s := t.text
	for i := 0; i < len(s); {
		c := s[i]
		switch {
		case c == '{':
			specs = specs[:0]
			end, op, _, _ := scanExpression(s, i, &specs)
			var f refusal
			out, f = expandExpression(out, s, op, specs, vars)
			if f.reason != "" {
				return "", &ExpansionError{f.reason, f.index}
			}
			i = end
		case c == '%':
			out = append(out, s[i:i+3]...)
			i += 3
		case c < 0x80:
			out = append(out, c)
			i++
		default:
			_, n := decode(s, i)
			for _, o := range []byte(s[i : i+n]) {
				out = append(out, '%', hexUpper[o>>4], hexUpper[o&15])
			}
			i += n
		}
	}
	return string(out), nil
}

func expandExpression(out []byte, s string, op byte, specs []varspec, vars func(string) (Value, bool)) ([]byte, refusal) {
	rule := ruleOf(op)
	started := false
	for _, vs := range specs {
		name := s[vs.start:vs.end]
		v, ok := vars(name)
		if !ok || !v.defined() {
			continue
		}
		if vs.prefix > 0 && v.kind != kindString {
			return out, refusal{ReasonPrefixOfComposite, vs.start}
		}
		if started {
			out = append(out, rule.sep...)
		} else {
			out = append(out, rule.first...)
			started = true
		}
		var good bool
		switch v.kind {
		case kindString:
			if rule.named {
				out = append(out, name...)
				if v.s == "" {
					out = append(out, rule.ifemp...)
					if _, ok := encode(nil, v.s, vs.prefix, rule.reserved); !ok {
						return out, refusal{ReasonNotUnicode, vs.start}
					}
					continue
				}
				out = append(out, '=')
			}
			out, good = encode(out, v.s, vs.prefix, rule.reserved)
		case kindList:
			if vs.explode {
				for k, item := range v.list {
					if k > 0 {
						out = append(out, rule.sep...)
					}
					if rule.named {
						out = append(out, name...)
						if item == "" {
							out = append(out, rule.ifemp...)
							continue
						}
						out = append(out, '=')
					}
					out, good = encode(out, item, 0, rule.reserved)
					if !good {
						return out, refusal{ReasonNotUnicode, vs.start}
					}
				}
				good = true
			} else {
				if rule.named {
					out = append(out, name...)
					out = append(out, '=')
				}
				for k, item := range v.list {
					if k > 0 {
						out = append(out, ',')
					}
					out, good = encode(out, item, 0, rule.reserved)
					if !good {
						return out, refusal{ReasonNotUnicode, vs.start}
					}
				}
				good = true
			}
		case kindPairs:
			if vs.explode {
				for k, p := range v.pairs {
					if k > 0 {
						out = append(out, rule.sep...)
					}
					if out, good = encode(out, p.Name, 0, rule.reserved); !good {
						return out, refusal{ReasonNotUnicode, vs.start}
					}
					if p.Value == "" {
						out = append(out, rule.ifemp...)
						continue
					}
					out = append(out, '=')
					if out, good = encode(out, p.Value, 0, rule.reserved); !good {
						return out, refusal{ReasonNotUnicode, vs.start}
					}
				}
				good = true
			} else {
				if rule.named {
					out = append(out, name...)
					out = append(out, '=')
				}
				for k, p := range v.pairs {
					if k > 0 {
						out = append(out, ',')
					}
					if out, good = encode(out, p.Name, 0, rule.reserved); !good {
						return out, refusal{ReasonNotUnicode, vs.start}
					}
					out = append(out, ',')
					if out, good = encode(out, p.Value, 0, rule.reserved); !good {
						return out, refusal{ReasonNotUnicode, vs.start}
					}
				}
				good = true
			}
		}
		if !good {
			return out, refusal{ReasonNotUnicode, vs.start}
		}
	}
	return out, refusal{}
}

// ExpandMap expands the template with the variables of a map. A name the map lacks is not defined.
func (t URITemplate) ExpandMap(vars map[string]Value) (string, error) {
	return t.Expand(func(name string) (Value, bool) { v, ok := vars[name]; return v, ok })
}
