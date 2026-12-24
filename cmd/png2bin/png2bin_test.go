package main

import (
	"bytes"
	"testing"
)

func TestNamesCapitaliseLikeStringsTitle(t *testing.T) {
	for _, c := range []struct{ in, name, ext string }{
		{"dir/my-icon_x.png", "My-Icon_x", "Png"},
		{"/a/b/aquarium.jpg", "Aquarium", "Jpg"},
		{"a b.jpeg", "A B", "Jpeg"},
		{"x.PNG", "X", "PNG"},
	} {
		if name, ext := identParts(c.in); name != c.name || ext != c.ext {
			t.Errorf("identParts(%q) = %q, %q; want %q, %q", c.in, name, ext, c.name, c.ext)
		}
	}
}

func TestEmitWritesTheGoSource(t *testing.T) {
	var b bytes.Buffer
	emit(&b, "Dot", "Png", 2, 1, []uint16{1, 2})
	want := "package icons\n\nconst (\n  DotWidth = 2\n  DotHeight = 1\n)\nvar (\n  DotPng = []uint16 { \n    1, 2,   }\n)\n"
	if got := b.String(); got != want {
		t.Fatalf("got %q\nwant %q", got, want)
	}
}

func TestRunRefusesANonImageName(t *testing.T) {
	if err := run([]string{"png2bin", "notes.txt"}, &bytes.Buffer{}); err == nil {
		t.Fatal("a .txt file was accepted")
	}
}
