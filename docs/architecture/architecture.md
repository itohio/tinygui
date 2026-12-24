---
aliases:
  - "Architecture"
tags:
  - tinygui
  - architecture
type: hub
created: 2026-11-10
updated: 2026-12-24
---

# Architecture

As-is description of TinyGUI (module `github.com/itohio/tinygui`, Go 1.23.4 directive). Every claim cites `file:line`. Citations checked against main at `772d122f`, 2026-12-24. Intent and roadmap from the original design doc: [[design-intent]]. Home: [[index]].

| Note | Covers |
|---|---|
| [[topology]] | package graph, build tags, external modules, display/input drivers |
| [[render-path]] | input → navigator → widget state → draw → flush |
| [[navigation-and-input]] | `UserCommand`, `Navigator`, container activation, command mux, serial reader, buttons |
| [[widget-catalog]] | every widget and container: binding style, input handling, draw primitives |
| [[memory-and-buffers]] | who owns which buffer, where the heap is touched |
| [[concurrency]] | goroutines, scheduler assumptions, watchdog |
| [[animation-design]] | the `animation` package and its design note |

## Packages

| Package | Path | Responsibility |
|---|---|---|
| `ui` (root) | `*.go` | core interfaces (`Widget`, `Context`, `Navigable`, capability interfaces), `WidgetBase`, contexts, drawing helpers, `Navigator`, `CommandStreamMux` (reads any `io.Reader`), duration helpers; no chip code |
| `widget` | `widget/` | concrete widgets: text, gauges, bitmaps/icons, toggle, separator, multiline/log, interactive editors and selectors |
| `container` | `container/` | `Base[T]` (child list, selection, activation, idle timeout, visibility events), `Scroll` (`ChildPos` says where a child starts); `ScrollChoice` is in `widget` |
| `layout` | `layout/` | `Strategy` closures that advance a `Context` position between children: `HList`, `VList`, `Grid`, `HFlow`, `VFlow`; `Arranger`s that place all children at once: `Row`/`Column` (weights, alignment), `Wrap`, `Table`, `Anchor` ([[layouts-and-overlays]]) |
| `gesture` | `gesture/` | `Debouncer` (raw pin levels as a bit mask to debounced `Edge`s, stamped with the time the level changed; no pin, no clock) and `Detector` (edges to short, long and double-click `Gesture`s on up to 8 buttons) (`gesture/debounce.go`, `gesture/gesture.go`) |
| `input` | `input/` | `Encoder` (EC11 Gray-cycle decoder: one detent per full cycle, a bounce counts for nothing) and `Map` (which `ui.UserCommand` each detent or gesture becomes; `Menu` is the usual one); no pin, no timer, no chip code (`input/input.go`) |
| `animation` | `animation/` | `Animator` interface, linear, quadratic ease-in/ease-out and smoothstep (cubic) ease-in-out over `float32` channels (`animation/ease.go:4-23`); not used by any widget (the only importer outside tests is `internal/refapp`, an app, not a widget) |
| `fb` | `fb/` | framebuffers in RAM, no chip code: `RGB565` (a band or the whole screen; a `Canvas`, a `ui.Clipper`, and the bitmap, line and rectangle displayers), `Mono` (1 bit a pixel, the SSD1306 page layout or the e-paper row layout), `Canvas` (what both satisfy), the hand-in interfaces `RGB565Sink` and `RowSource`; allocates in constructors only (`fb/doc.go`) |
| examples | `examples/` | M5StickC demos and board support, including `examples/board` (`PeekButton`, `SerialReader`, the watchdog update: the chip-facing code the library does not carry) and `examples/i2cscan`: [[examples]] |
| tools | `cmd/` | `png2bin` (host): [[examples]] |

## Core types

| Type | Source | Role |
|---|---|---|
| `UserCommand` (`byte`) | `widget.go:4-47` | abstract input: `IDLE`, `UP`…`BACK`, `DEL`, `RESET`, `SAVE`, `LOAD`, `LONG_*`, `USER`=64 for app codes |
| `Widget` | `widget.go:74-89` | `Size`, `Parent/SetParent`, `Draw(Context)`, `Interact(UserCommand) bool`, `SetSelected/Selected` |
| capability interfaces | `widget.go:93-144` | opt-in: `FocusHandler`, `ActivationHandler`, `Selectable`, `VisibleHandler`, `ScrollHandler`, `SelectHandler`, `ExitHandler`, `EnableState`, `Scrollable` |
| `Navigable` | `widget.go:151-158` | `Widget` + `Index/SetIndex/Item/ChildCount/Child`; what the `Navigator` stacks. `Activatable` (`widget.go:164-167`: `SetActive/Active`) is what a container whose items are edited in place adds; the `Navigator` calls them when the container has them |
| `Sizer` | `widget.go:50-52` | `Size() (width, height uint16)`; padding and margin are container fields (`container/base.go:11-36`) |
| `WidgetBase` | `widget.go:171-212` | parent, fixed `Width/Height` (`uint16`), selected flag; default `Interact` consumes only `ESC` (deselects) |
| `Context` / `ContextImpl` | `context.go:11-94` | displayer handle, viewport size, origin, cursor (`posX/posY`); `Clone` makes a child context at the current cursor |
| `RandomContext` | `context.go` | OLED burn-in shift: re-randomises the origin after `interval`, on `Move()` — called by `ChildContext(&rc, …)` and `Clone`; an app drawing through `&rc.ContextImpl` calls `Move()` once per frame (no allocation either way) |
| the displayer interfaces | `drawing.go:11-28` | `BitmapDisplayer`, `LineDisplayer`, `RectangleDisplayer`; widgets type-assert for fast paths and fall back to `SetPixel` loops |
| `Navigator` | `navigator.go:70-411` | stack of `Navigable`, focus/enter/back, observers |
| `layout.Strategy` | `layout/layout.go:15` | `func(ctx ui.Context, w ui.Sizer) bool`; returns false to stop drawing further children |

## Design properties (as built)

- **Retained tree, immediate redraw.** Widgets are long-lived objects in containers; each frame the app redraws the whole tree into the display (the `draw` closure in `examples/choice/main.go`). No invalidation or dirty tracking exists (no field or method for it in the repo).
- **Static sizing.** Every widget gets a fixed `Width/Height` at construction (`widget.go:171-184`). Containers with a layout and a zero dimension measure children once in `New` (`container/base.go:158-177`, the sizing in `sizeToContent`, `:182-208`).
- **Absolute coordinates.** Contexts carry absolute display offsets; widgets call `ctx.DisplayPos()` and draw directly to `ctx.D()` (e.g. `widget/gauge.go:74`). The context does not clip: a widget can draw outside it (a display that holds only part of the screen says so through `Clipper`, `drawing.go:30-37`).
- **Pull-based data binding.** Widgets read state at draw time through pointers (`Gauge.Value *T`, `widget/gauge.go:12`) or closures (`Label.text func() string`, `widget/label.go:14`). Editors keep a pending copy and write back on commit (`numEditor.commit`, `widget/numeditor.go:108-117`).
- **Capability interfaces instead of base-class hooks.** Containers and the navigator type-assert for optional interfaces (`container/base.go:475-489`, `navigator.go:396-411`).
- **Generics** for numeric widgets (`widget/numeric.go:4-8`) and containers (`container/base.go:11`).

## Known gaps in the as-built architecture

Detailed with evidence in [[findings]]: no clipping, no dirty rectangles, layout closures that keep state across frames, per-frame heap allocations on the render path, and the examples not building for the M5StickC ([[t-0001-m5stickc-examples-build]]).
