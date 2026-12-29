package hubsuite_test

// The adapter of ltr8-internet: the one file of the reader that names the library, stating it as
// the shared files ask it (adapter.md of the reader's notes lists what an adapter states).

import (
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"net/netip"
	"reflect"
	"slices"
	"strings"

	"ltr8.io/internet"
)

// The commit of the hub the figures are of, which scripts/fetch-references.sh fetches.
const hubPin = "407e72020971da346507568b4f34376557ec0f4c"

// ── the shapes ──────────────────────────────────────────────────────────────────────────────

func netIsInt(v any) bool  { _, ok := v.(int64); return ok }
func netIsBool(v any) bool { _, ok := v.(bool); return ok }

// netIsText is a text, of a string or, holding a lone surrogate, of code points.
func netIsText(v any) bool {
	switch v.(type) {
	case string, Lone:
		return true
	}
	return false
}

func netIsTexts(v any) bool {
	l, ok := v.([]any)
	if !ok {
		return false
	}
	for _, x := range l {
		if !netIsText(x) {
			return false
		}
	}
	return true
}

// netOctets is n octets as a case writes them, in lower-case base16.
func netOctets(n int) Shape {
	return func(v any) bool {
		s, ok := v.(string)
		if !ok || len(s) != 2*n || strings.ToLower(s) != s {
			return false
		}
		_, err := hex.DecodeString(s)
		return err == nil
	}
}

func netObject(kinds map[string]Shape, optional ...string) Shape {
	return func(v any) bool {
		m, ok := v.(map[string]any)
		if !ok {
			return false
		}
		for k := range m {
			if _, ok := kinds[k]; !ok {
				return false
			}
		}
		for k, shape := range kinds {
			x, ok := m[k]
			if !ok && !slices.Contains(optional, k) || ok && !shape(x) {
				return false
			}
		}
		return true
	}
}

var (
	nameShape       = netObject(map[string]Shape{"ascii": netIsText, "unicode": netIsText})
	hostShape Shape = func(v any) bool {
		m, ok := v.(map[string]any)
		if !ok {
			return false
		}
		switch m["kind"] {
		case "name":
			return netObject(map[string]Shape{"kind": netIsText, "ascii": netIsText, "unicode": netIsText})(v)
		case "ipv4":
			return netObject(map[string]Shape{"kind": netIsText, "octets": netOctets(4)})(v)
		case "ipv6":
			return netObject(map[string]Shape{"kind": netIsText, "octets": netOctets(16)})(v)
		}
		return false
	}
	referenceShape = netObject(map[string]Shape{"scheme": netIsText, "userinfo": netIsText, "host": netIsText,
		"host_kind": netIsText, "port": netIsText, "path": netIsText, "query": netIsText, "fragment": netIsText,
		"relative": netIsBool}, "scheme", "userinfo", "host", "host_kind", "port", "query", "fragment")
	// A variable of an expansion: a text, a list of texts, or a map as an array of pairs.
	variableShape Shape = func(v any) bool {
		if netIsText(v) || netIsTexts(v) {
			return true
		}
		l, ok := v.([]any)
		if !ok {
			return false
		}
		for _, p := range l {
			pair, ok := p.([]any)
			if !ok || len(pair) != 2 || !netIsTexts(pair) {
				return false
			}
		}
		return true
	}
	expansionShape Shape = func(v any) bool {
		m, ok := v.(map[string]any)
		if !ok || len(m) != 2 || !netIsText(m["template"]) {
			return false
		}
		vars, ok := m["variables"].(map[string]any)
		if !ok {
			return false
		}
		for _, x := range vars {
			if !variableShape(x) {
				return false
			}
		}
		return true
	}
)

func netReasons(names []string, unindexed ...string) map[string]bool {
	out := map[string]bool{}
	for _, n := range names {
		out[n] = !slices.Contains(unindexed, n)
	}
	return out
}

func netShapes(shape Shape, names ...string) map[string]Shape {
	out := map[string]Shape{}
	for _, n := range names {
		out[n] = shape
	}
	return out
}

func netJoined(maps ...map[string]Shape) map[string]Shape {
	out := map[string]Shape{}
	for _, m := range maps {
		for k, v := range m {
			out[k] = v
		}
	}
	return out
}

var (
	addressReasons = []string{"UNEXPECTED_CHARACTER", "UNEXPECTED_END", "LEADING_ZERO", "OCTET_ABOVE_255",
		"OCTET_COUNT", "GROUP_TOO_LONG", "GROUP_COUNT", "SECOND_COMPRESSION"}
	networkReasons  = []string{"SLASH", "PREFIX_LENGTH", "PREFIX_ABOVE_WIDTH", "ADDRESS"}
	hostNameReasons = []string{"EMPTY", "PERCENT_ENCODED", "TRAILING_DOT", "EMPTY_LABEL", "NOT_AN_A_LABEL",
		"LABEL_CHARACTER", "LABEL_HYPHEN", "RESERVED_HYPHENS", "NOT_NFC", "LEADING_COMBINING_MARK",
		"CHARACTER_NOT_PERMITTED", "LABEL_TOO_LONG", "LAST_LABEL_DIGIT", "BIDI_RULE", "NAME_TOO_LONG"}
	referenceReasons = []string{"CHARACTER", "PERCENT_ENCODING", "UNCLOSED_IP_LITERAL", "AFTER_IP_LITERAL",
		"IPV6_ADDRESS", "IP_FUTURE", "PORT", "COLON_IN_FIRST_SEGMENT"}
	lengths        = []string{"min_length", "max_length"}
	networkOptions = []string{"min_prefix", "max_prefix", "within", "excluding"}
)

var listings = map[string]Listing{
	"ipv4": {Options: netShapes(netIsTexts, "within", "excluding"), Reasons: netReasons(addressReasons[:5]),
		Constraints: []string{"within", "excluding"}, Value: netOctets(4), Writes: true, WritesValue: true},
	"ipv6": {Options: netShapes(netIsTexts, "within", "excluding"), Reasons: netReasons(addressReasons),
		Constraints: []string{"within", "excluding"}, Value: netOctets(16), Writes: true, WritesValue: true},
	"cidr4": {Options: map[string]Shape{}, Reasons: netReasons(networkReasons),
		Value: netObject(map[string]Shape{"address": netOctets(4), "prefix_length": netIsInt}), Writes: true, WritesValue: true},
	"cidr6": {Options: map[string]Shape{}, Reasons: netReasons(networkReasons),
		Value: netObject(map[string]Shape{"address": netOctets(16), "prefix_length": netIsInt}), Writes: true, WritesValue: true},
	"cidr4-network": {Options: netJoined(netShapes(netIsInt, "min_prefix", "max_prefix"), netShapes(netIsTexts, "within", "excluding")),
		Reasons: netReasons(networkReasons), Constraints: append(slices.Clone(networkOptions), "zero_host_bits"),
		Defaults: []string{"zero_host_bits"},
		Value:    netObject(map[string]Shape{"address": netOctets(4), "prefix_length": netIsInt}), Writes: true, WritesValue: true},
	"cidr6-network": {Options: netJoined(netShapes(netIsInt, "min_prefix", "max_prefix"), netShapes(netIsTexts, "within", "excluding")),
		Reasons: netReasons(networkReasons), Constraints: append(slices.Clone(networkOptions), "zero_host_bits"),
		Defaults: []string{"zero_host_bits"},
		Value:    netObject(map[string]Shape{"address": netOctets(16), "prefix_length": netIsInt}), Writes: true, WritesValue: true},
	"eui48": {Options: map[string]Shape{}, Reasons: netReasons([]string{"DIGIT", "SEPARATOR", "LENGTH"}),
		Value: netOctets(6), Writes: true, WritesValue: true},
	"eui64": {Options: map[string]Shape{}, Reasons: netReasons([]string{"DIGIT", "SEPARATOR", "LENGTH"}),
		Value: netOctets(8), Writes: true, WritesValue: true},
	"host-name": {Options: netShapes(netIsBool, "allow_idn"), Reasons: netReasons(hostNameReasons, "NAME_TOO_LONG"),
		Constraints: []string{"allow_idn"}, Value: nameShape, Writes: true, WritesValue: true},
	"host": {Options: map[string]Shape{},
		Reasons: netReasons(slices.Concat(hostNameReasons, []string{"ZONE_IDENTIFIER", "NOT_IPV6", "NOT_IPV4"}), "NAME_TOO_LONG"),
		Value:   hostShape, Writes: true},
	"host-port": {Options: netJoined(netShapes(netIsBool, "allow_idn", "allow_no_port"), netShapes(netIsInt, "min_port", "max_port")),
		Reasons: netReasons([]string{"UNCLOSED_IP_LITERAL", "AFTER_IP_LITERAL", "UNBRACKETED_IPV6", "HOST", "HOST_TOO_LONG",
			"PORT", "PORT_RANGE"}, "HOST_TOO_LONG"),
		Constraints: []string{"allow_idn", "allow_no_port", "min_port", "max_port"},
		Value:       netObject(map[string]Shape{"host": hostShape, "port": netIsInt}, "port"), Writes: true, WritesValue: true},
	"mailbox": {Options: netJoined(netShapes(netIsInt, lengths...), netShapes(netIsBool, "allow_dot_atom_domain", "allow_internationalized")),
		Reasons: netReasons([]string{"MISSING_AT", "SECOND_AT", "EMPTY_LOCAL_PART", "EMPTY_DOMAIN", "EMPTY_ATOM", "CHARACTER",
			"LOCAL_PART_TOO_LONG", "DOMAIN", "DOMAIN_TOO_LONG"}, "LOCAL_PART_TOO_LONG", "DOMAIN_TOO_LONG"),
		Constraints: lengths, Defaults: []string{"max_length"}, TextConstraints: lengths,
		Value: netObject(map[string]Shape{"domain": netIsText, "local_part": netIsText})},
	"uri-reference": {Options: netJoined(netShapes(netIsInt, lengths...), netShapes(netIsBool, "allow_relative", "allow_fragment"),
		netShapes(netIsTexts, "schemes")), Reasons: netReasons(append(slices.Clone(referenceReasons), "NON_ASCII")),
		Constraints: slices.Concat(lengths, []string{"allow_relative", "schemes", "allow_fragment"}),
		Defaults:    []string{"max_length"}, TextConstraints: lengths, Value: referenceShape},
	"iri-reference": {Options: netJoined(netShapes(netIsInt, lengths...), netShapes(netIsBool, "allow_relative", "allow_fragment"),
		netShapes(netIsTexts, "schemes")), Reasons: netReasons(append(slices.Clone(referenceReasons), "PRIVATE_USE", "NOT_UCSCHAR")),
		Constraints: slices.Concat(lengths, []string{"allow_relative", "schemes", "allow_fragment"}),
		Defaults:    []string{"max_length"}, TextConstraints: lengths, Value: referenceShape},
	"punycode": {Options: map[string]Shape{}, Reasons: netReasons([]string{"TOO_LONG", "NOT_BASIC", "DIGIT", "TRUNCATED",
		"OVERFLOW", "CODE_POINT"}), Value: netIsText, Writes: true, WritesValue: true,
		WriterReasons: []string{"TOO_LONG", "CODE_POINT"}, Limits: []string{"TOO_LONG"}},
	"uri-template": {Options: netShapes(netIsInt, "min_length", "max_length", "max_level"),
		Reasons: netReasons([]string{"LITERAL", "NOT_UCSCHAR", "PERCENT_ENCODING", "UNCLOSED_EXPRESSION", "RESERVED_OPERATOR",
			"VARIABLE_NAME", "MODIFIER"}),
		Constraints: []string{"min_length", "max_length", "max_level"}, Defaults: []string{"max_length"},
		TextConstraints: lengths,
		Value:           netObject(map[string]Shape{"level": netIsInt, "variables": netIsTexts})},
	"uri-template-expansion": {Options: map[string]Shape{}, Reasons: netReasons(nil), Value: expansionShape,
		WritesValue: true, NoText: true, WriterReasons: []string{"PREFIX_OF_COMPOSITE", "NOT_UNICODE"}},
}

// ── the values ──────────────────────────────────────────────────────────────────────────────

func hexText(b []byte) string { return hex.EncodeToString(b) }

func octetsOf(v any) []byte {
	s, _ := v.(string)
	b, _ := hex.DecodeString(s)
	return b
}

func addrOf(v any) (netip.Addr, error) {
	a, ok := netip.AddrFromSlice(octetsOf(v))
	if !ok {
		return netip.Addr{}, fmt.Errorf("%v is no address", v)
	}
	return a, nil
}

func bits4(a netip.Addr) uint32 {
	b := a.As4()
	return binary.BigEndian.Uint32(b[:])
}

func bits6(a netip.Addr) (uint64, uint64) {
	b := a.As16()
	return binary.BigEndian.Uint64(b[:8]), binary.BigEndian.Uint64(b[8:])
}

func addr4(bits uint32) netip.Addr {
	var b [4]byte
	binary.BigEndian.PutUint32(b[:], bits)
	return netip.AddrFrom4(b)
}

func addr6(high, low uint64) netip.Addr {
	var b [16]byte
	binary.BigEndian.PutUint64(b[:8], high)
	binary.BigEndian.PutUint64(b[8:], low)
	return netip.AddrFrom16(b)
}

func netNum(m map[string]any, k string) int64 { n, _ := m[k].(int64); return n }

// netAsk is the answers of an accessor asked through the Asker, which counts it; of a call that
// fails, the zero answers of the accessor's results, which the fields then show.
func netAsk(ask *Asker, fn any, v any) []any {
	out, err := ask.Call(fn, v)
	if err != nil {
		t := reflect.TypeOf(fn)
		out = make([]any, t.NumOut())
		for i := range out {
			out[i] = reflect.Zero(t.Out(i)).Interface()
		}
	}
	return out
}

func netAskString(ask *Asker, fn any, v any) string { s, _ := netAsk(ask, fn, v)[0].(string); return s }

