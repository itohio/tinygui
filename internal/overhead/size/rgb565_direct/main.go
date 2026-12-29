// Command rgb565_direct is a size program of the overhead harness: the work of pair rgb565 written directly, nothing else linked.
package main

import "github.com/itohio/tinygui/internal/overhead/pairs"

func main() {
	p := pairs.NewRGB565Direct()
	for range 3 {
		p.Direct()
	}
	println(pairs.Sum(p.Frame()))
}
