---
aliases:
  - "Widget catalog"
  - "Widgets"
tags:
  - tinygui
  - architecture
  - widgets
type: reference
created: 2026-11-10
updated: 2026-12-24
---

# Widget catalog

Every widget and container. Part of [[architecture]]; the citations are checked against main, as the line "Citations checked against main" there says. "Binding" = how the widget gets its data at draw time. "Draw path" = displayer calls it makes (fast path → fallback).

## Display widgets

| Widget | Source | Binding | Input | Draw path | Tests |
|---|---|---|---|---|---|
| `Label` | `widget/label.go:13-124` | `NewFitLabel(font, text, colour)` is as big as its text (`Size` follows it); `func() string` provider; `SetText` keeps the string in the label, no allocation, cut at 65,535 bytes (`:101-108`) | none (ESC deselect) | `ui.DrawText` (no allocation, glyph by glyph) at baseline `y+Height` (`:77-81`) | via `InteractiveLabelChoice` |
| `MultilineLabel` | `widget/multiline.go:161-168` | `SetLines([]string)` copies into own slice (`:71-73`) | none | `ui.DrawText` per visible line (`:96-133`) | none |
| `Log` | `widget/multiline.go:173-228` | `Append(string)`; capacity reserved at construction/`SetCapacity`, once full the oldest line is shifted out in place, no allocation (`:220-228`) | none | as above | none |
| `Separator` | `widget/separator.go:10-37` | colour field | none | `HLine`/`VLine` via `SetPixel` loop (`drawing.go:40-55`); does not use `LineDisplayer` | none |
| `Gauge[T]` | `widget/gauge.go:10-105` | `*T` + `Min/Max`; orientation from geometry (`:66`) | none | `ui.FillRect` background + fill | `gauge_test.go` |
| `MultiGauge[T]` | `widget/gauge.go` | `*[]T` stacked segments, colours per segment; each segment its part of Min..Max, cut at the bar's end, or with `Shares` its share of the total (fills the bar exactly) | none | as `Gauge` | via interactive (`WithShares`) |
| `VolumeGauge[T]` | `widget/volume_gauge.go:14-108` | `*T`; 12 bars default, green→yellow→red, dimmed above value | none | `ui.FillRect` per bar and gap (`:98`, `:104`); `math.Round` on `float64` per bar (`:88`) | `volume_gauge_test.go` |
| `SolidGauge[T]` | `widget/volume_gauge.go:37-133` | `*T` | none | two `ui.FillRect` (`:121`, `:132`) | `volume_gauge_test.go` |
| `Scope` | `widget/scope.go` | `NewScope(w, h, *ui.Theme)` (BG, Dim = grid, Border = centre lines, Ok = trace, Accent = trigger ticks); caller-owned `Samples []uint16` + `Lo/Hi` range, updated in place | none | grid lines, then one `fillRect` per pixel column spanning the min…max of its samples (peak detect) joined to the previous column; trigger level/point ticks; 0 allocations | `scope_test.go` |
| `Chart` | `widget/chart.go:25` | `NewChart(w, h, *ui.Theme)` (BG, Dim = grid, Border = axes, Ok/Accent/Warn/Bad = series colours in order, FG = labels); caller-owned `Series{Samples []int16, Color}` in `Series`, `Lo/Hi`, `DivX/DivY`, `YLabels`; `PlotBox()` | none | Scope's peak-detect columns for any number of series; a rule on the left and bottom, a tick at each division, `YLabels` writes Lo and Hi left of the plot (no strconv); 0 allocations | `chart_test.go` |
| `Canvas` | `widget/canvas.go:21` | `NewCanvas(w, h, paint func(fb.Canvas))` | none | `Paint` gets an `fb.Canvas` of the widget's size, (0,0) its corner, clipped to it (`SetPixel`, `Fill`, `Pixel`); `draw.*` helpers work on it; on a display that is not an `fb.Canvas` `Fill` goes through `ui.FillRect` and `Pixel` is Dark; 0 allocations | `canvas_test.go` |
| `CellGrid` | `widget/cellgrid.go:27-176`, `loadPalette` at `:181-191` | `NewCellGrid(cols, rows, pitch, gap, shape, cells, palette, off)`; caller-owned `Cells []uint8` (one palette index per cell, row-major, updated in place and re-read every draw) and `Palette []color.RGBA`; an index outside the palette draws in `Off`; `Shape` `CellSquare`\|`CellRound`; size `cols*pitch` by `rows*pitch`, a dot of `pitch-gap` pixels per cell | none | on a display with `ui.BitmapDisplayer` (`drawStrips`): per row of cells two RGB565 scanlines (dot edge, dot middle) built once and blitted with `DrawRGBBitmap` per pixel row, the gap band by `ui.FillRect`; otherwise `Off` over the whole grid, then `ui.FillRect` per cell (three for a round dot); only rows overlapping a `ui.Clipper` band; draws nothing if `Cells` is shorter than `cols*rows`; scanline buffers made at construction: 0 allocations | `cellgrid_test.go` |
| `Ring[T]` | `widget/ring.go`, core `widget/arcraster.go` | `NewRing(w, h, *T, min, max, *ui.Theme, opts...)` (Dim = track, Accent = arc, BG, Font and FG = the label); value clamped, read every draw; diameter `min(w, h)`, centred; options `WithThickness` (default `max(2, d/8)`), `WithStartAngle` (0 = 12 o'clock, clockwise), `WithCounterClockwise`, `WithCap(RingCapButt\|RingCapRound)`, `WithPercentLabel` ("NN%" rounded down, so "100%" only with a full ring, from a `[4]byte`), `WithLabel(func() string)` (overrides it) | none | the arc-raster core (shared with the TG-4 round widgets): per pixel of the ring, integer squared radii and Q14 cross products against the span edges, cached (float32 sin/cos) only when the value or size changes; edges smoothed over one pixel (into `BG`; no `BG`: hard outer/inner edges); runs of one colour → 1-row `fillRect`; rows outside a `ui.Clipper` band skipped; label ink box centred, `ui.DrawText`; 0 allocations | `ring_test.go` |
| `StatBand` | `widget/statband.go` | `NewStatBand(w, h, fullScale, *ui.Theme, opts...)` (BG, Dim = zone, Accent = threshold lines, FG = the mean, Ok/Warn/Bad = band by state; `WithBandAlpha`; `Restyle` after those change); `Push(dev, spread, state)` adds a column (mapped to rows there, float32 once per push), `Reset()` clears; centre row = dev 0, ±fullScale = top/bottom edge (clamped); option `WithBandZone(threshold)` shades centre ± threshold with dashed threshold lines on its edge rows. A calibration strip per sensor axis (TG-3) | none | integer only, inside the display's clip: BG/zone as three wide runs, per column the band as up to three vertical runs (blended over BG / over Zone, newest column a shade brighter), 2-on-2-off threshold dashes, then the mean as a 1-px line joined to the previous column by a vertical step; 0 allocations; 162×26 with full history ≈ 15 µs on the host | `statband_test.go` |
| `ThresholdBar[T]` | `widget/thresholdbar.go:7-152` | `NewThresholdBar(th, w, h, min, max, step, low, high *T, value func() T)`: `value` is read every draw (nil reads `min`), `low`/`high` point at the owner's marks, edited in place (nil: the bar owns them at `min`/`max`); marks clamped into the range and into order; `*ui.Theme` (Border, Accent, FG) | when selected: `NEXT/UP` raise the edited mark by `step`, `PREV/DOWN` lower it (low stays ≤ high), `ENTER` goes from the low mark to the high mark and, on the high mark, deselects; the rest to `WidgetBase`; selecting starts on the low mark; not selected: `Interact` is false | `ui.VLine`/`ui.HLine` (`SetPixel` loops) only: a frame end each side (a second inside when selected), the value as a `HLine` from the left edge at mid height, low mark a tick in the lower half, high mark a tick in the upper half, the edited mark full height; position in float32 as `Gauge` does; 0 allocations | `thresholdbar_test.go` |
| `Bitmap16` / `Bitmap8` | `widget/bitmap.go:32-97` | caller-owned `[]uint16` / `[]uint8`, not copied | none | `DrawRGBBitmap` / `DrawRGBBitmap8`; silently draws nothing if the displayer lacks it or the slice is short (`:42-58`, `:76-92`) | `bitmap_test.go` |
| `Icon` | `widget/icon.go:8-102` | `func() string` holding PNG bytes | none | `png.Decode` decodes the PNG once per image change into a shared 1.5 KB line buffer (`png/png.go:16`) | via interactive |
| `BitmapBase[T]` | `widget/bitmap.go:8-29` | shared base of `Bitmap16`/`Bitmap8`: size + caller-owned pixel slice | none | — (embedded, no `Draw`) | via bitmaps |
| `HorizontalGauge`, `VerticalGauge` (+ `Multi…`, `…InteractiveGauge` variants) | `widget/gauge.go:35-43`, `:139-147`; `widget/interactive_gauge.go:34-58`, `:162-184` | type aliases of the generic gauges, kept for compatibility and marked `Deprecated:` (as are their `New…` constructors; use `NewGauge`, `NewMultiGauge`, `NewInteractiveGauge`, `NewInteractiveMultiGauge`); orientation comes from the geometry | — | — | — |
| `Doc` | `widget/doc.go:1-16` | not a widget: the package comment of `widget`, with no type or `Draw`; it groups the widgets by job (text and numbers, controls, values on a scale, pictures) | — | — | — |

## Interactive widgets

| Widget | Source | Edits | Commands | Commit model |
|---|---|---|---|---|
| `Toggle` | `widget/toggle.go:11-83` | `getter/setter func(bool)` (the only widget with getter/setter callbacks) | `ENTER/LEFT/RIGHT` flip immediately | immediate; background via `ui.FillRect`, label via `ui.DrawText` (`:45-64`) |
| `Button` | `widget/button.go` | `NewButton(w, h, *ui.Theme, label, onPress)`; `NewFitButton(th, label, onPress)` (sized to its label); `SetLabel`, `SetEnabled`; `Hint` | `ENTER` presses; a `ui.Activator`, so a Navigator's Enter presses at once (no edit mode); disabled does nothing and is skipped | outline on the theme background; the cursor fills it with the theme's selected colours; disabled is dim; the label's ink is centred (`inkBox`); 0 allocations |
| `ValueLabel` | `widget/valuelabel.go` | `NewValueLabel(th, w, h, Format, get)`; `NewFitValueLabel(th, Format, get)` is as wide as the number it shows now (`Size` and `Hint` follow `get`); `Format` (prefix, width, decimals, suffix) | none | the formatted number drawn from a buffer made at construction; selected, in the theme's selected colours; 0 allocations |
| `RadioGroup` | `widget/radio.go` | `NewRadioGroup(w, *ui.Theme, options, WithRadioIndex(*int), WithRadioChange(fn), WithRadioDisabled())`; height one theme line per option | the `InteractiveSelector`'s choice with a vertical map: `DOWN`/`NEXT`/`RIGHT` go on, `UP`/`PREV`/`LEFT` go back, wrapping, choosing at once; `ENTER`, `ESC`, `BACK` are the navigator's; the bound index is re-read every draw | a 7 by 7 ring per option, a 3 by 3 dot in the chosen one; with the cursor on the group the chosen row is filled with the selected colours; disabled is dim; 0 allocations |
| `InteractiveLabel[T]` | `widget/interactive_label.go` | `*T` via `WithValue` | `UP/NEXT ±small`, `LONG_UP/RIGHT ±large`, `ENTER` commit, `ESC/BACK` revert | pending copy; text built in a fixed 40-byte buffer: the number via `strconv` (a String method isn't used — names need `WithFormatter`), a formatter's text cut to fit, `▲ … ▼` while selected; no allocation; `Text()` is a view valid until the next `Text`/`Draw` |
| `InteractiveGauge[T]` | `widget/interactive_gauge.go:10-130` | `*T` | as label | pending copy drawn by the embedded `Gauge` |
| `InteractiveMultiGauge[T]` | `widget/interactive_gauge.go:133-331` | `*[]T`, max 4 segments (`widget/numeric.go:20`) | `UP/DOWN` value, `LEFT/RIGHT` segment, `ENTER` next segment then commit | fixed arrays `[4]T` for pending/original (`widget/interactive_gauge.go:139-140`) |
| `InteractiveIcon` | `widget/interactive_icon.go:7-110` | `[]string` PNGs, external `*int` | `UP/NEXT/RIGHT` forward, `DOWN/PREV/LEFT` back, wraps | immediate; the PNGs are decoded once at construction into an `iconSheet` (`widget/icon.go:113-159`), a press only changes the index |
| `InteractiveSelector[T]` | `widget/interactive_selector.go:6-113` | `[]T`, external `*int` | as icon; `ESC/BACK` reset to external | helper, not a widget (no `Draw`) |
| `InteractiveLabelChoice` | `widget/interactive_choice.go:11-133` | `[]string` | selector | label text replaced on change |
| `InteractiveIconChoice` | `widget/interactive_icon_choice.go:5-98` | `[]string` PNGs | selector | icon image replaced on change |
| `InteractiveWidgetChoice[T]` | `widget/interactive_widget_choice.go:12-187` | `[]T` widgets | selector, else forwards to current child | draws only the current child |
| `InteractiveMultiline` | `widget/multiline.go:231-273` | `SetLines([]string)` | `UP/NEXT` older, `DOWN/PREV` newer, `LONG_UP/DOWN` by a page | scrolls a view; no commit |
| `InteractiveLog` | `widget/multiline.go:276-315` | `Append(string)` (capacity-capped `Log`) | as `InteractiveMultiline` | follows the newest line unless scrolled |

Options: interactive numeric widgets share `InteractiveOption[T]` (`widget/interactive_options.go:13-163`), a struct of closures: two for what every editor shares (`editCore`, `numEditor`) and one per widget kind. Unsupported combinations are silently ignored (e.g. `WithFormatter` on a gauge has no `applyGauge`, `:76-82`).

## Containers

| Container | Source | Behaviour |
|---|---|---|
| `Base[T]` | `container/base.go` | child slice, layout strategy, padding/margin, selection/activation, idle timeout, child visibility in a `[]int8` by index (was a map hashed by reflection on TinyGo, F-38) |
| `Scroll` | `container/scroll.go:9-175` | `Base[ui.Widget]` + offsets; content size measured once at construction (`:104-114`, called at `:38`); draws only intersecting children (`:137-175`); observers |
| `ScrollObserver` / `ScrollChange` | `container/events.go:5-16` | observer interface and event (offset delta + absolute offset) that `Scroll` sends to registered observers; only `Scroll` emits scroll events (also to children implementing `ui.ScrollHandler`) |
| `ScrollChoice` | `widget/scrollchoice.go` | `Scroll` + `InteractiveSelector`; keeps the focused child visible by re-measuring the layout from the first child with a cursor it keeps (F-41) |
| `Pages` | `container/pages.go` | one page of many shown; `NewPages(w, h, specs, opts...)`, pages built on demand from `PageSpec{Name, Build}`; `WithKeep(n)` limits how many stay built (default: every page; fewer releases the least recently shown, `WithOnRelease`, and rebuilds allocate), `WithHistory(n)` bounds `Back` (default 8); `BuildAll` builds every page in setup (nothing built or allocated later); no allocation after construction; `WithTabs(Tabs{Theme, Height, Prev, Next})` draws a strip of tabs above the page (names from the specs, the shown tab in the selected colours, a rule under it; the page is drawn below it) and, with `Prev`/`Next`, switches tabs on commands the page leaves unhandled (`container/pages.go:36`, `:50`, `:350`); tests `tabs_test.go` |
| `Overlay` | `container/overlay.go` | up to `MaxOverlays` (4) modal layers (popups, dialogs, dropdown lists) over a base |

## Layouts

`layout/layout.go`: `HList(p)`, `VList(p)` (stateless), `Grid(px,py)`, `HFlow(spacing,max)`, `VFlow(spacing,max)` (stateful closures; state survives across frames, measured defect in [[findings]]).

## Missing compared with mature toolkits (inventory only)

No button, checkbox/radio group, slider with thumb, spinner, text input/keyboard, list with item templates, table, tabs/pager (planned in [[design-intent]]), dialog/message box, chart (line, bar, sparkline, scatter), arc/needle meter, image with transparency, theming/styles, clipping. Gap matrix vs LVGL and Fyne is TG-1b.