func hostFields(h internet.Host, ask *Asker) map[string]any {
	named := netAsk(ask, internet.Host.Name, h)
	if ok, _ := named[1].(bool); ok {
		n := named[0].(internet.HostName)
		return map[string]any{"kind": "name", "ascii": netAskString(ask, internet.HostName.ASCII, n),
			"unicode": netAskString(ask, internet.HostName.Unicode, n)}
	}
	addr := netAsk(ask, internet.Host.Addr, h)
	a, _ := addr[0].(netip.Addr)
	if ok, _ := addr[1].(bool); !ok {
		return map[string]any{"kind": "neither a name nor an address"}
	}
	if a.Is4() {
		return map[string]any{"kind": "ipv4", "octets": hexText(a.AsSlice())}
	}
	return map[string]any{"kind": "ipv6", "octets": hexText(a.AsSlice())}
}

// nameOf is the HostName of a case's {"ascii", "unicode"}: the library makes one by a read alone,
// so the A-label form is read by the format of no option, and its two forms held to the case's.
func nameOf(m map[string]any) (internet.HostName, error) {
	n, err := internet.StandardHostName.Parse(fmt.Sprint(m["ascii"]))
	if err != nil || n.ASCII() != m["ascii"] || n.Unicode() != m["unicode"] {
		return internet.HostName{}, fmt.Errorf("no HostName is %v", m)
	}
	return n, nil
}

func hostOf(m map[string]any) (internet.Host, error) {
	if m["kind"] == "name" {
		n, err := nameOf(m)
		if err != nil {
			return internet.Host{}, err
		}
		return internet.HostOfName(n)
	}
	a, err := addrOf(m["octets"])
	if err != nil {
		return internet.Host{}, err
	}
	return internet.HostOfAddr(a)
}

func referenceFields(r internet.IRI, ask *Asker) map[string]any {
	relative, _ := netAsk(ask, internet.IRI.IsRelative, r)[0].(bool)
	m := map[string]any{"path": netAskString(ask, internet.IRI.Path, r), "relative": relative}
	for _, part := range []struct {
		key string
		fn  any
	}{{"scheme", internet.IRI.Scheme}, {"userinfo", internet.IRI.Userinfo}, {"host", internet.IRI.Host},
		{"host_kind", internet.IRI.HostKind}, {"port", internet.IRI.Port}, {"query", internet.IRI.Query},
		{"fragment", internet.IRI.Fragment}} {
		out := netAsk(ask, part.fn, r)
		if ok, _ := out[1].(bool); ok {
			m[part.key] = out[0]
		}
	}
	return m
}

func fieldsOfFormat(name string) func(v any, ask *Asker) (any, error) {
	return func(v any, ask *Asker) (any, error) {
		switch name {
		case "ipv4", "ipv6":
			a, ok := v.(netip.Addr)
			if !ok {
				return nil, fmt.Errorf("a %T, and not a netip.Addr", v)
			}
			return hexText(a.AsSlice()), nil
		case "cidr4", "cidr6", "cidr4-network", "cidr6-network":
			p, ok := v.(netip.Prefix)
			if !ok {
				return nil, fmt.Errorf("a %T, and not a netip.Prefix", v)
			}
			return map[string]any{"address": hexText(p.Addr().AsSlice()), "prefix_length": int64(p.Bits())}, nil
		case "eui48", "eui64":
			b, ok := v.([]byte)
			if !ok {
				return nil, fmt.Errorf("a %T, and not a []byte", v)
			}
			return hexText(b), nil
		case "host-name":
			n, ok := v.(internet.HostName)
			if !ok {
				return nil, fmt.Errorf("a %T, and not a HostName", v)
			}
			return map[string]any{"ascii": netAskString(ask, internet.HostName.ASCII, n),
				"unicode": netAskString(ask, internet.HostName.Unicode, n)}, nil
		case "host":
			h, ok := v.(internet.Host)
			if !ok {
				return nil, fmt.Errorf("a %T, and not a Host", v)
			}
			return hostFields(h, ask), nil
		case "host-port":
			h, ok := v.(internet.HostPort)
			if !ok {
				return nil, fmt.Errorf("a %T, and not a HostPort", v)
			}
			host, _ := netAsk(ask, internet.HostPort.Host, h)[0].(internet.Host)
			out := map[string]any{"host": hostFields(host, ask)}
			port := netAsk(ask, internet.HostPort.Port, h)
			if ok, _ := port[1].(bool); ok {
				out["port"] = int64(port[0].(uint16))
			}
			return out, nil
		case "mailbox":
			m, ok := v.(internet.Mailbox)
			if !ok {
				return nil, fmt.Errorf("a %T, and not a Mailbox", v)
			}
			return map[string]any{"local_part": netAskString(ask, internet.Mailbox.LocalPart, m),
				"domain": netAskString(ask, internet.Mailbox.Domain, m)}, nil
		case "uri-reference", "iri-reference":
			r, ok := v.(internet.IRI)
			if !ok {
				return nil, fmt.Errorf("a %T, and not an IRI", v)
			}
			return referenceFields(r, ask), nil
		case "uri-template":
			t, ok := v.(internet.URITemplate)
			if !ok {
				return nil, fmt.Errorf("a %T, and not a URITemplate", v)
			}
			vars := []any{}
			names, ok := netAsk(ask, internet.URITemplate.Variables, t)[0].([]string)
			if !ok {
				return nil, errors.New("URITemplate.Variables answered no []string")
			}
			for _, n := range names {
				vars = append(vars, n)
			}
			level, ok := netAsk(ask, internet.URITemplate.Level, t)[0].(int)
			if !ok {
				return nil, errors.New("URITemplate.Level answered no int")
			}
			return map[string]any{"level": int64(level), "variables": vars}, nil
		case "punycode":
			s, ok := v.(string)
			if !ok {
				return nil, fmt.Errorf("a %T, and not a string", v)
			}
			return s, nil
		}
		return nil, fmt.Errorf("%s has no value read", name)
	}
}

// valueOfFormat is the library's value of a case's value.
func valueOfFormat(name string) func(fields any) (any, error) {
	return func(fields any) (any, error) {
		m, _ := fields.(map[string]any)
		switch name {
		case "ipv4", "ipv6":
			return addrOf(fields)
		case "cidr4", "cidr6", "cidr4-network", "cidr6-network":
			a, err := addrOf(m["address"])
			if err != nil {
				return nil, err
			}
			return netip.PrefixFrom(a, int(netNum(m, "prefix_length"))), nil
		case "eui48", "eui64":
			return octetsOf(fields), nil
		case "host-name":
			return nameOf(m)
		case "host":
			return hostOf(m)
		case "host-port":
			host, err := hostOf(m["host"].(map[string]any))
			if err != nil {
				return nil, err
			}
			if _, ok := m["port"]; !ok {
				return internet.NewHostNoPort(host)
			}
			return internet.NewHostPort(host, uint16(netNum(m, "port")))
		case "punycode":
			return fields, nil
		case "uri-template-expansion":
			return expansionOf(m)
		}
		return fields, nil
	}
}

// A netExpansion is the value of an expansion's case: the template, read by the standard format,
// and its variables as the library takes them.
type netExpansion struct {
	template  internet.URITemplate
	variables map[string]internet.Value
}

// expansionOf is the expansion of a case's value. A variable of a list of pairs is a map, in the
// order of its pairs; a list of texts is a list; an empty list is either, and undefined.
func expansionOf(m map[string]any) (any, error) {
	text, _ := m["template"].(string)
	t, err := internet.StandardURITemplate.Parse(text)
	if err != nil {
		return nil, fmt.Errorf("the template %q: %w", text, err)
	}
	vars := map[string]internet.Value{}
	for name, v := range m["variables"].(map[string]any) {
		switch x := v.(type) {
		case string:
			vars[name] = internet.StringValue(x)
		case []any:
			var items []string
			var pairs []internet.Pair
			for _, each := range x {
				switch y := each.(type) {
				case string:
					items = append(items, y)
				case []any:
					pairs = append(pairs, internet.Pair{Name: y[0].(string), Value: y[1].(string)})
				}
			}
			if pairs != nil {
				vars[name] = internet.PairsValue(pairs...)
			} else {
				vars[name] = internet.ListValue(items...)
			}
		default:
			return nil, fmt.Errorf("the variable %s is a %T, which no Value holds", name, v)
		}
	}
	return netExpansion{t, vars}, nil
}

// ── the reads ───────────────────────────────────────────────────────────────────────────────

// answered marks a value function's answer, which a read through it answers.
type answered struct{}

func record(calls *Calls, parts ...any) any { calls.Of = append(calls.Of, parts); return answered{} }

// valueFunction is the value functions a read by one hands, each recording what it was handed.
func valueFunction(name string) func(calls *Calls) []any {
	return func(calls *Calls) []any {
		switch name {
		case "ipv4":
			return []any{func(bits uint32) any { return record(calls, "ipv4", bits) }}
		case "ipv6":
			return []any{func(high, low uint64) any { return record(calls, "ipv6", high, low) }}
		case "cidr4-network":
			return []any{func(bits uint32, n int) any { return record(calls, "ipv4", bits, n) }}
		case "cidr6-network":
			return []any{func(high, low uint64, n int) any { return record(calls, "ipv6", high, low, n) }}
		case "eui48", "eui64":
			return []any{func(eui uint64) any { return record(calls, "eui", eui) }}
		case "host-name":
			return []any{func(name string, idn bool) any { return record(calls, "name", name, idn) }}
		case "host":
			return []any{func(name string, idn bool) any { return record(calls, "name", name, idn) },
				func(bits uint32) any { return record(calls, "ipv4", bits) },
				func(high, low uint64) any { return record(calls, "ipv6", high, low) }}
		case "host-port":
			return []any{func(name string, idn bool, port int) any { return record(calls, "name", name, idn, port) },
				func(bits uint32, port int) any { return record(calls, "ipv4", bits, port) },
				func(high, low uint64, port int) any { return record(calls, "ipv6", high, low, port) }}
		case "mailbox":
			return []any{func(mailbox string, at int) any { return record(calls, "mailbox", mailbox, at) }}
		case "uri-reference", "iri-reference":
			return []any{func(reference string, schemeEnd, userinfoEnd, hostFrom, hostTo int, hostKind string,
				portAt, pathFrom, queryAt, fragmentAt int) any {
				return record(calls, "reference", reference, schemeEnd, userinfoEnd, hostFrom, hostTo, hostKind,
					portAt, pathFrom, queryAt, fragmentAt)
			}}
		}
		return []any{func(template string, level int) any { return record(calls, "template", template, level) }}
	}
}

// hostOfParts is a host as a case states it, of what a value function was handed: a name by its
// text as read and whether it is an IDN, which the case's accepted gives as expectedHost does.
func hostOfParts(p []any) map[string]any {
	switch p[0] {
	case "name":
		return map[string]any{"kind": "name", "name": p[1], "idn": p[2]}
	case "ipv4":
		return map[string]any{"kind": "ipv4", "octets": hexText(addr4(p[1].(uint32)).AsSlice())}
	}
	return map[string]any{"kind": "ipv6", "octets": hexText(addr6(p[1].(uint64), p[2].(uint64)).AsSlice())}
}

// referenceOfParts is a reference's components of where the value function was told they stand.
func referenceOfParts(p []any) map[string]any {
	r := p[1].(string)
	at := func(i int) int { return p[i].(int) }
	schemeEnd, userinfoEnd, hostFrom, hostTo := at(2), at(3), at(4), at(5)
	kind := p[6].(string)
	portAt, pathFrom, queryAt, fragmentAt := at(7), at(8), at(9), at(10)
	out := map[string]any{"relative": schemeEnd < 0}
	if schemeEnd >= 0 {
		out["scheme"] = r[:schemeEnd]
	}
	if kind != "" {
		start := 2
		if schemeEnd >= 0 {
			start = schemeEnd + 3
		}
		if userinfoEnd >= 0 {
			out["userinfo"] = r[start:userinfoEnd]
		}
		out["host"], out["host_kind"] = r[hostFrom:hostTo], kind
		if portAt >= 0 {
			out["port"] = r[portAt+1 : pathFrom]
		}
	}
	end := len(r)
	if fragmentAt >= 0 {
		out["fragment"] = r[fragmentAt+1:]
		end = fragmentAt
	}
	if queryAt >= 0 {
		out["query"] = r[queryAt+1 : end]
		end = queryAt
	}
	out["path"] = r[pathFrom:end]
	return out
}

func throughCalls(name string) func(v any, calls *Calls) (any, error) {
	return func(v any, calls *Calls) (any, error) {
		if _, ok := v.(answered); !ok || len(calls.Of) != 1 {
			return nil, fmt.Errorf("the value function was called %d times", len(calls.Of))
		}
		p := calls.Of[0]
		switch name {
		case "ipv4", "ipv6":
			return hostOfParts(p)["octets"], nil
		case "cidr4-network":
			return map[string]any{"address": hexText(addr4(p[1].(uint32)).AsSlice()), "prefix_length": int64(p[2].(int))}, nil
		case "cidr6-network":
			return map[string]any{"address": hexText(addr6(p[1].(uint64), p[2].(uint64)).AsSlice()),
				"prefix_length": int64(p[3].(int))}, nil
		case "eui48", "eui64":
			return euiText(name, p[1].(uint64)), nil
		case "host-name":
			return map[string]any{"name": p[1], "idn": p[2]}, nil
		case "host":
			return hostOfParts(p), nil
		case "host-port":
			out := map[string]any{"host": hostOfParts(p[:len(p)-1])}
			if port := p[len(p)-1].(int); port >= 0 {
				out["port"] = int64(port)
			}
			return out, nil
		case "mailbox":
			return map[string]any{"mailbox": p[1], "at": int64(p[2].(int))}, nil
		case "uri-reference", "iri-reference":
			return referenceOfParts(p), nil
		}
		return map[string]any{"template": p[1], "level": int64(p[2].(int))}, nil
	}
}

