package widget

import (
	"image/color"

	"tinygo.org/x/drivers"

	ui "github.com/itohio/tinygui"
)

// Series is one trace of a Chart: caller-owned samples, oldest first, spread
// across the plot's width, and its colour (a colour with no alpha, the zero
// value, takes the next of the theme's Ok, Accent, Warn and Bad).
type Series struct {
	Samples []int16
	Color   color.RGBA
}

// Chart is a plot of one or several series on a grid with axes: a rule on the
// left and on the bottom, a tick at every division and, with YLabels, the
// range's two ends as numbers in a margin left of the plot. It is Scope's
// peak-detect drawing (more samples than columns: each column shows the min to
// max of its samples) for any number of series. The caller updates Series,
// Lo and Hi in place; Draw reads them and allocates nothing.
type Chart struct {
	ui.WidgetBase
	Series     []Series
	Lo, Hi     int  // the values at the bottom and at the top row of the plot
	DivX, DivY int  // grid divisions (0: no grid lines or ticks on that axis)
	YLabels    bool // write Lo and Hi left of the plot
	th         *ui.Theme
	lbl        [2][22]byte // the labels' digits, in the widget so that Draw makes none
}

// NewChart makes a w by h chart with no series, the range 0..100 and no
// divisions. th nil is ui.DefaultTheme.
func NewChart(w, h uint16, th *ui.Theme) *Chart {
	return &Chart{WidgetBase: ui.NewWidgetBase(w, h), Hi: 100, th: ui.ThemeOr(th)}
}

// appendInt writes v in decimal at the end of b (no strconv: this is all a
// label needs, and strconv is flash). It uses no array of its own: TinyGo puts
// a local array that goes through append on the heap.
func appendInt(b []byte, v int) []byte {
	u := uint(v)
	if v < 0 {
		b = append(b, '-')
		u = -u
	}
	p := uint(1)
	for u/p >= 10 {
		p *= 10
	}
	for ; p > 0; p /= 10 {
		b = append(b, byte('0'+u/p%10))
	}
	return b
}

// labelMargin is the width the y labels take, 0 without them: the wider of
// the two numbers and 2 px of air.
func (c *Chart) labelMargin() int16 {
	if !c.YLabels {
		return 0
	}
	w := max(ui.TextWidthBytes(c.th.Font, appendInt(c.lbl[0][:0], c.Lo)), ui.TextWidthBytes(c.th.Font, appendInt(c.lbl[1][:0], c.Hi)))
	return w + 2
}

// PlotBox is the plot's box inside the widget: x, y, w, h, the whole widget
// less the label margin.
func (c *Chart) PlotBox() (x, y, w, h int16) {
	m := c.labelMargin()
	return m, 0, int16(c.Width) - m, int16(c.Height)
}

// row is the plot row of value v, h rows tall, clamped to it.
func (c *Chart) row(v int, h int16) int16 {
	if c.Hi <= c.Lo || h <= 1 {
		return (h - 1) / 2
	}
	r := int(h-1) - (v-c.Lo)*int(h-1)/(c.Hi-c.Lo)
	return int16(min(max(r, 0), int(h-1)))
}

// Draw draws the grid, the axes, the labels and every series.
func (c *Chart) Draw(ctx ui.Context) {
	d := ctx.D()
	ox, oy := ctx.DisplayPos()
	th := c.th
	px, py, pw, ph := c.PlotBox()
	x0, y0 := ox+px, oy+py
	if pw <= 0 || ph <= 0 {
		return
	}
	ui.FillRect(d, ox, oy, int16(c.Width), int16(c.Height), th.BG)
	c.drawGrid(d, th, x0, y0, pw, ph)
	c.drawAxes(d, th, x0, y0, pw, ph)
	c.drawSeries(d, x0, y0, pw, ph)
	if c.YLabels {
		c.drawYLabels(d, th, ox, oy)
	}
}

// drawGrid draws the grid lines: DivX-1 vertical and DivY-1 horizontal, evenly
// spread over the plot.
func (c *Chart) drawGrid(d drivers.Displayer, th *ui.Theme, x0, y0, pw, ph int16) {
	for i := 1; i < c.DivX; i++ {
		ui.FillRect(d, x0+int16(int(pw)*i/c.DivX), y0, 1, ph, th.Dim)
	}
	for i := 1; i < c.DivY; i++ {
		ui.FillRect(d, x0, y0+int16(int(ph)*i/c.DivY), pw, 1, th.Dim)
	}
}

// drawAxes draws the rule on the left and on the bottom, and a tick on each at
// every grid division.
func (c *Chart) drawAxes(d drivers.Displayer, th *ui.Theme, x0, y0, pw, ph int16) {
	ui.FillRect(d, x0, y0, 1, ph, th.Border)
	ui.FillRect(d, x0, y0+ph-1, pw, 1, th.Border)
	for i := 1; i < c.DivX; i++ {
		ui.FillRect(d, x0+int16(int(pw)*i/c.DivX), y0+ph-3, 1, 3, th.Border)
	}
	for i := 1; i < c.DivY; i++ {
		ui.FillRect(d, x0, y0+int16(int(ph)*i/c.DivY), 3, 1, th.Border)
	}
}

// drawSeries draws every series: one vertical run per column, from the lowest
// to the highest row of the column's samples and of the one before.
func (c *Chart) drawSeries(d drivers.Displayer, x0, y0, pw, ph int16) {
	for si := range c.Series {
		s := &c.Series[si]
		col := s.Color
		if col.A == 0 {
			col = c.palette(si)
		}
		n := len(s.Samples)
		if n == 0 {
			continue
		}
		prev := c.row(int(s.Samples[0]), ph)
		for x := range int(pw) {
			i0 := x * n / int(pw)
			i1 := max(i0+1, (x+1)*n/int(pw))
			top, bot := prev, prev
			for _, v := range s.Samples[i0:min(i1, n)] {
				r := c.row(int(v), ph)
				top, bot = min(top, r), max(bot, r)
			}
			ui.FillRect(d, x0+int16(x), y0+top, 1, bot-top+1, col)
			prev = c.row(int(s.Samples[min(i1, n)-1]), ph)
		}
	}
}

// drawYLabels writes the range's two ends in the margin left of the plot.
func (c *Chart) drawYLabels(d drivers.Displayer, th *ui.Theme, ox, oy int16) {
	ui.DrawTextBytes(d, th.Font, ox, oy+th.LineH-3, appendInt(c.lbl[1][:0], c.Hi), th.FG)
	ui.DrawTextBytes(d, th.Font, ox, oy+int16(c.Height)-2, appendInt(c.lbl[0][:0], c.Lo), th.FG)
}

// palette is the colour of series i with none of its own.
func (c *Chart) palette(i int) color.RGBA {
	switch i % 4 {
	case 0:
		return c.th.Ok
	case 1:
		return c.th.Accent
	case 2:
		return c.th.Warn
	}
	return c.th.Bad
}
