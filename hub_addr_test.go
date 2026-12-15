package internet_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/netip"
	"reflect"
	"strings"

	internet "github.com/ltr8-io/ltr8-internet-go"
)

func prefixes(raw json.RawMessage, parse func(string) (netip.Prefix, error)) ([]netip.Prefix, error) {
	var texts []string
	if err := json.Unmarshal(raw, &texts); err != nil {
		return nil, err
	}
	out := []netip.Prefix{}
	for _, t := range texts {
		p, err := parse(t)
		if strings.Contains(t, ":") {
			p, err = internet.ParseIPv6Network(t)
		} else {
			p, err = internet.ParseIPv4Network(t)
		}
		if err != nil {
			return nil, fmt.Errorf("the suite's network %q: %w", t, err)
		}
		out = append(out, p)
	}
	return out, nil
}

func optInt(c suiteCase, key string) (*int, error) {
	raw, ok := c.options[key]
	if !ok {
		return nil, nil
	}
	var wide int64
	if err := json.Unmarshal(raw, &wide); err != nil {
		return nil, err
	}
	// The suite's numbers reach 2^53 - 1, which a 32-bit int does not hold. One that it does not
	// hold is as far past every bound as the greatest int is, so the parser refuses it alike.
	n := int(max(math.MinInt, min(math.MaxInt, wide)))
	return &n, nil
}

func optBool(c suiteCase, key string) (*bool, error) {
	raw, ok := c.options[key]
	if !ok {
		return nil, nil
	}
	var b bool
	if err := json.Unmarshal(raw, &b); err != nil {
		return nil, err
	}
	return &b, nil
}

