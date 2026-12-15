package internet_test

import (
	"encoding/json"
	"reflect"

	internet "github.com/ltr8-io/ltr8-internet-go"
)

func init() {
	register("punycode", impl{
		syntax:     reflect.TypeOf((*internet.PunycodeError)(nil)),
		constraint: reflect.TypeOf((*internet.PunycodeError)(nil)),
		readers: func(c suiteCase) ([]reader, bool, error) {
			return []reader{{name: "decode", read: func(s string) (any, error) { return internet.DecodePunycode(s) }}}, false, nil
		},
		value: func(c suiteCase) (any, error) {
			var s string
			err := json.Unmarshal(c.value, &s)
			return s, err
		},
		write: func(v any) (string, error) { return internet.EncodePunycode(v.(string)) },
		shape: func(v any) any { return v },
	})
}
