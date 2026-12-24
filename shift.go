package ui

// Shifted is a widget drawn moved by DX and DY from where its parent puts it:
// the offset wrapper for a bar four pixels below its slot or a label that starts
// after the text before it. Size, Interact, selection and the rest are the
// wrapped widget's; only Draw differs. Only the Widget methods are forwarded:
// the wrapped widget's optional interfaces (Navigable, Activator, Hinter, ...)
// are not visible through a Shifted.
type Shifted struct {
	Widget
	DX, DY int16
	ctx    shiftedContext
}

// Shift wraps w so that it is drawn dx, dy from its slot (either sign). The
// wrapper keeps one context for the whole life of the widget, so drawing
// allocates nothing. Setup only: Shift itself allocates the wrapper.
//
//tinygui:setup
func Shift(w Widget, dx, dy int16) *Shifted {
	return &Shifted{Widget: w, DX: dx, DY: dy}
}

// Draw draws the wrapped widget through a context moved by DX, DY.
func (s *Shifted) Draw(ctx Context) {
	s.ctx = shiftedContext{Context: ctx, dx: s.DX, dy: s.DY}
	s.Widget.Draw(&s.ctx)
}

// shiftedContext reports its display position moved; everything else is the
// parent's. Containers take their children's place from DisplayPos (ChildContext),
// so a container inside a Shifted moves with it.
type shiftedContext struct {
	Context
	dx, dy int16
}

func (c *shiftedContext) DisplayPos() (int16, int16) {
	x, y := c.Context.DisplayPos()
	return x + c.dx, y + c.dy
}

// Clone makes the child context at the moved position, as ContextImpl.Clone does
// for the unmoved one.
func (c *shiftedContext) Clone(widget Widget, w, h uint16) Context {
	x, y := c.DisplayPos()
	ret := NewContext(c.D(), w, h, x, y)
	ret.widget = widget
	return &ret
}
