package fb

import (
	"fmt"
	"image/color"
)

// Mono is a 1-bit-a-pixel frame in one of two Layouts. It replaces the three
// mono stores of framebuffers.md: lofi-pedal ui.Frame (P1), the SSD1306 device
// buffer (E1) and the e-paper packed planes and picture generator (E3, E4).
//
// A pixel is lit when the colour handed to SetPixel has R >= 128 (the pedal's
// rule, internal/ui/frame.go:49-55). The bit a lit pixel sets is 1 by default;
// WithLitZero flips it for panels where 1 is white and ink is black.
type Mono struct {
	w, h   int16
	layout Layout
	litBit bool // true: a lit pixel is a 1 bit
	buf    []byte
	flush  func(*Mono) error
}

// MonoOption configures a Mono at construction.
type MonoOption func(*Mono)

// WithLitZero makes a lit pixel a 0 bit and a dark one a 1 bit (e-paper: 1 is
// white, the ink is black).
func WithLitZero() MonoOption { return func(m *Mono) { m.litBit = false } }

// WithFlush sets what Display does, typically `func(m *Mono) error { return dev.Flush() }`.
func WithFlush(fn func(*Mono) error) MonoOption { return func(m *Mono) { m.flush = fn } }

// BytesLen is the size in bytes of a w×h frame in layout.
func BytesLen(w, h int16, layout Layout) int {
	if layout == Pages {
		return int(w) * int(h) / 8
	}
	return (int(w) + 7) / 8 * int(h)
}

// NewMono makes a w×h frame and allocates its pixels once, all dark. This and
// WrapMono are the only places that allocate. It panics at setup as WrapMono does
// for a bad size or layout.
func NewMono(w, h int16, layout Layout, opts ...MonoOption) *Mono {
	if w <= 0 || h <= 0 {
		panic(fmt.Sprintf("fb.NewMono: size %dx%d must be positive", w, h))
	}
	if layout == Pages && h%8 != 0 {
		panic(fmt.Sprintf("fb.NewMono: the Pages layout needs a height that is a multiple of 8, got %d", h))
	}
	return WrapMono(w, h, layout, make([]byte, BytesLen(w, h, layout)), opts...)
}

// WrapMono makes a frame over buf, which the caller owns (RAM handed in by a
// device or a static array). len(buf) must be BytesLen(w, h, layout). It does not
// clear buf.
//
// It panics at setup, never later, when the arguments cannot make a frame:
//   - w or h is not positive;
//   - layout is Pages and h is not a multiple of 8 (a page is 8 rows);
//   - len(buf) is not exactly BytesLen(w, h, layout). A longer buffer is refused
//     too: a device's transfer buffer with its control byte in front (tx, not
//     tx[1:]) would otherwise be accepted and the picture shifted one byte.
//     The message gives both lengths.
func WrapMono(w, h int16, layout Layout, buf []byte, opts ...MonoOption) *Mono {
	if w <= 0 || h <= 0 {
		panic(fmt.Sprintf("fb.WrapMono: size %dx%d must be positive", w, h))
	}
	if layout == Pages && h%8 != 0 {
		panic(fmt.Sprintf("fb.WrapMono: the Pages layout needs a height that is a multiple of 8, got %d", h))
	}
	if want := BytesLen(w, h, layout); len(buf) != want {
		panic(fmt.Sprintf("fb.WrapMono: buffer is %d bytes, a %dx%d frame needs %d", len(buf), w, h, want))
	}
	m := &Mono{w: w, h: h, layout: layout, litBit: true, buf: buf}
	for _, o := range opts {
		o(m)
	}
	return m
}

// Bytes is the frame's bytes in its layout. A device that takes the layout sends
// them as they are, so nothing packs a frame on the way to the screen.
func (m *Mono) Bytes() []byte { return m.buf }

// Size implements drivers.Displayer.
func (m *Mono) Size() (x, y int16) { return m.w, m.h }

// Display implements drivers.Displayer: it calls the flush set by WithFlush.
func (m *Mono) Display() error {
	if m.flush == nil {
		return nil
	}
	return m.flush(m)
}

// index returns the byte and the bit mask of pixel x, y (inside the frame).
func (m *Mono) index(x, y int) (int, byte) {
	if m.layout == Pages {
		return (y/8)*int(m.w) + x, 1 << (y % 8)
	}
	return y*((int(m.w)+7)/8) + x/8, 0x80 >> (x % 8)
}

func (m *Mono) set(x, y int, lit bool) {
	i, bit := m.index(x, y)
	if lit == m.litBit {
		m.buf[i] |= bit
	} else {
		m.buf[i] &^= bit
	}
}

// SetPixel implements drivers.Displayer. Pixels outside the frame are ignored.
func (m *Mono) SetPixel(x, y int16, c color.RGBA) {
	if x < 0 || y < 0 || x >= m.w || y >= m.h {
		return
	}
	m.set(int(x), int(y), c.R >= 128)
}

// IsLit reports whether the pixel at x, y is lit.
func (m *Mono) IsLit(x, y int) bool {
	i, bit := m.index(x, y)
	return (m.buf[i]&bit != 0) == m.litBit
}

// Pixel implements Canvas: Lit or Dark. Outside the frame it is Dark.
func (m *Mono) Pixel(x, y int16) color.RGBA {
	if x < 0 || y < 0 || x >= m.w || y >= m.h || !m.IsLit(int(x), int(y)) {
		return Dark
	}
	return Lit
}

// Fill implements Canvas: a w by h rectangle at x, y, clipped to the frame,
// lit when c is (R >= 128).
func (m *Mono) Fill(x, y, w, h int16, c color.RGBA) {
	lit := c.R >= 128
	x0, y0, x1, y1 := int(max(x, 0)), int(max(y, 0)), int(min(x+w, m.w)), int(min(y+h, m.h))
	for j := y0; j < y1; j++ {
		for i := x0; i < x1; i++ {
			m.set(i, j, lit)
		}
	}
}

// Clear sets the whole frame to c (lit when R >= 128).
func (m *Mono) Clear(c color.RGBA) {
	fill := byte(0)
	if (c.R >= 128) == m.litBit {
		fill = 0xFF
	}
	for i := range m.buf {
		m.buf[i] = fill
	}
}

// Row copies packed row y into dst (Rows layout only): the RowSource of an
// e-paper update. len(dst) is (W+7)/8.
func (m *Mono) Row(y int, dst []byte) {
	stride := (int(m.w) + 7) / 8
	copy(dst, m.buf[y*stride:(y+1)*stride])
}
