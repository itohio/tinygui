# Moving to a newer tinygui

This note lists every change between `eba49f0c8241` (the oldest version a user
still requires) and `ee243e73add5` that stops a program from compiling, with the
old call and the new one. A program needs only the changes that came in after the
version it builds with today.

Bump with `go get github.com/itohio/tinygui@<commit>` and `go mod tidy`, then fix
what the compiler names: it finds every change below.

The code of every example here is in `migrating_test.go`, and `go test` runs it.

The list comes from `apidiff` (`golang.org/x/exp/cmd/apidiff`, module mode,
`-incompatible`) run on both versions. Where a change came in, by the oldest
versions in use: `ffb6dbd` (themes) and `ba6e2c6` (PNG) are already in `39c7a43`,
`59fe38c` and `5363c08`, and not in `eba49f0`; `e57c239` and `f5607fb` (the root
package details) are already in `39c7a43`, and not in `59fe38c`, `5363c08` or
`eba49f0`; `7715a7f` (`gesture`) is in none of the four.

## Styles are now one `ui.Theme` (`ffb6dbd`)

Five style structs became one `*ui.Theme`, built once and shared: a palette
(`FG`, `BG`, `Border`, `Accent`, `Dim`, `Ok`, `Warn`, `Bad`), a `Font` and a
`LineH`. Widgets keep the pointer and read it each frame, so changing a field
restyles them on the next frame. **Set `FG` and `BG`**: a colour left at its
zero value has no alpha, so it is not lit. Pass `nil` for lit on
dark with the default font (`ui.DefaultTheme`).

### package `list`

| old | new |
|---|---|
| `list.Style` (colours, font and geometry) | `*ui.Theme` for the colours and font, `list.Metrics` for the geometry |
| `list.DefaultStyle(w, h)` | `list.DefaultMetrics(w, h)` |
| `list.New(style, title, rows...)` | `list.New(theme, metrics, title, rows...)` |

The geometry fields (`RowH`, `Gap`, `TitleH`, `Window`, `Lead`, `Wrap`, `Pad`,
`TextX`, `TextBase`, `ValueRight`, `Scrollbar`) keep their names in `Metrics`.
`Style.Font`, `Style.FG` and `Style.BG` are `Theme.Font`, `Theme.FG` and
`Theme.BG`. A list built with a nil theme draws lit on dark, which is what an
unset `Style` colour did.

```go
m := list.DefaultMetrics(128, 64) // was list.DefaultStyle(128, 64)
m.RowH, m.Window = 13, 4          // the geometry fields keep their names
l := list.New(theme(), m, list.Title{},
	&list.Row{Label: "Level", Static: true},
	&list.Row{Label: "Tone", Static: true})
// a nil theme draws lit on dark with the default font, like the old zero colours
same := list.New(nil, m, list.Title{}, &list.Row{Label: "Level", Static: true})
```

Here `theme()` is any `*ui.Theme`, for example:

```go
&ui.Theme{
	Font: ui.DefaultFont, LineH: 12,
	FG: fb.Lit, BG: fb.Dark, Border: fb.Lit, Accent: fb.Lit, Dim: fb.Lit,
	Ok: fb.Lit, Warn: fb.Lit, Bad: fb.Lit,
}
```

### package `widget`

| old | new |
|---|---|
| `widget.RingStyle{Track, Fill, BG, Font, Label}` | the Theme: `Dim`, `Accent`, `BG`, `Font`, `FG` |
| `widget.NewRing(w, h, &v, min, max, style, opts...)` | `widget.NewRing(w, h, &v, min, max, theme, opts...)` |
| `widget.ScopeStyle{BG, Grid, Axis, Trace, Marker}` | the Theme: `BG`, `Dim`, `Border`, `Ok`, `Accent` |
| `widget.NewScope(w, h, style)` | `widget.NewScope(w, h, theme)` |
| the fields `Scope.BG`, `Grid`, `Axis`, `Trace`, `Marker`, `ScopeStyle` | removed: they were the style, promoted into the scope; set the theme |
| `widget.StatBandStyle{BG, Zone, Threshold, Drift, States, BandAlpha}` | the Theme: `BG`, `Dim`, `Accent`, `FG`, `Ok`/`Warn`/`Bad`; `BandAlpha` is the option `widget.WithBandAlpha(a)` |
| `widget.NewStatBand(w, h, scale, style, opts...)` | `widget.NewStatBand(w, h, scale, theme, opts...)` |
| `widget.OverlayStyle{Font, LineH, FG, BG, Border, Accent}` | the Theme, under the same field names |
| `widget.NewDialog(style, ...)`, `widget.NewDropdown(w, style, ...)` | the same calls with a `*ui.Theme` where the style was |

The ring's centre label is not drawn when the theme's `Font` is nil, as before
with a nil `RingStyle.Font`; a zero `BG` still means no background is painted.
A stat band blends its band colours once, so call `band.Restyle()` after
changing the theme's `Ok`, `Warn`, `Bad`, `Dim` or `BG`.

