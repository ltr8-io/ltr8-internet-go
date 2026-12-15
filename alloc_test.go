package internet_test

import (
	"net/netip"
	"strings"
	"testing"

	internet "github.com/ltr8-io/ltr8-internet-go"
)

var (
	sinkAddr   netip.Addr
	sinkPrefix netip.Prefix
	sinkError  error
	sinkValid  bool
	sinkString string
)

// allocs counts the allocations of one call, over many.
func allocs(f func()) float64 { return testing.AllocsPerRun(100, f) }

// Valid allocates nothing, for every format that has one, and a refusal allocates its error alone.
// The texts are made before the calls are counted.
func TestNoReadAllocatesWhereItNeedNot(t *testing.T) {
	longURI := "s://h/" + strings.Repeat("a", 8000)
	longName := strings.Repeat("a", 60) + "." + strings.Repeat("b", 60) + "." + strings.Repeat("c", 60) + ".example"
	longMail := strings.Repeat("a", 60) + "@" + strings.Repeat("b", 60) + ".example"
	tooLong := strings.Repeat("a", 9000)
	for name, tc := range map[string]struct {
		call func()
		want float64
	}{
		"Valid IPv4":              {func() { sinkValid = internet.ValidIPv4("192.168.0.1") }, 0},
		"Valid IPv6":              {func() { sinkValid = internet.ValidIPv6("2001:db8::ff00:42:8329") }, 0},
		"Valid IPv6 dotted":       {func() { sinkValid = internet.ValidIPv6("::ffff:1.2.3.4") }, 0},
		"Valid IPv4 network":      {func() { sinkValid = internet.ValidIPv4Network("10.0.0.0/8") }, 0},
		"Valid IPv6 network":      {func() { sinkValid = internet.ValidIPv6Network("2001:db8::/32") }, 0},
		"Valid EUI-48":            {func() { sinkValid = internet.ValidEUI48("00-1B-63-84-45-E6") }, 0},
		"Valid EUI-64":            {func() { sinkValid = internet.ValidEUI64("00-1B-63-FF-FE-84-45-E6") }, 0},
		"ParseIPv4":               {func() { sinkAddr, sinkError = internet.ParseIPv4("192.168.0.1") }, 0},
		"ParseIPv6":               {func() { sinkAddr, sinkError = internet.ParseIPv6("2001:db8::1") }, 0},
		"ParseIPv4Network":        {func() { sinkPrefix, sinkError = internet.ParseIPv4Network("10.0.0.0/8") }, 0},
		"a refused IPv4":          {func() { sinkAddr, sinkError = internet.ParseIPv4("1.2.3") }, 1},
		"a refused IPv6":          {func() { sinkAddr, sinkError = internet.ParseIPv6("1:2") }, 1},
		"Valid host name":         {func() { sinkValid = internet.ValidHostName(longName) }, 0},
		"Valid host name, ASCII":  {func() { sinkValid = internet.ValidHostName("www.example.com") }, 0},
		"a refused host name":     {func() { _, sinkError = internet.ParseHostName("-a") }, 1},
		"Valid host and port":     {func() { sinkValid = internet.ValidHostPort("[::1]:80") }, 0},
		"Valid mailbox":           {func() { sinkValid = internet.ValidMailbox(longMail) }, 0},
		"Valid URI":               {func() { sinkValid = internet.ValidURI(longURI) }, 0},
		"Valid IRI":               {func() { sinkValid = internet.ValidIRI("s://h\u00e9/p?q#f") }, 0},
		"a refused URI":           {func() { _, sinkError = internet.ParseURI("s://h/p q") }, 1},
		"a refusal of the length": {func() { _, sinkError = internet.ParseURI(tooLong) }, 1},
		"Valid template":          {func() { sinkValid = internet.ValidURITemplate("{/a*}{?b,c}{+d}{#e:3}") }, 0},
		"a refused template":      {func() { _, sinkError = internet.ParseURITemplate("{a") }, 1},
	} {
		if got := allocs(tc.call); got != tc.want {
			t.Errorf("%s allocates %v times, want %v", name, got, tc.want)
		}
	}
}

// A kept value is as large as its text and holds no more: a name read from a slice of a large text
// holds a copy of the slice alone.
func TestKeptValueSizes(t *testing.T) {
	text := strings.Repeat("a", 3000)
	r, err := internet.ParseURI("s:" + text)
	if err != nil {
		t.Fatal(err)
	}
	if n := allocs(func() { sinkString = r.String() }); n != 0 {
		t.Errorf("String allocates %v times", n)
	}
	if n := allocs(func() { sinkString = r.Path() }); n != 0 {
		t.Errorf("Path allocates %v times", n)
	}
}
