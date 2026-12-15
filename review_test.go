package internet_test

import (
	"errors"
	"net/netip"
	"reflect"
	"strings"
	"testing"

	internet "ltr8.io/internet"
)

// Every kind of error says what it holds, whole: the type, a reason or a constraint, and where.
func TestEveryKindOfMessageIsHeldWhole(t *testing.T) {
	for _, c := range []struct {
		err  error
		want string
	}{
		{&internet.AddressParseError{Reason: internet.ReasonLeadingZero, Index: 3}, "internet: address: LEADING_ZERO at byte 3"},
		{&internet.NetworkParseError{Reason: internet.ReasonPrefixLength, Index: 7}, "internet: network: PREFIX_LENGTH at byte 7"},
		{&internet.EUIParseError{Reason: internet.ReasonSeparator, Index: 2}, "internet: EUI: SEPARATOR at byte 2"},
		{&internet.HostParseError{Reason: internet.ReasonEmptyLabel, Index: 0}, "internet: host: EMPTY_LABEL at byte 0"},
		{&internet.PunycodeError{Reason: internet.ReasonTooLong, Index: -1}, "internet: Punycode: TOO_LONG"},
		{&internet.IRIParseError{Reason: internet.ReasonIPFuture, Index: 3}, "internet: reference: IP_FUTURE at byte 3"},
		{&internet.MailboxParseError{Reason: internet.ReasonSecondAt, Index: 4}, "internet: mailbox: SECOND_AT at byte 4"},
		{&internet.URITemplateParseError{Reason: internet.ReasonUnclosedExpression, Index: 1}, "internet: URI Template: UNCLOSED_EXPRESSION at byte 1"},
		{&internet.HostPortParseError{Reason: internet.ReasonPortRange, Index: 5}, "internet: host and port: PORT_RANGE at byte 5"},
		{&internet.ExpansionError{Reason: internet.ReasonPrefixOfComposite, Index: 3}, "internet: expansion: PREFIX_OF_COMPOSITE at byte 3"},
		{&internet.AddressConstraintError{Constraint: internet.ConstraintWithin}, "internet: address: WITHIN"},
		{&internet.NetworkConstraintError{Constraint: internet.ConstraintMinPrefix}, "internet: network: MIN_PREFIX"},
		{&internet.HostNameConstraintError{Constraint: internet.ConstraintAllowIDN}, "internet: host name: ALLOW_IDN"},
		{&internet.IRIConstraintError{Constraint: internet.ConstraintSchemes}, "internet: reference: SCHEMES"},
		{&internet.MailboxConstraintError{Constraint: internet.ConstraintMaxLength}, "internet: mailbox: MAX_LENGTH"},
		{&internet.URITemplateConstraintError{Constraint: internet.ConstraintMaxLevel}, "internet: URI Template: MAX_LEVEL"},
		{&internet.HostPortConstraintError{Constraint: internet.ConstraintMinPort}, "internet: host and port: MIN_PORT"},
		{&internet.OptionError{Option: "Within"}, "internet: options admit nothing or are out of range: Within"},
	} {
		if got := c.err.Error(); got != c.want {
			t.Errorf("%T: %q, want %q", c.err, got, c.want)
		}
	}
	// The same, of the errors that the reads make.
	for text, want := range map[string]string{
		"a_b:80":  "internet: host and port: HOST at byte 1",
		"a:99999": "internet: host and port: PORT_RANGE at byte 2",
	} {
		_, err := internet.ParseHostPort(text)
		if err == nil || err.Error() != want {
			t.Errorf("%q: %v, want %q", text, err, want)
		}
	}
	tp, _ := internet.ParseURITemplate("a{/lw:30}")
	_, err := tp.ExpandMap(map[string]internet.Value{"lw": internet.ListValue("a")})
	if err == nil || err.Error() != "internet: expansion: PREFIX_OF_COMPOSITE at byte 3" {
		t.Errorf("%v", err)
	}
}

// A refusal for a prefix on a list or a map is at the variable's name.
func TestAPrefixOfACompositeIsRefusedAtTheName(t *testing.T) {
	tp, _ := internet.ParseURITemplate("a{/x,lw:30}")
	vars := map[string]internet.Value{"x": internet.StringValue("1"), "lw": internet.ListValue("a")}
	_, err := tp.ExpandMap(vars)
	var e *internet.ExpansionError
	if !errors.As(err, &e) || e.Reason != internet.ReasonPrefixOfComposite || e.Index != 5 {
		t.Errorf("%#v", err)
	}
	// An index of a template with a character beyond ASCII counts bytes.
	tp, _ = internet.ParseURITemplate("é{lw:3}")
	_, err = tp.ExpandMap(vars)
	if !errors.As(err, &e) || e.Index != 3 {
		t.Errorf("%#v", err)
	}
}

