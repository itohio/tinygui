// Package valuepage is the "set one value" screen: a dial, the number in big
// digits, a label and unit, and the ends of the scale.
//
// A page is set by turning the control (NEXT and PREV); the value is applied at
// once, live, and BACK (the navigator's) leaves it keeping the value. ENTER calls
// Confirm, for a page that wants to save or move on. There is no cancel: leaving
// is the navigator's, and the value was applied already.
//
// The page draws on the display of its context, which must be an fb.Canvas (the
// framebuffers of package fb are): Draw panics at the first frame on any other
// display, so a page is placed only in a tree that draws on a framebuffer.
//
// Allocation: New allocates once; Draw formats the number into a fixed buffer
// inside the page and draws bytes, never strings.
package valuepage

import (
	"strconv"

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/draw"
	"github.com/itohio/tinygui/fb"
	"tinygo.org/x/tinyfont"
)

// Layout places the parts of a page, in pixels from the page's top-left. The
// zero Layout is not "everywhere at 0": the page lays itself out from the
// context size (dial left, number right, label and unit under it); on 128 by 64
// that is Compact. A Layout that is not the zero value is used as it is, field
// by field (there is no partial override: Layout{Scale: 2} puts every part at
// 0, 0). A Scale below 1 is 3.
type Layout struct {
	DialX, DialY          int16 // the dial's centre
	NumberX, NumberY      int16 // top-left of the big number
	LabelX, LabelY, UnitY int16 // baselines; the unit starts at LabelX
	Scale                 int16 // big-digit scale
}

// Compact is the layout of a 128 by 64 OLED.
var Compact = Layout{DialX: 36, DialY: 40, NumberX: 70, NumberY: 16, LabelX: 70, LabelY: 58, UnitY: 46, Scale: 3}

// auto lays a page out in a w by h context: Compact on 128 by 64.
func auto(w, h int16) Layout {
	return Layout{
		DialX: w * 9 / 32, DialY: h * 5 / 8,
		NumberX: w * 35 / 64, NumberY: h / 4,
		LabelX: w * 35 / 64, LabelY: h * 29 / 32, UnitY: h * 23 / 32,
		Scale: 3,
	}
}

// DialKind is the look of the dial.
type DialKind uint8

const (
	// DialKnob is a volume knob: a ring, eleven ticks, a pointer (draw.Knob).
	DialKnob DialKind = iota
	// DialPot is a potentiometer: a dotted track, a solid arc, a pointer (draw.Pot).
	DialPot
	// DialNone draws no dial.
	DialNone
)

// Spec describes one value page. It is data, so a page costs no code. Only
// Value and Step are needed for a first screen.
type Spec struct {
	// Header returns the title bar's icon and name, drawn at the top left (the
	// name as given: make it upper case yourself, the frame path allocates no
	// strings). A func because a title can change with a setting. nil: no title.
	Header func() (icon draw.Bitmap1, name string)

	// Value returns the current value and the top of its range (the dial's and
	// the scale's maximum). Required.
	Value func() (v, top int)
	// Step changes the value by delta detents and reports whether it moved.
	// Required unless ReadOnly.
	Step func(delta int) bool
	// ReadOnly says the page only shows the value: no Step.
	ReadOnly bool
	// Confirm is called on ENTER (leave the page keeping the value); nil does nothing.
	Confirm func()

	// W and H are the page widget's own size (Size); if either is zero both are
	// 128 by 64. Draw lays the parts out from the context's size, not from these.
	W, H uint16
	// Layout places the parts; the zero value lays them out from the context.
	Layout Layout
	// Dial is the dial's look; the zero value is the knob.
	Dial DialKind
	// PotRadius is the radius of a DialPot; zero is 21.
	PotRadius int16
	// Font draws label, unit, title and scale ends. nil uses ui.DefaultFont.
	Font tinyfont.Fonter
	// Digits is the big-digit font; nil uses draw.Digits5x7.
	Digits *draw.BlockFont
	// Format appends the number to dst, which has room for 16 bytes. A longer
	// result is cut to 16, but building it allocates, so keep it within 16; nil
	// is IntFormat. With Sign set it is given |v|.
	Format func(dst []byte, v int) []byte
	// Sign draws the sign of the value as its own glyph left of the number, so the
	// digits stay at the same x whatever the sign (see SignMode). The zero value
	// draws none.
	Sign SignMode

	// Body, when not nil, is drawn in place of the dial (Dial is not drawn); the
	// number, label, unit, scale and marks still follow. x, y, w, h is the page's
	// rectangle in display pixels. It must not allocate: it runs every frame.
	Body func(c fb.Canvas, x, y, w, h int16)

	// Label and Unit are the small text under the number.
	Label, Unit string
	// UnitFunc, when not nil, gives the unit for the value v and is used instead of
	// Unit: it appends the text to dst (16 bytes, the number's buffer, reused once
	// the number is drawn; a longer result is cut) and returns it, strconv.AppendInt
	// style, so a unit that follows the value ("CENT", "CENTS") costs no allocation.
	UnitFunc func(dst []byte, v int) []byte
	// ScaleLo and ScaleHi are the ends of the scale along the bottom, "" for none.
	ScaleLo, ScaleHi string

	// Marks are drawn after the page body, on top of it (a CLIP tag, a BYPASS badge).
	Marks []Mark
}

