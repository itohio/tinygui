// Package uitest is the test helper that makes "the frame path allocates nothing"
// something a screen's author can assert in one line, for any widget, including
// one whose Value or Format callback the author wrote.
package uitest

import (
	"testing"

	ui "github.com/itohio/tinygui"
)

// ZeroAllocDraw fails t when w.Draw(ctx) allocates, measured over many draws
// with testing.AllocsPerRun after one warm-up draw. A callback that calls
// strconv.Itoa or builds a string is caught here, not on the board.
func ZeroAllocDraw(t testing.TB, w interface{ Draw(ui.Context) }, ctx ui.Context) {
	t.Helper()
	w.Draw(ctx)
	if n := testing.AllocsPerRun(100, func() { w.Draw(ctx) }); n != 0 {
		t.Fatalf("%T.Draw allocates %v times per frame; the frame path must allocate nothing", w, n)
	}
}
