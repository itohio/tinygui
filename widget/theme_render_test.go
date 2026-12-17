package widget

import (
	"crypto/sha256"
	"encoding/hex"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	ui "github.com/itohio/tinygui"
	"tinygo.org/x/tinyfont/proggy"
)

var (
	thFont  = &proggy.TinySZ8pt7b
	thFG    = color.RGBA{230, 230, 230, 255}
	thBG    = color.RGBA{10, 12, 16, 255}
	thTrack = color.RGBA{40, 44, 60, 255}
	thGood  = color.RGBA{80, 200, 120, 255}
	thAcc   = color.RGBA{0, 190, 210, 255}
)

// thScenes draws each widget that took a style struct before the theme, with
// the colours the reference app uses, on a 160x110 canvas.
func thScenes() map[string]*canvas {
	out := map[string]*canvas{}
	scene := func(name string, draw func(c *canvas, ctx ui.Context)) {
		c := newCanvas(160, 110)
		for i := range c.px {
			c.px[i] = thBG
		}
		ctx := ui.NewContext(c, 160, 110, 0, 0)
		draw(c, &ctx)
		out[name] = c
	}
	st := &ui.Theme{Font: thFont, LineH: 12, FG: thFG, BG: thBG, Border: thTrack, Accent: thAcc}

	scene("dialog-modal", func(c *canvas, ctx ui.Context) {
		d := NewDialog(st, "Reset?", []string{"All values return."}, []string{"Yes", "No"}, nil, nil)
		d.sel = 1
		d.Draw(ctx)
	})
	scene("dialog-choice", func(c *canvas, ctx ui.Context) {
		d := NewDialog(st, "Mode", nil, []string{"Slow", "Fast", "Off"}, nil, nil)
		d.sel = 1
		d.Draw(ctx)
	})
	idx := 1
	scene("dropdown-closed", func(c *canvas, ctx ui.Context) {
		NewDropdown(80, st, []string{"x1", "x2", "x4"}, &idx, nil).Draw(ctx)
	})
	scene("dropdown-selected", func(c *canvas, ctx ui.Context) {
		d := NewDropdown(80, st, []string{"x1", "x2", "x4"}, &idx, nil)
		d.SetSelected(true)
		d.Draw(ctx)
	})
	scene("dropdown-list", func(c *canvas, ctx ui.Context) {
		d := NewDropdown(80, st, []string{"x1", "x2", "x4"}, &idx, nil)
		d.list.sel = 2
		d.list.Draw(ctx)
	})
	v := float32(62)
	scene("ring-percent", func(c *canvas, ctx ui.Context) {
		NewRing[float32](40, 40, &v, 0, 100, &ui.Theme{Dim: thTrack, Accent: thAcc, BG: thBG, Font: thFont, FG: thFG}, WithPercentLabel()).Draw(ctx)
	})
	scene("ring-plain", func(c *canvas, ctx ui.Context) {
		NewRing[float32](40, 40, &v, 0, 100, &ui.Theme{Dim: thTrack, Accent: thAcc}, WithCap(RingCapRound)).Draw(ctx)
	})
	scene("statband", func(c *canvas, ctx ui.Context) {
		b := NewStatBand(150, 26, 3, &ui.Theme{BG: thBG, Dim: thTrack, Accent: thAcc, FG: thFG, Ok: thGood, Warn: thAcc, Bad: thFG}, WithBandZone(1))
		for i := range 150 {
			b.Push(float32(i%7)/4-0.7, float32(i%5)/10+0.1, uint8(i/50))
		}
		b.Draw(ctx)
	})
	scene("scope", func(c *canvas, ctx ui.Context) {
		s := NewScope(150, 60, &ui.Theme{BG: thBG, Dim: thTrack, Border: thTrack, Ok: thGood, Accent: thAcc})
		s.Samples = make([]uint16, 150)
		for i := range s.Samples {
			s.Samples[i] = uint16(i * 400 % 65535)
		}
		s.Trigger, s.TrigAt = 30000, 40
		s.Draw(ctx)
	})
	return out
}

func thHash(c *canvas) string {
	h := sha256.New()
	for _, p := range c.px {
		h.Write([]byte{p.R, p.G, p.B, p.A})
	}
	return hex.EncodeToString(h.Sum(nil))[:16]
}

// The widgets that took a style struct draw the same pixels when they take a
// theme: the hashes in testdata/theme-hashes.txt were taken before the change.
// THEME_DUMP=<dir> THEME_PREFIX=<name> also writes PNGs (4x) of the scenes.
func TestThemedWidgetsDrawAsBeforeTheTheme(t *testing.T) {
	got := thScenes()
	if dir := os.Getenv("THEME_DUMP"); dir != "" {
		for name, c := range got {
			img := image.NewRGBA(image.Rect(0, 0, 640, 440))
			for y := 0; y < 440; y++ {
				for x := 0; x < 640; x++ {
					img.SetRGBA(x, y, c.px[(y/4)*160+x/4])
				}
			}
			f, _ := os.Create(filepath.Join(dir, os.Getenv("THEME_PREFIX")+"-"+name+".png"))
			png.Encode(f, img)
			f.Close()
		}
	}
	raw, err := os.ReadFile("testdata/theme-hashes.txt")
	if os.Getenv("THEME_RECORD") != "" {
		var sb strings.Builder
		for _, n := range sortedKeys(got) {
			sb.WriteString(n + " " + thHash(got[n]) + "\n")
		}
		os.MkdirAll("testdata", 0o755)
		os.WriteFile("testdata/theme-hashes.txt", []byte(sb.String()), 0o644)
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{}
	for _, l := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		f := strings.Fields(l)
		want[f[0]] = f[1]
	}
	for _, n := range sortedKeys(got) {
		if h := thHash(got[n]); h != want[n] {
			t.Errorf("%s: pixels %s, before the theme %s", n, h, want[n])
		}
	}
	if len(want) != len(got) {
		t.Errorf("%d scenes, %d recorded", len(got), len(want))
	}
}

