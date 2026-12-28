package widget

import (
	ui "github.com/itohio/tinygui"
)

// Format says how ValueLabel writes an integer: as a number scaled by a power
// of ten (fixed point), with a prefix, a unit and a sign rule. The zero Format
// writes the integer as it is. It uses no fmt and no strconv, and allocates
// nothing.
type Format struct {
	// Decimals is how many of the value's low digits are after the point: the
	// value 1234 with Decimals 1 is 123.4. At most 9 (a larger number is 9).
	Decimals uint8
	// Plus writes a + before zero and positive values.
	Plus bool
	// Width is the least width, in characters (not pixels), of the number with
	// its sign and decimal point, padded with spaces on the left so a changing
	// value does not move its unit. The prefix and the suffix are outside it.
	Width uint8
	// Prefix and Suffix surround the number ("T=", " C").
	Prefix, Suffix string
}

const maxDecimals = 9

// Put writes v into buf and returns the number of bytes written. It never
// writes past buf: when the text does not fit, the whole of buf is '#'
// (the overflow mark: a cut number would read as a different number) and
// the result is len(buf). An empty buf writes nothing.
func (f *Format) Put(buf []byte, v int32) int {
	if len(buf) == 0 {
		return 0
	}
	dec := min(int(f.Decimals), maxDecimals)
	var digits [10]byte // from the end: the least digit last
	nd := putDigits(&digits, v, dec)
	sign := f.signOf(v)
	num, pad := f.layout(nd, dec, sign)
	if len(f.Prefix)+pad+num+len(f.Suffix) > len(buf) {
		return overflow(buf)
	}
	return f.write(buf, sign, pad, digits[len(digits)-nd:], dec)
}

// putDigits writes the decimal digits of |v| at the end of digits (the least
// digit last), at least dec+1 of them: a digit before the point. It returns how
// many.
func putDigits(digits *[10]byte, v int32, dec int) (nd int) {
	u := uint32(v)
	if v < 0 {
		u = -u // exact for the smallest int32 too
	}
	for u > 0 || nd < dec+1 {
		digits[len(digits)-1-nd] = byte('0' + u%10)
		u /= 10
		nd++
	}
	return nd
}

// signOf is the sign written before v: '-', '+' when Plus asks for it, or 0.
func (f *Format) signOf(v int32) byte {
	switch {
	case v < 0:
		return '-'
	case f.Plus:
		return '+'
	}
	return 0
}

// layout is the width of the number with its sign and point, and the spaces
// that pad it on the left to Width.
func (f *Format) layout(nd, dec int, sign byte) (num, pad int) {
	num = nd
	if sign != 0 {
		num++
	}
	if dec > 0 {
		num++ // the point
	}
	return num, max(int(f.Width)-num, 0)
}

// overflow fills all of buf with the mark and returns its length.
func overflow(buf []byte) int {
	for i := range buf {
		buf[i] = '#'
	}
	return len(buf)
}

// write copies the text into buf, which is long enough: the prefix, the
// padding, the sign, the digits with the point dec from the end, the suffix.
func (f *Format) write(buf []byte, sign byte, pad int, ds []byte, dec int) int {
	n := copy(buf, f.Prefix)
	for range pad {
		buf[n] = ' '
		n++
	}
	if sign != 0 {
		buf[n] = sign
		n++
	}
	whole := len(ds) - dec
	n += copy(buf[n:], ds[:whole])
	if dec > 0 {
		buf[n] = '.'
		n++
		n += copy(buf[n:], ds[whole:])
	}
	return n + copy(buf[n:], f.Suffix)
}

// size is the longest text Format can write for any int32: the prefix, the
// padding to Width, a sign, 10 digits (more when Decimals is larger, up to a
// point and a leading zero), the point and the suffix.
func (f *Format) size() int {
	dec := min(int(f.Decimals), maxDecimals)
	num := max(10, dec+1) + 1 // digits and a sign
	if dec > 0 {
		num++
	}
	return len(f.Prefix) + max(num, int(f.Width)) + len(f.Suffix)
}

// ValueLabel is a line of text that shows an integer from a callback,
// formatted by a Format into a buffer made at construction: drawing allocates
// nothing, and there is no fmt, no strconv and no string per frame. Selected,
// it is drawn in the theme's selected colours.
//
//	temp := widget.NewValueLabel(th, 64, 12, widget.Format{Decimals: 1, Suffix: " C"},
//		func() int32 { return sensor.Tenths() })
type ValueLabel struct {
	ui.WidgetBase
	th  *ui.Theme
	f   Format
	get func() int32
	buf []byte
	// fit measures the text just formatted into buf; set by NewFitValueLabel
	// only, so a fixed label never links or pays for it.
	fit func(text []byte) (w, h uint16)
}

// NewValueLabel makes a label w by h that shows get() as f says, in th's font
// and colours (nil th is ui.DefaultTheme). Its buffer is sized for any int32
// with f, so it never shows the overflow mark; SetBuffer hands in a smaller
// one that is the caller's own.
func NewValueLabel(th *ui.Theme, w, h uint16, f Format, get func() int32) *ValueLabel {
	if get == nil {
		get = func() int32 { return 0 }
	}
	return &ValueLabel{
		WidgetBase: ui.NewWidgetBase(w, h),
		th:         ui.ThemeOr(th),
		f:          f,
		get:        get,
		buf:        make([]byte, f.size()),
	}
}

// NewFitValueLabel makes a label as big as the text it shows now: Size is the
// text's advance wide and one line of the theme high, and follows get(), so a
// container with a layout strategy (layout.HList) puts the next widget right
// after it. get is called whenever the size is asked for, at setup too, when a
// zero-sized container measures its children: it must be safe to call then.
func NewFitValueLabel(th *ui.Theme, f Format, get func() int32) *ValueLabel {
	l := NewValueLabel(th, 0, 0, f, get)
	l.fit = func(text []byte) (uint16, uint16) {
		return uint16(ui.TextWidthBytes(l.th.Font, text)), uint16(l.th.LineH)
	}
	return l
}

// Hint is the size the text needs now: its advance wide, one line high.
func (l *ValueLabel) Hint() (uint16, uint16) {
	n := l.f.Put(l.buf, l.get())
	return uint16(ui.TextWidthBytes(l.th.Font, l.buf[:n])), uint16(l.th.LineH)
}

// Size is the fixed size, or for a label made by NewFitValueLabel its Hint.
func (l *ValueLabel) Size() (uint16, uint16) {
	if l.fit != nil {
		return l.Hint()
	}
	return l.Width, l.Height
}

// SetBuffer makes the label format into b (a buffer the caller owns, a static
// array's slice, for no heap use at all). A value whose text is longer than b
// shows as '#' in the whole of b.
func (l *ValueLabel) SetBuffer(b []byte) { l.buf = b }

// Draw writes get() into the buffer and draws it.
func (l *ValueLabel) Draw(ctx ui.Context) {
	d := ctx.D()
	if d == nil {
		return
	}
	x, y := ctx.DisplayPos()
	k := l.th.Colors(ui.StateNormal)
	n := l.f.Put(l.buf, l.get())
	if l.Selected() {
		k = l.th.Colors(ui.StateSelected)
		w, h := l.Width, l.Height
		if l.fit != nil {
			w, h = l.fit(l.buf[:n])
		}
		ui.FillRect(d, x, y, int16(w), int16(h), k.BG)
	}
	ui.DrawTextBytes(d, l.th.Font, x, baseline(l.th, y), l.buf[:n], k.FG)
}
