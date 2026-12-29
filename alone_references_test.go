package internet_test

import (
	"strings"
	"testing"

	internet "ltr8.io/internet"
)

// The reference and template formats of one refusal ask it only of what it refuses, as
// alone_test.go asks of the addresses, the networks and the EUIs.

var (
	iriTexts = []string{"http://a b/", "", "ftp://example.com/", "/relative", "http://example.com/#f",
		"http://example.com/" + strings.Repeat("a", 40), "a:", "http://\u00e9.example/\xff"}
	iriWidth = internet.IRIOptions{Schemes: []string{"http"}, AllowRelative: new(false),
		AllowFragment: new(false), MinLength: new(int64(3)), MaxLength: new(int64(40))}
	templateTexts = []string{"{", "", "/a{+b}", "/" + strings.Repeat("a", 40), "/a{b}\xff"}
	templateWidth = internet.URITemplateOptions{MinLength: new(int64(1)), MaxLength: new(int64(40)),
		MaxLevel: new(1)}
)

func TestAWriteOfAReferenceNeverAsksTheReadRefusal(t *testing.T) {
	asked := 0
	wideIRI := must(internet.NewIRIFormat(internet.IRIOptions{MaxLength: new(int64(100))}))
	for _, grammar := range []internet.Grammar{internet.GrammarIRI, internet.GrammarURI} {
		c := &calls{}
		o := iriWidth
		o.Grammar, o.ReadRefusal = grammar, iriRead{c}
		f := must(internet.NewIRIFormat(o))
		var writes []aWrite
		for _, text := range iriTexts[2:7] {
			v := read(wideIRI.Parse(text))
			writes = append(writes, aWrite{"Append of " + text, func(d []byte) ([]byte, error) { return f.Append(d, v) },
				f.Writable(v)})
		}
		if grammar == internet.GrammarURI {
			v := read(wideIRI.Parse("http://\u00e9.example/"))
			writes = append(writes, aWrite{"Append of an IRI", func(d []byte) ([]byte, error) { return f.Append(d, v) },
				f.Writable(v)})
		}
		asked += askWrites(t, f, writes, iriTexts...)
		noCalls(t, "IRIReadRefusal", c)
	}

	c := &calls{}
	o := templateWidth
	o.ReadRefusal = tplRead{c}
	f := must(internet.NewURITemplateFormat(o))
	wideTemplate := must(internet.NewURITemplateFormat(internet.URITemplateOptions{MaxLength: new(int64(100))}))
	var writes []aWrite
	for _, text := range templateTexts[2:4] {
		v := read(wideTemplate.Parse(text))
		writes = append(writes, aWrite{"Append of " + text, func(d []byte) ([]byte, error) { return f.Append(d, v) },
			f.Writable(v)})
	}
	writes = append(writes, aWrite{"Append of the zero URITemplate",
		func(d []byte) ([]byte, error) { return f.Append(d, internet.URITemplate{}) }, f.Writable(internet.URITemplate{})})
	asked += askWrites(t, f, writes, templateTexts...)
	noCalls(t, "URITemplateReadRefusal", c)

	if asked != 35 {
		t.Errorf("%d writes asked", asked)
	}
}

func TestAReadOfAReferenceNeverAsksTheWriteRefusal(t *testing.T) {
	asked := 0
	for _, grammar := range []internet.Grammar{internet.GrammarIRI, internet.GrammarURI} {
		c := &calls{}
		o := iriWidth
		o.Grammar, o.WriteRefusal = grammar, iriWrite{c}
		f := must(internet.NewIRIFormat(o))
		asked += askReads(t, f, iriTexts...)
		for _, text := range iriTexts {
			_, e1 := internet.ParseIRIValue(f, text, iriParts)
			_, e2 := internet.ParseIRIValueBytes(f, []byte(text), 0, len(text), iriParts)
			valuesRefused(t, "reference "+text, e1, e2)
		}
		noCalls(t, "IRIWriteRefusal", c)
	}

	c := &calls{}
	o := templateWidth
	o.WriteRefusal = tplWrite{c}
	f := must(internet.NewURITemplateFormat(o))
	asked += askReads(t, f, templateTexts...)
	level := func(string, int) int { return 0 }
	for _, text := range templateTexts {
		_, e1 := internet.ParseURITemplateValue(f, text, level)
		_, e2 := internet.ParseURITemplateValueRange(f, text, 0, len(text), level)
		valuesRefused(t, "template "+text, e1, e2)
	}
	noCalls(t, "URITemplateWriteRefusal", c)

	if asked != 290 {
		t.Errorf("%d reads asked", asked)
	}
}
