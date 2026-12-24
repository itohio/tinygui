//go:build !(baremetal && serial.usb)

package board

type serialer interface {
	Buffered() int
	ReadByte() (byte, error)
}

type SerialReader struct{}

func NewSerialReader(_ serialer) *SerialReader {
	return &SerialReader{}
}

func (s *SerialReader) Read(_ []byte) (int, error) {
	return 0, nil
}
