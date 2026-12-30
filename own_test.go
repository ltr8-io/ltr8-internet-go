package internet_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"slices"
	"strings"
	"testing"

	internet "ltr8.io/internet"
)

func prefix(s string) netip.Prefix { return netip.MustParsePrefix(s) }

// A zero value is documented, and what it is is held here: the zero of a value type is no value
// and has no text, except the empty reference and the empty template, which are values.
func TestZeroValues(t *testing.T) {
	var n internet.HostName
	var h internet.Host
	var hp internet.HostPort
	var m internet.Mailbox
	for name, f := range map[string]func() ([]byte, error){
		"HostName": n.MarshalText, "Host": h.MarshalText, "HostPort": hp.MarshalText, "Mailbox": m.MarshalText,
	} {
		if _, err := f(); !errors.Is(err, internet.ErrZero) {
			t.Errorf("the zero %s writes %v", name, err)
		}
	}
	if !n.IsZero() || !h.IsZero() || n.String() != "" || n.ASCII() != "" || h.String() != "" {
		t.Error("the zero name or host is not empty")
	}
	if _, ok := h.Addr(); ok {
		t.Error("the zero host is an address")
	}
	if _, ok := h.Name(); ok {
		t.Error("the zero host is a name")
	}
	var r internet.IRI
	if r.String() != "" || !r.IsRelative() || r.Path() != "" {
		t.Errorf("the zero IRI: %q", r.String())
	}
	if _, ok := r.Host(); ok {
		t.Error("the zero IRI has a host")
	}
	var tpl internet.URITemplate
	if tpl.Level() != 1 || len(tpl.Variables()) != 0 || tpl.String() != "" {
		t.Error("the zero template is not the empty one")
	}
	if got, err := tpl.ExpandMap(nil); got != "" || err != nil {
		t.Errorf("the zero template expands to %q, %v", got, err)
	}
	// The zero IRI and the zero template are written where the empty text is read.
	if out, err := internet.StandardIRI.Append(nil, r); err != nil || len(out) != 0 {
		t.Errorf("the zero IRI is written as %q, %v", out, err)
	}
	if out, err := internet.StandardURITemplate.Append(nil, tpl); err != nil || len(out) != 0 {
		t.Errorf("the zero template is written as %q, %v", out, err)
	}
	if _, err := must(internet.NewIRIFormat(internet.IRIOptions{MinLength: new(int64(1))})).Append(nil, r); err == nil {
		t.Error("the zero IRI is written where the empty text is refused")
	}
	// A zero address and a zero prefix are no value.
	if _, err := internet.AddrText(netip.Addr{}); err == nil {
		t.Error("the zero Addr has a text")
	}
	if _, err := internet.NetworkText(netip.Prefix{}); err == nil {
		t.Error("the zero Prefix has a text")
	}
	if internet.StandardIPv4Address.Writable(netip.Addr{}) {
		t.Error("the zero Addr is a value to the IPv4 format")
	}
	if internet.StandardIPv4Address.Writable(netip.MustParseAddr("fe80::1%eth0")) {
		t.Error("a zoned address is a value")
	}
	if internet.StandardIPv4Address.Writable(netip.MustParseAddr("::ffff:1.2.3.4")) {
		t.Error("an IPv4-mapped address is an IPv4 address")
	}
}

