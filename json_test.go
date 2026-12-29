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

// MarshalText is the value's own text, as 1.0.0 wrote it, under no format and held to no length: a
// value read under wider options is written as it was read, and UnmarshalText, which reads as the
// standard format does, refuses it. The zero value of a type that is no value answers ErrZero.
func TestMarshalTextIsTheValuesOwnText(t *testing.T) {
	wideIRI, _ := internet.NewIRIFormat(internet.IRIOptions{MaxLength: new(int64(9000))})
	wideTpl, _ := internet.NewURITemplateFormat(internet.URITemplateOptions{MaxLength: new(int64(9000))})
	intlBox, _ := internet.NewMailboxFormat(internet.MailboxOptions{AllowInternationalized: true})
	dotBox, _ := internet.NewMailboxFormat(internet.MailboxOptions{AllowDotAtomDomain: true})
	longIRI := "a:" + strings.Repeat("\U0001F600", 8191)
	longTpl := strings.Repeat("\U0001F600", 8193)
	r, err1 := wideIRI.Parse(longIRI)
	tpl, err2 := wideTpl.Parse(longTpl)
	intl, err3 := intlBox.Parse("\u00e9@example.com")
	dotAtom, err4 := dotBox.Parse("a@b_c")
	if err := errors.Join(err1, err2, err3, err4); err != nil {
		t.Fatal(err)
	}
	type held struct {
		R internet.IRI
		T internet.URITemplate
		M internet.Mailbox
		D internet.Mailbox
	}
	out, err := json.Marshal(held{r, tpl, intl, dotAtom})
	want, _ := json.Marshal(map[string]string{"D": "a@b_c", "M": "\u00e9@example.com", "R": longIRI, "T": longTpl})
	var got, wanted map[string]string
	if err != nil || json.Unmarshal(out, &got) != nil || json.Unmarshal(want, &wanted) != nil ||
		len(got) != 4 || got["R"] != wanted["R"] || got["T"] != wanted["T"] || got["M"] != wanted["M"] ||
		got["D"] != wanted["D"] {
		t.Fatalf("json.Marshal of values read under wider options: %.80q, %v", out, err)
	}
	// UnmarshalText reads under the standard format, and refuses each, changing nothing.
	var back held
	for name, f := range map[string]func() error{
		"IRI":      func() error { return back.R.UnmarshalText([]byte(longIRI)) },
		"template": func() error { return back.T.UnmarshalText([]byte(longTpl)) },
		"mailbox":  func() error { return back.M.UnmarshalText([]byte("\u00e9@example.com")) },
		"dot-atom": func() error { return back.D.UnmarshalText([]byte("a@b_c")) },
	} {
		if err := f(); err == nil {
			t.Errorf("%s: UnmarshalText read what the standard format refuses", name)
		}
	}
	if back != (held{}) {
		t.Errorf("a refused UnmarshalText changed the value")
	}
	for name, marshal := range map[string]func() ([]byte, error){
		"zero HostName": internet.HostName{}.MarshalText,
		"zero Mailbox":  internet.Mailbox{}.MarshalText,
		"zero Host":     internet.Host{}.MarshalText,
		"zero HostPort": internet.HostPort{}.MarshalText,
	} {
		if out, err := marshal(); err != internet.ErrZero || out != nil {
			t.Errorf("%s: %q, %v", name, out, err)
		}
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
}
