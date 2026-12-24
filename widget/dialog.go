package widget

import (
	ui "github.com/itohio/tinygui"
)

// baseline is the text baseline of a row of the theme's height starting at y.
func baseline(th *ui.Theme, y int16) int16 { return y + th.LineH - 3 }

const dialogPad = 6

// Dialog is a box shown in an overlay (container.Overlay): a title, lines of
// text and options to choose from.
//
//   - popup: no options; ENTER, ESC or BACK close it (onCancel).
//   - modal dialog: a row of options such as OK / Cancel; LEFT/RIGHT or
//     UP/DOWN move, ENTER chooses (onChoose(i)), ESC/BACK cancel.
//   - choice question: more than two options, listed one per row.
//
// The dialog closes itself (through its ui.OverlayHost) before calling the
// callback, so a callback can open the next dialog.
type Dialog struct {
	ui.WidgetBase
	th       *ui.Theme
	title    string
	lines    []string
	options  []string
	sel      int
	onChoose func(int)
	onCancel func()
}

// NewDialog sizes the dialog to its text. onChoose and onCancel may be nil.
func NewDialog(th *ui.Theme, title string, lines, options []string, onChoose func(int), onCancel func()) *Dialog {
	th = ui.ThemeOr(th)
	d := &Dialog{th: th, title: title, lines: lines, options: options, onChoose: onChoose, onCancel: onCancel}
	w := ui.TextWidth(th.Font, title)
	for _, l := range lines {
		w = max(w, ui.TextWidth(th.Font, l))
	}
	w, optRows := optionsExtent(th, options, len(options) > 2, w)
	rows := 1 + len(lines) + optRows
	d.WidgetBase = ui.NewWidgetBase(uint16(w+2*dialogPad), uint16(int16(rows)*th.LineH+2*dialogPad+4))
	return d
}

// optRect is where an option goes: its offset from the first option's top-left
// corner, and its width (its height is the theme's line height).
type optRect struct{ x, y, w int16 }

// The layout of the options is worked out in two functions, side by side, and
// stored nowhere: optionsExtent sizes the dialog (NewDialog) and optionAt places
// one option from the text (Draw), so a Dialog costs no memory per option.
// Options in a row (two or fewer) are as wide as their text and sit side by side,
// one row in all; vertical options (more than two) fill the width and take a row
// each.

// optionsExtent sizes the dialog's content: minW is the width the title and the
// lines need; it returns the content width (minW or wider, if the options need
// it) and how many rows the options take.
func optionsExtent(th *ui.Theme, options []string, vertical bool, minW int16) (w int16, rows int) {
	if len(options) == 0 {
		return minW, 0
	}
	w = minW
	if vertical {
		for _, o := range options {
			w = max(w, ui.TextWidth(th.Font, o)+8)
		}
		return w, len(options)
	}
	x := int16(0)
	for _, o := range options {
		x += ui.TextWidth(th.Font, o) + 12 + dialogPad
	}
	return max(w, x-dialogPad), 1
}

// optionAt is the rectangle of option i. contentW is the content width
// optionsExtent returned; x is where the previous options of a row ended (0 for
// the first, then the previous rectangle's x + w + dialogPad), so Draw places
// the options in order without a table.
func optionAt(th *ui.Theme, option string, i int, vertical bool, contentW, x int16) optRect {
	if vertical {
		return optRect{y: int16(i) * th.LineH, w: contentW}
	}
	return optRect{x: x, w: ui.TextWidth(th.Font, option) + 12}
}

// Highlighted is the index of the highlighted option: the one ENTER would choose.
// The chosen index itself is handed to the onChoose callback.
func (d *Dialog) Highlighted() int { return d.sel }

// SetParent is called by the host when it opens the dialog
// (container.Overlay.Open); the selection starts at the first option on
// every opening, however the dialog was closed last time (its own keys, the
// host closing it or a layer below it). No allocation per opening.
func (d *Dialog) SetParent(p ui.Widget) {
	d.sel = 0
	d.WidgetBase.SetParent(p)
}

// close leaves the overlay.
func (d *Dialog) close() {
	if h := ui.FindOverlayHost(d); h != nil {
		h.Close(d)
	}
}

// Interact moves the highlight (UP, LEFT, PREV and DOWN, RIGHT, NEXT), chooses
// with ENTER and cancels with ESC or BACK; see the type for what each calls.
func (d *Dialog) Interact(cmd ui.UserCommand) bool {
	switch cmd {
	case ui.UP, ui.LEFT, ui.PREV:
		d.sel = max(d.sel-1, 0)
	case ui.DOWN, ui.RIGHT, ui.NEXT:
		d.sel = min(d.sel+1, max(len(d.options)-1, 0))
	case ui.ENTER:
		sel := d.sel
		d.close()
		if len(d.options) == 0 {
			if d.onCancel != nil {
				d.onCancel()
			}
		} else if d.onChoose != nil {
			d.onChoose(sel)
		}
	case ui.ESC, ui.BACK:
		d.close()
		if d.onCancel != nil {
			d.onCancel()
		}
	default:
		return false
	}
	return true
}

// Draw draws the box, the title, the lines and the options.
func (d *Dialog) Draw(ctx ui.Context) {
	disp := ctx.D()
	x, y := ctx.DisplayPos()
	w, h := int16(d.Width), int16(d.Height)
	s := d.th
	normal, picked := s.Colors(ui.StateNormal), s.Colors(ui.StateSelected)
	ui.FillRect(disp, x, y, w, h, normal.BG)
	ui.StrokeRect(disp, x, y, w, h, normal.Border)
	tx, ty := x+dialogPad, y+dialogPad
	ui.DrawText(disp, s.Font, tx, baseline(s, ty), d.title, s.Accent)
	ty += s.LineH
	ui.FillRect(disp, tx, ty, w-2*dialogPad, 1, normal.Border)
	ty += 3
	for _, l := range d.lines {
		ui.DrawText(disp, s.Font, tx, baseline(s, ty), l, normal.FG)
		ty += s.LineH
	}
	vertical, x := len(d.options) > 2, int16(0)
	for i, o := range d.options {
		r := optionAt(s, o, i, vertical, w-2*dialogPad, x)
		x = r.x + r.w + dialogPad
		fg := normal.FG
		if i == d.sel {
			ui.FillRect(disp, tx+r.x, ty+r.y, r.w, s.LineH, picked.BG)
			fg = picked.FG
		} else {
			ui.StrokeRect(disp, tx+r.x, ty+r.y, r.w, s.LineH, normal.Border)
		}
		ui.DrawText(disp, s.Font, tx+r.x+6, baseline(s, ty+r.y), o, fg)
	}
}
