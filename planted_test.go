package internet_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// plantedHub makes a copy of the hub's cases, edits it, and judges it as the suite is judged: by
// judgeHub, which is the function that runs the suite.
func plantedHub(t *testing.T, edit func(dir string)) *result {
	t.Helper()
	src := filepath.Join(hubDirectory(t, hubName, hubVariable), "conformance", "cases")
	hub := t.TempDir()
	dir := filepath.Join(hub, "conformance", "cases")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(src)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		raw, err := os.ReadFile(filepath.Join(src, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, entry.Name()), raw, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	edit(dir)
	res, err := judgeHub(hub)
	if err != nil {
		t.Fatalf("the planted suite is not read: %v", err)
	}
	return res
}

// inCase replaces the first old of the line of the case id with replacement. It fails where the
// case or the old text is not there, so that a plant that changes nothing is no plant.
func inCase(t *testing.T, dir, id, old, replacement string) {
	t.Helper()
	family, _, _ := strings.Cut(id, ".")
	path := filepath.Join(dir, family+".json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(raw), "\n")
	found := false
	for i, line := range lines {
		if !strings.HasPrefix(line, `{"id": "`+id+`", `) {
			continue
		}
		if !strings.Contains(line, old) || old == replacement {
			t.Fatalf("%s holds no %q to change to %q: %s", id, old, replacement, line)
		}
		lines[i] = strings.Replace(line, old, replacement, 1)
		found = true
	}
	if !found {
		t.Fatalf("no case %s", id)
	}
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0o644); err != nil {
		t.Fatal(err)
	}
}

type plant struct{ name, id, old, replacement string }

// A reader that passed a wrong answer would hold the library to nothing. Each plant is a wrong
// answer in a copy of the cases, in a case that nothing else would refuse, and each member that a
// case can state has one: the accepted value of each format, the written text, the reason, the
// index, the constraint, an option, the input, the parts of a reference, the level and the
// variables of a template, and an expansion. The reader is judgeHub, as it is for the suite, and it
// must fail the very case, and read the copy without a fault.
var plants = []plant{
	{"an address", "ipv4.rfc.1", `"accepted": "c0000210"`, `"accepted": "c0000211"`},
	{"an address written", "ipv4.rfc.1", `"written": "192.0.2.16"`, `"written": "192.0.2.17"`},
	{"a reason", "ipv4.octet0.11", `OCTET_ABOVE_255`, `OCTET_COUNT`},
	{"an index", "ipv4.octet0.11", `"index": 2`, `"index": 1`},
	{"the last digit of an index", "ipv4.octet0.11", `"index": 2`, `"index": 20`},
	{"a verdict, refused for accepted", "ipv4.rfc.2", `"accepted": "00000000", "written": "0.0.0.0"`,
		`"refused": {"reason": "OCTET_COUNT", "index": 0}`},
	{"a verdict, accepted for refused", "ipv4.octet0.11", `"refused": {"reason": "OCTET_ABOVE_255", "index": 2}`,
		`"accepted": "00000100", "written": "0.0.1.0"`},
	{"a constraint", "address-options.ipv4.3", `"constraint": "within"`, `"constraint": "excluding"`},
	{"an option", "address-options.ipv4.3", `"within": ["10.0.0.0/8"]`, `"within": ["9.0.0.0/8"]`},
	{"the input", "ipv4.rfc.1", `"input": "192.0.2.16"`, `"input": "192.0.2.17"`},
	{"the ascii of a name", "host-name-idna.name.1", `"ascii": "xn--bcher-kva.example"`, `"ascii": "xn--bcher-kvb.example"`},
	{"the unicode of a name", "host-name-idna.name.1", `"unicode": "b\u00fccher.example"`, `"unicode": "b\u00fcc.example"`},
	{"a bidi refusal", "host-name-idna.name.44", `BIDI_RULE`, `LABEL_HYPHEN`},
	{"a punycode reason", "punycode.text.2", `"DIGIT"`, `"NOT_BASIC"`},
	{"an expansion", "uri-template-expansion.op-none.1", `"written": "value"`, `"written": "values"`},
	{"the level of a template", "uri-template.shape.1", `"level": 1`, `"level": 2`},
	{"the variables of a template", "uri-template.shape.1", `"variables": []`, `"variables": ["a"]`},
	{"a template reason", "uri-template.shape.50", `PERCENT_ENCODING`, `LITERAL`},
	{"a template index", "uri-template.shape.50", `"index": 3`, `"index": 4`},
	{"the host of a reference", "rfc3986.uri-reference.examples.1", `"host": "ftp.is.co.za"`, `"host": "ftp.is.co.zb"`},
	{"the host kind", "rfc3986.uri-reference.examples.1", `"host_kind": "reg-name"`, `"host_kind": "ipv4"`},
	{"the path", "rfc3986.uri-reference.examples.1", `"path": "/rfc/rfc1808.txt"`, `"path": "/rfc/rfc1808.tx"`},
	{"the scheme", "rfc3986.uri-reference.examples.1", `"scheme": "ftp"`, `"scheme": "ftq"`},
	{"relative", "rfc3986.uri-reference.examples.1", `"relative": false`, `"relative": true`},
}

func TestAPlantedWrongAnswerFailsTheReader(t *testing.T) {
	for _, p := range plants {
		t.Run(p.name, func(t *testing.T) {
			res := plantedHub(t, func(dir string) { inCase(t, dir, p.id, p.old, p.replacement) })
			found := false
			for _, f := range res.failures {
				found = found || strings.HasPrefix(f, p.id+": ")
			}
			// A plant that the contract's own checks of a case refuse is a fault of the suite,
			// which names the case, and is as much seen.
			faulted := false
			for _, f := range res.faults {
				faulted = faulted || strings.Contains(f, p.id+"\"") || strings.Contains(f, p.id+":") ||
					strings.Contains(f, p.id+" ")
			}
			if !found && !faulted {
				t.Errorf("the reader passed %s with %q for %q (faults %v)", p.id, p.replacement, p.old, res.faults)
			}
			if found && len(res.failures) != 1 {
				t.Errorf("%d cases fail, want the one: %v", len(res.failures), res.failures)
			}
		})
	}
}

// A case of a format that the port does not know, a case that states nothing, and a suite of a
// file less are failures, and the reader reads them.
func TestAFaultOfTheSuiteIsAFailure(t *testing.T) {
	res := plantedHub(t, func(dir string) {
		if err := os.Remove(filepath.Join(dir, "ipv4.json")); err != nil {
			t.Fatal(err)
		}
	})
	if res.cases >= wantCasesTotal || len(countsFault(res, readmeFamilies(readmeOf(t)))) == 0 {
		t.Error("a suite less a file passed")
	}
	res = plantedHub(t, func(dir string) { inCase(t, dir, "ipv4.rfc.1", `"format": "ipv4"`, `"format": "ipv5"`) })
	if len(res.faults) == 0 {
		t.Error("a case of an unknown format passed")
	}
	res = plantedHub(t, func(dir string) {
		inCase(t, dir, "ipv4.rfc.1", `"accepted": "c0000210", "written": "192.0.2.16"`, `"accepted": null`)
	})
	if len(res.faults) == 0 && len(res.failures) == 0 {
		t.Error("a case of a null passed")
	}
}

func readmeOf(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(hubDirectory(t, hubName, hubVariable), "conformance", "cases", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}
