package container

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"image/color"
	"strings"
	"testing"

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/layout"
)

// lockDisplay is a 40x40 display that keeps its pixels, to hash a frame.
type lockDisplay struct{ px [40 * 40]color.RGBA }

func (*lockDisplay) Size() (int16, int16) { return 40, 40 }
func (d *lockDisplay) SetPixel(x, y int16, c color.RGBA) {
	if x >= 0 && y >= 0 && x < 40 && y < 40 {
		d.px[int(y)*40+int(x)] = c
	}
}
func (*lockDisplay) Display() error { return nil }
func (d *lockDisplay) FillRectangle(x, y, w, h int16, c color.RGBA) error {
	for j := y; j < y+h; j++ {
		for i := x; i < x+w; i++ {
			d.SetPixel(i, j, c)
		}
	}
	return nil
}
func (d *lockDisplay) FillRectangleWithBuffer(int16, int16, int16, int16, []color.RGBA) error {
	return nil
}
func (d *lockDisplay) FillScreen(c color.RGBA) { d.FillRectangle(0, 0, 40, 40, c) }

func (d *lockDisplay) hash() string {
	h := sha256.New()
	for _, p := range d.px {
		h.Write([]byte{p.R, p.G, p.B, p.A})
	}
	return hex.EncodeToString(h.Sum(nil))[:12]
}

// lockCell draws its box in a colour of its own, brighter when selected.
type lockCell struct {
	ui.WidgetBase
	id int
}

func (c *lockCell) Draw(ctx ui.Context) {
	x, y := ctx.DisplayPos()
	w, h := c.Size()
	col := color.RGBA{R: uint8(30 + c.id*40), G: 60, B: 90, A: 255}
	if c.Selected() {
		col = color.RGBA{R: uint8(130 + c.id*20), G: 220, B: 160, A: 255}
	}
	ui.FillRect(ctx.D(), x, y, int16(w), int16(h), col)
}

// choiceScenario is one ScrollChoice and what drives it.
type choiceScenario struct {
	name     string
	vw, vh   uint16
	lay      layout.Strategy
	sizes    [][2]uint16
	external bool
	disabled bool
}

var choiceScenarios = []choiceScenario{
	{"vlist-external", 20, 24, layout.VList(2), [][2]uint16{{20, 10}, {20, 10}, {20, 10}, {20, 10}, {20, 10}}, true, false},
	{"hlist", 24, 10, layout.HList(3), [][2]uint16{{10, 10}, {10, 10}, {10, 10}, {10, 10}}, false, false},
	{"vlist-mixed", 20, 16, layout.VList(2), [][2]uint16{{10, 6}, {20, 14}, {12, 8}, {20, 20}}, false, false},
	{"vlist-disabled", 20, 24, layout.VList(2), [][2]uint16{{20, 10}, {20, 10}, {20, 10}, {20, 10}}, false, true},
}

