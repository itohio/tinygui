package widget

import (
	"fmt"
	"image/color"
	"os"
	"strings"
	"testing"

	ui "github.com/itohio/tinygui"
)

// scopeRecorder is a displayer that writes down every rectangle Scope.Draw
// fills, in order, as "fill x y w h #rrggbb", and draws nothing: Draw reaches
// the display only through ui.FillRect.
type scopeRecorder struct {
	*canvas
	calls []string
}

func (r *scopeRecorder) FillRectangle(x, y, w, h int16, c color.RGBA) error {
	r.calls = append(r.calls, fmt.Sprintf("fill %d %d %d %d #%02x%02x%02x", x, y, w, h, c.R, c.G, c.B))
	return nil
}

// clippedScopeRecorder reports a clip rectangle, as one band of a framebuffer
// does: Scope.Draw ignores it, and this pins that.
type clippedScopeRecorder struct{ *scopeRecorder }

func (r clippedScopeRecorder) Clip() (int16, int16, int16, int16) { return 0, 3, r.canvas.w, 4 }

// scopeTheme gives each colour Draw reads its own value, so a call in the
// wrong colour shows.
func scopeTheme() *ui.Theme {
	return &ui.Theme{BG: color.RGBA{10, 12, 16, 255}, Dim: color.RGBA{50, 50, 60, 255}, Border: color.RGBA{40, 44, 60, 255},
		Ok: color.RGBA{80, 200, 120, 255}, Accent: color.RGBA{250, 60, 60, 255}}
}

func scopeCalls(s *Scope, ox, oy, w, h int16, clip bool) []string {
	rec := &scopeRecorder{canvas: newCanvas(w, h)}
	if clip {
		ctx := ui.NewContext(clippedScopeRecorder{rec}, uint16(w), uint16(h), ox, oy)
		s.Draw(&ctx)
	} else {
		ctx := ui.NewContext(rec, uint16(w), uint16(h), ox, oy)
		s.Draw(&ctx)
	}
	return rec.calls
}

// scopeRamp is n samples from lo to hi; spike puts a sample at spikeAt.
func scopeRamp(n int, lo, hi uint16, spike int, spikeAt uint16) []uint16 {
	s := make([]uint16, n)
	for i := range s {
		s[i] = uint16(int(lo) + (int(hi)-int(lo))*i/max(n-1, 1))
	}
	if spike >= 0 {
		s[spike] = spikeAt
	}
	return s
}

type scopeCase struct {
	name   string
	scope  func() *Scope
	ox, oy int16
	clip   bool
	want   string
}