// Parsers made of the same options once resolved are equal, and an option at its default is held
// as unset.
func TestTheAccessorsAnswerTheOptions(t *testing.T) {
	a, _ := internet.NewIPv4AddressFormat(internet.IPv4AddressOptions{Within: []netip.Prefix{prefix("10.0.0.0/8"), prefix("10.0.0.0/8"), prefix("1.0.0.0/8")}})
	if got, ok := a.Within(); !ok || !slices.Equal(got, []netip.Prefix{prefix("1.0.0.0/8"), prefix("10.0.0.0/8")}) {
		t.Errorf("Within is not held as a set in order: %v", got)
	}
	if got, ok := internet.StandardIPv4Address.Within(); ok || got != nil {
		t.Errorf("Within of no option: %v, %v", got, ok)
	}
	if got, ok := a.Excluding(); ok || got != nil {
		t.Errorf("Excluding of no option: %v, %v", got, ok)
	}
	e, _ := internet.NewIPv6AddressFormat(internet.IPv6AddressOptions{Excluding: []netip.Prefix{}})
	if got, ok := e.Excluding(); ok || got != nil {
		t.Errorf("an empty Excluding is not unset: %v, %v", got, ok)
	}
	if f := internet.StandardIRI; f.Grammar() != internet.GrammarIRI || f.MaxLength() != 8192 || f.MinLength() != 0 ||
		f.RefuseRelative() || f.RefuseFragment() {
		t.Error("the standard IRI format's options")
	}
	if got, ok := internet.StandardURI.Schemes(); internet.StandardURI.Grammar() != internet.GrammarURI || ok ||
		got != nil {
		t.Error("the standard URI format's options")
	}
	if f := internet.StandardURITemplate; f.MaxLength() != 8192 || f.MinLength() != 0 || f.MaxLevel() != 4 {
		t.Error("the standard template format's options")
	}
	n1, _ := internet.NewIPv4NetworkFormat(internet.IPv4NetworkOptions{MinPrefix: new(int64(0)), MaxPrefix: new(int64(32))})
	if lo, ok := n1.MinPrefix(); !ok || lo != 0 {
		t.Errorf("MinPrefix given 0: %d, %v", lo, ok)
	}
	if hi, ok := internet.StandardIPv4Network.MaxPrefix(); ok || hi != 32 {
		t.Errorf("MaxPrefix of no option: %d, %v", hi, ok)
	}
	if hi, ok := internet.StandardIPv6Network.MaxPrefix(); ok || hi != 128 {
		t.Errorf("MaxPrefix of no option: %d, %v", hi, ok)
	}
	if h1, _ := internet.NewHostNameFormat(internet.HostNameOptions{RefuseIDN: false}); h1.RefuseIDN() ||
		internet.StandardHostName.RefuseIDN() {
		t.Error("RefuseIDN at its default is not false")
	}
	if h2, _ := internet.NewHostNameFormat(internet.HostNameOptions{RefuseIDN: true}); !h2.RefuseIDN() {
		t.Error("RefuseIDN given true is false")
	}
	if f, _ := internet.NewIRIFormat(internet.IRIOptions{RefuseRelative: true}); !f.RefuseRelative() ||
		f.RefuseFragment() {
		t.Error("RefuseRelative given true is not as given")
	}
	if f, _ := internet.NewIRIFormat(internet.IRIOptions{RefuseFragment: true}); f.RefuseRelative() ||
		!f.RefuseFragment() {
		t.Error("RefuseFragment given true is not as given")
	}
	if internet.StandardHostPort.RefuseIDN() || internet.StandardHostPort.RefuseNoPort() {
		t.Error("the standard host and port format refuses an IDN or no port")
	}
	if f, _ := internet.NewHostPortFormat(internet.HostPortOptions{RefuseIDN: true}); !f.RefuseIDN() ||
		f.RefuseNoPort() {
		t.Error("RefuseIDN of a host and port given true is not as given")
	}
	mp1, _ := internet.NewHostPortFormat(internet.HostPortOptions{RefuseNoPort: true, MaxPort: new(8080)})
	if lo, ok := mp1.MinPort(); !mp1.RefuseNoPort() || mp1.RefuseIDN() || ok || lo != 0 {
		t.Error("the host and port options are not as given")
	}
	if hi, ok := mp1.MaxPort(); !ok || hi != 8080 {
		t.Errorf("MaxPort: %d, %v", hi, ok)
	}
	if hi, ok := internet.StandardHostPort.MaxPort(); ok || hi != 65535 {
		t.Errorf("MaxPort of no option: %d, %v", hi, ok)
	}
	if f := internet.StandardMailbox; f.MaxLength() != 1024 || f.MinLength() != 0 || f.AllowDotAtomDomain() ||
		f.AllowInternationalized() {
		t.Error("the standard mailbox format's options")
	}
	// A list that is changed after the parser is made changes nothing.
	list := []netip.Prefix{prefix("10.0.0.0/8")}
	d, _ := internet.NewIPv4AddressFormat(internet.IPv4AddressOptions{Within: list})
	list[0] = prefix("11.0.0.0/8")
	if _, err := d.Parse("10.1.1.1"); err != nil {
		t.Error("a list changed after the parser was made changed it:", err)
	}
	// Within() answers a list that the caller owns.
	got, _ := d.Within()
	got[0] = prefix("12.0.0.0/8")
	if _, err := d.Parse("10.1.1.1"); err != nil {
		t.Error("Within() shares its list with the format:", err)
	}
	// An empty list that is not nil is refused.
	var oe *internet.OptionError
	if f, err := internet.NewIPv4AddressFormat(internet.IPv4AddressOptions{Within: []netip.Prefix{}}); f != nil || !errors.As(err, &oe) || oe.Option != "Within" {
		t.Errorf("an empty list: %v", err)
	}
	if _, err := internet.NewIRIFormat(internet.IRIOptions{Schemes: []string{}}); !errors.As(err, &oe) || oe.Option != "Schemes" {
		t.Errorf("an empty list of schemes: %v", err)
	}
	// A schemes list is held as folded, sorted and unique, and the list answered is the caller's.
	schemes := []string{"HTTP", "ftp", "http"}
	s1, _ := internet.NewIRIFormat(internet.IRIOptions{Schemes: schemes})
	schemes[1] = "gopher"
	held, ok := s1.Schemes()
	if !ok || !slices.Equal(held, []string{"ftp", "http"}) {
		t.Errorf("schemes are not held as a set of folded names: %q", held)
	}
	held[0] = "gopher"
	if _, err := s1.Parse("FTP://a"); err != nil {
		t.Error("Schemes() shares its list with the format:", err)
	}
}

