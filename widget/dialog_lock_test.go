package widget

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	ui "github.com/itohio/tinygui"
)

// dialogCases are the three modes of Dialog and the sizes the layout takes:
// a popup (no options), a row of one and of two options, and a vertical choice of
// three and of five (the most a 160x110 canvas holds under a title and a line).
var dialogCases = []struct {
	name    string
	lines   []string
	options []string
}{
	{"popup", []string{"tinygui"}, nil},
	{"row1", []string{"Go on?"}, []string{"OK"}},
	{"row2", []string{"Reset?", "All demos restart."}, []string{"Yes", "No"}},
	{"vert3", []string{"Pattern"}, []string{"A", "Bee", "Cee cee"}},
	{"vert5", []string{"Pattern"}, []string{"One", "Two", "Three", "Four", "Five"}},
}

// dialogFrames draws every case at every selection, on a 160x110 canvas at (10, 4): the
// size of the dialog and a hash of the pixels.
func dialogFrames() map[string]string {
	th := &ui.Theme{Font: thFont, LineH: 12, FG: thFG, BG: thBG, Border: thTrack, Accent: thAcc}
	out := map[string]string{}
	for _, c := range dialogCases {
		for sel := 0; sel <= max(len(c.options)-1, 0); sel++ {
			d := NewDialog(th, "Title", c.lines, c.options, nil, nil)
			for range sel {
				d.Interact(ui.NEXT)
			}
			cv := newCanvas(160, 110)
			for i := range cv.px {
				cv.px[i] = thBG
			}
			ctx := ui.NewContext(cv, 160, 110, 10, 4)
			d.Draw(&ctx)
			out[fmt.Sprintf("%s/sel%d", c.name, sel)] = fmt.Sprintf("%dx%d %s", d.Width, d.Height, thHash(cv))
		}
	}
	return out
}

// dialogInteractions runs a command sequence on every case and records, for each
// call, what it returned and where the selection, the choice and the cancel
// stand: next, next, next, next (the end stops it), previous, up, left, down, right,
// a command it does not take, enter, then escape and back on a fresh dialog.
func dialogInteractions() map[string]string {
	th := &ui.Theme{Font: thFont, LineH: 12, FG: thFG, BG: thBG, Border: thTrack, Accent: thAcc}
	seq := []struct {
		name string
		cmd  ui.UserCommand
	}{
		{"next", ui.NEXT}, {"next", ui.NEXT}, {"next", ui.NEXT}, {"next", ui.NEXT},
		{"prev", ui.PREV}, {"up", ui.UP}, {"left", ui.LEFT}, {"down", ui.DOWN}, {"right", ui.RIGHT},
		{"idle", ui.IDLE}, {"enter", ui.ENTER},
	}
	out := map[string]string{}
	for _, c := range dialogCases {
		chosen, cancelled := -1, 0
		d := NewDialog(th, "Title", c.lines, c.options, func(i int) { chosen = i }, func() { cancelled++ })
		var log []string
		for _, s := range seq {
			r := d.Interact(s.cmd)
			log = append(log, fmt.Sprintf("%s=%v/sel%d/chosen%d/cancel%d", s.name, r, d.Highlighted(), chosen, cancelled))
		}
		out[c.name+"/seq"] = strings.Join(log, " ")
		for _, k := range []struct {
			name string
			cmd  ui.UserCommand
		}{{"esc", ui.ESC}, {"back", ui.BACK}} {
			chosen, cancelled = -1, 0
			d := NewDialog(th, "Title", c.lines, c.options, func(i int) { chosen = i }, func() { cancelled++ })
			d.Interact(ui.NEXT)
			r := d.Interact(k.cmd)
			out[c.name+"/"+k.name] = fmt.Sprintf("%v/sel%d/chosen%d/cancel%d", r, d.Highlighted(), chosen, cancelled)
		}
	}
	return out
}

// The pixel and behaviour lock for Dialog's three modes: the hashes and the call
// results below were taken before the layout moved into one helper; the split must
// leave them as they are.
func TestDialogDrawsAndInteractsAsLocked(t *testing.T) {
	for name, got := range map[string]map[string]string{"frame": dialogFrames(), "interaction": dialogInteractions()} {
		want := dialogLock[name]
		var keys []string
		for k := range got {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			if want[k] != got[k] {
				t.Errorf("%s %q: got %q, locked %q", name, k, got[k], want[k])
			}
		}
		if len(want) != len(got) {
			t.Errorf("%s: %d locked entries, %d produced", name, len(want), len(got))
		}
	}
}

