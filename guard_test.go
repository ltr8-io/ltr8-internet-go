//go:build darwin || linux

package internet_test

import (
	"net/netip"
	"runtime/debug"
	"strings"
	"syscall"
	"testing"
	"unsafe"

	internet "ltr8.io/internet"
)

// guardedText answers a text of n bytes, none of which can be read: they are in memory that a read
// faults on. A string's length is in its header, so a judgement by the length alone reads nothing.
func guardedText(t *testing.T, n int) string {
	t.Helper()
	page := syscall.Getpagesize()
	mem, err := syscall.Mmap(-1, 0, (n+page-1)/page*page, syscall.PROT_NONE, syscall.MAP_ANON|syscall.MAP_PRIVATE)
	if err != nil {
		t.Fatalf("no memory to map: %v", err)
	}
	t.Cleanup(func() { _ = syscall.Munmap(mem) })
	return unsafe.String(&mem[0], n)
}

// readableText answers a text of n bytes whose first readable bytes, a multiple of a page, are
// 'a' and the rest cannot be read.
func readableText(t *testing.T, n, readable int) string {
	t.Helper()
	page := syscall.Getpagesize()
	size := (n + page - 1) / page * page
	mem, err := syscall.Mmap(-1, 0, size, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_ANON|syscall.MAP_PRIVATE)
	if err != nil {
		t.Fatalf("no memory to map: %v", err)
	}
	t.Cleanup(func() { _ = syscall.Munmap(mem) })
	for i := 0; i < readable; i++ {
		mem[i] = 'a'
	}
	if err := syscall.Mprotect(mem[readable:], syscall.PROT_NONE); err != nil {
		t.Fatalf("no protection: %v", err)
	}
	return unsafe.String(&mem[0], n)
}

// The length is judged before any byte of the text is read, where the length in octets settles it:
// a text of more than four octets for each code point of the maximum has more code points than the
// maximum. A format's quiet read and its check are held to it, and a format's refusal is not, since
// it counts the text whole to hand the count. Every text here is of memory that faults, so a scan
// before the judgement is a failed
// test and no crash.
func TestNoTextThatTheLengthRefusesIsRead(t *testing.T) {
	debug.SetPanicOnFault(true)
	t.Cleanup(func() { debug.SetPanicOnFault(false) })
	small, large := int64(100), int64(65536)
	p1, _ := internet.NewIRIFormat(internet.IRIOptions{Grammar: internet.GrammarURI, MaxLength: &small})
	p2, _ := internet.NewIRIFormat(internet.IRIOptions{MaxLength: &large})
	tp, _ := internet.NewURITemplateFormat(internet.URITemplateOptions{MaxLength: &small})
	mp, _ := internet.NewMailboxFormat(internet.MailboxOptions{AllowDotAtomDomain: true})
	// A format's refusal of a length counts the whole text, to hold the count; its quiet read and
	// its check read nothing past the judgement.
	quiet := func(ok bool) error {
		if ok {
			return nil
		}
		return errSame
	}
	iriQuiet := func(f *internet.IRIFormat) func(string) error {
		return func(s string) error { _, ok := f.TryParse(s); return quiet(ok) }
	}
	tplQuiet := func(f *internet.URITemplateFormat) func(string) error {
		return func(s string) error { _, ok := f.TryParse(s); return quiet(ok) }
	}
	for _, tc := range []struct {
		name  string
		n     int
		parse func(string) error
		valid func(string) bool
	}{
		{"StandardURI", 32769, iriQuiet(internet.StandardURI), internet.StandardURI.Valid},
		{"StandardIRI", 32769, iriQuiet(internet.StandardIRI), internet.StandardIRI.Valid},
		{"StandardURITemplate", 32769, tplQuiet(internet.StandardURITemplate), internet.StandardURITemplate.Valid},
		{"URI format, a maximum", 401, iriQuiet(p1), p1.Valid},
		{"IRI format, the upper bound", 262145, iriQuiet(p2), p2.Valid},
		{"template format, a maximum", 401, tplQuiet(tp), tp.Valid},
		{"mailbox format, dot-atom", 4097, func(s string) error { _, ok := mp.TryParse(s); return quiet(ok) }, mp.Valid},
		{"mailbox format, dot-atom, far", 100000, func(s string) error { _, ok := mp.TryParse(s); return quiet(ok) },
			mp.Valid},
	} {
		text := guardedText(t, tc.n)
		if err := tc.parse(text); err == nil {
			t.Errorf("%s: a text over its length was read", tc.name)
		}
		if tc.valid(text) {
			t.Errorf("%s: Valid admitted a text over its length", tc.name)
		}
	}
}

// Between the maximum and four times it, a text is read until the count passes the maximum and no
// further: the first max+1 code points are 'a' and the rest of the text faults.
func TestAnOverlongTextIsReadNoFurtherThanItsMaximum(t *testing.T) {
	debug.SetPanicOnFault(true)
	t.Cleanup(func() { debug.SetPanicOnFault(false) })
	page := syscall.Getpagesize()
	large := 65536
	p, _ := internet.NewIRIFormat(internet.IRIOptions{MaxLength: new(int64(large))})
	readable := (large + 1 + page - 1) / page * page
	text := readableText(t, 200000, readable)
	if _, ok := p.TryParse(text); ok {
		t.Error("a text of more than the maximum was read")
	}
	if p.Valid(text) {
		t.Error("Valid admitted a text over its length")
	}
}

