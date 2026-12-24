package fb

// FlushTo pushes the band to sink at its screen position (Y0). It is the
// usual flush callback body: fb.NewRGB565Band(…, func(f *RGB565) error { return f.FlushTo(lcd) }).
func (f *RGB565) FlushTo(sink RGB565Sink) error {
	rows := min(int(f.H), int(f.ScreenH-f.Y0))
	return sink.PushRGB565(f.Y0, f.Pix[:rows*int(f.W)])
}

// PackRow packs band row y (a screen row inside the band) into dst, one bit a
// pixel, bit 7 leftmost, a bit set when the pixel equals lit. It is the
// RowSource of an e-paper update fed from an RGB565 band (EasyRobot
// drivers/panel/demo/demo.go:125-145). len(dst) is (W+7)/8.
func (f *RGB565) PackRow(y int, lit uint16, dst []byte) {
	line := f.Pix[(y-int(f.Y0))*int(f.W) : (y-int(f.Y0)+1)*int(f.W)]
	for i := range dst {
		var b byte
		for bit := 0; bit < 8 && i*8+bit < len(line); bit++ {
			if line[i*8+bit] == lit {
				b |= 0x80 >> bit
			}
		}
		dst[i] = b
	}
}