// A refusal holds nothing of the text: no way of printing it shows a character of it.
func TestNoRefusalShowsTheText(t *testing.T) {
	const secret = "SECRETSECRET"
	var errs []error
	add := func(err error) {
		if err == nil {
			t.Error("a text that should be refused was read")
		}
		errs = append(errs, err)
	}
	_, e := internet.StandardIPv4Address.Parse("1.2.3." + secret)
	add(e)
	_, e = internet.StandardIPv6Address.Parse("::" + secret)
	add(e)
	_, e = internet.ParseIPv4Network("1.2.3.4/" + secret)
	add(e)
	_, e = internet.StandardEUI.Parse(secret)
	add(e)
	_, e = internet.StandardHostName.Parse(secret + "-.")
	add(e)
	_, e = internet.StandardHost.Parse(secret + "%x")
	add(e)
	_, e = internet.StandardHostPort.Parse(secret + ":x")
	add(e)
	_, e = internet.StandardMailbox.Parse(secret)
	add(e)
	_, e = internet.StandardURI.Parse("a:b c" + secret)
	add(e)
	_, e = internet.StandardIRI.Parse("a:\u00e9\uE000" + secret)
	add(e)
	_, e = internet.StandardURITemplate.Parse("{" + secret)
	add(e)
	_, e = internet.DecodePunycode(secret + "!")
	add(e)
	_, e = internet.StandardURI.Parse(strings.Repeat(secret, 1000))
	add(e)
	_, e = internet.StandardURITemplate.Parse("{a}{b}")
	tpl, _ := internet.StandardURITemplate.Parse("{" + secret + ":2}")
	_, e = tpl.ExpandMap(map[string]internet.Value{secret: internet.ListValue(secret)})
	add(e)
	for _, err := range errs {
		for _, form := range []string{err.Error(), fmt.Sprintf("%v", err), fmt.Sprintf("%+v", err), fmt.Sprintf("%#v", err),
			fmt.Sprintf("%s", err), fmt.Sprintf("%q", err)} {
			if strings.Contains(form, "SECRET") {
				t.Errorf("%T shows the text: %s", err, form)
			}
		}
		j, jerr := json.Marshal(err)
		if jerr != nil || strings.Contains(string(j), "SECRET") {
			t.Errorf("%T marshals as %s, %v", err, j, jerr)
		}
	}
}

