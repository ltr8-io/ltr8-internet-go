package internet_test

import (
	"encoding/json"
	"reflect"

	internet "ltr8.io/internet"
)

func init() {
	register("punycode", impl{
		syntax:     reflect.TypeOf((*internet.PunycodeSyntaxError)(nil)),
		constraint: reflect.TypeOf((*internet.PunycodeSyntaxError)(nil)),
		limit:      reflect.TypeOf((*internet.PunycodeLimitError)(nil)),
		readers: func(c suiteCase) ([]reader, bool, error) {
			return []reader{{name: "decode", read: func(s string) (any, error) { return internet.DecodePunycode(s) }}}, false, nil
		},
		value: func(c suiteCase) (any, error) {
			var s string
			err := json.Unmarshal(c.value, &s)
			return s, err
		},
		writes: []func(v any) (string, error){func(v any) (string, error) { return internet.EncodePunycode(v.(string)) }},
		shape:  func(v any) any { return v },
	})
}