func euiText(name string, eui uint64) string {
	var b [8]byte
	binary.BigEndian.PutUint64(b[:], eui)
	if name == "eui48" {
		return hexText(b[2:])
	}
	return hexText(b[:])
}

// expectedName is a host name's accepted as its value function is handed it: the text as read,
// and whether a label is an A-label or a U-label, which is so where its two forms differ.
func expectedName(m map[string]any, text string) map[string]any {
	return map[string]any{"name": text, "idn": m["ascii"] != m["unicode"]}
}

func expectedHost(m map[string]any, text string) map[string]any {
	if m["kind"] != "name" {
		return m
	}
	out := expectedName(m, text)
	out["kind"] = "name"
	return out
}

// expectedOfFormat is what a case's accepted asks of a value function's answer, given the text.
func expectedOfFormat(name string) func(accepted any, text string) any {
	return func(accepted any, text string) any {
		m, _ := accepted.(map[string]any)
		switch name {
		case "host-name":
			return expectedName(m, text)
		case "host":
			return expectedHost(m, text)
		case "host-port":
			hostText := text
			if !strings.HasPrefix(text, "[") {
				if at := strings.IndexByte(text, ':'); at >= 0 {
					hostText = text[:at]
				}
			}
			out := map[string]any{"host": expectedHost(m["host"].(map[string]any), hostText)}
			if p, ok := m["port"]; ok {
				out["port"] = p
			}
			return out
		case "mailbox":
			return map[string]any{"mailbox": text, "at": int64(len(m["local_part"].(string)))}
		case "uri-template":
			return map[string]any{"template": text, "level": m["level"]}
		}
		return accepted
	}
}

func throughString(v any, _ *Calls) (any, error) {
	if s, ok := v.(string); ok {
		return s, nil
	}
	return nil, fmt.Errorf("ParseString answered a %T", v)
}

func asGiven(_ any, text string) any { return text }

// valueFuncs is each format's read by a value function, raising and quiet, in its forms.
var valueFuncs = map[string][2][3]any{
	"ipv4": {{internet.ParseIPv4AddressValue[any], internet.ParseIPv4AddressValueRange[any], internet.ParseIPv4AddressValueBytes[any]},
		{internet.TryParseIPv4AddressValue[any], internet.TryParseIPv4AddressValueRange[any], internet.TryParseIPv4AddressValueBytes[any]}},
	"ipv6": {{internet.ParseIPv6AddressValue[any], internet.ParseIPv6AddressValueRange[any], internet.ParseIPv6AddressValueBytes[any]},
		{internet.TryParseIPv6AddressValue[any], internet.TryParseIPv6AddressValueRange[any], internet.TryParseIPv6AddressValueBytes[any]}},
	"cidr4-network": {{internet.ParseIPv4NetworkValue[any], internet.ParseIPv4NetworkValueRange[any], internet.ParseIPv4NetworkValueBytes[any]},
		{internet.TryParseIPv4NetworkValue[any], internet.TryParseIPv4NetworkValueRange[any], internet.TryParseIPv4NetworkValueBytes[any]}},
	"cidr6-network": {{internet.ParseIPv6NetworkValue[any], internet.ParseIPv6NetworkValueRange[any], internet.ParseIPv6NetworkValueBytes[any]},
		{internet.TryParseIPv6NetworkValue[any], internet.TryParseIPv6NetworkValueRange[any], internet.TryParseIPv6NetworkValueBytes[any]}},
	"eui48": {{internet.ParseEUIValue[any], internet.ParseEUIValueRange[any], internet.ParseEUIValueBytes[any]},
		{internet.TryParseEUIValue[any], internet.TryParseEUIValueRange[any], internet.TryParseEUIValueBytes[any]}},
	"eui64": {{internet.ParseEUIValue[any], internet.ParseEUIValueRange[any], internet.ParseEUIValueBytes[any]},
		{internet.TryParseEUIValue[any], internet.TryParseEUIValueRange[any], internet.TryParseEUIValueBytes[any]}},
	"host-name": {{internet.ParseHostNameValue[any], internet.ParseHostNameValueRange[any], internet.ParseHostNameValueBytes[any]},
		{internet.TryParseHostNameValue[any], internet.TryParseHostNameValueRange[any], internet.TryParseHostNameValueBytes[any]}},
	"host": {{internet.ParseHostValue[any], internet.ParseHostValueRange[any], internet.ParseHostValueBytes[any]},
		{internet.TryParseHostValue[any], internet.TryParseHostValueRange[any], internet.TryParseHostValueBytes[any]}},
	"host-port": {{internet.ParseHostPortValue[any], internet.ParseHostPortValueRange[any], internet.ParseHostPortValueBytes[any]},
		{internet.TryParseHostPortValue[any], internet.TryParseHostPortValueRange[any], internet.TryParseHostPortValueBytes[any]}},
	"mailbox": {{internet.ParseMailboxValue[any], internet.ParseMailboxValueRange[any], internet.ParseMailboxValueBytes[any]},
		{internet.TryParseMailboxValue[any], internet.TryParseMailboxValueRange[any], internet.TryParseMailboxValueBytes[any]}},
	"uri-reference": {{internet.ParseIRIValue[any], internet.ParseIRIValueRange[any], internet.ParseIRIValueBytes[any]},
		{internet.TryParseIRIValue[any], internet.TryParseIRIValueRange[any], internet.TryParseIRIValueBytes[any]}},
	"iri-reference": {{internet.ParseIRIValue[any], internet.ParseIRIValueRange[any], internet.ParseIRIValueBytes[any]},
		{internet.TryParseIRIValue[any], internet.TryParseIRIValueRange[any], internet.TryParseIRIValueBytes[any]}},
	// A template has no read of octets.
	"uri-template": {{internet.ParseURITemplateValue[any], internet.ParseURITemplateValueRange[any], nil},
		{internet.TryParseURITemplateValue[any], internet.TryParseURITemplateValueRange[any], nil}},
}

func readsOf(name string) []Read {
	switch name {
	case "cidr4":
		return []Read{{Name: "ParseIPv4Network", Func: [3]any{internet.ParseIPv4Network}, Kind: Raising},
			{Name: "ValidIPv4Network", Func: [3]any{internet.ValidIPv4Network}, Kind: Whether}}
	case "cidr6":
		return []Read{{Name: "ParseIPv6Network", Func: [3]any{internet.ParseIPv6Network}, Kind: Raising},
			{Name: "ValidIPv6Network", Func: [3]any{internet.ValidIPv6Network}, Kind: Whether}}
	case "punycode":
		return []Read{{Name: "DecodePunycode", Func: [3]any{internet.DecodePunycode}, Kind: Raising}}
	case "uri-template-expansion":
		return nil
	}
	var forms []Form
	if name == "uri-template" {
		forms = []Form{FormString, FormRange}
	}
	reads := []Read{
		{Name: "Parse", Kind: Raising, Forms: forms},
		{Name: "TryParse", Kind: Quiet, Forms: forms},
		{Name: "Valid", Kind: Whether, Forms: forms},
		{Name: "ParseString", Kind: Raising, Answer: throughString, Expected: asGiven, Forms: forms},
		{Name: "TryParseString", Kind: Quiet, Answer: throughString, Expected: asGiven, Forms: forms},
	}
	value := funcName(valueFuncs[name][0][0])
	expected := expectedOfFormat(name)
	reads = append(reads,
		Read{Name: value, Func: valueFuncs[name][0], Kind: Raising, Extra: valueFunction(name), Answer: throughCalls(name), Expected: expected},
		Read{Name: "Try" + value, Func: valueFuncs[name][1], Kind: Quiet, Extra: valueFunction(name), Answer: throughCalls(name), Expected: expected})
	if name == "eui48" || name == "eui64" {
		through := func(v any, _ *Calls) (any, error) {
			n, ok := v.(uint64)
			if !ok {
				return nil, fmt.Errorf("ParseUint64 answered a %T", v)
			}
			return euiText(name, n), nil
		}
		reads = append(reads, Read{Name: "ParseUint64", Kind: Raising, Answer: through},
			Read{Name: "TryParseUint64", Kind: Quiet, Answer: through})
	}
	return reads
}

// ── the writes ──────────────────────────────────────────────────────────────────────────────

// ownText is the write of a value's own text, MarshalText, under no format and no option.
func ownTextWrite[T any](marshal func(T) ([]byte, error)) Write {
	return Write{Name: "MarshalText", Func: marshal, Args: func(_, v any) ([]any, bool) {
		x, ok := v.(T)
		return []any{x}, ok
	}}
}

var ownTextWrites = map[string]Write{
	"host-name": ownTextWrite(internet.HostName.MarshalText), "host": ownTextWrite(internet.Host.MarshalText),
	"host-port": ownTextWrite(internet.HostPort.MarshalText), "mailbox": ownTextWrite(internet.Mailbox.MarshalText),
	"uri-reference": ownTextWrite(internet.IRI.MarshalText), "iri-reference": ownTextWrite(internet.IRI.MarshalText),
	"uri-template": ownTextWrite(internet.URITemplate.MarshalText),
}

func writesOf(name string) []Write {
	if w, ok := ownTextWrites[name]; ok {
		return append(methodWritesOf(name), w)
	}
	return methodWritesOf(name)
}

func methodWritesOf(name string) []Write {
	held := func(_ any, v any) ([]any, bool) { return []any{v}, v != nil }
	switch name {
	case "ipv4":
		return []Write{{"Append", held, "Writable", nil}, {"AppendBits", func(_, v any) ([]any, bool) {
			a, ok := v.(netip.Addr)
			return []any{bits4(a)}, ok && a.Is4()
		}, "WritableBits", nil}, {Name: "AddrText", Func: internet.AddrText, Args: func(_, v any) ([]any, bool) {
			a, ok := v.(netip.Addr)
			return []any{a}, ok
		}}}
	case "ipv6":
		return []Write{{"Append", held, "Writable", nil}, {"AppendBits", func(_, v any) ([]any, bool) {
			a, ok := v.(netip.Addr)
			if !ok || !a.Is6() {
				return nil, false
			}
			high, low := bits6(a)
			return []any{high, low}, true
		}, "WritableBits", nil}, {Name: "AddrText", Func: internet.AddrText, Args: func(_, v any) ([]any, bool) {
			a, ok := v.(netip.Addr)
			return []any{a}, ok
		}}}
	case "cidr4-network":
		return []Write{{"Append", held, "Writable", nil}, {"AppendBits", func(_, v any) ([]any, bool) {
			p, ok := v.(netip.Prefix)
			return []any{bits4(p.Addr()), p.Bits()}, ok && p.Addr().Is4()
		}, "WritableBits", nil}}
	case "cidr6-network":
		return []Write{{"Append", held, "Writable", nil}, {"AppendBits", func(_, v any) ([]any, bool) {
			p, ok := v.(netip.Prefix)
			if !ok || !p.Addr().Is6() {
				return nil, false
			}
			high, low := bits6(p.Addr())
			return []any{high, low, p.Bits()}, true
		}, "WritableBits", nil}}
	case "eui48", "eui64":
		width := map[string]int{"eui48": 6, "eui64": 8}[name]
		return []Write{{"Append", held, "Writable", nil}, {"AppendUint64", func(_, v any) ([]any, bool) {
			b, ok := v.([]byte)
			if !ok || len(b) != width {
				return nil, false
			}
			var n uint64
			for _, o := range b {
				n = n<<8 | uint64(o)
			}
			return []any{n}, true
		}, "WritableUint64", nil}}
	case "host-name", "mailbox", "uri-reference", "iri-reference", "uri-template":
		return []Write{{"Append", held, "Writable", nil}}
	case "host", "host-port":
		port := func(v any) (int, internet.Host, bool) {
			if h, ok := v.(internet.Host); ok {
				return 0, h, ok
			}
			hp, ok := v.(internet.HostPort)
			p, has := hp.Port()
			if !has {
				return -1, hp.Host(), ok
			}
			return int(p), hp.Host(), ok
		}
		of := func(v6 bool) func(_, v any) ([]any, bool) {
			return func(_, v any) ([]any, bool) {
				p, h, ok := port(v)
				a, isAddr := h.Addr()
				if !ok || !isAddr || a.Is4() == v6 {
					return nil, false
				}
				var args []any
				if v6 {
					high, low := bits6(a)
					args = []any{high, low}
				} else {
					args = []any{bits4(a)}
				}
				if name == "host-port" {
					args = append(args, p)
				}
				return args, true
			}
		}
		return []Write{{"Append", held, "Writable", nil}, {"AppendIPv4Bits", of(false), "WritableIPv4Bits", nil},
			{"AppendIPv6Bits", of(true), "WritableIPv6Bits", nil}}
	case "cidr4", "cidr6":
		v6 := name == "cidr6"
		return []Write{{Name: "NetworkText", Func: internet.NetworkText, Args: func(_, v any) ([]any, bool) {
			p, ok := v.(netip.Prefix)
			return []any{p}, ok && p.Addr().Is6() == v6
		}}}
	case "punycode":
		return []Write{{Name: "EncodePunycode", Func: internet.EncodePunycode, Args: func(_, v any) ([]any, bool) {
			text, ok := v.(string)
			return []any{text}, ok
		}}}
	case "uri-template-expansion":
		return []Write{{Name: "ExpandMap", Func: internet.URITemplate.ExpandMap,
			Args: func(_, v any) ([]any, bool) {
				e, ok := v.(netExpansion)
				return []any{e.template, e.variables}, ok
			}}}
	}
	return nil
}

// ── the formats ─────────────────────────────────────────────────────────────────────────────

