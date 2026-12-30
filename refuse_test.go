package internet_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	internet "ltr8.io/internet"
)

// The four options that narrow a read, RefuseIDN, RefuseNoPort, RefuseRelative and RefuseFragment,
// refuse as syntax, each at its edges and in its place in the format's order: what the hub's
// conformance/cases/README.md says of each, and what its cases of options-edges,
// host-port-options.edges and reference-options.*.edges state, held here by the port's own errors.

// refusalOf is a refusal as these tests compare it: its type, reason or constraint, and index.
func refusalOf(err error) string {
	switch e := err.(type) {
	case nil:
		return "ok"
	case *internet.HostSyntaxError:
		return fmt.Sprintf("host %s %d", e.Reason, e.Index)
	case *internet.HostPortSyntaxError:
		s := fmt.Sprintf("host-port %s %d", e.Reason, e.Index)
		if c := errors.Unwrap(e); c != nil {
			s += " (" + refusalOf(c) + ")"
		}
		return s
	case *internet.HostPortConstraintError:
		return fmt.Sprintf("host-port %s", e.Constraint)
	case *internet.IRISyntaxError:
		return fmt.Sprintf("reference %s %d", e.Reason, e.Index)
	case *internet.IRIConstraintError:
		return fmt.Sprintf("reference %s", e.Constraint)
	}
	return fmt.Sprintf("%T %v", err, err)
}

func TestRefuseIDNAtItsEdges(t *testing.T) {
	f := must(internet.NewHostNameFormat(internet.HostNameOptions{RefuseIDN: true}))
	for _, c := range []struct{ text, want, without string }{
		{"xn--a.example", "host INTERNATIONALIZED_LABEL 0", "host CHARACTER_NOT_PERMITTED 0"},
		{"XN--bcher-kva.example", "host INTERNATIONALIZED_LABEL 0", "ok"},
		{"xN--bcher-kva.example", "host INTERNATIONALIZED_LABEL 0", "ok"},
		{"B\u00dcCHER.example", "host INTERNATIONALIZED_LABEL 0", "host CHARACTER_NOT_PERMITTED 1"},
		{"example.b\u00fccher", "host INTERNATIONALIZED_LABEL 8", "ok"},
		{"a_b.b\u00fccher", "host LABEL_CHARACTER 1", "host LABEL_CHARACTER 1"},
		{"b\u00fccher.a_b", "host INTERNATIONALIZED_LABEL 0", "host LABEL_CHARACTER 9"},
		{strings.Repeat("a", 58) + "\u00e9.example", "host INTERNATIONALIZED_LABEL 0", "host LABEL_TOO_LONG 0"},
		{strings.Repeat("\u00e9", 60) + ".example", "host LABEL_TOO_LONG 0", "host LABEL_TOO_LONG 0"},
		{"xn--" + strings.Repeat("a", 60) + ".example", "host LABEL_TOO_LONG 0", "host LABEL_TOO_LONG 0"},
		{"ab--c.example", "host RESERVED_HYPHENS 2", "host RESERVED_HYPHENS 2"},
		{"AB--C.example", "host RESERVED_HYPHENS 2", "host RESERVED_HYPHENS 2"},
		{"b\u00fccher.example.", "host TRAILING_DOT 15", "host TRAILING_DOT 15"},
		{"b\u00fccher%41", "host PERCENT_ENCODED 7", "host PERCENT_ENCODED 7"},
		{"b\u00fccher..a", "host INTERNATIONALIZED_LABEL 0", "host EMPTY_LABEL 8"},
		{"a..b\u00fccher", "host EMPTY_LABEL 2", "host EMPTY_LABEL 2"},
		{"a_b..c", "host LABEL_CHARACTER 1", "host LABEL_CHARACTER 1"},
		{"a.\xed\xa0\x80", "host INTERNATIONALIZED_LABEL 2", "host CHARACTER_NOT_PERMITTED 2"},
		{"\xff.example", "host INTERNATIONALIZED_LABEL 0", "host CHARACTER_NOT_PERMITTED 0"},
		{"a.\u0645\u0644.1", "host INTERNATIONALIZED_LABEL 2", "host LAST_LABEL_DIGIT 7"},
		{"www.example.com", "ok", "ok"},
	} {
		_, got := f.Parse(c.text)
		_, gotBytes := f.ParseBytes([]byte(c.text), 0, len(c.text))
		_, without := internet.StandardHostName.Parse(c.text)
		if refusalOf(got) != c.want || refusalOf(gotBytes) != c.want || refusalOf(without) != c.without {
			t.Errorf("%q: %s, %s of octets, and %s without it; want %s, and %s", c.text, refusalOf(got),
				refusalOf(gotBytes), refusalOf(without), c.want, c.without)
		}
	}
	// A host never refuses an internationalized label.
	if _, err := internet.StandardHost.Parse("xn--bcher-kva.example"); err != nil {
		t.Error(err)
	}
	// False is the option unset.
	unset := must(internet.NewHostNameFormat(internet.HostNameOptions{RefuseIDN: false}))
	if _, err := unset.Parse("b\u00fccher.example"); err != nil {
		t.Error(err)
	}
}

