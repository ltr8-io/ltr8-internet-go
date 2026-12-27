package internet_test

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	internet "ltr8.io/internet"
)

// A unit of text, and what it counts as: a character of one to four octets, or an ill-formed
// subpart of UTF-8, which counts one code point as a whole, however many octets it has.
var lengthUnits = []struct{ name, unit string }{
	{"1 octet", "a"},
	{"2 octets", "é"},
	{"3 octets", "ࠀ"},
	{"4 octets", "\U00020000"},
	{"E2 82", "\xe2\x82"},
	{"F0 9F 98", "\xf0\x9f\x98"},
	{"BF", "\xbf"},
}

func isLength(err error, constraint internet.Constraint) bool {
	var i *internet.IRIConstraintError
	var m *internet.MailboxConstraintError
	var u *internet.URITemplateConstraintError
	switch {
	case errors.As(err, &i):
		return i.Constraint == constraint
	case errors.As(err, &m):
		return m.Constraint == constraint
	case errors.As(err, &u):
		return u.Constraint == constraint
	}
	return false
}

// A text of the limit is not refused for its length, one over is, and one under is not: whatever
// the units are, and whatever their octets.
func TestLengthsCountCodePoints(t *testing.T) {
	small := int64(4)
	large := int64(65536)
	four := internet.IRIOptions{MinLength: &small, MaxLength: &small}
	uriDefault := func(s string) error { _, err := internet.StandardURI.Parse(s); return err }
	iriDefault := func(s string) error { _, err := internet.StandardIRI.Parse(s); return err }
	tplDefault := func(s string) error { _, err := internet.StandardURITemplate.Parse(s); return err }
	iriParser, _ := internet.NewIRIFormat(four)
	uriFour := four
	uriFour.Grammar = internet.GrammarURI
	uriParser, _ := internet.NewIRIFormat(uriFour)
	iriUpper, _ := internet.NewIRIFormat(internet.IRIOptions{MaxLength: &large})
	tplParser, _ := internet.NewURITemplateFormat(internet.URITemplateOptions{MinLength: &small, MaxLength: &small})
	tplUpper, _ := internet.NewURITemplateFormat(internet.URITemplateOptions{MaxLength: &large})
	box, _ := internet.NewMailboxFormat(internet.MailboxOptions{AllowDotAtomDomain: true,
		AllowInternationalized: true, MinLength: &small, MaxLength: &small})
	for _, u := range lengthUnits {
		for _, c := range []struct {
			name  string
			limit int
			parse func(string) error
		}{
			{"ParseURI", 8192, uriDefault},
			{"ParseIRI", 8192, iriDefault},
			{"ParseURITemplate", 8192, tplDefault},
			{"an IRI format at its upper bound", 65536, func(s string) error { _, err := iriUpper.Parse(s); return err }},
			{"a template format at its upper bound", 65536, func(s string) error { _, err := tplUpper.Parse(s); return err }},
		} {
			for _, n := range []int{c.limit - 1, c.limit} {
				if err := c.parse(strings.Repeat(u.unit, n)); isLength(err, internet.ConstraintMaxLength) {
					t.Errorf("%s, %d of %s: refused for its length: %v", c.name, n, u.name, err)
				}
			}
			err := c.parse(strings.Repeat(u.unit, c.limit+1))
			want := fmt.Sprint(c.limit)
			if !isLength(err, internet.ConstraintMaxLength) || !strings.HasSuffix(err.Error(), ", more than "+want+" code points") {
				t.Errorf("%s, %d of %s: %v", c.name, c.limit+1, u.name, err)
			}
		}
		for _, c := range []struct {
			name  string
			text  func(n int) string
			parse func(string) error
			valid func(string) bool
		}{
			{"IRI format", func(n int) string { return strings.Repeat(u.unit, n) },
				func(s string) error { _, err := iriParser.Parse(s); return err }, iriParser.Valid},
			{"URI format", func(n int) string { return strings.Repeat(u.unit, n) },
				func(s string) error { _, err := uriParser.Parse(s); return err }, uriParser.Valid},
			{"template format", func(n int) string { return strings.Repeat(u.unit, n) },
				func(s string) error { _, err := tplParser.Parse(s); return err }, tplParser.Valid},
			{"mailbox format", func(n int) string { return "a@" + strings.Repeat(u.unit, n-2) },
				func(s string) error { _, err := box.Parse(s); return err }, box.Valid},
		} {
			if err := c.parse(c.text(4)); isLength(err, internet.ConstraintMinLength) || isLength(err, internet.ConstraintMaxLength) {
				t.Errorf("%s, 4 of %s: refused for its length: %v", c.name, u.name, err)
			}
			short, long := c.parse(c.text(3)), c.parse(c.text(5))
			if !isLength(short, internet.ConstraintMinLength) || !strings.HasSuffix(short.Error(), ", fewer than 4 code points") {
				t.Errorf("%s, 3 of %s: %v", c.name, u.name, short)
			}
			if !isLength(long, internet.ConstraintMaxLength) || !strings.HasSuffix(long.Error(), ", more than 4 code points") {
				t.Errorf("%s, 5 of %s: %v", c.name, u.name, long)
			}
			if c.valid(c.text(3)) || c.valid(c.text(5)) {
				t.Errorf("%s of %s: Valid admitted a length it refuses", c.name, u.name)
			}
		}
	}
	// A text that is read is read whole: the units that are characters are kept as they are.
	for _, unit := range []string{"a", "é", "ࠀ", "\U00020000"} {
		text := strings.Repeat(unit, 8192)
		r, err := internet.StandardIRI.Parse(text)
		if err != nil || r.String() != text {
			t.Errorf("8192 of %q: %v", unit, err)
		}
		if _, err := internet.StandardURITemplate.Parse(text); err != nil {
			t.Errorf("a template of 8192 of %q: %v", unit, err)
		}
	}
}

