package pairs

import (
	"image/color"

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/fb"
	"github.com/itohio/tinygui/widget"
)

// ---------------------------------------------------------------- vgauge

// The frame of the vgauge pair: the gauges of tufty's battery and Gauge pages on
// a 160 by 48 RGB565 frame. Every gauge is horizontal, 12 or 10 px high, over
// float32 values, as the pages build them.
const (
	vgW, vgH   = 160, 48
	vgBoxH     = 12 // the volume and solid gauges' height
	vgMaxBars  = 12 // the most bars of a volume gauge
	vgMultiW   = 150
	vgMultiH   = 10
	vgMultiX   = 4
	vgMultiY   = 34
	vgSolidX   = 84
	vgSolidY   = 18
	vgSolidW   = 70
	vgRangeMax = 100 // every gauge runs over 0..100
)

// vgVolume is a volume gauge's box, its number of bars and its value.
type vgVolume struct {
	x, y  int16
	w     uint16
	bars  int16
	value float32
}

// vgVolumes are the two volume gauges: 12 bars over 150 px, as the Gauge page's
// level, and 10 bars as the battery page's, over a width of the pair's own (74 px,
// which leaves 4 px of the last slot unused).
var vgVolumes = [2]vgVolume{{4, 2, 150, 12, 62}, {4, 18, 74, 10, 37}}

// The colours of the pair: low bits set in every channel, so that a colour that
// loses them shows in the frame.
var (
	vgTrack  = color.RGBA{0x12, 0x35, 0x5b, 255}
	vgGood   = color.RGBA{0x2d, 0xc6, 0x47, 255}
	vgAccent = color.RGBA{0x50, 0x96, 0xf0, 255}
	vgBad    = color.RGBA{0xe0, 0x46, 0x3c, 255}
	vgFG     = color.RGBA{0xe8, 0xe8, 0xe0, 255}
)

// VGauge is two widget.VolumeGauge[float32], a widget.SolidGauge[float32] and a
// widget.MultiGauge[float32] (a mix, drawn as shares of its total) on an RGB565
// frame, against the same pixels drawn by hand: the volume bars' colours are a
// table (vgauge_table.go) and the geometry, the fill and the mix are integer
// and float32 arithmetic written out for these boxes, with no widget linked.
// The colour table is what the volume gauge's default ramp gives; a change in
// the ramp fails TestPairsDrawTheSameBytes until the table is regenerated (the
// header of vgauge_table.go says how).
type VGauge struct {
	m     *fb.RGB565
	pix   []uint16
	bytes []byte

	vol   [2]float32 // what the volume gauges point at
	solid float32    // what the solid gauge points at
	mix   []float32  // the multi gauge's values

	vols [2]*widget.VolumeGauge[float32]
	sg   *widget.SolidGauge[float32]
	mg   *widget.MultiGauge[float32]
	ctx  [4]ui.ContextImpl
}

// NewVGaugeDirect builds what Direct needs: the frame and the values, and no
// widget (a constructor that made the gauges would link their code into the
// direct size program too).
func NewVGaugeDirect() *VGauge {
	pix := make([]uint16, vgW*vgH)
	return &VGauge{
		pix: pix, bytes: make([]byte, 2*len(pix)), m: fb.NewRGB565(vgW, vgH, pix, nil),
		vol: [2]float32{vgVolumes[0].value, vgVolumes[1].value}, solid: 45,
		mix: []float32{30, 50, 20},
	}
}

// NewVGauge builds the VGauge pair: NewVGaugeDirect and then the four widgets
// over the same values, each with its context. Everything the two versions draw
// with is allocated here; Via and Direct then allocate nothing.
func NewVGauge() *VGauge {
	p := NewVGaugeDirect()
	for i, v := range vgVolumes {
		p.vols[i] = widget.NewVolumeGauge(v.w, vgBoxH, &p.vol[i], 0, vgRangeMax, uint8(v.bars), vgGood, vgTrack)
		p.ctx[i] = ui.NewContext(p.m, v.w, vgBoxH, v.x, v.y)
	}
	p.sg = widget.NewSolidGauge(vgSolidW, vgBoxH, &p.solid, 0, vgRangeMax, vgAccent, vgTrack)
	p.ctx[2] = ui.NewContext(p.m, vgSolidW, vgBoxH, vgSolidX, vgSolidY)
	p.mg = widget.NewMultiGauge(vgMultiW, vgMultiH, 0, vgRangeMax, &p.mix, []color.RGBA{vgBad, vgGood, vgAccent}, vgTrack, vgFG)
	p.mg.Shares = true
	p.ctx[3] = ui.NewContext(p.m, vgMultiW, vgMultiH, vgMultiX, vgMultiY)
	return p
}