func TestRefuseNoPortAtItsEdges(t *testing.T) {
	f := must(internet.NewHostPortFormat(internet.HostPortOptions{RefuseNoPort: true}))
	bound := must(internet.NewHostPortFormat(internet.HostPortOptions{RefuseNoPort: true, MinPort: new(1024)}))
	idn := must(internet.NewHostPortFormat(internet.HostPortOptions{RefuseIDN: true}))
	both := must(internet.NewHostPortFormat(internet.HostPortOptions{RefuseIDN: true, RefuseNoPort: true}))
	for _, c := range []struct {
		f          *internet.HostPortFormat
		text, want string
	}{
		{f, "example.com", "host-port MISSING_PORT 11"},
		{f, "example.com:", "host-port MISSING_PORT 12"},
		{f, "example.com:x", "host-port PORT 12"},
		{f, "example.com:99999", "host-port PORT_RANGE 12"},
		{f, "[::1]", "host-port MISSING_PORT 5"},
		{f, "[::1]:", "host-port MISSING_PORT 6"},
		{f, "1.2.3.4", "host-port MISSING_PORT 7"},
		{f, "a..b", "host-port HOST 2 (host EMPTY_LABEL 2)"},
		{f, "a::b", "host-port UNBRACKETED_IPV6 2"},
		{f, "[::1", "host-port UNCLOSED_IP_LITERAL 0"},
		{f, "", "host-port HOST 0 (host EMPTY 0)"},
		{f, "b\u00fccher.example", "host-port MISSING_PORT 15"},
		{f, "example.com:80", "ok"},
		{bound, "example.com", "host-port MISSING_PORT 11"},
		{bound, "example.com:80", "host-port MIN_PORT"},
		{idn, "b\u00fccher.example:80", "host-port HOST 0 (host INTERNATIONALIZED_LABEL 0)"},
		{idn, "a.XN--bcher-kva:x", "host-port HOST 2 (host INTERNATIONALIZED_LABEL 2)"},
		{idn, "[::1]:80", "ok"},
		{idn, "b\u00fccher.example:80:1", "host-port UNBRACKETED_IPV6 18"},
		{both, "b\u00fccher.example", "host-port HOST 0 (host INTERNATIONALIZED_LABEL 0)"},
		{both, "example.com", "host-port MISSING_PORT 11"},
	} {
		_, got := c.f.Parse(c.text)
		_, gotBytes := c.f.ParseBytes([]byte(c.text), 0, len(c.text))
		if refusalOf(got) != c.want || refusalOf(gotBytes) != c.want {
			t.Errorf("%q: %s, %s of octets; want %s", c.text, refusalOf(got), refusalOf(gotBytes), c.want)
		}
	}
	// The cause of HOST under RefuseIDN counts from the text's start, as the host's own refusal
	// does.
	_, err := idn.ParseRange("xxb\u00fccher.example:80", 2, 20)
	if refusalOf(err) != "host-port HOST 2 (host INTERNATIONALIZED_LABEL 2)" {
		t.Errorf("a range: %s", refusalOf(err))
	}
	var h *internet.HostSyntaxError
	if !errors.As(err, &h) || h.Reason != internet.ReasonInternationalizedLabel {
		t.Errorf("HOST does not unwrap to the host's refusal: %v", err)
	}
}

