// Package draw holds stateless drawing helpers for small mono and colour
// displays: outline, invert, string-art bitmaps, scrollbar, knob and pot dials,
// big block digits, block-scaled text and a waveform plot. They are the
// primitives a small display needs, in one place.
//
// Every function draws into an fb.Canvas, which both framebuffers satisfy, so
// the same code draws on a 1-bit OLED frame and on an RGB565 band. The colour is
// the caller's argument: fb.Lit on a mono frame (a mono frame lights a pixel
// when the red channel is 128 or more). Nothing here allocates, and nothing
// imports a device or a chip package. On a banded canvas (ui.Clipper) the
// helpers that loop over rows skip the rows outside the band; the pixels they
// leave are the same as on a full frame.
//
// Only Invert reads pixels back (Canvas.Pixel). On a display with no
// framebuffer to read from, draw into a canvas that holds the rows (a one-page
// canvas, drawn page by page), or draw the inverted row yourself.
package draw

import (
	"image/color"

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/fb"
)

// rows returns the rows [lo, hi) of m worth drawing: the band a Clipper holds,
// else the whole display.
func rows(m fb.Canvas) (lo, hi int16) {
	if c, ok := m.(ui.Clipper); ok {
		_, y, _, h := c.Clip()
		return y, y + h
	}
	_, h := m.Size()
	return 0, h
}

// Outline draws a 1-pixel rectangle outline of colour c.
func Outline(m fb.Canvas, x, y, w, h int16, c color.RGBA) {
	m.Fill(x, y, w, 1, c)
	m.Fill(x, y+h-1, w, 1, c)
	m.Fill(x, y, 1, h, c)
	m.Fill(x+w-1, y, 1, h, c)
}

// Invert flips every pixel of the rectangle, clipped to the display: each colour
// channel is complemented, so on a mono frame lit becomes dark and dark lit.
// It is the selected row of a list. On an RGB565 frame the result is the
// complement to that frame's 5 and 6 bit colour resolution.
func Invert(m fb.Canvas, x, y, w, h int16) {
	dw, _ := m.Size()
	lo, hi := rows(m)
	for j := max(y, lo); j < min(y+h, hi); j++ {
		for i := max(x, 0); i < min(x+w, dw); i++ {
			p := m.Pixel(i, j)
			m.Fill(i, j, 1, 1, color.RGBA{R: 255 - p.R, G: 255 - p.G, B: 255 - p.B, A: 255})
		}
	}
}

// Bitmap1 is string art: each string is a row, '#' a lit pixel, anything else
// dark. Icons are Bitmap1 values.
type Bitmap1 []string

// Draw draws the bitmap with its top-left at x, y in colour c; scale multiplies
// each lit pixel into a scale by scale block (scale 1 is the bitmap as drawn).
func (b Bitmap1) Draw(m fb.Canvas, x, y, scale int16, c color.RGBA) {
	lo, hi := rows(m)
	for j, r := range b {
		py := y + int16(j)*scale
		if py+scale <= lo || py >= hi {
			continue
		}
		for i := 0; i < len(r); i++ {
			if r[i] == '#' {
				m.Fill(x+int16(i)*scale, py, scale, scale, c)
			}
		}
	}
}

// ScrollbarStyle places a scrollbar: a solid thumb 3 pixels wide (columns X to
// X+2) and a dotted track down its middle column (X+1).
type ScrollbarStyle struct {
	// X is the left column of the thumb; the dotted track is column X+1, the
	// thumb's middle one.
	X int16
	// Height is the track's height in pixels, normally the display's.
	Height int16
}

// Scrollbar draws the position of rows shown, starting at row top, among total
// rows: a solid thumb for the rows shown and a dotted line for the rest. It
// draws nothing when total <= rows.
func Scrollbar(m fb.Canvas, s ScrollbarStyle, c color.RGBA, total, top, visible int) {
	if total <= visible {
		return
	}
	y0, y1 := int16(top*int(s.Height)/total), int16((top+visible)*int(s.Height)/total)
	lo, hi := rows(m)
	for y := max(0, lo); y < min(s.Height, hi); y++ {
		if y >= y0 && y < y1 {
			m.Fill(s.X, y, 3, 1, c)
		} else if y%2 == 0 {
			m.SetPixel(s.X+1, y, c)
		}
	}
}
