//go:build tinygo

// Command chip is the on-chip runner of the overhead harness: for each pair it
// times Via and Direct in batches of runs with the chip's clock and prints
// nanoseconds a run (median, minimum, maximum over the batches, two decimals) on
// the serial port. The report opens with a header naming the build and the clock
// and repeats every few seconds, so a capture opened late still gets a whole
// report. It is built for an RP2040 board
// (tinygo build -target=waveshare-rp2040-zero ./internal/overhead/chip, or
// -target=tufty2040) and flashed only on the lead's go, in a board slot; put a
// commit in the header with -ldflags "-X main.build=<commit>".
package main

import (
	"machine"
	"runtime"
	"time"

	"github.com/itohio/tinygui/internal/overhead/chip/report"
	"github.com/itohio/tinygui/internal/overhead/pairs"
)

const (
	runs    = 200 // runs of one pair in a batch
	batches = 8   // batches of one variant: the spread comes from these
)

// build names what was flashed; set it with -ldflags "-X main.build=<commit>".
var build = "dev"

func main() {
	time.Sleep(2 * time.Second) // let the serial port come up
	all := pairs.All()
	var line [160]byte
	for {
		println(string(report.Header(line[:0], build, runtime.Compiler, machine.CPUFrequency(), runs, batches)))
		for _, p := range all {
			via := measure(p.Via)
			direct := measure(p.Direct)
			println(string(report.Line(line[:0], p.Name, via, direct)))
		}
		time.Sleep(5 * time.Second)
	}
}

// measure times batches of runs calls of f, after one warm-up call.
func measure(f func()) report.Stat {
	var totals [batches]int64
	f()
	for i := range totals {
		t0 := time.Now()
		for range runs {
			f()
		}
		totals[i] = int64(time.Since(t0))
	}
	return report.Summarise(totals[:], runs)
}