// SignMode says how a page draws the sign of its value.
type SignMode uint8

const (
	// SignNone is the default: Format gets v and draws what it likes.
	SignNone SignMode = iota
	// SignMinus draws a '-' glyph of Digits for a negative value, none otherwise.
	SignMinus
	// SignBoth also draws a '+' glyph for zero and positive values.
	SignBoth
)

// Mark is a status badge drawn over a page when On returns true. Draw gets the
// display itself, in display coordinates.
type Mark struct {
	On   func() bool
	Draw func(c fb.Canvas)
}

// IntFormat appends v in decimal to dst (the default Format, named so a custom
// Format can call it).
func IntFormat(dst []byte, v int) []byte { return strconv.AppendInt(dst, int64(v), 10) }

// Page is a value page. It is a ui.Widget that draws only on an fb.Canvas: its
// Draw panics when the context's display is not one (see Draw).
type Page struct {
	ui.WidgetBase
	spec Spec
	num  [16]byte
}

// New builds a page from spec. It allocates the Page once.
//
// It panics at setup when: Value is nil; Step is nil and ReadOnly is false (a
// page that looks alive and ignores the knob); a Mark has a nil On or a nil Draw
// (the crash would come later, the first time the badge turns on).
func New(spec Spec) *Page {
	if spec.Value == nil {
		panic("valuepage.New: Value is nil")
	}
	if spec.Step == nil && !spec.ReadOnly {
		panic("valuepage.New: Step is nil and ReadOnly is false: the page would ignore the knob")
	}
	for i, m := range spec.Marks {
		if m.On == nil || m.Draw == nil {
			panic("valuepage.New: Mark " + strconv.Itoa(i) + " has a nil On or Draw")
		}
	}
	if spec.Font == nil {
		spec.Font = ui.DefaultFont
	}
	if spec.Digits == nil {
		spec.Digits = draw.Digits5x7
	}
	if spec.Format == nil {
		spec.Format = IntFormat
	}
	if spec.PotRadius == 0 {
		spec.PotRadius = 21
	}
	if spec.W == 0 || spec.H == 0 {
		spec.W, spec.H = 128, 64
	}
	return &Page{WidgetBase: ui.NewWidgetBase(spec.W, spec.H), spec: spec}
}

// Draw implements ui.Widget. The context's display must be an fb.Canvas, and Draw
// panics when it is not: the check is at run time because a ui.Context carries a
// plain display, and Draw has the signature of ui.Widget, which a Page keeps so
// that a navigator can show it.
func (p *Page) Draw(ctx ui.Context) {
	c, ok := ctx.D().(fb.Canvas)
	if !ok {
		panic("valuepage: the display of the context is not an fb.Canvas")
	}
	ox, oy := ctx.DisplayPos()
	w, h := ctx.Size()
	p.paint(c, ox, oy, int16(w), int16(h), p.layout(int16(w), int16(h)))
}

// layout is the spec's Layout, or the automatic one for a w by h page, with
// the digit scale defaulted.
func (p *Page) layout(w, h int16) Layout {
	l := p.spec.Layout
	if l == (Layout{}) {
		l = auto(w, h)
	}
	if l.Scale < 1 {
		l.Scale = 3
	}
	return l
}

