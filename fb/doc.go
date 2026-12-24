// Package fb holds tinygui's framebuffers: pixel stores in RAM that a display
// device later receives: an RGB565 frame (RGB565) and a 1-bit frame (Mono),
// whole or held as a band.
//
// Rules this package keeps:
//
//   - No chip code. It imports no machine, device/... or driver package. A
//     display device is reached only through the small interfaces in sink.go,
//     which the device (EasyRobot x/devices) satisfies and the app wires in.
//   - Allocation happens in constructors only. A constructor that is given a
//     backing slice (WrapMono, NewRGB565, NewRGB565Band) allocates nothing but
//     the small header; one that is not (NewMono) allocates the pixels once.
//     Drawing, Flush and Row never allocate. The host-only converters
//     (Mono.Gray, RGB565.Image) do allocate; they are for tests and pictures.
//   - A device with no frame buffer is drawn one 8-row page at a time through a
//     banded Mono (WithBand, SetBand) and PaintPages; see painter.go.
//   - Two formats and two mono layouts, the ones the users of this library need.
package fb

// Format names a pixel format.
type Format uint8

const (
	// FormatRGB565 is 16 bits a pixel, native-endian uint16, row-major.
	FormatRGB565 Format = iota
	// FormatMono is 1 bit a pixel in one of the Layouts below.
	FormatMono
)

// Layout is how a Mono frame packs its bits into bytes.
type Layout uint8

const (
	// Pages is the SSD1306 layout: byte (y/8)*W + x holds the 8 pixels of
	// column x in page y/8, bit 0 the top row. H must be a multiple of 8
	// (128 by 64 on a typical OLED).
	Pages Layout = iota
	// Rows is the e-paper layout: row y is (W+7)/8 bytes, bit 7 the leftmost
	// pixel of each byte.
	Rows
)
