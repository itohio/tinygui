// Command rgb565_via is a size program of the overhead harness: the work of pair rgb565 through the abstraction, nothing else linked.
package main

import "github.com/itohio/tinygui/internal/overhead/pairs"

func main() {
	p := pairs.NewRGB565Pair()
	for range 3 {
		p.Via()
	}
	println(pairs.Sum(p.Frame()))
}
