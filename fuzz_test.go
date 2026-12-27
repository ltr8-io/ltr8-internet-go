package internet_test

import (
	"bytes"
	"errors"
	"fmt"
	"net/netip"
	"strings"
	"testing"

	internet "ltr8.io/internet"
)

// index is the index of a refusal, which is -1 or within the text.
func checkIndex(err error, n int, index int) error {
	if index < -1 || index > n {
		return fmt.Errorf("%T: index %d of a text of %d bytes", err, index, n)
	}
	return nil
}

// formsAgree holds every read of a format to its plain read: the read of a range of a padded text
// and of octets answers the same value and refusal, the index moved by the pad, and the quiet
// read, the check and the text read agree; and a value read is written as a text that reads back
// as it.
func formsAgree[V any](f interface {
	Parse(string) (V, error)
	ParseRange(string, int, int) (V, error)
	ParseBytes([]byte, int, int) (V, error)
	TryParseRange(string, int, int) (V, bool)
	ValidBytes([]byte, int, int) bool
	ParseStringRange(string, int, int) (string, error)
	Append([]byte, V) ([]byte, error)
}, text string, index func(error) int) error {
	pad := "\u00e9:"
	padded := pad + text + "\U0001F600"
	from, to := len(pad), len(pad)+len(text)
	v, err := f.Parse(text)
	for name, got := range map[string]func() (V, error){
		"ParseRange": func() (V, error) { return f.ParseRange(padded, from, to) },
		"ParseBytes": func() (V, error) { return f.ParseBytes([]byte(padded), from, to) },
	} {
		w, werr := got()
		if (werr == nil) != (err == nil) || fmt.Sprint(w) != fmt.Sprint(v) {
			return fmt.Errorf("%T %s of %q: %v, %v where Parse answers %v, %v", f, name, text, w, werr, v, err)
		}
		if err != nil && index(werr) != index(err)+from && index(err) != -1 {
			return fmt.Errorf("%T %s of %q: index %d, Parse's %d", f, name, text, index(werr), index(err))
		}
	}
	if _, ok := f.TryParseRange(padded, from, to); ok != (err == nil) {
		return fmt.Errorf("%T TryParseRange of %q: %v", f, text, ok)
	}
	if f.ValidBytes([]byte(padded), from, to) != (err == nil) {
		return fmt.Errorf("%T ValidBytes of %q", f, text)
	}
	if s, serr := f.ParseStringRange(padded, from, to); (serr == nil) != (err == nil) || serr == nil && s != text {
		return fmt.Errorf("%T ParseStringRange of %q: %q, %v", f, text, s, serr)
	}
	if err == nil {
		out, werr := f.Append(nil, v)
		back, rerr := f.Parse(string(out))
		if werr != nil || rerr != nil || fmt.Sprint(back) != fmt.Sprint(v) {
			return fmt.Errorf("%T %q is written as %q, %v, read back %v, %v", f, text, out, werr, back, rerr)
		}
	}
	return nil
}

var wideMailbox, _ = internet.NewMailboxFormat(internet.MailboxOptions{AllowDotAtomDomain: true,
	AllowInternationalized: true})

func compareForms(text string) error {
	addrIndex := func(err error) int {
		if e, ok := err.(*internet.AddressSyntaxError); ok {
			return e.Index
		}
		return -1
	}
	netIndex := func(err error) int {
		if e, ok := err.(*internet.NetworkSyntaxError); ok {
			return e.Index
		}
		return -1
	}
	euiIndex := func(err error) int { return err.(*internet.EUISyntaxError).Index }
	hostIndex := func(err error) int {
		if e, ok := err.(*internet.HostSyntaxError); ok {
			return e.Index
		}
		return -1
	}
	mailboxIndex := func(err error) int {
		if e, ok := err.(*internet.MailboxSyntaxError); ok {
			return e.Index
		}
		return -1
	}
	for _, err := range []error{
		formsAgree[netip.Addr](internet.StandardIPv4Address, text, addrIndex),
		formsAgree[netip.Addr](internet.StandardIPv6Address, text, addrIndex),
		formsAgree[netip.Prefix](internet.StandardIPv4Network, text, netIndex),
		formsAgree[netip.Prefix](internet.StandardIPv6Network, text, netIndex),
		formsAgree[[]byte](internet.StandardEUI, text, euiIndex),
		formsAgree[[]byte](internet.StandardEUI64, text, euiIndex),
		formsAgree[internet.HostName](internet.StandardHostName, text, hostIndex),
		formsAgree[internet.Host](internet.StandardHost, text, hostIndex),
		formsAgree[internet.HostPort](internet.StandardHostPort, text, func(err error) int {
			return err.(*internet.HostPortSyntaxError).Index
		}),
		formsAgree[internet.Mailbox](internet.StandardMailbox, text, mailboxIndex),
		formsAgree[internet.Mailbox](wideMailbox, text, mailboxIndex),
	} {
		if err != nil {
			return err
		}
	}
	return nil
}

