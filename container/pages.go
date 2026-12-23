package container

import (
	"strconv"
	"time"

	ui "github.com/itohio/tinygui"
)

// PageID is the index of a page in the []PageSpec given to NewPages. The app
// declares its screens as constants of this type and uses them as the index of
// its specs, so a home page and an excepted page cannot be swapped with other
// ints by accident.
type PageID int

// PageSpec is a page Pages builds the first time it is shown.
type PageSpec struct {
	Name  string
	Build func() ui.Widget
}

// PagesOption customises NewPages.
type PagesOption func(*pagesConfig)

type pagesConfig struct {
	keep, history int
	onRelease     func(PageID, ui.Widget)
	home          *Home
	tabs          *Tabs
}

// Tabs is the tab strip of a Pages: a row across the top with a tab for each
// page, the name of the page in it, the shown page's tab in the theme's
// selected colours and a rule under the strip. The page is drawn below the
// strip, so give NewPages the page area's height with the strip's added.
type Tabs struct {
	// Theme gives the font and the colours; nil is ui.DefaultTheme.
	Theme *ui.Theme
	// Height is the strip's height in pixels; 0 is Theme.LineH + 2.
	Height int16
	// Prev and Next, when set, switch to the previous or next tab (wrapping)
	// when the page shown leaves the command unhandled, so a page that
	// uses NEXT itself keeps it. ui.IDLE (0) is no key.
	Prev, Next ui.UserCommand
}

// WithTabs draws a strip of tabs above the page: the tabs share the width
// equally and show the pages' names (short ones: a name wider than its tab is
// cut at the tab's edge by the next tab's fill). Drawing it allocates nothing.
func WithTabs(t Tabs) PagesOption {
	return func(c *pagesConfig) {
		t.Theme = ui.ThemeOr(t.Theme)
		if t.Height <= 0 {
			t.Height = t.Theme.LineH + 2
		}
		c.tabs = &t
	}
}

// Home is the idle-to-home rule of a Pages: after Idle without an Interact (or
// a Show) it returns to Page, unless the page shown is Page or one of Except.
type Home struct {
	// Page is the page Pages returns to.
	Page PageID
	// Idle is how long without an Interact before it returns. Must be positive.
	Idle time.Duration
	// Except are pages it does not leave (a screen meant to stay up).
	Except []PageID
	// Clock returns a monotonic time (time.Since of a start instant is the usual
	// body). Draw reads it, so the return happens as the screen is drawn and no
	// tick can be forgotten. Required.
	Clock func() time.Duration
	// OnHome, when not nil, is called once each time Pages goes home on its own,
	// from Draw or Tick, after the home page is shown and the history cleared: the
	// place for an app to reset what it keeps for the screen it left (a menu's
	// cursor). It is not called by Show, Back or a tab key, only by the idle
	// return. It runs in the frame path: it must not allocate.
	OnHome func()
}

// WithHome makes Pages return to h.Page after h.Idle without an input: the
// idle-back-to-MAIN of the pedal and the menu timeout of the demo. Going home
// forgets the history, as the pages shown on the way are no longer "before". It
// panics in NewPages when h.Clock is nil, h.Idle <= 0, or h.Page or an Except
// entry is not a page of the specs.
//
// Setup only: it is an option of NewPages, and the closure it returns is allocated
// there. The marker below tells the allocation report (tools that read tinygo
// -print-allocs) that.
//
//tinygui:setup
func WithHome(h Home) PagesOption {
	return func(c *pagesConfig) { c.home = &h }
}

// WithKeep sets how many built pages stay in memory (at least 1: the one
// shown). The default keeps every page: once built a page is never built
// again, so with BuildAll in setup nothing is built (allocated) later — the
// choice for an app that runs without a GC, at the cost of every page
// resident. Lower it to save memory: showing a page beyond n releases the
// least recently shown one, and showing a released page builds it again
// (the app's Build allocates every time; refapp
// TestPagesWithoutGCNeedEveryPageKept), and BuildAll needs n ≥ the page
// count.
func WithKeep(n int) PagesOption {
	return func(c *pagesConfig) { c.keep = max(n, 1) }
}

// WithHistory sets how many pages Back can return through (oldest dropped;
// default 8, at least 1).
func WithHistory(n int) PagesOption {
	return func(c *pagesConfig) { c.history = max(n, 1) }
}

