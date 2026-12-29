package internet_test

import (
	"errors"
	"fmt"
	"net/netip"
	"reflect"
	"strings"
	"testing"

	internet "ltr8.io/internet"
)

// A format made with one of its two refusals asks it only of what it refuses. A write never asks
// the ReadRefusal, nor a check of a write, and answers the library's own error where the format
// has no WriteRefusal; a read never asks the WriteRefusal.

// aWrite is a refused write, or a check of a write, which must answer false.
type aWrite struct {
	name  string
	write func([]byte) ([]byte, error)
	check bool
}

// askWrites asks each write, which must refuse with the library's own error, and AppendString and
// WritableString of each text, which the format refuses.
func askWrites(t *testing.T, f any, writes []aWrite, texts ...string) int {
	t.Helper()
	for _, text := range texts {
		writes = append(writes, aWrite{fmt.Sprintf("AppendString %q", text), func(d []byte) ([]byte, error) {
			out, err := method(f, "AppendString", d, text)
			return out.([]byte), asError(err)
		}, func() bool { got, _ := method1(f, "WritableString", text); return got.(bool) }()})
	}
	for _, w := range writes {
		_, err := appended(t, fmt.Sprintf("%T %s", f, w.name), w.write)
		if !libraryError(err) {
			t.Errorf("%T %s: %s, want the library's own", f, w.name, describe(err))
		}
		if w.check {
			t.Errorf("%T %s: the check is true of a write refused", f, w.name)
		}
	}
	return len(writes)
}

// askReads asks every read of f by reflection, each method named Parse, TryParse or Valid that
// takes a string, a range of one or a range of octets, of each text, which the format refuses: a
// refused read answers the library's own error. It answers how many reads it asked.
func askReads(t *testing.T, f any, texts ...string) int {
	t.Helper()
	v := reflect.ValueOf(f)
	str, octets, index := reflect.TypeFor[string](), reflect.TypeFor[[]byte](), reflect.TypeFor[int]()
	asked := 0
	for i := range v.Type().NumMethod() {
		m := v.Type().Method(i)
		if !strings.HasPrefix(m.Name, "Parse") && !strings.HasPrefix(m.Name, "TryParse") &&
			!strings.HasPrefix(m.Name, "Valid") {
			continue
		}
		mt := m.Type
		for _, text := range texts {
			padded := "\u00e9" + text + "\U0001F600"
			from, to := len("\u00e9"), len("\u00e9")+len(text)
			var args []any
			switch {
			case mt.NumIn() == 2 && mt.In(1) == str:
				args = []any{text}
			case mt.NumIn() == 4 && mt.In(1) == str && mt.In(2) == index && mt.In(3) == index:
				args = []any{padded, from, to}
			case mt.NumIn() == 4 && mt.In(1) == octets && mt.In(2) == index && mt.In(3) == index:
				args = []any{[]byte(padded), from, to}
			default:
				continue
			}
			in := make([]reflect.Value, len(args))
			for k, a := range args {
				in[k] = reflect.ValueOf(a)
			}
			out := v.Method(i).Call(in)
			last := out[len(out)-1].Interface()
			switch last := last.(type) {
			case bool:
				if last {
					t.Errorf("%T %s of %q: the read is true of a text refused", f, m.Name, text)
				}
			case error:
				if !libraryError(last) {
					t.Errorf("%T %s of %q: %s, want the library's own", f, m.Name, text, describe(last))
				}
			default:
				t.Errorf("%T %s of %q: %T answered, and no refusal", f, m.Name, text, last)
			}
			asked++
		}
	}
	return asked
}

// libraryError reports whether err is one of the library's own errors.
func libraryError(err error) bool {
	return err != nil && !errors.Is(err, errOwn) && strings.HasPrefix(fmt.Sprintf("%T", err), "*internet.")
}

