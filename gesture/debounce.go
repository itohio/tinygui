package gesture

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
// # A loop that stalls
//
// By default a level counts when it has held for the debounce time, measured
// on the clock. A loop that stalls (a display push, a flash save, serial work)
// can read a pin as down, stall for longer than the debounce time, and read it
// down once more: the glitch then "held" long enough and is a press. A loop
// that stalls needs WithReadings: a level counts only after that many
// consecutive equal readings, however long the stalls between them, so a
// glitch of fewer readings is never a press. WithReadings(4) is the rule of a
// pedal that debounces by four readings; give debounceMs 0 to count readings
// alone, or a time to need both. A loop that does not stall is right with the
// default.
//
// # Microseconds
//
// WithPollMicros makes the Debouncer take the microsecond clock (PollUs) and
// stamp edges with AtUs (and AtMs = AtUs/1000), so a Detector built with
// WithMicros sees exact times. Poll is for the default, the millisecond clock;
// calling the other one panics at the first call.
//
// Poll allocates nothing. A Debouncer is not safe for concurrent use.
type Debouncer struct {
	n        uint8
	readings uint8 // consecutive equal readings a level needs (0 or 1: no count)
	us       bool  // the clock is in µs (WithPollMicros)
	debounce uint32
	raw      uint8 // last level read, bit i set = button i pressed
	stable   uint8 // level held for the debounce time
	reported uint8 // level the last returned edge announced
	since    [MaxButtons]uint32
	count    [MaxButtons]uint8 // consecutive readings of raw's level, saturating at 255
}

// DebounceOption sets one optional knob of a Debouncer; pass options to
// NewDebouncer.
type DebounceOption func(*Debouncer)

// WithReadings makes a level count only after n consecutive equal readings (the
// reading that first showed it is the first), together with the debounce time:
// both must be met, so debounceMs 0 counts readings alone. n of 0 or 1 is the
// default, no count; the most is 255. See "A loop that stalls" in Debouncer.
func WithReadings(n int) DebounceOption {
	return func(d *Debouncer) { d.readings = uint8(min(max(n, 0), 255)) }
}

// WithPollMicros makes the Debouncer take the microsecond clock: call PollUs
// instead of Poll. The debounce time stays in milliseconds. See Microseconds in
// Debouncer.
func WithPollMicros() DebounceOption {
	return func(d *Debouncer) { d.us = true }
}

// NewDebouncer returns a debouncer for buttons buttons that starts with every
// button released. debounceMs is the hold time (DefaultDebounceMs is the usual
// value); 0 means a level counts at once (with no WithReadings). It panics
// when buttons is not in 1..MaxButtons, at setup, so a wrong count does not
// show up as buttons that never report.
func NewDebouncer(buttons int, debounceMs uint32, opts ...DebounceOption) *Debouncer {
	if buttons < 1 || buttons > MaxButtons {
		panic("gesture.NewDebouncer: buttons out of range, want 1..8 (MaxButtons)")
	}
	d := &Debouncer{n: uint8(buttons)}
	for _, o := range opts {
		o(d)
	}
	if d.us { // the time is held in µs, as the clock is
		d.debounce = min(debounceMs, maxMsAsUs) * 1000
	} else {
		d.debounce = min(debounceMs, maxTime)
	}
	return d
}

// Poll takes one reading at nowMs, a millisecond clock that may wrap, and
// returns at most one edge. down has bit i set when button i is pressed; bits
// at or above the button count are ignored. It panics on a Debouncer built with
// WithPollMicros: use PollUs.
func (d *Debouncer) Poll(down uint8, nowMs uint32) (Edge, bool) {
	if d.us {
		panic("gesture.Debouncer.Poll: the Debouncer counts in microseconds, use PollUs")
	}
	return d.poll(down, nowMs)
}

// PollUs is Poll for a Debouncer built with WithPollMicros: nowUs is the
// microsecond clock, which may wrap at 2^32. The edge it returns has AtUs set
// (and AtMs, which is AtUs/1000). It panics on a Debouncer that counts in
// milliseconds.
func (d *Debouncer) PollUs(down uint8, nowUs uint32) (Edge, bool) {
	if !d.us {
		panic("gesture.Debouncer.PollUs: the Debouncer counts in milliseconds, use Poll or build it with WithPollMicros")
	}
	return d.poll(down, nowUs)
}

// poll takes one reading at now, in the clock's unit.
func (d *Debouncer) poll(down uint8, now uint32) (Edge, bool) {
	// At rest, which is nearly every call: the reading is the one before, it is the level that counted, and that level has
	// been reported. Nothing below could change a level or report an edge then (the reading count only matters from the
	// reading that changes a level, which restarts it), so the per-button work is skipped.
	if (down^d.raw)&(uint8(1)<<d.n-1) == 0 && d.raw == d.stable && d.stable == d.reported {
		return Edge{}, false
	}
	for i := uint8(0); i < d.n; i++ {
		bit := uint8(1) << i
		pressed := down&bit != 0
		if pressed != (d.raw&bit != 0) {
			d.raw ^= bit
			d.since[i] = now
			d.count[i] = 1
		} else if d.count[i] < 255 {
			d.count[i]++
		}
		if pressed != (d.stable&bit != 0) && d.count[i] >= d.readings && reached(now, d.since[i], d.debounce) {
			d.stable ^= bit
		}
	}
	if diff := d.stable ^ d.reported; diff != 0 {
		for i := uint8(0); i < d.n; i++ {
			bit := uint8(1) << i
			if diff&bit != 0 {
				d.reported ^= bit
				e := Edge{Button: i, Pressed: d.stable&bit != 0, AtMs: d.since[i]}
				if d.us {
					e.AtMs, e.AtUs = d.since[i]/1000, d.since[i]
				}
				return e, true
			}
		}
	}
	return Edge{}, false
}
