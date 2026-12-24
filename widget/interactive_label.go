package widget

import (
	"image/color"
	"strconv"
	"unicode/utf8"
	"unsafe"

	ui "github.com/itohio/tinygui"
)

// InteractiveLabel composes a Label with numeric editing behaviour.
type InteractiveLabel[T Number] struct {
	*Label

	numEditor[T]

	// formatter: nil shows the number (strconv: as fmt's %v prints a plain
	// number). A String method of T isn't used: names come from WithFormatter.
	formatter func(T) string
	text      [40]byte // the shown text, rebuilt per draw without allocating
}

// NewInteractiveLabel constructs an interactive label using options. Unless
// options say otherwise the range is 0 to 1 and both steps are 1, so set
// WithRange (and WithSteps) or an integer label can only hold 0 or 1.
func NewInteractiveLabel[T Number](width, height uint16, opts ...InteractiveOption[T]) *InteractiveLabel[T] {
	l := &InteractiveLabel[T]{numEditor: numEditor[T]{editCore: newEditCore[T]()}}

	label := NewLabel(width, height, nil, nil, color.RGBA{})
	label.SetTextProvider(func() string { return l.displayText() })
	l.Label = label

	for _, opt := range opts {
		opt.applyToLabel(l)
	}

	l.resetDefaults()
	l.load()
	return l
}

// Enabled reports whether the label accepts commands.
func (l *InteractiveLabel[T]) Enabled() bool {
	return l.enabled
}

// SetEnabled toggles interaction ability.
func (l *InteractiveLabel[T]) SetEnabled(v bool) {
	l.enabled = v
	if !v {
		l.SetSelected(false)
	}
}

// Interact handles user commands.
func (l *InteractiveLabel[T]) Interact(cmd ui.UserCommand) bool {
	switch l.interact(cmd, l.Selected()) {
	case editHandled:
		return true
	case editCommitted:
		l.SetSelected(false)
		return true
	case editPassed:
		return l.Label.WidgetBase.Interact(cmd)
	}
	return false
}

// OnSelect prepares for editing.
func (l *InteractiveLabel[T]) OnSelect() {
	if !l.enabled {
		return
	}
	l.selecting = true
	l.load()
}

// OnDeselect clears selection state.
func (l *InteractiveLabel[T]) OnDeselect() {
	l.selecting = false
}

// OnExit reverts pending edits.
func (l *InteractiveLabel[T]) OnExit() {
	l.revert()
	l.selecting = false
}

// SetSelected overrides label selection to hook editing lifecycle.
func (l *InteractiveLabel[T]) SetSelected(sel bool) {
	prev := l.Selected()
	l.Label.SetSelected(sel)
	if sel && !prev {
		l.OnSelect()
	}
	if !sel && prev {
		l.OnDeselect()
	}
}

func (l *InteractiveLabel[T]) displayText() string {
	v := l.pending
	if !l.selecting && l.external != nil {
		// not editing: show the bound value as it is now, even if something
		// else changed it (it was loaded only when editing began)
		v = clamp(l.min, l.max, *l.external)
	}
	marked := l.enabled && l.Selected()
	n := 0
	if marked {
		n = copy(l.text[:], markOpen)
	}
	if l.formatter != nil {
		// copied into the fixed buffer, cut at a rune boundary with room for
		// the closing mark: a longer text never grows (allocates) a buffer
		room := len(l.text) - n
		if marked {
			room -= len(markClose)
		}
		n += copy(l.text[n:], cutRunes(l.formatter(v), room))
	} else {
		n = len(appendNumber(l.text[:n], v)) // ≤ 24 bytes: fits beside both marks
	}
	if marked {
		n += copy(l.text[n:], markClose)
	}
	if n == 0 {
		return ""
	}
	// a view of l.text, valid until the next displayText (Label reads it
	// during Draw; Label.Text's doc says so)
	return unsafe.String(&l.text[0], n)
}

// cutRunes is s cut to at most room bytes, at a rune boundary: a rune that the
// cut would split is dropped whole, so the result is always valid UTF-8 when s is.
func cutRunes(s string, room int) string {
	if len(s) <= room {
		return s
	}
	s = s[:room]
	for len(s) > 0 { // drop a rune cut in half
		if r, size := utf8.DecodeLastRuneInString(s); r != utf8.RuneError || size > 1 {
			break
		}
		s = s[:len(s)-1]
	}
	return s
}

const (
	markOpen  = "▲ "
	markClose = " ▼"
)

// appendNumber appends v as fmt's %v prints it, without fmt and without
// converting v to an interface (which heap-allocates a float64 on 32-bit
// TinyGo targets).
func appendNumber[T Number](b []byte, v T) []byte {
	var half T = 1
	half /= 2
	switch {
	case half != 0: // a float type
		bits := 64
		if unsafe.Sizeof(v) == 4 {
			bits = 32
		}
		return strconv.AppendFloat(b, float64(v), 'g', -1, bits)
	case v < 0:
		return strconv.AppendInt(b, int64(v), 10)
	default:
		return strconv.AppendUint(b, uint64(v), 10)
	}
}

func (l *InteractiveLabel[T]) load() {
	var zero T
	l.numEditor.load(zero)
}
