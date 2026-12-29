package hubsuite_test

// One of the shared files of the reader (reader_test.go names them). It runs a suite and
// reports its line.

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// A Line is the suite's line: what the run read and judged, and what it found.
type Line struct {
	commit                    string
	files, cases, run, passed int
	failed                    map[string][]string
	differences               int
	skipped                   map[string]int
	faults                    []string
	asked                     map[string]int
	notes                     []string
	// Each string of a value set aside as no caller's text, with the cases that hold it.
	aside map[string][]string
}

func (l *Line) ok() bool { return len(l.failed) == 0 && len(l.faults) == 0 }

func (l *Line) text() string {
	var skipped []string
	for _, n := range sortedKeys(l.skipped) {
		skipped = append(skipped, fmt.Sprintf("%s %d", n, l.skipped[n]))
	}
	if skipped == nil {
		skipped = []string{"none"}
	}
	lines := []string{fmt.Sprintf("the suite of %s: %d files, %d cases, %d run, %d passed, %d failed, %d listed as differences; skipped: %s; %d faults",
		l.commit, l.files, l.cases, l.run, l.passed, len(l.failed), l.differences, strings.Join(skipped, ", "), len(l.faults))}
	for _, f := range l.faults {
		lines = append(lines, "fault: "+f)
	}
	for _, name := range sortedKeys(l.failed) {
		differs := l.failed[name]
		for i, d := range differs {
			if i == 8 {
				lines = append(lines, fmt.Sprintf("failed: %s: and %d more", name, len(differs)-8))
				break
			}
			lines = append(lines, "failed: "+name+": "+d)
		}
	}
	for _, n := range l.notes {
		lines = append(lines, "note: "+n)
	}
	return strings.Join(lines, "\n")
}

// skippedBy is the declarations that skip a case: each capability it marks that the adapter
// declares the port lacks, but those of an answer, which the case is still run for.
func (h *Hub) skippedBy(c *Case) []string {
	var out []string
	for m := range h.marks(c) {
		if _, ok := h.adapter.Declared[m]; ok && !slices.Contains(answerCapabilities, m) {
			out = append(out, m)
		}
	}
	slices.Sort(out)
	return out
}

// run judges every case of the hub that no declaration skips, and reports; figures holds the run
// to the adapter's counts. A run of some of the cases alone (whole false) holds nothing that only
// every case could clear: the figures, the names of the package asked, the differences listed and
// the questions of the README's own sections.
func (h *Hub) run(figures, whole bool, only func(*Case) bool) *Line {
	a := h.adapter
	l := &Line{commit: a.Pin, failed: map[string][]string{}, skipped: map[string]int{},
		asked: map[string]int{}, aside: map[string][]string{}}
	l.faults = append(l.faults, h.faults...)
	l.files = len(h.families)
	h.tally = newTally()
	for _, f := range h.families {
		for _, fault := range f.faults {
			l.faults = append(l.faults, f.name+": "+fault)
		}
		for _, c := range f.cases {
			if only != nil && !only(c) {
				continue
			}
			l.cases++
			if skip := h.skippedBy(c); len(skip) > 0 {
				for _, s := range skip {
					l.skipped[s]++
				}
				continue
			}
			l.run++
			differs := h.judged(c)
			for _, name := range sortedKeys(h.tally.cased) {
				if each, ok := strings.CutPrefix(name, "set aside: "); ok {
					l.aside[each] = append(l.aside[each], c.ID)
				}
			}
			if _, ok := a.Differences[c.ID]; ok {
				l.differences++
			}
			if len(differs) > 0 {
				l.failed[c.ID] = differs
			} else {
				l.passed++
			}
		}
	}
	for k, v := range h.tally.run {
		if !strings.HasPrefix(k, "set aside: ") {
			l.asked[k] = v
		}
	}
	clean := h.readme != nil
	for _, f := range h.families {
		clean = clean && len(f.faults) == 0
	}
	if whole && clean {
		ids := map[string]bool{}
		for _, c := range h.cases() {
			ids[c.ID] = true
		}
		for _, name := range sortedKeys(a.Differences) {
			if !ids[name] {
				l.faults = append(l.faults, fmt.Sprintf("the adapter lists %s as a difference, and the suite has no such case", name))
			}
		}
		if figures {
			l.faults = append(l.faults, figureFaults(a.Counts, l)...)
			l.faults = append(l.faults, sectionFaults(a, l)...)
		}
		l.faults = append(l.faults, h.exportFaults(l)...)
	}
	l.notes = append(l.notes, h.notes(l)...)
	return l
}

