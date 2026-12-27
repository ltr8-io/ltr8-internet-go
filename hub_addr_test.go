package internet_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/netip"
	"reflect"
	"strings"

	internet "ltr8.io/internet"
)

func prefixes(raw json.RawMessage, _ func(string) (netip.Prefix, error)) ([]netip.Prefix, error) {
	var texts []string
	if err := json.Unmarshal(raw, &texts); err != nil {
		return nil, err
	}
	out := []netip.Prefix{}
	for _, t := range texts {
		var p netip.Prefix
		var err error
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

func optInt64(c suiteCase, key string) (*int64, error) {
	raw, ok := c.options[key]
	if !ok {
		return nil, nil
	}
	var wide int64
	if err := json.Unmarshal(raw, &wide); err != nil {
		return nil, err
	}
	return &wide, nil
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

// constraintOfWrite is the constraint that a write refused, or none.
func constraintOfWrite(err error) (string, bool) {
	_, _, constraint, _ := asFields(err)
	return constraint, err != nil
}

func hexOctets(text string) []byte {
	var b []byte
	for i := 0; i+1 < len(text); i += 2 {
		var x byte
		fmt.Sscanf(text[i:i+2], "%02x", &x)
		b = append(b, x)
	}
	return b
}

func init() {
	for _, v6 := range []bool{false, true} {
		name := map[bool]string{false: "ipv4", true: "ipv6"}[v6]
		register(name, impl{
			syntax: reflect.TypeOf((*internet.AddressSyntaxError)(nil)), constraint: reflect.TypeOf((*internet.AddressConstraintError)(nil)),
			readers: func(c suiteCase) ([]reader, bool, error) {
				var within, excluding []netip.Prefix
				var err error
				if raw, ok := c.options["within"]; ok {
					if within, err = prefixes(raw, nil); err != nil {
						return nil, false, err
					}
				}
				if raw, ok := c.options["excluding"]; ok {
					if excluding, err = prefixes(raw, nil); err != nil {
						return nil, false, err
					}
				}
				parsed := len(c.options) > 0
				if v6 {
					f := internet.StandardIPv6Address
					if parsed {
						if f, err = internet.NewIPv6AddressFormat(internet.IPv6AddressOptions{Within: within, Excluding: excluding}); err != nil {
							return nil, true, nil
						}
					}
					rs := formatReaders(f, parsed, func(s string) (any, error) {
						return internet.ParseIPv6AddressValue(f, s, func(high, low uint64) netip.Addr { return addrOf6(high, low) })
					})
					rs[0].violation = func(s string) (string, bool, bool) {
						a, err := internet.StandardIPv6Address.Parse(s)
						_, werr := f.Append(nil, a)
						k, bad := constraintOfWrite(werr)
						return k, bad, err == nil
					}
					return rs, false, nil
				}
				f := internet.StandardIPv4Address
				if parsed {
					if f, err = internet.NewIPv4AddressFormat(internet.IPv4AddressOptions{Within: within, Excluding: excluding}); err != nil {
						return nil, true, nil
					}
				}
				rs := formatReaders(f, parsed, func(s string) (any, error) {
					return internet.ParseIPv4AddressValue(f, s, func(bits uint32) netip.Addr { return addrOf4(bits) })
				})
				rs[0].violation = func(s string) (string, bool, bool) {
					a, err := internet.StandardIPv4Address.Parse(s)
					_, werr := f.Append(nil, a)
					k, bad := constraintOfWrite(werr)
					return k, bad, err == nil
				}
				return rs, false, nil
			},
			value: func(c suiteCase) (any, error) {
				var octets string
				if err := json.Unmarshal(c.value, &octets); err != nil {
					return nil, err
				}
				a, ok := netip.AddrFromSlice(hexOctets(octets))
				if !ok {
					return nil, errors.New("no address")
				}
				return a, nil
			},
			writes: []func(v any) (string, error){
				func(v any) (string, error) { return internet.AddrText(v.(netip.Addr)) },
				func(v any) (string, error) {
					a := v.(netip.Addr)
					if a.Is4() {
						b, err := internet.StandardIPv4Address.Append(nil, a)
						return string(b), err
					}
					b, err := internet.StandardIPv6Address.Append(nil, a)
					return string(b), err
				},
			},
			shape: func(v any) any { return hexOf(v.(netip.Addr).AsSlice()) },
		})
	}
	for _, name := range []string{"cidr4", "cidr6", "cidr4-network", "cidr6-network"} {
		v6 := strings.Contains(name, "6")
		zeroBits := strings.HasSuffix(name, "-network")
		parseNet, valid := internet.ParseIPv4Network, internet.ValidIPv4Network
		if v6 {
			parseNet, valid = internet.ParseIPv6Network, internet.ValidIPv6Network
		}
		writes := []func(v any) (string, error){
			func(v any) (string, error) { return internet.NetworkText(v.(netip.Prefix)) },
		}
		if zeroBits {
			writes = append(writes, func(v any) (string, error) {
				var b []byte
				var err error
				if v6 {
					b, err = internet.StandardIPv6Network.Append(nil, v.(netip.Prefix))
				} else {
					b, err = internet.StandardIPv4Network.Append(nil, v.(netip.Prefix))
				}
				return string(b), err
			})
		}
		register(name, impl{
			syntax:     reflect.TypeOf((*internet.NetworkSyntaxError)(nil)),
			constraint: reflect.TypeOf((*internet.NetworkConstraintError)(nil)),
			readers: func(c suiteCase) ([]reader, bool, error) {
				if !zeroBits {
					return []reader{{name: "plain", read: func(s string) (any, error) { return parseNet(s) }, valid: valid}}, false, nil
				}
				var minPrefix, maxPrefix *int64
				var within, excluding []netip.Prefix
				var err error
				if minPrefix, err = optInt64(c, "min_prefix"); err != nil {
					return nil, false, err
				}
				if maxPrefix, err = optInt64(c, "max_prefix"); err != nil {
					return nil, false, err
				}
				if raw, ok := c.options["within"]; ok {
					if within, err = prefixes(raw, nil); err != nil {
						return nil, false, err
					}
				}
				if raw, ok := c.options["excluding"]; ok {
					if excluding, err = prefixes(raw, nil); err != nil {
						return nil, false, err
					}
				}
				parsed := len(c.options) > 0
				if v6 {
					f := internet.StandardIPv6Network
					if parsed {
						if f, err = internet.NewIPv6NetworkFormat(internet.IPv6NetworkOptions{MinPrefix: minPrefix,
							MaxPrefix: maxPrefix, Within: within, Excluding: excluding}); err != nil {
							return nil, true, nil
						}
					}
					rs := formatReaders(f, parsed, func(s string) (any, error) {
						return internet.ParseIPv6NetworkValue(f, s, func(high, low uint64, n int) netip.Prefix {
							return netip.PrefixFrom(addrOf6(high, low), n)
						})
					})
					rs[0].violation = func(s string) (string, bool, bool) {
						n, err := internet.ParseIPv6Network(s)
						_, werr := f.Append(nil, n)
						k, bad := constraintOfWrite(werr)
						return k, bad, err == nil
					}
					return rs, false, nil
				}
				f := internet.StandardIPv4Network
				if parsed {
					if f, err = internet.NewIPv4NetworkFormat(internet.IPv4NetworkOptions{MinPrefix: minPrefix,
						MaxPrefix: maxPrefix, Within: within, Excluding: excluding}); err != nil {
						return nil, true, nil
					}
				}
				rs := formatReaders(f, parsed, func(s string) (any, error) {
					return internet.ParseIPv4NetworkValue(f, s, func(bits uint32, n int) netip.Prefix {
						return netip.PrefixFrom(addrOf4(bits), n)
					})
				})
				rs[0].violation = func(s string) (string, bool, bool) {
					n, err := internet.ParseIPv4Network(s)
					_, werr := f.Append(nil, n)
					k, bad := constraintOfWrite(werr)
					return k, bad, err == nil
				}
				return rs, false, nil
			},
			value: func(c suiteCase) (any, error) {
				var v struct {
					Address      string `json:"address"`
					PrefixLength int    `json:"prefix_length"`
				}
				if err := json.Unmarshal(c.value, &v); err != nil {
					return nil, err
				}
				a, ok := netip.AddrFromSlice(hexOctets(v.Address))
				if !ok {
					return nil, errors.New("no address")
				}
				return netip.PrefixFrom(a, v.PrefixLength), nil
			},
			writes: writes,
			shape: func(v any) any {
				p := v.(netip.Prefix)
				return map[string]any{"address": hexOf(p.Addr().AsSlice()), "prefix_length": float64(p.Bits())}
			},
		})
	}
	for _, name := range []string{"eui48", "eui64"} {
		f := internet.StandardEUI
		if name == "eui64" {
			f = internet.StandardEUI64
		}
		register(name, impl{
			syntax:     reflect.TypeOf((*internet.EUISyntaxError)(nil)),
			constraint: reflect.TypeOf((*internet.EUISyntaxError)(nil)),
			readers: func(c suiteCase) ([]reader, bool, error) {
				return formatReaders(f, false, func(s string) (any, error) {
					return internet.ParseEUIValue(f, s, func(eui uint64) []byte {
						b, _ := f.AppendUint64(nil, eui)
						o, _ := f.Parse(string(b))
						return o
					})
				}), false, nil
			},
			value: func(c suiteCase) (any, error) {
				var octets string
				if err := json.Unmarshal(c.value, &octets); err != nil {
					return nil, err
				}
				return hexOctets(octets), nil
			},
			writes: []func(v any) (string, error){func(v any) (string, error) {
				b, err := f.Append(nil, v.([]byte))
				return string(b), err
			}},
			shape: func(v any) any { return hexOf(v.([]byte)) },
		})
	}
}

func addrOf4(bits uint32) netip.Addr {
	return netip.AddrFrom4([4]byte{byte(bits >> 24), byte(bits >> 16), byte(bits >> 8), byte(bits)})
}

func addrOf6(high, low uint64) netip.Addr {
	var o [16]byte
	for i := range 8 {
		o[i], o[8+i] = byte(high>>(56-8*i)), byte(low>>(56-8*i))
	}
	return netip.AddrFrom16(o)
}
