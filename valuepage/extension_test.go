package valuepage_test

import (
	"testing"

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/draw"
	"github.com/itohio/tinygui/fb"
	"github.com/itohio/tinygui/uitest"
	"github.com/itohio/tinygui/valuepage"
)

func same(a, b *fb.Mono) bool { return string(a.Bytes()) == string(b.Bytes()) }

// Body is drawn in place of the dial, in the page's rectangle in display pixels,
// and the number and the rest still follow.
func TestBodyReplacesTheDialInThePagesRectangle(t *testing.T) {
	v := 7
	var gx, gy, gw, gh int16
	body := func(c fb.Canvas, x, y, w, h int16) {
		gx, gy, gw, gh = x, y, w, h
		c.Fill(x+10, y+30, 40, 20, fb.Lit)
	}
	spec := valuepage.Spec{Value: func() (int, int) { return v, 10 }, ReadOnly: true, Unit: "/10", Body: body}
	got, want := fb.NewMono(128, 64, fb.Pages), fb.NewMono(128, 64, fb.Pages)
	valuepage.New(spec).Draw(ctxFor(got, 4, 2))
	if gx != 4 || gy != 2 || gw != 128 || gh != 64 {
		t.Fatalf("Body got %d,%d %dx%d, want 4,2 128x64", gx, gy, gw, gh)
	}
	// the same page with no dial and the box drawn by hand
	spec.Body, spec.Dial = nil, valuepage.DialNone
	valuepage.New(spec).Draw(ctxFor(want, 4, 2))
	want.Fill(14, 32, 40, 20, fb.Lit)
	if !same(got, want) {
		t.Fatal("a page with Body is not the page without a dial plus the body")
	}
	// and the knob is not drawn: a page with the default dial and no Body differs
	spec.Dial = valuepage.DialKnob
	knob := fb.NewMono(128, 64, fb.Pages)
	valuepage.New(spec).Draw(ctxFor(knob, 4, 2))
	if same(knob, want) {
		t.Fatal("the knob page equals the no-dial page: the test cannot tell")
	}
}

// UnitFunc picks the unit from the value, and wins over Unit.
func TestUnitFuncFollowsTheValue(t *testing.T) {
	v := 1
	unit := func(dst []byte, v int) []byte {
		if v == 1 {
			return append(dst, "CENT"...)
		}
		return append(dst, "CENTS"...)
	}
	p := valuepage.New(valuepage.Spec{Value: func() (int, int) { return v, 10 }, ReadOnly: true, Unit: "IGNORED", UnitFunc: unit})
	for _, c := range []struct {
		v    int
		unit string
	}{{1, "CENT"}, {3, "CENTS"}, {1, "CENT"}} {
		v = c.v
		got, want := fb.NewMono(128, 64, fb.Pages), fb.NewMono(128, 64, fb.Pages)
		p.Draw(ctxFor(got, 0, 0))
		w := c.v
		valuepage.New(valuepage.Spec{Value: func() (int, int) { return w, 10 }, ReadOnly: true, Unit: c.unit}).Draw(ctxFor(want, 0, 0))
		if !same(got, want) {
			t.Errorf("v=%d: not the page with Unit %q", c.v, c.unit)
		}
	}
}

// signFont is Digits5x7 with a minus and a plus: a 3-block bar one pixel below
// the glyph row (DY) and a cross.
func signFont() *draw.BlockFont {
	f := &draw.BlockFont{Glyphs: map[rune]draw.Glyph{}}
	for r, g := range draw.Digits5x7.Glyphs {
		f.Glyphs[r] = g
	}
	f.Glyphs['-'] = draw.Glyph{Rows: []string{"", "", "", "###"}, Advance: 4, DY: 1}
	f.Glyphs['+'] = draw.Glyph{Rows: []string{"", "", ".#.", "###", ".#."}, Advance: 4}
	return f
}

// With a Sign mode the digits are drawn at NumberX whatever the sign, and the
// sign sits left of them, ending where they start.
func TestSignKeepsTheNumbersXFixed(t *testing.T) {
	f := signFont()
	v := 0
	spec := valuepage.Spec{
		Value: func() (int, int) { return v, 100 }, ReadOnly: true, Dial: valuepage.DialNone,
		Digits: f, Layout: valuepage.Compact, Sign: valuepage.SignBoth,
	}
	p := valuepage.New(spec)
	for _, c := range []struct {
		v     int
		mag   string
		glyph byte
	}{{-5, "5", '-'}, {5, "5", '+'}, {0, "0", '+'}, {-12, "12", '-'}} {
		v = c.v
		got, want := fb.NewMono(128, 64, fb.Pages), fb.NewMono(128, 64, fb.Pages)
		p.Draw(ctxFor(got, 0, 0))
		f.Draw(want, 70, 16, 3, fb.Lit, []byte(c.mag))
		f.Draw(want, 70-f.Width(3, []byte{c.glyph}), 16, 3, fb.Lit, []byte{c.glyph})
		if !same(got, want) {
			t.Errorf("v=%d: not %q at x=70 with %q left of it", c.v, c.mag, c.glyph)
		}
	}
	// SignMinus: no plus
	spec.Sign = valuepage.SignMinus
	v = 5
	got, want := fb.NewMono(128, 64, fb.Pages), fb.NewMono(128, 64, fb.Pages)
	valuepage.New(spec).Draw(ctxFor(got, 0, 0))
	f.Draw(want, 70, 16, 3, fb.Lit, []byte("5"))
	if !same(got, want) {
		t.Fatal("SignMinus drew something for a positive value")
	}
}

func TestBodyUnitFuncAndSignDoNotAllocate(t *testing.T) {
	v := -37
	p := valuepage.New(valuepage.Spec{
		Value: func() (int, int) { return v, 100 }, ReadOnly: true, Digits: signFont(), Sign: valuepage.SignBoth,
		Body:     func(c fb.Canvas, x, y, w, h int16) { c.Fill(x+10, y+30, 40, 20, fb.Lit) },
		UnitFunc: func(dst []byte, v int) []byte { return append(dst, "CENTS"...) },
	})
	var ctx ui.Context = ctxFor(fb.NewMono(128, 64, fb.Pages), 0, 0)
	uitest.ZeroAllocDraw(t, p, ctx)
}
