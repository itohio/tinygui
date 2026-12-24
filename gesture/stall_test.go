package gesture

import "testing"

// stallPolls is a glitch that spans a stall: the pin reads down for one
// reading, the loop stalls for 50 ms (an OLED push, a flash save), two more
// readings still say down, then the pin is up. Three readings of the glitch in
// all; a debounce that counts readings never confirms it.
var stallPolls = []struct {
	at   uint32
	down uint8
}{{0, 1}, {50, 1}, {51, 1}, {52, 0}, {53, 0}, {54, 0}, {55, 0}}

func TestAStallDoesNotTurnAGlitchIntoAPress(t *testing.T) {
	d := stallDebouncer()
	det := New()
	for _, p := range stallPolls {
		if e, ok := d.Poll(p.down, p.at); ok {
			t.Errorf("poll at %d ms (down=%d): edge %+v from a glitch of three readings", p.at, p.down, e)
			det.Feed(e)
		}
	}
	det.Tick(2000)
	if g, ok := det.Next(); ok {
		t.Errorf("gesture %+v from a glitch of three readings", g)
	}
}

// A press the loop sees as it happens, with a stall inside it, is still a press.
func TestARealPressSurvivesAStall(t *testing.T) {
	d := stallDebouncer()
	var got []Edge
	for _, p := range []struct {
		at   uint32
		down uint8
	}{{0, 1}, {1, 1}, {50, 1}, {51, 1}, {52, 1}, {100, 1}, {101, 0}, {102, 0}, {103, 0}, {104, 0}, {160, 0}} {
		if e, ok := d.Poll(p.down, p.at); ok {
			got = append(got, e)
		}
	}
	if len(got) != 2 || !got[0].Pressed || got[1].Pressed || got[0].AtMs != 0 || got[1].AtMs != 101 {
		t.Errorf("edges %+v, want a press stamped 0 and a release stamped 101", got)
	}
}

// The press starts 900 µs into millisecond 100 (true time 100.9 ms); the loop
// reads a millisecond clock, so the edge is stamped 100. Ticks come every 100 µs of
// true time. The Long must not arrive before 600 ms of true elapsed time.
func TestLongFiresAfterTheFull600msOfTrueTime(t *testing.T) {
	const pressUs = 100_900
	det, feed, tick := longDetector()
	feed(det, pressUs)
	for us := uint32(pressUs); us < pressUs+700_000; us += 100 {
		tick(det, us)
		if g, ok := det.Next(); ok {
			if g.Kind != Long {
				t.Fatalf("gesture %+v, want a Long", g)
			}
			if held := us - pressUs; held < 600_000 {
				t.Errorf("Long after %d µs of true time, want at least 600000", held)
			}
			return
		}
	}
	t.Fatal("no Long within 700 ms")
}

// The default stays what it was: a level counts by the time it held, so a
// stalled loop can still confirm a glitch. Documented here so that nobody reads
// the default as the stall-proof one.
func TestDefaultDebouncerStillConfirmsByTime(t *testing.T) {
	d := NewDebouncer(1, DefaultDebounceMs)
	var edges int
	for _, p := range stallPolls {
		if _, ok := d.Poll(p.down, p.at); ok {
			edges++
		}
	}
	if edges == 0 {
		t.Error("the default debouncer confirmed nothing across the stall; its behaviour changed")
	}
}

// Four readings confirm on the fourth, stamped with the first; three never do.
func TestReadingsConfirmOnTheNthReadingStampedWithTheFirst(t *testing.T) {
	d := NewDebouncer(1, 0, WithReadings(4))
	for i, want := range []bool{false, false, false, true} {
		e, ok := d.Poll(1, 10+uint32(i))
		if ok != want {
			t.Fatalf("reading %d: edge %v, want %v", i+1, ok, want)
		}
		if ok && (e.AtMs != 10 || !e.Pressed) {
			t.Errorf("edge %+v, want a press stamped 10 (the first reading)", e)
		}
	}
	// the release is counted the same way
	for i, want := range []bool{false, false, false, true} {
		e, ok := d.Poll(0, 20+uint32(i))
		if ok != want || ok && (e.Pressed || e.AtMs != 20) {
			t.Fatalf("release reading %d: %+v %v", i+1, e, ok)
		}
	}
}

// A bounce resets the count: 3 down, 1 up, 3 down is no press, then a fourth down is.
func TestAReadingThatDisagreesResetsTheCount(t *testing.T) {
	d := NewDebouncer(1, 0, WithReadings(4))
	for i, down := range []uint8{1, 1, 1, 0, 1, 1, 1} {
		if e, ok := d.Poll(down, uint32(i)); ok {
			t.Fatalf("reading %d: edge %+v from a bouncing pin", i, e)
		}
	}
	if e, ok := d.Poll(1, 7); !ok || !e.Pressed || e.AtMs != 4 {
		t.Errorf("edge %+v %v, want a press stamped 4", e, ok)
	}
}

