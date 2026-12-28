package widget

import (
	"image/color"
	"testing"

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/internal/check"
	"tinygo.org/x/tinyfont"
)

func buildLabel(text string) *Label {
	lbl := NewLabel(32, 12, &tinyfont.TomThumb, nil, color.RGBA{255, 255, 255, 255})
	lbl.SetText(text)
	return lbl
}

func TestInteractiveSelectorCyclesStrings(t *testing.T) {
	items := []string{"First", "Second", "Third"}
	idx := 1
	var notifiedIndex int
	var notifiedValue string

	selector := NewInteractiveSelector(items,
		WithSelectorIndex[string](&idx),
		WithSelectorChange[string](func(i int, value string) {
			notifiedIndex = i
			notifiedValue = value
		}),
	)

	current, ok := selector.Current()
	check.True(t, ok)
	check.Equal(t, "Second", current)

	check.True(t, selector.Handle(ui.UP))
	check.Equal(t, 2, idx)
	check.Equal(t, 2, notifiedIndex)
	check.Equal(t, "Third", notifiedValue)

	check.True(t, selector.Handle(ui.UP))
	check.Equal(t, 0, idx)
	current, _ = selector.Current()
	check.Equal(t, "First", current)

	check.True(t, selector.Handle(ui.DOWN))
	check.Equal(t, 2, idx)
}

func TestInteractiveSelectorDisabled(t *testing.T) {
	items := []string{"Only"}
	selector := NewInteractiveSelector(items, WithSelectorDisabled[string]())

	check.False(t, selector.Enabled())
	check.False(t, selector.Handle(ui.UP))

	selector.SetEnabled(true)
	check.True(t, selector.Enabled())
	check.True(t, selector.Handle(ui.UP))
}

func TestInteractiveLabelChoiceUpdatesLabel(t *testing.T) {
	items := []string{"Alpha", "Beta"}
	idx := 0
	choice := NewInteractiveLabelChoice(40, 12, items,
		WithLabelChoiceIndex(&idx),
		WithLabelChoiceFont(&tinyfont.TomThumb),
		WithLabelChoiceColor(color.RGBA{255, 255, 255, 255}),
	)

	check.Equal(t, "Alpha", choice.currentText())
	check.True(t, choice.Interact(ui.UP))
	check.Equal(t, "Beta", choice.currentText())

	ctx := ui.NewContext(mockDisplay{}, 40, 12, 0, 0)
	notPanics(t, func() { choice.Draw(&ctx) })
}

func TestInteractiveIconChoiceUpdatesImage(t *testing.T) {
	images := []string{"icon0", "icon1"}
	idx := 0
	var notifiedIndex int
	var notifiedValue string

	choice := NewInteractiveIconChoice(16, 16, images,
		WithIconChoiceIndex(&idx),
		WithIconChoiceChange(func(i int, v string) {
			notifiedIndex = i
			notifiedValue = v
		}),
	)

	check.Equal(t, "icon0", choice.Image())
	check.True(t, choice.Interact(ui.UP))
	check.Equal(t, "icon1", choice.Image())
	check.Equal(t, 1, notifiedIndex)
	check.Equal(t, "icon1", notifiedValue)
}

func TestInteractiveWidgetChoiceCyclesWidgets(t *testing.T) {
	widgets := []*Label{buildLabel("A"), buildLabel("B")}
	choice := NewInteractiveWidgetChoice[*Label](32, 12, widgets)
	choice.SetSelected(true)

	check.True(t, widgets[0].Selected())
	check.True(t, choice.Interact(ui.UP))
	check.True(t, widgets[1].Selected())
}

// A label choice bound to an index shows that index when something else
// changes it (the Tufty fire's gravity, turned in full screen, kept reading
// "down" on its page).
func TestLabelChoiceFollowsItsBoundIndex(t *testing.T) {
	idx := 0
	c := NewInteractiveLabelChoice(60, 10, []string{"down", "left", "up"}, WithLabelChoiceIndex(&idx))
	check.Equal(t, "down", c.Label.Text())
	idx = 2
	check.Equal(t, "up", c.Label.Text())
	c.Interact(ui.UP) // and editing still writes it back
	check.Equal(t, 0, idx)
	check.Equal(t, "down", c.Label.Text())
}

// Sync re-reads the bound index: a change made behind the selector's back shows
// in Current, without the caller reaching into its fields.
func TestSelectorSyncFollowsTheBoundIndex(t *testing.T) {
	idx := 0
	s := NewInteractiveSelector([]string{"a", "b", "c"}, WithSelectorIndex[string](&idx))
	idx = 2
	s.Sync()
	if v, _ := s.Current(); v != "c" {
		t.Fatalf("after Sync current is %q, want c", v)
	}
}

// changeLog records every change a selector reports, with its value.
type changeLog struct {
	at  []int
	val []string
}

func (c *changeLog) fn() func(int, string) {
	return func(i int, v string) { c.at, c.val = append(c.at, i), append(c.val, v) }
}