// A reference of 8,192 characters of four octets is read, and one of one more is refused, through
// the forms that read octets.
func TestUnmarshalTextCountsCodePoints(t *testing.T) {
	for _, unit := range []string{"a", "é", "ࠀ", "\U00020000", "\xe2\x82", "\xf0\x9f\x98"} {
		var r internet.IRI
		var tp internet.URITemplate
		for name, un := range map[string]func([]byte) error{
			"IRI": r.UnmarshalText, "URITemplate": tp.UnmarshalText,
		} {
			err := un([]byte(strings.Repeat(unit, 8192)))
			if isLength(err, internet.ConstraintMaxLength) {
				t.Errorf("%s: 8192 of %q is refused for its length: %v", name, unit, err)
			}
			err = un([]byte(strings.Repeat(unit, 8193)))
			if !isLength(err, internet.ConstraintMaxLength) || !strings.HasSuffix(err.Error(), ", more than 8192 code points") {
				t.Errorf("%s: 8193 of %q: %v", name, unit, err)
			}
		}
	}
}

// Punycode's 256 are code points, read; and each ill-formed subpart is one.
func TestPunycodeCountsCodePoints(t *testing.T) {
	for _, u := range lengthUnits {
		for _, n := range []int{255, 256} {
			// What is read is not judged here: "a" alone is a digit, and a text of it is read.
			_, err := internet.DecodePunycode(strings.Repeat(u.unit, n))
			if _, ok := err.(*internet.PunycodeLimitError); ok {
				t.Errorf("%d of %s is refused as too long: %v", n, u.name, err)
			}
		}
		_, err := internet.DecodePunycode(strings.Repeat(u.unit, 257))
		pe, ok := err.(*internet.PunycodeLimitError)
		if !ok || pe.Limit != internet.LimitTooLong || pe.Bound != 256 || pe.Index != 0 ||
			err.Error() != "internet: Punycode: TOO_LONG at byte 0, more than 256 code points" {
			t.Errorf("257 of %s: %v", u.name, err)
		}
	}
	for _, unit := range []string{"é", "ࠀ", "\U00020000"} {
		_, err := internet.EncodePunycode(strings.Repeat(unit, 257))
		pe, ok := err.(*internet.PunycodeLimitError)
		if !ok || pe.Limit != internet.LimitTooLong || pe.Bound != 256 || pe.Index != -1 {
			t.Errorf("257 of %q written: %v", unit, err)
		}
	}
}

