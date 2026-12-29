package internet_test

import (
	"errors"
	"fmt"
	"reflect"
)

// The pad that a ranged read places a case's text in, so that an index counted from the range and
// not from the text is caught: beyond ASCII, beyond the Basic Multilingual Plane and an octet of no
// character before, and beyond ASCII and a character cut short after.
const (
	padBefore = "\u00e9\U0001F600\xff:"
	padAfter  = ":\u00e9\xe2\x82"
)

// errQuiet stands for a quiet read's false, which has no error of its own.
var errQuiet = errors.New("the quiet read answered false")

// method calls a format's method by its name, and answers its two results.
func method(f any, name string, args ...any) (any, any) {
	m := reflect.ValueOf(f).MethodByName(name)
	if !m.IsValid() {
		panic(fmt.Sprintf("%T has no method %s", f, name))
	}
	in := make([]reflect.Value, len(args))
	for i, a := range args {
		in[i] = reflect.ValueOf(a)
	}
	out := m.Call(in)
	return out[0].Interface(), out[1].Interface()
}

func asError(v any) error {
	err, _ := v.(error)
	return err
}

func hasMethod(f any, name string) bool { return reflect.ValueOf(f).MethodByName(name).IsValid() }

// formatReaders are the reads of a format that the runner asks of a case: the read of the whole
// text, of a range of a larger one, and of octets, each with its quiet form and its check beside
// it; the read of the text as given in each form, and its write; and the read by the value function
// where valueRead is not nil, which answers the format's own type. Each reads to the format's type
// but the text's reads, whose value is the text. parsed marks the format made of the case's
// options.
func formatReaders(f any, parsed bool, valueRead func(text string) (any, error)) []reader {
	bytesForms := hasMethod(f, "ParseBytes")
	quiet := func(name string, args func(string) []any) func(string) (any, bool) {
		return func(s string) (any, bool) {
			v, ok := method(f, name, args(s)...)
			return v, ok.(bool)
		}
	}
	valid := func(name string, args func(string) []any) func(string) bool {
		return func(s string) bool {
			m := reflect.ValueOf(f).MethodByName(name)
			in := []reflect.Value{}
			for _, a := range args(s) {
				in = append(in, reflect.ValueOf(a))
			}
			return m.Call(in)[0].Bool()
		}
	}
	read := func(name string, args func(string) []any) func(string) (any, error) {
		return func(s string) (any, error) {
			v, err := method(f, name, args(s)...)
			return v, asError(err)
		}
	}
	whole := func(s string) []any { return []any{s} }
	ranged := func(s string) []any {
		return []any{padBefore + s + padAfter, len(padBefore), len(padBefore) + len(s)}
	}
	octets := func(s string) []any {
		return []any{[]byte(padBefore + s + padAfter), len(padBefore), len(padBefore) + len(s)}
	}
	forms := []struct {
		suffix string
		args   func(string) []any
		offset int
	}{{"", whole, 0}, {"Range", ranged, len(padBefore)}}
	if bytesForms {
		forms = append(forms, struct {
			suffix string
			args   func(string) []any
			offset int
		}{"Bytes", octets, len(padBefore)})
	}
	var rs []reader
	for _, form := range forms {
		rs = append(rs, reader{
			name: "Parse" + form.suffix, parser: parsed, offset: form.offset, format: f,
			read:  read("Parse"+form.suffix, form.args),
			valid: valid("Valid"+form.suffix, form.args),
			quiet: quiet("TryParse"+form.suffix, form.args),
		})
		rs = append(rs, reader{
			name: "ParseString" + form.suffix, parser: parsed, offset: form.offset, asText: true,
			read:  read("ParseString"+form.suffix, form.args),
			quiet: quiet("TryParseString"+form.suffix, form.args),
		})
	}
	rs = append(rs, reader{
		name: "AppendString", parser: parsed, asText: true,
		read: func(s string) (any, error) {
			out, err := method(f, "AppendString", []byte("x"), s)
			b := out.([]byte)
			if err != nil {
				if string(b) != "x" {
					return nil, fmt.Errorf("a refused write left %q", b)
				}
				return nil, asError(err)
			}
			return string(b[1:]), nil
		},
		valid: func(s string) bool {
			ok, _ := method1(f, "WritableString", s)
			return ok.(bool)
		},
	})
	if valueRead != nil {
		rs = append(rs, reader{name: "value function", parser: parsed, read: valueRead})
	}
	return rs
}

// method1 calls a method of one result.
func method1(f any, name string, args ...any) (any, bool) {
	m := reflect.ValueOf(f).MethodByName(name)
	in := make([]reflect.Value, len(args))
	for i, a := range args {
		in[i] = reflect.ValueOf(a)
	}
	return m.Call(in)[0].Interface(), true
}

// writeRule holds a value that a format read to its write: what the format writes, its read reads
// back to an equal value, and Writable says so.
func writeRule(f any, v any) error {
	out, err := method(f, "Append", []byte(nil), v)
	if e := asError(err); e != nil {
		return fmt.Errorf("the format refuses to write what it read: %v", e)
	}
	text := string(out.([]byte))
	back, err := method(f, "Parse", text)
	if e := asError(err); e != nil {
		return fmt.Errorf("the format refuses %q, which it wrote: %v", text, e)
	}
	if !reflect.DeepEqual(back, v) {
		return fmt.Errorf("the format wrote %q, which reads back as %v and not %v", text, back, v)
	}
	if ok, _ := method1(f, "Writable", v); !ok.(bool) {
		return errors.New("Writable is false of a value the format wrote")
	}
	return nil
}
