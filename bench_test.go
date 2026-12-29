package internet_test

import (
	"strings"
	"testing"

	internet "ltr8.io/internet"
)

// Each benchmark checks its answer before the clock starts, so that a benchmark of a refusal that
// should be a read, or the reverse, measures nothing.
func BenchmarkRead(b *testing.B) {
	bench := func(name, text string, ok bool, f func(string) bool) {
		b.Run(name, func(b *testing.B) {
			if f(text) != ok {
				b.Fatalf("%s: the answer is not %v", name, ok)
			}
			b.SetBytes(int64(len(text)))
			b.ReportAllocs()
			for b.Loop() {
				sinkValid = f(text)
			}
		})
	}
	bench("IPv4", "192.168.100.200", true, internet.StandardIPv4Address.Valid)
	bench("IPv6", "2001:db8:85a3::8a2e:370:7334", true, internet.StandardIPv6Address.Valid)
	bench("IPv4 network", "10.20.0.0/16", true, internet.ValidIPv4Network)
	bench("EUI-64", "00-1B-63-FF-FE-84-45-E6", true, internet.StandardEUI64.Valid)
	bench("host name, ASCII", "www.subdomain.example.com", true, internet.StandardHostName.Valid)
	bench("host name, U-label", "www.b\u00fccher.example.com", true, internet.StandardHostName.Valid)
	bench("host name, A-label", "www.xn--bcher-kva.example.com", true, internet.StandardHostName.Valid)
	bench("host name, Arabic", "\u0645\u062b\u0627\u0644.\u0625\u062e\u062a\u0628\u0627\u0631", true, internet.StandardHostName.Valid)
	bench("host and port", "[2001:db8::1]:8080", true, internet.StandardHostPort.Valid)
	bench("mailbox", "first.last@mail.example.com", true, internet.StandardMailbox.Valid)
	bench("URI", "https://user@example.com:8443/a/b/c?query=1&b=2#frag", true, internet.StandardURI.Valid)
	bench("IRI", "https://b\u00fccher.example/p\u00e4th?q=\u00e9#f", true, internet.StandardIRI.Valid)
	bench("URI of 8,000 octets", "s://h/"+strings.Repeat("a", 8000), true, internet.StandardURI.Valid)
	bench("template", "/users{/id}{?q,page}{&sort:3,order*}", true, internet.StandardURITemplate.Valid)
	bench("a refused host name", "a_b.example.com", false, internet.StandardHostName.Valid)
}

func BenchmarkExpand(b *testing.B) {
	t, err := internet.StandardURITemplate.Parse("/users{/id}{?q,page}{&sort:3,order*}")
	if err != nil {
		b.Fatal(err)
	}
	vars := map[string]internet.Value{
		"id": internet.StringValue("a b"), "q": internet.ListValue("x", "y"), "page": internet.StringValue("2"),
		"sort": internet.StringValue("created"), "order": internet.PairsValue(internet.Pair{Name: "a", Value: "b"}),
	}
	if got, err := t.ExpandMap(vars); err != nil || got != "/users/a%20b?q=x,y&page=2&sort=cre&a=b" {
		b.Fatalf("%q, %v", got, err)
	}
	b.ReportAllocs()
	for b.Loop() {
		sinkString, sinkError = t.ExpandMap(vars)
	}
}
