package report

import (
	"strings"
	"testing"
)

// The runner's clock ticks once a microsecond, so one batch of 200 runs is known
// to 1 us, which is 5 ns a run: the report keeps hundredths of a nanosecond a run
// and not whole microseconds.
func TestSummariseKeepsTheResolutionOfAWholeBatch(t *testing.T) {
	// totals of 200 runs, in ns: 1,234,000 is 6170 ns a run; 1,235,000 is 6175 ns
	s := Summarise([]int64{1235000, 1234000, 1236000}, 200)
	if s.Min != 617000 || s.Median != 617500 || s.Max != 618000 {
		t.Fatalf("stat %+v, want min 617000 median 617500 max 618000 (hundredths of ns a run)", s)
	}
	if s := Summarise([]int64{1000, 1000}, 200); s.Median != 500 {
		t.Fatalf("1 us over 200 runs is 5 ns a run, got %d hundredths", s.Median)
	}
}

func TestSummariseTakesTheMiddleOfAnEvenNumberOfBatches(t *testing.T) {
	s := Summarise([]int64{4000, 1000, 2000, 3000}, 100)
	if s.Min != 1000 || s.Max != 4000 || s.Median != 2500 {
		t.Fatalf("stat %+v", s)
	}
}

func TestLineNamesThePairAndShowsViaAndDirectWithTheirSpread(t *testing.T) {
	got := string(Line(nil, "label", Stat{Min: 617000, Median: 617500, Max: 618000}, Stat{Min: 5, Median: 1234, Max: 99999}))
	want := "label via_ns 6175.00 6170.00 6180.00 direct_ns 12.34 0.05 999.99"
	if got != want {
		t.Fatalf("line %q, want %q", got, want)
	}
}

func TestHeaderNamesTheBuildAndTheClock(t *testing.T) {
	got := string(Header(nil, "abc1234", "tinygo", 125000000, 200, 8))
	for _, part := range []string{"build=abc1234", "compiler=tinygo", "cpu_hz=125000000", "timer_ns=1000", "runs=200", "batches=8"} {
		if !strings.Contains(got, part) {
			t.Fatalf("header %q lacks %q", got, part)
		}
	}
	if !strings.HasPrefix(got, "overhead-chip ") {
		t.Fatalf("header %q does not start with its tag", got)
	}
}
