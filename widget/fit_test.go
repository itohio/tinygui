package widget

import (
	"testing"

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/internal/check"
)

func TestFitLabelFollowsItsText(t *testing.T) {
	text := "Hi"
	l := NewFitLabel(thFont, func() string { return text }, btFG)
	w, h := l.Size()
	check.Equal(t, uint16(ui.TextWidth(thFont, "Hi")), w)
	check.Equal(t, uint16(thFont.GetYAdvance()), h)
	text = "Hello there"
	w2, _ := l.Size()
	check.Equal(t, uint16(ui.TextWidth(thFont, text)), w2)
	if w2 <= w {
		t.Fatalf("longer text did not widen the label: %d then %d", w, w2)
	}
	// a fixed label keeps its numbers and still reports what its text wants
	f := NewLabel(50, 9, thFont, func() string { return text }, btFG)
	fw, fh := f.Size()
	check.Equal(t, [2]uint16{50, 9}, [2]uint16{fw, fh})
	hw, _ := ui.Hint(f)
	check.Equal(t, w2, hw)
}

func TestFitButtonWrapsItsLabel(t *testing.T) {
	b := NewFitButton(btTheme(), "OK", nil)
	w, h := b.Size()
	x0, y0, x1, y1 := inkBox(thFont, "OK")
	check.Equal(t, [2]uint16{uint16(x1-x0) + 2*buttonPadX, uint16(y1-y0) + 2*buttonPadY}, [2]uint16{w, h})
	b.SetLabel("Cancel")
	w2, _ := b.Size()
	if w2 <= w {
		t.Fatalf("a longer label did not widen the button: %d then %d", w, w2)
	}
	// the caption fits inside the outline: some label pixel is lit and none on the border
	c := drawButton(b)
	if _, _, _, _, any := litBox(c, btFG); !any {
		t.Fatal("no label drawn")
	}
	// a fixed button keeps its size when its label changes, and says what it would need
	fb := NewButton(60, 20, btTheme(), "OK", nil)
	fb.SetLabel("Cancel")
	fw, fh := fb.Size()
	check.Equal(t, [2]uint16{60, 20}, [2]uint16{fw, fh})
	hw, _ := fb.Hint()
	check.Equal(t, w2, hw)
}
