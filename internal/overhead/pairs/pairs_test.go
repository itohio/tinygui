package pairs

import (
	"bytes"
	"testing"
)

// Each pair does the same work: after Via and after Direct the frame holds the
// same bytes, and the frame is not empty (a pair that draws nothing compares
// nothing).
func TestPairsDrawTheSameBytes(t *testing.T) {
	for _, p := range All() {
		p.Via()
		via := append([]byte(nil), p.Frame()...)
		p.Direct()
		direct := append([]byte(nil), p.Frame()...)
		if !bytes.Equal(via, direct) {
			t.Errorf("%s: via and direct frames differ", p.Name)
		}
		if Sum(via) == 0 || bytes.Count(via, []byte{0}) == len(via) {
			t.Errorf("%s: the frame is blank", p.Name)
		}
	}
}

func TestPairsAllocateNothing(t *testing.T) {
	for _, p := range All() {
		if n := testing.AllocsPerRun(20, p.Via); n != 0 {
			t.Errorf("%s via: %v allocs per run", p.Name, n)
		}
		if n := testing.AllocsPerRun(20, p.Direct); n != 0 {
			t.Errorf("%s direct: %v allocs per run", p.Name, n)
		}
	}
}

func BenchmarkPairs(b *testing.B) {
	for _, p := range All() {
		b.Run(p.Name+"/via", func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				p.Via()
			}
		})
		b.Run(p.Name+"/direct", func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				p.Direct()
			}
		})
	}
}

// Gauge2 is the size probe for a second value type: it draws the first type's
// gauges and then the second's over them at the same boxes, so its frame is the
// Gauge pair's, and it allocates nothing.
func TestGauge2DrawsTheGaugePairsFrameWithASecondType(t *testing.T) {
	g, g2 := NewGauge(), NewGauge2()
	g.Via()
	g2.Via()
	if !bytes.Equal(g.Frame(), g2.Frame()) {
		t.Fatal("gauge2's frame is not the gauge pair's: the second type draws other pixels")
	}
	if n := testing.AllocsPerRun(20, g2.Via); n != 0 {
		t.Fatalf("gauge2 via: %v allocs per run", n)
	}
}
