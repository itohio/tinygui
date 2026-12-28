package widget

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/internal/check"
)

// bitmapRecorder keeps the last RGB565 bitmap blit and counts blits.
type bitmapRecorder struct {
	mockDisplay
	blits  int
	x, y   int16
	w, h   int16
	pixels []uint16
}

func (r *bitmapRecorder) DrawRGBBitmap(x, y int16, data []uint16, w, h int16) error {
	r.blits++
	r.x, r.y, r.w, r.h = x, y, w, h
	r.pixels = append(r.pixels[:0], data[:int(w)*int(h)]...)
	return nil
}

func (r *bitmapRecorder) DrawRGBBitmap8(int16, int16, []uint8, int16, int16) error { return nil }

func testPNG(t *testing.T, w, h int, c color.RGBA) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.SetRGBA(x, y, c)
		}
	}
	img.SetRGBA(w-1, h-1, color.RGBA{0, 0, 255, 255}) // one distinct corner pixel
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	return b.String()
}

// An Icon shows its PNG as one RGB565 blit per draw, at the context position,
// and re-decodes only when the image changes.
func TestIconDrawsDecodedPixels(t *testing.T) {
	red := testPNG(t, 4, 3, color.RGBA{255, 0, 0, 255})
	green := testPNG(t, 4, 3, color.RGBA{0, 255, 0, 255})
	icon := NewIcon(4, 3, func() string { return red })
	rec := &bitmapRecorder{}
	ctx := ui.NewContext(rec, 20, 20, 5, 6)

	icon.Draw(&ctx)
	icon.Draw(&ctx)

	check.Equal(t, 2, rec.blits, "one blit per draw")
	check.Equal(t, [4]int16{5, 6, 4, 3}, [4]int16{rec.x, rec.y, rec.w, rec.h})
	check.Equal(t, uint16(0xF800), rec.pixels[0], "red in RGB565")
	check.Equal(t, uint16(0x001F), rec.pixels[len(rec.pixels)-1], "blue corner")
	check.Equal(t, 1, icon.decodes, "decoded once for two draws")

	icon.SetImage(green)
	icon.Draw(&ctx)
	check.Equal(t, uint16(0x07E0), rec.pixels[0], "green after SetImage")
	check.Equal(t, 2, icon.decodes)
}

// The PNG is decoded when the image is set, so no draw of an icon that was set
// up allocates: the first Draw of 100 icons, each one made by NewIcon with a
// provider, by SetImage or by SetImageProvider, allocates nothing (averaged over
// the 100 icons: a decoder that allocated in Draw would show as 15 or more).
func TestIconFirstDrawAfterSetupAllocatesNothing(t *testing.T) {
	img := testPNG(t, 8, 8, color.RGBA{255, 0, 0, 255})
	rec := &bitmapRecorder{}
	ctx := ui.NewContext(rec, 20, 20, 0, 0)
	setups := map[string]func() *Icon{
		"NewIcon":          func() *Icon { return NewIcon(8, 8, func() string { return img }) },
		"SetImage":         func() *Icon { i := NewIcon(8, 8, nil); i.SetImage(img); return i },
		"SetImageProvider": func() *Icon { i := NewIcon(8, 8, nil); i.SetImageProvider(func() string { return img }); return i },
	}
	for name, setup := range setups {
		icons := make([]*Icon, 101) // AllocsPerRun runs its function 101 times
		for i := range icons {
			icons[i] = setup()
		}
		n := 0
		if allocs := testing.AllocsPerRun(100, func() { icons[n].Draw(&ctx); n++ }); allocs != 0 {
			t.Errorf("%s: the first Draw allocates %v per icon, want 0", name, allocs)
		}
		check.Equal(t, 1, icons[0].decodes, name+": decoded once, at setup")
		check.Equal(t, uint16(0xF800), rec.pixels[0], name+": the picture is drawn")
	}
}