func init() {
	for _, v6 := range []bool{false, true} {
		v6 := v6
		name := map[bool]string{false: "ipv4", true: "ipv6"}[v6]
		parseNet := internet.ParseIPv4Network
		plain := internet.ParseIPv4
		valid := internet.ValidIPv4
		if v6 {
			parseNet, plain, valid = internet.ParseIPv6Network, internet.ParseIPv6, internet.ValidIPv6
		}
		syntax := reflect.TypeOf((*internet.AddressParseError)(nil))
		register(name, impl{
			syntax: syntax, constraint: reflect.TypeOf((*internet.AddressConstraintError)(nil)),
			readers: func(c suiteCase) ([]reader, bool, error) {
				if len(c.options) == 0 {
					p4, _ := internet.NewIPv4Parser(internet.AddressOptions{})
					p6, _ := internet.NewIPv6Parser(internet.AddressOptions{})
					rs := []reader{{name: "plain", read: func(s string) (any, error) { return plain(s) }, valid: valid}}
					if v6 {
						rs = append(rs, reader{name: "parser", read: func(s string) (any, error) { return p6.Parse(s) }, valid: p6.Valid})
					} else {
						rs = append(rs, reader{name: "parser", read: func(s string) (any, error) { return p4.Parse(s) }, valid: p4.Valid})
					}
					return rs, false, nil
				}
				var o internet.AddressOptions
				var err error
				if raw, ok := c.options["within"]; ok {
					if o.Within, err = prefixes(raw, parseNet); err != nil {
						return nil, false, err
					}
				}
				if raw, ok := c.options["excluding"]; ok {
					if o.Excluding, err = prefixes(raw, parseNet); err != nil {
						return nil, false, err
					}
				}
				if v6 {
					p, err := internet.NewIPv6Parser(o)
					if err != nil {
						return nil, true, nil
					}
					return []reader{{name: "parser", parser: true, read: func(s string) (any, error) { return p.Parse(s) },
						valid: p.Valid, violation: func(s string) (string, bool, bool) {
							a, err := internet.ParseIPv6(s)
							k, bad := p.Violation(a)
							return string(k), bad, err == nil
						}}}, false, nil
				}
				p, err := internet.NewIPv4Parser(o)
				if err != nil {
					return nil, true, nil
				}
				return []reader{{name: "parser", parser: true, read: func(s string) (any, error) { return p.Parse(s) },
					valid: p.Valid, violation: func(s string) (string, bool, bool) {
						a, err := internet.ParseIPv4(s)
						k, bad := p.Violation(a)
						return string(k), bad, err == nil
					}}}, false, nil
			},
			value: func(c suiteCase) (any, error) {
				var octets string
				if err := json.Unmarshal(c.value, &octets); err != nil {
					return nil, err
				}
				var b []byte
				for i := 0; i+1 < len(octets); i += 2 {
					var x byte
					fmt.Sscanf(octets[i:i+2], "%02x", &x)
					b = append(b, x)
				}
				a, ok := netip.AddrFromSlice(b)
				if !ok {
					return nil, errors.New("no address")
				}
				return a, nil
			},
			write: func(v any) (string, error) { return internet.AddrText(v.(netip.Addr)) },
			shape: func(v any) any { return hexOf(v.(netip.Addr).AsSlice()) },
		})
	}
	for _, v6 := range []bool{false, true} {
		v6 := v6
		for _, name := range []string{"cidr4", "cidr6", "cidr4-network", "cidr6-network"} {
			if strings.HasSuffix(name, "6") != v6 && strings.HasSuffix(name, "6-network") != v6 && strings.HasSuffix(name, "4-network") == v6 {
				continue
			}
		}
	}
	for _, name := range []string{"cidr4", "cidr6", "cidr4-network", "cidr6-network"} {
		name := name
		v6 := strings.Contains(name, "6")
		zeroBits := strings.HasSuffix(name, "-network")
		parseNet, valid := internet.ParseIPv4Network, internet.ValidIPv4Network
		if v6 {
			parseNet, valid = internet.ParseIPv6Network, internet.ValidIPv6Network
		}
		register(name, impl{
			syntax:     reflect.TypeOf((*internet.NetworkParseError)(nil)),
			constraint: reflect.TypeOf((*internet.NetworkConstraintError)(nil)),
			readers: func(c suiteCase) ([]reader, bool, error) {
				if !zeroBits {
					return []reader{{name: "plain", read: func(s string) (any, error) { return parseNet(s) }, valid: valid}}, false, nil
				}
				var o internet.NetworkOptions
				var err error
				if o.MinPrefix, err = optInt(c, "min_prefix"); err != nil {
					return nil, false, err
				}
				if o.MaxPrefix, err = optInt(c, "max_prefix"); err != nil {
					return nil, false, err
				}
				if raw, ok := c.options["within"]; ok {
					if o.Within, err = prefixes(raw, parseNet); err != nil {
						return nil, false, err
					}
				}
				if raw, ok := c.options["excluding"]; ok {
					if o.Excluding, err = prefixes(raw, parseNet); err != nil {
						return nil, false, err
					}
				}
				if v6 {
					p, err := internet.NewIPv6NetworkParser(o)
					if err != nil {
						return nil, true, nil
					}
					return []reader{{name: "parser", parser: true, read: func(s string) (any, error) { return p.Parse(s) }, valid: p.Valid,
						violation: func(s string) (string, bool, bool) {
							n, err := internet.ParseIPv6Network(s)
							k, bad := p.Violation(n)
							return string(k), bad, err == nil
						}}}, false, nil
				}
				p, err := internet.NewIPv4NetworkParser(o)
				if err != nil {
					return nil, true, nil
				}
				return []reader{{name: "parser", parser: true, read: func(s string) (any, error) { return p.Parse(s) }, valid: p.Valid,
					violation: func(s string) (string, bool, bool) {
						n, err := internet.ParseIPv4Network(s)
						k, bad := p.Violation(n)
						return string(k), bad, err == nil
					}}}, false, nil
			},
			value: func(c suiteCase) (any, error) {
				var v struct {
					Address      string `json:"address"`
					PrefixLength int    `json:"prefix_length"`
				}
				if err := json.Unmarshal(c.value, &v); err != nil {
					return nil, err
				}
				var b []byte
				for i := 0; i+1 < len(v.Address); i += 2 {
					var x byte
					fmt.Sscanf(v.Address[i:i+2], "%02x", &x)
					b = append(b, x)
				}
				a, ok := netip.AddrFromSlice(b)
				if !ok {
					return nil, errors.New("no address")
				}
				return netip.PrefixFrom(a, v.PrefixLength), nil
			},
			write: func(v any) (string, error) { return internet.NetworkText(v.(netip.Prefix)) },
			shape: func(v any) any {
				p := v.(netip.Prefix)
				return map[string]any{"address": hexOf(p.Addr().AsSlice()), "prefix_length": float64(p.Bits())}
			},
		})
	}
	for _, name := range []string{"eui48", "eui64"} {
		name := name
		register(name, impl{
			syntax:     reflect.TypeOf((*internet.EUIParseError)(nil)),
			constraint: reflect.TypeOf((*internet.EUIParseError)(nil)),
			readers: func(c suiteCase) ([]reader, bool, error) {
				if name == "eui48" {
					return []reader{{name: "plain", read: func(s string) (any, error) { o, err := internet.ParseEUI48(s); return o[:], err }, valid: internet.ValidEUI48}}, false, nil
				}
				return []reader{{name: "plain", read: func(s string) (any, error) { o, err := internet.ParseEUI64(s); return o[:], err }, valid: internet.ValidEUI64}}, false, nil
			},
			value: func(c suiteCase) (any, error) {
				var octets string
				if err := json.Unmarshal(c.value, &octets); err != nil {
					return nil, err
				}
				var b []byte
				for i := 0; i+1 < len(octets); i += 2 {
					var x byte
					fmt.Sscanf(octets[i:i+2], "%02x", &x)
					b = append(b, x)
				}
				return b, nil
			},
			write: func(v any) (string, error) {
				b := v.([]byte)
				if len(b) == 6 {
					return internet.EUI48Text([6]byte(b)), nil
				}
				return internet.EUI64Text([8]byte(b)), nil
			},
			shape: func(v any) any { return hexOf(v.([]byte)) },
		})
	}
}
