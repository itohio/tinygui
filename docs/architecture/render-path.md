---
aliases:
  - "Render path"
  - "Frame loop"
tags:
  - tinygui
  - architecture
type: reference
created: 2026-11-10
updated: 2026-11-26
revision: 748f7c5
---

# Render path

How one input becomes pixels, at `748f7c5`. Part of [[architecture]].

The library has no main loop, event queue or frame scheduler. The application owns the loop; both examples use the same shape (`examples/choice/main.go:169-238`, `examples/gauge/main.go:223-278`): poll buttons, call navigator or widget methods, redraw everything, sleep 33 ms.

```mermaid
sequenceDiagram
  participant HW as Buttons (GPIO poll)
  participant App as App loop (examples/*/main.go)
  participant Nav as Navigator
  participant C as container.Base / Scroll
  participant W as Widget
  participant D as Displayer (st7735)
  HW->>App: pin level change (pinReader.poll → gesture Feed)
  App->>App: gesture Tick, Next → Short / Long / Double
  App->>Nav: Next / Enter / Back / Focus
  Nav->>C: SetIndex / SetActive (+ focus/select/activation hooks)
  App->>W: navigator.Current().Interact(cmd)
  W->>W: mutate pending/committed state
  App->>D: FillScreen(black)
  App->>C: root.Draw(&ctx)
  loop each child
    C->>C: ctx.Clone, visibility test, VisibleHandler
    C->>W: Draw(childCtx)
    W->>D: FillRectangle / SetPixel / DrawRGBBitmap / ui.DrawText
    C->>C: layout Strategy advances ctx cursor
  end
  App->>D: Display()
  App->>App: time.Sleep(33ms)
```

## Steps with sources

1. **Input sampling.** The app polls pins each iteration, feeds each press or release to a `gesture.Detector` (`Feed`), calls `Tick`, and drains `Next` for `Short`, `Long` and `Double` (`examples/choice/main.go:31-55`, `:169-175`); [[navigation-and-input]] lists the input sources. `examples/board` also offers `PeekButton`, which blocks until release and services the watchdog (`examples/board/button.go:12-20`); the examples do not use it.
2. **Command routing.** Two routes coexist:
   - *Navigator route*: `Navigator.Next/Prev/Focus/Enter/Back` change selection and activation on the container at the top of its stack (`navigator.go:104-213`).
   - *Direct route*: the app calls `navigator.Current().Interact(cmd)` itself (`examples/choice/main.go:184-186`). `Base.Interact` forwards a command to the selected child only when the container is active (`container/base.go:229-244`); otherwise it handles `PREV/NEXT/ENTER` (`container/base.go:340-363`).
   The navigator never calls `Interact`; translating buttons to `Navigator` calls versus `UserCommand`s is left to each app. Details: [[navigation-and-input]].
3. **State change.** Editors change a pending value on `UP/DOWN/LEFT/RIGHT` and write it back on `ENTER` (`widget/interactive_label.go:83-116`, `widget/interactive_gauge.go:106-139`). Nothing is marked dirty.
4. **Clear.** The app clears the whole screen every frame (`examples/choice/main.go:164`). On the ST7735 this is a full-screen SPI fill because the driver is unbuffered: `Display()` returns nil without doing anything (drivers v0.31.0 `st7735/st7735.go:233-235`).
5. **Draw.** `Base.Draw` clones a context sized to the container minus margins, sets the cursor to margin+padding, then for each child: visibility test, `VisibleHandler` on change, `Draw`, layout step (`container/base.go:169-204`). `Scroll.Draw` does the same through an `offsetContext` that subtracts the scroll offset from `DisplayPos` (`container/scroll.go:70-78`, `:164-181`). A container with an arranger draws through `drawArranged` instead of the layout loop (`container/base.go:206-226`, called from `:180-182`). On a display that implements `ui.Clipper` (a banded framebuffer reports the band it holds, `drawing.go:28-35`), `Base.Draw` and `drawArranged` skip a visible child that does not reach the band, grown by `clipSlack` (4 px) for focus frames (`inClip`, `container/helpers.go:44-61`; called at `container/base.go:194` and `:222`); the child's visibility stays the container's box, so a band sends no `VisibleHandler` events.
6. **Widget draw.** Widgets read bound values and paint directly to the displayer at absolute coordinates: rectangles through `RectangleDisplayer` when available (`widget/gauge.go:74-88`), text through `ui.DrawText` (`widget/label.go:36` → `text.go:16-28`), bitmaps through `BitmapDisplayer` (`widget/bitmap.go:42-58`), PNG icons decoded once into an RGB565 buffer and blitted on each draw (`widget/icon.go:20-47` → `drawing.go:91-110`).
7. **Flush.** The app calls `display.Display()` (`examples/choice/main.go:166`); a no-op on unbuffered SPI panels, a full buffer transfer on buffered ones (e.g. SSD1306).

## Consequences

- Every frame repaints every visible pixel even when nothing changed; on an unbuffered panel the clear-then-draw sequence is visible as flicker #verify (needs the device: [[discovery]]).
- Cost per frame grows with the widget count and area, not with what changed. Measurements: [[baseline]].
- Widgets can paint outside their context: no clip rectangle is passed or enforced (`context.go:17-27` has no clip API). A display can still report the part of the screen it holds through `ui.Clipper` (`drawing.go:28-35`): containers use it to skip children outside it (step 5), and a few widgets skip rows outside it (`widget/arcraster.go:76`, `widget/cellgrid.go:74`, `widget/statband.go:182`).
- Layout runs every frame inside `Draw`. With a cursor strategy (`WithLayout`) it is interleaved with painting: there is no separate measure/arrange pass (`container/base.go:185-203`). With an arranger (`WithArranger`), `drawArranged` first asks the arranger for every child's rectangle, then draws the children (`container/base.go:206-225`); a container created with a zero width or height is measured once, in `New`, through `layout.Measurer` (`container/base.go:136-141`).
