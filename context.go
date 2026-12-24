package ui

import "tinygo.org/x/drivers"

var (
	_ Context = (*ContextImpl)(nil)
)

// Context exposes drawing metadata for a widget. Containers clone contexts for
// their children, adjusting origins as needed.
type Context interface {
	D() drivers.Displayer
	Size() (W, H uint16)
	Start() (X, Y int16)
	Pos() (X, Y int16)
	DisplayPos() (X, Y int16)
	AddPos(dx, dy int16) (X, Y int16)
	SetPos(x, y int16) bool
	Clone(widget Widget, W, H uint16) Context
	Widget() Widget
}

// ContextImpl is a concrete context carrying a displayer and positional state.
type ContextImpl struct {
	// d is the display every widget of the context draws on
	d      drivers.Displayer
	widget Widget
	// Width of the context
	w uint16
	// Height of the context
	h uint16
	// Top Left coordinate of the context
	x, y int16
	// Coordinates to be used for the widget
	posX, posY int16
}

// NewContext returns a ContextImpl rooted at (x,y) with fixed size.
func NewContext(d drivers.Displayer, w, h uint16, x, y int16) ContextImpl {
	return ContextImpl{
		d: d,
		w: w,
		h: h,
		x: x,
		y: y,
	}
}

// D is the display the context draws on.
func (c *ContextImpl) D() drivers.Displayer { return c.d }

// Widget is the widget the context was made for (nil for a root context).
func (c *ContextImpl) Widget() Widget { return c.widget }

// Size is the size of the context's box.
func (c *ContextImpl) Size() (W, H uint16) { return c.w, c.h }

// Start is the context's origin on the display.
func (c *ContextImpl) Start() (X, Y int16) { return c.x, c.y }

// Pos is the cursor, relative to the origin: where the next child goes.
func (c *ContextImpl) Pos() (X, Y int16) { return c.posX, c.posY }

// DisplayPos is the cursor on the display: the origin plus Pos. A widget draws
// from here.
func (c *ContextImpl) DisplayPos() (X, Y int16) { return c.posX + c.x, c.posY + c.y }

// AddPos moves the cursor by dx, dy without a bounds check and returns it.
func (c *ContextImpl) AddPos(dx, dy int16) (X, Y int16) {
	c.posX += dx
	c.posY += dy
	return c.Pos()
}

// SetPos puts the cursor at x, y (relative to the origin) and returns true. It
// returns false and leaves the cursor where it was when x or y is negative or
// beyond the context's width or height.
func (c *ContextImpl) SetPos(x, y int16) bool {
	if x > int16(c.w) || y > int16(c.h) || x < 0 || y < 0 {
		return false
	}
	c.posX = x
	c.posY = y
	return true
}

// Clone creates a child context sharing the underlying displayer and adjusting
// the drawing origin for a nested widget.
func (c *ContextImpl) Clone(widget Widget, W, H uint16) Context {
	x, y := c.DisplayPos()
	ret := NewContext(c.d, W, H, x, y)
	ret.widget = widget
	return &ret
}

// ChildContext fills dst as the context of a w×h child drawn where parent's
// cursor is (parent.DisplayPos), and returns it: what parent.Clone would
// return, without allocating. Containers keep dst between frames, so drawing
// a tree costs no allocation per container per frame (per band, with a
// banded framebuffer). Any parent works: a scroll's offset context reports
// its display position already moved, so the child needs nothing of the
// parent's type (falling back to their Clone allocated a context per draw
// for every container inside a Scroll). A parent that moves on its own (a
// *RandomContext, burn-in protection) is moved first, as its Clone did:
// Move is time-gated, so calling it per child is harmless.
func ChildContext(parent Context, dst *ContextImpl, widget Widget, W, H uint16) Context {
	if m, ok := parent.(Mover); ok {
		m.Move()
	}
	x, y := parent.DisplayPos()
	*dst = NewContext(parent.D(), W, H, x, y)
	dst.widget = widget
	return dst
}

// Mover is a context that moves itself when its time comes (RandomContext).
// ChildContext and Render call Move on a parent that has it, so any context can
// opt in to a per-child or per-frame hook.
type Mover interface{ Move() }
