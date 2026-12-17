// Command knob_direct is a size program of the overhead harness: the work of pair knob written directly, nothing else linked.
package main

import "github.com/itohio/tinygui/internal/overhead/pairs"

func main() {
	p := pairs.NewKnob()
	for range 3 {
		p.Direct()
	}
	println(pairs.Sum(p.Frame()))
}
