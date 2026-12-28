---
aliases:
  - "Navigation and input"
  - "Navigator"
tags:
  - tinygui
  - architecture
type: reference
created: 2026-11-10
updated: 2026-12-24
---

# Navigation and input

Part of [[architecture]]; the citations are checked against main, as the line "Citations checked against main" there says.

## Commands

`UserCommand` is a `byte` enum (`widget.go:4-47`): navigation (`UP DOWN LEFT RIGHT NEXT PREV ENTER ESC BACK`), edit/storage verbs (`DEL RESET SAVE LOAD`), long-press variants (`LONG_UP` … `LONG_RESET`), `IDLE` for timeouts and `USER = 64` as the first app-defined code. No widget handles `DEL`, `RESET`, `SAVE`, `LOAD`, `LONG_LEFT/RIGHT/ENTER/ESC/BACK/DEL/RESET` (grep of `widget/` and `container/`). There is no pointer/touch or encoder-delta type; an encoder maps to `UP/DOWN` or `NEXT/PREV` per detent.

## Two navigation layers

```mermaid
flowchart TD
  App["App loop"] -->|Next/Prev/Focus/Enter/Back| Nav["Navigator<br/>stack of Navigable"]
  App -->|"Current().Interact(cmd)"| W["Focused widget"]
  Nav -->|SetIndex / SetActive on an Activatable| C["container.Base"]
  C -->|"Interact when active"| W
  C -->|"FocusHandler / SelectHandler / ActivationHandler / ExitHandler"| W
```

### Navigator (`navigator.go`)

- Holds a fixed stack of up to `MaxNavDepth` (8) `Navigable`, root first; `NewNavigator(nil)` panics. `Enter` into a container deeper than that is refused (returns false).
- `Next/Prev` move to the next selectable child of the top container, skipping widgets whose `CanSelect()` or `Enabled()` is false (`:114-144`, `:357-382`). No wrap-around: at the ends they return false.
- `Enter` selects the first selectable child if none, activates it, and pushes it when it is itself `Navigable` (descending into a sub-container); otherwise emits `Activated` (`:175-222`).
- `Back` deactivates the top container; if it was not active, pops one level (`:228-249`). The root is never popped.
- Observers get `FocusChanged`, `Activated`, `Deactivated` with the `Path`. `Path()` and the events' `Path` are the navigator's own buffer, valid until the next navigation: navigating never allocates (`TestNavigatorNavigatesWithoutAllocating`; the old fresh slice per event was 22 allocations for a short focus/enter/back sequence).
- `Walk` traverses the whole tree depth-first with paths built in a fixed buffer (valid during the callback); containers nested deeper than `MaxNavDepth` are not descended into.

### Pages (`container/pages.go`)

Enter on a `ui.Activator` (`Activate() bool`: `Dropdown` opens its list, `Toggle` flips) acts at once instead of leaving the widget active for its commands; observers get `NavigatorEventActed`. While a `ui.Modal` overlay host above the root reports the root blocked (`container.Overlay.ModalFor(root)`: a dialog or list is open over it), the Navigator refuses focus moves, Enter and Back — the app routes the buttons to the overlay meanwhile. Only a root under the top layer is blocked: a Navigator rooted inside the top layer (a panel opened as a layer with its own Navigator) keeps working, and is blocked in turn while a dialog or list is open over it.

