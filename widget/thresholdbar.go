package widget

import (
	ui "github.com/itohio/tinygui"
)

// ThresholdBar is a bar that shows a value as a line from the left edge, with a
// low and a high mark on it, and lets the user move the marks with the
// ordinary commands. It knows nothing about what the value is: a level, a
// temperature, a duty, an output that switches between the marks.
//
// Drawn in the widget's w by h box:
//   - a frame end at each side (a second one inside when selected);
//   - the value, a line from the left edge at mid height;
//   - the low mark, a tick in the lower half, and the high mark, a tick in the
//     upper half, so they read apart when they are close;
//   - the mark being edited as a full-height line.
//
// Editing (a Navigator's selection or any caller that selects the bar): the
// bar starts on its low mark; NEXT and UP raise the edited mark by one step,
// PREV and DOWN lower it; the low mark stays at or below the high one, both
// within the range; ENTER moves from the low mark to the high mark and, on the
// high mark, leaves the bar; ESC leaves it. The marks are written in place at
// every step, so the owner of the numbers sees them as they change.
//
// T is the type of the numbers: an integer type is exact and needs no float
// maths for the steps; a float type gives fractions (the position on screen
// is always computed in float32, as Gauge does).
//
// NewThresholdBar allocates the bar (and the marks when none are given);
// Draw and Interact allocate nothing.
type ThresholdBar[T Number] struct {
	ui.WidgetBase
	th *ui.Theme

	// Low and High are the marks. Give pointers to the owner's numbers to
	// edit them in place; NewThresholdBar makes its own when they are nil.
	Low, High *T

	min, max, step T
	value          func() T
	high           bool // the high mark is the one being edited
}

// NewThresholdBar makes a w by h bar over [min, max] with the edit step step.
// low and high point at the marks (nil: the bar owns them, starting at min and
// max); value is read at every draw (nil reads min). Marks outside the range
// or in the wrong order are brought into it. A nil th is ui.DefaultTheme.
func NewThresholdBar[T Number](th *ui.Theme, w, h uint16, min, max, step T, low, high *T, value func() T) *ThresholdBar[T] {
	if min > max {
		min, max = max, min
	}
	if low == nil {
		low = new(T)
		*low = min
	}
	if high == nil {
		high = new(T)
		*high = max
	}
	if value == nil {
		value = func() T { return min }
	}
	*low = clamp(min, max, *low)
	*high = clamp(*low, max, *high)
	return &ThresholdBar[T]{
		WidgetBase: ui.NewWidgetBase(w, h),
		th:         ui.ThemeOr(th),
		Low:        low, High: high,
		min: min, max: max, step: step, value: value,
	}
}

// EditingHigh reports whether the high mark is the one being edited.
func (b *ThresholdBar[T]) EditingHigh() bool { return b.high }

// SetSelected selects or deselects the bar; a bar is always selected on its
// low mark.
func (b *ThresholdBar[T]) SetSelected(s bool) {
	if s {
		b.high = false
	}
	b.WidgetBase.SetSelected(s)
}

// Interact edits the marks as the type's comment says.
func (b *ThresholdBar[T]) Interact(cmd ui.UserCommand) bool {
	if !b.Selected() {
		return false
	}
	switch cmd {
	case ui.NEXT, ui.UP:
		b.move(b.step)
		return true
	case ui.PREV, ui.DOWN:
		b.move(-b.step)
		return true
	case ui.ENTER:
		if b.high {
			b.SetSelected(false)
		} else {
			b.high = true
		}
		return true
	}
	return b.WidgetBase.Interact(cmd)
}

func (b *ThresholdBar[T]) move(by T) {
	if b.high {
		*b.High = clamp(*b.Low, b.max, *b.High+by)
	} else {
		*b.Low = clamp(b.min, *b.High, *b.Low+by)
	}
}

// Draw draws the bar.
func (b *ThresholdBar[T]) Draw(ctx ui.Context) {
	d := ctx.D()
	if d == nil {
		return
	}
	x, y := ctx.DisplayPos()
	w, h := int16(b.Width), int16(b.Height)
	if w < 2 || h < 4 {
		return
	}
	th := b.th
	span := w - 1
	sel := b.Selected()

	ui.VLine(d, x, y+1, h-2, th.Border)
	ui.VLine(d, x+span, y+1, h-2, th.Border)
	if sel {
		ui.VLine(d, x+1, y, h, th.Border)
		ui.VLine(d, x+span-1, y, h, th.Border)
	}
	ui.HLine(d, x, y+h/2, position(b.min, b.max, b.value(), span), th.Accent)

	lx := x + position(b.min, b.max, *b.Low, span)
	if sel && !b.high {
		ui.VLine(d, lx, y, h, th.FG)
	} else {
		ui.VLine(d, lx, y+h/2, h/4, th.FG)
	}
	hx := x + position(b.min, b.max, *b.High, span)
	if sel && b.high {
		ui.VLine(d, hx, y, h, th.FG)
	} else {
		ui.VLine(d, hx, y+h/4, h/4, th.FG)
	}
}
