package internet_test

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	internet "ltr8.io/internet"
)

// A text of octets is as long as its length, and not its capacity: a read given a range past
// len(text) panics at the range check, with the library's message, though the array holds more past
// len that would read. A range out of order, or before the text, panics alike, and so does a range
// of a string.

// rangePanic calls f and answers the message it panicked with, or a description of what it
// answered instead.
func rangePanic(f func()) (message string) {
	defer func() {
		if r := recover(); r != nil {
			message = fmt.Sprint(r)
		}
	}()
	f()
	return "no panic"
}

// spare is the text t with its first n octets as the slice and the rest in its capacity alone.
func spare(t string, n int) []byte { return []byte(t)[:n] }

// rangeFormats are the formats of the package, each with a text it reads whole: the octet forms
// are asked of the text cut short, the rest in its capacity.
func rangeFormats() []struct {
	name   string
	format any
	text   string
} {
	return []struct {
		name   string
		format any
		text   string
	}{
		{"IPv4 address", internet.StandardIPv4Address, "10.1.2.3"},
		{"IPv6 address", internet.StandardIPv6Address, "2001:db8::1"},
		{"IPv4 network", internet.StandardIPv4Network, "10.0.0.0/8"},
		{"IPv6 network", internet.StandardIPv6Network, "2001:db8::/32"},
		{"EUI", internet.StandardEUI, "00-11-22-33-44-55"},
		{"EUI-64", internet.StandardEUI64, "00-11-22-33-44-55-66-77"},
		{"host name", internet.StandardHostName, "example.com"},
		{"host", internet.StandardHost, "[2001:db8::1]"},
		{"host and port", internet.StandardHostPort, "example.com:80"},
		{"mailbox", internet.StandardMailbox, "a@example.com"},
		{"IRI", internet.StandardIRI, "http://example.com/a"},
		{"URI", internet.StandardURI, "http://example.com/a"},
		{"URI Template", internet.StandardURITemplate, "/a{b}"},
	}
}

func TestARangePastTheLengthPanics(t *testing.T) {
	asked := 0
	for _, tc := range rangeFormats() {
		v := reflect.ValueOf(tc.format)
		for i := 0; i < v.NumMethod(); i++ {
			name := v.Type().Method(i).Name
			m := v.Method(i)
			mt := m.Type()
			if mt.NumIn() != 3 || mt.In(1).Kind() != reflect.Int || mt.In(2).Kind() != reflect.Int {
				continue
			}
			switch mt.In(0) {
			case reflect.TypeFor[[]byte]():
				// The whole text is in the array's capacity, and the slice is three octets of it.
				b := spare(tc.text, 3)
				for _, r := range [][2]int{{0, len(tc.text)}, {0, 4}} {
					want := fmt.Sprintf("internet: the range [%d, %d) is out of a text of length 3", r[0], r[1])
					got := rangePanic(func() { m.Call([]reflect.Value{reflect.ValueOf(b), reflect.ValueOf(r[0]), reflect.ValueOf(r[1])}) })
					if got != want {
						t.Errorf("%s %s(b[:3], %d, %d): %s, want %q", tc.name, name, r[0], r[1], got, want)
					}
				}
				asked++
			case reflect.TypeFor[string]():
				for _, r := range [][2]int{{0, len(tc.text) + 1}, {2, 1}, {-1, 1}} {
					want := fmt.Sprintf("internet: the range [%d, %d) is out of a text of length %d", r[0], r[1], len(tc.text))
					got := rangePanic(func() {
						m.Call([]reflect.Value{reflect.ValueOf(tc.text), reflect.ValueOf(r[0]), reflect.ValueOf(r[1])})
					})
					if got != want {
						t.Errorf("%s %s(text, %d, %d): %s, want %q", tc.name, name, r[0], r[1], got, want)
					}
				}
				asked++
			}
		}
	}
	// Ten formats of fifteen reads and an EUI's twenty: ten of a range and of octets each, and
	// the EUI's ParseUint64 forms four more; and a template's five reads of a range.
	if want := 10*10 + 2*14 + 5; asked != want {
		t.Errorf("%d ranged reads asked, want %d", asked, want)
	}
}

