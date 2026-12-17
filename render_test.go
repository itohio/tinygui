package ui

import (
	"image/color"
	"strings"
	"testing"
	"time"

	"tinygo.org/x/tinyfont"
	"tinygo.org/x/tinyfont/freesans"
)

// recCanvas is an fb.Canvas that records the order of calls.
type recCanvas struct {
	log *[]string
}

func (c recCanvas) Size() (int16, int16)              { return 128, 64 }
func (c recCanvas) SetPixel(int16, int16, color.RGBA) {}
func (c recCanvas) Display() error                    { *c.log = append(*c.log, "display"); return nil }
func (c recCanvas) Fill(x, y, w, h int16, col color.RGBA) {
	*c.log = append(*c.log, "clear")
}
func (c recCanvas) Pixel(int16, int16) color.RGBA { return color.RGBA{} }

type recWidget struct {
	log  *[]string
	seen func(Context)
}

func (w *recWidget) Size() (uint16, uint16) { return 10, 10 }
func (w *recWidget) Parent() Widget         { return nil }
func (w *recWidget) SetParent(Widget)       {}
func (w *recWidget) Draw(ctx Context) {
	*w.log = append(*w.log, "draw")
	if w.seen != nil {
		w.seen(ctx)
	}
}
func (w *recWidget) Interact(UserCommand) bool { return false }
func (w *recWidget) SetSelected(bool)          {}
func (w *recWidget) Selected() bool            { return false }

func TestRenderOrder(t *testing.T) {
	var log []string
	c := recCanvas{&log}
	shift := NewRandomContext(c, time.Hour, 10, 10)
	if err := Render(c, color.RGBA{}, &shift, &recWidget{log: &log}); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(log, ","); got != "clear,draw,display" {
		t.Fatalf("order %s", got)
	}
}

func TestRenderMovesShiftBeforeDraw(t *testing.T) {
	var log []string
	c := recCanvas{&log}
	shift := NewRandomContext(c, -time.Hour, 10, 10) // moves on every call
	var drawX, drawY int16
	w := &recWidget{log: &log, seen: func(ctx Context) { drawX, drawY = ctx.Start() }}
	for i := range 40 {
		log = log[:0]
		_ = Render(c, color.RGBA{}, &shift, w)
		if x, y := shift.Start(); x != drawX || y != drawY {
			t.Fatalf("frame %d: draw saw origin %d,%d, shift is at %d,%d after Render", i, drawX, drawY, x, y)
		}
	}
}

func TestRenderPanics(t *testing.T) {
	var log []string
	c := recCanvas{&log}
	shift := NewRandomContext(c, time.Hour, 10, 10)
	for name, f := range map[string]func(){
		"shift": func() { _ = Render(c, color.RGBA{}, nil, &recWidget{log: &log}) },
		"root":  func() { _ = Render(c, color.RGBA{}, &shift, nil) },
	} {
		func() {
			defer func() {
				if r, _ := recover().(string); !strings.Contains(r, name) {
					t.Errorf("%s: panic %q", name, r)
				}
			}()
			f()
		}()
	}
}

type nullCanvas struct{}

func (nullCanvas) Size() (int16, int16)                        { return 128, 64 }
func (nullCanvas) SetPixel(int16, int16, color.RGBA)           {}
func (nullCanvas) Display() error                              { return nil }
func (nullCanvas) Fill(int16, int16, int16, int16, color.RGBA) {}
func (nullCanvas) Pixel(int16, int16) color.RGBA               { return color.RGBA{} }

type nopWidget struct{ recWidget }

func (w *nopWidget) Draw(Context) {}

func TestRenderZeroAlloc(t *testing.T) {
	c := nullCanvas{}
	shift := NewRandomContext(c, -time.Hour, 10, 10)
	w := &nopWidget{}
	if n := testing.AllocsPerRun(50, func() { _ = Render(c, color.RGBA{}, &shift, w) }); n != 0 {
		t.Fatalf("Render allocates %v", n)
	}
}

// pixDisplay has no RectangleDisplayer: FillRect and StrokeRect go pixel by pixel.
type pixDisplay struct{ on map[[2]int16]bool }

