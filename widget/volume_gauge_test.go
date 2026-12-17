package widget

import (
	"image/color"
	"testing"

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/internal/check"
	"tinygo.org/x/drivers"
)

type mockDisplay struct{}

func (mockDisplay) SetPixel(int16, int16, color.RGBA) {}
func (mockDisplay) Display() error                    { return nil }
func (mockDisplay) Size() (int16, int16)              { return 128, 64 }
func (mockDisplay) DrawBuffer(int16, int16, int16, int16, []uint8) error {
	return nil
}
func (mockDisplay) DrawRGBBitmap(int16, int16, []uint16, int16, int16) error {
	return nil
}
func (mockDisplay) DrawRGBBitmap8(int16, int16, []uint8, int16, int16) error {
	return nil
}
func (mockDisplay) FillRectangle(int16, int16, int16, int16, color.RGBA) error {
	return nil
}
func (mockDisplay) FillRectangleWithBuffer(int16, int16, int16, int16, []color.RGBA) error {
	return nil
}
func (mockDisplay) FillScreen(color.RGBA) {}

var _ drivers.Displayer = mockDisplay{}
var _ ui.RectangleDisplayer = mockDisplay{}
var _ ui.BitmapDisplayer = mockDisplay{}

func TestVolumeGaugeDefaultsAndDraw(t *testing.T) {
	value := uint16(50)
	g := NewVolumeGauge[uint16](60, 10, &value, 0, 100, 0, color.RGBA{255, 255, 255, 255}, color.RGBA{0, 0, 0, 255})
	check.NotNil(t, g)
	check.Equal(t, uint8(defaultVolumeBars), g.bars)

	ctx := ui.NewContext(mockDisplay{}, 60, 10, 0, 0)
	notPanics(t, func() { g.Draw(&ctx) })
}

func TestSolidGaugeDraw(t *testing.T) {
	value := float32(0.5)
	g := NewSolidGauge[float32](80, 12, &value, 0, 1, color.RGBA{0, 255, 0, 255}, color.RGBA{0, 0, 0, 255})
	check.NotNil(t, g)

	ctx := ui.NewContext(mockDisplay{}, 80, 12, 0, 0)
	notPanics(t, func() { g.Draw(&ctx) })
}

// BarColor replaces the green-yellow-red ramp; nil keeps it.
func TestVolumeGaugeBarColorIsReplaceable(t *testing.T) {
	v := 100
	g := NewVolumeGauge(48, 8, &v, 0, 100, 4, color.RGBA{1, 2, 3, 255}, color.RGBA{})
	g.BarColor = func(float32) color.RGBA { return color.RGBA{0, 0, 255, 255} }
	c := newCanvas(48, 8)
	ctx := ui.NewContext(c, 48, 8, 0, 0)
	g.Draw(&ctx)
	if got := c.at(1, 4); got != (color.RGBA{0, 0, 255, 255}) {
		t.Fatalf("a bar is %v, want the BarColor blue", got)
	}
}
