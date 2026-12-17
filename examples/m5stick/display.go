//go:build tinygo || m5stickc

package m5stick

import "tinygo.org/x/drivers/st7735"

// Display is the upstream ST7735 driver with the one method tinygui's
// ui.BitmapDisplayer wants and the driver lacks: DrawRGBBitmap, which takes RGB565
// pixels as []uint16. It is built on the driver's own DrawRGBBitmap8; the driver is
// not copied. Everything else is the driver's, promoted.
type Display struct {
	*st7735.Device
	row [2 * 256]byte // one row of pixels as big-endian bytes, so nothing allocates
}

// DrawRGBBitmap draws w by h RGB565 pixels from data (row-major) at x, y, one row
// at a time through the driver's DrawRGBBitmap8.
func (d *Display) DrawRGBBitmap(x, y int16, data []uint16, w, h int16) error {
	if w <= 0 || h <= 0 || len(data) != int(w)*int(h) {
		return errBitmapSize
	}
	const rowPixels = int16(len(Display{}.row) / 2)
	for j := int16(0); j < h; j++ {
		for i := int16(0); i < w; i += rowPixels {
			n := min(rowPixels, w-i)
			src := data[int(j)*int(w)+int(i):][:n]
			for k, c := range src {
				d.row[2*k], d.row[2*k+1] = byte(c>>8), byte(c)
			}
			if err := d.DrawRGBBitmap8(x+i, y+j, d.row[:2*n], n, 1); err != nil {
				return err
			}
		}
	}
	return nil
}
