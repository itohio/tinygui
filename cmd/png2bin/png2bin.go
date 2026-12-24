package main

import (
	"flag"
	"fmt"
	"go/token"
	"io"
	"log"
	"os"
	"path"
	"strings"
	"unicode"

	// "tinygo.org/x/drivers/image/png"
	"image/color"
	"image/png"
)

func main() {
	err := run(os.Args, os.Stdout)
	if err != nil {
		log.Fatal(err)
	}
}

// RGBATo565 packs c as an RGB565 pixel (alpha is ignored).
func RGBATo565(c color.Color) uint16 {
	r, g, b, _ := c.RGBA()
	return uint16((r & 0xF800) +
		((g & 0xFC00) >> 5) +
		((b & 0xF800) >> 11))
}

func run(args []string, out io.Writer) error {
	fs := flag.NewFlagSet(args[0], flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	pkg := fs.String("pkg", "icons", "name of the Go package the output declares")
	usage := fmt.Errorf("usage: %s [-pkg NAME] FILE", args[0])
	if err := fs.Parse(args[1:]); err != nil || fs.NArg() != 1 {
		return usage
	}
	if !token.IsIdentifier(*pkg) || token.IsKeyword(*pkg) {
		return fmt.Errorf("-pkg %q is not a Go package name", *pkg)
	}
	fname := fs.Arg(0)
	name, ext := identParts(fname)
	if !strings.EqualFold(ext, "png") {
		return fmt.Errorf("file %s is not a png (extension %s); only PNG files are read", fname, ext)
	}
	w, h, pix, err := load(fname)
	if err != nil {
		return err
	}
	emit(out, *pkg, name, "Png", w, h, pix) // the slice is named <Name>Png whatever case the extension had
	return nil
}

// identParts returns the Go identifier stem and the capitalised extension of fname.
func identParts(fname string) (name, ext string) {
	base := path.Base(fname)
	e := path.Ext(fname)
	return title(strings.Replace(base, e, "", 1)), title(strings.Replace(e, ".", "", 1))
}

// title upper-cases the first letter of s and of every word after a separator
// (anything but a letter, digit or underscore), as the deprecated strings.Title did.
func title(s string) string {
	b := []rune(s)
	start := true
	for i, r := range b {
		if start {
			b[i] = unicode.ToTitle(r)
		}
		start = r < unicode.MaxASCII && !(r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)) ||
			r >= unicode.MaxASCII && unicode.IsSpace(r)
	}
	return string(b)
}

// load decodes the image file into w by h RGB565 pixels, row-major.
func load(fname string) (w, h int16, pix []uint16, err error) {
	f, err := os.Open(fname)
	if err != nil {
		return 0, 0, nil, err
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		return 0, 0, nil, err
	}
	w = int16(img.Bounds().Dx())
	h = int16(img.Bounds().Dy())
	pix = make([]uint16, 0, int(w)*int(h))
	for y := 0; y < int(h); y++ {
		for x := 0; x < int(w); x++ {
			pix = append(pix, RGBATo565(img.At(x, y)))
		}
	}
	return w, h, pix, nil
}

// emit writes the Go source of the icon, in package pkg: its size constants and its pixels.
func emit(out io.Writer, pkg, name, ext string, w, h int16, pix []uint16) {
	fmt.Fprintln(out, "package", pkg)
	fmt.Fprintln(out)

	fmt.Fprintln(out, "const (")
	fmt.Fprintf(out, "  %sWidth = %d\n", name, w)
	fmt.Fprintf(out, "  %sHeight = %d\n", name, h)
	fmt.Fprintln(out, ")")
	fmt.Fprintln(out, "var (")
	fmt.Fprintf(out, "  %s%s = []uint16 { \n", name, ext)

	const perLine = 10
	for i, d := range pix {
		if (i % perLine) == 0 {
			fmt.Fprintf(out, "    ")
		}

		fmt.Fprintf(out, "%d, ", d)

		if (i%perLine) == 0 && i != 0 {
			fmt.Fprintln(out)
		}
	}

	fmt.Fprintln(out, "  }")
	fmt.Fprintln(out, ")")
}
