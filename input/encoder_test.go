package input

import "testing"

// The pedal's encoder cases (internal/input/encoder_test.go), unchanged except that
// the decoder is the zero value.

// step feeds one reading of the phases and returns the detents it reports.
func runPhases(e *Encoder, seq ...[2]bool) int {
	sum := 0
	for _, p := range seq {
		sum += e.Update(p[0], p[1])
	}
	return sum
}

// A detent is the four states of a full cycle: 00, 01, 11, 10 (A, B) and back.
var cwCycle = [][2]bool{{false, true}, {true, true}, {true, false}, {false, false}}
var ccwCycle = [][2]bool{{true, false}, {true, true}, {false, true}, {false, false}}

func repeat(seq [][2]bool, n int) [][2]bool {
	var out [][2]bool
	for range n {
		out = append(out, seq...)
	}
	return out
}

func TestEncoderOneDetentPerCycle(t *testing.T) {
	var e Encoder
	if got := runPhases(&e, repeat(cwCycle, 5)...); got != 5 {
		t.Fatalf("5 clockwise detents reported %d", got)
	}
	if got := runPhases(&e, repeat(ccwCycle, 3)...); got != -3 {
		t.Fatalf("3 counter-clockwise detents reported %d, want -3", got)
	}
}

func TestEncoderBounceReportsNothing(t *testing.T) {
	// A contact that flickers between two neighbouring states and back is a
	// bounce: no step.
	var e Encoder
	bounce := [][2]bool{{false, false}, {false, true}, {false, false}, {false, true}, {false, false}, {false, true}, {false, false}}
	if got := runPhases(&e, bounce...); got != 0 {
		t.Fatalf("bounce reported %d steps, want 0", got)
	}
}

func TestEncoderBounceInsideACycleDoesNotDoubleCount(t *testing.T) {
	// A clean clockwise detent, with a bounce on the way: still one step.
	var e Encoder
	seq := [][2]bool{
		{false, false}, {false, true}, {false, false}, {false, true}, // bounce at 01
		{true, true}, {true, false}, {false, false}, // the rest of the cycle
	}
	if got := runPhases(&e, seq...); got != 1 {
		t.Fatalf("detent with a bounce reported %d steps, want 1", got)
	}
}

func TestEncoderIgnoresRepeatedReadings(t *testing.T) {
	var e Encoder
	seq := [][2]bool{{false, false}, {false, false}, {false, false}, {false, true}, {false, true}, {true, true}, {true, true}, {true, false}, {false, false}}
	if got := runPhases(&e, seq...); got != 1 {
		t.Fatalf("held readings changed the count: %d, want 1", got)
	}
}

// A transition the loop missed (a jump of two places in the Gray cycle) must not leave the decoder off by one for every later detent.
func TestEncoderResyncsAtRestAfterALostEdge(t *testing.T) {
	var e Encoder
	// 00 -> 01 -> (11 lost) -> 10 -> 00: a damaged cycle
	damaged := [][2]bool{{false, true}, {true, false}, {false, false}}
	runPhases(&e, damaged...)
	if got := runPhases(&e, repeat(cwCycle, 3)...); got != 3 {
		t.Fatalf("after a lost edge 3 clean detents reported %d, want 3", got)
	}
	if got := runPhases(&e, repeat(ccwCycle, 2)...); got != -2 {
		t.Fatalf("then 2 counter-clockwise reported %d, want -2", got)
	}
	// a half turn forth and back leaves nothing behind
	if got := runPhases(&e, [][2]bool{{false, true}, {true, true}, {false, true}, {false, false}}...); got != 0 {
		t.Fatalf("a half turn back and forth reported %d", got)
	}
	if got := runPhases(&e, cwCycle...); got != 1 {
		t.Fatalf("the next full detent reported %d, want 1", got)
	}
}

func TestEncoderUpdateZeroAlloc(t *testing.T) {
	var e Encoder
	i := 0
	if n := testing.AllocsPerRun(1000, func() {
		p := cwCycle[i%4]
		e.Update(p[0], p[1])
		i++
	}); n != 0 {
		t.Fatalf("Update allocates %v times per call, want 0", n)
	}
}
