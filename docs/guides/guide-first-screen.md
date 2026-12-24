---
aliases:
  - "First screen"
  - "Getting started"
tags:
  - tinygui
  - guides
type: reference
created: 2026-11-12
updated: 2026-11-12
revision: b140156+wip
---

# First screen

An editable gauge and an on/off toggle, driven by four buttons. Part of [[guides]].

## The five pieces

1. **Display**: anything that implements `drivers.Displayer` (a panel driver, or `fb.RGB565` for a RAM frame). See [[guide-port-to-board]].
2. **Widgets**: fixed-size objects that read your variables when they draw ([[guide-bind-data]]).
3. **Container**: lays children out (`layout.VList`) and tracks which child is focused and whether it is being edited.
4. **Navigator**: moves focus and enters/leaves editing ([[navigation-and-input]]).
5. **Loop**: read input, clear, draw, `Display()`, sleep. TinyGUI has no loop of its own ([[render-path]]).

## Code

`main` is 25 lines; `handle` is in [[guide-bind-input]], `newDisplay` and `readButton` are your board's ([[guide-port-to-board]]).

```go
package main

import (
	"image/color"
	"time"

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/container"
	"github.com/itohio/tinygui/layout"
	"github.com/itohio/tinygui/widget"
	"tinygo.org/x/tinyfont/proggy"
)

var (
	white = color.RGBA{255, 255, 255, 255}
	teal  = color.RGBA{0, 190, 200, 255}
	grey  = color.RGBA{40, 44, 58, 255}
	black = color.RGBA{0, 0, 0, 255}
)

func main() {
	display := newDisplay() // your board's drivers.Displayer (see "port to a board")
	level, pump := 40, false
	font := &proggy.TinySZ8pt7b

	root := container.New[ui.Widget](240, 135,
		container.WithPadding[ui.Widget](8, 8),
		container.WithLayout[ui.Widget](layout.VList(6)),
		container.WithChildren[ui.Widget](
			widget.NewInteractiveGauge[int](200, 12, widget.WithValue(&level),
				widget.WithRange(0, 100), widget.WithSteps(5, 20),
				widget.WithForeground[int](teal), widget.WithBackground[int](grey)),
			widget.NewToggle(60, 12, font, white, "ON", "OFF", teal, grey,
				func() bool { return pump }, func(v bool) { pump = v }),
		))
	nav := ui.NewNavigator(root)
	nav.Focus(0)
	ctx := ui.NewContext(display, 240, 135, 0, 0)

	for {
		handle(nav, root, readButton()) // see "bind input"
		display.FillScreen(black)
		root.Draw(&ctx)
		_ = display.Display()
		time.Sleep(33 * time.Millisecond)
	}
}
```

Checked on the host with a framebuffer display and the button script `ok up up ok down ok ok`: the gauge goes 40 → 45 → 50 and stays at 50 after the commit; the toggle shows ON after the second `ok`.

## A row of values

A status line such as `o [0.100 0.532 0.800]` is a marker and three numbers. Make each one fit its text and put them in a container with the `HList` strategy; each starts where the one before ends, with no x offset worked out by hand:

```go
low := widget.NewFitValueLabel(th, widget.Format{Decimals: 3, Prefix: " ["}, func() int32 { return lowMilli })
mid := widget.NewFitValueLabel(th, widget.Format{Decimals: 3, Prefix: " "}, func() int32 { return levelMilli })
high := widget.NewFitValueLabel(th, widget.Format{Decimals: 3, Prefix: " ", Suffix: "]"}, func() int32 { return highMilli })
mark := widget.NewFitLabel(th.Font, func() string { return "o" }, th.FG)
row := container.New[ui.Widget](128, 12, container.WithLayout[ui.Widget](layout.HList(0)),
	container.WithChildren[ui.Widget](mark, low, mid, high))
```

A fit label's size is asked for on every frame and when the container is made, so its callback must be safe to call at setup. Test: `TestRowOfFitLabelsPlacesEachAfterTheTextBefore` (`container/fit_test.go`); cost: the `row` pair in [[overhead]].

## Constructor argument order

The constructors do not share one order: a theme comes first in some, third in others and is absent in the rest. This table is the order as it is; read it before you copy a call from another widget. Sizes are `width, height` in pixels unless a row says otherwise.

