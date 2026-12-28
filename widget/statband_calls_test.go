package widget

import (
	"fmt"
	"image/color"
	"strings"
	"testing"

	ui "github.com/itohio/tinygui"
)

// callRecorder is a displayer that writes down every draw call, in order, and
// draws nothing: "fill x y w h #rrggbb" for a rectangle, "px x y #rrggbb" for a
// point.
type callRecorder struct {
	*canvas
	calls []string
}

func (r *callRecorder) FillRectangle(x, y, w, h int16, c color.RGBA) error {
	r.calls = append(r.calls, fmt.Sprintf("fill %d %d %d %d #%02x%02x%02x", x, y, w, h, c.R, c.G, c.B))
	return nil
}

func (r *callRecorder) SetPixel(x, y int16, c color.RGBA) {
	r.calls = append(r.calls, fmt.Sprintf("px %d %d #%02x%02x%02x", x, y, c.R, c.G, c.B))
}

// clippedRecorder reports a clip rectangle, as one band of a framebuffer does.
type clippedRecorder struct {
	callRecorder
	cy, ch int16
}

func (r *clippedRecorder) Clip() (int16, int16, int16, int16) { return 0, r.cy, r.canvas.w, r.ch }

// statBandCalls draws b at (x0, y0) of a display of w by h pixels, with the
// clip rows cy..cy+ch-1 when ch > 0, and returns the draw calls.
func statBandCalls(b *StatBand, x0, y0, w, h, cy, ch int16) []string {
	rec := callRecorder{canvas: newCanvas(w, h)}
	if ch == 0 {
		ctx := ui.NewContext(&rec, uint16(w), uint16(h), x0, y0)
		b.Draw(&ctx)
		return rec.calls
	}
	clip := &clippedRecorder{callRecorder: rec, cy: cy, ch: ch}
	ctx := ui.NewContext(clip, uint16(w), uint16(h), x0, y0)
	b.Draw(&ctx)
	return clip.calls
}

// pushMix pushes n columns that sweep the mean through the whole strip, with
// spreads from none to wider than the zone and every state.
func pushMix(b *StatBand, n int) {
	for i := 0; i < n; i++ {
		dev := float32((i*7)%25 - 12)
		b.Push(dev, float32(i%5), uint8(i%3))
	}
}

// The exact draw calls of StatBand.Draw, in order, for the configurations that
// reach every branch of it: pinned so that the function can be cut into steps
// with no change to what reaches the display.
func TestStatBandDrawCallsArePinned(t *testing.T) {
	for _, c := range []struct {
		name   string
		band   func() *StatBand
		x0, y0 int16
		cy, ch int16
		want   []string
	}{
		{"bands only: no zone, a full history, the newest column brighter",
			func() *StatBand { b := newTestBand(); pushMix(b, 8); return b }, 0, 0, 0, 0, statBandBands},
		{"a short history that has not filled the strip",
			func() *StatBand { b := newTestBand(); pushMix(b, 3); return b }, 0, 0, 0, 0, statBandShort},
		{"zone, dashed thresholds and the mean line, the ring wrapped, drawn off the origin",
			func() *StatBand { b := newTestBand(WithBandZone(3)); pushMix(b, 13); return b }, 5, 7, 0, 0, statBandZone},
		{"zone, clipped to rows 5..8 of the strip",
			func() *StatBand { b := newTestBand(WithBandZone(3)); pushMix(b, 13); return b }, 0, 0, 5, 4, statBandClipped},
		{"a clip that starts above the strip and ends inside it, drawn off the origin",
			func() *StatBand { b := newTestBand(WithBandZone(2)); pushMix(b, 8); return b }, 0, 4, 0, 10, statBandClipTop},
		{"zero BG and zero threshold colour: no background and no dashes",
			func() *StatBand {
				st := *sbStyle
				st.BG, st.Accent = color.RGBA{}, color.RGBA{}
				b := NewStatBand(8, 21, 10, &st, WithBandAlpha(128), WithBandZone(3))
				pushMix(b, 8)
				return b
			}, 0, 0, 0, 0, statBandZeroBG},
		{"nothing pushed: the background and the zone only, no columns, no mean",
			func() *StatBand { return newTestBand(WithBandZone(3)) }, 0, 0, 0, 0, statBandEmpty},
	} {
		w, h := int16(8)+c.x0, int16(21)+c.y0
		got := statBandCalls(c.band(), c.x0, c.y0, w, h, c.cy, c.ch)
		if strings.Join(got, "\n") != strings.Join(c.want, "\n") {
			t.Errorf("%s: %d calls, want %d; got:\n%s", c.name, len(got), len(c.want), strings.Join(got, "\n"))
		}
	}
}