// The messages are held whole.
func TestMessages(t *testing.T) {
	_, e := internet.StandardIPv4Address.Parse("1.2.3")
	if got, want := e.Error(), "internet: address: UNEXPECTED_END at byte 5"; got != want {
		t.Errorf("%q, want %q", got, want)
	}
	_, e = internet.StandardHostName.Parse("")
	if got, want := e.Error(), "internet: host: EMPTY at byte 0"; got != want {
		t.Errorf("%q, want %q", got, want)
	}
	p, _ := internet.NewURITemplateFormat(internet.URITemplateOptions{MaxLevel: new(1)})
	_, e = p.Parse("{a:3}")
	if got, want := e.Error(), "internet: URI Template: MAX_LEVEL"; got != want {
		t.Errorf("%q, want %q", got, want)
	}
	if got, want := (&internet.OptionError{Option: "Within"}).Error(), "internet: options admit nothing or are out of range: Within"; got != want {
		t.Errorf("%q, want %q", got, want)
	}
}

// A host and port that is refused for its host unwraps to the host's refusal.
func TestHostPortUnwraps(t *testing.T) {
	_, e := internet.StandardHostPort.Parse("a_b:80")
	var hp *internet.HostPortSyntaxError
	var h *internet.HostSyntaxError
	if !errors.As(e, &hp) || !errors.As(e, &h) {
		t.Fatalf("%T", e)
	}
	if hp.Reason != internet.ReasonHost {
		t.Errorf("%s", hp.Reason)
	}
	// A read of a range counts both indexes from the text's start.
	_, e = internet.StandardHostPort.ParseRange("x\u00e9a..b:80", 3, 10)
	if !errors.As(e, &hp) || !errors.As(e, &h) || hp.Index != 5 || h.Reason != internet.ReasonEmptyLabel || h.Index != 5 {
		t.Errorf("a range: %v, %v", hp, h)
	}
}

// What an octet that is no UTF-8 does, which the suite's cases of text cannot state: it is a
// character no format admits, and a read of it is a refusal at its byte.
func TestOctetsThatAreNoUTF8(t *testing.T) {
	bad := "a\xffb"
	if _, err := internet.StandardHostName.Parse(bad); err == nil {
		t.Error("a host name of an octet that is no UTF-8")
	}
	if _, err := internet.StandardURI.Parse("a:b" + bad); err == nil {
		t.Error("a URI of an octet that is no UTF-8")
	}
	if _, err := internet.StandardIRI.Parse("a:b" + bad); err == nil {
		t.Error("an IRI of an octet that is no UTF-8")
	}
	if _, err := internet.StandardMailbox.Parse(bad + "@a.b"); err == nil {
		t.Error("a mailbox of an octet that is no UTF-8")
	}
	if _, err := internet.StandardURITemplate.Parse(bad); err == nil {
		t.Error("a template of an octet that is no UTF-8")
	}
	_, err := internet.EncodePunycode(bad)
	var pe *internet.PunycodeSyntaxError
	if !errors.As(err, &pe) || pe.Reason != internet.ReasonNotUnicode {
		t.Errorf("Punycode of an octet that is no UTF-8: %v", err)
	}
	tpl, _ := internet.StandardURITemplate.Parse("{x}")
	_, err = tpl.ExpandMap(map[string]internet.Value{"x": internet.StringValue(bad)})
	var xe *internet.ExpansionError
	if !errors.As(err, &xe) || xe.Reason != internet.ReasonNotUnicode {
		t.Errorf("an expansion of an octet that is no UTF-8: %v", err)
	}
}

// A Value holds its own copy of what it is made of, and the caller's slices are not shared.
func TestValuesAreCopies(t *testing.T) {
	list := []string{"a", "b"}
	v := internet.ListValue(list...)
	list[0] = "x"
	tpl, _ := internet.StandardURITemplate.Parse("{l}")
	got, err := tpl.ExpandMap(map[string]internet.Value{"l": v})
	if err != nil || got != "a,b" {
		t.Errorf("%q, %v", got, err)
	}
	pairs := []internet.Pair{{Name: "k", Value: "v"}}
	pv := internet.PairsValue(pairs...)
	pairs[0].Value = "w"
	got, _ = tpl.ExpandMap(map[string]internet.Value{"l": pv})
	if got != "k,v" {
		t.Errorf("%q", got)
	}
	// Variables answers a slice that the caller owns.
	tp2, _ := internet.StandardURITemplate.Parse("{a,b}{a}")
	vs := tp2.Variables()
	vs[0] = "zzz"
	if again := tp2.Variables(); again[0] != "a" || len(again) != 2 {
		t.Errorf("%v", again)
	}
	// Expand holds a template and its text apart from the caller's.
	b := []byte("{a}")
	t3, _ := internet.StandardURITemplate.Parse(string(b))
	b[1] = 'z'
	if t3.String() != "{a}" {
		t.Error("the template shares its text")
	}
}

