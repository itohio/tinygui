// Package pairs holds the programs the overhead harness compares: for each
// abstraction of tinygui, one version that goes through it and one direct
// version that does the same work without it. Both leave the same bytes in a
// frame (pairs_test.go asserts it), so a difference in time or in size is the
// price of the abstraction.
//
// Everything is allocated in a New function; Via and Direct allocate nothing.
// The harness reads these through internal/overhead's test, the size programs
// under internal/overhead/size and the on-chip runner in examples/overheadchip.
package pairs

import (
	"image/color"
	"math"
	"strconv"

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/container"
	"github.com/itohio/tinygui/draw"
	"github.com/itohio/tinygui/fb"
	"github.com/itohio/tinygui/gesture"
	"github.com/itohio/tinygui/input"
	"github.com/itohio/tinygui/layout"
	"github.com/itohio/tinygui/list"
	"github.com/itohio/tinygui/png"
	"github.com/itohio/tinygui/valuepage"
	"github.com/itohio/tinygui/widget"
	"tinygo.org/x/tinyfont"
)

// W and H are the panel of every pair: a 128 by 64 OLED.
const (
	W, H = 128, 64
	// Level and Top are the value page's value.
	Level, Top = 7, 10
)

// Pair is one abstraction against its direct version.
type Pair struct {
	Name   string // short id used in file names and the results table
	What   string // what the abstraction is, in the table
	Via    func() // the work through the abstraction
	Direct func() // the same work without it
	Frame  func() []byte
}

// Sum folds a frame's bytes into one number the size programs print, so the
// compiler cannot drop the drawing.
func Sum(b []byte) uint32 {
	var s uint32
	for _, v := range b {
		s = s*31 + uint32(v)
	}
	return s
}

// ---------------------------------------------------------------- fill

// Fill is fb.Canvas.Fill (an interface call) against (*fb.Mono).Fill (a
// concrete call), 24 rectangles.
type Fill struct {
	m *fb.Mono
	c fb.Canvas
}

// NewFill builds the Fill pair. Everything the two versions draw with is
// allocated here; Via and Direct then allocate nothing.
func NewFill() *Fill {
	m := fb.NewMono(W, H, fb.Pages)
	return &Fill{m: m, c: m}
}

func rect(i int) (x, y, w, h int16) {
	return int16(i*5) % 100, int16(i*7) % 50, 3 + int16(i%9), 2 + int16(i%5)
}

// Via fills the 24 rectangles through the fb.Canvas interface.
func (f *Fill) Via() {
	f.m.Clear(fb.Dark)
	for i := range 24 {
		x, y, w, h := rect(i)
		f.c.Fill(x, y, w, h, fb.Lit)
	}
}

// Direct fills the same rectangles with (*fb.Mono).Fill, a concrete call.
func (f *Fill) Direct() {
	f.m.Clear(fb.Dark)
	for i := range 24 {
		x, y, w, h := rect(i)
		f.m.Fill(x, y, w, h, fb.Lit)
	}
}

// Frame returns the bytes the last run left in the frame, which the pair's test
// compares between Via and Direct and Sum folds into one number.
func (f *Fill) Frame() []byte { return f.m.Bytes() }

// ---------------------------------------------------------------- theme

// Themed is a row of option cells coloured through ui.Theme.Colors, one state
// per cell, against the same cells with the four colour sets written in as
// constants (what a widget did before it took a Theme). 24 cells, each a
// fill, an outline and a text-coloured dot.
type Themed struct {
	m  *fb.Mono
	c  fb.Canvas
	th *ui.Theme
}

// NewThemed builds the Themed pair. Everything the two versions draw with is
// allocated here; Via and Direct then allocate nothing.
func NewThemed() *Themed {
	m := fb.NewMono(W, H, fb.Pages)
	th := &ui.Theme{FG: fb.Lit, BG: fb.Dark, Border: fb.Lit, Accent: fb.Lit, Dim: fb.Lit}
	return &Themed{m: m, c: m, th: th}
}

// themedConst is the colours Theme.Colors derives for the theme above, in
// state order (normal, selected, active, disabled).
var themedConst = [4]ui.Colors{
	{FG: fb.Lit, BG: fb.Dark, Border: fb.Lit},
	{FG: fb.Dark, BG: fb.Lit, Border: fb.Lit},
	{FG: fb.Dark, BG: fb.Lit, Border: fb.Lit},
	{FG: fb.Lit, BG: fb.Dark, Border: fb.Lit},
}

func cell(c fb.Canvas, x, y, w, h int16, k ui.Colors) {
	c.Fill(x, y, w, h, k.BG)
	c.Fill(x, y, w, 1, k.Border)
	c.Fill(x+1, y+1, 1, 1, k.FG)
}

// Via colours the cells through ui.Theme.Colors.
func (t *Themed) Via() {
	t.m.Clear(fb.Dark)
	for i := range 24 {
		x, y, w, h := rect(i)
		cell(t.c, x, y, w+2, h+1, t.th.Colors(ui.State(i%4)))
	}
}

// Direct draws the same cells with the four colour sets written in as constants.
func (t *Themed) Direct() {
	t.m.Clear(fb.Dark)
	for i := range 24 {
		x, y, w, h := rect(i)
		cell(t.c, x, y, w+2, h+1, themedConst[i%4])
	}
}

// Frame returns the bytes the last run left in the frame, which the pair's test
// compares between Via and Direct and Sum folds into one number.
func (t *Themed) Frame() []byte { return t.m.Bytes() }

// ---------------------------------------------------------------- button

// buttonTheme is the mono theme of the button and radio pairs, with the
// default font and 12-pixel lines.
func buttonTheme() *ui.Theme {
	return &ui.Theme{Font: ui.DefaultFont, LineH: 12, FG: fb.Lit, BG: fb.Dark, Border: fb.Lit, Accent: fb.Lit, Dim: fb.Lit}
}

// Buttons is three widget.Buttons (rest, cursor on it, disabled) against the
// same three drawn with the colours, the box and the label's position written
// in.
type Buttons struct {
	m    *fb.Mono
	btn  [3]*widget.Button
	ctx  [3]ui.ContextImpl
	font tinyfont.Fonter
	lx   [3]int16 // label pen x and baseline y of each button, from setup
	ly   int16
}

const (
	btnW, btnH = 40, 14
	btnLabel   = "Go"
)

// NewButtons builds the Buttons pair. Everything the two versions draw with is
// allocated here; Via and Direct then allocate nothing.
func NewButtons() *Buttons {
	m := fb.NewMono(W, H, fb.Pages)
	b := &Buttons{m: m, font: ui.DefaultFont}
	th := buttonTheme()
	for i := range b.btn {
		b.btn[i] = widget.NewButton(btnW, btnH, th, btnLabel, nil)
		b.ctx[i] = ui.NewContext(m, W, H, int16(i)*(btnW+4), 4)
	}
	b.btn[1].SetSelected(true)
	b.btn[2].SetEnabled(false)
	// the label's pen start, centring its ink (what Button does at draw)
	x0, y0, x1, y1 := ink(b.font, btnLabel)
	for i := range b.lx {
		b.lx[i] = int16(i)*(btnW+4) + (btnW-(x1-x0))/2 - x0
	}
	b.ly = 4 + (btnH-(y1-y0))/2 - y0
	return b
}

// ink is the box the glyphs of s cover relative to the pen start and baseline.
func ink(f tinyfont.Fonter, s string) (x0, y0, x1, y1 int16) {
	pen := int16(0)
	first := true
	for _, c := range s {
		g := f.GetGlyph(c).Info()
		if g.Width > 0 && g.Height > 0 {
			gx, gy := pen+int16(g.XOffset), int16(g.YOffset)
			gx1, gy1 := gx+int16(g.Width), gy+int16(g.Height)
			if first {
				x0, y0, x1, y1, first = gx, gy, gx1, gy1, false
			} else {
				x0, y0, x1, y1 = min(x0, gx), min(y0, gy), max(x1, gx1), max(y1, gy1)
			}
		}
		pen += int16(g.XAdvance)
	}
	return
}

// Via draws the three widget.Buttons.
func (b *Buttons) Via() {
	b.m.Clear(fb.Dark)
	for i := range b.btn {
		b.btn[i].Draw(&b.ctx[i])
	}
}

// Direct draws the same three buttons with the colours, the box and the label's
// position written in.
func (b *Buttons) Direct() {
	b.m.Clear(fb.Dark)
	for i := range 3 {
		x := int16(i) * (btnW + 4)
		bg, fg := fb.Dark, fb.Lit
		if i == 1 { // the cursor is on it: the accent fill, the background as text
			bg, fg = fb.Lit, fb.Dark
		}
		ui.FillRect(b.m, x, 4, btnW, btnH, bg)
		ui.StrokeRect(b.m, x, 4, btnW, btnH, fb.Lit)
		ui.DrawText(b.m, b.font, b.lx[i], b.ly, btnLabel, fg)
	}
}

// Frame returns the bytes the last run left in the frame, which the pair's test
// compares between Via and Direct and Sum folds into one number.
func (b *Buttons) Frame() []byte { return b.m.Bytes() }

// ---------------------------------------------------------------- radio

// Radio is a widget.RadioGroup of three options, the cursor on it, against the
// same rows written out.
type Radio struct {
	m   *fb.Mono
	g   *widget.RadioGroup
	ctx ui.ContextImpl
	idx int
}

var radioOptions = []string{"Low", "Mid", "High"}

// NewRadio builds the Radio pair. Everything the two versions draw with is
// allocated here; Via and Direct then allocate nothing.
func NewRadio() *Radio {
	m := fb.NewMono(W, H, fb.Pages)
	r := &Radio{m: m, idx: 1}
	r.g = widget.NewRadioGroup(80, buttonTheme(), radioOptions, widget.WithRadioIndex(&r.idx))
	r.g.SetSelected(true)
	r.ctx = ui.NewContext(m, W, H, 4, 4)
	return r
}

// Via draws the widget.RadioGroup.
func (r *Radio) Via() {
	r.m.Clear(fb.Dark)
	r.g.Draw(&r.ctx)
}

var radioRing = [7]uint8{0b0011100, 0b0100010, 0b1000001, 0b1000001, 0b1000001, 0b0100010, 0b0011100}

