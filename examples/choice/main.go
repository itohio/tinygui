//go:build m5stickc

package main

import (
	"fmt"
	"image/color"
	"time"

	"machine"

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/container"
	"github.com/itohio/tinygui/examples/choice/icons"
	m5stick "github.com/itohio/tinygui/examples/m5stick"
	"github.com/itohio/tinygui/gesture"
	"github.com/itohio/tinygui/layout"
	"github.com/itohio/tinygui/widget"
	"tinygo.org/x/drivers"
	"tinygo.org/x/tinyfont"
)

const (
	displayWidth  = 240
	displayHeight = 135

	// button ids in the gesture detector
	buttonSelect uint8 = 0
	buttonAdjust uint8 = 1
)

// pinReader turns one pin's level changes into press and release edges for
// the gesture detector. The 33 ms loop period is the debounce: the level is
// read once per loop, so a change is taken as an edge when two consecutive
// reads differ.
type pinReader struct {
	id        uint8
	pin       machine.Pin
	activeLow bool
	pressed   bool
}

func newButton(id uint8, pin machine.Pin, activeLow bool) *pinReader {
	pin.Configure(machine.PinConfig{Mode: machine.PinInputPullup})
	return &pinReader{id: id, pin: pin, activeLow: activeLow}
}

// poll feeds the detector an edge when the pin changed since the last call.
func (b *pinReader) poll(d *gesture.Detector, nowMs uint32) {
	pressed := b.pin.Get() != b.activeLow
	if pressed == b.pressed {
		return
	}
	b.pressed = pressed
	d.Feed(gesture.Edge{Button: b.id, Pressed: pressed, AtMs: nowMs})
}

// screen is the display this example needs: pixels, Display, and a fill.
type screen interface {
	drivers.Displayer
	FillScreen(color.RGBA)
}

func configureDisplay() screen {
	m5stick.InitPower()
	display := m5stick.NewDisplay()
	display.FillScreen(color.RGBA{0, 0, 0, 255})
	return display
}

type navigatorStatus struct {
	choice *container.ScrollChoice
	titles []string
	status *string
}

func (s navigatorStatus) OnNavigatorEvent(ev ui.NavigatorEvent) {
	if s.choice == nil {
		return
	}
	idx := s.choice.Index()
	if idx < 0 || idx >= len(s.titles) {
		return
	}
	switch ev.Type {
	case ui.NavigatorEventFocusChanged:
		*s.status = fmt.Sprintf("Focus: %s", s.titles[idx])
	case ui.NavigatorEventActivated:
		*s.status = fmt.Sprintf("Editing: %s", s.titles[idx])
	case ui.NavigatorEventDeactivated:
		*s.status = fmt.Sprintf("Saved: %s", s.titles[idx])
	}
}