// compare asks every read of the text, and holds the answers to each other: Valid agrees with the
// read, a value written is read again as itself, and an index lies in the text.
func compare(text string) error {
	if err := compareForms(text); err != nil {
		return err
	}
	if a, err := internet.StandardIPv4Address.Parse(text); err == nil {
		if !internet.StandardIPv4Address.Valid(text) || a.String() != text {
			return fmt.Errorf("IPv4 %v", a)
		}
	} else if internet.StandardIPv4Address.Valid(text) {
		return errors.New("IPv4 valid and refused")
	} else if e := checkIndex(err, len(text), err.(*internet.AddressSyntaxError).Index); e != nil {
		return e
	}
	if a, err := internet.StandardIPv6Address.Parse(text); err == nil {
		out, werr := internet.AddrText(a)
		if werr != nil || !internet.StandardIPv6Address.Valid(text) {
			return errors.New("IPv6")
		}
		if b, err := internet.StandardIPv6Address.Parse(out); err != nil || b != a {
			return fmt.Errorf("IPv6 %q written as %q is %v, %v", text, out, b, err)
		}
	} else if internet.StandardIPv6Address.Valid(text) {
		return errors.New("IPv6 valid and refused")
	}
	if p, err := internet.ParseIPv6Network(text); err == nil {
		out, werr := internet.NetworkText(p)
		if q, err := internet.ParseIPv6Network(out); werr != nil || err != nil || q != p {
			return fmt.Errorf("IPv6 network %q written as %q", text, out)
		}
	}
	if p, err := internet.ParseIPv4Network(text); err == nil && p.String() != text {
		return fmt.Errorf("IPv4 network %q is %v", text, p)
	}
	if o, err := internet.StandardEUI.Parse(text); err == nil {
		out, werr := internet.StandardEUI.Append(nil, o)
		if q, err := internet.StandardEUI.Parse(string(out)); werr != nil || err != nil || !bytes.Equal(q, o) {
			return errors.New("EUI-48")
		}
	}
	if n, err := internet.StandardHostName.Parse(text); err == nil {
		if !internet.StandardHostName.Valid(text) {
			return errors.New("name valid and refused")
		}
		for _, form := range []string{n.ASCII(), n.Unicode()} {
			m, err := internet.StandardHostName.Parse(form)
			if err != nil || m != n {
				return fmt.Errorf("name %q has form %q which reads as %v, %v", text, form, m, err)
			}
		}
		if strings.ToLower(n.Unicode()) != n.Unicode() && len(n.Unicode()) > 0 {
			// A name is held in lower case, by ASCII's folding alone.
			for i := 0; i < len(n.Unicode()); i++ {
				if c := n.Unicode()[i]; 'A' <= c && c <= 'Z' {
					return errors.New("name has upper case ASCII")
				}
			}
		}
	} else if internet.StandardHostName.Valid(text) {
		return errors.New("name valid and refused")
	} else if e := checkIndex(err, len(text), err.(*internet.HostSyntaxError).Index); e != nil {
		return e
	}
	if h, err := internet.StandardHostPort.Parse(text); err == nil {
		out := h.String()
		if g, err := internet.StandardHostPort.Parse(out); err != nil || g != h {
			return fmt.Errorf("host and port %q written as %q", text, out)
		}
	}
	if m, err := internet.StandardMailbox.Parse(text); err == nil {
		if m.LocalPart()+"@"+m.Domain() != m.String() || m.String() != text {
			return fmt.Errorf("mailbox %q", text)
		}
		if !internet.StandardMailbox.Valid(text) {
			return errors.New("mailbox valid and refused")
		}
	}
	for _, iri := range []bool{false, true} {
		parse, valid := internet.StandardURI.Parse, internet.StandardURI.Valid
		if iri {
			parse, valid = internet.StandardIRI.Parse, internet.StandardIRI.Valid
		}
		r, err := parse(text)
		if (err == nil) != valid(text) {
			return fmt.Errorf("reference %q: valid and the read disagree", text)
		}
		if err == nil && r.String() != text {
			return fmt.Errorf("reference %q is %q", text, r.String())
		}
		if err == nil {
			if host, ok := r.Host(); ok && !strings.Contains(text, host) {
				return fmt.Errorf("host %q is not in %q", host, text)
			}
		}
	}
	t, err := internet.StandardURITemplate.Parse(text)
	if (err == nil) != internet.StandardURITemplate.Valid(text) {
		return errors.New("template valid and the read disagree")
	}
	if err == nil {
		for _, name := range t.Variables() {
			if name == "" {
				return errors.New("an empty variable")
			}
		}
		if _, err := t.ExpandMap(nil); err != nil {
			return fmt.Errorf("template %q expands with no variable to %v", text, err)
		}
	}
	if d, err := internet.DecodePunycode(text); err == nil {
		if e, err := internet.EncodePunycode(d); err != nil || !strings.EqualFold(e, text) {
			return fmt.Errorf("punycode %q decodes to %q and encodes to %q, %v", text, d, e, err)
		}
	}
	return nil
}

