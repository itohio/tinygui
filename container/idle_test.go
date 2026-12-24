package container_test

import (
	"testing"
	"time"

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/container"
	"github.com/itohio/tinygui/internal/check"
)

type idleChild struct{ ui.WidgetBase }

func (idleChild) Draw(ui.Context)              {}
func (idleChild) Interact(ui.UserCommand) bool { return false }

const (
	idleTimeout = 100 * time.Millisecond
	idleWait    = 130 * time.Millisecond // past the timeout
)

func idleContainer() *container.Base[ui.Widget] {
	kids := []ui.Widget{
		&idleChild{ui.NewWidgetBase(10, 10)},
		&idleChild{ui.NewWidgetBase(10, 10)},
	}
	return container.New(10, 30, container.WithChildren(kids...), container.WithTimeout[ui.Widget](idleTimeout))
}

// A focus move made through SetIndex (what the Navigator does) counts as
// activity: the idle timer restarts, so focus driven only by the Navigator is
// not cleared after Timeout while the user keeps pressing buttons.
func TestNavigatorMoveRestartsTheIdleClock(t *testing.T) {
	c := idleContainer()
	c.SetIndex(0)
	time.Sleep(idleWait)
	c.SetIndex(1)
	c.Interact(ui.IDLE)
	check.Equal(t, 1, c.Index())
}

// Without any activity the focus is still cleared once Timeout has passed.
func TestIdleStillClearsFocusAfterTheTimeout(t *testing.T) {
	c := idleContainer()
	c.SetIndex(1)
	time.Sleep(idleWait)
	c.Interact(ui.IDLE)
	check.Equal(t, -1, c.Index())
}

// Showing a page restarts its idle clock: a page shown again after Timeout
// starts with its focus, instead of the first IDLE clearing it.
func TestShowingAPageRestartsItsIdleClock(t *testing.T) {
	pages := make([]*container.Base[ui.Widget], 2)
	specs := make([]container.PageSpec, 2)
	for i := range specs {
		specs[i] = container.PageSpec{Name: string(rune('A' + i)), Build: func() ui.Widget {
			pages[i] = idleContainer()
			return pages[i]
		}}
	}
	p := container.NewPages(10, 30, specs)
	p.Show(0)
	pages[0].SetIndex(0)
	p.Show(1)
	time.Sleep(idleWait)
	p.Show(0)
	p.Interact(ui.IDLE)
	check.Equal(t, 0, pages[0].Index())
}
