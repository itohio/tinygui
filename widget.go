package ui

// UserCommand enumerates high-level inputs processed by widgets and containers.
type UserCommand byte

const (
	// IDLE is no command: nothing happened.
	IDLE UserCommand = iota
	// UP, DOWN, LEFT and RIGHT are the four directions of a pad or the keys of a
	// keyboard.
	UP
	DOWN
	LEFT
	RIGHT
	// NEXT and PREV step forward and back through items or values: a turn of an
	// encoder, one detent each.
	NEXT
	PREV
	// ENTER confirms, activates or opens the item that has the cursor.
	ENTER
	// ESC cancels: it leaves an edit (a value editor reverts) and clears the
	// selection.
	ESC
	// BACK goes up one level: the navigator's Back.
	BACK
	// DEL deletes (a character, an entry).
	DEL
	// RESET puts a value back to its default.
	RESET
	// SAVE and LOAD store and recall a setting or a preset.
	SAVE
	LOAD
	// LONG_UP to LONG_RESET are the long press of the key of the same name,
	// as gesture.Long and input.Map produce them.
	LONG_UP
	LONG_DOWN
	LONG_LEFT
	LONG_RIGHT
	LONG_ENTER
	LONG_ESC
	LONG_BACK
	LONG_DEL
	LONG_RESET
	// USER is the first code an application may define for its own commands:
	// USER, USER+1, and so on up to 255.
	USER UserCommand = 64
)

// Sizer is anything with a size in pixels: the room a widget has now.
type Sizer interface {
	Size() (width, height uint16)
}

// Hinter is a widget that can say how big it needs to be to show its content:
// a label's text, a button's caption, a container's children. Size is the
// room the widget has now; Hint is the room it wants. A layout that places
// children by their size uses Size, so a widget made to fit (NewFitLabel,
// NewFitButton) answers both with the same numbers.
type Hinter interface {
	Hint() (width, height uint16)
}

// Hint is w's wanted size: its Hint when it has one, else its Size.
func Hint(w Sizer) (width, height uint16) {
	if h, ok := w.(Hinter); ok {
		return h.Hint()
	}
	return w.Size()
}

// Widget describes the minimal contract every drawable component must fulfill.
// Implementations render themselves using the provided Context and may opt into
// additional behaviours such as selection or scrolling via separate interfaces.
type Widget interface {
	Sizer
	// Parent returns the parent widget of the widget.
	Parent() Widget
	SetParent(Widget)
	// Draw draws the widget into the context
	Draw(ctx Context)
	// Interact receives user command and does internal state changes.
	// Interact returns true if the interaction was handled.
	Interact(c UserCommand) bool
	// SetSelected marks the widget as holding the cursor (focus); the container
	// or navigator calls it as the cursor moves.
	SetSelected(s bool)
	// Selected reports whether the widget holds the cursor.
	Selected() bool
}

// FocusHandler may be implemented by widgets that need to be notified whenever
// they gain or lose focus within a navigable structure.
type FocusHandler interface {
	OnFocus()
	OnBlur()
}

// ActivationHandler may be implemented by widgets that perform work only while
// they are active (for example, value editors). container.Base calls them from
// SetActive, which the navigator calls on Enter (OnActivate) and Back
// (OnDeactivate); the navigator itself never calls them.
type ActivationHandler interface {
	OnActivate()
	OnDeactivate()
}

// Selectable marks widgets that should be considered during navigation.
// Non-selectable widgets are skipped by focus logic automatically.
type Selectable interface {
	CanSelect() bool
}

// VisibleHandler can be implemented by widgets that react to visibility changes.
type VisibleHandler interface {
	OnVisible(visible bool)
}

// ScrollHandler allows widgets to respond to scroll offset updates.
type ScrollHandler interface {
	OnScroll(offsetX, offsetY int16)
}

// SelectHandler is notified when a widget becomes (or stops being) selected.
type SelectHandler interface {
	OnSelect()
	OnDeselect()
}

// ExitHandler is invoked when a widget is exited (e.g. user backs out).
type ExitHandler interface {
	OnExit()
}

// EnableState allows navigation logic to skip disabled widgets.
type EnableState interface {
	Enabled() bool
}

// Scrollable declares support for manual scroll offset adjustments.
// Widgets that do not implement this interface remain static in their context.
type Scrollable interface {
	Scroll(dx, dy int16) bool
	ScrollOffset() (x, y int16)
}

// Navigable combines Widget behaviour with indexed child traversal so the
// Navigator can manage selection/activation for hierarchical layouts.
//
// A container whose items are edited in place (container.Base) is also an
// Activatable; one that acts at once, such as list.List, is not.
type Navigable interface {
	Widget
	Index() int
	SetIndex(index int)
	Item() Widget
	ChildCount() int
	Child(index int) Widget
}

// Activatable is a Navigable whose items can be active, that is edited in place:
// the Navigator calls SetActive on Enter and SetActive(-1) on Back, and Active
// says whether one is. A container without it (list.List) acts at once, so
// there is nothing to be active.
type Activatable interface {
	SetActive(index int)
	Active() bool
}

// WidgetBase implements common Widget bookkeeping (parent reference, size,
// selection). Embedding it keeps widgets lightweight without forcing extras.
type WidgetBase struct {
	parent   Widget
	Width    uint16
	Height   uint16
	selected bool
}

// NewWidgetBase constructs a WidgetBase with fixed width/height metadata.
func NewWidgetBase(width, height uint16) WidgetBase {
	return WidgetBase{
		Width:  width,
		Height: height,
	}
}

// Parent returns the widget this one was put in (set by its container), or nil.
func (c *WidgetBase) Parent() Widget { return c.parent }

// SetParent records the widget this one was put in; containers call it.
func (c *WidgetBase) SetParent(widget Widget) { c.parent = widget }

// SetSelected sets whether the widget holds the cursor.
func (c *WidgetBase) SetSelected(s bool) { c.selected = s }

// Selected reports whether the widget holds the cursor.
func (c *WidgetBase) Selected() bool { return c.selected }

// Size returns Width and Height.
func (c *WidgetBase) Size() (uint16, uint16) { return c.Width, c.Height }

// Interact handles only ESC, which it consumes (returns true) after clearing the
// selection; every other command is left to the embedding widget (false).
func (c *WidgetBase) Interact(cmd UserCommand) bool {
	if cmd != ESC {
		return false
	}

	if c.selected {
		c.selected = false
	}
	return true
}

// OverlayHost shows widgets on top of everything else (popups, dialogs,
// dropdown lists). Widgets find the host by walking up their parents.
// x, y are display coordinates.
type OverlayHost interface {
	Open(w Widget, x, y int16) bool
	Close(w Widget)
}

// FindOverlayHost returns the nearest OverlayHost above w, or nil.
func FindOverlayHost(w Widget) OverlayHost {
	for p := w.Parent(); p != nil; p = p.Parent() {
		if h, ok := p.(OverlayHost); ok {
			return h
		}
	}
	return nil
}
