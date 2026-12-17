package draw

import (
	"image/color"
	"math/rand/v2"
	"testing"

	"github.com/itohio/tinygui/fb"
	"tinygo.org/x/tinyfont"
)

var (
	lit  = fb.Lit
	dark = fb.Dark
)

var icons = []Bitmap1{
	{"#.#", ".#.", "#.#"},
	{"..........#", ".#...#...#.", "....###....", "#####.#####"},
	{"#", "", "##"},
	{},
	{"...#.......", "#..#.#..#..", "#.##.#..#.#", "####.##.###"},
}

// op is one drawing, given the canvas, an rng for its arguments and the
// reference frame to draw the pedal's original into (nil when only package draw
// is exercised). A helper draws into both with the same arguments.
type op struct {
	name string
	run  func(m fb.Canvas, r *refFrame, rng *rand.Rand)
}

func pick(rng *rand.Rand, lo, hi int) int16 { return int16(lo + rng.IntN(hi-lo+1)) }

var ops = []op{
	{"Outline", func(m fb.Canvas, r *refFrame, rng *rand.Rand) {
		x, y, w, h := pick(rng, -10, 140), pick(rng, -10, 74), pick(rng, 0, 60), pick(rng, 0, 60)
		Outline(m, x, y, w, h, lit)
		if r != nil {
			refBox(r, x, y, w, h)
		}
	}},
	{"Invert", func(m fb.Canvas, r *refFrame, rng *rand.Rand) {
		x, y, w, h := pick(rng, -10, 140), pick(rng, -10, 74), pick(rng, 0, 60), pick(rng, 0, 40)
		Invert(m, x, y, w, h)
		if r != nil {
			refInvert(r, x, y, w, h)
		}
	}},
	{"Bitmap1 scale 1", func(m fb.Canvas, r *refFrame, rng *rand.Rand) {
		i, x, y := rng.IntN(len(icons)), pick(rng, -12, 135), pick(rng, -12, 70)
		icons[i].Draw(m, x, y, 1, lit)
		if r != nil {
			refBitmap(r, x, y, icons[i])
		}
	}},
	{"Bitmap1 scale 3", func(m fb.Canvas, r *refFrame, rng *rand.Rand) {
		i, x, y := rng.IntN(len(icons)), pick(rng, -30, 135), pick(rng, -30, 70)
		icons[i].Draw(m, x, y, 3, lit)
		if r != nil {
			refBitmap2x(r, x, y, icons[i])
		}
	}},
	{"Scrollbar", func(m fb.Canvas, r *refFrame, rng *rand.Rand) {
		rows := 1 + rng.IntN(8)
		total := 1 + rng.IntN(20)
		top := 0
		if total > rows {
			top = rng.IntN(total - rows + 1)
		}
		Scrollbar(m, ScrollbarStyle{X: 125, Height: 64}, lit, total, top, rows)
		if r != nil {
			refScrollbar(r, total, top, rows)
		}
	}},
	{"Knob", func(m fb.Canvas, r *refFrame, rng *rand.Rand) {
		cx, cy := pick(rng, 0, 127), pick(rng, 5, 60)
		top := 1 + rng.IntN(14)
		value := rng.IntN(top + 1)
		Knob(m, lit, cx, cy, value, top)
		if r != nil {
			refKnob(r, cx, cy, value, top)
		}
	}},
	{"Pot", func(m fb.Canvas, r *refFrame, rng *rand.Rand) {
		cx, cy, rad := pick(rng, 0, 127), pick(rng, 0, 63), pick(rng, 2, 24)
		top := rng.IntN(102) - 1
		value := rng.IntN(top+7) - 3
		Pot(m, lit, cx, cy, rad, value, top)
		if r != nil {
			refPot(r, cx, cy, rad, value, top)
		}
	}},
	{"BlockFont digits", func(m fb.Canvas, r *refFrame, rng *rand.Rand) {
		const chars = "0123456789.x"
		n := rng.IntN(7)
		s := make([]byte, n)
		for i := range s {
			s[i] = chars[rng.IntN(len(chars))]
		}
		x, y := pick(rng, -20, 120), pick(rng, -22, 60)
		end := Digits5x7.Draw(m, x, y, 3, lit, s)
		if want := Digits5x7.Width(3, s); end != x+want {
			panic("Width disagrees with Draw")
		}
		if r != nil {
			if want := refBigText(r, x, y, string(s)); end != want {
				panic("BlockFont.Draw returned a different x than bigText")
			}
		}
	}},
	{"Plot", func(m fb.Canvas, r *refFrame, rng *rand.Rand) {
		tr := make([]int16, rng.IntN(150))
		for i := range tr {
			tr[i] = int16(rng.IntN(65536) - 32768)
		}
		rc := Rect{X: int(pick(rng, -5, 100)), Y: int(pick(rng, -5, 50)), W: int(pick(rng, -2, 128)), H: int(pick(rng, -2, 60))}
		g := rng.IntN(9)
		Plot(m, lit, rc, tr, g)
		if r != nil {
			refPlot(func(x, y int) { r.SetPixel(int16(x), int16(y), refOn) }, refRect(rc), tr, g)
		}
	}},
}

