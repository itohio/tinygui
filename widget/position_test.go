package widget

import (
	"math"
	"testing"
)

// positionFloat is position as it was: every type through float32.
func positionFloat[T Number](min, max, value T, span int16) int16 {
	if span <= 0 {
		return 0
	}
	if max <= min {
		return span
	}
	fraction := (float32(value) - float32(min)) / (float32(max) - float32(min))
	if fraction < 0 {
		fraction = 0
	}
	if fraction > 1 {
		fraction = 1
	}
	return int16(fraction * float32(span))
}

// The integer path puts every pixel where the float path did, for every
// 8- and 16-bit type (all values of all small ranges) and for 32-bit types
// within +-2^24, where float32 is exact.
func TestPositionIntegerPathEqualsTheFloatPath(t *testing.T) {
	spans := []int16{1, 7, 63, 119, 127}
	for _, span := range spans {
		for min := -128; min <= 127; min += 5 {
			for max := min - 2; max <= 127; max += 9 {
				for v := -128; v <= 127; v++ {
					if a, b := position(int8(min), int8(max), int8(v), span), positionFloat(int8(min), int8(max), int8(v), span); a != b {
						t.Fatalf("int8 %d..%d v=%d span=%d: %d, float path %d", min, max, v, span, a, b)
					}
				}
			}
		}
		for min := 0; min <= 255; min += 7 {
			for max := min; max <= 255; max += 11 {
				for v := 0; v <= 255; v++ {
					if a, b := position(uint8(min), uint8(max), uint8(v), span), positionFloat(uint8(min), uint8(max), uint8(v), span); a != b {
						t.Fatalf("uint8 %d..%d v=%d span=%d: %d, float path %d", min, max, v, span, a, b)
					}
				}
			}
		}
	}
	// 16 and 32 bits: the corners of the range and a sweep
	big := []int32{-1 << 24, -1<<24 + 1, -100000, -1, 0, 1, 99, 100, 1000, 65535, 1<<24 - 1, 1 << 24}
	for _, span := range spans {
		for _, min := range big {
			for _, max := range big {
				for _, v := range big {
					if a, b := position(min, max, v, span), positionFloat(min, max, v, span); a != b {
						t.Fatalf("int32 %d..%d v=%d span=%d: %d, float path %d", min, max, v, span, a, b)
					}
				}
			}
		}
		for v := int32(-300); v <= 1300; v++ {
			if a, b := position(int32(0), int32(1000), v, span), positionFloat(int32(0), int32(1000), v, span); a != b {
				t.Fatalf("int32 0..1000 v=%d span=%d: %d, float path %d", v, span, a, b)
			}
		}
		for v := 0; v <= math.MaxUint16; v += 13 {
			if a, b := position(uint16(0), uint16(math.MaxUint16), uint16(v), span), positionFloat(uint16(0), uint16(math.MaxUint16), uint16(v), span); a != b {
				t.Fatalf("uint16 v=%d span=%d: %d, float path %d", v, span, a, b)
			}
			if a, b := position(int16(-32768), int16(32767), int16(v-32768), span), positionFloat(int16(-32768), int16(32767), int16(v-32768), span); a != b {
				t.Fatalf("int16 v=%d span=%d: %d, float path %d", v, span, a, b)
			}
		}
		for v := uint32(0); v < 1<<24; v += 4097 {
			if a, b := position(uint32(0), uint32(1<<24), v, span), positionFloat(uint32(0), uint32(1<<24), v, span); a != b {
				t.Fatalf("uint32 v=%d span=%d: %d, float path %d", v, span, a, b)
			}
		}
	}
	// floats and 64-bit integers still take the float path
	for v := float32(-0.5); v < 1.6; v += 0.0137 {
		if a, b := position(float32(0), float32(1), v, 119), positionFloat(float32(0), float32(1), v, 119); a != b {
			t.Fatalf("float32 v=%v: %d, %d", v, a, b)
		}
	}
	for v := int64(-5); v < 120; v++ {
		if a, b := position(int64(0), int64(100), v, 119), positionFloat(int64(0), int64(100), v, 119); a != b {
			t.Fatalf("int64 v=%v: %d, %d", v, a, b)
		}
	}
}
