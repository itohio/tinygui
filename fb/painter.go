package fb

import "errors"

// PageWriter is the device side of an unbuffered 1-bit page display (an SSD1306
// with no frame): it takes one page, w bytes in the Pages layout, at a time.
type PageWriter interface {
	WritePage(page int, data []byte) error
}

// Painter is what an app calls to put a screen on a display, whichever way the
// device holds its pixels. A buffered device draws once into the frame it was
// handed and flushes it; an unbuffered one runs PaintPages. draw must have no
// side effect that has to happen once per frame: an unbuffered device calls it
// once per page (the ui.Clipper contract).
type Painter interface {
	Paint(draw func(Canvas)) error
}

// ErrScratch is returned by PaintPages when scratch is not a one-page band as
// wide as the panel.
var ErrScratch = errors.New("fb: PaintPages scratch must be a Pages Mono banded to 8 rows, w wide")

// PaintPages draws a w by h panel one page at a time: for each page it moves
// scratch's band there, clears it dark, calls draw(scratch) and hands
// scratch.Bytes() to dst.WritePage. The caller makes scratch once, as
// NewMono(w, h, Pages, WithBand(0, 8)); nothing here allocates. It stops at the
// first WritePage error.
func PaintPages(dst PageWriter, scratch *Mono, w, h int16, draw func(Canvas)) error {
	if scratch == nil || scratch.layout != Pages || scratch.rows != 8 || scratch.w != w || scratch.h != h || h%8 != 0 {
		return ErrScratch
	}
	for page := 0; page < int(h)/8; page++ {
		scratch.SetBand(int16(page) * 8)
		scratch.Clear(Dark)
		draw(scratch)
		if err := dst.WritePage(page, scratch.Bytes()); err != nil {
			return err
		}
	}
	return nil
}