// Next from the last item selects the first, previous from the first selects
// the last, with every command that means next or previous, and the change
// callback fires once per press with the new index and value.
func TestInteractiveSelectorWrapsAtBothEndsAndNotifiesOncePerPress(t *testing.T) {
	items := []string{"a", "b", "c"}
	for _, cmd := range []ui.UserCommand{ui.UP, ui.NEXT, ui.RIGHT, ui.LONG_UP} {
		idx := 2
		var log changeLog
		s := NewInteractiveSelector(items, WithSelectorIndex[string](&idx), WithSelectorChange[string](log.fn()))
		check.Equal(t, 0, len(log.at), "no callback at construction")
		check.True(t, s.Handle(cmd))
		check.Equal(t, 0, idx, "next from the last item, command", cmd)
		check.Equal(t, 0, s.Index())
		check.Equal(t, 1, len(log.at))
		check.Equal(t, 0, log.at[0])
		check.Equal(t, "a", log.val[0])
	}
	for _, cmd := range []ui.UserCommand{ui.DOWN, ui.PREV, ui.LEFT, ui.LONG_DOWN} {
		idx := 0
		var log changeLog
		s := NewInteractiveSelector(items, WithSelectorIndex[string](&idx), WithSelectorChange[string](log.fn()))
		check.True(t, s.Handle(cmd))
		check.Equal(t, 2, idx, "previous from the first item, command", cmd)
		check.Equal(t, 1, len(log.at))
		check.Equal(t, 2, log.at[0])
		check.Equal(t, "c", log.val[0])
	}

	s := NewInteractiveSelector(items) // no bound index: the selector keeps its own
	check.True(t, s.Handle(ui.DOWN))
	check.Equal(t, 2, s.Index())
	check.False(t, s.Handle(ui.ENTER))
}

// A bound index outside the items is clamped (not wrapped), at both ends: when
// the selector is built, on ESC, BACK and Sync, and written back, without a
// callback. A press starts from the selector's own index: a bound index that was
// changed behind its back counts only once Sync (or ESC) has read it.
func TestInteractiveSelectorClampsAnOutOfRangeBoundIndex(t *testing.T) {
	items := []string{"a", "b", "c"}
	for _, c := range []struct{ in, want int }{{3, 2}, {4, 2}, {99, 2}, {-1, 0}, {-5, 0}} {
		idx := c.in
		s := NewInteractiveSelector(items, WithSelectorIndex[string](&idx))
		check.Equal(t, c.want, idx, "built with", c.in)
		check.Equal(t, c.want, s.Index())
	}

	for name, reload := range map[string]func(*InteractiveSelector[string]) bool{
		"ESC":  func(s *InteractiveSelector[string]) bool { return s.Handle(ui.ESC) },
		"BACK": func(s *InteractiveSelector[string]) bool { return s.Handle(ui.BACK) },
		"Sync": func(s *InteractiveSelector[string]) bool { s.Sync(); return true },
		"Reset": func(s *InteractiveSelector[string]) bool {
			s.Reset(false)
			return true
		},
	} {
		for _, c := range []struct{ in, want int }{{9, 2}, {-9, 0}} {
			idx := 1
			var log changeLog
			s := NewInteractiveSelector(items, WithSelectorIndex[string](&idx), WithSelectorChange[string](log.fn()))
			idx = c.in
			check.True(t, reload(s), name)
			check.Equal(t, c.want, idx, name, "with", c.in)
			check.Equal(t, c.want, s.Index())
			check.Equal(t, 0, len(log.at), name+" does not notify")
		}
	}

	idx := 0
	s := NewInteractiveSelector(items, WithSelectorIndex[string](&idx))
	idx = 2 // behind the selector's back: its own index is still 0
	check.True(t, s.Handle(ui.UP))
	check.Equal(t, 1, idx)
	check.Equal(t, 1, s.Index())
}

// A disabled selector, and one without items, consume nothing: not even ESC;
// the index and the callback stay as they were.
func TestInteractiveSelectorDisabledOrEmptyConsumesNothing(t *testing.T) {
	idx := 0
	var log changeLog
	s := NewInteractiveSelector([]string{"a", "b"}, WithSelectorIndex[string](&idx), WithSelectorChange[string](log.fn()), WithSelectorDisabled[string]())
	for _, cmd := range []ui.UserCommand{ui.UP, ui.DOWN, ui.ESC, ui.BACK} {
		check.False(t, s.Handle(cmd), "disabled, command", cmd)
	}
	check.Equal(t, 0, idx)
	check.Equal(t, 0, len(log.at))
	s.SetEnabled(true)
	check.True(t, s.Handle(ui.UP))
	check.Equal(t, 1, idx)
	check.Equal(t, 1, len(log.at))

	empty := NewInteractiveSelector[string](nil)
	check.False(t, empty.Handle(ui.UP))
	check.False(t, empty.Handle(ui.ESC))
	_, ok := empty.Current()
	check.False(t, ok)
}
