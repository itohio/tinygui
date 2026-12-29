// Command ohcheck compares a run of the overhead harness with the committed
// baseline (internal/overhead/baseline.txt) and fails when an abstraction got
// more expensive between releases. scripts/overhead-check.sh runs the harness
// and then this.
//
//	ohcheck -baseline internal/overhead/baseline.txt -results docs/overhead-results.md [-ref v0.1.0]
//
// It fails, naming the pair, when:
//   - a pair's flash cost (via minus direct) grew by more than 32 B over the baseline's;
//   - a pair allocates (allocs per run above 0, via or direct);
//   - a pair in the baseline is not in the run;
//   - a pair is in the run and has no line in the baseline's last section (the
//     default; against an older -ref it is a note, the section is history);
//   - a pair the last section marks "pair retired" is still in the run.
//
// A pair is taken out of the harness on purpose by changing its baseline line to
// "pair retired", not by deleting the line.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
)

// MaxGrowth is the most a pair's flash cost may grow, in bytes, between the
// baseline and a run.
const MaxGrowth = 32

// Row is one pair's numbers: flash and RAM of the via and direct size programs
// (each relative to the harness floor, as the results table prints them) and the
// allocations per run of each.
type Row struct {
	FlashVia, FlashDirect   int
	RAMVia, RAMDirect       int
	AllocsVia, AllocsDirect int
	// Retired marks a baseline row that says "pair retired": the pair was
	// taken out of the harness on purpose.
	Retired bool
}

// Cost is what the abstraction adds in flash: via minus direct.
func (r Row) Cost() int { return r.FlashVia - r.FlashDirect }

// RAMCost is what the abstraction adds in static RAM: via minus direct.
func (r Row) RAMCost() int { return r.RAMVia - r.RAMDirect }

// ParseResults reads the table scripts/overhead.sh writes: one row per pair
// with the columns pair, what, via flash, direct flash, cost, via RAM, direct
// RAM, via ns, direct ns, ns difference, allocs ("via/direct").
func ParseResults(r io.Reader) (map[string]Row, error) {
	out := map[string]Row{}
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		c := strings.Split(sc.Text(), "|")
		if len(c) < 12 {
			continue
		}
		for i := range c {
			c[i] = strings.TrimSpace(c[i])
		}
		fv, e1 := strconv.Atoi(c[3])
		fd, e2 := strconv.Atoi(c[4])
		rv, e3 := strconv.Atoi(c[6])
		rd, e4 := strconv.Atoi(c[7])
		av, ad, ok := strings.Cut(c[11], "/")
		a1, e5 := strconv.Atoi(av)
		a2, e6 := strconv.Atoi(ad)
		if !ok || e1 != nil || e2 != nil || e3 != nil || e4 != nil || e5 != nil || e6 != nil {
			continue // the header and the rule
		}
		out[c[1]] = Row{fv, fd, rv, rd, a1, a2, false}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no pair rows in the results")
	}
	return out, sc.Err()
}

// ParseBaseline reads the baseline file: "[name commit]" starts a section, a line
// "pair flashVia flashDirect ramVia ramDirect allocsVia allocsDirect" is a pair,
// "#" starts a comment. ref names the section to take; "" takes the last one.
// It returns the name of the section taken.
func ParseBaseline(r io.Reader, ref string) (string, map[string]Row, error) {
	b := baselineFile{sections: map[string]map[string]Row{}, headers: map[string]int{}}
	sc := bufio.NewScanner(r)
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		var err error
		switch {
		case line == "" || strings.HasPrefix(line, "#"):
		case strings.HasPrefix(line, "["):
			err = b.header(line, n)
		default:
			err = b.row(line, n)
		}
		if err != nil {
			return "", nil, err
		}
	}
	if len(b.order) == 0 {
		return "", nil, fmt.Errorf("no section in the baseline")
	}
	if ref == "" {
		ref = b.order[len(b.order)-1]
	}
	rows, ok := b.sections[ref]
	if !ok {
		return "", nil, fmt.Errorf("no section %q in the baseline (have %v)", ref, b.order)
	}
	return ref, rows, sc.Err()
}

