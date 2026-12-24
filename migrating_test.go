package ui_test

import (
	"fmt"
	"image/color"
	"time"

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/container"
	"github.com/itohio/tinygui/fb"
	"github.com/itohio/tinygui/gesture"
	"github.com/itohio/tinygui/layout"
	"github.com/itohio/tinygui/list"
	"github.com/itohio/tinygui/png"
	"github.com/itohio/tinygui/widget"
	"tinygo.org/x/drivers"
)

// These examples are the code of docs/MIGRATING.md. They run with go test, so
// the note keeps compiling as the library changes.

// theme is the one palette every widget below is built with: a mono display,
// lit on dark.
func theme() *ui.Theme {
	return &ui.Theme{
		Font: ui.DefaultFont, LineH: 12,
		FG: fb.Lit, BG: fb.Dark, Border: fb.Lit, Accent: fb.Lit, Dim: fb.Lit,
		Ok: fb.Lit, Warn: fb.Lit, Bad: fb.Lit,
	}
}

// A list was list.New(style, title, rows...) with a list.Style of colours, font
// and geometry together. It is list.New(theme, metrics, title, rows...): the
// colours and the font moved to the Theme, the geometry stayed in list.Metrics.
func Example_migrateList() {
	m := list.DefaultMetrics(128, 64) // was list.DefaultStyle(128, 64)
	m.RowH, m.Window = 13, 4          // the geometry fields keep their names
	l := list.New(theme(), m, list.Title{},
		&list.Row{Label: "Level", Static: true},
		&list.Row{Label: "Tone", Static: true})
	// a nil theme draws lit on dark with the default font, like the old zero colours
	same := list.New(nil, m, list.Title{}, &list.Row{Label: "Level", Static: true})
	fmt.Println(l.ChildCount(), same.ChildCount())
	// Output: 2 1
}

// A ring took a RingStyle{Track, Fill, BG, Font, Label}. It takes the Theme:
// Dim is the track, Accent the fill, BG the background, Font and FG the
// centre label. A zero BG still means the ring paints no background.
func Example_migrateRing() {
	th := theme()
	v := 40
	r := widget.NewRing(24, 24, &v, 0, 100, th)
	fmt.Println(r.Width, r.Height)
	// Output: 24 24
}

// A scope took a ScopeStyle{BG, Grid, Axis, Trace, Marker}: BG is BG, Grid is
// Dim, Axis is Border, Trace is Ok, Marker is Accent. The Scope's BG, Grid,
// Axis, Trace and Marker fields are gone with the style.
func Example_migrateScope() {
	s := widget.NewScope(64, 32, theme())
	fmt.Println(s.DivX, s.DivY)
	// Output: 10 8
}

// A stat band took a StatBandStyle; the Theme's BG, Dim (the zone), Accent
// (the threshold lines), FG (the mean's line) and Ok, Warn, Bad (the three
// column states) replace it, and BandAlpha is the option WithBandAlpha.
func Example_migrateStatBand() {
	b := widget.NewStatBand(32, 16, 2, theme(), widget.WithBandAlpha(102))
	b.Restyle() // after changing the theme's Ok, Warn, Bad, Dim or BG
	fmt.Println(b.Width, b.Height)
	// Output: 32 16
}

// A dialog and a dropdown took an OverlayStyle{Font, LineH, FG, BG, Border,
// Accent}: the Theme has every one of those fields under the same name.
func Example_migrateOverlays() {
	th := theme()
	d := widget.NewDialog(th, "Reset?", nil, []string{"No", "Yes"}, nil, nil)
	i := 0
	dd := widget.NewDropdown(76, th, []string{"Slow", "Fast"}, &i, nil)
	fmt.Println(d.Width > 0, dd.Width)
	// Output: true 76
}

// A gesture.Edge and a gesture.Gesture gained a field, AtUs. Write their
// literals with field names: an unkeyed literal no longer compiles.
func Example_migrateGestureLiterals() {
	e := gesture.Edge{Button: 1, Pressed: true, AtMs: 12} // not Edge{1, true, 12}
	g := gesture.Gesture{Button: 1, Kind: gesture.Short, AtMs: 12}
	fmt.Println(e.AtUs, g.AtUs)
	// Output: 0 0
}

// DrawPng and DecodePng left the root package for package png, so a program
// that draws no pictures links no PNG decoder; the signatures are the same.
func Example_migratePNG() {
	var draw func(ui.BitmapDisplayer, int16, int16, string) error = png.Draw // was ui.DrawPng
	var decode func([]uint16, int16, int16, string) error = png.Decode       // was ui.DecodePng
	fmt.Println(draw != nil, decode != nil)
	// Output: true true
}