// FuzzRead asks every read of any bytes, under options made of the bytes of the fuzzer too.
func FuzzRead(f *testing.F) {
	for _, text := range []string{
		"", "1.2.3.4", "::1", "::ffff:1.2.3.4", "1:2:3:4:5:6:7:8", "10.0.0.0/8", "2001:db8::/32", "00-1B-63-84-45-E6",
		"example.com", "b\u00fccher.example", "xn--bcher-kva.example", "a..b", "-a", "xn--a", "\u05d0\u05d1.example",
		"a\u200db", "[::1]:80", "a.example:8080", "a@b.example", "\"a b\"@c.example", "a:b/c?d#e", "//h/p", "s://u@h:1/p?q#f",
		"s://[v1.x]/", "s://h\u00e9/", "{a}", "{+a,b}{#c:3}{/d*}{?e}", "{a", "{=a}", "{a:0}", "{%41}", "bcher-kva",
		"a\xff", "%", "{", "s://[::1]:x",
	} {
		f.Add(text, uint16(0), byte(0))
		f.Add(text, uint16(100), byte(7))
	}
	f.Fuzz(func(t *testing.T, text string, n uint16, set byte) {
		if len(text) <= 1024 {
			if err := compare(text); err != nil {
				t.Fatalf("%q: %v", text, err)
			}
		}
		max := int64(n)
		var o internet.IRIOptions
		if set&1 != 0 {
			o.MaxLength = &max
		}
		if set&2 != 0 {
			o.Schemes = []string{"http", "S"}
		}
		if set&4 != 0 {
			o.AllowRelative = new(false)
		}
		if set&8 != 0 {
			o.Grammar = internet.GrammarURI
		}
		p, err := internet.NewIRIFormat(o)
		if err != nil {
			return
		}
		r, err := p.Parse(text)
		if (err == nil) != p.Valid(text) {
			t.Fatalf("%q: Valid and Parse disagree under %+v", text, o)
		}
		if err == nil {
			if out, werr := p.Append(nil, r); werr != nil || string(out) != text {
				t.Fatalf("%q: read, and written %q, %v under %+v", text, out, werr, o)
			}
		}
		if err := formsAgree[internet.IRI](p, text, func(err error) int {
			if e, ok := err.(*internet.IRISyntaxError); ok {
				return e.Index
			}
			return -1
		}); err != nil {
			t.Fatalf("%q: %v under %+v", text, err, o)
		}
		pre := []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")}
		ap, _ := internet.NewIPv4AddressFormat(internet.IPv4AddressOptions{Within: pre})
		if a, err := ap.Parse(text); err == nil && !pre[0].Contains(a) {
			t.Fatalf("%q: read outside Within", text)
		}
	})
}
