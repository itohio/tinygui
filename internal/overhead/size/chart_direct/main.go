// Command chart_direct is a size program of the overhead harness: the work of pair chart written directly, nothing else linked.
package main

import "github.com/itohio/tinygui/internal/overhead/pairs"

func main() {
	p := pairs.NewChart()
	for range 3 {
		p.Direct()
	}
	println(pairs.Sum(p.Frame()))
}
