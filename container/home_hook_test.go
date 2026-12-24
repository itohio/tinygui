package container_test

import (
	"testing"
	"time"

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/container"
)

type hookFixture struct {
	now   time.Duration
	homed int
	pages *container.Pages
}

func newHookFixture() *hookFixture {
	f := &hookFixture{}
	build := func() ui.Widget { return &pageWidget{WidgetBase: ui.NewWidgetBase(10, 10)} }
	f.pages = container.NewPages(10, 10, []container.PageSpec{
		pMain: {Name: "main", Build: build},
		pMenu: {Name: "menu", Build: build},
		pLPF:  {Name: "lpf", Build: build},
	}, container.WithHome(container.Home{
		Page: pMain, Idle: 10 * time.Second,
		Clock:  func() time.Duration { return f.now },
		OnHome: func() { f.homed++ },
	}))
	return f
}

func (f *hookFixture) draw() {
	ctx := ui.NewContext(nil, 10, 10, 0, 0)
	f.pages.Draw(&ctx)
}

// OnHome is called once for each idle return, after the home page is shown and
// the history is cleared, and not for anything else.
func TestOnHomeFiresOncePerIdleReturn(t *testing.T) {
	f := newHookFixture()
	f.pages.Show(pMain)
	f.pages.Show(pMenu)
	f.pages.Show(pLPF) // explicit shows: no call
	f.pages.Show(pMain)
	f.pages.Back()
	if f.homed != 0 {
		t.Fatalf("OnHome ran %d times for explicit Show and Back", f.homed)
	}
	f.pages.Show(pMenu)
	f.now = 11 * time.Second
	f.draw()
	if f.pages.Index() != pMain || f.homed != 1 || f.pages.HistoryLen() != 0 {
		t.Fatalf("after the idle return: page %d, OnHome ran %d times, history %d", f.pages.Index(), f.homed, f.pages.HistoryLen())
	}
	f.now = 40 * time.Second
	f.draw()
	f.now += time.Hour
	f.draw()
	if f.homed != 1 {
		t.Fatalf("OnHome ran again on the home page: %d", f.homed)
	}
	// a second idle return calls it again
	f.pages.Show(pMenu)
	f.now += 10 * time.Second
	f.draw()
	if f.homed != 2 {
		t.Fatalf("the second idle return did not call the hook: %d", f.homed)
	}
}

// Touch restarts the idle timer and does nothing else.
func TestTouchRestartsTheTimerOnly(t *testing.T) {
	f := newHookFixture()
	f.pages.Show(pMain)
	f.pages.Show(pMenu)
	f.pages.Touch()
	f.now = 9 * time.Second // 9 s since the touch
	f.draw()
	if f.pages.Index() != pMenu || f.homed != 0 {
		t.Fatalf("went home 9 s after a touch: page %d, OnHome %d", f.pages.Index(), f.homed)
	}
	if f.pages.HistoryLen() != 1 {
		t.Fatalf("Touch changed the history: %d", f.pages.HistoryLen())
	}
	f.now = 11 * time.Second // 11 s since the touch
	f.draw()
	if f.pages.Index() != pMain || f.homed != 1 {
		t.Fatal("did not go home 11 s after the touch")
	}
}

// Touch on a Pages without WithHome is a no-op, not a nil dereference.
func TestTouchWithoutHomeDoesNothing(t *testing.T) {
	p := container.NewPages(10, 10, []container.PageSpec{pMain: {Name: "main", Build: func() ui.Widget { return &pageWidget{WidgetBase: ui.NewWidgetBase(10, 10)} }}})
	p.Show(pMain)
	p.Touch()
	if p.Index() != pMain {
		t.Fatal("Touch changed the page")
	}
}

func TestIdleReturnWithOnHomeAndTouchDoNotAllocate(t *testing.T) {
	f := newHookFixture()
	f.pages.Show(pMenu)
	ctx := ui.NewContext(nil, 10, 10, 0, 0)
	if n := testing.AllocsPerRun(100, func() {
		f.pages.Touch()
		f.now += time.Second
		f.pages.Draw(&ctx)
		f.now += 10 * time.Second
		f.pages.Draw(&ctx) // goes home, calls OnHome
		f.pages.Show(pMenu)
	}); n != 0 {
		t.Fatalf("the idle return with OnHome and Touch allocate %v", n)
	}
}
