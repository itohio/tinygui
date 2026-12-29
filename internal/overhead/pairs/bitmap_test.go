package pairs

import (
	"bytes"
	"testing"
)

// bmCases are the cells, the palette's first colour and the images the pair is
// drawn with: its own, every cell on one colour, every cell past the palette, and
// a palette of two colours (the rest past it) with other images.
var bmCases = []struct {
	cell    func(i int) uint8
	palette int // colours of the palette in use
	img     uint16
}{
	{func(i int) uint8 { return uint8((i*7 + i/bmCols) % 5) }, 4, 977},
	{func(int) uint8 { return 0 }, 4, 1},
	{func(int) uint8 { return 7 }, 4, 40000},
	{func(i int) uint8 { return uint8(i % 4) }, 2, 65000},
	{func(i int) uint8 { return uint8(i / bmCols) }, 4, 5},
}

// The hand-written grids and bitmaps draw what the widgets draw at every case, not
// only at the pair's own cells: with a palette cut short, every cell out of it, and
// other pixels in the images; and the direct pair is built with no widget.
func TestBitmapsDirectDrawsWhatTheWidgetsDrawInEveryCase(t *testing.T) {
	via, direct := NewBitmaps(), NewBitmapsDirect()
	if direct.grids[0] != nil || direct.b16 != nil || direct.b8 != nil {
		t.Fatal("NewBitmapsDirect built a widget: the direct size program would link it")
	}
	var seen [][]byte
	for i, c := range bmCases {
		for _, p := range []*Bitmaps{via, direct} {
			for k := range p.cells {
				p.cells[k] = c.cell(k)
			}
			p.palette = bmPalette[:c.palette]
			for k := range p.img16 {
				p.img16[k] = uint16(k)*3 + c.img
				p.img8[k] = uint8(uint16(k)*5 + c.img)
			}
		}
		for _, g := range via.grids {
			g.Palette = via.palette
		}
		via.Via()
		direct.Direct()
		if !bytes.Equal(via.Frame(), direct.Frame()) {
			t.Fatalf("case %d: the widgets and the hand-written drawing draw other bytes", i)
		}
		seen = append(seen, append([]byte(nil), via.Frame()...))
	}
	for i := range seen {
		for j := i + 1; j < len(seen); j++ {
			if bytes.Equal(seen[i], seen[j]) {
				t.Errorf("cases %d and %d draw the same frame: the cells or images do not reach the pixels", i, j)
			}
		}
	}
}
