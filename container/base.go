package container

import (
	"time"

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/layout"
)

// Base provides common container behaviour for slices of widgets.
type Base[T ui.Widget] struct {
	ui.WidgetBase
	layouter layout.Strategy
	arranger layout.Arranger
	rects    []layout.Rect  // arranger output, reused
	ctx      ui.ContextImpl // children's context, reused every Draw
	lastTime time.Time
	index    int
	active   bool

	Timeout time.Duration
	Items   []T
	// visible[i] is whether Items[i] was visible at the last Draw (a slice,
	// not a map keyed by widget: TinyGo hashes non-pointer interface keys by
	// reflection and allocated on every lookup, every child, every frame)
	visible []int8 // -1 not drawn yet, 0 hidden, 1 visible
	// shown[i] is the child visible[i] belongs to: a child replaced in place
	// (same index, same length) is told as if first drawn, the old one told
	// it is gone (found in review)
	shown []ui.Widget

	paddingX int16
	paddingY int16
	marginX  int16
	marginY  int16
}

// Option configures a container at construction time.
type Option[T ui.Widget] func(*Base[T])

// WithLayout applies a layout strategy.
func WithLayout[T ui.Widget](strategy layout.Strategy) Option[T] {
	return func(c *Base[T]) {
		c.layouter = strategy
	}
}

// WithArranger places the children with an arranger (rows and columns with
// weights and alignment, wrapping rows, tables, anchored stacks) instead of
// a cursor strategy. It is re-run on every Draw, so children that change
// size are laid out again. With a zero width or height the container takes
// the size the arranger measures, if it is a layout.Measurer.
func WithArranger[T ui.Widget](a layout.Arranger) Option[T] {
	return func(c *Base[T]) {
		c.arranger = a
	}
}

// Len and SizeAt let arrangers read the children's sizes (layout.Sizes).
func (c *Base[T]) Len() int { return len(c.Items) }

// SizeAt is the size of child i; with Len it makes the container a layout.Sizes.
func (c *Base[T]) SizeAt(i int) (uint16, uint16) { return c.Items[i].Size() }

// Hint is the size the children need: what the arranger measures for them
// plus the container's margins and padding, or the container's own size when
// its arranger cannot measure.
func (c *Base[T]) Hint() (uint16, uint16) {
	m, ok := c.arranger.(layout.Measurer)
	if !ok {
		return c.Size()
	}
	w, h := m.Measure(c)
	return w + uint16(2*(c.marginX+c.paddingX)), h + uint16(2*(c.marginY+c.paddingY))
}

// WithChildren appends child widgets to the container.
func WithChildren[T ui.Widget](children ...T) Option[T] {
	return func(c *Base[T]) {
		for _, child := range children {
			c.Items = append(c.Items, child)
			child.SetParent(c)
		}
	}
}

// WithTimeout overrides the idle timeout.
func WithTimeout[T ui.Widget](timeout time.Duration) Option[T] {
	return func(c *Base[T]) {
		c.Timeout = timeout
	}
}

// WithPadding sets inner padding applied before laying out children.
func WithPadding[T ui.Widget](px, py int16) Option[T] {
	return func(c *Base[T]) {
		c.paddingX = px
		c.paddingY = py
	}
}

// WithMargin sets outer margins applied inside the container bounds.
func WithMargin[T ui.Widget](mx, my int16) Option[T] {
	return func(c *Base[T]) {
		c.marginX = mx
		c.marginY = my
	}
}

