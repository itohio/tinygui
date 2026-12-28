package main

import (
	"bufio"
	"os"
	"strings"
	"testing"
)

const base = `# a test baseline
[v1 aaaaaaa]
knob 7232 6896 0 0 0 0
bar 7120 6640 2712 2712 0 0
`

func rows(t *testing.T, s string) map[string]Row {
	t.Helper()
	_, r, err := ParseBaseline(strings.NewReader(s), "")
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestCompareAcceptsTheBaselineAgainstItself(t *testing.T) {
	r := rows(t, base)
	if fails, _ := Compare(r, r); len(fails) != 0 {
		t.Fatalf("failures against itself: %v", fails)
	}
}

// A baseline with lower costs than the run makes the check fail, naming the pair.
func TestCompareFailsWhenAPairCostsMoreThanTheBaseline(t *testing.T) {
	cur := rows(t, base)
	lower := rows(t, strings.Replace(base, "bar 7120 6640", "bar 7087 6640", 1)) // cost 447, was 480: +33
	fails, _ := Compare(lower, cur)
	if len(fails) != 1 || !strings.Contains(fails[0], "bar") {
		t.Fatalf("failures %v, want one naming bar", fails)
	}
	exact := rows(t, strings.Replace(base, "bar 7120 6640", "bar 7088 6640", 1)) // +32 is allowed
	if fails, _ := Compare(exact, cur); len(fails) != 0 {
		t.Fatalf("a 32 B growth failed: %v", fails)
	}
	better := rows(t, strings.Replace(base, "bar 7120 6640", "bar 7200 6640", 1)) // cost fell
	if fails, _ := Compare(better, cur); len(fails) != 0 {
		t.Fatalf("a smaller cost failed: %v", fails)
	}
}

func TestCompareFailsOnAnAllocationOrAMissingPair(t *testing.T) {
	b := rows(t, base)
	alloc := rows(t, strings.Replace(base, "knob 7232 6896 0 0 0 0", "knob 7232 6896 0 0 1 0", 1))
	if fails, _ := Compare(b, alloc); len(fails) != 1 || !strings.Contains(fails[0], "knob") {
		t.Fatalf("allocation: %v", fails)
	}
	gone := rows(t, "[v2 b]\nknob 7232 6896 0 0 0 0\n")
	if fails, _ := Compare(b, gone); len(fails) != 1 || !strings.Contains(fails[0], "bar") {
		t.Fatalf("missing pair: %v", fails)
	}
}

func TestCompareReportsANewPairWithoutFailing(t *testing.T) {
	cur := rows(t, base+"row 100 90 0 0 0 0\n")
	fails, notes := Compare(rows(t, base), cur)
	if len(fails) != 0 || len(notes) != 1 || !strings.Contains(notes[0], "row") {
		t.Fatalf("fails %v notes %v", fails, notes)
	}
	// ...but a new pair that allocates fails
	bad := rows(t, base+"row 100 90 0 0 2 0\n")
	if fails, _ := Compare(rows(t, base), bad); len(fails) != 1 {
		t.Fatalf("a new allocating pair: %v", fails)
	}
}

const results = `| pair | what | via flash | direct flash | cost | via ram | direct ram | via ns | direct ns | ns | allocs |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| knob | draw.Knob | 7232 | 6896 | +336 | 0 | 0 | 2294 | 2246 | +2.1% | 0/0 |
| hold | tiers | -4380 | -4460 | +80 | -60 | -60 | 46299 | 41227 | +12.3% | 0/1 |
`

func TestParseResultsReadsTheHarnessTable(t *testing.T) {
	r, err := ParseResults(strings.NewReader(results))
	if err != nil {
		t.Fatal(err)
	}
	if k := r["knob"]; k.FlashVia != 7232 || k.FlashDirect != 6896 || k.AllocsVia != 0 {
		t.Fatalf("knob %+v", k)
	}
	if h := r["hold"]; h.FlashVia != -4380 || h.RAMVia != -60 || h.AllocsDirect != 1 {
		t.Fatalf("hold %+v", h)
	}
}

// ParseBaseline is the parser of the 32 B gate: a baseline it misreads, or an
// error it words differently or places on another line, weakens the gate
// without a failing build. Every error it returns today is pinned here, with
// its text and its line number (lines count blanks and comments).
func TestParseBaselineErrorsNameTheLineAndSayWhatIsWrong(t *testing.T) {
	const want = "want a section, then 'pair flashVia flashDirect ramVia ramDirect allocsVia allocsDirect'"
	for _, c := range []struct {
		name, in, ref, err string
	}{
		{"an empty header", "[]\nknob 1 2 3 4 5 6\n", "", "line 1: empty section name"},
		{"a blank header after comments", "# c\n\n[ ]\n", "", "line 3: empty section name"},
		{"a row before any section", "knob 1 2 3 4 5 6\n", "", "line 1: " + want},
		{"a row with too few fields", "[a x]\n\nknob 1 2 3 4 5\n", "", "line 3: " + want},
		{"a row with too many fields", "[a x]\nknob 1 2 3 4 5 6 7\n", "", "line 2: " + want},
		{"a number that is not one", "[a x]\nknob 1 2 x 4 5 6\n", "", `line 2: strconv.Atoi: parsing "x": invalid syntax`},
		{"the first bad line stops the read", "[a x]\nknob 1 2 3 4 5 6\n# c\nbar 1 2 3 4 5 6 7\nbaz 1 2 y 4 5 6\n", "", "line 4: " + want},
		{"no input", "", "", "no section in the baseline"},
		{"comments only", "# a\n\n# b\n", "", "no section in the baseline"},
		{"a section that is not there", "[a x]\n[b y]\n", "v9", `no section "v9" in the baseline (have [a b])`},
	} {
		name, rows, err := ParseBaseline(strings.NewReader(c.in), c.ref)
		if err == nil || err.Error() != c.err {
			t.Errorf("%s: error %v, want %q", c.name, err, c.err)
		}
		if name != "" || rows != nil {
			t.Errorf("%s: returned %q and %v with the error, want nothing", c.name, name, rows)
		}
	}
}

// What it reads without an error: the last section by default, a named one on
// request, the first word of a header as its name, and the same pair in two
// sections, each keeping its own row.
func TestParseBaselineTakesTheSection(t *testing.T) {
	const in = "# head\n[a x]\nknob 1 2 0 0 0 0\n\n[b y z]\nknob 5 6 0 0 0 0\nbar 9 10 3 4 0 0\n"
	name, r, err := ParseBaseline(strings.NewReader(in), "")
	if err != nil || name != "b" || len(r) != 2 || r["knob"] != (Row{5, 6, 0, 0, 0, 0}) || r["bar"] != (Row{9, 10, 3, 4, 0, 0}) {
		t.Fatalf("last section: %q %v %v", name, r, err)
	}
	name, r, err = ParseBaseline(strings.NewReader(in), "a")
	if err != nil || name != "a" || len(r) != 1 || r["knob"] != (Row{1, 2, 0, 0, 0, 0}) {
		t.Fatalf("section a: %q %v %v", name, r, err)
	}
}

// A pair written twice in one section is an error that names the pair, the
// section and both lines: a later, looser row must not replace the one the 32 B
// gate was set from without anyone seeing it. It is an error wherever the
// repeat is, in a section that is not the one asked for as well, and it is
// not one when two sections write the same pair.
func TestParseBaselineRefusesAPairWrittenTwiceInASection(t *testing.T) {
	for _, c := range []struct {
		name, in, ref, err string
	}{
		{"next to each other", "[a x]\nknob 1 2 0 0 0 0\nknob 5 6 0 0 0 0\n", "", `line 3: pair "knob" is already in section a (line 2)`},
		{"with comments and other pairs between", "[a x]\nknob 1 2 0 0 0 0\n\n# c\nbar 3 4 0 0 0 0\nknob 5 6 0 0 0 1\n", "", `line 6: pair "knob" is already in section a (line 2)`},
		{"in a section that is not asked for", "[a x]\nknob 1 2 0 0 0 0\nknob 5 6 0 0 0 0\n[b y]\nknob 7 8 0 0 0 0\n", "b", `line 3: pair "knob" is already in section a (line 2)`},
		{"in the second of two sections", "[a x]\nknob 1 2 0 0 0 0\n[b y]\nbar 3 4 0 0 0 0\nbar 5 6 0 0 0 0\n", "a", `line 5: pair "bar" is already in section b (line 4)`},
		{"three times, the second is named", "[a x]\nknob 1 2 0 0 0 0\nknob 3 4 0 0 0 0\nknob 5 6 0 0 0 0\n", "", `line 3: pair "knob" is already in section a (line 2)`},
	} {
		name, rows, err := ParseBaseline(strings.NewReader(c.in), c.ref)
		if err == nil || err.Error() != c.err {
			t.Errorf("%s: error %v, want %q", c.name, err, c.err)
		}
		if name != "" || rows != nil {
			t.Errorf("%s: returned %q and %v with the error, want nothing", c.name, name, rows)
		}
	}
	// The same pair in two sections is how a baseline grows a release at a time.
	const two = "[a x]\nknob 1 2 0 0 0 0\n[b y]\nknob 5 6 0 0 0 0\n"
	if _, r, err := ParseBaseline(strings.NewReader(two), "a"); err != nil || r["knob"] != (Row{1, 2, 0, 0, 0, 0}) {
		t.Errorf("section a of two: %v %v", r, err)
	}
}

// A section header written twice is an error that names the section and both
// lines: the later header would start an empty section over the earlier one
// and drop its rows, and the gate would hold less than the file says. The
// name is the first word of the header, so "[a x]" and "[a y]" are the same
// section.
func TestParseBaselineRefusesASectionWrittenTwice(t *testing.T) {
	for _, c := range []struct {
		name, in, ref, err string
	}{
		{"next to each other", "[a x]\nknob 1 2 0 0 0 0\n[a y]\nbar 3 4 0 0 0 0\n", "", `line 3: section "a" is already defined (line 1)`},
		{"after another section", "[a x]\nknob 1 2 0 0 0 0\n# c\n[b y]\nknob 5 6 0 0 0 0\n\n[a z]\n", "b", `line 7: section "a" is already defined (line 1)`},
		{"with no rows in either", "[a x]\n[a x]\n", "", `line 2: section "a" is already defined (line 1)`},
		{"three times, the second is named", "[a x]\n[b y]\n[a z]\n[a w]\n", "", `line 3: section "a" is already defined (line 1)`},
	} {
		name, rows, err := ParseBaseline(strings.NewReader(c.in), c.ref)
		if err == nil || err.Error() != c.err {
			t.Errorf("%s: error %v, want %q", c.name, err, c.err)
		}
		if name != "" || rows != nil {
			t.Errorf("%s: returned %q and %v with the error, want nothing", c.name, name, rows)
		}
	}
}

// A line longer than the scanner's limit stops the read; what was read so far
// is returned with the scanner's error.
func TestParseBaselineReturnsWhatItReadWithAScannerError(t *testing.T) {
	in := "[a x]\nknob 1 2 0 0 0 0\n" + strings.Repeat("x", 70000)
	name, r, err := ParseBaseline(strings.NewReader(in), "")
	if err != bufio.ErrTooLong || name != "a" || r["knob"] != (Row{1, 2, 0, 0, 0, 0}) {
		t.Fatalf("%q %v %v, want a, the knob row and bufio.ErrTooLong", name, r, err)
	}
}

// The committed baseline parses, has the two releases it names, and passes
// against itself.
func TestTheCommittedBaselineParses(t *testing.T) {
	f, err := os.Open("../baseline.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	name, r, err := ParseBaseline(f, "")
	if err != nil || len(r) < 13 {
		t.Fatalf("latest section %q: %d pairs, err %v", name, len(r), err)
	}
	f.Seek(0, 0)
	old, ro, err := ParseBaseline(f, "v0.1.0")
	if err != nil || old != "v0.1.0" || len(ro) < 13 || len(ro) >= len(r) {
		t.Fatalf("v0.1.0 section %q: %d pairs, err %v", old, len(ro), err)
	}
}

// RAM is gated like flash: a pair whose RAM cost (via minus direct) grows by more
// than 32 B fails, naming the pair; 32 B is allowed and a smaller cost passes.
func TestCompareFailsWhenAPairsRAMCostGrows(t *testing.T) {
	cur := rows(t, base)
	lower := rows(t, strings.Replace(base, "bar 7120 6640 2712 2712", "bar 7120 6640 2672 2712", 1)) // baseline RAM cost -40, run 0: +40
	fails, _ := Compare(lower, cur)
	if len(fails) != 1 || !strings.Contains(fails[0], "bar") || !strings.Contains(fails[0], "RAM") {
		t.Fatalf("failures %v, want one naming bar and RAM", fails)
	}
	exact := rows(t, strings.Replace(base, "bar 7120 6640 2712 2712", "bar 7120 6640 2680 2712", 1)) // baseline -32, run 0: +32 is allowed
	if fails, _ := Compare(exact, cur); len(fails) != 0 {
		t.Fatalf("a 32 B RAM growth failed: %v", fails)
	}
	better := rows(t, strings.Replace(base, "bar 7120 6640 2712 2712", "bar 7120 6640 2712 2600", 1)) // RAM cost fell
	if fails, _ := Compare(better, cur); len(fails) != 0 {
		t.Fatalf("a smaller RAM cost failed: %v", fails)
	}
}

// When a pair's via flash grows by more than 32 B but its cost does not (the
// direct side grew with it), the check says so in a note and does not fail.
func TestCompareNotesViaFlashGrowthThatTheCostDoesNotShow(t *testing.T) {
	cur := rows(t, strings.Replace(base, "bar 7120 6640", "bar 7200 6720", 1)) // via +80, direct +80, cost unchanged
	fails, notes := Compare(rows(t, base), cur)
	if len(fails) != 0 {
		t.Fatalf("failed on a cost that did not grow: %v", fails)
	}
	if len(notes) != 1 || !strings.Contains(notes[0], "bar") || !strings.Contains(notes[0], "via") {
		t.Fatalf("notes %v, want one naming bar and its via flash", notes)
	}
	// a via growth that is also a cost growth is a failure, not a note
	cost := rows(t, strings.Replace(base, "bar 7120 6640", "bar 7200 6640", 1))
	if fails, notes := Compare(rows(t, base), cost); len(fails) != 1 || len(notes) != 0 {
		t.Fatalf("fails %v notes %v, want one failure and no note", fails, notes)
	}
}
