package draw

import (
	"bytes"
	"testing"

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/fb"
	"tinygo.org/x/drivers"
	"tinygo.org/x/tinyfont"
	"tinygo.org/x/tinyfont/proggy"
)

const sfText = "Hi, Gq 09"

// byHand draws s with f's glyphs through a Scaled, advancing by the scaled advance:
// the drawing a ScaledFont has to equal.
func byHand(m fb.Canvas, f tinyfont.Fonter, k, x, y int16, s string) {
	for _, r := range s {
		g := f.GetGlyph(r)
		sc := Scaled{D: m, OX: x, OY: y, K: k}
		g.Draw(&sc, 0, 0, fb.Lit)
		x += int16(g.Info().XAdvance) * k
	}
}

func TestScaledFontDrawsLikeTheGlyphsThroughScaled(t *testing.T) {
	for _, base := range []tinyfont.Fonter{&proggy.TinySZ8pt7b, &tinyfont.TomThumb} {
		for _, k := range []int16{1, 2, 3} {
			got, want := fb.NewMono(64, 64, fb.Pages), fb.NewMono(64, 64, fb.Pages)
			ui.DrawText(got, NewScaledFont(base, k), 2, 20, sfText, fb.Lit)
			byHand(want, base, k, 2, 20, sfText)
			if !bytes.Equal(got.Bytes(), want.Bytes()) {
				t.Fatalf("k=%d: scaled font and glyphs through Scaled differ", k)
			}
			if k > 1 && bytes.Equal(got.Bytes(), make([]byte, len(got.Bytes()))) {
				t.Fatalf("k=%d: nothing drawn", k)
			}
		}
	}
}

func TestScaledFontAtOneIsTheFont(t *testing.T) {
	base := &proggy.TinySZ8pt7b
	got, want := fb.NewMono(64, 32, fb.Pages), fb.NewMono(64, 32, fb.Pages)
	ui.DrawText(got, NewScaledFont(base, 1), 2, 12, sfText, fb.Lit)
	ui.DrawText(want, base, 2, 12, sfText, fb.Lit)
	if !bytes.Equal(got.Bytes(), want.Bytes()) {
		t.Fatal("K=1 differs from the unscaled font")
	}
}

func TestScaledFontMetricsScale(t *testing.T) {
	base := &proggy.TinySZ8pt7b
	f := NewScaledFont(base, 3)
	if f.GetYAdvance() != 3*base.GetYAdvance() {
		t.Fatalf("y advance %d", f.GetYAdvance())
	}
	if w, b := ui.TextWidth(f, sfText), ui.TextWidth(base, sfText); w != 3*b {
		t.Fatalf("width %d, want %d", w, 3*b)
	}
}

// plain hides every method but the Displayer's, as a driver does that is not an fb.Canvas.
type plain struct{ drivers.Displayer }

func TestScaledFontOnAPlainDisplayer(t *testing.T) {
	base := &proggy.TinySZ8pt7b
	got, want := fb.NewMono(64, 64, fb.Pages), fb.NewMono(64, 64, fb.Pages)
	ui.DrawText(plain{got}, NewScaledFont(base, 2), 2, 20, sfText, fb.Lit)
	byHand(want, base, 2, 2, 20, sfText)
	if !bytes.Equal(got.Bytes(), want.Bytes()) {
		t.Fatal("a displayer that is not a Canvas draws differently")
	}
}

func TestScaledFontDoesNotAllocateWhenDrawing(t *testing.T) {
	m := fb.NewMono(64, 64, fb.Pages)
	f := NewScaledFont(&proggy.TinySZ8pt7b, 2)
	var p drivers.Displayer = plain{m}
	if n := testing.AllocsPerRun(20, func() {
		ui.DrawText(m, f, 2, 20, sfText, fb.Lit)
		ui.DrawText(p, f, 2, 20, sfText, fb.Lit)
	}); n > 0 {
		t.Fatalf("%.0f allocations", n)
	}
}

func TestScaledFontRefusesAScaleBelowOne(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("no panic")
		}
	}()
	NewScaledFont(&tinyfont.TomThumb, 0)
}
