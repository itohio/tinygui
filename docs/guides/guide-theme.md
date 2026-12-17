---
aliases:
  - "Guide: one theme"
tags:
  - tinygui
  - guides
type: guide
created: 2026-12-17
updated: 2026-12-17
---

# One theme for every widget

A `ui.Theme` is the look of a screen: the font, the row height, a palette and the colours of each state. Every widget that draws takes it as a parameter, so a product restyles by changing one value instead of five style structs. Home: [[guides]]. The code below is `ExampleTheme` in `theme_example_test.go`, and runs in `go test`.

```go
theme := &ui.Theme{
	Font: ui.DefaultFont, LineH: 12,
	FG: fg, BG: bg, Border: border, // text, background, outlines
	Accent: accent,                 // titles, the selection, the filled part of a gauge
	Dim: dim,                       // what recedes: tracks, grid, disabled text
	Ok: ok, Warn: warn, Bad: bad,   // a measured value's three states
}
dlg := widget.NewDialog(theme, "Reset?", nil, []string{"Yes", "No"}, nil, nil)
dd := widget.NewDropdown(80, theme, []string{"x1", "x2"}, &pick, nil)
ring := widget.NewRing(40, 40, &level, 0, 100, theme, widget.WithPercentLabel())
l := list.New(theme, list.DefaultMetrics(128, 64), list.Title{}, rows...)
btn := widget.NewButton(48, 16, theme, "Reset", func() { reset() })       // outline; the cursor fills it
radio := widget.NewRadioGroup(72, theme, []string{"Low", "Mid", "High"}, widget.WithRadioIndex(&mode)) // a ring per option, a dot in the chosen one
```

- **Nil is the mono theme.** `ui.DefaultTheme` is lit on dark with the default font and the selection inverted; pass nil to use it (the pedal's lists do).
- **States come from the palette.** `theme.Colors(ui.StateSelected)` is the background as text on an `Accent` fill; `StateDisabled` is `Dim` text and outline; `StateActive` is `Selected`. To change one, set it: `theme.Active.Border = warn` keeps the derived text and fill. A field with no alpha keeps the derived colour. `Dialog` options, `Dropdown` and its open list, `Button` and `RadioGroup` draw from `Colors`; a `Dropdown` turned off with `SetEnabled(false)` is drawn disabled and skipped by the navigator.
- **One theme, mono and colour.** The same theme draws on an `fb.RGB565` colour frame and on a 1-bit `fb.Mono` frame: the mono frame lights a pixel when its colour has red at 128 or more (`fb/mono.go`), so pick colours that sit clearly on one side of that line (the default theme does: lit on dark). `TestOneThemeDrawsOnMonoAndColour` (`widget/onetheme_test.go`) draws buttons and a radio group on both and compares every pixel.
- **A theme is shared, not copied.** Widgets keep the pointer and read it when they draw, so `theme.Accent = other` restyles them on the next frame, and a day and a night theme are two themes and one pointer assigned in the app. Nothing is rebuilt and nothing allocates. The one exception is `StatBand`, which blends its band colours once: call `Restyle()` after changing `Ok`, `Warn`, `Bad`, `Dim` or `BG`.
- **Geometry is not the theme.** What stays with the widget is sizes and behaviour: `list.Metrics` (row height, window, wrap, scrollbar place), `draw.ScrollbarStyle` (where the bar sits) and the widgets' options.

Which colours each widget reads: [[widget-catalog]]. What a lookup costs: [[overhead]] (`theme` pair).