// Direct draws the same rows written out.
func (r *Radio) Direct() {
	r.m.Clear(fb.Dark)
	ui.FillRect(r.m, 4, 4, 80, 36, fb.Dark)
	for i, o := range radioOptions {
		y := int16(4 + i*12)
		fg := fb.Lit
		if i == r.idx { // the chosen row, the cursor on it
			ui.FillRect(r.m, 4, y, 80, 12, fb.Lit)
			fg = fb.Dark
		}
		for row, bits := range radioRing {
			for col := int16(0); col < 7; col++ {
				if bits>>(6-col)&1 != 0 {
					ui.FillRect(r.m, 4+2+col, y+2+int16(row), 1, 1, fg)
				}
			}
		}
		if i == r.idx {
			ui.FillRect(r.m, 4+4, y+4, 3, 3, fg)
		}
		ui.DrawText(r.m, ui.DefaultFont, 4+13, y+12-3, o, fg)
	}
}

// Frame returns the bytes the last run left in the frame, which the pair's test
// compares between Via and Direct and Sum folds into one number.
func (r *Radio) Frame() []byte { return r.m.Bytes() }

// ---------------------------------------------------------------- tabs

// blankPage is a page that draws nothing: the tabs pair measures the strip.
type blankPage struct{ ui.WidgetBase }

func (blankPage) Draw(ui.Context)              {}
func (blankPage) Interact(ui.UserCommand) bool { return false }

var tabNames = [3]string{"Main", "Set", "Log"}

// Tabs is a container.Pages with a strip of three tabs (the second shown)
// against the strip written out.
type Tabs struct {
	m     *fb.Mono
	p     *container.Pages
	ctx   ui.ContextImpl
	shown int
}

// NewTabs builds the Tabs pair. Everything the two versions draw with is
// allocated here; Via and Direct then allocate nothing.
func NewTabs() *Tabs {
	m := fb.NewMono(W, H, fb.Pages)
	specs := make([]container.PageSpec, len(tabNames))
	for i, n := range tabNames {
		specs[i] = container.PageSpec{Name: n, Build: func() ui.Widget { return &blankPage{ui.NewWidgetBase(W, H-12)} }}
	}
	t := &Tabs{m: m, shown: 1}
	t.p = container.NewPages(W, H, specs, container.WithTabs(container.Tabs{Theme: buttonTheme(), Height: 12}))
	t.p.Show(container.PageID(t.shown))
	t.ctx = ui.NewContext(m, W, H, 0, 0)
	return t
}

// Via draws the container.Pages with its strip of tabs.
func (t *Tabs) Via() {
	t.m.Clear(fb.Dark)
	t.p.Draw(&t.ctx)
}

// Direct draws the same strip written out.
func (t *Tabs) Direct() {
	t.m.Clear(fb.Dark)
	for i, n := range tabNames {
		tx := int16(W * i / 3)
		tw := int16(W*(i+1)/3) - tx
		fg := fb.Lit
		if i == t.shown {
			ui.FillRect(t.m, tx, 0, tw, 11, fb.Lit)
			fg = fb.Dark
		}
		ui.DrawText(t.m, ui.DefaultFont, tx+(tw-ui.TextWidth(ui.DefaultFont, n))/2, 8, n, fg)
	}
	ui.FillRect(t.m, 0, 11, W, 1, fb.Lit)
}

// Frame returns the bytes the last run left in the frame, which the pair's test
// compares between Via and Direct and Sum folds into one number.
func (t *Tabs) Frame() []byte { return t.m.Bytes() }

// ---------------------------------------------------------------- fit

// Fit is a container.Base measuring and centring a fit label and two fit
// buttons in a row, against the same row with every position worked out at
// setup.
type Fit struct {
	m    *fb.Mono
	c    *container.Base[ui.Widget]
	ctx  ui.ContextImpl
	font tinyfont.Fonter
	box  [3]fitBox
}

// fitBox is one child's place in the frame and its text's pen start (x, y).
type fitBox struct {
	x, y, w, h int16
	tx, ty     int16
	text       string
}

// NewFit builds the Fit pair. Everything the two versions draw with is allocated
// here; Via and Direct then allocate nothing.
func NewFit() *Fit {
	m := fb.NewMono(W, H, fb.Pages)
	f := &Fit{m: m, font: ui.DefaultFont}
	th := buttonTheme()
	lab := widget.NewFitLabel(f.font, func() string { return "Mode" }, fb.Lit)
	f.c = container.New[ui.Widget](0, 0,
		container.WithArranger[ui.Widget](layout.Row(4, layout.Start, layout.Center)),
		container.WithChildren[ui.Widget](lab, widget.NewFitButton(th, "Go", nil), widget.NewFitButton(th, "Cancel", nil)))
	f.ctx = ui.NewContext(m, W, H, 4, 4)
	// the same row, worked out here
	lh := int16(f.font.GetYAdvance())
	var bw, bh [2]int16
	names := [2]string{"Go", "Cancel"}
	for i, n := range names {
		x0, y0, x1, y1 := ink(f.font, n)
		bw[i], bh[i] = x1-x0+6, y1-y0+4
	}
	rowH := max(lh, bh[0], bh[1])
	x := int16(4)
	f.box[0] = fitBox{x: x, y: 4 + (rowH-lh)/2, text: "Mode"}
	f.box[0].ty = f.box[0].y + lh
	x += ui.TextWidth(f.font, "Mode") + 4
	for i, n := range names {
		x0, y0, x1, y1 := ink(f.font, n)
		b := fitBox{x: x, y: 4 + (rowH-bh[i])/2, w: bw[i], h: bh[i], text: n}
		b.tx = b.x + (b.w-(x1-x0))/2 - x0
		b.ty = b.y + (b.h-(y1-y0))/2 - y0
		f.box[1+i] = b
		x += bw[i] + 4
	}
	return f
}

// Via lays out and draws the row with a container.Base that measures and centres
// its children.
func (f *Fit) Via() {
	f.m.Clear(fb.Dark)
	f.c.Draw(&f.ctx)
}

// Direct draws the same row with every position worked out at setup.
func (f *Fit) Direct() {
	f.m.Clear(fb.Dark)
	ui.DrawText(f.m, f.font, f.box[0].x, f.box[0].ty, f.box[0].text, fb.Lit)
	for _, b := range f.box[1:] {
		ui.FillRect(f.m, b.x, b.y, b.w, b.h, fb.Dark)
		ui.StrokeRect(f.m, b.x, b.y, b.w, b.h, fb.Lit)
		ui.DrawText(f.m, f.font, b.tx, b.ty, b.text, fb.Lit)
	}
}

// Frame returns the bytes the last run left in the frame, which the pair's test
// compares between Via and Direct and Sum folds into one number.
func (f *Fit) Frame() []byte { return f.m.Bytes() }

// ---------------------------------------------------------------- scaledfont

// ScaledText is a line of text drawn through draw.ScaledFont at scale 2 (the
// text API, one glyph handed out and reused) against the same glyphs drawn
// through draw.Scaled by hand.
type ScaledText struct {
	m    *fb.Mono
	f    *draw.ScaledFont
	base tinyfont.Fonter
	sc   draw.Scaled // the hand-written version's display, kept so it makes none per glyph
}

const scaledLine = "Hi, Gq 09 tiny"

// NewScaledText builds the ScaledText pair. Everything the two versions draw
// with is allocated here; Via and Direct then allocate nothing.
func NewScaledText() *ScaledText {
	return &ScaledText{m: fb.NewMono(W, H, fb.Pages), f: draw.NewScaledFont(ui.DefaultFont, 2), base: ui.DefaultFont}
}

// Via draws the line through draw.ScaledFont, at scale 2.
func (t *ScaledText) Via() {
	t.m.Clear(fb.Dark)
	ui.DrawText(t.m, t.f, 4, 24, scaledLine, fb.Lit)
	ui.DrawText(t.m, t.f, 4, 48, scaledLine, fb.Lit)
}

// Direct draws the same glyphs through draw.Scaled by hand.
func (t *ScaledText) Direct() {
	t.m.Clear(fb.Dark)
	for _, y := range [2]int16{24, 48} {
		x := int16(4)
		for _, r := range scaledLine {
			g := t.base.GetGlyph(r)
			t.sc = draw.Scaled{D: t.m, OX: x, OY: y, K: 2}
			g.Draw(&t.sc, 0, 0, fb.Lit)
			x += int16(g.Info().XAdvance) * 2
		}
	}
}

// Frame returns the bytes the last run left in the frame, which the pair's test
// compares between Via and Direct and Sum folds into one number.
func (t *ScaledText) Frame() []byte { return t.m.Bytes() }

// ---------------------------------------------------------------- row

// Row is a status line, a marker and three formatted numbers, laid out by a
// container.Base with layout.HList from the labels' own sizes, against the same
// text drawn at x offsets worked out from the widths of the text before.
type Row struct {
	m    *fb.Mono
	c    *container.Base[ui.Widget]
	ctx  ui.ContextImpl
	font tinyfont.Fonter
	at   [4]int16 // x of each piece, from setup
}

var rowText = [4]string{"o", " [0.100", " 0.532", " 0.800]"}

// NewRow builds the Row pair. Everything the two versions draw with is allocated
// here; Via and Direct then allocate nothing.
func NewRow() *Row {
	m := fb.NewMono(W, H, fb.Pages)
	r := &Row{m: m, font: ui.DefaultFont}
	th := ui.DefaultTheme
	vals := [3]int32{100, 532, 800}
	kids := []ui.Widget{widget.NewFitLabel(r.font, func() string { return "o" }, fb.Lit)}
	for i := range vals {
		f := widget.Format{Decimals: 3, Prefix: " "}
		if i == 0 {
			f.Prefix = " ["
		}
		if i == 2 {
			f.Suffix = "]"
		}
		kids = append(kids, widget.NewFitValueLabel(th, f, func() int32 { return vals[i] }))
	}
	r.c = container.New[ui.Widget](W, 12, container.WithLayout[ui.Widget](layout.HList(0)), container.WithChildren[ui.Widget](kids...))
	r.ctx = ui.NewContext(m, W, H, 2, 4)
	x := int16(2)
	for i, s := range rowText {
		r.at[i] = x
		x += ui.TextWidth(r.font, s)
	}
	return r
}

// Via draws the row with a container.Base and layout.HList, from the labels' own
// sizes.
func (r *Row) Via() {
	r.m.Clear(fb.Dark)
	r.c.Draw(&r.ctx)
}

// Direct draws the same text at x offsets worked out from the widths of the text
// before.
func (r *Row) Direct() {
	r.m.Clear(fb.Dark)
	ui.DrawText(r.m, r.font, r.at[0], 4+int16(r.font.GetYAdvance()), rowText[0], fb.Lit)
	for i := 1; i < 4; i++ {
		ui.DrawText(r.m, r.font, r.at[i], 4+ui.DefaultTheme.LineH-3, rowText[i], fb.Lit)
	}
}

// Frame returns the bytes the last run left in the frame, which the pair's test
// compares between Via and Direct and Sum folds into one number.
func (r *Row) Frame() []byte { return r.m.Bytes() }