// A host name that is too long for a host and port unwraps to the host name's refusal.
func TestHostTooLongUnwrapsToNameTooLong(t *testing.T) {
	_, err := internet.ParseHostPort(strings.Repeat("a.", 130) + "a:80")
	var hp *internet.HostPortParseError
	var h *internet.HostParseError
	if !errors.As(err, &hp) || hp.Reason != internet.ReasonHostTooLong || hp.Index != -1 {
		t.Fatalf("%#v", err)
	}
	if !errors.As(err, &h) || h.Reason != internet.ReasonNameTooLong || h.Index != -1 {
		t.Fatalf("%#v", err)
	}
	// The other reasons hold no host's refusal.
	_, err = internet.ParseHostPort("a:99999")
	if errors.Unwrap(err) != nil {
		t.Errorf("%#v unwraps", err)
	}
	_, err = internet.ParseHostPort("a_b:80")
	if errors.Unwrap(err) == nil {
		t.Errorf("%#v does not unwrap", err)
	}
}

// A text of Punycode that is too long to write is refused before it is read, at no place.
func TestEncodePunycodeTooLongHasNoIndex(t *testing.T) {
	_, err := internet.EncodePunycode(strings.Repeat("é", 300))
	var p *internet.PunycodeError
	if !errors.As(err, &p) || p.Reason != internet.ReasonTooLong || p.Index != -1 {
		t.Errorf("%#v", err)
	}
}