func scopeCases() []scopeCase {
	pinned := func(w, h uint16) *Scope {
		s := NewScope(w, h, scopeTheme())
		s.Lo, s.Hi = 0, 200
		return s
	}
	return []scopeCase{
		{"empty buffer: background and the 10x8 grid, centre lines in the border colour", func() *Scope { return pinned(40, 24) }, 0, 0, false, scopeEmpty},
		{"empty buffer with a trigger level and a trigger point: only the level tick is drawn", func() *Scope {
			s := pinned(40, 24)
			s.Trigger, s.TrigAt = 100, 5
			return s
		}, 0, 0, false, scopeEmptyTrig},
		{"partial buffer, fewer samples than columns: steps, a level tick and a point tick, off the origin", func() *Scope {
			s := pinned(30, 20)
			s.DivX, s.DivY = 6, 3
			s.Samples = scopeRamp(7, 20, 180, -1, 0)
			s.Trigger, s.TrigAt = 90, 3
			return s
		}, 4, 3, false, scopePartial},
		{"partial buffer, a trigger point past the end: the tick sits on the last sample", func() *Scope {
			s := pinned(30, 20)
			s.Samples = scopeRamp(7, 20, 180, -1, 0)
			s.TrigAt = 50
			return s
		}, 0, 0, false, scopePointPastEnd},
		{"full buffer, more samples than columns: a column is the min to max, a spike kept, the point past the end clamped", func() *Scope {
			s := pinned(24, 20)
			s.Samples = scopeRamp(100, 10, 190, 41, 199)
			s.Trigger, s.TrigAt = 150, 400
			return s
		}, 0, 0, false, scopeFull},
		{"wrapped buffer: the same samples rotated, so the trace is not monotone", func() *Scope {
			s := pinned(24, 20)
			r := scopeRamp(100, 10, 190, -1, 0)
			s.Samples = append(append([]uint16{}, r[37:]...), r[:37]...)
			s.Trigger, s.TrigAt = 60, 63
			return s
		}, 0, 0, false, scopeWrapped},
		{"samples clamped at both ends, a level on Hi and a point at index 0, ticks kept inside the widget", func() *Scope {
			s := pinned(20, 16)
			s.Lo, s.Hi = 50, 150
			s.Samples = []uint16{0, 300, 49, 151, 50, 150, 7, 65535}
			s.Trigger, s.TrigAt = 150, 0
			return s
		}, 0, 0, false, scopeClamped},
		{"a level on Lo and a point on the last sample: ticks kept inside at the bottom and the right", func() *Scope {
			s := pinned(20, 16)
			s.Lo, s.Hi = 50, 150
			s.Samples = []uint16{60, 70, 80, 90}
			s.Trigger, s.TrigAt = 50, 3
			return s
		}, 0, 0, false, scopeEdgeTicks},
		{"Hi not above Lo: every sample on the middle row", func() *Scope {
			s := pinned(10, 13)
			s.Lo, s.Hi = 5, 5
			s.DivX, s.DivY = 2, 2
			s.Samples = []uint16{0, 9, 5, 200}
			return s
		}, 0, 0, false, scopeFlat},
		{"odd divisions and none: no centre line, and a zero DivX draws no vertical line", func() *Scope {
			s := pinned(15, 9)
			s.DivX, s.DivY = 0, 3
			s.Samples = []uint16{100}
			return s
		}, 0, 0, false, scopeOddDiv},
		{"a display that reports a clip: Draw ignores it", func() *Scope {
			s := pinned(16, 12)
			s.DivX, s.DivY = 4, 2
			s.Samples = scopeRamp(9, 0, 200, -1, 0)
			s.Trigger, s.TrigAt = 100, 4
			return s
		}, 0, 0, true, scopeClipped},
	}
}

// The exact fills of Scope.Draw, in order, for the configurations that reach
// every branch of it: pinned so that the function can be cut into steps with
// no change to what reaches the display. SCOPE_GEN=1 prints the constants.
func TestScopeDrawCallsArePinned(t *testing.T) {
	gen := os.Getenv("SCOPE_GEN") != ""
	for _, c := range scopeCases() {
		w, h := int16(60)+c.ox, int16(40)+c.oy
		got := strings.Join(scopeCalls(c.scope(), c.ox, c.oy, w, h, c.clip), "\n")
		if gen {
			fmt.Printf("// %s\nGEN %q\n%s\nENDGEN\n", c.name, c.name, got)
			continue
		}
		if got != strings.Trim(c.want, "\n") {
			t.Errorf("%s: calls differ; got:\n%s", c.name, got)
		}
	}
}

// The calls the unchanged Scope.Draw made (7e4b89da), one per line, in order.

const scopeEmpty = `
fill 0 0 40 24 #0a0c10
fill 4 0 1 24 #32323c
fill 8 0 1 24 #32323c
fill 12 0 1 24 #32323c
fill 16 0 1 24 #32323c
fill 20 0 1 24 #282c3c
fill 24 0 1 24 #32323c
fill 28 0 1 24 #32323c
fill 32 0 1 24 #32323c
fill 36 0 1 24 #32323c
fill 0 3 40 1 #32323c
fill 0 6 40 1 #32323c
fill 0 9 40 1 #32323c
fill 0 12 40 1 #282c3c
fill 0 15 40 1 #32323c
fill 0 18 40 1 #32323c
fill 0 21 40 1 #32323c
`

const scopeEmptyTrig = `
fill 0 0 40 24 #0a0c10
fill 4 0 1 24 #32323c
fill 8 0 1 24 #32323c
fill 12 0 1 24 #32323c
fill 16 0 1 24 #32323c
fill 20 0 1 24 #282c3c
fill 24 0 1 24 #32323c
fill 28 0 1 24 #32323c
fill 32 0 1 24 #32323c
fill 36 0 1 24 #32323c
fill 0 3 40 1 #32323c
fill 0 6 40 1 #32323c
fill 0 9 40 1 #32323c
fill 0 12 40 1 #282c3c
fill 0 15 40 1 #32323c
fill 0 18 40 1 #32323c
fill 0 21 40 1 #32323c
fill 0 11 5 3 #fa3c3c
`

