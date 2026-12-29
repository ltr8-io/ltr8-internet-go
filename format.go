package internet

import (
	"strconv"

	units "ltr8.io/unicode-units"
)

// A format of the package reads one type and writes it under the options it was made of. Each is
// a pointer to an immutable struct, made by its constructor and never changed, so that any number
// of goroutines may share one, as they may share its refusals: the library's own are safe. The
// reads of every format are in reads.go: each has the same fifteen, of one pattern, and a
// template's format the ten of them that read no octets.

// A kind is which method of a refusal a text or a value is refused by.
type kind uint8

const (
	kindNone kind = iota
	// kindSyntax is a text that is no text of the format: a reason and an index.
	kindSyntax
	// kindConstraint is a value or a text that an option refuses, with no figure.
	kindConstraint
	// kindLength is a text whose length in code points an option refuses.
	kindLength
	// kindBound is a figure of the value that a bound refuses: a prefix length, a port, a level.
	kindBound
	// kindHostBits is a network with a bit set past its prefix.
	kindHostBits
	// kindUnwritable is a value that no text of the format spells.
	kindUnwritable
)

// judged is why a text or a value is refused, or nothing where it is read. Beside a reason the
// index is into the text judged, counted from its start; a reason's index of -1 names no place.
type judged struct {
	kind       kind
	reason     Reason
	index      int
	constraint Constraint
	// figure is the prefix length, the port or the level that a bound or the host bits refuse.
	figure int64
	// text is what a write that is no value's own reason refuses.
	text TextReason
	// cause is the host's refusal of a host and port's HOST and HOST_TOO_LONG.
	cause refusal
	// schemeEnd is where a reference's scheme ends, -1 where it has none, for a constraint.
	schemeEnd int
}

func (j judged) ok() bool { return j.kind == kindNone }

func syntaxOf(r refusal) judged { return judged{kind: kindSyntax, reason: r.reason, index: r.index} }

func constraintOf(c Constraint) judged { return judged{kind: kindConstraint, constraint: c} }

func unwritable(r TextReason) judged { return judged{kind: kindUnwritable, text: r} }

// at moves the index of a syntax refusal by the start of the range read, so that it counts from
// the start of the text given. An index of -1 names no place, and stays.
func (j judged) at(from int) int {
	if j.index < 0 {
		return j.index
	}
	return from + j.index
}

// answered panics where a caller's refusal answered no error, which would make a refused read a
// read of the zero value.
func answered(err error, refusal, method string) error {
	if err == nil {
		panic("internet: the " + refusal + "'s " + method + " answered a nil error")
	}
	return err
}

func longerThan[T text](t T, max int64) bool {
	if s, ok := any(t).(string); ok {
		return units.LongerThanCodePoints(s, max)
	}
	return units.LongerThanCodePointsBytes(any(t).([]byte), max)
}

func shorterThan[T text](t T, min int64) bool {
	if s, ok := any(t).(string); ok {
		return units.ShorterThanCodePoints(s, min)
	}
	return units.ShorterThanCodePointsBytes(any(t).([]byte), min)
}

// codePoints counts a text as its length is judged, each maximal subpart of ill-formed UTF-8 one.
// Only a refusal handed to a caller's refusal counts the whole text.
func codePoints[T text](t T) int64 {
	if s, ok := any(t).(string); ok {
		return int64(units.CodePointsInString(s))
	}
	return int64(units.CodePoints(any(t).([]byte)))
}

// rangeOf is text[from:to], checked against the text's length first. A []byte is sliced against its
// capacity, so the slice alone would read octets past its length that the caller never passed.
func rangeOf[T text](t T, from, to int) T {
	if from < 0 || to < from || to > len(t) {
		panic("internet: the range [" + strconv.Itoa(from) + ", " + strconv.Itoa(to) +
			") is out of a text of length " + strconv.Itoa(len(t)))
	}
	return t[from:to]
}

// handed is the text a caller's read refusal is handed: a string itself, and of octets those up to
// the range's end, copied, so that every index into the range is an index into what is handed.
func handed[T text](t T, to int) string {
	if s, ok := any(t).(string); ok {
		return s
	}
	return string(any(t).([]byte)[:to])
}

// madeCheck panics for a format that no constructor made, the zero value of its type, naming the
// constructor that makes one.
func madeCheck(made bool, constructor string) {
	if !made {
		panic("internet: the zero format reads and writes nothing; " + constructor + " makes one")
	}
}
