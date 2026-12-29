package internet_test

import (
	"strings"
	"testing"

	internet "ltr8.io/internet"
)

// The host formats of one refusal ask it only of what it refuses, as alone_test.go asks of the
// addresses, the networks and the EUIs.

var (
	hostNameTexts = []string{"b\u00fccher.example", "xn--bcher-kva.example", "a..b", "", "a\xffb"}
	hostTexts     = []string{"a..b", "", "[::1", "a\xffb", "[v1.x]"}
	hostPortTexts = []string{"example.com", "example.com:5", "example.com:5000", "b\u00fccher.example:80",
		"a..b:80", "", "example.com:\xff"}
	mailboxTexts  = []string{"no at", "", "\u00e9@example.com", "a@b_c", "a\xff@example.com"}
	lengthsTexts  = []string{"a@b", strings.Repeat("a", 20) + "@example.com", "no at"}
	hostPortWidth = internet.HostPortOptions{AllowIDN: new(false), AllowNoPort: new(false), MinPort: new(10),
		MaxPort: new(1000)}
	lengthsWidth = internet.MailboxOptions{AllowDotAtomDomain: true, MinLength: new(int64(5)),
		MaxLength: new(int64(20))}
)

func TestAWriteOfAHostNeverAsksTheReadRefusal(t *testing.T) {
	asked := 0
	idn := read(internet.StandardHostName.Parse("b\u00fccher.example"))

	c := &calls{}
	name := must(internet.NewHostNameFormat(internet.HostNameOptions{AllowIDN: new(false), ReadRefusal: nameRead{c}}))
	asked += askWrites(t, name, []aWrite{
		{"Append of an IDN", func(d []byte) ([]byte, error) { return name.Append(d, idn) }, name.Writable(idn)},
		{"Append of the zero HostName", func(d []byte) ([]byte, error) { return name.Append(d, internet.HostName{}) },
			name.Writable(internet.HostName{})},
	}, hostNameTexts...)
	noCalls(t, "HostNameReadRefusal", c)

	c = &calls{}
	host := must(internet.NewHostFormat(internet.HostOptions{ReadRefusal: hostRead{c}}))
	asked += askWrites(t, host, []aWrite{
		{"Append of the zero Host", func(d []byte) ([]byte, error) { return host.Append(d, internet.Host{}) },
			host.Writable(internet.Host{})},
	}, hostTexts...)
	noCalls(t, "HostReadRefusal", c)

	c = &calls{}
	o := hostPortWidth
	o.ReadRefusal = portRead{c}
	port := must(internet.NewHostPortFormat(o))
	writes := []aWrite{
		{"Append of the zero HostPort", func(d []byte) ([]byte, error) { return port.Append(d, internet.HostPort{}) },
			port.Writable(internet.HostPort{})},
		{"AppendIPv4Bits of a port of 65536", func(d []byte) ([]byte, error) { return port.AppendIPv4Bits(d, 1, 65536) },
			port.WritableIPv4Bits(1, 65536)},
		{"AppendIPv6Bits of a port of -2", func(d []byte) ([]byte, error) { return port.AppendIPv6Bits(d, 0, 1, -2) },
			port.WritableIPv6Bits(0, 1, -2)},
		{"AppendIPv4Bits of a port MinPort refuses", func(d []byte) ([]byte, error) { return port.AppendIPv4Bits(d, 1, 5) },
			port.WritableIPv4Bits(1, 5)},
	}
	for _, text := range hostPortTexts[:4] {
		v := read(internet.StandardHostPort.Parse(text))
		writes = append(writes, aWrite{"Append of " + text, func(d []byte) ([]byte, error) { return port.Append(d, v) },
			port.Writable(v)})
	}
	asked += askWrites(t, port, writes, hostPortTexts...)
	noCalls(t, "HostPortReadRefusal", c)

	wide := must(internet.NewMailboxFormat(internet.MailboxOptions{AllowInternationalized: true,
		AllowDotAtomDomain: true}))
	c = &calls{}
	box := must(internet.NewMailboxFormat(internet.MailboxOptions{ReadRefusal: boxRead{c}}))
	writes = []aWrite{{"Append of the zero Mailbox", func(d []byte) ([]byte, error) { return box.Append(d, internet.Mailbox{}) },
		box.Writable(internet.Mailbox{})}}
	for _, text := range mailboxTexts[2:4] {
		v := read(wide.Parse(text))
		writes = append(writes, aWrite{"Append of " + text, func(d []byte) ([]byte, error) { return box.Append(d, v) },
			box.Writable(v)})
	}
	asked += askWrites(t, box, writes, mailboxTexts...)
	noCalls(t, "MailboxReadRefusal", c)

	c = &calls{}
	o2 := lengthsWidth
	o2.ReadRefusal = boxRead{c}
	lengths := must(internet.NewMailboxFormat(o2))
	writes = nil
	for _, text := range lengthsTexts[:2] {
		v := read(wide.Parse(text))
		writes = append(writes, aWrite{"Append of " + text, func(d []byte) ([]byte, error) { return lengths.Append(d, v) },
			lengths.Writable(v)})
	}
	asked += askWrites(t, lengths, writes, lengthsTexts...)
	noCalls(t, "MailboxReadRefusal of lengths", c)

	if asked != 41 {
		t.Errorf("%d writes asked", asked)
	}
}

