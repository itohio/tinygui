package container_test

import (
	"strings"
	"testing"
	"time"

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/container"
)

const (
	pMain container.PageID = iota
	pMenu
	pLPF
)

type homeFixture struct {
	now   time.Duration
	pages *container.Pages
}

func newHome(t *testing.T) *homeFixture {
	f := &homeFixture{}
	build := func() ui.Widget { return &pageWidget{WidgetBase: ui.NewWidgetBase(10, 10)} }
	f.pages = container.NewPages(10, 10, []container.PageSpec{
		pMain: {Name: "main", Build: build},
		pMenu: {Name: "menu", Build: build},
		pLPF:  {Name: "lpf", Build: build},
	}, container.WithHome(container.Home{
		Page: pMain, Idle: 10 * time.Second, Except: []container.PageID{pLPF},
		Clock: func() time.Duration { return f.now },
	}))
	return f
}

func (f *homeFixture) draw() {
	ctx := ui.NewContext(nil, 10, 10, 0, 0)
	f.pages.Draw(&ctx)
}

func TestHomeReturnsAfterIdleByClock(t *testing.T) {
	f := newHome(t)
	f.pages.Show(pMain)
	f.pages.Show(pMenu) // history now holds main
	f.now = 9 * time.Second
	f.draw()
	if f.pages.Index() != pMenu {
		t.Fatal("left the page before the idle time")
	}
	f.now = 10 * time.Second
	f.draw()
	if f.pages.Index() != pMain {
		t.Fatalf("page %d, want home", f.pages.Index())
	}
	if f.pages.HistoryLen() != 0 {
		t.Fatal("history kept after going home")
	}
}

func TestHomeExceptPageStays(t *testing.T) {
	f := newHome(t)
	f.pages.Show(pLPF)
	f.now = time.Hour
	f.draw()
	if f.pages.Index() != pLPF {
		t.Fatal("an Except page was left")
	}
}

func TestHomeInteractResetsTheTimer(t *testing.T) {
	f := newHome(t)
	f.pages.Show(pMenu)
	f.now = 9 * time.Second
	f.pages.Interact(ui.UP)
	f.now = 18 * time.Second // 9 s since the touch, 18 since Show
	f.draw()
	if f.pages.Index() != pMenu {
		t.Fatal("went home 9 s after a touch")
	}
	f.now = 19 * time.Second
	f.draw()
	if f.pages.Index() != pMain {
		t.Fatal("did not go home 10 s after the touch")
	}
}

func TestHomeTick(t *testing.T) {
	f := newHome(t)
	f.pages.Show(pMenu)
	if f.pages.Tick(9 * time.Second) {
		t.Fatal("Tick went home early")
	}
	if !f.pages.Tick(time.Second) || f.pages.Index() != pMain {
		t.Fatal("Tick did not go home at the idle time")
	}
	if f.pages.Tick(time.Hour) {
		t.Fatal("Tick on the home page reported a change")
	}
}

func mustPanic(t *testing.T, name, want string, f func()) {
	t.Helper()
	defer func() {
		r := recover()
		if s, _ := r.(string); !strings.Contains(s, want) {
			t.Errorf("%s: panic %v, want text %q", name, r, want)
		}
	}()
	f()
}

func TestPagesSetupPanicsNameThePage(t *testing.T) {
	ok := func() ui.Widget { return &pageWidget{WidgetBase: ui.NewWidgetBase(1, 1)} }
	clock := func() time.Duration { return 0 }
	mustPanic(t, "nil Build", `"broken"`, func() {
		container.NewPages(1, 1, []container.PageSpec{{Name: "fine", Build: ok}, {Name: "broken"}})
	})
	p := container.NewPages(1, 1, []container.PageSpec{{Name: "empty", Build: func() ui.Widget { return nil }}})
	mustPanic(t, "nil widget", `"empty"`, func() { p.Show(0) })
	p2 := container.NewPages(1, 1, []container.PageSpec{{Name: "empty2", Build: func() ui.Widget { return nil }}})
	mustPanic(t, "nil widget BuildAll", `"empty2"`, p2.BuildAll)
	specs := []container.PageSpec{{Name: "a", Build: ok}}
	mustPanic(t, "no clock", "Clock", func() {
		container.NewPages(1, 1, specs, container.WithHome(container.Home{Idle: 1}))
	})
	mustPanic(t, "idle", "Idle", func() {
		container.NewPages(1, 1, specs, container.WithHome(container.Home{Clock: clock}))
	})
	mustPanic(t, "page", "Page 3", func() {
		container.NewPages(1, 1, specs, container.WithHome(container.Home{Page: 3, Idle: 1, Clock: clock}))
	})
	mustPanic(t, "except", "Except page 5", func() {
		container.NewPages(1, 1, specs, container.WithHome(container.Home{Idle: 1, Clock: clock, Except: []container.PageID{5}}))
	})
}

func TestHomeDrawDoesNotAllocate(t *testing.T) {
	f := newHome(t)
	f.pages.BuildAll()
	ctx := ui.NewContext(nil, 10, 10, 0, 0)
	if n := testing.AllocsPerRun(50, func() {
		f.pages.Show(pMenu)
		f.now += 20 * time.Second
		f.pages.Draw(&ctx)
	}); n != 0 {
		t.Fatalf("allocates %v", n)
	}
}

// Tick time is dropped when an input restarts the timer.
func TestHomeInteractDropsTickTime(t *testing.T) {
	f := newHome(t)
	f.pages.Show(pMenu)
	f.pages.Tick(9 * time.Second)
	f.pages.Interact(ui.UP)
	if f.pages.Tick(2 * time.Second) {
		t.Fatal("went home 2 s after a touch: the 9 s of Tick before it were kept")
	}
}

// Showing the page already shown is an input too.
func TestHomeShowOfTheCurrentPageRestartsTheTimer(t *testing.T) {
	f := newHome(t)
	f.pages.Show(pMenu)
	f.now = 9 * time.Second
	f.pages.Show(pMenu)
	f.now = 18 * time.Second
	f.draw()
	if f.pages.Index() != pMenu {
		t.Fatal("Show of the current page did not restart the idle timer")
	}
}
