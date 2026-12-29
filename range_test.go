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
	// Five formats of fifteen reads and an EUI's twenty: ten of a range and ten of octets each,
	// and the EUI's ParseUint64 forms four more.
	if want := 4*10 + 2*14; asked != want {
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
	} {
		if got := rangePanic(tc.call); got != "internet: the range [0, 8) is out of a text of length 3" {
			t.Errorf("%s(b[:3], 0, 8): %s", tc.name, got)
		}
	}
}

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
}
