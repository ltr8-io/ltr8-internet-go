package internet_test

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"net/netip"
	"path/filepath"
	"reflect"
	"strconv"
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
		{&internet.AddressSyntaxError{Reason: internet.ReasonLeadingZero, Index: 3}, "internet: address: LEADING_ZERO at byte 3"},
		{&internet.NetworkSyntaxError{Reason: internet.ReasonPrefixLength, Index: 7}, "internet: network: PREFIX_LENGTH at byte 7"},
		{&internet.EUISyntaxError{Reason: internet.ReasonSeparator, Index: 2}, "internet: EUI: SEPARATOR at byte 2"},
		{&internet.HostSyntaxError{Reason: internet.ReasonEmptyLabel, Index: 0}, "internet: host: EMPTY_LABEL at byte 0"},
		{&internet.PunycodeLimitError{Limit: internet.LimitTooLong, Bound: 256, Index: -1}, "internet: Punycode: TOO_LONG, more than 256 code points"},
		{&internet.IRISyntaxError{Reason: internet.ReasonIPFuture, Index: 3}, "internet: reference: IP_FUTURE at byte 3"},
		{&internet.MailboxSyntaxError{Reason: internet.ReasonSecondAt, Index: 4}, "internet: mailbox: SECOND_AT at byte 4"},
		{&internet.URITemplateSyntaxError{Reason: internet.ReasonUnclosedExpression, Index: 1}, "internet: URI Template: UNCLOSED_EXPRESSION at byte 1"},
		{&internet.HostPortSyntaxError{Reason: internet.ReasonPortRange, Index: 5}, "internet: host and port: PORT_RANGE at byte 5"},
		{&internet.ExpansionError{Reason: internet.ReasonPrefixOfComposite, Index: 3}, "internet: expansion: PREFIX_OF_COMPOSITE at byte 3"},
		{&internet.AddressConstraintError{Constraint: internet.ConstraintWithin}, "internet: address: WITHIN"},
		{&internet.NetworkConstraintError{Constraint: internet.ConstraintMinPrefix}, "internet: network: MIN_PREFIX"},
		{&internet.HostSyntaxError{Reason: internet.ReasonInternationalizedLabel, Index: -1}, "internet: host: INTERNATIONALIZED_LABEL"},
		{&internet.HostPortSyntaxError{Reason: internet.ReasonMissingPort, Index: 11}, "internet: host and port: MISSING_PORT at byte 11"},
		{&internet.IRISyntaxError{Reason: internet.ReasonMissingScheme, Index: 0}, "internet: reference: MISSING_SCHEME at byte 0"},
		{&internet.IRISyntaxError{Reason: internet.ReasonFragment, Index: 2}, "internet: reference: FRAGMENT at byte 2"},
		{&internet.IRIConstraintError{Constraint: internet.ConstraintSchemes}, "internet: reference: SCHEMES"},
		{&internet.MailboxConstraintError{Constraint: internet.ConstraintMaxLength, Bound: -1}, "internet: mailbox: MAX_LENGTH"},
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
		_, err := internet.StandardHostPort.Parse(text)
		if err == nil || err.Error() != want {
			t.Errorf("%q: %v, want %q", text, err, want)
		}
	}
	tp, _ := internet.StandardURITemplate.Parse("a{/lw:30}")
	_, err := tp.ExpandMap(map[string]internet.Value{"lw": internet.ListValue("a")})
	if err == nil || err.Error() != "internet: expansion: PREFIX_OF_COMPOSITE at byte 3" {
		t.Errorf("%v", err)
	}
}

// A refusal for a prefix on a list or a map is at the variable's name.
func TestAPrefixOfACompositeIsRefusedAtTheName(t *testing.T) {
	tp, _ := internet.StandardURITemplate.Parse("a{/x,lw:30}")
	vars := map[string]internet.Value{"x": internet.StringValue("1"), "lw": internet.ListValue("a")}
	_, err := tp.ExpandMap(vars)
	var e *internet.ExpansionError
	if !errors.As(err, &e) || e.Reason != internet.ReasonPrefixOfComposite || e.Index != 5 {
		t.Errorf("%#v", err)
	}
	// An index of a template with a character beyond ASCII counts bytes.
	tp, _ = internet.StandardURITemplate.Parse("é{lw:3}")
	_, err = tp.ExpandMap(vars)
	if !errors.As(err, &e) || e.Index != 3 {
		t.Errorf("%#v", err)
	}
}

