package valuepage_test

import (
	"image/color"
	"strings"
	"testing"

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/draw"
	"github.com/itohio/tinygui/fb"
	"github.com/itohio/tinygui/uitest"
	"github.com/itohio/tinygui/valuepage"
)

func ctxFor(m *fb.Mono, x, y int16) *ui.ContextImpl {
	c := ui.NewContext(m, 128, 64, x, y)
	return &c
}

func mainPage(v *int) *valuepage.Page {
	return valuepage.New(valuepage.Spec{
		Value: func() (int, int) { return *v, 10 },
		Step:  func(d int) bool { *v += d; return true },
		Unit:  "/10",
	})
}

// The page on 128 by 64 is the pedal's MAIN screen: the knob, the number in big
// digits at scale 3, and the unit, as the drawing helpers put them.
func TestMainPageIsTheKnobTheNumberAndTheUnit(t *testing.T) {
	v := 7
	got, want := fb.NewMono(128, 64, fb.Pages), fb.NewMono(128, 64, fb.Pages)
	mainPage(&v).Draw(ctxFor(got, 0, 0))

	draw.Knob(want, fb.Lit, 36, 40, 7, 10)
	draw.Digits5x7.Draw(want, 70, 16, 3, fb.Lit, []byte("7"))
	ui.DrawText(want, ui.DefaultFont, 70, 46, "/10", fb.Lit)
	if string(got.Bytes()) != string(want.Bytes()) {
		t.Fatal("page differs from the helpers' drawing")
	}
	if lit(got) == 0 {
		t.Fatal("nothing drawn")
	}
}

func lit(m *fb.Mono) (n int) {
	for _, b := range m.Bytes() {
		for ; b != 0; b &= b - 1 {
			n++
		}
	}
	return
}

func TestCompactIsTheAutoLayoutOn128x64(t *testing.T) {
	v := 3
	a, b := fb.NewMono(128, 64, fb.Pages), fb.NewMono(128, 64, fb.Pages)
	spec := valuepage.Spec{Value: func() (int, int) { return v, 10 }, ReadOnly: true, Unit: "/10", Label: "LEVEL"}
	valuepage.New(spec).Draw(ctxFor(a, 0, 0))
	spec.Layout = valuepage.Compact
	valuepage.New(spec).Draw(ctxFor(b, 0, 0))
	if string(a.Bytes()) != string(b.Bytes()) {
		t.Fatal("auto layout on 128x64 differs from Compact")
	}
}

// The context's origin moves every part (the burn-in shift).
func TestPageFollowsTheContextOrigin(t *testing.T) {
	v := 4
	got, want := fb.NewMono(128, 64, fb.Pages), fb.NewMono(128, 64, fb.Pages)
	p := valuepage.New(valuepage.Spec{
		Value: func() (int, int) { return v, 10 }, ReadOnly: true, Dial: valuepage.DialPot,
		Label: "RATE", ScaleLo: "0 LOW", ScaleHi: "10 HIGH",
		Header: func() (draw.Bitmap1, string) { return draw.Bitmap1{"##", "##"}, "RATE" },
	})
	p.Draw(ctxFor(got, 3, 2))

	draw.Bitmap1{"##", "##"}.Draw(want, 3, 2, 1, fb.Lit)
	ui.DrawText(want, ui.DefaultFont, 17, 11, "RATE", fb.Lit)
	draw.Pot(want, fb.Lit, 3+36, 2+40, 21, 4, 10)
	draw.Digits5x7.Draw(want, 73, 18, 3, fb.Lit, []byte("4"))
	ui.DrawText(want, ui.DefaultFont, 73, 2+58, "RATE", fb.Lit)
	ui.DrawText(want, ui.DefaultFont, 5, 2+63, "0 LOW", fb.Lit)
	ui.DrawText(want, ui.DefaultFont, 3+128-2-ui.TextWidth(ui.DefaultFont, "10 HIGH"), 2+63, "10 HIGH", fb.Lit)
	if string(got.Bytes()) != string(want.Bytes()) {
		t.Fatal("shifted page differs from the helpers' drawing")
	}
}

