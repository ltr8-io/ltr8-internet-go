package internet_test

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"net/netip"
	"reflect"
	"strings"
	"sync"
	"testing"

	internet "ltr8.io/internet"
)

// The tests of what a caller hands the formats of addresses, networks and EUIs: nothing it hands a
// write is trusted, nothing of its own is kept or changed, the checks do no refusal's work, and a
// format is shared between goroutines.

// appended asks a write into a destination of two octets with spare capacity behind them, and
// answers what it appended, or the error, after holding that nothing of the destination below its
// length changed and that a refused write wrote nothing past it either.
func appended(t *testing.T, what string, write func(dst []byte) ([]byte, error)) (string, error) {
	t.Helper()
	backing := []byte("ab" + strings.Repeat("z", 62))
	var out []byte
	var err error
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("%s panics: %v", what, r)
				err = errors.New("panicked")
			}
		}()
		out, err = write(backing[:2])
	}()
	if string(backing[:2]) != "ab" || len(out) < 2 || string(out[:2]) != "ab" {
		t.Errorf("%s changed the destination below its length: %q", what, backing[:2])
	}
	if err != nil {
		if len(out) != 2 || &out[0] != &backing[0] || string(backing[2:]) != strings.Repeat("z", 62) {
			t.Errorf("%s refused, and answered %q of %q", what, out, backing)
		}
		return "", err
	}
	return string(out[2:]), nil
}

