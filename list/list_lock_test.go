package list_test

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"testing"

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/draw"
	"github.com/itohio/tinygui/fb"
	"github.com/itohio/tinygui/list"
)

// lockRows is eight rows, longer than the window of four: values, an icon, a dotted row.
func lockRows() []*list.Row {
	n := 7
	return []*list.Row{
		{Label: "Gain", Icon: draw.Bitmap1{"#.#", ".#.", "#.#"}, Static: true, Value: list.IntValue(&n)},
		{Label: "Tone", Static: true, Value: list.IntValue(&n)},
		{Label: "Mute", Static: true, Dim: func() bool { return true }},
		{Label: "Level", Static: true},
		{Label: "Delay", Static: true, Value: list.IntValue(&n)},
		{Label: "Reverb", Static: true},
		{Label: "Mix", Static: true},
		{Label: "About", Static: true},
	}
}

func frameHash(m *fb.Mono) string {
	h := sha256.Sum256(m.Bytes())
	return hex.EncodeToString(h[:])[:12]
}

// lockFrames draws a list of eight rows in a window of four at the top, scrolled
// through the middle to the end and back (cursor and window moved by SetIndex and by
// Interact), for the pedal's inverted rows and for boxed rows that wrap.
func lockFrames() []string {
	var out []string
	for _, v := range []struct {
		name string
		set  func(*list.Metrics)
	}{
		{"inverted", func(m *list.Metrics) {}},
		{"boxed-wrap", func(m *list.Metrics) { m.Row, m.RowH, m.Gap, m.Wrap = list.RowBoxed, 14, 2, true }},
		{"titled", func(m *list.Metrics) { m.TitleH, m.Window = 12, 3 }},
	} {
		style := pedalStyle()
		v.set(&style)
		l := list.New(nil, style, list.Title{Icon: draw.Bitmap1{"###", "#.#", "###"}, Name: "Rig"}, lockRows()...)
		m := fb.NewMono(128, 64, fb.Pages)
		step := func(what string) {
			m.Clear(fb.Dark)
			ctx := ui.NewContext(m, 128, 64, 0, 0)
			l.Draw(&ctx)
			out = append(out, fmt.Sprintf("%s %s idx%d top%d %s", v.name, what, l.Index(), l.Top(), frameHash(m)))
		}
		step("new")
		for _, i := range []int{1, 3, 4, 5, 7, 6, 2, 0} {
			l.SetIndex(i)
			step(fmt.Sprintf("set%d", i))
		}
		for _, c := range []struct {
			n string
			c ui.UserCommand
		}{{"next", ui.NEXT}, {"next", ui.NEXT}, {"prev", ui.PREV}, {"prev", ui.PREV}, {"prev", ui.PREV}} {
			out = append(out, fmt.Sprintf("%s %s=%v", v.name, c.n, l.Interact(c.c)))
			step(c.n)
		}
		l.SetIndex(99) // outside the rows: ignored
		step("set99")
		l.Reset()
		step("reset")
	}
	return out
}

// lockPanics runs every invalid List New refuses and records the panic text exactly.
func lockPanics() []string {
	do := func() bool { return true }
	noWindow, noRowH := pedalStyle(), pedalStyle()
	noWindow.Window = 0
	noRowH.RowH = 0
	child := list.New(nil, pedalStyle(), list.Title{}, static("c"))
	cases := []struct {
		name string
		f    func()
	}{
		{"window", func() { list.New(nil, noWindow, list.Title{}, static("a")) }},
		{"row height", func() { list.New(nil, noRowH, list.Title{}, static("a")) }},
		{"nil row", func() { list.New(nil, pedalStyle(), list.Title{}, static("a"), nil) }},
		{"nil first", func() { list.New(nil, pedalStyle(), list.Title{}, nil, &list.Row{Label: "idle"}) }},
		{"no action", func() { list.New(nil, pedalStyle(), list.Title{}, &list.Row{Label: "idle"}) }},
		{"no action first of two bad", func() {
			list.New(nil, pedalStyle(), list.Title{}, &list.Row{Label: "first"}, &list.Row{Label: "second", Do: do, Back: true})
		}},
		{"do and back", func() {
			list.New(nil, pedalStyle(), list.Title{}, static("a"), &list.Row{Label: "both", Do: do, Back: true})
		}},
		{"child and static", func() {
			list.New(nil, pedalStyle(), list.Title{}, &list.Row{Label: "cs", Child: child, Static: true})
		}},
		{"three", func() {
			list.New(nil, pedalStyle(), list.Title{}, &list.Row{Label: "all", Do: do, Back: true, Static: true})
		}},
		{"four", func() {
			list.New(nil, pedalStyle(), list.Title{}, &list.Row{Label: "all", Child: child, Do: do, Back: true, Static: true})
		}},
		{"label with a quote", func() { list.New(nil, pedalStyle(), list.Title{}, &list.Row{Label: `say "hi"`}) }},
		{"int value", func() { list.IntValue(nil) }},
		{"valid", func() {
			list.New(nil, pedalStyle(), list.Title{}, static("a"), &list.Row{Label: "d", Do: do}, &list.Row{Label: "b", Back: true}, &list.Row{Label: "c", Child: child})
		}},
	}
	var out []string
	for _, c := range cases {
		func() {
			defer func() { out = append(out, fmt.Sprintf("%s: %v", c.name, recover())) }()
			c.f()
		}()
	}
	return out
}