// networks is a list of networks' texts as the library takes it, each read as cidr4 or cidr6
// reads it by its family; an empty list is a list, which the library refuses.
func networks(v any) ([]netip.Prefix, error) {
	out := []netip.Prefix{}
	for _, x := range v.([]any) {
		s := x.(string)
		read := internet.ParseIPv4Network
		if strings.Contains(s, ":") {
			read = internet.ParseIPv6Network
		}
		p, err := read(s)
		if err != nil {
			return nil, fmt.Errorf("%q is no network", s)
		}
		out = append(out, p)
	}
	return out, nil
}

func texts(v any) []string {
	out := []string{}
	for _, x := range v.([]any) {
		out = append(out, x.(string))
	}
	return out
}

func int64Option(options map[string]any, name string) *int64 {
	if n, ok := options[name].(int64); ok {
		return &n
	}
	return nil
}

func intOption(options map[string]any, name string) *int {
	if n, ok := options[name].(int64); ok {
		i := int(n)
		if int64(i) != n {
			return nil
		}
		return &i
	}
	return nil
}

func boolOption(options map[string]any, name string) *bool {
	if b, ok := options[name].(bool); ok {
		return &b
	}
	return nil
}

func listOption(options map[string]any, name string) ([]netip.Prefix, error) {
	if v, ok := options[name]; ok {
		return networks(v)
	}
	return nil, nil
}

func optionsOf(name string) func(map[string]any, *Callers) (any, error) {
	return func(options map[string]any, callers *Callers) (any, error) {
		var read, write any
		if callers != nil {
			read, write = callers.Read, callers.Write
		}
		within, err := listOption(options, "within")
		if err != nil {
			return nil, err
		}
		excluding, err := listOption(options, "excluding")
		if err != nil {
			return nil, err
		}
		switch name {
		case "ipv4":
			o := internet.IPv4AddressOptions{Within: within, Excluding: excluding}
			o.ReadRefusal, _ = read.(internet.IPv4AddressReadRefusal)
			o.WriteRefusal, _ = write.(internet.IPv4AddressWriteRefusal)
			return o, nil
		case "ipv6":
			o := internet.IPv6AddressOptions{Within: within, Excluding: excluding}
			o.ReadRefusal, _ = read.(internet.IPv6AddressReadRefusal)
			o.WriteRefusal, _ = write.(internet.IPv6AddressWriteRefusal)
			return o, nil
		case "cidr4-network":
			o := internet.IPv4NetworkOptions{MinPrefix: int64Option(options, "min_prefix"), MaxPrefix: int64Option(options, "max_prefix"),
				Within: within, Excluding: excluding}
			o.ReadRefusal, _ = read.(internet.IPv4NetworkReadRefusal)
			o.WriteRefusal, _ = write.(internet.IPv4NetworkWriteRefusal)
			return o, nil
		case "cidr6-network":
			o := internet.IPv6NetworkOptions{MinPrefix: int64Option(options, "min_prefix"), MaxPrefix: int64Option(options, "max_prefix"),
				Within: within, Excluding: excluding}
			o.ReadRefusal, _ = read.(internet.IPv6NetworkReadRefusal)
			o.WriteRefusal, _ = write.(internet.IPv6NetworkWriteRefusal)
			return o, nil
		case "eui48", "eui64":
			o := internet.EUIOptions{Width: map[string]internet.EUIWidth{"eui48": internet.EUI48, "eui64": internet.EUI64}[name]}
			o.ReadRefusal, _ = read.(internet.EUIReadRefusal)
			o.WriteRefusal, _ = write.(internet.EUIWriteRefusal)
			return o, nil
		case "host-name":
			o := internet.HostNameOptions{AllowIDN: boolOption(options, "allow_idn")}
			o.ReadRefusal, _ = read.(internet.HostNameReadRefusal)
			o.WriteRefusal, _ = write.(internet.HostNameWriteRefusal)
			return o, nil
		case "host":
			o := internet.HostOptions{}
			o.ReadRefusal, _ = read.(internet.HostReadRefusal)
			o.WriteRefusal, _ = write.(internet.HostWriteRefusal)
			return o, nil
		case "host-port":
			o := internet.HostPortOptions{AllowIDN: boolOption(options, "allow_idn"), AllowNoPort: boolOption(options, "allow_no_port"),
				MinPort: intOption(options, "min_port"), MaxPort: intOption(options, "max_port")}
			o.ReadRefusal, _ = read.(internet.HostPortReadRefusal)
			o.WriteRefusal, _ = write.(internet.HostPortWriteRefusal)
			return o, nil
		case "mailbox":
			o := internet.MailboxOptions{AllowDotAtomDomain: options["allow_dot_atom_domain"] == true,
				AllowInternationalized: options["allow_internationalized"] == true,
				MinLength:              int64Option(options, "min_length"), MaxLength: int64Option(options, "max_length")}
			o.ReadRefusal, _ = read.(internet.MailboxReadRefusal)
			o.WriteRefusal, _ = write.(internet.MailboxWriteRefusal)
			return o, nil
		case "uri-reference", "iri-reference":
			o := internet.IRIOptions{Grammar: internet.GrammarIRI, MinLength: int64Option(options, "min_length"),
				MaxLength: int64Option(options, "max_length"), AllowRelative: boolOption(options, "allow_relative"),
				AllowFragment: boolOption(options, "allow_fragment")}
			if name == "uri-reference" {
				o.Grammar = internet.GrammarURI
			}
			if v, ok := options["schemes"]; ok {
				o.Schemes = texts(v)
			}
			o.ReadRefusal, _ = read.(internet.IRIReadRefusal)
			o.WriteRefusal, _ = write.(internet.IRIWriteRefusal)
			return o, nil
		}
		o := internet.URITemplateOptions{MinLength: int64Option(options, "min_length"), MaxLength: int64Option(options, "max_length"),
			MaxLevel: intOption(options, "max_level")}
		o.ReadRefusal, _ = read.(internet.URITemplateReadRefusal)
		o.WriteRefusal, _ = write.(internet.URITemplateWriteRefusal)
		return o, nil
	}
}

func handed(method string, h map[string]any) PortRefusal {
	p := PortRefusal{Index: -1, Count: -1}
	at := func(k string) int { n, _ := h[k].(int); return n }
	figure := func(k string) any {
		switch n := h[k].(type) {
		case int64:
			return n
		case int:
			return int64(n)
		}
		return nil
	}
	switch method {
	case "Syntax":
		p.Kind, p.Name, p.Index = KindSyntax, fmt.Sprint(h["reason"]), at("index")
	case "Constraint":
		p.Kind, p.Name = KindConstraint, fmt.Sprint(h["constraint"])
	case "HostBits":
		p.Kind, p.Name = KindConstraint, string(internet.ConstraintZeroHostBits)
	case "Bound":
		p.Kind, p.Name, p.Bound = KindConstraint, fmt.Sprint(h["constraint"]), figure("bound")
	case "Length":
		count, _ := h["count"].(int64)
		p.Kind, p.Name, p.Count, p.Bound = KindConstraint, fmt.Sprint(h["constraint"]), count, figure("bound")
	case "Unwritable":
		p.Kind, p.Name = KindUnwritable, fmt.Sprint(h["reason"])
	default:
		p.Kind, p.Name = "no refusal of the library", method
	}
	return p
}

func lengthRefusal(constraint internet.Constraint, count, bound int64) PortRefusal {
	p := PortRefusal{Kind: KindConstraint, Name: string(constraint), Index: -1, Count: count}
	if bound != -1 {
		p.Bound = bound
	}
	return p
}

// refusal is the library's refusal as the reader holds it.
func refusal(err error) (PortRefusal, bool) {
	syntax := func(reason internet.Reason, index int) (PortRefusal, bool) {
		return PortRefusal{Kind: KindSyntax, Name: string(reason), Index: index, Count: -1}, true
	}
	constraint := func(c internet.Constraint) (PortRefusal, bool) {
		return PortRefusal{Kind: KindConstraint, Name: string(c), Index: -1, Count: -1}, true
	}
	switch e := err.(type) {
	case *internet.AddressSyntaxError:
		return syntax(e.Reason, e.Index)
	case *internet.NetworkSyntaxError:
		return syntax(e.Reason, e.Index)
	case *internet.EUISyntaxError:
		return syntax(e.Reason, e.Index)
	case *internet.HostSyntaxError:
		return syntax(e.Reason, e.Index)
	case *internet.HostPortSyntaxError:
		return syntax(e.Reason, e.Index)
	case *internet.MailboxSyntaxError:
		return syntax(e.Reason, e.Index)
	case *internet.IRISyntaxError:
		return syntax(e.Reason, e.Index)
	case *internet.URITemplateSyntaxError:
		return syntax(e.Reason, e.Index)
	case *internet.PunycodeSyntaxError:
		return syntax(e.Reason, e.Index)
	case *internet.AddressConstraintError:
		return constraint(e.Constraint)
	case *internet.NetworkConstraintError:
		return constraint(e.Constraint)
	case *internet.HostNameConstraintError:
		return constraint(e.Constraint)
	case *internet.HostPortConstraintError:
		return constraint(e.Constraint)
	case *internet.MailboxConstraintError:
		return lengthRefusal(e.Constraint, e.Count, e.Bound), true
	case *internet.IRIConstraintError:
		return lengthRefusal(e.Constraint, e.Count, e.Bound), true
	case *internet.URITemplateConstraintError:
		return lengthRefusal(e.Constraint, e.Count, e.Bound), true
	case *internet.PunycodeLimitError:
		return PortRefusal{Kind: KindLimit, Name: string(e.Limit), Index: e.Index, Count: -1, Bound: e.Bound}, true
	case *internet.TextError:
		return PortRefusal{Kind: KindUnwritable, Name: string(e.Reason), Index: -1, Count: -1}, true
	case *internet.ExpansionError:
		return PortRefusal{Kind: KindUnwritable, Name: string(e.Reason), Index: -1, Count: -1}, true
	}
	return PortRefusal{}, false
}

func typeOf[T any]() reflect.Type { return reflect.TypeFor[T]() }

func refusalTypesOf(name string) map[Kind]reflect.Type {
	text := typeOf[*internet.TextError]()
	switch name {
	case "ipv4", "ipv6":
		return map[Kind]reflect.Type{KindSyntax: typeOf[*internet.AddressSyntaxError](),
			KindConstraint: typeOf[*internet.AddressConstraintError](), KindUnwritable: text}
	case "cidr4", "cidr6", "cidr4-network", "cidr6-network":
		return map[Kind]reflect.Type{KindSyntax: typeOf[*internet.NetworkSyntaxError](),
			KindConstraint: typeOf[*internet.NetworkConstraintError](), KindUnwritable: text}
	case "eui48", "eui64":
		return map[Kind]reflect.Type{KindSyntax: typeOf[*internet.EUISyntaxError](), KindUnwritable: text}
	case "host-name":
		return map[Kind]reflect.Type{KindSyntax: typeOf[*internet.HostSyntaxError](),
			KindConstraint: typeOf[*internet.HostNameConstraintError]()}
	case "host":
		return map[Kind]reflect.Type{KindSyntax: typeOf[*internet.HostSyntaxError]()}
	case "host-port":
		return map[Kind]reflect.Type{KindSyntax: typeOf[*internet.HostPortSyntaxError](),
			KindConstraint: typeOf[*internet.HostPortConstraintError](), KindUnwritable: text}
	case "mailbox":
		return map[Kind]reflect.Type{KindSyntax: typeOf[*internet.MailboxSyntaxError](),
			KindConstraint: typeOf[*internet.MailboxConstraintError]()}
	case "uri-reference", "iri-reference":
		return map[Kind]reflect.Type{KindSyntax: typeOf[*internet.IRISyntaxError](),
			KindConstraint: typeOf[*internet.IRIConstraintError]()}
	case "uri-template":
		return map[Kind]reflect.Type{KindSyntax: typeOf[*internet.URITemplateSyntaxError](),
			KindConstraint: typeOf[*internet.URITemplateConstraintError]()}
	case "punycode":
		return map[Kind]reflect.Type{KindSyntax: typeOf[*internet.PunycodeSyntaxError](),
			KindLimit: typeOf[*internet.PunycodeLimitError]()}
	}
	return map[Kind]reflect.Type{KindUnwritable: typeOf[*internet.ExpansionError]()}
}

var factories = map[string]any{"ipv4": internet.NewIPv4AddressFormat, "ipv6": internet.NewIPv6AddressFormat,
	"cidr4-network": internet.NewIPv4NetworkFormat, "cidr6-network": internet.NewIPv6NetworkFormat,
	"eui48": internet.NewEUIFormat, "eui64": internet.NewEUIFormat, "host-name": internet.NewHostNameFormat,
	"host": internet.NewHostFormat, "host-port": internet.NewHostPortFormat, "mailbox": internet.NewMailboxFormat,
	"uri-reference": internet.NewIRIFormat, "iri-reference": internet.NewIRIFormat,
	"uri-template": internet.NewURITemplateFormat}

var standards = map[string][2]any{"ipv4": {"StandardIPv4Address", internet.StandardIPv4Address},
	"ipv6":          {"StandardIPv6Address", internet.StandardIPv6Address},
	"cidr4-network": {"StandardIPv4Network", internet.StandardIPv4Network},
	"cidr6-network": {"StandardIPv6Network", internet.StandardIPv6Network},
	"eui48":         {"StandardEUI", internet.StandardEUI}, "eui64": {"StandardEUI64", internet.StandardEUI64},
	"host-name": {"StandardHostName", internet.StandardHostName}, "host": {"StandardHost", internet.StandardHost},
	"host-port": {"StandardHostPort", internet.StandardHostPort}, "mailbox": {"StandardMailbox", internet.StandardMailbox},
	"uri-reference": {"StandardURI", internet.StandardURI}, "iri-reference": {"StandardIRI", internet.StandardIRI},
	"uri-template": {"StandardURITemplate", internet.StandardURITemplate}}