// sectionFaults is where the questions the adapter states of a section of the README were asked
// other times than it states.
func sectionFaults(a *Adapter, l *Line) []string {
	var faults []string
	for _, heading := range sortedKeys(a.Sections) {
		for _, name := range sortedKeys(a.Sections[heading].Asks) {
			if times := a.Sections[heading].Asks[name]; l.asked[name] != times {
				faults = append(faults, fmt.Sprintf("the run asked %s, of the section %s, %d times, and the adapter states %d", name, heading, l.asked[name], times))
			}
		}
	}
	return faults
}

// figureFaults is where a run's figures are not the adapter's: the cases run, those each
// declaration skips, and each entry point asked, exactly.
func figureFaults(counts Counts, l *Line) []string {
	var faults []string
	if l.run != counts.Run {
		faults = append(faults, fmt.Sprintf("the run judged %d cases, and the adapter states %d", l.run, counts.Run))
	}
	for _, name := range sortedKeys(union(l.skipped, counts.Skipped)) {
		if l.skipped[name] != counts.Skipped[name] {
			faults = append(faults, fmt.Sprintf("the run skipped %d cases of %s, and the adapter states %d", l.skipped[name], name, counts.Skipped[name]))
		}
	}
	for _, name := range sortedKeys(union(l.asked, counts.Asked)) {
		if l.asked[name] != counts.Asked[name] {
			faults = append(faults, fmt.Sprintf("the run asked %s %d times, and the adapter states %d", name, l.asked[name], counts.Asked[name]))
		}
	}
	return faults
}

func union(a, b map[string]int) map[string]int {
	out := map[string]int{}
	for k := range a {
		out[k] = 0
	}
	for k := range b {
		out[k] = 0
	}
	return out
}

// askedName is the name of the package a name of the tally asks: a function noted by the Asker,
// a method of a format with its form, or a function asked with its form.
func askedName(tallied string) string {
	name, _, _ := strings.Cut(tallied, "(")
	name, _, _ = strings.Cut(name, " ")
	return name
}

// exportFaults holds the package's exported functions and variables to the run both ways: each
// asked, as a factory, a standard format, a read, or a function the Asker noted, or set aside
// with why; each set aside an export the run does not ask; and each entry point the adapter
// states asked by some case.
func (h *Hub) exportFaults(l *Line) []string {
	a := h.adapter
	names, err := exportedNames(a.Source)
	if err != nil {
		return []string{"the library's source: " + err.Error()}
	}
	asked := map[string]bool{}
	for _, fa := range a.Formats {
		asked[factoryName(fa)] = true
		if fa.StandardName != "" {
			asked[fa.StandardName] = true
		}
	}
	for n, times := range l.asked {
		if times > 0 {
			asked[askedName(n)] = true
			if t, _, ok := strings.Cut(askedName(n), "."); ok && names[t] {
				asked[t] = true
			}
		}
	}
	var faults []string
	for _, n := range sortedKeys(names) {
		if _, set := a.SetAside[n]; !asked[n] && !set {
			faults = append(faults, fmt.Sprintf("the export %s is neither asked nor set aside", n))
		}
	}
	for _, n := range sortedKeys(a.SetAside) {
		switch {
		case !names[n]:
			faults = append(faults, fmt.Sprintf("the adapter sets aside %s, which the package does not export", n))
		case asked[n]:
			faults = append(faults, fmt.Sprintf("the adapter sets aside %s, which the run asks", n))
		case a.SetAside[n] == "":
			faults = append(faults, fmt.Sprintf("the adapter sets aside %s, and not why", n))
		}
	}
	for _, name := range sortedKeys(a.Formats) {
		fa := a.Formats[name]
		var entries []string
		for _, r := range fa.Reads {
			entries = append(entries, r.Name)
		}
		for _, w := range fa.Writes {
			entries = append(entries, w.Name, w.Check)
		}
		if fa.WriteText != nil {
			entries = append(entries, fa.WriteText.Name, fa.WriteText.Check)
		}
		for _, e := range entries {
			if e != "" && !asked[e] && !slices.ContainsFunc(sortedKeys(l.asked), func(n string) bool { return strings.HasPrefix(n, e) }) {
				faults = append(faults, fmt.Sprintf("the adapter's entry %s of %s is asked by no case", e, name))
			}
		}
	}
	return faults
}

