// Package pairs holds the programs the overhead harness compares: for each
// abstraction of tinygui, one version that goes through it and one direct
// version that does the same work without it. Both leave the same bytes in a
// frame (pairs_test.go asserts it), so a difference in time or in size is the
// price of the abstraction.
//
// Everything is allocated in a New function; Via and Direct allocate nothing.
// The harness reads these through internal/overhead's test, the size programs
// under internal/overhead/size and the on-chip runner in internal/overhead/chip.
package pairs

import (
	"image/color"
	"math"
	"strconv"

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/draw"
	"github.com/itohio/tinygui/fb"
	"github.com/itohio/tinygui/gesture"
	"github.com/itohio/tinygui/valuepage"
	"github.com/itohio/tinygui/widget"
	"tinygo.org/x/tinyfont"
)

// W and H are the panel of every pair: the pedal's 128 by 64 OLED.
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

func NewFill() *Fill {
	m := fb.NewMono(W, H, fb.Pages)
	return &Fill{m: m, c: m}
}

func rect(i int) (x, y, w, h int16) {
	return int16(i*5) % 100, int16(i*7) % 50, 3 + int16(i%9), 2 + int16(i%5)
}

func (f *Fill) Via() {
	f.m.Clear(fb.Dark)
	for i := range 24 {
		x, y, w, h := rect(i)
		f.c.Fill(x, y, w, h, fb.Lit)
	}
}

func (f *Fill) Direct() {
	f.m.Clear(fb.Dark)
	for i := range 24 {
		x, y, w, h := rect(i)
		f.m.Fill(x, y, w, h, fb.Lit)
	}
}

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

func (t *Themed) Via() {
	t.m.Clear(fb.Dark)
	for i := range 24 {
		x, y, w, h := rect(i)
		cell(t.c, x, y, w+2, h+1, t.th.Colors(ui.State(i%4)))
	}
}

func (t *Themed) Direct() {
	t.m.Clear(fb.Dark)
	for i := range 24 {
		x, y, w, h := rect(i)
		cell(t.c, x, y, w+2, h+1, themedConst[i%4])
	}
}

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

func (b *Buttons) Via() {
	b.m.Clear(fb.Dark)
	for i := range b.btn {
		b.btn[i].Draw(&b.ctx[i])
	}
}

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

func NewRadio() *Radio {
	m := fb.NewMono(W, H, fb.Pages)
	r := &Radio{m: m, idx: 1}
	r.g = widget.NewRadioGroup(80, buttonTheme(), radioOptions, widget.WithRadioIndex(&r.idx))
	r.g.SetSelected(true)
	r.ctx = ui.NewContext(m, W, H, 4, 4)
	return r
}

func (r *Radio) Via() {
	r.m.Clear(fb.Dark)
	r.g.Draw(&r.ctx)
}

var radioRing = [7]uint8{0b0011100, 0b0100010, 0b1000001, 0b1000001, 0b1000001, 0b0100010, 0b0011100}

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

func (r *Radio) Frame() []byte { return r.m.Bytes() }

// ---------------------------------------------------------------- knob

// Knob is draw.Knob on an fb.Canvas against the same drawing written on a
// *fb.Mono (SetPixel is a concrete call there).
type Knob struct {
	m *fb.Mono
	c fb.Canvas
}

func NewKnob() *Knob {
	m := fb.NewMono(W, H, fb.Pages)
	return &Knob{m: m, c: m}
}

func (k *Knob) Via() {
	k.m.Clear(fb.Dark)
	draw.Knob(k.c, fb.Lit, 36, 40, Level, Top)
}

func (k *Knob) Direct() {
	k.m.Clear(fb.Dark)
	knobDirect(k.m, fb.Lit, 36, 40, Level, Top)
}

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

func (p *Page) Via() {
	p.m.Clear(fb.Dark)
	p.page.Draw(&p.ctx)
}

func (p *Page) Direct() {
	p.m.Clear(fb.Dark)
	draw.Knob(p.m, fb.Lit, 36, 40, Level, Top)
	n := valuepage.IntFormat(p.num[:0], Level)
	draw.Digits5x7.Draw(p.m, 70, 16, 3, fb.Lit, n)
	ui.DrawText(p.m, ui.DefaultFont, 70, 58, "LEVEL", fb.Lit)
	ui.DrawText(p.m, ui.DefaultFont, 70, 46, "/10", fb.Lit)
}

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

func (l *Label) Via() {
	l.m.Clear(fb.Dark)
	for i, w := range l.labels {
		w.Draw(&l.ctx[i])
	}
}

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

func (b *Bar) Via() {
	b.m.Clear(fb.Dark)
	for i, w := range b.bars {
		w.Draw(&b.ctx[i])
	}
}

func barX(v int32) int16 { return int16(float32(v) / 100 * 119) }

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

func (b *Banded) Frame() []byte { return b.out[:] }

// All returns every pair, freshly allocated.
func All() []Pair {
	f, k, p, b, th, bt, rd, lb, br, ho := NewFill(), NewKnob(), NewPage(), NewBanded(), NewThemed(), NewButtons(), NewRadio(), NewLabel(), NewBar(), NewHold()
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
		{"theme", "colours from ui.Theme.Colors(state) vs the same colours as constants (24 cells)", th.Via, th.Direct, th.Frame},
	}
}