const scopePartial = `
fill 4 3 30 20 #0a0c10
fill 9 3 1 20 #32323c
fill 14 3 1 20 #32323c
fill 19 3 1 20 #282c3c
fill 24 3 1 20 #32323c
fill 29 3 1 20 #32323c
fill 4 9 30 1 #32323c
fill 4 16 30 1 #32323c
fill 4 21 1 1 #50c878
fill 5 21 1 1 #50c878
fill 6 21 1 1 #50c878
fill 7 21 1 1 #50c878
fill 8 21 1 1 #50c878
fill 9 18 1 4 #50c878
fill 10 18 1 1 #50c878
fill 11 18 1 1 #50c878
fill 12 18 1 1 #50c878
fill 13 16 1 3 #50c878
fill 14 16 1 1 #50c878
fill 15 16 1 1 #50c878
fill 16 16 1 1 #50c878
fill 17 13 1 4 #50c878
fill 18 13 1 1 #50c878
fill 19 13 1 1 #50c878
fill 20 13 1 1 #50c878
fill 21 13 1 1 #50c878
fill 22 11 1 3 #50c878
fill 23 11 1 1 #50c878
fill 24 11 1 1 #50c878
fill 25 11 1 1 #50c878
fill 26 8 1 4 #50c878
fill 27 8 1 1 #50c878
fill 28 8 1 1 #50c878
fill 29 8 1 1 #50c878
fill 30 5 1 4 #50c878
fill 31 5 1 1 #50c878
fill 32 5 1 1 #50c878
fill 33 5 1 1 #50c878
fill 4 13 5 3 #fa3c3c
fill 15 3 3 5 #fa3c3c
`

const scopeFull = `
fill 0 0 24 20 #0a0c10
fill 2 0 1 20 #32323c
fill 4 0 1 20 #32323c
fill 7 0 1 20 #32323c
fill 9 0 1 20 #32323c
fill 12 0 1 20 #282c3c
fill 14 0 1 20 #32323c
fill 16 0 1 20 #32323c
fill 19 0 1 20 #32323c
fill 21 0 1 20 #32323c
fill 0 2 24 1 #32323c
fill 0 5 24 1 #32323c
fill 0 7 24 1 #32323c
fill 0 10 24 1 #282c3c
fill 0 12 24 1 #32323c
fill 0 15 24 1 #32323c
fill 0 17 24 1 #32323c
fill 0 18 1 2 #50c878
fill 1 17 1 2 #50c878
fill 2 17 1 1 #50c878
fill 3 16 1 2 #50c878
fill 4 15 1 2 #50c878
fill 5 14 1 2 #50c878
fill 6 14 1 1 #50c878
fill 7 13 1 2 #50c878
fill 8 12 1 2 #50c878
fill 9 12 1 1 #50c878
fill 10 1 1 12 #50c878
fill 11 10 1 2 #50c878
fill 12 9 1 2 #50c878
fill 13 9 1 1 #50c878
fill 14 8 1 2 #50c878
fill 15 7 1 2 #50c878
fill 16 7 1 1 #50c878
fill 17 6 1 2 #50c878
fill 18 5 1 2 #50c878
fill 19 4 1 2 #50c878
fill 20 4 1 1 #50c878
fill 21 3 1 2 #50c878
fill 22 2 1 2 #50c878
fill 23 1 1 2 #50c878
fill 0 4 5 3 #fa3c3c
fill 21 0 3 5 #fa3c3c
`