// Readings and time together: both must be met.
func TestReadingsAndTimeTogether(t *testing.T) {
	d := NewDebouncer(1, 20, WithReadings(3))
	for _, at := range []uint32{0, 1, 2, 19} { // three readings but 19 ms
		if e, ok := d.Poll(1, at); ok {
			t.Fatalf("edge %+v at %d ms: the time is not met", e, at)
		}
	}
	if e, ok := d.Poll(1, 20); !ok || e.AtMs != 0 {
		t.Errorf("edge %+v %v at 20 ms, want a press stamped 0", e, ok)
	}
	d = NewDebouncer(1, 20, WithReadings(3))
	for _, at := range []uint32{0, 30} { // 30 ms but two readings
		if e, ok := d.Poll(1, at); ok {
			t.Fatalf("edge %+v at %d ms: only two readings", e, at)
		}
	}
	if _, ok := d.Poll(1, 31); !ok {
		t.Error("no edge at the third reading after 31 ms")
	}
}

func TestReadingsOfOneAndZeroAreTheDefault(t *testing.T) {
	for _, n := range []int{0, 1, -3} {
		d := NewDebouncer(1, 0, WithReadings(n))
		if e, ok := d.Poll(1, 5); !ok || e.AtMs != 5 {
			t.Errorf("WithReadings(%d): %+v %v at the first reading", n, e, ok)
		}
	}
}

func TestEachButtonCountsItsOwnReadings(t *testing.T) {
	d := NewDebouncer(2, 0, WithReadings(2))
	if _, ok := d.Poll(0b01, 0); ok {
		t.Fatal("edge at the first reading")
	}
	if e, ok := d.Poll(0b11, 1); ok { // button 0: second reading; button 1: first
		if e.Button != 0 || !e.Pressed {
			t.Fatalf("edge %+v, want button 0 pressed", e)
		}
	} else {
		t.Fatal("button 0 did not confirm on its second reading")
	}
	if e, ok := d.Poll(0b11, 2); !ok || e.Button != 1 {
		t.Errorf("edge %+v %v, want button 1 on its second reading", e, ok)
	}
}

// The Detector in microseconds: exact long, Short and Double stamps, and the
// times given in ms are converted.
func TestMicrosDetectorLongIsExact(t *testing.T) {
	d := New(WithMicros())
	d.Feed(Edge{Button: 0, Pressed: true, AtUs: 100_900})
	d.TickUs(700_899)
	if g, ok := d.Next(); ok {
		t.Fatalf("gesture %+v 1 µs before 600 ms", g)
	}
	d.TickUs(700_900)
	g, ok := d.Next()
	if !ok || g != (Gesture{Button: 0, Kind: Long, AtMs: 700, AtUs: 700_900}) {
		t.Errorf("gesture %+v %v, want a Long stamped 700900 µs", g, ok)
	}
}

func TestMicrosDetectorShortAndDouble(t *testing.T) {
	d := New(WithMicros(), WithLongUs(500_000), WithDoubleUs(200_000))
	d.Feed(Edge{Button: 0, Pressed: true, AtUs: 1_000_000})
	d.Feed(Edge{Button: 0, Pressed: false, AtUs: 1_050_500})
	d.TickUs(1_250_499)
	if g, ok := d.Next(); ok {
		t.Fatalf("gesture %+v before the double window closed", g)
	}
	d.TickUs(1_250_500)
	if g, ok := d.Next(); !ok || g.Kind != Short || g.AtUs != 1_050_500 {
		t.Errorf("gesture %+v %v, want a Short at the release", g, ok)
	}
	d.Feed(Edge{Button: 1, Pressed: true, AtUs: 2_000_000})
	d.Feed(Edge{Button: 1, Pressed: false, AtUs: 2_010_000})
	d.Feed(Edge{Button: 1, Pressed: true, AtUs: 2_100_000})
	d.Feed(Edge{Button: 1, Pressed: false, AtUs: 2_110_000})
	if g, ok := d.Next(); !ok || g.Kind != Double || g.AtUs != 2_110_000 || g.AtMs != 2110 {
		t.Errorf("gesture %+v %v, want a Double stamped 2110000 µs", g, ok)
	}
}

