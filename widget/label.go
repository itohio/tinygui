package widget

import (
	"image/color"
	"math"
	"unsafe"

	ui "github.com/itohio/tinygui"
	"tinygo.org/x/tinyfont"
)

// Label renders a single line of text using tinyfont.
type Label struct {
	ui.WidgetBase
	font  tinyfont.Fonter
	text  func() string // the provider; nil while the text is the string SetText gave
	color color.RGBA
	fit   bool

	// SetText's string, as a pointer and a length instead of a string header
	// or a closure: together with color and fit they fill the 8 bytes the
	// struct already spends there, so a label that never calls SetText pays one
	// pointer and a label that does pays nothing per call.
	n    uint16
	data *byte
}

// get is the text now: SetText's string, or the provider's.
func (l *Label) get() string {
	if l.text == nil {
		return unsafe.String(l.data, int(l.n))
	}
	return l.text()
}

// NewFitLabel makes a label that is as big as its text: Size follows the text
// the provider gives now (width its advance, height the font's line advance),
// so a layout always places it by what it shows. Nothing is allocated.
func NewFitLabel(font tinyfont.Fonter, text func() string, color color.RGBA) *Label {
	l := NewLabel(0, 0, font, text, color)
	l.fit = true
	return l
}

// Hint is the size the text needs: its advance wide, one line of the font high.
func (l *Label) Hint() (uint16, uint16) {
	return uint16(ui.TextWidth(l.font, l.get())), uint16(l.font.GetYAdvance())
}

// Size is the fixed size, or for a label made by NewFitLabel its Hint.
func (l *Label) Size() (uint16, uint16) {
	if l.fit {
		return l.Hint()
	}
	return l.Width, l.Height
}

// NewLabel constructs a label of fixed size, font, and colour. A nil font is
// tinyfont.TomThumb (not ui.DefaultFont or a theme font) and a nil text shows
// nothing.
func NewLabel(w, h uint16, font tinyfont.Fonter, text func() string, color color.RGBA) *Label {
	if font == nil {
		font = &tinyfont.TomThumb
	}
	if text == nil {
		text = func() string { return "" }
	}
	return &Label{
		WidgetBase: ui.NewWidgetBase(w, h),
		font:       font,
		text:       text,
		color:      color,
	}
}

// Draw draws the text.
func (l *Label) Draw(ctx ui.Context) {
	x, y := ctx.DisplayPos()
	_, h := l.Size()
	ui.DrawText(ctx.D(), l.font, x, y+int16(h), l.get(), l.color)
}

// SetFont updates the font used to draw the label.
func (l *Label) SetFont(font tinyfont.Fonter) {
	if font != nil {
		l.font = font
	}
}

// SetColor updates the text colour.
func (l *Label) SetColor(color color.RGBA) {
	l.color = color
}

// SetText makes the label show text, replacing any provider. It does not
// allocate: the label keeps the string itself, as a pointer and a 16-bit
// length, which is why the length is limited. A text longer than 65,535 bytes
// is cut to its first 65,535 bytes, silently (no error, no panic). The cut
// counts bytes, not characters: when it falls inside a multi-byte UTF-8
// character, Text ends with that character's first bytes.
func (l *Label) SetText(text string) {
	if len(text) > math.MaxUint16 {
		text = text[:math.MaxUint16]
	}
	l.data = unsafe.StringData(text)
	l.n = uint16(len(text))
	l.text = nil
}

// SetTextProvider swaps the callback used to fetch text during drawing,
// replacing any text SetText gave. A nil fn is ignored.
func (l *Label) SetTextProvider(fn func() string) {
	if fn != nil {
		l.text = fn
	}
}

// Text returns the text the provider gives now. A provider may return a
// view of its own buffer (InteractiveLabel's does, to draw without
// allocating): it is valid until the next Text or Draw — copy it
// (strings.Clone) to keep it.
func (l *Label) Text() string {
	return l.get()
}

// NewLabelArray returns a slice of labels constructed from multiple callbacks.
func NewLabelArray(w, h uint16, font tinyfont.Fonter, color color.RGBA, text ...func() string) []ui.Widget {
	widgets := make([]ui.Widget, len(text))
	for i, fn := range text {
		widgets[i] = NewLabel(w, h, font, fn, color)
	}
	return widgets
}
