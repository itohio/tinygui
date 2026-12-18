package container

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"image/color"
	"strings"
	"testing"
	"time"

	ui "github.com/itohio/tinygui"
	"tinygo.org/x/tinyfont"
)

// pgDisplay is a 90x50 display that keeps its pixels, to hash a frame.
type pgDisplay struct{ px [90 * 50]color.RGBA }

func (*pgDisplay) Size() (int16, int16) { return 90, 50 }
func (d *pgDisplay) SetPixel(x, y int16, c color.RGBA) {
	if x >= 0 && y >= 0 && x < 90 && y < 50 {
		d.px[int(y)*90+int(x)] = c
	}
}
func (*pgDisplay) Display() error { return nil }
func (d *pgDisplay) FillRectangle(x, y, w, h int16, c color.RGBA) error {
	for j := y; j < y+h; j++ {
		for i := x; i < x+w; i++ {
			d.SetPixel(i, j, c)
		}
	}
	return nil
}
func (*pgDisplay) FillRectangleWithBuffer(int16, int16, int16, int16, []color.RGBA) error {
	return nil
}
func (d *pgDisplay) FillScreen(c color.RGBA) { d.FillRectangle(0, 0, 90, 50, c) }

func (d *pgDisplay) hash() string {
	h := sha256.New()
	for _, p := range d.px {
		h.Write([]byte{p.R, p.G, p.B, p.A})
	}
	return hex.EncodeToString(h.Sum(nil))[:12]
}

// pgPage is a page that fills its box in a colour of its own, and takes ENTER.
type pgPage struct {
	ui.WidgetBase
	id int
}

func (p *pgPage) Draw(ctx ui.Context) {
	x, y := ctx.DisplayPos()
	w, h := p.Size()
	ui.FillRect(ctx.D(), x, y, int16(w), int16(h), color.RGBA{R: uint8(40 + p.id*25), G: uint8(200 - p.id*20), B: 90, A: 255})
}
func (p *pgPage) Interact(cmd ui.UserCommand) bool { return cmd == ui.ENTER }

var pgTheme = &ui.Theme{
	Font: &tinyfont.TomThumb, LineH: 8,
	FG: color.RGBA{230, 230, 230, 255}, BG: color.RGBA{10, 12, 16, 255}, Border: color.RGBA{90, 100, 120, 255}, Accent: color.RGBA{0, 190, 210, 255},
}

// pgRun is a Pages under test and what it was built with: a fake clock the home
// timer reads, the pages built and released, and a way to record its state.
type pgRun struct {
	p        *Pages
	now      time.Duration
	builds   []int
	released []int
	out      []string
}

func newPgRun(n int, h, w uint16, mk ...func(r *pgRun) PagesOption) *pgRun {
	r := &pgRun{}
	names := []string{"Ho", "Set", "Log", "About", "Five", "Six", "Seven", "Eight"}
	specs := make([]PageSpec, n)
	for i := range specs {
		i := i
		specs[i] = PageSpec{Name: names[i], Build: func() ui.Widget {
			r.builds = append(r.builds, i)
			return &pgPage{WidgetBase: ui.NewWidgetBase(w, h-10), id: i}
		}}
	}
	var opts []PagesOption
	for _, f := range mk {
		opts = append(opts, f(r))
	}
	opts = append(opts, WithOnRelease(func(i PageID, _ ui.Widget) { r.released = append(r.released, int(i)) }))
	r.p = NewPages(w, h, specs, opts...)
	return r
}

// record notes the state after a step: the page shown, which pages are built and in
// what recency, the history (newest first), what was built and released so far,
// the idle timer's input time, and a hash of the frame it draws (drawing is what runs the
// home check, so a step that moves the clock records after it).
func (r *pgRun) record(step, ret string) {
	d := &pgDisplay{}
	d.FillScreen(pgTheme.BG)
	ctx := ui.NewContext(d, 90, 50, 3, 2)
	r.p.Draw(&ctx)
	p := r.p
	var hist []string
	for k := 0; k < p.histN; k++ {
		hist = append(hist, fmt.Sprint(p.hist[(p.histHead-1-k+len(p.hist)*2)%len(p.hist)]))
	}
	mask := ""
	for i := range p.built {
		if p.built[i] != nil {
			mask += fmt.Sprint(i)
		}
	}
	r.out = append(r.out, fmt.Sprintf("%s %s cur%d built[%s] recent%v hist[%s] builds%v released%v last%v %s",
		step, ret, p.cur, mask, p.recent, strings.Join(hist, ","), r.builds, r.released, p.lastInput, d.hash()))
}

func pgTabs(*pgRun) PagesOption {
	return WithTabs(Tabs{Theme: pgTheme, Height: 10, Prev: ui.LEFT, Next: ui.RIGHT})
}

