package internet

import "encoding/binary"

// An EUIWidth is the width of the EUI that an [EUIFormat] reads and writes. The zero EUIWidth is
// an EUI-48.
type EUIWidth uint8

const (
	// EUI48 is an EUI-48 of six octets, RFC 9542 section 2.
	EUI48 EUIWidth = iota
	// EUI64 is an EUI-64 of eight octets, RFC 9542 section 3.
	EUI64
)

// EUIOptions are what an [EUIFormat] is made of: its width and the two refusals. The zero
// EUIOptions are an EUI-48 with the library's errors, which is [StandardEUI]. A refusal is nil only
// where the field is: a nil pointer of the caller's type in it is the caller's refusal, and is
// called, as Go calls a method of a nil pointer. A write never asks the ReadRefusal, nor a read the
// WriteRefusal.
type EUIOptions struct {
	// Width is the width of the EUI: EUI48 where it is not set.
	Width EUIWidth
	// ReadRefusal makes the error that a refused read returns. Where it is nil a read returns the
	// library's own, an [*EUISyntaxError].
	ReadRefusal EUIReadRefusal
	// WriteRefusal makes the error that a refused write returns. Where it is nil a write returns
	// the library's own, an [*EUISyntaxError] or a [*TextError].
	WriteRefusal EUIWriteRefusal
}

// An EUIFormat reads an EUI of its width in RFC 9542 section 1.1's hexadecimal notation, two
// hexadecimal digits an octet in either case, separated by "-" throughout or by ":" throughout, and
// writes one with upper-case digits and "-". It reads to the octets, a []byte of the width's
// length, or to a uint64, the first octet in the highest place. It is immutable and keeps nothing
// of what it reads or writes, so any number of goroutines may share one, as they may share its
// refusals: the library's own are safe.
//
// [NewEUIFormat] makes one, and [StandardEUI] and [StandardEUI64] are those of each width. The zero
// EUIFormat is none that a caller made, and panics where it is used. Two cannot be compared with
// ==, which does not compile; two *EUIFormat are equal where they are the same format.
type EUIFormat struct {
	_     [0]func()
	made  bool
	n     int // the octets of the width
	read  EUIReadRefusal
	write EUIWriteRefusal
}

// StandardEUI is the format of an EUI-48, with the library's errors.
var StandardEUI = must(NewEUIFormat(EUIOptions{}))

// StandardEUI64 is the format of an EUI-64, with the library's errors.
var StandardEUI64 = must(NewEUIFormat(EUIOptions{Width: EUI64}))

// NewEUIFormat makes the format of the options, or refuses a Width that is none of EUI48 and
// EUI64 with an [*OptionError]. Beside an error the format is nil.
func NewEUIFormat(o EUIOptions) (*EUIFormat, error) {
	f := &EUIFormat{made: true, read: o.ReadRefusal, write: o.WriteRefusal}
	switch o.Width {
	case EUI48:
		f.n = 6
	case EUI64:
		f.n = 8
	default:
		return nil, &OptionError{"Width"}
	}
	return f, nil
}

func (f *EUIFormat) check() { madeCheck(f.made, "NewEUIFormat") }

// Width answers the width of the EUI the format reads and writes.
func (f *EUIFormat) Width() EUIWidth {
	f.check()
	if f.n == 8 {
		return EUI64
	}
	return EUI48
}

// An EUIReadRefusal makes the error that a refused read of an [EUIFormat] returns, and the read
// returns it as it is. A format is made with one, or with nil for the library's own. A method is
// called only where a read refuses: never by a TryParse or a Valid. It is handed the very string
// the read was given, the same string, and the range read; a read of a []byte hands a new string of
// the array's octets up to the range's end, made for the call alone. Then the format that refused,
// whose Width is the width, and why. An error answered must not be nil: a nil one panics.
type EUIReadRefusal interface {
	// Syntax is the error for text[from:to], which is no EUI of the format's width: why, and where,
	// as a byte index into text, counted from its start and not from from.
	Syntax(text string, from, to int, f *EUIFormat, reason Reason, index int) error
}

