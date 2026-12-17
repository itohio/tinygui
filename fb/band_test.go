package fb

import (
	"bytes"
	"image/color"
	"math/rand/v2"
	"strings"
	"testing"
)

type fakePages struct {
	pages [][]byte
	n     int
}

func (f *fakePages) WritePage(page int, data []byte) error {
	copy(f.pages[page], data)
	f.n++
	return nil
}

type op struct {
	kind       int
	x, y, w, h int16
	lit        bool
}

func randomOps(n int) []op {
	rng := rand.New(rand.NewPCG(7, 9))
	ops := make([]op, n)
	for i := range ops {
		ops[i] = op{rng.IntN(3), int16(rng.IntN(160) - 16), int16(rng.IntN(96) - 16),
			int16(rng.IntN(40) - 4), int16(rng.IntN(30) - 4), rng.IntN(2) == 0}
	}
	return ops
}

func apply(c Canvas, ops []op) {
	for _, o := range ops {
		col := Dark
		if o.lit {
			col = Lit
		}
		switch o.kind {
		case 0:
			c.(interface {
				SetPixel(x, y int16, c color.RGBA)
			}).SetPixel(o.x, o.y, col)
		case 1:
			c.Fill(o.x, o.y, o.w, o.h, col)
		default: // read back: invert one pixel
			if c.Pixel(o.x, o.y) == Lit {
				c.Fill(o.x, o.y, 1, 1, Dark)
			} else {
				c.Fill(o.x, o.y, 1, 1, Lit)
			}
		}
	}
}

func newPages() (*fakePages, *Mono) {
	f := &fakePages{pages: make([][]byte, 8)}
	for i := range f.pages {
		f.pages[i] = make([]byte, 128)
	}
	return f, NewMono(128, 64, Pages, WithBand(0, 8))
}

func TestPaintPagesEqualsFullMono(t *testing.T) {
	ops := randomOps(5000)
	full := NewMono(128, 64, Pages)
	apply(full, ops)

	f, scratch := newPages()
	calls := 0
	if err := PaintPages(f, scratch, 128, 64, func(c Canvas) { calls++; apply(c, ops) }); err != nil {
		t.Fatal(err)
	}
	if calls != 8 || f.n != 8 {
		t.Fatalf("draw called %d times, %d pages written, want 8 and 8", calls, f.n)
	}
	if got := bytes.Join(f.pages, nil); !bytes.Equal(got, full.Bytes()) {
		t.Fatal("pages differ from the full frame")
	}
}

func TestPaintPagesDoesNotAllocate(t *testing.T) {
	f, scratch := newPages()
	draw := func(c Canvas) { c.Fill(3, 3, 60, 40, Lit) }
	if n := testing.AllocsPerRun(20, func() { _ = PaintPages(f, scratch, 128, 64, draw) }); n != 0 {
		t.Fatalf("PaintPages allocates %v times", n)
	}
}

func TestBandClipsAndReports(t *testing.T) {
	m := NewMono(128, 64, Pages, WithBand(16, 8))
	if len(m.Bytes()) != 128 {
		t.Fatalf("band buffer %d bytes", len(m.Bytes()))
	}
	if x, y, w, h := m.Clip(); x != 0 || y != 16 || w != 128 || h != 8 {
		t.Fatalf("Clip %d %d %d %d", x, y, w, h)
	}
	m.Fill(0, 0, 128, 64, Lit) // only rows 16..23 land
	for y := range int16(64) {
		want := y >= 16 && y < 24
		if (m.Pixel(5, y) == Lit) != want {
			t.Fatalf("row %d lit=%v want %v", y, !want, want)
		}
	}
	m.SetPixel(1, 40, Lit) // outside: ignored, must not index out of range
	if x, y, w, h := NewMono(128, 64, Pages).Clip(); x != 0 || y != 0 || w != 128 || h != 64 {
		t.Fatal("unbanded Clip is not the whole panel")
	}
}

func TestBandPanics(t *testing.T) {
	cases := map[string]func(){
		"rows":     func() { NewMono(128, 64, Pages, WithBand(0, 12)) },
		"outside":  func() { NewMono(128, 64, Pages, WithBand(60, 8)) },
		"layout":   func() { NewMono(128, 64, Rows, WithBand(0, 8)) },
		"wrap len": func() { WrapMono(128, 64, Pages, make([]byte, 1024), WithBand(0, 8)) },
		"setband":  func() { NewMono(128, 64, Pages, WithBand(0, 8)).SetBand(60) },
		"unbanded": func() { NewMono(128, 64, Pages).SetBand(0) },
	}
	for name, f := range cases {
		func() {
			defer func() {
				r := recover()
				if r == nil {
					t.Errorf("%s: no panic", name)
				} else if s, _ := r.(string); !strings.Contains(s, "fb.") {
					t.Errorf("%s: message %v", name, r)
				}
			}()
			f()
		}()
	}
}

func TestPaintPagesRejectsBadScratch(t *testing.T) {
	f, _ := newPages()
	if err := PaintPages(f, NewMono(128, 64, Pages), 128, 64, func(Canvas) {}); err != ErrScratch {
		t.Fatalf("err %v", err)
	}
}

// A page must start dark: draw paints only the first page, so a PaintPages that
// forgot to clear would leave page 0's pixels in every later page.
func TestPaintPagesClearsEachPage(t *testing.T) {
	f, scratch := newPages()
	first := true
	err := PaintPages(f, scratch, 128, 64, func(c Canvas) {
		if first {
			c.Fill(0, 0, 128, 64, Lit)
			first = false
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	for p := 1; p < 8; p++ {
		for i, b := range f.pages[p] {
			if b != 0 {
				t.Fatalf("page %d byte %d = %#x, want dark", p, i, b)
			}
		}
	}
	if f.pages[0][0] != 0xFF {
		t.Fatal("page 0 not drawn")
	}
}
