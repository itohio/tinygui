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

var buffer [3 * 256]uint16

// NOTE: This part does not work with tinygo version 0.23.0 windows/amd64 (using go version go1.18 and LLVM version 14.0.0)
// The effect is that some memory overwrite occurs (serios BUG that should be isolated) and panics happen.
// However, it is mostly not needed due to the fact, that raw bytes of the icons are smaller than embedded PNG files.
// Draw decodes pngImage and streams pixels into the provided displayer.
func Draw(d ui.BitmapDisplayer, x0, y0 int16, pngImage string) error {
	p := strings.NewReader(pngImage)
	dpng.SetCallback(buffer[:], func(data []uint16, x, y, w, h, width, height int16) {
		// W, H := d.Size()
		// println(x0+x, y0+y, w, h, width, height, W, H, len(data))
		err := d.DrawRGBBitmap(x0+x, y0+y, data[:w*h], w, h)
		if err != nil {
			println("DrawRGBBitmap: " + err.Error())
		}
	})

	// w, h := d.Size()
	_, err := dpng.Decode(p)
	if err != nil {
		println("png.Draw Decode: " + err.Error())
	}
	// w, h = d.Size()
	return err
}

// Decode decodes pngImage into dst as a w×h RGB565 bitmap (row-major, the
// format DrawRGBBitmap takes). Pixels outside w×h are dropped. Decoding
// allocates the decoder's working state; decode once and keep dst.
func Decode(dst []uint16, w, h int16, pngImage string) error {
	if len(dst) < int(w)*int(h) {
		return errShortBuffer
	}
	dpng.SetCallback(buffer[:], func(data []uint16, x, y, cw, ch, width, height int16) {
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
	_, err := dpng.Decode(strings.NewReader(pngImage))
	return err
}

var errShortBuffer = errors.New("tinygui: bitmap buffer shorter than w*h")
