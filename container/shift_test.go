package container

import (
	"bytes"
	"testing"

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/fb"
	"github.com/itohio/tinygui/layout"
	"github.com/itohio/tinygui/widget"
)

// A container inside a shifted widget draws its children moved too: they take
// their place from the context's display position.
func TestShiftMovesAContainersChildren(t *testing.T) {
	mk := func() *Base[ui.Widget] {
		return New[ui.Widget](60, 14, WithLayout[ui.Widget](layout.HList(2)),
			WithChildren[ui.Widget](widget.NewFitButton(nil, "A", nil), widget.NewFitButton(nil, "B", nil)))
	}
	got, want := fb.NewMono(64, 32, fb.Pages), fb.NewMono(64, 32, fb.Pages)
	gc := ui.NewContext(got, 64, 32, 3, 2)
	ui.Shift(mk(), 5, 9).Draw(&gc)
	wc := ui.NewContext(want, 64, 32, 8, 11)
	mk().Draw(&wc)
	if !bytes.Equal(got.Bytes(), want.Bytes()) {
		t.Fatal("the container's children are not where a hand-moved container puts them")
	}
	if bytes.Equal(got.Bytes(), make([]byte, len(got.Bytes()))) {
		t.Fatal("nothing drawn")
	}
}
