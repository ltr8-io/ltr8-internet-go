package internet

import (
	"bytes"
	"strings"
	"unicode/utf8"
)

// A text is what a scan reads: a string, or the octets of a read of a []byte, which are judged
// where they are and never copied to a string to be judged.
type text interface{ string | []byte }

// stringOf is the text as a string: a string itself, and the octets copied.
func stringOf[T text](t T) string {
	if s, ok := any(t).(string); ok {
		return s
	}
	return string(any(t).([]byte))
}

func indexByte[T text](t T, c byte) int {
	if s, ok := any(t).(string); ok {
		return strings.IndexByte(s, c)
	}
	return bytes.IndexByte(any(t).([]byte), c)
}

func lastIndexByte[T text](t T, c byte) int {
	if s, ok := any(t).(string); ok {
		return strings.LastIndexByte(s, c)
	}
	return bytes.LastIndexByte(any(t).([]byte), c)
}

// hasPrefix reports whether t begins with the ASCII prefix p.
func hasPrefix[T text](t T, p string) bool {
	if len(t) < len(p) {
		return false
	}
	for i := 0; i < len(p); i++ {
		if t[i] != p[i] {
			return false
		}
	}
	return true
}

// noChar stands for an octet that is part of no UTF-8 character. No format admits it, as none
// admits a lone surrogate.
const noChar rune = -1

// decode is the character at i and its size in bytes. An octet of no character is noChar, of the
// size of its maximal subpart (Unicode section 3.9): a lead octet and the continuation octets that
// Table 3-7 admits after it, or one octet where none does. A real U+FFFD is of size 3.
func decode[T text](s T, i int) (rune, int) {
	var r rune
	var n int
	if str, ok := any(s).(string); ok {
		r, n = utf8.DecodeRuneInString(str[i:])
	} else {
		r, n = utf8.DecodeRune(any(s).([]byte)[i:])
	}
	if r == utf8.RuneError && n <= 1 {
		return noChar, subpart(s, i)
	}
	return r, n
}

// subpart is the size of the maximal subpart of an ill-formed sequence that starts at i, which is
// 1 to 3.
func subpart[T text](s T, i int) int {
	lo, hi := byte(0x80), byte(0xBF)
	need := 0
	switch b := s[i]; {
	case 0xC2 <= b && b <= 0xDF:
		need = 1
	case b == 0xE0:
		need, lo = 2, 0xA0
	case 0xE1 <= b && b <= 0xEF:
		need = 2
		if b == 0xED {
			hi = 0x9F
		}
	case b == 0xF0:
		need, lo = 3, 0x90
	case 0xF1 <= b && b <= 0xF3:
		need = 3
	case b == 0xF4:
		need, hi = 3, 0x8F
	}
	n := 1
	for ; n <= need && i+n < len(s) && lo <= s[i+n] && s[i+n] <= hi; n++ {
		lo, hi = 0x80, 0xBF
	}
	return n
}

func isDigit(c byte) bool { return '0' <= c && c <= '9' }

func isALPHA(c byte) bool { return 'a' <= c|0x20 && c|0x20 <= 'z' }

func hexValue(c byte) int {
	switch {
	case '0' <= c && c <= '9':
		return int(c - '0')
	case 'a' <= c && c <= 'f':
		return int(c-'a') + 10
	case 'A' <= c && c <= 'F':
		return int(c-'A') + 10
	}
	return -1
}

// scanIPv4 reads a dotted quad that fills s.
func scanIPv4[T text](s T) ([4]byte, refusal) {
	var out [4]byte
	i := 0
	for part := 0; part < 4; part++ {
		if i == len(s) {
			return out, refusal{ReasonUnexpectedEnd, len(s)}
		}
		if !isDigit(s[i]) {
			return out, refusal{ReasonUnexpectedCharacter, i}
		}
		v := int(s[i] - '0')
		i++
		if v == 0 && i < len(s) && isDigit(s[i]) {
			return out, refusal{ReasonLeadingZero, i}
		}
		for i < len(s) && isDigit(s[i]) {
			v = v*10 + int(s[i]-'0')
			if v > 255 {
				return out, refusal{ReasonOctetAbove255, i}
			}
			i++
		}
		out[part] = byte(v)
		if part == 3 {
			break
		}
		if i == len(s) {
			return out, refusal{ReasonUnexpectedEnd, len(s)}
		}
		if s[i] != '.' {
			return out, refusal{ReasonUnexpectedCharacter, i}
		}
		i++
	}
	if i < len(s) {
		if s[i] == '.' {
			return out, refusal{ReasonOctetCount, i}
		}
		return out, refusal{ReasonUnexpectedCharacter, i}
	}
	return out, refusal{}
}