const scopeWrapped = `
fill 0 0 24 20 #0a0c10
fill 2 0 1 20 #32323c
fill 4 0 1 20 #32323c
fill 7 0 1 20 #32323c
fill 9 0 1 20 #32323c
fill 12 0 1 20 #282c3c
fill 14 0 1 20 #32323c
fill 16 0 1 20 #32323c
fill 19 0 1 20 #32323c
fill 21 0 1 20 #32323c
fill 0 2 24 1 #32323c
fill 0 5 24 1 #32323c
fill 0 7 24 1 #32323c
fill 0 10 24 1 #282c3c
fill 0 12 24 1 #32323c
fill 0 15 24 1 #32323c
fill 0 17 24 1 #32323c
fill 0 12 1 1 #50c878
fill 1 11 1 2 #50c878
fill 2 10 1 2 #50c878
fill 3 10 1 1 #50c878
fill 4 9 1 2 #50c878
fill 5 8 1 2 #50c878
fill 6 7 1 2 #50c878
fill 7 7 1 1 #50c878
fill 8 6 1 2 #50c878
fill 9 5 1 2 #50c878
fill 10 5 1 1 #50c878
fill 11 4 1 2 #50c878
fill 12 3 1 2 #50c878
fill 13 2 1 2 #50c878
fill 14 2 1 1 #50c878
fill 15 1 1 19 #50c878
fill 16 18 1 1 #50c878
fill 17 17 1 2 #50c878
fill 18 16 1 2 #50c878
fill 19 15 1 2 #50c878
fill 20 15 1 1 #50c878
fill 21 14 1 2 #50c878
fill 22 13 1 2 #50c878
fill 23 12 1 2 #50c878
fill 0 13 5 3 #fa3c3c
fill 14 0 3 5 #fa3c3c
`

const scopeClamped = `
fill 0 0 20 16 #0a0c10
fill 2 0 1 16 #32323c
fill 4 0 1 16 #32323c
fill 6 0 1 16 #32323c
fill 8 0 1 16 #32323c
fill 10 0 1 16 #282c3c
fill 12 0 1 16 #32323c
fill 14 0 1 16 #32323c
fill 16 0 1 16 #32323c
fill 18 0 1 16 #32323c
fill 0 2 20 1 #32323c
fill 0 4 20 1 #32323c
fill 0 6 20 1 #32323c
fill 0 8 20 1 #282c3c
fill 0 10 20 1 #32323c
fill 0 12 20 1 #32323c
fill 0 14 20 1 #32323c
fill 0 15 1 1 #50c878
fill 1 15 1 1 #50c878
fill 2 15 1 1 #50c878
fill 3 0 1 16 #50c878
fill 4 0 1 1 #50c878
fill 5 0 1 16 #50c878
fill 6 15 1 1 #50c878
fill 7 15 1 1 #50c878
fill 8 0 1 16 #50c878
fill 9 0 1 1 #50c878
fill 10 0 1 16 #50c878
fill 11 15 1 1 #50c878
fill 12 15 1 1 #50c878
fill 13 0 1 16 #50c878
fill 14 0 1 1 #50c878
fill 15 0 1 16 #50c878
fill 16 15 1 1 #50c878
fill 17 15 1 1 #50c878
fill 18 0 1 16 #50c878
fill 19 0 1 1 #50c878
fill 0 0 5 3 #fa3c3c
fill 0 0 3 5 #fa3c3c
`

const scopeEdgeTicks = `
fill 0 0 20 16 #0a0c10
fill 2 0 1 16 #32323c
fill 4 0 1 16 #32323c
fill 6 0 1 16 #32323c
fill 8 0 1 16 #32323c
fill 10 0 1 16 #282c3c
fill 12 0 1 16 #32323c
fill 14 0 1 16 #32323c
fill 16 0 1 16 #32323c
fill 18 0 1 16 #32323c
fill 0 2 20 1 #32323c
fill 0 4 20 1 #32323c
fill 0 6 20 1 #32323c
fill 0 8 20 1 #282c3c
fill 0 10 20 1 #32323c
fill 0 12 20 1 #32323c
fill 0 14 20 1 #32323c
fill 0 14 1 1 #50c878
fill 1 14 1 1 #50c878
fill 2 14 1 1 #50c878
fill 3 14 1 1 #50c878
fill 4 14 1 1 #50c878
fill 5 12 1 3 #50c878
fill 6 12 1 1 #50c878
fill 7 12 1 1 #50c878
fill 8 12 1 1 #50c878
fill 9 12 1 1 #50c878
fill 10 11 1 2 #50c878
fill 11 11 1 1 #50c878
fill 12 11 1 1 #50c878
fill 13 11 1 1 #50c878
fill 14 11 1 1 #50c878
fill 15 9 1 3 #50c878
fill 16 9 1 1 #50c878
fill 17 9 1 1 #50c878
fill 18 9 1 1 #50c878
fill 19 9 1 1 #50c878
fill 0 13 5 3 #fa3c3c
fill 14 0 3 5 #fa3c3c
`

