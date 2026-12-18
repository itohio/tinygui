package widget

import (
	"math"
	"strings"
	"testing"

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/uitest"
)

func put(f Format, buf int, v int32) string {
	b := make([]byte, buf)
	n := f.Put(b, v)
	return string(b[:n])
}

func TestFormatPut(t *testing.T) {
	for _, c := range []struct {
		name string
		f    Format
		v    int32
		want string
	}{
		{"zero", Format{}, 0, "0"},
		{"integer", Format{}, 42, "42"},
		{"negative", Format{}, -42, "-42"},
		{"fixed point", Format{Decimals: 3}, 123456, "123.456"},
		{"fraction only keeps the leading zero", Format{Decimals: 2}, 5, "0.05"},
		{"negative fraction", Format{Decimals: 2}, -5, "-0.05"},
		{"zero with decimals", Format{Decimals: 2}, 0, "0.00"},
		{"largest", Format{}, math.MaxInt32, "2147483647"},
		{"smallest", Format{}, math.MinInt32, "-2147483648"},
		{"smallest, 9 decimals", Format{Decimals: 9}, math.MinInt32, "-2.147483648"},
		{"more than 9 decimals is 9", Format{Decimals: 30}, 1, "0.000000001"},
		{"plus on positive", Format{Plus: true}, 7, "+7"},
		{"plus on zero", Format{Plus: true}, 0, "+0"},
		{"plus keeps minus", Format{Plus: true}, -7, "-7"},
		{"unit", Format{Decimals: 1, Suffix: " C"}, -123, "-12.3 C"},
		{"prefix", Format{Prefix: "T="}, 9, "T=9"},
		{"width pads the number, not the prefix", Format{Prefix: "T=", Width: 5, Suffix: "C"}, -15, "T=  -15C"},
		{"width shorter than the number does nothing", Format{Width: 2}, 12345, "12345"},
	} {
		if got := put(c.f, 32, c.v); got != c.want {
			t.Errorf("%s: got %q want %q", c.name, got, c.want)
		}
	}
}

func TestFormatPutOverflowIsAllHashes(t *testing.T) {
	// "123456" does not fit in 4: the whole buffer is the mark, never a cut number
	if got := put(Format{}, 4, 123456); got != "####" {
		t.Errorf("got %q", got)
	}
	// exactly full is not an overflow
	if got := put(Format{}, 5, 12345); got != "12345" {
		t.Errorf("exact fit: got %q", got)
	}
	// a suffix that does not fit overflows too
	if got := put(Format{Suffix: "mV"}, 4, 123); got != "####" {
		t.Errorf("suffix: got %q", got)
	}
	// an empty buffer writes nothing and does not panic
	if n := (&Format{}).Put(nil, 5); n != 0 {
		t.Errorf("empty buffer: n=%d", n)
	}
}

func TestValueLabelDefaultBufferFitsTheWorstCase(t *testing.T) {
	f := Format{Prefix: "Temp: ", Suffix: " degrees", Decimals: 9, Plus: true, Width: 16}
	l := NewValueLabel(nil, 120, 12, f, func() int32 { return math.MinInt32 })
	got := put(f, len(l.buf), math.MinInt32)
	if strings.Contains(got, "#") {
		t.Errorf("default buffer overflowed: %q (%d bytes)", got, len(l.buf))
	}
}

func drawn(l ui.Widget, w, h int16) *canvas {
	c := newCanvas(w, h)
	ctx := ui.NewContext(c, uint16(w), uint16(h), 0, 0)
	l.Draw(&ctx)
	return c
}

func TestValueLabelDrawsTheFormattedText(t *testing.T) {
	th := &ui.Theme{Font: ui.DefaultFont, LineH: 12, FG: lit, BG: back, Border: lit, Accent: lit}
	v := int32(-1234)
	f := Format{Decimals: 1, Suffix: " C"}
	l := NewValueLabel(th, 80, 12, f, func() int32 { return v })
	got := drawn(l, 80, 12)

	want := newCanvas(80, 12)
	ui.DrawText(want, th.Font, 0, 12-3, "-123.4 C", th.FG)
	for i := range got.px {
		if got.px[i] != want.px[i] {
			t.Fatalf("pixel %d differs from DrawText of %q", i, "-123.4 C")
		}
	}

	// the value is read at every draw
	v = 5
	got = drawn(l, 80, 12)
	want = newCanvas(80, 12)
	ui.DrawText(want, th.Font, 0, 12-3, "0.5 C", th.FG)
	for i := range got.px {
		if got.px[i] != want.px[i] {
			t.Fatalf("after the value changed, pixel %d differs from %q", i, "0.5 C")
		}
	}
}

