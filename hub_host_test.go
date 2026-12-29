package internet_test

import (
	"errors"
	"reflect"

	internet "ltr8.io/internet"
)

// errParts is a value function's parts that do not make the value the read answers.
var errParts = errors.New("the value function was handed parts of another value")

func init() {
	nameShape := func(n internet.HostName) map[string]any {
		return map[string]any{"ascii": n.ASCII(), "unicode": n.Unicode()}
	}
	register("host-name", impl{
		syntax:     reflect.TypeOf((*internet.HostSyntaxError)(nil)),
		constraint: reflect.TypeOf((*internet.HostNameConstraintError)(nil)),
		readers: func(c suiteCase) ([]reader, bool, error) {
			var o internet.HostNameOptions
			var err error
			if o.AllowIDN, err = optBool(c, "allow_idn"); err != nil {
				return nil, false, err
			}
			parsed := len(c.options) > 0
			f := internet.StandardHostName
			if parsed {
				if f, err = internet.NewHostNameFormat(o); err != nil {
					return nil, true, nil
				}
			}
			rs := formatReaders(f, parsed, func(s string) (any, error) {
				return internet.ParseHostNameValue(f, s, func(name string, idn bool) any {
					n, err := f.Parse(name)
					if err != nil || idn != hasALabel(n.ASCII()) {
						return errParts
					}
					return n
				})
			})
			rs[0].violation = func(s string) (string, bool, bool) {
				n, err := internet.StandardHostName.Parse(s)
				_, werr := f.Append(nil, n)
				k, bad := constraintOfWrite(werr)
				return k, bad, err == nil
			}
			return valueFunctionReadsParts(rs), false, nil
		},
		writes: []func(v any) (string, error){
			func(v any) (string, error) { return v.(internet.HostName).Unicode(), nil },
			func(v any) (string, error) {
				b, err := internet.StandardHostName.Append(nil, v.(internet.HostName))
				return string(b), err
			},
		},
		shape: func(v any) any { return nameShape(v.(internet.HostName)) },
	})
	register("host", impl{
		syntax:     reflect.TypeOf((*internet.HostSyntaxError)(nil)),
		constraint: reflect.TypeOf((*internet.HostSyntaxError)(nil)),
		readers: func(c suiteCase) ([]reader, bool, error) {
			f := internet.StandardHost
			return valueFunctionReadsParts(formatReaders(f, false, func(s string) (any, error) {
				return internet.ParseHostValue(f, s,
					func(name string, idn bool) any { return hostOfName(name) },
					func(bits uint32) any { h, _ := internet.HostOfAddr(addrOf4(bits)); return h },
					func(high, low uint64) any { h, _ := internet.HostOfAddr(addrOf6(high, low)); return h })
			})), false, nil
		},
		writes: []func(v any) (string, error){
			func(v any) (string, error) { return v.(internet.Host).String(), nil },
			func(v any) (string, error) {
				b, err := internet.StandardHost.Append(nil, v.(internet.Host))
				return string(b), err
			},
		},
		shape: func(v any) any { return hostShape(v.(internet.Host)) },
	})
}

// hasALabel reports whether a name's A-label form holds an A-label.
func hasALabel(ascii string) bool {
	for i := 0; i+4 <= len(ascii); i++ {
		if (i == 0 || ascii[i-1] == '.') && ascii[i:i+4] == "xn--" {
			return true
		}
	}
	return false
}

func hostOfName(name string) any {
	n, err := internet.StandardHostName.Parse(name)
	if err != nil {
		return errParts
	}
	h, _ := internet.HostOfName(n)
	return h
}

// valueFunctionReadsParts makes the value function's reader refuse where its function was handed
// parts that do not make the value.
func valueFunctionReadsParts(rs []reader) []reader {
	for i := range rs {
		if rs[i].name != "value function" {
			continue
		}
		read := rs[i].read
		rs[i].read = func(s string) (any, error) {
			v, err := read(s)
			if err == nil && v == errParts {
				return nil, errParts
			}
			return v, err
		}
	}
	return rs
}

func hostShape(h internet.Host) map[string]any {
	if n, ok := h.Name(); ok {
		return map[string]any{"kind": "name", "ascii": n.ASCII(), "unicode": n.Unicode()}
	}
	a, _ := h.Addr()
	kind := "ipv6"
	if a.Is4() {
		kind = "ipv4"
	}
	return map[string]any{"kind": kind, "octets": hexOf(a.AsSlice())}
}

func hostPortOf(h any, port int) any {
	host, ok := h.(internet.Host)
	if !ok {
		return errParts
	}
	if port < 0 {
		hp, _ := internet.NewHostNoPort(host)
		return hp
	}
	hp, _ := internet.NewHostPort(host, uint16(port))
	return hp
}

func init() {
	register("host-port", impl{
		syntax:     reflect.TypeOf((*internet.HostPortSyntaxError)(nil)),
		constraint: reflect.TypeOf((*internet.HostPortConstraintError)(nil)),
		readers: func(c suiteCase) ([]reader, bool, error) {
			var o internet.HostPortOptions
			var err error
			if o.AllowIDN, err = optBool(c, "allow_idn"); err != nil {
				return nil, false, err
			}
			if o.AllowNoPort, err = optBool(c, "allow_no_port"); err != nil {
				return nil, false, err
			}
			if o.MinPort, err = optInt(c, "min_port"); err != nil {
				return nil, false, err
			}
			if o.MaxPort, err = optInt(c, "max_port"); err != nil {
				return nil, false, err
			}
			parsed := len(c.options) > 0
			f := internet.StandardHostPort
			if parsed {
				if f, err = internet.NewHostPortFormat(o); err != nil {
					return nil, true, nil
				}
			}
			rs := formatReaders(f, parsed, func(s string) (any, error) {
				return internet.ParseHostPortValue(f, s,
					func(name string, idn bool, port int) any { return hostPortOf(hostOfName(name), port) },
					func(bits uint32, port int) any {
						h, _ := internet.HostOfAddr(addrOf4(bits))
						return hostPortOf(h, port)
					},
					func(high, low uint64, port int) any {
						h, _ := internet.HostOfAddr(addrOf6(high, low))
						return hostPortOf(h, port)
					})
			})
			rs[0].violation = func(s string) (string, bool, bool) {
				h, err := internet.StandardHostPort.Parse(s)
				_, werr := f.Append(nil, h)
				k, bad := constraintOfWrite(werr)
				return k, bad, err == nil
			}
			return valueFunctionReadsParts(rs), false, nil
		},
		writes: []func(v any) (string, error){
			func(v any) (string, error) { return v.(internet.HostPort).String(), nil },
			func(v any) (string, error) {
				b, err := internet.StandardHostPort.Append(nil, v.(internet.HostPort))
				return string(b), err
			},
		},
		shape: func(v any) any {
			h := v.(internet.HostPort)
			m := map[string]any{"host": hostShape(h.Host())}
			if p, ok := h.Port(); ok {
				m["port"] = float64(p)
			}
			return m
		},
	})
}
