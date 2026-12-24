package icons

import "testing"

// Every icon array holds Width*Height values: widget.Bitmap16 draws nothing when
// the slice is shorter than the size it is given, so the example must pass each
// icon its own size (the thermometer is 16 by 16, the others 40 by 40).
func TestEachIconHoldsItsOwnSize(t *testing.T) {
	for _, ic := range []struct {
		name string
		n    int
		w, h int
	}{
		{"Aquarium", len(AquariumPng), AquariumWidth, AquariumHeight},
		{"Filter", len(FilterPng), FilterWidth, FilterHeight},
		{"Food", len(FoodPng), FoodWidth, FoodHeight},
		{"Thermometer", len(ThermometerPng), ThermometerWidth, ThermometerHeight},
	} {
		if ic.n != ic.w*ic.h {
			t.Errorf("%s: %d values, %d by %d needs %d", ic.name, ic.n, ic.w, ic.h, ic.w*ic.h)
		}
	}
}
