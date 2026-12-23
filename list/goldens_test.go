package list_test

import (
	"crypto/sha256"
	"encoding/hex"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/itohio/tinygui/draw"
	"github.com/itohio/tinygui/fb"
	"github.com/itohio/tinygui/list"
)

// Frame goldens of the list extension points: testdata/ext-hashes.txt holds the
// hash of each scene's whole frame, so a stray pixel anywhere (a Paint hook that
// draws outside its row, an icon a row off) fails, not only the pixels a test
// looks at. GOLDEN_RECORD=1 rewrites the file; GOLDEN_DUMP=<dir> also writes each
// scene as a 4x PNG. A changed hash is a changed screen: look at the PNG first.

func extHash(m *fb.Mono) string {
	h := sha256.Sum256(m.Bytes())
	return hex.EncodeToString(h[:])[:16]
}

func frame128x64(draw func(m *fb.Mono)) *fb.Mono {
	m := fb.NewMono(128, 64, fb.Pages)
	draw(m)
	return m
}

func writePNG(dir, name string, m *fb.Mono) {
	img := image.NewGray(image.Rect(0, 0, 128*4, 64*4))
	for y := 0; y < 64*4; y++ {
		for x := 0; x < 128*4; x++ {
			if m.IsLit(x/4, y/4) {
				img.SetGray(x, y, color.Gray{255})
			}
		}
	}
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		panic(err)
	}
	defer f.Close()
	png.Encode(f, img)
}

func checkGoldens(t *testing.T, scenes map[string]*fb.Mono) {
	t.Helper()
	names := make([]string, 0, len(scenes))
	for n := range scenes {
		names = append(names, n)
	}
	sort.Strings(names)
	if dir := os.Getenv("GOLDEN_DUMP"); dir != "" {
		os.MkdirAll(dir, 0o755)
		for _, n := range names {
			writePNG(dir, "list-"+n, scenes[n])
		}
	}
	if os.Getenv("GOLDEN_RECORD") != "" {
		var sb strings.Builder
		for _, n := range names {
			sb.WriteString(n + " " + extHash(scenes[n]) + "\n")
		}
		os.MkdirAll("testdata", 0o755)
		if err := os.WriteFile("testdata/ext-hashes.txt", []byte(sb.String()), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	raw, err := os.ReadFile("testdata/ext-hashes.txt")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{}
	for _, l := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		f := strings.Fields(l)
		want[f[0]] = f[1]
	}
	for _, n := range names {
		if h := extHash(scenes[n]); h != want[n] {
			t.Errorf("%s: frame %s, golden %s (GOLDEN_DUMP=<dir> writes the picture)", n, h, want[n])
		}
	}
	if len(want) != len(scenes) {
		t.Errorf("%d scenes, %d in the golden file", len(scenes), len(want))
	}
}

// paintedRows are rows whose Paint draws a small bar chart in the right half of the
// row: an outline of the row's height, filled by the row's number, in the
// foreground colour. The cursor row inverts it with the rest.
func paintedRows() []*list.Row {
	rows := staticRows(4)
	for i, r := range rows {
		i := i
		r.Paint = func(c fb.Canvas, x, y, w, h int16, cursor bool) {
			draw.Outline(c, x+64, y+2, 40, h-4, fb.Lit)
			c.Fill(x+65, y+3, int16(8*(i+1)), h-6, fb.Lit)
		}
	}
	return rows
}

func listScenes() map[string]*fb.Mono {
	scenes := map[string]*fb.Mono{}

	l := list.New(nil, pedalStyle(), list.Title{}, paintedRows()...)
	scenes["paint-cursor-on-row0"] = frame128x64(func(m *fb.Mono) { l.Draw(ctxFor(m)) })
	l.SetIndex(2)
	scenes["paint-cursor-on-row2"] = frame128x64(func(m *fb.Mono) { l.Draw(ctxFor(m)) })

	icon := draw.Bitmap1{"#####", "#...#", "#...#", "#...#", "#...#", "#...#", "#####"}
	for _, dy := range []int16{0, 1} {
		s := pedalStyle()
		s.RowH = 13
		s.Window = 4
		s.IconDY = dy
		s.TextX = 14
		rows := staticRows(3)
		for _, r := range rows {
			r.Icon = icon
		}
		li := list.New(nil, s, list.Title{}, rows...)
		li.SetIndex(1)
		name := "icon-dy-0"
		if dy == 1 {
			name = "icon-dy-1"
		}
		scenes[name] = frame128x64(func(m *fb.Mono) { li.Draw(ctxFor(m)) })
	}

	ld := list.New(nil, scrolled(), list.Title{}, sixRows()...)
	ld.SetIndex(3) // the window's first row is 2
	scenes["drawfrom-3-while-top-is-2"] = frame128x64(func(m *fb.Mono) { ld.DrawFrom(ctxFor(m), 3) })
	scenes["drawfrom-own-top"] = frame128x64(func(m *fb.Mono) { ld.Draw(ctxFor(m)) })
	return scenes
}

func TestExtensionFramesMatchTheirGoldens(t *testing.T) {
	checkGoldens(t, listScenes())
}
