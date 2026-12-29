package pairs

import (
	"bytes"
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