// scatter puts the same random lit pixels and blocks on both frames first, so
// that Invert has something to read and every helper meets a non-empty frame.
func scatter(m fb.Canvas, r *refFrame, rng *rand.Rand) {
	for range 40 {
		x, y, w, h := pick(rng, 0, 127), pick(rng, 0, 63), pick(rng, 1, 12), pick(rng, 1, 6)
		m.Fill(x, y, w, h, lit)
		if r != nil {
			r.Fill(x, y, w, h, true)
		}
	}
}

// Each helper draws the same bytes as the pedal's original (or EasyRobot's scope.Plot) on a
// mono frame, over 200 random argument sets each.
func TestHelpersMatchTheOriginalsByteForByte(t *testing.T) {
	for _, o := range ops {
		t.Run(o.name, func(t *testing.T) {
			rng := rand.New(rand.NewPCG(7, 11))
			for i := range 200 {
				m, r := fb.NewMono(refW, refH, fb.Pages), &refFrame{}
				scatter(m, r, rng)
				o.run(m, r, rng)
				if string(m.Bytes()) != string(r.buf[:]) {
					t.Fatalf("argument set %d: package draw and the original differ", i)
				}
			}
		})
	}
}

func litAt(c color.RGBA) bool { return c.R >= 128 }

func drawAllOn(m fb.Canvas, seed uint64) {
	rng := rand.New(rand.NewPCG(seed, 3))
	scatter(m, nil, rng)
	for _, o := range ops {
		for range 3 {
			o.run(m, nil, rng)
		}
	}
}

// The same drawing on a mono frame and on an RGB565 frame lights the same pixels.
func TestMonoAndRGB565LightTheSamePixels(t *testing.T) {
	for seed := uint64(1); seed <= 20; seed++ {
		mono := fb.NewMono(refW, refH, fb.Pages)
		rgb := fb.NewRGB565(refW, refH, make([]uint16, refW*refH), nil)
		drawAllOn(mono, seed)
		drawAllOn(rgb, seed)
		for y := int16(0); y < refH; y++ {
			for x := int16(0); x < refW; x++ {
				if litAt(mono.Pixel(x, y)) != litAt(rgb.Pixel(x, y)) {
					t.Fatalf("seed %d: pixel %d,%d is %v on mono and %v on RGB565", seed, x, y, mono.Pixel(x, y), rgb.Pixel(x, y))
				}
			}
		}
	}
}

