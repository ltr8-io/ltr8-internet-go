package internet_test

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"net/netip"
	"strconv"
	"strings"
	"testing"

	internet "ltr8.io/internet"
)

var errOwn = errors.New("the caller's own")

// calls records what a caller's refusals are handed, and each answers errOwn.
type calls struct{ got []string }

func (c *calls) add(format string, args ...any) error {
	c.got = append(c.got, fmt.Sprintf(format, args...))
	return errOwn
}

type v4Read struct{ *calls }

func (r v4Read) Syntax(text string, from, to int, _ *internet.IPv4AddressFormat, reason internet.Reason, i int) error {
	return r.add("read Syntax %+q %d %d %s %d", text, from, to, reason, i)
}

func (r v4Read) Constraint(text string, from, to int, _ *internet.IPv4AddressFormat, c internet.Constraint) error {
	return r.add("read Constraint %+q %d %d %s", text, from, to, c)
}

type v4Write struct{ *calls }

func (w v4Write) Syntax(text string, _ *internet.IPv4AddressFormat, reason internet.Reason, i int) error {
	return w.add("write Syntax %+q %s %d", text, reason, i)
}

func (w v4Write) Constraint(text string, _ *internet.IPv4AddressFormat, c internet.Constraint) error {
	return w.add("write Constraint %+q %s", text, c)
}

func (w v4Write) Unwritable(_ *internet.IPv4AddressFormat, reason internet.TextReason) error {
	return w.add("write Unwritable %s", reason)
}

type v6Read struct{ *calls }

func (r v6Read) Syntax(text string, from, to int, _ *internet.IPv6AddressFormat, reason internet.Reason, i int) error {
	return r.add("read Syntax %+q %d %d %s %d", text, from, to, reason, i)
}

func (r v6Read) Constraint(text string, from, to int, _ *internet.IPv6AddressFormat, c internet.Constraint) error {
	return r.add("read Constraint %+q %d %d %s", text, from, to, c)
}

type v6Write struct{ *calls }

func (w v6Write) Syntax(text string, _ *internet.IPv6AddressFormat, reason internet.Reason, i int) error {
	return w.add("write Syntax %+q %s %d", text, reason, i)
}

func (w v6Write) Constraint(text string, _ *internet.IPv6AddressFormat, c internet.Constraint) error {
	return w.add("write Constraint %+q %s", text, c)
}

func (w v6Write) Unwritable(_ *internet.IPv6AddressFormat, reason internet.TextReason) error {
	return w.add("write Unwritable %s", reason)
}

type n4Read struct{ *calls }

func (r n4Read) Syntax(text string, from, to int, _ *internet.IPv4NetworkFormat, reason internet.Reason, i int) error {
	return r.add("read Syntax %+q %d %d %s %d", text, from, to, reason, i)
}

func (r n4Read) Constraint(text string, from, to int, _ *internet.IPv4NetworkFormat, c internet.Constraint) error {
	return r.add("read Constraint %+q %d %d %s", text, from, to, c)
}

func (r n4Read) HostBits(text string, from, to int, _ *internet.IPv4NetworkFormat, n int64) error {
	return r.add("read HostBits %+q %d %d %d", text, from, to, n)
}

func (r n4Read) Bound(text string, from, to int, _ *internet.IPv4NetworkFormat, c internet.Constraint,
	n, bound int64) error {
	return r.add("read Bound %+q %d %d %s %d %d", text, from, to, c, n, bound)
}

type n4Write struct{ *calls }

func (w n4Write) Syntax(text string, _ *internet.IPv4NetworkFormat, reason internet.Reason, i int) error {
	return w.add("write Syntax %+q %s %d", text, reason, i)
}

func (w n4Write) Constraint(text string, _ *internet.IPv4NetworkFormat, c internet.Constraint) error {
	return w.add("write Constraint %+q %s", text, c)
}

func (w n4Write) HostBits(text string, _ *internet.IPv4NetworkFormat, n int64) error {
	return w.add("write HostBits %+q %d", text, n)
}

func (w n4Write) Bound(text string, _ *internet.IPv4NetworkFormat, c internet.Constraint, n, bound int64) error {
	return w.add("write Bound %+q %s %d %d", text, c, n, bound)
}

func (w n4Write) Unwritable(_ *internet.IPv4NetworkFormat, reason internet.TextReason) error {
	return w.add("write Unwritable %s", reason)
}

type n6Read struct{ *calls }

func (r n6Read) Syntax(text string, from, to int, _ *internet.IPv6NetworkFormat, reason internet.Reason, i int) error {
	return r.add("read Syntax %+q %d %d %s %d", text, from, to, reason, i)
}

func (r n6Read) Constraint(text string, from, to int, _ *internet.IPv6NetworkFormat, c internet.Constraint) error {
	return r.add("read Constraint %+q %d %d %s", text, from, to, c)
}

func (r n6Read) HostBits(text string, from, to int, _ *internet.IPv6NetworkFormat, n int64) error {
	return r.add("read HostBits %+q %d %d %d", text, from, to, n)
}

func (r n6Read) Bound(text string, from, to int, _ *internet.IPv6NetworkFormat, c internet.Constraint,
	n, bound int64) error {
	return r.add("read Bound %+q %d %d %s %d %d", text, from, to, c, n, bound)
}

type n6Write struct{ *calls }

func (w n6Write) Syntax(text string, _ *internet.IPv6NetworkFormat, reason internet.Reason, i int) error {
	return w.add("write Syntax %+q %s %d", text, reason, i)
}

func (w n6Write) Constraint(text string, _ *internet.IPv6NetworkFormat, c internet.Constraint) error {
	return w.add("write Constraint %+q %s", text, c)
}

func (w n6Write) HostBits(text string, _ *internet.IPv6NetworkFormat, n int64) error {
	return w.add("write HostBits %+q %d", text, n)
}

func (w n6Write) Bound(text string, _ *internet.IPv6NetworkFormat, c internet.Constraint, n, bound int64) error {
	return w.add("write Bound %+q %s %d %d", text, c, n, bound)
}

func (w n6Write) Unwritable(_ *internet.IPv6NetworkFormat, reason internet.TextReason) error {
	return w.add("write Unwritable %s", reason)
}

type euiRead struct{ *calls }

func (r euiRead) Syntax(text string, from, to int, f *internet.EUIFormat, reason internet.Reason, i int) error {
	return r.add("read Syntax %+q %d %d %d %s %d", text, from, to, f.Width(), reason, i)
}

type euiWrite struct{ *calls }

func (w euiWrite) Syntax(text string, f *internet.EUIFormat, reason internet.Reason, i int) error {
	return w.add("write Syntax %+q %d %s %d", text, f.Width(), reason, i)
}

func (w euiWrite) Unwritable(f *internet.EUIFormat, reason internet.TextReason) error {
	return w.add("write Unwritable %d %s", f.Width(), reason)
}

// recorded are formats of every family of addresses made with a recording refusal each way, all
// recording into c.
type recorded struct {
	c      *calls
	v4     *internet.IPv4AddressFormat
	v6     *internet.IPv6AddressFormat
	n4     *internet.IPv4NetworkFormat
	n6     *internet.IPv6NetworkFormat
	eui    *internet.EUIFormat
	eui64  *internet.EUIFormat
	within []netip.Prefix
}

func recordedFormats(t *testing.T) recorded {
	t.Helper()
	c := &calls{}
	r := recorded{c: c}
	var err error
	if r.v4, err = internet.NewIPv4AddressFormat(internet.IPv4AddressOptions{Within: []netip.Prefix{prefix("10.0.0.0/8")},
		ReadRefusal: v4Read{c}, WriteRefusal: v4Write{c}}); err != nil {
		t.Fatal(err)
	}
	if r.v6, err = internet.NewIPv6AddressFormat(internet.IPv6AddressOptions{Excluding: []netip.Prefix{prefix("2001:db8::/32")},
		ReadRefusal: v6Read{c}, WriteRefusal: v6Write{c}}); err != nil {
		t.Fatal(err)
	}
	if r.n4, err = internet.NewIPv4NetworkFormat(internet.IPv4NetworkOptions{MinPrefix: new(int64(8)), MaxPrefix: new(int64(24)),
		Within: []netip.Prefix{prefix("10.0.0.0/8")}, ReadRefusal: n4Read{c}, WriteRefusal: n4Write{c}}); err != nil {
		t.Fatal(err)
	}
	if r.n6, err = internet.NewIPv6NetworkFormat(internet.IPv6NetworkOptions{MaxPrefix: new(int64(64)),
		Excluding: []netip.Prefix{prefix("2001:db8::/32")}, ReadRefusal: n6Read{c}, WriteRefusal: n6Write{c}}); err != nil {
		t.Fatal(err)
	}
	if r.eui, err = internet.NewEUIFormat(internet.EUIOptions{ReadRefusal: euiRead{c}, WriteRefusal: euiWrite{c}}); err != nil {
		t.Fatal(err)
	}
	if r.eui64, err = internet.NewEUIFormat(internet.EUIOptions{Width: internet.EUI64, ReadRefusal: euiRead{c},
		WriteRefusal: euiWrite{c}}); err != nil {
		t.Fatal(err)
	}
	return r
}

func addr(s string) netip.Addr { return netip.MustParseAddr(s) }

