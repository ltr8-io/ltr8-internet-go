package internet_test

import (
	"math/rand/v2"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"

	internet "ltr8.io/internet"
)

// The tests of what a caller hands the formats of references and templates, as points_test.go
// holds them of addresses.

// A write is handed values read under wider options and texts that are no UTF-8. Each is refused as
// the format's read refuses the same text, and none panics; the zero values are the empty text.
func TestAWriteOfAReferenceTrustsNothingItIsHanded(t *testing.T) {
	wide := must(internet.NewIRIFormat(internet.IRIOptions{MaxLength: new(int64(65536))}))
	long := read(wide.Parse("http://a/" + strings.Repeat("\U0001F600", 8192)))
	iri := read(wide.Parse("http://\u00e9.example/"))
	deep := read(internet.StandardURITemplate.Parse("{+a}"))
	shallow := must(internet.NewURITemplateFormat(internet.URITemplateOptions{MaxLevel: new(1)}))
	for _, tc := range []struct {
		name     string
		write    func([]byte) ([]byte, error)
		writable bool
		want     string
	}{
		{"IRI of 8,201 code points", func(d []byte) ([]byte, error) { return internet.StandardIRI.Append(d, long) },
			internet.StandardIRI.Writable(long), "*internet.IRIConstraintError MAX_LENGTH"},
		{"IRI to a URI format", func(d []byte) ([]byte, error) { return internet.StandardURI.Append(d, iri) },
			internet.StandardURI.Writable(iri), readOf(internet.StandardURI, iri.String())},
		{"template of level 2 to level 1", func(d []byte) ([]byte, error) { return shallow.Append(d, deep) },
			shallow.Writable(deep), "*internet.URITemplateConstraintError MAX_LEVEL"},
		{"IRI text of no UTF-8", func(d []byte) ([]byte, error) { return internet.StandardIRI.AppendString(d, "a:/\xff") },
			internet.StandardIRI.WritableString("a:/\xff"), readOf(internet.StandardIRI, "a:/\xff")},
		{"IRI text of a surrogate's octets", func(d []byte) ([]byte, error) {
			return internet.StandardIRI.AppendString(d, "a:\xed\xa0\x80")
		}, internet.StandardIRI.WritableString("a:\xed\xa0\x80"), readOf(internet.StandardIRI, "a:\xed\xa0\x80")},
		{"template text of no UTF-8", func(d []byte) ([]byte, error) {
			return internet.StandardURITemplate.AppendString(d, "/{a}\xc0\x80")
		}, internet.StandardURITemplate.WritableString("/{a}\xc0\x80"), readOf(internet.StandardURITemplate, "/{a}\xc0\x80")},
	} {
		_, err := appended(t, tc.name, tc.write)
		if got := describe(err); got != tc.want || err == nil {
			t.Errorf("%s: %s, want %s", tc.name, got, tc.want)
		}
		if tc.writable {
			t.Errorf("%s: the check is true of a value refused", tc.name)
		}
	}
	for name, write := range map[string]func([]byte) ([]byte, error){
		"zero IRI":         func(d []byte) ([]byte, error) { return internet.StandardIRI.Append(d, internet.IRI{}) },
		"zero URITemplate": func(d []byte) ([]byte, error) { return internet.StandardURITemplate.Append(d, internet.URITemplate{}) },
	} {
		if out, err := appended(t, name, write); out != "" || err != nil {
			t.Errorf("%s: %q, %v, want the empty text", name, out, err)
		}
	}
	absolute := must(internet.NewIRIFormat(internet.IRIOptions{AllowRelative: new(false)}))
	if _, err := appended(t, "zero IRI, no relative", func(d []byte) ([]byte, error) { return absolute.Append(d, internet.IRI{}) }); describe(err) !=
		readOf(absolute, "") || absolute.Writable(internet.IRI{}) {
		t.Errorf("the zero IRI to a format of no relative reference: %s", describe(err))
	}
}

