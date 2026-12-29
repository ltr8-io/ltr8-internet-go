package internet_test

import (
	"errors"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode"

	internet "ltr8.io/internet"
)

// A name is read to its end before its length is judged, so a name of any length costs what its
// labels cost. These are the ceilings of what a read allocates for each octet of a name, in bytes,
// and of the time it takes for each octet, in nanoseconds. TestNoTextIsDearerThanTheCeiling holds
// every text it tries to them, and the README quotes what the dearest of them cost.
const (
	ceilingParseBytesPerOctet = 700
	ceilingValidBytesPerOctet = 700
	ceilingNanosPerOctet      = 2000 // 2 s a MB, which is five times the dearest measured, 400 ms on an idle machine
)

type cost struct {
	bytes float64 // allocated for each octet
	nanos float64 // time for each octet
}

// costOf runs f on text, once to warm what it reads and then for the bytes it allocates and the
// least time of three runs where timed, and answers its cost per octet.
func costOf(f func(string), text string, timed bool) cost {
	f(text)
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	f(text)
	runtime.ReadMemStats(&after)
	n := float64(len(text))
	least := time.Duration(1 << 62)
	for range 3 {
		if !timed {
			break
		}
		start := time.Now()
		f(text)
		least = min(least, time.Since(start))
	}
	if !timed {
		least = 0
	}
	return cost{float64(after.TotalAlloc-before.TotalAlloc) / n, float64(least.Nanoseconds()) / n}
}

// nameOf joins a label with itself until the name holds at least n octets.
func nameOf(label string, n int) string {
	return strings.TrimSuffix(strings.Repeat(label+".", n/(len(label)+1)+1), ".")
}

// labelOf is the label of n of the character c, as a U-label or as an A-label, or "" where the
// label is not read. Where n is 0 it is the longest that is read, which for an A-label is the one
// whose Punycode fills the 63 octets a label holds.
func labelOf(c string, n int, a bool) string {
	from, to := n, n
	if n == 0 {
		from, to = 59, 1
	}
	for k := from; k >= to; k-- {
		l := strings.Repeat(c, k)
		if a {
			p, err := internet.EncodePunycode(l)
			if err != nil {
				continue
			}
			l = "xn--" + p
		}
		if internet.StandardHostName.Valid(l) {
			return l
		}
	}
	return ""
}

// TestNoTextIsDearerThanTheCeiling searches for the dearest name: for the characters that stand
// out and for a sample of every code point that a label may hold, a label of 1 to 59 of it and the
// longest that is read, as a U-label and as an A-label, joined into a name of 16 KB. Each name is
// read by each read that reads one. None allocates more than the ceiling, which is exact. With
// LTR8_COST set it tries many more code points, holds the time to its ceiling too, and logs the
// dearest by bytes and by time: a clock is no part of a test that runs everywhere.
func TestNoTextIsDearerThanTheCeiling(t *testing.T) {
	timed := os.Getenv("LTR8_COST") != ""
	step := 1499
	if timed {
		step = 61
	}
	named := []string{"\u00e9", "\u0645", "\u05d0", "\u4e2d", "\u30fb\u3042", "\u0915\u094d\u200c", "\u0061\u0301",
		"\ud55c", "\u0e01", "\u00b7", "\u0660", "\u06f0", "\u200d", "\U0001f600", "\u1100"}
	var chars []string
	chars = append(chars, named...)
	for r := rune(0x80); r <= unicode.MaxRune; r += rune(step) {
		if p := internet.IDNAPropertyOf(r); p == internet.IDNAPValid {
			chars = append(chars, string(r))
		}
	}
	mp, err := internet.NewMailboxFormat(internet.MailboxOptions{AllowInternationalized: true})
	if err != nil {
		t.Fatal(err)
	}
	size := 16 << 10
	type found struct {
		name string
		c    cost
	}
	var byBytes, byTime found
	for ci, c := range chars {
		for _, a := range []bool{false, true} {
			for _, n := range []int{1, 2, 4, 8, 16, 32, 59, 0} {
				if ci >= len(named) && n != 1 && n != 0 {
					continue
				}
				l := labelOf(c, n, a)
				if l == "" {
					continue
				}
				name := nameOf(l, size)
				for _, rd := range []struct {
					name    string
					ceiling float64
					f       func(string)
				}{
					{"ValidHostName", ceilingValidBytesPerOctet, func(s string) { internet.StandardHostName.Valid(s) }},
					{"ParseHostName", ceilingParseBytesPerOctet, func(s string) { _, _ = internet.StandardHostName.Parse(s) }},
					{"ParseHost", ceilingParseBytesPerOctet, func(s string) { _, _ = internet.StandardHost.Parse(s) }},
					{"ParseHostPort", ceilingParseBytesPerOctet, func(s string) { _, _ = internet.StandardHostPort.Parse(s + ":80") }},
					{"ParseMailbox", ceilingParseBytesPerOctet, func(s string) { _, _ = mp.Parse("a@" + s) }},
					{"ParseMailbox, ASCII", ceilingParseBytesPerOctet, func(s string) { _, _ = internet.StandardMailbox.Parse("a@" + s) }},
				} {
					if ci >= len(named) && !strings.HasSuffix(rd.name, "HostName") {
						continue // the other reads call these two; the characters that stand out try each
					}
					k := costOf(rd.f, name, timed)
					where := rd.name + " " + strconv.QuoteToASCII(c) + " A-label=" + strconv.FormatBool(a) + " labels of " + strconv.Itoa(n)
					if k.bytes > rd.ceiling {
						t.Errorf("%s: %.0f B an octet, ceiling %.0f", where, k.bytes, rd.ceiling)
					}
					if timed && k.nanos > ceilingNanosPerOctet {
						t.Errorf("%s: %.0f ns an octet, ceiling %d", where, k.nanos, ceilingNanosPerOctet)
					}
					if k.bytes > byBytes.c.bytes {
						byBytes = found{where, k}
					}
					if k.nanos > byTime.c.nanos {
						byTime = found{where, k}
					}
				}
			}
		}
	}
	t.Logf("%d characters tried", len(chars))
	t.Logf("the dearest by bytes: %s, %.0f B an octet, %.0f ns", byBytes.name, byBytes.c.bytes, byBytes.c.nanos)
	if timed {
		t.Logf("the dearest by time: %s, %.0f B an octet, %.0f ns", byTime.name, byTime.c.bytes, byTime.c.nanos)
	}
}

