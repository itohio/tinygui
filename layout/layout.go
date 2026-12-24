// Package layout arranges objects that have a Size, such as widgets, in two
// ways. A Strategy (HList, VList, Grid, HFlow, VFlow) moves a ui.Context's
// cursor between child draws, so a container places each child as it draws it.
// An Arranger (Line, Wrap, Table, Anchor; Row and Column make a Line) computes
// every child's rectangle in a box at once, and a Measurer reports the box it
// needs. Nothing here depends on widgets: any object with a Size method works.
package layout

import ui "github.com/itohio/tinygui"

// Strategy places the next child: it moves ctx's cursor (ui.Context.SetPos)
// for w, which is about to be drawn, between child render calls. It returns
// false when the position falls outside the context's box (SetPos refused), and
// a container stops drawing at the first false.
type Strategy func(ctx ui.Context, w ui.Sizer) bool

// HList arranges widgets horizontally with padding p between entries. Setup only: it
// allocates the strategy; build it once, never per frame.
//
//tinygui:setup
func HList(p int16) Strategy {
	return func(ctx ui.Context, w ui.Sizer) bool {
		wW, _ := w.Size()
		x, y := ctx.Pos()
		x += int16(wW) + p
		return ctx.SetPos(x, y)
	}
}

// VList arranges widgets vertically with padding p between entries. Setup only: it
// allocates the strategy; build it once, never per frame.
//
//tinygui:setup
func VList(p int16) Strategy {
	return func(ctx ui.Context, w ui.Sizer) bool {
		_, wH := w.Size()
		x, y := ctx.Pos()
		y += int16(wH) + p
		return ctx.SetPos(x, y)
	}
}

// Grid wraps widgets into rows and columns separated by px/py padding: a row
// ends when the next child would start at or past the context's width. Setup
// only: it allocates the strategy and its state. The state remembers where the
// first child went, so one Grid serves one container; build another for the next.
func Grid(px, py int16) Strategy {
	var (
		startX      int16
		rowHeight   int16
		initialized bool
	)

	return func(ctx ui.Context, w ui.Sizer) bool {
		if !initialized {
			x, _ := ctx.Pos()
			startX = x
			initialized = true
			rowHeight = 0
		}

		wW, wH := w.Size()
		x, y := ctx.Pos()
		ctxW, _ := ctx.Size()

		if h := int16(wH); h > rowHeight {
			rowHeight = h
		}

		nextX := x + int16(wW) + px
		nextY := y

		if ctxW != 0 && nextX >= int16(ctxW) {
			nextY = y + rowHeight + py
			nextX = startX
			rowHeight = 0
		}

		return ctx.SetPos(nextX, nextY)
	}
}

// HFlow lays out widgets left-to-right, wrapping to a new line when needed (at
// maxWidth, or at the context's width when maxWidth is 0; a context of width 0
// never wraps). Setup only: it allocates the strategy and its state; build it
// once, never per frame. The state remembers where the first child went, so one
// HFlow serves one container.
//
//tinygui:setup
func HFlow(spacing int16, maxWidth uint16) Strategy {
	var (
		rowHeight int16
		startX    int16
		ready     bool
	)

	return func(ctx ui.Context, w ui.Sizer) bool {
		if !ready {
			x, _ := ctx.Pos()
			startX = x
			ready = true
			rowHeight = 0
		}

		wW, wH := w.Size()
		x, y := ctx.Pos()
		limit := int16(maxWidth)
		if limit == 0 {
			ctxW, _ := ctx.Size()
			limit = int16(ctxW) - startX // the box's edge, not startX pixels past it
		}

		if h := int16(wH); h > rowHeight {
			rowHeight = h
		}

		nextX := x + int16(wW) + spacing
		nextY := y

		if limit > 0 && nextX-startX >= limit {
			nextY = y + rowHeight + spacing
			nextX = startX
			rowHeight = 0
		}

		return ctx.SetPos(nextX, nextY)
	}
}

// VFlow lays out widgets top-to-bottom, wrapping to a new column when needed (at
// maxHeight, or at the context's height when maxHeight is 0). Setup only: it
// allocates the strategy and its state, which remembers where the first child
// went, so one VFlow serves one container.
func VFlow(spacing int16, maxHeight uint16) Strategy {
	var (
		columnWidth int16
		startY      int16
		ready       bool
	)

	return func(ctx ui.Context, w ui.Sizer) bool {
		if !ready {
			_, y := ctx.Pos()
			startY = y
			ready = true
			columnWidth = 0
		}

		wW, wH := w.Size()
		x, y := ctx.Pos()
		limit := int16(maxHeight)
		if limit == 0 {
			_, ctxH := ctx.Size()
			limit = int16(ctxH) - startY // the box's edge, not startY pixels past it
		}

		if w := int16(wW); w > columnWidth {
			columnWidth = w
		}

		nextX := x
		nextY := y + int16(wH) + spacing

		if limit > 0 && nextY-startY >= limit {
			nextX = x + columnWidth + spacing
			nextY = startY
			columnWidth = 0
		}

		return ctx.SetPos(nextX, nextY)
	}
}