// A label of 59 characters beyond ASCII can make an A-label of 63 octets, and one of 60 cannot:
// the characters are counted as code points, an ill-formed subpart of UTF-8 as one, where each of
// its octets counted before. A label of 59 ill-formed subparts is refused for its octets, which are
// no character, and is no label that is too long.
func TestALabelsCharactersAreCodePoints(t *testing.T) {
	for _, u := range lengthUnits[1:] {
		for _, n := range []int{58, 59} {
			_, err := internet.StandardHostName.Parse(strings.Repeat(u.unit, n))
			pe, ok := err.(*internet.HostSyntaxError)
			if !ok {
				t.Errorf("%d of %s: %v", n, u.name, err)
			} else if illFormed(u.unit) && pe.Reason == internet.ReasonLabelTooLong {
				t.Errorf("%d of %s: refused as too long: %v", n, u.name, err)
			}
		}
		_, err := internet.StandardHostName.Parse(strings.Repeat(u.unit, 60))
		if pe, ok := err.(*internet.HostSyntaxError); !ok || pe.Reason != internet.ReasonLabelTooLong || pe.Index != 0 {
			t.Errorf("60 of %s: %v", u.name, err)
		}
	}
	// ASCII is 63 octets.
	if _, err := internet.StandardHostName.Parse(strings.Repeat("a", 63)); err != nil {
		t.Error(err)
	}
	if _, err := internet.StandardHostName.Parse(strings.Repeat("a", 64)); err == nil {
		t.Error("a label of 64 was read")
	}
}

func illFormed(s string) bool { return !utf8.ValidString(s) }

// A local part is of 64 octets, whatever its characters are.
func TestALocalPartIsOctets(t *testing.T) {
	p, _ := internet.NewMailboxFormat(internet.MailboxOptions{AllowInternationalized: true})
	for _, unit := range []string{"a", "é", "ࠀ", "\U00020000"} {
		whole := 64 / len(unit)
		kept := strings.Repeat(unit, whole) + strings.Repeat("a", 64-whole*len(unit))
		if len(kept) != 64 {
			t.Fatalf("%q: %d octets", unit, len(kept))
		}
		under := strings.Repeat(unit, whole-1) + strings.Repeat("a", 64-(whole-1)*len(unit)-1)
		if len(under) != 63 {
			t.Fatalf("%q: %d octets", unit, len(under))
		}
		for _, text := range []string{kept, under} {
			if _, err := p.Parse(text + "@example.com"); err != nil {
				t.Errorf("a local part of %d octets of %q: %v", len(text), unit, err)
			}
		}
		_, err := p.Parse(kept + "a@example.com")
		if me, ok := err.(*internet.MailboxSyntaxError); !ok || me.Reason != internet.ReasonLocalPartTooLong {
			t.Errorf("a local part of 65 octets of %q: %v", unit, err)
		}
	}
}

