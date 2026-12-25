//go:build baremetal && serial.usb

package board

import "machine"

// SerialReader adapts machine.Serialer to io.Reader so code can consume serial
// input using standard Go APIs.
type SerialReader struct {
	s machine.Serialer
}

// NewSerialReader wraps a machine.Serialer with io.Reader semantics.
func NewSerialReader(s machine.Serialer) *SerialReader {
	return &SerialReader{s: s}
}

// Read fills buf with the bytes the serial port has already buffered and
// returns how many it put there. It never waits: it returns 0 and a nil error
// when nothing is buffered, so a caller polls it. An error from the port ends
// the read and is returned with the count so far.
func (s *SerialReader) Read(buf []byte) (int, error) {
	n := 0
	for i := range buf {
		if s.s.Buffered() == 0 {
			break
		}
		b, err := s.s.ReadByte()
		if err != nil {
			return n, err
		}
		buf[i] = b
		n++
	}
	return n, nil
}
