package internet_test

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const hubName = "ltr8-internet"
const hubVariable = "LTR8_HUB_INTERNET"

// An impl is how one format of the suite is asked of the library: every read it has, the writer,
// the judgement of a value by the options, and the types of its two refusals.
type impl struct {
	// readers makes the reads for a case's options, or says that the parser is refused.
	readers func(c suiteCase) (rs []reader, optionsRefused bool, err error)
	// value makes the library's value from a case's value member, for a write.
	value func(c suiteCase) (any, error)
	// writes are the writers of a value read or made: the format's, of the greatest bounds, and
	// the value's own where the port keeps one. Each writes the case's written text.
	writes []func(v any) (string, error)
	// shape renders a value read as the case's accepted shape.
	shape func(v any) any
	// syntax and constraint are the types of the two refusals, and limit of a limit, nil where the
	// format has none.
	syntax, constraint, limit reflect.Type
}

// A reader is one entry point of the library for a format.
type reader struct {
	name  string
	read  func(text string) (any, error)
	valid func(text string) bool // nil where the library has none
	// parser is true where the reader was made from the case's options.
	parser bool
	// violation reads the text with the standard format's read and asks the write of the case's
	// format, which refuses the value for the constraint the read refuses its text for. asked is
	// false where the constraint is on the text, which has no value to judge.
	violation func(text string) (constraint string, bad bool, asked bool)
	// offset is where the case's text begins in the text the reader reads, which an index of a
	// refusal counts from.
	offset int
	// quiet is the quiet form of the read, which answers false exactly where the read refuses.
	quiet func(text string) (any, bool)
	// asText marks a read of the text as given, whose value is the text.
	asText bool
	// format is the format whose read this is, which writes the value it reads, or nil.
	format any
}

var impls = map[string]impl{}

func register(format string, i impl) { impls[format] = i }

func asFields(err error) (reason string, index int, constraint string, ok bool) {
	v := reflect.ValueOf(err)
	if v.Kind() != reflect.Pointer || v.IsNil() {
		return
	}
	v = v.Elem()
	if v.Kind() != reflect.Struct {
		return
	}
	index = -1
	if f := v.FieldByName("Reason"); f.IsValid() {
		reason = string(f.String())
		index = int(v.FieldByName("Index").Int())
	}
	if f := v.FieldByName("Limit"); f.IsValid() {
		reason = f.String()
		index = int(v.FieldByName("Index").Int())
	}
	if f := v.FieldByName("Constraint"); f.IsValid() {
		constraint = f.String()
	}
	return reason, index, constraint, true
}

// ask asks the library every entry point for the case, and compares each answer with it.
func ask(c suiteCase) error {
	im, ok := impls[c.format]
	if !ok {
		return fmt.Errorf("no adapter for the format %s", c.format)
	}
	rs, optionsRefused, err := im.readers(c)
	if err != nil {
		return err
	}
	if c.refusesOption {
		if !optionsRefused {
			return errors.New("options admitting nothing made a parser")
		}
		return nil
	}
	if optionsRefused {
		return errors.New("the options were refused")
	}
	if c.value != nil {
		v, err := im.value(c)
		if err != nil {
			return fmt.Errorf("making the value: %w", err)
		}
		for i, write := range im.writes {
			written, err := write(v)
			if c.reason != "" {
				if err == nil {
					return fmt.Errorf("writer %d wrote %q for a value it refuses", i, written)
				}
				continue
			}
			if err != nil || written != *c.written {
				return fmt.Errorf("writer %d: written %q, %v, want %q", i, written, err, *c.written)
			}
		}
		return nil
	}
	for _, r := range rs {
		if err := judgeRead(c, im, rs, r); err != nil {
			return fmt.Errorf("%s: %w", r.name, err)
		}
	}
	return nil
}

func judgeRead(c suiteCase, im impl, rs []reader, r reader) error {
	v, err := r.read(c.text)
	if r.quiet != nil {
		q, ok := r.quiet(c.text)
		if ok != (err == nil) {
			return fmt.Errorf("the quiet read answers %v where the read answers %v", ok, err)
		}
		if ok && !reflect.DeepEqual(q, v) {
			return fmt.Errorf("the quiet read answers %v where the read answers %v", q, v)
		}
	}
	if r.valid != nil {
		want := c.accepted != nil
		if got := r.valid(c.text); got != want {
			return fmt.Errorf("valid(%q) is %v, want %v", c.text, got, want)
		}
	}
	switch {
	case c.reason != "":
		if err == nil {
			return fmt.Errorf("accepted, want %s at %d", c.reason, c.index)
		}
		want := im.syntax
		if listedLimits[c.reason] {
			want = im.limit
		}
		if reflect.TypeOf(err) != want {
			return fmt.Errorf("refused with %T, want %v: %v", err, want, err)
		}
		reason, index, _, _ := asFields(err)
		if index >= 0 {
			index -= r.offset
		}
		if reason != c.reason || index != c.index {
			return fmt.Errorf("refused %s at %d, want %s at %d", reason, index, c.reason, c.index)
		}
	case c.constraint != "":
		if err == nil {
			return fmt.Errorf("accepted, want the constraint %s", c.constraint)
		}
		if reflect.TypeOf(err) != im.constraint {
			return fmt.Errorf("refused with %T, want %v: %v", err, im.constraint, err)
		}
		_, _, constraint, _ := asFields(err)
		if constraint != strings.ToUpper(c.constraint) {
			return fmt.Errorf("refused for %s, want %s", constraint, strings.ToUpper(c.constraint))
		}
		if r.violation != nil {
			k, bad, asked := r.violation(c.text)
			if asked && (!bad || k != strings.ToUpper(c.constraint)) {
				return fmt.Errorf("the judgement of the value is %q, %v, want %s", k, bad, strings.ToUpper(c.constraint))
			}
		}
	default:
		if err != nil {
			return fmt.Errorf("refused: %v", err)
		}
		if r.asText {
			if v != c.text {
				return fmt.Errorf("the text read is %q, want the text given", v)
			}
			return nil
		}
		if string(c.accepted) != "true" && string(c.accepted) != "false" {
			var want any
			if e := json.Unmarshal(c.accepted, &want); e != nil {
				return e
			}
			if got := im.shape(v); !reflect.DeepEqual(got, want) {
				return fmt.Errorf("read %v, want %v", got, want)
			}
		}
		if c.written != nil {
			for i, write := range im.writes {
				got, err := write(v)
				if err != nil || got != *c.written {
					return fmt.Errorf("writer %d: written %q, %v, want %q", i, got, err, *c.written)
				}
			}
		}
		if r.format != nil {
			if err := writeRule(r.format, v); err != nil {
				return err
			}
			if c.written != nil {
				out, err := method(r.format, "Append", []byte(nil), v)
				if e := asError(err); e != nil || string(out.([]byte)) != *c.written {
					return fmt.Errorf("the format wrote %q, %v, want %q", out, e, *c.written)
				}
			}
		}
	}
	return nil
}

func hexOf(b []byte) string { return hex.EncodeToString(b) }

var _ = []any{maps.Keys[map[int]int], slices.Contains[[]int], strconv.Itoa, regexp.MustCompile, filepath.Join, os.Getenv, exec.Command}