// An EUIWriteRefusal makes the error that a refused write of an [EUIFormat] returns, and the write
// returns it as it is, with the destination unchanged. A format is made with one, or with nil for
// the library's own. A method is called only where a write refuses: never by a Writable. An error
// answered must not be nil: a nil one panics.
type EUIWriteRefusal interface {
	// Syntax is the error for the caller's own string, given to [EUIFormat.AppendString], which the
	// format's read refuses for the reason at the byte index into text.
	Syntax(text string, f *EUIFormat, reason Reason, index int) error
	// Unwritable is the error for an EUI of another width than the format's, which no text of the
	// format spells: [TextReasonEUIWidth]. It is handed nothing of the value.
	Unwritable(f *EUIFormat, reason TextReason) error
}

func judgeEUI[T text](f *EUIFormat, part T, _ bool) ([8]byte, judged) {
	f.check()
	o, r := scanEUI(part, f.n)
	if r.reason != "" {
		return o, syntaxOf(r)
	}
	return o, judged{}
}

func refuseEUIRead[T text](f *EUIFormat, text T, from, to int, j judged) error {
	if f.read == nil {
		return &EUISyntaxError{j.reason, j.at(from)}
	}
	return answered(f.read.Syntax(handed(text, to), from, to, f, j.reason, j.at(from)), "EUIReadRefusal",
		"Syntax")
}

// euiOctets is the octets of the width that a read found, a new slice.
func (f *EUIFormat) euiOctets(o [8]byte) []byte { return append([]byte(nil), o[:f.n]...) }

// euiNumber is the EUI as a number, its first octet in the highest place of the width.
func (f *EUIFormat) euiNumber(o [8]byte) uint64 {
	return binary.BigEndian.Uint64(o[:]) >> (64 - 8*f.n)
}

const upperHex = "0123456789ABCDEF"

func appendEUI(dst []byte, o []byte) []byte {
	for i, c := range o {
		if i > 0 {
			dst = append(dst, '-')
		}
		dst = append(dst, upperHex[c>>4], upperHex[c&15])
	}
	return dst
}

// Append appends the EUI's octets, two upper-case hexadecimal digits an octet separated by "-",
// and answers the destination. Octets of another length than the width's are
// [TextReasonEUIWidth], refused through the format's EUIWriteRefusal, by default with a
// [*TextError], and beside it the destination is as it was given.
func (f *EUIFormat) Append(dst []byte, eui []byte) ([]byte, error) {
	f.check()
	if len(eui) != f.n {
		return dst, f.unwritable()
	}
	return appendEUI(dst, eui), nil
}

// AppendUint64 appends the EUI of the number, its first octet in the highest place of the width,
// as [EUIFormat.Append] does. A number with a bit set above the width, of an EUI-48 above the
// 48th, is [TextReasonEUIWidth].
func (f *EUIFormat) AppendUint64(dst []byte, eui uint64) ([]byte, error) {
	f.check()
	if f.n == 6 && eui>>48 != 0 {
		return dst, f.unwritable()
	}
	var o [8]byte
	binary.BigEndian.PutUint64(o[:], eui<<(64-8*f.n))
	return appendEUI(dst, o[:f.n]), nil
}

// AppendString appends text as it is given, where [EUIFormat.ParseString] reads it, and refuses it
// otherwise, as that read does, handing the refusal the caller's own string.
func (f *EUIFormat) AppendString(dst []byte, text string) ([]byte, error) {
	if _, j := judgeEUI(f, text, false); !j.ok() {
		if f.write == nil {
			return dst, &EUISyntaxError{j.reason, j.index}
		}
		return dst, answered(f.write.Syntax(text, f, j.reason, j.index), "EUIWriteRefusal", "Syntax")
	}
	return append(dst, text...), nil
}

// Writable reports whether [EUIFormat.Append] writes the octets: whether they are of the width.
func (f *EUIFormat) Writable(eui []byte) bool { f.check(); return len(eui) == f.n }

// WritableUint64 reports whether [EUIFormat.AppendUint64] writes the number.
func (f *EUIFormat) WritableUint64(eui uint64) bool { f.check(); return f.n == 8 || eui>>48 == 0 }

// WritableString reports whether [EUIFormat.AppendString] writes text.
func (f *EUIFormat) WritableString(text string) bool { return f.Valid(text) }

func (f *EUIFormat) unwritable() error {
	if f.write == nil {
		return &TextError{TextReasonEUIWidth}
	}
	return answered(f.write.Unwritable(f, TextReasonEUIWidth), "EUIWriteRefusal", "Unwritable")
}