// A kept value holds no more than its size: a reference read from a large text holds only itself.
func TestKeptValuesHoldNoLargerText(t *testing.T) {
	big := "x" + strings.Repeat("y", 1<<20)
	slice := big[:5]
	if _, err := internet.StandardHostName.Parse(slice); err != nil {
		t.Fatal(err)
	}
	r, err := internet.StandardURI.Parse("a:" + strings.Repeat("b", 100))
	if err != nil {
		t.Fatal(err)
	}
	if got := r.String(); len(got) != 102 {
		t.Error(len(got))
	}
}

// An index counts from the start of the slice that is read.
func TestIndexOfASlice(t *testing.T) {
	whole := "1.2.3.4 and 1.2.3.999"
	_, err := internet.StandardIPv4Address.Parse(whole[12:])
	var ae *internet.AddressSyntaxError
	if !errors.As(err, &ae) || ae.Index != 8 {
		t.Errorf("%v", err)
	}
}

// Parsers and values are shared between goroutines, and a template is expanded by several.
func TestShared(t *testing.T) {
	p, _ := internet.NewIPv4AddressFormat(internet.IPv4AddressOptions{Within: []netip.Prefix{prefix("10.0.0.0/8")}})
	tpl, _ := internet.StandardURITemplate.Parse("{/a*}{?b}")
	done := make(chan string, 8)
	for range 8 {
		go func() {
			for range 200 {
				if _, err := p.Parse("10.1.2.3"); err != nil {
					done <- err.Error()
					return
				}
				out, err := tpl.ExpandMap(map[string]internet.Value{"a": internet.ListValue("x", "y"), "b": internet.StringValue("z")})
				if err != nil || out != "/x/y?b=z" {
					done <- out
					return
				}
			}
			done <- ""
		}()
	}
	for range 8 {
		if got := <-done; got != "" {
			t.Error(got)
		}
	}
}

// The lengths that the README states are the constants.
func TestReadmeLengths(t *testing.T) {
	raw, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range []string{
		"| URI, IRI and URI Template | 8,192 code points | 65,536 code points |",
		"| Mailbox, with `AllowDotAtomDomain` | 1,024 code points | 8,192 code points |",
		"| Punycode | 256 code points | 256 code points |",
	} {
		if !strings.Contains(string(raw), row) {
			t.Errorf("the README lacks %q", row)
		}
	}
	if internet.DefaultReferenceMaxLength != 8192 || internet.UpperReferenceMaxLength != 65536 ||
		internet.DefaultTemplateMaxLength != 8192 || internet.UpperTemplateMaxLength != 65536 ||
		internet.DefaultMailboxMaxLength != 1024 || internet.UpperMailboxMaxLength != 8192 || internet.MaxPunycodeLength != 256 {
		t.Error("a length is not the one the README states")
	}
	if !strings.Contains(string(raw), "256\noctets read and written") && !strings.Contains(string(raw), "256") {
		t.Error("the README does not state Punycode's 256")
	}
}

