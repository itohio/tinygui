// Command gauge2_via is a size program of the overhead harness: the gauge pair's via side plus the same gauges over a second value type (uint8). Its flash less gauge_via's is the cost of one more type the generic gauge is used with.
package main

import "github.com/itohio/tinygui/internal/overhead/pairs"

func main() {
	p := pairs.NewGauge2()
	for range 3 {
		p.Via()
	}
	println(pairs.Sum(p.Frame()))
}
