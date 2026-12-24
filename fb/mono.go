package fb

import (
	"fmt"
	"image/color"
)

// Mono is a 1-bit-a-pixel frame in one of two Layouts: the SSD1306 device
// buffer (Pages) or the e-paper packed rows (Rows).
//
// A pixel is lit when the colour handed to SetPixel has R >= 128. The bit a lit
// pixel sets is 1 by default; WithLitZero flips it for panels where 1 is white
// and ink is black.
type Mono struct {
	w, h   int16
	layout Layout
	litBit bool // true: a lit pixel is a 1 bit
	buf    []byte
	flush  func(*Mono) error

	// band: when rows > 0 the frame holds only the rows y0 up to (not including)
	// y0+rows of the panel (see WithBand); buf is then w*rows/8 bytes.
	y0, rows int16
}

// MonoOption configures a Mono at construction.
type MonoOption func(*Mono)

// WithLitZero makes a lit pixel a 0 bit and a dark one a 1 bit (e-paper: 1 is
// white, the ink is black).
func WithLitZero() MonoOption { return func(m *Mono) { m.litBit = false } }

// WithFlush sets what Display does, typically `func(m *Mono) error { return dev.Flush() }`.
func WithFlush(fn func(*Mono) error) MonoOption { return func(m *Mono) { m.flush = fn } }

// WithBand makes a banded frame (Pages layout only): the panel is still w by h
// and coordinates stay the panel's, but only rows y0 up to (not including)
// y0+rows are held, so the buffer is w*rows/8 bytes. y0 and rows must be
// multiples of 8 and the band must lie inside the panel. A one-page band (rows 8) is what an SSD1306 with no
// frame buffer is drawn through: see PaintPages. SetBand moves it.
func WithBand(y0, rows int16) MonoOption {
	return func(m *Mono) { m.y0, m.rows = y0, rows }
}

// BytesLen is the size in bytes of a w×h frame in layout.
func BytesLen(w, h int16, layout Layout) int {
	if layout == Pages {
		return int(w) * int(h) / 8
	}
	return (int(w) + 7) / 8 * int(h)
}

// NewMono makes a w×h frame and allocates its pixels once, all dark. It is the
// only constructor that allocates the pixels (WrapMono, NewRGB565 and
// NewRGB565Band allocate only a small header). It panics at setup as WrapMono
// does for a bad size or layout.
func NewMono(w, h int16, layout Layout, opts ...MonoOption) *Mono {
	if w <= 0 || h <= 0 {
		panic(fmt.Sprintf("fb.NewMono: size %dx%d must be positive", w, h))
	}
	if layout == Pages && h%8 != 0 {
		panic(fmt.Sprintf("fb.NewMono: the Pages layout needs a height that is a multiple of 8, got %d", h))
	}
	probe := Mono{w: w, h: h, layout: layout}
	for _, o := range opts {
		o(&probe)
	}
	n := BytesLen(w, h, layout)
	if probe.rows > 0 {
		n = int(w) * int(probe.rows) / 8
	}
	return WrapMono(w, h, layout, make([]byte, n), opts...)
}

// WrapMono makes a frame over buf, which the caller owns (RAM handed in by a
// device or a static array). len(buf) must be BytesLen(w, h, layout). It does not
// clear buf.
//
// It panics at setup, never later, when the arguments cannot make a frame:
//   - w or h is not positive;
//   - layout is Pages and h is not a multiple of 8 (a page is 8 rows);
//   - a band (WithBand) is used with the Rows layout, is not 8-aligned, or lies
//     outside the panel;
//   - len(buf) is not exactly BytesLen(w, h, layout), or w*rows/8 for a band. A longer buffer is refused
//     too: a device's transfer buffer with its control byte in front (tx, not
//     tx[1:]) would otherwise be accepted and the picture shifted one byte.
//     The message gives both lengths.
//
// Call it at setup, once: it allocates the Mono (NewMono does). The marker below tells the
// allocation report (tools that read tinygo -print-allocs) that.
//
//tinygui:setup
func WrapMono(w, h int16, layout Layout, buf []byte, opts ...MonoOption) *Mono {
	if w <= 0 || h <= 0 {
		panic(fmt.Sprintf("fb.WrapMono: size %dx%d must be positive", w, h))
	}
	if layout == Pages && h%8 != 0 {
		panic(fmt.Sprintf("fb.WrapMono: the Pages layout needs a height that is a multiple of 8, got %d", h))
	}
	m := &Mono{w: w, h: h, layout: layout, litBit: true, buf: buf}
	for _, o := range opts {
		o(m)
	}
	want := BytesLen(w, h, layout)
	if m.rows != 0 {
		if layout != Pages {
			panic("fb.WrapMono: a band needs the Pages layout")
		}
		if m.rows < 0 || m.rows%8 != 0 || m.y0 < 0 || m.y0%8 != 0 || m.y0+m.rows > h {
			panic(fmt.Sprintf("fb.WrapMono: band y0=%d rows=%d must be multiples of 8 inside a panel %d rows high", m.y0, m.rows, h))
		}
		want = int(w) * int(m.rows) / 8
	}
	if len(buf) != want {
		panic(fmt.Sprintf("fb.WrapMono: buffer is %d bytes, a %dx%d frame needs %d", len(buf), w, h, want))
	}
	return m
}

