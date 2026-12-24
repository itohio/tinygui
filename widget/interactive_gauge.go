package widget

import (
	"image/color"

	ui "github.com/itohio/tinygui"
)

// InteractiveGauge provides editable control over a Gauge value.
type InteractiveGauge[T Number] struct {
	*Gauge[T]
	numEditor[T]
}

// InteractiveGaugeOption configures the interactive gauge.
type InteractiveGaugeOption[T Number] func(*InteractiveGauge[T])

// NewInteractiveGauge constructs an interactive gauge whose orientation follows
// its size. Unless options say otherwise the range is 0 to 1 and both steps are
// 1, so set WithRange (and WithSteps) for any other range.
func NewInteractiveGauge[T Number](width, height uint16, opts ...InteractiveOption[T]) *InteractiveGauge[T] {
	g := &InteractiveGauge[T]{numEditor: numEditor[T]{editCore: newEditCore[T]()}}
	g.Gauge = NewGauge(width, height, &g.pending, g.min, g.max, color.RGBA{255, 255, 255, 255}, color.RGBA{})

	for _, opt := range opts {
		opt.applyToGauge(g)
	}

	g.resetDefaults()
	g.load()
	return g
}

// HorizontalInteractiveGauge is preserved for backwards compatibility.
//
// Deprecated: use InteractiveGauge.
type HorizontalInteractiveGauge[T Number] = InteractiveGauge[T]

// VerticalInteractiveGauge is preserved for backwards compatibility.
//
// Deprecated: use InteractiveGauge.
type VerticalInteractiveGauge[T Number] = InteractiveGauge[T]

// NewHorizontalInteractiveGauge is NewInteractiveGauge; the orientation follows
// the size, not the constructor.
//
// Deprecated: use NewInteractiveGauge.
func NewHorizontalInteractiveGauge[T Number](width, height uint16, opts ...InteractiveOption[T]) *InteractiveGauge[T] {
	return NewInteractiveGauge(width, height, opts...)
}

// NewVerticalInteractiveGauge is NewInteractiveGauge; the orientation follows
// the size, not the constructor.
//
// Deprecated: use NewInteractiveGauge.
func NewVerticalInteractiveGauge[T Number](width, height uint16, opts ...InteractiveOption[T]) *InteractiveGauge[T] {
	return NewInteractiveGauge(width, height, opts...)
}

func (g *InteractiveGauge[T]) resetDefaults() {
	g.editCore.resetDefaults()
	if g.Gauge != nil {
		g.Min = g.min
		g.Max = g.max
	}
}

func (g *InteractiveGauge[T]) load() {
	g.numEditor.load(g.min)
	if g.Gauge != nil {
		g.Min = g.min
		g.Max = g.max
		g.Value = &g.pending
	}
}

// Enabled reports whether the gauge accepts commands.
func (g *InteractiveGauge[T]) Enabled() bool { return g.enabled }

// SetEnabled toggles interaction ability.
func (g *InteractiveGauge[T]) SetEnabled(v bool) {
	g.enabled = v
	if !v {
		g.SetSelected(false)
	}
}

// Interact handles user commands.
func (g *InteractiveGauge[T]) Interact(cmd ui.UserCommand) bool {
	switch g.interact(cmd, g.Selected()) {
	case editHandled:
		return true
	case editCommitted:
		g.SetSelected(false)
		return true
	case editPassed:
		return g.Gauge.WidgetBase.Interact(cmd)
	}
	return false
}

// OnSelect prepares for editing.
func (g *InteractiveGauge[T]) OnSelect() {
	if !g.enabled {
		return
	}
	g.selecting = true
	g.load()
}

// OnDeselect clears selection state.
func (g *InteractiveGauge[T]) OnDeselect() { g.selecting = false }

// OnExit reverts pending edits.
func (g *InteractiveGauge[T]) OnExit() {
	g.revert()
	g.selecting = false
}

// SetSelected overrides selection to hook editing lifecycle.
func (g *InteractiveGauge[T]) SetSelected(sel bool) {
	prev := g.Selected()
	g.Gauge.SetSelected(sel)
	if sel && !prev {
		g.OnSelect()
	}
	if !sel && prev {
		g.OnDeselect()
	}
}

// InteractiveMultiGauge provides editable control over MultiGauge values.
type InteractiveMultiGauge[T Number] struct {
	*MultiGauge[T]
	editCore[T]
	values      *[]T
	onCommit    func([]T)
	active      int
	pending     [maxGaugeSegments]T
	original    [maxGaugeSegments]T
	pendingView []T
}

// InteractiveMultiGaugeOption customises the multivalue gauge.
type InteractiveMultiGaugeOption[T Number] func(*InteractiveMultiGauge[T])

// NewInteractiveMultiGauge constructs a multivalue gauge.
func NewInteractiveMultiGauge[T Number](width, height uint16, opts ...InteractiveOption[T]) *InteractiveMultiGauge[T] {
	g := &InteractiveMultiGauge[T]{editCore: newEditCore[T]()}
	g.pendingView = g.pending[:0]
	g.MultiGauge = NewMultiGauge(width, height, g.min, g.max, &g.pendingView, nil, color.RGBA{}, color.RGBA{255, 255, 255, 255})

	for _, opt := range opts {
		opt.applyToMulti(g)
	}

	g.resetDefaults()
	g.load()
	return g
}

