package gesture

import "fmt"

// DefaultDebounceMs is how long a level must hold before it counts.
const DefaultDebounceMs = 20

// Debouncer turns the raw levels of up to MaxButtons buttons into the debounced
// Edges a Detector takes. It reads no pin and no clock: the caller reads its
// pins into a bit mask and passes the time of the reading.
//
// A level counts once it has held for the debounce time; a held button gives
// one press edge, then one release edge when let go. A button that is down at
// the first Poll counts as pressed after the debounce time. An edge carries the
// time its level first changed (the poll's clock when it first read the new
// level), not the time of the poll that returned it, so a poll that comes late
// does not make a press later than it was seen. When several buttons change on
// the same call, one edge is returned per call, the lowest-numbered button
// first, and the others follow on the next calls.
//
// Poll allocates nothing. A Debouncer is not safe for concurrent use.
type Debouncer struct {
	n        uint8
	debounce uint32
	raw      uint8 // last level read, bit i set = button i pressed
	stable   uint8 // level held for the debounce time
	reported uint8 // level the last returned edge announced
	since    [MaxButtons]uint32
}

// NewDebouncer returns a debouncer for buttons buttons that starts with every
// button released. debounceMs is the hold time (DefaultDebounceMs is the usual
// value); 0 means a level counts at once. It panics when buttons is not in
// 1..MaxButtons, at setup, so a wrong count does not show up as buttons that
// never report.
func NewDebouncer(buttons int, debounceMs uint32) *Debouncer {
	if buttons < 1 || buttons > MaxButtons {
		panic(fmt.Sprintf("gesture.NewDebouncer: buttons %d, want 1..%d", buttons, MaxButtons))
	}
	return &Debouncer{n: uint8(buttons), debounce: min(debounceMs, maxMs)}
}

// Poll takes one reading at nowMs, a millisecond clock that may wrap, and
// returns at most one edge. down has bit i set when button i is pressed; bits
// at or above the button count are ignored.
func (d *Debouncer) Poll(down uint8, nowMs uint32) (Edge, bool) {
	for i := uint8(0); i < d.n; i++ {
		bit := uint8(1) << i
		pressed := down&bit != 0
		if pressed != (d.raw&bit != 0) {
			d.raw ^= bit
			d.since[i] = nowMs
		}
		if pressed != (d.stable&bit != 0) && reached(nowMs, d.since[i], d.debounce) {
			d.stable ^= bit
		}
	}
	if diff := d.stable ^ d.reported; diff != 0 {
		for i := uint8(0); i < d.n; i++ {
			bit := uint8(1) << i
			if diff&bit != 0 {
				d.reported ^= bit
				return Edge{Button: i, Pressed: d.stable&bit != 0, AtMs: d.since[i]}, true
			}
		}
	}
	return Edge{}, false
}