// ui.Render takes any Context to shift through (it was a *RandomContext); a
// *RandomContext is still one, so a call that passed it compiles unchanged.
func Example_migrateRender() {
	m := fb.NewMono(128, 64, fb.Pages)
	ctx := ui.NewContext(m, 128, 64, 0, 0)
	label := widget.NewLabel(128, 12, ui.DefaultFont, func() string { return "hi" }, fb.Lit)
	fmt.Println(ui.Render(m, fb.Dark, &ctx, label))
	// Output: <nil>
}

// Pages.Tick(dt) is gone: the idle-home timer reads only Home.Clock, so a test
// moves its own clock and draws.
func Example_migratePagesTick() {
	page := func() ui.Widget { return widget.NewLabel(10, 10, ui.DefaultFont, func() string { return "" }, fb.Lit) }
	specs := []container.PageSpec{{Name: "home", Build: page}, {Name: "menu", Build: page}}
	now := time.Duration(0)
	pages := container.NewPages(10, 10, specs, container.WithHome(container.Home{
		Page: 0, Idle: 10 * time.Second,
		Clock: func() time.Duration { return now },
	}))
	m := fb.NewMono(16, 16, fb.Pages)
	ctx := ui.NewContext(m, 16, 16, 0, 0)
	pages.Show(1)
	now += 10 * time.Second // was pages.Tick(10 * time.Second)
	pages.Draw(&ctx)        // goes home
	fmt.Println(pages.Index())
	// Output: 0
}

// ui.Displayer is gone: name the narrowest interface the code needs.
func Example_migrateDisplayer() {
	// was: var d ui.Displayer = display
	var d interface {
		drivers.Displayer
		FillScreen(color.RGBA)
	} = fb.NewRGB565(8, 8, make([]uint16, 64), nil)
	w, h := d.Size()
	fmt.Println(w, h)
	// Output: 8 8
}

// SetActive and Active left ui.Navigable for ui.Activatable: ask for them where
// a container may have them. A list.List does not.
func Example_migrateActivatable() {
	menu := list.New(nil, list.DefaultMetrics(128, 64), list.Title{}, &list.Row{Label: "Level", Static: true})
	var nav ui.Navigable = menu
	_, listIsActivatable := nav.(ui.Activatable)
	var box ui.Navigable = container.New[ui.Widget](10, 10)
	if a, ok := box.(ui.Activatable); ok { // was box.SetActive(0)
		a.SetActive(-1)
	}
	_, boxIsActivatable := box.(ui.Activatable)
	fmt.Println(listIsActivatable, boxIsActivatable)
	// Output: false true
}

// ScrollChoice moved from container to widget; container.Scroll gained
// ChildPos, the position of a child in its content.
func Example_migrateScrollChoice() {
	row := func() ui.Widget {
		return widget.NewLabel(30, 10, ui.DefaultFont, func() string { return "row" }, fb.Lit)
	}
	rows := []ui.Widget{row(), row(), row()}
	last := 0
	list := widget.NewScrollChoice(30, 20, layout.VList(1), rows, // was container.NewScrollChoice
		widget.WithScrollChoiceChange(func(i int, _ ui.Widget) { last = i }))
	list.SetIndex(2)
	x, y, ok := list.ChildPos(2)
	fmt.Println(last, x, y, ok)
	// Output: 0 0 22 true
}

// Dialog.Choice is Dialog.Highlighted: the highlighted option, not a choice made.
func Example_migrateDialogHighlighted() {
	d := widget.NewDialog(theme(), "Reset?", nil, []string{"No", "Yes"}, nil, nil)
	fmt.Println(d.Highlighted()) // was d.Choice()
	// Output: 0
}

// The orientation-named gauge constructors and NewLog are deprecated; each
// replacement builds the same widget.
func Example_migrateDeprecated() {
	v := 40
	g := widget.NewGauge(10, 40, &v, 0, 100, fb.Lit, fb.Dark) // was NewVerticalGauge: taller than wide, so vertical
	log := widget.NewLogWithOptions(150, 11, 8,               // was NewLog(150, 11, 8, font, fb.Lit)
		widget.WithMultilineFont(ui.DefaultFont), widget.WithMultilineColor(fb.Lit))
	fmt.Println(g.Width, g.Height, log.Width)
	// Output: 10 40 150
}