```go
th := theme()
v := 40
ring := widget.NewRing(24, 24, &v, 0, 100, th) // was a RingStyle
scope := widget.NewScope(64, 32, th)           // was a ScopeStyle
band := widget.NewStatBand(32, 16, 2, th, widget.WithBandAlpha(102))
band.Restyle() // after changing the theme's Ok, Warn, Bad, Dim or BG
dialog := widget.NewDialog(th, "Reset?", nil, []string{"No", "Yes"}, nil, nil)
i := 0
drop := widget.NewDropdown(76, th, []string{"Slow", "Fast"}, &i, nil)
```

## `gesture`: a field added, and a variadic option (`7715a7f`)

`gesture.Edge` and `gesture.Gesture` gained the field `AtUs` (the microsecond
clock, zero unless the detector was built with `WithMicros`). Write their
literals with field names; an unkeyed literal does not compile.

```go
e := gesture.Edge{Button: 1, Pressed: true, AtMs: 12} // not Edge{1, true, 12}
g := gesture.Gesture{Button: 1, Kind: gesture.Short, AtMs: 12}
```

`gesture.NewDebouncer(int, uint32)` is now `gesture.NewDebouncer(int, uint32, opts...)`. A
call compiles unchanged; only a variable that holds the function as a
`func(int, uint32) *Debouncer` does not.

## PNG: package `png` (`ba6e2c6`)

`ui.DrawPng` and `ui.DecodePng` are `png.Draw` and `png.Decode` in
`github.com/itohio/tinygui/png`, with the same arguments. A program that draws
no pictures now links no PNG decoder.

```go
var draw func(ui.BitmapDisplayer, int16, int16, string) error = png.Draw // was ui.DrawPng
var decode func([]uint16, int16, int16, string) error = png.Decode       // was ui.DecodePng
```

## Root package, `uitest` and `widget` details (`e57c239`, `f5607fb`)

| old | new | what to do |
|---|---|---|
| `ui.Render(c, bg, *RandomContext, root)` | `ui.Render(c, bg, Context, root)` | nothing for a call that passes a `*RandomContext` (it is a `Context`); a function variable of the old type needs the new one |
| `uitest.ZeroAllocDraw(t, ui.Widget, ctx)` | the widget argument is anything with `Draw(ui.Context)` | nothing for a call; a function variable needs the new type |
| `widget.VolumeGauge` was comparable | it holds a function now (`BarColor`) and is not | compare pointers, or the fields |

```go
m := fb.NewMono(128, 64, fb.Pages)
ctx := ui.NewContext(m, 128, 64, 0, 0)
label := widget.NewLabel(128, 12, ui.DefaultFont, func() string { return "hi" }, fb.Lit)
err := ui.Render(m, fb.Dark, &ctx, label) // &ctx is a Context
```

## Three unused interfaces are removed (after `dced226f`)

`ui.Container`, `ui.Padder` and `ui.Marginer` are removed. Nothing in the library
declared, asserted or called them: `Container` was a subset of `ui.Navigable`, and
no layout read `Padder` or `Marginer`. No replacement is needed. A program that
named one of them (as a type, an assertion or an embed) does not compile until the
name is dropped; for `Container`, `ui.Navigable` is the interface with the same
methods and more.

## `container.Pages.Tick` is gone

Time now comes only from `Home.Clock`. `Pages.Tick(dt)` advanced the idle-home
timer by hand for tests, and went home when the idle time was up; the same test
moves the clock it passed in `Home.Clock` and draws.

| old | new |
|---|---|
| `pages.Tick(dt)` to advance the idle-home timer | advance the clock you passed in `Home.Clock` by `dt`, then `Draw` (it goes home when `Idle` has passed) |

```go
now := time.Duration(0)
pages := container.NewPages(10, 10, specs, container.WithHome(container.Home{
	Page: 0, Idle: 10 * time.Second,
	Clock: func() time.Duration { return now },
}))
pages.Show(1)
now += 10 * time.Second // was pages.Tick(10 * time.Second)
pages.Draw(&ctx)        // goes home: pages.Index() is 0
```

## `ui.Displayer` is gone

It bundled `ui.BitmapDisplayer`, `ui.LineDisplayer`, `ui.RectangleDisplayer` and
`drivers.Displayer`, and nothing in the library used it. Name the narrowest
interface the code needs.

| old | new |
|---|---|
| `var d ui.Displayer` | `drivers.Displayer`, or `fb.Canvas`; a display that also fills the screen: `interface{ drivers.Displayer; FillScreen(color.RGBA) }` |

```go
// was: var d ui.Displayer = display
var d interface {
	drivers.Displayer
	FillScreen(color.RGBA)
} = fb.NewRGB565(8, 8, make([]uint16, 64), nil)
```

## `SetActive` and `Active` left `ui.Navigable`

