package list_test

import (
	"math/rand/v2"
	"strings"
	"testing"

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/draw"
	"github.com/itohio/tinygui/fb"
	"github.com/itohio/tinygui/list"
)

func static(label string) *list.Row { return &list.Row{Label: label, Static: true} }

func staticRows(n int) []*list.Row {
	rows := make([]*list.Row, n)
	for i := range rows {
		rows[i] = static(string(rune('A' + i)))
	}
	return rows
}

func pedalStyle() list.Metrics {
	s := list.DefaultMetrics(128, 64)
	s.Window = 4
	return s
}

// refNode is the cursor and window rule of the pedal's node (lofi-pedal
// internal/ctl/tree.go SetIndex :39-45), copied: the viewport keeps one row above
// the cursor in view and stops at the end.
type refNode struct{ idx, top, rows, n int }

func (r *refNode) SetIndex(i int) {
	if i < 0 || i >= r.n {
		return
	}
	r.idx = i
	r.top = min(max(i-1, 0), max(r.n-r.rows, 0))
}

func TestCursorAndWindowMatchThePedalNode(t *testing.T) {
	rng := rand.New(rand.NewPCG(3, 4))
	for n := 1; n <= 9; n++ {
		l := list.New(nil, pedalStyle(), list.Title{}, staticRows(n)...)
		ref := &refNode{n: n, rows: 4}
		for range 2000 {
			i := rng.IntN(n+4) - 2
			l.SetIndex(i)
			ref.SetIndex(i)
			if l.Index() != ref.idx || l.Top() != ref.top {
				t.Fatalf("n=%d SetIndex(%d): cursor %d top %d, pedal %d %d", n, i, l.Index(), l.Top(), ref.idx, ref.top)
			}
		}
	}
}

// The pedal's list walk (nav_test TestTheListWalksEveryParameter...): turning
// down at the top stays, turning up walks every row with the window following,
// stops at the last row, and turning down all the way returns to the top.
func TestTurnsWalkEveryRowAndStopAtTheEnds(t *testing.T) {
	for n := 1; n <= 9; n++ {
		l := list.New(nil, pedalStyle(), list.Title{}, staticRows(n)...)
		l.Interact(ui.PREV)
		if l.Index() != 0 {
			t.Fatalf("n=%d: the cursor went above the first row", n)
		}
		for p := range n {
			if wantTop := min(max(p-1, 0), max(n-4, 0)); l.Index() != p || l.Top() != wantTop || p < l.Top() || p >= l.Top()+4 {
				t.Fatalf("n=%d row %d: cursor %d top %d, want top %d", n, p, l.Index(), l.Top(), wantTop)
			}
			l.Interact(ui.NEXT)
		}
		if l.Index() != n-1 || l.Top() != max(n-4, 0) {
			t.Fatalf("n=%d: at the end cursor %d window %d", n, l.Index(), l.Top())
		}
		for range 30 {
			l.Interact(ui.PREV)
		}
		if l.Index() != 0 || l.Top() != 0 {
			t.Fatalf("n=%d: back at the top cursor %d window %d", n, l.Index(), l.Top())
		}
	}
}

func TestWrapGoesToTheOtherEnd(t *testing.T) {
	s := pedalStyle()
	s.Wrap = true
	l := list.New(nil, s, list.Title{}, staticRows(6)...)
	l.Interact(ui.PREV)
	if l.Index() != 5 || l.Top() != 2 {
		t.Fatalf("PREV at the top: cursor %d window %d", l.Index(), l.Top())
	}
	l.Interact(ui.NEXT)
	if l.Index() != 0 || l.Top() != 0 {
		t.Fatalf("NEXT at the end: cursor %d window %d", l.Index(), l.Top())
	}
}

func TestSetupPanics(t *testing.T) {
	do := func() bool { return true }
	bad := pedalStyle()
	noWindow, noRowH := pedalStyle(), pedalStyle()
	noWindow.Window = 0
	noRowH.RowH = 0
	_ = bad
	cases := map[string]struct {
		want string
		f    func()
	}{
		"window":     {"Window", func() { list.New(nil, noWindow, list.Title{}, static("a")) }},
		"row height": {"RowH", func() { list.New(nil, noRowH, list.Title{}, static("a")) }},
		"nil row":    {"row 1 is nil", func() { list.New(nil, pedalStyle(), list.Title{}, static("a"), nil) }},
		"no action":  {`row 0 "idle"`, func() { list.New(nil, pedalStyle(), list.Title{}, &list.Row{Label: "idle"}) }},
		"two actions": {`row 1 "both"`, func() {
			list.New(nil, pedalStyle(), list.Title{}, static("a"), &list.Row{Label: "both", Do: do, Back: true})
		}},
		"int value": {"nil", func() { list.IntValue(nil) }},
	}
	for name, c := range cases {
		func() {
			defer func() {
				if r, _ := recover().(string); !strings.Contains(r, c.want) {
					t.Errorf("%s: panic %q, want text %q", name, r, c.want)
				}
			}()
			c.f()
		}()
	}
}

