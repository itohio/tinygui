// Command base is the floor of the overhead size programs: a frame, its checksum
// and a println, with no drawing.
package main

import (
	"github.com/itohio/tinygui/fb"
	"github.com/itohio/tinygui/internal/overhead/pairs"
)

func main() {
	m := fb.NewMono(pairs.W, pairs.H, fb.Pages)
	println(pairs.Sum(m.Bytes()))
}