func TestRefuseRelativeAndRefuseFragmentAtTheirEdges(t *testing.T) {
	uri := internet.GrammarURI
	rel := must(internet.NewIRIFormat(internet.IRIOptions{RefuseRelative: true}))
	relURI := must(internet.NewIRIFormat(internet.IRIOptions{Grammar: uri, RefuseRelative: true}))
	frag := must(internet.NewIRIFormat(internet.IRIOptions{RefuseFragment: true}))
	fragURI := must(internet.NewIRIFormat(internet.IRIOptions{Grammar: uri, RefuseFragment: true}))
	both := must(internet.NewIRIFormat(internet.IRIOptions{RefuseRelative: true, RefuseFragment: true}))
	fragSchemes := must(internet.NewIRIFormat(internet.IRIOptions{RefuseFragment: true, Schemes: []string{"http"}}))
	relShort := must(internet.NewIRIFormat(internet.IRIOptions{RefuseRelative: true, MaxLength: new(int64(2))}))
	for _, c := range []struct {
		f          *internet.IRIFormat
		text, want string
	}{
		{rel, "", "reference MISSING_SCHEME 0"},
		{rel, "a", "reference MISSING_SCHEME 0"},
		{rel, "//example.com/", "reference MISSING_SCHEME 0"},
		{rel, "ht tp://x", "reference MISSING_SCHEME 0"},
		{rel, "1a:b", "reference MISSING_SCHEME 0"},
		{rel, "a b:c", "reference MISSING_SCHEME 0"},
		{rel, "?a:b", "reference MISSING_SCHEME 0"},
		{rel, "#f", "reference MISSING_SCHEME 0"},
		{rel, "s:a b", "reference CHARACTER 3"},
		{rel, "\u00e9", "reference MISSING_SCHEME 0"},
		{relURI, "a/\u00e9", "reference NON_ASCII 2"},
		{relURI, "http://h/", "ok"},
		{relShort, "abc", "reference MAX_LENGTH"},
		{both, "#f", "reference MISSING_SCHEME 0"},
		{frag, "#f", "reference FRAGMENT 0"},
		{frag, "s:#", "reference FRAGMENT 2"},
		{frag, "s:a#f#g", "reference FRAGMENT 3"},
		{frag, "s:a b#f", "reference CHARACTER 3"},
		{frag, "s:?a b#f", "reference CHARACTER 4"},
		{frag, "s:a#a b", "reference FRAGMENT 3"},
		{frag, "s:a?#", "reference FRAGMENT 4"},
		{frag, "s:#\u00e9", "reference FRAGMENT 2"},
		{fragURI, "s:#\u00e9", "reference NON_ASCII 3"},
		{fragURI, "s:#f", "reference FRAGMENT 2"},
		{frag, "s:a#\xbf", "reference FRAGMENT 3"},
		{frag, "s:a\xbf#", "reference NOT_UCSCHAR 3"},
		{fragSchemes, "#f", "reference FRAGMENT 0"},
		{fragSchemes, "ftp:a", "reference SCHEMES"},
		{frag, "s:a", "ok"},
	} {
		_, got := c.f.Parse(c.text)
		_, gotBytes := c.f.ParseBytes([]byte(c.text), 0, len(c.text))
		_, werr := c.f.AppendString(nil, c.text)
		if refusalOf(got) != c.want || refusalOf(gotBytes) != c.want || refusalOf(werr) != c.want {
			t.Errorf("%q: %s, %s of octets, and written %s; want %s", c.text, refusalOf(got), refusalOf(gotBytes),
				refusalOf(werr), c.want)
		}
	}
	// A range's index counts from the text's start.
	if _, err := rel.ParseRange("xx/a", 2, 4); refusalOf(err) != "reference MISSING_SCHEME 2" {
		t.Errorf("a range: %s", refusalOf(err))
	}
	if _, err := frag.ParseRange("xxs:#", 2, 5); refusalOf(err) != "reference FRAGMENT 4" {
		t.Errorf("a range: %s", refusalOf(err))
	}
}

