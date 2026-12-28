package widget

import (
	"fmt"
	"hash/fnv"
	"image/color"
	"strings"
	"testing"

	ui "github.com/itohio/tinygui"
)

// chartRecorder is a displayer that writes down every draw call, in order, and
// draws nothing: "fill x y w h #rrggbb" for a rectangle; the pixels of text, a
// run of SetPixel calls between two rectangles, as one line with their number
// and a hash of every x, y and colour in order ("text N px #hash").
type chartRecorder struct {
	*canvas
	calls []string
	run   int
	hash  uint64
	h     interface {
		Write([]byte) (int, error)
		Sum64() uint64
		Reset()
	}
}

func newChartRecorder(w, h int16) *chartRecorder {
	r := &chartRecorder{canvas: newCanvas(w, h)}
	r.h = fnv.New64a()
	return r
}

func (r *chartRecorder) flush() {
	if r.run > 0 {
		r.calls = append(r.calls, fmt.Sprintf("text %d px #%016x", r.run, r.h.Sum64()))
		r.run = 0
		r.h.Reset()
	}
}

func (r *chartRecorder) FillRectangle(x, y, w, h int16, c color.RGBA) error {
	r.flush()
	r.calls = append(r.calls, fmt.Sprintf("fill %d %d %d %d #%02x%02x%02x", x, y, w, h, c.R, c.G, c.B))
	return nil
}

func (r *chartRecorder) SetPixel(x, y int16, c color.RGBA) {
	r.run++
	fmt.Fprintf(r.h, "%d,%d,%02x%02x%02x;", x, y, c.R, c.G, c.B)
}

// clippedChartRecorder reports a clip rectangle, as one band of a framebuffer
// does: Chart.Draw ignores it, and this pins that.
type clippedChartRecorder struct{ *chartRecorder }

func (r clippedChartRecorder) Clip() (int16, int16, int16, int16) { return 0, 3, r.canvas.w, 4 }

// chartCalls draws c at (ox, oy) on a display of w by h and returns the calls.
func chartCalls(c *Chart, ox, oy, w, h int16, clip bool) []string {
	rec := newChartRecorder(w, h)
	if clip {
		ctx := ui.NewContext(clippedChartRecorder{rec}, uint16(w), uint16(h), ox, oy)
		c.Draw(&ctx)
	} else {
		ctx := ui.NewContext(rec, uint16(w), uint16(h), ox, oy)
		c.Draw(&ctx)
	}
	rec.flush()
	return rec.calls
}

// ramp is n samples from lo to hi; spike puts a sample at 3 times hi.
func ramp(n int, lo, hi int16, spike int) []int16 {
	s := make([]int16, n)
	for i := range s {
		s[i] = lo + int16(int(hi-lo)*i/max(n-1, 1))
	}
	if spike >= 0 {
		s[spike] = 3 * hi
	}
	return s
}

func newPinnedChart(w, h uint16) *Chart {
	c := NewChart(w, h, chTheme())
	c.Lo, c.Hi = -20, 80
	return c
}

