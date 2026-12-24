package gesture

import (
	"testing"
)

// The cases below are EasyRobot's panel Buttons cases (drivers/panel/buttons_test.go),
// with the five pins replaced by a bit mask: bit i set is button i pressed.
const (
	menu, exit, down, confirm, up = 0, 1, 2, 3, 4
	keyCount                      = 5
)

type keys uint8

func (k *keys) set(b int, pressed bool) {
	if pressed {
		*k |= 1 << b
	} else {
		*k &^= 1 << b
	}
}

// run polls every ms from from to to inclusive and returns the edges with the
// time of each poll.
func run(d *Debouncer, k *keys, from, to uint32) (edges []Edge, at []uint32) {
	for now := from; now <= to; now++ {
		if e, ok := d.Poll(uint8(*k), now); ok {
			edges = append(edges, e)
			at = append(at, now)
		}
	}
	return
}

func TestDebouncerBounceUnder20msGivesNoEdge(t *testing.T) {
	d, k := NewDebouncer(keyCount, DefaultDebounceMs), new(keys)
	run(d, k, 0, 9)
	k.set(confirm, true)
	run(d, k, 10, 28) // pressed for 19 polls, 10..28
	k.set(confirm, false)
	if es, _ := run(d, k, 29, 200); len(es) != 0 {
		t.Fatalf("a 19 ms bounce gave edges %v, want none", es)
	}
	// Chatter: pressed and released alternate every 5 ms for 100 ms, then rests released.
	for now := uint32(200); now < 300; now++ {
		k.set(up, (now/5)%2 == 1)
		if e, ok := d.Poll(uint8(*k), now); ok {
			t.Fatalf("chatter gave %v at %d ms, want none", e, now)
		}
	}
	k.set(up, false)
	if es, _ := run(d, k, 300, 400); len(es) != 0 {
		t.Fatalf("after the chatter, edges %v, want none", es)
	}
}

func TestDebouncerHeldPressIsOnePressThenOneRelease(t *testing.T) {
	d, k := NewDebouncer(keyCount, DefaultDebounceMs), new(keys)
	run(d, k, 0, 9)
	k.set(menu, true)
	es, at := run(d, k, 10, 2000) // held for two seconds
	if len(es) != 1 || es[0] != (Edge{Button: menu, Pressed: true, AtMs: 10}) {
		t.Fatalf("held press gave %v, want exactly one press of button 0 at 10", es)
	}
	if at[0] != 30 {
		t.Fatalf("press returned at %d ms, want 30 (pressed since 10 ms, held 20 ms)", at[0])
	}
	k.set(menu, false)
	es, at = run(d, k, 2001, 2100)
	if len(es) != 1 || es[0] != (Edge{Button: menu, Pressed: false, AtMs: 2001}) || at[0] != 2021 {
		t.Fatalf("release gave %v at %v, want one release at 2001 returned at 2021", es, at)
	}
}

func TestDebouncerTwoButtonsInTurnGiveFourEdgesInOrder(t *testing.T) {
	d, k := NewDebouncer(keyCount, DefaultDebounceMs), new(keys)
	run(d, k, 0, 9)
	k.set(down, true)
	es, _ := run(d, k, 10, 100)
	k.set(down, false)
	more, _ := run(d, k, 101, 150)
	k.set(exit, true)
	more2, _ := run(d, k, 151, 250)
	k.set(exit, false)
	more3, _ := run(d, k, 251, 300)
	got := append(append(append(es, more...), more2...), more3...)
	want := []Edge{{Button: down, Pressed: true, AtMs: 10}, {Button: down, Pressed: false, AtMs: 101}, {Button: exit, Pressed: true, AtMs: 151}, {Button: exit, Pressed: false, AtMs: 251}}
	if len(got) != len(want) {
		t.Fatalf("edges %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("edge %d = %v, want %v (all %v)", i, got[i], want[i], got)
		}
	}
}