// No path that refuses holds the text: not the message, not a field, not what JSON or %#v shows,
// and not a cause. The text is a marker of an ASCII word, a character of four octets and an octet
// that is no UTF-8.
func TestEveryRefusalHoldsNothingOfTheText(t *testing.T) {
	const marker = "SECRET\U0001f600\xe2\x82"
	var errs []error
	add := func(err error) {
		t.Helper()
		if err == nil {
			t.Error("a text that should be refused was read")
		}
		errs = append(errs, err)
	}
	three, no := int64(3), false
	uri := internet.GrammarURI
	long := strings.Repeat(marker, 9000)
	iri, _ := internet.NewIRIFormat(internet.IRIOptions{MaxLength: &three})
	min, _ := internet.NewIRIFormat(internet.IRIOptions{MinLength: new(int64(500))})
	schemes, _ := internet.NewIRIFormat(internet.IRIOptions{Grammar: uri, Schemes: []string{"ftp"}})
	noRel, _ := internet.NewIRIFormat(internet.IRIOptions{Grammar: uri, AllowRelative: &no})
	noFrag, _ := internet.NewIRIFormat(internet.IRIOptions{Grammar: uri, AllowFragment: &no})
	tpl, _ := internet.NewURITemplateFormat(internet.URITemplateOptions{MaxLength: &three})
	tplMin, _ := internet.NewURITemplateFormat(internet.URITemplateOptions{MinLength: new(int64(500))})
	tplLevel, _ := internet.NewURITemplateFormat(internet.URITemplateOptions{MaxLevel: new(1)})
	box, _ := internet.NewMailboxFormat(internet.MailboxOptions{AllowDotAtomDomain: true, AllowInternationalized: true,
		MaxLength: new(int64(10))})
	boxMin, _ := internet.NewMailboxFormat(internet.MailboxOptions{AllowDotAtomDomain: true, MinLength: new(int64(500))})
	boxIntl, _ := internet.NewMailboxFormat(internet.MailboxOptions{AllowInternationalized: true})
	noIDN, _ := internet.NewHostNameFormat(internet.HostNameOptions{AllowIDN: &no})
	portNoIDN, _ := internet.NewHostPortFormat(internet.HostPortOptions{AllowIDN: &no})
	var e error
	_, e = iri.Parse("http://h/" + marker)
	add(e)
	_, e = min.Parse(marker)
	add(e)
	_, e = schemes.Parse("http://h/" + marker)
	add(e)
	_, e = noRel.Parse("/" + marker)
	add(e)
	_, e = noFrag.Parse("http://h/#" + marker)
	add(e)
	_, e = internet.StandardURI.Parse(long)
	add(e)
	_, e = internet.StandardIRI.Parse(long)
	add(e)
	_, e = internet.StandardIRI.Parse("http://u:" + marker + "@h/")
	add(e)
	_, e = tpl.Parse(marker)
	add(e)
	_, e = tplMin.Parse(marker)
	add(e)
	_, e = tplLevel.Parse("{a:3}" + marker)
	add(e)
	_, e = internet.StandardURITemplate.Parse(long)
	add(e)
	_, e = box.Parse(marker + "@b")
	add(e)
	_, e = boxMin.Parse(marker + "@b")
	add(e)
	_, e = boxIntl.Parse(strings.Repeat("é", 40) + "@" + marker)
	add(e)
	_, e = internet.StandardMailbox.Parse(marker + "@example.com")
	add(e)
	_, e = internet.StandardMailbox.Parse("a@" + marker)
	add(e)
	_, e = noIDN.Parse("bücher.example")
	add(e)
	_, e = portNoIDN.Parse("bücher.example:80")
	add(e)
	_, e = internet.StandardHostName.Parse(marker)
	add(e)
	_, e = internet.StandardHostName.Parse(strings.Repeat(marker, 3))
	add(e)
	_, e = internet.StandardHost.Parse("[" + marker + "]")
	add(e)
	_, e = internet.StandardHostPort.Parse(marker + ":80")
	add(e)
	_, e = internet.StandardHostPort.Parse("a." + marker + ":x")
	add(e)
	_, e = internet.StandardHostPort.Parse(strings.Repeat("a.", 200) + "b:80")
	add(e)
	_, e = internet.DecodePunycode(marker + "-a")
	add(e)
	_, e = internet.DecodePunycode(strings.Repeat(marker, 100))
	add(e)
	_, e = internet.EncodePunycode(strings.Repeat(marker, 100))
	add(e)
	_, e = internet.EncodePunycode(marker)
	add(e)
	_, e = internet.StandardIPv6Address.Parse("::" + marker)
	add(e)
	_, e = internet.ParseIPv4Network("1.2.3.4/" + marker)
	add(e)
	_, e = internet.StandardEUI64.Parse(marker)
	add(e)
	var r internet.IRI
	add(r.UnmarshalText([]byte(long)))
	var tp internet.URITemplate
	add(tp.UnmarshalText([]byte(long)))
	for _, err := range errs {
		if err == nil {
			continue
		}
		shown := []string{err.Error(), fmt.Sprintf("%v", err), fmt.Sprintf("%+v", err), fmt.Sprintf("%#v", err),
			fmt.Sprintf("%q", err)}
		if j, jerr := json.Marshal(err); jerr == nil {
			shown = append(shown, string(j))
		}
		for cause := errors.Unwrap(err); cause != nil; cause = errors.Unwrap(cause) {
			shown = append(shown, fmt.Sprintf("%#v", cause), cause.Error())
		}
		for _, form := range shown {
			if strings.Contains(form, "SECRET") || strings.Contains(form, "\U0001f600") ||
				strings.Contains(form, "\xe2\x82") || strings.Contains(form, "\\U0001f600") ||
				strings.Contains(form, "1F600") {
				t.Errorf("%T shows the text: %s", err, form)
			}
		}
	}
}

