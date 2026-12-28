package widget

import (
	"fmt"
	"image/color"
	"strings"
	"testing"

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/internal/check"
	"tinygo.org/x/drivers"
)

type mockDisplay struct{}

func (mockDisplay) SetPixel(int16, int16, color.RGBA) {}
func (mockDisplay) Display() error                    { return nil }
func (mockDisplay) Size() (int16, int16)              { return 128, 64 }
func (mockDisplay) DrawBuffer(int16, int16, int16, int16, []uint8) error {
	return nil
}
func (mockDisplay) DrawRGBBitmap(int16, int16, []uint16, int16, int16) error {
	return nil
}
func (mockDisplay) DrawRGBBitmap8(int16, int16, []uint8, int16, int16) error {
	return nil
}
func (mockDisplay) FillRectangle(int16, int16, int16, int16, color.RGBA) error {
	return nil
}
func (mockDisplay) FillRectangleWithBuffer(int16, int16, int16, int16, []color.RGBA) error {
	return nil
}
func (mockDisplay) FillScreen(color.RGBA) {}

var _ drivers.Displayer = mockDisplay{}
var _ ui.RectangleDisplayer = mockDisplay{}
var _ ui.BitmapDisplayer = mockDisplay{}

func TestVolumeGaugeDefaultsAndDraw(t *testing.T) {
	value := uint16(50)
	g := NewVolumeGauge[uint16](60, 10, &value, 0, 100, 0, color.RGBA{255, 255, 255, 255}, color.RGBA{0, 0, 0, 255})
	check.NotNil(t, g)
	check.Equal(t, uint8(defaultVolumeBars), g.bars)

	ctx := ui.NewContext(mockDisplay{}, 60, 10, 0, 0)
	notPanics(t, func() { g.Draw(&ctx) })
}

func TestSolidGaugeDraw(t *testing.T) {
	value := float32(0.5)
	g := NewSolidGauge[float32](80, 12, &value, 0, 1, color.RGBA{0, 255, 0, 255}, color.RGBA{0, 0, 0, 255})
	check.NotNil(t, g)

	ctx := ui.NewContext(mockDisplay{}, 80, 12, 0, 0)
	notPanics(t, func() { g.Draw(&ctx) })
}

// BarColor replaces the green-yellow-red ramp; nil keeps it.
func TestVolumeGaugeBarColorIsReplaceable(t *testing.T) {
	v := 100
	g := NewVolumeGauge(48, 8, &v, 0, 100, 4, color.RGBA{1, 2, 3, 255}, color.RGBA{})
	g.BarColor = func(float32) color.RGBA { return color.RGBA{0, 0, 255, 255} }
	c := newCanvas(48, 8)
	ctx := ui.NewContext(c, 48, 8, 0, 0)
	g.Draw(&ctx)
	if got := c.at(1, 4); got != (color.RGBA{0, 0, 255, 255}) {
		t.Fatalf("a bar is %v, want the BarColor blue", got)
	}
}

// fillRecorder records every rectangle a widget fills, in order, with its
// colour.
type fillRecorder struct {
	mockDisplay
	b strings.Builder
}

func (f *fillRecorder) FillRectangle(x, y, w, h int16, c color.RGBA) error {
	fmt.Fprintf(&f.b, "%d %d %d %d %02x%02x%02x\n", x, y, w, h, c.R, c.G, c.B)
	return nil
}

