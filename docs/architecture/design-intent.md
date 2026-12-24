---
aliases:
  - "Design intent"
  - "DESIGN.md"
  - "TinyGUI design overview"
tags:
  - tinygui
  - architecture
  - design
type: reference
created: 2025-11-12
updated: 2026-11-10
revision: b140156
---

# Design intent

The author's design overview, folded from the root `DESIGN.md` (moved here on 2026-11-10 so the repo has one documentation home). Goals and direction are kept verbatim; the as-built description now lives in [[architecture]] and its notes, and the claims that no longer match the code are listed under [[#Drift from the code]]. Part of [[architecture]].

## Summary

TinyGUI is a minimal widget toolkit for TinyGo targets that emphasizes deterministic rendering, limited allocations, and compatibility with microcontroller displays. The library organizes UI construction around three core abstractions: `Widget`, `Context`, and `Container`. Widgets encapsulate drawable entities with a small, testable API. Contexts provide drawing state and access to a `drivers.Displayer`, while containers sequence widgets and handle focus/interaction routing.

## Architectural goals

- Support resource-constrained devices by avoiding heap churn and reflection-heavy patterns.
- Keep rendering synchronous and deterministic to maintain predictable frame timings.
- Provide composable building blocks (widgets, layouts, containers) that can be extended without modifying core code (Open/Closed principle).
- Allow projects to mix rendering backends that implement `drivers.Displayer` with optional accelerated drawing interfaces (e.g., `RectangleDisplayer`, `LineDisplayer`).
- Enable command-driven interaction (serial, button matrices) that maps to a small set of `UserCommand` values.

## Constructor convention

One rule decides how a constructor takes its inputs, by the role of each input — so the choice isn't random (the review found five styles side by side). Every new or changed constructor follows it, and reviews check it.

| Role of the input | Form | Use it when | Example |
|---|---|---|---|
| **Required**: the size and what the widget shows or edits | positional parameters, in that order (size, then content or bound value) | the widget can't be drawn or used without it | `widget.NewInteractiveLabelChoice(width, height, items, opts...)` |
| **Optional knob**: a behaviour or setting with a sensible default | functional option (`With…`) after the positional ones | it has a default, or only some callers set it (ranges, steps, callbacks such as on-change) | `widget.WithRange(10, 100)` on `NewInteractiveLabel` |
| **Shared appearance**: font, colours, line height used by many widgets alike | a Style/Theme struct, passed whole (positional when the widget needs it, else an option) | several widgets should look the same and change together | `*ui.Theme` (theme.go): font, line height, palette and the colours of each state, for every widget |
| **A list of items**, each with several fields | a slice of Spec structs | the items are data (a name, a builder, a value) rather than separate widgets | `container.PageSpec{Name, Build}` for `NewPages` |
| **App or board wiring**: hardware, sinks, clocks the app plugs in | a Config struct — only in apps and board code, never for a library widget's knobs | it describes the environment, not the widget | `tinytufty2040` `app.Config{Sampler, Log, DurationAdd, …}` |

Order: positional size, positional content, then the `*ui.Theme` when the widget draws (nil: `ui.DefaultTheme`), then options (`New…(w, h, content…, style, opts...)`). A constructor with more than about five positional parameters is a sign that some of them are knobs or appearance.

Migration (one small commit each): `Toggle` (10 positional), `CellGrid` (8), `Dialog`, `Dropdown`. Done: `Pages` (`PagesConfig` → `WithKeep`/`WithHistory`/`WithOnRelease`, default keeps every page), `Scope` (five colours → `ScopeStyle`). Then the per-widget style structs (`OverlayStyle`, `RingStyle`, `ScopeStyle`, `StatBandStyle`, and the colours and font of `list.Style`) became one `ui.Theme`; what stayed in `list` is the geometry, as `list.Metrics`.

## Planned (not built at `b140156`)

- Tab/pager components layered on `Base` and wired into the navigator.
- `Tab` widgets with headers, active state and page activation.
- Scroll commands (`SCROLL_UP`, `SCROLL_DOWN`, …) integrated into the navigator.
- Layout negotiation metadata (`MinSize`, `PreferredSize`) and `LayoutOptions` (alignment, spacing, wrapping hints).
- Dirty-region tracking combined with viewport calculation to limit redraw to visible content.
- Persisting and restoring menu paths from navigator events.
- A theme/styling abstraction (listed as a limitation).
- Asynchronous-safe APIs: non-blocking input and rendering triggers.

