package gesture

// stallDebouncer is the debouncer a loop that stalls needs: four consecutive readings, no time.
func stallDebouncer() *Debouncer { return NewDebouncer(1, 0, WithReadings(4)) }

// longDetector is a Detector with the default 600 ms long press counting in
// microseconds, a func that feeds the press of true time pressUs, and one that
// ticks at true time us.
func longDetector() (*Detector, func(*Detector, uint32), func(*Detector, uint32)) {
	return New(WithMicros()),
		func(d *Detector, pressUs uint32) { d.Feed(Edge{Button: 0, Pressed: true, AtUs: pressUs}) },
		func(d *Detector, us uint32) { d.TickUs(us) }
}