// valuesRefused fails the test where a read by a value function is not refused by the library's own
// error.
func valuesRefused(t *testing.T, what string, errs ...error) {
	t.Helper()
	for i, err := range errs {
		if !libraryError(err) {
			t.Errorf("%s value read %d: %s, want the library's own", what, i+1, describe(err))
		}
	}
}

// noCalls fails the test where a refusal that must not be asked was.
func noCalls(t *testing.T, what string, c *calls) {
	t.Helper()
	if len(c.got) > 0 {
		t.Errorf("%s was asked: %q", what, c.got)
	}
}

func TestAWriteNeverAsksTheReadRefusal(t *testing.T) {
	ten, tenOne := netip.MustParsePrefix("10.0.0.0/8"), netip.MustParsePrefix("10.1.0.0/16")
	db8, db8One := netip.MustParsePrefix("2001:db8::/32"), netip.MustParsePrefix("2001:db8:1::/48")
	a4, a4Out, a4Excluded := netip.MustParseAddr("10.0.0.1"), netip.MustParseAddr("1.2.3.4"),
		netip.MustParseAddr("10.1.0.1")
	a6Out, a6Excluded := netip.MustParseAddr("2001:db9::1"), netip.MustParseAddr("2001:db8:1::1")
	zoned := netip.MustParseAddr("fe80::1%eth0")
	asked := 0

	c := &calls{}
	v4 := must(internet.NewIPv4AddressFormat(internet.IPv4AddressOptions{Within: []netip.Prefix{ten},
		Excluding: []netip.Prefix{tenOne}, ReadRefusal: v4Read{c}}))
	asked += askWrites(t, v4, []aWrite{
		{"Append of an address outside Within", func(d []byte) ([]byte, error) { return v4.Append(d, a4Out) },
			v4.Writable(a4Out)},
		{"Append of an address Excluding refuses", func(d []byte) ([]byte, error) { return v4.Append(d, a4Excluded) },
			v4.Writable(a4Excluded)},
		{"Append of an IPv6 address", func(d []byte) ([]byte, error) { return v4.Append(d, a6Out) }, v4.Writable(a6Out)},
		{"Append of the zero Addr", func(d []byte) ([]byte, error) { return v4.Append(d, netip.Addr{}) },
			v4.Writable(netip.Addr{})},
		{"Append of a zoned address", func(d []byte) ([]byte, error) { return v4.Append(d, zoned) }, v4.Writable(zoned)},
		{"AppendBits outside Within", func(d []byte) ([]byte, error) { return v4.AppendBits(d, 0x01020304) },
			v4.WritableBits(0x01020304)},
	}, "1.2.3.400", "1.2.3.4", "10.1.0.1", "", "10.0.0.\xff")
	noCalls(t, "IPv4AddressReadRefusal", c)

	c = &calls{}
	v6 := must(internet.NewIPv6AddressFormat(internet.IPv6AddressOptions{Within: []netip.Prefix{db8},
		Excluding: []netip.Prefix{db8One}, ReadRefusal: v6Read{c}}))
	asked += askWrites(t, v6, []aWrite{
		{"Append of an address outside Within", func(d []byte) ([]byte, error) { return v6.Append(d, a6Out) },
			v6.Writable(a6Out)},
		{"Append of an address Excluding refuses", func(d []byte) ([]byte, error) { return v6.Append(d, a6Excluded) },
			v6.Writable(a6Excluded)},
		{"Append of an IPv4 address", func(d []byte) ([]byte, error) { return v6.Append(d, a4) }, v6.Writable(a4)},
		{"Append of the zero Addr", func(d []byte) ([]byte, error) { return v6.Append(d, netip.Addr{}) },
			v6.Writable(netip.Addr{})},
		{"Append of a zoned address", func(d []byte) ([]byte, error) { return v6.Append(d, zoned) }, v6.Writable(zoned)},
		{"AppendBits outside Within", func(d []byte) ([]byte, error) { return v6.AppendBits(d, 0, 1) },
			v6.WritableBits(0, 1)},
	}, "2001:db8::g", "2001:db9::1", "2001:db8:1::1", "", "2001:db8::\xff")
	noCalls(t, "IPv6AddressReadRefusal", c)

	c = &calls{}
	n4 := must(internet.NewIPv4NetworkFormat(internet.IPv4NetworkOptions{MinPrefix: new(int64(8)),
		MaxPrefix: new(int64(24)), Within: []netip.Prefix{ten}, Excluding: []netip.Prefix{tenOne},
		ReadRefusal: n4Read{c}}))
	n4s := []struct {
		name string
		p    netip.Prefix
	}{
		{"outside Within", netip.MustParsePrefix("11.0.0.0/8")},
		{"Excluding refuses", netip.MustParsePrefix("10.1.0.0/16")},
		{"of a prefix length MaxPrefix refuses", netip.MustParsePrefix("10.2.0.0/28")},
		{"of host bits", netip.PrefixFrom(a4, 8)},
		{"of IPv6", db8},
		{"of the zero Prefix", netip.Prefix{}},
		{"of 33 bits", netip.PrefixFrom(a4, 33)},
	}
	var n4w []aWrite
	for _, p := range n4s {
		n4w = append(n4w, aWrite{"Append of a network " + p.name,
			func(d []byte) ([]byte, error) { return n4.Append(d, p.p) }, n4.Writable(p.p)})
	}
	n4w = append(n4w, aWrite{"AppendBits of a prefix length of -1",
		func(d []byte) ([]byte, error) { return n4.AppendBits(d, 0x0a000000, -1) }, n4.WritableBits(0x0a000000, -1)})
	asked += askWrites(t, n4, n4w, "10.0.0.0/x", "10.0.0.1/8", "10.2.0.0/28", "11.0.0.0/8", "10.1.0.0/16", "",
		"10.0.0.0/\xff")
	noCalls(t, "IPv4NetworkReadRefusal", c)

	c = &calls{}
	n6 := must(internet.NewIPv6NetworkFormat(internet.IPv6NetworkOptions{MinPrefix: new(int64(16)),
		MaxPrefix: new(int64(64)), Within: []netip.Prefix{db8}, Excluding: []netip.Prefix{db8One},
		ReadRefusal: n6Read{c}}))
	n6s := []struct {
		name string
		p    netip.Prefix
	}{
		{"outside Within", netip.MustParsePrefix("2001:db9::/32")},
		{"Excluding refuses", db8One},
		{"of a prefix length MaxPrefix refuses", netip.MustParsePrefix("2001:db8::/96")},
		{"of host bits", netip.PrefixFrom(netip.MustParseAddr("2001:db8::1"), 32)},
		{"of IPv4", ten},
		{"of the zero Prefix", netip.Prefix{}},
		{"of 129 bits", netip.PrefixFrom(a6Out, 129)},
	}
	var n6w []aWrite
	for _, p := range n6s {
		n6w = append(n6w, aWrite{"Append of a network " + p.name,
			func(d []byte) ([]byte, error) { return n6.Append(d, p.p) }, n6.Writable(p.p)})
	}
	n6w = append(n6w, aWrite{"AppendBits of a prefix length of 129",
		func(d []byte) ([]byte, error) { return n6.AppendBits(d, 0, 0, 129) }, n6.WritableBits(0, 0, 129)})
	asked += askWrites(t, n6, n6w, "2001:db8::/x", "2001:db8::1/32", "2001:db8::/96", "2001:db9::/32",
		"2001:db8:1::/48", "", "2001:db8::/\xff")
	noCalls(t, "IPv6NetworkReadRefusal", c)

	for _, width := range []internet.EUIWidth{internet.EUI48, internet.EUI64} {
		c = &calls{}
		e := must(internet.NewEUIFormat(internet.EUIOptions{Width: width, ReadRefusal: euiRead{c}}))
		other := make([]byte, 6)
		if width == internet.EUI48 {
			other = make([]byte, 8)
		}
		writes := []aWrite{
			{"Append of the other width", func(d []byte) ([]byte, error) { return e.Append(d, other) }, e.Writable(other)},
			{"Append of nil", func(d []byte) ([]byte, error) { return e.Append(d, nil) }, e.Writable(nil)},
		}
		if width == internet.EUI48 {
			writes = append(writes, aWrite{"AppendUint64 past 48 bits",
				func(d []byte) ([]byte, error) { return e.AppendUint64(d, 1<<48) }, e.WritableUint64(1 << 48)})
		}
		asked += askWrites(t, e, writes, "00-11-22", "00-11-22-33-44-gg", "", "00-11-22-33-44-\xff")
		noCalls(t, "EUIReadRefusal", c)
	}
	if asked != 65 {
		t.Errorf("%d writes asked", asked)
	}
}

