package widget

import ui "github.com/itohio/tinygui"

// InteractiveSelector manages index navigation over a slice of items while supporting external synchronisation.
// A bound index outside the items is clamped to the first or last one (clampEnds);
// stepping past either end wraps round.
type InteractiveSelector[T any] struct {
	items    []T
	bind     choiceIndex
	onChange func(int, T)
}

// InteractiveSelectorOption mutates selector construction.
type InteractiveSelectorOption[T any] func(*InteractiveSelector[T])

// WithSelectorIndex binds the selector to an external index pointer.
func WithSelectorIndex[T any](ptr *int) InteractiveSelectorOption[T] {
	return func(s *InteractiveSelector[T]) { s.bind.bind(ptr) }
}

// WithSelectorChange registers a callback invoked whenever the active index changes.
func WithSelectorChange[T any](fn func(int, T)) InteractiveSelectorOption[T] {
	return func(s *InteractiveSelector[T]) {
		s.onChange = fn
	}
}

// WithSelectorDisabled initialises the selector in a disabled state.
func WithSelectorDisabled[T any]() InteractiveSelectorOption[T] {
	return func(s *InteractiveSelector[T]) {
		s.bind.enabled = false
	}
}

// NewInteractiveSelector constructs a selector over the supplied items.
func NewInteractiveSelector[T any](items []T, opts ...InteractiveSelectorOption[T]) *InteractiveSelector[T] {
	selector := &InteractiveSelector[T]{
		items: items,
		bind:  newChoiceIndex(clampEnds),
	}
	for _, opt := range opts {
		opt(selector)
	}
	selector.bind.load(len(items), false)
	return selector
}

// Enabled reports whether navigation is permitted.
func (s *InteractiveSelector[T]) Enabled() bool {
	return s.bind.enabled
}

// SetEnabled toggles navigation capability.
func (s *InteractiveSelector[T]) SetEnabled(v bool) {
	s.bind.enabled = v
}

// Current returns the currently selected value if any.
func (s *InteractiveSelector[T]) Current() (T, bool) {
	var zero T
	if i := s.bind.index; i >= 0 && i < len(s.items) {
		return s.items[i], true
	}
	return zero, false
}

// Handle processes navigation commands, returning true if the selector consumed the command.
func (s *InteractiveSelector[T]) Handle(cmd ui.UserCommand) bool {
	consumed, notify := s.bind.handle(cmd, len(s.items))
	if notify {
		s.notify()
	}
	return consumed
}

// Sync re-reads the bound external index (if any) and moves the selector to it
// when something else changed it, without notifying. Widgets that show the
// selector's choice call it before they read it.
func (s *InteractiveSelector[T]) Sync() {
	if ext := s.bind.external; ext != nil && *ext != s.bind.index {
		s.Reset(false)
	}
}

// Reset aligns the selector with the bound external index (if any). notify controls whether callbacks are triggered.
func (s *InteractiveSelector[T]) Reset(notify bool) {
	if s.bind.load(len(s.items), notify) {
		s.notify()
	}
}

// Index returns the current selector position.
func (s *InteractiveSelector[T]) Index() int {
	return s.bind.index
}

// SetIndex updates the selector position optionally firing change callbacks.
func (s *InteractiveSelector[T]) SetIndex(index int, notify bool) {
	if s.bind.set(len(s.items), index, notify) {
		s.notify()
	}
}

// notify calls the change callback with the selected item.
func (s *InteractiveSelector[T]) notify() {
	if s.onChange == nil {
		return
	}
	if value, ok := s.Current(); ok {
		s.onChange(s.bind.index, value)
	}
}
