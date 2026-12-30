package internet_test

import (
	"math/rand/v2"
	"strings"
	"sync"
	"testing"

	internet "ltr8.io/internet"
)

// read is the value of a read that the test needs to succeed.
func read[V any](v V, err error) V {
	if err != nil {
		panic(err)
	}
	return v
}

// The tests of what a caller hands the formats of host names, hosts, hosts and ports and mailboxes,
// as points_test.go holds them of addresses.

// A write is handed the zero values, ports past the range, values read under wider options and
// texts that are no UTF-8. Each is refused as the README says, and none panics.
func TestAWriteOfAHostTrustsNothingItIsHanded(t *testing.T) {
	wide := must(internet.NewMailboxFormat(internet.MailboxOptions{AllowInternationalized: true, AllowDotAtomDomain: true}))
	intl := read(wide.Parse("\u00e9@example.com"))
	long := read(wide.Parse(strings.Repeat("a", 65) + "@example.com"))
	for _, tc := range []struct {
		name     string
		write    func([]byte) ([]byte, error)
		writable bool
		want     string
	}{
		{"zero HostName", func(d []byte) ([]byte, error) { return internet.StandardHostName.Append(d, internet.HostName{}) },
			internet.StandardHostName.Writable(internet.HostName{}), "*internet.HostSyntaxError EMPTY 0"},
		{"zero Host", func(d []byte) ([]byte, error) { return internet.StandardHost.Append(d, internet.Host{}) },
			internet.StandardHost.Writable(internet.Host{}), "*internet.HostSyntaxError EMPTY 0"},
		{"zero HostPort", func(d []byte) ([]byte, error) { return internet.StandardHostPort.Append(d, internet.HostPort{}) },
			internet.StandardHostPort.Writable(internet.HostPort{}), "*internet.HostPortSyntaxError HOST 0"},
		{"zero Mailbox", func(d []byte) ([]byte, error) { return internet.StandardMailbox.Append(d, internet.Mailbox{}) },
			internet.StandardMailbox.Writable(internet.Mailbox{}), readOf(internet.StandardMailbox, "")},
		{"port 65536", func(d []byte) ([]byte, error) { return internet.StandardHostPort.AppendIPv4Bits(d, 1, 65536) },
			internet.StandardHostPort.WritableIPv4Bits(1, 65536), "*internet.TextError PORT"},
		{"port -2", func(d []byte) ([]byte, error) { return internet.StandardHostPort.AppendIPv6Bits(d, 0, 1, -2) },
			internet.StandardHostPort.WritableIPv6Bits(0, 1, -2), "*internet.TextError PORT"},
		{"mailbox read internationalized", func(d []byte) ([]byte, error) { return internet.StandardMailbox.Append(d, intl) },
			internet.StandardMailbox.Writable(intl), "*internet.MailboxSyntaxError CHARACTER 0"},
		{"mailbox of a long local part", func(d []byte) ([]byte, error) { return internet.StandardMailbox.Append(d, long) },
			internet.StandardMailbox.Writable(long), readOf(internet.StandardMailbox, long.String())},
		{"host name text of no UTF-8", func(d []byte) ([]byte, error) { return internet.StandardHostName.AppendString(d, "a.\xffb") },
			internet.StandardHostName.WritableString("a.\xffb"), "*internet.HostSyntaxError CHARACTER_NOT_PERMITTED 2"},
		{"host text of a surrogate's octets", func(d []byte) ([]byte, error) {
			return internet.StandardHost.AppendString(d, "a\xed\xa0\x80")
		}, internet.StandardHost.WritableString("a\xed\xa0\x80"), "*internet.HostSyntaxError CHARACTER_NOT_PERMITTED 1"},
		{"host and port text of no UTF-8", func(d []byte) ([]byte, error) {
			return internet.StandardHostPort.AppendString(d, "a:8\xc0\x80")
		}, internet.StandardHostPort.WritableString("a:8\xc0\x80"), "*internet.HostPortSyntaxError PORT 3"},
		{"mailbox text of no UTF-8", func(d []byte) ([]byte, error) { return wide.AppendString(d, "\xff@example.com") },
			wide.WritableString("\xff@example.com"), "*internet.MailboxSyntaxError CHARACTER 0"},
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

// readOf names the refusal of a read of text by the format f, which a write of the same text gives.
func readOf(f any, text string) string {
	_, err := method(f, "Parse", text)
	return describe(asError(err))
}

// A value read from octets holds none of them, and a write changes nothing it is handed.
func TestNothingOfTheCallersIsKeptByAHost(t *testing.T) {
	text := []byte("xB\u00fccher.Example:80 a@example.com")
	hp, err := internet.StandardHostPort.ParseBytes(text, 1, 19)
	if err != nil {
		t.Fatal(err)
	}
	m, err := internet.StandardMailbox.ParseBytes(text, 20, len(text))
	if err != nil {
		t.Fatal(err)
	}
	s, err := internet.StandardHostName.ParseStringBytes(text, 1, 16)
	if err != nil {
		t.Fatal(err)
	}
	for i := range text {
		text[i] = 'z'
	}
	if hp != read(internet.StandardHostPort.Parse("B\u00fccher.Example:80")) || m.String() != "a@example.com" ||
		s != "B\u00fccher.Example" {
		t.Errorf("a read of octets holds them: %q, %q, %q", hp, m, s)
	}
	if out, err := appended(t, "host and port", func(d []byte) ([]byte, error) { return internet.StandardHostPort.Append(d, hp) }); err != nil ||
		out != "b\u00fccher.example:80" || hp != read(internet.StandardHostPort.Parse("B\u00fccher.Example:80")) {
		t.Errorf("a host and port written: %q, %v, and the value is %q", out, err, hp)
	}
}

// The checks of a host make no error and allocate nothing for an ASCII text or a value refused,
// and answer true exactly where the read or the write succeeds, over generated texts.
func TestTheChecksOfAHostDoNoRefusalsWork(t *testing.T) {
	name := read(internet.StandardHostName.Parse("www.example.com"))
	ascii := must(internet.NewHostNameFormat(internet.HostNameOptions{RefuseIDN: true}))
	idn := read(internet.StandardHostName.Parse("b\u00fccher.example"))
	narrow := must(internet.NewHostPortFormat(internet.HostPortOptions{RefuseIDN: true, RefuseNoPort: true}))
	idnPort := read(internet.StandardHostPort.Parse("a.b\u00fccher.example:80"))
	v6NoPort := read(internet.StandardHostPort.Parse("[2001:db8::1]"))
	twoAts := []byte("a@@b")
	for check, f := range map[string]func() bool{
		"Valid host name, refused":       func() bool { return internet.StandardHostName.Valid("a..example") },
		"ValidRange host, refused":       func() bool { return internet.StandardHost.ValidRange("x[::1", 1, 5) },
		"Valid host and port, refused":   func() bool { return internet.StandardHostPort.Valid("a:99999") },
		"ValidBytes mailbox, refused":    func() bool { return internet.StandardMailbox.ValidBytes(twoAts, 0, 4) },
		"Writable host name, zero":       func() bool { return internet.StandardHostName.Writable(internet.HostName{}) },
		"Writable host name, IDN":        func() bool { return ascii.Writable(idn) },
		"Writable host, zero":            func() bool { return internet.StandardHost.Writable(internet.Host{}) },
		"Writable host and port, IDN":    func() bool { return narrow.Writable(idnPort) },
		"Writable host and port, none":   func() bool { return narrow.Writable(v6NoPort) },
		"WritableIPv6Bits, none":         func() bool { return narrow.WritableIPv6Bits(0x20010db800000000, 1, -1) },
		"WritableIPv4Bits, none":         func() bool { return narrow.WritableIPv4Bits(0xffffffff, -1) },
		"WritableIPv4Bits port, refused": func() bool { return internet.StandardHostPort.WritableIPv4Bits(0, 70000) },
		"Writable mailbox, zero":         func() bool { return internet.StandardMailbox.Writable(internet.Mailbox{}) },
		"WritableString mailbox":         func() bool { return internet.StandardMailbox.WritableString("a@b@c") },
	} {
		if got := allocs(func() { sinkValid = f() }); got != 0 {
			t.Errorf("%s allocates %v times", check, got)
		}
		if f() {
			t.Errorf("%s is true", check)
		}
	}
	if got := allocs(func() { sinkValid = ascii.Writable(name) }); got != 0 || !ascii.Writable(name) {
		t.Errorf("Writable of an ASCII name allocates %v times", got)
	}
	rnd := rand.New(rand.NewPCG(5890, 5322))
	samples := []string{"www.example.com", "b\u00fccher.example", "xn--bcher-kva.example", "[2001:db8::1]", "192.0.2.1",
		"example.com:8080", "[::1]:80", "a@example.com", "\"a b\"@[192.0.2.1]", "\u00e9@example.com"}
	alphabet := "az09-.:[]@\"\\%_ \u00e9\u00df\U0001F600\xff\xe2\x82"
	wide := must(internet.NewMailboxFormat(internet.MailboxOptions{AllowInternationalized: true}))
	formats := []any{internet.StandardHostName, ascii, internet.StandardHost, internet.StandardHostPort,
		internet.StandardMailbox, wide}
	asked := 0
	for range 10000 {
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
		for _, f := range formats {
			v, err := method(f, "Parse", text)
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
			_, werr := method(f, "AppendString", []byte(nil), text)
			if (asError(werr) == nil) != read {
				t.Fatalf("%T AppendString of %q: %v, and Parse answers %v", f, text, werr, err)
			}
			if read {
				_, werr := method(f, "Append", []byte(nil), v)
				if got, _ := method1(f, "Writable", v); asError(werr) != nil || !got.(bool) {
					t.Fatalf("%T Append of %q read: %v, Writable %v", f, text, werr, got)
				}
			}
			asked++
		}
	}
	if asked != 60000 {
		t.Errorf("%d texts asked", asked)
	}
}

// One format of each kind is shared by goroutines that read and write through it at once.
func TestSharedFormatsOfHosts(t *testing.T) {
	port := must(internet.NewHostPortFormat(internet.HostPortOptions{RefuseNoPort: true, MinPort: new(1)}))
	box := must(internet.NewMailboxFormat(internet.MailboxOptions{AllowInternationalized: true, AllowDotAtomDomain: true, MaxLength: new(int64(40))}))
	var wg sync.WaitGroup
	failures := make(chan string, 64)
	for g := range 8 {
		wg.Go(func() {
			for i := range 200 {
				text := "b\u00fccher" + strings.Repeat("x", g) + ".example:" + string(rune('1'+i%9))
				hp, err := port.Parse(text)
				out, werr := port.Append(nil, hp)
				if err != nil || werr != nil || string(out) != text {
					failures <- "host and port " + text
					return
				}
				if port.Valid("a.example") || port.Valid("a.example:0") {
					failures <- "host and port admitted what its options refuse"
					return
				}
				mail := strings.Repeat("\u00e9", g+1) + "@example.com"
				m, err := box.ParseBytes([]byte(mail), 0, len(mail))
				out, werr = box.Append(out[:0], m)
				if err != nil || werr != nil || string(out) != mail || !internet.StandardHostName.Valid("a.example") {
					failures <- "mailbox " + mail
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
}