// The reads by a value function are functions of the package, each asked by name.
func TestARangePastTheLengthPanicsInAValueRead(t *testing.T) {
	b := spare("10.1.2.3/8", 3)
	for _, tc := range []struct {
		name string
		call func()
	}{
		{"ParseIPv4AddressValueBytes", func() {
			internet.ParseIPv4AddressValueBytes(internet.StandardIPv4Address, b, 0, 8, func(uint32) int { return 0 })
		}},
		{"TryParseIPv4AddressValueBytes", func() {
			internet.TryParseIPv4AddressValueBytes(internet.StandardIPv4Address, b, 0, 8, func(uint32) int { return 0 })
		}},
		{"ParseIPv6AddressValueBytes", func() {
			internet.ParseIPv6AddressValueBytes(internet.StandardIPv6Address, b, 0, 8, func(uint64, uint64) int { return 0 })
		}},
		{"TryParseIPv6AddressValueBytes", func() {
			internet.TryParseIPv6AddressValueBytes(internet.StandardIPv6Address, b, 0, 8, func(uint64, uint64) int { return 0 })
		}},
		{"ParseIPv4NetworkValueBytes", func() {
			internet.ParseIPv4NetworkValueBytes(internet.StandardIPv4Network, b, 0, 8, func(uint32, int) int { return 0 })
		}},
		{"TryParseIPv4NetworkValueBytes", func() {
			internet.TryParseIPv4NetworkValueBytes(internet.StandardIPv4Network, b, 0, 8, func(uint32, int) int { return 0 })
		}},
		{"ParseIPv6NetworkValueBytes", func() {
			internet.ParseIPv6NetworkValueBytes(internet.StandardIPv6Network, b, 0, 8, func(uint64, uint64, int) int { return 0 })
		}},
		{"TryParseIPv6NetworkValueBytes", func() {
			internet.TryParseIPv6NetworkValueBytes(internet.StandardIPv6Network, b, 0, 8, func(uint64, uint64, int) int { return 0 })
		}},
		{"ParseEUIValueBytes", func() {
			internet.ParseEUIValueBytes(internet.StandardEUI, b, 0, 8, func(uint64) int { return 0 })
		}},
		{"TryParseEUIValueBytes", func() {
			internet.TryParseEUIValueBytes(internet.StandardEUI, b, 0, 8, func(uint64) int { return 0 })
		}},
		{"ParseHostNameValueBytes", func() {
			internet.ParseHostNameValueBytes(internet.StandardHostName, b, 0, 8, func(string, bool) int { return 0 })
		}},
		{"TryParseHostNameValueBytes", func() {
			internet.TryParseHostNameValueBytes(internet.StandardHostName, b, 0, 8, func(string, bool) int { return 0 })
		}},
		{"ParseHostValueBytes", func() {
			internet.ParseHostValueBytes(internet.StandardHost, b, 0, 8, func(string, bool) int { return 0 },
				func(uint32) int { return 0 }, func(uint64, uint64) int { return 0 })
		}},
		{"TryParseHostValueBytes", func() {
			internet.TryParseHostValueBytes(internet.StandardHost, b, 0, 8, func(string, bool) int { return 0 },
				func(uint32) int { return 0 }, func(uint64, uint64) int { return 0 })
		}},
		{"ParseHostPortValueBytes", func() {
			internet.ParseHostPortValueBytes(internet.StandardHostPort, b, 0, 8, func(string, bool, int) int { return 0 },
				func(uint32, int) int { return 0 }, func(uint64, uint64, int) int { return 0 })
		}},
		{"TryParseHostPortValueBytes", func() {
			internet.TryParseHostPortValueBytes(internet.StandardHostPort, b, 0, 8, func(string, bool, int) int { return 0 },
				func(uint32, int) int { return 0 }, func(uint64, uint64, int) int { return 0 })
		}},
		{"ParseMailboxValueBytes", func() {
			internet.ParseMailboxValueBytes(internet.StandardMailbox, b, 0, 8, func(string, int) int { return 0 })
		}},
		{"TryParseMailboxValueBytes", func() {
			internet.TryParseMailboxValueBytes(internet.StandardMailbox, b, 0, 8, func(string, int) int { return 0 })
		}},
		{"ParseIRIValueBytes", func() {
			internet.ParseIRIValueBytes(internet.StandardIRI, b, 0, 8, iriParts)
		}},
		{"TryParseIRIValueBytes", func() {
			internet.TryParseIRIValueBytes(internet.StandardURI, b, 0, 8, iriParts)
		}},
	} {
		if got := rangePanic(tc.call); got != "internet: the range [0, 8) is out of a text of length 3" {
			t.Errorf("%s(b[:3], 0, 8): %s", tc.name, got)
		}
	}
}

// A template's value read of a range out of its string panics alike.
func TestARangePastTheLengthPanicsInATemplatesValueRead(t *testing.T) {
	part := func(string, int) int { return 0 }
	for _, tc := range []struct {
		name string
		call func()
	}{
		{"ParseURITemplateValueRange", func() { internet.ParseURITemplateValueRange(internet.StandardURITemplate, "/a{b}", 0, 6, part) }},
		{"TryParseURITemplateValueRange", func() {
			internet.TryParseURITemplateValueRange(internet.StandardURITemplate, "/a{b}", 3, 2, part)
		}},
		{"ParseIRIValueRange", func() { internet.ParseIRIValueRange(internet.StandardIRI, "/a", -1, 2, iriParts) }},
	} {
		if got := rangePanic(tc.call); !strings.HasPrefix(got, "internet: the range [") {
			t.Errorf("%s: %s", tc.name, got)
		}
	}
}