// notes is what the adapter leaves unset or unasked, each a line a reader of the run can check.
// First, under a heading of their own, what no reader can hold, for the port's assessor to read
// against the hub's README and its capability declarations: the sections the adapter says ask a
// port nothing, the values each write's Args declined, and each container a refusal held that the
// walk read in part.
func (h *Hub) notes(l *Line) []string {
	var out, claimed []string
	a := h.adapter
	for _, heading := range sortedKeys(a.Sections) {
		if a.Sections[heading].Asks == nil {
			claimed = append(claimed, fmt.Sprintf("NOT HELD: the section %s: %s", heading, a.Sections[heading].Why))
		}
	}
	for _, name := range sortedKeys(h.tally.declined) {
		claimed = append(claimed, fmt.Sprintf("NOT HELD: %s: %d values declined by the adapter", name, h.tally.declined[name]))
	}
	for _, where := range sortedKeys(h.tally.deep) {
		claimed = append(claimed, fmt.Sprintf("NOT HELD: what %s holds lies deeper than %d steps, and was not read, %d times", where, walkDepth, h.tally.deep[where]))
	}
	for _, where := range sortedKeys(h.tally.cut) {
		claimed = append(claimed, fmt.Sprintf("NOT HELD: %s held more than %d items, and was read to them, %d times", where, walkBound, h.tally.cut[where]))
	}
	if len(claimed) > 0 {
		out = append(out, fmt.Sprintf("NOT HELD: %d claims of the adapter and objects the run read in part; no reader can hold them, and an assessor reads each against the hub's README and its capability declarations:", len(claimed)))
		out = append(out, claimed...)
	}
	for _, name := range sortedKeys(a.Declared) {
		out = append(out, fmt.Sprintf("declared %s: %s", name, a.Declared[name]))
	}
	for _, name := range sortedKeys(a.Formats) {
		fa := a.Formats[name]
		for _, m := range sortedKeys(fa.Unasked) {
			out = append(out, fmt.Sprintf("%s: %s is not asked: %s", name, m, fa.Unasked[m]))
		}
		if fa.Refusals[0] == nil {
			out = append(out, name+": takes no caller's refusal")
		}
		if fa.WriteText == nil {
			out = append(out, name+": has no write of a text")
		}
		if fa.Aside != nil {
			out = append(out, fmt.Sprintf("%s: the strings of a value it sets aside are %s", name, fa.Aside.What))
		}
	}
	for _, n := range sortedKeys(a.SetAside) {
		out = append(out, fmt.Sprintf("the export %s is set aside: %s", n, a.SetAside[n]))
	}
	for _, key := range sortedKeys(a.Untabled) {
		out = append(out, fmt.Sprintf("the %s is stated in prose, under %s", key, a.Untabled[key]))
	}
	for _, name := range sortedKeys(a.Uncased) {
		for _, each := range sortedKeys(a.Uncased[name]) {
			out = append(out, fmt.Sprintf("%s: no case states %s: %s", name, each, a.Uncased[name][each]))
		}
	}
	if h.readme != nil {
		for _, reason := range sortedKeys(h.readme.noCase) {
			out = append(out, fmt.Sprintf("the writer's reason %s has no case: %s", reason, h.readme.noCase[reason]))
		}
	}
	for _, each := range sortedKeys(l.aside) {
		out = append(out, fmt.Sprintf("set aside as no caller's text: %s, of %s", strconv.QuoteToASCII(each), strings.Join(l.aside[each], ", ")))
	}
	for _, heading := range sortedKeys(a.Sections) {
		if asks := a.Sections[heading].Asks; asks != nil {
			var parts []string
			for _, n := range sortedKeys(asks) {
				parts = append(parts, fmt.Sprintf("%s %d times", n, asks[n]))
			}
			out = append(out, fmt.Sprintf("the section %s is asked through %s", heading, strings.Join(parts, ", ")))
		}
	}
	for _, name := range sortedKeys(l.asked) {
		if strings.HasPrefix(name, "held by no write") {
			out = append(out, fmt.Sprintf("%d values %s", l.asked[name], name))
		}
	}
	return out
}