// baselineFile is what ParseBaseline has read so far: the sections by name, in
// the order the file has them, and the one the next pair rows go into (cur, its
// name and the line each of its pairs was written on). headers is the line
// each section's header was written on.
type baselineFile struct {
	sections map[string]map[string]Row
	order    []string
	headers  map[string]int
	cur      map[string]Row
	curName  string
	curLines map[string]int
}

// header starts the section a "[name commit]" line (line n) names; the name is
// the first word. A name written twice is an error naming both lines.
func (b *baselineFile) header(line string, n int) error {
	f := strings.Fields(strings.Trim(line, "[]"))
	if len(f) == 0 {
		return fmt.Errorf("line %d: empty section name", n)
	}
	if first, ok := b.headers[f[0]]; ok {
		return fmt.Errorf("line %d: section %q is already defined (line %d)", n, f[0], first)
	}
	b.headers[f[0]] = n
	b.cur, b.curName, b.curLines = map[string]Row{}, f[0], map[string]int{}
	b.sections[f[0]] = b.cur
	b.order = append(b.order, f[0])
	return nil
}

// row adds the pair a "pair flashVia flashDirect ramVia ramDirect allocsVia
// allocsDirect" line (line n) gives to the current section; a pair written
// twice in a section is an error naming both lines.
func (b *baselineFile) row(line string, n int) error {
	f := strings.Fields(line)
	if len(f) == 2 && f[1] == "retired" && b.cur != nil {
		if first, ok := b.curLines[f[0]]; ok {
			return fmt.Errorf("line %d: pair %q is already in section %s (line %d)", n, f[0], b.curName, first)
		}
		b.curLines[f[0]] = n
		b.cur[f[0]] = Row{Retired: true}
		return nil
	}
	if len(f) != 7 || b.cur == nil {
		return fmt.Errorf("line %d: want a section, then 'pair flashVia flashDirect ramVia ramDirect allocsVia allocsDirect'", n)
	}
	var v [6]int
	for i := range v {
		x, err := strconv.Atoi(f[i+1])
		if err != nil {
			return fmt.Errorf("line %d: %v", n, err)
		}
		v[i] = x
	}
	if first, ok := b.curLines[f[0]]; ok {
		return fmt.Errorf("line %d: pair %q is already in section %s (line %d)", n, f[0], b.curName, first)
	}
	b.curLines[f[0]] = n
	b.cur[f[0]] = Row{v[0], v[1], v[2], v[3], v[4], v[5], false}
	return nil
}

// Compare checks a run against any section of the baseline and returns the
// failures and the notes (pairs the section does not have), each naming the
// pair. An older section is history and lacks the pairs added since, so a pair
// it does not have is a note.
func Compare(baseline, run map[string]Row) (fails, notes []string) {
	return compare(baseline, run, false)
}

// CompareLast checks a run against the last section, the one the pairs of today
// are held to: a pair in the run that the section has no line for fails, so a
// pair's guard cannot be dropped by deleting its line, and a new pair comes with
// its line.
func CompareLast(baseline, run map[string]Row) (fails, notes []string) {
	return compare(baseline, run, true)
}