// A value read from octets holds none of them.
func TestNothingOfTheCallersIsKeptByAReference(t *testing.T) {
	text := []byte("xhttp://example.com/a?b#c")
	r, err := internet.StandardIRI.ParseBytes(text, 1, len(text))
	if err != nil {
		t.Fatal(err)
	}
	s, err := internet.StandardURI.ParseStringBytes(text, 1, len(text))
	if err != nil {
		t.Fatal(err)
	}
	for i := range text {
		text[i] = 'z'
	}
	if r.String() != "http://example.com/a?b#c" || s != "http://example.com/a?b#c" {
		t.Errorf("a read of octets holds them: %q, %q", r, s)
	}
}

// The quiet read by a value function agrees with the read, of the empty text among them.
func TestTheQuietValueReadOfAReferenceAgrees(t *testing.T) {
	parts := func(ref string, _, _, _, _ int, _ string, _, _, _, _ int) string { return ref }
	absolute := must(internet.NewIRIFormat(internet.IRIOptions{AllowRelative: new(false)}))
	for _, f := range []*internet.IRIFormat{internet.StandardIRI, internet.StandardURI, absolute} {
		for _, text := range []string{"", "a:", "/a", "%", "http://\u00e9/", "a:\xff"} {
			v, err := internet.ParseIRIValue(f, text, parts)
			w, ok := internet.TryParseIRIValue(f, text, parts)
			if (err == nil) != ok || v != w {
				t.Errorf("%q: ParseIRIValue %q %v, TryParseIRIValue %q %v", text, v, err, w, ok)
			}
		}
	}
	level := func(tpl string, _ int) string { return tpl }
	for _, text := range []string{"", "{a}", "{", "{+a}"} {
		v, err := internet.ParseURITemplateValue(internet.StandardURITemplate, text, level)
		w, ok := internet.TryParseURITemplateValue(internet.StandardURITemplate, text, level)
		if (err == nil) != ok || v != w {
			t.Errorf("%q: ParseURITemplateValue %q %v, TryParseURITemplateValue %q %v", text, v, err, w, ok)
		}
	}
}

