package pairs

import (
	"bytes"
	"fmt"
	"image/color"
	"os"
	"strings"
	"testing"

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/fb"
)

// Each pair does the same work: after Via and after Direct the frame holds the
// same bytes, and the frame is not empty (a pair that draws nothing compares
// nothing).
func TestPairsDrawTheSameBytes(t *testing.T) {
	for _, p := range All() {
		p.Via()
		via := append([]byte(nil), p.Frame()...)
		p.Direct()
		direct := append([]byte(nil), p.Frame()...)
		if !bytes.Equal(via, direct) {
			t.Errorf("%s: via and direct frames differ", p.Name)
		}
		if Sum(via) == 0 || bytes.Count(via, []byte{0}) == len(via) {
			t.Errorf("%s: the frame is blank", p.Name)
		}
	}
}

// The rgb565 pair is only a guard of fb.RGB565 if Via draws through it and Direct
// does not touch it: pointing the fb.RGB565 at another buffer shows which version
// writes where.
// lit counts the pixels of p that are not 0.
func lit(p []uint16) (n int) {
	for _, v := range p {
		if v != 0 {
			n++
		}
	}
	return n
}

func TestRGB565PairViaDrawsThroughFbAndDirectDoesNot(t *testing.T) {
	r := NewRGB565Pair()
	other := make([]uint16, len(r.pix))
	r.m.Pix = other
	r.Via()
	if lit(other) == 0 {
		t.Error("Via did not write through the fb.RGB565")
	}
	if lit(r.pix) != 0 {
		t.Error("Via wrote to the slice without the fb.RGB565")
	}
	clear(other)
	r.Direct()
	if lit(r.pix) == 0 {
		t.Error("Direct did not write its slice")
	}
	if lit(other) != 0 {
		t.Error("Direct called the fb.RGB565")
	}
}

func TestPairsAllocateNothing(t *testing.T) {
	for _, p := range All() {
		if n := testing.AllocsPerRun(20, p.Via); n != 0 {
			t.Errorf("%s via: %v allocs per run", p.Name, n)
		}
		if n := testing.AllocsPerRun(20, p.Direct); n != 0 {
			t.Errorf("%s direct: %v allocs per run", p.Name, n)
		}
	}
}

func BenchmarkPairs(b *testing.B) {
	for _, p := range All() {
		b.Run(p.Name+"/via", func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				p.Via()
			}
		})
		b.Run(p.Name+"/direct", func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				p.Direct()
			}
		})
	}
}

// Gauge2 is the size probe for a second value type: it draws the first type's
// gauges and then the second's over them at the same boxes, so its frame is the
// Gauge pair's, and it allocates nothing.
func TestGauge2DrawsTheGaugePairsFrameWithASecondType(t *testing.T) {
	g, g2 := NewGauge(), NewGauge2()
	g.Via()
	g2.Via()
	if !bytes.Equal(g.Frame(), g2.Frame()) {
		t.Fatal("gauge2's frame is not the gauge pair's: the second type draws other pixels")
	}
	if n := testing.AllocsPerRun(20, g2.Via); n != 0 {
		t.Fatalf("gauge2 via: %v allocs per run", n)
	}
}

// The nav pair's hand-written presses follow the navigator press by press, not
// only to the end of the script: after every prefix of the script (and of the
// script with its reset) the four buttons show the same selection.
func TestNavDirectFollowsTheNavigatorPressByPress(t *testing.T) {
	all := append(append([]navOp(nil), navMain[:]...), navReset[:]...)
	for k := 0; k <= len(all); k++ {
		via, direct := NewNav(), NewNav()
		for _, op := range all[:k] {
			via.press(op)
			direct.pressDirect(op)
		}
		via.draw(false)
		direct.draw(true)
		if !bytes.Equal(via.Frame(), direct.Frame()) {
			t.Fatalf("after %d presses the selection differs: navigator %v, direct %v", k, selected(via), selected(direct))
		}
	}
}

