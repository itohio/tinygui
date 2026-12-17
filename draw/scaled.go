package draw

import (
	"image/color"

	"github.com/itohio/tinygui/fb"
)

// Scaled is a drivers.Displayer that draws every pixel written to it as a K by K
// block on D at (OX+x*K, OY+y*K): a scaled tinyfont glyph is
// glyph.Draw(&scaled, 0, 0, c), with the glyph's own origin at (OX, OY) on D. It
// is the display behind a font drawn at an integer scale, without a second font
// table in RAM, and without allocating when the Scaled lives in the caller.
type Scaled struct {
	D      fb.Canvas
	OX, OY int16
	K      int16
}

// Size implements drivers.Displayer: D's size, in D's pixels.
func (s *Scaled) Size() (int16, int16) { return s.D.Size() }

// Display implements drivers.Displayer and does nothing: the code that holds D shows the frame.
func (s *Scaled) Display() error { return nil }

// SetPixel implements drivers.Displayer: it fills the block of pixel x, y.
func (s *Scaled) SetPixel(x, y int16, c color.RGBA) {
	s.D.Fill(s.OX+x*s.K, s.OY+y*s.K, s.K, s.K, c)
}