// Two buttons that become stable on the same poll give one edge per call, the
// lower-numbered button first, and none is lost.
func TestDebouncerSimultaneousPressesGiveOneEdgePerPoll(t *testing.T) {
	d, k := NewDebouncer(keyCount, DefaultDebounceMs), new(keys)
	run(d, k, 0, 9)
	k.set(up, true)
	k.set(menu, true)
	es, at := run(d, k, 10, 100)
	want := []Edge{{Button: menu, Pressed: true, AtMs: 10}, {Button: up, Pressed: true, AtMs: 10}}
	if len(es) != 2 || es[0] != want[0] || es[1] != want[1] || at[1] != at[0]+1 {
		t.Fatalf("edges %v at %v, want %v on consecutive polls", es, at, want)
	}
}

func TestDebouncerEveryButtonIsItsOwnBit(t *testing.T) {
	for b := 0; b < keyCount; b++ {
		d, k := NewDebouncer(keyCount, DefaultDebounceMs), new(keys)
		run(d, k, 0, 9)
		k.set(b, true)
		es, _ := run(d, k, 10, 60)
		if len(es) != 1 || es[0] != (Edge{Button: uint8(b), Pressed: true, AtMs: 10}) {
			t.Fatalf("button %d pressed gave %v, want one press of it at 10", b, es)
		}
	}
}

func TestDebouncerIgnoresBitsAboveTheButtonCount(t *testing.T) {
	d := NewDebouncer(2, DefaultDebounceMs)
	for now := uint32(0); now < 100; now++ {
		if e, ok := d.Poll(0b1111_1100, now); ok {
			t.Fatalf("a bit above the count gave %v at %d", e, now)
		}
	}
}

func TestDebouncerClockWrapDoesNotFakeAPress(t *testing.T) {
	d, k := NewDebouncer(keyCount, DefaultDebounceMs), new(keys)
	start := ^uint32(0) - 5 // the ms counter wraps 6 polls later
	for now := start; now != start+10; now++ {
		d.Poll(uint8(*k), now)
	}
	k.set(confirm, true)
	var es []Edge
	for now := start + 10; now != start+60; now++ {
		if e, ok := d.Poll(uint8(*k), now); ok {
			es = append(es, e)
		}
	}
	if len(es) != 1 || es[0] != (Edge{Button: confirm, Pressed: true, AtMs: start + 10}) {
		t.Fatalf("press across the wrap gave %v, want one press of button 3 at %d", es, start+10)
	}
}

func TestDebouncerPollZeroAlloc(t *testing.T) {
	d, k := NewDebouncer(keyCount, DefaultDebounceMs), new(keys)
	now := uint32(0)
	if n := testing.AllocsPerRun(1000, func() {
		k.set(menu, now%200 >= 100) // a press and release every 200 ms
		d.Poll(uint8(*k), now)
		now++
	}); n != 0 {
		t.Fatalf("Poll allocates %v times per call, want 0", n)
	}
}

// An edge carries the ms at which its level changed, not the ms of the poll
// that returned it: a poll that comes late (a refresh's SPI streaming does not
// poll) must not make the press or the release later than it was seen.
func TestDebouncerEdgesCarryTheChangeTime(t *testing.T) {
	d, k := NewDebouncer(keyCount, DefaultDebounceMs), new(keys)
	run(d, k, 0, 9)
	k.set(menu, true)
	d.Poll(uint8(*k), 10)           // the level change is seen at 10
	e, ok := d.Poll(uint8(*k), 300) // the next poll comes 290 ms late
	if !ok || e != (Edge{Button: menu, Pressed: true, AtMs: 10}) {
		t.Fatalf("late poll gave %v, %v, want a press at 10", e, ok)
	}
	k.set(menu, false)
	d.Poll(uint8(*k), 400) // the release is seen at 400
	e, ok = d.Poll(uint8(*k), 650)
	if !ok || e != (Edge{Button: menu, Pressed: false, AtMs: 400}) {
		t.Fatalf("late poll gave %v, %v, want a release at 400", e, ok)
	}
}

func TestDebounceTimeZeroCountsAtOnce(t *testing.T) {
	d := NewDebouncer(1, 0)
	e, ok := d.Poll(1, 5)
	if !ok || e != (Edge{Button: 0, Pressed: true, AtMs: 5}) {
		t.Fatalf("a 0 ms debounce gave %v, %v, want a press at 5", e, ok)
	}
}