// A host name that is too long for a host and port unwraps to the host name's refusal.
func TestHostTooLongUnwrapsToNameTooLong(t *testing.T) {
	_, err := internet.StandardHostPort.Parse(strings.Repeat("a.", 130) + "a:80")
	var hp *internet.HostPortSyntaxError
	var h *internet.HostSyntaxError
	if !errors.As(err, &hp) || hp.Reason != internet.ReasonHostTooLong || hp.Index != -1 {
		t.Fatalf("%#v", err)
	}
	if !errors.As(err, &h) || h.Reason != internet.ReasonNameTooLong || h.Index != -1 {
		t.Fatalf("%#v", err)
	}
	// The other reasons hold no host's refusal.
	_, err = internet.StandardHostPort.Parse("a:99999")
	if errors.Unwrap(err) != nil {
		t.Errorf("%#v unwraps", err)
	}
	_, err = internet.StandardHostPort.Parse("a_b:80")
	if errors.Unwrap(err) == nil {
		t.Errorf("%#v does not unwrap", err)
	}
}

// A text of Punycode that is too long to write is refused before it is read, at no place.
func TestEncodePunycodeTooLongHasNoIndex(t *testing.T) {
	// Past 256 code points, by each way the text is long: under 1,024 octets, where the points are
	// counted, and over it, where they are not, as of 1 octet, 2 and 4 each.
	for _, text := range []string{strings.Repeat("a", 257), strings.Repeat("\u00e9", 300), strings.Repeat("\U0001f600", 257),
		strings.Repeat("a", 1025), strings.Repeat("\u00e9", 600), strings.Repeat("\U0001f600", 300), strings.Repeat("\u4e2d", 2000)} {
		_, err := internet.EncodePunycode(text)
		var p *internet.PunycodeLimitError
		if !errors.As(err, &p) || p.Limit != internet.LimitTooLong || p.Index != -1 {
			t.Errorf("%d octets: %#v", len(text), err)
		}
	}
	// An octet that is no character is found first, at its place, in a text that is as long.
	for _, text := range []string{strings.Repeat("a", 3) + "\xff" + strings.Repeat("a", 2000), strings.Repeat("a", 2000) + "\xff"} {
		_, err := internet.EncodePunycode(text)
		var p *internet.PunycodeSyntaxError
		if !errors.As(err, &p) || p.Reason != internet.ReasonNotUnicode || p.Index != strings.IndexByte(text, 0xff) {
			t.Errorf("%#v", err)
		}
	}
}