func selected(n *Nav) [4]bool {
	var s [4]bool
	for i, b := range n.btn {
		s[i] = b.Selected()
	}
	return s
}

// The script ends with one button selected, and a run leaves the navigator where
// it started, so every run draws the same frame.
func TestNavScriptEndsOnOneSelectedButtonAndResets(t *testing.T) {
	n := NewNav()
	n.Via()
	first := append([]byte(nil), n.Frame()...)
	if p := n.nav.Path(); n.nav.Depth() != 1 || len(p) != 1 || p[0].Index != -1 {
		t.Fatalf("after a run the navigator is at depth %d with path %v, want the chooser with nothing selected", n.nav.Depth(), p)
	}
	n.Via()
	if !bytes.Equal(first, n.Frame()) {
		t.Fatal("a second run draws another frame: the reset left state behind")
	}
	m := NewNav()
	for _, op := range navMain {
		m.press(op)
	}
	if got := selected(m); got != [4]bool{false, false, false, true} {
		t.Fatalf("the script should end on the second page's second button, got %v", got)
	}
}

// The list pair's hand-written cursor and window follow list.List press by press,
// past the last row too (where the list stops), not only at the pair's three.
func TestListDirectFollowsTheListPressByPress(t *testing.T) {
	for k := 0; k <= listRows+2; k++ {
		via, direct := NewList(), NewList()
		for range k {
			via.list.Interact(ui.NEXT)
			direct.nextDirect()
		}
		via.m.Clear(fb.Dark)
		via.list.Draw(&via.ctx)
		direct.m.Clear(fb.Dark)
		direct.drawDirect()
		if !bytes.Equal(via.Frame(), direct.Frame()) {
			t.Fatalf("after %d presses the list and the hand-written rows draw other bytes (list top %d, direct top %d)", k, via.list.Top(), direct.top)
		}
	}
}

// The pair scrolls: the window moves, so the two frames of a run differ, and a run
// leaves the list at the top.
func TestListPairScrollsTheWindowAndResets(t *testing.T) {
	l := NewList()
	l.m.Clear(fb.Dark)
	l.list.Draw(&l.ctx)
	top := append([]byte(nil), l.Frame()...)
	l.Via()
	if bytes.Equal(top, l.Frame()) {
		t.Fatal("scrolling by three presses drew the same frame as the top")
	}
	if l.list.Index() != 0 || l.list.Top() != 0 {
		t.Fatalf("after a run the list is at row %d, top %d, want 0, 0", l.list.Index(), l.list.Top())
	}
	scrolled := NewList()
	for range listScrolls {
		scrolled.list.Interact(ui.NEXT)
	}
	if scrolled.list.Top() != 2 {
		t.Fatalf("three presses put the window at %d, want 2", scrolled.list.Top())
	}
}

// The input pair's hand-written decoding makes the command input.Encoder and
// input.Map make of every event of the script, and the script is what it says: the
// detents give NEXT, NEXT, NEXT, PREV, NEXT, the bounce gives none, the gestures give
// ENTER, BACK, ENTER and nothing.
func TestInputDirectMakesTheSameCommandsEventByEvent(t *testing.T) {
	via, direct := NewInput(), NewInput()
	var cmds []ui.UserCommand
	for i, ev := range inputScript {
		v, d := via.cmdVia(ev), direct.cmdDirect(ev)
		if v != d {
			t.Fatalf("event %d: input gives command %v, the hand-written decoding %v", i, v, d)
		}
		if v != ui.IDLE {
			cmds = append(cmds, v)
		}
	}
	want := []ui.UserCommand{ui.NEXT, ui.NEXT, ui.NEXT, ui.ENTER, ui.BACK, ui.PREV, ui.ENTER, ui.NEXT, ui.ENTER}
	if len(cmds) != len(want) {
		t.Fatalf("the script makes commands %v, want %v", cmds, want)
	}
	for i := range want {
		if cmds[i] != want[i] {
			t.Fatalf("the script makes commands %v, want %v", cmds, want)
		}
	}
}

