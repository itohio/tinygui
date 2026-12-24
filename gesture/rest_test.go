package gesture

import (
	"fmt"
	"reflect"
	"testing"
)

// These tests pin what a Debouncer and a Detector do when nothing changes, and that a long rest changes nothing about the
// press that follows it. They hold for any way of making the rest cheap.

// pipeline is what a loop does on each pass: poll, feed the edge, tick, drain.
type pipeline struct {
	deb  *Debouncer
	det  *Detector
	us   bool   // the microsecond clock
	step uint32 // clock units between two passes
}

// outcome is one edge or one gesture, and the pass (counted from the start of the run) that produced it.
type outcome struct {
	pass int
	edge *Edge
	g    *Gesture
}

func (o outcome) String() string {
	if o.edge != nil {
		return fmt.Sprintf("pass %d edge %+v", o.pass, *o.edge)
	}
	return fmt.Sprintf("pass %d gesture %+v", o.pass, *o.g)
}

func (p *pipeline) pass(down uint8, now uint32) (e *Edge, gs []Gesture) {
	var edge Edge
	var ok bool
	if p.us {
		edge, ok = p.deb.PollUs(down, now)
	} else {
		edge, ok = p.deb.Poll(down, now)
	}
	if ok {
		p.det.Feed(edge)
		e = &edge
	}
	if p.us {
		p.det.TickUs(now)
	} else {
		p.det.Tick(now)
	}
	for g, more := p.det.Next(); more; g, more = p.det.Next() {
		gs = append(gs, g)
	}
	return e, gs
}

// script is a scenario: runs of passes, each run with the buttons that are down during it.
type script []struct {
	passes int
	down   uint8
}

// play runs s from clock start and returns what came out, and the clock after it.
func (p *pipeline) play(s script, start uint32) (out []outcome, end uint32) {
	now, idx := start, 0
	for _, seg := range s {
		for range seg.passes {
			e, gs := p.pass(seg.down, now)
			if e != nil {
				out = append(out, outcome{pass: idx, edge: e})
			}
			for _, g := range gs {
				g := g
				out = append(out, outcome{pass: idx, g: &g})
			}
			now += p.step
			idx++
		}
	}
	return out, now
}

// rest is play of n passes with nothing down.
func (p *pipeline) rest(n int, start uint32) (out []outcome, end uint32) {
	return p.play(script{{n, 0}}, start)
}

type restConfig struct {
	name   string
	make   func() *pipeline
	script script
	want   []Kind // the gestures the script produces, in order
}

func restConfigs() []restConfig {
	return []restConfig{
		{
			// the pedal: one button, four readings, microseconds, no double click
			name: "pedal",
			make: func() *pipeline {
				return &pipeline{
					deb: NewDebouncer(1, 0, WithReadings(4), WithPollMicros()),
					det: New(WithLongUs(600000), WithoutDouble()),
					us:  true, step: 1000,
				}
			},
			script: script{
				{20, 0}, {2, 1}, {30, 0}, // a two-reading glitch: nothing
				{700, 1}, {40, 0}, // a hold past 600 ms: one Long
				{60, 1}, {40, 0}, // a short press: one Short
				{300, 0},
			},
			want: []Kind{Long, Short},
		},
		{
			// three buttons on the millisecond clock with double click
			name: "pad3",
			make: func() *pipeline {
				return &pipeline{deb: NewDebouncer(3, 20), det: New(), step: 1}
			},
			script: script{
				{50, 0},
				{60, 1}, {400, 0}, // button 0, short: a Short after the double window
				{60, 2}, {60, 0}, {60, 2}, {60, 0}, {400, 0}, // button 1 twice: a Double
				{700, 4}, {50, 0}, // button 2 held: a Long
				{300, 0},
			},
			want: []Kind{Short, Double, Long},
		},
	}
}

func kinds(out []outcome) (ks []Kind) {
	for _, o := range out {
		if o.g != nil {
			ks = append(ks, o.g.Kind)
		}
	}
	return ks
}

// Nothing changes, nothing comes out: no edge and no gesture, however many passes, from the start and after presses settled.
func TestNothingComesOutWhileNothingChanges(t *testing.T) {
	for _, c := range restConfigs() {
		t.Run(c.name, func(t *testing.T) {
			p := c.make()
			out, now := p.rest(5000, 0)
			if len(out) != 0 {
				t.Fatalf("a fresh pipeline at rest produced %d outcomes, first %v", len(out), out[0])
			}
			played, now := p.play(c.script, now)
			if got := kinds(played); !reflect.DeepEqual(got, c.want) {
				t.Fatalf("the script produced %v, want %v: the test would pass without meaning", got, c.want)
			}
			out, _ = p.rest(5000, now)
			if len(out) != 0 {
				t.Fatalf("a pipeline at rest after the script produced %d outcomes, first %v", len(out), out[0])
			}
		})
	}
}

// A press that comes after a long rest is read exactly as one that comes at once: the same edges and gestures on the same
// passes with the same times. A rest of any length, one that saturates a counter included, is the same as none.
func TestAPressAfterALongRestIsReadAsWithoutIt(t *testing.T) {
	const start = 1 << 20
	for _, c := range restConfigs() {
		for _, n := range []int{0, 1, 3, 255, 256, 257, 1000, 20000} {
			p := c.make()
			out, now := p.rest(n, start)
			if len(out) != 0 {
				t.Fatalf("%s: a rest of %d passes produced %d outcomes", c.name, n, len(out))
			}
			got, _ := p.play(c.script, now)

			// the control never saw the rest: it plays the same script from the same clock
			want, _ := c.make().play(c.script, now)
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("%s: after a rest of %d passes the script reads differently:\n got  %v\n want %v", c.name, n, got, want)
			}
			if g := kinds(got); !reflect.DeepEqual(g, c.want) {
				t.Fatalf("%s: after a rest of %d passes the script produced %v, want %v", c.name, n, g, c.want)
			}
		}
	}
}

// The latency of a press is the number of readings it needs, which a rest neither adds to nor takes from: the pedal's
// debouncer confirms on the fourth reading, stamped with the first, after a rest as without one.
func TestTheFourthReadingStillConfirmsAfterARest(t *testing.T) {
	for _, n := range []int{0, 1000} {
		p := &pipeline{deb: NewDebouncer(1, 0, WithReadings(4), WithPollMicros()), det: New(WithLongUs(600000), WithoutDouble()), us: true, step: 1000}
		_, now := p.rest(n, 5_000_000)
		first, confirmed, stamp := now, -1, uint32(0)
		for i := range 8 {
			if e, _ := p.pass(1, now); e != nil && confirmed < 0 {
				confirmed, stamp = i, e.AtUs
			}
			now += 1000
		}
		if confirmed != 3 || stamp != first {
			t.Fatalf("after a rest of %d the press was confirmed on reading %d stamped %d, want reading 3 stamped %d", n, confirmed, stamp, first)
		}
	}
}
