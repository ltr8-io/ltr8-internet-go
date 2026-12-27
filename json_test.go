package internet_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	internet "ltr8.io/internet"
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
	in := `{"Name":"b\u00fccher.example","Host":"[::1]","Port":"[::1]:80","Ref":"a://b/c\u00e9?d#e","Box":"a@b.example","Tpl":"{a,b}"}`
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
	want := `{"Name":"b` + "\u00fc" + `cher.example","Host":"::1","Port":"[::1]:80","Ref":"a://b/c` + "\u00e9" + `?d#e",` +
		`"Box":"a@b.example","Tpl":"{a,b}"}`
	if string(out) != want {
		t.Errorf("%s", out)
	}
	// A refusal changes nothing, and is the library's own error.
	before := d
	err = json.Unmarshal([]byte(`{"Name":"-a"}`), &d)
	var pe *internet.HostSyntaxError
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
	r2, _ := internet.StandardIRI.Parse("a:b")
	if err := json.Unmarshal([]byte(`null`), &r2); err != nil || r2.String() != "a:b" {
		t.Errorf("%v %q", err, r2.String())
	}
	// A type with no text form is no {}.
	if _, err := json.Marshal(internet.Value{}); err == nil {
		t.Error("a Value was written as JSON")
	}
	if err := json.Unmarshal([]byte(`"x"`), &internet.Value{}); err == nil {
		t.Error("a Value was read from JSON")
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

// MarshalText is the standard format's write: it writes what the standard format reads back, and
// refuses a value read under wider options that the standard format would refuse in its text, with
// the standard format's error. The zero value of a type that is no value answers ErrZero.
func TestMarshalTextIsTheStandardWrite(t *testing.T) {
	wideIRI, _ := internet.NewIRIFormat(internet.IRIOptions{MaxLength: new(int64(9000))})
	wideTpl, _ := internet.NewURITemplateFormat(internet.URITemplateOptions{MaxLength: new(int64(9000))})
	wideBox, _ := internet.NewMailboxFormat(internet.MailboxOptions{AllowDotAtomDomain: true, AllowInternationalized: true})
	r, _ := wideIRI.Parse("a:" + strings.Repeat("\U0001F600", 8191))
	tpl, _ := wideTpl.Parse(strings.Repeat("\U0001F600", 8193))
	intl, _ := wideBox.Parse("\u00e9@example.com")
	dotAtom, _ := wideBox.Parse("a@b_c")
	for name, tc := range map[string]struct {
		marshal func() ([]byte, error)
		want    string
	}{
		"IRI":               {r.MarshalText, "internet: reference: MAX_LENGTH, more than 8192 code points"},
		"template":          {tpl.MarshalText, "internet: URI Template: MAX_LENGTH, more than 8192 code points"},
		"mailbox, UTF-8":    {intl.MarshalText, "internet: mailbox: CHARACTER at byte 0"},
		"mailbox, dot-atom": {dotAtom.MarshalText, "internet: mailbox: " + mailboxReason(t, "a@b_c")},
		"zero HostName":     {internet.HostName{}.MarshalText, internet.ErrZero.Error()},
		"zero Mailbox":      {internet.Mailbox{}.MarshalText, internet.ErrZero.Error()},
		"zero Host":         {internet.Host{}.MarshalText, internet.ErrZero.Error()},
		"zero HostPort":     {internet.HostPort{}.MarshalText, internet.ErrZero.Error()},
	} {
		out, err := tc.marshal()
		if err == nil || err.Error() != tc.want || out != nil {
			t.Errorf("%s: %q, %v, want %s", name, out, err, tc.want)
		}
	}
	// UnmarshalText refuses what MarshalText refuses, and changes nothing.
	for _, m := range []internet.Mailbox{intl, dotAtom} {
		var back internet.Mailbox
		if err := back.UnmarshalText([]byte(m.String())); err == nil || back.String() != "" {
			t.Errorf("%q: UnmarshalText read what MarshalText refuses", m)
		}
	}
	var c *internet.IRIConstraintError
	if _, err := r.MarshalText(); !errors.As(err, &c) || c.Count != 8193 || c.Bound != 8192 {
		t.Errorf("the IRI's refusal: %#v", err)
	}
	for _, text := range []string{"a:b", "https://b\u00fccher.example/?q#f", ""} {
		r, _ := internet.StandardIRI.Parse(text)
		if out, err := r.MarshalText(); err != nil || string(out) != text {
			t.Errorf("%q: %q, %v", text, out, err)
		}
	}
	for _, text := range []string{"b\u00fccher.example:8080", "[2001:db8::1]:80", "10.0.0.1"} {
		hp, _ := internet.StandardHostPort.Parse(text)
		h, _ := internet.StandardHost.Parse(strings.TrimSuffix(strings.TrimSuffix(text, ":8080"), ":80"))
		if out, err := hp.MarshalText(); err != nil || string(out) != text {
			t.Errorf("%q: %q, %v", text, out, err)
		}
		if out, err := h.MarshalText(); err != nil || string(out) != h.String() || h.IsZero() {
			t.Errorf("%q: %q, %v", text, out, err)
		}
	}
	n, _ := internet.StandardHostName.Parse("xn--bcher-kva.example")
	if out, err := n.MarshalText(); err != nil || string(out) != "b\u00fccher.example" {
		t.Errorf("%q, %v", out, err)
	}
	m, _ := internet.StandardMailbox.Parse("user@example.com")
	if out, err := m.MarshalText(); err != nil || string(out) != "user@example.com" {
		t.Errorf("%q, %v", out, err)
	}
}

// mailboxReason is the reason the standard mailbox format refuses a text for.
func mailboxReason(t *testing.T, text string) string {
	t.Helper()
	var e *internet.MailboxSyntaxError
	if _, err := internet.StandardMailbox.Parse(text); !errors.As(err, &e) {
		t.Fatalf("%q: %v", text, err)
	} else {
		return strings.TrimPrefix(err.Error(), "internet: mailbox: ")
	}
	return ""
}
