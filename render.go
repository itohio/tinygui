package ui

import (
	"image/color"

	"github.com/itohio/tinygui/fb"
)

// Render puts one frame of root on c, in this order: clear c to bg, move shift
// (burn-in protection, time-gated), draw root through shift, c.Display. shift
// must have been made over c (NewRandomContext(c, ...)) and sized as root; it is
// the context root draws in. It allocates nothing. It panics on a nil shift or
// root, and returns what Display returns.
func Render(c fb.Canvas, bg color.RGBA, shift *RandomContext, root Widget) error {
	if shift == nil {
		panic("ui.Render: shift is nil")
	}
	if root == nil {
		panic("ui.Render: root is nil")
	}
	w, h := c.Size()
	c.Fill(0, 0, w, h, bg)
	shift.Move()
	root.Draw(shift)
	return c.Display()
}