// choiceTrace drives a scenario through the same steps and records, after each:
// what it returned, the container's and the selector's index, the bound external
// index, the scroll offsets, whether a child is active, the change callbacks so far
// and a hash of the frame.
func choiceTrace(s choiceScenario) []string {
	var widgets []ui.Widget
	for i, sz := range s.sizes {
		widgets = append(widgets, &lockCell{WidgetBase: ui.NewWidgetBase(sz[0], sz[1]), id: i})
	}
	ext := 1
	var changes []string
	opts := []ScrollChoiceOption{WithScrollChoiceChange(func(i int, _ ui.Widget) { changes = append(changes, fmt.Sprint(i)) })}
	if s.external {
		opts = append(opts, WithScrollChoiceIndex(&ext))
	}
	if s.disabled {
		opts = append(opts, WithScrollChoiceDisabled())
	}
	sc := NewScrollChoice(s.vw, s.vh, s.lay, widgets, opts...)
	var out []string
	record := func(step, ret string) {
		d := &lockDisplay{}
		ctx := ui.NewContext(d, 40, 40, 3, 2)
		sc.Draw(&ctx)
		ox, oy := sc.ScrollOffset()
		out = append(out, fmt.Sprintf("%s %s idx%d sel%d ext%d off%d,%d active%v chg[%s] %s",
			step, ret, sc.Index(), sc.selector.Index(), ext, ox, oy, sc.Active(), strings.Join(changes, ","), d.hash()))
	}
	record("new", "-")
	for _, st := range []struct {
		name string
		cmd  ui.UserCommand
	}{
		{"down", ui.DOWN}, {"down", ui.DOWN}, {"down", ui.DOWN}, {"down", ui.DOWN}, {"down", ui.DOWN},
		{"up", ui.UP}, {"up", ui.UP}, {"up", ui.UP}, {"next", ui.NEXT}, {"prev", ui.PREV},
		{"left", ui.LEFT}, {"right", ui.RIGHT}, {"right", ui.RIGHT},
		{"enter", ui.ENTER}, {"down-active", ui.DOWN}, {"back-active", ui.BACK}, {"esc", ui.ESC},
		{"back", ui.BACK}, {"idle", ui.IDLE},
	} {
		record(st.name, fmt.Sprint(sc.Interact(st.cmd)))
	}
	for _, i := range []int{2, 4, 0, 3, -1, 1, 99} {
		sc.SetIndex(i)
		record(fmt.Sprintf("setindex%d", i), "-")
	}
	if !s.disabled {
		sc.SetEnabled(false)
		record("disable", fmt.Sprint(sc.Enabled()))
		record("down-disabled", fmt.Sprint(sc.Interact(ui.DOWN)))
		record("next-disabled", fmt.Sprint(sc.Interact(ui.NEXT)))
		sc.SetEnabled(true)
		record("enable", fmt.Sprint(sc.Enabled()))
	} else {
		sc.SetEnabled(true)
		record("enable", fmt.Sprint(sc.Enabled()))
		record("down-enabled", fmt.Sprint(sc.Interact(ui.DOWN)))
	}
	return out
}

// The behaviour and pixel lock for ScrollChoice: the index of the container and of
// its selector, the bound index, the offsets, the callbacks, the return values and the
// frame after every step. The lines below were taken before the two indices were
// merged; the change must leave them as they are.
func TestScrollChoiceStepsAsLocked(t *testing.T) {
	for _, s := range choiceScenarios {
		got, want := choiceTrace(s), choiceLock[s.name]
		if len(got) != len(want) {
			t.Errorf("%s: %d steps locked, %d run", s.name, len(want), len(got))
		}
		for i := range got {
			if i >= len(want) || got[i] != want[i] {
				w := ""
				if i < len(want) {
					w = want[i]
				}
				t.Errorf("%s step %d:\n   got  %q\n   lock %q", s.name, i, got[i], w)
			}
		}
	}
}