// A caller's refusal is handed what the shape says, and its error is what the read or the write
// returns, unwrapped: a read's the text given and its range, and an index from the text's start; a
// write's the text it would write, never the value, and nothing of a value that has no text.
func TestACallersRefusalIsHandedWhatItSays(t *testing.T) {
	r := recordedFormats(t)
	err2 := func(_ any, err error) error { return err }
	for _, tc := range []struct {
		name string
		call func() error
		want string
	}{
		{"IPv4 Parse", func() error { return err2(r.v4.Parse("1.2.3")) }, `read Syntax "1.2.3" 0 5 UNEXPECTED_END 5`},
		{"IPv4 ParseRange", func() error { return err2(r.v4.ParseRange("xx01.2.3.4yy", 2, 10)) }, `read Syntax "xx01.2.3.4yy" 2 10 LEADING_ZERO 3`},
		{"IPv4 ParseBytes", func() error { return err2(r.v4.ParseBytes([]byte("xx11.2.3.4yy"), 2, 10)) }, `read Constraint "xx11.2.3.4" 2 10 WITHIN`},
		{"IPv4 ParseString", func() error { return err2(r.v4.ParseStringRange("a1.2.3.4", 1, 8)) }, `read Constraint "a1.2.3.4" 1 8 WITHIN`},
		{"IPv4 value", func() error {
			return err2(internet.ParseIPv4AddressValueRange(r.v4, "a1.2.3.4", 1, 8, func(uint32) int { return 0 }))
		},
			`read Constraint "a1.2.3.4" 1 8 WITHIN`},
		{"IPv4 Append", func() error { return err2(r.v4.Append(nil, addr("11.1.1.1"))) }, `write Constraint "11.1.1.1" WITHIN`},
		{"IPv4 Append of IPv6", func() error { return err2(r.v4.Append(nil, addr("::1"))) }, `write Syntax "::1" UNEXPECTED_CHARACTER 0`},
		{"IPv4 Append of zero", func() error { return err2(r.v4.Append(nil, netip.Addr{})) }, `write Unwritable ZERO_ADDRESS`},
		{"IPv4 Append of a zone", func() error { return err2(r.v4.Append(nil, addr("fe80::1%eth0"))) }, `write Unwritable SCOPED_ADDRESS`},
		{"IPv4 AppendBits", func() error { return err2(r.v4.AppendBits(nil, 0x0b000001)) }, `write Constraint "11.0.0.1" WITHIN`},
		{"IPv4 AppendString", func() error { return err2(r.v4.AppendString(nil, "1.2.3.4.")) }, `write Syntax "1.2.3.4." OCTET_COUNT 7`},
		{"IPv6 Parse", func() error { return err2(r.v6.Parse("1::2::3")) }, `read Syntax "1::2::3" 0 7 SECOND_COMPRESSION 5`},
		{"IPv6 ParseRange", func() error { return err2(r.v6.ParseRange("x2001:db8::1", 1, 12)) }, `read Constraint "x2001:db8::1" 1 12 EXCLUDING`},
		{"IPv6 ParseRange, syntax", func() error { return err2(r.v6.ParseRange("xx1::2::3", 2, 9)) }, `read Syntax "xx1::2::3" 2 9 SECOND_COMPRESSION 7`},
		{"IPv6 Append", func() error { return err2(r.v6.Append(nil, addr("2001:db8::1"))) }, `write Constraint "2001:db8::1" EXCLUDING`},
		{"IPv6 Append of a zone", func() error { return err2(r.v6.Append(nil, addr("fe80::1%eth0"))) }, `write Unwritable SCOPED_ADDRESS`},
		{"IPv6 Append of IPv4", func() error { return err2(r.v6.Append(nil, addr("1.2.3.4"))) }, `write Syntax "1.2.3.4" GROUP_COUNT 1`},
		{"network HostBits", func() error { return err2(r.n4.Parse("10.0.0.1/8")) }, `read HostBits "10.0.0.1/8" 0 10 8`},
		{"network Bound", func() error { return err2(r.n4.ParseRange("x10.0.0.0/7", 1, 11)) }, `read Bound "x10.0.0.0/7" 1 11 MIN_PREFIX 7 8`},
		{"network MaxPrefix", func() error { return err2(r.n4.Parse("10.0.0.0/25")) }, `read Bound "10.0.0.0/25" 0 11 MAX_PREFIX 25 24`},
		{"network Within", func() error { return err2(r.n4.Parse("11.0.0.0/8")) }, `read Constraint "11.0.0.0/8" 0 10 WITHIN`},
		{"network Syntax", func() error { return err2(r.n4.ParseBytes([]byte("1.2.3.4/33"), 0, 10)) }, `read Syntax "1.2.3.4/33" 0 10 PREFIX_ABOVE_WIDTH 8`},
		{"network Append HostBits", func() error { return err2(r.n4.Append(nil, netip.PrefixFrom(addr("10.0.0.1"), 8))) }, `write HostBits "10.0.0.1/8" 8`},
		{"network AppendBits Bound", func() error { return err2(r.n4.AppendBits(nil, 0x0a000000, 30)) }, `write Bound "10.0.0.0/30" MAX_PREFIX 30 24`},
		{"network Append of a length", func() error { return err2(r.n4.AppendBits(nil, 0, 33)) }, `write Unwritable PREFIX_LENGTH`},
		{"network Append of zero", func() error { return err2(r.n6.Append(nil, netip.Prefix{})) }, `write Unwritable ZERO_ADDRESS`},
		{"IPv6 network Bound", func() error { return err2(r.n6.Parse("::/65")) }, `read Bound "::/65" 0 5 MAX_PREFIX 65 64`},
		{"IPv6 network Append of IPv4", func() error { return err2(r.n6.Append(nil, prefix("1.2.3.0/24"))) }, `write Syntax "1.2.3.0/24" ADDRESS 1`},
		{"IPv6 network AppendString", func() error { return err2(r.n6.AppendString(nil, "2001:db8::/48")) }, `write Constraint "2001:db8::/48" EXCLUDING`},
		{"EUI Parse", func() error { return err2(r.eui.Parse("00-00-00-00-00")) }, `read Syntax "00-00-00-00-00" 0 14 0 LENGTH 14`},
		{"EUI ParseUint64Range", func() error { return err2(r.eui64.ParseUint64Range("x00:00", 1, 6)) }, `read Syntax "x00:00" 1 6 1 LENGTH 6`},
		{"EUI Append", func() error { return err2(r.eui.Append(nil, make([]byte, 8))) }, `write Unwritable 0 EUI_WIDTH`},
		{"EUI AppendUint64", func() error { return err2(r.eui.AppendUint64(nil, 1<<48)) }, `write Unwritable 0 EUI_WIDTH`},
		{"EUI AppendString", func() error { return err2(r.eui64.AppendString(nil, "00-00-00-00-00-00")) }, `write Syntax "00-00-00-00-00-00" 1 LENGTH 17`},
	} {
		r.c.got = nil
		if err := tc.call(); err != errOwn || len(r.c.got) != 1 || r.c.got[0] != tc.want {
			t.Errorf("%s: %v, handed %q, want %q", tc.name, err, r.c.got, tc.want)
		}
	}
}

// An address with a zone is unwritable to either family's format, by the library's own error,
// SCOPED_ADDRESS, and not refused as the other family's text: no text of either format spells a
// zone.
func TestAZonedAddressIsUnwritableToEitherFamily(t *testing.T) {
	zoned := addr("fe80::1%eth0")
	for _, tc := range []struct {
		name     string
		append   func() ([]byte, error)
		writable bool
	}{
		{"IPv4", func() ([]byte, error) { return internet.StandardIPv4Address.Append([]byte("x"), zoned) },
			internet.StandardIPv4Address.Writable(zoned)},
		{"IPv6", func() ([]byte, error) { return internet.StandardIPv6Address.Append([]byte("x"), zoned) },
			internet.StandardIPv6Address.Writable(zoned)},
	} {
		out, err := tc.append()
		var te *internet.TextError
		if !errors.As(err, &te) || te.Reason != internet.TextReasonScopedAddress || string(out) != "x" {
			t.Errorf("%s: %q, %v, want x and a *TextError of SCOPED_ADDRESS", tc.name, out, err)
		}
		if tc.writable {
			t.Errorf("%s: Writable of a zoned address is true", tc.name)
		}
	}
}