func ctxFor(m *fb.Mono) *ui.ContextImpl {
	c := ui.NewContext(m, 128, 64, 0, 0)
	return &c
}

// An inverted list is the rows' text, the values at the right edge, and the
// cursor row inverted, as the helpers draw them.
func TestInvertedListDrawsTextValuesAndTheCursor(t *testing.T) {
	level := 7
	icon := draw.Bitmap1{"###", "#.#", "###"}
	l := list.New(nil, pedalStyle(), list.Title{},
		&list.Row{Label: "LEVEL", Icon: icon, Value: list.IntValue(&level), Static: true},
		static("TONE"), static("MORE"), static("DUST"), static("LAST"))
	l.SetIndex(1)
	got, want := fb.NewMono(128, 64, fb.Pages), fb.NewMono(128, 64, fb.Pages)
	l.Draw(ctxFor(got))

	icon.Draw(want, 5, (16-3)/2, 1, fb.Lit)
	ui.DrawText(want, ui.DefaultFont, 20, 12, "LEVEL", fb.Lit)
	ui.DrawTextBytes(want, ui.DefaultFont, 119-ui.TextWidth(ui.DefaultFont, "7"), 12, []byte("7"), fb.Lit)
	ui.DrawText(want, ui.DefaultFont, 5, 16+12, "TONE", fb.Lit)
	draw.Invert(want, 0, 16, 124, 16)
	ui.DrawText(want, ui.DefaultFont, 5, 32+12, "MORE", fb.Lit)
	ui.DrawText(want, ui.DefaultFont, 5, 48+12, "DUST", fb.Lit)
	draw.Scrollbar(want, draw.ScrollbarStyle{X: 125, Height: 64}, fb.Lit, 5, 0, 4)
	if string(got.Bytes()) != string(want.Bytes()) {
		t.Fatal("list differs from the helpers' drawing")
	}
}

func TestBoxedListOutlinesRowsAndFillsTheCursor(t *testing.T) {
	s := list.DefaultMetrics(128, 64)
	s.Row, s.RowH, s.Gap, s.Window, s.Pad = list.RowBoxed, 14, 2, 3, 4
	s.Scrollbar = draw.ScrollbarStyle{}
	l := list.New(nil, s, list.Title{}, staticRows(3)...)
	l.SetIndex(1)
	got, want := fb.NewMono(128, 64, fb.Pages), fb.NewMono(128, 64, fb.Pages)
	l.Draw(ctxFor(got))

	ui.StrokeRect(want, 0, 0, 128, 14, fb.Lit)
	ui.DrawText(want, ui.DefaultFont, 4, 10, "A", fb.Lit)
	ui.FillRect(want, 0, 16, 128, 14, fb.Lit)
	ui.DrawText(want, ui.DefaultFont, 4, 16+10, "B", fb.Dark)
	ui.StrokeRect(want, 0, 32, 128, 14, fb.Lit)
	ui.DrawText(want, ui.DefaultFont, 4, 32+10, "C", fb.Lit)
	if string(got.Bytes()) != string(want.Bytes()) {
		t.Fatal("boxed list differs from the helpers' drawing")
	}
}

func TestTitleAndDimAndOrigin(t *testing.T) {
	s := pedalStyle()
	s.RowH, s.TitleH = 13, 12
	dim := true
	l := list.New(nil, s, list.Title{Icon: draw.Bitmap1{"##"}, Name: "FX"},
		&list.Row{Label: "ROW", Static: true, Dim: func() bool { return dim }}, static("CURSOR"))
	l.SetIndex(1) // the cursor inverts its own row, so keep it off the dim one
	plain, dotted, moved := fb.NewMono(128, 64, fb.Pages), fb.NewMono(128, 64, fb.Pages), fb.NewMono(128, 64, fb.Pages)
	dim = false
	l.Draw(ctxFor(plain))
	dim = true
	l.Draw(ctxFor(dotted))
	c := ui.NewContext(moved, 128, 64, 3, 2)
	l.Draw(&c)

	if !plain.IsLit(0, 0) || !plain.IsLit(1, 0) || plain.IsLit(2, 0) {
		t.Fatal("title icon missing")
	}
	if litCount(dotted) >= litCount(plain) {
		t.Fatalf("a dim row has %d lit pixels, a plain one %d", litCount(dotted), litCount(plain))
	}
	if !moved.IsLit(3, 2) || moved.IsLit(0, 0) {
		t.Fatal("the context origin did not move the list")
	}
}

func litCount(m *fb.Mono) (n int) {
	for _, b := range m.Bytes() {
		for ; b != 0; b &= b - 1 {
			n++
		}
	}
	return
}

