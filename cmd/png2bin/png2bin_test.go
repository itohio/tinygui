package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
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
	emit(&b, "icons", "Dot", "Png", 2, 1, []uint16{1, 2})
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

// onePixelPNG writes a 1×1 red PNG named name in a temp dir and returns its path.
func onePixelPNG(t *testing.T, name string) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	f, err := os.Create(filepath.Join(t.TempDir(), name))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	return f.Name()
}

// -pkg names the package of the output (icons by default), and a name that
// cannot be a package is refused instead of producing source that does not compile.
func TestRunWritesTheRequestedPackage(t *testing.T) {
	f := onePixelPNG(t, "dot.png")
	var b bytes.Buffer
	if err := run([]string{"png2bin", "-pkg", "badges", f}, &b); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(b.String(), "package badges\n") {
		t.Errorf("output starts %q, want package badges", strings.SplitN(b.String(), "\n", 2)[0])
	}
	b.Reset()
	if err := run([]string{"png2bin", f}, &b); err != nil || !strings.HasPrefix(b.String(), "package icons\n") {
		t.Errorf("default package: err %v, output starts %q", err, strings.SplitN(b.String(), "\n", 2)[0])
	}
	for _, bad := range []string{"", "9x", "my-pkg", "func"} {
		if err := run([]string{"png2bin", "-pkg", bad, f}, &bytes.Buffer{}); err == nil {
			t.Errorf("-pkg %q was accepted", bad)
		}
	}
	if err := run([]string{"png2bin", "-pkg", "x"}, &bytes.Buffer{}); err == nil {
		t.Error("no file was accepted")
	}
}

// A file name's extension is read without regard to case: LOGO.PNG is a PNG.
func TestRunAcceptsAnUpperCaseExtension(t *testing.T) {
	f := onePixelPNG(t, "LOGO.PNG")
	var b bytes.Buffer
	if err := run([]string{"png2bin", f}, &b); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), "LOGOWidth = 1") || !strings.Contains(b.String(), "LOGOPng = []uint16") {
		t.Errorf("output does not declare LOGOWidth and LOGOPng:\n%s", b.String())
	}
}
