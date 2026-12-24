package container_test

import (
	"bytes"
	"image/color"
	"testing"

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/container"
	"github.com/itohio/tinygui/fb"
	"github.com/itohio/tinygui/internal/check"
	"github.com/itohio/tinygui/layout"
	"github.com/itohio/tinygui/uitest"
	"github.com/itohio/tinygui/widget"
)

func TestContainerOfFitWidgetsMeasuresThem(t *testing.T) {
	l := widget.NewFitLabel(ui.DefaultFont, func() string { return "Mode" }, color.RGBA{255, 255, 255, 255})
	b := widget.NewFitButton(nil, "Go", nil)
	c := container.New[ui.Widget](0, 0,
		container.WithArranger[ui.Widget](layout.Row(4, layout.Start, layout.Center)),
		container.WithChildren[ui.Widget](l, b))
	lw, lh := l.Size()
	bw, bh := b.Size()
	w, h := c.Size()
	check.Equal(t, [2]uint16{lw + 4 + bw, max(lh, bh)}, [2]uint16{w, h})
	// the container.container tells its parent what it needs; a plain widget answers with its size
	hw, hh := ui.Hint(c)
	check.Equal(t, [2]uint16{w, h}, [2]uint16{hw, hh})
	b.SetLabel("Go on and on")
	nw, _ := c.Hint()
	if nw <= w {
		t.Fatalf("the container.container's hint ignored the button growing: %d then %d", w, nw)
	}
	pw, ph := ui.Hint(newSizedOnly(7, 5))
	check.Equal(t, [2]uint16{7, 5}, [2]uint16{pw, ph})
}

func TestFitWidgetsDoNotAllocateWhenDrawn(t *testing.T) {
	l := widget.NewFitLabel(ui.DefaultFont, func() string { return "Mode" }, color.RGBA{255, 255, 255, 255})
	b := widget.NewFitButton(nil, "Go", nil)
	c := container.New[ui.Widget](0, 0,
		container.WithArranger[ui.Widget](layout.Row(4, layout.Start, layout.Center)),
		container.WithChildren[ui.Widget](l, b))
	w, h := c.Size()
	ctx := ui.NewContext(fb.NewMono(64, 16, fb.Pages), w, h, 0, 0)
	uitest.ZeroAllocDraw(t, c, &ctx)
}

type sizedOnly struct{ ui.WidgetBase }

func newSizedOnly(w, h uint16) ui.Sizer { return &sizedOnly{ui.NewWidgetBase(w, h)} }

// A status line is a marker and three formatted numbers, each starting where the
// text before it ends. A container.container with the HList strategy places them from
// their own sizes, so the app works out no x offset.
func TestRowOfFitLabelsPlacesEachAfterTheTextBefore(t *testing.T) {
	th := ui.DefaultTheme
	vals := [3]int32{100, 532, 800}
	three := widget.Format{Decimals: 3}
	fs := [3]widget.Format{three, three, three}
	fs[0].Prefix, fs[1].Prefix, fs[2].Prefix, fs[2].Suffix = " [", " ", " ", "]"
	marker := widget.NewFitLabel(th.Font, func() string { return "o" }, fb.Lit)
	kids := []ui.Widget{marker}
	for i := range fs {
		kids = append(kids, widget.NewFitValueLabel(th, fs[i], func() int32 { return vals[i] }))
	}
	row := container.New[ui.Widget](128, 12, container.WithLayout[ui.Widget](layout.HList(0)), container.WithChildren[ui.Widget](kids...))

	for _, state := range []struct {
		v    int32
		text [3]string
	}{
		{100, [3]string{" [0.100", " 0.532", " 0.800]"}},
		{99999, [3]string{" [99.999", " 0.532", " 0.800]"}}, // a wider first number moves the others
	} {
		vals[0] = state.v
		got, want := fb.NewMono(128, 16, fb.Pages), fb.NewMono(128, 16, fb.Pages)
		ctx := ui.NewContext(got, 128, 16, 2, 1)
		row.Draw(&ctx)
		// by hand: the same text, each piece at the measured width of the one before
		x := int16(2)
		ui.DrawText(want, th.Font, x, 1+int16(th.Font.GetYAdvance()), "o", fb.Lit)
		x += ui.TextWidth(th.Font, "o")
		for _, s := range state.text {
			ui.DrawText(want, th.Font, x, 1+th.LineH-3, s, fb.Lit)
			x += ui.TextWidth(th.Font, s)
		}
		if !bytes.Equal(got.Bytes(), want.Bytes()) {
			t.Fatalf("row %v differs from the hand-placed text", state.text)
		}
	}
}
