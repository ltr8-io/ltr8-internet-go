package internet_test

import (
	"net/netip"
	"strings"
	"testing"

	internet "ltr8.io/internet"
)

var (
	sinkAddr   netip.Addr
	sinkPrefix netip.Prefix
	sinkError  error
	sinkValid  bool
	sinkString string
	sinkOctets []byte
	sinkUint   uint64
)

func valueIRI(text string) error {
	_, err := internet.ParseIRIValue(internet.StandardIRI, text, func(string, int, int, int, int, string, int, int, int,
		int) int {
		return 0
	})
	return err
}

func valueName(text string) error {
	_, err := internet.ParseHostNameValue(internet.StandardHostName, text, func(string, bool) int { return 0 })
	return err
}

func valueIPv4(text string) error {
	_, err := internet.ParseIPv4AddressValue(internet.StandardIPv4Address, text, func(bits uint32) uint32 { return bits })
	return err
}

// allocs counts the allocations of one call, over many.
func allocs(f func()) float64 { return testing.AllocsPerRun(100, f) }

// Valid allocates nothing, for every format that has one, and a refusal allocates its error alone.
// A read of a format allocates only what it answers: an EUI's octets, and the string of a text read
// from octets. A write into a destination of room enough allocates nothing, and a refused one its
// error alone. The texts are made before the calls are counted.
func TestNoReadAllocatesWhereItNeedNot(t *testing.T) {
	longURI := "s://h/" + strings.Repeat("a", 8000)
	longName := strings.Repeat("a", 60) + "." + strings.Repeat("b", 60) + "." + strings.Repeat("c", 60) + ".example"
	longMail := strings.Repeat("a", 60) + "@" + strings.Repeat("b", 60) + ".example"
	tooLong := strings.Repeat("a", 9000)
	quad, net6, padded := []byte("192.168.0.1"), []byte("2001:db8::/32"), "xx2001:db8::1yy"
	a4, a6, p4 := netip.MustParseAddr("10.1.2.3"), netip.MustParseAddr("2001:db8::ff00:42:8329"), netip.MustParsePrefix("10.0.0.0/8")
	eui := []byte{0, 0x1b, 0x63, 0x84, 0x45, 0xe6}
	buf := make([]byte, 0, 64)
	name, hostV6, mail := []byte("www.example.com"), []byte("[2001:db8::1]"), []byte("user.name@example.com")
	hn, _ := internet.StandardHostName.Parse("b\u00fccher.example")
	hp, _ := internet.StandardHostPort.Parse("www.example.com:8080")
	mb, _ := internet.StandardMailbox.Parse("user.name@example.com")
	no := false
	noIDN, _ := internet.NewHostNameFormat(internet.HostNameOptions{AllowIDN: &no})
	ref := []byte("HTTPS://user@example.org:8443/a/b?c=d#e")
	schemes, _ := internet.NewIRIFormat(internet.IRIOptions{Schemes: []string{"http", "https"}})
	ir, _ := internet.StandardIRI.Parse("https://example.org/a?b#c")
	tp, _ := internet.StandardURITemplate.Parse("/u{/id}{?q}")
	for name, tc := range map[string]struct {
		call func()
		want float64
	}{
		"Valid IPv4":                   {func() { sinkValid = internet.StandardIPv4Address.Valid("192.168.0.1") }, 0},
		"Valid IPv6":                   {func() { sinkValid = internet.StandardIPv6Address.Valid("2001:db8::ff00:42:8329") }, 0},
		"Valid IPv6 dotted":            {func() { sinkValid = internet.StandardIPv6Address.Valid("::ffff:1.2.3.4") }, 0},
		"Valid IPv4 network":           {func() { sinkValid = internet.ValidIPv4Network("10.0.0.0/8") }, 0},
		"Valid IPv6 network":           {func() { sinkValid = internet.ValidIPv6Network("2001:db8::/32") }, 0},
		"Valid EUI-48":                 {func() { sinkValid = internet.StandardEUI.Valid("00-1B-63-84-45-E6") }, 0},
		"Valid EUI-64":                 {func() { sinkValid = internet.StandardEUI64.Valid("00-1B-63-FF-FE-84-45-E6") }, 0},
		"ParseIPv4":                    {func() { sinkAddr, sinkError = internet.StandardIPv4Address.Parse("192.168.0.1") }, 0},
		"ParseIPv6":                    {func() { sinkAddr, sinkError = internet.StandardIPv6Address.Parse("2001:db8::1") }, 0},
		"ParseIPv4Network":             {func() { sinkPrefix, sinkError = internet.ParseIPv4Network("10.0.0.0/8") }, 0},
		"a refused IPv4":               {func() { sinkAddr, sinkError = internet.StandardIPv4Address.Parse("1.2.3") }, 1},
		"a refused IPv6":               {func() { sinkAddr, sinkError = internet.StandardIPv6Address.Parse("1:2") }, 1},
		"IPv4 ParseBytes":              {func() { sinkAddr, sinkError = internet.StandardIPv4Address.ParseBytes(quad, 0, len(quad)) }, 0},
		"IPv6 ParseRange":              {func() { sinkAddr, sinkError = internet.StandardIPv6Address.ParseRange(padded, 2, 13) }, 0},
		"IPv4 ParseString":             {func() { sinkString, sinkError = internet.StandardIPv4Address.ParseString("192.168.0.1") }, 0},
		"IPv4 ParseStringBytes":        {func() { sinkString, sinkError = internet.StandardIPv4Address.ParseStringBytes(quad, 0, len(quad)) }, 1},
		"IPv4 value function":          {func() { sinkError = valueIPv4("10.0.0.1") }, 0},
		"IPv4 network Parse":           {func() { sinkPrefix, sinkError = internet.StandardIPv4Network.Parse("10.0.0.0/8") }, 0},
		"IPv6 network ValidBytes":      {func() { sinkValid = internet.StandardIPv6Network.ValidBytes(net6, 0, len(net6)) }, 0},
		"a refused network":            {func() { sinkPrefix, sinkError = internet.StandardIPv4Network.Parse("10.0.0.1/8") }, 1},
		"EUI Parse":                    {func() { sinkOctets, sinkError = internet.StandardEUI.Parse("00-1B-63-84-45-E6") }, 1},
		"EUI ParseUint64":              {func() { sinkUint, sinkError = internet.StandardEUI64.ParseUint64("00-1B-63-FF-FE-84-45-E6") }, 0},
		"IPv4 Append":                  {func() { sinkOctets, sinkError = internet.StandardIPv4Address.Append(buf[:0], a4) }, 0},
		"IPv6 Append":                  {func() { sinkOctets, sinkError = internet.StandardIPv6Address.Append(buf[:0], a6) }, 0},
		"IPv6 AppendBits":              {func() { sinkOctets, sinkError = internet.StandardIPv6Address.AppendBits(buf[:0], 1, 2) }, 0},
		"IPv4 network Append":          {func() { sinkOctets, sinkError = internet.StandardIPv4Network.Append(buf[:0], p4) }, 0},
		"IPv6 network AppendBits":      {func() { sinkOctets, sinkError = internet.StandardIPv6Network.AppendBits(buf[:0], 0, 0, 64) }, 0},
		"EUI Append":                   {func() { sinkOctets, sinkError = internet.StandardEUI.Append(buf[:0], eui) }, 0},
		"EUI AppendUint64":             {func() { sinkOctets, sinkError = internet.StandardEUI64.AppendUint64(buf[:0], 7) }, 0},
		"IPv4 AppendString":            {func() { sinkOctets, sinkError = internet.StandardIPv4Address.AppendString(buf[:0], "1.2.3.4") }, 0},
		"Writable IPv6":                {func() { sinkValid = internet.StandardIPv6Address.Writable(a6) }, 0},
		"Writable of IPv4":             {func() { sinkValid = internet.StandardIPv6Address.Writable(a4) }, 0},
		"Writable network":             {func() { sinkValid = internet.StandardIPv4Network.Writable(p4) }, 0},
		"a refused write":              {func() { sinkOctets, sinkError = internet.StandardIPv6Address.Append(buf[:0], a4) }, 1},
		"host name ValidBytes":         {func() { sinkValid = internet.StandardHostName.ValidBytes(name, 0, len(name)) }, 0},
		"host name value":              {func() { sinkError = valueName("www.example.com") }, 0},
		"host ValidBytes":              {func() { sinkValid = internet.StandardHost.ValidBytes(hostV6, 0, len(hostV6)) }, 0},
		"host and port ValidRange":     {func() { sinkValid = internet.StandardHostPort.ValidRange("x[::1]:80", 1, 9) }, 0},
		"mailbox ValidBytes":           {func() { sinkValid = internet.StandardMailbox.ValidBytes(mail, 0, len(mail)) }, 0},
		"host name Append":             {func() { sinkOctets, sinkError = internet.StandardHostName.Append(buf[:0], hn) }, 0},
		"Writable host name":           {func() { sinkValid = noIDN.Writable(hn) }, 0},
		"host and port Append":         {func() { sinkOctets, sinkError = internet.StandardHostPort.Append(buf[:0], hp) }, 0},
		"host and port AppendIPv6Bits": {func() { sinkOctets, sinkError = internet.StandardHostPort.AppendIPv6Bits(buf[:0], 0, 1, 80) }, 0},
		"IRI ValidBytes":               {func() { sinkValid = internet.StandardIRI.ValidBytes(ref, 0, len(ref)) }, 0},
		"IRI with schemes":             {func() { sinkValid = schemes.ValidBytes(ref, 0, len(ref)) }, 0},
		"IRI value":                    {func() { sinkError = valueIRI("https://example.org/a?b#c") }, 0},
		"IRI Append":                   {func() { sinkOctets, sinkError = internet.StandardIRI.Append(buf[:0], ir) }, 0},
		"template Valid":               {func() { sinkValid = internet.StandardURITemplate.Valid("/u{/id}{?q}") }, 0},
		"template ValidRange":          {func() { sinkValid = internet.StandardURITemplate.ValidRange("x/u{/id}", 1, 8) }, 0},
		"template Append":              {func() { sinkOctets, sinkError = internet.StandardURITemplate.Append(buf[:0], tp) }, 0},
		"mailbox Append":               {func() { sinkOctets, sinkError = internet.StandardMailbox.Append(buf[:0], mb) }, 0},
		"Valid host name":              {func() { sinkValid = internet.StandardHostName.Valid(longName) }, 0},
		"Valid host name, ASCII":       {func() { sinkValid = internet.StandardHostName.Valid("www.example.com") }, 0},
		"a refused host name":          {func() { _, sinkError = internet.StandardHostName.Parse("-a") }, 1},
		"Valid host and port":          {func() { sinkValid = internet.StandardHostPort.Valid("[::1]:80") }, 0},
		"Valid mailbox":                {func() { sinkValid = internet.StandardMailbox.Valid(longMail) }, 0},
		"Valid URI":                    {func() { sinkValid = internet.StandardURI.Valid(longURI) }, 0},
		"Valid IRI":                    {func() { sinkValid = internet.StandardIRI.Valid("s://h\u00e9/p?q#f") }, 0},
		"a refused URI":                {func() { _, sinkError = internet.StandardURI.Parse("s://h/p q") }, 1},
		"a refusal of the length":      {func() { _, sinkError = internet.StandardURI.Parse(tooLong) }, 1},
		"Valid template":               {func() { sinkValid = internet.StandardURITemplate.Valid("{/a*}{?b,c}{+d}{#e:3}") }, 0},
		"a refused template":           {func() { _, sinkError = internet.StandardURITemplate.Parse("{a") }, 1},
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
	r, err := internet.StandardURI.Parse("s:" + text)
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
