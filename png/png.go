// Package png decodes PNG images for tinygui: Decode into an RGB565 bitmap,
// Draw straight to a display. It is a package of its own so that the root
// package, and every app that draws no PNG, links neither the decoder nor
// compress/flate. widget.Icon and the other icon widgets import it.
package png

import (
	"errors"
	"strings"

	ui "github.com/itohio/tinygui"
	dpng "tinygo.org/x/drivers/image/png"
)

// scratch is the decoder's working buffer, shared by Draw and Decode.
var scratch [3 * 256]uint16

// Draw decodes pngData and streams pixels into the provided displayer.
//
// Note: with TinyGo 0.23.0 on windows/amd64 this function corrupted memory (an
// old bug that was not re-checked on the current TinyGo). A bitmap made with
// Decode, or by cmd/png2bin, is usually smaller than the embedded PNG file, so
// prefer it on a chip.
func Draw(d ui.BitmapDisplayer, x0, y0 int16, pngData string) error {
	var drawErr error // the display's first refusal, returned after the decode
	dpng.SetCallback(scratch[:], func(data []uint16, x, y, w, h, width, height int16) {
		if err := d.DrawRGBBitmap(x0+x, y0+y, data[:w*h], w, h); err != nil && drawErr == nil {
			drawErr = err
		}
	})
	if _, err := dpng.Decode(strings.NewReader(pngData)); err != nil {
		return err
	}
	return drawErr
}

// Decode decodes pngData into dst as a w×h RGB565 bitmap (row-major, the
// format DrawRGBBitmap takes). Pixels outside w×h are dropped; if the image is
// smaller, the rest of dst is left as it was. Decoding allocates the decoder's
// working state; decode once and keep dst.
func Decode(dst []uint16, w, h int16, pngData string) error {
	if len(dst) < int(w)*int(h) {
		return errShortBuffer
	}
	dpng.SetCallback(scratch[:], func(data []uint16, x, y, cw, ch, width, height int16) {
		for row := int16(0); row < ch; row++ {
			dy := y + row
			if dy < 0 || dy >= h {
				continue
			}
			for col := int16(0); col < cw; col++ {
				if dx := x + col; dx >= 0 && dx < w {
					dst[int(dy)*int(w)+int(dx)] = data[int(row)*int(cw)+int(col)]
				}
			}
		}
	})
	_, err := dpng.Decode(strings.NewReader(pngData))
	return err
}

var errShortBuffer = errors.New("tinygui: bitmap buffer shorter than w*h")
