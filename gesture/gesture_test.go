package gesture_test

import (
	"testing"

	"github.com/itohio/tinygui/gesture"
	"github.com/itohio/tinygui/internal/check"
)

// press and release feed one debounced edge each.
func press(d *gesture.Detector, button uint8, at uint32) {
	d.Feed(gesture.Edge{Button: button, Pressed: true, AtMs: at})
}

func release(d *gesture.Detector, button uint8, at uint32) {
	d.Feed(gesture.Edge{Button: button, Pressed: false, AtMs: at})
}

// drain polls Next until it reports nothing.
func drain(d *gesture.Detector) []gesture.Gesture {
	var out []gesture.Gesture
	for {
		g, ok := d.Next()
		if !ok {
			return out
		}
		out = append(out, g)
	}
}

func g(button uint8, k gesture.Kind, at uint32) gesture.Gesture {
	return gesture.Gesture{Button: button, Kind: k, AtMs: at}
}

// A press and release under LongMs, left alone for DoubleMs, is one Short
// at the release time, emitted only once Tick passes the double window.
func TestShortWaitsOutTheDoubleWindow(t *testing.T) {
	d := gesture.New(gesture.Config{})
	press(d, 0, 1000)
	release(d, 0, 1100)
	check.Equal(t, 0, len(drain(d)), "nothing at the release: a double may follow")
	d.Tick(1100 + 299)
	check.Equal(t, 0, len(drain(d)), "one ms before the window closes")
	d.Tick(1100 + 300)
	check.Equal(t, []gesture.Gesture{g(0, gesture.Short, 1100)}, drain(d))
	d.Tick(5000)
	check.Equal(t, 0, len(drain(d)), "a Short is emitted once")
}

// Long fires from Tick while the button is still held, at press + LongMs
// whatever the Tick time, and the release then emits nothing.
func TestLongFiresWhileHeldAndReleaseIsSilent(t *testing.T) {
	d := gesture.New(gesture.Config{})
	press(d, 0, 1000)
	d.Tick(1599)
	check.Equal(t, 0, len(drain(d)), "held 599 ms")
	d.Tick(1750) // a late Tick still stamps the moment the threshold passed
	check.Equal(t, []gesture.Gesture{g(0, gesture.Long, 1600)}, drain(d))
	d.Tick(2000)
	check.Equal(t, 0, len(drain(d)), "a hold fires Long once")
	release(d, 0, 2500)
	d.Tick(2500)
	d.Tick(9000)
	check.Equal(t, 0, len(drain(d)), "no Short after a Long")
}

// A release at or past LongMs that no Tick saw first is still a Long, not a
// Short, and is not repeated by a later Tick.
func TestLongReleasedBeforeAnyTickStillLong(t *testing.T) {
	d := gesture.New(gesture.Config{})
	press(d, 0, 1000)
	release(d, 0, 1700)
	check.Equal(t, []gesture.Gesture{g(0, gesture.Long, 1600)}, drain(d))
	d.Tick(9000)
	check.Equal(t, 0, len(drain(d)))
}

// A second press within DoubleMs of the first release is a Double, stamped
// with the second release, and nothing else follows.
func TestDouble(t *testing.T) {
	d := gesture.New(gesture.Config{})
	press(d, 0, 1000)
	release(d, 0, 1100)
	press(d, 0, 1250)
	check.Equal(t, 0, len(drain(d)), "a Double completes on the second release")
	release(d, 0, 1330)
	check.Equal(t, []gesture.Gesture{g(0, gesture.Double, 1330)}, drain(d))
	d.Tick(9000)
	check.Equal(t, 0, len(drain(d)), "no Short from the first press")
}

// The window is strict: a second press at exactly DoubleMs after the
// release is too late (Tick would already have flushed the Short), one ms
// earlier is a Double.
func TestDoubleWindowBoundary(t *testing.T) {
	d := gesture.New(gesture.Config{})
	press(d, 0, 1000)
	release(d, 0, 1100)
	press(d, 0, 1100+299)
	release(d, 0, 1100+299+40)
	check.Equal(t, []gesture.Gesture{g(0, gesture.Double, 1100+299+40)}, drain(d), "299 ms after: Double")

	press(d, 0, 5000)
	release(d, 0, 5100)
	press(d, 0, 5100+300) // no Tick between: the late press flushes the Short itself
	release(d, 0, 5100+300+40)
	check.Equal(t, []gesture.Gesture{g(0, gesture.Short, 5100)}, drain(d), "300 ms after: Short, then a new press")
	d.Tick(5100 + 300 + 40 + 300)
	check.Equal(t, []gesture.Gesture{g(0, gesture.Short, 5100+300+40)}, drain(d), "the second press is its own Short")
}