// The segmented gauge's fills, call by call: x y w h and the colour, for three
// bar counts (the default 12 on 60 px; 5 on 60 px with no background; 12 on
// 20 px, where the bars are 1 px and the gap and segment widths are clamped)
// at three values (empty, 40, full), drawn at 2, 3. The order is part of the
// picture: a gap is filled after its bar, and on the 1 px bars it lands on the
// next bar's column.
const volumeGaugeFills = `== A 0
2 3 60 10 04080c
2 3 2 10 006600
4 3 3 10 04080c
7 3 2 10 0d6600
9 3 3 10 04080c
12 3 2 10 1b6600
14 3 3 10 04080c
17 3 2 10 296600
19 3 3 10 04080c
22 3 2 10 376600
24 3 3 10 04080c
27 3 2 10 456600
29 3 3 10 04080c
32 3 2 10 536600
34 3 3 10 04080c
37 3 2 10 616600
39 3 3 10 04080c
42 3 2 10 665300
44 3 3 10 04080c
47 3 2 10 663700
49 3 3 10 04080c
52 3 2 10 661b00
54 3 3 10 04080c
57 3 2 10 660000
59 3 3 10 04080c
== A 40
2 3 60 10 04080c
2 3 2 10 00ff00
4 3 3 10 04080c
7 3 2 10 22ff00
9 3 3 10 04080c
12 3 2 10 45ff00
14 3 3 10 04080c
17 3 2 10 68ff00
19 3 3 10 04080c
22 3 2 10 376600
24 3 3 10 04080c
27 3 2 10 456600
29 3 3 10 04080c
32 3 2 10 536600
34 3 3 10 04080c
37 3 2 10 616600
39 3 3 10 04080c
42 3 2 10 665300
44 3 3 10 04080c
47 3 2 10 663700
49 3 3 10 04080c
52 3 2 10 661b00
54 3 3 10 04080c
57 3 2 10 660000
59 3 3 10 04080c
== A 100
2 3 60 10 04080c
2 3 2 10 00ff00
4 3 3 10 04080c
7 3 2 10 22ff00
9 3 3 10 04080c
12 3 2 10 45ff00
14 3 3 10 04080c
17 3 2 10 68ff00
19 3 3 10 04080c
22 3 2 10 8bff00
24 3 3 10 04080c
27 3 2 10 adff00
29 3 3 10 04080c
32 3 2 10 d0ff00
34 3 3 10 04080c
37 3 2 10 f3ff00
39 3 3 10 04080c
42 3 2 10 ffd000
44 3 3 10 04080c
47 3 2 10 ff8b00
49 3 3 10 04080c
52 3 2 10 ff4500
54 3 3 10 04080c
57 3 2 10 ff0000
59 3 3 10 04080c
== B 0
2 3 9 10 006600
11 3 3 10 000000
14 3 9 10 266600
23 3 3 10 000000
26 3 9 10 4c6600
35 3 3 10 000000
38 3 9 10 664c00
47 3 3 10 000000
50 3 9 10 660000
59 3 3 10 000000
== B 40
2 3 9 10 00ff00
11 3 3 10 000000
14 3 9 10 5fff00
23 3 3 10 000000
26 3 9 10 4c6600
35 3 3 10 000000
38 3 9 10 664c00
47 3 3 10 000000
50 3 9 10 660000
59 3 3 10 000000
== B 100
2 3 9 10 00ff00
11 3 3 10 000000
14 3 9 10 5fff00
23 3 3 10 000000
26 3 9 10 bfff00
35 3 3 10 000000
38 3 9 10 ffbf00
47 3 3 10 000000
50 3 9 10 ff0000
59 3 3 10 000000
== C 0
2 3 20 10 04080c
2 3 1 10 006600
3 3 1 10 04080c
3 3 1 10 0d6600
4 3 1 10 04080c
4 3 1 10 1b6600
5 3 1 10 04080c
5 3 1 10 296600
6 3 1 10 04080c
6 3 1 10 376600
7 3 1 10 04080c
7 3 1 10 456600
8 3 1 10 04080c
8 3 1 10 536600
9 3 1 10 04080c
9 3 1 10 616600
10 3 1 10 04080c
10 3 1 10 665300
11 3 1 10 04080c
11 3 1 10 663700
12 3 1 10 04080c
12 3 1 10 661b00
13 3 1 10 04080c
13 3 1 10 660000
14 3 1 10 04080c
== C 40
2 3 20 10 04080c
2 3 1 10 00ff00
3 3 1 10 04080c
3 3 1 10 22ff00
4 3 1 10 04080c
4 3 1 10 45ff00
5 3 1 10 04080c
5 3 1 10 68ff00
6 3 1 10 04080c
6 3 1 10 8bff00
7 3 1 10 04080c
7 3 1 10 456600
8 3 1 10 04080c
8 3 1 10 536600
9 3 1 10 04080c
9 3 1 10 616600
10 3 1 10 04080c
10 3 1 10 665300
11 3 1 10 04080c
11 3 1 10 663700
12 3 1 10 04080c
12 3 1 10 661b00
13 3 1 10 04080c
13 3 1 10 660000
14 3 1 10 04080c
== C 100
2 3 20 10 04080c
2 3 1 10 00ff00
3 3 1 10 04080c
3 3 1 10 22ff00
4 3 1 10 04080c
4 3 1 10 45ff00
5 3 1 10 04080c
5 3 1 10 68ff00
6 3 1 10 04080c
6 3 1 10 8bff00
7 3 1 10 04080c
7 3 1 10 adff00
8 3 1 10 04080c
8 3 1 10 d0ff00
9 3 1 10 04080c
9 3 1 10 f3ff00
10 3 1 10 04080c
10 3 1 10 ffd000
11 3 1 10 04080c
11 3 1 10 ff8b00
12 3 1 10 04080c
12 3 1 10 ff4500
13 3 1 10 04080c
13 3 1 10 ff0000
14 3 1 10 04080c
`

func TestVolumeGaugeFillsCallByCall(t *testing.T) {
	var got strings.Builder
	for _, cfg := range []struct {
		name string
		w    uint16
		bars uint8
		bg   color.RGBA
	}{
		{"A", 60, 0, color.RGBA{4, 8, 12, 255}},
		{"B", 60, 5, color.RGBA{}},
		{"C", 20, 12, color.RGBA{4, 8, 12, 255}},
	} {
		for _, v := range []float32{0, 40, 100} {
			val := v
			g := NewVolumeGauge[float32](cfg.w, 10, &val, 0, 100, cfg.bars, color.RGBA{0, 255, 0, 255}, cfg.bg)
			f := &fillRecorder{}
			ctx := ui.NewContext(f, cfg.w, 10, 2, 3)
			g.Draw(&ctx)
			fmt.Fprintf(&got, "== %s %v\n%s", cfg.name, v, f.b.String())
		}
	}
	if got.String() == volumeGaugeFills {
		return
	}
	g, w := strings.Split(got.String(), "\n"), strings.Split(volumeGaugeFills, "\n")
	for i := 0; i < len(g) && i < len(w); i++ {
		if g[i] != w[i] {
			t.Fatalf("fill call %d is %q, want %q (x y w h colour, in call order)", i, g[i], w[i])
		}
	}
	t.Fatalf("%d lines of fills, want %d", len(g), len(w))
}
