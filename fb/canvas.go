package fb

import (
	"image/color"

	"tinygo.org/x/drivers"
)

// Lit and Dark are the two colours of a mono frame. A pixel is lit when the
// colour handed to SetPixel or Fill has R >= 128 (the pedal's rule, kept so the
// pedal's pixels do not change); these are the colours to use so that the rule
// is never in play: an accent with a small red channel would draw dark.
var (
	Lit  = color.RGBA{R: 255, G: 255, B: 255, A: 255}
	Dark = color.RGBA{A: 255}
)

// Canvas is the one drawing interface of tinygui's widgets and of package draw.
// Both framebuffers satisfy it, so a list, a value page or a dial runs on the
// pedal's 1-bit OLED and on the Tufty's RGB565 band alike (the assertions below
// prove it at compile time). Reading a pixel back is what Invert needs.
type Canvas interface {
	drivers.Displayer
	// Fill sets a w by h rectangle, clipped to the frame.
	Fill(x, y, w, h int16, c color.RGBA)
	// Pixel returns the pixel at x, y; Dark outside the frame.
	Pixel(x, y int16) color.RGBA
}

var (
	_ Canvas = (*Mono)(nil)
	_ Canvas = (*RGB565)(nil)
)

// Fill implements Canvas over FillRectangle.
func (f *RGB565) Fill(x, y, w, h int16, c color.RGBA) { _ = f.FillRectangle(x, y, w, h, c) }

// Pixel implements Canvas: the pixel of the band, Dark outside it.
func (f *RGB565) Pixel(x, y int16) color.RGBA {
	if x < 0 || x >= f.W || y < f.Y0 || y >= f.Y0+f.H {
		return Dark
	}
	return From565(f.Pix[int(y-f.Y0)*int(f.W)+int(x)])
}