// A second press held to LongMs: the first press is a Short, the hold a
// Long, in that order; the release is silent.
func TestSecondPressHeldIsShortThenLong(t *testing.T) {
	d := gesture.New(gesture.Config{})
	press(d, 0, 1000)
	release(d, 0, 1100)
	press(d, 0, 1250)
	d.Tick(1250 + 599)
	check.Equal(t, 0, len(drain(d)), "the second press is not long yet")
	d.Tick(1250 + 650)
	check.Equal(t, []gesture.Gesture{g(0, gesture.Short, 1100), g(0, gesture.Long, 1250+600)}, drain(d))
	release(d, 0, 3000)
	d.Tick(9000)
	check.Equal(t, 0, len(drain(d)), "release after the Long is silent")

	// released at LongMs before any Tick: the same pair
	press(d, 0, 10000)
	release(d, 0, 10100)
	press(d, 0, 10250)
	release(d, 0, 10250+700)
	check.Equal(t, []gesture.Gesture{g(0, gesture.Short, 10100), g(0, gesture.Long, 10250+600)}, drain(d))
}

// Buttons keep separate state: one held to Long while another double-clicks
// and a third is short.
func TestButtonsAreIndependent(t *testing.T) {
	d := gesture.New(gesture.Config{})
	press(d, 0, 1000) // held
	press(d, 1, 1100)
	release(d, 1, 1200)
	press(d, 1, 1300)
	release(d, 1, 1380) // button 1 Double at 1380
	press(d, 4, 1400)
	release(d, 4, 1450) // button 4 Short at 1450 (emitted at 1750)
	d.Tick(1500)
	check.Equal(t, []gesture.Gesture{g(1, gesture.Double, 1380)}, drain(d))
	d.Tick(1600)
	check.Equal(t, []gesture.Gesture{g(0, gesture.Long, 1600)}, drain(d))
	d.Tick(1750)
	check.Equal(t, []gesture.Gesture{g(4, gesture.Short, 1450)}, drain(d))
	release(d, 0, 2000)
	d.Tick(3000)
	check.Equal(t, 0, len(drain(d)))
}

// All comparisons are by uint32 subtraction: the same sequences work when
// the millisecond clock wraps in the middle of them.
func TestClockWrap(t *testing.T) {
	near := uint32(0xFFFFFF00) // 256 ms before the wrap (a variable: constants would not wrap)

	d := gesture.New(gesture.Config{})
	press(d, 0, near)
	d.Tick(near + 100) // before the wrap: the threshold is already past the wrap, still not reached
	check.Equal(t, 0, len(drain(d)), "held 100 ms, clock not wrapped yet")
	d.Tick(near + 599)
	check.Equal(t, 0, len(drain(d)), "held 599 ms, clock now wrapped")
	d.Tick(near + 600)
	check.Equal(t, []gesture.Gesture{g(0, gesture.Long, near+600)}, drain(d), "Long across the wrap")
	release(d, 0, near+900)

	press(d, 1, near+1000)
	release(d, 1, near+1100)
	d.Tick(near + 1100 + 299)
	check.Equal(t, 0, len(drain(d)))
	d.Tick(near + 1100 + 300)
	check.Equal(t, []gesture.Gesture{g(1, gesture.Short, near+1100)}, drain(d), "Short across the wrap")

	press(d, 2, near+2000)
	release(d, 2, near+2050)
	press(d, 2, near+2200)
	release(d, 2, near+2260)
	check.Equal(t, []gesture.Gesture{g(2, gesture.Double, near+2260)}, drain(d), "Double across the wrap")

	// released before the wrap, window closes after it
	press(d, 4, near+10)
	release(d, 4, near+50)
	d.Tick(near + 100)
	check.Equal(t, 0, len(drain(d)), "window still open, clock not wrapped yet")
	d.Tick(near + 50 + 300)
	check.Equal(t, []gesture.Gesture{g(4, gesture.Short, near+50)}, drain(d), "Short whose window ends past the wrap")

	// a Tick stamped before the press (poll jitter at the wrap) is not a hold
	press(d, 3, near+5000)
	d.Tick(near + 4990)
	check.Equal(t, 0, len(drain(d)), "a Tick behind the press is not 2^32 ms of holding")
}

// An id at or past MaxButtons is ignored by Feed and affects nothing else.
func TestOutOfRangeButtonIgnored(t *testing.T) {
	d := gesture.New(gesture.Config{})
	for _, b := range []uint8{gesture.MaxButtons, gesture.MaxButtons + 1, 255} {
		press(d, b, 1000)
		d.Tick(2000)
		release(d, b, 2100)
		d.Tick(5000)
	}
	check.Equal(t, 0, len(drain(d)))
	press(d, gesture.MaxButtons-1, 100) // the last valid id works
	release(d, gesture.MaxButtons-1, 150)
	d.Tick(500)
	check.Equal(t, []gesture.Gesture{g(gesture.MaxButtons-1, gesture.Short, 150)}, drain(d))
}

// Repeated or stray edges (a lost release, a release with no press) do not
// make gestures or corrupt the state.
func TestStrayEdgesAreIgnored(t *testing.T) {
	d := gesture.New(gesture.Config{})
	release(d, 0, 900) // release with no press
	press(d, 0, 1000)
	press(d, 0, 1010) // press while held
	release(d, 0, 1100)
	release(d, 0, 1110) // release while waiting
	d.Tick(2000)
	check.Equal(t, []gesture.Gesture{g(0, gesture.Short, 1100)}, drain(d))
}