func TestAReadNeverAsksTheWriteRefusal(t *testing.T) {
	ten, tenOne := netip.MustParsePrefix("10.0.0.0/8"), netip.MustParsePrefix("10.1.0.0/16")
	db8, db8One := netip.MustParsePrefix("2001:db8::/32"), netip.MustParsePrefix("2001:db8:1::/48")
	asked := 0

	c := &calls{}
	v4 := must(internet.NewIPv4AddressFormat(internet.IPv4AddressOptions{Within: []netip.Prefix{ten},
		Excluding: []netip.Prefix{tenOne}, WriteRefusal: v4Write{c}}))
	asked += askReads(t, v4, "1.2.3.400", "1.2.3.4", "10.1.0.1", "", "10.0.0.\xff")
	for _, text := range []string{"1.2.3.400", "1.2.3.4"} {
		_, e1 := internet.ParseIPv4AddressValue(v4, text, func(uint32) int { return 0 })
		_, e2 := internet.ParseIPv4AddressValueBytes(v4, []byte(text), 0, len(text), func(uint32) int { return 0 })
		valuesRefused(t, "IPv4 address", e1, e2)
	}
	noCalls(t, "IPv4AddressWriteRefusal", c)

	c = &calls{}
	v6 := must(internet.NewIPv6AddressFormat(internet.IPv6AddressOptions{Within: []netip.Prefix{db8},
		Excluding: []netip.Prefix{db8One}, WriteRefusal: v6Write{c}}))
	asked += askReads(t, v6, "2001:db8::g", "2001:db9::1", "2001:db8:1::1", "", "2001:db8::\xff")
	for _, text := range []string{"2001:db8::g", "2001:db9::1"} {
		_, e1 := internet.ParseIPv6AddressValue(v6, text, func(uint64, uint64) int { return 0 })
		_, e2 := internet.ParseIPv6AddressValueBytes(v6, []byte(text), 0, len(text), func(uint64, uint64) int { return 0 })
		valuesRefused(t, "IPv6 address", e1, e2)
	}
	noCalls(t, "IPv6AddressWriteRefusal", c)

	c = &calls{}
	n4 := must(internet.NewIPv4NetworkFormat(internet.IPv4NetworkOptions{MinPrefix: new(int64(8)),
		MaxPrefix: new(int64(24)), Within: []netip.Prefix{ten}, Excluding: []netip.Prefix{tenOne},
		WriteRefusal: n4Write{c}}))
	asked += askReads(t, n4, "10.0.0.0/x", "10.0.0.1/8", "10.2.0.0/28", "11.0.0.0/8", "10.1.0.0/16", "",
		"10.0.0.0/\xff")
	for _, text := range []string{"10.0.0.0/x", "10.0.0.1/8", "10.2.0.0/28", "11.0.0.0/8"} {
		_, e1 := internet.ParseIPv4NetworkValue(n4, text, func(uint32, int) int { return 0 })
		_, e2 := internet.ParseIPv4NetworkValueBytes(n4, []byte(text), 0, len(text), func(uint32, int) int { return 0 })
		valuesRefused(t, "IPv4 network", e1, e2)
	}
	noCalls(t, "IPv4NetworkWriteRefusal", c)

	c = &calls{}
	n6 := must(internet.NewIPv6NetworkFormat(internet.IPv6NetworkOptions{MinPrefix: new(int64(16)),
		MaxPrefix: new(int64(64)), Within: []netip.Prefix{db8}, Excluding: []netip.Prefix{db8One},
		WriteRefusal: n6Write{c}}))
	asked += askReads(t, n6, "2001:db8::/x", "2001:db8::1/32", "2001:db8::/96", "2001:db9::/32",
		"2001:db8:1::/48", "", "2001:db8::/\xff")
	for _, text := range []string{"2001:db8::/x", "2001:db8::1/32", "2001:db8::/96", "2001:db9::/32"} {
		_, e1 := internet.ParseIPv6NetworkValue(n6, text, func(uint64, uint64, int) int { return 0 })
		_, e2 := internet.ParseIPv6NetworkValueBytes(n6, []byte(text), 0, len(text),
			func(uint64, uint64, int) int { return 0 })
		valuesRefused(t, "IPv6 network", e1, e2)
	}
	noCalls(t, "IPv6NetworkWriteRefusal", c)

	for _, width := range []internet.EUIWidth{internet.EUI48, internet.EUI64} {
		c = &calls{}
		e := must(internet.NewEUIFormat(internet.EUIOptions{Width: width, WriteRefusal: euiWrite{c}}))
		asked += askReads(t, e, "00-11-22", "00-11-22-33-44-gg", "", "00-11-22-33-44-\xff")
		_, e1 := internet.ParseEUIValue(e, "00-11-22", func(uint64) int { return 0 })
		_, e2 := internet.ParseEUIValueBytes(e, []byte("00-11-22"), 0, 8, func(uint64) int { return 0 })
		valuesRefused(t, "EUI", e1, e2)
		noCalls(t, "EUIWriteRefusal", c)
	}
	if asked != 528 {
		t.Errorf("%d reads asked", asked)
	}
}