func TestAReadOfAHostNeverAsksTheWriteRefusal(t *testing.T) {
	asked := 0
	nameFn := func(string, bool) int { return 0 }

	c := &calls{}
	name := must(internet.NewHostNameFormat(internet.HostNameOptions{AllowIDN: new(false), WriteRefusal: nameWrite{c}}))
	asked += askReads(t, name, hostNameTexts...)
	for _, text := range hostNameTexts {
		_, e1 := internet.ParseHostNameValue(name, text, nameFn)
		_, e2 := internet.ParseHostNameValueBytes(name, []byte(text), 0, len(text), nameFn)
		valuesRefused(t, "host name "+text, e1, e2)
	}
	noCalls(t, "HostNameWriteRefusal", c)

	c = &calls{}
	host := must(internet.NewHostFormat(internet.HostOptions{WriteRefusal: hostWrite{c}}))
	asked += askReads(t, host, hostTexts...)
	four, six := func(uint32) int { return 0 }, func(uint64, uint64) int { return 0 }
	for _, text := range hostTexts {
		_, e1 := internet.ParseHostValue(host, text, nameFn, four, six)
		_, e2 := internet.ParseHostValueBytes(host, []byte(text), 0, len(text), nameFn, four, six)
		valuesRefused(t, "host "+text, e1, e2)
	}
	noCalls(t, "HostWriteRefusal", c)

	c = &calls{}
	o := hostPortWidth
	o.WriteRefusal = portWrite{c}
	port := must(internet.NewHostPortFormat(o))
	asked += askReads(t, port, hostPortTexts...)
	pn, p4, p6 := func(string, bool, int) int { return 0 }, func(uint32, int) int { return 0 },
		func(uint64, uint64, int) int { return 0 }
	for _, text := range hostPortTexts {
		_, e1 := internet.ParseHostPortValue(port, text, pn, p4, p6)
		_, e2 := internet.ParseHostPortValueBytes(port, []byte(text), 0, len(text), pn, p4, p6)
		valuesRefused(t, "host and port "+text, e1, e2)
	}
	noCalls(t, "HostPortWriteRefusal", c)

	boxFn := func(string, int) int { return 0 }
	for _, tc := range []struct {
		o     internet.MailboxOptions
		texts []string
	}{{internet.MailboxOptions{}, mailboxTexts}, {lengthsWidth, lengthsTexts}} {
		c = &calls{}
		tc.o.WriteRefusal = boxWrite{c}
		box := must(internet.NewMailboxFormat(tc.o))
		asked += askReads(t, box, tc.texts...)
		for _, text := range tc.texts {
			_, e1 := internet.ParseMailboxValue(box, text, boxFn)
			_, e2 := internet.ParseMailboxValueBytes(box, []byte(text), 0, len(text), boxFn)
			valuesRefused(t, "mailbox "+text, e1, e2)
		}
		noCalls(t, "MailboxWriteRefusal", c)
	}

	if asked != 375 {
		t.Errorf("%d reads asked", asked)
	}
}