func TestMarksShowOnlyWhileOn(t *testing.T) {
	on := false
	v := 1
	p := valuepage.New(valuepage.Spec{
		Value: func() (int, int) { return v, 10 }, ReadOnly: true, Dial: valuepage.DialNone,
		Marks: []valuepage.Mark{{On: func() bool { return on }, Draw: func(c fb.Canvas) { c.Fill(120, 0, 8, 8, fb.Lit) }}},
	})
	off, shown := fb.NewMono(128, 64, fb.Pages), fb.NewMono(128, 64, fb.Pages)
	p.Draw(ctxFor(off, 0, 0))
	on = true
	p.Draw(ctxFor(shown, 0, 0))
	if lit(shown)-lit(off) != 64 || off.Pixel(121, 1) == fb.Lit || shown.Pixel(121, 1) != fb.Lit {
		t.Fatalf("mark: %d vs %d lit", lit(off), lit(shown))
	}
}

func TestInteract(t *testing.T) {
	v := 5
	confirmed := 0
	p := valuepage.New(valuepage.Spec{
		Value: func() (int, int) { return v, 10 }, Step: func(d int) bool { v += d; return true },
		Confirm: func() { confirmed++ },
	})
	if !p.Interact(ui.NEXT) || v != 6 || !p.Interact(ui.PREV) || !p.Interact(ui.PREV) || v != 4 {
		t.Fatalf("NEXT/PREV: v=%d", v)
	}
	if !p.Interact(ui.ENTER) || confirmed != 1 {
		t.Fatal("ENTER did not confirm")
	}
	if p.Interact(ui.UP) {
		t.Fatal("UP handled")
	}
	ro := valuepage.New(valuepage.Spec{Value: func() (int, int) { return 1, 2 }, ReadOnly: true})
	if ro.Interact(ui.NEXT) || ro.Interact(ui.ENTER) {
		t.Fatal("read-only page handled a command")
	}
}

func TestSetupPanics(t *testing.T) {
	val := func() (int, int) { return 0, 1 }
	step := func(int) bool { return false }
	cases := map[string]struct {
		want string
		spec valuepage.Spec
	}{
		"nil Value": {"Value", valuepage.Spec{Step: step}},
		"nil Step":  {"Step", valuepage.Spec{Value: val}},
		"nil On":    {"Mark 1", valuepage.Spec{Value: val, Step: step, Marks: []valuepage.Mark{{On: func() bool { return true }, Draw: func(fb.Canvas) {}}, {Draw: func(fb.Canvas) {}}}}},
		"nil Draw":  {"Mark 0", valuepage.Spec{Value: val, Step: step, Marks: []valuepage.Mark{{On: func() bool { return true }}}}},
	}
	for name, c := range cases {
		func() {
			defer func() {
				if r, _ := recover().(string); !strings.Contains(r, c.want) {
					t.Errorf("%s: panic %q, want text %q", name, r, c.want)
				}
			}()
			valuepage.New(c.spec)
		}()
	}
}

func TestMainPageDrawsWithoutAllocating(t *testing.T) {
	v := 1234 // more than two digits: strconv.Itoa would allocate
	icon := draw.Bitmap1{"#"}
	p := valuepage.New(valuepage.Spec{
		Value: func() (int, int) { return v, 12 }, ReadOnly: true, Unit: "/10", Label: "X", ScaleHi: "HI",
		Header: func() (draw.Bitmap1, string) { return icon, "T" },
		Marks:  []valuepage.Mark{{On: func() bool { return true }, Draw: func(c fb.Canvas) { c.Fill(0, 0, 2, 2, fb.Lit) }}},
		Format: func(dst []byte, v int) []byte { return valuepage.IntFormat(append(dst, '+'), v) },
	})
	uitest.ZeroAllocDraw(t, p, ctxFor(fb.NewMono(128, 64, fb.Pages), 0, 0))
}

func TestFormatIsCutAt16Bytes(t *testing.T) {
	m := fb.NewMono(128, 64, fb.Pages)
	p := valuepage.New(valuepage.Spec{
		Value: func() (int, int) { return 1, 10 }, ReadOnly: true, Dial: valuepage.DialNone,
		Format: func(dst []byte, v int) []byte { return append(dst, strings.Repeat("1", 20)...) },
	})
	p.Draw(ctxFor(m, 0, 0)) // must not panic
	_ = color.RGBA{}
}
