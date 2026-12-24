package widget

import (
	"runtime"
	"testing"

	ui "github.com/itohio/tinygui"
)

var dialogSink *Dialog

// A Dialog's setup memory is the Dialog itself: where each option goes is
// worked out from the text when it is drawn, not stored per option
// (tufty builds four Dialogs, each paid for a rectangle slice).
func TestNewDialogAllocatesOnlyTheDialog(t *testing.T) {
	th := &ui.Theme{Font: thFont, LineH: 12, FG: thFG, BG: thBG, Border: thTrack, Accent: thAcc}
	for _, c := range dialogCases {
		allocs := testing.AllocsPerRun(50, func() {
			dialogSink = NewDialog(th, "Title", c.lines, c.options, nil, nil)
		})
		if allocs != 1 {
			t.Errorf("%s: NewDialog allocates %v objects, want 1 (the Dialog)", c.name, allocs)
		}
	}
}

// The bytes NewDialog takes for the options tufty uses: the least of nine builds.
func TestNewDialogBytesDoNotGrowWithOptions(t *testing.T) {
	th := &ui.Theme{Font: thFont, LineH: 12, FG: thFG, BG: thBG, Border: thTrack, Accent: thAcc}
	build := func(options []string) uint64 {
		least := ^uint64(0)
		for range 9 {
			var ms runtime.MemStats
			runtime.GC()
			runtime.ReadMemStats(&ms)
			before := ms.TotalAlloc
			dialogSink = NewDialog(th, "Demos", nil, options, nil, nil)
			runtime.ReadMemStats(&ms)
			least = min(least, ms.TotalAlloc-before)
		}
		return least
	}
	none := build(nil)
	four := build([]string{"Resume all", "Reset all...", "About", "Close"})
	if four != none {
		t.Fatalf("a Dialog with four options takes %d B, with none %d B: want the same", four, none)
	}
}
