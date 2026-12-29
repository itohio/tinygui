# What tinygui's abstractions cost

`scripts/overhead.sh` measures 28 abstractions against a direct version that does the same work, and writes `docs/overhead-results.md`. Each pair leaves the same bytes in the frame (`internal/overhead/pairs`, `TestPairsDrawTheSameBytes`) and allocates nothing (`TestPairsAllocateNothing`), so a difference is the price of the abstraction.

| pair | via the abstraction | direct |
|---|---|---|
| `fill` | `fb.Canvas.Fill`, an interface call | `(*fb.Mono).Fill`, a concrete call |
| `knob` | `draw.Knob` on an `fb.Canvas` | the same drawing on a `*fb.Mono` |
| `page` | `valuepage.Page` drawn through a `ui.Context` | the calls its `Draw` makes, written out with the page's numbers |
| `banded` | `fb.PaintPages`: one-page scratch, the screen drawn 8 times | one full frame drawn once |
| `theme` | colours from `ui.Theme.Colors(state)`, 24 cells | the same colours as constants |
| `button` | three `widget.Button`s (rest, cursor, disabled) | the same drawn with the colours and the label position written in |
| `radio` | a `widget.RadioGroup`, three options, cursor on it | the same rows written out |
| `label` | `widget.ValueLabel`: a `Format` written into its own buffer, 4 rows | `strconv.AppendInt` and the point and unit put by hand |
| `bar` | `widget.ThresholdBar`, selected: a value line and two marks, 4 bars of 120 by 8 | the same lines drawn by hand with the positions computed inline |
| `hold` | `gesture.HoldTiers`: 3 buttons, tiers over 1 s and 5 s, 7 presses | the same decoder written by hand on a `Debouncer` |
| `tabs` | a `container.Pages` with a three-tab strip (`WithTabs`) | the strip written out |
| `chart` | a `widget.Chart`: two series, a 4 by 2 grid, axes and y labels, 100 by 40 | the same lines written out |
| `canvas` | a `widget.Canvas` painting a knob and an outline in its own coordinates | the same calls with the offset added by hand |
| `fit` | a `container.Base` row of a `NewFitLabel` and two `NewFitButton`s, zero-sized and measured from their text | the same row with every position worked out at setup |
| `scaledfont` | `draw.ScaledFont` at scale 2 drawn through `ui.DrawText`, two lines | the same glyphs through `draw.Scaled` by hand |
| `row` | a status line (a marker and three `NewFitValueLabel`s) laid out by `container.Base` with `layout.HList` from their own sizes | the same text at x offsets worked out at setup |
| `shift` | a `widget.Button` drawn through `ui.Shift` (a context moved by 3, 4) | the same button drawn through a context started at the moved position |
| `gauge` | `widget.Gauge[int16]`: three horizontal bars of 100 by 8 and one vertical of 8 by 50, drawn through the generic widget | the same four bars with the position worked out for `int16` inline |
| `nav` | `ui.Navigator` over two `container.Base` pages of two buttons: eight presses (focus a page, enter it, next, back out, the other page, enter, next), the frame, then three presses that back out of everything | the same presses handled with an index per level and a switch, setting the buttons' selection by hand; both draw the same four buttons |
| `list` | `list.List` of six rows (five with an int value, one static) in a window of four, with its scrollbar: drawn at the top, scrolled by three presses, drawn again | the same rows in a slice, the cursor and the window kept in two ints, drawn by hand with the same text, invert and scrollbar calls |
| `input` | `input.Encoder` and `input.Map` (the menu's) turning a script of 25 encoder readings (five detents, a bounce and an edge the loop missed) and four button gestures into commands, applied to six cells and drawn | the same decoding with a transition table between the phase states and a count, and the mapping as a switch over the gesture; same commands, same cells, same frame |
| `edit` | `widget.InteractiveGauge`, `InteractiveLabel` and `InteractiveMultiGauge` (range 0 to 10) each running select, UP, UP, ENTER, select, UP, ESC, UP; the committed values drawn as three bars | three hand-written editors (a committed value, a pending one, an open flag): same values, same frame |
| `icon` | `widget.Icon` twice (one PNG each) and a `widget.InteractiveIcon` of the same two PNGs, drawn at four places of an RGB565 frame (the interactive one on the first image, pressed UP, drawn on the second) | the same two images decoded at setup and blitted at the same four places by hand: same pixels; both programs link the PNG decoder, so the difference is the widgets' own code |
| `rgb565` | `widget.Canvas` painting a screen fill, three rectangles (one wider than the widget, so clipped) and 24 pixels into an `fb.RGB565` | the same pixels written into a plain `[]uint16` by hand, with the colours converted once at setup by a copy of the conversion: no `fb` call, and the direct program links none (`NewRGB565Direct`); `fb.RGB565`'s `SetPixel`, `FillRectangle` and `FillScreen` are what the pair guards |
| `scope` | `widget.Scope` (a 60-sample trace, grid, trigger ticks), `widget.StatBand` (with a zone, 40 pushed columns), `widget.Ring` (70 %) and two `widget.Separator`s on a 96 by 48 RGB565 frame | the same pixels replayed from a table of 409 rectangles (`scope_table.go`, generated from what the widgets draw) with no widget linked, so the difference is the four widgets' code (the table is in the direct program). A change in what one of them draws fails `TestPairsDrawTheSameBytes` until the table is regenerated (the header of `scope_table.go` says how) |
| `interact` | `container.Pages` (with tab keys), `container.Base` and `widget.ThresholdBar` handling a script of 15 keys sent through `Pages.Interact` (focus a bar, edit its low and high marks, leave it, switch page, edit another), then drawn | the same handling written out as one switch per level, ending in the same state and the same frame; the direct program calls none of the three `Interact` methods and draws the bars with their `Draw` |
| `vgauge` | two `widget.VolumeGauge[float32]` (12 and 10 bars, the default colour ramp), a `widget.SolidGauge[float32]` and a `widget.MultiGauge[float32]` (a three-value mix drawn as shares of its total) on a 160 by 48 RGB565 frame, as tufty's battery and Gauge pages build them | the same pixels drawn by hand: a table of each bar's lit and dim colour (`vgauge_table.go`), the slot geometry in integers, the fill and the mix in float32; the direct program calls `pairs.NewVGaugeDirect`, which builds no widget. A change in the ramp fails `TestPairsDrawTheSameBytes` until the table is regenerated (the header of `vgauge_table.go` says how) |
| `bitmap` | two `widget.CellGrid`s (10 by 6 cells: round dots on a 5 px pitch, as tufty's water page draws them, and square 2 px tiles), a `widget.Bitmap16` and a `widget.Bitmap8` (16 by 12) on a 96 by 64 RGB565 frame | the same pixels drawn by hand through the frame's own calls: a rectangle per dot and one `DrawRGBBitmap` or `DrawRGBBitmap8` call per image; the direct program calls `pairs.NewBitmapsDirect`, which builds no widget. Both versions draw into the same `fb.RGB565`, so the difference is the three widgets' code |

**What a second value type costs.** `widget.Gauge` and the rest of the gauge family are generic over `widget.Number`, and TinyGo compiles a separate copy of the generic code for each type it is used with. `size/gauge2_via` is the `gauge` pair's via side plus the same four gauges over `uint8`; its flash less `gauge_via`'s is what one more type costs. Measured on this tree: `gauge_via` 2,928 B and `gauge2_via` 3,920 B over the floor, so **a second type costs 992 B of flash**, about a third of the gauge's own cost; the gauge pair's cost over the direct version is +288 B. `scripts/overhead.sh` prints the figure on standard error as a `stencil:` line; it is not a pair (it has no direct version), so it is not in the results table or the gate. The probe uses an integer type of 32 bits or less on both sides, so it does not measure what a float type adds (the float path links the soft-float adder); that is not measured.

## How to run it

```sh
scripts/overhead.sh            # writes docs/overhead-results.md and prints it
```

It needs `go` and `tinygo` and fetches nothing. Sizes come from `tinygo build -size short` for `waveshare-rp2040-zero` of one small program per variant (`internal/overhead/size/<pair>_via|_direct`) minus the floor (`size/base`). They are exact and repeat to the byte. Time is host `go test -bench`, the fastest of 5 runs; it moves with the machine, so compare a run with an earlier run on the same machine, and read a difference under about 15 % as noise. Time on the chip: `examples/overheadchip` prints, for every pair, nanoseconds per run of the via and the direct version (median, minimum and maximum over 8 batches of 200 runs, two decimals; the chip's clock ticks every microsecond, so a batch is known to a microsecond and one run to about 5 ns). The report opens with a header naming the build and the clock, and repeats every 5 s, so a capture opened late still gets a whole one; the formatting is tested on the host (`go test ./internal/overhead/chip/report`). It builds (`tinygo build -target=waveshare-rp2040-zero ./examples/overheadchip`, and for `-target=tufty2040`) and has not been flashed or run; it waits for a board slot.

## The release check

`internal/overhead/baseline.txt` holds the harness numbers per pair (flash and RAM of the via and direct programs, allocations of each) at `v0.1.0` and at a later `main`, each section named with its commit. `scripts/overhead-check.sh` runs the harness and compares it with the last section (or `scripts/overhead-check.sh v0.1.0` with that one). It exits 1, naming the pair, when:

- a pair's flash cost (via minus direct) grew by more than 32 B over the baseline's;
- a pair's RAM cost (static RAM via minus direct) grew by more than 32 B over the baseline's;
- a pair allocates (allocs per run above 0);
- a pair that is in the baseline is gone;
- a pair is in the run and the last section has no line for it (against an older section, which is history, it is a note);
- a pair the last section marks `retired` is still in the run.

A pair whose via flash grew by more than 32 B while its flash cost did not (the direct program grew with it) is listed in a note and passes. A new pair lands with its line in the same change. A pair is taken out of the harness on purpose by changing its baseline line to `pair retired`, not by deleting it. A cost that fell is not a failure; lower the baseline's number in the same change so the gain is kept.

**When it runs:** at every release point, before a tag. It builds a TinyGo program per variant and takes a few minutes, so it is not part of the LAND minimal gate (unit tests of the touched packages). The comparison itself is tested without TinyGo: `go test ./internal/overhead/ohcheck`; `RESULTS=docs/overhead-results.md scripts/overhead-check.sh` compares an existing table.

**The tufty image line:** `internal/overhead/tufty-image.txt` holds one line, the flash and RAM of tufty's whole firmware image, and `scripts/tufty-size.sh <tufty-worktree>` builds the image against this tree and fails when either is more than 32 B over it, which covers the widgets no pair measures; the line is re-recorded only on Leader's word, at a tufty pin move.

## Results per release

One frozen table per release, to compare sizes byte for byte: [v0.1.0](overhead-results-v0.1.0.md) (13 pairs, from the baseline's v0.1.0 section) and [v0.2.0](overhead-results-v0.2.0.md) (17 pairs, from the size-gate run before the tag). A new `docs/overhead-results-<tag>.md` is written at each tag, from that tag's size-gate run (`scripts/overhead-check.sh` runs the harness; its table is the one to keep). [`overhead-results.md`](overhead-results.md) is the file `scripts/overhead.sh` writes by default, so it is the latest run and is overwritten by the next one.

## The three largest costs (at eba49f0)

1. **The band path links `fmt`: +44,064 B flash.** `banded` via is 44,672 B over the floor, direct is 608 B. The path is `fb.WithBand`, `Mono.SetBand` and `PaintPages`, whose setup panics are written with `fmt.Sprintf` (`fb/mono.go:59, 62, 90, 93, 105, 110, 127`). On a copy of the tree with those panics as constant strings, the same `banded_via` program links to 12,444 B flash in total instead of 61,384 B (measured once on a scratch copy; nothing in the repo changed). This is the cost TG-S07 found and removed in `container`, where string concatenation with `strconv.Itoa` took a Pages program from 62,568 B to 14,332 B. Cheaper design to consider: the same for `fb`, which every OLED program without a frame buffer links.
2. **`PaintPages` runs the screen 8 times: about +50 % time for 896 B less frame RAM.** Each page clears, draws the whole scene clipped to 8 rows, and writes. The trade is deliberate for a panel with no buffer. Cheaper design to consider: let a drawer say which rows it touches, so a page skips what lies outside it; `ui.Clipper` already tells `draw` helpers the band, but the scene's own loops still run 8 times (a list of 24 rectangles does 24 `Fill` calls per page).
3. **`valuepage` and its `Context`: +2,400 B flash** over the same calls written out (page 18,192 B, direct 15,792 B). It carries the `Spec` with its closures, the `Layout`, the Marks and the draw switch for all three dial kinds, which the direct version does not link. Time is within noise. Cheaper design to consider: split the dial kinds and the optional parts (Header, ScaleLo/Hi, Marks) so a page that uses none of them links none, for instance by taking the dial as a field of function type that the caller names (`draw.Knob`) rather than an enum switch.

Smaller: the interface call through `fb.Canvas` costs +64 B flash on `fill` and nothing visible in time at 24 calls on the host (a difference of about 5 % either way is noise); `draw.Knob` on a `Canvas` costs +336 B over a copy on `*Mono`. They are the price of one drawing interface for two frame types; a generic `func Knob[C Canvas](m C, ...)` would let TinyGo stencil a concrete call per frame type, at the cost of one copy of the code per type. That has not been measured here. The theme: `Theme.Colors(state)` costs +976 B flash in the `theme` pair (2,000 B via, 1,024 B direct, which also includes the `ui` package the program links) and no time that a repeat run can tell from noise (-20.8 % in the table, via 1,854 to 2,608 ns and direct 2,021 to 2,546 ns across six runs); it allocates nothing. Where the 976 B come from (the lookup, or `DefaultTheme` and the font it names being linked) was not separated. The new widgets: `Button` is +864 B flash over the same three buttons written out (7,104 B against 6,240 B) and `RadioGroup` +1,440 B (7,504 B against 6,064 B; it carries `InteractiveSelector[string]` and its options), no RAM, no allocation, and no time difference a repeat run can tell from noise (-9.4 % and -6.8 % in the table).

## Not measured

- Cycles on the RP2040 (the runner is built, not run).
- RAM of a frame made with `make`: the static RAM column counts data and bss only. Use `fb.BytesLen`.
- A stack-depth comparison.
- Widgets other than the pairs above (Dialog and Dropdown have no pair yet).