// WithOnRelease sets fn to be called with a page's index and widget when
// Pages drops it, before its reference is cleared: the place to drop the
// app's own references so the page can be collected.
func WithOnRelease(fn func(i PageID, w ui.Widget)) PagesOption {
	return func(c *pagesConfig) { c.onRelease = fn }
}

// Pages shows one page out of many and manages their memory: each page is
// built on demand from its PageSpec, at most Keep stay built, and a bounded
// history lets Back return to the pages shown before. Pages itself never
// allocates after NewPages (showing, going back, drawing); building a page
// is the page's own work.
type Pages struct {
	ui.WidgetBase
	specs     []PageSpec
	built     []ui.Widget // by index, nil when not built
	recent    []int       // built pages, most recently shown first
	hist      []int       // ring of pages shown before the current one
	histHead  int
	histN     int
	cur       int
	ctx       ui.ContextImpl
	onRelease func(PageID, ui.Widget)
	home      *Home
	tabs      *Tabs
	lastInput time.Duration // Home.Clock at the last Interact or Show
	skew      time.Duration // Tick time added on top of the clock
}

// NewPages makes a w×h page area over specs; nothing is built until Show.
// By default every page is kept once built (WithKeep) and Back returns
// through 8 pages (WithHistory). It panics at setup on a nil Build, and on an
// invalid WithHome (see there); a Build that returns nil panics when the page
// is first built, naming the page.
func NewPages(w, h uint16, specs []PageSpec, opts ...PagesOption) *Pages {
	cfg := pagesConfig{keep: max(len(specs), 1), history: 8}
	for _, o := range opts {
		o(&cfg)
	}
	for i, sp := range specs {
		if sp.Build == nil {
			panic("container.NewPages: page " + strconv.Itoa(i) + " \"" + sp.Name + "\" has a nil Build")
		}
	}
	if h := cfg.home; h != nil {
		if h.Clock == nil {
			panic("container.WithHome: Clock is nil")
		}
		if h.Idle <= 0 {
			panic("container.WithHome: Idle must be positive")
		}
		if int(h.Page) < 0 || int(h.Page) >= len(specs) {
			panic("container.WithHome: Page " + strconv.Itoa(int(h.Page)) + " is not a page of " + strconv.Itoa(len(specs)) + " specs")
		}
		for _, e := range h.Except {
			if int(e) < 0 || int(e) >= len(specs) {
				panic("container.WithHome: Except page " + strconv.Itoa(int(e)) + " is not a page of " + strconv.Itoa(len(specs)) + " specs")
			}
		}
	}
	return &Pages{
		WidgetBase: ui.NewWidgetBase(w, h),
		specs:      specs,
		built:      make([]ui.Widget, len(specs)),
		recent:     make([]int, 0, cfg.keep),
		hist:       make([]int, cfg.history),
		cur:        -1,
		onRelease:  cfg.onRelease,
		home:       cfg.home,
		tabs:       cfg.tabs,
	}
}

// Count is the number of pages.
func (p *Pages) Count() int { return len(p.specs) }

// Name is page i's name.
func (p *Pages) Name(i PageID) string { return p.specs[i].Name }

// Index is the page shown, -1 before the first Show.
func (p *Pages) Index() PageID { return PageID(p.cur) }

// Current is the page shown (nil before the first Show).
func (p *Pages) Current() ui.Widget {
	if p.cur < 0 {
		return nil
	}
	return p.built[p.cur]
}

// Page is page i if it is built, else nil.
func (p *Pages) Page(i PageID) ui.Widget { return p.built[i] }

// Built is how many pages are built now (at most Keep).
func (p *Pages) Built() int { return len(p.recent) }

// BuildAll builds every page now (call it in setup; it needs the default
// Keep or WithKeep at least the page count): showing pages later builds and
// allocates nothing. Pages that are already built stay as they are; nothing
// is shown.
func (p *Pages) BuildAll() {
	if cap(p.recent) < len(p.specs) {
		panic("container.Pages.BuildAll: Keep is smaller than the page count")
	}
	for i := range p.specs {
		if p.built[i] == nil {
			p.built[i] = p.build(i)
			p.recent = append(p.recent, i) // within cap: no allocation
		}
	}
}

// build runs page i's Build and adopts the widget; a nil widget panics.
func (p *Pages) build(i int) ui.Widget {
	w := p.specs[i].Build()
	if w == nil {
		panic("container.Pages: Build of page " + strconv.Itoa(i) + " \"" + p.specs[i].Name + "\" returned nil")
	}
	w.SetParent(p)
	return w
}