// An icon whose provider starts returning another image after setup shows the
// new one: Draw notices and decodes it (the one decode Draw still does, which
// allocates), once, and the draws after it blit what was decoded.
func TestIconDrawsTheNewImageWhenItsProviderSwitchesAfterSetup(t *testing.T) {
	red := testPNG(t, 4, 3, color.RGBA{255, 0, 0, 255})
	green := testPNG(t, 4, 3, color.RGBA{0, 255, 0, 255})
	current := red
	icon := NewIcon(4, 3, func() string { return current })
	rec := &bitmapRecorder{}
	ctx := ui.NewContext(rec, 20, 20, 0, 0)

	icon.Draw(&ctx)
	check.Equal(t, uint16(0xF800), rec.pixels[0], "red, decoded at setup")
	check.Equal(t, 1, icon.decodes)

	current = green // the provider switches at run time
	icon.Draw(&ctx)
	check.Equal(t, uint16(0x07E0), rec.pixels[0], "green after the provider switched")
	check.Equal(t, 2, icon.decodes)
	icon.Draw(&ctx)
	check.Equal(t, 2, icon.decodes, "decoded once for the switch")
	check.Equal(t, 3, rec.blits)

	current = red // and back
	icon.Draw(&ctx)
	check.Equal(t, uint16(0xF800), rec.pixels[0], "red again")
	check.Equal(t, 3, icon.decodes)
}

// SetImage and SetImageProvider replace each other: the last one called decides
// what the icon shows.
func TestIconSetImageAndProviderReplaceEachOther(t *testing.T) {
	a, b := testPNG(t, 4, 4, color.RGBA{255, 0, 0, 255}), testPNG(t, 4, 4, color.RGBA{0, 255, 0, 255})
	icon := NewIcon(4, 4, func() string { return a })
	check.Equal(t, a, icon.Image())
	icon.SetImage(b)
	check.Equal(t, b, icon.Image())
	icon.SetImageProvider(func() string { return a })
	check.Equal(t, a, icon.Image())
	icon.SetImageProvider(nil) // ignored
	check.Equal(t, a, icon.Image())
	icon.SetImage("")
	check.Equal(t, "", icon.Image())
}

// An image that does not decode draws nothing (not the pixels of the image
// before it), is not decoded again every frame, and a good image after it
// draws again.
func TestIconWithAnUndecodableImageDrawsNothingAndRecovers(t *testing.T) {
	red := testPNG(t, 4, 3, color.RGBA{255, 0, 0, 255})
	green := testPNG(t, 4, 3, color.RGBA{0, 255, 0, 255})
	icon := NewIcon(4, 3, nil)
	rec := &bitmapRecorder{}
	ctx := ui.NewContext(rec, 20, 20, 0, 0)

	icon.SetImage(red)
	icon.Draw(&ctx)
	check.Equal(t, 1, rec.blits)

	icon.SetImage("not a PNG")
	icon.Draw(&ctx)
	icon.Draw(&ctx)
	check.Equal(t, 1, rec.blits, "the bad image is not drawn, and not as the red one")
	check.Equal(t, 2, icon.decodes, "decoded once, not every frame")

	icon.SetImage(green)
	icon.Draw(&ctx)
	check.Equal(t, 2, rec.blits)
	check.Equal(t, uint16(0x07E0), rec.pixels[0], "green after the bad image")
}

// A slot that is decoded into again starts blank: an image smaller than the
// icon, set after a bigger one, leaves no pixels of the first around it.
func TestIconSetImageClearsThePixelsOfTheImageBefore(t *testing.T) {
	big := testPNG(t, 4, 3, color.RGBA{255, 0, 0, 255})
	small := testPNG(t, 2, 2, color.RGBA{0, 255, 0, 255})
	icon := NewIcon(4, 3, nil)
	rec := &bitmapRecorder{}
	ctx := ui.NewContext(rec, 20, 20, 0, 0)

	icon.SetImage(big)
	icon.SetImage(small)
	icon.Draw(&ctx)
	check.Equal(t, 1, rec.blits)
	check.Equal(t, uint16(0x07E0), rec.pixels[0], "the small image's green at 0, 0")
	check.Equal(t, uint16(0), rec.pixels[3*4-1], "nothing of the big image's red at 3, 2, outside the small one")
}
