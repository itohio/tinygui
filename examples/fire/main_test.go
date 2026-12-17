package main

import (
	"bytes"
	"testing"
)

// The README's picture is made by this command: two runs must write the same
// GIF, byte for byte.
func TestTwoRunsWriteTheSameGIF(t *testing.T) {
	var a, b bytes.Buffer
	if err := render(&a, 3, 1); err != nil {
		t.Fatal(err)
	}
	if err := render(&b, 3, 1); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a.Bytes(), b.Bytes()) {
		t.Fatalf("two runs differ: %d and %d bytes", a.Len(), b.Len())
	}
}

// A different seed is a different fire.
func TestADifferentSeedIsADifferentFire(t *testing.T) {
	var a, b bytes.Buffer
	_ = render(&a, 3, 1)
	_ = render(&b, 3, 2)
	if bytes.Equal(a.Bytes(), b.Bytes()) {
		t.Fatal("seeds 1 and 2 wrote the same GIF")
	}
}
