package png

import (
	"bytes"
	"image"
	"image/color"
	stdpng "image/png"
	"testing"
)

func encode(t *testing.T, w, h int, c color.RGBA) string {
	t.Helper()
	m := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			m.SetRGBA(x, y, c)
		}
	}
	var b bytes.Buffer
	if err := stdpng.Encode(&b, m); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestDecodeFillsTheBitmapAndDropsWhatIsOutsideIt(t *testing.T) {
	img := encode(t, 6, 4, color.RGBA{255, 0, 0, 255})
	dst := make([]uint16, 4*3) // smaller than the image
	if err := Decode(dst, 4, 3, img); err != nil {
		t.Fatal(err)
	}
	for i, v := range dst {
		if v != 0xF800 { // red in RGB565
			t.Fatalf("pixel %d is %#04x, want 0xf800", i, v)
		}
	}
}

func TestDecodeRefusesABufferShorterThanTheBitmap(t *testing.T) {
	if err := Decode(make([]uint16, 5), 4, 3, encode(t, 4, 3, color.RGBA{})); err == nil {
		t.Fatal("a short buffer was accepted")
	}
}
