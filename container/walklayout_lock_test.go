package container

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"image/color"
	"testing"

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/layout"
)

// flDisplay is a 60x40 display that keeps its pixels, to hash a frame.
type flDisplay struct{ px [60 * 40]color.RGBA }

func (*flDisplay) Size() (int16, int16) { return 60, 40 }
func (d *flDisplay) SetPixel(x, y int16, c color.RGBA) {
	if x >= 0 && y >= 0 && x < 60 && y < 40 {
		d.px[int(y)*60+int(x)] = c
	}
}
func (*flDisplay) Display() error { return nil }
func (d *flDisplay) FillRectangle(x, y, w, h int16, c color.RGBA) error {
	for j := y; j < y+h; j++ {
		for i := x; i < x+w; i++ {
			d.SetPixel(i, j, c)
		}
	}
	return nil
}
func (*flDisplay) FillRectangleWithBuffer(int16, int16, int16, int16, []color.RGBA) error {
	return nil
}
func (d *flDisplay) FillScreen(c color.RGBA) { d.FillRectangle(0, 0, 60, 40, c) }

func (d *flDisplay) hash() string {
	h := sha256.New()
	for _, p := range d.px {
		h.Write([]byte{p.R, p.G, p.B, p.A})
	}
	return hex.EncodeToString(h.Sum(nil))[:12]
}

// flCell fills its box in a colour of its own, brighter when selected.
type flCell struct {
	ui.WidgetBase
	id int
}

func (c *flCell) Draw(ctx ui.Context) {
	x, y := ctx.DisplayPos()
	w, h := c.Size()
	col := color.RGBA{R: uint8(40 + c.id*40), G: 70, B: 110, A: 255}
	if c.Selected() {
		col = color.RGBA{R: uint8(140 + c.id*20), G: 220, B: 170, A: 255}
	}
	ui.FillRect(ctx.D(), x, y, int16(w), int16(h), col)
}

// fullAfterThree stacks children 2 px apart and reports the context full (without
// moving) once the next child would pass y = 30: with 10 px children the third child's
// layout call is the first that says so, and every child after it would be laid out
// on the same spot if the walk went on.
func fullAfterThree(ctx ui.Context, w ui.Sizer) bool {
	_, h := w.Size()
	x, y := ctx.Pos()
	if y+int16(h)+2 > 30 {
		return false
	}
	return ctx.SetPos(x, y+int16(h)+2)
}

var _ layout.Strategy = fullAfterThree

// flCells are five children: the three that fit, then two wider ones that don't, so
// a walk that goes on past the full point gives a wider content than one that stops.
func flCells() []ui.Widget {
	var ws []ui.Widget
	for i, sz := range [][2]uint16{{10, 10}, {10, 10}, {10, 10}, {30, 10}, {50, 10}} {
		ws = append(ws, &flCell{WidgetBase: ui.NewWidgetBase(sz[0], sz[1]), id: i})
	}
	return ws
}

// The layout stop on a full context, as it was before the layout walk was shared
// (da126444): sizing goes on past it, so every child counts toward the content size;
// finding where a child starts stops at it, so a child past it is not found and a
// ScrollChoice does not scroll to it; drawing skips the children past it. A change to
// the stop in the walk shows in one of these numbers.
func TestFullLayoutSizesAllChildrenButFindsNoneBeyondTheFullPoint(t *testing.T) {
	var got []string

	// sizing: container.New measures its children when a side is 0, Scroll measures its content
	c := New[ui.Widget](0, 0, WithLayout[ui.Widget](fullAfterThree), WithChildren[ui.Widget](flCells()...))
	got = append(got, fmt.Sprintf("container.New(0,0): %dx%d", c.Width, c.Height))
	c = New[ui.Widget](0, 20, WithLayout[ui.Widget](fullAfterThree), WithChildren[ui.Widget](flCells()...))
	got = append(got, fmt.Sprintf("container.New(0,20): %dx%d", c.Width, c.Height))
	s := NewScroll(20, 20, fullAfterThree, flCells()...)
	s.Scroll(100, 100)
	ox, oy := s.ScrollOffset()
	got = append(got, fmt.Sprintf("scroll content %dx%d, scrolled to %d,%d", s.contentW, s.contentH, ox, oy))

	// ScrollChoice: a child past the full point is never scrolled to
	sc := NewScrollChoice(20, 20, fullAfterThree, flCells())
	frame := func(what string) {
		d := &flDisplay{}
		ctx := ui.NewContext(d, 60, 40, 3, 2)
		sc.Draw(&ctx)
		ox, oy := sc.ScrollOffset()
		got = append(got, fmt.Sprintf("choice %s idx%d off%d,%d %s", what, sc.Index(), ox, oy, d.hash()))
	}
	frame("new")
	for _, i := range []int{1, 2, 3, 4, 0, 4, 2} {
		sc.SetIndex(i)
		frame(fmt.Sprintf("set%d", i))
	}

	for i := range got {
		if i >= len(fullLayoutLock) || got[i] != fullLayoutLock[i] {
			w := ""
			if i < len(fullLayoutLock) {
				w = fullLayoutLock[i]
			}
			t.Errorf("line %d:\n   got  %q\n   lock %q", i, got[i], w)
		}
	}
	if len(got) != len(fullLayoutLock) {
		t.Errorf("%d lines locked, %d produced", len(fullLayoutLock), len(got))
	}
}

var fullLayoutLock = []string{
	"container.New(0,0): 50x34",
	"container.New(0,20): 50x20",
	"scroll content 50x34, scrolled to 30,14",
	"choice new idx0 off0,0 c427ecc7182c",
	"choice set1 idx1 off0,2 1d36e3764a3b",
	"choice set2 idx2 off0,14 304ad71bedeb",
	"choice set3 idx3 off0,14 0c248a7e0586",
	"choice set4 idx4 off0,14 0c248a7e0586",
	"choice set0 idx0 off0,0 c427ecc7182c",
	"choice set4 idx4 off0,0 960b3e4e3778",
	"choice set2 idx2 off0,14 304ad71bedeb",
}
