package widget

import (
	"image/color"
	"testing"

	"github.com/itohio/tinygui/fb"
	"github.com/itohio/tinygui/internal/check"
	"github.com/itohio/tinygui/uitest"

	ui "github.com/itohio/tinygui"
)

var cvRed = color.RGBA{255, 0, 0, 255}

// The paint function sees a canvas of the widget's size whose (0,0) is the
// widget's corner, and nothing it draws lands outside the widget.
func TestCanvasPaintsInWidgetCoordinatesAndClips(t *testing.T) {
	f := fb.NewRGB565(40, 30, make([]uint16, 40*30), nil)
	var w, h int16
	cv := NewCanvas(10, 6, func(c fb.Canvas) {
		w, h = c.Size()
		c.SetPixel(0, 0, cvRed)
		c.Fill(8, 4, 20, 20, cvRed) // runs far past the widget
		c.SetPixel(-1, 2, cvRed)    // outside
		check.Equal(t, fb.Dark, c.Pixel(50, 50), "outside reads Dark")
		check.Equal(t, cvRed, fb.From565(fb.To565(c.Pixel(0, 0))), "reads back what it drew")
	})
	ctx := ui.NewContext(f, 40, 30, 12, 7)
	cv.Draw(&ctx)

	check.Equal(t, [2]int16{10, 6}, [2]int16{w, h})
	red := fb.From565(fb.To565(cvRed))
	check.Equal(t, red, f.Pixel(12, 7), "(0,0) is the widget's corner")
	check.Equal(t, red, f.Pixel(21, 12), "the fill reaches the widget's last pixel")
	for _, p := range [][2]int16{{22, 12}, {21, 13}, {11, 9}, {12, 6}, {30, 20}} {
		if f.Pixel(p[0], p[1]) == red {
			t.Errorf("pixel %v outside the widget was drawn", p)
		}
	}
}

// A display that is not an fb.Canvas (a plain drivers.Displayer such as the
// test canvas) works too: Fill goes through ui.FillRect.
func TestCanvasOnAPlainDisplayer(t *testing.T) {
	c := newCanvas(20, 10)
	cv := NewCanvas(8, 4, func(p fb.Canvas) { p.Fill(1, 1, 3, 2, cvRed) })
	ctx := ui.NewContext(c, 20, 10, 5, 3)
	cv.Draw(&ctx)
	check.Equal(t, cvRed, c.at(6, 4))
	check.Equal(t, cvRed, c.at(8, 5))
	if c.at(9, 5) == cvRed || c.at(5, 3) == cvRed {
		t.Error("drew outside the filled box")
	}
}

func TestCanvasDrawAllocatesNothing(t *testing.T) {
	f := fb.NewRGB565(40, 30, make([]uint16, 40*30), nil)
	cv := NewCanvas(10, 6, func(c fb.Canvas) { c.Fill(0, 0, 5, 5, cvRed); c.SetPixel(1, 1, cvRed) })
	ctx := ui.NewContext(f, 40, 30, 3, 3)
	uitest.ZeroAllocDraw(t, cv, &ctx)
	c := newCanvas(40, 30)
	ctx2 := ui.NewContext(c, 40, 30, 3, 3)
	uitest.ZeroAllocDraw(t, cv, &ctx2)
}
