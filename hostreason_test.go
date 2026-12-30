package internet_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	internet "ltr8.io/internet"
)

// handedHost records what a caller's refusal of a host and port is handed: the reason, the index
// and the host's reason.
type handedHost struct {
	reason, host internet.Reason
	index        int
	calls        int
}

func (h *handedHost) Syntax(_ string, _, _ int, _ *internet.HostPortFormat, reason internet.Reason, index int,
	host internet.Reason) error {
	h.reason, h.index, h.host, h.calls = reason, index, host, h.calls+1
	return errOwn
}

func (h *handedHost) Bound(string, int, int, *internet.HostPortFormat, internet.Constraint, int, int) error {
	h.calls++
	return errOwn
}

type handedHostWrite struct{ *handedHost }

func (h handedHostWrite) Syntax(_ string, _ *internet.HostPortFormat, reason internet.Reason, index int,
	host internet.Reason) error {
	h.reason, h.index, h.host, h.calls = reason, index, host, h.calls+1
	return errOwn
}

func (h handedHostWrite) Bound(string, *internet.HostPortFormat, internet.Constraint, int, int) error {
	h.calls++
	return errOwn
}

func (h handedHostWrite) Unwritable(*internet.HostPortFormat, internet.TextReason) error {
	h.calls++
	return errOwn
}

// String is what a caller's refusal was handed, in the form ownOf writes the library's own
// refusal in.
func (h *handedHost) String() string {
	if h.calls != 1 {
		return fmt.Sprintf("%d calls", h.calls)
	}
	return fmt.Sprintf("%s %d %q", h.reason, h.index, h.host)
}

// ownOf is the library's own refusal of a host and port: its reason and index, and its cause's
// reason, "" where it has none.
func ownOf(err error) string {
	var e *internet.HostPortSyntaxError
	if !errors.As(err, &e) {
		return fmt.Sprintf("not a syntax error: %v", err)
	}
	var cause internet.Reason
	if c, ok := errors.Unwrap(e).(*internet.HostSyntaxError); ok {
		cause = c.Reason
	}
	return fmt.Sprintf("%s %d %q", e.Reason, e.Index, cause)
}

// hostFormats are a format of each of RefuseIDN and RefuseNoPort, and of both, with a caller's
// refusal, beside the same without one.
func hostFormats(t *testing.T, o internet.HostPortOptions) (own, caller *internet.HostPortFormat, h *handedHost) {
	t.Helper()
	h = &handedHost{}
	own = must(internet.NewHostPortFormat(o))
	o.ReadRefusal, o.WriteRefusal = h, handedHostWrite{h}
	return own, must(internet.NewHostPortFormat(o)), h
}

// A caller's refusal of a host and port is handed the host's reason for HOST and HOST_TOO_LONG, the
// reason of the library's own refusal's cause for the same text under the same options, and ""
// for every other reason: of a read of a string, a range and octets, and of a write of a text.
func TestACallersRefusalOfAHostAndPortIsHandedTheHostsReason(t *testing.T) {
	longLabel := strings.Repeat("a", 64)
	longName := strings.Repeat(strings.Repeat("a", 63)+".", 4) + "a"
	for _, c := range []struct {
		text  string
		o     internet.HostPortOptions
		want  string
		ofIDN bool
	}{
		{"a..b:80", internet.HostPortOptions{}, `HOST 2 "EMPTY_LABEL"`, false},
		{"a_b:80", internet.HostPortOptions{}, `HOST 1 "LABEL_CHARACTER"`, false},
		{longLabel + ".example:80", internet.HostPortOptions{}, `HOST 0 "LABEL_TOO_LONG"`, false},
		{longName + ":80", internet.HostPortOptions{}, `HOST_TOO_LONG -1 "NAME_TOO_LONG"`, false},
		{"xn--zz:80", internet.HostPortOptions{}, `HOST 0 "NOT_AN_A_LABEL"`, false},
		{"xn--zz:80", internet.HostPortOptions{RefuseIDN: true}, `HOST 0 "INTERNATIONALIZED_LABEL"`, false},
		{"a.b\u00fccher.example:80", internet.HostPortOptions{RefuseIDN: true},
			`HOST 2 "INTERNATIONALIZED_LABEL"`, true},
		{"[::g]:80", internet.HostPortOptions{}, `HOST 3 "NOT_IPV6"`, false},
		{":80", internet.HostPortOptions{}, `HOST 0 "EMPTY"`, false},
		{"a:8x", internet.HostPortOptions{}, `PORT 3 ""`, false},
		{"a:99999", internet.HostPortOptions{}, `PORT_RANGE 2 ""`, false},
		{"a", internet.HostPortOptions{RefuseNoPort: true}, `MISSING_PORT 1 ""`, false},
		{"b\u00fccher.example:", internet.HostPortOptions{RefuseNoPort: true}, `MISSING_PORT 16 ""`, false},
		{"[::1", internet.HostPortOptions{}, `UNCLOSED_IP_LITERAL 0 ""`, false},
		{"[::1]x", internet.HostPortOptions{}, `AFTER_IP_LITERAL 5 ""`, false},
		{"a:b:80", internet.HostPortOptions{}, `UNBRACKETED_IPV6 3 ""`, false},
		{"b\u00fccher.example", internet.HostPortOptions{RefuseIDN: true, RefuseNoPort: true},
			`HOST 0 "INTERNATIONALIZED_LABEL"`, true},
	} {
		own, caller, h := hostFormats(t, c.o)
		_, err := own.Parse(c.text)
		if got := ownOf(err); got != c.want {
			t.Errorf("%q, %+v: the library's own is %s, want %s", c.text, c.o, got, c.want)
		}
		shift := func(s string, by int) string {
			var r string
			var i int
			var host string
			fmt.Sscanf(s, "%s %d %s", &r, &i, &host)
			if i >= 0 {
				i += by
			}
			return fmt.Sprintf("%s %d %s", r, i, host)
		}
		padded := "xy" + c.text + "z"
		for _, call := range []struct {
			name string
			do   func() error
			want string
		}{
			{"Parse", func() error { _, err := caller.Parse(c.text); return err }, c.want},
			{"ParseRange", func() error { _, err := caller.ParseRange(padded, 2, 2+len(c.text)); return err },
				shift(c.want, 2)},
			{"ParseBytes", func() error { _, err := caller.ParseBytes([]byte(padded), 2, 2+len(c.text)); return err },
				shift(c.want, 2)},
			{"ParseString", func() error { _, err := caller.ParseString(c.text); return err }, c.want},
			{"AppendString", func() error { _, err := caller.AppendString(nil, c.text); return err }, c.want},
		} {
			*h = handedHost{}
			if err := call.do(); err != errOwn || h.String() != call.want {
				t.Errorf("%q, %+v: %s handed %s, %v; want %s", c.text, c.o, call.name, h, err, call.want)
			}
		}
		if c.ofIDN {
			// A value of the text, read without RefuseIDN, is written by the format with it as the
			// read refuses its text: the host's reason among it.
			v, err := internet.StandardHostPort.Parse(c.text)
			if err != nil {
				t.Fatalf("%q: %v", c.text, err)
			}
			*h = handedHost{}
			_, werr := caller.Append(nil, v)
			_, oerr := own.Append(nil, v)
			if werr != errOwn || h.String() != c.want || ownOf(oerr) != c.want {
				t.Errorf("%q, %+v: Append handed %s, and the library's own is %s; want %s", c.text, c.o, h,
					ownOf(oerr), c.want)
			}
		}
	}
}

