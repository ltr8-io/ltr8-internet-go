//go:build darwin || linux

package internet_test

import (
	"runtime/debug"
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
// maximum. Every text here is of memory that faults, so a scan before the judgement is a failed
// test and no crash.
func TestNoTextThatTheLengthRefusesIsRead(t *testing.T) {
	debug.SetPanicOnFault(true)
	t.Cleanup(func() { debug.SetPanicOnFault(false) })
	small, large := 100, 65536
	p1, _ := internet.NewURIParser(internet.IRIOptions{MaxLength: &small})
	p2, _ := internet.NewIRIParser(internet.IRIOptions{MaxLength: &large})
	tp, _ := internet.NewURITemplateParser(internet.URITemplateOptions{MaxLength: &small})
	dot := true
	mp, _ := internet.NewMailboxParser(internet.MailboxOptions{AllowDotAtomDomain: &dot})
	for _, tc := range []struct {
		name  string
		n     int
		parse func(string) error
		valid func(string) bool
	}{
		{"ParseURI", 32769, func(s string) error { _, err := internet.ParseURI(s); return err }, internet.ValidURI},
		{"ParseIRI", 32769, func(s string) error { _, err := internet.ParseIRI(s); return err }, internet.ValidIRI},
		{"ParseURITemplate", 32769, func(s string) error { _, err := internet.ParseURITemplate(s); return err }, internet.ValidURITemplate},
		{"URI parser, a maximum", 401, func(s string) error { _, err := p1.Parse(s); return err }, p1.Valid},
		{"IRI parser, the upper bound", 262145, func(s string) error { _, err := p2.Parse(s); return err }, p2.Valid},
		{"template parser, a maximum", 401, func(s string) error { _, err := tp.Parse(s); return err }, tp.Valid},
		{"mailbox parser, dot-atom", 4097, func(s string) error { _, err := mp.Parse(s); return err }, mp.Valid},
		{"mailbox parser, dot-atom, far", 100000, func(s string) error { _, err := mp.Parse(s); return err }, mp.Valid},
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
	p, _ := internet.NewIRIParser(internet.IRIOptions{MaxLength: &large})
	readable := (large + 1 + page - 1) / page * page
	text := readableText(t, 200000, readable)
	if _, err := p.Parse(text); err == nil {
		t.Error("a text of more than the maximum was read")
	} else if c, ok := err.(*internet.IRIConstraintError); !ok || c.Constraint != internet.ConstraintMaxLength {
		t.Errorf("refused as %v, not by MaxLength", err)
	}
	if p.Valid(text) {
		t.Error("Valid admitted a text over its length")
	}
}
