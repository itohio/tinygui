package widget

import (
	"image/color"
	"unsafe"

	ui "github.com/itohio/tinygui"
)

// Gauge renders a progress indicator whose orientation is inferred from its geometry.
type Gauge[T Number] struct {
	ui.WidgetBase
	Value      *T
	Min        T
	Max        T
	Foreground color.RGBA
	Background color.RGBA
}

// NewGauge constructs a gauge with the provided geometry and colours.
func NewGauge[T Number](width, height uint16, value *T, min, max T, fg, bg color.RGBA) *Gauge[T] {
	if min > max {
		min, max = max, min
	}
	return &Gauge[T]{
		WidgetBase: ui.NewWidgetBase(width, height),
		Value:      value,
		Min:        min,
		Max:        max,
		Foreground: fg,
		Background: bg,
	}
}

// HorizontalGauge is kept for backwards compatibility and aliases Gauge.
//
// Deprecated: use Gauge.
type HorizontalGauge[T Number] = Gauge[T]

// VerticalGauge is kept for backwards compatibility and aliases Gauge.
//
// Deprecated: use Gauge.
type VerticalGauge[T Number] = Gauge[T]

// NewHorizontalGauge is NewGauge. The constructor does not choose the
// orientation: Draw is horizontal when the width is at least the height.
//
// Deprecated: use NewGauge.
func NewHorizontalGauge[T Number](width, height uint16, value *T, min, max T, fg, bg color.RGBA) *Gauge[T] {
	return NewGauge(width, height, value, min, max, fg, bg)
}

// NewVerticalGauge is NewGauge, with the same rule: a gauge taller than wide
// draws vertically, whichever constructor made it.
//
// Deprecated: use NewGauge.
func NewVerticalGauge[T Number](width, height uint16, value *T, min, max T, fg, bg color.RGBA) *Gauge[T] {
	return NewGauge(width, height, value, min, max, fg, bg)
}

// Draw renders the gauge using horizontal or vertical form based on widget dimensions.
func (g *Gauge[T]) Draw(ctx ui.Context) {
	if g == nil || g.Value == nil {
		return
	}
	if g.Height == 0 || g.Width >= g.Height {
		g.drawHorizontal(ctx)
		return
	}
	g.drawVertical(ctx)
}

func (g *Gauge[T]) drawHorizontal(ctx ui.Context) {
	d := ctx.D()
	if d == nil {
		return
	}
	val := clamp(g.Min, g.Max, *g.Value)
	x, y := ctx.DisplayPos()
	width := int16(g.Width)
	height := int16(g.Height)

	fill := position(g.Min, g.Max, val, width-2)
	if !isZeroColor(g.Background) {
		ui.FillRect(d, x, y, width, height, g.Background)
	}
	ui.FillRect(d, x+1, y+1, fill, height-2, g.Foreground)
}

func (g *Gauge[T]) drawVertical(ctx ui.Context) {
	d := ctx.D()
	if d == nil {
		return
	}
	val := clamp(g.Min, g.Max, *g.Value)
	x, y := ctx.DisplayPos()
	width := int16(g.Width)
	height := int16(g.Height)

	fill := position(g.Min, g.Max, val, height-2)
	if !isZeroColor(g.Background) {
		ui.FillRect(d, x, y, width, height, g.Background)
	}
	ui.FillRect(d, x+1, y+height-1-fill, width-2, fill, g.Foreground)
}

// MultiGauge renders a gauge with multiple values represented as coloured
// segments, laid end to end. Each segment is its value's part of Min..Max,
// cut off at the end of the bar; with Shares, each is its share of the
// values' total instead, so the segments always fill the bar exactly (a mix:
// percentages of the whole).
type MultiGauge[T Number] struct {
	ui.WidgetBase
	Values     *[]T
	Min        T
	Max        T
	Colors     []color.RGBA
	Background color.RGBA
	Foreground color.RGBA
	Shares     bool // segments are shares of the total (negative values count as 0), not parts of Min..Max
}

// NewMultiGauge constructs a multivalue gauge.
func NewMultiGauge[T Number](width, height uint16, min, max T, values *[]T, colors []color.RGBA, background, foreground color.RGBA) *MultiGauge[T] {
	if min > max {
		min, max = max, min
	}
	return &MultiGauge[T]{
		WidgetBase: ui.NewWidgetBase(width, height),
		Values:     values,
		Min:        min,
		Max:        max,
		Colors:     colors,
		Background: background,
		Foreground: foreground,
	}
}

// HorizontalMultiGauge is retained as an alias of MultiGauge for compatibility.
//
// Deprecated: use MultiGauge.
type HorizontalMultiGauge[T Number] = MultiGauge[T]

// VerticalMultiGauge is retained as an alias of MultiGauge for compatibility.
//
// Deprecated: use MultiGauge.
type VerticalMultiGauge[T Number] = MultiGauge[T]

// NewHorizontalMultiGauge is NewMultiGauge; the orientation follows the size
// (horizontal when the width is at least the height), not the constructor.
//
// Deprecated: use NewMultiGauge.
func NewHorizontalMultiGauge[T Number](width, height uint16, min, max T, values *[]T, colors []color.RGBA, background, foreground color.RGBA) *MultiGauge[T] {
	return NewMultiGauge(width, height, min, max, values, colors, background, foreground)
}

