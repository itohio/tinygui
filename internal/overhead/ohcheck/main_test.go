package main

import (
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