// A write is handed values that no read answers: the zero values of the host's types, an address
// with a zone, a prefix length past the width, an EUI of no width, and texts that are no UTF-8.
// Each is refused with the error the shape says, and none panics; the check answers false of each.
func TestAWriteTrustsNothingItIsHanded(t *testing.T) {
	zoned := netip.MustParseAddr("fe80::1%eth0")
	a4 := netip.MustParseAddr("192.0.2.1")
	unwritable := func(r internet.TextReason) string { return "*internet.TextError " + string(r) }
	for _, tc := range []struct {
		name     string
		write    func([]byte) ([]byte, error)
		writable bool
		want     string
	}{
		{"IPv4 zero Addr", func(d []byte) ([]byte, error) { return internet.StandardIPv4Address.Append(d, netip.Addr{}) },
			internet.StandardIPv4Address.Writable(netip.Addr{}), unwritable(internet.TextReasonZeroAddress)},
		{"IPv6 zero Addr", func(d []byte) ([]byte, error) { return internet.StandardIPv6Address.Append(d, netip.Addr{}) },
			internet.StandardIPv6Address.Writable(netip.Addr{}), unwritable(internet.TextReasonZeroAddress)},
		{"IPv6 zoned", func(d []byte) ([]byte, error) { return internet.StandardIPv6Address.Append(d, zoned) },
			internet.StandardIPv6Address.Writable(zoned), unwritable(internet.TextReasonScopedAddress)},
		{"IPv4 of IPv6", func(d []byte) ([]byte, error) { return internet.StandardIPv4Address.Append(d, zoned.WithZone("")) },
			internet.StandardIPv4Address.Writable(zoned.WithZone("")), "*internet.AddressSyntaxError UNEXPECTED_CHARACTER 0"},
		{"IPv4 network zero Prefix", func(d []byte) ([]byte, error) { return internet.StandardIPv4Network.Append(d, netip.Prefix{}) },
			internet.StandardIPv4Network.Writable(netip.Prefix{}), unwritable(internet.TextReasonZeroAddress)},
		{"IPv6 network zero Prefix", func(d []byte) ([]byte, error) { return internet.StandardIPv6Network.Append(d, netip.Prefix{}) },
			internet.StandardIPv6Network.Writable(netip.Prefix{}), unwritable(internet.TextReasonZeroAddress)},
		{"IPv4 network of a zero Addr", func(d []byte) ([]byte, error) {
			return internet.StandardIPv4Network.Append(d, netip.PrefixFrom(netip.Addr{}, 8))
		}, internet.StandardIPv4Network.Writable(netip.PrefixFrom(netip.Addr{}, 8)), unwritable(internet.TextReasonZeroAddress)},
		{"IPv4 network of 33 bits", func(d []byte) ([]byte, error) {
			return internet.StandardIPv4Network.Append(d, netip.PrefixFrom(a4, 33))
		}, internet.StandardIPv4Network.Writable(netip.PrefixFrom(a4, 33)), unwritable(internet.TextReasonPrefixLength)},
		{"IPv4 network AppendBits -1", func(d []byte) ([]byte, error) { return internet.StandardIPv4Network.AppendBits(d, 0, -1) },
			internet.StandardIPv4Network.WritableBits(0, -1), unwritable(internet.TextReasonPrefixLength)},
		{"IPv6 network AppendBits MaxInt", func(d []byte) ([]byte, error) {
			return internet.StandardIPv6Network.AppendBits(d, 0, 0, math.MaxInt)
		}, internet.StandardIPv6Network.WritableBits(0, 0, math.MaxInt), unwritable(internet.TextReasonPrefixLength)},
		{"EUI nil", func(d []byte) ([]byte, error) { return internet.StandardEUI.Append(d, nil) },
			internet.StandardEUI.Writable(nil), unwritable(internet.TextReasonEUIWidth)},
		{"EUI empty", func(d []byte) ([]byte, error) { return internet.StandardEUI.Append(d, []byte{}) },
			internet.StandardEUI.Writable([]byte{}), unwritable(internet.TextReasonEUIWidth)},
		{"EUI of 7", func(d []byte) ([]byte, error) { return internet.StandardEUI.Append(d, make([]byte, 7)) },
			internet.StandardEUI.Writable(make([]byte, 7)), unwritable(internet.TextReasonEUIWidth)},
		{"EUI-64 of 6", func(d []byte) ([]byte, error) { return internet.StandardEUI64.Append(d, make([]byte, 6)) },
			internet.StandardEUI64.Writable(make([]byte, 6)), unwritable(internet.TextReasonEUIWidth)},
		{"EUI-48 past 48 bits", func(d []byte) ([]byte, error) { return internet.StandardEUI.AppendUint64(d, 1<<48) },
			internet.StandardEUI.WritableUint64(1 << 48), unwritable(internet.TextReasonEUIWidth)},
		{"IPv4 text of no UTF-8", func(d []byte) ([]byte, error) { return internet.StandardIPv4Address.AppendString(d, "1.2.\xc0\x80.4") },
			internet.StandardIPv4Address.WritableString("1.2.\xc0\x80.4"), "*internet.AddressSyntaxError UNEXPECTED_CHARACTER 4"},
		{"IPv6 text of a surrogate's octets", func(d []byte) ([]byte, error) {
			return internet.StandardIPv6Address.AppendString(d, "\xed\xa0\x80")
		}, internet.StandardIPv6Address.WritableString("\xed\xa0\x80"), "*internet.AddressSyntaxError UNEXPECTED_CHARACTER 0"},
		{"IPv6 network text of no UTF-8", func(d []byte) ([]byte, error) {
			return internet.StandardIPv6Network.AppendString(d, "::/6\xff")
		}, internet.StandardIPv6Network.WritableString("::/6\xff"), "*internet.NetworkSyntaxError PREFIX_LENGTH 4"},
		{"EUI text of no UTF-8", func(d []byte) ([]byte, error) { return internet.StandardEUI.AppendString(d, "00-11-\xff") },
			internet.StandardEUI.WritableString("00-11-\xff"), "*internet.EUISyntaxError DIGIT 6"},
	} {
		_, err := appended(t, tc.name, tc.write)
		if got := describe(err); got != tc.want {
			t.Errorf("%s: %s, want %s", tc.name, got, tc.want)
		}
		if tc.writable {
			t.Errorf("%s: the check is true of a value refused", tc.name)
		}
	}
}

// describe names an error by its type and the reason, the index or the constraint it holds.
func describe(err error) string {
	if err == nil {
		return "no error"
	}
	var te *internet.TextError
	if errors.As(err, &te) {
		return "*internet.TextError " + string(te.Reason)
	}
	reason, index, constraint, _ := asFields(err)
	if constraint != "" {
		return fmt.Sprintf("%T %s", err, constraint)
	}
	return fmt.Sprintf("%T %s %d", err, reason, index)
}

