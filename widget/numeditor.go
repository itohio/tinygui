package widget

import ui "github.com/itohio/tinygui"

// editCore is what every interactive numeric widget keeps: the range that
// clamps edits, the two step sizes, and the enabled and editing flags.
type editCore[T Number] struct {
	min, max  T
	stepSmall T
	stepLarge T
	enabled   bool
	selecting bool
}

func newEditCore[T Number]() editCore[T] {
	return editCore[T]{min: 0, max: 1, stepSmall: 1, stepLarge: 1, enabled: true}
}

// resetDefaults fills a zero step and puts the range in order.
func (c *editCore[T]) resetDefaults() {
	if c.stepSmall == 0 {
		c.stepSmall = 1
	}
	if c.stepLarge == 0 {
		c.stepLarge = c.stepSmall
	}
	if c.min > c.max {
		c.min, c.max = c.max, c.min
	}
}

func (c *editCore[T]) setRange(min, max T) {
	c.min, c.max = min, max
	if c.min > c.max {
		c.min, c.max = c.max, c.min
	}
}

// numEditor is the edit state of a single-value interactive widget (label or
// gauge): a bound value, the pending edit and the value to go back to.
type numEditor[T Number] struct {
	editCore[T]
	external *T
	onCommit func(T)
	pending  T
	original T
}

// editResult says what a numEditor made of a command.
type editResult uint8

const (
	editIgnored   editResult = iota // not for the editor: the widget returns false
	editHandled                     // consumed: the widget returns true
	editCommitted                   // consumed, and the widget leaves editing
	editPassed                      // the widget hands it to its base widget
)

// interact applies a command; selected is whether the widget is selected.
func (e *numEditor[T]) interact(cmd ui.UserCommand, selected bool) editResult {
	if !e.enabled {
		return editIgnored
	}
	switch cmd {
	case ui.UP, ui.NEXT:
		e.adjust(e.stepSmall)
	case ui.DOWN, ui.PREV:
		e.adjust(-e.stepSmall)
	case ui.LONG_UP, ui.RIGHT:
		e.adjust(e.stepLarge)
	case ui.LONG_DOWN, ui.LEFT:
		e.adjust(-e.stepLarge)
	case ui.ENTER:
		if !selected {
			return editIgnored
		}
		e.commit()
		return editCommitted
	case ui.BACK, ui.ESC:
		if !selected {
			return editIgnored
		}
		e.revert()
		// ESC is the base widget's to deselect: the edit ends with it. BACK
		// goes up with the edit still open (the app's Back ends it).
		e.selecting = e.selecting && cmd != ui.ESC
		return editPassed
	default:
		return editPassed
	}
	return editHandled
}

// load starts an edit from the bound value (from, clamped, when none is bound).
func (e *numEditor[T]) load(from T) {
	if e.external != nil {
		from = *e.external
	}
	from = clamp(e.min, e.max, from)
	e.pending = from
	e.original = from
}

func (e *numEditor[T]) adjust(delta T) {
	if !e.selecting {
		return
	}
	e.pending = clamp(e.min, e.max, e.pending+delta)
}

func (e *numEditor[T]) commit() {
	e.pending = clamp(e.min, e.max, e.pending)
	e.original = e.pending
	if e.external != nil {
		*e.external = e.pending
	}
	if e.onCommit != nil {
		e.onCommit(e.pending)
	}
}

func (e *numEditor[T]) revert() { e.pending = e.original }
