package gesture

// MaxHoldBounds is the most tier boundaries a HoldTiers takes (so up to 8 tiers).
const MaxHoldBounds = 7

// Release is a button let go, with how long it was held and the tier that
// length falls in.
type Release struct {
	Button uint8
	// Tier is 0 for a hold up to the first boundary, 1 for over the first,
	// and so on; a hold over the last boundary stays in the last tier.
	Tier uint8
	// HeldMs is the time between the press and the release, each taken at the
	// moment the level first changed (the debounce time is not counted in).
	HeldMs uint32
}

// HoldTiers names a button press by how long it was held, decided when the
// button is let go: for "short is PREV, over 1 s is LONG_UP, over 5 s is
// RESET" it is NewHoldTiers(buttons, DefaultDebounceMs, 1000, 5000) and a
// switch on Release.Tier.
//
// It is beside Detector, not instead of it: a Detector fires a long press while
// the button is still held and knows one long time, a double click and a click
// count; HoldTiers fires only on release and knows any number of tiers.
//
// It debounces with a Debouncer, reads no pin and no clock (the caller passes
// the levels as a bit mask and the time, as Debouncer.Poll does), and Poll
// allocates nothing. Not safe for concurrent use.
type HoldTiers struct {
	deb    *Debouncer
	n      uint8
	bounds [MaxHoldBounds]uint32
	downAt [MaxButtons]uint32
}

// NewHoldTiers makes a decoder for buttons buttons, debounced for debounceMs,
// with the boundaries in milliseconds: a hold is in tier i when it is over
// bounds[i-1] and not over bounds[i] ("over": a release exactly on a boundary
// is still in the lower tier). The boundaries must be strictly ascending, each
// at least 1 and below 2^31; at most MaxHoldBounds of them; none means every
// release is tier 0. A wrong setup panics, at setup.
func NewHoldTiers(buttons int, debounceMs uint32, bounds ...uint32) *HoldTiers {
	if len(bounds) > MaxHoldBounds {
		panic("gesture.NewHoldTiers: more than MaxHoldBounds boundaries")
	}
	h := &HoldTiers{deb: NewDebouncer(buttons, debounceMs), n: uint8(len(bounds))}
	prev := uint32(0)
	for i, b := range bounds {
		if b <= prev || b > maxTime {
			panic("gesture.NewHoldTiers: boundaries must be strictly ascending, each in 1..2^31-1 ms")
		}
		h.bounds[i] = b
		prev = b
	}
	return h
}

// Tier is the tier of a hold of heldMs.
func (h *HoldTiers) Tier(heldMs uint32) uint8 {
	t := uint8(0)
	for t < h.n && heldMs > h.bounds[t] {
		t++
	}
	return t
}

// Poll takes one reading (bit i of down set when button i is pressed) at
// nowMs, a millisecond clock that may wrap, and returns the Release it
// completes, if any. Like Debouncer.Poll it returns at most one per call.
func (h *HoldTiers) Poll(down uint8, nowMs uint32) (Release, bool) {
	e, ok := h.deb.Poll(down, nowMs)
	if !ok {
		return Release{}, false
	}
	if e.Pressed {
		h.downAt[e.Button] = e.AtMs
		return Release{}, false
	}
	held := e.AtMs - h.downAt[e.Button]
	return Release{Button: e.Button, Tier: h.Tier(held), HeldMs: held}, true
}