var dialogLock = map[string]map[string]string{
	"frame": {
		"popup/sel0": "54x40 baa10500c1bb6ffa",
		"row1/sel0":  "48x52 ae8c9f0739da02c8",
		"row2/sel0":  "120x64 719e19f9298f48b6",
		"row2/sel1":  "120x64 2d69b887e7ec345f",
		"vert3/sel0": "62x76 127f2eaa4a99a147",
		"vert3/sel1": "62x76 f1c8fad517024874",
		"vert3/sel2": "62x76 14af87977c0cc9f9",
		"vert5/sel0": "54x100 a085602b3f2fc9ca",
		"vert5/sel1": "54x100 f912307de58cc169",
		"vert5/sel2": "54x100 1151d669c2865731",
		"vert5/sel3": "54x100 f6ab2a17e3014592",
		"vert5/sel4": "54x100 b5f6a7cb306975d6",
	},
	"interaction": {
		"popup/back": "true/sel0/chosen-1/cancel1",
		"popup/esc":  "true/sel0/chosen-1/cancel1",
		"popup/seq":  "next=true/sel0/chosen-1/cancel0 next=true/sel0/chosen-1/cancel0 next=true/sel0/chosen-1/cancel0 next=true/sel0/chosen-1/cancel0 prev=true/sel0/chosen-1/cancel0 up=true/sel0/chosen-1/cancel0 left=true/sel0/chosen-1/cancel0 down=true/sel0/chosen-1/cancel0 right=true/sel0/chosen-1/cancel0 idle=false/sel0/chosen-1/cancel0 enter=true/sel0/chosen-1/cancel1",
		"row1/back":  "true/sel0/chosen-1/cancel1",
		"row1/esc":   "true/sel0/chosen-1/cancel1",
		"row1/seq":   "next=true/sel0/chosen-1/cancel0 next=true/sel0/chosen-1/cancel0 next=true/sel0/chosen-1/cancel0 next=true/sel0/chosen-1/cancel0 prev=true/sel0/chosen-1/cancel0 up=true/sel0/chosen-1/cancel0 left=true/sel0/chosen-1/cancel0 down=true/sel0/chosen-1/cancel0 right=true/sel0/chosen-1/cancel0 idle=false/sel0/chosen-1/cancel0 enter=true/sel0/chosen0/cancel0",
		"row2/back":  "true/sel1/chosen-1/cancel1",
		"row2/esc":   "true/sel1/chosen-1/cancel1",
		"row2/seq":   "next=true/sel1/chosen-1/cancel0 next=true/sel1/chosen-1/cancel0 next=true/sel1/chosen-1/cancel0 next=true/sel1/chosen-1/cancel0 prev=true/sel0/chosen-1/cancel0 up=true/sel0/chosen-1/cancel0 left=true/sel0/chosen-1/cancel0 down=true/sel1/chosen-1/cancel0 right=true/sel1/chosen-1/cancel0 idle=false/sel1/chosen-1/cancel0 enter=true/sel1/chosen1/cancel0",
		"vert3/back": "true/sel1/chosen-1/cancel1",
		"vert3/esc":  "true/sel1/chosen-1/cancel1",
		"vert3/seq":  "next=true/sel1/chosen-1/cancel0 next=true/sel2/chosen-1/cancel0 next=true/sel2/chosen-1/cancel0 next=true/sel2/chosen-1/cancel0 prev=true/sel1/chosen-1/cancel0 up=true/sel0/chosen-1/cancel0 left=true/sel0/chosen-1/cancel0 down=true/sel1/chosen-1/cancel0 right=true/sel2/chosen-1/cancel0 idle=false/sel2/chosen-1/cancel0 enter=true/sel2/chosen2/cancel0",
		"vert5/back": "true/sel1/chosen-1/cancel1",
		"vert5/esc":  "true/sel1/chosen-1/cancel1",
		"vert5/seq":  "next=true/sel1/chosen-1/cancel0 next=true/sel2/chosen-1/cancel0 next=true/sel3/chosen-1/cancel0 next=true/sel4/chosen-1/cancel0 prev=true/sel3/chosen-1/cancel0 up=true/sel2/chosen-1/cancel0 left=true/sel1/chosen-1/cancel0 down=true/sel2/chosen-1/cancel0 right=true/sel3/chosen-1/cancel0 idle=false/sel3/chosen-1/cancel0 enter=true/sel3/chosen3/cancel0",
	},
}
