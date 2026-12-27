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
			if len(c.options) == 0 {
				p, _ := internet.NewURITemplateParser(internet.URITemplateOptions{})
				return []reader{
					{name: "plain", read: func(s string) (any, error) { return internet.ParseURITemplate(s) }, valid: internet.ValidURITemplate},
					{name: "parser", read: func(s string) (any, error) { return p.Parse(s) }, valid: p.Valid},
				}, false, nil
			}
			var o internet.URITemplateOptions
			var err error
			if o.MinLength, err = optInt(c, "min_length"); err != nil {
				return nil, false, err
			}
			if o.MaxLength, err = optInt(c, "max_length"); err != nil {
				return nil, false, err
			}
			if o.MaxLevel, err = optInt(c, "max_level"); err != nil {
				return nil, false, err
			}
			p, err := internet.NewURITemplateParser(o)
			if err != nil {
				return nil, true, nil
			}
			return []reader{{name: "parser", parser: true, read: func(s string) (any, error) { return p.Parse(s) }, valid: p.Valid,
				violation: func(s string) (string, bool, bool) {
					t, err := internet.ParseURITemplate(s)
					k, bad := p.Violation(t)
					return string(k), bad, err == nil
				}}}, false, nil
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
			t, err := internet.ParseURITemplate(v.Template)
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