var refusalInterfaces = map[string][2]reflect.Type{
	"ipv4":          {typeOf[internet.IPv4AddressReadRefusal](), typeOf[internet.IPv4AddressWriteRefusal]()},
	"ipv6":          {typeOf[internet.IPv6AddressReadRefusal](), typeOf[internet.IPv6AddressWriteRefusal]()},
	"cidr4-network": {typeOf[internet.IPv4NetworkReadRefusal](), typeOf[internet.IPv4NetworkWriteRefusal]()},
	"cidr6-network": {typeOf[internet.IPv6NetworkReadRefusal](), typeOf[internet.IPv6NetworkWriteRefusal]()},
	"eui48":         {typeOf[internet.EUIReadRefusal](), typeOf[internet.EUIWriteRefusal]()},
	"eui64":         {typeOf[internet.EUIReadRefusal](), typeOf[internet.EUIWriteRefusal]()},
	"host-name":     {typeOf[internet.HostNameReadRefusal](), typeOf[internet.HostNameWriteRefusal]()},
	"host":          {typeOf[internet.HostReadRefusal](), typeOf[internet.HostWriteRefusal]()},
	"host-port":     {typeOf[internet.HostPortReadRefusal](), typeOf[internet.HostPortWriteRefusal]()},
	"mailbox":       {typeOf[internet.MailboxReadRefusal](), typeOf[internet.MailboxWriteRefusal]()},
	"uri-reference": {typeOf[internet.IRIReadRefusal](), typeOf[internet.IRIWriteRefusal]()},
	"iri-reference": {typeOf[internet.IRIReadRefusal](), typeOf[internet.IRIWriteRefusal]()},
	"uri-template":  {typeOf[internet.URITemplateReadRefusal](), typeOf[internet.URITemplateWriteRefusal]()},
}

func callersOf(name string) func(read, write *Caller) (any, any) {
	return func(r, w *Caller) (any, any) {
		switch name {
		case "ipv4":
			return callerIPv4AddressReadRefusal{r}, callerIPv4AddressWriteRefusal{w}
		case "ipv6":
			return callerIPv6AddressReadRefusal{r}, callerIPv6AddressWriteRefusal{w}
		case "cidr4-network":
			return callerIPv4NetworkReadRefusal{r}, callerIPv4NetworkWriteRefusal{w}
		case "cidr6-network":
			return callerIPv6NetworkReadRefusal{r}, callerIPv6NetworkWriteRefusal{w}
		case "eui48", "eui64":
			return callerEUIReadRefusal{r}, callerEUIWriteRefusal{w}
		case "host-name":
			return callerHostNameReadRefusal{r}, callerHostNameWriteRefusal{w}
		case "host":
			return callerHostReadRefusal{r}, callerHostWriteRefusal{w}
		case "host-port":
			return callerHostPortReadRefusal{r}, callerHostPortWriteRefusal{w}
		case "mailbox":
			return callerMailboxReadRefusal{r}, callerMailboxWriteRefusal{w}
		case "uri-reference", "iri-reference":
			return callerIRIReadRefusal{r}, callerIRIWriteRefusal{w}
		}
		return callerURITemplateReadRefusal{r}, callerURITemplateWriteRefusal{w}
	}
}

// accessors are the methods of a format that answer an option, which a case asks through the
// format its options make.
var accessors = []string{"Within", "Excluding", "MinPrefix", "MaxPrefix", "Width", "AllowIDN", "AllowNoPort",
	"MinPort", "MaxPort", "AllowDotAtomDomain", "AllowInternationalized", "MinLength", "MaxLength", "Grammar",
	"Schemes", "AllowRelative", "AllowFragment", "MaxLevel"}

// unasked is the methods of a format no question asks, each with why.
func unasked(name string) map[string]string {
	out := map[string]string{}
	f, ok := factories[name]
	if !ok {
		return nil
	}
	t := reflect.TypeOf(f).Out(0)
	for i := range t.NumMethod() {
		m := t.Method(i).Name
		switch {
		case slices.Contains(accessors, m):
			out[m] = "an accessor of an option, which the format the case's options make holds"
		}
	}
	return out
}

func formatAdapter(name string) *FormatAdapter {
	fa := &FormatAdapter{
		Listing:      listings[name],
		Reads:        readsOf(name),
		Writes:       writesOf(name),
		RefusalTypes: refusalTypesOf(name),
		Value:        valueOfFormat(name),
		FieldsAsk:    fieldsOfFormat(name),
		Around:       [2]string{"\U0001F40D\xff", "\xfe\U0001F980"},
		AroundOctets: [2][]byte{[]byte("\xc2\xa7\xff"), []byte("\xfe\xe2\x80\xa0")},
		Continues:    [2]string{"1", "0"},
	}
	switch name {
	case "eui48", "eui64":
		fa.Continues = [2]string{"E", "F"}
	case "host-name", "host", "mailbox", "uri-reference", "iri-reference", "uri-template":
		fa.Continues = [2]string{"a", "b"}
	case "host-port":
		fa.Continues = [2]string{"a", "0"}
	case "punycode":
		fa.Continues = [2]string{"a", "b"}
		fa.WriterLimits = map[string]string{"TOO_LONG": "TOO_LONG"}
	}
	if f, ok := factories[name]; ok {
		fa.Factory, fa.Options = f, optionsOf(name)
		fa.StandardName, fa.Standard = standards[name][0].(string), standards[name][1]
		fa.WriteText = &WriteText{"AppendString", "WritableString"}
		fa.Refusals, fa.Callers, fa.Handed = refusalInterfaces[name], callersOf(name), handed
		fa.OptionsRefusal = typeOf[*internet.OptionError]()
		fa.Spelling = spellingOf(name)
		fa.Unasked = unasked(name)
	}
	fa.HiddenParts = hiddenParts[name]
	if name == "ipv4" || name == "ipv6" {
		fa.UnderNoOption = map[string]string{"AddrText": "the plain write of an address, a function of " +
			"the value alone, which takes no option (the hub's docs/surface.md, Write an address)"}
	}
	if _, ok := ownTextWrites[name]; ok {
		fa.UnderNoOption = map[string]string{"MarshalText": "the value's own text, under no format, " +
			"which takes no option (the README's JSON and text forms)"}
	}
	if name == "host" || name == "host-port" {
		fa.Declines = map[string]Decline{"AppendIPv4Bits": otherFamily(false), "AppendIPv6Bits": otherFamily(true)}
	}
	return fa
}

// spellingOf is the text a write of a case's value would write, which a caller's write refusal is
// handed: the standard format's write, which refuses no value of its type; and of a format whose
// value is its text, the text read.
func spellingOf(name string) func(c *Case, fields any) (string, bool) {
	return func(c *Case, fields any) (string, bool) {
		switch name {
		case "mailbox", "uri-reference", "iri-reference", "uri-template":
			return string(c.Input), c.HasInput
		}
		v, err := valueOfFormat(name)(fields)
		if err != nil {
			return "", false
		}
		var b []byte
		switch x := v.(type) {
		case netip.Addr:
			t, err := internet.AddrText(x)
			return t, err == nil
		case netip.Prefix:
			t, err := internet.NetworkText(x)
			return t, err == nil
		case internet.HostName:
			b, err = internet.StandardHostName.Append(nil, x)
		case internet.Host:
			b, err = internet.StandardHost.Append(nil, x)
		case internet.HostPort:
			b, err = internet.StandardHostPort.Append(nil, x)
		default:
			return "", false
		}
		return string(b), err == nil
	}
}

// The parts of a text a refusal must not hold whatever their length.

// userinfoOf is a reference's userinfo: what is before the last "@" of its authority.
func userinfoOf(c *Case) []string {
	rest := string(c.Input)
	if _, after, ok := strings.Cut(rest, "//"); ok {
		rest = after
	}
	if end := strings.IndexAny(rest, "/?#"); end >= 0 {
		rest = rest[:end]
	}
	if at := strings.LastIndex(rest, "@"); at > 0 {
		return []string{rest[:at]}
	}
	return nil
}

// localPartOf is a mailbox's local part, before its last "@"; and of a host and port, what a
// caller wrote before an "@", which no host holds.
func localPartOf(c *Case) []string {
	text := string(c.Input)
	if at := strings.LastIndex(text, "@"); at > 0 {
		return []string{text[:at]}
	}
	return nil
}

// zoneOf is an address's zone, after its "%".
func zoneOf(c *Case) []string {
	_, zone, ok := strings.Cut(string(c.Input), "%")
	if zone = strings.TrimRight(zone, "]:0123456789"); !ok || zone == "" {
		return nil
	}
	return []string{zone}
}

// zoneOrLocalPartOf is both, of a host and port.
func zoneOrLocalPartOf(c *Case) []string { return append(zoneOf(c), localPartOf(c)...) }

var hiddenParts = map[string]func(*Case) []string{
	"uri-reference": userinfoOf, "iri-reference": userinfoOf, "mailbox": localPartOf,
	"ipv6": zoneOf, "host": zoneOf, "host-port": zoneOrLocalPartOf,
}

func otherFamilyNetwork(c *Case) bool {
	v6 := c.Format == "ipv6" || c.Format == "cidr6-network"
	if !v6 && c.Format != "ipv4" && c.Format != "cidr4-network" {
		return false
	}
	for _, option := range []string{"within", "excluding"} {
		l, _ := c.Options[option].([]any)
		for _, x := range l {
			if s, _ := x.(string); strings.Contains(s, ":") != v6 {
				return true
			}
		}
	}
	return false
}

// Why the methods of a value are set aside.
const (
	ownText = "fmt.Stringer, the value's own text, which the write MarshalText, asked by the suite, " +
		"writes too; TestMarshalTextIsTheValuesOwnText"
	readOwnText = "the read of the value's own text, under no format, as the standard format reads it, " +
		"which no case states; TestMarshalTextIsTheValuesOwnText"
)

// otherFamily declines a host of no address of the family, a name among them.
func otherFamily(v6 bool) Decline {
	why := "a host that is a name or an IPv6 address, which the bits of an IPv4 address cannot hold"
	if v6 {
		why = "a host that is a name or an IPv4 address, which the bits of an IPv6 address cannot hold"
	}
	return Decline{Why: why, Of: func(_, v any) bool {
		h, ok := v.(internet.Host)
		if hp, isHP := v.(internet.HostPort); isHP {
			h, ok = hp.Host(), true
		}
		a, isAddr := h.Addr()
		return ok && (!isAddr || a.Is6() != v6)
	}}
}

func portAdapter() *Adapter {
	formats := map[string]*FormatAdapter{}
	for name := range listings {
		formats[name] = formatAdapter(name)
	}
	lone := "a Go string is of bytes, and holds no lone surrogate; the port reads octets"
	return &Adapter{
		Hub: "ltr8-internet", Pin: hubPin, Root: "..", Fetched: ".references/hubs/ltr8-internet",
		Script: "../scripts/fetch-references.sh", Source: "..",
		Formats: formats,
		Counts:  internetCounts,
		SetAside: map[string]string{
			"Host.UnmarshalText":        readOwnText,
			"Host.String":               ownText,
			"HostName.UnmarshalText":    readOwnText,
			"HostName.String":           ownText,
			"HostPort.UnmarshalText":    readOwnText,
			"HostPort.String":           ownText,
			"IRI.UnmarshalText":         readOwnText,
			"IRI.String":                ownText,
			"Mailbox.UnmarshalText":     readOwnText,
			"Mailbox.String":            ownText,
			"URITemplate.UnmarshalText": readOwnText,
			"URITemplate.String":        ownText,
			"Host.IsZero":               "a test of the zero value, which no case states; TestZeroValues",
			"HostName.IsZero":           "a test of the zero value, which no case states; TestZeroValues",
			"URITemplate.Expand":        "the expansion through a caller's function of the names, which ExpandMap, asked by each case of uri-template-expansion, calls; TestAPrefixOfACompositeIsRefusedAtTheName",
			"HostOfAddr":                "a maker of a host, which the adapter's Value calls of a case's fields; TestTheWriteRuleOfAHost",
			"HostOfName":                "a maker of a host, which the adapter's Value calls of a case's fields; TestTheWriteRuleOfAHost",
			"NewHostPort":               "a maker of a host and port, which the adapter's Value calls of a case's fields; TestTheWriteRuleOfAHost",
			"NewHostNoPort":             "a maker of a host and port, which the adapter's Value calls of a case's fields; TestTheWriteRuleOfAHost",
			"StringValue":               "a maker of a variable of an expansion, which the adapter's Value calls of a case's variables; TestAPrefixOfACompositeIsRefusedAtTheName",
			"ListValue":                 "a maker of a variable of an expansion, which the adapter's Value calls of a case's variables; TestAPrefixOfACompositeIsRefusedAtTheName",
			"PairsValue":                "a maker of a variable of an expansion, which the adapter's Value calls of a case's variables; TestValuesAreCopies",
			"IDNABidiViolation":         "a check of a label by IDNA2008 alone, which no format of the suite is; TestEachBidiRule",
			"IDNACharacterViolation":    "a check of a label by IDNA2008 alone, which no format of the suite is; TestContextRulesApplyPerOccurrence",
			"IDNAHasRightToLeft":        "whether a label holds a right-to-left character, which the Bidi rule of a host name asks; TestEachBidiRule",
			"IDNAPropertyOf":            "a code point's property by IDNA2008, which no format of the suite is; TestEveryCodePointHasItsDerivedProperty",
			"NetworkContains":           "a judgement of two networks, which no case states; TestNetworkContains",
			"NetworkHalves":             "a network's two halves, which no case states; TestNetworkHalves",
			"ErrNoText":                 "the error of a Value's text, which has none and which no case states; TestJSON",
			"ErrZero":                   "the error of a zero value's text, which no case states; TestZeroValues",
		},
		Refusal:    refusal,
		FieldsAsks: []string{"Host.Addr", "Host.Name", "HostName.ASCII", "HostName.Unicode", "HostPort.Host", "HostPort.Port", "IRI.Fragment", "IRI.Host", "IRI.HostKind", "IRI.IsRelative", "IRI.Path", "IRI.Port", "IRI.Query", "IRI.Scheme", "IRI.Userinfo", "Mailbox.Domain", "Mailbox.LocalPart", "URITemplate.Level", "URITemplate.Variables"},
		Wraps: map[reflect.Type][]reflect.Type{
			typeOf[*internet.HostPortSyntaxError](): {typeOf[*internet.HostSyntaxError]()},
		},
		Declared: map[string]string{
			capLone:       lone,
			"NOT_UNICODE": lone,
			"CODE_POINT":  lone,
		},
		Own:      map[string]func(*Case) bool{"other_family_network": otherFamilyNetwork},
		Untabled: map[string]string{"constraint zero_host_bits": "The options"},
		Uncased: map[string]map[string]string{"host": {
			"BIDI_RULE":              "a reason of the name a host reads, which the cases of host-name state",
			"LEADING_COMBINING_MARK": "a reason of the name a host reads, which the cases of host-name state",
			"NAME_TOO_LONG":          "a reason of the name a host reads, which the cases of host-name state",
			"NOT_AN_A_LABEL":         "a reason of the name a host reads, which the cases of host-name state",
		}},
		Sections: map[string]Section{
			"What a refusal holds": {Why: "the rule of the contract's Judging a case, held of every refusal"},
			"A write":              {Why: "the writes of each format, asked through each case that writes, AddrText and MarshalText under no option"},
			"The length of a text": {Why: "the options of a length, asked through each case that sets them, " +
				"and punycode's limit through its reads and its write"},
			"The choices":         {Why: "the choices, asked through their cases"},
			"The Unicode version": {Why: "the host's version of Unicode, Go's, which a case is asked on and no question asks of"},
			"Disputed cases":      {Why: "no case is disputed, and the reader reads none"},
			"The tools":           {Why: "the hub's tools, of which the shared tests run the plants"},
		},
	}
}

