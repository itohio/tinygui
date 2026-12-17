// Package fb holds tinygui's framebuffers: pixel stores in RAM that a display
// device later receives. It replaces every implementation found in
// framebuffers.md (T1, E1, E3, E4, P1, U2, test doubles).
//
// Rules this package keeps:
//
//   - No chip code. It imports no machine, device/... or driver package. A
//     display device is reached only through the small interfaces in sink.go,
//     which the device (EasyRobot x/devices) satisfies and the app wires in.
//   - Allocation happens in constructors only. A constructor that is given a
//     backing slice (Wrap...) allocates nothing but the small header; one that
//     is not (New...) allocates the pixels once. Drawing, Flush and Row never
//     allocate.
//   - A device with no frame buffer is drawn one 8-row page at a time through a
//     banded Mono (WithBand, SetBand) and PaintPages; see painter.go.
//   - Two formats and two mono layouts, the ones the four repos use today.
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
	// column x in page y/8, bit 0 the top row. W and H are 128 and 64 on the
	// pedal; H must be a multiple of 8.
	Pages Layout = iota
	// Rows is the e-paper layout: row y is (W+7)/8 bytes, bit 7 the leftmost
	// pixel of each byte.
	Rows
)