// ---------------------------------------------------------------- shift

// Shifted is a button drawn through ui.Shift (a context moved by 3, 4) against
// the same button drawn through a context started at the moved position.
type Shifted struct {
	m   *fb.Mono
	via *ui.Shifted
	btn *widget.Button
	a   ui.ContextImpl // where the slot is
	b   ui.ContextImpl // the moved position
}

// NewShifted builds the Shifted pair. Everything the two versions draw with is
// allocated here; Via and Direct then allocate nothing.
func NewShifted() *Shifted {
	m := fb.NewMono(W, H, fb.Pages)
	s := &Shifted{m: m, btn: widget.NewButton(btnW, btnH, buttonTheme(), btnLabel, nil)}
	s.btn.SetSelected(true)
	s.via = ui.Shift(s.btn, 3, 4)
	s.a = ui.NewContext(m, W, H, 10, 10)
	s.b = ui.NewContext(m, W, H, 13, 14)
	return s
}

// Via draws the button through ui.Shift, a context moved by 3, 4.
func (s *Shifted) Via() {
	s.m.Clear(fb.Dark)
	s.via.Draw(&s.a)
}

// Direct draws the same button through a context started at the moved position.
func (s *Shifted) Direct() {
	s.m.Clear(fb.Dark)
	s.btn.Draw(&s.b)
}

// Frame returns the bytes the last run left in the frame, which the pair's test
// compares between Via and Direct and Sum folds into one number.
func (s *Shifted) Frame() []byte { return s.m.Bytes() }

// ---------------------------------------------------------------- chart

// Chart is a widget.Chart of two series, a 4 by 2 grid and axes, 100 by 40,
// against the same lines written out.
type Chart struct {
	m   *fb.Mono
	c   *widget.Chart
	ctx ui.ContextImpl
	s   [2][100]int16
}

// NewChart builds the Chart pair. Everything the two versions draw with is
// allocated here; Via and Direct then allocate nothing.
func NewChart() *Chart {
	m := fb.NewMono(W, H, fb.Pages)
	ch := &Chart{m: m}
	for i := range ch.s[0] {
		ch.s[0][i] = int16(80 * math.Sin(float64(i)/8))
		ch.s[1][i] = int16(i) - 50
	}
	th := buttonTheme()
	th.Ok, th.Warn, th.Bad = fb.Lit, fb.Lit, fb.Lit
	ch.c = widget.NewChart(100, 40, th)
	ch.c.Lo, ch.c.Hi, ch.c.DivX, ch.c.DivY = -100, 100, 4, 2
	ch.c.YLabels = true
	ch.c.Series = []widget.Series{{Samples: ch.s[0][:]}, {Samples: ch.s[1][:]}}
	ch.ctx = ui.NewContext(m, W, H, 4, 4)
	return ch
}

// Via draws the widget.Chart.
func (c *Chart) Via() {
	c.m.Clear(fb.Dark)
	c.c.Draw(&c.ctx)
}

// chartHi and chartLo are the two y labels as bytes: widget.Chart draws its labels
// with ui.DrawTextBytes, so the twin must call the same text function, or a change
// in DrawText would move only the twin and a regression would read as a saving.
var (
	chartHi = []byte("100")
	chartLo = []byte("-100")
)

func chartRow(v int) int16 { return int16(39 - (v+100)*39/200) }

// Direct draws the same lines written out.
func (c *Chart) Direct() {
	c.m.Clear(fb.Dark)
	f := ui.DefaultFont
	m := max(ui.TextWidthBytes(f, chartLo), ui.TextWidthBytes(f, chartHi)) + 2 // the label margin, measured as widget.Chart does
	x0, pw := 4+m, 100-m
	ui.FillRect(c.m, 4, 4, 100, 40, fb.Dark)
	for i := int16(1); i < 4; i++ {
		ui.FillRect(c.m, x0+pw*i/4, 4, 1, 40, fb.Lit)
	}
	ui.FillRect(c.m, x0, 4+20, pw, 1, fb.Lit)
	ui.FillRect(c.m, x0, 4, 1, 40, fb.Lit)
	ui.FillRect(c.m, x0, 4+39, pw, 1, fb.Lit)
	for i := int16(1); i < 4; i++ {
		ui.FillRect(c.m, x0+pw*i/4, 4+37, 1, 3, fb.Lit)
	}
	ui.FillRect(c.m, x0, 4+20, 3, 1, fb.Lit)
	for si := range c.s {
		prev := chartRow(int(c.s[si][0]))
		for x := range int(pw) {
			i0 := x * 100 / int(pw)
			i1 := max(i0+1, (x+1)*100/int(pw))
			top, bot := prev, prev
			for _, v := range c.s[si][i0:min(i1, 100)] {
				r := chartRow(int(v))
				top, bot = min(top, r), max(bot, r)
			}
			ui.FillRect(c.m, x0+int16(x), 4+top, 1, bot-top+1, fb.Lit)
			prev = chartRow(int(c.s[si][min(i1, 100)-1]))
		}
	}
	ui.DrawTextBytes(c.m, f, 4, 4+12-3, chartHi, fb.Lit)
	ui.DrawTextBytes(c.m, f, 4, 4+40-2, chartLo, fb.Lit)
}

// Frame returns the bytes the last run left in the frame, which the pair's test
// compares between Via and Direct and Sum folds into one number.
func (c *Chart) Frame() []byte { return c.m.Bytes() }

// ---------------------------------------------------------------- canvas

// CanvasPair is a widget.Canvas whose Paint draws a knob and an outline in its
// own coordinates against the same two calls with the offset added by hand.
type CanvasPair struct {
	m   *fb.Mono
	w   *widget.Canvas
	ctx ui.ContextImpl
}

// NewCanvasPair builds the CanvasPair pair. Everything the two versions draw
// with is allocated here; Via and Direct then allocate nothing.
func NewCanvasPair() *CanvasPair {
	m := fb.NewMono(W, H, fb.Pages)
	c := &CanvasPair{m: m}
	c.w = widget.NewCanvas(53, 53, func(p fb.Canvas) {
		draw.Knob(p, fb.Lit, 26, 26, 5, 10)
		draw.Outline(p, 0, 0, 53, 53, fb.Lit)
	})
	c.ctx = ui.NewContext(m, W, H, 30, 10)
	return c
}

// Via draws the widget.Canvas, whose Paint works in its own coordinates.
func (c *CanvasPair) Via() {
	c.m.Clear(fb.Dark)
	c.w.Draw(&c.ctx)
}

// Direct makes the same two calls with the offset added by hand.
func (c *CanvasPair) Direct() {
	c.m.Clear(fb.Dark)
	draw.Knob(c.m, fb.Lit, 30+26, 10+26, 5, 10)
	draw.Outline(c.m, 30, 10, 53, 53, fb.Lit)
}

// Frame returns the bytes the last run left in the frame, which the pair's test
// compares between Via and Direct and Sum folds into one number.
func (c *CanvasPair) Frame() []byte { return c.m.Bytes() }

// ---------------------------------------------------------------- knob

// Knob is draw.Knob on an fb.Canvas against the same drawing written on a
// *fb.Mono (SetPixel is a concrete call there).
type Knob struct {
	m *fb.Mono
	c fb.Canvas
}

// NewKnob builds the Knob pair. Everything the two versions draw with is
// allocated here; Via and Direct then allocate nothing.
func NewKnob() *Knob {
	m := fb.NewMono(W, H, fb.Pages)
	return &Knob{m: m, c: m}
}

// Via draws draw.Knob on an fb.Canvas.
func (k *Knob) Via() {
	k.m.Clear(fb.Dark)
	draw.Knob(k.c, fb.Lit, 36, 40, Level, Top)
}

// Direct draws the same knob on a *fb.Mono, where SetPixel is a concrete call.
func (k *Knob) Direct() {
	k.m.Clear(fb.Dark)
	knobDirect(k.m, fb.Lit, 36, 40, Level, Top)
}

// Frame returns the bytes the last run left in the frame, which the pair's test
// compares between Via and Direct and Sum folds into one number.
func (k *Knob) Frame() []byte { return k.m.Bytes() }

// knobDirect is draw.Knob for value <= top <= 10 on the concrete frame.
func knobDirect(m *fb.Mono, c color.RGBA, cx, cy int16, value, top int) {
	const r = 17
	for a := 0; a < 360; a += 3 {
		s, co := math.Sincos(float64(a) * math.Pi / 180)
		m.SetPixel(cx+int16(math.Round(co*r)), cy+int16(math.Round(s*r)), c)
	}
	for k := range 11 {
		s, co := math.Sincos((135 + 270*float64(k)/10) * math.Pi / 180)
		r1 := 22.0
		if k%5 == 0 {
			r1 = 20
		}
		for d := r1; d <= 25; d++ {
			m.SetPixel(cx+int16(math.Round(co*d)), cy+int16(math.Round(s*d)), c)
		}
	}
	base := min(top, 10)
	ang := 135 + 270*float64(value)/float64(max(base, 1))
	s, co := math.Sincos(ang * math.Pi / 180)
	for d := 2.0; d <= 15; d += 0.5 {
		x, y := cx+int16(math.Round(co*d)), cy+int16(math.Round(s*d))
		m.SetPixel(x, y, c)
		m.SetPixel(x+1, y, c)
	}
	m.SetPixel(cx, cy, c)
}

// ---------------------------------------------------------------- value page

// Page is valuepage.Page drawn through a context against the calls its Draw
// makes (knob, big digits, label, unit) written out with the page's numbers.
type Page struct {
	m    *fb.Mono
	ctx  ui.ContextImpl
	page *valuepage.Page
	num  [16]byte
}

// NewPage builds the Page pair. Everything the two versions draw with is
// allocated here; Via and Direct then allocate nothing.
func NewPage() *Page {
	m := fb.NewMono(W, H, fb.Pages)
	p := &Page{m: m, ctx: ui.NewContext(m, W, H, 0, 0)}
	p.page = valuepage.New(valuepage.Spec{
		Value: func() (int, int) { return Level, Top },
		Step:  func(int) bool { return false },
		Label: "LEVEL", Unit: "/10", Layout: valuepage.Compact,
	})
	return p
}

// Via draws the valuepage.Page through a context.
func (p *Page) Via() {
	p.m.Clear(fb.Dark)
	p.page.Draw(&p.ctx)
}