// The figures at the pin: the cases judged, those each declaration skips, and each entry point's
// questions over them.
var internetCounts = Counts{
	Run:     8981,
	Skipped: map[string]int{"CODE_POINT": 4, "NOT_UNICODE": 5, "lone_surrogates": 121},
	Asked: map[string]int{
		"AddrText":                                719,
		"AddrText again":                          87,
		"Append(into a full slice)":               4848,
		"Append(into a full slice) again":         957,
		"Append(into room)":                       4848,
		"Append(into room) again":                 957,
		"AppendBits(into a full slice)":           2422,
		"AppendBits(into a full slice) again":     477,
		"AppendBits(into room)":                   2422,
		"AppendBits(into room) again":             477,
		"AppendIPv4Bits(into a full slice)":       61,
		"AppendIPv4Bits(into a full slice) again": 15,
		"AppendIPv4Bits(into room)":               61,
		"AppendIPv4Bits(into room) again":         15,
		"AppendIPv6Bits(into a full slice)":       160,
		"AppendIPv6Bits(into a full slice) again": 18,
		"AppendIPv6Bits(into room)":               160,
		"AppendIPv6Bits(into room) again":         18,
		"AppendString(into a full slice)":         21562,
		"AppendString(into room)":                 21562,
		"AppendUint64(into a full slice)":         160,
		"AppendUint64(into room)":                 160,
		"DecodePunycode(a string)":                158,
		"EncodePunycode":                          141,
		"ExpandMap":                               661,
		"Host.Addr":                               5467,
		"Host.Name":                               25725,
		"HostName.ASCII":                          52814,
		"HostName.Unicode":                        52814,
		"HostPort.Host":                           17517,
		"HostPort.Port":                           17517,
		"IRI.Fragment":                            73321,
		"IRI.Host":                                73321,
		"IRI.HostKind":                            73321,
		"IRI.IsRelative":                          73321,
		"IRI.Path":                                73321,
		"IRI.Port":                                73321,
		"IRI.Query":                               73321,
		"IRI.Scheme":                              73321,
		"IRI.Userinfo":                            73321,
		"Mailbox.Domain":                          22792,
		"Mailbox.LocalPart":                       22792,
		"MarshalText":                             1038,
		"MarshalText again":                       160,
		"NetworkText":                             98,
		"NewHostPortFormat":                       6,
		"NewHostPortFormat with the reader's read refusal alone":     6,
		"NewHostPortFormat with the reader's refusals":               6,
		"NewHostPortFormat with the reader's write refusal alone":    6,
		"NewIPv4AddressFormat":                                       11,
		"NewIPv4AddressFormat with the reader's read refusal alone":  11,
		"NewIPv4AddressFormat with the reader's refusals":            11,
		"NewIPv4AddressFormat with the reader's write refusal alone": 11,
		"NewIPv4NetworkFormat":                                       16,
		"NewIPv4NetworkFormat with the reader's read refusal alone":  16,
		"NewIPv4NetworkFormat with the reader's refusals":            16,
		"NewIPv4NetworkFormat with the reader's write refusal alone": 16,
		"NewIPv6AddressFormat":                                       6,
		"NewIPv6AddressFormat with the reader's read refusal alone":  6,
		"NewIPv6AddressFormat with the reader's refusals":            6,
		"NewIPv6AddressFormat with the reader's write refusal alone": 6,
		"NewIPv6NetworkFormat":                                       12,
		"NewIPv6NetworkFormat with the reader's read refusal alone":  12,
		"NewIPv6NetworkFormat with the reader's refusals":            12,
		"NewIPv6NetworkFormat with the reader's write refusal alone": 12,
		"NewIRIFormat": 16,
		"NewIRIFormat with the reader's read refusal alone":  16,
		"NewIRIFormat with the reader's refusals":            16,
		"NewIRIFormat with the reader's write refusal alone": 16,
		"NewMailboxFormat": 12,
		"NewMailboxFormat with the reader's read refusal alone":      12,
		"NewMailboxFormat with the reader's refusals":                12,
		"NewMailboxFormat with the reader's write refusal alone":     12,
		"NewURITemplateFormat":                                       10,
		"NewURITemplateFormat with the reader's read refusal alone":  10,
		"NewURITemplateFormat with the reader's refusals":            10,
		"NewURITemplateFormat with the reader's write refusal alone": 10,
		"Parse(a string)":                                               27081,
		"ParseBytes(among octets of no UTF-8)":                          23491,
		"ParseBytes(among what it reads)":                               23491,
		"ParseBytes(cut at its end)":                                    23491,
		"ParseBytes(whole)":                                             23491,
		"ParseBytes(with room past it)":                                 23491,
		"ParseEUIValue(a string)":                                       1840,
		"ParseEUIValueBytes(among octets of no UTF-8)":                  1840,
		"ParseEUIValueBytes(among what it reads)":                       1840,
		"ParseEUIValueBytes(cut at its end)":                            1840,
		"ParseEUIValueBytes(whole)":                                     1840,
		"ParseEUIValueBytes(with room past it)":                         1840,
		"ParseEUIValueRange(among characters past U+FFFF)":              1840,
		"ParseEUIValueRange(among no UTF-8)":                            1840,
		"ParseEUIValueRange(among what it reads)":                       1840,
		"ParseHostNameValue(a string)":                                  4815,
		"ParseHostNameValueBytes(among octets of no UTF-8)":             4815,
		"ParseHostNameValueBytes(among what it reads)":                  4815,
		"ParseHostNameValueBytes(cut at its end)":                       4815,
		"ParseHostNameValueBytes(whole)":                                4815,
		"ParseHostNameValueBytes(with room past it)":                    4815,
		"ParseHostNameValueRange(among characters past U+FFFF)":         4815,
		"ParseHostNameValueRange(among no UTF-8)":                       4815,
		"ParseHostNameValueRange(among what it reads)":                  4815,
		"ParseHostPortValue(a string)":                                  1902,
		"ParseHostPortValueBytes(among octets of no UTF-8)":             1902,
		"ParseHostPortValueBytes(among what it reads)":                  1902,
		"ParseHostPortValueBytes(cut at its end)":                       1902,
		"ParseHostPortValueBytes(whole)":                                1902,
		"ParseHostPortValueBytes(with room past it)":                    1902,
		"ParseHostPortValueRange(among characters past U+FFFF)":         1902,
		"ParseHostPortValueRange(among no UTF-8)":                       1902,
		"ParseHostPortValueRange(among what it reads)":                  1902,
		"ParseHostValue(a string)":                                      1108,
		"ParseHostValueBytes(among octets of no UTF-8)":                 1108,
		"ParseHostValueBytes(among what it reads)":                      1108,
		"ParseHostValueBytes(cut at its end)":                           1108,
		"ParseHostValueBytes(whole)":                                    1108,
		"ParseHostValueBytes(with room past it)":                        1108,
		"ParseHostValueRange(among characters past U+FFFF)":             1108,
		"ParseHostValueRange(among no UTF-8)":                           1108,
		"ParseHostValueRange(among what it reads)":                      1108,
		"ParseIPv4AddressValue(a string)":                               1516,
		"ParseIPv4AddressValueBytes(among octets of no UTF-8)":          1516,
		"ParseIPv4AddressValueBytes(among what it reads)":               1516,
		"ParseIPv4AddressValueBytes(cut at its end)":                    1516,
		"ParseIPv4AddressValueBytes(whole)":                             1516,
		"ParseIPv4AddressValueBytes(with room past it)":                 1516,
		"ParseIPv4AddressValueRange(among characters past U+FFFF)":      1516,
		"ParseIPv4AddressValueRange(among no UTF-8)":                    1516,
		"ParseIPv4AddressValueRange(among what it reads)":               1516,
		"ParseIPv4Network(a string)":                                    199,
		"ParseIPv4NetworkValue(a string)":                               429,
		"ParseIPv4NetworkValueBytes(among octets of no UTF-8)":          429,
		"ParseIPv4NetworkValueBytes(among what it reads)":               429,
		"ParseIPv4NetworkValueBytes(cut at its end)":                    429,
		"ParseIPv4NetworkValueBytes(whole)":                             429,
		"ParseIPv4NetworkValueBytes(with room past it)":                 429,
		"ParseIPv4NetworkValueRange(among characters past U+FFFF)":      429,
		"ParseIPv4NetworkValueRange(among no UTF-8)":                    429,
		"ParseIPv4NetworkValueRange(among what it reads)":               429,
		"ParseIPv6AddressValue(a string)":                               1588,
		"ParseIPv6AddressValueBytes(among octets of no UTF-8)":          1588,
		"ParseIPv6AddressValueBytes(among what it reads)":               1588,
		"ParseIPv6AddressValueBytes(cut at its end)":                    1588,
		"ParseIPv6AddressValueBytes(whole)":                             1588,
		"ParseIPv6AddressValueBytes(with room past it)":                 1588,
		"ParseIPv6AddressValueRange(among characters past U+FFFF)":      1588,
		"ParseIPv6AddressValueRange(among no UTF-8)":                    1588,
		"ParseIPv6AddressValueRange(among what it reads)":               1588,
		"ParseIPv6Network(a string)":                                    149,
		"ParseIPv6NetworkValue(a string)":                               278,
		"ParseIPv6NetworkValueBytes(among octets of no UTF-8)":          278,
		"ParseIPv6NetworkValueBytes(among what it reads)":               278,
		"ParseIPv6NetworkValueBytes(cut at its end)":                    278,
		"ParseIPv6NetworkValueBytes(whole)":                             278,
		"ParseIPv6NetworkValueBytes(with room past it)":                 278,
		"ParseIPv6NetworkValueRange(among characters past U+FFFF)":      278,
		"ParseIPv6NetworkValueRange(among no UTF-8)":                    278,
		"ParseIPv6NetworkValueRange(among what it reads)":               278,
		"ParseIRIValue(a string)":                                       6936,
		"ParseIRIValueBytes(among octets of no UTF-8)":                  6936,
		"ParseIRIValueBytes(among what it reads)":                       6936,
		"ParseIRIValueBytes(cut at its end)":                            6936,
		"ParseIRIValueBytes(whole)":                                     6936,
		"ParseIRIValueBytes(with room past it)":                         6936,
		"ParseIRIValueRange(among characters past U+FFFF)":              6936,
		"ParseIRIValueRange(among no UTF-8)":                            6936,
		"ParseIRIValueRange(among what it reads)":                       6936,
		"ParseMailboxValue(a string)":                                   3079,
		"ParseMailboxValueBytes(among octets of no UTF-8)":              3079,
		"ParseMailboxValueBytes(among what it reads)":                   3079,
		"ParseMailboxValueBytes(cut at its end)":                        3079,
		"ParseMailboxValueBytes(whole)":                                 3079,
		"ParseMailboxValueBytes(with room past it)":                     3079,
		"ParseMailboxValueRange(among characters past U+FFFF)":          3079,
		"ParseMailboxValueRange(among no UTF-8)":                        3079,
		"ParseMailboxValueRange(among what it reads)":                   3079,
		"ParseRange(among characters past U+FFFF)":                      27081,
		"ParseRange(among no UTF-8)":                                    27081,
		"ParseRange(among what it reads)":                               27081,
		"ParseString(a string)":                                         27081,
		"ParseStringBytes(among octets of no UTF-8)":                    23491,
		"ParseStringBytes(among what it reads)":                         23491,
		"ParseStringBytes(cut at its end)":                              23491,
		"ParseStringBytes(whole)":                                       23491,
		"ParseStringBytes(with room past it)":                           23491,
		"ParseStringRange(among characters past U+FFFF)":                27081,
		"ParseStringRange(among no UTF-8)":                              27081,
		"ParseStringRange(among what it reads)":                         27081,
		"ParseURITemplateValue(a string)":                               3590,
		"ParseURITemplateValueRange(among characters past U+FFFF)":      3590,
		"ParseURITemplateValueRange(among no UTF-8)":                    3590,
		"ParseURITemplateValueRange(among what it reads)":               3590,
		"ParseUint64(a string)":                                         1840,
		"ParseUint64Bytes(among octets of no UTF-8)":                    1840,
		"ParseUint64Bytes(among what it reads)":                         1840,
		"ParseUint64Bytes(cut at its end)":                              1840,
		"ParseUint64Bytes(whole)":                                       1840,
		"ParseUint64Bytes(with room past it)":                           1840,
		"ParseUint64Range(among characters past U+FFFF)":                1840,
		"ParseUint64Range(among no UTF-8)":                              1840,
		"ParseUint64Range(among what it reads)":                         1840,
		"TryParse(a string)":                                            27081,
		"TryParseBytes(among octets of no UTF-8)":                       23491,
		"TryParseBytes(among what it reads)":                            23491,
		"TryParseBytes(cut at its end)":                                 23491,
		"TryParseBytes(whole)":                                          23491,
		"TryParseBytes(with room past it)":                              23491,
		"TryParseEUIValue(a string)":                                    1840,
		"TryParseEUIValueBytes(among octets of no UTF-8)":               1840,
		"TryParseEUIValueBytes(among what it reads)":                    1840,
		"TryParseEUIValueBytes(cut at its end)":                         1840,
		"TryParseEUIValueBytes(whole)":                                  1840,
		"TryParseEUIValueBytes(with room past it)":                      1840,
		"TryParseEUIValueRange(among characters past U+FFFF)":           1840,
		"TryParseEUIValueRange(among no UTF-8)":                         1840,
		"TryParseEUIValueRange(among what it reads)":                    1840,
		"TryParseHostNameValue(a string)":                               4815,
		"TryParseHostNameValueBytes(among octets of no UTF-8)":          4815,
		"TryParseHostNameValueBytes(among what it reads)":               4815,
		"TryParseHostNameValueBytes(cut at its end)":                    4815,
		"TryParseHostNameValueBytes(whole)":                             4815,
		"TryParseHostNameValueBytes(with room past it)":                 4815,
		"TryParseHostNameValueRange(among characters past U+FFFF)":      4815,
		"TryParseHostNameValueRange(among no UTF-8)":                    4815,
		"TryParseHostNameValueRange(among what it reads)":               4815,
		"TryParseHostPortValue(a string)":                               1902,
		"TryParseHostPortValueBytes(among octets of no UTF-8)":          1902,
		"TryParseHostPortValueBytes(among what it reads)":               1902,
		"TryParseHostPortValueBytes(cut at its end)":                    1902,
		"TryParseHostPortValueBytes(whole)":                             1902,
		"TryParseHostPortValueBytes(with room past it)":                 1902,
		"TryParseHostPortValueRange(among characters past U+FFFF)":      1902,
		"TryParseHostPortValueRange(among no UTF-8)":                    1902,
		"TryParseHostPortValueRange(among what it reads)":               1902,
		"TryParseHostValue(a string)":                                   1108,
		"TryParseHostValueBytes(among octets of no UTF-8)":              1108,
		"TryParseHostValueBytes(among what it reads)":                   1108,
		"TryParseHostValueBytes(cut at its end)":                        1108,
		"TryParseHostValueBytes(whole)":                                 1108,
		"TryParseHostValueBytes(with room past it)":                     1108,
		"TryParseHostValueRange(among characters past U+FFFF)":          1108,
		"TryParseHostValueRange(among no UTF-8)":                        1108,
		"TryParseHostValueRange(among what it reads)":                   1108,
		"TryParseIPv4AddressValue(a string)":                            1516,
		"TryParseIPv4AddressValueBytes(among octets of no UTF-8)":       1516,
		"TryParseIPv4AddressValueBytes(among what it reads)":            1516,
		"TryParseIPv4AddressValueBytes(cut at its end)":                 1516,
		"TryParseIPv4AddressValueBytes(whole)":                          1516,
		"TryParseIPv4AddressValueBytes(with room past it)":              1516,
		"TryParseIPv4AddressValueRange(among characters past U+FFFF)":   1516,
		"TryParseIPv4AddressValueRange(among no UTF-8)":                 1516,
		"TryParseIPv4AddressValueRange(among what it reads)":            1516,
		"TryParseIPv4NetworkValue(a string)":                            429,
		"TryParseIPv4NetworkValueBytes(among octets of no UTF-8)":       429,
		"TryParseIPv4NetworkValueBytes(among what it reads)":            429,
		"TryParseIPv4NetworkValueBytes(cut at its end)":                 429,
		"TryParseIPv4NetworkValueBytes(whole)":                          429,
		"TryParseIPv4NetworkValueBytes(with room past it)":              429,
		"TryParseIPv4NetworkValueRange(among characters past U+FFFF)":   429,
		"TryParseIPv4NetworkValueRange(among no UTF-8)":                 429,
		"TryParseIPv4NetworkValueRange(among what it reads)":            429,
		"TryParseIPv6AddressValue(a string)":                            1588,
		"TryParseIPv6AddressValueBytes(among octets of no UTF-8)":       1588,
		"TryParseIPv6AddressValueBytes(among what it reads)":            1588,
		"TryParseIPv6AddressValueBytes(cut at its end)":                 1588,
		"TryParseIPv6AddressValueBytes(whole)":                          1588,
		"TryParseIPv6AddressValueBytes(with room past it)":              1588,
		"TryParseIPv6AddressValueRange(among characters past U+FFFF)":   1588,
		"TryParseIPv6AddressValueRange(among no UTF-8)":                 1588,
		"TryParseIPv6AddressValueRange(among what it reads)":            1588,
		"TryParseIPv6NetworkValue(a string)":                            278,
		"TryParseIPv6NetworkValueBytes(among octets of no UTF-8)":       278,
		"TryParseIPv6NetworkValueBytes(among what it reads)":            278,
		"TryParseIPv6NetworkValueBytes(cut at its end)":                 278,
		"TryParseIPv6NetworkValueBytes(whole)":                          278,
		"TryParseIPv6NetworkValueBytes(with room past it)":              278,
		"TryParseIPv6NetworkValueRange(among characters past U+FFFF)":   278,
		"TryParseIPv6NetworkValueRange(among no UTF-8)":                 278,
		"TryParseIPv6NetworkValueRange(among what it reads)":            278,
		"TryParseIRIValue(a string)":                                    6936,
		"TryParseIRIValueBytes(among octets of no UTF-8)":               6936,
		"TryParseIRIValueBytes(among what it reads)":                    6936,
		"TryParseIRIValueBytes(cut at its end)":                         6936,
		"TryParseIRIValueBytes(whole)":                                  6936,
		"TryParseIRIValueBytes(with room past it)":                      6936,
		"TryParseIRIValueRange(among characters past U+FFFF)":           6936,
		"TryParseIRIValueRange(among no UTF-8)":                         6936,
		"TryParseIRIValueRange(among what it reads)":                    6936,
		"TryParseMailboxValue(a string)":                                3079,
		"TryParseMailboxValueBytes(among octets of no UTF-8)":           3079,
		"TryParseMailboxValueBytes(among what it reads)":                3079,
		"TryParseMailboxValueBytes(cut at its end)":                     3079,
		"TryParseMailboxValueBytes(whole)":                              3079,
		"TryParseMailboxValueBytes(with room past it)":                  3079,
		"TryParseMailboxValueRange(among characters past U+FFFF)":       3079,
		"TryParseMailboxValueRange(among no UTF-8)":                     3079,
		"TryParseMailboxValueRange(among what it reads)":                3079,
		"TryParseRange(among characters past U+FFFF)":                   27081,
		"TryParseRange(among no UTF-8)":                                 27081,
		"TryParseRange(among what it reads)":                            27081,
		"TryParseString(a string)":                                      27081,
		"TryParseStringBytes(among octets of no UTF-8)":                 23491,
		"TryParseStringBytes(among what it reads)":                      23491,
		"TryParseStringBytes(cut at its end)":                           23491,
		"TryParseStringBytes(whole)":                                    23491,
		"TryParseStringBytes(with room past it)":                        23491,
		"TryParseStringRange(among characters past U+FFFF)":             27081,
		"TryParseStringRange(among no UTF-8)":                           27081,
		"TryParseStringRange(among what it reads)":                      27081,
		"TryParseURITemplateValue(a string)":                            3590,
		"TryParseURITemplateValueRange(among characters past U+FFFF)":   3590,
		"TryParseURITemplateValueRange(among no UTF-8)":                 3590,
		"TryParseURITemplateValueRange(among what it reads)":            3590,
		"TryParseUint64(a string)":                                      1840,
		"TryParseUint64Bytes(among octets of no UTF-8)":                 1840,
		"TryParseUint64Bytes(among what it reads)":                      1840,
		"TryParseUint64Bytes(cut at its end)":                           1840,
		"TryParseUint64Bytes(whole)":                                    1840,
		"TryParseUint64Bytes(with room past it)":                        1840,
		"TryParseUint64Range(among characters past U+FFFF)":             1840,
		"TryParseUint64Range(among no UTF-8)":                           1840,
		"TryParseUint64Range(among what it reads)":                      1840,
		"URITemplate.Level":                                             18008,
		"URITemplate.Variables":                                         18008,
		"Valid(a string)":                                               27081,
		"ValidBytes(among octets of no UTF-8)":                          23491,
		"ValidBytes(among what it reads)":                               23491,
		"ValidBytes(cut at its end)":                                    23491,
		"ValidBytes(whole)":                                             23491,
		"ValidBytes(with room past it)":                                 23491,
		"ValidIPv4Network(a string)":                                    199,
		"ValidIPv6Network(a string)":                                    149,
		"ValidRange(among characters past U+FFFF)":                      27081,
		"ValidRange(among no UTF-8)":                                    27081,
		"ValidRange(among what it reads)":                               27081,
		"Writable":                                                      4848,
		"Writable again":                                                957,
		"WritableBits":                                                  2422,
		"WritableBits again":                                            477,
		"WritableIPv4Bits":                                              61,
		"WritableIPv4Bits again":                                        15,
		"WritableIPv6Bits":                                              160,
		"WritableIPv6Bits again":                                        18,
		"WritableString":                                                21562,
		"WritableUint64":                                                160,
		"by NewEUIFormat":                                               38589,
		"by NewEUIFormat with the reader's read refusal alone":          1329,
		"by NewEUIFormat with the reader's refusals":                    38589,
		"by NewEUIFormat with the reader's write refusal alone":         37260,
		"by NewHostFormat":                                              18360,
		"by NewHostFormat with the reader's read refusal alone":         837,
		"by NewHostFormat with the reader's refusals":                   18288,
		"by NewHostFormat with the reader's write refusal alone":        17451,
		"by NewHostNameFormat":                                          80033,
		"by NewHostNameFormat with the reader's read refusal alone":     3564,
		"by NewHostNameFormat with the reader's refusals":               79731,
		"by NewHostNameFormat with the reader's write refusal alone":    76167,
		"by NewHostPortFormat":                                          35419,
		"by NewHostPortFormat with the reader's read refusal alone":     2301,
		"by NewHostPortFormat with the reader's refusals":               35124,
		"by NewHostPortFormat with the reader's write refusal alone":    32823,
		"by NewIPv4AddressFormat":                                       27911,
		"by NewIPv4AddressFormat with the reader's read refusal alone":  2367,
		"by NewIPv4AddressFormat with the reader's refusals":            27693,
		"by NewIPv4AddressFormat with the reader's write refusal alone": 25326,
		"by NewIPv4NetworkFormat":                                       9681,
		"by NewIPv4NetworkFormat with the reader's read refusal alone":  1428,
		"by NewIPv4NetworkFormat with the reader's refusals":            9681,
		"by NewIPv4NetworkFormat with the reader's write refusal alone": 8253,
		"by NewIPv6AddressFormat":                                       29753,
		"by NewIPv6AddressFormat with the reader's read refusal alone":  3144,
		"by NewIPv6AddressFormat with the reader's refusals":            29415,
		"by NewIPv6AddressFormat with the reader's write refusal alone": 26271,
		"by NewIPv6NetworkFormat":                                       6081,
		"by NewIPv6NetworkFormat with the reader's read refusal alone":  915,
		"by NewIPv6NetworkFormat with the reader's refusals":            6081,
		"by NewIPv6NetworkFormat with the reader's write refusal alone": 5166,
		"by NewIRIFormat":                                               118066,
		"by NewIRIFormat with the reader's read refusal alone":          4530,
		"by NewIRIFormat with the reader's refusals":                    117993,
		"by NewIRIFormat with the reader's write refusal alone":         113463,
		"by NewMailboxFormat":                                           60792,
		"by NewMailboxFormat with the reader's read refusal alone":      1824,
		"by NewMailboxFormat with the reader's refusals":                60792,
		"by NewMailboxFormat with the reader's write refusal alone":     58968,
		"by NewURITemplateFormat":                                       28927,
		"by NewURITemplateFormat with the reader's read refusal alone":  2883,
		"by NewURITemplateFormat with the reader's refusals":            28895,
		"by NewURITemplateFormat with the reader's write refusal alone": 26012,
		"by StandardEUI":                                                21075,
		"by StandardEUI64":                                              17514,
		"by StandardHost":                                               18360,
		"by StandardHostName":                                           78554,
		"by StandardHostPort":                                           22391,
		"by StandardIPv4Address":                                        20680,
		"by StandardIPv4Network":                                        2448,
		"by StandardIPv6Address":                                        23496,
		"by StandardIPv6Network":                                        2172,
		"by StandardIRI":                                                56073,
		"by StandardMailbox":                                            17694,
		"by StandardURI":                                                44091,
		"by StandardURITemplate":                                        24893,
		"by the package":                                                1754,
		"read again":                                                    337,
		"read again, nothing read":                                      18,
		"read back":                                                     1041,
	},
}

