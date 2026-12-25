//go:build tinygo || m5stickc

package m5stick

import (
	"errors"
	"machine"
	"time"

	"tinygo.org/x/drivers/axp192"
	"tinygo.org/x/drivers/i2csoft"
	"tinygo.org/x/drivers/st7735"
)

// The pins of the M5StickC, as the examples use them.
var (
	// LEDPin is GPIO10, the on-board LED.
	LEDPin = machine.IO10
	// ServoPin is GPIO26, named for a servo signal line; no example in this
	// repository uses it.
	ServoPin = machine.IO26
	// BtnMain is GPIO37, the front button. The examples read it as an input with
	// a pull-up, so a press reads low.
	BtnMain = machine.IO37
	// BtnSide is GPIO39, the side button, read the same way as BtnMain.
	BtnSide = machine.IO39
	// DisplaySCK is GPIO13, the display's SPI clock.
	DisplaySCK = machine.IO13
	// DisplaySDO is GPIO15, the display's SPI data out.
	DisplaySDO = machine.IO15
	// DisplayRST is GPIO18, the display's reset line.
	DisplayRST = machine.IO18
	// DisplayDC is GPIO23, the display's data/command line.
	DisplayDC = machine.IO23
	// DisplayCS is GPIO5, the display's chip select.
	DisplayCS = machine.IO5
	// DisplayBL is machine.NoPin: the backlight is not on a GPIO, InitPower
	// lights it through the AXP192.
	DisplayBL = machine.NoPin

	// I2cCLK is GPIO33, the clock of the Grove connector.
	I2cCLK = machine.IO33
	// I2cDATA is GPIO32, the data line of the Grove connector.
	I2cDATA = machine.IO32

	// I2cInternalCLK is GPIO22, the clock of the I2C bus used for the internal
	// periphery (InitPower talks to the AXP192 on it).
	I2cInternalCLK = machine.IO22
	// I2cInternalDATA is GPIO21, the data line of that bus.
	I2cInternalDATA = machine.IO21
)

// InitPower enables the LCD LDO to light up the display backlight on M5StickC.
func InitPower() *axp192.Device {
	i2c := i2csoft.New(I2cInternalCLK, I2cInternalDATA)
	i2c.Configure(i2csoft.I2CConfig{Frequency: 100e3})
	axp := axp192.New(i2c)
	axp.SetLDOEnable(2, true)
	return axp
}

var errBitmapSize = errors.New("m5stick: bitmap length does not match w*h")

// NewDisplay sets up the ST7735 display with the offsets required by M5StickC.
func NewDisplay() *Display {
	spi := machine.SPI3
	spi.Configure(machine.SPIConfig{
		Frequency: 32000000,
		SCK:       DisplaySCK,
		SDO:       DisplaySDO,
	})
	time.Sleep(time.Second)
	display := st7735.New(spi, DisplayRST, DisplayDC, DisplayCS, DisplayBL)
	display.Configure(st7735.Config{
		Model:        st7735.MINI80x160,
		Width:        80,
		Height:       160,
		ColumnOffset: 26,
		RowOffset:    1,
		Rotation:     st7735.ROTATION_270,
	})

	return &Display{Device: &display}
}
