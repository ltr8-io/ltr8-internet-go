package internet_test

import (
	"encoding/json"
	"reflect"

	internet "github.com/ltr8-io/ltr8-internet-go"
)

func referenceShape(r internet.IRI) map[string]any {
	m := map[string]any{"path": r.Path(), "relative": r.IsRelative()}
	put := func(k string, s string, ok bool) {
		if ok {
			m[k] = s
		}
	}
	s, ok := r.Scheme()
	put("scheme", s, ok)
	s, ok = r.Userinfo()
	put("userinfo", s, ok)
	s, ok = r.Host()
	put("host", s, ok)
	s, ok = r.HostKind()
	put("host_kind", s, ok)
	s, ok = r.Port()
	put("port", s, ok)
	s, ok = r.Query()
	put("query", s, ok)
	s, ok = r.Fragment()
	put("fragment", s, ok)
	return m
}

func init() {
	for _, name := range []string{"uri-reference", "iri-reference"} {
		iri := name == "iri-reference"
		register(name, impl{
			syntax:     reflect.TypeOf((*internet.IRIParseError)(nil)),
			constraint: reflect.TypeOf((*internet.IRIConstraintError)(nil)),
			readers: func(c suiteCase) ([]reader, bool, error) {
				newParser := internet.NewURIParser
				plain, valid := internet.ParseURI, internet.ValidURI
				if iri {
					newParser, plain, valid = internet.NewIRIParser, internet.ParseIRI, internet.ValidIRI
				}
				if len(c.options) == 0 {
					p, _ := newParser(internet.IRIOptions{})
					return []reader{
						{name: "plain", read: func(s string) (any, error) { return plain(s) }, valid: valid},
						{name: "parser", read: func(s string) (any, error) { return p.Parse(s) }, valid: p.Valid},
					}, false, nil
				}
				var o internet.IRIOptions
				var err error
				if o.MinLength, err = optInt(c, "min_length"); err != nil {
					return nil, false, err
				}
				if o.MaxLength, err = optInt(c, "max_length"); err != nil {
					return nil, false, err
				}
				if o.AllowRelative, err = optBool(c, "allow_relative"); err != nil {
					return nil, false, err
				}
				if o.AllowFragment, err = optBool(c, "allow_fragment"); err != nil {
					return nil, false, err
				}
				if raw, ok := c.options["schemes"]; ok {
					if err := json.Unmarshal(raw, &o.Schemes); err != nil {
						return nil, false, err
					}
				}
				p, err := newParser(o)
				if err != nil {
					return nil, true, nil
				}
				return []reader{{name: "parser", parser: true, read: func(s string) (any, error) { return p.Parse(s) }, valid: p.Valid,
					violation: func(s string) (string, bool, bool) {
						r, err := plain(s)
						k, bad := p.Violation(r)
						return string(k), bad, err == nil
					}}}, false, nil
			},
			shape: func(v any) any { return referenceShape(v.(internet.IRI)) },
		})
	}
}
