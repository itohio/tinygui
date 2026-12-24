package animation

import (
	"runtime"
	"testing"
	"unsafe"
)

// The ease curve rides in the one animator (TG-SOLID-FIX-1) without making a
// plain linear animator, which most users build, any bigger than it was: 80 B
// on a 64-bit host (a size class), which the setup-heap test of a product
// counts. Fields that are derivable (the channel count is len(start)) are not
// stored.
func TestLinearAnimatorStaysInItsSizeClass(t *testing.T) {
	if runtime.Compiler != "gc" || unsafe.Sizeof(uintptr(0)) != 8 {
		t.Skip("the bound is for the gc compiler on a 64-bit host (the setup-heap test's model); TinyGo's func value is two words")
	}
	if n := unsafe.Sizeof(linear{}); n > 80 {
		t.Fatalf("linear is %d B, want at most 80", n)
	}
}
