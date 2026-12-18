package container

import "time"

// homeDue reports whether a Pages showing page cur (-1 before the first Show) should go
// home now under h: cur is not the home page or an exception, and Idle has passed since
// the last input (lastInput on h's clock, plus the skew Tick added). It says when; the
// Pages does the going. It is a function of its arguments and not a
// type, so it adds no type descriptor to the binaries that have a Pages.
func homeDue(h *Home, cur int, lastInput, skew time.Duration) bool {
	if cur < 0 || PageID(cur) == h.Page {
		return false
	}
	for _, e := range h.Except {
		if PageID(cur) == e {
			return false
		}
	}
	return h.Clock()-lastInput+skew >= h.Idle
}
