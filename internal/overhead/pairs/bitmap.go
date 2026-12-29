package pairs

import (
	"image/color"

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/fb"
	"github.com/itohio/tinygui/widget"
)

// ---------------------------------------------------------------- bitmap

// The frame of the bitmap pair: two CellGrids (the round LED dots of tufty's
// water page and its square tiles), a Bitmap16 and a Bitmap8, on a 96 by 64
// RGB565 frame.
const (
	bmW, bmH       = 96, 64
	bmCols, bmRows = 10, 6 // both grids' cells
	bmImgW, bmImgH = 16, 12
)

// The colours of the pair: low bits set in every channel, so that a colour that
// loses them shows in the frame.
var (
	bmOff     = color.RGBA{0x07, 0x0b, 0x0f, 255}
	bmPalette = [4]color.RGBA{{0x1f, 0x2b, 0x3d, 255}, {0x47, 0xb3, 0x59, 255}, {0xe3, 0xa5, 0x2f, 255}, {0xd9, 0x4b, 0x67, 255}}
)

// bmGrid is a CellGrid's place and shape: pitch, gap and corners.
type bmGrid struct {
	x, y       int16
	pitch, gap uint8
	round      bool
}

// bmGrids are the two grids: 5 px pitch with a 1 px gap and cut corners (the
// water page's LED dots) and 2 px square tiles with no gap, over the same cells.
var bmGrids = [2]bmGrid{{2, 2, 5, 1, true}, {56, 2, 2, 0, false}}

// bmImages are the two bitmaps' places.
var bmImages = [2][2]int16{{2, 36}, {24, 36}}

// Bitmaps is a widget.CellGrid (twice), a widget.Bitmap16 and a widget.Bitmap8
// on an RGB565 frame against the same pixels drawn by hand through the frame's
// own calls (a rectangle per dot, one bitmap call per image): both versions draw
// into the same fb.RGB565, so what differs is the three widgets' code (the strip
// path of CellGrid, its palette and clip handling, the bitmap widgets' checks).
type Bitmaps struct {
	m     *fb.RGB565
	pix   []uint16
	bytes []byte

	cells   []uint8      // a palette index per cell; the last values are out of the palette
	palette []color.RGBA // the grids' palette
	img16   []uint16
	img8    []uint8

	grids [2]*widget.CellGrid
	b16   *widget.Bitmap16
	b8    *widget.Bitmap8
	ctx   [4]ui.ContextImpl
}

// NewBitmapsDirect builds what Direct needs: the frame, the cells, the palette
// and the two images, and no widget (a constructor that made the widgets would
// link their code into the direct size program too).
func NewBitmapsDirect() *Bitmaps {
	pix := make([]uint16, bmW*bmH)
	p := &Bitmaps{
		pix: pix, bytes: make([]byte, 2*len(pix)), m: fb.NewRGB565(bmW, bmH, pix, nil),
		cells: make([]uint8, bmCols*bmRows), palette: bmPalette[:],
		img16: make([]uint16, bmImgW*bmImgH), img8: make([]uint8, bmImgW*bmImgH),
	}
	for i := range p.cells {
		p.cells[i] = uint8((i*7 + i/bmCols) % 5) // 0..3 are palette colours, 4 is out of the palette
	}
	for i := range p.img16 {
		p.img16[i] = uint16(i)*2111 + 977
		p.img8[i] = uint8(i)*13 + 5
	}
	return p
}

// NewBitmaps builds the Bitmaps pair: NewBitmapsDirect and then the four widgets
// over the same cells, palette and images, each with its context. Everything the
// two versions draw with is allocated here; Via and Direct then allocate nothing.
func NewBitmaps() *Bitmaps {
	p := NewBitmapsDirect()
	for i, g := range bmGrids {
		shape := widget.CellSquare
		if g.round {
			shape = widget.CellRound
		}
		p.grids[i] = widget.NewCellGrid(bmCols, bmRows, g.pitch, g.gap, shape, p.cells, p.palette, bmOff)
		p.ctx[i] = ui.NewContext(p.m, bmCols*uint16(g.pitch), bmRows*uint16(g.pitch), g.x, g.y)
	}
	p.b16 = widget.NewBitmap16(bmImgW, bmImgH, p.img16)
	p.b8 = widget.NewBitmap8(bmImgW, bmImgH, p.img8)
	p.ctx[2] = ui.NewContext(p.m, bmImgW, bmImgH, bmImages[0][0], bmImages[0][1])
	p.ctx[3] = ui.NewContext(p.m, bmImgW, bmImgH, bmImages[1][0], bmImages[1][1])
	return p
}

// Via clears the frame and draws the two grids and the two bitmaps.
func (p *Bitmaps) Via() {
	p.m.FillScreen(color.RGBA{})
	p.grids[0].Draw(&p.ctx[0])
	p.grids[1].Draw(&p.ctx[1])
	p.b16.Draw(&p.ctx[2])
	p.b8.Draw(&p.ctx[3])
}

// Direct clears the frame and draws the same two grids and bitmaps by hand.
func (p *Bitmaps) Direct() {
	p.m.FillScreen(color.RGBA{})
	p.gridDirect(bmGrids[0])
	p.gridDirect(bmGrids[1])
	_ = p.m.DrawRGBBitmap(bmImages[0][0], bmImages[0][1], p.img16, bmImgW, bmImgH)
	_ = p.m.DrawRGBBitmap8(bmImages[1][0], bmImages[1][1], p.img8, bmImgW, bmImgH)
}

// gridDirect draws a grid of the cells: the Off colour under it when it has gaps or
// cut corners, then a dot of pitch less gap pixels per cell in its palette colour
// (Off for an index past the palette).
func (p *Bitmaps) gridDirect(g bmGrid) {
	pitch := int16(g.pitch)
	dot := pitch - int16(g.gap)
	if g.gap > 0 || g.round {
		ui.FillRect(p.m, g.x, g.y, bmCols*pitch, bmRows*pitch, bmOff)
	}
	for i, idx := range p.cells {
		c := bmOff
		if int(idx) < len(p.palette) {
			c = p.palette[idx]
		}
		x, y := g.x+int16(i%bmCols)*pitch, g.y+int16(i/bmCols)*pitch
		p.dotDirect(x, y, dot, g.round && dot >= 3, c)
	}
}

// dotDirect fills a dot of dot by dot pixels at x, y: a square, or the same with
// its four corner pixels left out (a column of the middle rows on each side and
// the middle columns over the whole height).
func (p *Bitmaps) dotDirect(x, y, dot int16, round bool, c color.RGBA) {
	if !round {
		ui.FillRect(p.m, x, y, dot, dot, c)
		return
	}
	ui.FillRect(p.m, x+1, y, dot-2, dot, c)
	ui.FillRect(p.m, x, y+1, 1, dot-2, c)
	ui.FillRect(p.m, x+dot-1, y+1, 1, dot-2, c)
}

// Frame returns the bytes the last run left in the frame, which the pair's test
// compares between Via and Direct and Sum folds into one number.
func (p *Bitmaps) Frame() []byte {
	for i, v := range p.pix {
		p.bytes[2*i], p.bytes[2*i+1] = byte(v>>8), byte(v)
	}
	return p.bytes
}
