package widget

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"testing"

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/internal/check"
	"github.com/itohio/tinygui/uitest"
)

var (
	btFG     = color.RGBA{230, 230, 230, 255}
	btBG     = color.RGBA{10, 12, 16, 255}
	btBorder = color.RGBA{40, 44, 60, 255}
	btAccent = color.RGBA{0, 190, 210, 255}
	btDim    = color.RGBA{90, 95, 110, 255}
)

func btTheme() *ui.Theme {
	return &ui.Theme{Font: thFont, LineH: 12, FG: btFG, BG: btBG, Border: btBorder, Accent: btAccent, Dim: btDim}
}

func drawButton(b *Button) *canvas {
	c := newCanvas(int16(b.Width), int16(b.Height))
	ctx := ui.NewContext(c, b.Width, b.Height, 0, 0)
	b.Draw(&ctx)
	return c
}

// litBox is the bounding box of the pixels of colour col strictly inside the
// outline (one pixel in from the edge).
func litBox(c *canvas, col color.RGBA) (x0, y0, x1, y1 int16, any bool) {
	x0, y0, x1, y1 = c.w, c.h, -1, -1
	for y := int16(1); y < c.h-1; y++ {
		for x := int16(1); x < c.w-1; x++ {
			if c.at(x, y) == col {
				x0, y0, x1, y1, any = min(x0, x), min(y0, y), max(x1, x), max(y1, y), true
			}
		}
	}
	return
}

// A button is an outline on the background; the cursor fills it with the
// theme's selected colours; disabled is dim.
func TestButtonLooksByState(t *testing.T) {
	th := btTheme()
	b := NewButton(40, 14, th, "OK", nil)
	n := drawButton(b)
	check.Equal(t, btBorder, n.at(0, 0), "outline")
	check.Equal(t, btBG, n.at(3, 3), "inside")
	_, _, _, _, text := litBox(n, btFG)
	check.True(t, text, "the label is drawn in the text colour")

	b.SetSelected(true)
	s := drawButton(b)
	check.Equal(t, btAccent, s.at(3, 3), "selected: filled with the accent")
	check.Equal(t, btAccent, s.at(0, 0), "selected: outline in the accent")
	_, _, _, _, onFill := litBox(s, btBG)
	check.True(t, onFill, "selected: the label is in the background colour")

	b.SetEnabled(false)
	d := drawButton(b)
	check.Equal(t, btDim, d.at(0, 0), "disabled: dim outline, even when selected")
	check.Equal(t, btBG, d.at(3, 3))
	_, _, _, _, dimText := litBox(d, btDim)
	check.True(t, dimText, "disabled: dim label")
}

// The label sits in the middle of the box, to within a pixel each way.
func TestButtonCentresItsLabel(t *testing.T) {
	for _, w := range []uint16{30, 41, 64} {
		b := NewButton(w, 16, btTheme(), "Go", nil)
		x0, y0, x1, y1, ok := litBox(drawButton(b), btFG)
		check.True(t, ok)
		left, right := x0-1, int16(w)-2-x1
		if d := left - right; d < -1 || d > 1 {
			t.Errorf("width %d: label %d..%d, %d px left and %d right", w, x0, x1, left, right)
		}
		top, bottom := y0-1, int16(16)-2-y1
		if d := top - bottom; d < -2 || d > 2 {
			t.Errorf("width %d: label rows %d..%d, %d px above and %d below", w, y0, y1, top, bottom)
		}
	}
}

func TestButtonPressedByEnterOnly(t *testing.T) {
	presses := 0
	b := NewButton(40, 14, btTheme(), "Go", func() { presses++ })
	check.True(t, b.Interact(ui.ENTER))
	check.Equal(t, 1, presses)
	check.False(t, b.Interact(ui.NEXT), "turning is not a press")
	check.Equal(t, 1, presses)
	check.True(t, b.Activate(), "Activate is what the navigator's Enter calls")
	check.Equal(t, 2, presses)
}

func TestDisabledButtonDoesNotPress(t *testing.T) {
	b := NewButton(40, 14, btTheme(), "Go", func() { t.Fatal("pressed while disabled") })
	b.SetEnabled(false)
	check.False(t, b.Enabled())
	check.False(t, b.Interact(ui.ENTER))
	check.False(t, b.Activate())
	b.SetEnabled(true)
	check.True(t, b.Enabled())
}

func TestButtonFollowsTheThemeAndTheLabel(t *testing.T) {
	th := btTheme()
	b := NewButton(40, 14, th, "A", nil)
	th.Border = color.RGBA{250, 190, 40, 255}
	check.Equal(t, th.Border, drawButton(b).at(0, 0), "the theme is shared, not copied")
	before := drawButton(b)
	b.SetLabel("B")
	check.False(t, slices.Equal(before.px, drawButton(b).px), "a new label draws differently")
}

func TestButtonDrawsAndPressesWithoutAllocating(t *testing.T) {
	b := NewButton(40, 14, btTheme(), "Go", func() {})
	b.SetSelected(true)
	c := newCanvas(40, 14)
	ctx := ui.NewContext(c, 40, 14, 0, 0)
	uitest.ZeroAllocDraw(t, b, &ctx)
	if n := testing.AllocsPerRun(100, func() { b.Interact(ui.ENTER); b.Activate() }); n != 0 {
		t.Fatalf("pressing allocates %v times", n)
	}
}

// TestWriteButtonRadioRender writes a picture (4x) of three buttons (rest,
// cursor, disabled) and a radio group in both of its looks into the directory
// named by THEME_DUMP; without it, it does nothing.
func TestWriteButtonRadioRender(t *testing.T) {
	dir := os.Getenv("THEME_DUMP")
	if dir == "" {
		t.Skip("THEME_DUMP is not set")
	}
	th := btTheme()
	c := newCanvas(160, 76)
	for i := range c.px {
		c.px[i] = btBG
	}
	for i, label := range []string{"Rest", "Cursor", "Off"} {
		b := NewButton(48, 16, th, label, nil)
		b.SetSelected(i == 1)
		b.SetEnabled(i != 2)
		sub := ui.NewContext(c, 160, 76, int16(i)*52, 2)
		b.Draw(&sub)
	}
	idx := 1
	for i, sel := range []bool{false, true} {
		r := NewRadioGroup(72, th, []string{"Low", "Mid", "High"}, WithRadioIndex(&idx))
		r.SetSelected(sel)
		sub := ui.NewContext(c, 160, 76, int16(i)*80, 28)
		r.Draw(&sub)
	}
	img := image.NewRGBA(image.Rect(0, 0, 640, 304))
	for y := 0; y < 304; y++ {
		for x := 0; x < 640; x++ {
			img.SetRGBA(x, y, c.px[(y/4)*160+x/4])
		}
	}
	f, err := os.Create(filepath.Join(dir, "after-button-radio.png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}
