package draw

import (
	"image/color"

	"github.com/itohio/tinygui/fb"
)

// Rect is a rectangle of the display in pixels: X, Y its top-left pixel, W, H
// its size.
type Rect struct{ X, Y, W, H int }

// Plot draws trace into r of m in colour c: one sample a column, from r.X, at
// most r.W columns. A sample v (16 bits, positive up) at gain g is v*g/32768 of
// the way from the centre row to the top or bottom row of r, so a trace of gain
// 32768/peak just fits; rows beyond r are clamped to its first and last. A
// dotted centre line (every fourth column) is drawn first, and each column is
// joined to the previous by a vertical line, so a steep edge shows as a line. It
// uses no memory of its own and draws nothing for an empty trace or rectangle. It
// was EasyRobot's scope.Plot.
func Plot(m fb.Canvas, c color.RGBA, r Rect, trace []int16, g int) {
	n := min(len(trace), r.W)
	if n <= 0 || r.H <= 0 {
		return
	}
	top, bottom := r.Y, r.Y+r.H-1
	mid, half := (top+bottom)/2, (bottom-top)/2
	for x := 0; x < n; x += 4 {
		m.SetPixel(int16(r.X+x), int16(mid), c)
	}
	prev := plotRow(int(trace[0]), g, mid, half, top, bottom)
	for x, v := range trace[:n] {
		yy := plotRow(int(v), g, mid, half, top, bottom)
		for y := min(prev, yy); y <= max(prev, yy); y++ {
			m.SetPixel(int16(r.X+x), int16(y), c)
		}
		prev = yy
	}
}

// plotRow is the row of sample v at gain g, clamped to top..bottom. It is a plain
// function, not a closure over Plot's locals: TinyGo puts such a closure, and every
// local it captures, on the heap on each call.
func plotRow(v, g, mid, half, top, bottom int) int {
	return min(max(mid-v*g*half/32768, top), bottom)
}