// walkLayout lays widgets out with l in ctx, which it resets to a context of boxW by
// boxH (0 for as large as it gets) with its cursor at (padX, padY), and returns the bounding size of the widgets
// (from the origin) and where widgets[target] starts. With target < 0 it lays all of
// them out and reports no position; with a target it stops at it, or earlier when l
// says the context is full, and found tells which. determineSize and ScrollChoice both
// read their per-child positions from it.
func walkLayout[T ui.Widget](ctx *ui.ContextImpl, l layout.Strategy, boxW, boxH uint16, padX, padY int16, widgets []T, target int) (w, h uint16, x, y int16, found bool) {
	if boxW == 0 {
		boxW = 0x7FFF
	}
	if boxH == 0 {
		boxH = 0x7FFF
	}
	*ctx = ui.NewContext(nil, boxW, boxH, 0, 0)
	ctx.SetPos(padX, padY)
	for i, widget := range widgets {
		cx, cy := ctx.DisplayPos()
		wW, wH := widget.Size()
		if i == target {
			return w, h, cx, cy, true
		}

		wCandidate := uint32(cx) + uint32(wW)
		hCandidate := uint32(cy) + uint32(wH)
		if w < uint16(wCandidate) {
			w = uint16(wCandidate)
		}
		if h < uint16(hCandidate) {
			h = uint16(hCandidate)
		}
		if l != nil && !l(ctx, widget) && target >= 0 {
			break
		}
	}
	return w, h, 0, 0, false
}

// determineSize is the size the layout gives widgets, for a container built without one.
// A width or height that was given is the context the layout wraps in.
// Setup only: it allocates a context; New calls it, a frame never does.
//
//tinygui:setup
func determineSize[T ui.Widget](width, height uint16, l layout.Strategy, widgets []T) (uint16, uint16) {
	var ctx ui.ContextImpl
	w, h, _, _, _ := walkLayout(&ctx, l, width, height, 0, 0, widgets, -1)
	if width != 0 {
		w = width
	}
	if height != 0 {
		h = height
	}
	return w, h
}

// New constructs a container configured by options.
func New[T ui.Widget](width, height uint16, opts ...Option[T]) *Base[T] {
	c := &Base[T]{
		WidgetBase: ui.NewWidgetBase(width, height),
		lastTime:   time.Now(),
		index:      -1,
		Timeout:    10 * time.Second,
	}
	for _, opt := range opts {
		opt(c)
	}
	c.sizeToContent(width, height)
	// sized here, not on the first draw: the first draw (a page shown for
	// the first time) allocates nothing; the guards in drawArranged and
	// setVisibility only resize when Items is replaced later
	if c.arranger != nil {
		c.rects = make([]layout.Rect, len(c.Items))
	}
	c.resetVisibility()
	return c
}

// sizeToContent gives a container built with a zero width or height the size of
// its content: from the arranger's Measure (plus margins and padding), and from
// the layouter's determineSize. A fixed size is left as it is. Setup only.
func (c *Base[T]) sizeToContent(width, height uint16) {
	if width != 0 && height != 0 {
		return
	}
	if _, ok := c.arranger.(layout.Measurer); c.arranger != nil && !ok {
		// it would stay 0×0 and draw nothing (review R-TG-1 L6)
		panic("container.New: a zero width or height needs an arranger that can measure its children (layout.Measurer); give layout.Wrap a fixed size")
	}
	if m, ok := c.arranger.(layout.Measurer); ok {
		w, h := m.Measure(c)
		if width == 0 {
			c.Width = w + uint16(2*(c.marginX+c.paddingX))
		}
		if height == 0 {
			c.Height = h + uint16(2*(c.marginY+c.paddingY))
		}
	}
	if c.layouter != nil {
		w, h := determineSize(width, height, c.layouter, c.Items)
		if width == 0 {
			c.Width = w
		}
		if height == 0 {
			c.Height = h
		}
	}
}