// The quiet reads and the checks call no refusal, and neither does a read or a write that
// succeeds.
func TestTheQuietReadsCallNoRefusal(t *testing.T) {
	r := recordedFormats(t)
	for _, text := range []string{"", "1.2.3", "11.1.1.1", "10.0.0.1/8", "10.0.0.0/7", "1::2::3", "2001:db8::1",
		"2001:db8::/48", "00-00", "00:00:00:00:00:00:00:00", "\xff", "\u00e9"} {
		b := []byte(text)
		n := len(text)
		r.v4.TryParse(text)
		r.v4.TryParseRange(text, 0, n)
		r.v4.TryParseBytes(b, 0, n)
		r.v4.TryParseString(text)
		r.v4.TryParseStringRange(text, 0, n)
		r.v4.TryParseStringBytes(b, 0, n)
		r.v4.Valid(text)
		r.v4.ValidRange(text, 0, n)
		r.v4.ValidBytes(b, 0, n)
		r.v4.WritableString(text)
		internet.TryParseIPv4AddressValue(r.v4, text, func(uint32) int { return 0 })
		internet.TryParseIPv4AddressValueRange(r.v4, text, 0, n, func(uint32) int { return 0 })
		internet.TryParseIPv4AddressValueBytes(r.v4, b, 0, n, func(uint32) int { return 0 })
		r.v6.TryParse(text)
		r.v6.TryParseBytes(b, 0, n)
		r.v6.Valid(text)
		r.v6.WritableString(text)
		internet.TryParseIPv6AddressValue(r.v6, text, func(uint64, uint64) int { return 0 })
		r.n4.TryParse(text)
		r.n4.TryParseRange(text, 0, n)
		r.n4.TryParseStringBytes(b, 0, n)
		r.n4.Valid(text)
		r.n4.WritableString(text)
		internet.TryParseIPv4NetworkValue(r.n4, text, func(uint32, int) int { return 0 })
		r.n6.TryParse(text)
		r.n6.ValidBytes(b, 0, n)
		internet.TryParseIPv6NetworkValueRange(r.n6, text, 0, n, func(uint64, uint64, int) int { return 0 })
		r.eui.TryParse(text)
		r.eui.TryParseUint64(text)
		r.eui.TryParseUint64Range(text, 0, n)
		r.eui.TryParseUint64Bytes(b, 0, n)
		r.eui64.Valid(text)
		internet.TryParseEUIValue(r.eui64, text, func(uint64) int { return 0 })
	}
	for _, a := range []netip.Addr{{}, addr("11.1.1.1"), addr("::1"), addr("fe80::1%x"), addr("2001:db8::1")} {
		r.v4.Writable(a)
		r.v6.Writable(a)
	}
	r.v4.WritableBits(1)
	r.v6.WritableBits(0x20010db800000000, 1)
	for _, p := range []netip.Prefix{{}, prefix("10.0.0.0/7"), netip.PrefixFrom(addr("10.0.0.1"), 8), prefix("::/0"),
		netip.PrefixFrom(addr("1.2.3.4"), 33)} {
		r.n4.Writable(p)
		r.n6.Writable(p)
	}
	r.n4.WritableBits(0, 33)
	r.n6.WritableBits(0, 0, 65)
	r.eui.Writable(nil)
	r.eui.WritableUint64(1 << 50)
	if _, err := r.v4.Parse("10.1.2.3"); err != nil {
		t.Fatal(err)
	}
	if _, err := r.n6.AppendBits(nil, 0x2002<<48, 0, 64); err != nil {
		t.Fatal(err)
	}
	if _, err := r.eui64.AppendUint64(nil, 1<<63); err != nil {
		t.Fatal(err)
	}
	if len(r.c.got) != 0 {
		t.Errorf("a refusal was called: %q", r.c.got)
	}
}

// nilRefusal answers nil, which is the caller's fault.
type nilRefusal struct{}

func (nilRefusal) Syntax(string, int, int, *internet.IPv4NetworkFormat, internet.Reason, int) error {
	return nil
}

func (nilRefusal) Constraint(string, int, int, *internet.IPv4NetworkFormat, internet.Constraint) error {
	return nil
}

func (nilRefusal) HostBits(string, int, int, *internet.IPv4NetworkFormat, int64) error { return nil }

func (nilRefusal) Bound(string, int, int, *internet.IPv4NetworkFormat, internet.Constraint, int64, int64) error {
	return nil
}

type nilWrite struct{}

func (nilWrite) Syntax(string, *internet.EUIFormat, internet.Reason, int) error { return nil }

func (nilWrite) Unwritable(*internet.EUIFormat, internet.TextReason) error { return nil }

// A refusal that answers a nil error panics, naming its method: a nil error would be a success.
func TestARefusalThatAnswersNilPanics(t *testing.T) {
	f, err := internet.NewIPv4NetworkFormat(internet.IPv4NetworkOptions{MaxPrefix: new(int64(24)),
		Excluding: []netip.Prefix{prefix("192.0.2.0/24")}, ReadRefusal: nilRefusal{}})
	if err != nil {
		t.Fatal(err)
	}
	e, err := internet.NewEUIFormat(internet.EUIOptions{WriteRefusal: nilWrite{}})
	if err != nil {
		t.Fatal(err)
	}
	for name, tc := range map[string]struct {
		call func()
		want string
	}{
		"Syntax":     {func() { f.Parse("a") }, "internet: the IPv4NetworkReadRefusal's Syntax answered a nil error"},
		"Constraint": {func() { f.Parse("192.0.2.0/24") }, "internet: the IPv4NetworkReadRefusal's Constraint answered a nil error"},
		"HostBits":   {func() { f.Parse("1.0.0.1/8") }, "internet: the IPv4NetworkReadRefusal's HostBits answered a nil error"},
		"Bound":      {func() { f.Parse("1.0.0.0/25") }, "internet: the IPv4NetworkReadRefusal's Bound answered a nil error"},
		"Unwritable": {func() { e.Append(nil, nil) }, "internet: the EUIWriteRefusal's Unwritable answered a nil error"},
		"write Syntax": {func() { e.AppendString(nil, "x") },
			"internet: the EUIWriteRefusal's Syntax answered a nil error"},
		"no refusal": {func() { f.Parse("1.0.0.0/8") }, ""},
	} {
		func() {
			defer func() {
				if got := recover(); tc.want != "" && fmt.Sprint(got) != tc.want || tc.want == "" && got != nil {
					t.Errorf("%s: %v, want %q", name, got, tc.want)
				}
			}()
			tc.call()
		}()
	}
}

// The zero format reads and writes nothing: each of its methods panics, naming the constructor.
func TestTheZeroFormatPanics(t *testing.T) {
	for name, tc := range map[string]struct {
		call func()
		want string
	}{
		"IPv4AddressFormat": {func() { new(internet.IPv4AddressFormat).Valid("1.2.3.4") }, "NewIPv4AddressFormat"},
		"IPv6AddressFormat": {func() { new(internet.IPv6AddressFormat).Append(nil, addr("::")) }, "NewIPv6AddressFormat"},
		"IPv4NetworkFormat": {func() { new(internet.IPv4NetworkFormat).MinPrefix() }, "NewIPv4NetworkFormat"},
		"IPv6NetworkFormat": {func() { new(internet.IPv6NetworkFormat).Writable(prefix("::/0")) }, "NewIPv6NetworkFormat"},
		"EUIFormat":         {func() { new(internet.EUIFormat).Width() }, "NewEUIFormat"},
		"EUIFormat writes":  {func() { new(internet.EUIFormat).AppendString(nil, "x") }, "NewEUIFormat"},
		"HostNameFormat":    {func() { new(internet.HostNameFormat).Parse("a") }, "NewHostNameFormat"},
		"HostFormat":        {func() { new(internet.HostFormat).AppendIPv4Bits(nil, 0) }, "NewHostFormat"},
		"HostPortFormat":    {func() { new(internet.HostPortFormat).MaxPort() }, "NewHostPortFormat"},
		"MailboxFormat":     {func() { new(internet.MailboxFormat).Writable(internet.Mailbox{}) }, "NewMailboxFormat"},
		"IRIFormat":         {func() { new(internet.IRIFormat).Grammar() }, "NewIRIFormat"},
		"IRIFormat reads":   {func() { new(internet.IRIFormat).ValidBytes(nil, 0, 0) }, "NewIRIFormat"},
		"URITemplateFormat": {func() { new(internet.URITemplateFormat).AppendString(nil, "") }, "NewURITemplateFormat"},
	} {
		func() {
			defer func() {
				want := "internet: the zero format reads and writes nothing; " + tc.want + " makes one"
				if got := recover(); fmt.Sprint(got) != want {
					t.Errorf("%s: %v, want %q", name, got, want)
				}
			}()
			tc.call()
		}()
	}
}

// Options that no format holds are refused with an *OptionError, and no format beside it.
func TestOptionsThatNoFormatHolds(t *testing.T) {
	var oe *internet.OptionError
	for want, call := range map[string]func() (any, error){
		"Within": func() (any, error) {
			return internet.NewIPv6AddressFormat(internet.IPv6AddressOptions{Within: []netip.Prefix{prefix("1.0.0.0/8")}})
		},
		"Excluding": func() (any, error) {
			return internet.NewIPv4AddressFormat(internet.IPv4AddressOptions{Excluding: []netip.Prefix{{}}})
		},
		"MinPrefix": func() (any, error) {
			return internet.NewIPv4NetworkFormat(internet.IPv4NetworkOptions{MinPrefix: new(int64(-1))})
		},
		"MaxPrefix": func() (any, error) {
			return internet.NewIPv6NetworkFormat(internet.IPv6NetworkOptions{MaxPrefix: new(int64(129))})
		},
		"Width":   func() (any, error) { return internet.NewEUIFormat(internet.EUIOptions{Width: 2}) },
		"Grammar": func() (any, error) { return internet.NewIRIFormat(internet.IRIOptions{Grammar: 2}) },
		"Schemes": func() (any, error) { return internet.NewIRIFormat(internet.IRIOptions{Schemes: []string{}}) },
		"MaxLevel": func() (any, error) {
			return internet.NewURITemplateFormat(internet.URITemplateOptions{MaxLevel: new(5)})
		},
	} {
		f, err := call()
		if !errors.As(err, &oe) || oe.Option != want || !strings.HasPrefix(err.Error(), "internet: ") {
			t.Errorf("%s: %v", want, err)
		}
		if fmt.Sprint(f) != "<nil>" {
			t.Errorf("%s: a format beside the error", want)
		}
	}
	if _, err := internet.NewIPv4NetworkFormat(internet.IPv4NetworkOptions{MinPrefix: new(int64(20)), MaxPrefix: new(int64(10))}); err == nil {
		t.Error("MinPrefix above MaxPrefix is held")
	}
}