// A run ends with the third and the fourth cells marked and the cursor on the fourth,
// and the encoder at rest, so the next run decodes the same.
func TestInputScriptEndsOnTheCellsItShouldAndRepeats(t *testing.T) {
	n := NewInput()
	n.Via()
	if n.sel != 3 || n.marks != [inputCells]bool{false, false, true, true} {
		t.Fatalf("after a run the cursor is on %d with marks %v, want 3 and the third and fourth cells", n.sel, n.marks)
	}
	first := append([]byte(nil), n.Frame()...)
	n.Via()
	if !bytes.Equal(first, n.Frame()) {
		t.Fatal("a second run draws another frame: the encoder was left mid-cycle")
	}
}

// scopeRecorder writes down the rectangles the scope pair's widgets fill, in
// order, and draws them: a run of SetPixel calls of one colour along a row
// (what a Separator makes) becomes one rectangle, which leaves the same frame.
type scopeRecorder struct {
	*fb.RGB565
	rects []scopeRect
	run   bool // the last rectangle is a run of SetPixel calls
}

func (r *scopeRecorder) FillRectangle(x, y, w, h int16, c color.RGBA) error {
	r.rects, r.run = append(r.rects, scopeRect{uint8(x), uint8(y), uint8(w), uint8(h), c.R, c.G, c.B}), false
	return r.RGB565.FillRectangle(x, y, w, h, c)
}

func (r *scopeRecorder) SetPixel(x, y int16, c color.RGBA) {
	r.RGB565.SetPixel(x, y, c)
	if n := len(r.rects); r.run && n > 0 {
		l := &r.rects[n-1]
		if l.h == 1 && int16(l.y) == y && int16(l.x)+int16(l.w) == x && l.r == c.R && l.g == c.G && l.b == c.B {
			l.w++
			return
		}
	}
	r.rects, r.run = append(r.rects, scopeRect{uint8(x), uint8(y), 1, 1, c.R, c.G, c.B}), true
}

// SCOPE_PAIR_GEN=<path> go test -run TestScopePairTableGenerate ./internal/overhead/pairs
// writes scope_table.go: the rectangles the four widgets of the scope pair fill.
func TestScopePairTableGenerate(t *testing.T) {
	path := os.Getenv("SCOPE_PAIR_GEN")
	if path == "" {
		t.Skip("set SCOPE_PAIR_GEN to the file to write")
	}
	p := NewScopePair()
	rec := &scopeRecorder{RGB565: p.m}
	rec.FillScreen(color.RGBA{})
	at := [5][2]int16{{2, 2}, {2, 24}, {46, 2}, {2, 42}, {74, 2}}
	ctx := func(i int) *ui.ContextImpl {
		c := ui.NewContext(rec, sceneW, sceneH, at[i][0], at[i][1])
		return &c
	}
	p.scope.Draw(ctx(0))
	p.band.Draw(ctx(1))
	p.ring.Draw(ctx(2))
	p.hsep.Draw(ctx(3))
	p.vsep.Draw(ctx(4))
	var b strings.Builder
	b.WriteString("package pairs\n\n// Code generated by TestScopePairTableGenerate; DO NOT EDIT.\n// Regenerate after a change in what Scope, StatBand, Ring or Separator draw:\n//\n//\tSCOPE_PAIR_GEN=$PWD/internal/overhead/pairs/scope_table.go go test -run TestScopePairTableGenerate ./internal/overhead/pairs\n\n")
	b.WriteString("// scopeRect is one rectangle the scope pair's widgets fill: x, y, w, h in\n// frame pixels and its colour.\ntype scopeRect struct{ x, y, w, h, r, g, b uint8 }\n\n")
	b.WriteString("// scopeRects is what the four widgets fill, in order, after the frame is cleared.\nvar scopeRects = [...]scopeRect{\n")
	for _, r := range rec.rects {
		fmt.Fprintf(&b, "\t{%d, %d, %d, %d, %d, %d, %d},\n", r.x, r.y, r.w, r.h, r.r, r.g, r.b)
	}
	b.WriteString("}\n")
	if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("%d rectangles", len(rec.rects))
}

