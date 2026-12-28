package widget

import (
	"testing"

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/internal/check"
)

func TestInteractiveIconCyclesAndNotifies(t *testing.T) {
	icons := []string{"icon0", "icon1", "icon2"}
	idx := 1
	changed := -1
	widget := NewInteractiveIcon(16, 16, icons, WithIconIndex(&idx), WithIconChange(func(i int) {
		changed = i
	}))

	check.Equal(t, 1, idx)
	check.Equal(t, "icon1", widget.Image())

	ctx := ui.NewContext(mockDisplay{}, 16, 16, 0, 0)
	notPanics(t, func() { widget.Draw(&ctx) })

	check.True(t, widget.Interact(ui.UP))
	check.Equal(t, 2, idx)
	check.Equal(t, 2, changed)
	check.Equal(t, "icon2", widget.Image())

	check.True(t, widget.Interact(ui.UP))
	check.Equal(t, 0, idx)
	check.Equal(t, 0, changed)
	check.Equal(t, "icon0", widget.Image())

	check.True(t, widget.Interact(ui.DOWN))
	check.Equal(t, 2, idx)
}

func TestInteractiveIconDisabled(t *testing.T) {
	icons := []string{"icon0"}
	widget := NewInteractiveIcon(16, 16, icons, WithIconDisabled())

	check.False(t, widget.Enabled())
	check.False(t, widget.Interact(ui.UP))

	widget.SetEnabled(true)
	check.True(t, widget.Enabled())
	check.True(t, widget.Interact(ui.UP))
}

// pressLog records every change the icon reports.
type pressLog struct{ got []int }

func (p *pressLog) fn() func(int) { return func(i int) { p.got = append(p.got, i) } }

// Next from the last icon shows the first, previous from the first shows the
// last, with every command that means next or previous, and the change callback
// fires once per press with the new index.
func TestInteractiveIconWrapsAtBothEndsAndNotifiesOncePerPress(t *testing.T) {
	icons := []string{"a", "b", "c"}
	for _, cmd := range []ui.UserCommand{ui.UP, ui.NEXT, ui.RIGHT, ui.LONG_UP} {
		idx := 2
		var log pressLog
		w := NewInteractiveIcon(16, 16, icons, WithIconIndex(&idx), WithIconChange(log.fn()))
		check.Equal(t, 0, len(log.got), "no callback at construction")
		check.True(t, w.Interact(cmd))
		check.Equal(t, 0, idx, "next from the last icon, command", cmd)
		check.Equal(t, "a", w.Image())
		check.Equal(t, 1, len(log.got))
		check.Equal(t, 0, log.got[0])
	}
	for _, cmd := range []ui.UserCommand{ui.DOWN, ui.PREV, ui.LEFT, ui.LONG_DOWN} {
		idx := 0
		var log pressLog
		w := NewInteractiveIcon(16, 16, icons, WithIconIndex(&idx), WithIconChange(log.fn()))
		check.True(t, w.Interact(cmd))
		check.Equal(t, 2, idx, "previous from the first icon, command", cmd)
		check.Equal(t, "c", w.Image())
		check.Equal(t, 1, len(log.got))
		check.Equal(t, 2, log.got[0])
	}

	// without a bound index the icon keeps its own
	w := NewInteractiveIcon(16, 16, icons)
	check.Equal(t, "a", w.Image())
	check.True(t, w.Interact(ui.DOWN))
	check.Equal(t, "c", w.Image())
	check.True(t, w.Interact(ui.UP))
	check.True(t, w.Interact(ui.UP))
	check.Equal(t, "b", w.Image())
}

// A bound index outside the icons is wrapped (not clamped), at both ends: when
// the icon is built, on ESC, BACK and OnExit, and written back, without a
// callback. A press starts from the bound index as it is now.
func TestInteractiveIconWrapsAnOutOfRangeBoundIndex(t *testing.T) {
	icons := []string{"a", "b", "c"}
	for _, c := range []struct{ in, want int }{{3, 0}, {4, 1}, {5, 2}, {7, 1}, {-1, 2}, {-3, 0}, {-4, 2}} {
		idx := c.in
		w := NewInteractiveIcon(16, 16, icons, WithIconIndex(&idx))
		check.Equal(t, c.want, idx, "built with", c.in)
		check.Equal(t, icons[c.want], w.Image())
	}

	for name, reload := range map[string]func(*InteractiveIcon){
		"ESC":    func(w *InteractiveIcon) { w.Interact(ui.ESC) },
		"BACK":   func(w *InteractiveIcon) { w.Interact(ui.BACK) },
		"OnExit": func(w *InteractiveIcon) { w.OnExit() },
	} {
		for _, c := range []struct{ in, want int }{{4, 1}, {-1, 2}} {
			idx := 0
			var log pressLog
			w := NewInteractiveIcon(16, 16, icons, WithIconIndex(&idx), WithIconChange(log.fn()))
			idx = c.in
			reload(w)
			check.Equal(t, c.want, idx, name, "with", c.in)
			check.Equal(t, icons[c.want], w.Image())
			check.Equal(t, 0, len(log.got), name+" does not notify")
		}
	}

	idx := 0
	w := NewInteractiveIcon(16, 16, icons, WithIconIndex(&idx))
	idx = 2 // changed behind the icon's back: the press starts there
	check.True(t, w.Interact(ui.UP))
	check.Equal(t, 0, idx)
	idx = 7 // out of range too: wrapped to 1, then on to 2
	check.True(t, w.Interact(ui.UP))
	check.Equal(t, 2, idx)
	idx = -1 // wrapped to 2, back to 1
	check.True(t, w.Interact(ui.DOWN))
	check.Equal(t, 1, idx)
}

// A disabled icon, and one without icons, consume nothing: not even ESC; the
// index and the callback stay as they were. Disabling deselects.
func TestInteractiveIconDisabledOrEmptyConsumesNothing(t *testing.T) {
	icons := []string{"a", "b"}
	idx := 0
	var log pressLog
	w := NewInteractiveIcon(16, 16, icons, WithIconIndex(&idx), WithIconChange(log.fn()), WithIconDisabled())
	for _, cmd := range []ui.UserCommand{ui.UP, ui.DOWN, ui.ESC, ui.BACK} {
		check.False(t, w.Interact(cmd), "disabled, command", cmd)
	}
	check.Equal(t, 0, idx)
	check.Equal(t, 0, len(log.got))

	w.SetEnabled(true)
	check.True(t, w.Interact(ui.UP))
	check.Equal(t, 1, idx)
	check.Equal(t, 1, len(log.got))
	w.SetSelected(true)
	w.SetEnabled(false)
	check.False(t, w.Selected())
	check.False(t, w.Interact(ui.UP))
	check.Equal(t, 1, idx)

	empty := NewInteractiveIcon(16, 16, nil)
	check.True(t, empty.Enabled())
	check.False(t, empty.Interact(ui.UP))
	check.False(t, empty.Interact(ui.ESC))
	check.Equal(t, "", empty.Image())
}