// The calls the unchanged StatBand.Draw made (4c2dcbc1), one per line, in order.
var statBandBands = []string{
	"fill 0 0 8 21 #0a0e14",
	"fill 1 14 1 3 #83671c",
	"fill 2 6 1 5 #813f42",
	"fill 3 0 1 5 #1f7157",
	"fill 4 15 1 6 #83671c",
	"fill 6 4 1 3 #1f7157",
	"fill 7 0 1 3 #aa841e",
	"fill 0 20 1 1 #e6edf3",
	"fill 1 15 1 5 #e6edf3",
	"fill 2 8 1 7 #e6edf3",
	"fill 3 1 1 7 #e6edf3",
	"fill 4 2 1 18 #e6edf3",
	"fill 5 12 1 7 #e6edf3",
	"fill 6 5 1 7 #e6edf3",
	"fill 7 0 1 5 #e6edf3",
}

var statBandShort = []string{
	"fill 0 0 8 21 #0a0e14",
	"fill 6 14 1 3 #83671c",
	"fill 7 6 1 5 #a85052",
	"fill 5 20 1 1 #e6edf3",
	"fill 6 15 1 5 #e6edf3",
	"fill 7 8 1 7 #e6edf3",
}

var statBandZone = []string{
	"fill 5 7 8 7 #0a0e14",
	"fill 5 21 8 7 #0a0e14",
	"fill 5 14 8 7 #0e2a22",
	"fill 6 11 1 3 #1f7157",
	"fill 7 7 1 3 #83671c",
	"fill 8 20 1 1 #834d49",
	"fill 8 21 1 6 #813f42",
	"fill 9 12 1 2 #1f7157",
	"fill 9 14 1 7 #217f5d",
	"fill 11 26 1 2 #813f42",
	"fill 12 18 1 3 #279a71",
	"fill 12 21 1 2 #26916c",
	"fill 11 14 2 1 #2dd4bf",
	"fill 11 20 2 1 #2dd4bf",
	"fill 7 14 2 1 #2dd4bf",
	"fill 7 20 2 1 #2dd4bf",
	"fill 5 19 1 1 #e6edf3",
	"fill 6 12 1 7 #e6edf3",
	"fill 7 7 1 5 #e6edf3",
	"fill 8 8 1 16 #e6edf3",
	"fill 9 16 1 7 #e6edf3",
	"fill 10 9 1 7 #e6edf3",
	"fill 11 10 1 18 #e6edf3",
	"fill 12 20 1 7 #e6edf3",
}

var statBandClipped = []string{
	"fill 0 5 8 2 #0a0e14",
	"fill 0 7 8 2 #0e2a22",
	"fill 1 5 1 2 #1f7157",
	"fill 4 5 1 2 #1f7157",
	"fill 4 7 1 2 #217f5d",
	"fill 6 7 2 1 #2dd4bf",
	"fill 2 7 2 1 #2dd4bf",
	"fill 1 5 1 4 #e6edf3",
	"fill 3 5 1 4 #e6edf3",
	"fill 5 5 1 4 #e6edf3",
	"fill 6 5 1 4 #e6edf3",
}

var statBandClipTop = []string{
	"fill 0 4 8 6 #0a0e14",
	"fill 3 4 1 5 #1f7157",
	"fill 6 8 1 2 #1f7157",
	"fill 7 4 1 3 #aa841e",
	"fill 3 5 1 5 #e6edf3",
	"fill 4 6 1 4 #e6edf3",
	"fill 6 9 1 1 #e6edf3",
	"fill 7 4 1 5 #e6edf3",
}

var statBandZeroBG = []string{
	"fill 0 7 8 7 #0e2a22",
	"fill 1 14 1 3 #7e6012",
	"fill 2 6 1 1 #7c3838",
	"fill 2 7 1 4 #834d49",
	"fill 3 0 1 5 #1a6a4d",
	"fill 4 15 1 6 #7e6012",
	"fill 6 4 1 3 #1a6a4d",
	"fill 7 0 1 3 #a77f18",
	"fill 0 20 1 1 #e6edf3",
	"fill 1 15 1 5 #e6edf3",
	"fill 2 8 1 7 #e6edf3",
	"fill 3 1 1 7 #e6edf3",
	"fill 4 2 1 18 #e6edf3",
	"fill 5 12 1 7 #e6edf3",
	"fill 6 5 1 7 #e6edf3",
	"fill 7 0 1 5 #e6edf3",
}

var statBandEmpty = []string{
	"fill 0 0 8 7 #0a0e14",
	"fill 0 14 8 7 #0a0e14",
	"fill 0 7 8 7 #0e2a22",
	"fill 6 7 2 1 #2dd4bf",
	"fill 6 13 2 1 #2dd4bf",
	"fill 2 7 2 1 #2dd4bf",
	"fill 2 13 2 1 #2dd4bf",
}
