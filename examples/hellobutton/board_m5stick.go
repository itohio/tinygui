//go:build tinygo && m5stickc

package main

import (
	"image/color"
	"machine"
	"time"

	ui "github.com/itohio/tinygui"
	m5stick "github.com/itohio/tinygui/examples/m5stick"
)

// main runs the screen on an M5StickC (80 by 160 LCD, the big button presses):
// tinygo build -target=m5stick-c -tags=m5stickc ./examples/hellobutton
func main() {
	m5stick.InitPower()
	display := m5stick.NewDisplay()
	root, press := screen(160, 80)
	m5stick.BtnMain.Configure(machine.PinConfig{Mode: machine.PinInputPullup})
	ctx := ui.NewContext(display, 160, 80, 0, 0)
	for redraw := true; ; time.Sleep(20 * time.Millisecond) {
		if !m5stick.BtnMain.Get() && press() {
			redraw = true
			for !m5stick.BtnMain.Get() { // one press per push
				time.Sleep(10 * time.Millisecond)
			}
		}
		if redraw {
			display.FillScreen(color.RGBA{0, 0, 0, 255})
			root.Draw(&ctx)
			redraw = false
		}
	}
}