// The checks of a reference make no error and allocate nothing for a text or a value refused, and
// answer true exactly where the read or the write succeeds, over generated texts.
func TestTheChecksOfAReferenceDoNoRefusalsWork(t *testing.T) {
	iri := read(internet.StandardIRI.Parse("http://\u00e9.example/"))
	octets := []byte("xa:b c")
	for check, f := range map[string]func() bool{
		"Valid IRI, refused":           func() bool { return internet.StandardIRI.Valid("a:%zz") },
		"ValidBytes URI, refused":      func() bool { return internet.StandardURI.ValidBytes(octets, 1, 6) },
		"Writable URI, of an IRI":      func() bool { return internet.StandardURI.Writable(iri) },
		"WritableString IRI":           func() bool { return internet.StandardIRI.WritableString("a b") },
		"Valid template, refused":      func() bool { return internet.StandardURITemplate.Valid("{a") },
		"ValidRange template, refused": func() bool { return internet.StandardURITemplate.ValidRange("x}", 1, 2) },
	} {
		if got := allocs(func() { sinkValid = f() }); got != 0 {
			t.Errorf("%s allocates %v times", check, got)
		}
		if f() {
			t.Errorf("%s is true", check)
		}
	}
	rnd := rand.New(rand.NewPCG(3986, 6570))
	samples := []string{"http://example.com/a?b#c", "//a/b", "/a/b", "a:", "mailto:a@b", "http://[::1]:80/",
		"http://\u00e9.example/\U0001F600", "{a}", "/x{+a,b}", "{?q*}", "{#a:3}"}
	alphabet := "az09:/?#[]@!$&'()*+,;=%{}-._~ \u00e9\U0001F600\xff\xe2\x82"
	formats := []any{internet.StandardIRI, internet.StandardURI, internet.StandardURITemplate}
	asked := 0
	for range 10000 {
		b := []byte(samples[rnd.IntN(len(samples))])
		for range rnd.IntN(3) {
			if len(b) == 0 {
				break
			}
			i := rnd.IntN(len(b))
			c := alphabet[rnd.IntN(len(alphabet))]
			switch rnd.IntN(3) {
			case 0:
				b[i] = c
			case 1:
				b = append(b[:i], b[i+1:]...)
			default:
				b = append(b[:i], append([]byte{c}, b[i:]...)...)
			}
		}
		text := string(b)
		padded := "\U0001F600\xff" + text + "\xe2\x82"
		from, to := len("\U0001F600\xff"), len("\U0001F600\xff")+len(text)
		for _, f := range formats {
			v, err := method(f, "Parse", text)
			read := asError(err) == nil
			forms := []struct {
				name string
				args []any
			}{{"Valid", []any{text}}, {"ValidRange", []any{padded, from, to}}, {"WritableString", []any{text}}}
			if hasMethod(f, "ValidBytes") {
				forms = append(forms, struct {
					name string
					args []any
				}{"ValidBytes", []any{[]byte(padded), from, to}})
			}
			for _, form := range forms {
				if got, _ := method1(f, form.name, form.args...); got.(bool) != read {
					t.Fatalf("%T %s of %q is %v, and Parse answers %v", f, form.name, text, got, err)
				}
			}
			out, werr := method(f, "AppendString", []byte(nil), text)
			if (asError(werr) == nil) != read || read && string(out.([]byte)) != text {
				t.Fatalf("%T AppendString of %q: %v, and Parse answers %v", f, text, werr, err)
			}
			if read {
				out, werr := method(f, "Append", []byte(nil), v)
				if got, _ := method1(f, "Writable", v); asError(werr) != nil || !got.(bool) || string(out.([]byte)) != text {
					t.Fatalf("%T Append of %q read: %q %v, Writable %v", f, text, out, werr, got)
				}
			}
			asked++
		}
	}
	if asked != 30000 {
		t.Errorf("%d texts asked", asked)
	}
}

// One format of each kind is shared by goroutines that read and write through it at once.
func TestSharedFormatsOfReferences(t *testing.T) {
	uri := must(internet.NewIRIFormat(internet.IRIOptions{Grammar: internet.GrammarURI, Schemes: []string{"http"},
		MaxLength: new(int64(64))}))
	tpl := must(internet.NewURITemplateFormat(internet.URITemplateOptions{MaxLevel: new(2)}))
	var wg sync.WaitGroup
	failures := make(chan string, 64)
	for g := range 8 {
		wg.Go(func() {
			dst := make([]byte, 0, 128)
			for i := range 200 {
				text := "http://example.com/" + strings.Repeat("a", g+i%7) + "?q"
				r, err := uri.ParseBytes([]byte(text), 0, len(text))
				out, werr := uri.Append(dst[:0], r)
				if err != nil || werr != nil || string(out) != text || uri.Valid("ftp://a/") {
					failures <- "URI " + text
					return
				}
				tt := "/x{+a}/" + strings.Repeat("y", g)
				v, err := tpl.Parse(tt)
				out, werr = tpl.Append(out[:0], v)
				if err != nil || werr != nil || string(out) != tt || tpl.Valid("{?a*}") {
					failures <- "template " + tt
					return
				}
			}
		})
	}
	wg.Wait()
	close(failures)
	for f := range failures {
		t.Error(f)
	}
}