// HorizontalInteractiveMultiGauge is an alias for compatibility.
//
// Deprecated: use InteractiveMultiGauge.
type HorizontalInteractiveMultiGauge[T Number] = InteractiveMultiGauge[T]

// VerticalInteractiveMultiGauge is an alias for compatibility.
//
// Deprecated: use InteractiveMultiGauge.
type VerticalInteractiveMultiGauge[T Number] = InteractiveMultiGauge[T]

// NewHorizontalInteractiveMultiGauge wraps the new constructor.
//
// Deprecated: use NewInteractiveMultiGauge.
func NewHorizontalInteractiveMultiGauge[T Number](width, height uint16, opts ...InteractiveOption[T]) *InteractiveMultiGauge[T] {
	return NewInteractiveMultiGauge(width, height, opts...)
}

// NewVerticalInteractiveMultiGauge wraps the new constructor.
//
// Deprecated: use NewInteractiveMultiGauge.
func NewVerticalInteractiveMultiGauge[T Number](width, height uint16, opts ...InteractiveOption[T]) *InteractiveMultiGauge[T] {
	return NewInteractiveMultiGauge(width, height, opts...)
}

func (g *InteractiveMultiGauge[T]) load() {
	n := 0
	if g.values != nil {
		for ; n < len(*g.values) && n < len(g.pending); n++ {
			v := clamp(g.min, g.max, (*g.values)[n])
			g.pending[n] = v
			g.original[n] = v
		}
	}
	g.pendingView = g.pending[:n]
	g.Values = &g.pendingView
	g.Min = g.min
	g.Max = g.max
}

// Enabled reports whether the gauge accepts commands.
func (g *InteractiveMultiGauge[T]) Enabled() bool { return g.enabled }

// SetEnabled toggles interaction ability.
func (g *InteractiveMultiGauge[T]) SetEnabled(v bool) {
	g.enabled = v
	if !v {
		g.SetSelected(false)
	}
}

// Interact handles user commands across segments.
func (g *InteractiveMultiGauge[T]) Interact(cmd ui.UserCommand) bool {
	if !g.enabled {
		return false
	}
	switch cmd {
	case ui.UP, ui.NEXT:
		g.adjust(g.stepSmall)
		return true
	case ui.DOWN, ui.PREV:
		g.adjust(-g.stepSmall)
		return true
	case ui.LONG_UP:
		g.adjust(g.stepLarge)
		return true
	case ui.LONG_DOWN:
		g.adjust(-g.stepLarge)
		return true
	case ui.RIGHT:
		return g.moveActive(1)
	case ui.LEFT:
		return g.moveActive(-1)
	case ui.ENTER:
		if !g.Selected() {
			return false
		}
		if len(g.pendingView) == 0 {
			return false
		}
		g.active++
		if g.active >= len(g.pendingView) {
			g.commit()
			g.SetSelected(false)
		}
		return true
	case ui.BACK, ui.ESC:
		if !g.Selected() {
			return false
		}
		g.revert()
		g.SetSelected(false)
		return true
	default:
		return g.MultiGauge.WidgetBase.Interact(cmd)
	}
}

// OnSelect prepares for editing.
func (g *InteractiveMultiGauge[T]) OnSelect() {
	if !g.enabled {
		return
	}
	g.selecting = true
	g.active = 0
	g.load()
}

// OnDeselect clears selection state.
func (g *InteractiveMultiGauge[T]) OnDeselect() { g.selecting = false }

// OnExit reverts pending edits.
func (g *InteractiveMultiGauge[T]) OnExit() {
	g.revert()
	g.selecting = false
}

// SetSelected overrides selection to hook editing lifecycle.
func (g *InteractiveMultiGauge[T]) SetSelected(sel bool) {
	prev := g.Selected()
	g.MultiGauge.SetSelected(sel)
	if sel && !prev {
		g.OnSelect()
	}
	if !sel && prev {
		g.OnDeselect()
	}
}

func (g *InteractiveMultiGauge[T]) adjust(delta T) {
	if !g.selecting || len(g.pendingView) == 0 {
		return
	}
	idx := clampInt(g.active, 0, len(g.pendingView)-1)
	g.pendingView[idx] = clamp(g.min, g.max, g.pendingView[idx]+delta)
}

func (g *InteractiveMultiGauge[T]) moveActive(delta int) bool {
	if !g.selecting || len(g.pendingView) == 0 {
		return false
	}
	next := (g.active + delta + len(g.pendingView)) % len(g.pendingView)
	if next == g.active {
		return false
	}
	g.active = next
	return true
}

func (g *InteractiveMultiGauge[T]) commit() {
	if g.values != nil {
		for i := range g.pendingView {
			(*g.values)[i] = g.pendingView[i]
		}
	}
	if g.onCommit != nil {
		g.onCommit(g.pendingView)
	}
	copy(g.original[:], g.pending[:])
	g.selecting = false
}

func (g *InteractiveMultiGauge[T]) revert() {
	copy(g.pending[:], g.original[:])
	n := len(g.pendingView)
	g.pendingView = g.pending[:n]
}

func (g *InteractiveMultiGauge[T]) setValues(values *[]T) {
	g.values = values
}
