package fb

import (
	"fmt"
	"image/color"
	"math/rand/v2"
	"strings"
	"testing"
)

// refFrame is lofi-pedal internal/ui/frame.go at f4e7f58, copied (set :40-47,
// SetPixel :49-55, Fill :64-72, Pixel :61-62) so Mono in the Pages layout can
// be compared with it byte for byte: the pedal's screens must render
// pixel-identical after the move.
type refFrame struct{ buf [128 * 64 / 8]byte }

func (f *refFrame) set(x, y int, lit bool) {
	i, bit := (y/8)*128+x, byte(1)<<(y%8)
	if lit {
		f.buf[i] |= bit
	} else {
		f.buf[i] &^= bit
	}
}

func (f *refFrame) SetPixel(x, y int16, c color.RGBA) {
	if x < 0 || y < 0 || x >= 128 || y >= 64 {
		return
	}
	f.set(int(x), int(y), c.R >= 128)
}

func (f *refFrame) Fill(x, y, w, h int16, lit bool) {
	x0, y0, x1, y1 := int(max(x, 0)), int(max(y, 0)), int(min(x+w, 128)), int(min(y+h, 64))
	for j := y0; j < y1; j++ {
		for i := x0; i < x1; i++ {
			f.set(i, j, lit)
		}
	}
}

func TestMonoPagesMatchesThePedalFrame(t *testing.T) {
	m, r := NewMono(128, 64, Pages), &refFrame{}
	rng := rand.New(rand.NewPCG(1, 2))
	for range 5000 {
		x, y := int16(rng.IntN(160)-16), int16(rng.IntN(96)-16)
		switch rng.IntN(3) {
		case 0:
			c := color.RGBA{R: uint8(rng.IntN(256)), A: 255}
			m.SetPixel(x, y, c)
			r.SetPixel(x, y, c)
		case 1:
			w, h, lit := int16(rng.IntN(40)-4), int16(rng.IntN(30)-4), rng.IntN(2) == 0
			m.Fill(x, y, w, h, colourOf(lit))
			r.Fill(x, y, w, h, lit)
		default:
			// reading back must agree too
			if x >= 0 && y >= 0 && x < 128 && y < 64 {
				want := r.buf[(int(y)/8)*128+int(x)]>>(y%8)&1 != 0
				if m.IsLit(int(x), int(y)) != want {
					t.Fatalf("Pixel(%d,%d) = %v, pedal frame says %v", x, y, !want, want)
				}
			}
		}
	}
	for i := range r.buf {
		if m.Bytes()[i] != r.buf[i] {
			t.Fatalf("byte %d: %#02x, pedal frame %#02x", i, m.Bytes()[i], r.buf[i])
		}
	}
}

func TestMonoRowsIsEPaperPacked(t *testing.T) {
	m := NewMono(16, 2, Rows, WithLitZero())
	m.Clear(Dark) // all dark = all 1 bits (1 is white)
	m.SetPixel(0, 0, color.RGBA{R: 255})
	m.SetPixel(15, 1, color.RGBA{R: 255})
	var row [2]byte
	m.Row(0, row[:])
	if row != [2]byte{0x7F, 0xFF} {
		t.Fatalf("row 0 = %#v, want 0x7F 0xFF (pixel 0 inked)", row)
	}
	m.Row(1, row[:])
	if row != [2]byte{0xFF, 0xFE} {
		t.Fatalf("row 1 = %#v, want 0xFF 0xFE (pixel 15 inked)", row)
	}
}

func TestWrapMonoSharesTheDevicesBuffer(t *testing.T) {
	dev := make([]byte, 128*64/8)
	m := WrapMono(128, 64, Pages, dev)
	m.SetPixel(3, 9, color.RGBA{R: 255})
	if dev[1*128+3] != 0x02 {
		t.Fatalf("device byte = %#02x, want 0x02", dev[1*128+3])
	}
}

func TestDrawingAndRowsAllocateNothing(t *testing.T) {
	m := NewMono(128, 64, Pages)
	var row [16]byte
	band := NewRGB565Band(64, 64, 8, make([]uint16, 64*8), nil)
	sink := countSink{}
	n := testing.AllocsPerRun(100, func() {
		m.Fill(3, 3, 40, 20, Lit)
		m.SetPixel(5, 5, color.RGBA{R: 255})
		m.Clear(Dark)
		m.Row(0, row[:])
		band.FillScreen(color.RGBA{R: 255})
		band.PackRow(0, 0xFFFF, row[:8])
		_ = band.FlushTo(&sink)
	})
	if n != 0 {
		t.Fatalf("%v allocations per frame, want 0", n)
	}
}

type countSink struct{ n int }

func (c *countSink) PushRGB565(y0 int16, pix []uint16) error { c.n += len(pix); return nil }

func colourOf(lit bool) color.RGBA {
	if lit {
		return Lit
	}
	return Dark
}

// panicText runs fn and returns what it panicked with, "" when it did not.
func panicText(fn func()) (msg string) {
	defer func() {
		if r := recover(); r != nil {
			msg = fmt.Sprint(r)
		}
	}()
	fn()
	return ""
}

func TestWrapMonoRefusesBuffersOfTheWrongLength(t *testing.T) {
	for _, n := range []int{1023, 1025} { // short, and the device's tx with its control byte
		msg := panicText(func() { WrapMono(128, 64, Pages, make([]byte, n)) })
		if !strings.Contains(msg, fmt.Sprint(n)) || !strings.Contains(msg, "1024") {
			t.Fatalf("buffer of %d: panic %q must name both lengths (%d and 1024)", n, msg, n)
		}
	}
	if msg := panicText(func() { WrapMono(128, 64, Pages, make([]byte, 1024)) }); msg != "" {
		t.Fatalf("the right length panicked: %q", msg)
	}
}

func TestPagesNeedsAHeightOfWholePages(t *testing.T) {
	if msg := panicText(func() { NewMono(128, 60, Pages) }); !strings.Contains(msg, "multiple of 8") {
		t.Fatalf("NewMono(128,60,Pages): panic %q, want a multiple-of-8 message", msg)
	}
	if msg := panicText(func() { WrapMono(128, 60, Pages, make([]byte, 128*60/8)) }); !strings.Contains(msg, "multiple of 8") {
		t.Fatalf("WrapMono(128,60,Pages): panic %q, want a multiple-of-8 message", msg)
	}
	if msg := panicText(func() { NewMono(100, 60, Rows) }); msg != "" {
		t.Fatalf("Rows has no such limit, got panic %q", msg)
	}
}

func TestBothFramebuffersDrawTheSameShape(t *testing.T) {
	for name, c := range map[string]Canvas{
		"mono":   NewMono(16, 8, Pages),
		"rgb565": NewRGB565(16, 8, make([]uint16, 16*8), nil),
	} {
		c.Fill(2, 2, 4, 3, Lit)
		if c.Pixel(3, 3) != Lit || c.Pixel(0, 0) != Dark || c.Pixel(99, 99) != Dark {
			t.Fatalf("%s: Fill/Pixel disagree: %v %v %v", name, c.Pixel(3, 3), c.Pixel(0, 0), c.Pixel(99, 99))
		}
	}
}
