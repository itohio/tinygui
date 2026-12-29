package pairs

import (
	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/container"
	"github.com/itohio/tinygui/fb"
	"github.com/itohio/tinygui/layout"
	"github.com/itohio/tinygui/widget"
)

// ---------------------------------------------------------------- interact

// interactStep is the bars' edit step; the marks run over 0..100.
const interactStep = 5

// interactMarks are the four bars' low and high marks at the start of a run.
var interactMarks = [4][2]int16{{20, 70}, {30, 60}, {10, 90}, {40, 80}}

// interactTabs are the two pages' names in the tab strip.
var interactTabs = [2]string{"Edit", "Marks"}

// interactKeys is the script of one run, sent to the pages one key at a time:
//
//	NEXT NEXT PREV      page 0 (two bars): focus the first bar, the second, the first
//	ENTER               the page takes the focus (active)
//	NEXT NEXT           the first bar's low mark up twice
//	ENTER PREV          its high mark down once
//	ENTER               leave the bar
//	RIGHT               the bar does not take it: the tab strip shows page 1
//	NEXT ENTER          page 1: focus its first bar and take the focus
//	DOWN NEXT NEXT      that bar's low mark down once and up twice
//
// It ends on page 1 with its first bar selected on its low mark.
var interactKeys = [...]ui.UserCommand{
	ui.NEXT, ui.NEXT, ui.PREV, ui.ENTER,
	ui.NEXT, ui.NEXT, ui.ENTER, ui.PREV, ui.ENTER,
	ui.RIGHT,
	ui.NEXT, ui.ENTER, ui.DOWN, ui.NEXT, ui.NEXT,
}

// Interact is the key handling of container.Pages (with its tab keys),
// container.Base and widget.ThresholdBar, driven through Pages.Interact, against
// the same handling written out as one switch per level. Both read the same
// script of keys, end in the same state (the page shown, each page's focused bar,
// the marks and which bars are selected) and draw the same frame: the tab strip
// and the shown page's two bars. Pages.Interact, Base.Interact and
// ThresholdBar.Interact are the only difference in what the two versions run, and
// the direct version links none of them: it draws the bars with their Draw only.
type Interact struct {
	m     *fb.Mono
	marks [4][2]int16
	bars  [4]*widget.ThresholdBar[int16]
	page  [2]*container.Base[ui.Widget]
	pages *container.Pages
	ctx   ui.ContextImpl    // the whole panel, for Pages.Draw
	row   [2]ui.ContextImpl // the shown page's two bars, for the direct draw

	// the direct version's state
	cur  int     // the page shown
	idx  [2]int  // each page's focused bar, -1 for none
	act  [2]bool // each page has taken the focus
	high [4]bool // the bar is on its high mark
}

// NewInteract builds the Interact pair. Everything the two versions draw with is
// allocated here (the pages are built at setup); Via and Direct then allocate
// nothing.
func NewInteract() *Interact {
	m := fb.NewMono(W, H, fb.Pages)
	th := buttonTheme()
	n := &Interact{m: m, marks: interactMarks}
	for i := range n.bars {
		n.bars[i] = widget.NewThresholdBar(th, 120, 8, 0, 100, interactStep, &n.marks[i][0], &n.marks[i][1], func() int16 { return 50 })
	}
	for p := range n.page {
		n.page[p] = container.New[ui.Widget](W, H-12, container.WithLayout[ui.Widget](layout.VList(2)),
			container.WithChildren[ui.Widget](n.bars[2*p], n.bars[2*p+1]))
	}
	specs := []container.PageSpec{
		{Name: interactTabs[0], Build: func() ui.Widget { return n.page[0] }},
		{Name: interactTabs[1], Build: func() ui.Widget { return n.page[1] }},
	}
	n.pages = container.NewPages(W, H, specs, container.WithTabs(container.Tabs{Theme: th, Height: 12, Prev: ui.LEFT, Next: ui.RIGHT}))
	n.pages.BuildAll()
	n.ctx = ui.NewContext(m, W, H, 0, 0)
	for k := range n.row {
		n.row[k] = ui.NewContext(m, 120, 8, 0, 12+int16(k)*10)
	}
	n.reset()
	return n
}

// reset puts a run's starting state back, in both versions' state: the marks, no
// bar selected, no page focused, page 0 shown.
func (n *Interact) reset() {
	n.marks = interactMarks
	n.cur, n.idx, n.act, n.high = 0, [2]int{-1, -1}, [2]bool{}, [4]bool{}
	for _, b := range n.bars {
		b.SetSelected(false)
	}
	for _, p := range n.page {
		p.SetIndex(-1)
	}
	n.pages.Show(0)
}