// The same index of HOST stands for two causes, which the host's reason tells apart.
func TestTheHostsReasonOfXnZzIsTheFormatsOwn(t *testing.T) {
	for _, c := range []struct {
		refuseIDN bool
		want      string
	}{{false, `HOST 0 "NOT_AN_A_LABEL"`}, {true, `HOST 0 "INTERNATIONALIZED_LABEL"`}} {
		_, caller, h := hostFormats(t, internet.HostPortOptions{RefuseIDN: c.refuseIDN})
		if _, err := caller.Parse("xn--zz:80"); err != errOwn || h.String() != c.want {
			t.Errorf("RefuseIDN %v: handed %s; want %s", c.refuseIDN, h, c.want)
		}
	}
}

// A write of a value hands the host's reason where the host is refused, and "" where the port is:
// the zero Host, a name under RefuseIDN, and no port under RefuseNoPort, by Append and by parts.
func TestAWriteOfAHostAndPortValueIsHandedTheHostsReason(t *testing.T) {
	own, caller, h := hostFormats(t, internet.HostPortOptions{RefuseIDN: true, RefuseNoPort: true})
	idn := read(internet.StandardHostPort.Parse("xn--bcher-kva.example:80"))
	plain := read(internet.StandardHostPort.Parse("example.com"))
	for _, c := range []struct {
		name string
		do   func(f *internet.HostPortFormat) error
		want string
	}{
		{"the zero Host", func(f *internet.HostPortFormat) error {
			_, err := f.Append(nil, internet.HostPort{})
			return err
		}, `HOST 0 "EMPTY"`},
		{"a name under RefuseIDN", func(f *internet.HostPortFormat) error { _, err := f.Append(nil, idn); return err },
			`HOST 0 "INTERNATIONALIZED_LABEL"`},
		{"no port", func(f *internet.HostPortFormat) error { _, err := f.Append(nil, plain); return err },
			`MISSING_PORT 11 ""`},
		{"no port, IPv4 bits", func(f *internet.HostPortFormat) error {
			_, err := f.AppendIPv4Bits(nil, 0x7f000001, -1)
			return err
		}, `MISSING_PORT 9 ""`},
		{"no port, IPv6 bits", func(f *internet.HostPortFormat) error {
			_, err := f.AppendIPv6Bits(nil, 0, 1, -1)
			return err
		}, `MISSING_PORT 5 ""`},
	} {
		*h = handedHost{}
		if err := c.do(caller); err != errOwn || h.String() != c.want {
			t.Errorf("%s: handed %s, %v; want %s", c.name, h, err, c.want)
		}
		if got := ownOf(c.do(own)); got != c.want {
			t.Errorf("%s: the library's own is %s; want %s", c.name, got, c.want)
		}
	}
}