var choiceLock = map[string][]string{
	"vlist-external": {
		"new - idx1 sel1 ext1 off0,0 activefalse chg[] db00b7af6e6a",
		"down true idx0 sel0 ext0 off0,0 activefalse chg[0] 2a5ef385b3cc",
		"down true idx4 sel4 ext4 off0,34 activefalse chg[0,4] 53720273f018",
		"down true idx3 sel3 ext3 off0,34 activefalse chg[0,4,3] e1bd5e4902b2",
		"down true idx2 sel2 ext2 off0,24 activefalse chg[0,4,3,2] f379af014c3b",
		"down true idx1 sel1 ext1 off0,12 activefalse chg[0,4,3,2,1] edf7f57ccdf4",
		"up true idx2 sel2 ext2 off0,12 activefalse chg[0,4,3,2,1,2] d5e4166d81b1",
		"up true idx3 sel3 ext3 off0,22 activefalse chg[0,4,3,2,1,2,3] 2c4d83b2c0b8",
		"up true idx4 sel4 ext4 off0,34 activefalse chg[0,4,3,2,1,2,3,4] 53720273f018",
		"next true idx0 sel0 ext0 off0,0 activefalse chg[0,4,3,2,1,2,3,4,0] 2a5ef385b3cc",
		"prev true idx4 sel4 ext4 off0,34 activefalse chg[0,4,3,2,1,2,3,4,0,4] 53720273f018",
		"left true idx3 sel3 ext3 off0,34 activefalse chg[0,4,3,2,1,2,3,4,0,4,3] e1bd5e4902b2",
		"right true idx4 sel4 ext4 off0,34 activefalse chg[0,4,3,2,1,2,3,4,0,4,3,4] 53720273f018",
		"right true idx0 sel0 ext0 off0,0 activefalse chg[0,4,3,2,1,2,3,4,0,4,3,4,0] 2a5ef385b3cc",
		"enter false idx0 sel0 ext0 off0,0 activetrue chg[0,4,3,2,1,2,3,4,0,4,3,4,0] 2a5ef385b3cc",
		"down-active false idx0 sel0 ext0 off0,0 activetrue chg[0,4,3,2,1,2,3,4,0,4,3,4,0] 2a5ef385b3cc",
		"back-active false idx0 sel0 ext0 off0,0 activetrue chg[0,4,3,2,1,2,3,4,0,4,3,4,0] 2a5ef385b3cc",
		"esc true idx0 sel0 ext0 off0,0 activetrue chg[0,4,3,2,1,2,3,4,0,4,3,4,0] 72ef401e9941",
		"back false idx0 sel0 ext0 off0,0 activetrue chg[0,4,3,2,1,2,3,4,0,4,3,4,0] 72ef401e9941",
		"idle false idx0 sel0 ext0 off0,0 activetrue chg[0,4,3,2,1,2,3,4,0,4,3,4,0] 72ef401e9941",
		"setindex2 - idx2 sel2 ext2 off0,10 activetrue chg[0,4,3,2,1,2,3,4,0,4,3,4,0] 0210ab529055",
		"setindex4 - idx4 sel4 ext4 off0,34 activetrue chg[0,4,3,2,1,2,3,4,0,4,3,4,0] 53720273f018",
		"setindex0 - idx0 sel0 ext0 off0,0 activetrue chg[0,4,3,2,1,2,3,4,0,4,3,4,0] 2a5ef385b3cc",
		"setindex3 - idx3 sel3 ext3 off0,22 activetrue chg[0,4,3,2,1,2,3,4,0,4,3,4,0] 2c4d83b2c0b8",
		"setindex-1 - idx-1 sel0 ext0 off0,22 activefalse chg[0,4,3,2,1,2,3,4,0,4,3,4,0] 7d50fda5a595",
		"setindex1 - idx1 sel1 ext1 off0,12 activefalse chg[0,4,3,2,1,2,3,4,0,4,3,4,0] edf7f57ccdf4",
		"setindex99 - idx4 sel4 ext4 off0,34 activefalse chg[0,4,3,2,1,2,3,4,0,4,3,4,0] 53720273f018",
		"disable false idx4 sel4 ext4 off0,34 activefalse chg[0,4,3,2,1,2,3,4,0,4,3,4,0] 53720273f018",
		"down-disabled false idx4 sel4 ext4 off0,34 activefalse chg[0,4,3,2,1,2,3,4,0,4,3,4,0] 53720273f018",
		"next-disabled true idx4 sel4 ext4 off0,34 activefalse chg[0,4,3,2,1,2,3,4,0,4,3,4,0] 53720273f018",
		"enable true idx4 sel4 ext4 off0,34 activefalse chg[0,4,3,2,1,2,3,4,0,4,3,4,0] 53720273f018",
	},
	"hlist": {
		"new - idx0 sel0 ext1 off0,0 activefalse chg[] 40ad482be52b",
		"down true idx3 sel3 ext1 off25,0 activefalse chg[3] dfb25e8add4d",
		"down true idx2 sel2 ext1 off25,0 activefalse chg[3,2] 86fd493639a5",
		"down true idx1 sel1 ext1 off13,0 activefalse chg[3,2,1] 2c8fa762c2dd",
		"down true idx0 sel0 ext1 off0,0 activefalse chg[3,2,1,0] 40ad482be52b",
		"down true idx3 sel3 ext1 off25,0 activefalse chg[3,2,1,0,3] dfb25e8add4d",
		"up true idx0 sel0 ext1 off0,0 activefalse chg[3,2,1,0,3,0] 40ad482be52b",
		"up true idx1 sel1 ext1 off0,0 activefalse chg[3,2,1,0,3,0,1] c73d2c04ca9e",
		"up true idx2 sel2 ext1 off12,0 activefalse chg[3,2,1,0,3,0,1,2] 9b4cd5cf320d",
		"next true idx3 sel3 ext1 off25,0 activefalse chg[3,2,1,0,3,0,1,2,3] dfb25e8add4d",
		"prev true idx2 sel2 ext1 off25,0 activefalse chg[3,2,1,0,3,0,1,2,3,2] 86fd493639a5",
		"left true idx1 sel1 ext1 off13,0 activefalse chg[3,2,1,0,3,0,1,2,3,2,1] 2c8fa762c2dd",
		"right true idx2 sel2 ext1 off13,0 activefalse chg[3,2,1,0,3,0,1,2,3,2,1,2] e414e791bf6f",
		"right true idx3 sel3 ext1 off25,0 activefalse chg[3,2,1,0,3,0,1,2,3,2,1,2,3] dfb25e8add4d",
		"enter false idx3 sel3 ext1 off25,0 activetrue chg[3,2,1,0,3,0,1,2,3,2,1,2,3] dfb25e8add4d",
		"down-active false idx3 sel3 ext1 off25,0 activetrue chg[3,2,1,0,3,0,1,2,3,2,1,2,3] dfb25e8add4d",
		"back-active false idx3 sel3 ext1 off25,0 activetrue chg[3,2,1,0,3,0,1,2,3,2,1,2,3] dfb25e8add4d",
		"esc true idx3 sel3 ext1 off25,0 activetrue chg[3,2,1,0,3,0,1,2,3,2,1,2,3] fd31f5af35b3",
		"back false idx3 sel3 ext1 off25,0 activetrue chg[3,2,1,0,3,0,1,2,3,2,1,2,3] fd31f5af35b3",
		"idle false idx3 sel3 ext1 off25,0 activetrue chg[3,2,1,0,3,0,1,2,3,2,1,2,3] fd31f5af35b3",
		"setindex2 - idx2 sel2 ext1 off25,0 activetrue chg[3,2,1,0,3,0,1,2,3,2,1,2,3] 86fd493639a5",
		"setindex4 - idx3 sel3 ext1 off25,0 activetrue chg[3,2,1,0,3,0,1,2,3,2,1,2,3] dfb25e8add4d",
		"setindex0 - idx0 sel0 ext1 off0,0 activetrue chg[3,2,1,0,3,0,1,2,3,2,1,2,3] 40ad482be52b",
		"setindex3 - idx3 sel3 ext1 off25,0 activetrue chg[3,2,1,0,3,0,1,2,3,2,1,2,3] dfb25e8add4d",
		"setindex-1 - idx-1 sel0 ext1 off25,0 activefalse chg[3,2,1,0,3,0,1,2,3,2,1,2,3] fd31f5af35b3",
		"setindex1 - idx1 sel1 ext1 off13,0 activefalse chg[3,2,1,0,3,0,1,2,3,2,1,2,3] 2c8fa762c2dd",
		"setindex99 - idx3 sel3 ext1 off25,0 activefalse chg[3,2,1,0,3,0,1,2,3,2,1,2,3] dfb25e8add4d",
		"disable false idx3 sel3 ext1 off25,0 activefalse chg[3,2,1,0,3,0,1,2,3,2,1,2,3] dfb25e8add4d",
		"down-disabled false idx3 sel3 ext1 off25,0 activefalse chg[3,2,1,0,3,0,1,2,3,2,1,2,3] dfb25e8add4d",
		"next-disabled true idx3 sel3 ext1 off25,0 activefalse chg[3,2,1,0,3,0,1,2,3,2,1,2,3] dfb25e8add4d",
		"enable true idx3 sel3 ext1 off25,0 activefalse chg[3,2,1,0,3,0,1,2,3,2,1,2,3] dfb25e8add4d",
	},
	"vlist-mixed": {
		"new - idx0 sel0 ext1 off0,0 activefalse chg[] 6924d14d94b0",
		"down true idx3 sel3 ext1 off0,34 activefalse chg[3] 3f844072b2a7",
		"down true idx2 sel2 ext1 off0,24 activefalse chg[3,2] bc848ef72f77",
		"down true idx1 sel1 ext1 off0,8 activefalse chg[3,2,1] 3e6b2234b70f",
		"down true idx0 sel0 ext1 off0,0 activefalse chg[3,2,1,0] 6924d14d94b0",
		"down true idx3 sel3 ext1 off0,34 activefalse chg[3,2,1,0,3] 3f844072b2a7",
		"up true idx0 sel0 ext1 off0,0 activefalse chg[3,2,1,0,3,0] 6924d14d94b0",
		"up true idx1 sel1 ext1 off0,6 activefalse chg[3,2,1,0,3,0,1] f59d305d17b4",
		"up true idx2 sel2 ext1 off0,16 activefalse chg[3,2,1,0,3,0,1,2] 811346549a13",
		"next true idx3 sel3 ext1 off0,34 activefalse chg[3,2,1,0,3,0,1,2,3] 3f844072b2a7",
		"prev true idx2 sel2 ext1 off0,24 activefalse chg[3,2,1,0,3,0,1,2,3,2] bc848ef72f77",
		"left true idx1 sel1 ext1 off0,8 activefalse chg[3,2,1,0,3,0,1,2,3,2,1] 3e6b2234b70f",
		"right true idx2 sel2 ext1 off0,16 activefalse chg[3,2,1,0,3,0,1,2,3,2,1,2] 811346549a13",
		"right true idx3 sel3 ext1 off0,34 activefalse chg[3,2,1,0,3,0,1,2,3,2,1,2,3] 3f844072b2a7",
		"enter false idx3 sel3 ext1 off0,34 activetrue chg[3,2,1,0,3,0,1,2,3,2,1,2,3] 3f844072b2a7",
		"down-active false idx3 sel3 ext1 off0,34 activetrue chg[3,2,1,0,3,0,1,2,3,2,1,2,3] 3f844072b2a7",
		"back-active false idx3 sel3 ext1 off0,34 activetrue chg[3,2,1,0,3,0,1,2,3,2,1,2,3] 3f844072b2a7",
		"esc true idx3 sel3 ext1 off0,34 activetrue chg[3,2,1,0,3,0,1,2,3,2,1,2,3] 72bcb5ea58b0",
		"back false idx3 sel3 ext1 off0,34 activetrue chg[3,2,1,0,3,0,1,2,3,2,1,2,3] 72bcb5ea58b0",
		"idle false idx3 sel3 ext1 off0,34 activetrue chg[3,2,1,0,3,0,1,2,3,2,1,2,3] 72bcb5ea58b0",
		"setindex2 - idx2 sel2 ext1 off0,24 activetrue chg[3,2,1,0,3,0,1,2,3,2,1,2,3] bc848ef72f77",
		"setindex4 - idx3 sel3 ext1 off0,38 activetrue chg[3,2,1,0,3,0,1,2,3,2,1,2,3] b52cd6fb8aab",
		"setindex0 - idx0 sel0 ext1 off0,0 activetrue chg[3,2,1,0,3,0,1,2,3,2,1,2,3] 6924d14d94b0",
		"setindex3 - idx3 sel3 ext1 off0,38 activetrue chg[3,2,1,0,3,0,1,2,3,2,1,2,3] b52cd6fb8aab",
		"setindex-1 - idx-1 sel0 ext1 off0,38 activefalse chg[3,2,1,0,3,0,1,2,3,2,1,2,3] 853348f6a67f",
		"setindex1 - idx1 sel1 ext1 off0,8 activefalse chg[3,2,1,0,3,0,1,2,3,2,1,2,3] 3e6b2234b70f",
		"setindex99 - idx3 sel3 ext1 off0,38 activefalse chg[3,2,1,0,3,0,1,2,3,2,1,2,3] b52cd6fb8aab",
		"disable false idx3 sel3 ext1 off0,38 activefalse chg[3,2,1,0,3,0,1,2,3,2,1,2,3] b52cd6fb8aab",
		"down-disabled false idx3 sel3 ext1 off0,38 activefalse chg[3,2,1,0,3,0,1,2,3,2,1,2,3] b52cd6fb8aab",
		"next-disabled true idx3 sel3 ext1 off0,38 activefalse chg[3,2,1,0,3,0,1,2,3,2,1,2,3] b52cd6fb8aab",
		"enable true idx3 sel3 ext1 off0,38 activefalse chg[3,2,1,0,3,0,1,2,3,2,1,2,3] b52cd6fb8aab",
	},
	"vlist-disabled": {
		"new - idx0 sel0 ext1 off0,0 activefalse chg[] 2a5ef385b3cc",
		"down false idx0 sel0 ext1 off0,0 activefalse chg[] 2a5ef385b3cc",
		"down false idx0 sel0 ext1 off0,0 activefalse chg[] 2a5ef385b3cc",
		"down false idx0 sel0 ext1 off0,0 activefalse chg[] 2a5ef385b3cc",
		"down false idx0 sel0 ext1 off0,0 activefalse chg[] 2a5ef385b3cc",
		"down false idx0 sel0 ext1 off0,0 activefalse chg[] 2a5ef385b3cc",
		"up false idx0 sel0 ext1 off0,0 activefalse chg[] 2a5ef385b3cc",
		"up false idx0 sel0 ext1 off0,0 activefalse chg[] 2a5ef385b3cc",
		"up false idx0 sel0 ext1 off0,0 activefalse chg[] 2a5ef385b3cc",
		"next true idx1 sel0 ext1 off0,0 activefalse chg[] db00b7af6e6a",
		"prev true idx0 sel0 ext1 off0,0 activefalse chg[] 2a5ef385b3cc",
		"left false idx0 sel0 ext1 off0,0 activefalse chg[] 2a5ef385b3cc",
		"right false idx0 sel0 ext1 off0,0 activefalse chg[] 2a5ef385b3cc",
		"right false idx0 sel0 ext1 off0,0 activefalse chg[] 2a5ef385b3cc",
		"enter false idx0 sel0 ext1 off0,0 activetrue chg[] 2a5ef385b3cc",
		"down-active false idx0 sel0 ext1 off0,0 activetrue chg[] 2a5ef385b3cc",
		"back-active false idx0 sel0 ext1 off0,0 activetrue chg[] 2a5ef385b3cc",
		"esc true idx0 sel0 ext1 off0,0 activetrue chg[] 72ef401e9941",
		"back false idx0 sel0 ext1 off0,0 activetrue chg[] 72ef401e9941",
		"idle false idx0 sel0 ext1 off0,0 activetrue chg[] 72ef401e9941",
		"setindex2 - idx2 sel2 ext1 off0,10 activetrue chg[] 0210ab529055",
		"setindex4 - idx3 sel3 ext1 off0,22 activetrue chg[] 2c4d83b2c0b8",
		"setindex0 - idx0 sel0 ext1 off0,0 activetrue chg[] 2a5ef385b3cc",
		"setindex3 - idx3 sel3 ext1 off0,22 activetrue chg[] 2c4d83b2c0b8",
		"setindex-1 - idx-1 sel0 ext1 off0,22 activefalse chg[] 7d50fda5a595",
		"setindex1 - idx1 sel1 ext1 off0,12 activefalse chg[] edf7f57ccdf4",
		"setindex99 - idx3 sel3 ext1 off0,22 activefalse chg[] 2c4d83b2c0b8",
		"enable true idx3 sel3 ext1 off0,22 activefalse chg[] 2c4d83b2c0b8",
		"down-enabled true idx2 sel2 ext1 off0,22 activefalse chg[2] 366a77e78ea6",
	},
}
