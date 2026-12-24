package widget_test

import (
	"image/color"
	"runtime"
	"strings"
	"testing"

	"github.com/itohio/tinygui/internal/check"
	"github.com/itohio/tinygui/widget"
)

// SetText is called while an app runs (a status line that changes), so it must
// not allocate: the library allocates only at setup.
func TestLabelSetTextDoesNotAllocate(t *testing.T) {
	l := widget.NewLabel(40, 8, nil, nil, color.RGBA{})
	texts := [2]string{"alpha", "beta"}
	i := 0
	allocs := testing.AllocsPerRun(100, func() {
		l.SetText(texts[i&1])
		i++
	})
	if allocs != 0 {
		t.Errorf("Label.SetText allocates %v per call, want 0", allocs)
	}
	check.Equal(t, texts[(i-1)&1], l.Text())
}

// SetText and SetTextProvider replace each other: the last one called decides
// what the label shows, and it is what Text and the fit size read.
func TestLabelSetTextAndProviderReplaceEachOther(t *testing.T) {
	l := widget.NewFitLabel(nil, func() string { return "provider" }, color.RGBA{})
	check.Equal(t, "provider", l.Text())
	wProvider, _ := l.Size()

	l.SetText("x")
	check.Equal(t, "x", l.Text())
	if w, _ := l.Size(); w >= wProvider {
		t.Errorf("fit width after SetText(\"x\") is %d, want less than the provider's %d", w, wProvider)
	}

	l.SetTextProvider(func() string { return "again" })
	check.Equal(t, "again", l.Text())

	l.SetTextProvider(nil) // ignored, as before
	check.Equal(t, "again", l.Text())
	l.SetText("")
	check.Equal(t, "", l.Text())
}

// The label keeps the string it was given, not a copy: a text built at run time
// and then dropped by the caller must survive the garbage collector.
func TestLabelSetTextKeepsTheStringAlive(t *testing.T) {
	l := widget.NewLabel(40, 8, nil, nil, color.RGBA{})
	want := strings.Repeat("status ", 9) + "done"
	l.SetText(strings.Clone(want)) // the only reference to this copy is the label's
	for range 3 {
		runtime.GC()
		_ = make([]byte, 1<<16) // churn the heap so freed memory would be reused
	}
	check.Equal(t, want, l.Text())
}

// A text of more than 65,535 bytes is cut to that, and an empty one clears the text.
func TestLabelSetTextCutsAtTheLengthLimit(t *testing.T) {
	l := widget.NewLabel(40, 8, nil, nil, color.RGBA{})
	l.SetText(strings.Repeat("a", 70000))
	check.Equal(t, 65535, len(l.Text()))
	l.SetText("x")
	check.Equal(t, "x", l.Text())
	l.SetText("")
	check.Equal(t, "", l.Text())
}