// lockBack drives Back rows through a navigator over three nested lists (built
// bottom-up, the navigator bound once on the root), then rebinds, unbinds and tries a
// Back row that no list has bound.
func lockBack() []string {
	var out []string
	rec := func(what string, args ...any) { out = append(out, what+": "+strings.TrimSpace(fmt.Sprintln(args...))) }
	deep := list.New(nil, pedalStyle(), list.Title{}, &list.Row{Label: "BACK", Back: true}, static("z"))
	mid := list.New(nil, pedalStyle(), list.Title{}, &list.Row{Label: "deep", Child: deep}, &list.Row{Label: "BACK", Back: true})
	root := list.New(nil, pedalStyle(), list.Title{}, &list.Row{Label: "mid", Child: mid}, static("x"))
	nav := ui.NewNavigator(root)
	root.SetNavigator(nav)
	rec("enter mid", nav.Enter(), "depth", nav.Depth())
	rec("enter deep", nav.Enter(), "depth", nav.Depth())
	rec("back row in deep", nav.Enter(), "depth", nav.Depth())
	rec("next", nav.Next(), "depth", nav.Depth())
	rec("back row in mid", nav.Enter(), "depth", nav.Depth())
	rec("enter on the root's static row", nav.Next(), nav.Enter(), "depth", nav.Depth())

	// Interact(ENTER) reaches the same Back row without the navigator's Enter
	root.Reset()
	mid.Reset()
	deep.Reset()
	nav2 := ui.NewNavigator(root)
	root.SetNavigator(nav2) // rebound: the old navigator is no longer the one
	nav2.Enter()            // into mid
	nav2.Enter()            // into deep
	rec("rebound: depth", nav2.Depth(), "old navigator depth", nav.Depth())
	rec("interact ENTER on deep's back row", deep.Interact(ui.ENTER), "depth", nav2.Depth(), "old", nav.Depth())

	root.SetNavigator(nil) // unbound: Back rows do nothing
	nav2.Enter()           // deep again (mid's cursor is on it)
	rec("unbound", mid.Interact(ui.ENTER), deep.Interact(ui.ENTER), "depth", nav2.Depth())

	// a Back row that is in no list
	lone := &list.Row{Label: "BACK", Back: true}
	rec("lone back row", lone.Activate())
	loneList := list.New(nil, pedalStyle(), list.Title{}, lone)
	rec("lone list, no navigator", loneList.Interact(ui.ENTER))
	nav3 := ui.NewNavigator(loneList)
	loneList.SetNavigator(nav3)
	rec("lone list, bound", loneList.Interact(ui.ENTER), "depth", nav3.Depth())
	return out
}

// The behaviour and pixel lock for List: a long list's frame at every step of
// scrolling, the exact text of every panic New raises, and what Back rows do with the
// navigator bound, rebound, unbound and never bound. The lines below were taken before
// row validation and the Back row's navigator moved out of List; the split must leave
// them as they are.
func TestListStepsAsLocked(t *testing.T) {
	for name, got := range map[string][]string{"frames": lockFrames(), "panics": lockPanics(), "back": lockBack()} {
		want := listLock[name]
		if len(got) != len(want) {
			t.Errorf("%s: %d lines locked, %d produced", name, len(want), len(got))
		}
		for i := range got {
			w := ""
			if i < len(want) {
				w = want[i]
			}
			if got[i] != w {
				t.Errorf("%s line %d:\n   got  %q\n   lock %q", name, i, got[i], strings.TrimSpace(w))
			}
		}
	}
}