## Strategic direction

- Maintain lightweight footprint compatible with TinyGo and microcontroller constraints.
- Gradually expand layout and widget set while preserving deterministic behavior.
- Introduce configuration patterns instead of inheritance for future features: constructors follow [[#Constructor convention]] (positional size and content, options, Style structs, Spec lists; Config only for app wiring).
- Encourage asynchronous-safe APIs (non-blocking input, rendering triggers) to match embedded runtime patterns.
- Navigation is device-independent: hardware adapters push abstract `UserCommand`s into the navigator, and focus/activation changes propagate via callback interfaces instead of concrete types.
- Clipping discipline: containers calculate child bounds before draw; if a child lies outside the current viewport it is skipped, with navigator still tracking it for structural completeness.
- Status tracking: navigators emit structured events so applications can persist and restore menu paths, ensuring back-compat for existing TinyGUI apps while unlocking advanced menu flows.
- Layout extensibility: upcoming `LayoutOptions` carry alignment, spacing, and wrapping hints so containers can compose complex grids without bespoke logic.
- Scroll performance: dirty-region tracking combines with viewport calculations to limit redraw to visible content, keeping frame times stable on constrained MCUs.

## Drift from the code

Claims of the former `DESIGN.md` (and two doc comments) that differ from `b140156`:

| Former claim | Code | Source |
|---|---|---|
| "`layout.Grid` is a stub" | `Grid` is implemented (row wrap by context width) | `layout/layout.go:46-80` |
| `ScrollChoice` is "Planned" | implemented and tested | `widget/scrollchoice.go`, `widget/scrollchoice_test.go` (was `container/choice.go`) |
| Navigator API includes `WalkPath` | the method is `Walk` | `navigator.go:273-275` |
| Doc comment on `ActivationHandler`: "The navigator toggles them on ENTER/BACK" (at `b140156`, not `DESIGN.md`; the comment since says `container.Base` calls them, `widget.go:98-105`) | containers toggle them in `SetActive`; the navigator only calls `SetActive` | `container/base.go:306-342`, `navigator.go:187`, `:219`, `:236` |
| `InteractiveLabel` edits "without extra allocation" | at `b140156` formatted with `fmt.Sprintf` and string concatenation on every draw (fixed since `e335450`: a fixed buffer, `strconv`) | `widget/interactive_label.go` |
| `Separator` reuses "accelerated displayer paths" | always `SetPixel` loops via `HLine/VLine` | `widget/separator.go:30-36`, `drawing.go:40-55` |
| "Provides fallbacks for drawing lines and rectangles" | line fallbacks exist; at `b140156` there was no rectangle fallback helper in `drawing.go` (widgets inlined their own loops); `FillRect` has since been added | `drawing.go:40-67` |
| `png2bin` converts "PNG/JPEG" | decodes PNG only; at `b140156` `.jpg` passed the extension check and then failed in `png.Decode`, now the extension check refuses it | `cmd/png2bin/png2bin.go:38-40` |
| Watchdog abstraction "enabling button polling to keep watchdog timers alive" | ESP32 implementation is a no-op | `examples/board/watchdog_esp32.go:5` |
| Refers to `PLAN.md` | no such file in the repo | `git ls-files` |
| `Log` and multiline labels "leverage `container.Scroll`" | they keep their own `viewStart` and do not use `Scroll` | `widget/multiline.go:231-234`, `:276-279` |
| `ExitHandler` "fires when the navigator exits an item" | called by containers from `SetActive` when the active child changes or is deactivated | `container/base.go:306-342`, `widget.go:129-132` |
| `CommandStreamMux` dispatches "without extra allocations" | at `b140156` `string(line)` built the map key from the line; it is now an `unsafe.String` view | `mux.go:118-121` |
| `PeekButton` long presses map to `LONG_*` | `PeekButton` returns a duration; nothing maps it to `LONG_*` | `examples/board/button.go:12-20` |
| interactive widgets "accept getter/setter callbacks" | only `Toggle` does; the others bind pointers | `widget/toggle.go:24`, `widget/interactive_options.go:52-54` |
| `Base` emits `ScrollHandler` | only `Scroll` does | `container/scroll.go:93-102` |
| "Focus management is container-centric; nested containers require manual orchestration" | the `Navigator` keeps a stack of `Navigable` containers and descends with `Enter` | `navigator.go:70-80`, `:171-222` |
