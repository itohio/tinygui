// Command gauge_via is a size program of the overhead harness: the work of pair gauge through the abstraction, nothing else linked.
package main

import "github.com/itohio/tinygui/internal/overhead/pairs"

func main() {
	p := pairs.NewGauge()
	for range 3 {
		p.Via()
	}
	println(pairs.Sum(p.Frame()))
}
