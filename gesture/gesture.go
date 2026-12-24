// Package gesture turns debounced button edges into gestures: a short
// press, a long press and a double click.
//
// The pattern: the board debounces, this package interprets. Whatever reads
// the pins (a driver, a poll loop, a test) filters bounce and reports each
// clean press or release as an Edge with a millisecond timestamp (a Debouncer
// does that from raw pin levels); a Detector fed with those edges and a clock
// tick says what the user did. The package
// imports only the standard library and knows no board.
//
// # Use
//
//	d := gesture.New() // or gesture.New(gesture.WithLongMs(800), gesture.WithoutDouble())
//	// on each debounced edge:  d.Feed(gesture.Edge{Button: 2, Pressed: true, AtMs: now})
//	// every poll or frame:     d.Tick(now)
//	// then drain:              for g, ok := d.Next(); ok; g, ok = d.Next() { ... }
//
// # Semantics
//
// Per button (buttons never influence each other):
//
//   - Long fires from Tick while the button is still held, LongMs after the
//     press. The release that follows emits nothing. A release that arrives
//     at or after LongMs before any Tick saw the hold is a Long as well,
//     never a Short.
//   - A press and release shorter than LongMs, followed by a second press
//     less than DoubleMs after that release, is a Double, emitted on the
//     second release.
//   - A press and release shorter than LongMs with no second press in time
//     is a Short, emitted when Tick sees DoubleMs pass after the release (or
//     when a later press arrives after the window). With WithoutDouble the
//     Short is emitted at the release itself.
//   - A second press held to LongMs is two gestures, in this order: the
//     first press as Short, then the hold as Long. It is not a Double.
//
// Gesture.AtMs is the input-side time that settled the gesture: the release
// for Short and Double, press + LongMs for Long. It does not depend on when
// Tick or Next is called.
//
// Edges for the same button must arrive in time order; a repeated press, a
// release with no press and an id of MaxButtons or more are ignored.
//
// # Time
//
// Every comparison is a uint32 subtraction read as a signed difference, so a
// clock that wraps at 2^32 ms works, and a Tick stamped slightly before an
// edge (poll jitter) counts as "not yet". New clamps LongMs and DoubleMs to
// 1 ms .. 2^31-1 ms.
//
// # Timestamps and loops
//
//   - Edge.AtMs should be when the edge happened, not when it was noticed:
//     the hold and window lengths are measured from it. A source that
//     debounces by polling stamps the poll time and adds up to one poll
//     period of error to every length.
//   - DoubleMs must exceed about three poll periods, or a second press can
//     never arrive inside the window; with doubles off (WithoutDouble) the
//     window does not exist.
//   - Feed from the same loop that calls Tick and Next. A detector has no
//     lock: an interrupt handler must hand edges over through its own ring
//     first.
//
// # Microseconds
//
// A loop whose clock is in milliseconds stamps a press up to 1 ms before it
// happened (the clock was truncated), so a Long can fire up to 1 ms before
// LongMs of true time has passed. A Detector built with WithMicros (or
// WithLongUs, WithDoubleUs) counts in microseconds instead: Feed reads
// Edge.AtUs, TickUs takes the microsecond clock, a gesture carries AtUs
// (and AtMs, which is AtUs/1000), and the Long fires at exactly LongUs after
// the press. The clock wraps at 2^32 µs (71.6 min) and every comparison is a
// signed 32-bit difference, so New clamps the times to 1 µs .. 2^31-1 µs
// (35.8 min). A Detector uses one unit: Tick on a microsecond Detector, or
// TickUs on a millisecond one, panics at the first call (a wrong unit would
// otherwise show up as gestures that never come). Without these options
// nothing changes: the unit is the millisecond.
//
// # Allocation
//
// New allocates the Detector (and its options allocate at setup); Feed, Tick
// and Next allocate nothing. Gestures wait in a fixed ring of QueueLen
// entries: when it is full, the oldest entry is dropped to make room, so a
// consumer that stops polling keeps the newest QueueLen gestures. Detector is
// not safe for concurrent use; see Timestamps and loops.
package gesture

const (
	// MaxButtons is the number of buttons a Detector tracks; ids 0 to
	// MaxButtons-1.
	MaxButtons = 8
	// QueueLen is the size of the output ring.
	QueueLen = 8

	// DefaultLongMs and DefaultDoubleMs are the times New uses without options:
	// a press this long is a Long, and a second press within this long of the
	// first release makes a Double.
	DefaultLongMs   = 600
	DefaultDoubleMs = 300
)

// Edge is one debounced button transition.
type Edge struct {
	Button  uint8
	Pressed bool   // true: the button went down; false: it came up
	AtMs    uint32 // millisecond clock when the edge happened (see Timestamps and loops)
	// AtUs is the microsecond clock when the edge happened; a Detector built with
	// WithMicros reads this and ignores AtMs (see Microseconds).
	AtUs uint32
}

// Kind is what a Gesture was.
type Kind uint8

const (
	Short  Kind = iota // pressed and released, no second press followed
	Long               // held for LongMs
	Double             // two short presses within DoubleMs
)