// The navigator walks nested lists, runs Do rows, and a Back row goes up.
func TestNavigatorWalksChildrenRunsDoAndGoesBack(t *testing.T) {
	done := 0
	child := list.New(nil, pedalStyle(), list.Title{},
		&list.Row{Label: "do", Do: func() bool { done++; return true }},
		&list.Row{Label: "BACK", Back: true})
	root := list.New(nil, pedalStyle(), list.Title{}, &list.Row{Label: "child", Child: child}, static("x"))
	nav := ui.NewNavigator(root)
	root.SetNavigator(nav)

	if !nav.Enter() || nav.Depth() != 2 || nav.Current() != ui.Widget(child.Child(0)) {
		t.Fatalf("Enter on a Child row: depth %d", nav.Depth())
	}
	if !nav.Enter() || done != 1 {
		t.Fatalf("Do ran %d times", done)
	}
	nav.Next()
	if !nav.Enter() || nav.Depth() != 1 {
		t.Fatalf("a Back row left depth %d, want 1", nav.Depth())
	}
	nav.Next()
	if nav.Enter() {
		t.Fatal("Enter on a Static row reported a change")
	}
}

func TestBackRowWithoutANavigatorDoesNothing(t *testing.T) {
	l := list.New(nil, pedalStyle(), list.Title{}, &list.Row{Label: "BACK", Back: true})
	if l.Interact(ui.ENTER) {
		t.Fatal("a Back row with no navigator handled ENTER")
	}
}

func TestInteractRunsDoAndLeavesChildrenToTheNavigator(t *testing.T) {
	done := 0
	child := list.New(nil, pedalStyle(), list.Title{}, static("c"))
	l := list.New(nil, pedalStyle(), list.Title{}, &list.Row{Label: "go", Do: func() bool { done++; return true }}, &list.Row{Label: "open", Child: child})
	if !l.Interact(ui.ENTER) || done != 1 {
		t.Fatal("ENTER did not run Do")
	}
	l.Interact(ui.NEXT)
	if l.Interact(ui.ENTER) {
		t.Fatal("ENTER on a Child row was handled by the list")
	}
	if l.Interact(ui.UP) {
		t.Fatal("UP handled")
	}
}

func TestResetAndNavigableAccessors(t *testing.T) {
	child := list.New(nil, pedalStyle(), list.Title{}, static("c"))
	l := list.New(nil, pedalStyle(), list.Title{}, static("leaf"), &list.Row{Label: "open", Child: child}, static("z"), static("y"), static("x"), static("w"))
	if _, ok := ui.Navigable(l).(ui.Activatable); ok {
		t.Fatal("a list has rows to be active, though a row acts at once")
	}
	l.SetIndex(5)
	l.Reset()
	if l.Index() != 0 || l.Top() != 0 {
		t.Fatal("Reset left state behind")
	}
	if l.Child(1) != ui.Widget(child) || l.Item() == nil || l.Child(9) != nil || l.ChildCount() != 6 {
		t.Fatal("Child/Item/ChildCount")
	}
}

func TestDrawAndInteractDoNotAllocate(t *testing.T) {
	level := 42
	icon := draw.Bitmap1{"###"}
	l := list.New(nil, pedalStyle(), list.Title{Icon: icon, Name: "T"},
		&list.Row{Label: "LEVEL", Icon: icon, Value: list.IntValue(&level), Static: true, Dim: func() bool { return true }},
		static("TONE"), static("MORE"), static("DUST"), static("LAST"))
	ctx := ctxFor(fb.NewMono(128, 64, fb.Pages))
	l.Draw(ctx)
	if n := testing.AllocsPerRun(100, func() { l.Draw(ctx) }); n != 0 {
		t.Fatalf("Draw allocates %v", n)
	}
	if n := testing.AllocsPerRun(100, func() {
		l.Interact(ui.NEXT)
		l.Interact(ui.PREV)
		l.Interact(ui.ENTER)
	}); n != 0 {
		t.Fatalf("Interact allocates %v", n)
	}
}

// The Navigator walks into a list and out of it with one Back each: a list is
// not an Activatable, so entering it marks no row active that the first Back
// would only clear.
func TestNavigatorEntersAndLeavesAListWithOneBack(t *testing.T) {
	child := list.New(nil, pedalStyle(), list.Title{}, static("c0"), static("c1"))
	root := list.New(nil, pedalStyle(), list.Title{}, &list.Row{Label: "open", Child: child}, static("leaf"))
	n := ui.NewNavigator(root)
	if !n.Enter() {
		t.Fatal("Enter did not go into the child list")
	}
	if got := n.Path(); len(got) != 3 || got[1].Widget != ui.Widget(child) {
		t.Fatalf("after Enter the path is %d segments, want root, child list and its row", len(got))
	}
	n.Back()
	if got := n.Path(); len(got) != 2 || got[0].Widget != ui.Widget(root) {
		t.Fatalf("after one Back the path is %d segments, want the root list and its row", len(got))
	}
}
