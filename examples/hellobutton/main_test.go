package main

import (
	"bytes"
	"testing"

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/fb"
	"github.com/itohio/tinygui/uitest"
)

func frame(root ui.Widget) []byte {
	m := fb.NewMono(128, 64, fb.Pages)
	ctx := ui.NewContext(m, 128, 64, 0, 0)
	root.Draw(&ctx)
	return m.Bytes()
}

// The screen draws a title, a button and a counter; pressing the button changes
// the counter on the next frame, and a press that the button refuses does not.
func TestScreenDrawsAndReactsToAPress(t *testing.T) {
	root, press := screen(128, 64)
	first := append([]byte(nil), frame(root)...)
	if bytes.Equal(first, make([]byte, len(first))) {
		t.Fatal("the first frame is blank")
	}
	if !press() {
		t.Fatal("the button refused a press")
	}
	second := frame(root)
	if bytes.Equal(first, second) {
		t.Fatal("a press did not change the screen")
	}
	for range 9 {
		press()
	}
	tenth := frame(root)
	if bytes.Equal(second, tenth) {
		t.Fatal("ten presses show what one press showed")
	}
}

func TestScreenDrawAllocatesNothing(t *testing.T) {
	root, press := screen(128, 64)
	press()
	ctx := ui.NewContext(fb.NewMono(128, 64, fb.Pages), 128, 64, 0, 0)
	uitest.ZeroAllocDraw(t, root, &ctx)
}
