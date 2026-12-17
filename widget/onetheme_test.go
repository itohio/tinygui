package widget

import (
	"image/color"
	"testing"

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/fb"
)

// One theme, two kinds of display: the colour frame shows the theme's colours,
// and the 1-bit frame lights exactly the pixels whose colour has red at 128 or
// more (fb/mono.go). So a theme written for colour also draws on the OLED, as
// long as its colours sit clearly on one side of that line.
func TestOneThemeDrawsOnMonoAndColour(t *testing.T) {
	th := &ui.Theme{
		Font: ui.DefaultFont, LineH: 12,
		FG: color.RGBA{230, 230, 230, 255}, BG: color.RGBA{10, 12, 16, 255},
		Border: color.RGBA{200, 60, 60, 255}, Accent: color.RGBA{240, 190, 0, 255},
		Dim: color.RGBA{60, 95, 110, 255},
	}
	const w, h = 80, 40
	mono := fb.NewMono(w, h, fb.Pages)
	rgb := fb.NewRGB565(w, h, make([]uint16, w*h), nil)
	rest, cur, off := NewButton(36, 14, th, "Go", nil), NewButton(36, 14, th, "Go", nil), NewButton(36, 14, th, "Go", nil)
	cur.SetSelected(true)
	off.SetEnabled(false)
	radio := NewRadioGroup(72, th, []string{"Lo", "Hi"})
	for _, d := range []fb.Canvas{mono, rgb} {
		d.Fill(0, 0, w, h, th.BG)
		for i, wd := range []ui.Widget{rest, cur, off} {
			ctx := ui.NewContext(d, w, h, int16(i)*38+2, 2)
			wd.Draw(&ctx)
		}
		ctx := ui.NewContext(d, w, h, 2, 20)
		radio.Draw(&ctx)
	}
	lit, colours := 0, map[color.RGBA]bool{}
	for y := int16(0); y < h; y++ {
		for x := int16(0); x < w; x++ {
			c := rgb.Pixel(x, y)
			colours[c] = true
			if (c.R >= 128) != (mono.Pixel(x, y) == fb.Lit) {
				t.Fatalf("pixel %d,%d: colour %v, 1-bit %v", x, y, c, mono.Pixel(x, y))
			}
			if mono.Pixel(x, y) == fb.Lit {
				lit++
			}
		}
	}
	if lit == 0 || len(colours) < 4 {
		t.Fatalf("the frames are nearly empty: %d lit, %d colours", lit, len(colours))
	}
}