// Direct makes the calls the page's Draw makes (knob, big digits, label, unit),
// written out with the page's numbers.
func (p *Page) Direct() {
	p.m.Clear(fb.Dark)
	draw.Knob(p.m, fb.Lit, 36, 40, Level, Top)
	n := valuepage.IntFormat(p.num[:0], Level)
	draw.Digits5x7.Draw(p.m, 70, 16, 3, fb.Lit, n)
	ui.DrawText(p.m, ui.DefaultFont, 70, 58, "LEVEL", fb.Lit)
	ui.DrawText(p.m, ui.DefaultFont, 70, 46, "/10", fb.Lit)
}

// Frame returns the bytes the last run left in the frame, which the pair's test
// compares between Via and Direct and Sum folds into one number.
func (p *Page) Frame() []byte { return p.m.Bytes() }

// ---------------------------------------------------------------- label

// labelValues are what the label rows show: tenths of a degree, so every one is
// written as -12.3 C; negative, zero and a longer value among them.
var labelValues = [4]int32{-123, 0, 7, 2051}

// Label is widget.ValueLabel (a Format into its own buffer) against the label
// a program writes without it: strconv appends the digits into a buffer, the
// point and the unit are put by hand, and the text is drawn. 4 rows.
type Label struct {
	m      *fb.Mono
	th     *ui.Theme
	labels [4]*widget.ValueLabel
	ctx    [4]ui.ContextImpl
	buf    [16]byte
}

// NewLabel builds the Label pair. Everything the two versions draw with is
// allocated here; Via and Direct then allocate nothing.
func NewLabel() *Label {
	m := fb.NewMono(W, H, fb.Pages)
	l := &Label{m: m, th: &ui.Theme{Font: ui.DefaultFont, LineH: 12, FG: fb.Lit, BG: fb.Dark, Border: fb.Lit, Accent: fb.Lit, Dim: fb.Lit}}
	for i := range l.labels {
		v := labelValues[i]
		l.labels[i] = widget.NewValueLabel(l.th, 64, 12, widget.Format{Decimals: 1, Suffix: " C"}, func() int32 { return v })
		l.ctx[i] = ui.NewContext(m, 64, 12, 2, int16(i)*14)
	}
	return l
}

// Via draws the four widget.ValueLabel rows.
func (l *Label) Via() {
	l.m.Clear(fb.Dark)
	for i, w := range l.labels {
		w.Draw(&l.ctx[i])
	}
}

// Direct draws the same four rows: strconv appends the digits into a buffer, the
// point and the unit are put by hand.
func (l *Label) Direct() {
	l.m.Clear(fb.Dark)
	for i, v := range labelValues {
		b := l.buf[:0]
		u := int64(v)
		if v < 0 {
			b = append(b, '-')
			u = -u
		}
		b = strconv.AppendInt(b, u/10, 10)
		b = append(b, '.')
		b = strconv.AppendInt(b, u%10, 10)
		b = append(b, " C"...)
		ui.DrawTextBytes(l.m, l.th.Font, 2, int16(i)*14+l.th.LineH-3, b, fb.Lit)
	}
}

// Frame returns the bytes the last run left in the frame, which the pair's test
// compares between Via and Direct and Sum folds into one number.
func (l *Label) Frame() []byte { return l.m.Bytes() }

// ---------------------------------------------------------------- bar

// barMarks are the bars' low, high and value, over 0..100.
var barMarks = [4][3]int32{{20, 70, 50}, {0, 100, 100}, {33, 34, 29}, {10, 90, 0}}

// Bar is widget.ThresholdBar (selected, so each draws its frame twice and the
// edited mark full height) against the same drawing written out with the
// positions computed inline. 4 bars of 120 by 8.
type Bar struct {
	m    *fb.Mono
	bars [4]*widget.ThresholdBar[int32]
	ctx  [4]ui.ContextImpl
}

// NewBar builds the Bar pair. Everything the two versions draw with is allocated
// here; Via and Direct then allocate nothing.
func NewBar() *Bar {
	m := fb.NewMono(W, H, fb.Pages)
	b := &Bar{m: m}
	th := &ui.Theme{Font: ui.DefaultFont, LineH: 12, FG: fb.Lit, BG: fb.Dark, Border: fb.Lit, Accent: fb.Lit, Dim: fb.Lit}
	for i, k := range barMarks {
		lo, hi, v := k[0], k[1], k[2]
		b.bars[i] = widget.NewThresholdBar(th, 120, 8, 0, 100, 1, &lo, &hi, func() int32 { return v })
		b.bars[i].SetSelected(true)
		b.ctx[i] = ui.NewContext(m, 120, 8, 4, int16(i)*14)
	}
	return b
}

// Via draws the four widget.ThresholdBar widgets.
func (b *Bar) Via() {
	b.m.Clear(fb.Dark)
	for i, w := range b.bars {
		w.Draw(&b.ctx[i])
	}
}

func barX(v int32) int16 { return int16(float32(v) / 100 * 119) }

// Direct draws the same four bars written out, with the positions computed
// inline.
func (b *Bar) Direct() {
	b.m.Clear(fb.Dark)
	for i, k := range barMarks {
		x, y := int16(4), int16(i)*14
		ui.VLine(b.m, x, y+1, 6, fb.Lit)
		ui.VLine(b.m, x+119, y+1, 6, fb.Lit)
		ui.VLine(b.m, x+1, y, 8, fb.Lit)
		ui.VLine(b.m, x+118, y, 8, fb.Lit)
		ui.HLine(b.m, x, y+4, barX(k[2]), fb.Lit)
		ui.VLine(b.m, x+barX(k[0]), y, 8, fb.Lit) // the edited mark is the low one
		ui.VLine(b.m, x+barX(k[1]), y+2, 2, fb.Lit)
	}
}

// Frame returns the bytes the last run left in the frame, which the pair's test
// compares between Via and Direct and Sum folds into one number.
func (b *Bar) Frame() []byte { return b.m.Bytes() }

// ---------------------------------------------------------------- hold

// holdScript is the presses of the hold pair: button, press time and time held,
// in milliseconds, on three buttons; some short, some over 1 s, one over 5 s,
// one exactly on a boundary.
var holdScript = [...][3]uint32{
	{0, 100, 200}, {1, 500, 1500}, {2, 3000, 300}, {0, 5000, 6000},
	{1, 12000, 1000}, {2, 14000, 1001}, {0, 16000, 90},
}

const holdEnd = 20000

// Hold is gesture.HoldTiers against the same decoder written by hand on a
// Debouncer (the press time kept, the held time compared in a switch), driven
// by the script above polled every 5 ms (it ends with every button released, so
// a run leaves the decoder as a new one). The frame is the log of releases:
// button and tier of each, in order.
type Hold struct {
	tiers *gesture.HoldTiers
	deb   *gesture.Debouncer
	log   [16]byte
	n     int
}

// NewHold builds the Hold pair. Everything the two versions draw with is
// allocated here; Via and Direct then allocate nothing.
func NewHold() *Hold {
	return &Hold{
		tiers: gesture.NewHoldTiers(3, 10, 1000, 5000),
		deb:   gesture.NewDebouncer(3, 10),
	}
}

// level is the bit mask of the buttons the script holds down at now.
func level(now uint32) uint8 {
	var down uint8
	for _, e := range holdScript {
		if now >= e[1] && now < e[1]+e[2] {
			down |= 1 << e[0]
		}
	}
	return down
}

// Via runs the script through gesture.HoldTiers, polled every 5 ms.
func (h *Hold) Via() {
	h.n = 0
	h.log = [16]byte{}
	for now := uint32(0); now < holdEnd; now += 5 {
		if r, ok := h.tiers.Poll(level(now), now); ok && h.n < len(h.log) {
			h.log[h.n] = r.Button<<4 | r.Tier + 1
			h.n++
		}
	}
}

// Direct runs the script through the same decoder written by hand on a
// Debouncer.
func (h *Hold) Direct() {
	h.n = 0
	h.log = [16]byte{}
	var downAt [3]uint32
	for now := uint32(0); now < holdEnd; now += 5 {
		e, ok := h.deb.Poll(level(now), now)
		if !ok {
			continue
		}
		if e.Pressed {
			downAt[e.Button] = e.AtMs
			continue
		}
		held := e.AtMs - downAt[e.Button]
		tier := uint8(0)
		switch {
		case held > 5000:
			tier = 2
		case held > 1000:
			tier = 1
		}
		if h.n < len(h.log) {
			h.log[h.n] = e.Button<<4 | tier + 1
			h.n++
		}
	}
}

// Frame returns the log of releases (the button and the tier of each, in order),
// which the pair's test compares between Via and Direct.
func (h *Hold) Frame() []byte { return h.log[:] }

// ---------------------------------------------------------------- banded

// Banded is fb.PaintPages (a one-page scratch, the screen drawn eight times)
// against one full frame drawn once, for a panel with no frame buffer of its
// own. It trades time for RAM: a 128-byte scratch against a 1,024-byte frame.
type Banded struct {
	full    *fb.Mono
	scratch *fb.Mono
	out     [W * H / 8]byte
}

type pageSink struct{ out *[W * H / 8]byte }

func (s pageSink) WritePage(page int, data []byte) error {
	copy(s.out[page*W:(page+1)*W], data)
	return nil
}

// NewBanded makes both variants' state, for a test that runs both.
func NewBanded() *Banded {
	b := NewBandedVia()
	b.full = fb.NewMono(W, H, fb.Pages)
	return b
}

// NewBandedVia makes only what Via needs: the one-page scratch.
func NewBandedVia() *Banded {
	return &Banded{scratch: fb.NewMono(W, H, fb.Pages, fb.WithBand(0, 8))}
}

// NewBandedDirect makes only what Direct needs: the full frame.
func NewBandedDirect() *Banded { return &Banded{full: fb.NewMono(W, H, fb.Pages)} }

func (b *Banded) scene(c fb.Canvas) {
	for i := range 24 {
		x, y, w, h := rect(i)
		c.Fill(x, y, w, h, fb.Lit)
	}
	draw.Outline(c, 0, 0, W, H, fb.Lit)
}

// Via paints the panel one page at a time into the page sink.
func (b *Banded) Via() {
	_ = fb.PaintPages(pageSink{&b.out}, b.scratch, W, H, b.scene)
}

// Direct draws the whole frame once and copies its bytes to the sink.
func (b *Banded) Direct() {
	b.full.Clear(fb.Dark)
	b.scene(b.full)
	copy(b.out[:], b.full.Bytes())
}

// Frame returns the bytes the last run left in the frame, which the pair's test
// compares between Via and Direct and Sum folds into one number.
func (b *Banded) Frame() []byte { return b.out[:] }

// ---------------------------------------------------------------- gauge

// gaugeCases are the gauges' value, min and max: the empty and the full bar, a
// value in the middle, a range that starts below zero, and (the last) a
// vertical one.
var gaugeCases = [4][3]int16{{0, 0, 100}, {100, 0, 100}, {37, 0, 100}, {-20, -50, 50}}

