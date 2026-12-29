// Command interact_via is a size program of the overhead harness: the work of pair interact through the abstraction, nothing else linked.
package main

import "github.com/itohio/tinygui/internal/overhead/pairs"

func main() {
	p := pairs.NewInteract()
	for range 3 {
		p.Via()
	}
	println(pairs.Sum(p.Frame()))
}
