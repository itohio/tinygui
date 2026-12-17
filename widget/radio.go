package widget

import (
	ui "github.com/itohio/tinygui"
)

// radioMark is the 7 by 7 ring that marks an option, one bit per pixel, the
// top row first; the chosen option has a 3 by 3 dot in it.
var radioMark = [7]uint8{0b0011100, 0b0100010, 0b1000001, 0b1000001, 0b1000001, 0b0100010, 0b0011100}

const radioMarkW = 7

// RadioGroup shows every option of a choice as a row with a ring, the chosen
// one with a dot: the look of a radio group for the choice an
// InteractiveSelector makes. It is the selector with a different face: turning
// (DOWN or NEXT, UP or PREV; RIGHT and LEFT too) chooses at once, wrapping, and
// writes the bound index and calls the change callback. With the cursor on the
// group the chosen row is filled with the theme's selected colours.
type RadioGroup struct {
	ui.WidgetBase
	th      *ui.Theme
	options []string
	sel     *InteractiveSelector[string]
}

// RadioOption is an optional knob of NewRadioGroup.
type RadioOption func(*radioConfig)

type radioConfig struct {
	sel []InteractiveSelectorOption[string]
}

// WithRadioIndex binds the choice to *p: read at every draw and written on every change.
func WithRadioIndex(p *int) RadioOption {
	return func(c *radioConfig) { c.sel = append(c.sel, WithSelectorIndex[string](p)) }
}

// WithRadioChange calls fn with the index and the option whenever the choice changes.
func WithRadioChange(fn func(int, string)) RadioOption {
	return func(c *radioConfig) { c.sel = append(c.sel, WithSelectorChange[string](fn)) }
}

// WithRadioDisabled starts the group disabled.
func WithRadioDisabled() RadioOption {
	return func(c *radioConfig) { c.sel = append(c.sel, WithSelectorDisabled[string]()) }
}

// NewRadioGroup makes a group w wide and one theme line tall per option.
func NewRadioGroup(w uint16, th *ui.Theme, options []string, opts ...RadioOption) *RadioGroup {
	th = ui.ThemeOr(th)
	var cfg radioConfig
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	return &RadioGroup{
		WidgetBase: ui.NewWidgetBase(w, uint16(int16(len(options))*th.LineH)),
		th:         th, options: options, sel: NewInteractiveSelector(options, cfg.sel...),
	}
}

// Enabled implements ui.EnableState.
func (r *RadioGroup) Enabled() bool { return r.sel.Enabled() }

// SetEnabled turns the group on or off.
func (r *RadioGroup) SetEnabled(on bool) { r.sel.SetEnabled(on) }

// Index is the chosen option.
func (r *RadioGroup) Index() int { return r.current() }

// current is the chosen index, re-read from the bound index when something
// else changed it.
func (r *RadioGroup) current() int {
	if s := r.sel; s.external != nil && *s.external != s.index {
		s.Reset(false)
	}
	return r.sel.index
}

// Interact implements ui.Widget. ENTER, ESC and BACK are not handled: they are
// the Navigator's.
func (r *RadioGroup) Interact(cmd ui.UserCommand) bool {
	switch cmd {
	case ui.DOWN:
		cmd = ui.NEXT
	case ui.UP:
		cmd = ui.PREV
	case ui.ENTER, ui.ESC, ui.BACK:
		return false
	}
	return r.sel.Handle(cmd)
}

// Draw implements ui.Widget.
func (r *RadioGroup) Draw(ctx ui.Context) {
	d := ctx.D()
	x, y := ctx.DisplayPos()
	w := int16(r.Width)
	th := r.th
	normal := th.Colors(ui.StateNormal)
	ui.FillRect(d, x, y, w, int16(r.Height), normal.BG)
	cur := r.current()
	on := r.sel.Enabled()
	for i, o := range r.options {
		ry := y + int16(i)*th.LineH
		fg := normal.FG
		switch {
		case !on:
			fg = th.Colors(ui.StateDisabled).FG
		case i == cur && r.Selected():
			c := th.Colors(ui.StateSelected)
			ui.FillRect(d, x, ry, w, th.LineH, c.BG)
			fg = c.FG
		}
		my := ry + (th.LineH-radioMarkW)/2
		for row, bits := range radioMark {
			for col := int16(0); col < radioMarkW; col++ {
				if bits>>(radioMarkW-1-col)&1 != 0 {
					ui.FillRect(d, x+2+col, my+int16(row), 1, 1, fg)
				}
			}
		}
		if i == cur {
			ui.FillRect(d, x+4, my+2, 3, 3, fg)
		}
		ui.DrawText(d, th.Font, x+13, baseline(th, ry), o, fg)
	}
}