// Show shows page i, building it if needed, and records the page shown
// before in the history. It returns the page.
func (p *Pages) Show(id PageID) ui.Widget {
	i := int(id)
	if i == p.cur {
		p.touchInput()
		return p.built[i]
	}
	if p.cur >= 0 {
		p.hist[p.histHead] = p.cur
		p.histHead = (p.histHead + 1) % len(p.hist)
		p.histN = min(p.histN+1, len(p.hist))
	}
	return p.show(i)
}

// Back shows the page shown before the current one; false when the
// history is empty.
func (p *Pages) Back() bool {
	if p.histN == 0 {
		return false
	}
	p.histHead = (p.histHead - 1 + len(p.hist)) % len(p.hist)
	p.histN--
	p.show(p.hist[p.histHead])
	return true
}

// HistoryLen is how many pages Back can return through.
func (p *Pages) HistoryLen() int { return p.histN }

func (p *Pages) show(i int) ui.Widget {
	p.cur = i
	p.touchInput()
	if p.built[i] == nil {
		if len(p.recent) == cap(p.recent) {
			p.release(p.recent[len(p.recent)-1])
		}
		p.built[i] = p.build(i)
		p.recent = append(p.recent, i) // within cap: no allocation
	}
	p.touch(i)
	return p.built[i]
}

// touch moves page i to the front of recent.
func (p *Pages) touch(i int) {
	k := 0
	for k < len(p.recent) && p.recent[k] != i {
		k++
	}
	copy(p.recent[1:k+1], p.recent[:k])
	p.recent[0] = i
}

func (p *Pages) release(i int) {
	if p.onRelease != nil {
		p.onRelease(PageID(i), p.built[i])
	}
	p.built[i] = nil
	for k, j := range p.recent {
		if j == i {
			p.recent = append(p.recent[:k], p.recent[k+1:]...)
			break
		}
	}
	// the history may name released pages: they are rebuilt when Back reaches them
}

// Touch restarts the idle timer, as an Interact or a Show of the current page does,
// without drawing or changing the page or its history: for an app that handles an
// input itself and must still keep Pages from going home. It does nothing without
// WithHome.
func (p *Pages) Touch() { p.touchInput() }

// touchInput restarts the idle timer.
func (p *Pages) touchInput() {
	if p.home != nil {
		p.lastInput, p.skew = p.home.Clock(), 0
	}
}

// Tick advances the idle timer by dt without the clock, for tests that drive
// time by hand, and goes home if the idle time is up. It reports whether it did.
// It does nothing without WithHome.
func (p *Pages) Tick(dt time.Duration) bool {
	if p.home == nil {
		return false
	}
	p.skew += dt
	return p.checkHome()
}

// checkHome returns to the home page when Idle has passed since the last input.
func (p *Pages) checkHome() bool {
	if !homeDue(p.home, p.cur, p.lastInput, p.skew) {
		return false
	}
	p.histN, p.histHead = 0, 0
	p.show(int(p.home.Page))
	if p.home.OnHome != nil {
		p.home.OnHome()
	}
	return true
}

// Draw draws the tab strip (with WithTabs) and the page shown, after going
// home if the idle time is up.
func (p *Pages) Draw(ctx ui.Context) {
	if p.home != nil {
		p.checkHome()
	}
	w := p.Current()
	if w == nil {
		return
	}
	pw, ph := w.Size()
	child := ui.ChildContext(ctx, &p.ctx, w, pw, ph)
	if p.tabs != nil {
		p.drawTabs(ctx)
		p.ctx.AddPos(0, p.tabs.Height)
	}
	w.Draw(child)
}

// Interact passes cmd to the page shown; with tab keys (WithTabs), a command
// the page leaves unhandled that is one of them switches the tab.
func (p *Pages) Interact(cmd ui.UserCommand) bool {
	p.touchInput()
	if w := p.Current(); w != nil && w.Interact(cmd) {
		return true
	}
	if t := p.tabs; t != nil && p.cur >= 0 {
		n := len(p.specs)
		switch {
		case t.Next != ui.IDLE && cmd == t.Next:
			p.Show(PageID((p.cur + 1) % n))
			return true
		case t.Prev != ui.IDLE && cmd == t.Prev:
			p.Show(PageID((p.cur + n - 1) % n))
			return true
		}
	}
	return false
}
