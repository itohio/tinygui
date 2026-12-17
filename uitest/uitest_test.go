package uitest_test

import (
	"fmt"
	"testing"

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/uitest"
)

type w struct {
	ui.WidgetBase
	f func()
}

func (x *w) Draw(ui.Context) { x.f() }

type recorder struct {
	testing.TB
	failed bool
	msg    string
}

func (r *recorder) Helper()                   {}
func (r *recorder) Fatalf(f string, a ...any) { r.failed, r.msg = true, fmt.Sprintf(f, a...) }

var sink []byte

func TestZeroAllocDrawCatchesAnAllocation(t *testing.T) {
	ctx := ui.NewContext(nil, 1, 1, 0, 0)
	r := &recorder{}
	uitest.ZeroAllocDraw(r, &w{f: func() { sink = make([]byte, 64) }}, &ctx)
	if !r.failed {
		t.Fatal("an allocating Draw passed")
	}
	r = &recorder{}
	uitest.ZeroAllocDraw(r, &w{f: func() {}}, &ctx)
	if r.failed {
		t.Fatal(r.msg)
	}
}

// drawOnly has nothing but Draw: ZeroAllocDraw needs no more than that.
type drawOnly struct{ f func() }

func (d drawOnly) Draw(ui.Context) { d.f() }

func TestZeroAllocDrawTakesAnythingThatDraws(t *testing.T) {
	ctx := ui.NewContext(nil, 8, 8, 0, 0)
	uitest.ZeroAllocDraw(t, drawOnly{f: func() {}}, &ctx)
}