const scopeFlat = `
fill 0 0 10 13 #0a0c10
fill 5 0 1 13 #282c3c
fill 0 6 10 1 #282c3c
fill 0 6 1 1 #50c878
fill 1 6 1 1 #50c878
fill 2 6 1 1 #50c878
fill 3 6 1 1 #50c878
fill 4 6 1 1 #50c878
fill 5 6 1 1 #50c878
fill 6 6 1 1 #50c878
fill 7 6 1 1 #50c878
fill 8 6 1 1 #50c878
fill 9 6 1 1 #50c878
`

const scopeOddDiv = `
fill 0 0 15 9 #0a0c10
fill 0 3 15 1 #32323c
fill 0 6 15 1 #32323c
fill 0 4 1 1 #50c878
fill 1 4 1 1 #50c878
fill 2 4 1 1 #50c878
fill 3 4 1 1 #50c878
fill 4 4 1 1 #50c878
fill 5 4 1 1 #50c878
fill 6 4 1 1 #50c878
fill 7 4 1 1 #50c878
fill 8 4 1 1 #50c878
fill 9 4 1 1 #50c878
fill 10 4 1 1 #50c878
fill 11 4 1 1 #50c878
fill 12 4 1 1 #50c878
fill 13 4 1 1 #50c878
fill 14 4 1 1 #50c878
`

const scopeClipped = `
fill 0 0 16 12 #0a0c10
fill 4 0 1 12 #32323c
fill 8 0 1 12 #282c3c
fill 12 0 1 12 #32323c
fill 0 6 16 1 #282c3c
fill 0 11 1 1 #50c878
fill 1 11 1 1 #50c878
fill 2 10 1 2 #50c878
fill 3 10 1 1 #50c878
fill 4 9 1 2 #50c878
fill 5 9 1 1 #50c878
fill 6 7 1 3 #50c878
fill 7 7 1 1 #50c878
fill 8 6 1 2 #50c878
fill 9 5 1 2 #50c878
fill 10 5 1 1 #50c878
fill 11 3 1 3 #50c878
fill 12 3 1 1 #50c878
fill 13 2 1 2 #50c878
fill 14 2 1 1 #50c878
fill 15 0 1 3 #50c878
fill 0 5 5 3 #fa3c3c
fill 6 0 3 5 #fa3c3c
`

const scopePointPastEnd = `
fill 0 0 30 20 #0a0c10
fill 3 0 1 20 #32323c
fill 6 0 1 20 #32323c
fill 9 0 1 20 #32323c
fill 12 0 1 20 #32323c
fill 15 0 1 20 #282c3c
fill 18 0 1 20 #32323c
fill 21 0 1 20 #32323c
fill 24 0 1 20 #32323c
fill 27 0 1 20 #32323c
fill 0 2 30 1 #32323c
fill 0 5 30 1 #32323c
fill 0 7 30 1 #32323c
fill 0 10 30 1 #282c3c
fill 0 12 30 1 #32323c
fill 0 15 30 1 #32323c
fill 0 17 30 1 #32323c
fill 0 18 1 1 #50c878
fill 1 18 1 1 #50c878
fill 2 18 1 1 #50c878
fill 3 18 1 1 #50c878
fill 4 18 1 1 #50c878
fill 5 15 1 4 #50c878
fill 6 15 1 1 #50c878
fill 7 15 1 1 #50c878
fill 8 15 1 1 #50c878
fill 9 13 1 3 #50c878
fill 10 13 1 1 #50c878
fill 11 13 1 1 #50c878
fill 12 13 1 1 #50c878
fill 13 10 1 4 #50c878
fill 14 10 1 1 #50c878
fill 15 10 1 1 #50c878
fill 16 10 1 1 #50c878
fill 17 10 1 1 #50c878
fill 18 8 1 3 #50c878
fill 19 8 1 1 #50c878
fill 20 8 1 1 #50c878
fill 21 8 1 1 #50c878
fill 22 5 1 4 #50c878
fill 23 5 1 1 #50c878
fill 24 5 1 1 #50c878
fill 25 5 1 1 #50c878
fill 26 2 1 4 #50c878
fill 27 2 1 1 #50c878
fill 28 2 1 1 #50c878
fill 29 2 1 1 #50c878
fill 24 0 3 5 #fa3c3c
`