// iriParts is a reference's value function that keeps nothing.
func iriParts(string, int, int, int, int, string, int, int, int, int) int { return 0 }

// What a refused read of octets hands a caller's refusal is the octets up to the range's end, and
// none past it.
func TestARefusalOfOctetsIsHandedTheTextToTheRangesEnd(t *testing.T) {
	r := recordedFormats(t)
	err2 := func(_ any, err error) error { return err }
	for _, tc := range []struct {
		name string
		call func() error
		want string
	}{
		{"IPv4", func() error { return err2(r.v4.ParseBytes([]byte("xx11.2.3.4yyzz"), 2, 10)) }, `read Constraint "xx11.2.3.4" 2 10 WITHIN`},
		{"IPv6", func() error { return err2(r.v6.ParseBytes([]byte("x1::2::3yy"), 1, 8)) }, `read Syntax "x1::2::3" 1 8 SECOND_COMPRESSION 6`},
		{"IPv4 network", func() error { return err2(r.n4.ParseBytes([]byte("x10.0.0.1/8 secret"), 1, 11)) }, `read HostBits "x10.0.0.1/8" 1 11 8`},
		{"IPv6 network", func() error { return err2(r.n6.ParseStringBytes([]byte("::/65secret"), 0, 5)) }, `read Bound "::/65" 0 5 MAX_PREFIX 65 64`},
		{"EUI", func() error { return err2(r.eui.ParseBytes([]byte("00-00-00-00-00 secret"), 0, 14)) }, `read Syntax "00-00-00-00-00" 0 14 0 LENGTH 14`},
	} {
		r.c.got = nil
		if err := tc.call(); err != errOwn || len(r.c.got) != 1 || r.c.got[0] != tc.want {
			t.Errorf("%s: %v, handed %q, want %q", tc.name, err, r.c.got, tc.want)
		}
		if strings.Contains(strings.Join(r.c.got, ""), "secret") {
			t.Errorf("%s: handed octets past the range", tc.name)
		}
	}
	h := recordedHosts(t)
	for _, tc := range []struct {
		name string
		call func() error
		want string
	}{
		{"host name", func() error { return err2(h.name.ParseBytes([]byte("xa..b secret"), 1, 5)) }, `read Syntax "xa..b" 1 5 EMPTY_LABEL 3`},
		{"host", func() error { return err2(h.host.ParseStringBytes([]byte("[::1 secret"), 0, 4)) }, `read Syntax "[::1" 0 4 NOT_IPV6 4`},
		{"host and port", func() error { return err2(h.port.ParseBytes([]byte("a:79 secret"), 0, 4)) }, `read Bound "a:79" 0 4 MIN_PORT 79 80`},
		{"mailbox", func() error {
			return err2(internet.ParseMailboxValueBytes(h.box, []byte("a@b secret"), 0, 3, func(string, int) int { return 0 }))
		}, `read Length "a@b" 0 3 MIN_LENGTH 3 4`},
		{"mailbox syntax", func() error { return err2(h.box.ParseBytes([]byte("xa.@bc secret"), 1, 6)) }, `read Syntax "xa.@bc" 1 6 EMPTY_ATOM 3`},
	} {
		h.c.got = nil
		if err := tc.call(); err != errOwn || len(h.c.got) != 1 || h.c.got[0] != tc.want {
			t.Errorf("%s: %v, handed %q, want %q", tc.name, err, h.c.got, tc.want)
		}
		if strings.Contains(strings.Join(h.c.got, ""), "secret") {
			t.Errorf("%s: handed octets past the range", tc.name)
		}
	}
	f := recordedReferences(t)
	h.c = f.c
	for _, tc := range []struct {
		name string
		call func() error
		want string
	}{
		{"URI", func() error { return err2(f.uri.ParseBytes([]byte("xa:%zz secret"), 1, 6)) }, `read Syntax "xa:%zz" 1 6 PERCENT_ENCODING 3`},
		{"IRI", func() error { return err2(f.iri.ParseStringBytes([]byte("/abcd secret"), 0, 5)) },
			`read Constraint "/abcd" 0 5 ALLOW_RELATIVE -1`},
		{"IRI value", func() error {
			return err2(internet.ParseIRIValueBytes(f.iri, []byte("a: secret"), 0, 2, iriParts))
		}, `read Length "a:" 0 2 MIN_LENGTH 2 4`},
	} {
		h.c.got = nil
		if err := tc.call(); err != errOwn || len(h.c.got) != 1 || h.c.got[0] != tc.want {
			t.Errorf("%s: %v, handed %q, want %q", tc.name, err, h.c.got, tc.want)
		}
		if strings.Contains(strings.Join(h.c.got, ""), "secret") {
			t.Errorf("%s: handed octets past the range", tc.name)
		}
	}
}
