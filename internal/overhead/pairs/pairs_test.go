package pairs

import (
	"bytes"
	"testing"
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