// Draw renders the container and its children using the configured layout.
func (c *Base[T]) Draw(ctx ui.Context) {
	innerW := int16(c.Width) - 2*c.marginX
	innerH := int16(c.Height) - 2*c.marginY
	if innerW < 0 {
		innerW = 0
	}
	if innerH < 0 {
		innerH = 0
	}
	localCtx := ui.ChildContext(ctx, &c.ctx, c, uint16(innerW), uint16(innerH))
	localCtx.SetPos(c.marginX+c.paddingX, c.marginY+c.paddingY)
	if c.arranger != nil {
		c.drawArranged(localCtx, innerW-2*c.paddingX, innerH-2*c.paddingY)
		return
	}

	for i, item := range c.Items {
		visible := childVisible(localCtx, item)
		c.setVisibility(i, item, visible)
		if !visible {
			if c.layouter != nil && !c.layouter(localCtx, item) {
				return
			}
			continue
		}
		if inClip(localCtx, item) { // a band it doesn't reach: nothing to draw
			item.Draw(localCtx)
		}
		if c.layouter == nil {
			continue
		}
		if !c.layouter(localCtx, item) {
			return
		}
	}
}

func (c *Base[T]) drawArranged(ctx ui.Context, w, h int16) {
	if cap(c.rects) < len(c.Items) {
		c.rects = make([]layout.Rect, len(c.Items))
	}
	rects := c.rects[:len(c.Items)]
	c.arranger.Arrange(uint16(max(w, 0)), uint16(max(h, 0)), c, rects)
	ox, oy := c.marginX+c.paddingX, c.marginY+c.paddingY
	for i, item := range c.Items {
		// by delta, not SetPos: SetPos refuses a position outside the box
		// (a centred child taller than its line, an anchor pulled out by a
		// negative offset, an overflowing centred block) and the child was
		// drawn where the previous one was (review R-TG-1 L1)
		px, py := ctx.Pos()
		ctx.AddPos(ox+rects[i].X-px, oy+rects[i].Y-py)
		visible := childVisible(ctx, item)
		c.setVisibility(i, item, visible)
		if visible && inClip(ctx, item) {
			item.Draw(ctx)
		}
	}
}

// Interact dispatches navigation commands to children or handles focus changes.
func (c *Base[T]) Interact(cmd ui.UserCommand) bool {
	if cmd == ui.IDLE {
		return c.handleIDLE()
	}
	c.lastTime = time.Now()

	if !c.active {
		return c.handleInactive(cmd)
	}

	if c.index < 0 || c.index >= len(c.Items) {
		return c.handleInactive(cmd)
	}

	return c.Items[c.index].Interact(cmd)
}

// SetIndex selects a child by index and adjusts focus.
func (c *Base[T]) SetIndex(a int) {
	prev := c.currentItem()
	target := c.clampIndex(a)
	if c.index == target {
		return
	}

	for i, item := range c.Items {
		selected := i == target
		item.SetSelected(selected)
		c.notifySelection(item, selected)
	}

	c.index = target
	if target < 0 {
		c.active = false
	} else {
		c.touchIdle() // a focus move is activity, though it did not come through Interact
	}
	focusTransition(prev, c.currentItem())
}

// touchIdle restarts the idle timer: the focus is cleared after Timeout
// without activity. SetIndex calls it for a move to a child, and Pages calls it
// when it shows the page, whose clock ran while it was off screen. The clearing
// itself (SetIndex(-1)) is not activity.
func (c *Base[T]) touchIdle() { c.lastTime = time.Now() }

// Index returns the currently selected child index.
func (c *Base[T]) Index() int {
	return c.index
}

var _ ui.Activatable = (*Base[ui.Widget])(nil)

// SetActive makes child a the active one; it does not toggle. It selects a
// (SetIndex), ends the activity of the child that was active (OnExit, and
// OnDeactivate for an ui.ActivationHandler) and starts a's (OnActivate). A
// negative a deactivates the active child and clears the selection.
func (c *Base[T]) SetActive(a int) {
	prev := c.currentItem()
	wasActive := c.active && prev != nil

	if a < 0 {
		if wasActive {
			activationTransition(prev, false)
			c.notifyExit(prev)
		}
		c.active = false
		c.SetIndex(-1)
		return
	}

	c.SetIndex(a)
	next := c.currentItem()
	if next == nil {
		if wasActive {
			activationTransition(prev, false)
			c.notifyExit(prev)
		}
		c.active = false
		return
	}

	if wasActive && prev != nil && prev != next {
		activationTransition(prev, false)
		c.notifyExit(prev)
	}

	c.active = true
	activationTransition(next, true)
}

