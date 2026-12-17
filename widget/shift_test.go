package widget

import (
	"slices"
	"testing"

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/uitest"
)

// A widget drawn through ui.Shift lands where the same widget drawn by hand at
// the moved position does, for offsets of either sign.
func TestShiftDrawsTheWidgetMoved(t *testing.T) {
	for _, off := range [][2]int16{{0, 4}, {3, 0}, {5, 7}, {-2, -1}} {
		b := NewButton(30, 12, btTheme(), "Go", nil)
		b.SetSelected(true)
		got, want := newCanvas(60, 40), newCanvas(60, 40)
		gc := ui.NewContext(got, 60, 40, 10, 12)
		ui.Shift(b, off[0], off[1]).Draw(&gc)
		wc := ui.NewContext(want, 60, 40, 10+off[0], 12+off[1])
		b.Draw(&wc)
		if !slices.Equal(want.px, got.px) {
			t.Fatalf("offset %v: differs from the widget drawn by hand at the moved position", off)
		}
		if slices.Equal(got.px, newCanvas(60, 40).px) {
			t.Fatalf("offset %v: nothing drawn", off)
		}
	}
}

func TestShiftKeepsTheWidgetsSizeAndBehaviour(t *testing.T) {
	pressed := false
	b := NewButton(30, 12, btTheme(), "Go", func() { pressed = true })
	s := ui.Shift(b, 2, 3)
	if w, h := s.Size(); w != 30 || h != 12 {
		t.Fatalf("size %d x %d", w, h)
	}
	if !s.Interact(ui.ENTER) || !pressed {
		t.Fatal("the shifted widget did not pass ENTER on")
	}
}

func TestShiftDrawAllocatesNothing(t *testing.T) {
	b := NewButton(30, 12, btTheme(), "Go", nil)
	c := newCanvas(60, 40)
	ctx := ui.NewContext(c, 60, 40, 5, 5)
	uitest.ZeroAllocDraw(t, ui.Shift(b, 0, 4), &ctx)
}

// probe records where a context made for a child by Clone starts.
type probe struct {
	ui.WidgetBase
	x, y int16
}

func (p *probe) Draw(ctx ui.Context) {
	p.x, p.y = ctx.Clone(p, 4, 4).DisplayPos()
}

func TestShiftedContextClonesAtTheMovedPosition(t *testing.T) {
	p := &probe{WidgetBase: ui.NewWidgetBase(4, 4)}
	ctx := ui.NewContext(newCanvas(20, 20), 20, 20, 3, 2)
	ui.Shift(p, 5, 7).Draw(&ctx)
	if p.x != 8 || p.y != 9 {
		t.Fatalf("child context at %d, %d, want 8, 9", p.x, p.y)
	}
}