// Nothing of the caller's is kept or changed: a read of octets answers values that hold none of
// them, an EUI answered is the caller's to change, and a write changes nothing it is handed.
func TestNothingOfTheCallersIsKeptOrChanged(t *testing.T) {
	text := []byte("x00-1B-63-84-45-E6y")
	eui, err := internet.StandardEUI.ParseBytes(text, 1, 18)
	if err != nil {
		t.Fatal(err)
	}
	s, err := internet.StandardEUI.ParseStringBytes(text, 1, 18)
	if err != nil {
		t.Fatal(err)
	}
	for i := range text {
		text[i] = 'F'
	}
	if !bytes.Equal(eui, []byte{0, 0x1b, 0x63, 0x84, 0x45, 0xe6}) || s != "00-1B-63-84-45-E6" {
		t.Errorf("a read of octets holds them: %x, %q", eui, s)
	}
	eui[0] = 0xff
	again, _ := internet.StandardEUI.Parse("00-1B-63-84-45-E6")
	if again[0] != 0 {
		t.Error("an EUI answered is shared with another read")
	}
	given := []byte{0, 0x1b, 0x63, 0x84, 0x45, 0xe6}
	if out, err := appended(t, "EUI", func(d []byte) ([]byte, error) { return internet.StandardEUI.Append(d, given) }); err != nil ||
		out != "00-1B-63-84-45-E6" || !bytes.Equal(given, []byte{0, 0x1b, 0x63, 0x84, 0x45, 0xe6}) {
		t.Errorf("an EUI written: %q, %v, and the octets given are %x", out, err, given)
	}
	within := []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")}
	f, err := internet.NewIPv4AddressFormat(internet.IPv4AddressOptions{Within: within})
	if err != nil {
		t.Fatal(err)
	}
	within[0] = netip.MustParsePrefix("192.0.2.0/24")
	if out, err := appended(t, "IPv4", func(d []byte) ([]byte, error) { return f.Append(d, netip.MustParseAddr("10.1.2.3")) }); err != nil ||
		out != "10.1.2.3" {
		t.Errorf("a format holds the caller's list: %q, %v", out, err)
	}
	got, _ := f.Within()
	got[0] = netip.MustParsePrefix("192.0.2.0/24")
	if again, _ := f.Within(); again[0] != netip.MustParsePrefix("10.0.0.0/8") {
		t.Error("an accessor answers the format's own list")
	}
}

// The checks make no error and allocate nothing, of a text or a value read or refused, and answer
// true exactly where the read or the write succeeds: over generated texts and values of every
// form, here, and over every case of the suite in hubsuite/.
func TestTheChecksDoNoRefusalsWork(t *testing.T) {
	zoned := netip.MustParseAddr("fe80::1%eth0")
	octets := []byte("x10.0.0.1/8y")
	for name, check := range map[string]func() bool{
		"Valid IPv4, refused":            func() bool { return internet.StandardIPv4Address.Valid("1.2.3.04") },
		"ValidRange IPv6, refused":       func() bool { return internet.StandardIPv6Address.ValidRange("x1::2::3", 1, 8) },
		"ValidBytes network, refused":    func() bool { return internet.StandardIPv4Network.ValidBytes(octets, 1, 11) },
		"Valid EUI, refused":             func() bool { return internet.StandardEUI.Valid("00-11-22-33-44") },
		"Writable IPv6, zoned":           func() bool { return internet.StandardIPv6Address.Writable(zoned) },
		"Writable IPv4, of IPv6":         func() bool { return internet.StandardIPv4Address.Writable(zoned.WithZone("")) },
		"Writable network, host bits":    func() bool { return internet.StandardIPv4Network.Writable(netip.MustParsePrefix("10.0.0.1/8")) },
		"WritableBits network, 33":       func() bool { return internet.StandardIPv4Network.WritableBits(0, 33) },
		"Writable EUI, of 7":             func() bool { return internet.StandardEUI.Writable(make([]byte, 7)) },
		"WritableString IPv4, refused":   func() bool { return internet.StandardIPv4Address.WritableString("1.2.3.4.") },
		"WritableUint64 EUI-48, refused": func() bool { return internet.StandardEUI.WritableUint64(1 << 50) },
	} {
		if got := allocs(func() { sinkValid = check() }); got != 0 {
			t.Errorf("%s allocates %v times", name, got)
		}
		if check() {
			t.Errorf("%s is true", name)
		}
	}
	rnd := rand.New(rand.NewPCG(4291, 4632))
	samples := []string{"192.0.2.1", "2001:db8::1", "::ffff:1.2.3.4", "10.0.0.0/8", "2001:db8::/32",
		"00-1B-63-84-45-E6", "00:1b:63:ff:fe:84:45:e6"}
	alphabet := "0123456789abcdefABCDEF.:/-%x \u00e9\U0001F600\xff\xe2\x82"
	asked := 0
	for range 20000 {
		b := []byte(samples[rnd.IntN(len(samples))])
		for range rnd.IntN(3) {
			if len(b) == 0 {
				break
			}
			i := rnd.IntN(len(b))
			c := alphabet[rnd.IntN(len(alphabet))]
			switch rnd.IntN(3) {
			case 0:
				b[i] = c
			case 1:
				b = append(b[:i], b[i+1:]...)
			default:
				b = append(b[:i], append([]byte{c}, b[i:]...)...)
			}
		}
		text := string(b)
		padded := "\U0001F600\xff" + text + "\xe2\x82"
		from, to := len("\U0001F600\xff"), len("\U0001F600\xff")+len(text)
		for _, f := range []any{internet.StandardIPv4Address, internet.StandardIPv6Address, internet.StandardIPv4Network,
			internet.StandardIPv6Network, internet.StandardEUI, internet.StandardEUI64} {
			_, err := method(f, "Parse", text)
			read := asError(err) == nil
			for _, form := range []struct {
				name string
				args []any
			}{{"Valid", []any{text}}, {"ValidRange", []any{padded, from, to}},
				{"ValidBytes", []any{[]byte(padded), from, to}}, {"WritableString", []any{text}}} {
				if got, _ := method1(f, form.name, form.args...); got.(bool) != read {
					t.Fatalf("%T %s of %q is %v, and Parse answers %v", f, form.name, text, got, err)
				}
			}
			out, werr := method(f, "AppendString", []byte(nil), text)
			if (asError(werr) == nil) != read || read && string(out.([]byte)) != text {
				t.Fatalf("%T AppendString of %q: %q, %v, and Parse answers %v", f, text, out, werr, err)
			}
			asked++
		}
	}
	if asked != 120000 {
		t.Errorf("%d texts asked", asked)
	}
}

