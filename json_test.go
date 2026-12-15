package internet_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	internet "github.com/ltr8-io/ltr8-internet-go"
)

// A value that holds a text is a JSON string, by MarshalText and UnmarshalText, and a type with no
// text form is refused and not written as {}.
func TestJSON(t *testing.T) {
	type doc struct {
		Name internet.HostName
		Host internet.Host
		Port internet.HostPort
		Ref  internet.IRI
		Box  internet.Mailbox
		Tpl  internet.URITemplate
	}
	in := `{"Name":"b\u00fccher.example","Host":"[::1]","Port":"[::1]:80","Ref":"a://b/c?d#e","Box":"a@b.example","Tpl":"{a,b}"}`
	var d doc
	if err := json.Unmarshal([]byte(in), &d); err != nil {
		t.Fatal(err)
	}
	if d.Name.ASCII() != "xn--bcher-kva.example" || portOf(d.Port) != 80 || d.Tpl.Level() != 3 {
		t.Errorf("%+v", d)
	}
	out, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"Name":"b` + "\u00fc" + `cher.example","Host":"::1","Port":"[::1]:80","Ref":"a://b/c?d#e",` +
		`"Box":"a@b.example","Tpl":"{a,b}"}`
	if string(out) != want {
		t.Errorf("%s", out)
	}
	// A refusal changes nothing, and is the library's own error.
	before := d
	err = json.Unmarshal([]byte(`{"Name":"-a"}`), &d)
	var pe *internet.HostParseError
	if !errors.As(err, &pe) || d != before && d.Name != before.Name {
		t.Errorf("%v", err)
	}
	// UnmarshalText reads to the default length.
	long := `"a:` + strings.Repeat("b", 8192) + `"`
	var r internet.IRI
	err = json.Unmarshal([]byte(long), &r)
	var ce *internet.IRIConstraintError
	if !errors.As(err, &ce) || ce.Constraint != internet.ConstraintMaxLength {
		t.Errorf("%v", err)
	}
	// null leaves the value as it was, under encoding/json.
	r2, _ := internet.ParseIRI("a:b")
	if err := json.Unmarshal([]byte(`null`), &r2); err != nil || r2.String() != "a:b" {
		t.Errorf("%v %q", err, r2.String())
	}
	// A type with no text form is no {}.
	if _, err := json.Marshal(internet.IPv4Parser{}); err == nil {
		t.Error("a parser was written as JSON")
	}
	if _, err := json.Marshal(internet.Value{}); err == nil {
		t.Error("a Value was written as JSON")
	}
	if err := json.Unmarshal([]byte(`"x"`), &internet.IRIParser{}); err == nil {
		t.Error("a parser was read from JSON")
	}
	// The zero value of a type with no value is refused.
	if _, err := json.Marshal(internet.HostName{}); err == nil {
		t.Error("the zero HostName was written")
	}
	if got, err := json.Marshal(internet.IRI{}); err != nil || string(got) != `""` {
		t.Errorf("%s %v", got, err)
	}
}

func portOf(h internet.HostPort) uint16 { p, _ := h.Port(); return p }
