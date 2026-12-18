package container

import ui "github.com/itohio/tinygui"

// drawTabs draws the strip of a Pages with WithTabs at the context's position: a tab
// for each page across the width, the tab of the page shown in the selected colours,
// and a rule under it. It is the strip's only code, in a file of its own. It is a
// method of Pages and not a type of its own: a new struct type adds its type
// descriptor to every binary that has a Pages (about 100 B for a named one).
func (p *Pages) drawTabs(ctx ui.Context) {
	t, d := p.tabs, ctx.D()
	x0, y0 := ctx.DisplayPos()
	n := len(p.specs)
	th := t.Theme
	for i := range p.specs {
		tx := x0 + int16(int(p.Width)*i/n)
		tw := x0 + int16(int(p.Width)*(i+1)/n) - tx
		k := th.Colors(ui.StateNormal)
		if i == p.cur {
			k = th.Colors(ui.StateSelected)
		}
		ui.FillRect(d, tx, y0, tw, t.Height-1, k.BG)
		name := p.specs[i].Name
		ui.DrawText(d, th.Font, tx+(tw-ui.TextWidth(th.Font, name))/2, y0+t.Height-1-(t.Height-th.LineH)/2-3, name, k.FG)
	}
	ui.FillRect(d, x0, y0+t.Height-1, int16(p.Width), 1, th.Border)
}