// The reserved-hyphen check reads characters, and an ill-formed subpart is one of them, so `--` at
// the third and fourth place is told where each subpart is one. The first three are of the
// assessor's differential, which the Rust answers the same.
func TestTheReservedHyphensAreAtCharactersAndASubpartIsOne(t *testing.T) {
	for _, c := range []struct {
		hex    string
		reason internet.Reason
		index  int
	}{
		{"e2822d2dc3a9e0a080", internet.ReasonCharacterNotPermitted, 0},
		{"bfe2822d2dbfeda080", internet.ReasonReservedHyphens, 3},
		{"e282f0a080802d2d", internet.ReasonReservedHyphens, 6},
		{"f09f98c3a92d2dc080c3a9", internet.ReasonReservedHyphens, 5},
	} {
		raw, err := hex.DecodeString(c.hex)
		if err != nil {
			t.Fatal(err)
		}
		_, err = internet.StandardHostName.Parse(string(raw))
		pe, ok := err.(*internet.HostSyntaxError)
		if !ok || pe.Reason != c.reason || pe.Index != c.index {
			t.Errorf("%s: %v, want %s at %d", c.hex, err, c.reason, c.index)
		}
	}
}

// A mailbox format's write judges a mailbox by its code points, as its read does: at the limit, one
// under and one over, for characters of two to four octets, and a minimum that counts the same. The
// refusal's Count is the text's code points, which a character beyond U+FFFF tells from its octets
// and its UTF-16 units.
func TestMailboxWriteCountsCodePoints(t *testing.T) {
	reader, err := internet.NewMailboxFormat(internet.MailboxOptions{
		AllowDotAtomDomain: true, AllowInternationalized: true, MaxLength: new(int64(8192)),
	})
	if err != nil {
		t.Fatal(err)
	}
	judge, err := internet.NewMailboxFormat(internet.MailboxOptions{
		AllowDotAtomDomain: true, AllowInternationalized: true, MinLength: new(int64(4)), MaxLength: new(int64(1024)),
	})
	if err != nil {
		t.Fatal(err)
	}
	refused := func(m internet.Mailbox) (internet.Constraint, int64, int64) {
		_, err := judge.Append(nil, m)
		var c *internet.MailboxConstraintError
		if !errors.As(err, &c) {
			return "", 0, 0
		}
		return c.Constraint, c.Count, c.Bound
	}
	for _, u := range lengthUnits[1:4] {
		for _, c := range []struct {
			count int
			want  internet.Constraint
		}{{1023, ""}, {1024, ""}, {1025, internet.ConstraintMaxLength}} {
			m, err := reader.Parse("a@" + strings.Repeat(u.unit, c.count-2))
			if err != nil {
				t.Fatal(err)
			}
			got, count, bound := refused(m)
			if got != c.want || judge.Writable(m) != (c.want == "") || c.want != "" && (count != int64(c.count) || bound != 1024) {
				t.Errorf("%d of %s: %q %d %d, want %q", c.count, u.name, got, count, bound, c.want)
			}
		}
		m, err := reader.Parse("a@" + u.unit)
		if err != nil {
			t.Fatal(err)
		}
		if got, count, bound := refused(m); got != internet.ConstraintMinLength || count != 3 || bound != 4 {
			t.Errorf("3 of %s: %q %d %d, want a minimum", u.name, got, count, bound)
		}
		m, err = reader.Parse("a@" + u.unit + u.unit)
		if err != nil {
			t.Fatal(err)
		}
		if got, _, _ := refused(m); got != "" {
			t.Errorf("4 of %s: %q", u.name, got)
		}
	}
	// The read's refusal holds the count too, of the range read, and a caller's refusal is handed
	// the same.
	astral := "a@" + strings.Repeat("\U0001F600", 1023)
	_, err = judge.ParseRange("xx"+astral, 2, 2+len(astral))
	var c *internet.MailboxConstraintError
	if !errors.As(err, &c) || c.Constraint != internet.ConstraintMaxLength || c.Count != 1025 || c.Bound != 1024 {
		t.Errorf("1,025 code points of 4,094 octets: %v", err)
	}
}