func TestMicrosDetectorTakesMsOptionsAsMs(t *testing.T) {
	d := New(WithMicros(), WithLongMs(800), WithDoubleMs(250))
	if d.long != 800_000 || d.double != 250_000 {
		t.Errorf("long %d double %d, want 800000 and 250000 µs", d.long, d.double)
	}
	d = New(WithMicros())
	if d.long != DefaultLongMs*1000 || d.double != DefaultDoubleMs*1000 {
		t.Errorf("defaults %d, %d µs", d.long, d.double)
	}
	d = New(WithLongUs(1500), WithLongMs(2)) // the last wins, and still µs
	if !d.us || d.long != 2000 {
		t.Errorf("us %v long %d, want µs mode and 2000", d.us, d.long)
	}
	d = New(WithLongMs(2), WithLongUs(1500))
	if d.long != 1500 {
		t.Errorf("long %d, want 1500", d.long)
	}
}

func TestMicrosTimesAreClamped(t *testing.T) {
	d := New(WithMicros(), WithLongUs(0), WithDoubleUs(1<<31+5))
	if d.long != 1 || d.double != maxTime {
		t.Errorf("long %d double %d, want 1 and %d", d.long, d.double, maxTime)
	}
	d = New(WithMicros(), WithLongMs(4_000_000_000))
	if d.long != maxMsAsUs*1000 {
		t.Errorf("long %d, want the largest ms that fits µs", d.long)
	}
}

func TestMicrosClockWrap(t *testing.T) {
	d := New(WithMicros())
	start := uint32(1<<32 - 300_000) // the press 300 ms before the wrap
	d.Feed(Edge{Button: 0, Pressed: true, AtUs: start})
	d.TickUs(start + 599_999)
	if _, ok := d.Next(); ok {
		t.Fatal("Long early across the wrap")
	}
	d.TickUs(start + 600_000)
	if g, ok := d.Next(); !ok || g.Kind != Long || g.AtUs != start+600_000 {
		t.Errorf("gesture %+v %v across the wrap", g, ok)
	}
}

func TestAWrongUnitPanicsAtTheFirstCall(t *testing.T) {
	cases := map[string]func(){
		"Tick on µs":      func() { New(WithMicros()).Tick(1) },
		"TickUs on ms":    func() { New().TickUs(1) },
		"Poll on µs":      func() { NewDebouncer(1, 0, WithPollMicros()).Poll(0, 1) },
		"PollUs on ms":    func() { NewDebouncer(1, 0).PollUs(0, 1) },
		"WithLongUs → us": func() { New(WithLongUs(5)).Tick(1) },
	}
	for name, f := range cases {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s: no panic", name)
				}
			}()
			f()
		}()
	}
}

// The Debouncer in microseconds feeds the Detector in microseconds: the press
// is stamped with the first reading's µs and the long fires 600 ms after it.
func TestMicrosDebouncerIntoMicrosDetector(t *testing.T) {
	d := NewDebouncer(1, 20, WithPollMicros(), WithReadings(4))
	det := New(WithMicros())
	press := uint32(0)
	for us := uint32(100_900); us < 140_000; us += 1000 {
		if e, ok := d.PollUs(1, us); ok {
			if !e.Pressed || e.AtUs != 100_900 || e.AtMs != 100 {
				t.Fatalf("edge %+v, want a press stamped 100900 µs", e)
			}
			det.Feed(e)
			press = e.AtUs
			break
		}
	}
	if press == 0 {
		t.Fatal("no press edge")
	}
	for us := uint32(140_000); us < 800_000; us += 250 {
		det.TickUs(us)
		if g, ok := det.Next(); ok {
			if g.Kind != Long || g.AtUs != 700_900 || us < 700_900 {
				t.Fatalf("gesture %+v at %d µs, want a Long stamped 700900 at or after it", g, us)
			}
			return
		}
	}
	t.Fatal("no Long")
}

func TestMicrosAndReadingsAllocateNothing(t *testing.T) {
	d := NewDebouncer(2, 20, WithPollMicros(), WithReadings(4))
	det := New(WithMicros())
	var now uint32
	cycle := func() {
		now += 1000
		down := uint8(now / 100_000 % 2)
		if e, ok := d.PollUs(down, now); ok {
			det.Feed(e)
		}
		det.TickUs(now)
		det.Next()
	}
	if n := testing.AllocsPerRun(2000, cycle); n != 0 {
		t.Errorf("%v allocations per reading", n)
	}
	d2 := NewDebouncer(2, 20, WithReadings(4))
	det2 := New()
	now = 0
	cycle2 := func() {
		now++
		if e, ok := d2.Poll(uint8(now/100%2), now); ok {
			det2.Feed(e)
		}
		det2.Tick(now)
		det2.Next()
	}
	if n := testing.AllocsPerRun(2000, cycle2); n != 0 {
		t.Errorf("%v allocations per reading (ms, WithReadings)", n)
	}
}