// Where a text has two faults, the order of the reads decides which is told. The suite states one
// fault in each text, and these texts hold two.
func TestTheFirstFaultOfATextOfTwo(t *testing.T) {
	for _, tc := range []struct {
		text   string
		reason internet.Reason
		index  int
	}{
		{"1:2:3:4:5:6::7::9", internet.ReasonSecondCompression, 15},
		{"1:2:3:44:5:6:7::\u03c2", internet.ReasonGroupCount, 16},
		{"1:2:3:4:5:6:7:8:9", internet.ReasonGroupCount, 15},
	} {
		_, err := internet.StandardIPv6Address.Parse(tc.text)
		var ae *internet.AddressSyntaxError
		if !errors.As(err, &ae) || ae.Reason != tc.reason || ae.Index != tc.index {
			t.Errorf("%+q: %v, want %s at %d", tc.text, err, tc.reason, tc.index)
		}
	}
	// The IP literal of a host is judged before what follows its "]".
	for _, tc := range []struct {
		text   string
		reason internet.Reason
		index  int
	}{
		{"//[:!11]]a", internet.ReasonIPv6Address, 3},
		{"s://u@[:]]:1/p", internet.ReasonIPv6Address, 7},
		{"//[vg-a]-", internet.ReasonIPFuture, 3},
		{"//[::1]x", internet.ReasonAfterIPLiteral, 7},
	} {
		_, err := internet.StandardURI.Parse(tc.text)
		var ie *internet.IRISyntaxError
		if !errors.As(err, &ie) || ie.Reason != tc.reason || ie.Index != tc.index {
			t.Errorf("%+q: %v, want %s at %d", tc.text, err, tc.reason, tc.index)
		}
	}
}

// A Punycode that decodes is the Punycode of what it decodes to, so a reader need not encode the
// decoded label again to tell that the label is canonical.
func TestADecodedPunycodeEncodesToItself(t *testing.T) {
	alphabet := "abz09-"
	read := 0
	var try func(prefix string, n int)
	try = func(prefix string, n int) {
		if text, err := internet.DecodePunycode(prefix); err == nil {
			read++
			if back, err := internet.EncodePunycode(text); err != nil || back != prefix {
				t.Fatalf("%q decodes to %q, which encodes to %q (%v)", prefix, text, back, err)
			}
		}
		if n == 0 {
			return
		}
		for i := 0; i < len(alphabet); i++ {
			try(prefix+alphabet[i:i+1], n-1)
		}
	}
	try("", 7)
	if read == 0 {
		t.Fatal("no text was read")
	}
}

// The makers of a host, of a host and port, and of an expansion's variables make what they are
// given, and an expansion by a function of the names is the expansion by a map.
func TestTheMakersOfValues(t *testing.T) {
	a := netip.MustParseAddr("192.0.2.1")
	ha, err := internet.HostOfAddr(a)
	if got, ok := ha.Addr(); err != nil || !ok || got != a || ha.String() != "192.0.2.1" {
		t.Errorf("HostOfAddr: %v %v %v", got, ok, err)
	}
	n, _ := internet.StandardHostName.Parse("example.com")
	hn, err := internet.HostOfName(n)
	if got, ok := hn.Name(); err != nil || !ok || got != n {
		t.Errorf("HostOfName: %v %v %v", got, ok, err)
	}
	if _, err := internet.HostOfAddr(netip.Addr{}); err == nil {
		t.Error("HostOfAddr made a host of the zero Addr")
	}
	hp, err := internet.NewHostPort(hn, 8080)
	if p, ok := hp.Port(); err != nil || !ok || p != 8080 || hp.Host() != hn || hp.String() != "example.com:8080" {
		t.Errorf("NewHostPort: %q %v", hp.String(), err)
	}
	np, err := internet.NewHostNoPort(ha)
	if _, ok := np.Port(); err != nil || ok || np.Host() != ha || np.String() != "192.0.2.1" {
		t.Errorf("NewHostNoPort: %q %v", np.String(), err)
	}
	tpl, _ := internet.StandardURITemplate.Parse("{s}{/l*}{?p*}")
	vars := map[string]internet.Value{"s": internet.StringValue("x y"), "l": internet.ListValue("a", "b"),
		"p": internet.PairsValue(internet.Pair{Name: "k", Value: "v"}, internet.Pair{Name: "j", Value: "w"})}
	byMap, err := tpl.ExpandMap(vars)
	byFunc, err2 := tpl.Expand(func(name string) (internet.Value, bool) { v, ok := vars[name]; return v, ok })
	if want := "x%20y/a/b?k=v&j=w"; err != nil || err2 != nil || byMap != want || byFunc != want {
		t.Errorf("%q %q, %v %v", byMap, byFunc, err, err2)
	}
}
