package container_test

import (
	"image/color"
	"testing"

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/container"
	"github.com/itohio/tinygui/fb"
	"github.com/itohio/tinygui/internal/check"
	"github.com/itohio/tinygui/uitest"
)

var (
	tabFG     = color.RGBA{230, 230, 230, 255}
	tabBG     = color.RGBA{10, 12, 16, 255}
	tabBorder = color.RGBA{40, 44, 60, 255}
	tabAccent = color.RGBA{0, 190, 210, 255}
	tabMark   = color.RGBA{255, 0, 0, 255}
)

func tabTheme() *ui.Theme {
	return &ui.Theme{Font: ui.DefaultFont, LineH: 12, FG: tabFG, BG: tabBG, Border: tabBorder, Accent: tabAccent, Dim: tabBorder}
}

// markPage fills the pixel at its own origin, so a test sees where Pages put it.
type markPage struct {
	ui.WidgetBase
	takes bool
}

func (m *markPage) Draw(ctx ui.Context) {
	x, y := ctx.DisplayPos()
	ctx.D().SetPixel(x, y, tabMark)
}
func (m *markPage) Interact(ui.UserCommand) bool { return m.takes }

func tabPages(takes bool, opts ...container.PagesOption) *container.Pages {
	specs := make([]container.PageSpec, 3)
	for i := range specs {
		specs[i] = container.PageSpec{Name: string(rune('A' + i)), Build: func() ui.Widget {
			return &markPage{WidgetBase: ui.NewWidgetBase(60, 30), takes: takes}
		}}
	}
	return container.NewPages(60, 40, specs, opts...)
}

func drawPages(p *container.Pages) *fb.RGB565 {
	f := fb.NewRGB565(60, 40, make([]uint16, 60*40), nil)
	ctx := ui.NewContext(f, 60, 40, 0, 0)
	p.Draw(&ctx)
	return f
}

// With a strip, each page gets a tab of its own across the top, the shown page's
// tab in the theme's selected colours; the page is drawn below the strip.
func TestPagesTabStripShowsTheShownPageAndMovesThePageDown(t *testing.T) {
	th := tabTheme()
	p := tabPages(false, container.WithTabs(container.Tabs{Theme: th, Height: 10}))
	p.Show(1)
	f := drawPages(p)

	sel := th.Colors(ui.StateSelected)
	check.Equal(t, fb.From565(fb.To565(sel.BG)), f.Pixel(21, 1), "the shown tab is filled with the selected colour")
	check.Equal(t, fb.From565(fb.To565(tabBG)), f.Pixel(1, 1), "another tab is on the background")
	check.Equal(t, fb.From565(fb.To565(tabBG)), f.Pixel(41, 1), "another tab is on the background")
	check.Equal(t, fb.From565(fb.To565(tabMark)), f.Pixel(0, 10), "the page starts under the strip")
	check.Equal(t, fb.From565(fb.To565(tabBorder)), f.Pixel(1, 9), "a rule under the strip")
}

func TestPagesWithoutTabsDrawThePageAtTheTop(t *testing.T) {
	p := tabPages(false)
	p.Show(0)
	check.Equal(t, fb.From565(fb.To565(tabMark)), drawPages(p).Pixel(0, 0))
}

func TestPagesTabKeysMoveBetweenTabsWhenThePageLeavesThem(t *testing.T) {
	p := tabPages(false, container.WithTabs(container.Tabs{Theme: tabTheme(), Prev: ui.PREV, Next: ui.NEXT}))
	p.Show(0)
	check.True(t, p.Interact(ui.NEXT))
	check.Equal(t, container.PageID(1), p.Index())
	p.Interact(ui.NEXT)
	p.Interact(ui.NEXT)
	check.Equal(t, container.PageID(0), p.Index(), "wraps past the last tab")
	p.Interact(ui.PREV)
	check.Equal(t, container.PageID(2), p.Index(), "wraps before the first tab")
	check.False(t, p.Interact(ui.ENTER), "a command that is not a tab key stays unhandled")
}

func TestPagesTabKeysYieldToThePage(t *testing.T) {
	p := tabPages(true, container.WithTabs(container.Tabs{Theme: tabTheme(), Next: ui.NEXT}))
	p.Show(0)
	p.Interact(ui.NEXT)
	check.Equal(t, container.PageID(0), p.Index(), "a page that takes NEXT keeps it")
}

func TestPagesTabStripDrawAllocatesNothing(t *testing.T) {
	p := tabPages(false, container.WithTabs(container.Tabs{Theme: tabTheme()}))
	p.Show(2)
	f := fb.NewRGB565(60, 40, make([]uint16, 60*40), nil)
	ctx := ui.NewContext(f, 60, 40, 0, 0)
	uitest.ZeroAllocDraw(t, p, &ctx)
}
