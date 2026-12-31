package internet_test

import (
	"errors"
	"fmt"
	"net/netip"
	"reflect"
	"strings"
	"testing"

	internet "ltr8.io/internet"
)

// A constraint error's Bound is the figure of the option that was broken, where that figure is a
// whole number: a port, a prefix length, a level, a length. It is -1 for a set, Within, Excluding
// and Schemes, and for the rule of a network's host bits. A caller's refusal of the same
// constraint is handed the same figure. Neither the library's error nor its message holds the
// port, the prefix length or the level read from the text.

// handedBound records the bound a caller's refusal is handed, and answers an error of its own.
type handedBound struct{ bound *int64 }

var errHanded = errors.New("handed")

func (h handedBound) got(bound int64) error { *h.bound = bound; return errHanded }

func (h handedBound) Syntax(string, int, int, *internet.HostPortFormat, internet.Reason, int,
	internet.Reason) error {
	return h.got(-2)
}

func (h handedBound) Bound(_ string, _, _ int, _ *internet.HostPortFormat, _ internet.Constraint,
	_, bound int) error {
	return h.got(int64(bound))
}

type handedHostPortWrite struct{ handedBound }

func (h handedHostPortWrite) Syntax(string, *internet.HostPortFormat, internet.Reason, int,
	internet.Reason) error {
	return h.got(-2)
}

func (h handedHostPortWrite) Bound(_ string, _ *internet.HostPortFormat, _ internet.Constraint,
	_, bound int) error {
	return h.got(int64(bound))
}

func (h handedHostPortWrite) Unwritable(*internet.HostPortFormat, internet.TextReason) error {
	return h.got(-2)
}

type handedNetworkRead struct{ handedBound }

func (h handedNetworkRead) Syntax(string, int, int, *internet.IPv4NetworkFormat, internet.Reason,
	int) error {
	return h.got(-2)
}

func (h handedNetworkRead) Constraint(string, int, int, *internet.IPv4NetworkFormat,
	internet.Constraint) error {
	return h.got(-1)
}

func (h handedNetworkRead) HostBits(string, int, int, *internet.IPv4NetworkFormat, int64) error {
	return h.got(-1)
}

func (h handedNetworkRead) Bound(_ string, _, _ int, _ *internet.IPv4NetworkFormat,
	_ internet.Constraint, _, bound int64) error {
	return h.got(bound)
}

type handedNetworkWrite struct{ handedBound }

func (h handedNetworkWrite) Syntax(string, *internet.IPv4NetworkFormat, internet.Reason, int) error {
	return h.got(-2)
}

func (h handedNetworkWrite) Constraint(string, *internet.IPv4NetworkFormat,
	internet.Constraint) error {
	return h.got(-1)
}

func (h handedNetworkWrite) HostBits(string, *internet.IPv4NetworkFormat, int64) error {
	return h.got(-1)
}

func (h handedNetworkWrite) Bound(_ string, _ *internet.IPv4NetworkFormat, _ internet.Constraint,
	_, bound int64) error {
	return h.got(bound)
}

func (h handedNetworkWrite) Unwritable(*internet.IPv4NetworkFormat, internet.TextReason) error {
	return h.got(-2)
}

type handedTemplateRead struct{ handedBound }

func (h handedTemplateRead) Syntax(string, int, int, *internet.URITemplateFormat, internet.Reason,
	int) error {
	return h.got(-2)
}

func (h handedTemplateRead) Length(_ string, _, _ int, _ *internet.URITemplateFormat,
	_ internet.Constraint, _, bound int64) error {
	return h.got(bound)
}

func (h handedTemplateRead) Bound(_ string, _, _ int, _ *internet.URITemplateFormat,
	_ internet.Constraint, _, bound int) error {
	return h.got(int64(bound))
}

type handedTemplateWrite struct{ handedBound }

func (h handedTemplateWrite) Syntax(string, *internet.URITemplateFormat, internet.Reason,
	int) error {
	return h.got(-2)
}

