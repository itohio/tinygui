package container_test

import (
	"testing"

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/container"
	"github.com/itohio/tinygui/internal/check"
	"github.com/itohio/tinygui/layout"
)

const undrawn = int16(-999) // where a child that was never drawn stays

// flowAt draws a container w×h (padding px, py) with the strategy over kids,
// frames times, and returns where each child was drawn in the last frame.
func flowAt(w, h uint16, px, py int16, s layout.Strategy, frames int, kids ...*spot) [][2]int16 {
	ws := make([]ui.Widget, len(kids))
	for i, k := range kids {
		ws[i] = k
	}
	c := container.New[ui.Widget](w, h,
		container.WithLayout[ui.Widget](s),
		container.WithPadding[ui.Widget](px, py),
		container.WithChildren[ui.Widget](ws...))
	var out [][2]int16
	for range frames {
		for _, k := range kids {
			k.at = [2]int16{undrawn, undrawn}
		}
		ctx := ui.NewContext(nil, w, h, 0, 0)
		c.Draw(&ctx)
		out = out[:0]
		for _, k := range kids {
			out = append(out, k.at)
		}
	}
	return out
}

func squares(n int, w, h uint16) []*spot {
	s := make([]*spot, n)
	for i := range s {
		s[i] = newSpot(w, h)
	}
	return s
}

// With padding, a flow with no limit of its own wraps where the next child
// would start at or past the box's edge, not startX pixels later (F-33): in a
// 25 px box with padding 5 the third 10 px child goes to the next line, where
// it was placed at x = 25 and not drawn.
func TestHFlowWrapsAtTheBoxEdgeWithPadding(t *testing.T) {
	got := flowAt(25, 100, 5, 5, layout.HFlow(0, 0), 1, squares(3, 10, 10)...)
	check.Equal(t, [][2]int16{{5, 5}, {15, 5}, {5, 15}}, got)
}

func TestVFlowWrapsAtTheBoxEdgeWithPadding(t *testing.T) {
	got := flowAt(100, 25, 5, 5, layout.VFlow(0, 0), 1, squares(3, 10, 10)...)
	check.Equal(t, [][2]int16{{5, 5}, {5, 15}, {15, 5}}, got)
}

func TestGridWrapsAtTheBoxEdgeWithPadding(t *testing.T) {
	got := flowAt(25, 100, 5, 5, layout.Grid(0, 0), 1, squares(3, 10, 10)...)
	check.Equal(t, [][2]int16{{5, 5}, {15, 5}, {5, 15}}, got)
}

// A Grid row that ends exactly at the edge wraps: the next child would start
// at the edge, where it is outside the box and not drawn.
func TestGridDoesNotDropAChildAtTheEdge(t *testing.T) {
	got := flowAt(20, 100, 0, 0, layout.Grid(0, 0), 1, squares(3, 10, 10)...)
	check.Equal(t, [][2]int16{{0, 0}, {10, 0}, {0, 10}}, got)
}

// A container built with a zero height is as tall as its wrapped content when
// it was given a width, not one line.
func TestNewMeasuresTheWrappedHeight(t *testing.T) {
	kids := squares(4, 10, 10)
	ws := []ui.Widget{kids[0], kids[1], kids[2], kids[3]}
	c := container.New[ui.Widget](25, 0, container.WithLayout[ui.Widget](layout.Grid(0, 0)), container.WithChildren[ui.Widget](ws...))
	w, h := c.Size()
	check.Equal(t, [2]uint16{25, 20}, [2]uint16{w, h})
}