// The README's figures of what allocates where a read, a check or a write parts from allocating
// nothing, or its answer, or its error alone.
func TestTheReadmesAllocationFigures(t *testing.T) {
	var (
		name internet.HostName
		mb   internet.Mailbox
		ref  internet.IRI
		tpl  internet.URITemplate
		err  error
	)
	ascii := []byte("www.example.com")
	illFormed := []byte("a\xffb")
	dst := make([]byte, 0, 64)
	// A name normalized allocates once less on a platform of 32 bits.
	normalized := 0.0
	if strconv.IntSize == 32 {
		normalized = 1
	}
	for _, c := range []struct {
		name string
		f    func()
		want float64
	}{
		{"Parse of www.example.com", func() { name, err = internet.StandardHostName.Parse("www.example.com") }, 5},
		{"ParseBytes of www.example.com", func() { name, err = internet.StandardHostName.ParseBytes(ascii, 0, len(ascii)) }, 5},
		{"Parse of b\u00fccher.example", func() { name, err = internet.StandardHostName.Parse("b\u00fccher.example") }, 18 - normalized},
		{"Valid of b\u00fccher.example", func() { sinkValid = internet.StandardHostName.Valid("b\u00fccher.example") }, 13 - normalized},
		{"Valid of xn--bcher-kva.example", func() { sinkValid = internet.StandardHostName.Valid("xn--bcher-kva.example") }, 12 - normalized},
		{"Valid of a host b\u00fccher.example", func() { sinkValid = internet.StandardHost.Valid("b\u00fccher.example") }, 13 - normalized},
		{"WritableString of b\u00fccher.example", func() { sinkValid = internet.StandardHostName.WritableString("b\u00fccher.example") }, 13 - normalized},
		{"AppendString of b\u00fccher.example", func() { dst, err = internet.StandardHostName.AppendString(dst[:0], "b\u00fccher.example") }, 13 - normalized},
		{"Parse of a mailbox", func() { mb, err = internet.StandardMailbox.Parse("a@example.com") }, 1},
		{"Parse of a reference", func() { ref, err = internet.StandardIRI.Parse("http://\u00e9.example/a?b#c") }, 1},
		{"Parse of a template", func() { tpl, err = internet.StandardURITemplate.Parse("/a{b}") }, 1},
		{"Valid of a, FF and b", func() { sinkValid = internet.StandardHostName.Valid("a\xffb") }, 2},
		{"Valid of FF", func() { sinkValid = internet.StandardHostName.Valid("\xff") }, 1},
		{"ValidBytes of a, FF and b", func() { sinkValid = internet.StandardHostName.ValidBytes(illFormed, 0, 3) }, 3},
		{"WritableString of a, FF and b", func() { sinkValid = internet.StandardHostName.WritableString("a\xffb") }, 2},
		{"Valid of a host a, FF and b", func() { sinkValid = internet.StandardHost.Valid("a\xffb") }, 2},
		{"Valid of a host and port a, FF and b", func() { sinkValid = internet.StandardHostPort.Valid("a\xffb:80") }, 2},
		{"Valid of www.example.com", func() { sinkValid = internet.StandardHostName.Valid("www.example.com") }, 0},
		{"Valid of a reference with b\u00fccher.example", func() { sinkValid = internet.StandardIRI.Valid("http://b\u00fccher.example/") }, 0},
	} {
		if got := allocs(c.f); got != c.want {
			t.Errorf("%s allocates %v times, and the README says %v", c.name, got, c.want)
		}
	}
	_, _, _, _, _ = name, mb, ref, tpl, err
}

// A length's refusal holds its fields in the order of the shape: the constraint, the count, the
// bound.
func TestALengthRefusalsFieldsAreInOrder(t *testing.T) {
	for _, v := range []any{internet.IRIConstraintError{}, internet.URITemplateConstraintError{},
		internet.MailboxConstraintError{}} {
		ty := reflect.TypeOf(v)
		var names []string
		for i := range ty.NumField() {
			names = append(names, ty.Field(i).Name+" "+ty.Field(i).Type.String())
		}
		if got := strings.Join(names, ", "); got != "Constraint internet.Constraint, Count int64, Bound int64" {
			t.Errorf("%s: %s", ty.Name(), got)
		}
	}
}
