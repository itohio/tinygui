package widget

import ui "github.com/itohio/tinygui"

// endPolicy is what a choiceIndex does at the ends of its choices.
type endPolicy uint8

const (
	// clampEnds is InteractiveSelector's: a bound index outside the choices is
	// clamped to the first or last choice, and a press starts from the
	// selector's own index (a bound index changed behind its back counts once
	// it is re-read, by Reset, Sync or ESC).
	clampEnds endPolicy = iota
	// wrapEnds is InteractiveIcon's: a bound index outside the choices is
	// wrapped around, and a press starts from the bound index as it is now.
	wrapEnds
)

// choiceIndex is the binding InteractiveSelector and InteractiveIcon share: the
// chosen index, the external index it is bound to, the enabled state and the
// command to index mapping. It does not know the choices, only how many there
// are, and it does not call the change callback: it reports whether to, and the
// widget, which knows the value, does.
type choiceIndex struct {
	index    int
	external *int
	enabled  bool
	policy   endPolicy
}

func newChoiceIndex(policy endPolicy) choiceIndex {
	return choiceIndex{enabled: true, policy: policy}
}

// bind ties the index to ptr (nil leaves it unbound) and starts from its value.
func (c *choiceIndex) bind(ptr *int) {
	c.external = ptr
	if ptr != nil {
		c.index = *ptr
	}
}

// load aligns the index with the bound index (the external one, else its own),
// brought into the n choices by the end policy, and writes it back.
func (c *choiceIndex) load(n int, notify bool) bool {
	i := c.index
	if c.external != nil {
		i = *c.external
	}
	if c.policy == wrapEnds {
		i = wrapIndex(i, n)
	}
	return c.set(n, i, notify)
}

// set makes i the index, held inside the n choices, and writes it to the
// external index. It reports notify, for the caller to act on.
func (c *choiceIndex) set(n, i int, notify bool) bool {
	if n == 0 {
		c.index = 0
		return false
	}
	c.index = min(max(i, 0), n-1)
	if c.external != nil {
		*c.external = c.index
	}
	return notify
}

// handle maps a command onto the index: Up, Next, Right and LongUp step forward
// and Down, Prev, Left and LongDown back, wrapping round the ends; Esc and Back
// load the bound index again. It reports whether the command was consumed and
// whether the change callback is due. A disabled binding, or one without
// choices, consumes nothing.
func (c *choiceIndex) handle(cmd ui.UserCommand, n int) (consumed, notify bool) {
	if !c.enabled || n == 0 {
		return false, false
	}
	switch cmd {
	case ui.UP, ui.NEXT, ui.RIGHT, ui.LONG_UP:
		return true, c.shift(n, 1)
	case ui.DOWN, ui.PREV, ui.LEFT, ui.LONG_DOWN:
		return true, c.shift(n, -1)
	case ui.ESC, ui.BACK:
		c.load(n, false)
		return true, false
	}
	return false, false
}

// shift moves the index by delta, wrapping round the ends.
func (c *choiceIndex) shift(n, delta int) bool {
	from := c.index
	if c.policy == wrapEnds && c.external != nil {
		from = *c.external
	}
	return c.set(n, wrapIndex(from+delta, n), true)
}