// sameText is a read refusal that keeps where the text it is handed lies.
type sameText struct{ data *byte }

func (s *sameText) Syntax(text string, _, _ int, _ *internet.IPv6AddressFormat, _ internet.Reason, _ int) error {
	s.data = unsafe.StringData(text)
	return errSame
}

func (s *sameText) Constraint(text string, _, _ int, _ *internet.IPv6AddressFormat, _ internet.Constraint) error {
	s.data = unsafe.StringData(text)
	return errSame
}

// sameWrite is a write refusal that keeps where the text it is handed lies.
type sameWrite struct{ data *byte }

func (s *sameWrite) Syntax(text string, _ *internet.IPv6AddressFormat, _ internet.Reason, _ int) error {
	s.data = unsafe.StringData(text)
	return errSame
}

func (s *sameWrite) Constraint(text string, _ *internet.IPv6AddressFormat, _ internet.Constraint) error {
	s.data = unsafe.StringData(text)
	return errSame
}

func (s *sameWrite) Unwritable(*internet.IPv6AddressFormat, internet.TextReason) error {
	return errSame
}

var errSame = errSameText("refused")

type errSameText string

func (e errSameText) Error() string { return string(e) }

// A read's refusal is handed the very string the read was given, the same bytes in memory and no
// copy, by each read of a string, whole or a range; a read of a []byte hands a string of its own.
// A write of a text hands the caller's own string.
func TestARefusalIsHandedTheVeryText(t *testing.T) {
	read, write := &sameText{}, &sameWrite{}
	f, err := internet.NewIPv6AddressFormat(internet.IPv6AddressOptions{
		Excluding: []netip.Prefix{netip.MustParsePrefix("2001:db8::/32")}, ReadRefusal: read, WriteRefusal: write})
	if err != nil {
		t.Fatal(err)
	}
	given := "xx1::2::3yy"
	excluded := "2001:db8::1"
	for name, call := range map[string]func() (string, error){
		"Parse":       func() (string, error) { _, err := f.Parse(given); return given, err },
		"ParseRange":  func() (string, error) { _, err := f.ParseRange(given, 2, 9); return given, err },
		"ParseString": func() (string, error) { _, err := f.ParseStringRange(given, 2, 9); return given, err },
		"Constraint":  func() (string, error) { _, err := f.Parse(excluded); return excluded, err },
		"value function": func() (string, error) {
			_, err := internet.ParseIPv6AddressValueRange(f, given, 2, 9, func(h, l uint64) uint64 { return h })
			return given, err
		},
	} {
		read.data = nil
		text, err := call()
		if err != errSame || read.data != unsafe.StringData(text) {
			t.Errorf("%s: %v, handed another string", name, err)
		}
	}
	octets := []byte(given)
	read.data = nil
	if _, err := f.ParseBytes(octets, 2, 9); err != errSame || read.data == nil || read.data == &octets[0] {
		t.Error("ParseBytes hands the array's own memory, or nothing")
	}
	text := "1::2::3"
	if _, err := f.AppendString(nil, text); err != errSame || write.data != unsafe.StringData(text) {
		t.Error("AppendString hands another string")
	}
}

// A value that a format reads from a range of a larger string holds a copy of its own and none of
// the larger text, so that a value kept does not keep the text it was read from.
func TestAReadValueHoldsNoneOfTheText(t *testing.T) {
	big := "x" + strings.Repeat("y", 1<<16) + "user@example.com" + "b\u00fccher.example"
	inside := func(s string) bool {
		p := uintptr(unsafe.Pointer(unsafe.StringData(s)))
		base := uintptr(unsafe.Pointer(unsafe.StringData(big)))
		return s != "" && base <= p && p < base+uintptr(len(big))
	}
	from := 1 + 1<<16
	m, err := internet.StandardMailbox.ParseRange(big, from, from+16)
	if err != nil || inside(m.String()) {
		t.Errorf("a mailbox holds the text it was read from: %v", err)
	}
	n, err := internet.StandardHostName.ParseRange(big, from+16, len(big))
	if err != nil || inside(n.ASCII()) || inside(n.Unicode()) {
		t.Errorf("a host name holds the text it was read from: %v", err)
	}
	h, err := internet.StandardHost.ParseRange(big, from+21, from+28)
	if name, _ := h.Name(); err != nil || inside(name.ASCII()) || inside(name.Unicode()) {
		t.Errorf("a host holds the text it was read from: %v", err)
	}
	r, err := internet.StandardIRI.ParseRange(big, from, from+16)
	if err != nil || inside(r.String()) {
		t.Errorf("a reference holds the text it was read from: %v", err)
	}
	tpl, err := internet.StandardURITemplate.ParseRange(big, from-100, from+4)
	if err != nil || inside(tpl.String()) {
		t.Errorf("a template holds the text it was read from: %v", err)
	}
}
