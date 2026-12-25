//go:build !(baremetal && serial.usb)

package board

type serialer interface {
	Buffered() int
	ReadByte() (byte, error)
}

// SerialReader is the no-op form, built on the host and on every target
// without a USB serial port (the serial.usb tag): it reads nothing.
type SerialReader struct{}

// NewSerialReader returns a SerialReader that ignores the port it is given.
func NewSerialReader(_ serialer) *SerialReader {
	return &SerialReader{}
}

// Read does nothing: it returns 0 and a nil error and leaves buf as it was.
func (s *SerialReader) Read(_ []byte) (int, error) {
	return 0, nil
}
