//go:build !tinygo

package main

import (
	"bytes"
	"flag"
	"image"
	"image/png"
	"log"
	"os"

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/fb"
)

const scale = 3 // pixels per screen pixel in the picture

// render draws the screen after one press on a 128 by 64 colour frame and
// returns it as a PNG, scaled up so the pixels can be seen.
func render() []byte {
	root, press := screen(128, 64)
	press()
	f := fb.NewRGB565(128, 64, make([]uint16, 128*64), nil)
	ctx := ui.NewContext(f, 128, 64, 0, 0)
	root.Draw(&ctx)
	img := image.NewRGBA(image.Rect(0, 0, 128*scale, 64*scale))
	for y := 0; y < 64*scale; y++ {
		for x := 0; x < 128*scale; x++ {
			img.SetRGBA(x, y, f.Pixel(int16(x/scale), int16(y/scale)))
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		log.Fatal(err)
	}
	return b.Bytes()
}

// main needs no board: go run ./examples/hellobutton -out hello.png
func main() {
	out := flag.String("out", "hello.png", "PNG to write")
	flag.Parse()
	if err := os.WriteFile(*out, render(), 0o644); err != nil {
		log.Fatal(err)
	}
}
