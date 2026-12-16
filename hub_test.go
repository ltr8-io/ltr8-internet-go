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
	// write writes a value read or made.
	write func(v any) (string, error)
	// shape renders a value read as the case's accepted shape.
	shape func(v any) any
	// judge asks the parser's judgement of a value; the parser is the first that readers made.
	judge func(rs []reader, v any) (constraint string, bad bool)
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
	// violation reads the text with the plain read and asks the parser's judgement of the value.
	// asked is false where the constraint is on the text, which has no value to judge.
	violation func(text string) (constraint string, bad bool, asked bool)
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
		written, err := im.write(v)
		if c.reason != "" {
			if err == nil {
				return fmt.Errorf("the writer wrote %q for a value it refuses", written)
			}
			return nil
		}
		if err != nil || written != *c.written {
			return fmt.Errorf("written %q, %v, want %q", written, err, *c.written)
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
			got, err := im.write(v)
			if err != nil || got != *c.written {
				return fmt.Errorf("written %q, %v, want %q", got, err, *c.written)
			}
		}
		if im.judge != nil && r.parser {
			if k, bad := im.judge(rs, v); bad {
				return fmt.Errorf("the parser's judgement of its own value is %s", k)
			}
		}
	}
	return nil
}

func hexOf(b []byte) string { return hex.EncodeToString(b) }

var _ = []any{maps.Keys[map[int]int], slices.Contains[[]int], strconv.Itoa, regexp.MustCompile, filepath.Join, os.Getenv, exec.Command}
