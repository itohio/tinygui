package container

import (
	"image/color"
	"testing"

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/fb"
	"github.com/itohio/tinygui/internal/check"
	"github.com/itohio/tinygui/layout"
	"github.com/itohio/tinygui/uitest"
	"github.com/itohio/tinygui/widget"
)

func TestContainerOfFitWidgetsMeasuresThem(t *testing.T) {
	l := widget.NewFitLabel(ui.DefaultFont, func() string { return "Mode" }, color.RGBA{255, 255, 255, 255})
	b := widget.NewFitButton(nil, "Go", nil)
	c := New[ui.Widget](0, 0,
		WithArranger[ui.Widget](layout.Row(4, layout.Start, layout.Center)),
		WithChildren[ui.Widget](l, b))
	lw, lh := l.Size()
	bw, bh := b.Size()
	w, h := c.Size()
	check.Equal(t, [2]uint16{lw + 4 + bw, max(lh, bh)}, [2]uint16{w, h})
	// the container tells its parent what it needs; a plain widget answers with its size
	hw, hh := ui.Hint(c)
	check.Equal(t, [2]uint16{w, h}, [2]uint16{hw, hh})
	b.SetLabel("Go on and on")
	nw, _ := c.Hint()
	if nw <= w {
		t.Fatalf("the container's hint ignored the button growing: %d then %d", w, nw)
	}
	pw, ph := ui.Hint(newSizedOnly(7, 5))
	check.Equal(t, [2]uint16{7, 5}, [2]uint16{pw, ph})
}

func TestFitWidgetsDoNotAllocateWhenDrawn(t *testing.T) {
	l := widget.NewFitLabel(ui.DefaultFont, func() string { return "Mode" }, color.RGBA{255, 255, 255, 255})
	b := widget.NewFitButton(nil, "Go", nil)
	c := New[ui.Widget](0, 0,
		WithArranger[ui.Widget](layout.Row(4, layout.Start, layout.Center)),
		WithChildren[ui.Widget](l, b))
	w, h := c.Size()
	ctx := ui.NewContext(fb.NewMono(64, 16, fb.Pages), w, h, 0, 0)
	uitest.ZeroAllocDraw(t, c, &ctx)
}

type sizedOnly struct{ ui.WidgetBase }

func newSizedOnly(w, h uint16) ui.Sizer { return &sizedOnly{ui.NewWidgetBase(w, h)} }
