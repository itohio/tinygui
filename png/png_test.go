package png

import (
	"bytes"
	"errors"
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

type failingDisplay struct{ err error }

func (failingDisplay) Size() (int16, int16)                                       { return 8, 8 }
func (failingDisplay) Display() error                                             { return nil }
func (failingDisplay) SetPixel(int16, int16, color.RGBA)                          {}
func (failingDisplay) DrawBuffer(int16, int16, int16, int16, []uint8) error       { return nil }
func (f failingDisplay) DrawRGBBitmap(int16, int16, []uint16, int16, int16) error { return f.err }
func (failingDisplay) DrawRGBBitmap8(int16, int16, []uint8, int16, int16) error   { return nil }

// A display that refuses a block makes Draw return that error: it used to be
// printed with println and lost.
func TestDrawReturnsTheDisplaysError(t *testing.T) {
	want := errors.New("display refused")
	err := Draw(failingDisplay{err: want}, 0, 0, encode(t, 4, 4, color.RGBA{255, 0, 0, 255}))
	if !errors.Is(err, want) {
		t.Fatalf("Draw returned %v, want the display's error", err)
	}
	if err := Draw(failingDisplay{}, 0, 0, encode(t, 4, 4, color.RGBA{})); err != nil {
		t.Fatalf("Draw on a good display: %v", err)
	}
}
