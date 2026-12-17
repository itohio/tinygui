//go:build !tinygo

package main

import (
	"bytes"
	"image/png"
	"testing"
)

// The host render is a PNG of the screen after one press, and it is the same
// every time.
func TestRenderMakesTheSamePicture(t *testing.T) {
	a, b := render(), render()
	if !bytes.Equal(a, b) {
		t.Fatal("two renders differ")
	}
	img, err := png.Decode(bytes.NewReader(a))
	if err != nil {
		t.Fatal(err)
	}
	if r := img.Bounds(); r.Dx() != 128*3 || r.Dy() != 64*3 {
		t.Fatalf("picture %v, want 384x192", r)
	}
}
