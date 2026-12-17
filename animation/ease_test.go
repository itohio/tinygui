package animation

import "testing"

// Linear and the three easings are one animator with a curve: at 25, 50 and 75 %
// of the time each lands on its curve, and the end is exact.
func TestAnimatorsFollowTheirCurve(t *testing.T) {
	for _, c := range []struct {
		name string
		a    Animator
		f    func(float32) float32
	}{
		{"linear", NewLinear(1000), func(t float32) float32 { return t }},
		{"in", NewEaseIn(1000), func(t float32) float32 { return t * t }},
		{"out", NewEaseOut(1000), func(t float32) float32 { return 1 - (1-t)*(1-t) }},
		{"inout", NewEaseInOut(1000), func(t float32) float32 { return t * t * (3 - 2*t) }},
	} {
		c.a.Start([]float32{10, -4}, []float32{110, 16}, 0)
		dst := make([]float32, 2)
		for _, at := range []int64{250, 500, 750} {
			if done := c.a.Update(dst, at); done {
				t.Fatalf("%s: done at %d", c.name, at)
			}
			e := c.f(float32(at) / 1000)
			if want := [2]float32{10 + 100*e, -4 + 20*e}; dst[0] != want[0] || dst[1] != want[1] {
				t.Fatalf("%s at %d: %v, want %v", c.name, at, dst, want)
			}
		}
		if !c.a.Update(dst, 1000) || dst[0] != 110 || dst[1] != 16 {
			t.Fatalf("%s: end %v", c.name, dst)
		}
	}
}
