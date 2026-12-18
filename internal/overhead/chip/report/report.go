// Package report formats what the on-chip overhead runner prints, so the format
// is tested on the host: the runner itself builds only for a board.
//
// The chip's clock ticks once a microsecond, so one batch of many runs is known
// to a microsecond and one run to a few nanoseconds. A Stat therefore holds
// nanoseconds a run in hundredths, taken from whole batches, never from a single
// run.
package report

import "strconv"

// Stat is the spread of one variant over its batches, in hundredths of a
// nanosecond a run.
type Stat struct{ Min, Median, Max int64 }

// Summarise turns the total time of each batch (nanoseconds, runs runs per batch)
// into a Stat. The totals slice is sorted in place; with an even number of
// batches the median is the mean of the middle two. Totals must not be empty.
func Summarise(totalsNS []int64, runs int) Stat {
	for i := 1; i < len(totalsNS); i++ { // insertion sort: a handful of batches, no allocation
		for j := i; j > 0 && totalsNS[j] < totalsNS[j-1]; j-- {
			totalsNS[j], totalsNS[j-1] = totalsNS[j-1], totalsNS[j]
		}
	}
	per := func(total int64) int64 { return total * 100 / int64(runs) }
	n := len(totalsNS)
	med := per(totalsNS[n/2])
	if n%2 == 0 {
		med = (per(totalsNS[n/2-1]) + per(totalsNS[n/2])) / 2
	}
	return Stat{Min: per(totalsNS[0]), Median: med, Max: per(totalsNS[n-1])}
}

// Header appends the line that opens each report: the build, the compiler, the
// CPU clock and the timer's tick, so a capture opened late still says what it is.
func Header(dst []byte, build, compiler string, cpuHz uint32, runs, batches int) []byte {
	dst = append(dst, "overhead-chip build="...)
	dst = append(dst, build...)
	dst = append(dst, " compiler="...)
	dst = append(dst, compiler...)
	dst = append(dst, " cpu_hz="...)
	dst = strconv.AppendUint(dst, uint64(cpuHz), 10)
	dst = append(dst, " timer_ns=1000 runs="...)
	dst = strconv.AppendInt(dst, int64(runs), 10)
	dst = append(dst, " batches="...)
	dst = strconv.AppendInt(dst, int64(batches), 10)
	return dst
}

// Line appends one pair's line: via and direct, each as the median, minimum and
// maximum nanoseconds a run with two decimals.
func Line(dst []byte, name string, via, direct Stat) []byte {
	dst = append(dst, name...)
	dst = append(dst, " via_ns"...)
	dst = appendStat(dst, via)
	dst = append(dst, " direct_ns"...)
	return appendStat(dst, direct)
}

func appendStat(dst []byte, s Stat) []byte {
	for _, v := range [...]int64{s.Median, s.Min, s.Max} {
		dst = append(dst, ' ')
		dst = strconv.AppendInt(dst, v/100, 10)
		dst = append(dst, '.')
		if f := v % 100; f < 10 {
			dst = append(dst, '0')
			dst = strconv.AppendInt(dst, f, 10)
		} else {
			dst = strconv.AppendInt(dst, f, 10)
		}
	}
	return dst
}
