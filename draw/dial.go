package draw

import (
	"image/color"
	"math"

	"github.com/itohio/tinygui/fb"
)

// Knob draws a volume knob centred at cx, cy: a ring of radius 17, eleven tick
// marks around it (the first, middle and last longer) and a two-pixel-wide
// pointer at the value's angle. The knob turns 270 degrees, from the lower left
// (value 0) over the top to the lower right (value 10, or top when that is
// less: the pointer reaches the lower right at min(top, 10)).
//
// A value that goes on above 10 (top > 10) swings the pointer on through the
// gap at the bottom, 12 degrees a step, past the last tick, and draws a shorter
// tick for each of those steps while it is there: up to 10 the knob is the same
// as ever. Knob uses math.Sincos, so it belongs on a core with an FPU or
// soft-float time to spare. It was the lofi pedal's drawKnob.
func Knob(m fb.Canvas, c color.RGBA, cx, cy int16, value, top int) {
	knobRing(m, c, cx, cy)
	knobTicks(m, c, cx, cy)
	base := min(top, 10)
	ang := 135 + 270*float64(value)/float64(max(base, 1))
	if value > base {
		ang = 405 + 12*float64(value-base)
		knobOverflowTicks(m, c, cx, cy, top-base)
	}
	knobPointer(m, c, cx, cy, ang)
	m.SetPixel(cx, cy, c)
}

// polarPixel sets the pixel at distance d from cx, cy along the direction
// whose sine and cosine are s and co.
func polarPixel(m fb.Canvas, c color.RGBA, cx, cy int16, s, co, d float64) {
	m.SetPixel(cx+int16(math.Round(co*d)), cy+int16(math.Round(s*d)), c)
}

// knobRing draws the ring of radius 17, a pixel every 3 degrees.
func knobRing(m fb.Canvas, c color.RGBA, cx, cy int16) {
	const r = 17
	for a := 0; a < 360; a += 3 {
		s, co := math.Sincos(float64(a) * math.Pi / 180)
		polarPixel(m, c, cx, cy, s, co, r)
	}
}

// knobTicks draws the eleven ticks over the 270 degrees; the first, middle and
// last start nearer the centre.
func knobTicks(m fb.Canvas, c color.RGBA, cx, cy int16) {
	for k := range 11 {
		s, co := math.Sincos((135 + 270*float64(k)/10) * math.Pi / 180)
		r1 := 22.0
		if k%5 == 0 {
			r1 = 20
		}
		for d := r1; d <= 25; d++ {
			polarPixel(m, c, cx, cy, s, co, d)
		}
	}
}

// knobOverflowTicks draws n shorter ticks, 12 degrees apart, in the gap below
// the last tick. They are shorter than the others: the bottom of a 64 row frame
// is 23 pixels under a centre at 40.
func knobOverflowTicks(m fb.Canvas, c color.RGBA, cx, cy int16, n int) {
	for k := 1; k <= n; k++ {
		s, co := math.Sincos((405 + 12*float64(k)) * math.Pi / 180)
		for d := 20.0; d <= 23; d++ {
			polarPixel(m, c, cx, cy, s, co, d)
		}
	}
}

// knobPointer draws the two-pixel-wide pointer at ang degrees.
func knobPointer(m fb.Canvas, c color.RGBA, cx, cy int16, ang float64) {
	s, co := math.Sincos(ang * math.Pi / 180)
	for d := 2.0; d <= 15; d += 0.5 {
		x, y := cx+int16(math.Round(co*d)), cy+int16(math.Round(s*d))
		m.SetPixel(x, y, c)
		m.SetPixel(x+1, y, c)
	}
}

// Pot draws a stylised potentiometer centred at cx, cy with outer radius r: the
// track as a dotted arc over the full 270 degree travel, the part up to value as
// a solid arc two pixels thick, a pointer from the middle to the arc at value's
// angle, and a 3 by 3 pivot. value runs 0 to top (top > 0; out of range is
// clamped); with top <= 0 or r < 3 nothing is drawn. With r of 14 to 22 it fits
// next to a label on a 128 by 64 frame; below r 6 only the pointer and the arc
// ends read. Pot uses math.Sincos. It was the lofi pedal's ui.DrawPot.
func Pot(m fb.Canvas, c color.RGBA, cx, cy, r int16, value, top int) {
	if top <= 0 || r < 3 {
		return
	}
	const (
		start = 135 * math.Pi / 180
		sweep = 270 * math.Pi / 180
	)
	value = min(max(value, 0), top)
	end := start + sweep*float64(value)/float64(top)
	steps := int(float64(r) * sweep) // about one step a pixel along the arc
	for k := 0; k <= steps; k++ {
		a := start + sweep*float64(k)/float64(steps)
		s, co := math.Sincos(a)
		x, y := cx+int16(math.Round(co*float64(r))), cy+int16(math.Round(s*float64(r)))
		switch {
		case a <= end: // the value so far: a solid arc, two pixels thick
			m.SetPixel(x, y, c)
			m.SetPixel(cx+int16(math.Round(co*float64(r-1))), cy+int16(math.Round(s*float64(r-1))), c)
		case k%3 == 0: // the rest of the track: dots
			m.SetPixel(x, y, c)
		}
	}
	s, co := math.Sincos(end)
	pr := float64(r - 3) // the pointer stops short of the arc
	for k := int16(0); k <= int16(pr); k++ {
		m.SetPixel(cx+int16(math.Round(co*float64(k))), cy+int16(math.Round(s*float64(k))), c)
	}
	m.Fill(cx-1, cy-1, 3, 3, c) // the pivot
}
