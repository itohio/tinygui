package ui

import (
	"image/color"

	"tinygo.org/x/drivers"
	"tinygo.org/x/tinyfont"
)

// Face is a font drawn at an integer scale: each ink pixel of a glyph becomes a
// Scale by Scale block. Scale below 1 means 1. A Face keeps the scratch display
// a scaled glyph is drawn into, so Draw allocates nothing; declare a Face once
// (a package variable) and use it through its address.
type Face struct {
	Font  tinyfont.Fonter
	Scale int

	blocks blockDisplay
}

func (f *Face) scale() int16 {
	if f.Scale < 1 {
		return 1
	}
	return int16(f.Scale)
}

// blockDisplay turns every SetPixel at (x, y) into a k by k block at the same
// offset from (ox, oy).
type blockDisplay struct {
	d      drivers.Displayer
	ox, oy int16
	k      int16
}

func (b *blockDisplay) Size() (int16, int16) { return b.d.Size() }
func (b *blockDisplay) Display() error       { return nil }
func (b *blockDisplay) SetPixel(x, y int16, c color.RGBA) {
	FillRect(b.d, b.ox+(x-b.ox)*b.k, b.oy+(y-b.oy)*b.k, b.k, b.k, c)
}

// Draw draws s with its baseline at y and its first glyph's origin at x, like
// DrawText, at the face's scale. A '\n' is not special here. It allocates nothing.
func (f *Face) Draw(d drivers.Displayer, x, y int16, s string, c color.RGBA) {
	k := f.scale()
	for _, r := range s {
		g := f.Font.GetGlyph(r)
		if k == 1 {
			g.Draw(d, x, y, c)
		} else {
			f.blocks = blockDisplay{d: d, ox: x, oy: y, k: k}
			g.Draw(&f.blocks, x, y, c)
			f.blocks.d = nil
		}
		x += int16(g.Info().XAdvance) * k
	}
}

// Advance is the width s takes, glyph advances summed, at the face's scale.
func (f *Face) Advance(s string) int16 {
	k := f.scale()
	var n int16
	for _, r := range s {
		n += int16(f.Font.GetGlyph(r).Info().XAdvance) * k
	}
	return n
}

// Ink is where s's ink lies relative to its origin: the x of its leftmost ink
// and its ink width, at the face's scale. A string with no ink has width 0.
func (f *Face) Ink(s string) (left, width int16) {
	k := f.scale()
	var adv, last int16
	first := true
	for _, r := range s {
		in := f.Font.GetGlyph(r).Info()
		if in.Width > 0 {
			l := adv + int16(in.XOffset)*k
			if first {
				left, first = l, false
			}
			last = adv + (int16(in.XOffset)+int16(in.Width))*k
		}
		adv += int16(in.XAdvance) * k
	}
	if first {
		return 0, 0
	}
	return left, last - left
}

// CentreX is the x that puts the middle of s's ink on the middle of a span width
// wide: the caller passes the width (the screen's, a column's).
func (f *Face) CentreX(s string, width int16) int16 {
	left, w := f.Ink(s)
	return width/2 - w/2 - left
}

// RightX is the x that puts the end of s's advance at right.
func (f *Face) RightX(s string, right int16) int16 { return right - f.Advance(s) }