func (h handedTemplateWrite) Length(_ *internet.URITemplateFormat, _ internet.Constraint, _,
	bound int64) error {
	return h.got(bound)
}

func (h handedTemplateWrite) Bound(_ string, _ *internet.URITemplateFormat, _ internet.Constraint,
	_, bound int) error {
	return h.got(int64(bound))
}

// constraintBound is a library constraint error's constraint and Bound.
func constraintBound(t *testing.T, err error) (internet.Constraint, int64) {
	t.Helper()
	switch e := err.(type) {
	case *internet.AddressConstraintError:
		return e.Constraint, e.Bound
	case *internet.NetworkConstraintError:
		return e.Constraint, e.Bound
	case *internet.HostPortConstraintError:
		return e.Constraint, e.Bound
	case *internet.IRIConstraintError:
		return e.Constraint, e.Bound
	case *internet.MailboxConstraintError:
		return e.Constraint, e.Bound
	case *internet.URITemplateConstraintError:
		return e.Constraint, e.Bound
	}
	t.Fatalf("no constraint error: %T %v", err, err)
	return "", 0
}

func TestEachConstraintsBoundIsTheOptionsFigure(t *testing.T) {
	port := func(n int) *int { return &n }
	prefix := func(n int64) *int64 { return &n }
	hp := func(o internet.HostPortOptions) *internet.HostPortFormat {
		return must(internet.NewHostPortFormat(o))
	}
	nw := func(o internet.IPv4NetworkOptions) *internet.IPv4NetworkFormat {
		return must(internet.NewIPv4NetworkFormat(o))
	}
	tp := func(o internet.URITemplateOptions) *internet.URITemplateFormat {
		return must(internet.NewURITemplateFormat(o))
	}
	host, _ := internet.HostOfAddr(netip.MustParseAddr("192.0.2.1"))
	hostPort := func(p uint16) internet.HostPort { v, _ := internet.NewHostPort(host, p); return v }
	level3, _ := internet.StandardURITemplate.Parse("{+a}{#b}{.c}")
	net26 := netip.MustParsePrefix("10.0.0.0/26")
	net6 := netip.MustParsePrefix("10.0.0.0/6")
	within := []netip.Prefix{netip.MustParsePrefix("192.0.2.0/24")}

	// Each row is one constraint, read and written: the format of its options, made again with a
	// caller's refusals that record the bound they are handed.
	type row struct {
		name       string
		constraint internet.Constraint
		bound      int64
		read       func(rr bool, b *int64) error
		write      func(wr bool, b *int64) error
	}
	rows := []row{
		{"MIN_PORT", internet.ConstraintMinPort, 1024,
			func(rr bool, b *int64) error {
				o := internet.HostPortOptions{MinPort: port(1024)}
				if rr {
					o.ReadRefusal = handedBound{b}
				}
				_, err := hp(o).Parse("192.0.2.1:80")
				return err
			},
			func(wr bool, b *int64) error {
				o := internet.HostPortOptions{MinPort: port(1024)}
				if wr {
					o.WriteRefusal = handedHostPortWrite{handedBound{b}}
				}
				_, err := hp(o).Append(nil, hostPort(80))
				return err
			}},
		{"MAX_PORT", internet.ConstraintMaxPort, 8080,
			func(rr bool, b *int64) error {
				o := internet.HostPortOptions{MaxPort: port(8080)}
				if rr {
					o.ReadRefusal = handedBound{b}
				}
				_, err := hp(o).Parse("192.0.2.1:9000")
				return err
			},
			func(wr bool, b *int64) error {
				o := internet.HostPortOptions{MaxPort: port(8080)}
				if wr {
					o.WriteRefusal = handedHostPortWrite{handedBound{b}}
				}
				_, err := hp(o).Append(nil, hostPort(9000))
				return err
			}},
		{"MIN_PREFIX", internet.ConstraintMinPrefix, 8,
			func(rr bool, b *int64) error {
				o := internet.IPv4NetworkOptions{MinPrefix: prefix(8)}
				if rr {
					o.ReadRefusal = handedNetworkRead{handedBound{b}}
				}
				_, err := nw(o).Parse("8.0.0.0/6")
				return err
			},
			func(wr bool, b *int64) error {
				o := internet.IPv4NetworkOptions{MinPrefix: prefix(8)}
				if wr {
					o.WriteRefusal = handedNetworkWrite{handedBound{b}}
				}
				_, err := nw(o).Append(nil, net6.Masked())
				return err
			}},
		{"MAX_PREFIX", internet.ConstraintMaxPrefix, 24,
			func(rr bool, b *int64) error {
				o := internet.IPv4NetworkOptions{MaxPrefix: prefix(24)}
				if rr {
					o.ReadRefusal = handedNetworkRead{handedBound{b}}
				}
				_, err := nw(o).Parse("10.0.0.0/26")
				return err
			},
			func(wr bool, b *int64) error {
				o := internet.IPv4NetworkOptions{MaxPrefix: prefix(24)}
				if wr {
					o.WriteRefusal = handedNetworkWrite{handedBound{b}}
				}
				_, err := nw(o).Append(nil, net26)
				return err
			}},
		{"ZERO_HOST_BITS", internet.ConstraintZeroHostBits, -1,
			func(rr bool, b *int64) error {
				o := internet.IPv4NetworkOptions{}
				if rr {
					o.ReadRefusal = handedNetworkRead{handedBound{b}}
				}
				_, err := nw(o).Parse("10.0.0.1/24")
				return err
			},
			func(wr bool, b *int64) error {
				o := internet.IPv4NetworkOptions{}
				if wr {
					o.WriteRefusal = handedNetworkWrite{handedBound{b}}
				}
				_, err := nw(o).Append(nil, netip.MustParsePrefix("10.0.0.1/24"))
				return err
			}},
		{"WITHIN", internet.ConstraintWithin, -1,
			func(rr bool, b *int64) error {
				o := internet.IPv4NetworkOptions{Within: within}
				if rr {
					o.ReadRefusal = handedNetworkRead{handedBound{b}}
				}
				_, err := nw(o).Parse("10.0.0.0/26")
				return err
			},
			func(wr bool, b *int64) error {
				o := internet.IPv4NetworkOptions{Within: within}
				if wr {
					o.WriteRefusal = handedNetworkWrite{handedBound{b}}
				}
				_, err := nw(o).Append(nil, net26)
				return err
			}},
		{"EXCLUDING", internet.ConstraintExcluding, -1,
			func(rr bool, b *int64) error {
				o := internet.IPv4NetworkOptions{Excluding: []netip.Prefix{net26}}
				if rr {
					o.ReadRefusal = handedNetworkRead{handedBound{b}}
				}
				_, err := nw(o).Parse("10.0.0.0/26")
				return err
			},
			func(wr bool, b *int64) error {
				o := internet.IPv4NetworkOptions{Excluding: []netip.Prefix{net26}}
				if wr {
					o.WriteRefusal = handedNetworkWrite{handedBound{b}}
				}
				_, err := nw(o).Append(nil, net26)
				return err
			}},
		{"MAX_LEVEL", internet.ConstraintMaxLevel, 2,
			func(rr bool, b *int64) error {
				o := internet.URITemplateOptions{MaxLevel: port(2)}
				if rr {
					o.ReadRefusal = handedTemplateRead{handedBound{b}}
				}
				_, err := tp(o).Parse("{+a}{#b}{.c}")
				return err
			},
			func(wr bool, b *int64) error {
				o := internet.URITemplateOptions{MaxLevel: port(2)}
				if wr {
					o.WriteRefusal = handedTemplateWrite{handedBound{b}}
				}
				_, err := tp(o).Append(nil, level3)
				return err
			}},
		{"template MAX_LENGTH", internet.ConstraintMaxLength, 3,
			func(rr bool, b *int64) error {
				o := internet.URITemplateOptions{MaxLength: prefix(3)}
				if rr {
					o.ReadRefusal = handedTemplateRead{handedBound{b}}
				}
				_, err := tp(o).Parse("abcd")
				return err
			},
			func(wr bool, b *int64) error {
				o := internet.URITemplateOptions{MaxLength: prefix(3)}
				if wr {
					o.WriteRefusal = handedTemplateWrite{handedBound{b}}
				}
				_, err := tp(o).AppendString(nil, "abcd")
				return err
			}},
	}
	for _, r := range rows {
		for side, call := range map[string]func(bool, *int64) error{"read": r.read, "write": r.write} {
			c, bound := constraintBound(t, call(false, nil))
			if c != r.constraint || bound != r.bound {
				t.Errorf("%s, %s: the library's error is %s with the bound %d, want %s and %d",
					r.name, side, c, bound, r.constraint, r.bound)
			}
			handed := int64(-3)
			if err := call(true, &handed); !errors.Is(err, errHanded) {
				t.Errorf("%s, %s: the caller's refusal is not asked: %v", r.name, side, err)
			}
			if handed != r.bound {
				t.Errorf("%s, %s: the caller's refusal is handed %d, and the library's error holds %d",
					r.name, side, handed, bound)
			}
		}
	}
}