// A write refuses a value as the read of its text would, in the read's order: a host name's write
// is its U-labels, so a name read from any spelling is refused under RefuseIDN; a host and port's
// RefuseIDN comes before RefuseNoPort, and both before the bounds. Each refusal is the read's of
// the text the write would make, at the index into that text: the start of the first
// internationalized label in the U-labels, and the text's length for MISSING_PORT.
func TestTheWritesOfTheRefusingOptions(t *testing.T) {
	name := must(internet.NewHostNameFormat(internet.HostNameOptions{RefuseIDN: true}))
	for _, c := range []struct {
		text string
		want string
	}{
		{"xn--bcher-kva.example", "host INTERNATIONALIZED_LABEL 0"},
		{"B\u00fccher.example", "host INTERNATIONALIZED_LABEL 0"},
		{"a.b\u00fccher", "host INTERNATIONALIZED_LABEL 2"},
		{"ab.xn--bcher-kva.xn--caf-dma", "host INTERNATIONALIZED_LABEL 3"},
		{"a-b.c.caf\u00e9.xn--bcher-kva", "host INTERNATIONALIZED_LABEL 6"},
	} {
		v := read(internet.StandardHostName.Parse(c.text))
		out, err := name.Append([]byte("x"), v)
		if refusalOf(err) != c.want || string(out) != "x" || name.Writable(v) {
			t.Errorf("%q: %s, %q; want %s", c.text, refusalOf(err), out, c.want)
		}
	}
	if out, err := name.Append(nil, read(internet.StandardHostName.Parse("Example.COM"))); err != nil ||
		string(out) != "example.com" {
		t.Errorf("an ASCII name: %q, %v", out, err)
	}
	if _, err := name.AppendString(nil, "a.xn--bcher-kva"); refusalOf(err) != "host INTERNATIONALIZED_LABEL 2" {
		t.Errorf("AppendString: %s", refusalOf(err))
	}
	ports := must(internet.NewHostPortFormat(internet.HostPortOptions{RefuseIDN: true, RefuseNoPort: true,
		MinPort: new(1024)}))
	idnNoPort := read(internet.StandardHostPort.Parse("b\u00fccher.example"))
	idnLow := read(internet.StandardHostPort.Parse("xn--bcher-kva.example:80"))
	plainNoPort := read(internet.StandardHostPort.Parse("example.com"))
	plainLow := read(internet.StandardHostPort.Parse("example.com:80"))
	laterNoPort := read(internet.StandardHostPort.Parse("a.xn--bcher-kva"))
	v6NoPort := read(internet.StandardHostPort.Parse("[2001:db8::1]"))
	for _, c := range []struct {
		v    internet.HostPort
		want string
	}{
		{idnNoPort, "host-port HOST 0 (host INTERNATIONALIZED_LABEL 0)"},
		{idnLow, "host-port HOST 0 (host INTERNATIONALIZED_LABEL 0)"},
		{laterNoPort, "host-port HOST 2 (host INTERNATIONALIZED_LABEL 2)"},
		{plainNoPort, "host-port MISSING_PORT 11"},
		{v6NoPort, "host-port MISSING_PORT 13"},
		{plainLow, "host-port MIN_PORT"},
		{internet.HostPort{}, "host-port HOST 0 (host EMPTY 0)"},
	} {
		out, err := ports.Append([]byte("x"), c.v)
		if refusalOf(err) != c.want || string(out) != "x" || ports.Writable(c.v) {
			t.Errorf("%v: %s, %q; want %s", c.v, refusalOf(err), out, c.want)
		}
	}
	// Under RefuseNoPort alone a name with an internationalized label is written as U-labels, and
	// MISSING_PORT is at their length, not the A-labels'.
	noPort := must(internet.NewHostPortFormat(internet.HostPortOptions{RefuseNoPort: true}))
	idn := read(internet.StandardHostPort.Parse("xn--bcher-kva.example"))
	if out, err := noPort.Append([]byte("x"), idn); refusalOf(err) != "host-port MISSING_PORT 15" || string(out) != "x" {
		t.Errorf("a name of U-labels with no port: %s, %q", refusalOf(err), out)
	}
	if _, err := ports.AppendIPv4Bits(nil, 0x7f000001, -1); refusalOf(err) != "host-port MISSING_PORT 9" {
		t.Errorf("AppendIPv4Bits of no port: %s", refusalOf(err))
	}
	if _, err := ports.AppendIPv4Bits(nil, 0xffffffff, -1); refusalOf(err) != "host-port MISSING_PORT 15" {
		t.Errorf("AppendIPv4Bits of no port: %s", refusalOf(err))
	}
	if _, err := ports.AppendIPv6Bits(nil, 0x20010db800000000, 1, -1); refusalOf(err) !=
		"host-port MISSING_PORT 13" {
		t.Errorf("AppendIPv6Bits of no port: %s", refusalOf(err))
	}
	if out, err := ports.AppendIPv6Bits(nil, 0, 1, 8080); err != nil || string(out) != "[::1]:8080" {
		t.Errorf("AppendIPv6Bits: %q, %v", out, err)
	}
	// A reference's write is of its text, and is refused as its read is, at the read's index.
	frag := must(internet.NewIRIFormat(internet.IRIOptions{RefuseFragment: true}))
	if _, err := frag.Append(nil, read(internet.StandardIRI.Parse("s:a#f"))); refusalOf(err) != "reference FRAGMENT 3" {
		t.Errorf("a reference's write: %s", refusalOf(err))
	}
}
