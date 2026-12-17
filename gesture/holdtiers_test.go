package gesture

import (
	"testing"
)

// press holds button b from at for heldMs and returns the one Release it
// completes, polling every millisecond (the clock starts at 0 for the first
// 20 ms released, so a debounce finds the buttons up).
func hold(t *testing.T, h *HoldTiers, b uint8, at, heldMs uint32) Release {
	t.Helper()
	var got []Release
	var down uint8
	for now := uint32(0); now <= at+heldMs+100; now++ {
		down = 0
		if now >= at && now < at+heldMs {
			down = 1 << b
		}
		if r, ok := h.Poll(down, now); ok {
			got = append(got, r)
		}
	}
	if len(got) != 1 {
		t.Fatalf("held %d ms: %d releases %v, want 1", heldMs, len(got), got)
	}
	return got[0]
}

func TestHoldTiersReleaseOnEachBoundary(t *testing.T) {
	// tiers: short up to 1000 ms, long over 1000, very long over 5000
	for _, c := range []struct {
		heldMs uint32
		tier   uint8
	}{
		{25, 0}, {500, 0},
		{1000, 0}, // exactly on the boundary: not over it
		{1001, 1},
		{4999, 1}, {5000, 1}, // exactly on the second boundary
		{5001, 2},
	} {
		h := NewHoldTiers(3, DefaultDebounceMs, 1000, 5000)
		r := hold(t, h, 1, 50, c.heldMs)
		if r.Tier != c.tier || r.Button != 1 || r.HeldMs != c.heldMs {
			t.Errorf("held %d ms: %+v, want tier %d button 1 held %d", c.heldMs, r, c.tier, c.heldMs)
		}
	}
}

func TestHoldTiersHoldPastTheLastTierStaysInIt(t *testing.T) {
	h := NewHoldTiers(1, 10, 1000, 5000)
	if r := hold(t, h, 0, 20, 90_000); r.Tier != 2 {
		t.Errorf("held 90 s: tier %d, want the last, 2", r.Tier)
	}
}

func TestHoldTiersBounceShorterThanTheDebounceIsNothing(t *testing.T) {
	h := NewHoldTiers(2, 20, 1000)
	for now := uint32(0); now < 500; now++ {
		down := uint8(0)
		if now >= 100 && now < 119 { // 19 ms down
			down = 1
		}
		if r, ok := h.Poll(down, now); ok {
			t.Fatalf("a 19 ms bounce gave %+v at %d", r, now)
		}
	}
}

func TestHoldTiersWithNoTiersEveryReleaseIsTierZero(t *testing.T) {
	h := NewHoldTiers(1, 10)
	if r := hold(t, h, 0, 20, 7000); r.Tier != 0 {
		t.Errorf("no tiers: tier %d", r.Tier)
	}
}

func TestHoldTiersButtonsAreIndependent(t *testing.T) {
	h := NewHoldTiers(3, 10, 1000)
	var got []Release
	for now := uint32(0); now < 4000; now++ {
		var down uint8
		if now >= 100 && now < 400 { // button 0: 300 ms
			down |= 1
		}
		if now >= 200 && now < 2200 { // button 2: 2000 ms, overlapping
			down |= 4
		}
		if r, ok := h.Poll(down, now); ok {
			got = append(got, r)
		}
	}
	if len(got) != 2 || got[0].Button != 0 || got[0].Tier != 0 || got[1].Button != 2 || got[1].Tier != 1 {
		t.Errorf("got %+v", got)
	}
}

func TestHoldTiersClockMayWrap(t *testing.T) {
	h := NewHoldTiers(1, 10, 1000)
	start := uint32(1<<32 - 600)
	var got []Release
	for i := uint32(0); i < 3000; i++ {
		down := uint8(0)
		if i >= 100 && i < 1300 { // 1200 ms across the wrap
			down = 1
		}
		if r, ok := h.Poll(down, start+i); ok {
			got = append(got, r)
		}
	}
	if len(got) != 1 || got[0].Tier != 1 || got[0].HeldMs != 1200 {
		t.Errorf("across the clock wrap: %+v", got)
	}
}

func TestNewHoldTiersRejectsBadSetupAtSetup(t *testing.T) {
	for name, f := range map[string]func(){
		"not ascending":  func() { NewHoldTiers(1, 10, 5000, 1000) },
		"equal":          func() { NewHoldTiers(1, 10, 1000, 1000) },
		"zero":           func() { NewHoldTiers(1, 10, 0) },
		"too many tiers": func() { NewHoldTiers(1, 10, 1, 2, 3, 4, 5, 6, 7, 8) },
		"no buttons":     func() { NewHoldTiers(0, 10, 1000) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s: no panic", name)
				}
			}()
			f()
		}()
	}
}

func TestHoldTiersPollAllocatesNothing(t *testing.T) {
	h := NewHoldTiers(3, 10, 1000, 5000)
	now := uint32(0)
	n := testing.AllocsPerRun(1000, func() {
		now += 7
		h.Poll(uint8(now/300)&7, now)
	})
	if n != 0 {
		t.Errorf("Poll allocates %v", n)
	}
}
