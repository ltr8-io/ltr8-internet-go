package internet_test

import (
	"encoding/json"
	"errors"
	"reflect"

	internet "ltr8.io/internet"
)

func init() {
	register("uri-template", impl{
		syntax:     reflect.TypeOf((*internet.URITemplateSyntaxError)(nil)),
		constraint: reflect.TypeOf((*internet.URITemplateConstraintError)(nil)),
		readers: func(c suiteCase) ([]reader, bool, error) {
			var o internet.URITemplateOptions
			var err error
			if o.MinLength, err = optInt64(c, "min_length"); err != nil {
				return nil, false, err
			}
			if o.MaxLength, err = optInt64(c, "max_length"); err != nil {
				return nil, false, err
			}
			if o.MaxLevel, err = optInt(c, "max_level"); err != nil {
				return nil, false, err
			}
			parsed := len(c.options) > 0
			f := internet.StandardURITemplate
			if parsed {
				if f, err = internet.NewURITemplateFormat(o); err != nil {
					return nil, true, nil
				}
			}
			rs := formatReaders(f, parsed, func(s string) (any, error) {
				return internet.ParseURITemplateValue(f, s, func(template string, level int) any {
					t, err := f.Parse(template)
					if err != nil || t.Level() != level {
						return errParts
					}
					return t
				})
			})
			rs[0].violation = func(s string) (string, bool, bool) {
				t, err := internet.StandardURITemplate.Parse(s)
				_, werr := f.Append(nil, t)
				k, bad := constraintOfWrite(werr)
				return k, bad, err == nil
			}
			return valueFunctionReadsParts(rs), false, nil
		},
		writes: []func(v any) (string, error){
			func(v any) (string, error) { return v.(internet.URITemplate).String(), nil },
			func(v any) (string, error) {
				b, err := internet.StandardURITemplate.Append(nil, v.(internet.URITemplate))
				return string(b), err
			},
		},
		shape: func(v any) any {
			t := v.(internet.URITemplate)
			vars := []any{}
			for _, n := range t.Variables() {
				vars = append(vars, n)
			}
			return map[string]any{"level": float64(t.Level()), "variables": vars}
		},
	})
	register("uri-template-expansion", impl{
		syntax:     reflect.TypeOf((*internet.ExpansionError)(nil)),
		constraint: reflect.TypeOf((*internet.ExpansionError)(nil)),
		readers: func(c suiteCase) ([]reader, bool, error) {
			return nil, false, nil
		},
		value: func(c suiteCase) (any, error) {
			var v struct {
				Template  string                     `json:"template"`
				Variables map[string]json.RawMessage `json:"variables"`
			}
			if err := json.Unmarshal(c.value, &v); err != nil {
				return nil, err
			}
			t, err := internet.StandardURITemplate.Parse(v.Template)
			if err != nil {
				return nil, errors.New("the template is refused: " + err.Error())
			}
			vars := map[string]internet.Value{}
			for name, raw := range v.Variables {
				var s string
				if json.Unmarshal(raw, &s) == nil {
					vars[name] = internet.StringValue(s)
					continue
				}
				var list []string
				if json.Unmarshal(raw, &list) == nil {
					vars[name] = internet.ListValue(list...)
					continue
				}
				var pairs [][2]string
				if err := json.Unmarshal(raw, &pairs); err != nil {
					return nil, err
				}
				ps := make([]internet.Pair, len(pairs))
				for i, p := range pairs {
					ps[i] = internet.Pair{Name: p[0], Value: p[1]}
				}
				vars[name] = internet.PairsValue(ps...)
			}
			return func() (string, error) { return t.ExpandMap(vars) }, nil
		},
		writes: []func(v any) (string, error){func(v any) (string, error) { return v.(func() (string, error))() }},
	})
}
