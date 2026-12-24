//go:build !tinygo

package fb

import "image"

// Gray returns the frame as an 8-bit image, white for lit: the host PNG path
// of a screen test. It allocates. Rows outside a band are dark.
func (m *Mono) Gray() *image.Gray {
	img := image.NewGray(image.Rect(0, 0, int(m.w), int(m.h)))
	for y := range int(m.h) {
		for x := range int(m.w) {
			if int16(y) >= m.top() && int16(y) < m.bottom() && m.IsLit(x, y) {
				img.Pix[y*int(m.w)+x] = 255
			}
		}
	}
	return img
}