func pgKeep(keep, history int) func(*pgRun) PagesOption {
	return func(*pgRun) PagesOption {
		return func(c *pagesConfig) { c.keep, c.history = max(keep, 1), max(history, 1) }
	}
}

// pgScenarios drive Pages through tabs, the cache and history, and the home timer.
var pgScenarios = []struct {
	name string
	run  func() []string
}{
	{"tabs", func() []string {
		r := newPgRun(4, 40, 80, pgTabs)
		r.record("new", "-")
		for i := 0; i < 4; i++ {
			r.p.Show(PageID(i))
			r.record(fmt.Sprintf("show%d", i), "-")
		}
		for _, c := range []struct {
			n string
			c ui.UserCommand
		}{{"right", ui.RIGHT}, {"right", ui.RIGHT}, {"left", ui.LEFT}, {"left", ui.LEFT}, {"left", ui.LEFT}, {"enter", ui.ENTER}, {"up", ui.UP}} {
			r.record(c.n, fmt.Sprint(r.p.Interact(c.c)))
		}
		for i := 0; i < 5; i++ {
			r.record("back", fmt.Sprint(r.p.Back()))
		}
		return r.out
	}},
	{"tabs8", func() []string {
		r := newPgRun(8, 40, 80, pgTabs)
		for i := 0; i < 8; i++ {
			r.p.Show(PageID(i))
			r.record(fmt.Sprintf("show%d", i), "-")
		}
		return r.out
	}},
	{"notabs-cache", func() []string {
		r := newPgRun(5, 40, 80, pgKeep(2, 3))
		r.record("new", "-")
		for _, i := range []int{0, 1, 2, 0, 3, 3, 1, 4, 2} {
			r.p.Show(PageID(i))
			r.record(fmt.Sprintf("show%d", i), "-")
		}
		for i := 0; i < 5; i++ {
			r.record("back", fmt.Sprint(r.p.Back()))
		}
		return r.out
	}},
	{"home", func() []string {
		r := newPgRun(4, 40, 80, pgTabs, func(r *pgRun) PagesOption {
			return WithHome(Home{Page: 0, Idle: 10 * time.Second, Except: []PageID{3}, Clock: func() time.Duration { return r.now }})
		})
		show := func(i int) {
			r.p.Show(PageID(i))
			r.record(fmt.Sprintf("show%d", i), "-")
		}
		at := func(d time.Duration) {
			r.now = d
			r.record(fmt.Sprintf("at%v", d), "-")
		}
		show(1)
		at(9*time.Second + 999*time.Millisecond) // one millisecond short: stays
		at(10 * time.Second)                     // exactly Idle: home, history forgotten
		show(1)
		show(2)
		r.now = 15 * time.Second
		r.record("enter", fmt.Sprint(r.p.Interact(ui.ENTER))) // input at 15 s
		at(24*time.Second + 999*time.Millisecond)
		at(25 * time.Second)
		show(3) // an excepted page stays however long it idles
		at(100 * time.Second)
		show(0) // the home page itself
		at(200 * time.Second)
		show(2)
		for _, dt := range []time.Duration{9 * time.Second, 999 * time.Millisecond, time.Millisecond} {
			r.record("tick"+dt.String(), fmt.Sprint(r.p.Tick(dt)))
		}
		r.record("back-after-home", fmt.Sprint(r.p.Back()))
		show(1)
		at(209 * time.Second)
		r.p.Show(1) // showing the page already shown is an input too
		at(218 * time.Second)
		at(219 * time.Second)
		return r.out
	}},
}

// The behaviour and pixel lock for Pages: the tab strip (each tab selected, more tabs
// than the strip has room for names), the cache and its eviction order, the history
// ring, and the idle-home timer on an injected clock, one step at a time. The lines
// below were taken before the strip and the timer became parts of their own; the
// split must leave them as they are.
func TestPagesStepsAsLocked(t *testing.T) {
	for _, s := range pgScenarios {
		got, want := s.run(), pgLock[s.name]
		if len(got) != len(want) {
			t.Errorf("%s: %d steps locked, %d run", s.name, len(want), len(got))
		}
		for i := range got {
			w := ""
			if i < len(want) {
				w = want[i]
			}
			if got[i] != w {
				t.Errorf("%s step %d:\n   got  %q\n   lock %q", s.name, i, got[i], w)
			}
		}
	}
}