// The exact draw calls of Chart.Draw, in order, for the configurations that
// reach every branch of it: pinned so that the function can be cut into steps
// with no change to what reaches the display.
func TestChartDrawCallsArePinned(t *testing.T) {
	for _, c := range []struct {
		name   string
		chart  func() *Chart
		ox, oy int16
		clip   bool
		want   string
	}{
		{"no series, no grid, no labels", func() *Chart { return newPinnedChart(16, 14) }, 0, 0, false, chartNoSeries},
		{"no series, grid and ticks, y labels", func() *Chart {
			c := newPinnedChart(40, 21)
			c.DivX, c.DivY, c.YLabels = 4, 3, true
			return c
		}, 0, 0, false, chartGridLabels},
		{"one series with fewer samples than columns, joined by steps, off the origin", func() *Chart {
			c := newPinnedChart(20, 15)
			c.Series = []Series{{Samples: ramp(6, -20, 80, -1)}}
			return c
		}, 3, 2, false, chartFewSamples},
		{"one series with more samples than columns: a column is the min to max, a spike kept", func() *Chart {
			c := newPinnedChart(12, 15)
			c.Series = []Series{{Samples: ramp(50, 0, 60, 27)}}
			return c
		}, 0, 0, false, chartManySamples},
		{"five series with the palette wrapped and one colour of its own, grid, labels", func() *Chart {
			c := newPinnedChart(40, 21)
			c.DivX, c.DivY, c.YLabels = 3, 2, true
			c.Lo, c.Hi = -500, 1000
			own := color.RGBA{1, 2, 3, 255}
			c.Series = []Series{
				{Samples: ramp(7, -500, 1000, -1)},
				{Samples: ramp(30, -500, 1000, 12)},
				{Samples: ramp(3, 1000, -500, -1)},
				{Samples: ramp(11, 0, 500, -1), Color: own},
				{Samples: []int16{200, 200, 200, 200, 200}},
			}
			return c
		}, 0, 0, false, chartFiveSeries},
		{"values outside Lo..Hi are clamped, an empty series is skipped, a one-sample series", func() *Chart {
			c := newPinnedChart(10, 13)
			c.Series = []Series{{Samples: []int16{-300, 500, -300, 500}}, {}, {Samples: []int16{30}}}
			return c
		}, 0, 0, false, chartClamped},
		{"Hi not above Lo: every sample on the middle row", func() *Chart {
			c := newPinnedChart(10, 13)
			c.Lo, c.Hi = 5, 5
			c.DivX, c.DivY = 2, 2
			c.Series = []Series{{Samples: ramp(4, 0, 9, -1)}}
			return c
		}, 0, 0, false, chartFlatRange},
		{"a display that reports a clip: Draw ignores it", func() *Chart {
			c := newPinnedChart(24, 15)
			c.DivX, c.DivY, c.YLabels = 2, 2, true
			c.Series = []Series{{Samples: ramp(9, -20, 80, -1)}}
			return c
		}, 0, 0, true, chartClipped},
		{"labels wider than the widget leave no plot: nothing is drawn", func() *Chart {
			c := newPinnedChart(8, 14)
			c.Lo, c.Hi, c.YLabels = -30000, 30000, true
			c.Series = []Series{{Samples: ramp(5, 0, 9, -1)}}
			return c
		}, 0, 0, false, ""},
	} {
		w, h := int16(60)+c.ox, int16(40)+c.oy
		got := strings.Join(chartCalls(c.chart(), c.ox, c.oy, w, h, c.clip), "\n")
		if got != strings.Trim(c.want, "\n") {
			t.Errorf("%s: calls differ; got:\n%s", c.name, got)
		}
	}
}

// The calls the unchanged Chart.Draw made (4c2dcbc1), one per line, in order.
const chartNoSeries = `
fill 0 0 16 14 #0a0c10
fill 0 0 1 14 #282c3c
fill 0 13 16 1 #282c3c
`

const chartGridLabels = `
fill 0 0 40 21 #0a0c10
fill 25 0 1 21 #32323c
fill 30 0 1 21 #32323c
fill 35 0 1 21 #32323c
fill 20 7 20 1 #32323c
fill 20 14 20 1 #32323c
fill 20 0 1 21 #282c3c
fill 20 20 20 1 #282c3c
fill 25 18 1 3 #282c3c
fill 30 18 1 3 #282c3c
fill 35 18 1 3 #282c3c
fill 20 7 3 1 #282c3c
fill 20 14 3 1 #282c3c
text 75 px #d355a2953df0155d
`

const chartFewSamples = `
fill 3 2 20 15 #0a0c10
fill 3 2 1 15 #282c3c
fill 3 16 20 1 #282c3c
fill 3 16 1 1 #50c878
fill 4 16 1 1 #50c878
fill 5 16 1 1 #50c878
fill 6 16 1 1 #50c878
fill 7 14 1 3 #50c878
fill 8 14 1 1 #50c878
fill 9 14 1 1 #50c878
fill 10 11 1 4 #50c878
fill 11 11 1 1 #50c878
fill 12 11 1 1 #50c878
fill 13 8 1 4 #50c878
fill 14 8 1 1 #50c878
fill 15 8 1 1 #50c878
fill 16 8 1 1 #50c878
fill 17 5 1 4 #50c878
fill 18 5 1 1 #50c878
fill 19 5 1 1 #50c878
fill 20 2 1 4 #50c878
fill 21 2 1 1 #50c878
fill 22 2 1 1 #50c878
`

const chartManySamples = `
fill 0 0 12 15 #0a0c10
fill 0 0 1 15 #282c3c
fill 0 14 12 1 #282c3c
fill 0 11 1 2 #50c878
fill 1 11 1 1 #50c878
fill 2 10 1 2 #50c878
fill 3 9 1 2 #50c878
fill 4 8 1 2 #50c878
fill 5 8 1 1 #50c878
fill 6 0 1 9 #50c878
fill 7 6 1 2 #50c878
fill 8 6 1 1 #50c878
fill 9 5 1 2 #50c878
fill 10 4 1 2 #50c878
fill 11 3 1 2 #50c878
`