// paint draws the page's parts on c at ox, oy, in l: header, dial, number,
// label, unit, scale ends and lit marks.
func (p *Page) paint(c fb.Canvas, ox, oy, w, h int16, l Layout) {
	v, top := p.spec.Value()
	p.paintDial(c, ox, oy, w, h, l, v, top)
	p.paintNumber(c, ox, oy, l, v)
	p.paintCaptions(c, ox, oy, w, h, l, v)
	for i := range p.spec.Marks {
		if p.spec.Marks[i].On() {
			p.spec.Marks[i].Draw(c)
		}
	}
}

// paintDial draws the header, then the body, or else the knob or the pot,
// for the value v of 0..top.
func (p *Page) paintDial(c fb.Canvas, ox, oy, w, h int16, l Layout, v, top int) {
	s := &p.spec
	if s.Header != nil {
		icon, name := s.Header()
		icon.Draw(c, ox, oy, 1, fb.Lit)
		ui.DrawText(c, s.Font, ox+14, oy+9, name, fb.Lit)
	}
	switch {
	case s.Body != nil:
		s.Body(c, ox, oy, w, h)
	case s.Dial == DialKnob:
		draw.Knob(c, fb.Lit, ox+l.DialX, oy+l.DialY, v, top)
	case s.Dial == DialPot:
		draw.Pot(c, fb.Lit, ox+l.DialX, oy+l.DialY, s.PotRadius, v, top)
	}
}

// paintNumber draws v in the big digits, and its sign glyph to the left of
// them.
func (p *Page) paintNumber(c fb.Canvas, ox, oy int16, l Layout, v int) {
	s := &p.spec
	mag := v
	if s.Sign != SignNone && mag < 0 {
		mag = -mag
	}
	num := s.Format(p.num[:0], mag)
	if len(num) > len(p.num) {
		num = num[:len(p.num)]
	}
	s.Digits.Draw(c, ox+l.NumberX, oy+l.NumberY, l.Scale, fb.Lit, num)
	if sign := signGlyph(s.Sign, v); sign != 0 {
		// the sign glyph ends where the digits start; p.num is free again
		p.num[0] = sign
		b := p.num[:1]
		s.Digits.Draw(c, ox+l.NumberX-s.Digits.Width(l.Scale, b), oy+l.NumberY, l.Scale, fb.Lit, b)
	}
}

// paintCaptions draws the label, the unit of the value v and the two scale
// ends.
func (p *Page) paintCaptions(c fb.Canvas, ox, oy, w, h int16, l Layout, v int) {
	s := &p.spec
	if s.Label != "" {
		ui.DrawText(c, s.Font, ox+l.LabelX, oy+l.LabelY, s.Label, fb.Lit)
	}
	if s.UnitFunc != nil {
		u := s.UnitFunc(p.num[:0], v)
		if len(u) > len(p.num) {
			u = u[:len(p.num)]
		}
		ui.DrawTextBytes(c, s.Font, ox+l.LabelX, oy+l.UnitY, u, fb.Lit)
	} else if s.Unit != "" {
		ui.DrawText(c, s.Font, ox+l.LabelX, oy+l.UnitY, s.Unit, fb.Lit)
	}
	if s.ScaleLo != "" {
		ui.DrawText(c, s.Font, ox+2, oy+h-1, s.ScaleLo, fb.Lit)
	}
	if s.ScaleHi != "" {
		ui.DrawText(c, s.Font, ox+w-2-ui.TextWidth(s.Font, s.ScaleHi), oy+h-1, s.ScaleHi, fb.Lit)
	}
}

// signGlyph is the glyph of v's sign in mode m, or 0 for none.
func signGlyph(m SignMode, v int) byte {
	switch {
	case m == SignNone:
		return 0
	case v < 0:
		return '-'
	case m == SignBoth:
		return '+'
	}
	return 0
}

// Interact implements ui.Widget: NEXT and PREV call Step(+1 or -1) and are
// handled (also at the end of the range); ENTER calls Confirm and is handled
// only when Confirm is set. A read-only page ignores NEXT and PREV; ENTER still
// calls Confirm. The value is live: there is nothing to apply.
func (p *Page) Interact(cmd ui.UserCommand) bool {
	switch cmd {
	case ui.NEXT, ui.PREV:
		if p.spec.ReadOnly {
			return false
		}
		d := 1
		if cmd == ui.PREV {
			d = -1
		}
		p.spec.Step(d)
		return true
	case ui.ENTER:
		if p.spec.Confirm == nil {
			return false
		}
		p.spec.Confirm()
		return true
	}
	return false
}
