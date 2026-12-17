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
//   - popup: no options; A, B or ESC close it (onCancel).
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
	vertical bool
	sel      int
	onChoose func(int)
	onCancel func()
}

// NewDialog sizes the dialog to its text. onChoose and onCancel may be nil.
func NewDialog(th *ui.Theme, title string, lines, options []string, onChoose func(int), onCancel func()) *Dialog {
	th = ui.ThemeOr(th)
	d := &Dialog{th: th, title: title, lines: lines, options: options, onChoose: onChoose, onCancel: onCancel}
	d.vertical = len(options) > 2
	w := ui.TextWidth(th.Font, title)
	for _, l := range lines {
		w = max(w, ui.TextWidth(th.Font, l))
	}
	rows := 1 + len(lines)
	if d.vertical {
		for _, o := range options {
			w = max(w, ui.TextWidth(th.Font, o)+8)
		}
		rows += len(options)
	} else if len(options) > 0 {
		row := int16(0)
		for _, o := range options {
			row += ui.TextWidth(th.Font, o) + 12 + dialogPad
		}
		w = max(w, row-dialogPad)
		rows++
	}
	d.WidgetBase = ui.NewWidgetBase(uint16(w+2*dialogPad), uint16(int16(rows)*th.LineH+2*dialogPad+4))
	return d
}

// Selected option index.
func (d *Dialog) Choice() int { return d.sel }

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
	for i, o := range d.options {
		ow := ui.TextWidth(s.Font, o) + 12
		if d.vertical {
			ow = w - 2*dialogPad
		}
		fg := normal.FG
		if i == d.sel {
			ui.FillRect(disp, tx, ty, ow, s.LineH, picked.BG)
			fg = picked.FG
		} else {
			ui.StrokeRect(disp, tx, ty, ow, s.LineH, normal.Border)
		}
		ui.DrawText(disp, s.Font, tx+6, baseline(s, ty), o, fg)
		if d.vertical {
			ty += s.LineH
		} else {
			tx += ow + dialogPad
		}
	}
}
