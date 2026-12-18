// Command gauge_direct is a size program of the overhead harness: the work of pair gauge written directly, nothing else linked.
package main

import "github.com/itohio/tinygui/internal/overhead/pairs"

func main() {
	p := pairs.NewGauge()
	for range 3 {
		p.Direct()
	}
	println(pairs.Sum(p.Frame()))
}