// The output queue is a fixed ring of QueueLen entries: when it overflows
// the oldest gesture is dropped, the newest QueueLen stay, in order.
func TestQueueOverflowDropsOldest(t *testing.T) {
	d := gesture.New(gesture.Config{})
	total := gesture.QueueLen + 3
	for i := range total {
		at := uint32(1000 * (i + 1))
		press(d, 0, at)
		release(d, 0, at+50)
		d.Tick(at + 50 + 300)
	}
	var want []gesture.Gesture
	for i := total - gesture.QueueLen; i < total; i++ {
		want = append(want, g(0, gesture.Short, uint32(1000*(i+1))+50))
	}
	check.Equal(t, want, drain(d), "the oldest 3 are gone")
	check.Equal(t, 0, len(drain(d)))
}

// Next returns one gesture per call, oldest first.
func TestNextReturnsOneAtATime(t *testing.T) {
	d := gesture.New(gesture.Config{})
	press(d, 0, 1000)
	release(d, 0, 1050)
	press(d, 1, 1000)
	release(d, 1, 1060)
	d.Tick(1400)
	a, ok := d.Next()
	check.True(t, ok)
	check.Equal(t, g(0, gesture.Short, 1050), a)
	b, ok := d.Next()
	check.True(t, ok)
	check.Equal(t, g(1, gesture.Short, 1060), b)
	_, ok = d.Next()
	check.True(t, !ok)
}

// Config times replace the defaults (600 / 300); zero means the default.
func TestConfig(t *testing.T) {
	d := gesture.New(gesture.Config{LongMs: 1000, DoubleMs: 100})
	press(d, 0, 0)
	d.Tick(999)
	check.Equal(t, 0, len(drain(d)))
	d.Tick(1000)
	check.Equal(t, []gesture.Gesture{g(0, gesture.Long, 1000)}, drain(d))
	release(d, 0, 1200)

	press(d, 1, 2000)
	release(d, 1, 2050)
	d.Tick(2149)
	check.Equal(t, 0, len(drain(d)))
	d.Tick(2150)
	check.Equal(t, []gesture.Gesture{g(1, gesture.Short, 2050)}, drain(d))

	// only one field set: the other keeps its default
	d = gesture.New(gesture.Config{DoubleMs: 100})
	press(d, 0, 0)
	d.Tick(599)
	check.Equal(t, 0, len(drain(d)))
	d.Tick(600)
	check.Equal(t, []gesture.Gesture{g(0, gesture.Long, 600)}, drain(d))
}

// The zero Detector works with the default times.
func TestZeroValueUsesDefaults(t *testing.T) {
	var d gesture.Detector
	press(&d, 0, 100)
	d.Tick(700)
	check.Equal(t, []gesture.Gesture{g(0, gesture.Long, 700)}, drain(&d))
}

func TestKindString(t *testing.T) {
	check.Equal(t, "short", gesture.Short.String())
	check.Equal(t, "long", gesture.Long.String())
	check.Equal(t, "double", gesture.Double.String())
}

// Feed, Tick and Next allocate nothing: one cycle of every gesture, with the
// queue drained, run many times.
func TestNoAllocations(t *testing.T) {
	d := gesture.New(gesture.Config{})
	now := uint32(0xFFFFF000) // runs across the clock wrap too
	cycle := func() {
		// short
		d.Feed(gesture.Edge{Button: 0, Pressed: true, AtMs: now})
		d.Feed(gesture.Edge{Button: 0, Pressed: false, AtMs: now + 50})
		d.Tick(now + 400)
		d.Next()
		// double
		d.Feed(gesture.Edge{Button: 1, Pressed: true, AtMs: now + 500})
		d.Feed(gesture.Edge{Button: 1, Pressed: false, AtMs: now + 550})
		d.Feed(gesture.Edge{Button: 1, Pressed: true, AtMs: now + 650})
		d.Feed(gesture.Edge{Button: 1, Pressed: false, AtMs: now + 700})
		d.Next()
		// long, then a second-press long
		d.Feed(gesture.Edge{Button: 2, Pressed: true, AtMs: now + 800})
		d.Tick(now + 1500)
		d.Feed(gesture.Edge{Button: 2, Pressed: false, AtMs: now + 1600})
		d.Feed(gesture.Edge{Button: 3, Pressed: true, AtMs: now + 1700})
		d.Feed(gesture.Edge{Button: 3, Pressed: false, AtMs: now + 1750})
		d.Feed(gesture.Edge{Button: 3, Pressed: true, AtMs: now + 1800})
		d.Tick(now + 2500)
		d.Feed(gesture.Edge{Button: 3, Pressed: false, AtMs: now + 2600})
		d.Feed(gesture.Edge{Button: 200, Pressed: true, AtMs: now}) // ignored id
		for {
			if _, ok := d.Next(); !ok {
				break
			}
		}
		now += 3000
	}
	check.Zero(t, testing.AllocsPerRun(200, cycle), "allocations per cycle of Feed, Tick and Next")
}
