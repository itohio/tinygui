package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/itohio/tinygui/internal/overhead/pairs"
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
	if err != nil || name != "b" || len(r) != 2 || r["knob"] != (Row{5, 6, 0, 0, 0, 0, false}) || r["bar"] != (Row{9, 10, 3, 4, 0, 0, false}) {
		t.Fatalf("last section: %q %v %v", name, r, err)
	}
	name, r, err = ParseBaseline(strings.NewReader(in), "a")
	if err != nil || name != "a" || len(r) != 1 || r["knob"] != (Row{1, 2, 0, 0, 0, 0, false}) {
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
	if _, r, err := ParseBaseline(strings.NewReader(two), "a"); err != nil || r["knob"] != (Row{1, 2, 0, 0, 0, 0, false}) {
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
	if err != bufio.ErrTooLong || name != "a" || r["knob"] != (Row{1, 2, 0, 0, 0, 0, false}) {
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

// A pair the baseline has no line for is held to no RAM figure: its RAM cost has
// nothing to grow from, so a new pair with a RAM cost over the limit is a note,
// not a failure (only a flash cost and allocations are checked for it).
func TestCompareChecksNoRAMCostForAPairWithoutABaselineLine(t *testing.T) {
	cur := rows(t, base+"row 100 90 140 0 0 0\n") // RAM cost +140, over the 32 B limit
	fails, notes := Compare(rows(t, base), cur)
	if len(fails) != 0 || len(notes) != 1 || !strings.Contains(notes[0], "row") {
		t.Fatalf("fails %v notes %v, want no failure and one note naming row", fails, notes)
	}
}

// The failures and the notes come in the order of the pair names, whatever the
// order the maps hold them in, so two runs of the check print the same lines.
func TestCompareListsFailuresAndNotesInPairNameOrder(t *testing.T) {
	var inBase, inRun strings.Builder
	inBase.WriteString("[v1 aaaaaaa]\n")
	for i := 12; i >= 1; i-- {
		fmt.Fprintf(&inBase, "b%02d 100 90 0 0 0 0\n", i) // in the baseline, not in the run: a failure each
		fmt.Fprintf(&inRun, "a%02d 100 90 0 0 0 0\n", i)  // in the run, not in the baseline: a note each
	}
	fails, notes := Compare(rows(t, inBase.String()), rows(t, "[v1 aaaaaaa]\n"+inRun.String()))
	if len(fails) != 12 || len(notes) != 12 {
		t.Fatalf("%d failures and %d notes, want 12 of each", len(fails), len(notes))
	}
	if !sort.StringsAreSorted(fails) || !sort.StringsAreSorted(notes) {
		t.Fatalf("not in pair-name order:\nfails %v\nnotes %v", fails, notes)
	}
}

// TestHelperProcess runs main with the arguments after "--": the tests below run
// the check as a user does, with the exit code and the output it gives.
func TestHelperProcess(t *testing.T) {
	if os.Getenv("OHCHECK_HELPER") != "1" {
		t.Skip("helper of the tests that run the check")
	}
	args := os.Args
	for i, a := range args {
		if a == "--" {
			os.Args = append([]string{"ohcheck"}, args[i+1:]...)
			break
		}
	}
	main()
}

// runCheck runs ohcheck on a baseline and a results table (given as text) and
// returns its exit code and output.
func runCheck(t *testing.T, baseline, results string, extra ...string) (int, string) {
	t.Helper()
	dir := t.TempDir()
	b, r := filepath.Join(dir, "baseline.txt"), filepath.Join(dir, "results.md")
	if err := os.WriteFile(b, []byte(baseline), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(r, []byte(results), 0o644); err != nil {
		t.Fatal(err)
	}
	args := append([]string{"-test.run=^TestHelperProcess$", "--", "-baseline", b, "-results", r}, extra...)
	cmd := exec.Command(os.Args[0], args...)
	cmd.Env = append(os.Environ(), "OHCHECK_HELPER=1")
	out, err := cmd.CombinedOutput()
	code := 0
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	return code, string(out)
}

// tableOf is the results table of a run that costs what the baseline's rows say.
func tableOf(rows map[string]Row) string {
	var b strings.Builder
	b.WriteString("| pair | what | via flash | direct flash | cost | via ram | direct ram | via ns | direct ns | ns | allocs |\n|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---|\n")
	for n, r := range rows {
		if r.Retired {
			continue
		}
		fmt.Fprintf(&b, "| %s | x | %d | %d | %+d | %d | %d | 1 | 1 | +0.0%% | %d/%d |\n", n, r.FlashVia, r.FlashDirect, r.Cost(), r.RAMVia, r.RAMDirect, r.AllocsVia, r.AllocsDirect)
	}
	return b.String()
}

// Deleting a pair's line from the baseline must not let the pair pass: the check
// exits 1 and names it. A pair is added with its baseline line in the same
// change, and retired with a line that says so.
func TestCheckFailsWhenAMeasuredPairHasNoBaselineLine(t *testing.T) {
	committed, err := os.ReadFile("../baseline.txt")
	if err != nil {
		t.Fatal(err)
	}
	_, rows, err := ParseBaseline(strings.NewReader(string(committed)), "")
	if err != nil {
		t.Fatal(err)
	}
	table := tableOf(rows)
	if code, out := runCheck(t, string(committed), table); code != 0 {
		t.Fatalf("the committed baseline against a run that costs what it says: exit %d\n%s", code, out)
	}
	for name := range rows {
		var kept []string
		for _, l := range strings.Split(string(committed), "\n") {
			if !strings.HasPrefix(l, name+" ") {
				kept = append(kept, l)
			}
		}
		code, out := runCheck(t, strings.Join(kept, "\n"), table)
		if code != 1 || !strings.Contains(out, "FAIL: "+name+":") {
			t.Errorf("%s: its line removed from the last section, exit %d, output:\n%s", name, code, out)
		}
	}
}

// An older section is history: a pair it never had is a note, as before.
func TestCheckKeepsANewPairANoteAgainstAnOlderSection(t *testing.T) {
	in := "[v1 a]\nknob 7232 6896 0 0 0 0\n[v2 b]\nknob 7232 6896 0 0 0 0\nbar 7120 6640 2712 2712 0 0\n"
	run := tableOf(rows(t, in))
	if code, out := runCheck(t, in, run, "-ref", "v1"); code != 0 || !strings.Contains(out, "note: bar: new pair") {
		t.Fatalf("against v1: exit %d\n%s", code, out)
	}
	if code, out := runCheck(t, in, run); code != 0 {
		t.Fatalf("against the last section, which has both: exit %d\n%s", code, out)
	}
}

// A pair is retired on purpose by a line "pair retired" in the last section: it
// is then not wanted in the run, and still in the run it fails.
func TestCheckRetiresAPairByAnExplicitLine(t *testing.T) {
	const live = "[v2 b]\nknob 7232 6896 0 0 0 0\nbar 7120 6640 2712 2712 0 0\n"
	const retired = "[v2 b]\nknob 7232 6896 0 0 0 0\nbar retired\n"
	gone := tableOf(rows(t, "[v2 b]\nknob 7232 6896 0 0 0 0\n"))
	if code, out := runCheck(t, live, gone); code != 1 || !strings.Contains(out, "FAIL: bar:") {
		t.Fatalf("a pair gone with no retired line: exit %d\n%s", code, out)
	}
	if code, out := runCheck(t, retired, gone); code != 0 {
		t.Fatalf("a retired pair gone from the run: exit %d\n%s", code, out)
	}
	if code, out := runCheck(t, retired, tableOf(rows(t, live))); code != 1 || !strings.Contains(out, "FAIL: bar:") {
		t.Fatalf("a retired pair still in the run: exit %d\n%s", code, out)
	}
}

// Every pair of the harness has a baseline row in the last section, without
// running TinyGo: a pair added to pairs.All without its line fails here.
func TestEveryHarnessPairHasABaselineRow(t *testing.T) {
	f, err := os.Open("../baseline.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	name, r, err := ParseBaseline(f, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range pairs.All() {
		if row, ok := r[p.Name]; !ok || row.Retired {
			t.Errorf("pair %s has no live row in the baseline section %s", p.Name, name)
		}
	}
}
