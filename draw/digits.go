package draw

import (
	"image/color"

	"github.com/itohio/tinygui/fb"
)

// Glyph is one character of a BlockFont: string art, '#' lit, anything else
// dark, rows of any (also different) width; an empty row is blank.
type Glyph struct {
	// Rows is the art, top row first.
	Rows []string
	// Advance is the step to the next glyph in glyph pixels (multiplied by the
	// draw scale).
	Advance int16
	// DX, DY and DAdv are in output pixels, not multiplied by the scale: DX moves
	// every block of the glyph right, DY down, DAdv is added to the advance. They fit a
	// glyph whose art does not sit on the scale grid, such as a period drawn as
	// one block a little in from the left edge, or a sign bar a pixel off the rows.
	DX, DY, DAdv int16
}

// BlockFont is a font of string-art glyphs drawn at an integer scale: each lit
// pixel of a glyph becomes a scale by scale block. A rune with no glyph is
// skipped, without advance.
type BlockFont struct {
	Glyphs map[rune]Glyph
}

// Draw draws b (bytes, each taken as one rune, so a caller can format into a
// fixed buffer) with its top-left at x, y at scale in colour c, and returns the x
// after the last glyph.
func (f *BlockFont) Draw(m fb.Canvas, x, y, scale int16, c color.RGBA, b []byte) int16 {
	lo, hi := rows(m)
	for _, ch := range b {
		g, ok := f.Glyphs[rune(ch)]
		if !ok {
			continue
		}
		for j, r := range g.Rows {
			py := y + g.DY + int16(j)*scale
			if py+scale <= lo || py >= hi {
				continue
			}
			for i := 0; i < len(r); i++ {
				if r[i] == '#' {
					m.Fill(x+g.DX+int16(i)*scale, py, scale, scale, c)
				}
			}
		}
		x += g.Advance*scale + g.DAdv
	}
	return x
}

// Width is the x advance of b at scale, as Draw would add to x.
func (f *BlockFont) Width(scale int16, b []byte) int16 {
	var w int16
	for _, ch := range b {
		if g, ok := f.Glyphs[rune(ch)]; ok {
			w += g.Advance*scale + g.DAdv
		}
	}
	return w
}

// Digits5x7 is the default big-digit font: the digits 0 to 9 as 5 by 7 art with
// an advance of 6, and a period as one block with an advance of 8 at scale 3. At
// scale 3 a digit is 15 by 21 pixels and 18 wide in all. It is the lofi pedal's
// digit art, so a screen that draws its numbers with it keeps its pixels.
var Digits5x7 = &BlockFont{Glyphs: map[rune]Glyph{
	'0': {Rows: []string{".###.", "#...#", "#..##", "#.#.#", "##..#", "#...#", ".###."}, Advance: 6},
	'1': {Rows: []string{"..#..", ".##..", "..#..", "..#..", "..#..", "..#..", ".###."}, Advance: 6},
	'2': {Rows: []string{".###.", "#...#", "....#", "...#.", "..#..", ".#...", "#####"}, Advance: 6},
	'3': {Rows: []string{".###.", "#...#", "....#", "..##.", "....#", "#...#", ".###."}, Advance: 6},
	'4': {Rows: []string{"...#.", "..##.", ".#.#.", "#..#.", "#####", "...#.", "...#."}, Advance: 6},
	'5': {Rows: []string{"#####", "#....", "####.", "....#", "....#", "#...#", ".###."}, Advance: 6},
	'6': {Rows: []string{".###.", "#....", "#....", "####.", "#...#", "#...#", ".###."}, Advance: 6},
	'7': {Rows: []string{"#####", "....#", "...#.", "..#..", ".#...", ".#...", ".#..."}, Advance: 6},
	'8': {Rows: []string{".###.", "#...#", "#...#", ".###.", "#...#", "#...#", ".###."}, Advance: 6},
	'9': {Rows: []string{".###.", "#...#", "#...#", ".####", "....#", "....#", ".###."}, Advance: 6},
	// the period: one block on the 7th row, 2 pixels in from the left, 8 wide at scale 3
	'.': {Rows: []string{"", "", "", "", "", "", "#"}, Advance: 3, DX: 2, DAdv: -1},
}}
