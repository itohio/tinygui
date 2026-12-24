package ui

import (
	"image/color"
	"unicode/utf8"

	"tinygo.org/x/drivers"
	"tinygo.org/x/tinyfont"
	"tinygo.org/x/tinyfont/proggy"
)

// DefaultFont is the OLED's text face: an 8-point pixel font, legible at 128x64.
var DefaultFont = &proggy.TinySZ8pt7b

// DrawText draws s with its baseline at (x, y), like tinyfont.WriteLine, but
// without allocating: WriteLine builds a colour slice and boxes a rotated
// display on every call (~2 heap objects per label per frame), which keeps
// the garbage collector busy on small heaps. '\n' and '\r' each start a new line
// at x. With a regular tinyfont.Font no allocation happens; tinyfont's const1bit fonts
// allocate per rune inside their own GetGlyph (outside TinyGUI).
func DrawText(d drivers.Displayer, f tinyfont.Fonter, x, y int16, s string, c color.RGBA) {
	x0 := x
	for _, r := range s {
		if r == tinyfont.LineFeed || r == tinyfont.CarriageReturn {
			x = x0
			y += int16(f.GetYAdvance())
			continue
		}
		g := f.GetGlyph(r)
		g.Draw(d, x, y, c)
		x += int16(g.Info().XAdvance)
	}
}

// TextWidth returns the advance width of s in f (tinyfont.LineWidth's outer
// width), without allocating. It adds up every rune and knows nothing of line
// breaks, which DrawText starts a new line at: pass it one line.
func TextWidth(f tinyfont.Fonter, s string) int16 {
	var w int16
	for _, r := range s {
		w += int16(f.GetGlyph(r).Info().XAdvance)
	}
	return w
}

// DrawTextBytes is DrawText for a byte slice (a number formatted into a buffer,
// a name held as bytes): it decodes runes in place, so no string is made.
func DrawTextBytes(d drivers.Displayer, f tinyfont.Fonter, x, y int16, s []byte, c color.RGBA) {
	x0 := x
	for len(s) > 0 {
		r, n := utf8.DecodeRune(s)
		s = s[n:]
		if r == tinyfont.LineFeed || r == tinyfont.CarriageReturn {
			x = x0
			y += int16(f.GetYAdvance())
			continue
		}
		g := f.GetGlyph(r)
		g.Draw(d, x, y, c)
		x += int16(g.Info().XAdvance)
	}
}

// TextWidthBytes is TextWidth for a byte slice.
func TextWidthBytes(f tinyfont.Fonter, s []byte) int16 {
	var w int16
	for len(s) > 0 {
		r, n := utf8.DecodeRune(s)
		s = s[n:]
		w += int16(f.GetGlyph(r).Info().XAdvance)
	}
	return w
}