// TestCostReport prints the time and allocation per megabyte of a fixed list of the texts that each
// read admits at its greatest, and the allocation as a multiple of the text. It reads the clock to
// report and asserts nothing, so it runs where LTR8_COST is set and nowhere else. The search that
// asserts is TestNoTextIsDearerThanTheCeiling.
func TestCostReport(t *testing.T) {
	if os.Getenv("LTR8_COST") == "" {
		t.Skip("set LTR8_COST=1 to search for the dearest texts")
	}
	up := internet.UpperReferenceMaxLength
	uri, _ := internet.NewIRIFormat(internet.IRIOptions{Grammar: internet.GrammarURI, MaxLength: new(int64(up))})
	iri, _ := internet.NewIRIFormat(internet.IRIOptions{MaxLength: new(int64(up))})
	tp, _ := internet.NewURITemplateFormat(internet.URITemplateOptions{MaxLength: new(int64(up))})
	mx := internet.UpperMailboxMaxLength
	mp, _ := internet.NewMailboxFormat(internet.MailboxOptions{AllowDotAtomDomain: true, AllowInternationalized: true,
		MaxLength: new(int64(mx))})
	// rep repeats a unit as many whole times as fit in n octets.
	rep := func(s string, n int) string { return strings.Repeat(s, n/len(s)) }
	// label joins labels of one kind into the longest host name that is read.
	label := func(l string) string {
		name := l
		for {
			next := name + "." + l
			if _, err := internet.StandardHostName.Parse(next); err != nil {
				return name
			}
			name = next
		}
	}
	type item struct {
		name string
		text string
		f    func(string) bool
	}
	items := []item{
		{"URI, 65,536 of a", "s://h/" + rep("a", up-6), uri.Valid},
		{"URI, 65,536 of %41", "s://h/" + rep("%41", up-6), uri.Valid},
		{"URI, 65,536 of ? in the query", "s://h/?" + rep("?", up-7), uri.Valid},
		{"URI, 65,536 of colons", "s:" + rep(":", up-2), uri.Valid},
		{"URI, 65,536 of userinfo", "s://" + rep("a:", up-6) + "@h", uri.Valid},
		{"IRI, 65,536 code points of a four-octet character", "s://h/" + strings.Repeat("\U00010000", up-6), iri.Valid},
		{"IRI, 65,536 code points of a two-octet character", "s://h/" + strings.Repeat("\u00e9", up-6), iri.Valid},
		{"IRI, an IPv6 literal then 65,000", "s://[::1]:" + rep("1", up-10), iri.Valid},
		{"IRI, an IPv4-like host of 65,000", "s://" + rep("1.", up-4), iri.Valid},
		{"IRI, a host of 65,000 characters beyond ASCII", "s://" + strings.Repeat("\u00e9", up-8) + "/", iri.Valid},
		{"template, 65,536 of {a}", rep("{a}", up), tp.Valid},
		{"template, 65,536 of {a,b,c,d,e,f}", rep("{a,b,c,d,e,f}", up), tp.Valid},
		{"template, 65,536 of {a:1}{+b*}", rep("{a:1}{+b*}", up), tp.Valid},
		{"template, 65,536 code points of a four-octet literal", strings.Repeat("\U00010000", up), tp.Valid},
		{"mailbox, 8,192 of a.", "a@" + rep("a.", mx-4) + "a", mp.Valid},
		{"mailbox, 8,192 code points of \u00e9.", "\u00e9@" + strings.Repeat("\u00e9.", (mx-4)/2) + "a", mp.Valid},
		{"mailbox, 8,192 code points of a four-octet character", "\U00010000@" + strings.Repeat("\U00010000.", (mx-4)/2) + "a", mp.Valid},
		{"mailbox, local part 64 and a domain of 253", "a@" + label("a"), internet.StandardMailbox.Valid},
		{"host name, 253 of a.", label("a"), internet.StandardHostName.Valid},
		{"host name, 253 of 63-octet labels", label(strings.Repeat("a", 63)), internet.StandardHostName.Valid},
		{"host name, U-labels of \u00e9", label(strings.Repeat("\u00e9", 29)), internet.StandardHostName.Valid},
		{"host name, labels of Arabic", label(strings.Repeat("\u0645", 29)), internet.StandardHostName.Valid},
		{"host name, A-labels of xn--", label("xn--bcher-kva"), internet.StandardHostName.Valid},
		{"host name, 59 combining marks after a letter", "a" + strings.Repeat("\u0301", 29), internet.StandardHostName.Valid},
		{"host name, U-label of 59 Han", strings.Repeat("\u4e2d", 20), internet.StandardHostName.Valid},
		{"host name, 59 of ZWNJ context", strings.Repeat("\u0915\u094d\u200c", 19), internet.StandardHostName.Valid},
		{"host name, 59 of katakana middle dot", strings.Repeat("\u30fb", 19), internet.StandardHostName.Valid},
		{"host and port", "[" + strings.Repeat("0:", 7) + "0]:80", internet.StandardHostPort.Valid},
		{"IPv6 network", "ffff:ffff:ffff:ffff:ffff:ffff:255.255.255.255/128", internet.ValidIPv6Network},
		{"punycode, 256 octets", "a" + rep("b", 255), func(s string) bool { _, err := internet.DecodePunycode(s); return err == nil }},
		{"punycode, 256 octets of digits", rep("a9", 256), func(s string) bool { _, err := internet.DecodePunycode(s); return err == nil }},
	}
	for _, it := range items {
		n, verdict := 0, it.f(it.text)
		var before, after runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&before)
		start := time.Now()
		for time.Since(start) < 200*time.Millisecond {
			it.f(it.text)
			n++
		}
		elapsed := time.Since(start)
		runtime.ReadMemStats(&after)
		per := elapsed / time.Duration(n)
		bytes := float64(after.TotalAlloc-before.TotalAlloc) / float64(n)
		mb := float64(len(it.text)) / 1e6
		t.Logf("%-52s ok=%-5v %7d octets %10v per read %9.2f ms/MB %10.0f B alloc %6.2fx text", it.name, verdict, len(it.text), per,
			float64(per.Microseconds())/1000/mb, bytes, bytes/float64(len(it.text)))
	}
	// The writer is not limited: an expansion is as long as its values make it.
	big := strings.Repeat("\u00e9", 1<<20)
	tpl, _ := internet.StandardURITemplate.Parse("{x}")
	vars := map[string]internet.Value{"x": internet.StringValue(big)}
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	start := time.Now()
	out, err := tpl.ExpandMap(vars)
	elapsed := time.Since(start)
	runtime.ReadMemStats(&after)
	t.Logf("expansion of a 2 MB value: %d octets out, %v, %v, %.0f MB allocated (%.1fx the value)", len(out), err, elapsed,
		float64(after.TotalAlloc-before.TotalAlloc)/1e6, float64(after.TotalAlloc-before.TotalAlloc)/float64(len(big)))
}

