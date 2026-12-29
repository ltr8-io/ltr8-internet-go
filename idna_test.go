package internet_test

import (
	"testing"
	"unicode"

	internet "ltr8.io/internet"
)

// Every code point has the property RFC 5892 section 3 gives it, held against the invariants of
// its rules that the Go's own unicode package states, and a few anchors that RFC 5892 appendix B
// and RFC 5894 name.
func TestEveryCodePointHasItsDerivedProperty(t *testing.T) {
	counts := map[internet.IDNAProperty]int{}
	for r := rune(0); r <= unicode.MaxRune; r++ {
		if 0xd800 <= r && r <= 0xdfff {
			continue
		}
		p := internet.IDNAPropertyOf(r)
		counts[p]++
		letterDigit := unicode.In(r, unicode.Ll, unicode.Lu, unicode.Lo, unicode.Nd, unicode.Lm, unicode.Mn, unicode.Mc)
		switch p {
		case internet.IDNAPValid:
			if !letterDigit && r != '-' && r != 0xdf && r != 0x3c2 && r != 0x6fd && r != 0x6fe && r != 0xf0b && r != 0x3007 &&
				!(0x30fb == r) {
				t.Errorf("%U is PVALID and is no letter or digit", r)
			}
			if unicode.IsSpace(r) || unicode.Is(unicode.Cc, r) {
				t.Errorf("%U is PVALID", r)
			}
		case internet.IDNAUnassigned:
			if !(unicode.In(r, unicode.L, unicode.M, unicode.N, unicode.P, unicode.S, unicode.Z, unicode.Cc, unicode.Cf, unicode.Co, unicode.Cs) == false) && !(r >= 0xfdd0 && r <= 0xfdef) {
				t.Errorf("%U is UNASSIGNED but is assigned", r)
			}
		case internet.IDNAContextJ:
			if r != 0x200c && r != 0x200d {
				t.Errorf("%U is CONTEXTJ", r)
			}
		}
	}
	for r, want := range map[rune]internet.IDNAProperty{
		'a': internet.IDNAPValid, '0': internet.IDNAPValid, '-': internet.IDNAPValid, 'A': internet.IDNADisallowed, ' ': internet.IDNADisallowed,
		0xdf: internet.IDNAPValid, 0x3c2: internet.IDNAPValid, 0x6fd: internet.IDNAPValid, 0xf0b: internet.IDNAPValid,
		0x200c: internet.IDNAContextJ, 0x200d: internet.IDNAContextJ, 0xb7: internet.IDNAContextO, 0x375: internet.IDNAContextO,
		0x5f3: internet.IDNAContextO, 0x5f4: internet.IDNAContextO, 0x30fb: internet.IDNAContextO, 0x660: internet.IDNAContextO,
		0x6f0: internet.IDNAContextO, 0xe0000: internet.IDNAUnassigned, 0x378: internet.IDNAUnassigned, 0x2028: internet.IDNADisallowed,
		0x1160: internet.IDNADisallowed, 0x3164: internet.IDNADisallowed, 0x2f800: internet.IDNADisallowed, 0xfffe: internet.IDNADisallowed,
	} {
		if got := internet.IDNAPropertyOf(r); got != want {
			t.Errorf("%U is %v, want %v", r, got, want)
		}
	}
	if counts[internet.IDNAPValid] < 100000 || counts[internet.IDNAContextJ] != 2 || counts[internet.IDNAContextO] != 5+10+10 {
		t.Errorf("counts: %v", counts)
	}
}

// The contextual rules apply per occurrence, as the erratum 3312 of RFC 5892 has it.
func TestContextRulesApplyPerOccurrence(t *testing.T) {
	for _, tc := range []struct {
		label string
		ok    bool
	}{
		{"l\u00b7l", true}, {"a\u00b7l", false}, {"l\u00b7a", false}, {"l\u00b7l\u00b7a", false}, {"a\u200c", false},
		{"\u0915\u094d\u200c", true}, {"\u0915\u094d\u200d", true}, {"\u200d", false}, {"\u0915\u200c", false},
		{"\u0643\u200c\u0643", true}, {"\u0643\u200c", false}, {"\u0643\u200c\u0627", true}, {"\u0643\u200c\u0627\u0061", true}, {"\u0643\u200c\u0061", false},
		{"\u05d0\u05f3", true}, {"\u05f3", false}, {"\u05d0\u05f4", true}, {"\u3042\u30fb", true}, {"a\u30fb", false},
		{"\u0661\u0660", true}, {"\u0661\u06f0", false}, {"\u0661\u0660\u06f0", false}, {"\u06f0\u0660", false},
		{"\u0375\u03b1", true}, {"\u03b1\u0375", false}, {"a\u0375", false}, {"\u0375", false},
	} {
		if _, bad := internet.IDNACharacterViolation(tc.label); bad == tc.ok {
			t.Errorf("%+q: ok is %v", tc.label, !bad)
		}
	}
}

// Each of RFC 5893 section 2's six conditions is broken, and held, by a label of its own.
func TestEachBidiRule(t *testing.T) {
	for _, tc := range []struct {
		label string
		want  int
	}{
		{"1\u05d0", 1}, {"-a", 1}, {"\u0661", 1}, {"", 1},
		{"\u05d0a", 2}, {"\u05d0\u0628a", 2}, {"\u05d0 ", 2},
		{"\u05d0-", 3}, {"\u05d0,", 3}, {"\u05d0\u0301\u0301", 0}, {"\u05d0-\u0301", 3}, {"\u05d01", 0}, {"\u05d0\u0661", 0},
		{"\u05d01\u0661", 4}, {"\u0628\u06611", 4},
		{"a\u05d0", 5}, {"a\u0661", 5}, {"a\u0628", 5},
		{"a-", 6}, {"a,", 6}, {"a1", 0}, {"a-1", 0}, {"a", 0}, {"a\u0301", 0},
	} {
		got, _ := internet.IDNABidiViolation(tc.label)
		if got != tc.want {
			t.Errorf("%+q breaks %d, want %d", tc.label, got, tc.want)
		}
	}
	// The rule applies to a label of a character of Bidi_Class R, AL or AN, and to no other.
	for label, rtl := range map[string]bool{"\u05d0": true, "a\u0628": true, "1\u0661": true, "a1-": false,
		"\u00e9\u0301": false, "": false} {
		if got := internet.IDNAHasRightToLeft(label); got != rtl {
			t.Errorf("%+q: IDNAHasRightToLeft is %v", label, got)
		}
	}
}
