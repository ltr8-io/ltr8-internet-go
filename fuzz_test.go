package internet_test

import (
	"errors"
	"fmt"
	"net/netip"
	"strings"
	"testing"

	internet "github.com/ltr8-io/ltr8-internet-go"
)

// index is the index of a refusal, which is -1 or within the text.
func checkIndex(err error, n int, index int) error {
	if index < -1 || index > n {
		return fmt.Errorf("%T: index %d of a text of %d bytes", err, index, n)
	}
	return nil
}

// compare asks every read of the text, and holds the answers to each other: Valid agrees with the
// read, a value written is read again as itself, and an index lies in the text.
func compare(text string) error {
	if a, err := internet.ParseIPv4(text); err == nil {
		if !internet.ValidIPv4(text) || a.String() != text {
			return fmt.Errorf("IPv4 %v", a)
		}
	} else if internet.ValidIPv4(text) {
		return errors.New("IPv4 valid and refused")
	} else if e := checkIndex(err, len(text), err.(*internet.AddressParseError).Index); e != nil {
		return e
	}
	if a, err := internet.ParseIPv6(text); err == nil {
		out, werr := internet.AddrText(a)
		if werr != nil || !internet.ValidIPv6(text) {
			return errors.New("IPv6")
		}
		if b, err := internet.ParseIPv6(out); err != nil || b != a {
			return fmt.Errorf("IPv6 %q written as %q is %v, %v", text, out, b, err)
		}
	} else if internet.ValidIPv6(text) {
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
	if o, err := internet.ParseEUI48(text); err == nil {
		if q, err := internet.ParseEUI48(internet.EUI48Text(o)); err != nil || q != o {
			return errors.New("EUI-48")
		}
	}
	if n, err := internet.ParseHostName(text); err == nil {
		if !internet.ValidHostName(text) {
			return errors.New("name valid and refused")
		}
		for _, form := range []string{n.ASCII(), n.Unicode()} {
			m, err := internet.ParseHostName(form)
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
	} else if internet.ValidHostName(text) {
		return errors.New("name valid and refused")
	} else if e := checkIndex(err, len(text), err.(*internet.HostParseError).Index); e != nil {
		return e
	}
	if h, err := internet.ParseHostPort(text); err == nil {
		out := h.String()
		if g, err := internet.ParseHostPort(out); err != nil || g != h {
			return fmt.Errorf("host and port %q written as %q", text, out)
		}
	}
	if m, err := internet.ParseMailbox(text); err == nil {
		if m.LocalPart()+"@"+m.Domain() != m.String() || m.String() != text {
			return fmt.Errorf("mailbox %q", text)
		}
		if !internet.ValidMailbox(text) {
			return errors.New("mailbox valid and refused")
		}
	}
	for _, iri := range []bool{false, true} {
		parse, valid := internet.ParseURI, internet.ValidURI
		if iri {
			parse, valid = internet.ParseIRI, internet.ValidIRI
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
	t, err := internet.ParseURITemplate(text)
	if (err == nil) != internet.ValidURITemplate(text) {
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
		max := int(n)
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
		p, err := internet.NewIRIParser(o)
		if err != nil {
			return
		}
		r, err := p.Parse(text)
		if (err == nil) != p.Valid(text) {
			t.Fatalf("%q: Valid and Parse disagree under %+v", text, o)
		}
		if err == nil {
			if _, bad := p.Violation(r); bad {
				t.Fatalf("%q: read and violates %+v", text, o)
			}
		}
		pre := []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")}
		ap, _ := internet.NewIPv4Parser(internet.AddressOptions{Within: pre})
		if a, err := ap.Parse(text); err == nil && !pre[0].Contains(a) {
			t.Fatalf("%q: read outside Within", text)
		}
	})
}