// An address's Within and Excluding, and a reference's Schemes, are sets: the bound is -1.
func TestASetsBoundIsNone(t *testing.T) {
	a := must(internet.NewIPv4AddressFormat(internet.IPv4AddressOptions{
		Within: []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")}}))
	x := must(internet.NewIPv4AddressFormat(internet.IPv4AddressOptions{
		Excluding: []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")}}))
	s := must(internet.NewIRIFormat(internet.IRIOptions{Schemes: []string{"a"}}))
	for name, err := range map[string]error{
		"WITHIN, read":     func() error { _, err := a.Parse("192.0.2.1"); return err }(),
		"WITHIN, write":    func() error { _, err := a.Append(nil, netip.MustParseAddr("192.0.2.1")); return err }(),
		"EXCLUDING, read":  func() error { _, err := x.Parse("10.0.0.1"); return err }(),
		"EXCLUDING, write": func() error { _, err := x.Append(nil, netip.MustParseAddr("10.0.0.1")); return err }(),
		"SCHEMES, read":    func() error { _, err := s.Parse("b:"); return err }(),
		"SCHEMES, write":   func() error { _, err := s.AppendString(nil, "b:"); return err }(),
	} {
		if _, bound := constraintBound(t, err); bound != -1 {
			t.Errorf("%s: the bound %d, want -1", name, bound)
		}
	}
}

// No constraint error holds the port, the prefix length or the level read, in a field or in its
// message: of a text whose figure is far from the option's, no field and no word is that figure.
func TestNoBoundsRefusalHoldsTheFigureReadFromTheText(t *testing.T) {
	maxPort, maxPrefix, maxLevel := 1000, int64(9), 1
	hp := must(internet.NewHostPortFormat(internet.HostPortOptions{MaxPort: &maxPort}))
	nw := must(internet.NewIPv4NetworkFormat(internet.IPv4NetworkOptions{MaxPrefix: &maxPrefix}))
	tp := must(internet.NewURITemplateFormat(internet.URITemplateOptions{MaxLevel: &maxLevel}))
	for _, c := range []struct {
		err  error
		read int64
	}{
		{func() error { _, err := hp.Parse("a:54321"); return err }(), 54321},
		{func() error { _, err := nw.Parse("10.0.0.0/27"); return err }(), 27},
		{func() error { _, err := tp.Parse("{+a}{.b}"); return err }(), 3},
	} {
		v := reflect.ValueOf(c.err).Elem()
		for i := range v.NumField() {
			if f := v.Field(i); f.CanInt() && f.Int() == c.read {
				t.Errorf("%T: %s holds %d, the figure read", c.err, v.Type().Field(i).Name, c.read)
			}
		}
		if s := fmt.Sprintf("%v %+v %#v", c.err, c.err, c.err); strings.Contains(s, fmt.Sprint(c.read)) {
			t.Errorf("%T: %s holds %d, the figure read", c.err, s, c.read)
		}
	}
}
