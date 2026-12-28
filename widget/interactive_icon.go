package widget

import (
	ui "github.com/itohio/tinygui"
)

// InteractiveIcon renders one of several PNG icons and swaps the active
// image on user commands. The icons are decoded once, at construction
// (w·h·2 bytes each); a press only changes the index. The index, its binding and
// its commands are the InteractiveSelector's (choiceIndex), with the icon's end
// policy: a bound index outside the icons wraps round (wrapEnds), where the
// selector clamps it.
type InteractiveIcon struct {
	ui.WidgetBase

	icons    []string
	sheet    iconSheet
	bind     choiceIndex
	onChange func(int)
}

// InteractiveIconOption configures optional behaviour for InteractiveIcon.
type InteractiveIconOption func(*InteractiveIcon)

// WithIconIndex wires an external index pointer that is synchronised with the widget.
func WithIconIndex(ptr *int) InteractiveIconOption {
	return func(i *InteractiveIcon) { i.bind.bind(ptr) }
}

// WithIconChange registers a callback invoked after the icon switches to a new index.
func WithIconChange(fn func(int)) InteractiveIconOption {
	return func(i *InteractiveIcon) {
		i.onChange = fn
	}
}

// WithIconDisabled initialises the icon in a disabled state.
func WithIconDisabled() InteractiveIconOption {
	return func(i *InteractiveIcon) {
		i.bind.enabled = false
	}
}

// NewInteractiveIcon constructs an icon selector that cycles through the provided icons.
func NewInteractiveIcon(width, height uint16, icons []string, opts ...InteractiveIconOption) *InteractiveIcon {
	i := &InteractiveIcon{
		WidgetBase: ui.NewWidgetBase(width, height),
		icons:      icons,
		sheet:      newIconSheet(width, height, icons),
		bind:       newChoiceIndex(wrapEnds),
	}
	for _, opt := range opts {
		opt(i)
	}
	i.bind.load(len(icons), false)
	return i
}

// Enabled reports whether the icon responds to user commands.
func (i *InteractiveIcon) Enabled() bool {
	return i.bind.enabled
}

// SetEnabled toggles user interaction.
func (i *InteractiveIcon) SetEnabled(v bool) {
	i.bind.enabled = v
	if !v {
		i.SetSelected(false)
	}
}

// Interact handles rotation commands. Up/Next/Right advance, Down/Prev/Left go backwards.
func (i *InteractiveIcon) Interact(cmd ui.UserCommand) bool {
	if !i.bind.enabled || len(i.icons) == 0 {
		return false
	}
	consumed, notify := i.bind.handle(cmd, len(i.icons))
	if notify && i.onChange != nil {
		i.onChange(i.bind.index)
	}
	if consumed && cmd != ui.ESC && cmd != ui.BACK {
		return true
	}
	return i.WidgetBase.Interact(cmd)
}

// OnSelect keeps behaviour consistent with other interactive widgets.
func (i *InteractiveIcon) OnSelect() {}

// OnDeselect does nothing for icons.
func (i *InteractiveIcon) OnDeselect() {}

// OnExit shows the external index again, wrapped into the range of icons (the
// same as ESC or BACK does). Every change is written to the external index as
// it is made, so there is nothing to restore: with no external index it leaves
// the icon as it is.
func (i *InteractiveIcon) OnExit() {
	i.bind.load(len(i.icons), false)
}

// Draw blits the current icon (decoded at construction).
func (i *InteractiveIcon) Draw(ctx ui.Context) { i.sheet.draw(ctx, i.bind.index) }

// Image is the current icon's PNG payload ("" without icons).
func (i *InteractiveIcon) Image() string {
	if n := i.bind.index; n >= 0 && n < len(i.icons) {
		return i.icons[n]
	}
	return ""
}
