package input

import (
	"testing"

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/gesture"
)

func TestMenuMapsDetentsAndGestures(t *testing.T) {
	for _, c := range []struct {
		name string
		got  ui.UserCommand
		want ui.UserCommand
	}{
		{"clockwise", Menu.Detent(1), ui.NEXT},
		{"clockwise, several", Menu.Detent(3), ui.NEXT},
		{"counter-clockwise", Menu.Detent(-1), ui.PREV},
		{"no detent", Menu.Detent(0), ui.IDLE},
		{"short", Menu.Gesture(gesture.Gesture{Kind: gesture.Short}), ui.ENTER},
		{"long", Menu.Gesture(gesture.Gesture{Kind: gesture.Long}), ui.BACK},
		{"double", Menu.Gesture(gesture.Gesture{Kind: gesture.Double}), ui.IDLE},
		{"unknown kind", Menu.Gesture(gesture.Gesture{Kind: 99}), ui.IDLE},
	} {
		if c.got != c.want {
			t.Errorf("%s: command %d, want %d", c.name, c.got, c.want)
		}
	}
}

func TestMapIsTheCallersChoice(t *testing.T) {
	m := Map{Clockwise: ui.PREV, CounterClockwise: ui.NEXT, Short: ui.LONG_ENTER, Long: ui.IDLE, Double: ui.ENTER}
	if m.Detent(1) != ui.PREV || m.Detent(-2) != ui.NEXT || m.Gesture(gesture.Gesture{Kind: gesture.Short}) != ui.LONG_ENTER ||
		m.Gesture(gesture.Gesture{Kind: gesture.Double}) != ui.ENTER {
		t.Fatal("a custom Map is not followed")
	}
}

// One turn of the knob and one press, end to end: the encoder's detents and the
// detector's gestures arrive as the commands a Navigator takes.
func TestEncoderAndDetectorFeedCommands(t *testing.T) {
	var e Encoder
	var cmds []ui.UserCommand
	for _, p := range cwCycle {
		if d := e.Update(p[0], p[1]); d != 0 {
			cmds = append(cmds, Menu.Detent(d))
		}
	}
	det := gesture.New(gesture.WithoutDouble())
	det.Feed(gesture.Edge{Button: 0, Pressed: true, AtMs: 100})
	det.Feed(gesture.Edge{Button: 0, Pressed: false, AtMs: 180})
	for g, ok := det.Next(); ok; g, ok = det.Next() {
		cmds = append(cmds, Menu.Gesture(g))
	}
	if len(cmds) != 2 || cmds[0] != ui.NEXT || cmds[1] != ui.ENTER {
		t.Fatalf("commands %v, want [NEXT ENTER]", cmds)
	}
}