// The accessors answer what holds in the format, the defaults among it, and a format made again
// from them reads and writes as the first does.
func TestTheAccessorsMakeTheFormatAgain(t *testing.T) {
	rnd := rand.New(rand.NewPCG(4291, 4632))
	for _, o := range []internet.IPv4NetworkOptions{
		{}, {MinPrefix: new(int64(8))}, {MaxPrefix: new(int64(24)), Within: []netip.Prefix{prefix("10.0.0.0/8")}},
		{Excluding: []netip.Prefix{prefix("192.0.2.0/24"), prefix("10.0.0.0/8")}},
	} {
		f, err := internet.NewIPv4NetworkFormat(o)
		if err != nil {
			t.Fatal(err)
		}
		lo, _ := f.MinPrefix()
		hi, _ := f.MaxPrefix()
		within, _ := f.Within()
		excluding, _ := f.Excluding()
		again, err := internet.NewIPv4NetworkFormat(internet.IPv4NetworkOptions{MinPrefix: &lo, MaxPrefix: &hi,
			Within: within, Excluding: excluding})
		if err != nil {
			t.Fatal(err)
		}
		for range 2000 {
			text := fmt.Sprintf("%d.%d.0.0/%d", rnd.IntN(16)*16, rnd.IntN(4), rnd.IntN(34))
			_, err1 := f.Parse(text)
			_, err2 := again.Parse(text)
			w1, werr1 := f.AppendString(nil, text)
			w2, werr2 := again.AppendString(nil, text)
			if fmt.Sprint(err1) != fmt.Sprint(err2) || string(w1) != string(w2) || fmt.Sprint(werr1) != fmt.Sprint(werr2) {
				t.Fatalf("%q: %v and %v", text, err1, err2)
			}
		}
	}
	if lo, ok := internet.StandardIPv6Network.MinPrefix(); ok || lo != 0 {
		t.Errorf("MinPrefix of no option: %d, %v", lo, ok)
	}
	if internet.StandardEUI.Width() != internet.EUI48 || internet.StandardEUI64.Width() != internet.EUI64 {
		t.Error("the standard EUI formats' widths")
	}
}

// The write rule: what a format writes, its read reads back as the same value, and what its read
// would refuse of the text it would write, the write refuses for the same reason at the same index,
// or for the same constraint. A refused write leaves the destination as it was, to its capacity.
// A value that no text spells is refused as a *TextError.
func TestTheWriteRule(t *testing.T) {
	rnd := rand.New(rand.NewPCG(5952, 9542))
	v4s := []*internet.IPv4AddressFormat{internet.StandardIPv4Address,
		must(internet.NewIPv4AddressFormat(internet.IPv4AddressOptions{Within: []netip.Prefix{prefix("10.0.0.0/8")},
			Excluding: []netip.Prefix{prefix("10.1.0.0/16")}}))}
	v6s := []*internet.IPv6AddressFormat{internet.StandardIPv6Address,
		must(internet.NewIPv6AddressFormat(internet.IPv6AddressOptions{Excluding: []netip.Prefix{prefix("::ffff:0:0/96")}}))}
	n4s := []*internet.IPv4NetworkFormat{internet.StandardIPv4Network,
		must(internet.NewIPv4NetworkFormat(internet.IPv4NetworkOptions{MinPrefix: new(int64(4)), MaxPrefix: new(int64(20)),
			Excluding: []netip.Prefix{prefix("128.0.0.0/2")}}))}
	n6s := []*internet.IPv6NetworkFormat{internet.StandardIPv6Network,
		must(internet.NewIPv6NetworkFormat(internet.IPv6NetworkOptions{MaxPrefix: new(int64(64)),
			Within: []netip.Prefix{prefix("2000::/3")}}))}
	someAddr := func() netip.Addr {
		var o [16]byte
		for i := range o {
			if rnd.IntN(3) > 0 {
				o[i] = byte(rnd.IntN(256))
			}
		}
		switch rnd.IntN(6) {
		case 0:
			return netip.Addr{}
		case 1, 2:
			return netip.AddrFrom4([4]byte(o[:4]))
		case 3:
			o[10], o[11] = 0xff, 0xff
			copy(o[:10], make([]byte, 10))
		case 4:
			return netip.AddrFrom16(o).WithZone("z")
		}
		return netip.AddrFrom16(o)
	}
	written, refused := 0, 0
	dst := make([]byte, 2, 80)
	check := func(what string, out []byte, err error, writable bool, read func(string) (any, error), v any,
		again func() ([]byte, error)) {
		if err != nil {
			refused++
			if string(out) != "ab" || len(out) != 2 || string(dst[:80][2:]) != strings.Repeat("z", 78) {
				t.Fatalf("%s %v: a refused write wrote %q", what, v, dst[:80])
			}
			if writable {
				t.Fatalf("%s %v: refused, and writable", what, v)
			}
			var te *internet.TextError
			if errors.As(err, &te) {
				return
			}
			// The read of the value's own text refuses it alike.
			text := fmt.Sprint(v)
			if _, rerr := read(text); fmt.Sprint(rerr) != fmt.Sprint(err) {
				t.Fatalf("%s %v: the write refuses with %v, the read of %+q with %v", what, v, err, text, rerr)
			}
			return
		}
		written++
		if !writable {
			t.Fatalf("%s %v: written, and not writable", what, v)
		}
		text := string(out[2:])
		back, rerr := read(text)
		if rerr != nil || fmt.Sprint(back) != fmt.Sprint(v) {
			t.Fatalf("%s %v: written %q, read back %v, %v", what, v, text, back, rerr)
		}
		if same, err := again(); err != nil || string(same) != text {
			t.Fatalf("%s %q: AppendString %q, %v", what, text, same, err)
		}
	}
	reset := func() []byte {
		dst = dst[:2]
		copy(dst, "ab")
		copy(dst[2:80], strings.Repeat("z", 78))
		return dst
	}
	for range 25000 {
		a := someAddr()
		for _, f := range v4s {
			out, err := f.Append(reset(), a)
			check("IPv4", out, err, f.Writable(a), func(s string) (any, error) { return f.Parse(s) }, a,
				func() ([]byte, error) { return f.AppendString(nil, string(out[2:])) })
		}
		for _, f := range v6s {
			out, err := f.Append(reset(), a)
			check("IPv6", out, err, f.Writable(a), func(s string) (any, error) { return f.Parse(s) }, a,
				func() ([]byte, error) { return f.AppendString(nil, string(out[2:])) })
		}
		p := netip.PrefixFrom(a, rnd.IntN(140)-4)
		if rnd.IntN(2) == 0 {
			p = p.Masked()
		}
		if !p.IsValid() && a.IsValid() && rnd.IntN(2) == 0 {
			p = netip.PrefixFrom(a.WithZone(""), rnd.IntN(33))
		}
		for _, f := range n4s {
			out, err := f.Append(reset(), p)
			check("IPv4 network", out, err, f.Writable(p), func(s string) (any, error) { return f.Parse(s) }, p,
				func() ([]byte, error) { return f.AppendString(nil, string(out[2:])) })
		}
		for _, f := range n6s {
			out, err := f.Append(reset(), p)
			check("IPv6 network", out, err, f.Writable(p), func(s string) (any, error) { return f.Parse(s) }, p,
				func() ([]byte, error) { return f.AppendString(nil, string(out[2:])) })
		}
	}
	for range 20000 {
		eui := rnd.Uint64() >> (rnd.IntN(2) * 16)
		for _, f := range []*internet.EUIFormat{internet.StandardEUI, internet.StandardEUI64} {
			out, err := f.AppendUint64(reset(), eui)
			check("EUI", out, err, f.WritableUint64(eui), func(s string) (any, error) { return f.ParseUint64(s) }, eui,
				func() ([]byte, error) { return f.AppendString(nil, string(out[2:])) })
		}
	}
	if written < 20000 || refused < 20000 {
		t.Errorf("%d written and %d refused: the values ask too little", written, refused)
	}
}