// Via clears the frame and draws the four gauges.
func (p *VGauge) Via() {
	p.m.FillScreen(color.RGBA{})
	p.vols[0].Draw(&p.ctx[0])
	p.vols[1].Draw(&p.ctx[1])
	p.sg.Draw(&p.ctx[2])
	p.mg.Draw(&p.ctx[3])
}

// Direct clears the frame and draws the same four gauges by hand.
func (p *VGauge) Direct() {
	p.m.FillScreen(color.RGBA{})
	p.volumeDirect(0)
	p.volumeDirect(1)
	p.solidDirect()
	p.multiDirect()
}

// vgFilled is the part of w px a value fills on a 0..100 gauge, rounded down: the
// gauges' normalised value, clamped, in float32.
func vgFilled(v float32, w int16) int16 {
	norm := v / vgRangeMax
	norm = min(max(norm, 0), 1)
	return int16(float32(w) * norm)
}

// volumeDirect draws volume gauge i: the track, then each bar in its slot, in its
// colour (the dim one while the value does not reach it) and the gap after it.
// The slot is the width over the bars, the gap 3 px or less on a narrow slot, and
// a bar is lit once the filled width reaches its slot's end, rounded to a pixel.
func (p *VGauge) volumeDirect(i int) {
	g := vgVolumes[i]
	w, bars := int16(g.w), g.bars
	slot := max(w/bars, 1)
	gap := int16(3)
	if gap >= slot {
		gap = max(slot-1, 1)
	}
	seg := slot - gap
	if seg < 1 {
		seg = slot
	}
	filled := vgFilled(p.vol[i], w)
	ui.FillRect(p.m, g.x, g.y, w, vgBoxH, vgTrack)
	for k := range bars {
		sx := g.x + k*slot
		c := vgRamps[i][k][0] // lit
		if filled < (2*w*(k+1)+bars)/(2*bars) {
			c = vgRamps[i][k][1] // dim
		}
		if fw := min(seg, g.x+w-sx); fw > 0 {
			ui.FillRect(p.m, sx, g.y, fw, vgBoxH, color.RGBA{c[0], c[1], c[2], 255})
		}
		if gx := sx + seg; gx < g.x+w {
			ui.FillRect(p.m, gx, g.y, min(gap, g.x+w-gx), vgBoxH, vgTrack)
		}
	}
}

// solidDirect draws the solid gauge: the track, then the filled part from its left
// edge.
func (p *VGauge) solidDirect() {
	ui.FillRect(p.m, vgSolidX, vgSolidY, vgSolidW, vgBoxH, vgTrack)
	if fill := vgFilled(p.solid, vgSolidW); fill > 0 {
		ui.FillRect(p.m, vgSolidX, vgSolidY, fill, vgBoxH, vgAccent)
	}
}

// multiDirect draws the mix: the track, then each positive value as its share of
// the total, from the running sum so that rounding leaves no gap, inside the
// 1 px margin, each in its own colour.
func (p *VGauge) multiDirect() {
	ui.FillRect(p.m, vgMultiX, vgMultiY, vgMultiW, vgMultiH, vgTrack)
	var total float32
	for _, v := range p.mix {
		if v > 0 {
			total += v
		}
	}
	cols := [3]color.RGBA{vgBad, vgGood, vgAccent}
	const n = vgMultiW - 2
	var acc float32
	cum := int16(0)
	for i, v := range p.mix {
		if v > 0 {
			acc += v
		}
		end := int16(0)
		if total > 0 {
			end = min(int16(acc/total*float32(n)+0.5), n)
		}
		if end > cum {
			ui.FillRect(p.m, vgMultiX+1+cum, vgMultiY+1, end-cum, vgMultiH-2, cols[i])
			cum = end
		}
		if cum >= n {
			break
		}
	}
}

// Frame returns the bytes the last run left in the frame, which the pair's test
// compares between Via and Direct and Sum folds into one number.
func (p *VGauge) Frame() []byte {
	for i, v := range p.pix {
		p.bytes[2*i], p.bytes[2*i+1] = byte(v>>8), byte(v)
	}
	return p.bytes
}
