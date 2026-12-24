# tinygui

[![check](https://github.com/itohio/tinygui/actions/workflows/check.yml/badge.svg?branch=main)](https://github.com/itohio/tinygui/actions/workflows/check.yml)

A small GUI for TinyGo displays that does only UI: the display and the inputs are handed in, there is no chip code in the library, and a screen allocates only when it is set up.

![The fire example: an LED-matrix fire rendered on the host](docs/images/fire.gif)

*`examples/fire`, rendered on a laptop with no board.*

## Get it

```sh
go get github.com/itohio/tinygui
```

The module is `github.com/itohio/tinygui`; its root package is named `ui`. The library builds with TinyGo (checked with 0.43.0 on the RP2040 and the M5StickC) and with plain Go for host tests.

## Run something with no board

```sh
go run github.com/itohio/tinygui/examples/fire@latest -out fire.gif
```

This renders the picture above into `fire.gif` in the current directory. In a clone, `go run ./examples/fire -out fire.gif` does the same.

## The smallest screen

`examples/hello/hello.go` is a complete first screen: a 0 to 10 level on a 128 by 64 OLED, changed with an encoder. It takes the display, the encoder and the frame wait as arguments; a board's `main` passes its own.

```go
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
```

## Hello: a title and a button

![The hello screen: a title, a button and a press counter](docs/images/hello.png)

`examples/hellobutton/main.go` is the whole UI in 20 lines of code (non-blank, non-comment, the whole file: `package`, imports and the function): a title, a button that counts its presses, and the count. It runs with no board, and on an M5StickC.

```sh
go run github.com/itohio/tinygui/examples/hellobutton@latest -out hello.png
```

On the board it is `tinygo build -target=m5stick-c -tags=m5stickc ./examples/hellobutton` (89,668 B flash, 7,740 B RAM with TinyGo 0.43.0); the display and button setup is in `board_m5stick.go`, the PNG in `host.go`.

## Packages

| Package | What it is |
|---|---|
| `tinygui` (package `ui`) | widgets and contexts, user commands, the navigator, a serial command mux, text helpers, `Render` |
| `animation` | time-based interpolators over value channels |
| `container` | composable widget containers: pages, overlays |
| `draw` | stateless drawing helpers for small mono and colour displays: dials, scrollbar, big digits, waveform plot |
| `fb` | framebuffers: RGB565, mono, banded mono, and `PaintPages` for displays with no frame buffer |
| `gesture` | short press, long press and double click from debounced button edges |
| `input` | encoders, key maps and debounce: pin levels in, `ui.UserCommand` out |
| `layout` | context strategies for arranging widgets |
| `list` | a windowed list of rows with a cursor: menus, parameter lists, settings pages |
| `png` | PNG decoding for `widget.Icon` and apps that draw PNGs; apps that do not import it link no PNG decoder or flate |
| `uitest` | a one-line assertion that a screen's frame path allocates nothing |
| `valuepage` | the "set one value" screen: dial, big number, label and unit |
| `widget` | labels, gauges, icons, selectors, dialogs, toggles, cell grid and more |
| `examples/board` | the chip-facing code the library does not carry (button read with watchdog, serial reader) |
| `cmd/png2bin` | prints a PNG as a Go RGB565 array for the bitmap widgets |

The guides are in `docs/guides`: first screen, binding data, binding input, porting to a board.
To move a program to a newer version, `docs/MIGRATING.md` lists every change that stops a build, old call and new.

## Articles

- [A Tufty 2040 badge UI in TinyGo with tinygui](https://itohi.com/blog/tinygui-tufty-badge/): a Pimoroni Tufty 2040 badge running a 320x240 UI in TinyGo with tinygui, 13 pages and live demos, drawn in five bands.
- [tinygui demos: a small screen in a few lines of TinyGo](https://itohi.com/blog/tinygui-small-screen-demos/): a hello screen in 20 lines of tinygui, a fire effect on an LED-matrix grid and a real waterer app, and what a small TinyGo UI costs in lines, flash and allocations.
- [How e-paper works, and how I drive it from TinyGo](https://itohi.com/blog/crowpanel-epaper-tinygo/): how e-paper particles, waveforms and greys work, and how TinyGo drives a CrowPanel 4.2 inch with fast refresh and four greys.

## Licence

MIT, see `LICENSE`.