func (p *pixDisplay) Size() (int16, int16) { return 32, 32 }
func (p *pixDisplay) Display() error       { return nil }
func (p *pixDisplay) SetPixel(x, y int16, c color.RGBA) {
	p.on[[2]int16{x, y}] = c.R > 0
}

type rectDisplay struct{ pixDisplay }

func (r *rectDisplay) FillRectangle(x, y, w, h int16, c color.RGBA) error {
	for j := y; j < y+h; j++ {
		for i := x; i < x+w; i++ {
			r.SetPixel(i, j, c)
		}
	}
	return nil
}
func (r *rectDisplay) FillRectangleWithBuffer(int16, int16, int16, int16, []color.RGBA) error {
	return nil
}
func (r *rectDisplay) FillScreen(color.RGBA)                                    {}
func (r *rectDisplay) DrawRGBBitmap(int16, int16, []uint16, int16, int16) error { return nil }
func (r *rectDisplay) DrawRGBBitmap8(int16, int16, []uint8, int16, int16) error { return nil }
func (r *rectDisplay) DrawFastHLine(int16, int16, int16, color.RGBA)            {}
func (r *rectDisplay) DrawFastVLine(int16, int16, int16, color.RGBA)            {}

func TestFillAndStrokeRect(t *testing.T) {
	white := color.RGBA{R: 255, A: 255}
	for name, d := range map[string]interface {
		SetPixel(int16, int16, color.RGBA)
	}{"pixels": &pixDisplay{on: map[[2]int16]bool{}}, "rect": &rectDisplay{pixDisplay{on: map[[2]int16]bool{}}}} {
		var on map[[2]int16]bool
		switch v := d.(type) {
		case *pixDisplay:
			on = v.on
			FillRect(v, 2, 3, 4, 2, white)
		case *rectDisplay:
			on = v.on
			FillRect(v, 2, 3, 4, 2, white)
		}
		if len(on) != 8 || !on[[2]int16{5, 4}] || on[[2]int16{6, 4}] {
			t.Errorf("%s: FillRect lit %d pixels", name, len(on))
		}
	}
	p := &pixDisplay{on: map[[2]int16]bool{}}
	StrokeRect(p, 1, 1, 5, 4, white) // columns 1..5, rows 1..4
	want := map[[2]int16]bool{}
	for x := int16(1); x <= 5; x++ {
		want[[2]int16{x, 1}], want[[2]int16{x, 4}] = true, true
	}
	for y := int16(1); y <= 4; y++ {
		want[[2]int16{1, y}], want[[2]int16{5, y}] = true, true
	}
	if len(p.on) != len(want) {
		t.Errorf("StrokeRect wrote %d pixels, want %d", len(p.on), len(want))
	}
	for k := range want {
		if !p.on[k] {
			t.Errorf("StrokeRect missed pixel %v", k)
		}
	}
	for k := range p.on {
		if !want[k] {
			t.Errorf("StrokeRect wrote stray pixel %v", k)
		}
	}
}

func TestTextBytesMatchStrings(t *testing.T) {
	for _, s := range []string{"", "VOL 12.5", "a\nb", "héllo"} {
		if a, b := TextWidth(DefaultFont, s), TextWidthBytes(DefaultFont, []byte(s)); a != b {
			t.Errorf("%q: width %d vs %d", s, a, b)
		}
		a, b := &pixDisplay{on: map[[2]int16]bool{}}, &pixDisplay{on: map[[2]int16]bool{}}
		DrawText(a, DefaultFont, 3, 20, s, color.RGBA{R: 255})
		DrawTextBytes(b, DefaultFont, 3, 20, []byte(s), color.RGBA{R: 255})
		if len(a.on) != len(b.on) {
			t.Errorf("%q: %d vs %d pixels", s, len(a.on), len(b.on))
		}
		for k, v := range a.on {
			if b.on[k] != v {
				t.Errorf("%q: pixel %v differs", s, k)
			}
		}
	}
	buf := []byte("12.5")
	d := &nullCanvas{}
	if n := testing.AllocsPerRun(50, func() { DrawTextBytes(d, DefaultFont, 0, 10, buf, color.RGBA{}); _ = TextWidthBytes(DefaultFont, buf) }); n != 0 {
		t.Errorf("bytes text allocates %v", n)
	}
}