var listLock = map[string][]string{
	"frames": {
		"inverted new idx0 top0 73f787d0c258",
		"inverted set1 idx1 top0 110481209bc3",
		"inverted set3 idx3 top2 f6190d09b121",
		"inverted set4 idx4 top3 7fb11f290a90",
		"inverted set5 idx5 top4 5be49b16cbfb",
		"inverted set7 idx7 top4 d1a34b893828",
		"inverted set6 idx6 top4 be72d6c9c107",
		"inverted set2 idx2 top1 d2bfeb06074d",
		"inverted set0 idx0 top0 73f787d0c258",
		"inverted next=true",
		"inverted next idx1 top0 110481209bc3",
		"inverted next=true",
		"inverted next idx2 top1 d2bfeb06074d",
		"inverted prev=true",
		"inverted prev idx1 top0 110481209bc3",
		"inverted prev=true",
		"inverted prev idx0 top0 73f787d0c258",
		"inverted prev=true",
		"inverted prev idx0 top0 73f787d0c258",
		"inverted set99 idx0 top0 73f787d0c258",
		"inverted reset idx0 top0 73f787d0c258",
		"boxed-wrap new idx0 top0 b372d4876aaf",
		"boxed-wrap set1 idx1 top0 1d209d8e40a4",
		"boxed-wrap set3 idx3 top2 5e11fbcf9e43",
		"boxed-wrap set4 idx4 top3 a15ac125c1f3",
		"boxed-wrap set5 idx5 top4 16ada401bb84",
		"boxed-wrap set7 idx7 top4 fb26687a5787",
		"boxed-wrap set6 idx6 top4 00112ce1d832",
		"boxed-wrap set2 idx2 top1 84965be1fd6e",
		"boxed-wrap set0 idx0 top0 b372d4876aaf",
		"boxed-wrap next=true",
		"boxed-wrap next idx1 top0 1d209d8e40a4",
		"boxed-wrap next=true",
		"boxed-wrap next idx2 top1 84965be1fd6e",
		"boxed-wrap prev=true",
		"boxed-wrap prev idx1 top0 1d209d8e40a4",
		"boxed-wrap prev=true",
		"boxed-wrap prev idx0 top0 b372d4876aaf",
		"boxed-wrap prev=true",
		"boxed-wrap prev idx7 top4 fb26687a5787",
		"boxed-wrap set99 idx7 top4 fb26687a5787",
		"boxed-wrap reset idx0 top0 b372d4876aaf",
		"titled new idx0 top0 1ff839757f11",
		"titled set1 idx1 top0 fb7357e302c2",
		"titled set3 idx3 top2 dd83e8b910fe",
		"titled set4 idx4 top3 c7083445eb5f",
		"titled set5 idx5 top4 626e03bc9e62",
		"titled set7 idx7 top5 71a4c0c02320",
		"titled set6 idx6 top5 4fa8ef251234",
		"titled set2 idx2 top1 cddfe3474c99",
		"titled set0 idx0 top0 1ff839757f11",
		"titled next=true",
		"titled next idx1 top0 fb7357e302c2",
		"titled next=true",
		"titled next idx2 top1 cddfe3474c99",
		"titled prev=true",
		"titled prev idx1 top0 fb7357e302c2",
		"titled prev=true",
		"titled prev idx0 top0 1ff839757f11",
		"titled prev=true",
		"titled prev idx0 top0 1ff839757f11",
		"titled set99 idx0 top0 1ff839757f11",
		"titled reset idx0 top0 1ff839757f11",
	},
	"panics": {
		"window: list.New: Window 0 and RowH 16 must be at least 1",
		"row height: list.New: Window 4 and RowH 0 must be at least 1",
		"nil row: list.New: row 1 is nil",
		"nil first: list.New: row 0 is nil",
		"no action: list.New: row 0 \"idle\" must have exactly one of Child, Do, Back, Static, has 0",
		"no action first of two bad: list.New: row 0 \"first\" must have exactly one of Child, Do, Back, Static, has 0",
		"do and back: list.New: row 1 \"both\" must have exactly one of Child, Do, Back, Static, has 2",
		"child and static: list.New: row 0 \"cs\" must have exactly one of Child, Do, Back, Static, has 2",
		"three: list.New: row 0 \"all\" must have exactly one of Child, Do, Back, Static, has 3",
		"four: list.New: row 0 \"all\" must have exactly one of Child, Do, Back, Static, has 4",
		"label with a quote: list.New: row 0 \"say \\\"hi\\\"\" must have exactly one of Child, Do, Back, Static, has 0",
		"int value: list.IntValue: nil pointer",
		"valid: <nil>",
	},
	"back": {
		"enter mid: true depth 2",
		"enter deep: true depth 3",
		"back row in deep: true depth 2",
		"next: true depth 2",
		"back row in mid: true depth 1",
		"enter on the root's static row: true false depth 1",
		"rebound: depth: 3 old navigator depth 1",
		"interact ENTER on deep's back row: true depth 2 old 1",
		"unbound: false false depth 3",
		"lone back row: false",
		"lone list, no navigator: false",
		"lone list, bound: true depth 1",
	},
}
