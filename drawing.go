package ui

import (
	"image/color"

	"tinygo.org/x/drivers"
)

// BitmapDisplayer is a display that takes a bitmap of RGB565 (or 8-bit) pixels in
// one call; widgets use it when the display has it.
type BitmapDisplayer interface {
	DrawRGBBitmap(x int16, y int16, data []uint16, w int16, h int16) error
	DrawRGBBitmap8(x int16, y int16, data []uint8, w int16, h int16) error
}

// LineDisplayer is a display with fast horizontal and vertical lines.
type LineDisplayer interface {
	DrawFastHLine(x0 int16, x1 int16, y int16, c color.RGBA)
	DrawFastVLine(x int16, y0 int16, y1 int16, c color.RGBA)
}

// RectangleDisplayer is a display that fills a rectangle (or the whole screen)
// in one call; ui.FillRect uses it when the display has it.
type RectangleDisplayer interface {
	FillRectangle(x int16, y int16, width int16, height int16, c color.RGBA) error
	FillRectangleWithBuffer(x int16, y int16, width int16, height int16, buffer []color.RGBA) error
	FillScreen(c color.RGBA)
}

// Clipper is implemented by displays that hold only part of the screen at a
// time, such as one band of a framebuffer drawn band by band. Containers
// skip children entirely outside Clip (their visibility stays the
// container's box), and widgets that draw many primitives can skip the ones
// outside it; drawing outside it is still safe, only wasted work.
type Clipper interface {
	Clip() (x, y, w, h int16)
}

type Displayer interface {
	BitmapDisplayer
	LineDisplayer
	RectangleDisplayer
	drivers.Displayer
}

// HLine draws a horizontal line one pixel thick on any displayer.
func HLine(d drivers.Displayer, x, y, w int16, c color.RGBA) {
	for w > 0 {
		d.SetPixel(x, y, c)
		x++
		w--
	}
}

// VLine draws a vertical line one pixel thick on any displayer.
func VLine(d drivers.Displayer, x, y, h int16, c color.RGBA) {
	for h > 0 {
		d.SetPixel(x, y, c)
		y++
		h--
	}
}

// FillRect fills a w by h rectangle at x, y: through RectangleDisplayer when d
// has it, row by row (HLine) otherwise.
func FillRect(d drivers.Displayer, x, y, w, h int16, c color.RGBA) {
	if rect, ok := d.(RectangleDisplayer); ok {
		_ = rect.FillRectangle(x, y, w, h, c)
		return
	}
	for dy := int16(0); dy < h; dy++ {
		HLine(d, x, y+dy, w, c)
	}
}

// StrokeRect draws the one-pixel outline of a w by h rectangle at x, y.
func StrokeRect(d drivers.Displayer, x, y, w, h int16, c color.RGBA) {
	FillRect(d, x, y, w, 1, c)
	FillRect(d, x, y+h-1, w, 1, c)
	FillRect(d, x, y, 1, h, c)
	FillRect(d, x+w-1, y, 1, h, c)
}
