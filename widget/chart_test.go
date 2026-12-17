package widget

import (
	"image/color"
	"testing"

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/internal/check"
	"github.com/itohio/tinygui/uitest"
)

var (
	chGrid = color.RGBA{50, 50, 60, 255}
	chOk   = color.RGBA{80, 200, 120, 255}
	chAcc  = color.RGBA{0, 190, 210, 255}
	chWarn = color.RGBA{230, 180, 40, 255}
	chBad  = color.RGBA{220, 60, 60, 255}
)

func chTheme() *ui.Theme {
	return &ui.Theme{Font: ui.DefaultFont, LineH: 12, FG: btFG, BG: btBG, Border: btBorder, Accent: chAcc, Dim: chGrid,
		Ok: chOk, Warn: chWarn, Bad: chBad}
}

func drawChart(c *Chart) *canvas {
	cv := newCanvas(int16(c.Width), int16(c.Height))
	ctx := ui.NewContext(cv, c.Width, c.Height, 0, 0)
	c.Draw(&ctx)
	return cv
}

// Each series is a trace in its own colour (the theme's palette in order), the
// first value at the left edge of the plot, Lo at the bottom row and Hi at the top.
func TestChartDrawsEachSeriesInItsColour(t *testing.T) {
	c := NewChart(40, 30, chTheme())
	c.Lo, c.Hi = 0, 100
	c.Series = []Series{
		{Samples: []int16{0, 0, 0, 0}},
		{Samples: []int16{100, 100, 100, 100}},
		{Samples: []int16{50, 50, 50, 50}, Color: chBad},
	}
	cv := drawChart(c)
	px, py, pw, ph := c.PlotBox()
	check.Equal(t, int16(0), px, "no labels: the plot starts at the left edge")
	check.Equal(t, int16(40), pw)

	check.Equal(t, chOk, cv.at(px+5, py+ph-1), "series 0 (Ok): Lo is the bottom row")
	check.Equal(t, chAcc, cv.at(px+5, py), "series 1 (Accent): Hi is the top row")
	mid := py + (ph-1)/2
	check.Equal(t, chBad, cv.at(px+5, mid+(ph-1)%2), "series 2 keeps its own colour")
}

// More samples than columns: a column shows the min..max of its samples, so a
// one-sample spike is never lost.
func TestChartKeepsASpikeBetweenColumns(t *testing.T) {
	c := NewChart(10, 21, chTheme())
	c.Lo, c.Hi = 0, 100
	s := make([]int16, 100)
	s[55] = 100 // inside column 5
	c.Series = []Series{{Samples: s}}
	cv := drawChart(c)
	px, py, _, _ := c.PlotBox()
	check.Equal(t, chOk, cv.at(px+5, py), "the spike reaches the top row of its column")
	if cv.at(px+2, py) == chOk {
		t.Error("the spike spread into another column")
	}
}

// Axes: a rule on the left and the bottom, a tick at every division, and the
// range's ends as numbers in a margin left of the plot.
func TestChartAxesAndLabels(t *testing.T) {
	c := NewChart(60, 40, chTheme())
	c.Lo, c.Hi = -50, 1000
	c.DivX, c.DivY = 4, 2
	c.YLabels = true
	cv := drawChart(c)
	px, py, pw, ph := c.PlotBox()
	if px < 12 || px >= 40 {
		t.Fatalf("the label margin is %d px, want room for 5 digits and under the widget", px)
	}
	check.Equal(t, int16(60)-px, pw)
	check.Equal(t, btBorder, cv.at(px, py+ph/2), "the y axis rule")
	check.Equal(t, btBorder, cv.at(px+pw/2, py+ph-1), "the x axis rule")
	check.Equal(t, btBorder, cv.at(px+pw/4, py+ph-3), "a tick on the x axis at a division")

	labelInk := 0
	for y := range c.Height {
		for x := range uint16(px) {
			if cv.at(int16(x), int16(y)) == btFG {
				labelInk++
			}
		}
	}
	check.Greater(t, labelInk, 10, "the range ends are written in the margin")
}

func TestChartWithoutLabelsGivesThePlotTheWholeWidget(t *testing.T) {
	c := NewChart(60, 40, chTheme())
	px, py, pw, ph := c.PlotBox()
	check.Equal(t, [4]int16{0, 0, 60, 40}, [4]int16{px, py, pw, ph})
}

func TestChartDrawAllocatesNothing(t *testing.T) {
	c := NewChart(80, 40, chTheme())
	c.Lo, c.Hi = -500, 500
	c.DivX, c.DivY = 5, 4
	c.YLabels = true
	s := make([]int16, 200)
	for i := range s {
		s[i] = int16(i*5 - 500)
	}
	c.Series = []Series{{Samples: s}, {Samples: s[:50]}}
	cv := newCanvas(80, 40)
	ctx := ui.NewContext(cv, 80, 40, 0, 0)
	uitest.ZeroAllocDraw(t, c, &ctx)
}

func TestAppendInt(t *testing.T) {
	for _, c := range []struct {
		v    int
		want string
	}{{0, "0"}, {7, "7"}, {10, "10"}, {-1, "-1"}, {1000, "1000"}, {-50, "-50"}, {32767, "32767"}, {-32768, "-32768"}} {
		check.Equal(t, c.want, string(appendInt(nil, c.v)))
	}
}
