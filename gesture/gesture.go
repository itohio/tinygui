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

	// DefaultLongMs and DefaultDoubleMs are the times New uses without options.
	DefaultLongMs   = 600
	DefaultDoubleMs = 300
)

// Edge is one debounced button transition.
type Edge struct {
	Button  uint8
	Pressed bool   // true: the button went down; false: it came up
	AtMs    uint32 // millisecond clock when the edge happened (see Timestamps and loops)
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
	long, double uint32 // LongMs, DoubleMs (clamped by New)
	doubles      bool   // double click on
	btn          [MaxButtons]button
	ring         [QueueLen]Gesture
	head         int // index of the oldest queued gesture
	n            int // queued gestures
}

// Option sets one optional knob of a Detector; pass options to New.
type Option func(*Detector)

// WithLongMs sets the hold time that makes a Long (default DefaultLongMs).
func WithLongMs(ms uint32) Option {
	return func(d *Detector) { d.long = ms }
}

// WithDoubleMs sets the window after a release for a second press and turns
// double click on (default DefaultDoubleMs). The last of WithDoubleMs and
// WithoutDouble wins.
func WithDoubleMs(ms uint32) Option {
	return func(d *Detector) { d.double, d.doubles = ms, true }
}

// WithoutDouble turns double click off: a release shorter than LongMs is a
// Short at the release edge, stamped with the release time, with no Tick
// needed, and a second quick press is a second Short. Long is unchanged. The
// last of WithDoubleMs and WithoutDouble wins.
func WithoutDouble() Option {
	return func(d *Detector) { d.doubles = false }
}

// maxMs is the largest time New accepts: every comparison reads a uint32
// difference as signed, so a limit of 2^31 or more would read as negative.
const maxMs = 1<<31 - 1

// New returns a Detector with the defaults, changed by opts. It is the one
// construction path: both times are clamped here, once, to 1 ms .. 2^31-1
// ms (an option of 0 means 1 ms, not the default).
func New(opts ...Option) *Detector {
	d := new(Detector)
	d.long, d.double, d.doubles = DefaultLongMs, DefaultDoubleMs, true
	for _, o := range opts {
		o(d)
	}
	d.long = min(max(d.long, 1), maxMs)
	d.double = min(max(d.double, 1), maxMs)
	return d
}

// reached reports whether now is at least limit ms after since, wrap-safe;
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
	if e.Pressed {
		d.pressed(e.Button, b, e.AtMs)
	} else {
		d.released(e.Button, b, e.AtMs)
	}
}

// emitShortLong settles a second press that was held to the long time: the first
// press as Short, then the hold as Long, in that order, in one place so the two
// callers (release and Tick) cannot drift apart.
func (d *Detector) emitShortLong(id uint8, b *button, long uint32) {
	d.push(Gesture{Button: id, Kind: Short, AtMs: b.releaseAt})
	d.push(Gesture{Button: id, Kind: Long, AtMs: b.pressAt + long})
}

func (d *Detector) pressed(id uint8, b *button, at uint32) {
	switch b.st {
	case idle:
		b.st = held
	case waiting:
		if reached(at, b.releaseAt, d.double) {
			// the window closed before this press and no Tick saw it
			d.push(Gesture{Button: id, Kind: Short, AtMs: b.releaseAt})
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
			d.push(Gesture{Button: id, Kind: Long, AtMs: b.pressAt + long})
			b.st = idle
		} else if !d.doubles {
			// doubles off: the release settles a Short at once, no Tick needed
			d.push(Gesture{Button: id, Kind: Short, AtMs: at})
			b.st = idle
		} else {
			b.st = waiting
			b.releaseAt = at
		}
	case held2:
		if reached(at, b.pressAt, long) {
			d.emitShortLong(id, b, long)
		} else {
			d.push(Gesture{Button: id, Kind: Double, AtMs: at})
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
// every poll or frame.
func (d *Detector) Tick(nowMs uint32) {
	long, double := d.long, d.double
	for i := range d.btn {
		b := &d.btn[i]
		id := uint8(i)
		switch b.st {
		case held:
			if reached(nowMs, b.pressAt, long) {
				d.push(Gesture{Button: id, Kind: Long, AtMs: b.pressAt + long})
				b.st = longDone
			}
		case waiting:
			if reached(nowMs, b.releaseAt, double) {
				d.push(Gesture{Button: id, Kind: Short, AtMs: b.releaseAt})
				b.st = idle
			}
		case held2:
			if reached(nowMs, b.pressAt, long) {
				d.emitShortLong(id, b, long)
				b.st = longDone
			}
		}
	}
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