// pairNames is every pair the baseline or the run has, sorted: the order the
// failures and notes come in.
func pairNames(baseline, run map[string]Row) []string {
	names := make([]string, 0, len(run)+len(baseline))
	seen := map[string]bool{}
	for n := range baseline {
		names, seen[n] = append(names, n), true
	}
	for n := range run {
		if !seen[n] {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	return names
}

// presence judges a pair that is retired, missing from the run or missing from
// the last section; done says it is settled and no cost check follows.
func presence(n string, b Row, inBase, inRun, last bool) (fails []string, done bool) {
	switch {
	case inBase && b.Retired && inRun:
		return []string{fmt.Sprintf("%s: the baseline says the pair is retired and it is in the run: remove it from the harness, or give it a line again", n)}, true
	case inBase && b.Retired:
		return nil, true
	case !inRun:
		return []string{fmt.Sprintf("%s: the pair is in the baseline and not in the run", n)}, true
	case !inBase && last:
		return []string{fmt.Sprintf("%s: the pair is in the run and not in the baseline's last section: add its line there in the same change (a pair taken out of the harness on purpose gets the line '%s retired')", n, n)}, true
	}
	return nil, false
}

// costs holds a pair that is in the run to its baseline line: the flash cost,
// the RAM cost (only when it has a line) and the allocations.
func costs(n string, b Row, inBase bool, r Row) (fails, notes []string) {
	switch {
	case !inBase:
		notes = append(notes, fmt.Sprintf("%s: new pair (not in the baseline), flash cost %+d B", n, r.Cost()))
	case r.Cost()-b.Cost() > MaxGrowth:
		fails = append(fails, fmt.Sprintf("%s: flash cost %+d B, baseline %+d B: grew by %d B (limit %d)", n, r.Cost(), b.Cost(), r.Cost()-b.Cost(), MaxGrowth))
	case r.FlashVia-b.FlashVia > MaxGrowth:
		notes = append(notes, fmt.Sprintf("%s: via flash grew by %d B (%d to %d) while the cost did not: the direct side grew too", n, r.FlashVia-b.FlashVia, b.FlashVia, r.FlashVia))
	}
	if inBase && r.RAMCost()-b.RAMCost() > MaxGrowth {
		fails = append(fails, fmt.Sprintf("%s: RAM cost %+d B, baseline %+d B: grew by %d B (limit %d)", n, r.RAMCost(), b.RAMCost(), r.RAMCost()-b.RAMCost(), MaxGrowth))
	}
	if r.AllocsVia > 0 || r.AllocsDirect > 0 {
		fails = append(fails, fmt.Sprintf("%s: allocates %d/%d per run (via/direct), must be 0/0", n, r.AllocsVia, r.AllocsDirect))
	}
	return fails, notes
}

func compare(baseline, run map[string]Row, last bool) (fails, notes []string) {
	for _, n := range pairNames(baseline, run) {
		b, inBase := baseline[n]
		r, inRun := run[n]
		f, done := presence(n, b, inBase, inRun, last)
		fails = append(fails, f...)
		if done {
			continue
		}
		f, nt := costs(n, b, inBase, r)
		fails, notes = append(fails, f...), append(notes, nt...)
	}
	return fails, notes
}

// load reads the baseline's section ref (the last when ref is empty) and the
// results table.
func load(basePath, resPath, ref string) (name string, base, run map[string]Row, err error) {
	bf, err := os.Open(basePath)
	if err != nil {
		return "", nil, nil, err
	}
	defer bf.Close()
	if name, base, err = ParseBaseline(bf, ref); err != nil {
		return "", nil, nil, err
	}
	rf, err := os.Open(resPath)
	if err != nil {
		return "", nil, nil, err
	}
	defer rf.Close()
	run, err = ParseResults(rf)
	return name, base, run, err
}

// report prints the notes and the failures and returns the exit status: 1 when
// there is a failure, 0 otherwise.
func report(name string, pairs int, fails, notes []string) int {
	for _, n := range notes {
		fmt.Println("note:", n)
	}
	for _, f := range fails {
		fmt.Println("FAIL:", f)
	}
	if len(fails) > 0 {
		fmt.Printf("ohcheck: %d pair(s) over the baseline %s\n", len(fails), name)
		return 1
	}
	fmt.Printf("ohcheck: ok, %d pairs within %d B of the baseline %s, no allocations\n", pairs, MaxGrowth, name)
	return 0
}

func main() {
	basePath := flag.String("baseline", "internal/overhead/baseline.txt", "the committed baseline")
	resPath := flag.String("results", "docs/overhead-results.md", "the table scripts/overhead.sh wrote")
	ref := flag.String("ref", "", "baseline section to compare with (default: the last)")
	flag.Parse()
	name, base, run, err := load(*basePath, *resPath, *ref)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ohcheck:", err)
		os.Exit(2)
	}
	compareRun := Compare
	if *ref == "" {
		compareRun = CompareLast
	}
	fails, notes := compareRun(base, run)
	os.Exit(report(name, len(run), fails, notes))
}