// ── the reader's caller refusals, as each interface of the library takes them ─────────────────

type callerIPv4AddressReadRefusal struct{ c *Caller }

func (r callerIPv4AddressReadRefusal) Syntax(text string, from, to int, f *internet.IPv4AddressFormat, reason internet.Reason, index int) error {
	return r.c.Call("Syntax", text, from, to, f, reason, index)
}

func (r callerIPv4AddressReadRefusal) Constraint(text string, from, to int, f *internet.IPv4AddressFormat, constraint internet.Constraint) error {
	return r.c.Call("Constraint", text, from, to, f, constraint)
}

type callerIPv4AddressWriteRefusal struct{ c *Caller }

func (r callerIPv4AddressWriteRefusal) Syntax(text string, f *internet.IPv4AddressFormat, reason internet.Reason, index int) error {
	return r.c.Call("Syntax", text, f, reason, index)
}

func (r callerIPv4AddressWriteRefusal) Constraint(text string, f *internet.IPv4AddressFormat, constraint internet.Constraint) error {
	return r.c.Call("Constraint", text, f, constraint)
}

func (r callerIPv4AddressWriteRefusal) Unwritable(f *internet.IPv4AddressFormat, reason internet.TextReason) error {
	return r.c.Call("Unwritable", f, reason)
}