func TestValueLabelSelectedUsesTheThemesSelectedColours(t *testing.T) {
	th := &ui.Theme{Font: ui.DefaultFont, LineH: 12, FG: lit, BG: back, Border: lit, Accent: dim}
	l := NewValueLabel(th, 40, 12, Format{}, func() int32 { return 1 })
	l.SetSelected(true)
	c := drawn(l, 40, 12)
	if got := c.at(39, 0); got != dim { // an Accent fill behind the text
		t.Errorf("selected background %v, want %v", got, dim)
	}
}

func TestValueLabelDrawAllocatesNothing(t *testing.T) {
	th := &ui.Theme{Font: ui.DefaultFont, LineH: 12, FG: lit, BG: back, Border: lit, Accent: lit}
	n := int32(0)
	l := NewValueLabel(th, 80, 12, Format{Decimals: 2, Suffix: " V", Plus: true}, func() int32 { n += 7; return n - 500 })
	c := newCanvas(80, 12)
	ctx := ui.NewContext(c, 80, 12, 0, 0)
	uitest.ZeroAllocDraw(t, l, &ctx)
}

func TestFitValueLabelIsAsWideAsItsText(t *testing.T) {
	th := ui.DefaultTheme
	v := int32(100)
	l := NewFitValueLabel(th, Format{Decimals: 3, Prefix: " ["}, func() int32 { return v })
	w, h := l.Size()
	if want := uint16(ui.TextWidth(th.Font, " [0.100")); w != want || h != uint16(th.LineH) {
		t.Fatalf("size %d x %d, want %d x %d", w, h, want, th.LineH)
	}
	v = 99999
	if w2, _ := l.Size(); w2 != uint16(ui.TextWidth(th.Font, " [99.999")) || w2 <= w {
		t.Fatalf("size did not follow the value: %d then %d", w, w2)
	}
	// a label with a fixed size keeps it, and its Hint is what its text needs
	f := NewValueLabel(th, 90, 11, Format{Decimals: 3}, func() int32 { return 5 })
	if fw, fh := f.Size(); fw != 90 || fh != 11 {
		t.Fatalf("fixed label resized to %d x %d", fw, fh)
	}
	if hw, _ := ui.Hint(f); hw != uint16(ui.TextWidth(th.Font, "0.005")) {
		t.Fatalf("hint %d", hw)
	}
}

// A selected fit label draws its selection box as wide as its text, and reads
// and formats its value once per draw (the box is measured from the text that
// was just formatted, not by asking for the value again).
func TestSelectedFitLabelFillsItsTextAndFormatsOnce(t *testing.T) {
	th := ui.DefaultTheme
	calls := 0
	l := NewFitValueLabel(th, Format{Decimals: 1, Suffix: " C"}, func() int32 { calls++; return 231 })
	l.SetSelected(true)
	c := newCanvas(80, 16)
	ctx := ui.NewContext(c, 80, 16, 0, 0)
	calls = 0
	l.Draw(&ctx)
	if calls != 1 {
		t.Fatalf("one draw read the value %d times, want 1", calls)
	}
	w := int16(ui.TextWidth(th.Font, "23.1 C"))
	bg := th.Colors(ui.StateSelected).BG
	inside, past := false, false
	for y := 0; y < int(th.LineH); y++ {
		inside = inside || c.px[y*80+int(w)-1] == bg
		past = past || c.px[y*80+int(w)] == bg
	}
	if !inside || past {
		t.Fatalf("selection box is not exactly the text width %d (last column filled %v, next column filled %v)", w, inside, past)
	}
}