// Bytes is the frame's bytes in its layout. A device that takes the layout sends
// them as they are, so nothing packs a frame on the way to the screen.
func (m *Mono) Bytes() []byte { return m.buf }

// SetBand moves a banded frame to rows y0..y0+rows (its own height). The held
// bytes are left as they are; Clear them before drawing the new band. It panics
// on an unbanded frame or a y0 that is not a multiple of 8 inside the panel.
func (m *Mono) SetBand(y0 int16) {
	if m.rows == 0 {
		panic("fb.Mono.SetBand: the frame has no band (WithBand)")
	}
	if y0 < 0 || y0%8 != 0 || y0+m.rows > m.h {
		panic("fb.Mono.SetBand: y0 must be a multiple of 8 with the band inside the panel")
	}
	m.y0 = y0
}

// Clip implements ui.Clipper: the part of the panel the frame holds. For an
// unbanded frame that is all of it.
func (m *Mono) Clip() (x, y, w, h int16) {
	if m.rows == 0 {
		return 0, 0, m.w, m.h
	}
	return 0, m.y0, m.w, m.rows
}

// top and bottom are the first row held and the one after the last.
func (m *Mono) top() int16 { return m.y0 }
func (m *Mono) bottom() int16 {
	if m.rows == 0 {
		return m.h
	}
	return m.y0 + m.rows
}

// Size implements drivers.Displayer: the panel's width and height, also for a
// banded frame.
func (m *Mono) Size() (w, h int16) { return m.w, m.h }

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
		y -= int(m.y0)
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
	if x < 0 || y < m.top() || x >= m.w || y >= m.bottom() {
		return
	}
	m.set(int(x), int(y), c.R >= 128)
}

// IsLit reports whether the pixel at x, y is lit. x, y must be inside the frame
// (inside the band for a banded one); Pixel is the checked form.
func (m *Mono) IsLit(x, y int) bool {
	i, bit := m.index(x, y)
	return (m.buf[i]&bit != 0) == m.litBit
}

// Pixel implements Canvas: Lit or Dark. Outside the frame it is Dark.
func (m *Mono) Pixel(x, y int16) color.RGBA {
	if x < 0 || y < m.top() || x >= m.w || y >= m.bottom() || !m.IsLit(int(x), int(y)) {
		return Dark
	}
	return Lit
}

// Fill implements Canvas: a w by h rectangle at x, y, clipped to the frame,
// lit when c is (R >= 128).
func (m *Mono) Fill(x, y, w, h int16, c color.RGBA) {
	lit := c.R >= 128
	x0, y0, x1, y1 := int(max(x, 0)), int(max(y, m.top())), int(min(x+w, m.w)), int(min(y+h, m.bottom()))
	for j := y0; j < y1; j++ {
		for i := x0; i < x1; i++ {
			m.set(i, j, lit)
		}
	}
}

// Clear sets the whole frame to c (lit when R >= 128); on a banded frame, the
// band that is held.
func (m *Mono) Clear(c color.RGBA) {
	fill := byte(0)
	if (c.R >= 128) == m.litBit {
		fill = 0xFF
	}
	for i := range m.buf {
		m.buf[i] = fill
	}
}

// Row copies packed row y into dst (Rows layout only: on Pages it copies the
// wrong bytes): the RowSource of an e-paper update. len(dst) must be (W+7)/8; a
// shorter dst gets a truncated row, a longer one is left unwritten at the end.
func (m *Mono) Row(y int, dst []byte) {
	stride := (int(m.w) + 7) / 8
	copy(dst, m.buf[y*stride:(y+1)*stride])
}
