package widget

import (
	"image/color"

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/fb"
	"tinygo.org/x/drivers"
)

// Canvas is a widget that is a box to draw in: its Paint function gets an
// fb.Canvas of the widget's size, (0,0) the widget's top-left corner, and
// whatever it draws is clipped to the widget. It is not a drawing API of its
// own: Paint draws with fb.Canvas (Fill, SetPixel, Pixel) and package draw
// (draw.Knob, draw.Plot, draw.Outline, ...) on it, so any drawing written for a
// frame works in a screen's layout, scrolling and overlays included.
//
// On a display that is an fb.Canvas the drawing goes straight to it; on any
// other drivers.Displayer Fill is ui.FillRect and Pixel reads Dark. Draw
// allocates nothing.
type Canvas struct {
	ui.WidgetBase
	// Paint draws the widget; called at every Draw.
	Paint func(c fb.Canvas)
	view  canvasView
}

// NewCanvas makes a w by h canvas widget. A nil paint draws nothing.
func NewCanvas(w, h uint16, paint func(c fb.Canvas)) *Canvas {
	return &Canvas{WidgetBase: ui.NewWidgetBase(w, h), Paint: paint}
}

// Draw calls Paint with a view of the widget's box.
func (c *Canvas) Draw(ctx ui.Context) {
	if c.Paint == nil {
		return
	}
	x, y := ctx.DisplayPos()
	c.view.set(ctx.D(), x, y, int16(c.Width), int16(c.Height))
	c.Paint(&c.view)
}

// canvasView is the fb.Canvas a Paint function sees: the widget's box of the
// display, in the widget's own coordinates, clipped to the box.
type canvasView struct {
	d      drivers.Displayer
	canvas fb.Canvas // d, when it is one
	x, y   int16
	w, h   int16
}

func (v *canvasView) set(d drivers.Displayer, x, y, w, h int16) {
	v.d, v.x, v.y, v.w, v.h = d, x, y, w, h
	v.canvas, _ = d.(fb.Canvas)
}

func (v *canvasView) Size() (int16, int16) { return v.w, v.h }
func (v *canvasView) Display() error       { return nil }

func (v *canvasView) in(x, y int16) bool { return x >= 0 && y >= 0 && x < v.w && y < v.h }

func (v *canvasView) SetPixel(x, y int16, c color.RGBA) {
	if v.in(x, y) {
		v.d.SetPixel(v.x+x, v.y+y, c)
	}
}

// Fill clips the rectangle to the widget.
func (v *canvasView) Fill(x, y, w, h int16, c color.RGBA) {
	x0, y0 := max(x, 0), max(y, 0)
	x1, y1 := min(x+w, v.w), min(y+h, v.h)
	if x1 <= x0 || y1 <= y0 {
		return
	}
	if v.canvas != nil {
		v.canvas.Fill(v.x+x0, v.y+y0, x1-x0, y1-y0, c)
		return
	}
	ui.FillRect(v.d, v.x+x0, v.y+y0, x1-x0, y1-y0, c)
}

// Pixel reads the display's pixel when it can (an fb.Canvas), Dark otherwise
// and outside the widget.
func (v *canvasView) Pixel(x, y int16) color.RGBA {
	if v.canvas == nil || !v.in(x, y) {
		return fb.Dark
	}
	return v.canvas.Pixel(v.x+x, v.y+y)
}

var _ fb.Canvas = (*canvasView)(nil)
