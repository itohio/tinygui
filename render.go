package ui

import (
	"image/color"

	"github.com/itohio/tinygui/fb"
)

// Render puts one frame of root on c, in this order: clear c to bg, move shift
// when it is a Mover (a *RandomContext: burn-in protection, time-gated), draw
// root through shift, c.Display. shift must be a context over c, sized as root
// (NewRandomContext(c, ...), or any context without a shift); it is the
// context root draws in. It allocates nothing. It panics on a nil shift or
// root, and returns what Display returns.
func Render(c fb.Canvas, bg color.RGBA, shift Context, root Widget) error {
	if shift == nil {
		panic("ui.Render: shift is nil")
	}
	if root == nil {
		panic("ui.Render: root is nil")
	}
	w, h := c.Size()
	c.Fill(0, 0, w, h, bg)
	if m, ok := shift.(Mover); ok {
		m.Move()
	}
	root.Draw(shift)
	return c.Display()
}