// scanIPv6 reads RFC 4291 section 2.2's text forms that fill s.
func scanIPv6[T text](s T) ([16]byte, refusal) {
	var groups [8]uint16
	n := 0    // groups read
	gap := -1 // the number of groups before a "::"
	i := 0
	var out [16]byte
	if len(s) == 0 {
		return out, refusal{ReasonUnexpectedEnd, 0}
	}
	if s[0] == ':' {
		if len(s) == 1 {
			return out, refusal{ReasonUnexpectedEnd, 1}
		}
		if s[1] != ':' {
			return out, refusal{ReasonUnexpectedCharacter, 1}
		}
		gap = 0
		i = 2
	}
	for i < len(s) {
		// A group, or the first dec-octet of a dotted quad, which is read as a group until its dot.
		// A place for it is judged before its character: none is left after eight groups, or after
		// seven and a "::".
		if n == 8 || gap >= 0 && n == 7 {
			return out, refusal{ReasonGroupCount, i}
		}
		start := i
		v, digits := 0, 0
		for i < len(s) && hexValue(s[i]) >= 0 {
			if digits == 4 {
				return out, refusal{ReasonGroupTooLong, i}
			}
			v = v<<4 | hexValue(s[i])
			digits++
			i++
		}
		if digits == 0 {
			if i < len(s) {
				return out, refusal{ReasonUnexpectedCharacter, i}
			}
			return out, refusal{ReasonUnexpectedEnd, len(s)}
		}
		if i < len(s) && s[i] == '.' {
			room := 6
			if n > room || gap < 0 && n != room {
				return out, refusal{ReasonGroupCount, i}
			}
			if gap >= 0 && n > 5 {
				return out, refusal{ReasonGroupCount, i}
			}
			for j := start; j < i; j++ {
				if !isDigit(s[j]) {
					return out, refusal{ReasonUnexpectedCharacter, i}
				}
			}
			quad, r := scanIPv4(s[start:])
			if r.reason != "" {
				// A refusal of the first dec-octet, which was read as a group, is at its dot.
				if start+r.index < i {
					return out, refusal{r.reason, i}
				}
				return out, refusal{r.reason, start + r.index}
			}
			groups[n] = uint16(quad[0])<<8 | uint16(quad[1])
			groups[n+1] = uint16(quad[2])<<8 | uint16(quad[3])
			n += 2
			i = len(s)
			break
		}
		if n == 8 || gap >= 0 && n == 7 {
			return out, refusal{ReasonGroupCount, start}
		}
		groups[n] = uint16(v)
		n++
		if i == len(s) {
			break
		}
		if s[i] != ':' {
			return out, refusal{ReasonUnexpectedCharacter, i}
		}
		// A group with no room for another, or for the zero groups of a "::". A second "::" is
		// found first, where it stands.
		if n == 8 || gap >= 0 && n == 7 {
			if gap >= 0 && i+1 < len(s) && s[i+1] == ':' {
				return out, refusal{ReasonSecondCompression, i + 1}
			}
			return out, refusal{ReasonGroupCount, i}
		}
		i++
		if i == len(s) {
			return out, refusal{ReasonUnexpectedEnd, len(s)}
		}
		if s[i] == ':' {
			if gap >= 0 {
				return out, refusal{ReasonSecondCompression, i}
			}
			if n > 7 {
				return out, refusal{ReasonGroupCount, i - 1}
			}
			gap = n
			i++
		}
	}
	switch {
	case gap < 0 && n < 8:
		return out, refusal{ReasonUnexpectedEnd, len(s)}
	case gap >= 0 && n > 7:
		return out, refusal{ReasonGroupCount, len(s)}
	}
	var full [8]uint16
	if gap < 0 {
		full = groups
	} else {
		copy(full[:gap], groups[:gap])
		copy(full[8-(n-gap):], groups[gap:n])
	}
	for k, g := range full {
		out[2*k], out[2*k+1] = byte(g>>8), byte(g)
	}
	return out, refusal{}
}
