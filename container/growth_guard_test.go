package container

import (
	"testing"

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/internal/check"
	"github.com/itohio/tinygui/layout"
)

// counter is a child that counts its draws and allocates nothing.
type counter struct {
	ui.WidgetBase
	draws int
}

func (c *counter) Draw(ui.Context) { c.draws++ }

func newCounter() *counter { return &counter{WidgetBase: ui.NewWidgetBase(10, 6)} }

// Base.Items is an exported slice: an app may append to it after New. The
// bookkeeping buffers (visibility, arranged rectangles) then grow on the first
// Draw after the change, and never again: a container whose children stay the
// same allocates nothing per frame. These tests pin that the growth is a
// one-off and that the grown children are drawn.
func TestBaseGrowsItsBuffersOnceWhenItemsGrowAfterNew(t *testing.T) {
	for _, tc := range []struct {
		name string
		opts []Option[ui.Widget]
	}{
		{"cursor layout", []Option[ui.Widget]{WithLayout[ui.Widget](layout.VList(0))}},
		{"arranger", []Option[ui.Widget]{WithArranger[ui.Widget](layout.Column(0, layout.Start, layout.Start))}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, b := newCounter(), newCounter()
			opts := append([]Option[ui.Widget]{WithChildren[ui.Widget](a, b)}, tc.opts...)
			c := New[ui.Widget](40, 40, opts...)
			ctx := ui.NewContext(nil, 40, 40, 0, 0)
			c.Draw(&ctx)
			check.Equal(t, [2]int{1, 1}, [2]int{a.draws, b.draws})

			grown := newCounter() // a third child, added after New
			c.Items = append(c.Items, grown)
			grown.SetParent(c)
			c.Draw(&ctx) // the first draw after the growth may allocate
			check.Equal(t, 1, grown.draws, "the grown child is drawn")
			check.Equal(t, [2]int{2, 2}, [2]int{a.draws, b.draws})

			if n := testing.AllocsPerRun(100, func() { c.Draw(&ctx) }); n != 0 {
				t.Fatalf("the draws after the growth allocate %.0f times each, want 0", n)
			}
			check.Equal(t, 102, grown.draws, "AllocsPerRun's warm-up and 100 runs, plus the first draw")
		})
	}
}