// gaugeBox is where gauge i is drawn and how big it is: three horizontal bars
// of 100 by 8 and one vertical of 8 by 50.
func gaugeBox(i int) (x, y int16, w, h uint16) {
	if i == 3 {
		return 112, 2, 8, 50
	}
	return 2, int16(i) * 10, 100, 8
}

// Gauge is the generic widget.Gauge[int16] (a type the compiler stencils its
// own copy of) against the same bars written out for int16 with the
// position worked out inline. 3 horizontal gauges and 1 vertical.
type Gauge struct {
	m      *fb.Mono
	vals   [4]int16 // what the gauges point at
	gauges [4]*widget.Gauge[int16]
	ctx    [4]ui.ContextImpl
}

func newGauges[T widget.Number](m *fb.Mono, vals *[4]T, g *[4]*widget.Gauge[T], ctx *[4]ui.ContextImpl) {
	for i, c := range gaugeCases {
		vals[i] = T(c[0])
		x, y, w, h := gaugeBox(i)
		g[i] = widget.NewGauge(w, h, &vals[i], T(c[1]), T(c[2]), fb.Lit, fb.Dark)
		ctx[i] = ui.NewContext(m, w, h, x, y)
	}
}

// NewGauge builds the Gauge pair. Everything the two versions draw with is
// allocated here; Via and Direct then allocate nothing.
func NewGauge() *Gauge {
	m := fb.NewMono(W, H, fb.Pages)
	g := &Gauge{m: m}
	newGauges(m, &g.vals, &g.gauges, &g.ctx)
	return g
}

// Via draws the four widget.Gauge[int16] gauges.
func (g *Gauge) Via() {
	g.m.Clear(fb.Dark)
	for i, w := range g.gauges {
		w.Draw(&g.ctx[i])
	}
}

// gaugeFill is widget.position for an int16 written out: the part of span the
// value falls on between lo and hi, rounded down.
func gaugeFill(lo, hi, v int16, span int16) int16 {
	if span <= 0 {
		return 0
	}
	if v <= lo {
		return 0
	}
	if v >= hi {
		return span
	}
	return int16(float32(uint32(v)-uint32(lo)) / float32(uint32(hi)-uint32(lo)) * float32(span))
}

// Direct draws the same bars written out for int16, with the position worked out
// inline.
func (g *Gauge) Direct() {
	g.m.Clear(fb.Dark)
	for i, c := range gaugeCases {
		x, y, w, h := gaugeBox(i)
		v := min(max(c[0], c[1]), c[2])
		if i == 3 {
			fill := gaugeFill(c[1], c[2], v, int16(h)-2)
			ui.FillRect(g.m, x, y, int16(w), int16(h), fb.Dark)
			ui.FillRect(g.m, x+1, y+int16(h)-1-fill, int16(w)-2, fill, fb.Lit)
			continue
		}
		fill := gaugeFill(c[1], c[2], v, int16(w)-2)
		ui.FillRect(g.m, x, y, int16(w), int16(h), fb.Dark)
		ui.FillRect(g.m, x+1, y+1, fill, int16(h)-2, fb.Lit)
	}
}

// Frame returns the bytes the last run left in the frame, which the pair's test
// compares between Via and Direct and Sum folds into one number.
func (g *Gauge) Frame() []byte { return g.m.Bytes() }

// Gauge2 is the Gauge pair's via side plus the same four gauges over a second
// value type, uint8: its size program less gauge_via's is what each further
// type a program uses the generic gauge with costs in flash (the compiler
// stencils one copy per type). It is a size probe, not a pair: it has no direct
// version, and its frame is the first gauges' with the second type's drawn over
// them at the same boxes.
type Gauge2 struct {
	Gauge
	small  [4]*widget.Gauge[uint8]
	smallV [4]uint8
	ctx2   [4]ui.ContextImpl
}

// NewGauge2 builds the Gauge2 size probe: the Gauge pair's via side plus the
// same four gauges over uint8. Everything it draws with is allocated here.
func NewGauge2() *Gauge2 {
	g := &Gauge2{}
	g.m = fb.NewMono(W, H, fb.Pages)
	newGauges(g.m, &g.vals, &g.gauges, &g.ctx)
	var cases [4]uint8
	for i, c := range gaugeCases {
		if c[1] < 0 { // uint8 has no negative range: shift it up
			cases[i] = uint8(c[0] + 50)
		} else {
			cases[i] = uint8(c[0])
		}
	}
	for i, c := range gaugeCases {
		x, y, w, h := gaugeBox(i)
		lo, hi := uint8(c[1]), uint8(c[2])
		if c[1] < 0 {
			lo, hi = 0, uint8(c[2]-c[1])
		}
		g.smallV[i] = cases[i]
		g.small[i] = widget.NewGauge(w, h, &g.smallV[i], lo, hi, fb.Lit, fb.Dark)
		g.ctx2[i] = ui.NewContext(g.m, w, h, x, y)
	}
	return g
}

// Via draws the int16 gauges, then the uint8 ones over them.
func (g *Gauge2) Via() {
	g.Gauge.Via()
	for i, w := range g.small {
		w.Draw(&g.ctx2[i])
	}
}

// ---------------------------------------------------------------- nav

// navOp is one input of the nav pair's script: a button press.
type navOp byte

const (
	navNext navOp = iota
	navEnter
	navBack
)

// navMain walks two pages of two buttons each: focus the first page, enter it,
// move to its second button, back out of it, move to the second page, enter it
// and move to its second button. navReset backs out of everything, so each run
// starts from the same place. The frame is drawn between the two.
var (
	navMain  = [...]navOp{navNext, navEnter, navNext, navBack, navBack, navNext, navEnter, navNext}
	navReset = [...]navOp{navBack, navBack, navBack}
)

// Nav is ui.Navigator over two container.Base pages of two buttons (the
// Navigable the navigator moves in) against the same moves written out with an
// index per level and a switch. Both read the same script of presses and draw
// the same four buttons in the same places; the selection shows on the button
// that has it. The navigator is the only thing that differs.
type Nav struct {
	m   *fb.Mono
	btn [4]*widget.Button
	ctx [4]ui.ContextImpl
	nav *ui.Navigator
	// the direct version's state: depth 1 is the page chooser, 2 is inside a page
	depth  int
	root   int
	page   [2]int
	active [3]bool // the chooser and the two pages
}

// NewNav builds the Nav pair. Everything the two versions draw with is allocated
// here; Via and Direct then allocate nothing.
func NewNav() *Nav {
	m := fb.NewMono(W, H, fb.Pages)
	th := &ui.Theme{Font: ui.DefaultFont, LineH: 12, FG: fb.Lit, BG: fb.Dark, Border: fb.Lit, Accent: fb.Lit, Dim: fb.Lit}
	n := &Nav{m: m, depth: 1, root: -1, page: [2]int{-1, -1}}
	labels := [4]string{"A1", "A2", "B1", "B2"}
	for i := range n.btn {
		n.btn[i] = widget.NewButton(56, 16, th, labels[i], nil)
		n.ctx[i] = ui.NewContext(m, 56, 16, int16(2+(i/2)*62), int16(2+(i%2)*20))
	}
	pageA := container.New[ui.Widget](56, 40, container.WithLayout[ui.Widget](layout.VList(0)), container.WithChildren[ui.Widget](n.btn[0], n.btn[1]))
	pageB := container.New[ui.Widget](56, 40, container.WithLayout[ui.Widget](layout.VList(0)), container.WithChildren[ui.Widget](n.btn[2], n.btn[3]))
	root := container.New[ui.Widget](120, 40, container.WithLayout[ui.Widget](layout.HList(0)), container.WithChildren[ui.Widget](pageA, pageB))
	n.nav = ui.NewNavigator(root)
	return n
}

// press sends one press to the navigator.
func (n *Nav) press(op navOp) {
	switch op {
	case navNext:
		n.nav.Next()
	case navEnter:
		n.nav.Enter()
	case navBack:
		n.nav.Back()
	}
}

// pressDirect does what the navigator does for one press on this tree, with an
// index per level: the chooser's, and the one of the page it is in.
func (n *Nav) pressDirect(op navOp) {
	switch op {
	case navNext:
		if n.depth == 1 {
			if n.root < 1 {
				n.root++
			}
		} else if n.page[n.root] < 1 {
			n.page[n.root]++
		}
	case navEnter:
		if n.depth == 1 {
			if n.root < 0 {
				n.root = 0
			}
			n.active[0] = true
			n.depth = 2
			if n.page[n.root] < 0 {
				n.page[n.root] = 0
			}
			n.active[1+n.root] = true
		} else {
			n.active[1+n.root] = true
		}
	case navBack:
		if n.depth == 2 {
			was := n.active[1+n.root]
			n.active[1+n.root] = false
			n.page[n.root] = -1
			if !was {
				n.depth = 1
			}
		} else {
			n.active[0] = false
			n.root = -1
		}
	}
}

func (n *Nav) draw(direct bool) {
	if direct {
		for i, b := range n.btn {
			b.SetSelected(n.page[i/2] == i%2)
		}
	}
	n.m.Clear(fb.Dark)
	for i, b := range n.btn {
		b.Draw(&n.ctx[i])
	}
}

// Via presses the script on the navigator, draws, and presses the reset.
func (n *Nav) Via() {
	for _, op := range navMain {
		n.press(op)
	}
	n.draw(false)
	for _, op := range navReset {
		n.press(op)
	}
}

// Direct does the same with the hand-written presses.
func (n *Nav) Direct() {
	for _, op := range navMain {
		n.pressDirect(op)
	}
	n.draw(true)
	for _, op := range navReset {
		n.pressDirect(op)
	}
}

// Frame returns the bytes the last run left in the frame, which the pair's test
// compares between Via and Direct and Sum folds into one number.
func (n *Nav) Frame() []byte { return n.m.Bytes() }

// ---------------------------------------------------------------- list

// listRows is how many rows the list pair has: six, with a window of four, so a
// scroll moves the window.
const listRows = 6

var listLabels = [listRows]string{"Volume", "Tone", "Mix", "Delay", "Reverb", "About"}

// listScrolls is how many NEXT presses the scroll takes: the cursor goes down
// three rows and the window, which keeps one row above it, moves two.
const listScrolls = 3

// List is list.List of six rows (five showing an int, one static) in a window of
// four rows, drawn and then scrolled by three NEXT presses and drawn again,
// against the same rows held in a slice and drawn by hand: the label and the
// value in the same places, the cursor row inverted, and the scrollbar.
type List struct {
	m    *fb.Mono
	ctx  ui.ContextImpl
	th   *ui.Theme
	list *list.List
	vals [listRows]int
	buf  [24]byte
	// the direct version's state
	idx, top int
}

