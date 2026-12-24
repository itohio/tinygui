package container

import (
	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/layout"
)

// Scroll composes Base with scroll offsets while respecting parent contexts.
type Scroll struct {
	*Base[ui.Widget]

	offsetX   int16
	offsetY   int16
	contentW  uint16
	contentH  uint16
	observers []ScrollObserver

	// contexts reused every Draw (ui.ChildContext): no allocation per frame
	view, content       ui.ContextImpl
	viewOff, contentOff offsetContext
	measured            ui.ContextImpl // ChildPos's layout cursor, reused
}

// NewScroll returns a scroll-enabled container with a viewport of viewportW by
// viewportH. The content size is measured once, here, from widgets as they are:
// the widgets must not change size or number afterwards, or the scroll limits go
// stale.
func NewScroll(viewportW, viewportH uint16, lay layout.Strategy, widgets ...ui.Widget) *Scroll {
	options := []Option[ui.Widget]{
		WithLayout[ui.Widget](lay),
	}
	if len(widgets) > 0 {
		options = append(options, WithChildren[ui.Widget](widgets...))
	}
	c := &Scroll{
		Base: New[ui.Widget](viewportW, viewportH, options...),
	}
	c.refreshContentSize()
	return c
}

// Scroll adjusts internal offsets; returns true when a visible change occurred.
func (s *Scroll) Scroll(dx, dy int16) bool {
	if dx == 0 && dy == 0 {
		return false
	}
	prevX, prevY := s.offsetX, s.offsetY
	s.offsetX += dx
	s.offsetY += dy
	s.clampOffsets()
	if s.offsetX == prevX && s.offsetY == prevY {
		return false
	}
	s.notify(ScrollChange{
		DX:      s.offsetX - prevX,
		DY:      s.offsetY - prevY,
		OffsetX: s.offsetX,
		OffsetY: s.offsetY,
	})
	return true
}

// ChildPos is where child i starts in the content (the layout pass that sizes the
// container, as Draw lays the children out), without allocating. ok is false when
// i is outside the children, or when the layout says its context is full before it
// gets to child i: that child has no position.
func (s *Scroll) ChildPos(i int) (x, y int16, ok bool) {
	_, _, x, y, ok = walkLayout(&s.measured, s.layouter, 0, 0, s.paddingX, s.paddingY, s.Items, i)
	return x, y, ok
}

// ScrollOffset reports the current scroll offsets.
func (s *Scroll) ScrollOffset() (int16, int16) {
	return s.offsetX, s.offsetY
}

// AddObserver registers a ScrollObserver to receive offset changes.
func (s *Scroll) AddObserver(observer ScrollObserver) {
	s.observers = append(s.observers, observer)
}

// Draw renders only children that intersect the visible area.
func (s *Scroll) Draw(ctx ui.Context) {
	w, h := s.Size()
	s.viewOff = offsetContext{
		Context: ui.ChildContext(ctx, &s.view, s, w, h),
		dx:      s.offsetX,
		dy:      s.offsetY,
	}
	s.drawVisible(int16(w), int16(h))
}

func (s *Scroll) notify(change ScrollChange) {
	for _, obs := range s.observers {
		obs.OnScrollChange(change)
	}
	for _, item := range s.Items {
		if handler, ok := item.(ui.ScrollHandler); ok {
			handler.OnScroll(s.offsetX, s.offsetY)
		}
	}
}

func (s *Scroll) refreshContentSize() {
	if s.layouter == nil {
		s.contentW = s.Width
		s.contentH = s.Height
		return
	}
	w, h := determineSize[ui.Widget](0, 0, s.layouter, s.Items)
	s.contentW = w
	s.contentH = h
	s.clampOffsets()
}

func (s *Scroll) clampOffsets() {
	s.offsetX = clamp16(s.offsetX, 0, s.maxOffsetX())
	s.offsetY = clamp16(s.offsetY, 0, s.maxOffsetY())
}

func (s *Scroll) maxOffsetX() int16 {
	viewportW, _ := s.Size()
	if s.contentW <= viewportW {
		return 0
	}
	return int16(s.contentW - viewportW)
}

func (s *Scroll) maxOffsetY() int16 {
	_, viewportH := s.Size()
	if s.contentH <= viewportH {
		return 0
	}
	return int16(s.contentH - viewportH)
}

func (s *Scroll) drawVisible(viewportW, viewportH int16) {
	// Children are laid out in content space (offsetContext shifts them on
	// screen), so the layout context must span the content, not the viewport:
	// layouts stop at the context bounds. Visibility is still tested against
	// the viewport.
	layoutW, layoutH := s.contentW, s.contentH
	if layoutW < uint16(viewportW) {
		layoutW = uint16(viewportW)
	}
	if layoutH < uint16(viewportH) {
		layoutH = uint16(viewportH)
	}
	// what s.viewOff.Clone would return, built in place
	s.contentOff = offsetContext{
		Context: ui.ChildContext(s.viewOff.Context, &s.content, s, layoutW, layoutH),
		dx:      s.viewOff.dx,
		dy:      s.viewOff.dy,
	}
	localCtx := &s.contentOff
	originX, originY := localCtx.Start()
	for i, item := range s.Items {
		itemW, itemH := item.Size()
		displayX, displayY := localCtx.DisplayPos()
		visible := intersectsRect(displayX, displayY, int16(itemW), int16(itemH), originX, originY, viewportW, viewportH)
		s.setVisibility(i, item, visible)
		if visible {
			item.Draw(localCtx)
		}
		if !visible {
			if s.layouter != nil && !s.layouter(localCtx, item) {
				break
			}
			continue
		}
		if s.layouter != nil && !s.layouter(localCtx, item) {
			break
		}
	}
}

type offsetContext struct {
	ui.Context
	dx int16
	dy int16
}

func (o *offsetContext) DisplayPos() (int16, int16) {
	x, y := o.Context.DisplayPos()
	return x - o.dx, y - o.dy
}

func (o *offsetContext) Clone(widget ui.Widget, W, H uint16) ui.Context {
	return &offsetContext{
		Context: o.Context.Clone(widget, W, H),
		dx:      o.dx,
		dy:      o.dy,
	}
}

func clamp16(v, min, max int16) int16 {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}