// String names the kind, for logs.
func (k Kind) String() string {
	switch k {
	case Short:
		return "short"
	case Long:
		return "long"
	case Double:
		return "double"
	}
	return "unknown"
}

// Gesture is one recognised press pattern. AtMs is explained in the package
// documentation.
type Gesture struct {
	Button uint8
	Kind   Kind
	AtMs   uint32
	// AtUs is the same time in microseconds, set only by a Detector built with
	// WithMicros (AtMs is then AtUs/1000); 0 otherwise.
	AtUs uint32
}

type state uint8

const (
	idle     state = iota
	held           // first press down, not yet long
	waiting        // released short; waiting for a second press or the timeout
	held2          // second press down, not yet long
	longDone       // Long already emitted; waiting for the release
)

type button struct {
	st                 state
	pressAt, releaseAt uint32
}

// Detector recognises gestures on up to MaxButtons buttons. Build it with
// New: the zero value has no times and is not usable.
type Detector struct {
	long, double uint32 // the long and double times in the Detector's unit (clamped by New)
	doubles      bool   // double click on
	us           bool   // the unit is the microsecond (WithMicros), else the millisecond
	longUs       bool   // the long time was given in µs (WithLongUs); false: in ms, and New converts it when the Detector counts in µs
	doubleUs     bool   // likewise for the double time
	btn          [MaxButtons]button
	ring         [QueueLen]Gesture
	head         uint8 // index of the oldest queued gesture
	n            uint8 // queued gestures
	live         uint8 // bit i set: button i may be held, waiting or held2, so a Tick has to look at it
}

// Option sets one optional knob of a Detector; pass options to New.
type Option func(*Detector)

// WithLongMs sets the hold time that makes a Long (default DefaultLongMs).
func WithLongMs(ms uint32) Option {
	return func(d *Detector) { d.long, d.longUs = ms, false }
}

// WithLongUs sets the hold time that makes a Long, in microseconds, and makes
// the Detector count in microseconds (see WithMicros). The default is
// DefaultLongMs*1000. The last of WithLongMs and WithLongUs wins.
func WithLongUs(us uint32) Option {
	return func(d *Detector) { d.long, d.longUs, d.us = us, true, true }
}

// WithDoubleUs sets the window after a release for a second press, in
// microseconds, turns double click on and makes the Detector count in
// microseconds (see WithMicros). The last of WithDoubleMs, WithDoubleUs and
// WithoutDouble wins for the window.
func WithDoubleUs(us uint32) Option {
	return func(d *Detector) { d.double, d.doubleUs, d.doubles, d.us = us, true, true, true }
}

// WithMicros makes the Detector count in microseconds: Edge.AtUs and TickUs
// carry the time, a Gesture has AtUs, and the times given in milliseconds
// (WithLongMs, WithDoubleMs, the defaults) are taken as that many milliseconds
// of microseconds. A Long then fires at exactly the long time after the press,
// where a millisecond clock fires it up to 1 ms early. See Microseconds in the
// package documentation.
func WithMicros() Option {
	return func(d *Detector) { d.us = true }
}

// WithDoubleMs sets the window after a release for a second press and turns
// double click on (default DefaultDoubleMs). The last of WithDoubleMs and
// WithoutDouble wins.
func WithDoubleMs(ms uint32) Option {
	return func(d *Detector) { d.double, d.doubleUs, d.doubles = ms, false, true }
}

// WithoutDouble turns double click off: a release shorter than LongMs is a
// Short at the release edge, stamped with the release time, with no Tick
// needed, and a second quick press is a second Short. Long is unchanged. The
// last of WithDoubleMs and WithoutDouble wins.
func WithoutDouble() Option {
	return func(d *Detector) { d.doubles = false }
}

// maxTime is the largest time New accepts, in the Detector's unit (ms or µs):
// every comparison reads a uint32 difference as signed, so a limit of 2^31 or
// more would read as negative.
const maxTime = 1<<31 - 1

// maxMsAsUs is the largest millisecond time that still fits 2^31-1 µs.
const maxMsAsUs = maxTime / 1000

// New returns a Detector with the defaults, changed by opts. It is the one
// construction path: both times are clamped here, once, to 1 .. 2^31-1 in the
// Detector's unit, ms or µs (an option of 0 means 1, not the default).
func New(opts ...Option) *Detector {
	d := new(Detector)
	d.long, d.double, d.doubles = DefaultLongMs, DefaultDoubleMs, true
	for _, o := range opts {
		o(d)
	}
	if d.us { // the times given in ms become µs
		if !d.longUs {
			d.long = min(d.long, maxMsAsUs) * 1000
		}
		if !d.doubleUs {
			d.double = min(d.double, maxMsAsUs) * 1000
		}
	}
	d.long = min(max(d.long, 1), maxTime)
	d.double = min(max(d.double, 1), maxTime)
	return d
}