// One format is shared by goroutines that read and write through it at once, run under -race;
// and two formats of the same options are two, compared by identity.
func TestSharedFormatsOfAddresses(t *testing.T) {
	v4 := must(internet.NewIPv4AddressFormat(internet.IPv4AddressOptions{Within: []netip.Prefix{prefix("10.0.0.0/8")}}))
	n6 := must(internet.NewIPv6NetworkFormat(internet.IPv6NetworkOptions{MaxPrefix: new(int64(64))}))
	var wg sync.WaitGroup
	failures := make(chan string, 64)
	for g := range 8 {
		wg.Go(func() {
			dst := make([]byte, 0, 64)
			for i := range 300 {
				a := netip.AddrFrom4([4]byte{10, byte(g), byte(i), 1})
				out, err := v4.Append(dst[:0], a)
				back, rerr := v4.Parse(string(out))
				if err != nil || rerr != nil || back != a {
					failures <- fmt.Sprintf("IPv4 %v: %q %v %v", a, out, err, rerr)
					return
				}
				if _, err := v4.Append(dst[:0], netip.AddrFrom4([4]byte{11, 0, 0, byte(i)})); err == nil {
					failures <- "IPv4 wrote outside Within"
					return
				}
				p := netip.PrefixFrom(netip.AddrFrom16([16]byte{0x20, 0x01, 0xd, 0xb8, byte(g), byte(i)}), 48)
				out, err = n6.Append(dst[:0], p)
				pb, rerr := n6.ParseBytes(out, 0, len(out))
				if err != nil || rerr != nil || pb != p || !internet.StandardEUI.Valid("00-1B-63-84-45-E6") {
					failures <- fmt.Sprintf("IPv6 network %v: %q %v %v", p, out, err, rerr)
					return
				}
			}
		})
	}
	wg.Wait()
	close(failures)
	for f := range failures {
		t.Error(f)
	}
	again := must(internet.NewIPv4AddressFormat(internet.IPv4AddressOptions{Within: []netip.Prefix{prefix("10.0.0.0/8")}}))
	if again == v4 {
		t.Error("two formats made of the same options are one")
	}
	if reflect.TypeFor[internet.IPv4AddressFormat]().Comparable() {
		t.Error("a format compares by ==")
	}
}
