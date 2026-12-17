// Package hello is the smallest tinygui program: one screen, one control. It is
// written from zero against the API, and is the acceptance test of that API: if
// a first screen needs more than this, the API has grown a cost.
package hello

import (
	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/fb"
	"github.com/itohio/tinygui/input"
	"github.com/itohio/tinygui/valuepage"
)

// Run shows a 0 to 10 level on a 128 by 64 OLED and changes it with an encoder.
// oled takes one 8-row page at a time (a device with no frame buffer), encoder
// reads the two phases, wait sleeps one frame period. Everything is allocated
// before the loop.
func Run(oled fb.PageWriter, encoder func() (a, b bool), wait func()) {
	scratch := fb.NewMono(128, 64, fb.Pages, fb.WithBand(0, 8))
	ctx := ui.NewContext(scratch, 128, 64, 0, 0)
	level := 5
	page := valuepage.New(valuepage.Spec{
		Value:  func() (int, int) { return level, 10 },
		Step:   func(d int) bool { n := min(max(level+d, 0), 10); moved := n != level; level = n; return moved },
		Layout: valuepage.Compact, Label: "LEVEL", Unit: "/10",
	})
	draw := func(fb.Canvas) { page.Draw(&ctx) }
	var knob input.Encoder
	for {
		if d := knob.Update(encoder()); d != 0 {
			page.Interact(input.Menu.Detent(d))
		}
		_ = fb.PaintPages(oled, scratch, 128, 64, draw)
		wait()
	}
}
