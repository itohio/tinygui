// Package input turns raw controls into the commands tinygui widgets already
// take (ui.UserCommand). It holds no pin, no timer and no chip code: the app
// reads its pins and feeds levels in.
//
// The press logic (debounce, short, long, double) is package gesture:
// gesture.Debouncer turns pin levels into edges and gesture.Detector turns
// edges into gestures. This package decodes the rotary encoder and says which
// command each event becomes.
package input

import (
	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/gesture"
)

// gray maps the two phase bits (A<<1 | B) to their place in the Gray cycle
// 00 -> 01 -> 11 -> 10 -> 00. Clockwise moves the place up by one.
var gray = [4]int8{0, 1, 3, 2}

// Encoder decodes an EC11-type rotary encoder. A detent is one full cycle of
// four states: it is reported when four net transitions in one direction have
// been counted, which for an encoder that rests at 00 (what the zero value
// assumes) is the cycle back at 00. A bounce that goes back and forth between
// two states counts for nothing. It allocates nothing.
type Encoder struct {
	last int8 // place in the Gray cycle, 0..3
	acc  int  // transitions counted in the current cycle, signed
}

// Update takes one reading of the two phases (a and b are the pin levels, true
// for high) and returns the detents it completes: +1 clockwise, -1 counter-clockwise, 0 for none.
func (e *Encoder) Update(a, b bool) int {
	state := 0
	if a {
		state |= 2
	}
	if b {
		state |= 1
	}
	place := gray[state]
	switch delta := (place - e.last + 4) % 4; delta {
	case 1:
		e.acc++
	case 3:
		e.acc--
	}
	e.last = place
	// Four net transitions in one direction are a full cycle; that cycle
	// always ends at 00, so a detent is never reported mid-cycle.
	switch {
	case e.acc >= 4:
		e.acc = 0
		return 1
	case e.acc <= -4:
		e.acc = 0
		return -1
	}
	// At rest (00) a cycle is over, complete or not: whatever count is left
	// belongs to a bounce or to an edge the loop missed (a jump of two places
	// counts for nothing), and carrying it into the next turn would shift every
	// later detent. Start the next cycle from zero.
	if place == 0 {
		e.acc = 0
	}
	return 0
}

// Map says which command each control event becomes.
type Map struct {
	// Clockwise and CounterClockwise are a detent each way.
	Clockwise, CounterClockwise ui.UserCommand
	// Short, Long and Double are the push button's gestures.
	Short, Long, Double ui.UserCommand
}

// Menu is the mapping a menu uses: turning moves, a short press activates, a
// long press goes up one level (ui.Navigator.Back), a double click does nothing.
var Menu = Map{
	Clockwise: ui.NEXT, CounterClockwise: ui.PREV,
	Short: ui.ENTER, Long: ui.BACK, Double: ui.IDLE,
}

// Detent is the command for one Encoder.Update result: Clockwise for a
// positive count, CounterClockwise for a negative one, ui.IDLE for 0.
func (m Map) Detent(d int) ui.UserCommand {
	switch {
	case d > 0:
		return m.Clockwise
	case d < 0:
		return m.CounterClockwise
	}
	return ui.IDLE
}

// Gesture is the command for one gesture from a gesture.Detector; ui.IDLE for
// a kind it does not know.
func (m Map) Gesture(g gesture.Gesture) ui.UserCommand {
	switch g.Kind {
	case gesture.Short:
		return m.Short
	case gesture.Long:
		return m.Long
	case gesture.Double:
		return m.Double
	}
	return ui.IDLE
}