// NewList builds the List pair. Everything the two versions draw with is
// allocated here; Via and Direct then allocate nothing.
func NewList() *List {
	m := fb.NewMono(W, H, fb.Pages)
	l := &List{m: m, th: buttonTheme(), ctx: ui.NewContext(m, W, H, 0, 0)}
	rows := make([]*list.Row, listRows)
	for i := range rows {
		l.vals[i] = (i + 1) * 17
		if i == listRows-1 {
			rows[i] = &list.Row{Label: listLabels[i], Static: true}
			continue
		}
		rows[i] = &list.Row{Label: listLabels[i], Static: true, Value: list.IntValue(&l.vals[i])}
	}
	l.list = list.New(l.th, list.DefaultMetrics(W, H), list.Title{}, rows...)
	return l
}

// Via draws the list at the top, scrolls it, and draws it again; then it puts the
// cursor back, so every run starts at the top.
func (l *List) Via() {
	l.m.Clear(fb.Dark)
	l.list.Draw(&l.ctx)
	for range listScrolls {
		l.list.Interact(ui.NEXT)
	}
	l.m.Clear(fb.Dark)
	l.list.Draw(&l.ctx)
	l.list.Reset()
}

// Direct does the same with the rows in a slice and the cursor and window kept in
// two ints, using the primitives the list draws with.
func (l *List) Direct() {
	l.m.Clear(fb.Dark)
	l.drawDirect()
	for range listScrolls {
		l.nextDirect()
	}
	l.m.Clear(fb.Dark)
	l.drawDirect()
	l.idx, l.top = 0, 0
}

// nextDirect moves the cursor down one row, stopping at the last, and the window
// with it, keeping one row above the cursor.
func (l *List) nextDirect() {
	if l.idx+1 < listRows {
		l.idx++
		l.top = min(max(l.idx-1, 0), listRows-4)
	}
}

func (l *List) drawDirect() {
	th := l.th
	for i := l.top; i < min(l.top+4, listRows); i++ {
		y := int16(i-l.top) * 16
		ui.DrawText(l.m, th.Font, 5, y+12, listLabels[i], th.FG)
		if i != listRows-1 {
			v := strconv.AppendInt(l.buf[:0], int64(l.vals[i]), 10)
			ui.DrawTextBytes(l.m, th.Font, W-9-ui.TextWidthBytes(th.Font, v), y+12, v, th.FG)
		}
		if i == l.idx {
			draw.Invert(l.m, 0, y, W-4, 16)
		}
	}
	draw.Scrollbar(l.m, draw.ScrollbarStyle{X: W - 3, Height: H}, th.FG, listRows, l.top, 4)
}

// Frame returns the bytes the last run left in the frame, which the pair's test
// compares between Via and Direct and Sum folds into one number.
func (l *List) Frame() []byte { return l.m.Bytes() }

// ---------------------------------------------------------------- input

// inputEv is one event of the input pair's script: a reading of the encoder's two
// phases, or a button gesture.
type inputEv struct {
	press bool
	a, b  bool         // the phases
	kind  gesture.Kind // the gesture
}

// The script turns the encoder three detents clockwise (a detent is the cycle of
// states 00, 01, 11, 10, 00), presses short (mark), presses long (clear the
// marks), turns one detent back, presses short, bounces between two states
// and loses an edge (neither counts), turns one detent on, presses short and double clicks (which
// does nothing). It ends with two cells marked and the cursor on the fourth.
var inputScript = [...]inputEv{
	{a: false, b: true},
	{a: true, b: true},
	{a: true, b: false},
	{a: false, b: false},
	{a: false, b: true},
	{a: true, b: true},
	{a: true, b: false},
	{a: false, b: false},
	{a: false, b: true},
	{a: true, b: true},
	{a: true, b: false},
	{a: false, b: false},
	{press: true, kind: gesture.Short},
	{press: true, kind: gesture.Long},
	{a: true, b: false},
	{a: true, b: true},
	{a: false, b: true},
	{a: false, b: false},
	{press: true, kind: gesture.Short},
	{a: false, b: true},
	{a: false, b: false},
	{a: false, b: true},
	{a: true, b: true},
	{a: false, b: false},
	{a: false, b: true},
	{a: true, b: true},
	{a: true, b: false},
	{a: false, b: false},
	{press: true, kind: gesture.Short},
	{press: true, kind: gesture.Double},
}

// inputCells is how many cells the screen has.
const inputCells = 6

// Input is input.Encoder and input.Map (the menu's) turning a script of encoder
// readings and button gestures into commands, against the same decoding and
// mapping written out: a table of the transitions between the phase states, the
// count of them in a cycle, and a switch over the gesture. Both apply the
// commands the same way to six cells (NEXT and PREV move the cursor, ENTER
// marks the cell, BACK clears the marks) and draw them.
type Input struct {
	m      *fb.Mono
	enc    input.Encoder
	keymap input.Map
	// the direct decoder's state: the place in the Gray cycle and the count
	last int8
	acc  int
	// what the commands act on
	sel   int
	marks [inputCells]bool
}

// NewInput builds the Input pair. Everything the two versions draw with is
// allocated here; Via and Direct then allocate nothing.
func NewInput() *Input {
	return &Input{m: fb.NewMono(W, H, fb.Pages), keymap: input.Menu}
}

// transition is the change of place in the Gray cycle (0, 1, 3, 2) that moving from
// the state at the row to the state at the column makes: +1 for a step on, -1 for a step
// back, 0 for none or for a jump of two.
var transition = [16]int8{
	0, 1, 0, -1,
	-1, 0, 1, 0,
	0, -1, 0, 1,
	1, 0, -1, 0,
}

// place is the place of a state (a<<1 | b) in the Gray cycle.
var place = [4]int8{0, 1, 3, 2}

func (n *Input) apply(cmd ui.UserCommand) {
	switch cmd {
	case ui.NEXT:
		n.sel = min(n.sel+1, inputCells-1)
	case ui.PREV:
		n.sel = max(n.sel-1, 0)
	case ui.ENTER:
		n.marks[n.sel] = !n.marks[n.sel]
	case ui.BACK:
		n.marks = [inputCells]bool{}
	}
}

func (n *Input) reset() {
	n.sel = 0
	n.marks = [inputCells]bool{}
}

func (n *Input) draw() {
	n.m.Clear(fb.Dark)
	for i := range inputCells {
		x := int16(2 + i*20)
		ui.StrokeRect(n.m, x, 10, 16, 12, fb.Lit)
		if n.marks[i] {
			ui.FillRect(n.m, x+2, 12, 12, 8, fb.Lit)
		}
		if i == n.sel {
			ui.FillRect(n.m, x, 26, 16, 3, fb.Lit)
		}
	}
}

// cmdVia is the command input.Encoder and input.Map make of one event.
func (n *Input) cmdVia(ev inputEv) ui.UserCommand {
	if ev.press {
		return n.keymap.Gesture(gesture.Gesture{Kind: ev.kind})
	}
	return n.keymap.Detent(n.enc.Update(ev.a, ev.b))
}

// cmdDirect is the command the written-out decoding and mapping make of it.
func (n *Input) cmdDirect(ev inputEv) ui.UserCommand {
	if ev.press {
		switch ev.kind {
		case gesture.Short:
			return ui.ENTER
		case gesture.Long:
			return ui.BACK
		}
		return ui.IDLE
	}
	state := 0
	if ev.a {
		state |= 2
	}
	if ev.b {
		state |= 1
	}
	p := place[state]
	n.acc += int(transition[n.last*4+p])
	n.last = p
	switch {
	case n.acc >= 4:
		n.acc = 0
		return ui.NEXT
	case n.acc <= -4:
		n.acc = 0
		return ui.PREV
	case p == 0:
		n.acc = 0
	}
	return ui.IDLE
}

// Via runs the script through input.Encoder and input.Map, and draws.
func (n *Input) Via() {
	n.reset()
	for _, ev := range inputScript {
		n.apply(n.cmdVia(ev))
	}
	n.draw()
}

// Direct runs the same script with the decoding and the mapping written out.
func (n *Input) Direct() {
	n.reset()
	for _, ev := range inputScript {
		n.apply(n.cmdDirect(ev))
	}
	n.draw()
}

// Frame returns the bytes the last run left in the frame, which the pair's test
// compares between Via and Direct and Sum folds into one number.
func (n *Input) Frame() []byte { return n.m.Bytes() }

// ---------------------------------------------------------------- edit

// editStart is what each editor starts bound to; the range is 0 to 10 and a step is 1.
const editStart = 5

// Edit is widget.InteractiveGauge, InteractiveLabel and InteractiveMultiGauge
// running one script (select, UP, UP, ENTER: commit; select, UP, ESC: revert; UP
// on the deselected widget) against the same editing written out: a pending
// value clamped to the range, a commit, a revert. Both leave the committed values
// at 7 and draw them as three bars.
type Edit struct {
	m      *fb.Mono
	vals   [3]int16
	multi  []int16
	gauge  *widget.InteractiveGauge[int16]
	label  *widget.InteractiveLabel[int16]
	mgauge *widget.InteractiveMultiGauge[int16]
}

// NewEdit builds the Edit pair. Everything the two versions draw with is
// allocated here; Via and Direct then allocate nothing.
func NewEdit() *Edit {
	e := &Edit{m: fb.NewMono(W, H, fb.Pages), multi: make([]int16, 1)}
	e.gauge = widget.NewInteractiveGauge(40, 8, widget.WithValue(&e.vals[0]), widget.WithRange[int16](0, 10))
	e.label = widget.NewInteractiveLabel(40, 8, widget.WithValue(&e.vals[1]), widget.WithRange[int16](0, 10))
	e.mgauge = widget.NewInteractiveMultiGauge(40, 8, widget.WithValues(&e.multi), widget.WithRange[int16](0, 10))
	return e
}

func (e *Edit) draw(vals [3]int16) {
	e.m.Clear(fb.Dark)
	for i, v := range vals {
		ui.FillRect(e.m, 2, int16(4+i*12), v*10, 8, fb.Lit)
	}
}

// editScript drives one widget through the script.
func editScript(w interface {
	SetSelected(bool)
	Interact(ui.UserCommand) bool
}) {
	w.SetSelected(true)
	w.Interact(ui.UP)
	w.Interact(ui.UP)
	w.Interact(ui.ENTER)
	w.SetSelected(true)
	w.Interact(ui.UP)
	w.Interact(ui.ESC)
	w.Interact(ui.UP)
}