// Active reports whether the selected child is currently active.
func (c *Base[T]) Active() bool {
	return c.active
}

// Item returns the currently selected child or nil.
func (c *Base[T]) Item() ui.Widget {
	if c.index < 0 || c.index >= len(c.Items) {
		return nil
	}
	return c.Items[c.index]
}

// ChildCount returns the number of children.
func (c *Base[T]) ChildCount() int {
	return len(c.Items)
}

// Child returns the child at a specific index or nil if out of range.
func (c *Base[T]) Child(index int) ui.Widget {
	if index < 0 || index >= len(c.Items) {
		return nil
	}
	return c.Items[index]
}

func (c *Base[T]) handleIDLE() bool {
	if time.Since(c.lastTime) > c.Timeout {
		c.SetIndex(-1)
	}
	return false
}

func (c *Base[T]) handleInactive(cmd ui.UserCommand) bool {
	switch cmd {
	case ui.PREV:
		if c.index > 0 {
			c.SetIndex(c.index - 1)
		}
		return true
	case ui.NEXT:
		if c.index+1 >= len(c.Items) {
			return true
		}
		c.SetIndex(c.index + 1)
		return true
	case ui.ENTER:
		if c.index < 0 || c.index >= len(c.Items) {
			return false
		}
		c.active = true
	default:
		return c.WidgetBase.Interact(cmd)
	}

	return false
}

func (c *Base[T]) currentItem() ui.Widget {
	if c.index < 0 || c.index >= len(c.Items) {
		return nil
	}
	return c.Items[c.index]
}

func (c *Base[T]) clampIndex(a int) int {
	if len(c.Items) == 0 {
		return -1
	}
	if a < -1 {
		return -1
	}
	maxIndex := len(c.Items) - 1
	if a > maxIndex {
		return maxIndex
	}
	return a
}

// resetVisibility sizes the visibility record to Items, every child not
// yet drawn (-1).
func (c *Base[T]) resetVisibility() {
	if cap(c.visible) < len(c.Items) {
		c.visible = make([]int8, len(c.Items))
		c.shown = make([]ui.Widget, len(c.Items))
	}
	c.visible = c.visible[:len(c.Items)]
	c.shown = c.shown[:len(c.Items)]
	for j := range c.visible {
		c.visible[j] = -1
		c.shown[j] = nil
	}
}

// setVisibility records child i's visibility and tells the child when it
// changes, or when it is first drawn.
func (c *Base[T]) setVisibility(i int, item ui.Widget, visible bool) {
	if len(c.visible) != len(c.Items) { // Items replaced since New
		c.resetVisibility()
	}
	if c.shown[i] != item { // a different child at this index
		if old := c.shown[i]; old != nil && c.visible[i] == 1 {
			if handler, ok := old.(ui.VisibleHandler); ok {
				handler.OnVisible(false)
			}
		}
		c.shown[i], c.visible[i] = item, -1
	}
	v := int8(0)
	if visible {
		v = 1
	}
	if c.visible[i] == v {
		return
	}
	c.visible[i] = v
	if handler, ok := item.(ui.VisibleHandler); ok {
		handler.OnVisible(visible)
	}
}

func (c *Base[T]) notifySelection(item ui.Widget, selected bool) {
	if handler, ok := item.(ui.SelectHandler); ok {
		if selected {
			handler.OnSelect()
		} else {
			handler.OnDeselect()
		}
	}
}

func (c *Base[T]) notifyExit(item ui.Widget) {
	if handler, ok := item.(ui.ExitHandler); ok {
		handler.OnExit()
	}
}