// The parts of a value write as the value does, and a read by the value function hands the parts
// that the write by parts takes.
func TestThePartsWriteAsTheValue(t *testing.T) {
	rnd := rand.New(rand.NewPCG(9542, 3986))
	for range 5000 {
		bits := rnd.Uint32()
		w1, e1 := internet.StandardIPv4Address.AppendBits(nil, bits)
		got, err := internet.ParseIPv4AddressValue(internet.StandardIPv4Address, string(w1), func(b uint32) uint32 { return b })
		if e1 != nil || err != nil || got != bits {
			t.Fatalf("%08x: %+q %v, %08x %v", bits, w1, e1, got, err)
		}
		high, low := rnd.Uint64(), rnd.Uint64()
		w2, e2 := internet.StandardIPv6Address.AppendBits(nil, high, low)
		h, l := uint64(0), uint64(0)
		_, err = internet.ParseIPv6AddressValue(internet.StandardIPv6Address, string(w2), func(a, b uint64) int { h, l = a, b; return 0 })
		if e2 != nil || err != nil || h != high || l != low {
			t.Fatalf("%x %x: %+q %v", high, low, w2, err)
		}
		n := rnd.IntN(33)
		masked := bits &^ (uint32(1<<(32-n)) - 1)
		if n == 0 {
			masked = 0
		}
		w3, e3 := internet.StandardIPv4Network.AppendBits(nil, masked, n)
		var gb uint32
		var gn int
		_, err = internet.ParseIPv4NetworkValue(internet.StandardIPv4Network, string(w3), func(b uint32, k int) int { gb, gn = b, k; return 0 })
		if e3 != nil || err != nil || gb != masked || gn != n {
			t.Fatalf("%08x/%d: %+q %v %v", masked, n, w3, e3, err)
		}
		k := rnd.IntN(129)
		ph, pl := high, low
		switch {
		case k <= 64:
			pl = 0
			if k < 64 {
				ph &^= uint64(1)<<(64-k) - 1
			}
			if k == 0 {
				ph = 0
			}
		default:
			if k < 128 {
				pl &^= uint64(1)<<(128-k) - 1
			}
		}
		w4, e4 := internet.StandardIPv6Network.AppendBits(nil, ph, pl, k)
		var gh, gl uint64
		var gk int
		_, err = internet.ParseIPv6NetworkValue(internet.StandardIPv6Network, string(w4), func(a, b uint64, m int) int { gh, gl, gk = a, b, m; return 0 })
		if e4 != nil || err != nil || gh != ph || gl != pl || gk != k {
			t.Fatalf("%x %x/%d: %+q %v %v", ph, pl, k, w4, e4, err)
		}
		eui := rnd.Uint64()
		w5, e5 := internet.StandardEUI64.AppendUint64(nil, eui)
		g5, err := internet.StandardEUI64.ParseUint64(string(w5))
		if e5 != nil || err != nil || g5 != eui {
			t.Fatalf("%x: %+q %v %v", eui, w5, e5, err)
		}
		o, _ := internet.StandardEUI64.Parse(string(w5))
		if w6, err := internet.StandardEUI64.Append(nil, o); err != nil || string(w6) != string(w5) {
			t.Fatalf("%x: %q, %v", eui, w6, err)
		}
		short := eui >> 16
		w7, e7 := internet.StandardEUI.AppendUint64(nil, short)
		g7, err := internet.ParseEUIValue(internet.StandardEUI, string(w7), func(e uint64) uint64 { return e })
		if e7 != nil || err != nil || g7 != short {
			t.Fatalf("%x: %+q %v %v", short, w7, e7, err)
		}
	}
}

func must[F any](f *F, err error) *F {
	if err != nil {
		panic(err)
	}
	return f
}

type nameRead struct{ *calls }

func (r nameRead) Syntax(text string, from, to int, _ *internet.HostNameFormat, reason internet.Reason, i int) error {
	return r.add("read Syntax %+q %d %d %s %d", text, from, to, reason, i)
}

type nameWrite struct{ *calls }

func (w nameWrite) Syntax(text string, _ *internet.HostNameFormat, reason internet.Reason, i int) error {
	return w.add("write Syntax %+q %s %d", text, reason, i)
}

type hostRead struct{ *calls }

func (r hostRead) Syntax(text string, from, to int, _ *internet.HostFormat, reason internet.Reason, i int) error {
	return r.add("read Syntax %+q %d %d %s %d", text, from, to, reason, i)
}

type hostWrite struct{ *calls }

func (w hostWrite) Syntax(text string, _ *internet.HostFormat, reason internet.Reason, i int) error {
	return w.add("write Syntax %+q %s %d", text, reason, i)
}

type portRead struct{ *calls }

func (r portRead) Syntax(text string, from, to int, _ *internet.HostPortFormat, reason internet.Reason, i int,
	host internet.Reason) error {
	return r.add("read Syntax %+q %d %d %s %d %q", text, from, to, reason, i, host)
}

func (r portRead) Bound(text string, from, to int, _ *internet.HostPortFormat, c internet.Constraint, port, bound int) error {
	return r.add("read Bound %+q %d %d %s %d %d", text, from, to, c, port, bound)
}

type portWrite struct{ *calls }

func (w portWrite) Syntax(text string, _ *internet.HostPortFormat, reason internet.Reason, i int,
	host internet.Reason) error {
	return w.add("write Syntax %+q %s %d %q", text, reason, i, host)
}

func (w portWrite) Bound(text string, _ *internet.HostPortFormat, c internet.Constraint, port, bound int) error {
	return w.add("write Bound %+q %s %d %d", text, c, port, bound)
}

func (w portWrite) Unwritable(_ *internet.HostPortFormat, reason internet.TextReason) error {
	return w.add("write Unwritable %s", reason)
}

type boxRead struct{ *calls }

func (r boxRead) Syntax(text string, from, to int, _ *internet.MailboxFormat, reason internet.Reason, i int) error {
	return r.add("read Syntax %+q %d %d %s %d", text, from, to, reason, i)
}

func (r boxRead) Length(text string, from, to int, _ *internet.MailboxFormat, c internet.Constraint, count, bound int64) error {
	return r.add("read Length %+q %d %d %s %d %d", text, from, to, c, count, bound)
}

type boxWrite struct{ *calls }

func (w boxWrite) Syntax(text string, _ *internet.MailboxFormat, reason internet.Reason, i int) error {
	return w.add("write Syntax %+q %s %d", text, reason, i)
}

func (w boxWrite) Length(_ *internet.MailboxFormat, c internet.Constraint, count, bound int64) error {
	return w.add("write Length %s %d %d", c, count, bound)
}

// hostsRecorded are formats of hosts and mailboxes made with a recording refusal each way.
type hostsRecorded struct {
	c      *calls
	name   *internet.HostNameFormat
	host   *internet.HostFormat
	port   *internet.HostPortFormat
	noPort *internet.HostPortFormat
	box    *internet.MailboxFormat
}

func recordedHosts(t *testing.T) hostsRecorded {
	t.Helper()
	c := &calls{}
	return hostsRecorded{c: c,
		name: must(internet.NewHostNameFormat(internet.HostNameOptions{RefuseIDN: true, ReadRefusal: nameRead{c},
			WriteRefusal: nameWrite{c}})),
		host: must(internet.NewHostFormat(internet.HostOptions{ReadRefusal: hostRead{c}, WriteRefusal: hostWrite{c}})),
		port: must(internet.NewHostPortFormat(internet.HostPortOptions{RefuseIDN: true, RefuseNoPort: true,
			MinPort: new(80), MaxPort: new(8080), ReadRefusal: portRead{c}, WriteRefusal: portWrite{c}})),
		noPort: must(internet.NewHostPortFormat(internet.HostPortOptions{RefuseNoPort: true, ReadRefusal: portRead{c},
			WriteRefusal: portWrite{c}})),
		box: must(internet.NewMailboxFormat(internet.MailboxOptions{AllowDotAtomDomain: true, MinLength: new(int64(4)),
			MaxLength: new(int64(8)), ReadRefusal: boxRead{c}, WriteRefusal: boxWrite{c}})),
	}
}

