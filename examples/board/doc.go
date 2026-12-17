// Package board is the chip-facing code that the tinygui library itself does
// not carry: a blocking button read that feeds the hardware watchdog
// (PeekButton), an io.Reader over a machine serial port (SerialReader) and the
// per-chip watchdog update they need. It lives under examples/ because it
// imports machine; the library packages import no chip package.
//
// Build tags decide what is present: PeekButton needs machine and exists on the
// chip families listed in button.go; SerialReader has a no-op form on other
// targets (and on the host) so that code that mentions it still builds.
package board
