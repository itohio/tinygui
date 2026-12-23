package list_test

import (
	"testing"

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/draw"
	"github.com/itohio/tinygui/fb"
	"github.com/itohio/tinygui/list"
)

func same(a, b *fb.Mono) bool { return string(a.Bytes()) == string(b.Bytes()) }

// Paint is called with the row's rectangle and whether the cursor is on it, after
// the label, and before the cursor invert: the cursor row's paint comes out
// inverted, the others' lit.
func TestRowPaintRunsBeforeTheCursorInvert(t *testing.T) {
	type call struct {
		x, y, w, h int16
		cursor     bool
	}
	var calls []call
	paint := func(c fb.Canvas, x, y, w, h int16, cursor bool) {
		calls = append(calls, call{x, y, w, h, cursor})
		c.Fill(x+60, y+3, 10, h-6, fb.Lit)
	}
	rows := staticRows(3)
	for _, r := range rows {
		r.Paint = paint
	}
	l := list.New(nil, pedalStyle(), list.Title{}, rows...)
	got := fb.NewMono(128, 64, fb.Pages)
	l.Draw(ctxFor(got))

	rowW := int16(128 - 3 - 1)
	want := []call{{0, 0, rowW, 16, true}, {0, 16, rowW, 16, false}, {0, 32, rowW, 16, false}}
	if len(calls) != len(want) {
		t.Fatalf("%d calls, want %d: %v", len(calls), len(want), calls)
	}
	for i := range want {
		if calls[i] != want[i] {
			t.Errorf("call %d = %+v, want %+v", i, calls[i], want[i])
		}
	}
	// the cursor row's rectangle is dark (lit, then inverted), the next row's is lit
	if got.IsLit(60, 5) || !got.IsLit(60, 16+5) {
		t.Fatalf("cursor row painted pixel lit=%v (want false), other row lit=%v (want true)", got.IsLit(60, 5), got.IsLit(60, 16+5))
	}
	// and with the cursor moved the roles swap
	l.SetIndex(1)
	got = fb.NewMono(128, 64, fb.Pages)
	l.Draw(ctxFor(got))
	if !got.IsLit(60, 5) || got.IsLit(60, 16+5) {
		t.Fatal("the invert did not follow the cursor to row 1")
	}
}

// A row with no Paint, and one whose Paint draws nothing, draw the same frame.
func TestRowWithoutPaintDrawsAsBefore(t *testing.T) {
	a := list.New(nil, pedalStyle(), list.Title{}, staticRows(3)...)
	rows := staticRows(3)
	for _, r := range rows {
		r.Paint = func(fb.Canvas, int16, int16, int16, int16, bool) {}
	}
	b := list.New(nil, pedalStyle(), list.Title{}, rows...)
	fa, fb2 := fb.NewMono(128, 64, fb.Pages), fb.NewMono(128, 64, fb.Pages)
	a.Draw(ctxFor(fa))
	b.Draw(ctxFor(fb2))
	if !same(fa, fb2) {
		t.Fatal("an empty Paint changed the frame")
	}
}

// IconDY is added to the icon's centred y. Default 0 is the exact centring; 1 is
// the pedal's y+2+(11-h)/2 in a 13 px row, for every icon height.
func TestIconDYMovesTheIconAndOneIsTheCentringOfTheLowerEleven(t *testing.T) {
	for h := 5; h <= 9; h++ {
		icon := make(draw.Bitmap1, h)
		for i := range icon {
			icon[i] = "#####"
		}
		for _, dy := range []int16{0, 1} {
			s := pedalStyle()
			s.RowH = 13
			s.IconDY = dy
			s.Scrollbar = draw.ScrollbarStyle{}
			l := list.New(nil, s, list.Title{}, &list.Row{Icon: icon, Static: true})
			got, want := fb.NewMono(128, 64, fb.Pages), fb.NewMono(128, 64, fb.Pages)
			l.Draw(ctxFor(got))
			y := int16((13-h)/2) + dy
			if dy == 1 {
				y = int16(2 + (11-h)/2) // the pedal's rule
			}
			icon.Draw(want, s.Pad, y, 1, fb.Lit)
			draw.Invert(want, 0, 0, 128, 13) // the cursor row
			if !same(got, want) {
				t.Errorf("icon height %d, IconDY %d: not at y=%d", h, dy, y)
			}
		}
	}
}

func sixRows() []*list.Row {
	rows := staticRows(6)
	return rows
}

func scrolled() list.Metrics {
	s := pedalStyle()
	s.Window = 3
	return s
}

// DrawFrom draws the window from the given first row, with the scrollbar there,
// and leaves the list's own cursor and window alone. The cursor row is the list's:
// off screen here, so nothing is inverted.
func TestDrawFromDrawsAWindowWithoutMovingTheList(t *testing.T) {
	ref := list.New(nil, scrolled(), list.Title{}, sixRows()...)
	ref.SetIndex(4) // window top 3, the cursor on the second visible row
	want := fb.NewMono(128, 64, fb.Pages)
	ref.Draw(ctxFor(want))
	draw.Invert(want, 0, 16, 128-3-1, 16) // the same frame, cursor off screen

	l := list.New(nil, scrolled(), list.Title{}, sixRows()...)
	got := fb.NewMono(128, 64, fb.Pages)
	l.DrawFrom(ctxFor(got), 3)
	if !same(got, want) {
		t.Fatal("DrawFrom(3) is not the window at row 3")
	}
	if l.Top() != 0 || l.Index() != 0 {
		t.Fatalf("DrawFrom moved the list: top %d index %d", l.Top(), l.Index())
	}
}

// The first row is held to the window rule: no empty window below the last row,
// none above the first.
func TestDrawFromClampsTheFirstRow(t *testing.T) {
	l := list.New(nil, scrolled(), list.Title{}, sixRows()...)
	frame := func(top int) *fb.Mono {
		m := fb.NewMono(128, 64, fb.Pages)
		l.DrawFrom(ctxFor(m), top)
		return m
	}
	if !same(frame(99), frame(3)) || !same(frame(-5), frame(0)) {
		t.Fatal("DrawFrom did not clamp to 0..len-Window")
	}
	d := fb.NewMono(128, 64, fb.Pages)
	l.Draw(ctxFor(d))
	if !same(d, frame(0)) {
		t.Fatal("Draw is not DrawFrom at the list's own top")
	}
}

func TestPaintAndDrawFromDoNotAllocate(t *testing.T) {
	rows := sixRows()
	for _, r := range rows {
		r.Paint = func(c fb.Canvas, x, y, w, h int16, cursor bool) { c.Fill(x+60, y+3, 10, h-6, fb.Lit) }
	}
	l := list.New(nil, scrolled(), list.Title{}, rows...)
	ctx := ctxFor(fb.NewMono(128, 64, fb.Pages))
	l.Draw(ctx)
	if n := testing.AllocsPerRun(100, func() { l.Draw(ctx) }); n != 0 {
		t.Fatalf("Draw with a Paint row allocates %v", n)
	}
	if n := testing.AllocsPerRun(100, func() { l.DrawFrom(ctx, 2) }); n != 0 {
		t.Fatalf("DrawFrom with a Paint row allocates %v", n)
	}
}

var _ ui.Context = (*ui.ContextImpl)(nil)
