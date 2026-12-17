//go:build tinygo

// Command chip is the on-chip runner of the overhead harness: for each pair it
// times Via and Direct over many runs with the chip's clock and prints
// microseconds per run on the serial port. It is built for an RP2040 board
// (tinygo build -target=waveshare-rp2040-zero ./internal/overhead/chip) and
// flashed only on the lead's go, in a board slot.
package main

import (
	"time"

	"github.com/itohio/tinygui/internal/overhead/pairs"
)

const runs = 200

func main() {
	time.Sleep(2 * time.Second) // let the serial port come up
	for _, p := range pairs.All() {
		p.Via() // warm: first call
		t0 := time.Now()
		for range runs {
			p.Via()
		}
		via := time.Since(t0)
		t0 = time.Now()
		for range runs {
			p.Direct()
		}
		direct := time.Since(t0)
		println(p.Name, "via_us", int64(via/runs/time.Microsecond), "direct_us", int64(direct/runs/time.Microsecond))
	}
	for {
		time.Sleep(time.Hour)
	}
}