// NewVerticalMultiGauge is NewMultiGauge, with the same size-driven orientation.
//
// Deprecated: use NewMultiGauge.
func NewVerticalMultiGauge[T Number](width, height uint16, min, max T, values *[]T, colors []color.RGBA, background, foreground color.RGBA) *MultiGauge[T] {
	return NewMultiGauge(width, height, min, max, values, colors, background, foreground)
}

// Draw renders the multivalue gauge based on orientation.
func (g *MultiGauge[T]) Draw(ctx ui.Context) {
	if g == nil || g.Values == nil || *g.Values == nil {
		return
	}
	if g.Height == 0 || g.Width >= g.Height {
		g.drawHorizontal(ctx)
		return
	}
	g.drawVertical(ctx)
}

func (g *MultiGauge[T]) drawHorizontal(ctx ui.Context) {
	d := ctx.D()
	if d == nil {
		return
	}
	x, y := ctx.DisplayPos()
	width := int16(g.Width)
	height := int16(g.Height)

	if !isZeroColor(g.Background) {
		ui.FillRect(d, x, y, width, height, g.Background)
	}

	vals := *g.Values
	total := g.total(vals)
	acc, cumulative := float32(0), int16(0)
	for i, v := range vals {
		end := g.segmentEnd(v, &acc, total, cumulative, width-2)
		segWidth := end - cumulative
		if segWidth <= 0 {
			continue
		}
		segColor := g.Foreground
		if i < len(g.Colors) {
			segColor = g.Colors[i]
		}
		ui.FillRect(d, x+1+cumulative, y+1, segWidth, height-2, segColor)
		cumulative += segWidth
		if cumulative >= width-2 {
			break
		}
	}
}

func (g *MultiGauge[T]) drawVertical(ctx ui.Context) {
	d := ctx.D()
	if d == nil {
		return
	}
	x, y := ctx.DisplayPos()
	width := int16(g.Width)
	height := int16(g.Height)

	if !isZeroColor(g.Background) {
		ui.FillRect(d, x, y, width, height, g.Background)
	}

	vals := *g.Values
	total := g.total(vals)
	acc, cumulative := float32(0), int16(0)
	for i, v := range vals {
		end := g.segmentEnd(v, &acc, total, cumulative, height-2)
		segHeight := end - cumulative
		if segHeight <= 0 {
			continue
		}
		segColor := g.Foreground
		if i < len(g.Colors) {
			segColor = g.Colors[i]
		}
		ui.FillRect(d, x+1, y+height-1-cumulative-segHeight, width-2, segHeight, segColor)
		cumulative += segHeight
		if cumulative >= height-2 {
			break
		}
	}
}

// total is the sum of the positive values (Shares only), in float32: no
// soft-float double math per draw on the RP2040.
func (g *MultiGauge[T]) total(vals []T) float32 {
	if !g.Shares {
		return 0
	}
	var s float32
	for _, v := range vals {
		if v > 0 {
			s += float32(v)
		}
	}
	return s
}

// segmentEnd is where the segment of v, starting at start, ends along a bar
// n pixels long (never past it). With Shares it is placed from the running
// sum acc (updated here), so rounding leaves no gaps; acc adds the same
// values in the same order as total, so after the last positive value it
// equals total exactly and that segment ends at n.
func (g *MultiGauge[T]) segmentEnd(v T, acc *float32, total float32, start, n int16) int16 {
	if !g.Shares {
		return min(start+position(g.Min, g.Max, clamp(g.Min, g.Max, v), n), n)
	}
	if v > 0 {
		*acc += float32(v)
	}
	if total <= 0 {
		return start
	}
	return min(int16(*acc/total*float32(n)+0.5), n)
}

func isZeroColor(c color.RGBA) bool {
	return c.R == 0 && c.G == 0 && c.B == 0 && c.A == 0
}

// position is where value falls on a track of span pixels from min to max,
// rounded down.
//
// For an integer type of 32 bits or less the difference is taken in integers,
// not in float32: the float subtraction links the soft-float adder (about 500 B
// of flash on an RP2040) that nothing else in an integer UI needs. The result
// is the same pixel whenever min, max and value are within +-2^24, where
// float32 holds an integer exactly (a larger integer was rounded before the
// old subtraction and is exact now); float types and 64-bit integers take the
// float32 path as before.
func position[T Number](min, max, value T, span int16) int16 {
	if span <= 0 {
		return 0
	}
	if max <= min {
		return span
	}
	var fraction float32
	if one := T(1); one/(one+one) == 0 && unsafe.Sizeof(value) <= 4 {
		if value <= min {
			return 0
		}
		if value >= max {
			return span
		}
		fraction = float32(uint32(value)-uint32(min)) / float32(uint32(max)-uint32(min))
	} else {
		fraction = (float32(value) - float32(min)) / (float32(max) - float32(min))
		if fraction < 0 {
			fraction = 0
		}
		if fraction > 1 {
			fraction = 1
		}
	}
	return int16(fraction * float32(span))
}