// Drawing the page once per band of an RGB565 frame gives the pixels of a full
// frame, including helpers that skip rows outside the band and shapes that
// straddle a band edge.
func TestBandedRGB565MatchesTheFullFrame(t *testing.T) {
	const bandH = 20 // 3.2 bands of 64 rows: the last one partial
	for seed := uint64(1); seed <= 10; seed++ {
		full := fb.NewRGB565(refW, refH, make([]uint16, refW*refH), nil)
		drawAllOn(full, seed)
		band := fb.NewRGB565Band(refW, refH, bandH, make([]uint16, refW*bandH), nil)
		for y0 := int16(0); y0 < refH; y0 += bandH {
			band.SetY0(y0)
			band.FillScreen(dark)
			drawAllOn(band, seed)
			rows := min(bandH, refH-int(y0))
			for y := 0; y < rows; y++ {
				for x := 0; x < refW; x++ {
					got, want := band.Pix[y*refW+x], full.Pix[(int(y0)+y)*refW+x]
					if got != want {
						t.Fatalf("seed %d: pixel %d,%d: banded %#04x, full %#04x", seed, x, int(y0)+y, got, want)
					}
				}
			}
		}
	}
}

// pageSink collects the pages PaintPages writes, as one frame.
type pageSink struct{ frame []byte }

func (p *pageSink) WritePage(page int, data []byte) error {
	copy(p.frame[page*len(data):], data)
	return nil
}

// Drawing once per 8-row page of a banded one-page Mono (an SSD1306 with no
// frame buffer) gives the bytes of a full frame, including helpers that skip rows
// outside the band and shapes that straddle a page edge.
func TestBandedMonoMatchesTheFullFrame(t *testing.T) {
	for seed := uint64(1); seed <= 10; seed++ {
		full := fb.NewMono(refW, refH, fb.Pages)
		drawAllOn(full, seed)
		sink := &pageSink{frame: make([]byte, len(full.Bytes()))}
		scratch := fb.NewMono(refW, refH, fb.Pages, fb.WithBand(0, 8))
		if err := fb.PaintPages(sink, scratch, refW, refH, func(c fb.Canvas) { drawAllOn(c, seed) }); err != nil {
			t.Fatal(err)
		}
		if string(sink.frame) != string(full.Bytes()) {
			t.Fatalf("seed %d: pages differ from the full frame", seed)
		}
	}
}

func TestInvertTwiceRestoresAndClipsToTheDisplay(t *testing.T) {
	m := fb.NewMono(refW, refH, fb.Pages)
	rng := rand.New(rand.NewPCG(5, 5))
	scatter(m, nil, rng)
	before := string(m.Bytes())
	Invert(m, -20, -20, 400, 300) // far past every edge
	if string(m.Bytes()) == before {
		t.Fatal("Invert changed nothing")
	}
	Invert(m, -20, -20, 400, 300)
	if string(m.Bytes()) != before {
		t.Fatal("Invert twice did not restore the frame")
	}
	Invert(m, 0, 0, 0, 0)
	Invert(m, 5, 5, -3, 4) // empty: no panic, no change
	if string(m.Bytes()) != before {
		t.Fatal("an empty Invert changed the frame")
	}
}

func TestPotAndScrollbarDrawNothingWhenThereIsNothingToShow(t *testing.T) {
	m := fb.NewMono(refW, refH, fb.Pages)
	Pot(m, lit, 30, 30, 20, 3, 0)
	Pot(m, lit, 30, 30, 2, 3, 10)
	Scrollbar(m, ScrollbarStyle{X: 125, Height: 64}, lit, 5, 0, 5)
	for _, b := range m.Bytes() {
		if b != 0 {
			t.Fatal("a helper drew where it must draw nothing")
		}
	}
}