func main() {
	display := configureDisplay()

	selectButton := newButton(buttonSelect, m5stick.BtnSide, true)
	adjustButton := newButton(buttonAdjust, m5stick.BtnMain, true)
	detector := gesture.New()

	modes := []string{"Manual", "Schedule", "Vacation"}
	modeIndex := 0

	iconNames := []string{"Aquarium", "Filter", "Feeder", "Thermometer"}
	iconIndex := 0

	updateSummary := func() string {
		return fmt.Sprintf("Mode: %s | Icon: %s", modes[modeIndex], iconNames[iconIndex])
	}

	summaryText := updateSummary()

	labelChoice := widget.NewInteractiveLabelChoice(120, 18, modes,
		widget.WithLabelChoiceIndex(&modeIndex),
		widget.WithLabelChoiceChange(func(i int, _ string) {
			modeIndex = i
			summaryText = updateSummary()
		}),
	)

	iconWidgets := []ui.Widget{
		widget.NewBitmap16(icons.AquariumWidth, icons.AquariumHeight, icons.AquariumPng),
		widget.NewBitmap16(icons.AquariumWidth, icons.AquariumHeight, icons.FilterPng),
		widget.NewBitmap16(icons.AquariumWidth, icons.AquariumHeight, icons.FoodPng),
		widget.NewBitmap16(icons.AquariumWidth, icons.AquariumHeight, icons.ThermometerPng),
	}

	iconChoice := widget.NewInteractiveWidgetChoice[ui.Widget](icons.AquariumWidth, icons.AquariumHeight, iconWidgets,
		widget.WithWidgetChoiceIndex[ui.Widget](&iconIndex),
		widget.WithWidgetChoiceChange(func(i int, _ ui.Widget) {
			iconIndex = i
			summaryText = updateSummary()
		}),
	)

	choiceTitles := []string{"Feeder mode", "Status icon"}
	statusText := "Press Side to focus, Main to adjust"

	choices := container.NewScrollChoice(displayWidth-20, icons.AquariumHeight+60, layout.VList(12), []ui.Widget{labelChoice, iconChoice},
		container.WithScrollChoiceChange(func(i int, _ ui.Widget) {
			if i >= 0 && i < len(choiceTitles) {
				statusText = fmt.Sprintf("Focus: %s", choiceTitles[i])
			}
		}),
	)
	choices.SetIndex(0)

	statusLabel := widget.NewLabel(displayWidth-20, 14, &tinyfont.TomThumb, func() string { return statusText }, color.RGBA{200, 200, 0, 255})
	summaryLabel := widget.NewLabel(displayWidth-20, 14, &tinyfont.TomThumb, func() string { return summaryText }, color.RGBA{220, 220, 220, 255})

	updateFocusStatus := func() {
		if idx := choices.Index(); idx >= 0 && idx < len(choiceTitles) {
			statusText = fmt.Sprintf("Focus: %s", choiceTitles[idx])
		}
	}

	root := container.New[ui.Widget](displayWidth, displayHeight,
		container.WithPadding[ui.Widget](10, 10),
		container.WithLayout[ui.Widget](layout.VList(12)),
		container.WithChildren[ui.Widget](choices, statusLabel, summaryLabel),
	)

	navigator := ui.NewNavigator(root)
	navigator.AddObserver(navigatorStatus{choice: choices, titles: choiceTitles, status: &statusText})
	navigator.Focus(0)
	updateFocusStatus()

	ctx := ui.NewContext(display, displayWidth, displayHeight, 0, 0)
	draw := func() {
		display.FillScreen(color.RGBA{0, 0, 0, 255})
		root.Draw(&ctx)
		_ = display.Display()
	}

	for {
		nowMs := uint32(time.Now().UnixMilli())
		selectButton.poll(detector, nowMs)
		adjustButton.poll(detector, nowMs)
		detector.Tick(nowMs)

		for g, ok := detector.Next(); ok; g, ok = detector.Next() {
			switch g.Button {
			case buttonSelect:
				// Inverted against the old tracker, which fired on release: a hold
				// used to mean cancel (1500 ms or more, Ultra, ESC). Now a hold
				// commits at 600 ms, while still held (Long, ENTER), and cancel
				// (ESC) is a double click (Double).
				switch g.Kind {
				case gesture.Short:
					if current := navigator.Current(); current != nil && !choices.Active() {
						current.Interact(ui.NEXT)
					}
				case gesture.Long: // fires while the button is held, not on release
					if choices.Active() {
						if current := navigator.Current(); current != nil {
							current.Interact(ui.ENTER)
						}
						navigator.Back()
						updateFocusStatus()
					} else {
						navigator.Enter()
					}
				case gesture.Double:
					if choices.Active() {
						if current := navigator.Current(); current != nil {
							current.Interact(ui.ESC)
						}
						navigator.Back()
						updateFocusStatus()
					}
				}
			case buttonAdjust:
				// Inverted against the old tracker, which fired on release: a hold
				// used to mean cancel (1500 ms or more, Ultra, BACK). Now a hold
				// steps down at 600 ms, while still held (Long, DOWN), and cancel
				// (BACK) is a double click (Double).
				switch g.Kind {
				case gesture.Short:
					if choices.Active() {
						if current := navigator.Current(); current != nil {
							current.Interact(ui.UP)
						}
					}
				case gesture.Long: // fires while the button is held, not on release
					if choices.Active() {
						if current := navigator.Current(); current != nil {
							current.Interact(ui.DOWN)
						}
					}
				case gesture.Double:
					if choices.Active() {
						if current := navigator.Current(); current != nil {
							current.Interact(ui.BACK)
						}
						navigator.Back()
						updateFocusStatus()
					}
				}
			}
		}

		draw()
		time.Sleep(33 * time.Millisecond)
	}
}
