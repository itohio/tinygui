// Package board is the chip-facing code that the tinygui library itself does
// not carry: a blocking button read that feeds the hardware watchdog
// (PeekButton), an io.Reader over a machine serial port (SerialReader) and the
// per-chip watchdog update they need. It lives under examples/ because it
// imports machine; the library packages import no chip package.
//
// Build tags decide what is present: PeekButton needs machine and exists on every
// bare-metal target; SerialReader reads a machine.Serialer on the targets with a
// USB serial port (the serial.usb tag) and has a no-op form on the others (and on
// the host) so that code that mentions it still builds. The watchdog is fed on
// the RP2040 only.
package board
