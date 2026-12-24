---
aliases:
  - "Choice example"
  - "examples/choice"
tags:
  - tinygui
  - examples
type: reference
created: 2026-11-10
updated: 2026-12-24
---

# examples/choice

A navigator-driven settings screen: pick a feeder mode (text choice) and a status icon (bitmap choice). Part of [[examples]].

## What it shows

| Feature | Widgets / APIs | Source |
|---|---|---|
| Text option cycling bound to an `int` | `widget.NewInteractiveLabelChoice` + `WithLabelChoiceIndex(&modeIndex)` + change callback | `examples/choice/main.go`, the mode choice |
| Choosing among widgets | `widget.NewInteractiveWidgetChoice[ui.Widget]` over four `Bitmap16` icons | `examples/choice/main.go`, the icon choice |
| Scrollable focus list | `widget.NewScrollChoice(…, layout.VList(12), …)` with change callback | `examples/choice/main.go`, the scroll choice |
| Live text | `widget.NewLabel` with closures over app strings | `examples/choice/main.go`, the labels |
| Root layout | `container.New` with padding 10 and `VList(12)` | `examples/choice/main.go`, the root container |
| Navigation + observer | `ui.NewNavigator(root)`, `AddObserver` updates the status line on focus/activate/deactivate | `examples/choice/main.go`, the navigator observer and the navigator setup |
| Input | two buttons, short / long (≥600 ms) / ultra (≥1.5 s) press on release | `examples/choice/main.go`, the button reader and the gesture handlers |

Controls: Side short = next item; Side long = enter (or commit + back when editing); Side ultra = cancel + back. Main short/long = up/down while editing; Main ultra = back.

## Target and build

- Target `m5stick-c` with build tag `m5stickc` (the `//go:build m5stickc` line of `examples/choice/main.go`); depends on [[example-m5stick]].
- `GOTOOLCHAIN=local GOPROXY=off tinygo build -target=m5stick-c -tags=m5stickc -o /dev/null ./examples/choice`

## Status at `a95bed05`

| Check | Result |
|---|---|
| Host | excluded by build tag (nothing to build) |
| TinyGo `m5stick-c` | builds (checked at `a95bed05`); it failed at `b140156` on `machine.Serialer` in `examples/board/serial_reader.go` and a display-interface mismatch in `main.go` (`ui.Displayer`, since removed) ([[t-0001-m5stickc-examples-build]]) |
| Size after the fix (measured at `b140156`) | 139 132 B flash / 22 252 B RAM; icons take 10 112 B of RAM ([[baseline#Size]]) |
| Allocations after the fix (measured at `b140156`) | 37 construction, 2 per frame, 3 per input event ([[memory-and-buffers#Heap allocations]]) |

## Defects visible in the source

- Screen geometry 240×135 (`displayWidth` and `displayHeight` in `examples/choice/main.go`) does not match the configured 160×80 StickC panel ([[findings]] F-02).
- All four bitmaps are sized `AquariumWidth×AquariumHeight` (40×40), but `ThermometerPng` is 16×16 (`examples/choice/icons/thermometer.go:3-6`), so `Bitmap16` refuses to draw the fourth choice (`widget/bitmap.go:52-55`) ([[findings]] F-12).
- The icons were made with [[tool-png2bin]] from PNGs that are not in the repository; `icons/generate.go`, which pointed at a non-existent `../media` generator, is gone ([[findings]] F-16).
- Full clear + redraw every 33 ms ([[render-path]]).