func TestNewDebouncerPanicsAtSetupOnAWrongCount(t *testing.T) {
	for _, n := range []int{0, -1, MaxButtons + 1} {
		func() {
			defer func() {
				msg, _ := recover().(string)
				if msg == "" || !contains(msg, "want 1..8") {
					t.Fatalf("NewDebouncer(%d): panic %q, want a message with the range 1..8", n, msg)
				}
			}()
			NewDebouncer(n, DefaultDebounceMs)
		}()
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

// feed polls once per period ms from t0 for ms ms with the button pressed or
// not, feeding each edge to det and ticking it, and returns the gestures with
// the time of the poll that produced each, and the time reached.
func feed(d *Debouncer, det *Detector, t0 uint32, pressed bool, ms, period uint32) (gs []Gesture, at []uint32, end uint32) {
	t := t0
	var level uint8
	if pressed {
		level = 1
	}
	for range ms / period {
		t += period
		if e, ok := d.Poll(level, t); ok {
			det.Feed(e)
		}
		det.Tick(t)
		for {
			g, ok := det.Next()
			if !ok {
				break
			}
			gs, at = append(gs, g), append(at, t)
		}
	}
	return gs, at, t
}

// The lofi pedal's Button cases (internal/input/button_test.go), run on a
// Debouncer feeding a Detector without double click: the same short, long and
// bounce behaviour, so the pedal can drop its own Button.
func TestDebouncerWithDetectorReplaysThePedalButton(t *testing.T) {
	newPair := func() (*Debouncer, *Detector) {
		return NewDebouncer(1, DefaultDebounceMs), New(WithoutDouble())
	}
	t.Run("short press", func(t *testing.T) {
		d, det := newPair()
		gs, _, t1 := feed(d, det, 0, true, 200, 10)
		more, _, _ := feed(d, det, t1, false, 100, 10)
		gs = append(gs, more...)
		if len(gs) != 1 || gs[0].Kind != Short {
			t.Fatalf("a 200 ms press gave %v, want one Short", gs)
		}
	})
	t.Run("long press fires once and no short follows", func(t *testing.T) {
		d, det := newPair()
		gs, _, t1 := feed(d, det, 0, true, 900, 10)
		more, _, _ := feed(d, det, t1, false, 100, 10)
		gs = append(gs, more...)
		if len(gs) != 1 || gs[0].Kind != Long {
			t.Fatalf("a 900 ms hold gave %v, want exactly one Long", gs)
		}
	})
	t.Run("bounce is not a press", func(t *testing.T) {
		d, det := newPair()
		var gs []Gesture
		for i := range 100 {
			var level uint8
			if i%2 == 0 {
				level = 1
			}
			now := uint32(i+1) * 10
			if e, ok := d.Poll(level, now); ok {
				det.Feed(e)
			}
			det.Tick(now)
			for g, ok := det.Next(); ok; g, ok = det.Next() {
				gs = append(gs, g)
			}
		}
		if len(gs) != 0 {
			t.Fatalf("bouncing contact gave %v", gs)
		}
	})
	t.Run("long fires at the first poll 600 ms after the first reading, at any period", func(t *testing.T) {
		for _, period := range []uint32{1, 2, 10} {
			d, det := newPair()
			gs, at, _ := feed(d, det, 0, true, 2000, period)
			first := period // the first poll that reads the press
			want := first
			for want-first < DefaultLongMs {
				want += period
			}
			if len(gs) != 1 || gs[0].Kind != Long || at[0] != want {
				t.Errorf("period %d ms: gestures %v at %v, want one Long at %d (first reading %d + 600 ms)", period, gs, at, want, first)
			}
		}
	})
	t.Run("a short press at a 1 ms period is one Short", func(t *testing.T) {
		d, det := newPair()
		gs, _, t1 := feed(d, det, 0, true, 200, 1)
		more, _, _ := feed(d, det, t1, false, 100, 1)
		gs = append(gs, more...)
		if len(gs) != 1 || gs[0].Kind != Short {
			t.Fatalf("got %v, want one Short", gs)
		}
	})
}
