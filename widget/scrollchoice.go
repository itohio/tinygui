package widget

import (
	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/container"
	"github.com/itohio/tinygui/layout"
)

type scrollChoiceConfig struct {
	selectorOpts []InteractiveSelectorOption[ui.Widget]
	onChange     func(int, ui.Widget)
	enabled      bool
}

// ScrollChoiceOption customises ScrollChoice construction.
type ScrollChoiceOption func(*scrollChoiceConfig)

// WithScrollChoiceIndex binds the selector to an external index pointer.
func WithScrollChoiceIndex(ptr *int) ScrollChoiceOption {
	return func(cfg *scrollChoiceConfig) {
		cfg.selectorOpts = append(cfg.selectorOpts, WithSelectorIndex[ui.Widget](ptr))
	}
}

// WithScrollChoiceChange registers a callback fired when the active widget changes.
func WithScrollChoiceChange(fn func(int, ui.Widget)) ScrollChoiceOption {
	return func(cfg *scrollChoiceConfig) {
		cfg.onChange = fn
	}
}

// WithScrollChoiceDisabled initialises the container in a disabled state.
func WithScrollChoiceDisabled() ScrollChoiceOption {
	return func(cfg *scrollChoiceConfig) {
		cfg.enabled = false
		cfg.selectorOpts = append(cfg.selectorOpts, WithSelectorDisabled[ui.Widget]())
	}
}

// ScrollChoice composes Scroll with InteractiveSelector-driven navigation.
type ScrollChoice struct {
	*container.Scroll
	selector *InteractiveSelector[ui.Widget]
	config   scrollChoiceConfig
	enabled  bool
}

// NewScrollChoice constructs a scrollable choice container.
func NewScrollChoice(viewportW, viewportH uint16, lay layout.Strategy, widgets []ui.Widget, opts ...ScrollChoiceOption) *ScrollChoice {
	cfg := scrollChoiceConfig{enabled: true}
	for _, opt := range opts {
		opt(&cfg)
	}

	scroll := container.NewScroll(viewportW, viewportH, lay, widgets...)
	choice := &ScrollChoice{
		Scroll:  scroll,
		config:  cfg,
		enabled: cfg.enabled,
	}

	selectorOpts := append(cfg.selectorOpts, WithSelectorChange(func(i int, value ui.Widget) {
		choice.setIndexInternal(i)
		if cfg.onChange != nil {
			cfg.onChange(i, value)
		}
	}))
	choice.selector = NewInteractiveSelector(widgets, selectorOpts...)
	if !cfg.enabled {
		choice.selector.SetEnabled(false)
	}

	// Align container selection with selector.
	if idx := choice.selector.Index(); idx >= 0 && idx < len(choice.Items) {
		choice.Scroll.SetIndex(idx)
	}
	choice.ensureVisible(choice.Index())

	return choice
}

// Enabled reports whether navigation commands are handled.
func (c *ScrollChoice) Enabled() bool { return c.enabled }

// SetEnabled toggles navigation commands.
func (c *ScrollChoice) SetEnabled(v bool) {
	c.enabled = v
	c.selector.SetEnabled(v)
}

// Interact gives cmd to the selector only when the choice is enabled and not
// active; if the selector handles it, the view follows its index. In every
// other case, and when the selector does not handle cmd, it goes to
// Scroll.Interact.
func (c *ScrollChoice) Interact(cmd ui.UserCommand) bool {
	if !c.enabled {
		return c.Scroll.Interact(cmd)
	}

	if c.Active() {
		return c.Scroll.Interact(cmd)
	}

	if c.selector.Handle(cmd) {
		c.ensureVisible(c.selector.Index())
		return true
	}

	return c.Scroll.Interact(cmd)
}

// SetIndex overrides the base implementation to keep selector and scroll offsets synchronised.
func (c *ScrollChoice) SetIndex(index int) {
	c.setIndexInternal(index)
	c.selector.SetIndex(c.Index(), false)
}

func (c *ScrollChoice) setIndexInternal(index int) {
	c.Scroll.SetIndex(index)
	c.ensureVisible(c.Index())
}

func (c *ScrollChoice) ensureVisible(index int) {
	if index < 0 || index >= len(c.Items) {
		return
	}

	x, y, ok := c.ChildPos(index)
	if !ok {
		return
	}
	w, h := c.Items[index].Size()
	rectW, rectH := int16(w), int16(h)

	offsetX, offsetY := c.ScrollOffset()
	targetX, targetY := offsetX, offsetY
	viewportW, viewportH := c.Size()
	maxX := int16(viewportW)
	maxY := int16(viewportH)

	if x < offsetX {
		targetX = x
	} else if x+rectW > offsetX+maxX {
		targetX = x + rectW - maxX
	}

	if y < offsetY {
		targetY = y
	} else if y+rectH > offsetY+maxY {
		targetY = y + rectH - maxY
	}

	dx := targetX - offsetX
	dy := targetY - offsetY
	if dx != 0 || dy != 0 {
		c.Scroll.Scroll(dx, dy)
	}
}
