// Command hellobutton is the smallest tinygui screen with a control: a title,
// a button that counts its presses, and the count. This file is the whole UI;
// host.go draws it to a PNG and board_m5stick.go runs it on an M5StickC.
package main

import (
	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/container"
	"github.com/itohio/tinygui/fb"
	"github.com/itohio/tinygui/layout"
	"github.com/itohio/tinygui/widget"
)

// screen builds the UI in a w by h box and returns it with the function a
// board calls when its button is pressed. Everything is allocated here.
func screen(w, h uint16) (root ui.Widget, press func() bool) {
	presses := int32(0)
	title := widget.NewFitLabel(ui.DefaultFont, func() string { return "Hello, tinygui" }, fb.Lit)
	button := widget.NewFitButton(nil, "Press me", func() { presses++ })
	count := widget.NewFitValueLabel(nil, widget.Format{Prefix: "Pressed: "}, func() int32 { return presses })
	button.SetSelected(true) // drawn as the cursor is on it
	root = container.New[ui.Widget](w, h,
		container.WithPadding[ui.Widget](4, 2),
		container.WithLayout[ui.Widget](layout.VList(3)),
		container.WithChildren[ui.Widget](title, button, count))
	return root, button.Activate
}
