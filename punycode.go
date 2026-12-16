package internet

import (
	"strings"
	"unicode/utf8"

	units "ltr8.io/unicode-units"
)

// MaxPunycodeLength is the most code points of Punycode that the library reads or writes: 256.
// Punycode is ASCII, so for a text that is Punycode its code points and its octets agree. No option
// changes it. RFC 3492 sets no limit, so this one is the library's.
const MaxPunycodeLength = 256

// RFC 3492 section 5's parameters, as IDNA uses them, and section 6.4's maxint, which the library
// holds to 2^31 - 1.
const (
	pcBase        = 36
	pcTMin        = 1
	pcTMax        = 26
	pcSkew        = 38
	pcDamp        = 700
	pcInitialBias = 72
	pcInitialN    = 128
	pcMaxInt      = 1<<31 - 1
)

// adapt is RFC 3492 section 6.1's bias adaptation. Every value is an int64, so that a 32-bit int
// never overflows in it.
func adapt(delta, numPoints int64, first bool) int64 {
	if first {
		delta /= pcDamp
	} else {
		delta /= 2
	}
	delta += delta / numPoints
	k := int64(0)
	for delta > ((pcBase-pcTMin)*pcTMax)/2 {
		delta /= pcBase - pcTMin
		k += pcBase
	}
	return k + (pcBase-pcTMin+1)*delta/(delta+pcSkew)
}

func digitValue(c byte) int64 {
	switch {
	case 'a' <= c && c <= 'z':
		return int64(c - 'a')
	case 'A' <= c && c <= 'Z':
		return int64(c - 'A')
	case '0' <= c && c <= '9':
		return int64(c-'0') + 26
	}
	return -1
}

func digitChar(d int64) byte {
	if d < 26 {
		return byte('a' + d)
	}
	return byte('0' + d - 26)
}

func threshold(k, bias int64) int64 {
	switch {
	case k <= bias:
		return pcTMin
	case k >= bias+pcTMax:
		return pcTMax
	}
	return k - bias
}

// decodePunycode is RFC 3492 section 6.2, with the library's limits and refusals.
func decodePunycode(s string) ([]rune, refusal) {
	if units.LongerThanCodePoints(s, MaxPunycodeLength) {
		return nil, refusal{reasonTooLong, 0}
	}
	out := make([]rune, 0, len(s))
	b := strings.LastIndexByte(s, '-')
	pos := 0
	if b > 0 {
		for i := 0; i < b; {
			c := s[i]
			if c >= 0x80 {
				return nil, refusal{ReasonNotBasic, i}
			}
			out = append(out, rune(c))
			i++
		}
		pos = b + 1
	}
	n, bias, i := int64(pcInitialN), int64(pcInitialBias), int64(0)
	for pos < len(s) {
		start := pos
		old, w := i, int64(1)
		for k := int64(pcBase); ; k += pcBase {
			if pos == len(s) {
				return nil, refusal{ReasonTruncated, len(s)}
			}
			d := digitValue(s[pos])
			if d < 0 {
				return nil, refusal{ReasonDigit, pos}
			}
			pos++
			if d > (pcMaxInt-i)/w {
				return nil, refusal{ReasonOverflow, start}
			}
			i += d * w
			t := threshold(k, bias)
			if d < t {
				break
			}
			if w > pcMaxInt/(pcBase-t) {
				return nil, refusal{ReasonOverflow, start}
			}
			w *= pcBase - t
		}
		count := int64(len(out)) + 1
		bias = adapt(i-old, count, old == 0)
		if i/count > pcMaxInt-n {
			return nil, refusal{ReasonOverflow, start}
		}
		n += i / count
		i %= count
		if n > utf8.MaxRune || 0xd800 <= n && n <= 0xdfff {
			return nil, refusal{ReasonCodePoint, start}
		}
		out = append(out, 0)
		copy(out[i+1:], out[i:])
		out[i] = rune(n)
		i++
	}
	return out, refusal{}
}

// encodePunycode is RFC 3492 section 6.3's, which the caller holds to 256 code points first.
func encodePunycode(in []rune) (string, refusal) {
	if len(in) > MaxPunycodeLength {
		return "", refusal{reasonTooLong, -1}
	}
	var out []byte
	for _, r := range in {
		if r < 0x80 {
			out = append(out, byte(r))
		}
	}
	b := int64(len(out))
	h := b
	if b > 0 {
		out = append(out, '-')
	}
	n, delta, bias := int64(pcInitialN), int64(0), int64(pcInitialBias)
	for h < int64(len(in)) {
		m := int64(pcMaxInt)
		for _, r := range in {
			if int64(r) >= n && int64(r) < m {
				m = int64(r)
			}
		}
		delta += (m - n) * (h + 1)
		n = m
		for _, r := range in {
			if int64(r) < n {
				delta++
			}
			if int64(r) == n {
				q := delta
				for k := int64(pcBase); ; k += pcBase {
					t := threshold(k, bias)
					if q < t {
						break
					}
					out = append(out, digitChar(t+(q-t)%(pcBase-t)))
					q = (q - t) / (pcBase - t)
				}
				out = append(out, digitChar(q))
				bias = adapt(delta, h+1, h == b)
				delta = 0
				h++
			}
		}
		delta++
		n++
	}
	if len(out) > MaxPunycodeLength {
		return "", refusal{reasonTooLong, -1}
	}
	return string(out), refusal{}
}

// DecodePunycode reads the Punycode that an A-label carries after its "xn--", RFC 3492 with IDNA's
// parameters, and answers the text it decodes to. Nothing is judged of that text but that it is
// Unicode: IDNA2008's checks are a host name's. It refuses a text of more than 256 code points, one
// whose integers pass 2^31 - 1, and a code point beyond U+10FFFF or a surrogate. The first it
// refuses with a *PunycodeLimitError and the others with a *PunycodeSyntaxError. The 256 count code
// points, each ill-formed subpart of UTF-8 as one.
func DecodePunycode(text string) (string, error) {
	r, f := decodePunycode(text)
	if f.reason != "" {
		return "", punycodeRefusal(f)
	}
	return string(r), nil
}

// EncodePunycode writes a text as RFC 3492 section 6.3 does. It refuses, with a *PunycodeLimitError
// of LimitTooLong whose index is -1, a text whose Punycode would be of more than 256 octets, and it
// does so before it encodes a text of more than 256 code points. A text that is no
// UTF-8 is refused with the reason NotUnicode at its first octet of no character. The writer is
// the one place a text is limited that is not read.
func EncodePunycode(text string) (string, error) {
	if len(text) > MaxPunycodeLength*utf8.UTFMax {
		// A text this long has more than 256 code points, or an octet of no character.
		for i := 0; i < len(text); {
			r, n := decode(text, i)
			if r == noChar {
				return "", &PunycodeSyntaxError{ReasonNotUnicode, i}
			}
			i += n
		}
		return "", &PunycodeLimitError{Limit: LimitTooLong, Bound: MaxPunycodeLength, Index: -1}
	}
	points := make([]rune, 0, len(text))
	for i := 0; i < len(text); {
		r, n := decode(text, i)
		if r == noChar {
			return "", &PunycodeSyntaxError{ReasonNotUnicode, i}
		}
		points = append(points, r)
		if len(points) > MaxPunycodeLength {
			return "", &PunycodeLimitError{Limit: LimitTooLong, Bound: MaxPunycodeLength, Index: -1}
		}
		i += n
	}
	s, f := encodePunycode(points)
	if f.reason != "" {
		return "", punycodeRefusal(f)
	}
	return s, nil
}
