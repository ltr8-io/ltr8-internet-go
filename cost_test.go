package internet_test

import (
	"os"
	"runtime"
	"strings"
	"testing"
	"time"

	internet "github.com/ltr8-io/ltr8-internet-go"
)

// TestCostSearch measures the dearest texts that each read admits, and prints time and allocation
// per megabyte of the text read, and the allocation as a multiple of the text. It reads the clock
// to report and asserts nothing of it, so it runs where LTR8_COST is set and nowhere else.
func TestCostSearch(t *testing.T) {
	if os.Getenv("LTR8_COST") == "" {
		t.Skip("set LTR8_COST=1 to search for the dearest texts")
	}
	up := internet.UpperReferenceMaxLength
	uri, _ := internet.NewURIParser(internet.IRIOptions{MaxLength: &up})
	iri, _ := internet.NewIRIParser(internet.IRIOptions{MaxLength: &up})
	tp, _ := internet.NewURITemplateParser(internet.URITemplateOptions{MaxLength: &up})
	yes, mx := true, internet.UpperMailboxMaxLength
	mp, _ := internet.NewMailboxParser(internet.MailboxOptions{AllowDotAtomDomain: &yes, AllowInternationalized: &yes, MaxLength: &mx})
	// rep repeats a unit as many whole times as fit in n octets.
	rep := func(s string, n int) string { return strings.Repeat(s, n/len(s)) }
	// label joins labels of one kind into the longest host name that is read.
	label := func(l string) string {
		name := l
		for {
			next := name + "." + l
			if _, err := internet.ParseHostName(next); err != nil {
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
		{"IRI, 65,536 of a four-octet character", "s://h/" + rep("\U00010000", up-6), iri.Valid},
		{"IRI, 65,536 of a two-octet character", "s://h/" + rep("\u00e9", up-6), iri.Valid},
		{"IRI, an IPv6 literal then 65,000", "s://[::1]:" + rep("1", up-10), iri.Valid},
		{"IRI, an IPv4-like host of 65,000", "s://" + rep("1.", up-4), iri.Valid},
		{"IRI, a host of 65,000 characters beyond ASCII", "s://" + rep("\u00e9", up-8) + "/", iri.Valid},
		{"template, 65,536 of {a}", rep("{a}", up), tp.Valid},
		{"template, 65,536 of {a,b,c,d,e,f}", rep("{a,b,c,d,e,f}", up), tp.Valid},
		{"template, 65,536 of {a:1}{+b*}", rep("{a:1}{+b*}", up), tp.Valid},
		{"mailbox, 8,192 of a.", "a@" + rep("a.", mx-4) + "a", mp.Valid},
		{"mailbox, 8,192 of a\u00e9", "\u00e9@" + rep("\u00e9.", mx-6) + "a", mp.Valid},
		{"mailbox, local part 64 and a domain of 253", "a@" + label("a"), internet.ValidMailbox},
		{"host name, 253 of a.", label("a"), internet.ValidHostName},
		{"host name, 253 of 63-octet labels", label(strings.Repeat("a", 63)), internet.ValidHostName},
		{"host name, U-labels of \u00e9", label(strings.Repeat("\u00e9", 29)), internet.ValidHostName},
		{"host name, labels of Arabic", label(strings.Repeat("\u0645", 29)), internet.ValidHostName},
		{"host name, A-labels of xn--", label("xn--bcher-kva"), internet.ValidHostName},
		{"host name, 59 combining marks after a letter", "a" + strings.Repeat("\u0301", 29), internet.ValidHostName},
		{"host name, U-label of 59 Han", strings.Repeat("\u4e2d", 20), internet.ValidHostName},
		{"host name, 59 of ZWNJ context", strings.Repeat("\u0915\u094d\u200c", 19), internet.ValidHostName},
		{"host name, 59 of katakana middle dot", strings.Repeat("\u30fb", 19), internet.ValidHostName},
		{"host and port", "[" + strings.Repeat("0:", 7) + "0]:80", internet.ValidHostPort},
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
	tpl, _ := internet.ParseURITemplate("{x}")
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