| Shape | Constructors | Arguments in order |
|---|---|---|
| Size, then content, no theme | `NewLabel` | `w, h, font, text func() string, colour` |
| | `NewToggle` | `w, h, font, text colour, onLabel, offLabel, onColour, offColour, getter, setter` |
| | `NewSeparator` | `w, h, colour` |
| | `NewIcon` | `w, h, image func() string` |
| | `NewBitmap16`, `NewBitmap8` | `w, h, pixels` |
| | `NewCanvas` | `w, h, paint` |
| | `NewCellGrid` | `cols, rows, pitch, gap, shape, cells, palette, off` (no size in pixels: it is `cols` by `rows` cells) |
| Size, value pointer, range, colours | `NewGauge`, `NewSolidGauge` | `w, h, value *T, min, max, fg, bg` |
| | `NewVolumeGauge` | `w, h, value *T, min, max, bars, fg, bg` |
| | `NewMultiGauge` | `w, h, min, max, values *[]T, colors, background, foreground` (range before the values, and background before foreground: the reverse of `NewGauge`) |
| Size, then theme | `NewButton` | `w, h, th, label, onPress` |
| | `NewChart`, `NewScope` | `w, h, th` |
| | `NewStatBand` | `w, h, fullScale, th, opts...` |
| | `NewRing` | `w, h, value *T, min, max, th, opts...` |
| Width only, then theme | `NewDropdown` | `w, th, options, index *int, onChange` |
| | `NewRadioGroup` | `w, th, options, opts...` |
| Theme first | `NewDialog` (no size) | `th, title, lines, options, onChoose, onCancel` |
| | `NewValueLabel` | `th, w, h, format, get` |
| | `NewThresholdBar` | `th, w, h, min, max, step, low *T, high *T, value func() T` |
| | `list.New` | `th, style, title, rows...` |
| No size: it fits its content | `NewFitLabel` | `font, text func() string, colour` |
| | `NewFitButton` | `th, label, onPress` |
| | `NewFitValueLabel` | `th, format, get` |
| Size, then options only | `NewInteractiveLabel`, `NewInteractiveGauge`, `NewInteractiveMultiGauge` | `w, h, opts...`: value, range, steps and colours are options (`WithValue`, `WithRange`, `WithSteps`, `WithForeground`, ...) |
| Size, items, then options | `NewInteractiveLabelChoice` | `w, h, items []string, opts...` |
| | `NewInteractiveIcon` | `w, h, icons []string, opts...` |
| | `NewInteractiveIconChoice` | `w, h, images []string, opts...` |
| | `NewInteractiveWidgetChoice` | `w, h, items []T, opts...` |
| | `NewInteractiveSelector` (no size) | `items, opts...` |
| Lines, then options | `NewMultilineLabel`, `NewLogWithOptions`, `NewInteractiveMultiline`, `NewInteractiveLog` | `width, lineHeight, maxLines, opts...` (a line height, not a height) |
| Containers | `container.New` | `w, h, opts...` |
| | `container.NewScroll` | `viewportW, viewportH, layout, widgets...` |
| | `widget.NewScrollChoice` | `viewportW, viewportH, layout, widgets []ui.Widget, opts...` |
| | `container.NewPages` | `w, h, specs, opts...` |
| | `container.NewOverlay` | `base` |
| | `ui.NewNavigator` | `root` |
| Context | `ui.NewContext` | `display, w, h, x, y` |
| | `ui.NewRandomContext` | `display, interval, w, h` |
| Page | `valuepage.New` | `spec` (everything is a field of `valuepage.Spec`) |

The rough order behind it is: size, then what the widget shows or binds, then colours or the theme, then callbacks, then options. Options are always last, and so are the callbacks that act (`onPress`, `onChoose`, `onChange`, `setter`). The orientation-named gauge constructors (`NewHorizontalGauge` and the others marked `Deprecated:`) take the arguments of the constructor they point to. The `With*` options are unprefixed in one package: the option type in a constructor's signature names the family a `With*` belongs to, and `go doc` lists the functions that return it (for example `go doc widget.RingOption`).

## Watch out for

- **Every size is in pixels and fixed** (`200, 12`): widgets don't measure their content; text that doesn't fit is drawn past the edge (no clipping, [[findings]] F-13).
- **Content taller than the container is dropped silently**: `VList` stops drawing at the bottom edge ([[findings]] F-20). Add up the heights.
- **Most built-in widgets draw no focus marker.** Focus and edit state exist (`Selected()`, the container's `Active()`); only `InteractiveLabel` shows anything (`▲ value ▼` while selected, if the font has those glyphs, [[guide-bind-data]]). Gauges, toggles, icons and bitmaps look the same focused or not: wrap rows in a widget that draws a frame when selected, as the Tufty demo's `field` does (`tinytufty2040/app/widgets.go`).
- **The type parameter `[ui.Widget]` is needed on every container option** (`container.WithPadding[ui.Widget]`); Go can't infer it from the arguments. A shorter entry point is proposed for TG-1b (UX-28 A1).
- **Full redraw every frame.** On an unbuffered SPI/parallel panel the clear is visible as flicker; draw into a RAM framebuffer and push once ([[guide-port-to-board]]).
- **No host preview in the library itself** yet; `fb` + the Tufty simulator are the way to see a screen without hardware today ([[example-tufty2040]]).
