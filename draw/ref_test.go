package draw

// The originals this package replaces, copied into the test unchanged (names and
// the frame type apart) so that a test can draw the same arguments through the
// original and through package draw and compare the bytes. Sources:
//   lofi-pedal internal/ctl/draw.go:19-44, :79-109, :335-343; draw_tree.go:14-67;
//   internal/ui/pot.go; EasyRobot x/devices/scope/plot.go:11-36 and
//   drivers/panel/demo/text.go:9-23; tinytufty2040 app/theme.go:65-103.

import (
	"image/color"
	"math"

	"tinygo.org/x/drivers"
)

const refW, refH = 128, 64

// refFrame is the pedal's ui.Frame: 128x64 one bit, the SSD1306 page layout.
type refFrame struct{ buf [refW * refH / 8]byte }

func (f *refFrame) Size() (int16, int16) { return refW, refH }
func (f *refFrame) Display() error       { return nil }
func (f *refFrame) set(x, y int, lit bool) {
	i, bit := (y/8)*refW+x, byte(1)<<(y%8)
	if lit {
		f.buf[i] |= bit
	} else {
		f.buf[i] &^= bit
	}
}
func (f *refFrame) SetPixel(x, y int16, c color.RGBA) {
	if x < 0 || y < 0 || x >= refW || y >= refH {
		return
	}
	f.set(int(x), int(y), c.R >= 128)
}
func (f *refFrame) Pixel(x, y int) bool { return f.buf[(y/8)*refW+x]>>(y%8)&1 != 0 }
func (f *refFrame) Fill(x, y, w, h int16, lit bool) {
	x0, y0, x1, y1 := int(max(x, 0)), int(max(y, 0)), int(min(x+w, refW)), int(min(y+h, refH))
	for j := y0; j < y1; j++ {
		for i := x0; i < x1; i++ {
			f.set(i, j, lit)
		}
	}
}

var refOn = color.RGBA{R: 255, G: 255, B: 255, A: 255}

func refPix(f *refFrame, x, y int16) { f.Fill(x, y, 1, 1, true) }
func refBox(f *refFrame, x, y, w, h int16) {
	f.Fill(x, y, w, 1, true)
	f.Fill(x, y+h-1, w, 1, true)
	f.Fill(x, y, 1, h, true)
	f.Fill(x+w-1, y, 1, h, true)
}
func refInvert(f *refFrame, x, y, w, h int16) {
	for j := y; j < y+h; j++ {
		for i := x; i < x+w; i++ {
			if i >= 0 && j >= 0 && i < refW && j < refH {
				f.Fill(i, j, 1, 1, !f.Pixel(int(i), int(j)))
			}
		}
	}
}
func refBitmap(f *refFrame, x, y int16, rows []string) {
	for j, r := range rows {
		for i := 0; i < len(r); i++ {
			if r[i] == '#' {
				refPix(f, x+int16(i), y+int16(j))
			}
		}
	}
}
func refBitmap2x(f *refFrame, x, y int16, rows []string) {
	for j, r := range rows {
		for i := 0; i < len(r); i++ {
			if r[i] == '#' {
				f.Fill(x+int16(i)*3, y+int16(j)*3, 3, 3, true)
			}
		}
	}
}

var refDigits = map[rune][7]string{
	'0': {".###.", "#...#", "#..##", "#.#.#", "##..#", "#...#", ".###."}, '1': {"..#..", ".##..", "..#..", "..#..", "..#..", "..#..", ".###."},
	'2': {".###.", "#...#", "....#", "...#.", "..#..", ".#...", "#####"}, '3': {".###.", "#...#", "....#", "..##.", "....#", "#...#", ".###."},
	'4': {"...#.", "..##.", ".#.#.", "#..#.", "#####", "...#.", "...#."}, '5': {"#####", "#....", "####.", "....#", "....#", "#...#", ".###."},
	'6': {".###.", "#....", "#....", "####.", "#...#", "#...#", ".###."}, '7': {"#####", "....#", "...#.", "..#..", ".#...", ".#...", ".#..."},
	'8': {".###.", "#...#", "#...#", ".###.", "#...#", "#...#", ".###."}, '9': {".###.", "#...#", "#...#", ".####", "....#", "....#", ".###."},
}

func refBigText(f *refFrame, x, y int16, s string) int16 {
	for _, c := range s {
		if c == '.' {
			f.Fill(x+2, y+18, 3, 3, true)
			x += 8
			continue
		}
		g, ok := refDigits[c]
		if !ok {
			continue
		}
		for j, r := range g {
			for i := 0; i < 5; i++ {
				if r[i] == '#' {
					f.Fill(x+int16(i)*3, y+int16(j)*3, 3, 3, true)
				}
			}
		}
		x += 18
	}
	return x
}