// A typed nil pointer in a refusal is the caller's refusal, and is called as Go calls a method of
// a nil pointer: the library does not look inside the interface.
type typedNil struct{}

var errTypedNil = errors.New("the caller's typed nil")

func (*typedNil) Syntax(string, int, int, *internet.IPv4AddressFormat, internet.Reason, int) error {
	return errTypedNil
}

func (*typedNil) Constraint(string, int, int, *internet.IPv4AddressFormat, internet.Constraint) error {
	return errTypedNil
}

type typedNilWrite struct{}

func (*typedNilWrite) Syntax(string, *internet.IPv4AddressFormat, internet.Reason, int) error {
	return errTypedNil
}

func (*typedNilWrite) Constraint(string, *internet.IPv4AddressFormat, internet.Constraint) error {
	return errTypedNil
}

func (*typedNilWrite) Unwritable(*internet.IPv4AddressFormat, internet.TextReason) error {
	return errTypedNil
}

func TestATypedNilRefusalIsTheCallers(t *testing.T) {
	var read *typedNil
	var write *typedNilWrite
	f := must(internet.NewIPv4AddressFormat(internet.IPv4AddressOptions{ReadRefusal: read, WriteRefusal: write}))
	_, e1 := f.Parse("1.2.3.400")
	_, e2 := f.ParseBytes([]byte("1.2.3.400"), 0, 9)
	_, e3 := f.AppendString(nil, "1.2.3.400")
	_, e4 := f.Append(nil, netip.Addr{})
	for i, err := range []error{e1, e2, e3, e4} {
		if !errors.Is(err, errTypedNil) {
			t.Errorf("%d: %s, want the typed nil's own", i+1, describe(err))
		}
	}
}
