// Command whatis prints what a pair of the overhead harness compares, for the
// results table of scripts/overhead.sh.
package main

import (
	"fmt"
	"os"

	"github.com/itohio/tinygui/internal/overhead/pairs"
)

func main() {
	for _, p := range pairs.All() {
		if len(os.Args) > 1 && p.Name == os.Args[1] {
			fmt.Println(p.What)
			return
		}
	}
	fmt.Fprintln(os.Stderr, "whatis: no such pair")
	os.Exit(1)
}