// The options of a parser are a copy: a list that Options answers is the caller's.
func TestOptionsAreCopies(t *testing.T) {
	p, err := internet.NewIRIParser(internet.IRIOptions{Schemes: []string{"https", "http"}})
	if err != nil {
		t.Fatal(err)
	}
	o := p.Options()
	o.Schemes[0] = "ftp"
	if got := p.Options().Schemes; !reflect.DeepEqual(got, []string{"http", "https"}) {
		t.Errorf("%q", got)
	}
	a, err := internet.NewIPv4Parser(internet.AddressOptions{Within: []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")}})
	if err != nil {
		t.Fatal(err)
	}
	ao := a.Options()
	ao.Within[0] = netip.MustParsePrefix("11.0.0.0/8")
	if got := a.Options().Within[0]; got != netip.MustParsePrefix("10.0.0.0/8") {
		t.Errorf("%v", got)
	}
}

// The options of a parser are a set, in order: by address, and for one address by its length.
func TestOptionsAreInOrderByAddressThenLength(t *testing.T) {
	short, long, other := netip.MustParsePrefix("10.0.0.0/8"), netip.MustParsePrefix("10.0.0.0/16"), netip.MustParsePrefix("9.0.0.0/8")
	p, err := internet.NewIPv4Parser(internet.AddressOptions{Within: []netip.Prefix{long, short, other, short}})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := p.Options().Within, []netip.Prefix{other, short, long}; !reflect.DeepEqual(got, want) {
		t.Errorf("%v, want %v", got, want)
	}
}

// An address in brackets that is no IPv6 address, as an IPvFuture is not without a hexadecimal
// digit after its "v", is no host; and in a reference it is refused as an IPvFuture.
func TestAnIPvFutureNeedsADigit(t *testing.T) {
	for _, text := range []string{"[v.ab]", "[v.]"} {
		if _, err := internet.ParseHost(text); err == nil {
			t.Errorf("host %q is read", text)
		}
		if _, err := internet.ParseHostPort(text + ":80"); err == nil {
			t.Errorf("host and port %q is read", text)
		}
	}
	_, err := internet.ParseURI("//[v.ab]")
	var e *internet.IRIParseError
	if !errors.As(err, &e) || e.Reason != internet.ReasonIPFuture || e.Index != 3 {
		t.Errorf("%#v", err)
	}
	if _, err := internet.ParseURI("//[v1.ab]"); err != nil {
		t.Errorf("%v", err)
	}
}

// Arabic-Indic and Extended Arabic-Indic digits are not mixed (RFC 5892 appendix A.8 and A.9): the
// first of the two that stands is the refusal, whichever comes first.
func TestTheTwoKindsOfArabicDigitsAreNotMixed(t *testing.T) {
	for _, c := range []struct {
		text  string
		index int
	}{
		{"۰٠", 0},
		{"٠۰", 0},
		{"a۰٠", 1},
		{"۰۱٠", 0},
	} {
		_, err := internet.ParseHostName(c.text)
		var e *internet.HostParseError
		if !errors.As(err, &e) || e.Reason != internet.ReasonCharacterNotPermitted || e.Index != c.index {
			t.Errorf("%+q: %#v, want CHARACTER_NOT_PERMITTED at %d", c.text, err, c.index)
		}
	}
	for _, text := range []string{"٠١", "۰۱"} {
		if _, err := internet.ParseHostName("a" + text); err != nil {
			// A digit label may not end a name, but its characters are permitted.
			var e *internet.HostParseError
			if errors.As(err, &e) && e.Reason == internet.ReasonCharacterNotPermitted {
				t.Errorf("%+q: %v", text, err)
			}
		}
	}
}

// In a domain that is a dot-atom, an "@" after a dot is a second "@", as it is after an atom; in a
// local part an empty atom is refused where it is.
func TestADotThenAtInADotAtomDomain(t *testing.T) {
	yes := true
	p, err := internet.NewMailboxParser(internet.MailboxOptions{AllowDotAtomDomain: &yes})
	if err != nil {
		t.Fatal(err)
	}
	for text, want := range map[string]string{
		"a@b.@c":                 "internet: mailbox: SECOND_AT at byte 4",
		"9@_.-+!9_.-+!9c-+.@+_c": "internet: mailbox: SECOND_AT at byte 18",
		"a.@b":                   "internet: mailbox: EMPTY_ATOM at byte 2",
		"a@b.":                   "internet: mailbox: EMPTY_ATOM at byte 4",
		"a@b..c":                 "internet: mailbox: EMPTY_ATOM at byte 4",
		"a@b@c":                  "internet: mailbox: SECOND_AT at byte 3",
	} {
		if _, err := p.Parse(text); err == nil || err.Error() != want {
			t.Errorf("%q: %v, want %q", text, err, want)
		}
	}
}

// A dotted quad that follows a group with a letter of hexadecimal is refused for the letter, at the
// dot, and a dotted quad of decimal digits for the dotted quad's own fault.
func TestAnEmbeddedQuadAfterAHexLetter(t *testing.T) {
	for text, want := range map[string]string{
		"::01c.2.30.4": "internet: address: UNEXPECTED_CHARACTER at byte 5",
		"::01D.2.3.":   "internet: address: UNEXPECTED_CHARACTER at byte 5",
		"::00a.":       "internet: address: UNEXPECTED_CHARACTER at byte 5",
		"::300a.1.1.1": "internet: address: UNEXPECTED_CHARACTER at byte 6",
		"::256E.2.3.4": "internet: address: UNEXPECTED_CHARACTER at byte 6",
		"::256c.2.3.4": "internet: address: UNEXPECTED_CHARACTER at byte 6",
		"::01A2.3.4":   "internet: address: UNEXPECTED_CHARACTER at byte 6",
		"::300.1.1.1":  "internet: address: OCTET_ABOVE_255 at byte 5",
		"::01.2.3.4":   "internet: address: LEADING_ZERO at byte 4",
	} {
		if _, err := internet.ParseIPv6(text); err == nil || err.Error() != want {
			t.Errorf("%q: %v, want %q", text, err, want)
		}
	}
}

// The length of an IRI or a template that UnmarshalText reads is judged before the text is copied.
func TestUnmarshalTextJudgesTheLengthFirst(t *testing.T) {
	long := []byte("s:" + strings.Repeat("a", internet.DefaultReferenceMaxLength))
	var r internet.IRI
	var ce *internet.IRIConstraintError
	if err := r.UnmarshalText(long); !errors.As(err, &ce) || ce.Constraint != internet.ConstraintMaxLength {
		t.Errorf("%v", err)
	}
	var tp internet.URITemplate
	var te *internet.URITemplateConstraintError
	if err := tp.UnmarshalText([]byte(strings.Repeat("a", internet.DefaultTemplateMaxLength+1))); !errors.As(err, &te) ||
		te.Constraint != internet.ConstraintMaxLength {
		t.Errorf("%v", err)
	}
	allocs := testing.AllocsPerRun(10, func() { _ = r.UnmarshalText(long) })
	if allocs > 1 {
		t.Errorf("%v allocations, for the error alone", allocs)
	}
}

// The names of the surface are of the kinds the README says: a reason, a constraint and a property
// are types of their own, and not aliases of what they hold.
func TestTheKindsOfTheSurface(t *testing.T) {
	for _, c := range []struct {
		v    any
		name string
		kind reflect.Kind
	}{
		{internet.ReasonEmpty, "Reason", reflect.String},
		{internet.ConstraintWithin, "Constraint", reflect.String},
		{internet.IDNAPValid, "IDNAProperty", reflect.Uint8},
	} {
		ty := reflect.TypeOf(c.v)
		if ty.Name() != c.name || ty.Kind() != c.kind || ty.PkgPath() != "ltr8.io/internet" {
			t.Errorf("%v is %v, want a %s of %v of this package", c.v, ty, c.name, c.kind)
		}
	}
	// Every error is a pointer of its own type, and holds no cause but a host and port's.
	for _, text := range []string{"1.2.3", "a_b", ""} {
		_, e1 := internet.ParseIPv4(text)
		_, e2 := internet.ParseHostName(text)
		for _, e := range []error{e1, e2} {
			if e == nil {
				continue
			}
			if reflect.TypeOf(e).Kind() != reflect.Pointer {
				t.Errorf("%T is no pointer", e)
			}
			if errors.Unwrap(e) != nil {
				t.Errorf("%T unwraps", e)
			}
		}
	}
	// The members of a kind are the ones the hub names.
	if got := len(allReasons()); got != 68 {
		t.Errorf("%d reasons", got)
	}
}

func allReasons() []internet.Reason {
	return []internet.Reason{
		internet.ReasonAddress, internet.ReasonAfterIPLiteral, internet.ReasonBidiRule, internet.ReasonCharacter,
		internet.ReasonCharacterNotPermitted, internet.ReasonCodePoint, internet.ReasonColonInFirstSegment,
		internet.ReasonDigit, internet.ReasonDomain, internet.ReasonDomainTooLong, internet.ReasonEmpty,
		internet.ReasonEmptyAtom, internet.ReasonEmptyDomain, internet.ReasonEmptyLabel, internet.ReasonEmptyLocalPart,
		internet.ReasonGroupCount, internet.ReasonGroupTooLong, internet.ReasonHost, internet.ReasonHostTooLong,
		internet.ReasonIPFuture, internet.ReasonIPv6Address, internet.ReasonLabelCharacter, internet.ReasonLabelHyphen,
		internet.ReasonLabelTooLong, internet.ReasonLastLabelDigit, internet.ReasonLeadingCombiningMark,
		internet.ReasonLeadingZero, internet.ReasonLength, internet.ReasonLiteral, internet.ReasonLocalPartTooLong,
		internet.ReasonMissingAt, internet.ReasonModifier, internet.ReasonNameTooLong, internet.ReasonNonASCII,
		internet.ReasonNotAnALabel, internet.ReasonNotBasic, internet.ReasonNotIPv4, internet.ReasonNotIPv6,
		internet.ReasonNotNFC, internet.ReasonNotUCSChar, internet.ReasonNotUnicode, internet.ReasonOctetAbove255,
		internet.ReasonOctetCount, internet.ReasonOverflow, internet.ReasonPercentEncoded, internet.ReasonPercentEncoding,
		internet.ReasonPort, internet.ReasonPortRange, internet.ReasonPrefixAboveWidth, internet.ReasonPrefixLength,
		internet.ReasonPrefixOfComposite, internet.ReasonPrivateUse, internet.ReasonReservedHyphens,
		internet.ReasonReservedOperator, internet.ReasonSecondAt, internet.ReasonSecondCompression, internet.ReasonSeparator,
		internet.ReasonSlash, internet.ReasonTooLong, internet.ReasonTrailingDot, internet.ReasonTruncated,
		internet.ReasonUnbracketedIPv6, internet.ReasonUnclosedExpression, internet.ReasonUnclosedIPLiteral,
		internet.ReasonUnexpectedCharacter, internet.ReasonUnexpectedEnd, internet.ReasonVariableName,
		internet.ReasonZoneIdentifier,
	}
}

// Geresh and gershayim follow a Hebrew letter (RFC 5892 appendix A.5 and A.6), and are refused
// anywhere else.
func TestGereshAndGershayimFollowAHebrewLetter(t *testing.T) {
	for _, text := range []string{"\u05d0\u05f3", "\u05d0\u05f4", "\u05d0\u05f3\u05d0", "\u05d0\u05f3\u05f3"} {
		if _, err := internet.ParseHostName(text); err != nil {
			t.Errorf("%+q: %v", text, err)
		}
	}
	for text, at := range map[string]int{"\u05f3\u05d0": 0, "a\u05f3": 1} {
		_, err := internet.ParseHostName(text)
		var e *internet.HostParseError
		if !errors.As(err, &e) || e.Reason != internet.ReasonCharacterNotPermitted || e.Index != at {
			t.Errorf("%+q: %#v", text, err)
		}
	}
}