They are now `ui.Activatable`. A container whose items can be active, that is
edited in place (a `container.Base`), has both and the Navigator uses them; one
that acts at once does not need them. `list.List` no longer has the two empty
stubs. A type that still has both methods satisfies `ui.Navigable` and also
`ui.Activatable`, so a type that implemented the old `Navigable` compiles
unchanged. What stops compiling is a call such as `SetActive` on a `ui.Navigable`
value, or on a `list.List`.

| old | new |
|---|---|
| `ui.Navigable` required `SetActive(int)` and `Active() bool` | they are `ui.Activatable`; a `Navigable` needs neither |
| `nav.SetActive(i)` on a `ui.Navigable` | `if a, ok := nav.(ui.Activatable); ok { a.SetActive(i) }` |
| `list.List.SetActive` (a no-op) and `Active` (always false) | removed |

```go
var nav ui.Navigable = menu
if a, ok := nav.(ui.Activatable); ok { // was nav.SetActive(i)
	a.SetActive(0)
}
```

## `ScrollChoice` moved from `container` to `widget`

`container` no longer imports `widget`: `ScrollChoice` composes a
`container.Scroll` and a `widget.InteractiveSelector`, so it lives with the
widgets. The move is the whole change: the signatures and the behaviour are the
same. `container.Scroll` gained `ChildPos(i)`, the position of a child in its
content, which `ScrollChoice` uses to keep the focused child in view.

| old | new |
|---|---|
| `container.ScrollChoice` | `widget.ScrollChoice` |
| `container.NewScrollChoice(w, h, strategy, items, opts...)` | `widget.NewScrollChoice(w, h, strategy, items, opts...)` |
| `container.ScrollChoiceOption` | `widget.ScrollChoiceOption` |
| `container.WithScrollChoiceIndex(ptr)` | `widget.WithScrollChoiceIndex(ptr)` |
| `container.WithScrollChoiceChange(f)` | `widget.WithScrollChoiceChange(f)` |
| `container.WithScrollChoiceDisabled()` | `widget.WithScrollChoiceDisabled()` |

```go
rows := []ui.Widget{row0, row1, row2}
list := widget.NewScrollChoice(90, 20, layout.VList(1), rows, // was container.NewScrollChoice
	widget.WithScrollChoiceChange(func(i int, _ ui.Widget) { _ = i }))
```

## `Dialog.Choice` is `Dialog.Highlighted`

The method returns the index of the highlighted option, the one ENTER would
choose, not a choice made: the chosen index goes to the `onChoose` callback. The
name says so now. There is no alias.

| old | new |
|---|---|
| `d.Choice()` | `d.Highlighted()` |

```go
d := widget.NewDialog(theme(), "Reset?", nil, []string{"No", "Yes"}, nil, nil)
fmt.Println(d.Highlighted()) // was d.Choice()
```

## Deprecated: orientation-named gauges and `NewLog`

Nothing is removed in this release; these now carry a `// Deprecated:` comment,
so `staticcheck` and `gopls` warn. The orientation of a gauge follows its size
(horizontal when the width is at least the height), not the name of the
constructor, so each pair builds the same widget as the one constructor.

| deprecated | use |
|---|---|
| `widget.NewHorizontalGauge`, `widget.NewVerticalGauge`; types `HorizontalGauge`, `VerticalGauge` | `widget.NewGauge`; type `Gauge` |
| `widget.NewHorizontalMultiGauge`, `widget.NewVerticalMultiGauge`; types `HorizontalMultiGauge`, `VerticalMultiGauge` | `widget.NewMultiGauge`; type `MultiGauge` |
| `widget.NewHorizontalInteractiveGauge`, `widget.NewVerticalInteractiveGauge`; types `HorizontalInteractiveGauge`, `VerticalInteractiveGauge` | `widget.NewInteractiveGauge`; type `InteractiveGauge` |
| `widget.NewHorizontalInteractiveMultiGauge`, `widget.NewVerticalInteractiveMultiGauge`; types `HorizontalInteractiveMultiGauge`, `VerticalInteractiveMultiGauge` | `widget.NewInteractiveMultiGauge`; type `InteractiveMultiGauge` |
| `widget.NewLog(w, lineH, maxLines, font, col)` | `widget.NewLogWithOptions(w, lineH, maxLines, widget.WithMultilineFont(font), widget.WithMultilineColor(col))` |

```go
v := 40
g := widget.NewGauge(10, 40, &v, 0, 100, fb.Lit, fb.Dark) // was NewVerticalGauge: taller than wide, so vertical
log := widget.NewLogWithOptions(150, 11, 8, // was NewLog(150, 11, 8, font, fb.Lit)
	widget.WithMultilineFont(ui.DefaultFont), widget.WithMultilineColor(fb.Lit))
```

## Gone from the module

The example package `examples/m5stick/mlx90614` is removed.

## Everything else added

New names (a theme and state colours, `ui.Shift`, tabs, the list and page
extension points, the hold tiers and microsecond timing in `gesture`, and others)
do not break a build. `apidiff` lists them under "Compatible changes".