const chartFiveSeries = `
fill 0 0 40 21 #0a0c10
fill 30 0 1 21 #32323c
fill 35 0 1 21 #32323c
fill 26 10 14 1 #32323c
fill 26 0 1 21 #282c3c
fill 26 20 14 1 #282c3c
fill 30 18 1 3 #282c3c
fill 35 18 1 3 #282c3c
fill 26 10 3 1 #282c3c
fill 26 20 1 1 #50c878
fill 27 20 1 1 #50c878
fill 28 17 1 4 #50c878
fill 29 17 1 1 #50c878
fill 30 14 1 4 #50c878
fill 31 14 1 1 #50c878
fill 32 10 1 5 #50c878
fill 33 10 1 1 #50c878
fill 34 7 1 4 #50c878
fill 35 7 1 1 #50c878
fill 36 4 1 4 #50c878
fill 37 4 1 1 #50c878
fill 38 0 1 5 #50c878
fill 39 0 1 1 #50c878
fill 26 20 1 1 #00bed2
fill 27 18 1 3 #00bed2
fill 28 17 1 2 #00bed2
fill 29 16 1 2 #00bed2
fill 30 14 1 3 #00bed2
fill 31 13 1 2 #00bed2
fill 32 0 1 14 #00bed2
fill 33 9 1 3 #00bed2
fill 34 8 1 2 #00bed2
fill 35 7 1 2 #00bed2
fill 36 5 1 3 #00bed2
fill 37 4 1 2 #00bed2
fill 38 3 1 2 #00bed2
fill 39 0 1 4 #00bed2
fill 26 0 1 1 #e6b428
fill 27 0 1 1 #e6b428
fill 28 0 1 1 #e6b428
fill 29 0 1 1 #e6b428
fill 30 0 1 1 #e6b428
fill 31 0 1 11 #e6b428
fill 32 10 1 1 #e6b428
fill 33 10 1 1 #e6b428
fill 34 10 1 1 #e6b428
fill 35 10 1 1 #e6b428
fill 36 10 1 11 #e6b428
fill 37 20 1 1 #e6b428
fill 38 20 1 1 #e6b428
fill 39 20 1 1 #e6b428
fill 26 14 1 1 #010203
fill 27 14 1 1 #010203
fill 28 13 1 2 #010203
fill 29 12 1 2 #010203
fill 30 12 1 1 #010203
fill 31 12 1 1 #010203
fill 32 11 1 2 #010203
fill 33 10 1 2 #010203
fill 34 10 1 1 #010203
fill 35 9 1 2 #010203
fill 36 9 1 1 #010203
fill 37 8 1 2 #010203
fill 38 8 1 1 #010203
fill 39 7 1 2 #010203
fill 26 11 1 1 #50c878
fill 27 11 1 1 #50c878
fill 28 11 1 1 #50c878
fill 29 11 1 1 #50c878
fill 30 11 1 1 #50c878
fill 31 11 1 1 #50c878
fill 32 11 1 1 #50c878
fill 33 11 1 1 #50c878
fill 34 11 1 1 #50c878
fill 35 11 1 1 #50c878
fill 36 11 1 1 #50c878
fill 37 11 1 1 #50c878
fill 38 11 1 1 #50c878
fill 39 11 1 1 #50c878
text 127 px #446fe076fc00ad0a
`

const chartClamped = `
fill 0 0 10 13 #0a0c10
fill 0 0 1 13 #282c3c
fill 0 12 10 1 #282c3c
fill 0 12 1 1 #50c878
fill 1 12 1 1 #50c878
fill 2 12 1 1 #50c878
fill 3 0 1 13 #50c878
fill 4 0 1 1 #50c878
fill 5 0 1 13 #50c878
fill 6 12 1 1 #50c878
fill 7 12 1 1 #50c878
fill 8 0 1 13 #50c878
fill 9 0 1 1 #50c878
fill 0 6 1 1 #e6b428
fill 1 6 1 1 #e6b428
fill 2 6 1 1 #e6b428
fill 3 6 1 1 #e6b428
fill 4 6 1 1 #e6b428
fill 5 6 1 1 #e6b428
fill 6 6 1 1 #e6b428
fill 7 6 1 1 #e6b428
fill 8 6 1 1 #e6b428
fill 9 6 1 1 #e6b428
`

const chartFlatRange = `
fill 0 0 10 13 #0a0c10
fill 5 0 1 13 #32323c
fill 0 6 10 1 #32323c
fill 0 0 1 13 #282c3c
fill 0 12 10 1 #282c3c
fill 5 10 1 3 #282c3c
fill 0 6 3 1 #282c3c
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

const chartClipped = `
fill 0 0 24 15 #0a0c10
fill 22 0 1 15 #32323c
fill 20 7 4 1 #32323c
fill 20 0 1 15 #282c3c
fill 20 14 4 1 #282c3c
fill 22 12 1 3 #282c3c
fill 20 7 3 1 #282c3c
fill 20 13 1 2 #50c878
fill 21 9 1 5 #50c878
fill 22 6 1 4 #50c878
fill 23 0 1 7 #50c878
text 75 px #6c4c0c6af3c8af9d
`
