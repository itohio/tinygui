package widget

import (
	"image/color"
	"maps"
	"testing"

	ui "github.com/itohio/tinygui"
)

// A widget's fills go through ui.FillRect: the pixels on a display with only
// SetPixel are those on a display with a FillRectangle fast path.
type pixSink struct{ on map[[2]int16]color.RGBA }

func (p *pixSink) Size() (int16, int16) { return 64, 64 }
func (p *pixSink) Display() error       { return nil }
func (p *pixSink) SetPixel(x, y int16, c color.RGBA) {
	p.on[[2]int16{x, y}] = c
}

type rectSink struct{ pixSink }

func (r *rectSink) FillRectangle(x, y, w, h int16, c color.RGBA) error {
	for j := y; j < y+h; j++ {
		for i := x; i < x+w; i++ {
			r.SetPixel(i, j, c)
		}
	}
	return nil
}

func TestFillsAreTheSameWithAndWithoutTheRectanglePath(t *testing.T) {
	red, green, blue := color.RGBA{255, 0, 0, 255}, color.RGBA{0, 255, 0, 255}, color.RGBA{0, 0, 255, 255}
	val, vals := int16(40), []int16{20, 30, 10}
	draws := map[string]ui.Widget{
		"gauge h":      NewGauge[int16](30, 8, &val, 0, 100, red, blue),
		"gauge v":      NewVerticalGauge[int16](8, 30, &val, 0, 100, red, blue),
		"multigauge h": NewHorizontalMultiGauge[int16](30, 8, 0, 100, &vals, []color.RGBA{red, green, blue}, color.RGBA{9, 9, 9, 255}, red),
		"multigauge v": NewVerticalMultiGauge[int16](8, 30, 0, 100, &vals, []color.RGBA{red, green, blue}, color.RGBA{9, 9, 9, 255}, red),
	}
	for name, w := range draws {
		px := &pixSink{on: map[[2]int16]color.RGBA{}}
		rc := &rectSink{pixSink{on: map[[2]int16]color.RGBA{}}}
		cw, ch := w.Size()
		a, b := ui.NewContext(px, cw, ch, 3, 2), ui.NewContext(rc, cw, ch, 3, 2)
		w.Draw(&a)
		w.Draw(&b)
		if len(px.on) == 0 {
			t.Errorf("%s: nothing drawn", name)
		}
		if !maps.Equal(px.on, rc.on) {
			t.Errorf("%s: %d pixels without the rectangle path, %d with it", name, len(px.on), len(rc.on))
		}
	}
}

// A horizontal gauge fills its background, then the inner bar one pixel in.
func TestGaugeFillsBackgroundThenInnerBar(t *testing.T) {
	val := int16(50)
	g := NewGauge[int16](22, 8, &val, 0, 100, color.RGBA{R: 255, A: 255}, color.RGBA{B: 255, A: 255})
	log := &rectLog{}
	ctx := ui.NewContext(log, 22, 8, 4, 5)
	g.Draw(&ctx)
	want := [][4]int16{{4, 5, 22, 8}, {5, 6, 10, 6}}
	if len(log.rects) != 2 || log.rects[0] != want[0] || log.rects[1] != want[1] {
		t.Fatalf("rects %v, want %v", log.rects, want)
	}
}