// A caller's refusal of a host or a mailbox is handed what the shape says, as of an address.
func TestACallersRefusalOfAHostIsHandedWhatItSays(t *testing.T) {
	r := recordedHosts(t)
	err2 := func(_ any, err error) error { return err }
	idn, _ := internet.StandardHostName.Parse("b\u00fccher.example")
	idnPort, _ := internet.StandardHostPort.Parse("b\u00fccher.example:80")
	later, _ := internet.StandardHostName.Parse("a.xn--bcher-kva.de")
	laterPort, _ := internet.StandardHostPort.Parse("a.xn--bcher-kva.de:80")
	laterNoPort, _ := internet.StandardHostPort.Parse("a.xn--bcher-kva.de")
	idnNoPort, _ := internet.StandardHostPort.Parse("xn--bcher-kva.example")
	wide, _ := internet.NewMailboxFormat(internet.MailboxOptions{AllowDotAtomDomain: true, AllowInternationalized: true})
	long, _ := wide.Parse("\U0001F600@\U0001F600.\U0001F600\U0001F600\U0001F600\U0001F600\U0001F600")
	for _, tc := range []struct {
		name string
		call func() error
		want string
	}{
		{"name Parse", func() error { return err2(r.name.Parse("a..b")) }, `read Syntax "a..b" 0 4 EMPTY_LABEL 2`},
		{"name ParseRange", func() error { return err2(r.name.ParseRange("x\u00e9a_b", 3, 6)) }, `read Syntax "x\u00e9a_b" 3 6 LABEL_CHARACTER 4`},
		{"name ParseBytes", func() error { return err2(r.name.ParseBytes([]byte("xb\u00fccher.de"), 1, 11)) },
			`read Syntax "xb\u00fccher.de" 1 11 INTERNATIONALIZED_LABEL 1`},
		{"name value", func() error {
			return err2(internet.ParseHostNameValueRange(r.name, "xxn--bcher-kva.de", 1, 17, func(string, bool) int { return 0 }))
		}, `read Syntax "xxn--bcher-kva.de" 1 17 INTERNATIONALIZED_LABEL 1`},
		{"name ParseRange, a later label", func() error { return err2(r.name.ParseRange("xa.XN--bcher-kva.de", 1, 19)) },
			`read Syntax "xa.XN--bcher-kva.de" 1 19 INTERNATIONALIZED_LABEL 3`},
		{"name Append", func() error { return err2(r.name.Append(nil, idn)) }, `write Syntax "b\u00fccher.example" INTERNATIONALIZED_LABEL 0`},
		{"name Append, a later label", func() error { return err2(r.name.Append(nil, later)) },
			`write Syntax "a.b\u00fccher.de" INTERNATIONALIZED_LABEL 2`},
		{"name AppendString", func() error { return err2(r.name.AppendString(nil, "a.xn--bcher-kva.de")) },
			`write Syntax "a.xn--bcher-kva.de" INTERNATIONALIZED_LABEL 2`},
		{"name Append of zero", func() error { return err2(r.name.Append(nil, internet.HostName{})) }, `write Syntax "" EMPTY 0`},
		{"name AppendString", func() error { return err2(r.name.AppendString(nil, "a-")) }, `write Syntax "a-" LABEL_HYPHEN 1`},
		{"host Parse", func() error { return err2(r.host.ParseRange("x1.2.3.4.5", 1, 10)) }, `read Syntax "x1.2.3.4.5" 1 10 NOT_IPV4 8`},
		{"host Append of zero", func() error { return err2(r.host.Append(nil, internet.Host{})) }, `write Syntax "" EMPTY 0`},
		{"host AppendString", func() error { return err2(r.host.AppendString(nil, "[::1")) }, `write Syntax "[::1" NOT_IPV6 4`},
		{"port Parse", func() error { return err2(r.port.Parse("a:99999")) }, `read Syntax "a:99999" 0 7 PORT_RANGE 2 ""`},
		{"port no port", func() error { return err2(r.port.ParseRange("xa", 1, 2)) }, `read Syntax "xa" 1 2 MISSING_PORT 2 ""`},
		{"port empty port", func() error { return err2(r.port.ParseRange("xa:y", 1, 3)) }, `read Syntax "xa:y" 1 3 MISSING_PORT 3 ""`},
		{"port MinPort", func() error { return err2(r.port.ParseBytes([]byte("a:79"), 0, 4)) }, `read Bound "a:79" 0 4 MIN_PORT 79 80`},
		{"port MaxPort", func() error { return err2(r.port.Parse("[::1]:8081")) }, `read Bound "[::1]:8081" 0 10 MAX_PORT 8081 8080`},
		{"port IDN", func() error { return err2(r.port.ParseRange("xa.b\u00fccher.example:80", 1, 21)) },
			`read Syntax "xa.b\u00fccher.example:80" 1 21 HOST 3 "INTERNATIONALIZED_LABEL"`},
		{"port Append", func() error { return err2(r.port.Append(nil, idnPort)) }, `write Syntax "b\u00fccher.example:80" HOST 0 "INTERNATIONALIZED_LABEL"`},
		{"port Append, a later label", func() error { return err2(r.port.Append(nil, laterPort)) },
			`write Syntax "a.b\u00fccher.de:80" HOST 2 "INTERNATIONALIZED_LABEL"`},
		{"port Append, none", func() error { return err2(r.port.Append(nil, laterNoPort)) },
			`write Syntax "a.b\u00fccher.de" HOST 2 "INTERNATIONALIZED_LABEL"`},
		{"port Append of a U-label, none", func() error { return err2(r.noPort.Append(nil, idnNoPort)) },
			`write Syntax "b\u00fccher.example" MISSING_PORT 15 ""`},
		{"port AppendIPv6Bits, none", func() error { return err2(r.port.AppendIPv6Bits(nil, 0, 1, -1)) },
			`write Syntax "[::1]" MISSING_PORT 5 ""`},
		{"port AppendIPv6Bits", func() error { return err2(r.port.AppendIPv6Bits(nil, 0, 1, 9000)) }, `write Bound "[::1]:9000" MAX_PORT 9000 8080`},
		{"port AppendIPv4Bits, none", func() error { return err2(r.port.AppendIPv4Bits(nil, 0x7f000001, -1)) },
			`write Syntax "127.0.0.1" MISSING_PORT 9 ""`},
		{"port AppendIPv4Bits, past", func() error { return err2(r.port.AppendIPv4Bits(nil, 0, 65536)) }, `write Unwritable PORT`},
		{"port Append of zero", func() error { return err2(r.port.Append(nil, internet.HostPort{})) }, `write Syntax "" HOST 0 "EMPTY"`},
		{"mailbox Parse", func() error { return err2(r.box.Parse("a@b")) }, `read Length "a@b" 0 3 MIN_LENGTH 3 4`},
		{"mailbox ParseRange", func() error { return err2(r.box.ParseRange("x\U0001F600@b.cdefgh", 1, 13)) },
			`read Length "x\U0001f600@b.cdefgh" 1 13 MAX_LENGTH 9 8`},
		{"mailbox syntax", func() error { return err2(r.box.ParseBytes([]byte("xa.@bc"), 1, 6)) }, `read Syntax "xa.@bc" 1 6 EMPTY_ATOM 3`},
		{"mailbox Append", func() error { return err2(r.box.Append(nil, long)) }, `write Length MAX_LENGTH 9 8`},
		{"mailbox AppendString", func() error { return err2(r.box.AppendString(nil, "a@b@c")) }, `write Syntax "a@b@c" SECOND_AT 3`},
	} {
		r.c.got = nil
		if err := tc.call(); err != errOwn || len(r.c.got) != 1 || r.c.got[0] != tc.want {
			t.Errorf("%s: %v, handed %q, want %q", tc.name, err, r.c.got, tc.want)
		}
	}
}

// The quiet reads and the checks of a host or a mailbox call no refusal.
func TestTheQuietReadsOfAHostCallNoRefusal(t *testing.T) {
	r := recordedHosts(t)
	for _, text := range []string{"", "a..b", "b\u00fccher.example", "a:79", "a", "[::1]:9000", "a@b", "a@b.cdefghijk",
		"\xff", "x:99999"} {
		b, n := []byte(text), len(text)
		r.name.TryParse(text)
		r.name.TryParseBytes(b, 0, n)
		r.name.TryParseStringRange(text, 0, n)
		r.name.ValidBytes(b, 0, n)
		r.name.WritableString(text)
		internet.TryParseHostNameValue(r.name, text, func(string, bool) int { return 0 })
		r.host.TryParseRange(text, 0, n)
		r.host.Valid(text)
		internet.TryParseHostValueBytes(r.host, b, 0, n, func(string, bool) int { return 0 },
			func(uint32) int { return 0 }, func(uint64, uint64) int { return 0 })
		r.port.TryParse(text)
		r.port.TryParseStringBytes(b, 0, n)
		r.port.ValidRange(text, 0, n)
		internet.TryParseHostPortValue(r.port, text, func(string, bool, int) int { return 0 },
			func(uint32, int) int { return 0 }, func(uint64, uint64, int) int { return 0 })
		r.box.TryParse(text)
		r.box.TryParseBytes(b, 0, n)
		r.box.Valid(text)
		r.box.WritableString(text)
		internet.TryParseMailboxValueRange(r.box, text, 0, n, func(string, int) int { return 0 })
	}
	idn, _ := internet.StandardHostName.Parse("b\u00fccher.example")
	r.name.Writable(idn)
	r.name.Writable(internet.HostName{})
	r.host.Writable(internet.Host{})
	r.port.Writable(internet.HostPort{})
	r.port.WritableIPv4Bits(0, 70000)
	r.port.WritableIPv6Bits(0, 0, -1)
	r.box.Writable(internet.Mailbox{})
	if _, err := r.port.Parse("[::1]:80"); err != nil {
		t.Fatal(err)
	}
	if len(r.c.got) != 0 {
		t.Errorf("a refusal was called: %q", r.c.got)
	}
}