func sortedKeys(m map[string]*canvas) []string {
	var k []string
	for n := range m {
		k = append(k, n)
	}
	for i := range k {
		for j := i + 1; j < len(k); j++ {
			if k[j] < k[i] {
				k[i], k[j] = k[j], k[i]
			}
		}
	}
	return k
}

// A theme is shared, not copied: changing it restyles the widgets that hold
// it on their next draw, with no rebuild.
func TestWidgetsFollowTheThemeWhenItChanges(t *testing.T) {
	th := &ui.Theme{Font: thFont, LineH: 12, FG: thFG, BG: thBG, Border: thTrack, Accent: thAcc, Dim: thTrack}
	idx := 0
	d := NewDropdown(80, th, []string{"a", "b"}, &idx, nil)
	d.SetSelected(true)
	draw := func() *canvas {
		c := newCanvas(160, 40)
		ctx := ui.NewContext(c, 160, 40, 0, 0)
		d.Draw(&ctx)
		return c
	}
	if got := draw().at(0, 0); got != thAcc {
		t.Fatalf("selected border %v, want the accent %v", got, thAcc)
	}
	th.Accent = color.RGBA{250, 190, 40, 255}
	if got := draw().at(0, 0); got != th.Accent {
		t.Fatalf("after the theme changed the border is %v, want %v", got, th.Accent)
	}
}

// A disabled dropdown draws in the theme's disabled colours and the navigator
// skips it.
func TestDisabledDropdownIsDimAndSkipped(t *testing.T) {
	th := &ui.Theme{Font: thFont, LineH: 12, FG: thFG, BG: thBG, Border: thTrack, Accent: thAcc, Dim: color.RGBA{90, 95, 110, 255}}
	idx := 0
	d := NewDropdown(80, th, []string{"a", "b"}, &idx, nil)
	if !d.Enabled() {
		t.Fatal("a new dropdown is enabled")
	}
	d.SetEnabled(false)
	c := newCanvas(160, 40)
	ctx := ui.NewContext(c, 160, 40, 0, 0)
	d.SetSelected(true)
	d.Draw(&ctx)
	if got := c.at(0, 0); got != th.Dim {
		t.Fatalf("disabled border %v, want the dim colour %v (selection must not show on a disabled widget)", got, th.Dim)
	}
	if d.Interact(ui.ENTER) {
		t.Fatal("a disabled dropdown handled ENTER")
	}
	var _ ui.EnableState = d
}

// The selected option of a dialog is drawn in the theme's Selected colours: a
// theme that sets only the fill changes the fill and keeps the derived text.
func TestDialogOptionUsesTheThemesSelectedColours(t *testing.T) {
	warn := color.RGBA{250, 190, 40, 255}
	th := &ui.Theme{Font: thFont, LineH: 12, FG: thFG, BG: thBG, Border: thTrack, Accent: thAcc, Selected: ui.Colors{BG: warn}}
	d := NewDialog(th, "T", nil, []string{"Yes", "No"}, nil, nil)
	c := newCanvas(160, 80)
	ctx := ui.NewContext(c, 160, 80, 0, 0)
	d.sel = 0
	d.Draw(&ctx)
	// the first option's box starts at the left pad, below the title and its rule
	x, y := int16(dialogPad+1), int16(dialogPad+th.LineH+3+1)
	if got := c.at(x, y); got != warn {
		t.Fatalf("selected option fill %v, want the theme's Selected.BG %v", got, warn)
	}
	if got := c.at(int16(dialogPad+40), y); got == thAcc {
		t.Fatalf("the option's fill is the accent %v: the theme's Selected.BG was ignored", got)
	}
}

// StatBand blends its band colours when it is built; Restyle blends them again
// after the theme's Ok, Warn, Bad, Dim or BG changed, without allocating.
func TestStatBandRestyleFollowsTheTheme(t *testing.T) {
	th := *sbStyle
	b := NewStatBand(8, 21, 10, &th, WithBandAlpha(128))
	fill(b, 0, 2, 0)
	before := column(drawBand(b), 0)
	th.Ok = color.RGBA{250, 10, 10, 255}
	b.Restyle()
	after := column(drawBand(b), 0)
	if before[9] == after[9] || after[9] != blended(th.BG, th.Ok) {
		t.Fatalf("band row %v before, %v after; want the new Ok blended over BG %v", before[9], after[9], blended(th.BG, th.Ok))
	}
	if n := testing.AllocsPerRun(20, b.Restyle); n != 0 {
		t.Fatalf("Restyle allocates %v times", n)
	}
}
