//go:build go1.27

package internet_test

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"testing"

	internet "github.com/ltr8-io/ltr8-internet-go"
)

// encoding/json/v2 answers otherwise than encoding/json, in three places that the README names. It
// builds from Go 1.27.
func TestJSONV2(t *testing.T) {
	a, _ := internet.ParseHostName("a.example")

	// null sets the field to the zero value, which v1 leaves as it was.
	v := struct{ N internet.HostName }{a}
	if err := json.Unmarshal([]byte(`{"N":null}`), &v); err != nil || !v.N.IsZero() {
		t.Errorf("null: %q, %v", v.N, err)
	}

	// A lone surrogate and an octet that is no UTF-8 are refused by the package itself, and never
	// reach UnmarshalText.
	for _, in := range []string{`{"N":"a\ud800"}`, "{\"N\":\"a\xff\"}"} {
		w := struct{ N internet.HostName }{a}
		err := json.Unmarshal([]byte(in), &w)
		if _, ok := errors.AsType[*jsontext.SyntacticError](err); !ok {
			t.Errorf("%q: %T %v", in, err, err)
		}
		if _, ok := errors.AsType[*internet.HostParseError](err); ok {
			t.Errorf("%q: the text reached the read", in)
		}
		if w.N != a {
			t.Errorf("%q: the field became %q", in, w.N)
		}
	}

	// A refusal of the library is wrapped in a *json.SemanticError, and is found by errors.As.
	w := struct{ N internet.HostName }{a}
	err := json.Unmarshal([]byte(`{"N":"-a"}`), &w)
	if _, ok := errors.AsType[*json.SemanticError](err); !ok {
		t.Errorf("%T %v", err, err)
	}
	if _, ok := errors.AsType[*internet.HostParseError](err); !ok {
		t.Errorf("the refusal is lost: %v", err)
	}
	if w.N != a {
		t.Error("a refusal changed the field")
	}

	// A type with no text form is no {}.
	if _, err := json.Marshal(internet.IPv4Parser{}); err == nil {
		t.Error("a parser was written")
	}
	if got, err := json.Marshal(struct{ R internet.IRI }{}); err != nil || string(got) != `{"R":""}` {
		t.Errorf("%s %v", got, err)
	}
}