// The write rule of a host name, a host, a host and port and a mailbox: what a format writes it
// reads back as the same value, and a value its read would refuse in its text the write refuses
// alike.
func TestTheWriteRuleOfAHost(t *testing.T) {
	rnd := rand.New(rand.NewPCG(1123, 5890))
	names := []*internet.HostNameFormat{internet.StandardHostName,
		must(internet.NewHostNameFormat(internet.HostNameOptions{RefuseIDN: true}))}
	ports := []*internet.HostPortFormat{internet.StandardHostPort,
		must(internet.NewHostPortFormat(internet.HostPortOptions{RefuseIDN: true, RefuseNoPort: true, MinPort: new(100),
			MaxPort: new(30000)})),
		must(internet.NewHostPortFormat(internet.HostPortOptions{RefuseNoPort: true}))}
	boxes := []*internet.MailboxFormat{internet.StandardMailbox,
		must(internet.NewMailboxFormat(internet.MailboxOptions{AllowInternationalized: true})),
		must(internet.NewMailboxFormat(internet.MailboxOptions{AllowDotAtomDomain: true, MinLength: new(int64(5)),
			MaxLength: new(int64(12))}))}
	wide := must(internet.NewMailboxFormat(internet.MailboxOptions{AllowDotAtomDomain: true, AllowInternationalized: true,
		MaxLength: new(int64(8192))}))
	labels := []string{"a", "b9", "xn--bcher-kva", "b\u00fccher", "ex-ample", "\u05d0", "1", "\u0645\u0644"}
	someName := func() string {
		parts := make([]string, 1+rnd.IntN(3))
		for i := range parts {
			parts[i] = labels[rnd.IntN(len(labels))]
		}
		return strings.Join(parts, ".")
	}
	written, refused := 0, 0
	same := func(what string, v any, out []byte, err error, writable bool, back func(string) (any, error)) {
		if err != nil {
			refused++
			if writable {
				t.Fatalf("%s %v: refused, and writable", what, v)
			}
			if len(out) != 0 {
				t.Fatalf("%s %v: a refused write wrote %q", what, v, out)
			}
			return
		}
		written++
		if !writable {
			t.Fatalf("%s %v: written, and not writable", what, v)
		}
		got, rerr := back(string(out))
		if rerr != nil || fmt.Sprint(got) != fmt.Sprint(v) {
			t.Fatalf("%s %v: written %q, read back %v, %v", what, v, out, got, rerr)
		}
	}
	for range 3000 {
		n, err := internet.StandardHostName.Parse(someName())
		if err != nil {
			continue
		}
		for _, f := range names {
			out, err := f.Append(nil, n)
			same("name", n, out, err, f.Writable(n), func(s string) (any, error) { return f.Parse(s) })
			if err != nil {
				if _, rerr := f.Parse(n.Unicode()); !refusedAlike(err, rerr) {
					t.Fatalf("%v: the write refuses with %v, the read with %v", n, err, rerr)
				}
			}
		}
		h, _ := internet.HostOfName(n)
		if rnd.IntN(2) == 0 {
			h, _ = internet.HostOfAddr(addrOf6(rnd.Uint64(), rnd.Uint64()))
		}
		out, err := internet.StandardHost.Append(nil, h)
		same("host", h, out, err, internet.StandardHost.Writable(h),
			func(s string) (any, error) { return internet.StandardHost.Parse(s) })
		hp, _ := internet.NewHostPort(h, uint16(rnd.IntN(40000)))
		if rnd.IntN(3) == 0 {
			hp, _ = internet.NewHostNoPort(h)
		}
		for _, f := range ports {
			out, err := f.Append(nil, hp)
			same("host and port", hp, out, err, f.Writable(hp), func(s string) (any, error) { return f.Parse(s) })
			if err != nil {
				if _, rerr := f.Parse(hp.String()); !refusedAlike(err, rerr) {
					t.Fatalf("%v: the write refuses with %v, the read with %v", hp, err, rerr)
				}
			}
			port := rnd.IntN(70000) - 2
			bits := rnd.Uint32()
			out, err = f.AppendIPv4Bits(nil, bits, port)
			if (err == nil) != f.WritableIPv4Bits(bits, port) {
				t.Fatalf("%08x:%d: AppendIPv4Bits %v and WritableIPv4Bits disagree", bits, port, err)
			}
			if err == nil {
				if _, rerr := f.Parse(string(out)); rerr != nil {
					t.Fatalf("%q: %v", out, rerr)
				}
			} else if port >= -1 && port <= 65535 {
				text := hostPortText(netip.AddrFrom4([4]byte{byte(bits >> 24), byte(bits >> 16), byte(bits >> 8),
					byte(bits)}).String(), port)
				if _, rerr := f.Parse(text); !refusedAlike(err, rerr) {
					t.Fatalf("%q: AppendIPv4Bits refuses with %v, the read with %v", text, err, rerr)
				}
			}
			hi, lo := rnd.Uint64(), rnd.Uint64()
			out, err = f.AppendIPv6Bits(nil, hi, lo, port)
			if (err == nil) != f.WritableIPv6Bits(hi, lo, port) {
				t.Fatalf("%016x%016x:%d: AppendIPv6Bits %v and WritableIPv6Bits disagree", hi, lo, port, err)
			}
			if err == nil {
				if _, rerr := f.Parse(string(out)); rerr != nil {
					t.Fatalf("%q: %v", out, rerr)
				}
			} else if port >= -1 && port <= 65535 {
				text := hostPortText("["+addrOf6(hi, lo).String()+"]", port)
				if _, rerr := f.Parse(text); !refusedAlike(err, rerr) {
					t.Fatalf("%q: AppendIPv6Bits refuses with %v, the read with %v", text, err, rerr)
				}
			}
		}
		local := []string{"a", "\u00e9", "a.b", "a..b", "x"}[rnd.IntN(5)]
		box := local + "@" + n.Unicode()
		if rnd.IntN(4) == 0 {
			box = local + "@" + n.ASCII()
		}
		m, err := wide.Parse(box)
		if err != nil {
			continue
		}
		for _, f := range boxes {
			out, err := f.Append(nil, m)
			same("mailbox", m, out, err, f.Writable(m), func(s string) (any, error) { return f.Parse(s) })
			if _, rerr := f.Parse(m.String()); fmt.Sprint(rerr) != fmt.Sprint(err) {
				t.Fatalf("%v: the write refuses with %v, the read with %v", m, err, rerr)
			}
		}
	}
	if written < 3000 || refused < 3000 {
		t.Errorf("%d written and %d refused: the values ask too little", written, refused)
	}
}

// refusedAlike reports whether a write's refusal of a value is the read's of the text the write
// would make, whole: the same type, reason and index, and the same cause, with its own reason and
// index, all the way down.
func refusedAlike(write, read error) bool {
	if write == nil || read == nil {
		return write == nil && read == nil
	}
	if fmt.Sprintf("%T %v", write, write) != fmt.Sprintf("%T %v", read, read) {
		return false
	}
	return refusedAlike(errors.Unwrap(write), errors.Unwrap(read))
}

// hostPortText is a host's text and a port, -1 for none, as a host and port writes them.
func hostPortText(host string, port int) string {
	if port < 0 {
		return host
	}
	return host + ":" + strconv.Itoa(port)
}

type iriRead struct{ *calls }

func (r iriRead) Syntax(text string, from, to int, _ *internet.IRIFormat, reason internet.Reason, i int) error {
	return r.add("read Syntax %+q %d %d %s %d", text, from, to, reason, i)
}

func (r iriRead) Length(text string, from, to int, _ *internet.IRIFormat, c internet.Constraint, count, bound int64) error {
	return r.add("read Length %+q %d %d %s %d %d", text, from, to, c, count, bound)
}

func (r iriRead) Constraint(text string, from, to int, _ *internet.IRIFormat, c internet.Constraint, schemeEnd int) error {
	return r.add("read Constraint %+q %d %d %s %d", text, from, to, c, schemeEnd)
}

type iriWrite struct{ *calls }

func (w iriWrite) Syntax(text string, _ *internet.IRIFormat, reason internet.Reason, i int) error {
	return w.add("write Syntax %+q %s %d", text, reason, i)
}

func (w iriWrite) Length(_ *internet.IRIFormat, c internet.Constraint, count, bound int64) error {
	return w.add("write Length %s %d %d", c, count, bound)
}

func (w iriWrite) Constraint(text string, _ *internet.IRIFormat, c internet.Constraint, schemeEnd int) error {
	return w.add("write Constraint %+q %s %d", text, c, schemeEnd)
}

type tplRead struct{ *calls }

func (r tplRead) Syntax(text string, from, to int, _ *internet.URITemplateFormat, reason internet.Reason, i int) error {
	return r.add("read Syntax %+q %d %d %s %d", text, from, to, reason, i)
}

func (r tplRead) Length(text string, from, to int, _ *internet.URITemplateFormat, c internet.Constraint, count,
	bound int64) error {
	return r.add("read Length %+q %d %d %s %d %d", text, from, to, c, count, bound)
}

func (r tplRead) Bound(text string, from, to int, _ *internet.URITemplateFormat, c internet.Constraint, level,
	bound int) error {
	return r.add("read Bound %+q %d %d %s %d %d", text, from, to, c, level, bound)
}

type tplWrite struct{ *calls }

func (w tplWrite) Syntax(text string, _ *internet.URITemplateFormat, reason internet.Reason, i int) error {
	return w.add("write Syntax %+q %s %d", text, reason, i)
}

func (w tplWrite) Length(_ *internet.URITemplateFormat, c internet.Constraint, count, bound int64) error {
	return w.add("write Length %s %d %d", c, count, bound)
}

func (w tplWrite) Bound(text string, _ *internet.URITemplateFormat, c internet.Constraint, level, bound int) error {
	return w.add("write Bound %+q %s %d %d", text, c, level, bound)
}

// referencesRecorded are formats of references and templates made with a recording refusal each
// way.
type referencesRecorded struct {
	c   *calls
	uri *internet.IRIFormat
	iri *internet.IRIFormat
	tpl *internet.URITemplateFormat
}

func recordedReferences(t *testing.T) referencesRecorded {
	t.Helper()
	c := &calls{}
	return referencesRecorded{c: c,
		uri: must(internet.NewIRIFormat(internet.IRIOptions{Grammar: internet.GrammarURI, MaxLength: new(int64(12)),
			Schemes: []string{"http", "FTP"}, RefuseFragment: true, ReadRefusal: iriRead{c}, WriteRefusal: iriWrite{c}})),
		iri: must(internet.NewIRIFormat(internet.IRIOptions{MinLength: new(int64(4)), RefuseRelative: true,
			ReadRefusal: iriRead{c}, WriteRefusal: iriWrite{c}})),
		tpl: must(internet.NewURITemplateFormat(internet.URITemplateOptions{MinLength: new(int64(2)),
			MaxLength: new(int64(8)), MaxLevel: new(2), ReadRefusal: tplRead{c}, WriteRefusal: tplWrite{c}})),
	}
}

