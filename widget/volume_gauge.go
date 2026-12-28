package widget

import (
	"image/color"
	"math"

	ui "github.com/itohio/tinygui"
	"tinygo.org/x/drivers"
)

const defaultVolumeBars = 12
const defaultDimFactor = 0.4

// VolumeGauge renders a segmented horizontal gauge similar to the SurroundAmp volume widget.
type VolumeGauge[T Number] struct {
	HorizontalGauge[T]
	bars      uint8
	dimFactor float32
	// BarColor is the colour of the bar at ratio 0 to 1 along the gauge; nil is
	// the green, yellow, red ramp. It is called once per bar per draw.
	BarColor func(ratio float32) color.RGBA
}

// NewVolumeGauge constructs a segmented volume gauge. When bars is zero a default of 12 is used.
func NewVolumeGauge[T Number](width, height uint16, value *T, min, max T, bars uint8, fg, bg color.RGBA) *VolumeGauge[T] {
	if bars == 0 {
		bars = defaultVolumeBars
	}
	g := &VolumeGauge[T]{
		HorizontalGauge: *NewHorizontalGauge(width, height, value, min, max, fg, bg),
		bars:            bars,
		dimFactor:       defaultDimFactor,
	}
	return g
}

// SolidGauge renders a solid horizontal gauge without inner padding.
type SolidGauge[T Number] struct {
	HorizontalGauge[T]
}

// NewSolidGauge constructs a solid gauge that fills the background then paints the active region.
func NewSolidGauge[T Number](width, height uint16, value *T, min, max T, fg, bg color.RGBA) *SolidGauge[T] {
	return &SolidGauge[T]{HorizontalGauge: *NewHorizontalGauge(width, height, value, min, max, fg, bg)}
}

// Draw renders the segmented volume gauge with coloured bars transitioning from green to red.
func (g *VolumeGauge[T]) Draw(ctx ui.Context) {
	d := ctx.D()
	if d == nil || g.Value == nil {
		return
	}

	x, y := ctx.DisplayPos()
	width, height := int16(g.Width), int16(g.Height)
	bars, barWidth, gapWidth := g.geometry(width)
	filled := g.filledWidth(width)

	if !isZeroColor(g.Background) {
		ui.FillRect(d, x, y, width, height, g.Background)
	}

	for i := 0; i < bars; i++ {
		g.drawBar(d, x, y, width, height, i, bars, barWidth, gapWidth, filled)
	}
}

// geometry is the number of bars (the default when none was given), the width
// of the slot of each bar and the width of the gap at its end, for a gauge
// width wide: the gap is 3 px and narrower when the slot is.
func (g *VolumeGauge[T]) geometry(width int16) (bars int, barWidth, gapWidth int16) {
	bars = int(g.bars)
	if bars <= 0 {
		bars = defaultVolumeBars
	}

	barWidth = width / int16(bars)
	if barWidth <= 0 {
		barWidth = 1
	}

	gapWidth = int16(3)
	if gapWidth >= barWidth {
		gapWidth = max16(1, barWidth-1)
	}
	return bars, barWidth, gapWidth
}

// filledWidth is how many of the gauge's width px the value fills.
func (g *VolumeGauge[T]) filledWidth(width int16) int16 {
	norm := normalisedValue(g.Value, g.Min, g.Max)
	return int16(float32(width) * norm)
}

// drawBar fills bar i of bars at x, y (the gauge is width by height): the
// segment in its colour, dimmed when the value does not reach it, then the gap
// after it in the background. The bar is slot barWidth wide with a gapWidth
// gap, as geometry gives them, and filled px of the width are filled.
func (g *VolumeGauge[T]) drawBar(d drivers.Displayer, x, y, width, height int16, i, bars int, barWidth, gapWidth, filled int16) {
	startX := x + int16(i)*barWidth
	segWidth := barWidth - gapWidth
	if segWidth < 1 {
		segWidth = barWidth
	}

	ratio := float32(i)
	den := float32(max(1, bars-1))
	color := g.barColorAt(ratio / den)

	threshold := int16(math.Round(float64(width) * float64(i+1) / float64(bars)))
	if filled < threshold {
		color = dimColor(color, g.dimFactor)
	}

	fillWidth := segWidth
	if startX+fillWidth > x+width {
		fillWidth = x + width - startX
	}
	if fillWidth > 0 {
		ui.FillRect(d, startX, y, fillWidth, height, color)
	}

	if gapWidth > 0 {
		gapX := startX + segWidth
		if gapX < x+width {
			ui.FillRect(d, gapX, y, min16(gapWidth, x+width-gapX), height, g.Background)
		}
	}
}

// Draw renders the solid gauge without inner padding.
func (g *SolidGauge[T]) Draw(ctx ui.Context) {
	d := ctx.D()
	if d == nil || g.Value == nil {
		return
	}

	x, y := ctx.DisplayPos()
	width, height := int16(g.Width), int16(g.Height)

	if !isZeroColor(g.Background) {
		ui.FillRect(d, x, y, width, height, g.Background)
	}

	fillWidth := int16(float32(width) * normalisedValue(g.Value, g.Min, g.Max))
	if fillWidth <= 0 {
		return
	}
	if fillWidth > width {
		fillWidth = width
	}

	ui.FillRect(d, x, y, fillWidth, height, g.Foreground)
}

func (g *VolumeGauge[T]) barColorAt(ratio float32) color.RGBA {
	if g.BarColor != nil {
		return g.BarColor(ratio)
	}
	return rampColor(ratio)
}

// rampColor is the default ramp: green to yellow over the first two thirds, then to red.
func rampColor(ratio float32) color.RGBA {
	if ratio < 0 {
		ratio = 0
	}
	if ratio > 1 {
		ratio = 1
	}
	mid := float32(2) / 3
	if ratio <= mid {
		t := ratio / mid
		return lerpColor(color.RGBA{0, 255, 0, 255}, color.RGBA{255, 255, 0, 255}, t)
	}
	t := (ratio - mid) / (1 - mid)
	return lerpColor(color.RGBA{255, 255, 0, 255}, color.RGBA{255, 0, 0, 255}, t)
}

func lerpColor(a, b color.RGBA, t float32) color.RGBA {
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	return color.RGBA{
		R: uint8(float32(a.R) + (float32(b.R)-float32(a.R))*t),
		G: uint8(float32(a.G) + (float32(b.G)-float32(a.G))*t),
		B: uint8(float32(a.B) + (float32(b.B)-float32(a.B))*t),
		A: uint8(float32(a.A) + (float32(b.A)-float32(a.A))*t),
	}
}

func dimColor(c color.RGBA, factor float32) color.RGBA {
	if factor < 0 {
		factor = 0
	}
	if factor > 1 {
		factor = 1
	}
	return color.RGBA{
		R: uint8(float32(c.R) * factor),
		G: uint8(float32(c.G) * factor),
		B: uint8(float32(c.B) * factor),
		A: c.A,
	}
}

func normalisedValue[T Number](value *T, min, max T) float32 {
	if value == nil {
		return 0
	}
	curr := float32(*value)
	minF := float32(min)
	maxF := float32(max)
	if maxF <= minF {
		return 0
	}
	norm := (curr - minF) / (maxF - minF)
	if norm < 0 {
		norm = 0
	}
	if norm > 1 {
		norm = 1
	}
	return norm
}

func min16(a, b int16) int16 {
	if a < b {
		return a
	}
	return b
}

func max16(a, b int16) int16 {
	if a > b {
		return a
	}
	return b
}
