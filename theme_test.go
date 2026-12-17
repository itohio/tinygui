package ui

import (
	"image/color"
	"testing"

	"github.com/itohio/tinygui/fb"
	"github.com/itohio/tinygui/internal/check"
)

var (
	tFG     = color.RGBA{230, 230, 230, 255}
	tBG     = color.RGBA{10, 12, 16, 255}
	tBorder = color.RGBA{40, 44, 60, 255}
	tAccent = color.RGBA{0, 190, 210, 255}
	tDim    = color.RGBA{90, 95, 110, 255}
)

func testTheme() *Theme {
	return &Theme{Font: DefaultFont, LineH: 12, FG: tFG, BG: tBG, Border: tBorder, Accent: tAccent, Dim: tDim}
}

// A theme with only its palette set still styles every state: normal is the
// palette, selected is the accent filled with the background as the text,
// disabled is the dim colour.
func TestThemeDerivesTheStatesFromThePalette(t *testing.T) {
	th := testTheme()
	check.Equal(t, Colors{FG: tFG, BG: tBG, Border: tBorder}, th.Colors(StateNormal))
	check.Equal(t, Colors{FG: tBG, BG: tAccent, Border: tAccent}, th.Colors(StateSelected))
	check.Equal(t, th.Colors(StateSelected), th.Colors(StateActive))
	check.Equal(t, Colors{FG: tDim, BG: tBG, Border: tDim}, th.Colors(StateDisabled))
}

// A state that sets one colour keeps the derived rest.
func TestThemeStateOverrideReplacesOnlyWhatItSets(t *testing.T) {
	th := testTheme()
	warn := color.RGBA{250, 190, 40, 255}
	th.Active = Colors{Border: warn}
	check.Equal(t, Colors{FG: tBG, BG: tAccent, Border: warn}, th.Colors(StateActive))
	check.Equal(t, Colors{FG: tBG, BG: tAccent, Border: tAccent}, th.Colors(StateSelected))
}

// The default theme is the mono one: lit on dark, the selection inverted.
func TestDefaultThemeIsLitOnDark(t *testing.T) {
	th := ThemeOr(nil)
	check.Equal(t, DefaultTheme, th)
	check.Equal(t, fb.Lit, th.FG)
	check.Equal(t, fb.Dark, th.BG)
	check.Equal(t, Colors{FG: fb.Dark, BG: fb.Lit, Border: fb.Lit}, th.Colors(StateSelected))
	own := testTheme()
	check.Equal(t, own, ThemeOr(own))
}

func TestThemeColoursAllocateNothing(t *testing.T) {
	th := testTheme()
	var sink Colors
	check.Equal(t, 0.0, testing.AllocsPerRun(100, func() {
		sink = th.Colors(StateSelected)
		_ = sink
	}))
}
