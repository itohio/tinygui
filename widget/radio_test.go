package widget

import (
	"testing"

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/internal/check"
	"github.com/itohio/tinygui/uitest"
)

func drawRadio(r *RadioGroup) *canvas {
	c := newCanvas(int16(r.Width), int16(r.Height))
	ctx := ui.NewContext(c, r.Width, r.Height, 0, 0)
	r.Draw(&ctx)
	return c
}

// markPixels is how many pixels of the 7 by 7 mark of option i are col.
func markPixels(c *canvas, th *ui.Theme, i int, col [4]uint8) int {
	n := 0
	y0 := int16(i)*th.LineH + (th.LineH-7)/2
	for y := y0; y < y0+7; y++ {
		for x := int16(2); x < 9; x++ {
			if p := c.at(x, y); p.R == col[0] && p.G == col[1] && p.B == col[2] {
				n++
			}
		}
	}
	return n
}

// Each option has a ring; the chosen one has a dot in it.
func TestRadioMarksTheChosenOption(t *testing.T) {
	th := btTheme()
	idx := 1
	r := NewRadioGroup(80, th, []string{"Low", "Mid", "High"}, WithRadioIndex(&idx))
	check.Equal(t, uint16(3*12), r.Height, "one line per option")
	c := drawRadio(r)
	fg := [4]uint8{btFG.R, btFG.G, btFG.B, 255}
	ring := markPixels(c, th, 0, fg)
	check.True(t, ring >= 12 && ring <= 20, "an empty mark is a ring: %d pixels", ring)
	check.Equal(t, ring, markPixels(c, th, 2, fg), "the other empty option")
	check.Equal(t, ring+9, markPixels(c, th, 1, fg), "the chosen option has a 3 by 3 dot more")
	idx = 2 // changed behind its back
	c = drawRadio(r)
	check.Equal(t, ring+9, markPixels(c, th, 2, fg), "the dot follows the bound index")
	check.Equal(t, ring, markPixels(c, th, 1, fg))
}

// Turning chooses: DOWN and NEXT go on, UP and PREV go back, wrapping; the bound
// index and the callback follow.
func TestRadioTurnChoosesAndWraps(t *testing.T) {
	idx := 0
	var got []string
	r := NewRadioGroup(80, btTheme(), []string{"a", "b", "c"}, WithRadioIndex(&idx),
		WithRadioChange(func(i int, s string) { got = append(got, s) }))
	check.True(t, r.Interact(ui.DOWN))
	check.Equal(t, 1, idx)
	check.True(t, r.Interact(ui.NEXT))
	check.Equal(t, 2, idx)
	check.True(t, r.Interact(ui.NEXT))
	check.Equal(t, 0, idx, "wraps past the last")
	check.True(t, r.Interact(ui.UP))
	check.Equal(t, 2, idx, "wraps before the first")
	check.True(t, r.Interact(ui.PREV))
	check.Equal(t, 1, idx)
	check.Equal(t, []string{"b", "c", "a", "c", "b"}, got)
	check.False(t, r.Interact(ui.ENTER), "ENTER is the navigator's")
}

func TestDisabledRadioNeitherTurnsNorLooksLive(t *testing.T) {
	th := btTheme()
	idx := 0
	r := NewRadioGroup(80, th, []string{"a", "b"}, WithRadioIndex(&idx), WithRadioDisabled())
	check.False(t, r.Enabled())
	check.False(t, r.Interact(ui.NEXT))
	check.Equal(t, 0, idx)
	dim := [4]uint8{btDim.R, btDim.G, btDim.B, 255}
	check.True(t, markPixels(drawRadio(r), th, 0, dim) > 0, "a disabled group draws in the dim colour")
	r.SetEnabled(true)
	check.True(t, r.Interact(ui.NEXT))
	check.Equal(t, 1, idx)
}

// With the cursor on the group, the chosen row is filled with the theme's
// selected colours; without it nothing is filled.
func TestRadioCursorFillsTheChosenRow(t *testing.T) {
	th := btTheme()
	idx := 1
	r := NewRadioGroup(80, th, []string{"a", "b", "c"}, WithRadioIndex(&idx))
	c := drawRadio(r)
	check.Equal(t, btBG, c.at(70, 12+6), "no cursor, no fill")
	r.SetSelected(true)
	c = drawRadio(r)
	check.Equal(t, btAccent, c.at(70, 12+6), "the chosen row is filled with the accent")
	check.Equal(t, btBG, c.at(70, 6), "other rows are not")
	check.Equal(t, 0, markPixels(c, th, 1, [4]uint8{btFG.R, btFG.G, btFG.B, 255}), "on the fill the mark is in the background colour")
	check.True(t, markPixels(c, th, 1, [4]uint8{btBG.R, btBG.G, btBG.B, 255}) > 0)
}

func TestRadioDrawsAndTurnsWithoutAllocating(t *testing.T) {
	idx := 0
	r := NewRadioGroup(80, btTheme(), []string{"a", "b", "c"}, WithRadioIndex(&idx))
	r.SetSelected(true)
	c := newCanvas(80, 36)
	ctx := ui.NewContext(c, 80, 36, 0, 0)
	uitest.ZeroAllocDraw(t, r, &ctx)
	if n := testing.AllocsPerRun(100, func() { r.Interact(ui.NEXT) }); n != 0 {
		t.Fatalf("turning allocates %v times", n)
	}
}