func intPtr(n int) *int { return &n }

// The library's own refusal of a length holds the text's count in code points beside the bound, of
// a read and of a write, and -1 beside a constraint that is no length. A character beyond U+FFFF is
// one code point, two UTF-16 units and four octets, so the count tells them apart.
func TestALengthRefusalHoldsTheCount(t *testing.T) {
	astral := strings.Repeat("\U00020000", 8190)
	ref, tpl := "/"+astral+"/", "/"+astral+"/"
	wideIRI, _ := internet.NewIRIFormat(internet.IRIOptions{MaxLength: new(int64(65536))})
	wideTpl, _ := internet.NewURITemplateFormat(internet.URITemplateOptions{MaxLength: new(int64(65536))})
	r, _ := wideIRI.Parse(ref)
	tv, _ := wideTpl.Parse(tpl)
	type figures struct {
		c            internet.Constraint
		count, bound int64
	}
	of := func(err error) figures {
		var i *internet.IRIConstraintError
		var u *internet.URITemplateConstraintError
		switch {
		case errors.As(err, &i):
			return figures{i.Constraint, i.Count, i.Bound}
		case errors.As(err, &u):
			return figures{u.Constraint, u.Count, u.Bound}
		}
		return figures{}
	}
	over := figures{internet.ConstraintMaxLength, 8193, 8192}
	for name, tc := range map[string]struct {
		call func() error
		want figures
	}{
		"IRI read":       {func() error { _, err := internet.StandardIRI.Parse(ref + "a"); return err }, over},
		"URI read":       {func() error { _, err := internet.StandardURI.ParseBytes([]byte(ref+"a"), 0, len(ref)+1); return err }, over},
		"IRI write":      {func() error { _, err := internet.StandardIRI.Append(nil, r); return err }, figures{}},
		"template read":  {func() error { _, err := internet.StandardURITemplate.Parse(tpl + "a"); return err }, over},
		"template write": {func() error { _, err := internet.StandardURITemplate.Append(nil, tv); return err }, figures{}},
		"IRI write, one over": {func() error {
			long, _ := wideIRI.Parse(ref + "ab")
			_, err := internet.StandardIRI.Append(nil, long)
			return err
		}, figures{internet.ConstraintMaxLength, 8194, 8192}},
		"template write, one over": {func() error {
			long, _ := wideTpl.Parse(tpl + "a")
			_, err := internet.StandardURITemplate.Append(nil, long)
			return err
		}, over},
		"IRI scheme": {func() error {
			f, _ := internet.NewIRIFormat(internet.IRIOptions{Schemes: []string{"a"}})
			_, err := f.Parse("b:")
			return err
		}, figures{internet.ConstraintSchemes, -1, -1}},
		"template level": {func() error {
			f, _ := internet.NewURITemplateFormat(internet.URITemplateOptions{MaxLevel: new(1)})
			_, err := f.Parse("{+a}")
			return err
		}, figures{internet.ConstraintMaxLevel, -1, -1}},
	} {
		if got := of(tc.call()); got != tc.want {
			t.Errorf("%s: %+v, want %+v", name, got, tc.want)
		}
	}
}