// The options of a parser are a copy: a list that Options answers is the caller's.
func TestOptionsAreCopies(t *testing.T) {
	p, err := internet.NewIRIFormat(internet.IRIOptions{Schemes: []string{"https", "http"}})
	if err != nil {
		t.Fatal(err)
	}
	o, _ := p.Schemes()
	o[0] = "ftp"
	if got, _ := p.Schemes(); !reflect.DeepEqual(got, []string{"http", "https"}) {
		t.Errorf("%q", got)
	}
	a, err := internet.NewIPv4AddressFormat(internet.IPv4AddressOptions{Within: []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")}})
	if err != nil {
		t.Fatal(err)
	}
	ao, _ := a.Within()
	ao[0] = netip.MustParsePrefix("11.0.0.0/8")
	if got, _ := a.Within(); got[0] != netip.MustParsePrefix("10.0.0.0/8") {
		t.Errorf("%v", got)
	}
}

// The options of a parser are a set, in order: by address, and for one address by its length.
func TestOptionsAreInOrderByAddressThenLength(t *testing.T) {
	short, long, other := netip.MustParsePrefix("10.0.0.0/8"), netip.MustParsePrefix("10.0.0.0/16"), netip.MustParsePrefix("9.0.0.0/8")
	p, err := internet.NewIPv4AddressFormat(internet.IPv4AddressOptions{Within: []netip.Prefix{long, short, other, short}})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := first(p.Within()), []netip.Prefix{other, short, long}; !reflect.DeepEqual(got, want) {
		t.Errorf("%v, want %v", got, want)
	}
}

// An address in brackets that is no IPv6 address, as an IPvFuture is not without a hexadecimal
// digit after its "v", is no host; and in a reference it is refused as an IPvFuture.
func TestAnIPvFutureNeedsADigit(t *testing.T) {
	for _, text := range []string{"[v.ab]", "[v.]"} {
		if _, err := internet.StandardHost.Parse(text); err == nil {
			t.Errorf("host %q is read", text)
		}
		if _, err := internet.StandardHostPort.Parse(text + ":80"); err == nil {
			t.Errorf("host and port %q is read", text)
		}
	}
	_, err := internet.StandardURI.Parse("//[v.ab]")
	var e *internet.IRISyntaxError
	if !errors.As(err, &e) || e.Reason != internet.ReasonIPFuture || e.Index != 3 {
		t.Errorf("%#v", err)
	}
	if _, err := internet.StandardURI.Parse("//[v1.ab]"); err != nil {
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
		_, err := internet.StandardHostName.Parse(c.text)
		var e *internet.HostSyntaxError
		if !errors.As(err, &e) || e.Reason != internet.ReasonCharacterNotPermitted || e.Index != c.index {
			t.Errorf("%+q: %#v, want CHARACTER_NOT_PERMITTED at %d", c.text, err, c.index)
		}
	}
	for _, text := range []string{"٠١", "۰۱"} {
		if _, err := internet.StandardHostName.Parse("a" + text); err != nil {
			// A digit label may not end a name, but its characters are permitted.
			var e *internet.HostSyntaxError
			if errors.As(err, &e) && e.Reason == internet.ReasonCharacterNotPermitted {
				t.Errorf("%+q: %v", text, err)
			}
		}
	}
}

// In a domain that is a dot-atom, an "@" after a dot is a second "@", as it is after an atom; in a
// local part an empty atom is refused where it is.
func TestADotThenAtInADotAtomDomain(t *testing.T) {
	p, err := internet.NewMailboxFormat(internet.MailboxOptions{AllowDotAtomDomain: true})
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
		if _, err := internet.StandardIPv6Address.Parse(text); err == nil || err.Error() != want {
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
	longTemplate := []byte(strings.Repeat("a", internet.DefaultTemplateMaxLength+1))
	var tp internet.URITemplate
	var te *internet.URITemplateConstraintError
	if err := tp.UnmarshalText(longTemplate); !errors.As(err, &te) || te.Constraint != internet.ConstraintMaxLength {
		t.Errorf("%v", err)
	}
	// Refusing is the same answer with or without the check; the check is that the text is not
	// copied first, so each refusal is the one allocation of the error.
	for name, f := range map[string]func(){
		"IRI":         func() { _ = r.UnmarshalText(long) },
		"URITemplate": func() { _ = tp.UnmarshalText(longTemplate) },
	} {
		if allocs := testing.AllocsPerRun(10, f); allocs > 1 {
			t.Errorf("%s: %v allocations, for the error alone", name, allocs)
		}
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
		_, e1 := internet.StandardIPv4Address.Parse(text)
		_, e2 := internet.StandardHostName.Parse(text)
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
	// The members of a kind are the ones the package declares, read from its source.
	declared := declaredReasons(t)
	if len(declared) < 60 {
		t.Fatalf("%d reasons declared", len(declared))
	}
	listed := map[string]bool{}
	for _, r := range allReasons() {
		listed[string(r)] = true
	}
	for v, name := range declared {
		if !listed[v] {
			t.Errorf("%s (%s) is declared and listed by no test of the kinds", name, v)
		}
	}
	for v := range listed {
		if _, ok := declared[v]; !ok {
			t.Errorf("%s is listed and not declared", v)
		}
	}
	if len(declared) != len(allReasons()) {
		t.Errorf("%d reasons declared, %d listed", len(declared), len(allReasons()))
	}
}

// declaredReasons is each constant of the type Reason that a file of the package declares, by its
// value, with its name; two that share a value are a fault.
func declaredReasons(t *testing.T) map[string]string {
	t.Helper()
	out := map[string]string{}
	fset := token.NewFileSet()
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.CONST {
				continue
			}
			for _, spec := range gen.Specs {
				vs := spec.(*ast.ValueSpec)
				if id, ok := vs.Type.(*ast.Ident); !ok || id.Name != "Reason" {
					continue
				}
				for i, n := range vs.Names {
					value, err := strconv.Unquote(vs.Values[i].(*ast.BasicLit).Value)
					if err != nil {
						t.Fatal(err)
					}
					if prev, dup := out[value]; dup {
						t.Errorf("%s and %s are both %q", prev, n.Name, value)
					}
					out[value] = n.Name
				}
			}
		}
	}
	return out
}

func allReasons() []internet.Reason {
	return []internet.Reason{
		internet.ReasonAddress, internet.ReasonAfterIPLiteral, internet.ReasonBidiRule, internet.ReasonCharacter,
		internet.ReasonCharacterNotPermitted, internet.ReasonCodePoint, internet.ReasonColonInFirstSegment,
		internet.ReasonDigit, internet.ReasonDomain, internet.ReasonDomainTooLong, internet.ReasonEmpty,
		internet.ReasonEmptyAtom, internet.ReasonEmptyDomain, internet.ReasonEmptyLabel, internet.ReasonEmptyLocalPart,
		internet.ReasonFragment, internet.ReasonGroupCount, internet.ReasonGroupTooLong, internet.ReasonHost,
		internet.ReasonHostTooLong, internet.ReasonInternationalizedLabel, internet.ReasonIPFuture, internet.ReasonIPv6Address, internet.ReasonLabelCharacter, internet.ReasonLabelHyphen,
		internet.ReasonLabelTooLong, internet.ReasonLastLabelDigit, internet.ReasonLeadingCombiningMark,
		internet.ReasonLeadingZero, internet.ReasonLength, internet.ReasonLiteral, internet.ReasonLocalPartTooLong,
		internet.ReasonMissingAt, internet.ReasonMissingPort, internet.ReasonMissingScheme, internet.ReasonModifier, internet.ReasonNameTooLong, internet.ReasonNonASCII,
		internet.ReasonNotAnALabel, internet.ReasonNotBasic, internet.ReasonNotIPv4, internet.ReasonNotIPv6,
		internet.ReasonNotNFC, internet.ReasonNotUCSChar, internet.ReasonNotUnicode, internet.ReasonOctetAbove255,
		internet.ReasonOctetCount, internet.ReasonOverflow, internet.ReasonPercentEncoded, internet.ReasonPercentEncoding,
		internet.ReasonPort, internet.ReasonPortRange, internet.ReasonPrefixAboveWidth, internet.ReasonPrefixLength,
		internet.ReasonPrefixOfComposite, internet.ReasonPrivateUse, internet.ReasonReservedHyphens,
		internet.ReasonReservedOperator, internet.ReasonSecondAt, internet.ReasonSecondCompression, internet.ReasonSeparator,
		internet.ReasonSlash, internet.ReasonTrailingDot, internet.ReasonTruncated,
		internet.ReasonUnbracketedIPv6, internet.ReasonUnclosedExpression, internet.ReasonUnclosedIPLiteral,
		internet.ReasonUnexpectedCharacter, internet.ReasonUnexpectedEnd, internet.ReasonVariableName,
		internet.ReasonZoneIdentifier,
	}
}

// Geresh and gershayim follow a Hebrew letter (RFC 5892 appendix A.5 and A.6), and are refused
// anywhere else.
func TestGereshAndGershayimFollowAHebrewLetter(t *testing.T) {
	for _, text := range []string{"\u05d0\u05f3", "\u05d0\u05f4", "\u05d0\u05f3\u05d0", "\u05d0\u05f3\u05f3"} {
		if _, err := internet.StandardHostName.Parse(text); err != nil {
			t.Errorf("%+q: %v", text, err)
		}
	}
	for text, at := range map[string]int{"\u05f3\u05d0": 0, "a\u05f3": 1} {
		_, err := internet.StandardHostName.Parse(text)
		var e *internet.HostSyntaxError
		if !errors.As(err, &e) || e.Reason != internet.ReasonCharacterNotPermitted || e.Index != at {
			t.Errorf("%+q: %#v", text, err)
		}
	}
}

// bitsEqual reports whether the first n bits of two addresses of one family are the same.
func bitsEqual(a, b []byte, n int) bool {
	for i := 0; i < n; i++ {
		if (a[i>>3]^b[i>>3])&(0x80>>(i&7)) != 0 {
			return false
		}
	}
	return true
}

func edgeAddresses() []netip.Addr {
	var out []netip.Addr
	for _, s := range []string{"0.0.0.0", "255.255.255.255", "10.1.2.3", "10.128.0.0", "10.127.255.255", "128.0.0.0", "127.255.255.255",
		"::", "ffff:ffff:ffff:ffff:ffff:ffff:ffff:ffff", "2001:db8::1", "8000::", "7fff:ffff:ffff:ffff:ffff:ffff:ffff:ffff",
		"::ffff:10.1.2.3", "::1", "2001:db8:0:1::", "2001:db8:0:0:8000::"} {
		out = append(out, netip.MustParseAddr(s))
	}
	return out
}

// A network contains another of its family that is as long or longer and that begins inside it,
// host bits meaning nothing, at every length, and none of the other family.
func TestNetworkContains(t *testing.T) {
	addrs := edgeAddresses()
	checked := 0
	for _, a := range addrs {
		for la := 0; la <= a.BitLen(); la++ {
			outer := netip.PrefixFrom(a, la)
			for _, b := range addrs {
				for lb := 0; lb <= b.BitLen(); lb++ {
					inner := netip.PrefixFrom(b, lb)
					ab, bb := a.AsSlice(), b.AsSlice()
					want := a.BitLen() == b.BitLen() && lb >= la && bitsEqual(ab, bb, la)
					if got := internet.NetworkContains(outer, inner); got != want {
						t.Fatalf("NetworkContains(%v, %v) = %v", outer, inner, got)
					}
					checked++
				}
			}
		}
	}
	if checked < 100000 {
		t.Errorf("%d pairs", checked)
	}
	if internet.NetworkContains(netip.Prefix{}, netip.MustParsePrefix("0.0.0.0/0")) ||
		internet.NetworkContains(netip.MustParsePrefix("0.0.0.0/0"), netip.Prefix{}) {
		t.Error("the zero Prefix contains or is contained")
	}
	if internet.NetworkContains(netip.MustParsePrefix("0.0.0.0/0"), netip.MustParsePrefix("::/0")) ||
		internet.NetworkContains(netip.MustParsePrefix("::/0"), netip.MustParsePrefix("1.2.3.4/32")) {
		t.Error("a network contains one of the other family")
	}
	if !internet.NetworkContains(netip.MustParsePrefix("::ffff:0:0/96"), netip.MustParsePrefix("::ffff:1.2.3.4/128")) {
		t.Error("an IPv4-mapped network is of IPv6")
	}
}

// The halves of a network are the two of one more bit of prefix, the lower first, with no host bit,
// and a network of the family's width has none.
func TestNetworkHalves(t *testing.T) {
	for _, a := range edgeAddresses() {
		for l := 0; l <= a.BitLen(); l++ {
			p := netip.PrefixFrom(a, l)
			lo, hi, ok := internet.NetworkHalves(p)
			if l == a.BitLen() {
				if ok || lo.IsValid() || hi.IsValid() {
					t.Fatalf("%v has halves %v and %v", p, lo, hi)
				}
				continue
			}
			base := a.AsSlice()
			want := make([]byte, len(base))
			for i := 0; i < l; i++ {
				want[i>>3] |= base[i>>3] & (0x80 >> (i & 7))
			}
			upper := append([]byte(nil), want...)
			upper[l>>3] |= 0x80 >> (l & 7)
			wl, _ := netip.AddrFromSlice(want)
			wu, _ := netip.AddrFromSlice(upper)
			if !ok || lo != netip.PrefixFrom(wl, l+1) || hi != netip.PrefixFrom(wu, l+1) {
				t.Fatalf("NetworkHalves(%v) = %v, %v, %v", p, lo, hi, ok)
			}
			if !internet.NetworkContains(p, lo) || !internet.NetworkContains(p, hi) || internet.NetworkContains(lo, hi) {
				t.Fatalf("the halves of %v", p)
			}
		}
	}
	if _, _, ok := internet.NetworkHalves(netip.Prefix{}); ok {
		t.Error("the zero Prefix has halves")
	}
}

// An octet that is part of no character is a character of its own to NFC, whatever lead octet of
// UTF-8 it is: the mark after it is judged for itself, so a label of one is not in NFC.
func TestAnOctetOfNoCharacterBeforeAMarkIsNotNFC(t *testing.T) {
	for lead := 0x80; lead <= 0xff; lead++ {
		text := "de" + string([]byte{byte(lead)}) + "̀"
		_, err := internet.StandardHostName.Parse(text)
		var e *internet.HostSyntaxError
		if !errors.As(err, &e) || e.Reason != internet.ReasonNotNFC || e.Index != 0 {
			t.Errorf("%q: %#v, want NOT_NFC at 0", text, err)
		}
	}
	// The octets as the contract's case states them.
	_, err := internet.StandardHostName.Parse("de\xf0\xcd\x80")
	var e *internet.HostSyntaxError
	if !errors.As(err, &e) || e.Reason != internet.ReasonNotNFC {
		t.Errorf("%#v", err)
	}
}

func first[A, B any](a A, _ B) A { return a }