// Via runs the script on widget.InteractiveGauge, InteractiveLabel and
// InteractiveMultiGauge, and draws the three.
func (e *Edit) Via() {
	e.vals = [3]int16{editStart, editStart, editStart}
	e.multi[0] = editStart
	e.gauge.SetSelected(false)
	e.label.SetSelected(false)
	e.mgauge.SetSelected(false)
	editScript(e.gauge)
	editScript(e.label)
	editScript(e.mgauge)
	e.draw([3]int16{e.vals[0], e.vals[1], e.multi[0]})
}

// handEdit is an editor written out: the committed value, the pending one and
// whether an edit is open.
type handEdit struct {
	v, pending int16
	editing    bool
}

func (h *handEdit) begin() { h.pending, h.editing = h.v, true }
func (h *handEdit) up() {
	if h.editing {
		h.pending = min(max(h.pending+1, 0), 10)
	}
}
func (h *handEdit) enter() { h.v, h.editing = h.pending, false }
func (h *handEdit) esc()   { h.pending, h.editing = h.v, false }

// Direct is the script on three hand-written editors.
func (e *Edit) Direct() {
	var vals [3]int16
	for i := range vals {
		h := handEdit{v: editStart}
		h.begin()
		h.up()
		h.up()
		h.enter()
		h.begin()
		h.up()
		h.esc()
		h.up()
		vals[i] = h.v
	}
	e.draw(vals)
}

// Frame returns the bytes the last run left in the frame, which the pair's test
// compares between Via and Direct and Sum folds into one number.
func (e *Edit) Frame() []byte { return e.m.Bytes() }

// ---------------------------------------------------------------- icon

// The icons are two 8 by 8 PNGs (a red square with a white diagonal, a blue one
// with a yellow border), written out so the pair links no encoder.
const (
	iconSide = 8
	iconA    = "\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\b\x00\x00\x00\b\b\x02\x00\x00\x00Km)\xdc\x00\x00\x006IDATx\x9cl\xc9A\n\x00 \b\x05\u046ft\xff+O\bI\x9a\xcdB\u0477\x00\x99i\xe4\xf1\x85<o\x1e\xe3g~\xf6\xb0\x84a\x05\xbau(f\xbc\"I\x82=\x00\x1f\xec\x12\x0e\xb2\x02\xdd\xe9\x00\x00\x00\x00IEND\xaeB`\x82"
	iconB    = "\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\b\x00\x00\x00\b\b\x02\x00\x00\x00Km)\xdc\x00\x00\x00$IDATx\x9cb\xf9\xff\x9f\x01+`a```dD\x97\xfc\xff\x9f\x91\t\xc6F\a\xf4\x90`\xc4\xe5\\\xc0\x00\x9f(\a\x10\xd2\\3\xae\x00\x00\x00\x00IEND\xaeB`\x82"
)

// Icons is two widget.Icons and a widget.InteractiveIcon of the same two images,
// drawn in a row on an RGB565 frame (the first two show one image each; the
// interactive one is drawn on the first image, pressed UP, and drawn again on the
// second), against the same pixels decoded at setup and blitted by hand.
type Icons struct {
	m     *fb.RGB565
	bytes []byte
	icon  [2]*widget.Icon
	inter *widget.InteractiveIcon
	index int
	ctx   [4]ui.ContextImpl
	pix   [2][]uint16 // the direct version's decoded images
}

// NewIcons builds the Icons pair. Everything the two versions draw with is
// allocated here (the widget.Icons decode their PNGs when the image is set);
// Via and Direct then allocate nothing, from the first run on.
func NewIcons() *Icons {
	n := 4 * iconSide
	ic := &Icons{m: fb.NewRGB565(int16(n), iconSide, make([]uint16, n*iconSide), nil), bytes: make([]byte, 2*n*iconSide)}
	images := [2]string{iconA, iconB}
	for i, img := range images {
		ic.icon[i] = widget.NewIcon(iconSide, iconSide, nil)
		ic.icon[i].SetImage(img)
		ic.pix[i] = make([]uint16, iconSide*iconSide)
		if err := png.Decode(ic.pix[i], iconSide, iconSide, img); err != nil {
			panic(err)
		}
	}
	ic.inter = widget.NewInteractiveIcon(iconSide, iconSide, images[:], widget.WithIconIndex(&ic.index))
	for i := range ic.ctx {
		ic.ctx[i] = ui.NewContext(ic.m, uint16(n), iconSide, int16(i)*iconSide, 0)
	}
	return ic
}

// Via draws the two widget.Icons and the widget.InteractiveIcon before and after
// an UP.
func (ic *Icons) Via() {
	ic.m.FillScreen(color.RGBA{})
	ic.icon[0].Draw(&ic.ctx[0])
	ic.icon[1].Draw(&ic.ctx[1])
	ic.index = 0
	ic.inter.Interact(ui.ESC) // shows the index again
	ic.inter.Draw(&ic.ctx[2])
	ic.inter.Interact(ui.UP)
	ic.inter.Draw(&ic.ctx[3])
}

// Direct blits the decoded images at the same four positions.
func (ic *Icons) Direct() {
	ic.m.FillScreen(color.RGBA{})
	for i, p := range [4]int{0, 1, 0, 1} {
		_ = ic.m.DrawRGBBitmap(int16(i)*iconSide, 0, ic.pix[p], iconSide, iconSide)
	}
}

// Frame returns the bytes the last run left in the frame, which the pair's test
// compares between Via and Direct and Sum folds into one number.
func (ic *Icons) Frame() []byte {
	for i, p := range ic.m.Pix {
		ic.bytes[2*i], ic.bytes[2*i+1] = byte(p>>8), byte(p)
	}
	return ic.bytes
}

// ---------------------------------------------------------------- rgb565

// RGB565 frame and widget of the rgb565 pair: a 48 by 32 frame, with a 40 by 28
// widget at (4, 2).
const (
	rgbW, rgbH   = 48, 32
	rgbX, rgbY   = 4, 2
	rgbBW, rgbBH = 40, 28
)

// The colours of the pair: low bits set in every channel, so that a conversion
// to RGB565 that keeps the wrong bits shows in the frame.
var (
	rgbBG    = color.RGBA{0x07, 0x0b, 0x0f, 255}
	rgbPanel = color.RGBA{0x12, 0x35, 0x5b, 255}
	rgbBar   = color.RGBA{0xe7, 0x4d, 0x23, 255}
	rgbWide  = color.RGBA{0x2d, 0xc6, 0x47, 255}
	rgbDot   = color.RGBA{0xf3, 0xe9, 0x5d, 255}
)

// RGB565Pair is a widget.Canvas painting into an fb.RGB565 (a screen fill, three
// rectangles, one of them wider than the widget, and a run of pixels) against the
// same pixels written into a plain []uint16 with no fb call: the colours are
// converted once at setup by a copy of the conversion, and the rectangles and
// pixels are written by hand, clipped to the widget as the canvas clips them.
// The frame is the slice both versions write, so the pair's test compares them.
type RGB565Pair struct {
	m     *fb.RGB565
	pix   []uint16
	bytes []byte
	w     *widget.Canvas
	ctx   ui.ContextImpl
	c     [5]uint16 // the direct version's colours, converted at setup
}

// NewRGB565Direct builds what Direct needs and nothing of fb: the frame's slice,
// its bytes and the converted colours. The direct size program calls it, so that
// it links no fb.RGB565 code (a constructor that made the widget would link
// RGB565's methods into both programs and the pair would not see them change).
func NewRGB565Direct() *RGB565Pair {
	pix := make([]uint16, rgbW*rgbH)
	r := &RGB565Pair{pix: pix, bytes: make([]byte, 2*len(pix))}
	for i, c := range [5]color.RGBA{rgbBG, rgbPanel, rgbBar, rgbWide, rgbDot} {
		r.c[i] = uint16(c.R&0xF8)<<8 | uint16(c.G&0xFC)<<3 | uint16(c.B)>>3
	}
	return r
}

// NewRGB565Pair builds the RGB565Pair pair: NewRGB565Direct and then the
// fb.RGB565 over the same slice, the widget and its context. Everything the two
// versions draw with is allocated here; Via and Direct then allocate nothing.
func NewRGB565Pair() *RGB565Pair {
	r := NewRGB565Direct()
	r.m = fb.NewRGB565(rgbW, rgbH, r.pix, nil)
	r.w = widget.NewCanvas(rgbBW, rgbBH, func(p fb.Canvas) {
		p.Fill(0, 0, rgbBW, rgbBH, rgbPanel)
		p.Fill(3, 3, 34, 6, rgbBar)
		p.Fill(30, 12, 20, 8, rgbWide) // 10 columns past the widget's right edge
		for i := range 24 {
			p.SetPixel(int16(2+i), int16(10+i*3/4), rgbDot)
		}
	})
	r.ctx = ui.NewContext(r.m, rgbW, rgbH, rgbX, rgbY)
	return r
}

// Via fills the frame and draws the widget.Canvas into the fb.RGB565.
func (r *RGB565Pair) Via() {
	r.m.FillScreen(rgbBG)
	r.w.Draw(&r.ctx)
}

// Direct writes the same pixels into the slice by hand.
func (r *RGB565Pair) Direct() {
	for i := range r.pix {
		r.pix[i] = r.c[0]
	}
	r.fill(0, 0, rgbBW, rgbBH, r.c[1])
	r.fill(3, 3, 34, 6, r.c[2])
	r.fill(30, 12, 20, 8, r.c[3])
	for i := range 24 {
		x, y := 2+i, 10+i*3/4
		r.pix[(rgbY+y)*rgbW+rgbX+x] = r.c[4]
	}
}

// fill writes a w by h rectangle at (x, y) of the widget, clipped to the widget.
func (r *RGB565Pair) fill(x, y, w, h int, v uint16) {
	for j := y; j < min(y+h, rgbBH); j++ {
		row := r.pix[(rgbY+j)*rgbW+rgbX:]
		for i := x; i < min(x+w, rgbBW); i++ {
			row[i] = v
		}
	}
}

// Frame returns the bytes the last run left in the frame, which the pair's test
// compares between Via and Direct and Sum folds into one number.
func (r *RGB565Pair) Frame() []byte {
	for i, p := range r.pix {
		r.bytes[2*i], r.bytes[2*i+1] = byte(p>>8), byte(p)
	}
	return r.bytes
}

// ---------------------------------------------------------------- scope

// The frame of the scope pair: four widgets of the scope family on a 96 by 48
// RGB565 frame.
const (
	sceneW, sceneH = 96, 48
	sceneSamples   = 60
	sceneCols      = 40
)

