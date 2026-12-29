package internet_test

import (
	"encoding/json"
	"net/netip"
	"reflect"

	internet "ltr8.io/internet"
)

func init() {
	nameShape := func(n internet.HostName) map[string]any {
		return map[string]any{"ascii": n.ASCII(), "unicode": n.Unicode()}
	}
	register("host-name", impl{
		syntax:     reflect.TypeOf((*internet.HostSyntaxError)(nil)),
		constraint: reflect.TypeOf((*internet.HostNameConstraintError)(nil)),
		readers: func(c suiteCase) ([]reader, bool, error) {
			if len(c.options) == 0 {
				p, _ := internet.NewHostNameParser(internet.HostNameOptions{})
				return []reader{
					{name: "plain", read: func(s string) (any, error) { return internet.ParseHostName(s) }, valid: internet.ValidHostName},
					{name: "parser", read: func(s string) (any, error) { return p.Parse(s) }, valid: p.Valid},
				}, false, nil
			}
			var o internet.HostNameOptions
			var err error
			if o.AllowIDN, err = optBool(c, "allow_idn"); err != nil {
				return nil, false, err
			}
			p, err := internet.NewHostNameParser(o)
			if err != nil {
				return nil, true, nil
			}
			return []reader{{name: "parser", parser: true, read: func(s string) (any, error) { return p.Parse(s) }, valid: p.Valid,
				violation: func(s string) (string, bool, bool) {
					n, err := internet.ParseHostName(s)
					k, bad := p.Violation(n)
					return string(k), bad, err == nil
				}}}, false, nil
		},
		writes: []func(v any) (string, error){func(v any) (string, error) { return v.(internet.HostName).Unicode(), nil }},
		shape:  func(v any) any { return nameShape(v.(internet.HostName)) },
	})
	register("host", impl{
		syntax:     reflect.TypeOf((*internet.HostSyntaxError)(nil)),
		constraint: reflect.TypeOf((*internet.HostSyntaxError)(nil)),
		readers: func(c suiteCase) ([]reader, bool, error) {
			return []reader{{name: "plain", read: func(s string) (any, error) { return internet.ParseHost(s) }, valid: internet.ValidHost}}, false, nil
		},
		writes: []func(v any) (string, error){func(v any) (string, error) { return v.(internet.Host).String(), nil }},
		shape:  func(v any) any { return hostShape(v.(internet.Host)) },
	})
	_ = json.Marshal
	_ = netip.Addr{}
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

func init() {
	register("host-port", impl{
		syntax:     reflect.TypeOf((*internet.HostPortSyntaxError)(nil)),
		constraint: reflect.TypeOf((*internet.HostPortConstraintError)(nil)),
		readers: func(c suiteCase) ([]reader, bool, error) {
			if len(c.options) == 0 {
				p, _ := internet.NewHostPortParser(internet.HostPortOptions{})
				return []reader{
					{name: "plain", read: func(s string) (any, error) { return internet.ParseHostPort(s) }, valid: internet.ValidHostPort},
					{name: "parser", read: func(s string) (any, error) { return p.Parse(s) }, valid: p.Valid},
				}, false, nil
			}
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
			p, err := internet.NewHostPortParser(o)
			if err != nil {
				return nil, true, nil
			}
			return []reader{{name: "parser", parser: true, read: func(s string) (any, error) { return p.Parse(s) }, valid: p.Valid,
				violation: func(s string) (string, bool, bool) {
					h, err := internet.ParseHostPort(s)
					k, bad := p.Violation(h)
					return string(k), bad, err == nil
				}}}, false, nil
		},
		writes: []func(v any) (string, error){func(v any) (string, error) { return v.(internet.HostPort).String(), nil }},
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
