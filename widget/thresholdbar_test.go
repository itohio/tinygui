package widget

import (
	"testing"

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/uitest"
)

var tbTheme = &ui.Theme{Font: ui.DefaultFont, LineH: 12, FG: lit, BG: back, Border: lit, Accent: lit}

// bar is a 101 by 8 bar over 0..100, so a value is its own x offset.
func bar(low, high, value int32) (*ThresholdBar[int32], *int32, *int32, *int32) {
	v := value
	b := NewThresholdBar(tbTheme, 101, 8, 0, 100, 1, &low, &high, func() int32 { return v })
	return b, &low, &high, &v
}

// lit pixels of a bar drawn at 0,0, as "x,y" set.
func litPixels(w ui.Widget, cw, ch int16) map[[2]int16]bool {
	c := drawn(w, cw, ch)
	out := map[[2]int16]bool{}
	for y := int16(0); y < ch; y++ {
		for x := int16(0); x < cw; x++ {
			if c.at(x, y) == lit {
				out[[2]int16{x, y}] = true
			}
		}
	}
	return out
}

func vline(m map[[2]int16]bool, x, y, h int16) {
	for i := y; i < y+h; i++ {
		m[[2]int16{x, i}] = true
	}
}

func TestThresholdBarDrawsFrameLevelAndTicks(t *testing.T) {
	b, _, _, _ := bar(20, 70, 50)
	want := map[[2]int16]bool{}
	vline(want, 0, 1, 6)             // frame ends
	vline(want, 100, 1, 6)           //
	for x := int16(0); x < 50; x++ { // level: a line to the value, mid height
		want[[2]int16{x, 4}] = true
	}
	vline(want, 20, 4, 2) // low tick, lower half
	vline(want, 70, 2, 2) // high tick, upper half
	got := litPixels(b, 101, 8)
	if len(got) != len(want) {
		t.Errorf("%d lit pixels, want %d", len(got), len(want))
	}
	for p := range want {
		if !got[p] {
			t.Errorf("pixel %v not lit", p)
		}
	}
}

func TestThresholdBarSelectedFramesTwiceAndEditedMarkIsFullHeight(t *testing.T) {
	b, _, _, _ := bar(20, 70, 50)
	b.SetSelected(true)
	got := litPixels(b, 101, 8)
	for _, p := range [][2]int16{{1, 0}, {1, 7}, {99, 0}, {99, 7}} { // second frame, full height
		if !got[p] {
			t.Errorf("selected frame: %v not lit", p)
		}
	}
	for y := int16(0); y < 8; y++ { // editing the low one: it is full height, the high one is a tick
		if !got[[2]int16{20, y}] {
			t.Errorf("low mark not full height at y=%d", y)
		}
	}
	if got[[2]int16{70, 0}] || got[[2]int16{70, 7}] {
		t.Error("high mark drawn full height while the low one is edited")
	}
	b.Interact(ui.ENTER) // now the high one
	got = litPixels(b, 101, 8)
	if !got[[2]int16{70, 0}] || !got[[2]int16{70, 7}] || got[[2]int16{20, 0}] {
		t.Error("after ENTER the high mark is the full-height one")
	}
}

func TestThresholdBarMarksStayInsideTheWidget(t *testing.T) {
	b, _, _, _ := bar(100, 100, 100)
	got := litPixels(b, 101, 8)
	for p := range got {
		if p[0] > 100 {
			t.Fatalf("pixel %v outside the bar", p)
		}
	}
	if !got[[2]int16{100, 5}] {
		t.Error("a threshold at the top of the range is at the last column")
	}
}

func TestThresholdBarEditing(t *testing.T) {
	b, low, high, _ := bar(20, 70, 50)

	if b.Interact(ui.NEXT) || *low != 20 {
		t.Fatal("an unselected bar takes no edit")
	}
	b.SetSelected(true)
	if !b.Interact(ui.NEXT) || *low != 21 {
		t.Errorf("NEXT on low: %d", *low)
	}
	b.Interact(ui.PREV)
	b.Interact(ui.PREV)
	if *low != 19 {
		t.Errorf("PREV twice: %d", *low)
	}
	for range 200 {
		b.Interact(ui.NEXT)
	}
	if *low != 70 {
		t.Errorf("low climbs to the high one and stops: %d", *low)
	}
	for range 200 {
		b.Interact(ui.PREV)
	}
	if *low != 0 {
		t.Errorf("low stops at min: %d", *low)
	}

	for range 30 {
		b.Interact(ui.NEXT)
	}
	if !b.Interact(ui.ENTER) || !b.EditingHigh() {
		t.Fatal("ENTER moves to the high mark")
	}
	for range 200 {
		b.Interact(ui.NEXT)
	}
	if *high != 100 {
		t.Errorf("high stops at max: %d", *high)
	}
	for range 200 {
		b.Interact(ui.PREV)
	}
	if *high != 30 || *low != 30 {
		t.Errorf("high stops at low: high %d low %d, want 30", *high, *low)
	}

	if !b.Interact(ui.ENTER) || b.Selected() {
		t.Error("ENTER on the high mark leaves the bar")
	}
	b.SetSelected(true)
	if b.EditingHigh() {
		t.Error("a bar is selected on its low mark")
	}
}

func TestThresholdBarEscapeLeaves(t *testing.T) {
	b, _, _, _ := bar(20, 70, 50)
	b.SetSelected(true)
	b.Interact(ui.ENTER)
	if !b.Interact(ui.ESC) || b.Selected() {
		t.Error("ESC leaves the bar")
	}
}

func TestThresholdBarWorksForFloatsAndSmallInts(t *testing.T) {
	lo, hi := float32(0.2), float32(0.7)
	f := NewThresholdBar(tbTheme, 101, 8, 0, 1, 0.01, &lo, &hi, func() float32 { return 0.5 })
	f.SetSelected(true)
	f.Interact(ui.NEXT)
	if lo < 0.209 || lo > 0.211 {
		t.Errorf("float step: %v", lo)
	}
	a, c := int16(-50), int16(50)
	n := NewThresholdBar(tbTheme, 101, 8, -100, 100, 5, &a, &c, nil) // nil value reads as zero
	n.SetSelected(true)
	n.Interact(ui.PREV)
	if a != -55 {
		t.Errorf("int16 with negative range: %d", a)
	}
	litPixels(n, 101, 8)
}

func TestNewThresholdBarMakesItsOwnThresholds(t *testing.T) {
	b := NewThresholdBar[int32](tbTheme, 101, 8, 0, 100, 1, nil, nil, nil)
	b.SetSelected(true)
	b.Interact(ui.NEXT)
	if *b.Low != 1 || *b.High != 100 {
		t.Errorf("own thresholds: %d %d", *b.Low, *b.High)
	}
}

func TestThresholdBarAllocatesNothing(t *testing.T) {
	b, _, _, v := bar(20, 70, 50)
	b.SetSelected(true)
	c := newCanvas(101, 8)
	ctx := ui.NewContext(c, 101, 8, 0, 0)
	uitest.ZeroAllocDraw(t, b, &ctx)
	if n := testing.AllocsPerRun(100, func() { *v++; b.Interact(ui.NEXT); b.Interact(ui.PREV) }); n != 0 {
		t.Errorf("Interact allocates %v", n)
	}
}
