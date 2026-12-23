package valuepage_test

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

	"github.com/itohio/tinygui/fb"
	"github.com/itohio/tinygui/valuepage"
)

// Frame goldens of the valuepage extension points: testdata/ext-hashes.txt holds
// the hash of each scene's whole frame, so a stray pixel anywhere (a Body that
// draws outside its rectangle, a sign glyph over the digits) fails, not only the
// pixels a test looks at. GOLDEN_RECORD=1 rewrites the file; GOLDEN_DUMP=<dir> also
// writes each scene as a 4x PNG. A changed hash is a changed screen: look at the
// PNG first.

func extHash(m *fb.Mono) string {
	h := sha256.Sum256(m.Bytes())
	return hex.EncodeToString(h[:])[:16]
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
			writePNG(dir, "valuepage-"+n, scenes[n])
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

func pageFrame(spec valuepage.Spec) *fb.Mono {
	m := fb.NewMono(128, 64, fb.Pages)
	valuepage.New(spec).Draw(ctxFor(m, 0, 0))
	return m
}

func valuepageScenes() map[string]*fb.Mono {
	scenes := map[string]*fb.Mono{}

	// Body: a box with a square wave, in place of the dial; the number and unit follow
	scenes["body-wave-box"] = pageFrame(valuepage.Spec{
		Value: func() (int, int) { return 3, 4 }, ReadOnly: true, Unit: "MODE", Label: "WAVE",
		Header: nil,
		Body: func(c fb.Canvas, x, y, w, h int16) {
			bx, by := x+6, y+16
			c.Fill(bx, by, 52, 1, fb.Lit)
			c.Fill(bx, by+30, 52, 1, fb.Lit)
			c.Fill(bx, by, 1, 31, fb.Lit)
			c.Fill(bx+51, by, 1, 31, fb.Lit)
			for i := int16(0); i < 4; i++ {
				c.Fill(bx+4+i*12, by+6, 6, 1, fb.Lit)
				c.Fill(bx+10+i*12, by+6, 1, 18, fb.Lit)
				c.Fill(bx+10+i*12, by+24, 6, 1, fb.Lit)
				c.Fill(bx+4+i*12, by+6, 1, 18, fb.Lit)
			}
		},
	})

	// Sign: a bar a pixel off the font's grid, the digits at the same x
	f := signFont()
	for _, c := range []struct {
		name string
		v    int
	}{{"sign-negative", -5}, {"sign-positive", 5}, {"sign-zero", 0}, {"sign-negative-two-digits", -12}} {
		v := c.v
		scenes[c.name] = pageFrame(valuepage.Spec{
			Value: func() (int, int) { return v, 100 }, ReadOnly: true, Dial: valuepage.DialNone,
			Digits: f, Layout: valuepage.Compact, Sign: valuepage.SignBoth, Label: "GAIN", Unit: "DB",
		})
	}

	// UnitFunc: the unit follows the value
	for _, c := range []struct {
		name string
		v    int
	}{{"unit-cent", 1}, {"unit-cents", 3}} {
		v := c.v
		scenes[c.name] = pageFrame(valuepage.Spec{
			Value: func() (int, int) { return v, 10 }, ReadOnly: true, Label: "PITCH",
			UnitFunc: func(dst []byte, v int) []byte {
				if v == 1 {
					return append(dst, "CENT"...)
				}
				return append(dst, "CENTS"...)
			},
		})
	}
	return scenes
}

func TestExtensionFramesMatchTheirGoldens(t *testing.T) {
	checkGoldens(t, valuepageScenes())
}
