package widget

import (
	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/png"
)

// Icon renders a PNG image. The PNG is decoded into a one-slot iconSheet (an
// RGB565 buffer of the icon's size, w*h*2 bytes, allocated in NewIcon) and
// re-decoded only when the image string changes; every draw is a single
// DrawRGBBitmap blit.
//
// The decode happens when the image is set, not when it is first drawn: NewIcon
// (through its provider), SetImage and SetImageProvider decode at once, and the
// PNG decoder allocates its own state, so they are setup calls. A draw allocates
// nothing unless a provider has started to return another image since: Draw
// decodes that one, and allocates.
type Icon struct {
	ui.WidgetBase
	image func() string // the provider; nil while the image is the string SetImage gave
	str   string        // SetImage's string

	sheet   iconSheet
	shown   string // image the slot holds
	decodes int    // number of decodes (diagnostics, tests)
}

// Draw blits the decoded icon. It decodes first only when the image is not the
// one already decoded (a provider that returns another image than at the last
// set or draw), and then it allocates.
func (w *Icon) Draw(ctx ui.Context) {
	bmp, ok := ctx.D().(ui.BitmapDisplayer)
	if !ok {
		return
	}
	img := w.Image()
	if img == "" {
		return
	}
	if img != w.shown {
		w.load(img)
	}
	x, y := ctx.DisplayPos()
	w.sheet.blit(bmp, x, y, 0)
}

// show decodes img when it is not the one the slot holds (an empty image keeps
// what is there; Draw shows nothing for it). It is what the setup calls use.
func (w *Icon) show(img string) {
	if img != "" && img != w.shown {
		w.load(img)
	}
}

// load decodes img into the slot.
func (w *Icon) load(img string) {
	w.shown = img
	w.decodes++
	w.sheet.set(0, img)
}

// SetImage makes the icon show the PNG payload image, replacing any provider,
// and decodes it now. It allocates (the PNG decoder keeps state): call it at
// setup, not while the app runs. Drawing the icon afterwards allocates nothing.
func (w *Icon) SetImage(image string) {
	w.str = image
	w.image = nil
	w.show(image)
}

// Image returns the underlying image payload.
func (w *Icon) Image() string {
	if w.image == nil {
		return w.str
	}
	return w.image()
}

// NewIcon constructs an icon of fixed size. A non-nil image provider is called
// now, once, and its image decoded: NewIcon allocates, and the first draw does
// not.
func NewIcon(w, h uint16, image func() string) *Icon {
	icon := &Icon{
		WidgetBase: ui.NewWidgetBase(w, h),
		image:      image,
		sheet:      newIconSheet(w, h, []string{""}), // one empty slot
	}
	if image != nil {
		icon.show(image())
	}
	return icon
}

// SetImageProvider swaps the callback used to fetch the image, replacing any
// image SetImage gave, and calls it now, decoding what it returns: like SetImage
// it allocates, so it is a setup call. A nil fn is ignored.
func (w *Icon) SetImageProvider(fn func() string) {
	if fn != nil {
		w.image = fn
		w.show(fn())
	}
}

// NewIconArray returns a slice of icons constructed from multiple callbacks.
func NewIconArray(w, h uint16, image ...func() string) []ui.Widget {
	widgets := make([]ui.Widget, len(image))
	for i, fn := range image {
		widgets[i] = NewIcon(w, h, fn)
	}
	return widgets
}

// iconSheet holds a set of icons decoded once, at construction, into one
// RGB565 buffer (n·w·h pixels): switching icons on a press is an index
// change, drawing one a single blit — no PNG decode, no allocation after
// setup (found in review: re-decoding on every press made 32–48
// allocations).
type iconSheet struct {
	w, h int16
	pix  []uint16
	ok   []bool // icon i decoded
}

func newIconSheet(w, h uint16, images []string) iconSheet {
	s := iconSheet{w: int16(w), h: int16(h), pix: make([]uint16, int(w)*int(h)*len(images)), ok: make([]bool, len(images))}
	for i, img := range images {
		s.set(i, img)
	}
	return s
}

// set decodes img into slot i, replacing what it held; an empty or bad PNG
// leaves the slot not drawable. The decoder allocates its own state, the
// sheet allocates nothing.
func (s *iconSheet) set(i int, img string) {
	n := int(s.w) * int(s.h)
	slot := s.pix[i*n : (i+1)*n]
	clear(slot)
	s.ok[i] = img != "" && png.Decode(slot, s.w, s.h, img) == nil
}

// draw blits icon i at the context's position (nothing for a bad index or
// an icon that didn't decode, or a display without bitmaps).
func (s *iconSheet) draw(ctx ui.Context, i int) {
	if bmp, isBmp := ctx.D().(ui.BitmapDisplayer); isBmp {
		x, y := ctx.DisplayPos()
		s.blit(bmp, x, y, i)
	}
}

// blit draws icon i on bmp at x, y (nothing for a bad index or an icon that
// didn't decode).
func (s *iconSheet) blit(bmp ui.BitmapDisplayer, x, y int16, i int) {
	if i < 0 || i >= len(s.ok) || !s.ok[i] {
		return
	}
	n := int(s.w) * int(s.h)
	_ = bmp.DrawRGBBitmap(x, y, s.pix[i*n:(i+1)*n], s.w, s.h)
}