// pressVia sends one key to the pages.
func (n *Interact) pressVia(k ui.UserCommand) { n.pages.Interact(k) }

// pressDirect does what Pages.Interact does for one key on this tree: the shown
// page's container, which hands the key to its focused bar once it has the focus;
// a key the page leaves unhandled that is a tab key switches the page.
func (n *Interact) pressDirect(k ui.UserCommand) {
	if n.pageKey(k) {
		return
	}
	if k == ui.RIGHT || k == ui.LEFT {
		n.cur ^= 1 // two pages: next and previous are the same page
	}
}

// pageKey is container.Base.Interact: a page that has not taken the focus moves
// it between its bars with PREV and NEXT and takes it with ENTER; one that has
// gives every key to its focused bar.
func (n *Interact) pageKey(k ui.UserCommand) bool {
	p, i := n.cur, n.idx[n.cur]
	if n.act[p] && i >= 0 {
		return n.barKey(2*p+i, k)
	}
	switch k {
	case ui.PREV:
		if i > 0 {
			n.focus(p, i-1)
		}
		return true
	case ui.NEXT:
		if i+1 < 2 {
			n.focus(p, i+1)
		}
		return true
	case ui.ENTER:
		n.act[p] = i >= 0
		return false
	}
	return k == ui.ESC // the only key the container's own base handles
}

// focus selects bar i of page p and no other (a bar is selected on its low mark).
func (n *Interact) focus(p, i int) {
	n.idx[p] = i
	for k := range 2 {
		n.bars[2*p+k].SetSelected(k == i)
	}
	n.high[2*p+i] = false
}

// barKey is widget.ThresholdBar.Interact: NEXT and UP raise the edited mark by a
// step, PREV and DOWN lower it, ENTER moves from the low mark to the high one and,
// on the high one, leaves the bar; ESC leaves it. A bar that is not selected
// takes nothing.
func (n *Interact) barKey(b int, k ui.UserCommand) bool {
	if !n.bars[b].Selected() {
		return false
	}
	switch k {
	case ui.NEXT, ui.UP:
		n.step(b, interactStep)
	case ui.PREV, ui.DOWN:
		n.step(b, -interactStep)
	case ui.ENTER:
		if n.high[b] {
			n.bars[b].SetSelected(false)
		} else {
			n.high[b] = true
		}
	case ui.ESC:
		n.bars[b].SetSelected(false)
	default:
		return false
	}
	return true
}

// step moves the edited mark of bar b, the low one staying at or below the high
// one and both within 0..100.
func (n *Interact) step(b int, by int16) {
	m := &n.marks[b]
	if n.high[b] {
		m[1] = max(m[0], min(100, m[1]+by))
	} else {
		m[0] = max(0, min(m[1], m[0]+by))
	}
}

// Via runs the script on the pages, then draws them.
func (n *Interact) Via() {
	n.reset()
	for _, k := range interactKeys {
		n.pressVia(k)
	}
	n.m.Clear(fb.Dark)
	n.pages.Draw(&n.ctx)
}

// Direct runs the same script on the hand-written handling, then draws the strip
// and the shown page's two bars.
func (n *Interact) Direct() {
	n.reset()
	for _, k := range interactKeys {
		n.pressDirect(k)
	}
	n.m.Clear(fb.Dark)
	n.drawDirect()
}

// drawDirect draws the strip as container.Pages does and the shown page's two bars.
func (n *Interact) drawDirect() {
	for i, name := range interactTabs {
		tx := int16(W * i / 2)
		tw := int16(W*(i+1)/2) - tx
		fg := fb.Lit
		if i == n.cur {
			ui.FillRect(n.m, tx, 0, tw, 11, fb.Lit)
			fg = fb.Dark
		}
		ui.DrawText(n.m, ui.DefaultFont, tx+(tw-ui.TextWidth(ui.DefaultFont, name))/2, 8, name, fg)
	}
	ui.FillRect(n.m, 0, 11, W, 1, fb.Lit)
	for k := range n.row {
		n.bars[2*n.cur+k].Draw(&n.row[k])
	}
}

// Frame returns the bytes the last run left in the frame, which the pair's test
// compares between Via and Direct and Sum folds into one number.
func (n *Interact) Frame() []byte { return n.m.Bytes() }