// The scaled displayer gives EasyRobot's blockDisplay and tinytufty2040's scaleDisplay.
func TestScaledMatchesBothOriginals(t *testing.T) {
	for _, r := range "AaB0g!" {
		for _, k := range []int16{1, 2, 3} {
			ox, oy := int16(7), int16(11)
			g := tinyfont.TomThumb.GetGlyph(r)
			mine := fb.NewRGB565(refW, refH, make([]uint16, refW*refH), nil)
			g.Draw(&Scaled{D: mine, OX: ox, OY: oy, K: k}, 0, 0, lit)

			tufty := fb.NewRGB565(refW, refH, make([]uint16, refW*refH), nil)
			g.Draw(&refScale{d: tufty, ox: ox, oy: oy, scale: k}, 0, 0, lit)
			if string(pixBytes(mine)) != string(pixBytes(tufty)) {
				t.Fatalf("%q at scale %d: differs from scaleDisplay", r, k)
			}

			easy := fb.NewRGB565(refW, refH, make([]uint16, refW*refH), nil)
			g.Draw(&refBlock{d: easy, size: easy.Size, ox: ox, oy: oy, k: k}, ox, oy, lit)
			if string(pixBytes(mine)) != string(pixBytes(easy)) {
				t.Fatalf("%q at scale %d: differs from blockDisplay", r, k)
			}
			if w, h := (&Scaled{D: mine}).Size(); w != refW || h != refH {
				t.Fatalf("Size %d,%d, want the display's", w, h)
			}
		}
	}
}

func pixBytes(f *fb.RGB565) []byte {
	b := make([]byte, 0, len(f.Pix)*2)
	for _, p := range f.Pix {
		b = append(b, byte(p), byte(p>>8))
	}
	return b
}

func TestBlockFontSkipsUnknownRunesWithoutAdvance(t *testing.T) {
	m := fb.NewMono(refW, refH, fb.Pages)
	if x := Digits5x7.Draw(m, 4, 4, 2, lit, []byte("a?")); x != 4 {
		t.Fatalf("unknown runes advanced x to %d, want 4", x)
	}
	f := &BlockFont{Glyphs: map[rune]Glyph{'a': {Rows: []string{"#.", ".#"}, Advance: 3}}}
	if x := f.Draw(m, 0, 0, 2, lit, []byte("aa")); x != 12 {
		t.Fatalf("two glyphs of advance 3 at scale 2 ended at %d, want 12", x)
	}
	if !litAt(m.Pixel(0, 0)) || !litAt(m.Pixel(3, 3)) || litAt(m.Pixel(2, 0)) || !litAt(m.Pixel(6, 0)) {
		t.Fatal("block font art misplaced")
	}
}

// The frame path allocates nothing: every helper, on a mono frame and on an RGB565 frame.
func TestHelpersZeroAlloc(t *testing.T) {
	trace := make([]int16, 100)
	for i := range trace {
		trace[i] = int16(i * 300)
	}
	text := []byte("12.5")
	scaled := &Scaled{K: 3, OX: 3, OY: 3}
	glyph := tinyfont.TomThumb.GetGlyph('A')
	for name, m := range map[string]fb.Canvas{
		"mono":   fb.NewMono(refW, refH, fb.Pages),
		"rgb565": fb.NewRGB565(refW, refH, make([]uint16, refW*refH), nil),
	} {
		scaled.D = m
		for hname, fn := range map[string]func(){
			"Outline":   func() { Outline(m, 3, 3, 40, 20, lit) },
			"Invert":    func() { Invert(m, 3, 3, 40, 20) },
			"Bitmap1":   func() { icons[1].Draw(m, 5, 5, 3, lit) },
			"Scrollbar": func() { Scrollbar(m, ScrollbarStyle{X: 125, Height: 64}, lit, 12, 3, 5) },
			"Knob":      func() { Knob(m, lit, 36, 40, 7, 10) },
			"Pot":       func() { Pot(m, lit, 24, 38, 21, 40, 100) },
			"BlockFont": func() { Digits5x7.Draw(m, 2, 2, 3, lit, text) },
			"Plot":      func() { Plot(m, lit, Rect{0, 0, 100, 40}, trace, 3) },
			"Scaled":    func() { glyph.Draw(scaled, 0, 0, lit) },
		} {
			if n := testing.AllocsPerRun(20, fn); n != 0 {
				t.Errorf("%s on %s allocates %v times per call, want 0", hname, name, n)
			}
		}
	}
}