An app with many pages hands them to `container.NewPages(w, h, specs, opts...)` as `PageSpec{Name, Build}`: a page is built the first time it is shown, and by default every page stays built once shown. `WithKeep(n)` lowers that to n to save memory: the least recently shown is released (`WithOnRelease` lets the app drop its references) and is rebuilt — the app's Build allocating — when shown again. `Back` returns through a bounded history (`WithHistory(n)`, default 8) of the pages shown before, rebuilding released ones. Show, Back and Draw allocate nothing in `Pages`; building is the page's own work. An app that must allocate nothing after setup (the owner's rule for apps that can run without a GC) keeps the default (or `WithKeep` at least the page count) and calls `BuildAll` in setup: every page is built once and showing pages never builds again (memory: every page resident). State that must outlive a page (sensor history, logs, simulations) belongs in models the builders reference, not in the page. Tests: `TestPagesBuildLazilyAndKeepABoundedNumber`, `TestPagesBackThroughABoundedHistory`, `TestPagesNavigateWithoutAllocating`, `TestPagesDefaultKeepsEveryPage`. The Tufty showcase keeps the default (all 14 pages built in setup, `BuildAll`).

### Container activation (`container/base.go`)

- `index` (-1 = none) and `active` (selected child receives input) (`:18-19`).
- `SetIndex` deselects every child and selects the target, firing `SelectHandler` and focus hooks (`:279-297`); this is O(children) per focus move.
- `SetActive` toggles `ActivationHandler` and `ExitHandler` on the old/new child (`:310-342`).
- `Interact` while inactive: `PREV/NEXT` move focus, `ENTER` activates, others fall to `WidgetBase.Interact` (only `ESC` handled) (`:377-400`). While active: forwards to the selected child (`:261-276`).
- `IDLE` + elapsed `Timeout` (default 10 s, `:163`) clears the selection (`:370-375`). `lastTime` uses `time.Now()` on every non-idle command (`:265`).

### Selectors

`widget.InteractiveSelector[T]` is the shared index-over-items helper: wraps around, optional external `*int` binding, change callback (`widget/interactive_selector.go:6-113`). Its index, binding and commands are one `choiceIndex` (`widget/choice_index.go:5-98`), which `InteractiveIcon` uses too; they differ in the end policy only: a bound index outside the items is clamped by the selector and wrapped by the icon. Used by `InteractiveLabelChoice`, `InteractiveIconChoice`, `InteractiveWidgetChoice` and `widget.ScrollChoice` (`widget/scrollchoice.go:41-46`), which also auto-scrolls the focused child into view (`widget/scrollchoice.go:123-158`).

## Input sources

| Source | API | Source lines | Notes |
|---|---|---|---|
| GPIO button, new code | `gesture.New(opts…)`, then `Feed(Edge)`, `Tick(ms)`, `Next()` | `gesture/gesture.go:1-85` (package doc) | the path for new code. Debounced press/release edges (`Edge{Button, Pressed, AtMs}`) in; `Short`, `Long`, `Double` out. Long fires while the button is held; `WithoutDouble()` makes a Short fire at the release instead of after the double-click window. `AtMs` must be when the edge happened, not when it was noticed. `DoubleMs` must exceed about three poll periods or a second press can never arrive in the window. Feed from the loop that ticks: there is no lock, so an interrupt handler needs its own hand-off ring first. Board-neutral: the board debounces and feeds edges (`pinReader` in `examples/choice/main.go` is the smallest sketch) |
| GPIO button, blocking | `board.PeekButton(pin) time.Duration` (`examples/board`) | `examples/board/button.go:12-20` | the blocking board helper: sleeps 10 ms then 1 ms polls, services the watchdog, returns how long the button was held. Kept because the separate `tinytufty2040` demo app calls it; new code uses `gesture` |
| Line protocol | `CommandStreamMux` over `io.Reader` | `mux.go:10-124` | reads 1 byte per `Read` (`:25`), splits on `\r`/`\n` (`:72`), dispatches `cmd arg` to a `map[string]func([]byte)`; the map key is an `unsafe.String` view of the line, not a `string(line)` copy, so the lookup allocates no key string (`:118-121`) |
| Serial | `board.SerialReader` (`examples/board`; `io.Reader` over `Buffered()/ReadByte()`) | `examples/board/serial_reader.go:9-36` | non-blocking: returns 0 bytes when nothing is buffered, so `CommandStreamMux.Run` spins with `runtime.Gosched()` (`mux.go:35`); breaks the build on classic ESP32: [[t-0001-m5stickc-examples-build]] |
| Duration editing | `DurationAdd/DurationSub` | `duration.go:5-20` | step scaled to the value's decimal magnitude |

Source lines in this table are checked against main, as the line "Citations checked against main" in [[architecture]] says.

## Observations

- The `Gesture → UserCommand` mapping is app logic: each app has its own `(button, kind)` switch (the `Next` loop in `main` of `examples/choice/main.go` and of `examples/gauge/main.go`), and the two differ. That is on purpose for now; a library-level mapper (buttons/encoder → commands → navigator) is not built.
- Focus moves never request a redraw; the app's fixed-rate full redraw hides that.
