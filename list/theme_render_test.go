package list_test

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
	"github.com/itohio/tinygui/draw"
	"github.com/itohio/tinygui/fb"
	"github.com/itohio/tinygui/list"
	"tinygo.org/x/tinyfont/proggy"
)

func thRows() []*list.Row {
	n := 3
	return []*list.Row{
		{Label: "Gain", Icon: draw.Bitmap1{"#.#", ".#.", "#.#"}, Static: true, Value: list.IntValue(&n)},
		{Label: "Tone", Static: true, Value: list.IntValue(&n)},
		{Label: "Mute", Static: true, Dim: func() bool { return true }},
		{Label: "Level", Static: true},
		{Label: "Delay", Static: true},
		{Label: "Reverb", Static: true},
	}
}

// thScenes draws lists as the pedal (default colours, inverted cursor row) and
// as a colour menu (boxed rows) on a 128x96 RGB565 canvas.
func thScenes() map[string][]uint16 {
	out := map[string][]uint16{}
	scene := func(name string, l *list.List, idx int, bg color.RGBA) {
		pix := make([]uint16, 128*96)
		f := fb.NewRGB565(128, 96, pix, nil)
		f.FillScreen(bg)
		l.SetIndex(idx)
		ctx := ui.NewContext(f, 128, 96, 0, 0)
		l.Draw(&ctx)
		out[name] = pix
	}
	pedal := list.DefaultMetrics(128, 96)
	pedal.Window = 6
	scene("pedal-top", list.New(nil, pedal, list.Title{}, thRows()...), 0, fb.Dark)
	scene("pedal-scrolled", list.New(nil, pedal, list.Title{}, thRows()...), 5, fb.Dark)
	titled := pedal
	titled.TitleH = 14
	titled.Window = 5
	scene("pedal-titled", list.New(nil, titled, list.Title{Icon: draw.Bitmap1{"###", "#.#", "###"}, Name: "Rig"}, thRows()...), 1, fb.Dark)
	menu := list.DefaultMetrics(128, 96)
	menu.Row, menu.RowH, menu.Gap, menu.Window, menu.Wrap = list.RowBoxed, 14, 2, 5, true
	theme := &ui.Theme{Font: &proggy.TinySZ8pt7b, FG: color.RGBA{230, 230, 230, 255}, BG: color.RGBA{10, 12, 16, 255}}
	scene("menu-boxed", list.New(theme, menu, list.Title{}, thRows()...), 2, theme.BG)
	return out
}

func thHash(p []uint16) string {
	h := sha256.New()
	for _, v := range p {
		h.Write([]byte{byte(v), byte(v >> 8)})
	}
	return hex.EncodeToString(h.Sum(nil))[:16]
}

// Lists draw the same pixels when their colours and font come from a theme:
// testdata/theme-hashes.txt was taken before the change. THEME_DUMP=<dir>
// THEME_PREFIX=<name> also writes PNGs (4x) of the scenes.
func TestListsDrawAsBeforeTheTheme(t *testing.T) {
	got := thScenes()
	var names []string
	for n := range got {
		names = append(names, n)
	}
	for i := range names {
		for j := i + 1; j < len(names); j++ {
			if names[j] < names[i] {
				names[i], names[j] = names[j], names[i]
			}
		}
	}
	if dir := os.Getenv("THEME_DUMP"); dir != "" {
		for _, n := range names {
			img := image.NewRGBA(image.Rect(0, 0, 512, 384))
			for y := 0; y < 384; y++ {
				for x := 0; x < 512; x++ {
					v := got[n][(y/4)*128+x/4]
					img.SetRGBA(x, y, color.RGBA{uint8(v>>11) << 3, uint8(v>>5) << 2, uint8(v) << 3, 255})
				}
			}
			f, _ := os.Create(filepath.Join(dir, os.Getenv("THEME_PREFIX")+"-list-"+n+".png"))
			png.Encode(f, img)
			f.Close()
		}
	}
	if os.Getenv("THEME_RECORD") != "" {
		var sb strings.Builder
		for _, n := range names {
			sb.WriteString(n + " " + thHash(got[n]) + "\n")
		}
		os.MkdirAll("testdata", 0o755)
		os.WriteFile("testdata/theme-hashes.txt", []byte(sb.String()), 0o644)
		return
	}
	raw, err := os.ReadFile("testdata/theme-hashes.txt")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{}
	for _, l := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		f := strings.Fields(l)
		want[f[0]] = f[1]
	}
	for _, n := range names {
		if h := thHash(got[n]); h != want[n] {
			t.Errorf("%s: pixels %s, before the theme %s", n, h, want[n])
		}
	}
	if len(want) != len(got) {
		t.Errorf("%d scenes, %d recorded", len(got), len(want))
	}
}