func refKnob(f *refFrame, cx, cy int16, value, top int) {
	const r = 17
	for a := 0; a < 360; a += 3 {
		s, c := math.Sincos(float64(a) * math.Pi / 180)
		refPix(f, cx+int16(math.Round(c*r)), cy+int16(math.Round(s*r)))
	}
	for k := range 11 {
		s, c := math.Sincos((135 + 270*float64(k)/10) * math.Pi / 180)
		r1 := 22.0
		if k%5 == 0 {
			r1 = 20
		}
		for d := r1; d <= 25; d++ {
			refPix(f, cx+int16(math.Round(c*d)), cy+int16(math.Round(s*d)))
		}
	}
	base := min(top, 10)
	ang := 135 + 270*float64(value)/float64(max(base, 1))
	if value > base {
		ang = 405 + 12*float64(value-base)
		for k := 1; k <= top-base; k++ {
			s, c := math.Sincos((405 + 12*float64(k)) * math.Pi / 180)
			for d := 20.0; d <= 23; d++ {
				refPix(f, cx+int16(math.Round(c*d)), cy+int16(math.Round(s*d)))
			}
		}
	}
	s, c := math.Sincos(ang * math.Pi / 180)
	for d := 2.0; d <= 15; d += 0.5 {
		x, y := cx+int16(math.Round(c*d)), cy+int16(math.Round(s*d))
		refPix(f, x, y)
		refPix(f, x+1, y)
	}
	refPix(f, cx, cy)
}

func refScrollbar(f *refFrame, total, top, rows int) {
	if total <= rows {
		return
	}
	y0, y1 := int16(top*refH/total), int16((top+rows)*refH/total)
	for y := range int16(refH) {
		if y >= y0 && y < y1 {
			f.Fill(125, y, 3, 1, true)
		} else if y%2 == 0 {
			refPix(f, 126, y)
		}
	}
}

func refPot(f *refFrame, cx, cy, r int16, value, top int) {
	const (
		potStart = 135 * math.Pi / 180
		potSweep = 270 * math.Pi / 180
	)
	if top <= 0 || r < 3 {
		return
	}
	value = min(max(value, 0), top)
	end := potStart + potSweep*float64(value)/float64(top)
	steps := int(float64(r) * potSweep)
	for k := 0; k <= steps; k++ {
		a := potStart + potSweep*float64(k)/float64(steps)
		s, c := math.Sincos(a)
		x, y := cx+int16(math.Round(c*float64(r))), cy+int16(math.Round(s*float64(r)))
		switch {
		case a <= end:
			f.SetPixel(x, y, refOn)
			x2, y2 := cx+int16(math.Round(c*float64(r-1))), cy+int16(math.Round(s*float64(r-1)))
			f.SetPixel(x2, y2, refOn)
		case k%3 == 0:
			f.SetPixel(x, y, refOn)
		}
	}
	s, c := math.Sincos(end)
	pr := float64(r - 3)
	for k := int16(0); k <= int16(pr); k++ {
		f.SetPixel(cx+int16(math.Round(c*float64(k))), cy+int16(math.Round(s*float64(k))), refOn)
	}
	f.Fill(cx-1, cy-1, 3, 3, true)
}

// EasyRobot's scope.Plot, with the frame's SetPixel(x, y int, on bool) as a closure.
type refRect struct{ X, Y, W, H int }

func refPlot(set func(x, y int), r refRect, trace []int16, g int) {
	n := min(len(trace), r.W)
	if n <= 0 || r.H <= 0 {
		return
	}
	top, bottom := r.Y, r.Y+r.H-1
	mid, half := (top+bottom)/2, (bottom-top)/2
	row := func(v int) int {
		return min(max(mid-v*g*half/32768, top), bottom)
	}
	for x := 0; x < n; x += 4 {
		set(r.X+x, mid)
	}
	prev := row(int(trace[0]))
	for x, v := range trace[:n] {
		yy := row(int(v))
		for y := min(prev, yy); y <= max(prev, yy); y++ {
			set(r.X+x, y)
		}
		prev = yy
	}
}

// tinytufty2040's scaleDisplay, with its fillRect.
type refScale struct {
	d      drivers.Displayer
	ox, oy int16
	scale  int16
}

type rectDisplayer interface {
	FillRectangle(x, y, w, h int16, c color.RGBA) error
}

func (s *refScale) Size() (int16, int16) { return s.d.Size() }
func (s *refScale) Display() error       { return nil }
func (s *refScale) SetPixel(x, y int16, c color.RGBA) {
	refFillRect(s.d, s.ox+x*s.scale, s.oy+y*s.scale, s.scale, s.scale, c)
}
func refFillRect(d drivers.Displayer, x, y, w, h int16, c color.RGBA) {
	if r, ok := d.(rectDisplayer); ok {
		_ = r.FillRectangle(x, y, w, h, c)
		return
	}
	for j := int16(0); j < h; j++ {
		for i := int16(0); i < w; i++ {
			d.SetPixel(x+i, y+j, c)
		}
	}
}

// EasyRobot's blockDisplay: a glyph drawn at (ox, oy) comes out as k-blocks at
// ox+(x-ox)*k.
type refBlock struct {
	d      rectDisplayer
	size   func() (int16, int16)
	ox, oy int16
	k      int16
}

func (b *refBlock) Size() (int16, int16) { return b.size() }
func (b *refBlock) Display() error       { return nil }
func (b *refBlock) SetPixel(x, y int16, c color.RGBA) {
	_ = b.d.FillRectangle(b.ox+(x-b.ox)*b.k, b.oy+(y-b.oy)*b.k, b.k, b.k, c)
}