// TestCountReport measures what the count costs a refusal of a length: a reference of a megabyte
// past MaxLength is refused by Valid with no read, and by Parse with its code points counted
// whole, for the error's Count. The README quotes the three rows.
func TestCountReport(t *testing.T) {
	if os.Getenv("LTR8_COST") == "" {
		t.Skip("set LTR8_COST=1 to measure the count of a refused text")
	}
	const n = 1 << 20
	mixed := strings.Repeat("\u00e9\u4e2d\U0001F600", n/9)
	for _, it := range []struct{ name, text string }{
		{"ASCII", "s://h/" + strings.Repeat("a", n-6)},
		{"characters of two to four octets", "s://h/" + mixed[:len(mixed)-len("s://h/")+6]},
		{"ill-formed octets", "s://h/" + strings.Repeat("\xff", n-6)},
	} {
		_, err := internet.StandardIRI.Parse(it.text)
		var e *internet.IRIConstraintError
		if !errors.As(err, &e) || e.Constraint != internet.ConstraintMaxLength {
			t.Fatalf("%s: %v", it.name, err)
		}
		for _, read := range []struct {
			name string
			f    func()
		}{
			{"Parse", func() { _, _ = internet.StandardIRI.Parse(it.text) }},
			{"Valid", func() { _ = internet.StandardIRI.Valid(it.text) }},
		} {
			runs := 0
			start := time.Now()
			for time.Since(start) < 300*time.Millisecond {
				read.f()
				runs++
			}
			per := time.Since(start) / time.Duration(runs)
			mb := float64(len(it.text)) / 1e6
			t.Logf("%-34s %-5s %8d octets %8d code points %10v a read %8.3f ms/MB %4.0f allocs", it.name, read.name,
				len(it.text), e.Count, per, float64(per.Nanoseconds())/1e6/mb, testing.AllocsPerRun(5, read.f))
		}
	}
}
