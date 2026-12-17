package hello

import (
	"testing"

	"github.com/itohio/tinygui/fb"
)

type pages struct{ got [8][128]byte }

func (p *pages) WritePage(page int, data []byte) error { copy(p.got[page][:], data); return nil }

type stop struct{}

// Run on a fake device: the first frame draws the level at 5; a clockwise detent
// then changes the screen.
func TestRunDrawsAndTurns(t *testing.T) {
	var dev pages
	var first [8][128]byte
	frames := 0
	phases := [][2]bool{{false, false}, {true, false}, {true, true}, {false, true}, {false, false}}
	i := 0
	encoder := func() (a, b bool) {
		p := phases[min(i, len(phases)-1)]
		i++
		return p[0], p[1]
	}
	wait := func() {
		if frames++; frames == 1 {
			first = dev.got
		}
		if frames == len(phases) {
			panic(stop{})
		}
	}
	func() {
		defer func() {
			if _, ok := recover().(stop); !ok {
				t.Fatal("Run ended another way")
			}
		}()
		Run(&dev, encoder, wait)
	}()
	var lit int
	for _, p := range first {
		for _, b := range p {
			if b != 0 {
				lit++
			}
		}
	}
	if lit == 0 {
		t.Fatal("first frame is blank")
	}
	if first == dev.got {
		t.Fatal("turning the encoder did not change the screen")
	}
	var _ fb.PageWriter = &dev
}