var pgLock = map[string][]string{
	"tabs": {
		"new - cur-1 built[] recent[] hist[] builds[] released[] last0s b0cd57c20feb",
		"show0 - cur0 built[0] recent[0] hist[] builds[0] released[] last0s 4f8b7d437cd7",
		"show1 - cur1 built[01] recent[1 0] hist[0] builds[0 1] released[] last0s b106b0b16aff",
		"show2 - cur2 built[012] recent[2 1 0] hist[1,0] builds[0 1 2] released[] last0s fdb499ac6342",
		"show3 - cur3 built[0123] recent[3 2 1 0] hist[2,1,0] builds[0 1 2 3] released[] last0s 97d72341f235",
		"right true cur0 built[0123] recent[0 3 2 1] hist[3,2,1,0] builds[0 1 2 3] released[] last0s 4f8b7d437cd7",
		"right true cur1 built[0123] recent[1 0 3 2] hist[0,3,2,1,0] builds[0 1 2 3] released[] last0s b106b0b16aff",
		"left true cur0 built[0123] recent[0 1 3 2] hist[1,0,3,2,1,0] builds[0 1 2 3] released[] last0s 4f8b7d437cd7",
		"left true cur3 built[0123] recent[3 0 1 2] hist[0,1,0,3,2,1,0] builds[0 1 2 3] released[] last0s 97d72341f235",
		"left true cur2 built[0123] recent[2 3 0 1] hist[3,0,1,0,3,2,1,0] builds[0 1 2 3] released[] last0s fdb499ac6342",
		"enter true cur2 built[0123] recent[2 3 0 1] hist[3,0,1,0,3,2,1,0] builds[0 1 2 3] released[] last0s fdb499ac6342",
		"up false cur2 built[0123] recent[2 3 0 1] hist[3,0,1,0,3,2,1,0] builds[0 1 2 3] released[] last0s fdb499ac6342",
		"back true cur3 built[0123] recent[3 2 0 1] hist[0,1,0,3,2,1,0] builds[0 1 2 3] released[] last0s 97d72341f235",
		"back true cur0 built[0123] recent[0 3 2 1] hist[1,0,3,2,1,0] builds[0 1 2 3] released[] last0s 4f8b7d437cd7",
		"back true cur1 built[0123] recent[1 0 3 2] hist[0,3,2,1,0] builds[0 1 2 3] released[] last0s b106b0b16aff",
		"back true cur0 built[0123] recent[0 1 3 2] hist[3,2,1,0] builds[0 1 2 3] released[] last0s 4f8b7d437cd7",
		"back true cur3 built[0123] recent[3 0 1 2] hist[2,1,0] builds[0 1 2 3] released[] last0s 97d72341f235",
	},
	"tabs8": {
		"show0 - cur0 built[0] recent[0] hist[] builds[0] released[] last0s cac6c5aa3f8e",
		"show1 - cur1 built[01] recent[1 0] hist[0] builds[0 1] released[] last0s 9455f0b12716",
		"show2 - cur2 built[012] recent[2 1 0] hist[1,0] builds[0 1 2] released[] last0s a2fe4ba28e57",
		"show3 - cur3 built[0123] recent[3 2 1 0] hist[2,1,0] builds[0 1 2 3] released[] last0s 05365a7b8feb",
		"show4 - cur4 built[01234] recent[4 3 2 1 0] hist[3,2,1,0] builds[0 1 2 3 4] released[] last0s 5f0c7aa4a962",
		"show5 - cur5 built[012345] recent[5 4 3 2 1 0] hist[4,3,2,1,0] builds[0 1 2 3 4 5] released[] last0s 8188901f17d5",
		"show6 - cur6 built[0123456] recent[6 5 4 3 2 1 0] hist[5,4,3,2,1,0] builds[0 1 2 3 4 5 6] released[] last0s a1a61fbe1c59",
		"show7 - cur7 built[01234567] recent[7 6 5 4 3 2 1 0] hist[6,5,4,3,2,1,0] builds[0 1 2 3 4 5 6 7] released[] last0s 166d38820258",
	},
	"notabs-cache": {
		"new - cur-1 built[] recent[] hist[] builds[] released[] last0s b0cd57c20feb",
		"show0 - cur0 built[0] recent[0] hist[] builds[0] released[] last0s 96c67c3a683f",
		"show1 - cur1 built[01] recent[1 0] hist[0] builds[0 1] released[] last0s 76b104deb0f8",
		"show2 - cur2 built[12] recent[2 1] hist[1,0] builds[0 1 2] released[0] last0s df89d9bfaeee",
		"show0 - cur0 built[02] recent[0 2] hist[2,1,0] builds[0 1 2 0] released[0 1] last0s 96c67c3a683f",
		"show3 - cur3 built[03] recent[3 0] hist[0,2,1] builds[0 1 2 0 3] released[0 1 2] last0s 74d74eee04da",
		"show3 - cur3 built[03] recent[3 0] hist[0,2,1] builds[0 1 2 0 3] released[0 1 2] last0s 74d74eee04da",
		"show1 - cur1 built[13] recent[1 3] hist[3,0,2] builds[0 1 2 0 3 1] released[0 1 2 0] last0s 76b104deb0f8",
		"show4 - cur4 built[14] recent[4 1] hist[1,3,0] builds[0 1 2 0 3 1 4] released[0 1 2 0 3] last0s b02ffcea634b",
		"show2 - cur2 built[24] recent[2 4] hist[4,1,3] builds[0 1 2 0 3 1 4 2] released[0 1 2 0 3 1] last0s df89d9bfaeee",
		"back true cur4 built[24] recent[4 2] hist[1,3] builds[0 1 2 0 3 1 4 2] released[0 1 2 0 3 1] last0s b02ffcea634b",
		"back true cur1 built[14] recent[1 4] hist[3] builds[0 1 2 0 3 1 4 2 1] released[0 1 2 0 3 1 2] last0s 76b104deb0f8",
		"back true cur3 built[13] recent[3 1] hist[] builds[0 1 2 0 3 1 4 2 1 3] released[0 1 2 0 3 1 2 4] last0s 74d74eee04da",
		"back false cur3 built[13] recent[3 1] hist[] builds[0 1 2 0 3 1 4 2 1 3] released[0 1 2 0 3 1 2 4] last0s 74d74eee04da",
		"back false cur3 built[13] recent[3 1] hist[] builds[0 1 2 0 3 1 4 2 1 3] released[0 1 2 0 3 1 2 4] last0s 74d74eee04da",
	},
	"home": {
		"show1 - cur1 built[1] recent[1] hist[] builds[1] released[] last0s b106b0b16aff",
		"at9.999s - cur1 built[1] recent[1] hist[] builds[1] released[] last0s b106b0b16aff",
		"at10s - cur0 built[01] recent[0 1] hist[] builds[1 0] released[] last10s 4f8b7d437cd7",
		"show1 - cur1 built[01] recent[1 0] hist[0] builds[1 0] released[] last10s b106b0b16aff",
		"show2 - cur2 built[012] recent[2 1 0] hist[1,0] builds[1 0 2] released[] last10s fdb499ac6342",
		"enter true cur2 built[012] recent[2 1 0] hist[1,0] builds[1 0 2] released[] last15s fdb499ac6342",
		"at24.999s - cur2 built[012] recent[2 1 0] hist[1,0] builds[1 0 2] released[] last15s fdb499ac6342",
		"at25s - cur0 built[012] recent[0 2 1] hist[] builds[1 0 2] released[] last25s 4f8b7d437cd7",
		"show3 - cur3 built[0123] recent[3 0 2 1] hist[0] builds[1 0 2 3] released[] last25s 97d72341f235",
		"at1m40s - cur3 built[0123] recent[3 0 2 1] hist[0] builds[1 0 2 3] released[] last25s 97d72341f235",
		"show0 - cur0 built[0123] recent[0 3 2 1] hist[3,0] builds[1 0 2 3] released[] last1m40s 4f8b7d437cd7",
		"at3m20s - cur0 built[0123] recent[0 3 2 1] hist[3,0] builds[1 0 2 3] released[] last1m40s 4f8b7d437cd7",
		"show2 - cur2 built[0123] recent[2 0 3 1] hist[0,3,0] builds[1 0 2 3] released[] last3m20s fdb499ac6342",
		"tick9s false cur2 built[0123] recent[2 0 3 1] hist[0,3,0] builds[1 0 2 3] released[] last3m20s fdb499ac6342",
		"tick999ms false cur2 built[0123] recent[2 0 3 1] hist[0,3,0] builds[1 0 2 3] released[] last3m20s fdb499ac6342",
		"tick1ms true cur0 built[0123] recent[0 2 3 1] hist[] builds[1 0 2 3] released[] last3m20s 4f8b7d437cd7",
		"back-after-home false cur0 built[0123] recent[0 2 3 1] hist[] builds[1 0 2 3] released[] last3m20s 4f8b7d437cd7",
		"show1 - cur1 built[0123] recent[1 0 2 3] hist[0] builds[1 0 2 3] released[] last3m20s b106b0b16aff",
		"at3m29s - cur1 built[0123] recent[1 0 2 3] hist[0] builds[1 0 2 3] released[] last3m20s b106b0b16aff",
		"at3m38s - cur1 built[0123] recent[1 0 2 3] hist[0] builds[1 0 2 3] released[] last3m29s b106b0b16aff",
		"at3m39s - cur0 built[0123] recent[0 1 2 3] hist[] builds[1 0 2 3] released[] last3m39s 4f8b7d437cd7",
	},
}
