package ui

import (
	"image/color"

	"github.com/itohio/tinygui/fb"
	"tinygo.org/x/tinyfont"
)

// State is the condition of a widget that changes how it is drawn.
type State uint8

const (
	// StateNormal is a widget at rest.
	StateNormal State = iota
	// StateSelected is the widget (or row, or option) the cursor is on.
	StateSelected
	// StateActive is a selected widget being edited or pressed.
	StateActive
	// StateDisabled is a widget that takes no input.
	StateDisabled
)

// Colors is the three colours a widget is drawn with in one State: text and
// glyphs, the fill behind them, and the outline.
type Colors struct {
	FG, BG, Border color.RGBA
}

// Theme is the look of every widget that is given it: one palette, one font and
// one row height, so a product restyles by changing a Theme instead of five
// style structs. Widgets keep the *Theme they were built with and read it when
// they draw, so changing a field restyles them on the next frame (a day and a
// night theme are two Themes and one pointer assigned; nothing is rebuilt or
// allocated).
//
// Set the palette and the font; the states derive from it. Selected, Active and
// Disabled override the derived colours one field at a time: a field with no
// alpha (the zero value) keeps the derived one.
type Theme struct {
	// Font draws every text of the widgets.
	Font tinyfont.Fonter
	// LineH is the height of a row of text (dialogs, dropdowns).
	LineH int16

	// FG is text and glyphs, BG the background, Border outlines and rules.
	FG, BG, Border color.RGBA
	// Accent marks what matters: titles, the selection, the filled part of a gauge.
	Accent color.RGBA
	// Dim is what recedes: the empty part of a gauge, grid lines, disabled text.
	Dim color.RGBA
	// Ok, Warn and Bad are the three states of a measured value.
	Ok, Warn, Bad color.RGBA

	// Selected, Active and Disabled override the colours of those states.
	Selected, Active, Disabled Colors
}

// DefaultTheme is lit on dark with the default font, for a mono display; the
// selection is the inverse. Widgets built with a nil theme use it, and a
// program that wants every such widget restyled can change it in setup.
var DefaultTheme = &Theme{
	Font: DefaultFont, LineH: 12,
	FG: fb.Lit, BG: fb.Dark, Border: fb.Lit, Accent: fb.Lit, Dim: fb.Lit,
	Ok: fb.Lit, Warn: fb.Lit, Bad: fb.Lit,
}

// ThemeOr returns t, or DefaultTheme when t is nil.
func ThemeOr(t *Theme) *Theme {
	if t == nil {
		return DefaultTheme
	}
	return t
}

// Colors is the colours for a widget in state s. It allocates nothing.
//
// Derived: Normal is FG, BG and Border; Selected is BG as the text on an Accent
// fill with an Accent outline (the inverse of the pair on a mono display);
// Active is Selected; Disabled is Dim text and outline on BG.
func (t *Theme) Colors(s State) Colors {
	switch s {
	case StateSelected:
		return override(Colors{FG: t.BG, BG: t.Accent, Border: t.Accent}, t.Selected)
	case StateActive:
		return override(override(Colors{FG: t.BG, BG: t.Accent, Border: t.Accent}, t.Selected), t.Active)
	case StateDisabled:
		return override(Colors{FG: t.Dim, BG: t.BG, Border: t.Dim}, t.Disabled)
	}
	return Colors{FG: t.FG, BG: t.BG, Border: t.Border}
}

func override(c, o Colors) Colors {
	if o.FG.A != 0 {
		c.FG = o.FG
	}
	if o.BG.A != 0 {
		c.BG = o.BG
	}
	if o.Border.A != 0 {
		c.Border = o.Border
	}
	return c
}