type callerIPv6AddressReadRefusal struct{ c *Caller }

func (r callerIPv6AddressReadRefusal) Syntax(text string, from, to int, f *internet.IPv6AddressFormat, reason internet.Reason, index int) error {
	return r.c.Call("Syntax", text, from, to, f, reason, index)
}

func (r callerIPv6AddressReadRefusal) Constraint(text string, from, to int, f *internet.IPv6AddressFormat, constraint internet.Constraint) error {
	return r.c.Call("Constraint", text, from, to, f, constraint)
}

type callerIPv6AddressWriteRefusal struct{ c *Caller }

func (r callerIPv6AddressWriteRefusal) Syntax(text string, f *internet.IPv6AddressFormat, reason internet.Reason, index int) error {
	return r.c.Call("Syntax", text, f, reason, index)
}

func (r callerIPv6AddressWriteRefusal) Constraint(text string, f *internet.IPv6AddressFormat, constraint internet.Constraint) error {
	return r.c.Call("Constraint", text, f, constraint)
}

func (r callerIPv6AddressWriteRefusal) Unwritable(f *internet.IPv6AddressFormat, reason internet.TextReason) error {
	return r.c.Call("Unwritable", f, reason)
}

type callerIPv4NetworkReadRefusal struct{ c *Caller }

func (r callerIPv4NetworkReadRefusal) Syntax(text string, from, to int, f *internet.IPv4NetworkFormat, reason internet.Reason, index int) error {
	return r.c.Call("Syntax", text, from, to, f, reason, index)
}

func (r callerIPv4NetworkReadRefusal) Constraint(text string, from, to int, f *internet.IPv4NetworkFormat, constraint internet.Constraint) error {
	return r.c.Call("Constraint", text, from, to, f, constraint)
}

func (r callerIPv4NetworkReadRefusal) HostBits(text string, from, to int, f *internet.IPv4NetworkFormat, prefixLength int64) error {
	return r.c.Call("HostBits", text, from, to, f, prefixLength)
}

func (r callerIPv4NetworkReadRefusal) Bound(text string, from, to int, f *internet.IPv4NetworkFormat, constraint internet.Constraint, prefixLength, bound int64) error {
	return r.c.Call("Bound", text, from, to, f, constraint, prefixLength, bound)
}

type callerIPv4NetworkWriteRefusal struct{ c *Caller }

func (r callerIPv4NetworkWriteRefusal) Syntax(text string, f *internet.IPv4NetworkFormat, reason internet.Reason, index int) error {
	return r.c.Call("Syntax", text, f, reason, index)
}

func (r callerIPv4NetworkWriteRefusal) Constraint(text string, f *internet.IPv4NetworkFormat, constraint internet.Constraint) error {
	return r.c.Call("Constraint", text, f, constraint)
}

func (r callerIPv4NetworkWriteRefusal) HostBits(text string, f *internet.IPv4NetworkFormat, prefixLength int64) error {
	return r.c.Call("HostBits", text, f, prefixLength)
}

func (r callerIPv4NetworkWriteRefusal) Bound(text string, f *internet.IPv4NetworkFormat, constraint internet.Constraint, prefixLength, bound int64) error {
	return r.c.Call("Bound", text, f, constraint, prefixLength, bound)
}

func (r callerIPv4NetworkWriteRefusal) Unwritable(f *internet.IPv4NetworkFormat, reason internet.TextReason) error {
	return r.c.Call("Unwritable", f, reason)
}

type callerIPv6NetworkReadRefusal struct{ c *Caller }

func (r callerIPv6NetworkReadRefusal) Syntax(text string, from, to int, f *internet.IPv6NetworkFormat, reason internet.Reason, index int) error {
	return r.c.Call("Syntax", text, from, to, f, reason, index)
}

func (r callerIPv6NetworkReadRefusal) Constraint(text string, from, to int, f *internet.IPv6NetworkFormat, constraint internet.Constraint) error {
	return r.c.Call("Constraint", text, from, to, f, constraint)
}

func (r callerIPv6NetworkReadRefusal) HostBits(text string, from, to int, f *internet.IPv6NetworkFormat, prefixLength int64) error {
	return r.c.Call("HostBits", text, from, to, f, prefixLength)
}

func (r callerIPv6NetworkReadRefusal) Bound(text string, from, to int, f *internet.IPv6NetworkFormat, constraint internet.Constraint, prefixLength, bound int64) error {
	return r.c.Call("Bound", text, from, to, f, constraint, prefixLength, bound)
}

type callerIPv6NetworkWriteRefusal struct{ c *Caller }

func (r callerIPv6NetworkWriteRefusal) Syntax(text string, f *internet.IPv6NetworkFormat, reason internet.Reason, index int) error {
	return r.c.Call("Syntax", text, f, reason, index)
}

func (r callerIPv6NetworkWriteRefusal) Constraint(text string, f *internet.IPv6NetworkFormat, constraint internet.Constraint) error {
	return r.c.Call("Constraint", text, f, constraint)
}

func (r callerIPv6NetworkWriteRefusal) HostBits(text string, f *internet.IPv6NetworkFormat, prefixLength int64) error {
	return r.c.Call("HostBits", text, f, prefixLength)
}

func (r callerIPv6NetworkWriteRefusal) Bound(text string, f *internet.IPv6NetworkFormat, constraint internet.Constraint, prefixLength, bound int64) error {
	return r.c.Call("Bound", text, f, constraint, prefixLength, bound)
}

func (r callerIPv6NetworkWriteRefusal) Unwritable(f *internet.IPv6NetworkFormat, reason internet.TextReason) error {
	return r.c.Call("Unwritable", f, reason)
}

type callerEUIReadRefusal struct{ c *Caller }

func (r callerEUIReadRefusal) Syntax(text string, from, to int, f *internet.EUIFormat, reason internet.Reason, index int) error {
	return r.c.Call("Syntax", text, from, to, f, reason, index)
}

type callerEUIWriteRefusal struct{ c *Caller }

func (r callerEUIWriteRefusal) Syntax(text string, f *internet.EUIFormat, reason internet.Reason, index int) error {
	return r.c.Call("Syntax", text, f, reason, index)
}

func (r callerEUIWriteRefusal) Unwritable(f *internet.EUIFormat, reason internet.TextReason) error {
	return r.c.Call("Unwritable", f, reason)
}

type callerHostNameReadRefusal struct{ c *Caller }

func (r callerHostNameReadRefusal) Syntax(text string, from, to int, f *internet.HostNameFormat, reason internet.Reason, index int) error {
	return r.c.Call("Syntax", text, from, to, f, reason, index)
}

func (r callerHostNameReadRefusal) Constraint(text string, from, to int, f *internet.HostNameFormat, constraint internet.Constraint) error {
	return r.c.Call("Constraint", text, from, to, f, constraint)
}

type callerHostNameWriteRefusal struct{ c *Caller }

func (r callerHostNameWriteRefusal) Syntax(text string, f *internet.HostNameFormat, reason internet.Reason, index int) error {
	return r.c.Call("Syntax", text, f, reason, index)
}

func (r callerHostNameWriteRefusal) Constraint(text string, f *internet.HostNameFormat, constraint internet.Constraint) error {
	return r.c.Call("Constraint", text, f, constraint)
}

type callerHostReadRefusal struct{ c *Caller }

func (r callerHostReadRefusal) Syntax(text string, from, to int, f *internet.HostFormat, reason internet.Reason, index int) error {
	return r.c.Call("Syntax", text, from, to, f, reason, index)
}

type callerHostWriteRefusal struct{ c *Caller }

func (r callerHostWriteRefusal) Syntax(text string, f *internet.HostFormat, reason internet.Reason, index int) error {
	return r.c.Call("Syntax", text, f, reason, index)
}

type callerHostPortReadRefusal struct{ c *Caller }

func (r callerHostPortReadRefusal) Syntax(text string, from, to int, f *internet.HostPortFormat, reason internet.Reason, index int) error {
	return r.c.Call("Syntax", text, from, to, f, reason, index)
}

func (r callerHostPortReadRefusal) Constraint(text string, from, to int, f *internet.HostPortFormat, constraint internet.Constraint) error {
	return r.c.Call("Constraint", text, from, to, f, constraint)
}

func (r callerHostPortReadRefusal) Bound(text string, from, to int, f *internet.HostPortFormat, constraint internet.Constraint, port, bound int) error {
	return r.c.Call("Bound", text, from, to, f, constraint, port, bound)
}

type callerHostPortWriteRefusal struct{ c *Caller }

func (r callerHostPortWriteRefusal) Syntax(text string, f *internet.HostPortFormat, reason internet.Reason, index int) error {
	return r.c.Call("Syntax", text, f, reason, index)
}

func (r callerHostPortWriteRefusal) Constraint(text string, f *internet.HostPortFormat, constraint internet.Constraint) error {
	return r.c.Call("Constraint", text, f, constraint)
}

func (r callerHostPortWriteRefusal) Bound(text string, f *internet.HostPortFormat, constraint internet.Constraint, port, bound int) error {
	return r.c.Call("Bound", text, f, constraint, port, bound)
}

func (r callerHostPortWriteRefusal) Unwritable(f *internet.HostPortFormat, reason internet.TextReason) error {
	return r.c.Call("Unwritable", f, reason)
}

type callerMailboxReadRefusal struct{ c *Caller }

func (r callerMailboxReadRefusal) Syntax(text string, from, to int, f *internet.MailboxFormat, reason internet.Reason, index int) error {
	return r.c.Call("Syntax", text, from, to, f, reason, index)
}

func (r callerMailboxReadRefusal) Length(text string, from, to int, f *internet.MailboxFormat, constraint internet.Constraint, count, bound int64) error {
	return r.c.Call("Length", text, from, to, f, constraint, count, bound)
}

type callerMailboxWriteRefusal struct{ c *Caller }

func (r callerMailboxWriteRefusal) Syntax(text string, f *internet.MailboxFormat, reason internet.Reason, index int) error {
	return r.c.Call("Syntax", text, f, reason, index)
}

func (r callerMailboxWriteRefusal) Length(f *internet.MailboxFormat, constraint internet.Constraint, count, bound int64) error {
	return r.c.Call("Length", f, constraint, count, bound)
}

type callerIRIReadRefusal struct{ c *Caller }

func (r callerIRIReadRefusal) Syntax(text string, from, to int, f *internet.IRIFormat, reason internet.Reason, index int) error {
	return r.c.Call("Syntax", text, from, to, f, reason, index)
}

func (r callerIRIReadRefusal) Length(text string, from, to int, f *internet.IRIFormat, constraint internet.Constraint, count, bound int64) error {
	return r.c.Call("Length", text, from, to, f, constraint, count, bound)
}

func (r callerIRIReadRefusal) Constraint(text string, from, to int, f *internet.IRIFormat, constraint internet.Constraint, schemeEnd int) error {
	return r.c.Call("Constraint", text, from, to, f, constraint, schemeEnd)
}

type callerIRIWriteRefusal struct{ c *Caller }

func (r callerIRIWriteRefusal) Syntax(text string, f *internet.IRIFormat, reason internet.Reason, index int) error {
	return r.c.Call("Syntax", text, f, reason, index)
}

func (r callerIRIWriteRefusal) Length(f *internet.IRIFormat, constraint internet.Constraint, count, bound int64) error {
	return r.c.Call("Length", f, constraint, count, bound)
}

func (r callerIRIWriteRefusal) Constraint(text string, f *internet.IRIFormat, constraint internet.Constraint, schemeEnd int) error {
	return r.c.Call("Constraint", text, f, constraint, schemeEnd)
}

type callerURITemplateReadRefusal struct{ c *Caller }

func (r callerURITemplateReadRefusal) Syntax(text string, from, to int, f *internet.URITemplateFormat, reason internet.Reason, index int) error {
	return r.c.Call("Syntax", text, from, to, f, reason, index)
}

func (r callerURITemplateReadRefusal) Length(text string, from, to int, f *internet.URITemplateFormat, constraint internet.Constraint, count, bound int64) error {
	return r.c.Call("Length", text, from, to, f, constraint, count, bound)
}

func (r callerURITemplateReadRefusal) Bound(text string, from, to int, f *internet.URITemplateFormat, constraint internet.Constraint, level, bound int) error {
	return r.c.Call("Bound", text, from, to, f, constraint, level, bound)
}

type callerURITemplateWriteRefusal struct{ c *Caller }

func (r callerURITemplateWriteRefusal) Syntax(text string, f *internet.URITemplateFormat, reason internet.Reason, index int) error {
	return r.c.Call("Syntax", text, f, reason, index)
}

func (r callerURITemplateWriteRefusal) Length(f *internet.URITemplateFormat, constraint internet.Constraint, count, bound int64) error {
	return r.c.Call("Length", f, constraint, count, bound)
}

func (r callerURITemplateWriteRefusal) Bound(text string, f *internet.URITemplateFormat, constraint internet.Constraint, level, bound int) error {
	return r.c.Call("Bound", text, f, constraint, level, bound)
}
