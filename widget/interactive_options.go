package widget

import (
	"image/color"

	"tinygo.org/x/tinyfont"
)

// InteractiveOption configures interactive widgets (labels and gauges). What
// every widget keeps (range, steps, enabled) is set once on its editCore, what
// the single-value ones keep (bound value, commit callback) once on its
// numEditor; only the options for one widget kind have a function of their own.
type InteractiveOption[T Number] struct {
	applyCore   func(*editCore[T])
	applyEditor func(*numEditor[T])
	applyLabel  func(*InteractiveLabel[T])
	applyGauge  func(*InteractiveGauge[T])
	applyMulti  func(*InteractiveMultiGauge[T])
}

func (o InteractiveOption[T]) applyToLabel(target *InteractiveLabel[T]) {
	o.applyTo(&target.editCore, &target.numEditor)
	if o.applyLabel != nil {
		o.applyLabel(target)
	}
}

func (o InteractiveOption[T]) applyToGauge(target *InteractiveGauge[T]) {
	o.applyTo(&target.editCore, &target.numEditor)
	if o.applyGauge != nil {
		o.applyGauge(target)
	}
}

func (o InteractiveOption[T]) applyToMulti(target *InteractiveMultiGauge[T]) {
	o.applyTo(&target.editCore, nil)
	if o.applyMulti != nil {
		o.applyMulti(target)
	}
}

func (o InteractiveOption[T]) applyTo(core *editCore[T], editor *numEditor[T]) {
	if o.applyCore != nil {
		o.applyCore(core)
	}
	if o.applyEditor != nil && editor != nil {
		o.applyEditor(editor)
	}
}

// WithValue wires a pointer that will be updated on commit. Applies to label and single-value gauges.
func WithValue[T Number](value *T) InteractiveOption[T] {
	return InteractiveOption[T]{applyEditor: func(e *numEditor[T]) { e.external = value }}
}

// WithValues wires a slice pointer used by multi-value gauges.
func WithValues[T Number](values *[]T) InteractiveOption[T] {
	return InteractiveOption[T]{
		applyMulti: func(g *InteractiveMultiGauge[T]) {
			g.setValues(values)
		},
	}
}

// WithRange configures min/max clamps.
func WithRange[T Number](min, max T) InteractiveOption[T] {
	return InteractiveOption[T]{applyCore: func(c *editCore[T]) { c.setRange(min, max) }}
}

// WithSteps configures small and long-step deltas.
func WithSteps[T Number](small, large T) InteractiveOption[T] {
	return InteractiveOption[T]{applyCore: func(c *editCore[T]) { c.stepSmall, c.stepLarge = small, large }}
}

// WithFormatter overrides the label formatter.
func WithFormatter[T Number](formatter func(T) string) InteractiveOption[T] {
	return InteractiveOption[T]{
		applyLabel: func(l *InteractiveLabel[T]) {
			l.formatter = formatter
		},
	}
}

// WithCommit registers a commit callback for single-value widgets.
func WithCommit[T Number](fn func(T)) InteractiveOption[T] {
	return InteractiveOption[T]{applyEditor: func(e *numEditor[T]) { e.onCommit = fn }}
}

// WithMultiCommit registers a commit callback for multi-value gauges.
func WithMultiCommit[T Number](fn func([]T)) InteractiveOption[T] {
	return InteractiveOption[T]{
		applyMulti: func(g *InteractiveMultiGauge[T]) {
			g.onCommit = fn
		},
	}
}

// WithDisabled sets the initial enabled state.
func WithDisabled[T Number]() InteractiveOption[T] {
	return InteractiveOption[T]{applyCore: func(c *editCore[T]) { c.enabled = false }}
}

// WithFont assigns the font used by Interactive labels.
func WithFont[T Number](font tinyfont.Fonter) InteractiveOption[T] {
	return InteractiveOption[T]{
		applyLabel: func(l *InteractiveLabel[T]) {
			l.SetFont(font)
		},
	}
}

// WithTextColor assigns the label text colour.
func WithTextColor[T Number](c color.RGBA) InteractiveOption[T] {
	return InteractiveOption[T]{
		applyLabel: func(l *InteractiveLabel[T]) {
			l.SetColor(c)
		},
	}
}

// WithForeground sets gauge foreground colour.
func WithForeground[T Number](c color.RGBA) InteractiveOption[T] {
	return InteractiveOption[T]{
		applyGauge: func(g *InteractiveGauge[T]) {
			g.Foreground = c
		},
		applyMulti: func(g *InteractiveMultiGauge[T]) {
			g.Foreground = c
		},
	}
}

// WithBackground sets gauge background colour.
func WithBackground[T Number](c color.RGBA) InteractiveOption[T] {
	return InteractiveOption[T]{
		applyGauge: func(g *InteractiveGauge[T]) {
			g.Background = c
		},
		applyMulti: func(g *InteractiveMultiGauge[T]) {
			g.Background = c
		},
	}
}

// WithShares draws a multi-value gauge's segments as shares of the values'
// total (they always fill the bar) instead of parts of the range
// (MultiGauge.Shares). The range still clamps edits.
func WithShares[T Number]() InteractiveOption[T] {
	return InteractiveOption[T]{
		applyMulti: func(g *InteractiveMultiGauge[T]) {
			g.Shares = true
		},
	}
}

// WithSegmentColors sets per-segment colours for multi-value gauges.
func WithSegmentColors[T Number](colors []color.RGBA) InteractiveOption[T] {
	return InteractiveOption[T]{
		applyMulti: func(g *InteractiveMultiGauge[T]) {
			g.Colors = colors
		},
	}
}
