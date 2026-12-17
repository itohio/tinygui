package widget

import (
	ui "github.com/itohio/tinygui"
)

// Button is a labelled push button: an outline with its label in the middle, filled
// with the theme's selected colours while the cursor is on it. ENTER presses it;
// as a ui.Activator it is pressed at once by a Navigator's Enter, with no edit
// mode (like Toggle). A disabled button is drawn dim, does not press and is
// skipped by the Navigator.
type Button struct {
	ui.WidgetBase
	th       *ui.Theme
	label    string
	ink      [4]int16 // the label's ink box (x0, y0, x1, y1), relative to its pen start and baseline
	onPress  func()
	disabled bool
	fit      bool
}

// Air around a label that a fit button keeps: a pixel of border and two of room.
const (
	buttonPadX = 3
	buttonPadY = 2
)

// NewFitButton makes a button as big as its label (the label's ink plus a
// little air) and keeps it so when SetLabel changes the text. th nil is
// ui.DefaultTheme; onPress may be nil.
func NewFitButton(th *ui.Theme, label string, onPress func()) *Button {
	b := &Button{WidgetBase: ui.NewWidgetBase(0, 0), th: ui.ThemeOr(th), onPress: onPress, fit: true}
	b.SetLabel(label)
	return b
}

// Hint is the size the label needs: its ink and the air around it.
func (b *Button) Hint() (uint16, uint16) {
	return uint16(b.ink[2] - b.ink[0] + 2*buttonPadX), uint16(b.ink[3] - b.ink[1] + 2*buttonPadY)
}

// NewButton makes a w by h button. th nil is ui.DefaultTheme; onPress may be nil.
func NewButton(w, h uint16, th *ui.Theme, label string, onPress func()) *Button {
	b := &Button{WidgetBase: ui.NewWidgetBase(w, h), th: ui.ThemeOr(th), onPress: onPress}
	b.SetLabel(label)
	return b
}

// SetLabel changes the label.
func (b *Button) SetLabel(s string) {
	b.label = s
	b.ink[0], b.ink[1], b.ink[2], b.ink[3] = inkBox(b.th.Font, s)
	if b.fit {
		b.Width, b.Height = b.Hint()
	}
}

// SetEnabled turns the button on or off.
func (b *Button) SetEnabled(on bool) { b.disabled = !on }

// Enabled implements ui.EnableState.
func (b *Button) Enabled() bool { return !b.disabled }

// Activate presses the button (ui.Activator); false when disabled.
func (b *Button) Activate() bool {
	if b.disabled {
		return false
	}
	if b.onPress != nil {
		b.onPress()
	}
	return true
}

// Interact implements ui.Widget: ENTER presses.
func (b *Button) Interact(cmd ui.UserCommand) bool {
	return cmd == ui.ENTER && b.Activate()
}

// Draw implements ui.Widget.
func (b *Button) Draw(ctx ui.Context) {
	d := ctx.D()
	x, y := ctx.DisplayPos()
	w, h := int16(b.Width), int16(b.Height)
	st := ui.StateNormal
	switch {
	case b.disabled:
		st = ui.StateDisabled
	case b.Selected():
		st = ui.StateSelected
	}
	c := b.th.Colors(st)
	ui.FillRect(d, x, y, w, h, c.BG)
	ui.StrokeRect(d, x, y, w, h, c.Border)
	// centre the ink, not the advance box, so the label looks centred whatever the font's bearings
	bx := x + (w-(b.ink[2]-b.ink[0]))/2 - b.ink[0]
	by := y + (h-(b.ink[3]-b.ink[1]))/2 - b.ink[1]
	ui.DrawText(d, b.th.Font, bx, by, b.label, c.FG)
}