// A caller's refusal of a reference or a template is handed what the shape says, as of an address:
// a reference's scheme end an index into the text, and a length's count in code points.
func TestACallersRefusalOfAReferenceIsHandedWhatItSays(t *testing.T) {
	r := recordedReferences(t)
	err2 := func(_ any, err error) error { return err }
	wide, _ := internet.NewIRIFormat(internet.IRIOptions{MaxLength: new(int64(100))})
	rel, _ := wide.Parse("/a")
	long, _ := wide.Parse("http://\U0001F600\U0001F600.ex/")
	frag, _ := wide.Parse("ftp://a#b")
	level3, _ := internet.StandardURITemplate.Parse("{a,b}")
	for _, tc := range []struct {
		name string
		call func() error
		want string
	}{
		{"URI Parse, beyond ASCII", func() error { return err2(r.uri.Parse("a:b/\u00e9")) }, `read Syntax "a:b/\u00e9" 0 6 NON_ASCII 4`},
		{"URI ParseRange, length", func() error { return err2(r.uri.ParseRange("xx\U0001F600http://h/abcdef", 6, 21)) },
			`read Length "xx\U0001f600http://h/abcdef" 6 21 MAX_LENGTH 15 12`},
		{"URI ParseBytes, scheme", func() error { return err2(r.uri.ParseBytes([]byte("\u00e9https://a"), 2, 11)) },
			`read Constraint "\u00e9https://a" 2 11 SCHEMES 7`},
		{"URI ParseRange, no scheme", func() error { return err2(r.uri.ParseRange("x//a/b", 1, 6)) },
			`read Constraint "x//a/b" 1 6 SCHEMES -1`},
		{"URI fragment", func() error { return err2(r.uri.Parse("FTP://a#b")) }, `read Syntax "FTP://a#b" 0 9 FRAGMENT 7`},
		{"URI fragment before a scheme refused", func() error { return err2(r.uri.ParseRange("x#f", 1, 3)) },
			`read Syntax "x#f" 1 3 FRAGMENT 1`},
		{"URI value", func() error {
			return err2(internet.ParseIRIValueRange(r.uri, "xa:%zz", 1, 6, func(string, int, int, int, int, string, int, int, int,
				int) int {
				return 0
			}))
		}, `read Syntax "xa:%zz" 1 6 PERCENT_ENCODING 3`},
		{"IRI MinLength", func() error { return err2(r.iri.ParseBytes([]byte("\U0001F600a:"), 0, 6)) },
			`read Length "\U0001f600a:" 0 6 MIN_LENGTH 3 4`},
		{"IRI relative", func() error { return err2(r.iri.ParseRange("xx/abcd", 2, 7)) }, `read Syntax "xx/abcd" 2 7 MISSING_SCHEME 2`},
		{"IRI Append", func() error { return err2(r.iri.Append(nil, rel)) }, `write Length MIN_LENGTH 2 4`},
		{"URI Append, length", func() error { return err2(r.uri.Append(nil, long)) }, `write Length MAX_LENGTH 13 12`},
		{"URI Append, fragment", func() error { return err2(r.uri.Append(nil, frag)) }, `write Syntax "ftp://a#b" FRAGMENT 7`},
		{"URI AppendString", func() error { return err2(r.uri.AppendString(nil, "a b")) }, `write Syntax "a b" CHARACTER 1`},
		{"template Parse", func() error { return err2(r.tpl.Parse("{a")) }, `read Syntax "{a" 0 2 UNCLOSED_EXPRESSION 0`},
		{"template ParseRange, level", func() error { return err2(r.tpl.ParseRange("x{a,b}", 1, 6)) },
			`read Bound "x{a,b}" 1 6 MAX_LEVEL 3 2`},
		{"template length", func() error { return err2(r.tpl.ParseRange("x\U0001F600", 1, 5)) }, `read Length "x\U0001f600" 1 5 MIN_LENGTH 1 2`},
		{"template value", func() error {
			internet.TryParseURITemplateValueRange(r.tpl, "x", 0, 1, func(string, int) error { return nil })
			return nil
		}, ``},
		{"template Append", func() error { return err2(r.tpl.Append(nil, level3)) }, `write Bound "{a,b}" MAX_LEVEL 3 2`},
		{"template AppendString", func() error { return err2(r.tpl.AppendString(nil, "/aaaa{b}")) }, ``},
		{"template AppendString, long", func() error { return err2(r.tpl.AppendString(nil, "/aaaaa{b}")) },
			`write Length MAX_LENGTH 9 8`},
		{"template AppendString, syntax", func() error { return err2(r.tpl.AppendString(nil, "a}")) },
			`write Syntax "a}" LITERAL 1`},
	} {
		r.c.got = nil
		err := tc.call()
		if tc.want == "" {
			if len(r.c.got) != 0 {
				t.Errorf("%s: handed %q", tc.name, r.c.got)
			}
			continue
		}
		if err != errOwn || len(r.c.got) != 1 || r.c.got[0] != tc.want {
			t.Errorf("%s: %v, handed %q, want %q", tc.name, err, r.c.got, tc.want)
		}
	}
}

// The quiet reads and the checks of a reference or a template call no refusal.
func TestTheQuietReadsOfAReferenceCallNoRefusal(t *testing.T) {
	r := recordedReferences(t)
	for _, text := range []string{"", "a b", "/a", "a:b/\u00e9", "https://a", "ftp://a#b", "http://h/abcdefgh",
		"{a,b}", "{a", "x", "\xff", "{a}"} {
		b, n := []byte(text), len(text)
		for _, f := range []*internet.IRIFormat{r.uri, r.iri} {
			f.TryParse(text)
			f.TryParseBytes(b, 0, n)
			f.TryParseStringRange(text, 0, n)
			f.ValidBytes(b, 0, n)
			f.Valid(text)
			f.WritableString(text)
			internet.TryParseIRIValueBytes(f, b, 0, n, func(string, int, int, int, int, string, int, int, int, int) int {
				return 0
			})
		}
		r.tpl.TryParse(text)
		r.tpl.TryParseRange(text, 0, n)
		r.tpl.TryParseString(text)
		r.tpl.ValidRange(text, 0, n)
		r.tpl.WritableString(text)
		internet.TryParseURITemplateValue(r.tpl, text, func(string, int) int { return 0 })
	}
	r.uri.Writable(internet.IRI{})
	r.iri.Writable(internet.IRI{})
	r.tpl.Writable(internet.URITemplate{})
	if _, err := r.uri.Parse("http://a/"); err != nil {
		t.Fatal(err)
	}
	if len(r.c.got) != 0 {
		t.Errorf("a refusal was called: %q", r.c.got)
	}
}

// The write rule of a reference and a template: what a format writes it reads back as the same
// value, and a value its read would refuse in its text the write refuses alike, with the same
// count of a length.
func TestTheWriteRuleOfAReference(t *testing.T) {
	rnd := rand.New(rand.NewPCG(3986, 6570))
	uri := internet.GrammarURI
	iris := []*internet.IRIFormat{internet.StandardIRI, internet.StandardURI,
		must(internet.NewIRIFormat(internet.IRIOptions{Grammar: uri, MinLength: new(int64(6)), MaxLength: new(int64(20)),
			Schemes: []string{"http"}})),
		must(internet.NewIRIFormat(internet.IRIOptions{RefuseRelative: true, RefuseFragment: true, MaxLength: new(int64(14))}))}
	tpls := []*internet.URITemplateFormat{internet.StandardURITemplate,
		must(internet.NewURITemplateFormat(internet.URITemplateOptions{MaxLevel: new(2), MinLength: new(int64(3)),
			MaxLength: new(int64(12))}))}
	wideTpl := must(internet.NewURITemplateFormat(internet.URITemplateOptions{MaxLength: new(int64(1000))}))
	parts := []string{"http:", "HTTP:", "ftp:", "//", "u@", "h", "\u00e9", "[::1]", ":80", "/", "a", "%41", "?", "q",
		"#", "f", "\U0001F600", "{", "}", "+", ",", "*", ":3", "b"}
	some := func() string {
		var sb strings.Builder
		for range 1 + rnd.IntN(8) {
			sb.WriteString(parts[rnd.IntN(len(parts))])
		}
		return sb.String()
	}
	written, refused := 0, 0
	for range 20000 {
		text := some()
		if v, err := wideIRI.Parse(text); err == nil {
			for _, f := range iris {
				out, werr := f.Append(nil, v)
				_, rerr := f.Parse(text)
				if fmt.Sprint(werr) != fmt.Sprint(rerr) || f.Writable(v) != (werr == nil) {
					t.Fatalf("%q: written %v, read %v, Writable %v", text, werr, rerr, f.Writable(v))
				}
				var we, re *internet.IRIConstraintError
				if errors.As(werr, &we) && (!errors.As(rerr, &re) || *we != *re) {
					t.Fatalf("%q: the write's %+v, the read's %+v", text, we, re)
				}
				if werr != nil {
					refused++
					if len(out) != 0 {
						t.Fatalf("%q: a refused write wrote %q", text, out)
					}
					continue
				}
				written++
				if back, err := f.Parse(string(out)); err != nil || back != v {
					t.Fatalf("%q: written %q, read back %v, %v", text, out, back, err)
				}
			}
		}
		if v, err := wideTpl.Parse(text); err == nil {
			for _, f := range tpls {
				out, werr := f.Append(nil, v)
				_, rerr := f.Parse(text)
				if fmt.Sprint(werr) != fmt.Sprint(rerr) || f.Writable(v) != (werr == nil) {
					t.Fatalf("%q: written %v, read %v", text, werr, rerr)
				}
				var we, re *internet.URITemplateConstraintError
				if errors.As(werr, &we) && (!errors.As(rerr, &re) || *we != *re) {
					t.Fatalf("%q: the write's %+v, the read's %+v", text, we, re)
				}
				if werr != nil {
					refused++
					continue
				}
				written++
				if back, err := f.Parse(string(out)); err != nil || back != v {
					t.Fatalf("%q: written %q, read back %v, %v", text, out, back, err)
				}
			}
		}
	}
	if written < 5000 || refused < 5000 {
		t.Errorf("%d written and %d refused: the texts ask too little", written, refused)
	}
}
