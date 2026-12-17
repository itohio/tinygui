---
aliases:
  - "Drawing helpers"
  - "draw package"
tags:
  - tinygui
  - architecture
  - drawing
type: reference
created: 2026-12-17
updated: 2026-12-17
revision: 772011d
---

# Drawing helpers (`draw`)

Package `draw` (`draw/`) holds the stateless primitives a small mono or colour screen needs and the widgets do not cover: outline, invert, string-art bitmaps, a scrollbar, two dials, big block digits, text at an integer scale and a waveform plot. They were written twice, in the lofi pedal and in EasyRobot's panel demo, and live here once.

Every function draws into an `fb.Canvas` ([[architecture]], package `fb`): `drivers.Displayer` plus `Fill` and `Pixel`, which both `fb.Mono` and `fb.RGB565` satisfy. The colour is an argument (`fb.Lit` on a mono frame, which lights a pixel when the red channel is 128 or more). Nothing in `draw` allocates and nothing imports a device or a chip package; the tests check the first (`AllocsPerRun` = 0 per helper, on a mono and an RGB565 frame), and `rg` over the package finds no `machine` or `device/` import.

| Helper | What it draws | Source it replaces |
|---|---|---|
| `Outline(m, x, y, w, h, c)` | 1-pixel rectangle outline | pedal `box` |
| `Invert(m, x, y, w, h)` | flips every pixel of the rectangle (each channel complemented), clipped to the display; **the only helper that reads pixels back** | pedal `invert` |
| `Bitmap1.Draw(m, x, y, scale, c)` | string art, `#` lit, each lit pixel a `scale` by `scale` block | pedal `bitmap`, `bitmap2x` |
| `Scrollbar(m, ScrollbarStyle, c, total, top, rows)` | a solid 3-pixel thumb and a dotted track | pedal `scrollbar` |
| `Knob(m, c, cx, cy, value, top)` | a ring with 11 ticks and a pointer over 270 degrees, with an overshoot past 10 | pedal `drawKnob` |
| `Pot(m, c, cx, cy, r, value, top)` | a dotted track, a solid arc to the value, a pointer and a pivot | pedal `ui.DrawPot` |
| `BlockFont.Draw(m, x, y, scale, c, b)`, `Digits5x7` | string-art glyphs at an integer scale; `Digits5x7` is the pedal's digits and period | pedal `bigText` |
| `Scaled{D, OX, OY, K}` | a `drivers.Displayer` that draws every pixel as a K by K block: a scaled `tinyfont` glyph is `glyph.Draw(&scaled, 0, 0, c)` | EasyRobot `blockDisplay`, tufty `scaleDisplay` |
| `NewScaledFont(base, k)` | a `tinyfont.Fonter` that draws `base` at scale k: pass it to any widget or `ui.DrawText` for a big title without a second font table; metrics grow by k; one reused glyph, so not for two goroutines; falls back to block fills on a displayer that is not an `fb.Canvas` | tufty `scaledFont` |
| `Plot(m, c, Rect, trace, gain)` | a waveform trace with a dotted centre line | EasyRobot `scope.Plot` |

`Knob` and `Pot` use `math.Sincos`; put them on a core with an FPU or time to spare.

## On a banded or page-by-page display

A helper that loops over rows (`Invert`, `Bitmap1.Draw`, `Scrollbar`, `BlockFont.Draw`) asks the canvas for the rows it holds (`ui.Clipper`, [[render-path]]) and skips the rest; the pixels left are those of a full frame (a test draws a 64-row frame in bands of 20 and compares). `Invert` reads pixels, so a display with no framebuffer to read must give it a canvas that holds the rows it reads, or the caller draws the inverted row itself.

## Pixel identity with the originals

`draw/ref_test.go` keeps the pedal's and EasyRobot's original functions unchanged; `TestHelpersMatchTheOriginalsByteForByte` draws 200 random argument sets of each through the original and through `draw` into a 128 by 64 frame and compares every byte.
