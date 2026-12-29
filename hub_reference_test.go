package internet_test

import (
	"encoding/json"
	"reflect"
	"strings"

	internet "ltr8.io/internet"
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

// iriOf reads back what a value function was handed: the reference's text read again by the
// format, whose parts must stand where the function was told.
func iriOf(f *internet.IRIFormat) func(reference string, schemeEnd, userinfoEnd, hostFrom, hostTo int, hostKind string,
	portAt, pathFrom, queryAt, fragmentAt int) any {
	return func(reference string, schemeEnd, userinfoEnd, hostFrom, hostTo int, hostKind string, portAt, pathFrom,
		queryAt, fragmentAt int) any {
		r, err := f.Parse(reference)
		if err != nil {
			return errParts
		}
		at := func(part string, ok bool, start, end int, sep int) bool {
			if !ok {
				return start == -1 || sep == -1
			}
			return reference[start:end] == part
		}
		scheme, hasScheme := r.Scheme()
		host, hasHost := r.Host()
		kind, _ := r.HostKind()
		query, hasQuery := r.Query()
		fragment, hasFragment := r.Fragment()
		user, hasUser := r.Userinfo()
		port, hasPort := r.Port()
		ok := (hasScheme == (schemeEnd >= 0)) && at(scheme, hasScheme, 0, max(schemeEnd, 0), schemeEnd) &&
			hasHost == (hostFrom >= 0) && at(host, hasHost, hostFrom, hostTo, hostFrom) && kind == hostKind &&
			hasUser == (userinfoEnd >= 0) && (!hasUser || reference[userinfoEnd] == '@' &&
			strings.HasSuffix(reference[:userinfoEnd], user)) &&
			hasPort == (portAt >= 0) && (!hasPort || reference[portAt] == ':' && reference[portAt+1:pathFrom] == port) &&
			strings.HasPrefix(reference[pathFrom:], r.Path()) &&
			hasQuery == (queryAt >= 0) && (!hasQuery || reference[queryAt] == '?' &&
			strings.HasPrefix(reference[queryAt+1:], query)) &&
			hasFragment == (fragmentAt >= 0) && (!hasFragment || reference[fragmentAt] == '#' &&
			reference[fragmentAt+1:] == fragment)
		if !ok {
			return errParts
		}
		return r
	}
}

// wideIRI reads every reference of either grammar that a format of no other option reads, of any
// length the library admits.
var wideIRI, _ = internet.NewIRIFormat(internet.IRIOptions{MaxLength: new(int64(internet.UpperReferenceMaxLength))})

func init() {
	for _, name := range []string{"uri-reference", "iri-reference"} {
		grammar := internet.GrammarIRI
		if name == "uri-reference" {
			grammar = internet.GrammarURI
		}
		register(name, impl{
			syntax:     reflect.TypeOf((*internet.IRISyntaxError)(nil)),
			constraint: reflect.TypeOf((*internet.IRIConstraintError)(nil)),
			readers: func(c suiteCase) ([]reader, bool, error) {
				o := internet.IRIOptions{Grammar: grammar}
				var err error
				if o.MinLength, err = optInt64(c, "min_length"); err != nil {
					return nil, false, err
				}
				if o.MaxLength, err = optInt64(c, "max_length"); err != nil {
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
				parsed := len(c.options) > 0
				f := internet.StandardIRI
				if grammar == internet.GrammarURI {
					f = internet.StandardURI
				}
				if parsed {
					if f, err = internet.NewIRIFormat(o); err != nil {
						return nil, true, nil
					}
				}
				rs := formatReaders(f, parsed, func(s string) (any, error) {
					return internet.ParseIRIValue(f, s, iriOf(f))
				})
				rs[0].violation = func(s string) (string, bool, bool) {
					r, err := wideIRI.Parse(s)
					_, werr := f.Append(nil, r)
					k, bad := constraintOfWrite(werr)
					return k, bad, err == nil
				}
				return valueFunctionReadsParts(rs), false, nil
			},
			writes: []func(v any) (string, error){
				func(v any) (string, error) { return v.(internet.IRI).String(), nil },
				func(v any) (string, error) {
					b, err := wideIRI.Append(nil, v.(internet.IRI))
					return string(b), err
				},
			},
			shape: func(v any) any { return referenceShape(v.(internet.IRI)) },
		})
	}
}