func TestFaceScaleAndCentre(t *testing.T) {
	f1 := &Face{Font: &tinyfont.Picopixel, Scale: 1}
	f3 := &Face{Font: &tinyfont.Picopixel, Scale: 3}
	if f3.Advance("Hi") != 3*f1.Advance("Hi") {
		t.Fatal("advance does not scale")
	}
	l1, w1 := f1.Ink("Hi")
	l3, w3 := f3.Ink("Hi")
	if w1 == 0 || w3 != 3*w1 || l3 != 3*l1 {
		t.Fatalf("ink %d,%d vs %d,%d", l1, w1, l3, w3)
	}
	// FreeSans 9 pt "Hi": ink starts 1 right of the origin and is 15 wide, so
	// its middle sits on 50 when the origin is at 50-7-1.
	free := &Face{Font: &freesans.Regular9pt7b, Scale: 1}
	if l, w := free.Ink("Hi"); l != 1 || w != 15 {
		t.Fatalf("FreeSans ink %d,%d", l, w)
	}
	if got := free.CentreX("Hi", 100); got != 42 {
		t.Fatalf("CentreX %d want 42", got)
	}
	// a Scale below 1 draws at scale 1
	f0 := &Face{Font: &tinyfont.Picopixel, Scale: 0}
	if f0.Advance("Hi") != f1.Advance("Hi") {
		t.Fatal("Scale 0 is not scale 1")
	}
	z0, z1 := &pixDisplay{on: map[[2]int16]bool{}}, &pixDisplay{on: map[[2]int16]bool{}}
	f0.Draw(z0, 4, 10, "H", color.RGBA{R: 255})
	f1.Draw(z1, 4, 10, "H", color.RGBA{R: 255})
	if len(z0.on) != len(z1.on) {
		t.Fatalf("Scale 0 lit %d, scale 1 lit %d", len(z0.on), len(z1.on))
	}
	if got := f1.RightX("Hi", 100); got != 100-f1.Advance("Hi") {
		t.Fatalf("RightX %d", got)
	}
	if _, w := f1.Ink("  "); w != 0 {
		t.Fatalf("blank ink width %d", w)
	}
	// a scaled glyph lights k*k times the pixels
	a, b := &pixDisplay{on: map[[2]int16]bool{}}, &pixDisplay{on: map[[2]int16]bool{}}
	f1.Draw(a, 4, 10, "H", color.RGBA{R: 255})
	f3.Draw(b, 4, 10, "H", color.RGBA{R: 255})
	if len(b.on) != 9*len(a.on) {
		t.Fatalf("scaled lit %d, want %d", len(b.on), 9*len(a.on))
	}
	d := nullCanvas{}
	if n := testing.AllocsPerRun(50, func() { f3.Draw(d, 4, 10, "Hi", color.RGBA{R: 255}) }); n != 0 {
		t.Fatalf("Face.Draw allocates %v", n)
	}
}

// plainContext is a context that does not shift: Render draws in it as it is.
type plainContext struct{ ContextImpl }

func TestRenderTakesAnyContextAndMovesOnlyAMover(t *testing.T) {
	var log []string
	c := recCanvas{&log}
	var got Context
	w := &recWidget{log: &log, seen: func(ctx Context) { got = ctx }}
	plain := plainContext{NewContext(c, 10, 10, 0, 0)}
	if err := Render(c, color.RGBA{}, &plain, w); err != nil {
		t.Fatal(err)
	}
	if got != Context(&plain) {
		t.Fatalf("root drew in %T, not in the context handed to Render", got)
	}
	mv := &countMover{ContextImpl: NewContext(c, 10, 10, 0, 0)}
	_ = Render(c, color.RGBA{}, mv, w)
	if mv.moves != 1 {
		t.Fatalf("a Mover was moved %d times in one frame, want 1", mv.moves)
	}
	child := ContextImpl{}
	ChildContext(mv, &child, w, 5, 5)
	if mv.moves != 2 {
		t.Fatalf("ChildContext moved a Mover %d times in all, want 2", mv.moves)
	}
}

type countMover struct {
	ContextImpl
	moves int
}

func (m *countMover) Move() { m.moves++ }
