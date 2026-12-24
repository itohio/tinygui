package widget

import (
	"testing"

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/internal/check"
)

// ESC leaves the edit: a command that follows finds a deselected widget that is
// no longer editing, so UP does not move the pending value (it used to, on a
// widget that was drawn as deselected).
func TestEscEndsTheEditOfTheNumericEditors(t *testing.T) {
	value := 5
	gauge := NewInteractiveGauge(40, 8, WithValue(&value), WithRange(0, 10))
	label := NewInteractiveLabel(40, 8, WithValue(&value), WithRange(0, 10))
	multi := NewInteractiveMultiGauge(40, 8, WithValues(&[]int{5}), WithRange(0, 10))

	for _, tc := range []struct {
		name string
		w    interface {
			SetSelected(bool)
			Selected() bool
			Interact(ui.UserCommand) bool
		}
		pending func() int
		editing func() bool
	}{
		{"gauge", gauge, func() int { return gauge.pending }, func() bool { return gauge.selecting }},
		{"label", label, func() int { return label.pending }, func() bool { return label.selecting }},
		{"multigauge", multi, func() int { return multi.pending[0] }, func() bool { return multi.selecting }},
	} {
		tc.w.SetSelected(true)
		check.True(t, tc.w.Interact(ui.UP))
		check.Equal(t, 6, tc.pending())

		check.True(t, tc.w.Interact(ui.ESC)) // the first ESC is consumed, as before
		check.False(t, tc.w.Selected())
		check.False(t, tc.editing())
		check.Equal(t, 5, tc.pending())

		tc.w.Interact(ui.UP)
		check.Equal(t, 5, tc.pending())
		check.Equal(t, 5, value)

		check.False(t, tc.w.Interact(ui.ESC)) // the second goes up to the app, as before
	}
}

// BACK, while editing, still reverts and goes up to the app with the edit open
// (what the badge, which sends only ESC, never meets).
func TestBackStillGoesUpWithTheEditOpen(t *testing.T) {
	value := 5
	gauge := NewInteractiveGauge(40, 8, WithValue(&value), WithRange(0, 10))
	gauge.SetSelected(true)
	gauge.Interact(ui.UP)
	check.False(t, gauge.Interact(ui.BACK))
	check.Equal(t, 5, gauge.pending)
	check.True(t, gauge.Selected())
}
