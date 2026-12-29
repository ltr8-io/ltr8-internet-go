// Package tie_test is a caller that binds a field's type to one read and one write of a format by
// their signatures alone, as a schema-backed serializer does, with no table of names. It uses the
// public surface and nothing else.
package tie_test

import (
	"net/netip"
	"reflect"
	"testing"

	internet "ltr8.io/internet"
)

var (
	errorType  = reflect.TypeFor[error]()
	bytesType  = reflect.TypeFor[[]byte]()
	stringType = reflect.TypeFor[string]()
	intType    = reflect.TypeFor[int]()
)

// binding is the read of a whole text, the read of a range and the write of one type.
type binding struct {
	read, readRange, write reflect.Value
}

// bind finds, among the format's methods, the one of each shape for the type: (string) (T, error),
// (string, int, int) (T, error) and ([]byte, T) ([]byte, error). Two of one shape are a fault, and
// so is none.
func bind(t *testing.T, format any, typ reflect.Type) binding {
	t.Helper()
	value := reflect.ValueOf(format)
	shapes := map[string]reflect.Type{
		"read":  reflect.FuncOf([]reflect.Type{stringType}, []reflect.Type{typ, errorType}, false),
		"range": reflect.FuncOf([]reflect.Type{stringType, intType, intType}, []reflect.Type{typ, errorType}, false),
		"write": reflect.FuncOf([]reflect.Type{bytesType, typ}, []reflect.Type{bytesType, errorType}, false),
	}
	found := map[string][]reflect.Value{}
	for i := range value.NumMethod() {
		method := value.Method(i)
		for shape, want := range shapes {
			if method.Type() == want {
				found[shape] = append(found[shape], method)
			}
		}
	}
	for shape := range shapes {
		if len(found[shape]) != 1 {
			t.Fatalf("%T: %v has %d methods of the shape %s", format, typ, len(found[shape]), shape)
		}
	}
	return binding{found["read"][0], found["range"][0], found["write"][0]}
}

func call(f reflect.Value, args ...any) (any, error) {
	in := make([]reflect.Value, len(args))
	for i, a := range args {
		in[i] = reflect.ValueOf(a)
	}
	out := f.Call(in)
	err, _ := out[1].Interface().(error)
	return out[0].Interface(), err
}

// A field of each type, and a field of its text, bind by shape to each format, read and write.
func TestAFieldBindsByShape(t *testing.T) {
	v4, err := internet.NewIPv4AddressFormat(internet.IPv4AddressOptions{Within: []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")}})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		format any
		typ    reflect.Type
		text   string
	}{
		{v4, reflect.TypeFor[netip.Addr](), "10.1.2.3"},
		{internet.StandardIPv6Address, reflect.TypeFor[netip.Addr](), "2001:db8::1"},
		{internet.StandardIPv4Network, reflect.TypeFor[netip.Prefix](), "10.0.0.0/8"},
		{internet.StandardIPv6Network, reflect.TypeFor[netip.Prefix](), "2001:db8::/32"},
		{internet.StandardEUI, bytesType, "00-1B-63-84-45-E6"},
		{internet.StandardEUI64, reflect.TypeFor[uint64](), "00-1B-63-FF-FE-84-45-E6"},
		{internet.StandardHostName, reflect.TypeFor[internet.HostName](), "b\u00fccher.example"},
		{internet.StandardHost, reflect.TypeFor[internet.Host](), "2001:db8::1"},
		{internet.StandardHostPort, reflect.TypeFor[internet.HostPort](), "[2001:db8::1]:8080"},
		{internet.StandardMailbox, reflect.TypeFor[internet.Mailbox](), "user@example.com"},
		{internet.StandardIRI, reflect.TypeFor[internet.IRI](), "https://b\u00fccher.example/p?q#f"},
		{internet.StandardURI, reflect.TypeFor[internet.IRI](), "s://u@h:1/a?b"},
		{internet.StandardURITemplate, reflect.TypeFor[internet.URITemplate](), "/users{/id}{?q,page}"},
	} {
		values := bind(t, tc.format, tc.typ)
		got, err := call(values.read, tc.text)
		if err != nil {
			t.Fatalf("%q: %v", tc.text, err)
		}
		ranged, err := call(values.readRange, "x"+tc.text, 1, 1+len(tc.text))
		if err != nil || !reflect.DeepEqual(ranged, got) {
			t.Fatalf("%q: read of a range %v, %v", tc.text, ranged, err)
		}
		written, err := call(values.write, []byte(nil), got)
		if err != nil || string(written.([]byte)) != tc.text {
			t.Fatalf("%q: written %q, %v", tc.text, written, err)
		}
		texts := bind(t, tc.format, stringType)
		same, err := call(texts.read, tc.text)
		if err != nil || same != tc.text {
			t.Fatalf("%q: the text read %q, %v", tc.text, same, err)
		}
		if _, err := call(texts.read, "a b"); err == nil {
			t.Fatalf("%q: the text read takes what the format refuses", tc.text)
		}
		if out, err := call(texts.write, []byte(nil), tc.text); err != nil || string(out.([]byte)) != tc.text {
			t.Fatalf("%q: the text written %q, %v", tc.text, out, err)
		}
	}
}

// mac is a caller's own type of an EUI-48.
type mac [6]byte

// A caller's own type binds through the value function, closed over when the binding is made, and
// the write by parts.
func TestACallersTypeBindsThroughTheValueFunction(t *testing.T) {
	format := internet.StandardEUI
	read := func(text string) (mac, error) {
		return internet.ParseEUIValue(format, text, func(eui uint64) mac {
			var m mac
			for i := range m {
				m[i] = byte(eui >> (40 - 8*i))
			}
			return m
		})
	}
	write := func(dst []byte, m mac) ([]byte, error) {
		var eui uint64
		for _, b := range m {
			eui = eui<<8 | uint64(b)
		}
		return format.AppendUint64(dst, eui)
	}
	got, err := read("00-1b-63-84-45-e6")
	if err != nil || got != (mac{0, 0x1b, 0x63, 0x84, 0x45, 0xe6}) {
		t.Fatalf("%x, %v", got, err)
	}
	out, err := write(nil, got)
	if err != nil || string(out) != "00-1B-63-84-45-E6" {
		t.Fatalf("%q, %v", out, err)
	}
}
