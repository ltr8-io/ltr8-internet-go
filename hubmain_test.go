package internet_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// The capabilities that the port declares it lacks, which the hub's docs/differences.md states: a
// Go string is bytes and holds no lone surrogate, so the cases that state one are skipped, and the
// five of an expansion that refuses one with them.
var declared = []string{"lone_surrogates", "NOT_UNICODE"}

// marks says which capabilities of the suite a case marks, by its content as the contract says.
func marks(c suiteCase) (names []string) {
	if c.ofOctets {
		names = append(names, "octets")
	}
	if c.loneSurrogate {
		names = append(names, "lone_surrogates")
	}
	if c.value != nil && c.reason != "" {
		names = append(names, c.reason)
	}
	if otherFamily(c) {
		names = append(names, "other_family_network")
	}
	return names
}

// otherFamily is the hub's own capability: a case whose within or excluding names a network of the
// other family than its format's.
func otherFamily(c suiteCase) bool {
	var v6 bool
	switch c.format {
	case "ipv4", "cidr4-network":
	case "ipv6", "cidr6-network":
		v6 = true
	default:
		return false
	}
	for _, key := range []string{"within", "excluding"} {
		var list []string
		if raw, ok := c.options[key]; ok && json.Unmarshal(raw, &list) == nil {
			for _, n := range list {
				if strings.Contains(n, ":") != v6 {
					return true
				}
			}
		}
	}
	return false
}

// The cases of the suite at the commit that scripts/fetch-references.sh pins, as the hub's README
// counts them. A moved pin changes them, and shows here what it brings.
var wantMarked = map[string]int{"lone_surrogates": 116, "octets": 1541, "NOT_UNICODE": 5, "TOO_LONG": 8,
	"PREFIX_OF_COMPOSITE": 20, "other_family_network": 14}

const (
	wantCasesTotal = 8662
	// wantSkipped is the cases that the declarations mark, a case that two of them mark counted
	// once.
	wantSkipped = 116
	// wantOctets is the cases of the capability this port has, which the one read of a string
	// serves. They are run, and their number is asserted.
	wantOctets = 1541
)

type result struct {
	files, cases, run, passed, octets, skipped int
	marked                                     map[string]int
	perFamily, perFormat                       map[string]int
	failures, faults                           []string
}

// listedLimits are the refusals that the hub's README lists under "The limits": a reader maps them
// onto the port's limit kind.
var listedLimits = map[string]bool{}

// readLimits reads the first table of the README's section "The limits".
func readLimits(readme string) map[string]bool {
	limits := map[string]bool{}
	_, section, ok := strings.Cut(readme, "\n## The limits\n")
	if !ok {
		return limits
	}
	if i := strings.Index(section, "\n## "); i >= 0 {
		section = section[:i]
	}
	for _, line := range strings.Split(section, "\n") {
		if strings.HasPrefix(line, "| `max_length`") {
			break
		}
		if m := regexp.MustCompile("^\\| `([A-Z_]+)` \\|").FindStringSubmatch(line); m != nil {
			limits[m[1]] = true
		}
	}
	return limits
}

func judgeHub(hub string) (*result, error) {
	if readme, err := os.ReadFile(filepath.Join(hub, "conformance", "cases", "README.md")); err == nil {
		listedLimits = readLimits(string(readme))
	}
	cases, err := readSuite(hub, formats)
	res := &result{cases: len(cases), perFamily: map[string]int{}, perFormat: map[string]int{}, marked: map[string]int{}}
	if err != nil {
		res.faults = strings.Split(err.Error(), "\n")
	}
	entries, dirErr := os.ReadDir(filepath.Join(hub, "conformance", "cases"))
	if dirErr != nil {
		return nil, dirErr
	}
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".json") {
			res.files++
		}
	}
	for _, c := range cases {
		family, _, _ := strings.Cut(c.id, ".")
		res.perFamily[family]++
		res.perFormat[c.format]++
		skip := false
		for _, name := range marks(c) {
			res.marked[name]++
			skip = skip || slices.Contains(declared, name)
		}
		if c.ofOctets {
			res.octets++
		}
		if skip {
			res.skipped++
			continue
		}
		res.run++
		if err := ask(c); err != nil {
			res.failures = append(res.failures, fmt.Sprintf("%s: %v", c.id, err))
			continue
		}
		res.passed++
	}
	return res, nil
}

