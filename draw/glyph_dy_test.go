package draw

import (
	"testing"

	"github.com/itohio/tinygui/fb"
)

// A glyph's DY moves every block of it down by DY pixels (not scaled), as DX moves
// them right; with DY 0 the glyph is where it was.
func TestGlyphDYMovesTheGlyphDown(t *testing.T) {
	g := Glyph{Rows: []string{"#", "#"}, Advance: 2}
	for _, dy := range []int16{0, 1, 4} {
		f := &BlockFont{Glyphs: map[rune]Glyph{'x': {Rows: g.Rows, Advance: g.Advance, DY: dy}}}
		got, want := fb.NewMono(16, 32, fb.Pages), fb.NewMono(16, 32, fb.Pages)
		f.Draw(got, 3, 5, 3, fb.Lit, []byte("x"))
		want.Fill(3, 5+dy, 3, 6, fb.Lit)
		if string(got.Bytes()) != string(want.Bytes()) {
			t.Errorf("DY %d: the glyph is not %d pixels down", dy, dy)
		}
	}
}
