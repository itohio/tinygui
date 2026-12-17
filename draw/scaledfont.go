package draw

import (
	"image/color"

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/fb"
	"tinygo.org/x/drivers"
	"tinygo.org/x/tinyfont"
)

// ScaledFont is a tinyfont.Fonter that draws another font at an integer scale K:
// every glyph pixel becomes a K by K block, and the metrics (advance, offsets,
// line height) grow by K, so widgets and ui.DrawText use it like any font. No
// second font table lands in RAM and nothing allocates once it is made.
//
// It hands out one glyph that it reuses: a glyph from GetGlyph is valid until
// the next GetGlyph, which is how ui.DrawText, ui.TextWidth and tinyfont use it.
// Do not share one ScaledFont between goroutines. A glyph metric times K must fit
// the glyph's 8-bit fields (K of 2 or 3 on a pixel font is far inside).
type ScaledFont struct {
	base tinyfont.Fonter
	k    int16
	g    scaledGlyph
}

type scaledGlyph struct {
	inner tinyfont.Glypher
	k     int16
	sc    Scaled     // the display behind the glyph on an fb.Canvas
	pl    blockPlain // and behind it on any other displayer
}

// NewScaledFont scales base by k, at least 1.
func NewScaledFont(base tinyfont.Fonter, k int16) *ScaledFont {
	if k < 1 {
		panic("draw.NewScaledFont: the scale must be at least 1")
	}
	f := &ScaledFont{base: base, k: k}
	f.g.k = k
	return f
}

// GetGlyph implements tinyfont.Fonter.
func (f *ScaledFont) GetGlyph(r rune) tinyfont.Glypher {
	f.g.inner = f.base.GetGlyph(r)
	return &f.g
}

// GetYAdvance implements tinyfont.Fonter.
func (f *ScaledFont) GetYAdvance() uint8 { return f.base.GetYAdvance() * uint8(f.k) }

// Info implements tinyfont.Glypher: the glyph's metrics times K.
func (g *scaledGlyph) Info() tinyfont.GlyphInfo {
	i := g.inner.Info()
	s := uint8(g.k)
	i.Width *= s
	i.Height *= s
	i.XAdvance *= s
	i.XOffset *= int8(s)
	i.YOffset *= int8(s)
	return i
}

// Draw implements tinyfont.Glypher: through Scaled on a canvas, block by block
// on any other displayer.
func (g *scaledGlyph) Draw(d drivers.Displayer, x, y int16, c color.RGBA) {
	if cv, ok := d.(fb.Canvas); ok {
		g.sc = Scaled{D: cv, OX: x, OY: y, K: g.k}
		g.inner.Draw(&g.sc, 0, 0, c)
		return
	}
	g.pl = blockPlain{d: d, ox: x, oy: y, k: g.k}
	g.inner.Draw(&g.pl, 0, 0, c)
}

// blockPlain is Scaled for a displayer that is not an fb.Canvas.
type blockPlain struct {
	d      drivers.Displayer
	ox, oy int16
	k      int16
}

func (b *blockPlain) Size() (int16, int16) { return b.d.Size() }
func (b *blockPlain) Display() error       { return nil }
func (b *blockPlain) SetPixel(x, y int16, c color.RGBA) {
	ui.FillRect(b.d, b.ox+x*b.k, b.oy+y*b.k, b.k, b.k, c)
}
