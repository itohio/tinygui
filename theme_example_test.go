package ui_test

import (
	"fmt"
	"image/color"

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/widget"
)

// One Theme styles every widget that is given it. Widgets keep the pointer, so
// changing the theme restyles them on the next draw.
func ExampleTheme() {
	night := color.RGBA{10, 12, 16, 255}
	theme := &ui.Theme{
		Font: ui.DefaultFont, LineH: 12,
		FG: color.RGBA{230, 230, 230, 255}, BG: night, Border: color.RGBA{40, 44, 60, 255},
		Accent: color.RGBA{0, 190, 210, 255}, Dim: color.RGBA{90, 95, 110, 255},
	}
	pick := 0
	_ = widget.NewDialog(theme, "Reset?", nil, []string{"Yes", "No"}, nil, nil)
	_ = widget.NewDropdown(80, theme, []string{"x1", "x2"}, &pick, nil)

	// the selection is derived: the background as text on the accent
	fmt.Println(theme.Colors(ui.StateSelected).BG == theme.Accent)
	// a state overrides one colour at a time
	theme.Active.Border = color.RGBA{250, 190, 40, 255}
	fmt.Println(theme.Colors(ui.StateActive).BG == theme.Accent, theme.Colors(ui.StateActive).Border.R)
	// Output:
	// true
	// true 250
}
