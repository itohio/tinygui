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

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/draw"
	"github.com/itohio/tinygui/fb"
	"github.com/itohio/tinygui/valuepage"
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
	f, k, p, b, th := NewFill(), NewKnob(), NewPage(), NewBanded(), NewThemed()
	return []Pair{
		{"fill", "fb.Canvas interface call vs *fb.Mono call", f.Via, f.Direct, f.Frame},
		{"knob", "draw.Knob on fb.Canvas vs the same drawing on *fb.Mono", k.Via, k.Direct, k.Frame},
		{"page", "valuepage.Page through a Context vs its calls written out", p.Via, p.Direct, p.Frame},
		{"banded", "fb.PaintPages (8 passes, 1-page scratch) vs one full frame", b.Via, b.Direct, b.Frame},
		{"theme", "colours from ui.Theme.Colors(state) vs the same colours as constants (24 cells)", th.Via, th.Direct, th.Frame},
	}
}
