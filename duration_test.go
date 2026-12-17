package ui

import (
	"testing"
	"time"
)

// A step is delta tenths of the value's order of magnitude: 100 ms is 10^8 ns,
// so one step is 10^7 ns = 10 ms.
func TestDurationAddAndSubStepByTheValuesMagnitude(t *testing.T) {
	for _, c := range []struct {
		name      string
		got, want time.Duration
	}{
		{"add 5 steps to 100 ms", DurationAdd(100*time.Millisecond, 5), 150 * time.Millisecond},
		{"sub 5 steps from 100 ms", DurationSub(100*time.Millisecond, 5), 50 * time.Millisecond},
		{"add 1 step to 2 s", DurationAdd(2*time.Second, 1), 2*time.Second + 100*time.Millisecond},
		{"sub 1 step from 2 s", DurationSub(2*time.Second, 1), 2*time.Second - 100*time.Millisecond},
		{"add 3 to 1 ns: the step rounds to 0 below 10 ns", DurationAdd(time.Nanosecond, 3), time.Nanosecond},
		{"add to 0 stays 0", DurationAdd(0, 4), 0},
	} {
		if c.got != c.want {
			t.Errorf("%s: %v, want %v", c.name, c.got, c.want)
		}
	}
}