// sceneTheme gives every colour the four widgets read its own value.
func sceneTheme() *ui.Theme {
	return &ui.Theme{BG: color.RGBA{0x08, 0x0c, 0x12, 255}, FG: color.RGBA{0xe8, 0xe8, 0xe0, 255}, Dim: color.RGBA{0x2a, 0x30, 0x3c, 255},
		Border: color.RGBA{0x46, 0x4e, 0x62, 255}, Ok: color.RGBA{0x3c, 0xc8, 0x78, 255}, Warn: color.RGBA{0xe6, 0xb4, 0x32, 255},
		Bad: color.RGBA{0xe0, 0x46, 0x3c, 255}, Accent: color.RGBA{0x50, 0x96, 0xf0, 255}}
}

// ScopePair is a widget.Scope, a widget.StatBand with a tolerance zone, a
// widget.Ring and two widget.Separators drawn on an RGB565 frame against the
// same pixels replayed from a table of rectangles (scope_table.go), which
// links none of the four widgets. The table is what the widgets draw, in order;
// TestPairsDrawTheSameBytes fails when a widget draws something else, so a
// change in what one of them draws means regenerating the table (the header of
// scope_table.go says how).
type ScopePair struct {
	m     *fb.RGB565
	pix   []uint16
	bytes []byte

	scope *widget.Scope
	band  *widget.StatBand
	ring  *widget.Ring[int]
	hsep  *widget.Separator
	vsep  *widget.Separator
	ctx   [5]ui.ContextImpl
	level int
}

// newScopeFrame makes the frame both versions draw into.
func newScopeFrame() *ScopePair {
	pix := make([]uint16, sceneW*sceneH)
	return &ScopePair{pix: pix, bytes: make([]byte, 2*len(pix)), m: fb.NewRGB565(sceneW, sceneH, pix, nil)}
}

// NewScopeDirect builds what Direct needs: the frame, and no widget (a
// constructor that made the widgets would link their code into the direct
// size program too).
func NewScopeDirect() *ScopePair { return newScopeFrame() }

// NewScopePair builds the ScopePair pair: the frame and the four widgets at
// their places. Everything the two versions draw with is allocated here; Via
// and Direct then allocate nothing.
func NewScopePair() *ScopePair {
	p := newScopeFrame()
	th := sceneTheme()
	p.scope = widget.NewScope(40, 20, th)
	p.scope.Lo, p.scope.Hi, p.scope.DivX, p.scope.DivY = 0, 255, 4, 4
	p.scope.Samples = make([]uint16, sceneSamples)
	for i := range p.scope.Samples {
		p.scope.Samples[i] = uint16((i*37 + i*i) % 256)
	}
	p.scope.Trigger, p.scope.TrigAt = 128, 30
	p.band = widget.NewStatBand(40, 16, 8, th, widget.WithBandZone(2))
	for i := range sceneCols {
		p.band.Push(float32(i%9-4)*0.8, 0.5+float32(i%5)*0.3, uint8(i/14))
	}
	p.level = 70
	p.ring = widget.NewRing(24, 24, &p.level, 0, 100, th, widget.WithThickness(4), widget.WithCap(widget.RingCapRound))
	p.hsep = widget.NewSeparator(90, 3, th.Border)
	p.vsep = widget.NewSeparator(3, 20, th.Border)
	for i, at := range [5][2]int16{{2, 2}, {2, 24}, {46, 2}, {2, 42}, {74, 2}} {
		p.ctx[i] = ui.NewContext(p.m, sceneW, sceneH, at[0], at[1])
	}
	return p
}

// Via clears the frame and draws the four widgets.
func (p *ScopePair) Via() {
	p.m.FillScreen(color.RGBA{})
	p.scope.Draw(&p.ctx[0])
	p.band.Draw(&p.ctx[1])
	p.ring.Draw(&p.ctx[2])
	p.hsep.Draw(&p.ctx[3])
	p.vsep.Draw(&p.ctx[4])
}

// Direct clears the frame and replays the rectangles.
func (p *ScopePair) Direct() {
	p.m.FillScreen(color.RGBA{})
	for _, r := range scopeRects {
		_ = p.m.FillRectangle(int16(r.x), int16(r.y), int16(r.w), int16(r.h), color.RGBA{r.r, r.g, r.b, 255})
	}
}

// Frame returns the bytes the last run left in the frame, which the pair's test
// compares between Via and Direct and Sum folds into one number.
func (p *ScopePair) Frame() []byte {
	for i, v := range p.pix {
		p.bytes[2*i], p.bytes[2*i+1] = byte(v>>8), byte(v)
	}
	return p.bytes
}

// All returns every pair, freshly allocated.
func All() []Pair {
	f, k, p, b, th, bt, rd, lb, br, ho, tb, ch, cv, ft, st, rw, sh, ga, nv, ls, ip, ed, ic, rg, sp, ia, vg, bm := NewFill(), NewKnob(), NewPage(), NewBanded(), NewThemed(), NewButtons(), NewRadio(), NewLabel(), NewBar(), NewHold(), NewTabs(), NewChart(), NewCanvasPair(), NewFit(), NewScaledText(), NewRow(), NewShifted(), NewGauge(), NewNav(), NewList(), NewInput(), NewEdit(), NewIcons(), NewRGB565Pair(), NewScopePair(), NewInteract(), NewVGauge(), NewBitmaps()
	return []Pair{
		{"fill", "fb.Canvas interface call vs *fb.Mono call", f.Via, f.Direct, f.Frame},
		{"knob", "draw.Knob on fb.Canvas vs the same drawing on *fb.Mono", k.Via, k.Direct, k.Frame},
		{"page", "valuepage.Page through a Context vs its calls written out", p.Via, p.Direct, p.Frame},
		{"banded", "fb.PaintPages (8 passes, 1-page scratch) vs one full frame", b.Via, b.Direct, b.Frame},
		{"button", "three widget.Buttons (rest, cursor, disabled) vs the same drawn with the colours and label position written in", bt.Via, bt.Direct, bt.Frame},
		{"radio", "widget.RadioGroup (3 options, cursor on it) vs the same rows written out", rd.Via, rd.Direct, rd.Frame},
		{"label", "widget.ValueLabel (Format into its own buffer) vs strconv.AppendInt and hand-placed point and unit (4 rows)", lb.Via, lb.Direct, lb.Frame},
		{"bar", "widget.ThresholdBar (value line, two marks, selected) vs the same lines drawn by hand (4 bars)", br.Via, br.Direct, br.Frame},
		{"hold", "gesture.HoldTiers (3 buttons, tiers over 1 s and 5 s) vs the same decoder written by hand on a Debouncer, 7 presses polled every 5 ms", ho.Via, ho.Direct, ho.Frame},
		{"tabs", "container.Pages with a three-tab strip (WithTabs) vs the strip written out", tb.Via, tb.Direct, tb.Frame},
		{"chart", "widget.Chart (two series, 4 by 2 grid, axes, y labels, 100 by 40) vs the same lines written out", ch.Via, ch.Direct, ch.Frame},
		{"canvas", "widget.Canvas painting a knob and an outline in its own coordinates vs the same calls with the offset added by hand", cv.Via, cv.Direct, cv.Frame},
		{"fit", "container.Base row of a fit label and two fit buttons (sizes measured from their text) vs the same row with every position worked out at setup", ft.Via, ft.Direct, ft.Frame},

		{"scaledfont", "draw.ScaledFont at scale 2 through ui.DrawText vs the same glyphs through draw.Scaled by hand (two lines)", st.Via, st.Direct, st.Frame},
		{"row", "container.Base with layout.HList placing a marker and three fit value labels from their own sizes vs the same text at x offsets worked out at setup", rw.Via, rw.Direct, rw.Frame},
		{"shift", "ui.Shift (a button drawn through a context moved by 3, 4) vs the same button drawn through a context started at the moved position", sh.Via, sh.Direct, sh.Frame},
		{"gauge", "widget.Gauge[int16] (3 horizontal and 1 vertical bar) vs the same bars with the position worked out for int16 inline", ga.Via, ga.Direct, ga.Frame},
		{"nav", "ui.Navigator moving through two pages of two buttons (focus, enter, next, back, 11 presses) vs the same presses handled with an index per level and a switch", nv.Via, nv.Direct, nv.Frame},
		{"list", "list.List (6 rows in a window of 4, int values, scrollbar; drawn, scrolled by three presses, drawn) vs the same rows in a slice, the cursor and the window in two ints, drawn by hand", ls.Via, ls.Direct, ls.Frame},
		{"input", "input.Encoder and input.Map turning 25 encoder readings (5 detents, a bounce and a missed edge) and 4 gestures into commands vs the same decoding with a transition table and the mapping as a switch", ip.Via, ip.Direct, ip.Frame},
		{"edit", "widget.InteractiveGauge, InteractiveLabel and InteractiveMultiGauge running select, 2 UP, ENTER, select, UP, ESC, UP vs three hand-written pending/commit/revert editors", ed.Via, ed.Direct, ed.Frame},
		{"icon", "two widget.Icons and a widget.InteractiveIcon (two 8 by 8 PNGs; drawn, pressed UP, drawn again) vs the same images decoded at setup and blitted by hand", ic.Via, ic.Direct, ic.Frame},
		{"rgb565", "widget.Canvas painting a fill of the screen, three rectangles (one wider than the widget) and 24 pixels into an fb.RGB565 vs the same pixels written into a plain []uint16 by hand", rg.Via, rg.Direct, rg.Frame},
		{"scope", "widget.Scope, widget.StatBand (with a zone), widget.Ring and two widget.Separators on an RGB565 frame vs the same pixels replayed from a table of rectangles with no widget", sp.Via, sp.Direct, sp.Frame},
		{"interact", "container.Pages (with tab keys), container.Base and widget.ThresholdBar handling a script of 15 keys through Pages.Interact, then drawn vs the same handling written out as one switch per level, with only the bars' Draw linked", ia.Via, ia.Direct, ia.Frame},
		{"vgauge", "two widget.VolumeGauge[float32] (12 and 10 bars), a widget.SolidGauge[float32] and a widget.MultiGauge[float32] (a mix as shares) on an RGB565 frame vs the same pixels drawn by hand: a table of the bars' colours, the geometry and the fill as integer and float32 arithmetic, with no widget", vg.Via, vg.Direct, vg.Frame},
		{"bitmap", "two widget.CellGrids (10 by 6 cells: round dots on a 5 px pitch and square 2 px tiles), a widget.Bitmap16 and a widget.Bitmap8 on an RGB565 frame vs the same pixels drawn by hand through the frame's own calls: a rectangle per dot and one bitmap call per image, with no widget", bm.Via, bm.Direct, bm.Frame},
		{"theme", "colours from ui.Theme.Colors(state) vs the same colours as constants (24 cells)", th.Via, th.Direct, th.Frame},
	}
}