// gesture is a Gesture of kind k settled at time at, in the Detector's unit.
func (d *Detector) gesture(id uint8, k Kind, at uint32) Gesture {
	if d.us {
		return Gesture{Button: id, Kind: k, AtMs: at / 1000, AtUs: at}
	}
	return Gesture{Button: id, Kind: k, AtMs: at}
}

// reached reports whether now is at least limit after since, both in the
// Detector's unit (ms or µs), wrap-safe;
// a now before since is false. limit is below 2^31 (New clamps it).
func reached(now, since, limit uint32) bool {
	return int32(now-since) >= int32(limit)
}

// push queues g, dropping the oldest entry when the ring is full.
func (d *Detector) push(g Gesture) {
	if d.n == QueueLen {
		d.head = (d.head + 1) % QueueLen
		d.n--
	}
	d.ring[(d.head+d.n)%QueueLen] = g
	d.n++
}

// Feed reports one debounced edge. Edges of a button must be fed in time
// order. An id of MaxButtons or more is ignored.
func (d *Detector) Feed(e Edge) {
	if e.Button >= MaxButtons {
		return
	}
	b := &d.btn[e.Button]
	at := e.AtMs
	if d.us {
		at = e.AtUs
	}
	if e.Pressed {
		d.pressed(e.Button, b, at)
	} else {
		d.released(e.Button, b, at)
	}
}

// emitShortLong settles a second press that was held to the long time: the first
// press as Short, then the hold as Long, in that order, in one place so the two
// callers (release and Tick) cannot drift apart.
func (d *Detector) emitShortLong(id uint8, b *button, long uint32) {
	d.push(d.gesture(id, Short, b.releaseAt))
	d.push(d.gesture(id, Long, b.pressAt+long))
}

func (d *Detector) pressed(id uint8, b *button, at uint32) {
	switch b.st {
	case idle:
		b.st = held
		d.live |= 1 << id
	case waiting:
		if reached(at, b.releaseAt, d.double) {
			// the window closed before this press and no Tick saw it
			d.push(d.gesture(id, Short, b.releaseAt))
			b.st = held
		} else {
			b.st = held2
		}
	default:
		return // already down: a repeated press edge
	}
	b.pressAt = at
}

func (d *Detector) released(id uint8, b *button, at uint32) {
	long := d.long
	switch b.st {
	case held:
		if reached(at, b.pressAt, long) {
			d.push(d.gesture(id, Long, b.pressAt+long))
			b.st = idle
		} else if !d.doubles {
			// doubles off: the release settles a Short at once, no Tick needed
			d.push(d.gesture(id, Short, at))
			b.st = idle
		} else {
			b.st = waiting
			b.releaseAt = at
		}
	case held2:
		if reached(at, b.pressAt, long) {
			d.emitShortLong(id, b, long)
		} else {
			d.push(d.gesture(id, Double, at))
		}
		b.st = idle
	case longDone:
		b.st = idle
	}
	// idle, waiting: a release with no press down is ignored
}

// Tick advances the detector to nowMs: it emits Long for buttons held to
// LongMs and Short for presses whose double-click window has passed. Call it
// at least as often as the shortest time you need to resolve, typically on
// every poll or frame. It panics on a Detector that counts in microseconds
// (WithMicros): use TickUs.
func (d *Detector) Tick(nowMs uint32) {
	if d.us {
		panic("gesture.Detector.Tick: the Detector counts in microseconds, use TickUs")
	}
	d.tick(nowMs)
}

// TickUs is Tick for a Detector that counts in microseconds (WithMicros): nowUs
// is the microsecond clock, which may wrap at 2^32. It panics on a Detector
// that counts in milliseconds.
func (d *Detector) TickUs(nowUs uint32) {
	if !d.us {
		panic("gesture.Detector.TickUs: the Detector counts in milliseconds, use Tick or build it with WithMicros")
	}
	d.tick(nowUs)
}

// tick advances the detector to now, in its unit.
func (d *Detector) tick(nowMs uint32) {
	if d.live == 0 { // no button down or waiting: nothing to emit
		return
	}
	var live uint8
	long, double := d.long, d.double
	for i := range d.btn {
		b := &d.btn[i]
		id := uint8(i)
		switch b.st {
		case held:
			if reached(nowMs, b.pressAt, long) {
				d.push(d.gesture(id, Long, b.pressAt+long))
				b.st = longDone
			}
		case waiting:
			if reached(nowMs, b.releaseAt, double) {
				d.push(d.gesture(id, Short, b.releaseAt))
				b.st = idle
			}
		case held2:
			if reached(nowMs, b.pressAt, long) {
				d.emitShortLong(id, b, long)
				b.st = longDone
			}
		}
		if b.st != idle && b.st != longDone {
			live |= 1 << id
		}
	}
	d.live = live
}

// Next returns the oldest queued gesture, or false when there is none. It
// returns at most one gesture per call.
func (d *Detector) Next() (Gesture, bool) {
	if d.n == 0 {
		return Gesture{}, false
	}
	g := d.ring[d.head]
	d.head = (d.head + 1) % QueueLen
	d.n--
	return g, true
}