// The interact pair's hand-written handling follows Pages, Base and ThresholdBar key by
// key, past the script's end too: after every prefix of the script both are in the
// same state (the page shown, each page's focused bar and whether its page has the
// focus, the marks, the selected bars, the bar on its high mark) and draw the same frame.
func TestInteractDirectFollowsThePagesKeyByKey(t *testing.T) {
	for k := 0; k <= len(interactKeys); k++ {
		via, direct := NewInteract(), NewInteract()
		for _, key := range interactKeys[:k] {
			via.pressVia(key)
			direct.pressDirect(key)
		}
		if v, d := interactState(via, false), interactState(direct, true); v != d {
			t.Fatalf("after %d keys: pages %+v, direct %+v", k, v, d)
		}
		// The direct version draws the real bars, whose high-mark flag only
		// ThresholdBar.Interact sets, so it cannot draw a selected bar on its high
		// mark: those prefixes (the script never ends on one) are compared by state only.
		if st := interactState(via, false); anySelectedHigh(st) {
			continue
		}
		via.m.Clear(fb.Dark)
		via.pages.Draw(&via.ctx)
		direct.m.Clear(fb.Dark)
		direct.drawDirect()
		if !bytes.Equal(via.Frame(), direct.Frame()) {
			t.Fatalf("after %d keys the frames differ (state %+v)", k, interactState(via, false))
		}
	}
}

func anySelectedHigh(s interactSnapshot) bool {
	for i := range s.selected {
		if s.selected[i] && s.highMarks[i] {
			return true
		}
	}
	return false
}

// interactSnapshot is what a run of the interact pair leaves.
type interactSnapshot struct {
	page      int
	focus     [2]int
	active    [2]bool
	marks     [4][2]int16
	selected  [4]bool
	highMarks [4]bool
}

// interactState reads the state out of the widgets (direct false) or out of the
// hand-written version's own fields (direct true).
func interactState(n *Interact, direct bool) (s interactSnapshot) {
	s.marks = n.marks
	for i, b := range n.bars {
		s.selected[i] = b.Selected()
	}
	if direct {
		s.page, s.focus, s.active, s.highMarks = n.cur, n.idx, n.act, n.high
		return s
	}
	s.page = int(n.pages.Index())
	for p, b := range n.page {
		s.focus[p], s.active[p] = b.Index(), b.Active()
	}
	for i, b := range n.bars {
		s.highMarks[i] = b.EditingHigh()
	}
	return s
}

// The script ends on page 1 with its first bar selected on its low mark and the
// first page's bar edited, and a run leaves nothing behind: a second run draws the
// same frame and ends in the same state.
func TestInteractScriptEndsWhereItShouldAndRepeats(t *testing.T) {
	n := NewInteract()
	n.Via()
	first, state := append([]byte(nil), n.Frame()...), interactState(n, false)
	if state.page != 1 || state.focus != [2]int{0, 0} || state.selected != [4]bool{false, false, true, false} {
		t.Fatalf("the script should end on page 1 with its first bar selected, got %+v", state)
	}
	if state.marks[0] != [2]int16{30, 65} || state.marks[2] != [2]int16{15, 90} {
		t.Fatalf("the edited marks are wrong: %v", state.marks)
	}
	n.Via()
	if !bytes.Equal(first, n.Frame()) || interactState(n, false) != state {
		t.Fatal("a second run ends elsewhere: the reset left state behind")
	}
}