func TestHub(t *testing.T) {
	hub := hubDirectory(t, hubName, hubVariable)
	res, err := judgeHub(hub)
	if err != nil {
		t.Fatal(err)
	}
	for _, fault := range res.faults {
		t.Errorf("the suite is at fault: %s", fault)
	}
	for _, failure := range res.failures {
		t.Error(failure)
	}
	readme, err := os.ReadFile(filepath.Join(hub, "conformance", "cases", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	families := readmeFamilies(string(readme))
	for _, problem := range countsFault(res, families) {
		t.Error(problem)
	}
	if !maps.Equal(listedLimits, map[string]bool{"TOO_LONG": true}) {
		t.Errorf("the hub lists the limits %v, want TOO_LONG alone", slices.Sorted(maps.Keys(listedLimits)))
	}
	t.Logf("%d files, %d cases: %d ran, %d passed, %d skipped (%d of octets run)", res.files, res.cases, res.run,
		res.passed, res.skipped, res.octets)
	keys := slices.Sorted(maps.Keys(res.marked))
	for _, k := range keys {
		t.Logf("capability %s marks %d", k, res.marked[k])
	}
}

// readmeFamilies is the hub's count of each family, as its README's table states.
func readmeFamilies(readme string) map[string]int {
	families := map[string]int{}
	for _, m := range regexp.MustCompile("(?m)^\\| \\[`([^`]+)`\\]\\([^)]+\\) \\| ([0-9,]+) \\|").
		FindAllStringSubmatch(readme, -1) {
		families[m[1]], _ = strconv.Atoi(strings.ReplaceAll(m[2], ",", ""))
	}
	return families
}

// countsFault says where the suite is not the one these counts are of: a moved pin, or a suite of
// which a file is gone. The counts of each family are the README's own.
func countsFault(res *result, families map[string]int) (problems []string) {
	if !maps.Equal(res.perFamily, families) {
		problems = append(problems, fmt.Sprintf("the cases by family:\n got %v\nwant %v", res.perFamily, families))
	}
	if !maps.Equal(res.marked, wantMarked) {
		problems = append(problems, fmt.Sprintf("the cases a capability marks:\n got %v\nwant %v", res.marked, wantMarked))
	}
	for _, name := range declared {
		if res.marked[name] == 0 {
			problems = append(problems, "the declaration of "+name+" marks no case")
		}
	}
	if res.files != len(families) {
		problems = append(problems, fmt.Sprintf("%d files, want %d", res.files, len(families)))
	}
	if res.cases != wantCasesTotal {
		problems = append(problems, fmt.Sprintf("%d cases, want %d", res.cases, wantCasesTotal))
	}
	if res.skipped != wantSkipped {
		problems = append(problems, fmt.Sprintf("%d cases skipped, want %d", res.skipped, wantSkipped))
	}
	if res.run != wantCasesTotal-wantSkipped {
		problems = append(problems, fmt.Sprintf("%d cases ran, want %d", res.run, wantCasesTotal-wantSkipped))
	}
	if res.run != res.passed+len(res.failures) {
		problems = append(problems, fmt.Sprintf("%d ran, %d passed and %d failed", res.run, res.passed, len(res.failures)))
	}
	if res.octets != wantOctets {
		problems = append(problems, fmt.Sprintf("%d cases of octets, want %d", res.octets, wantOctets))
	}
	return problems
}

// The suite is the commit that the script pins, unless a directory is named to try a change to the
// suite before it is pinned.
func TestTheSuiteIsAtItsPin(t *testing.T) {
	if os.Getenv(hubVariable) != "" {
		t.Log("another checkout of the hub is named, which the pin does not hold")
		return
	}
	script, err := os.ReadFile(filepath.Join("scripts", "fetch-references.sh"))
	if err != nil {
		t.Fatal(err)
	}
	pin := regexp.MustCompile(`(?m)^HUB_PIN="([0-9a-f]{40})"$`).FindSubmatch(script)
	if pin == nil {
		t.Fatal("the script pins no commit by its full SHA")
	}
	dir := hubDirectory(t, hubName, hubVariable)
	head, err := exec.Command("git", "-C", dir, "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatalf("the suite is no checkout of the hub: %v", err)
	}
	if got := strings.TrimSpace(string(head)); got != string(pin[1]) {
		t.Errorf("the suite is at %s, and the script pins %s", got, pin[1])
	}
}

// A suite that is not there is a failure and not a pass, and a failure and not a skip.
func TestAMissingSuiteFails(t *testing.T) {
	empty := t.TempDir()
	if err := os.MkdirAll(filepath.Join(empty, "conformance", "cases"), 0o755); err != nil {
		t.Fatal(err)
	}
	if res, err := judgeHub(empty); err == nil && len(res.faults) == 0 {
		t.Error("a suite with no README passed")
	}
	readme := "The cases are written to version 2 of the case format.\n"
	if err := os.WriteFile(filepath.Join(empty, "conformance", "cases", "README.md"), []byte(readme), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := judgeHub(empty)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.faults) == 0 {
		t.Error("a suite of no file passed")
	}
	if _, err := findHub(hubName, "LTR8_NO_SUCH_VARIABLE_FOR_A_TEST"); err != nil {
		// Where the references are fetched they are found; where they are not, the error is the
		// failure.
		t.Log("the check answers an error where the suite is not fetched:", err)
	}
	dir := t.TempDir()
	t.Chdir(dir)
	if _, err := findHub(hubName, "LTR8_NO_SUCH_VARIABLE_FOR_A_TEST"); err == nil {
		t.Error("a suite that is not fetched was found")
	}
	var fake recorder
	hubDirectory(&fake, hubName, "LTR8_NO_SUCH_VARIABLE_FOR_A_TEST")
	if !fake.fatal || fake.skipped {
		t.Errorf("hubDirectory fatal=%v skipped=%v for a suite that is not fetched, want a failure and no skip",
			fake.fatal, fake.skipped)
	}
}

// A recorder is a failer that notes what is asked of it.
type recorder struct{ fatal, skipped bool }

func (r *recorder) Helper()      {}
func (r *recorder) Fatal(...any) { r.fatal = true }
func (r *recorder) Skip(...any)  { r.skipped = true }

var _ = sort.Strings
