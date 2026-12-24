// Package list is a windowed list of rows with a cursor: a menu, a parameter
// list, a settings page. It has node, leaf and toggle rows, the window rule and
// the menu and list drawing in one widget, with a wrapping cursor and boxed rows
// as options.
//
// A List is a ui.Navigable, so ui.Navigator walks into nested lists: a row with a
// Child shows the child list as its item. It draws only the rows in its window;
// the cursor row is inverted (or filled, with RowBoxed); a scrollbar shows when
// there are more rows than the window.
//
// # Going up
//
// A Row{Back: true} goes up one level, as the navigator's Back does. The
// navigator is reached through SetNavigator, called once on the root list after
// ui.NewNavigator(root), so the lists need not know the navigator when they are
// built and the app writes no back func.
//
// # Build order
//
// A list holds the lists its rows open, so children are built before parents
// (bottom-up). Everything is allocated at setup.
//
// Allocation: New allocates once; Draw and Interact allocate nothing. Row values
// are appended into a fixed buffer (IntValue is the ready-made one), never built
// as strings. The list draws on the display of its context, which must be an
// fb.Canvas.
package list

import (
	"strconv"

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/draw"
	"github.com/itohio/tinygui/fb"
)

// Row is one line of a List. Exactly one of Child, Do, Back and Static must be
// set: New panics otherwise (a row that does nothing, or two things, is a bug at
// setup, not a silent dead row). A Row is an ui.Activator: the navigator's Enter
// runs Do or goes Back (a Child row is entered, as a list, instead).
type Row struct {
	ui.WidgetBase
	// Icon is drawn at the left of the row, when not nil.
	Icon draw.Bitmap1
	// Label is the row's name.
	Label string
	// Value appends the text shown at the right edge to dst (at most 24 bytes)
	// and returns it (strconv.AppendInt style); nil for none. It is called every
	// draw and must not allocate. IntValue is the ready-made one for an int.
	Value func(dst []byte) []byte

	// Child is the list this row opens.
	Child *List
	// Do runs when the row is activated. It reports whether it was handled.
	Do func() bool
	// Back makes the row go up one level (the bound navigator's Back).
	Back bool
	// Static is a row that only shows a label and a value.
	Static bool

	// Dim, when it returns true, draws the row dotted (the effect another
	// effect's SOLO silences).
	Dim func() bool

	// Paint, when not nil, draws the app's own part of the row: it is called
	// after the icon, label, value and Dim, and before the cursor invert, so the
	// cursor row's paint is inverted with the rest. x, y, w, h is the row's
	// rectangle in display pixels (h is Metrics.RowH) and cursor says whether the
	// row is the cursor row (a RowBoxed cursor row is filled, so draw in the
	// background colour then). It must not allocate: it runs every frame. Rows
	// without it draw as before.
	Paint func(c fb.Canvas, x, y, w, h int16, cursor bool)

	// nav is the navigator a Back row goes up through, bound by List.SetNavigator.
	nav *ui.Navigator
}

// Draw implements ui.Widget and draws nothing: the List draws its rows.
func (r *Row) Draw(ui.Context) {}

var _ ui.Activator = (*Row)(nil)

// Activate implements ui.Activator.
func (r *Row) Activate() bool {
	switch {
	case r.Do != nil:
		return r.Do()
	case r.Back:
		return r.nav != nil && r.nav.Back()
	}
	return false
}

// validate panics, with the row's place i in its list in the text, when the row is
// nil or does not have exactly one of Child, Do, Back and Static. It is called by New.
//
// Setup only: nothing else calls it. The marker below tells the allocation report
// (tools that read tinygo -print-allocs) that.
//
//tinygui:setup
func (r *Row) validate(i int) {
	if r == nil {
		panic("list.New: row " + strconv.Itoa(i) + " is nil")
	}
	n := 0
	for _, set := range [...]bool{r.Child != nil, r.Do != nil, r.Back, r.Static} {
		if set {
			n++
		}
	}
	if n != 1 {
		panic("list.New: row " + strconv.Itoa(i) + " " + strconv.Quote(r.Label) + " must have exactly one of Child, Do, Back, Static, has " + strconv.Itoa(n))
	}
}

// IntValue is a Value that shows *p in decimal: the common case, so that an app
// does not reach for strconv.Itoa and allocate a string every frame. It panics
// when p is nil. Setup only: it allocates the closure; the closure itself does not.
//
//tinygui:setup
func IntValue(p *int) func(dst []byte) []byte {
	if p == nil {
		panic("list.IntValue: nil pointer")
	}
	return func(dst []byte) []byte { return strconv.AppendInt(dst, int64(*p), 10) }
}

// RowStyle is how a row and the cursor look.
type RowStyle uint8

const (
	// RowInverted draws the rows as text on the background and inverts the
	// cursor row.
	RowInverted RowStyle = iota
	// RowBoxed draws every row as an outlined box, the cursor row filled with
	// the text in the background colour (EasyRobot's demo menu).
	RowBoxed
)

// Metrics sets the geometry of a List: sizes are pixels unless stated. The
// colours and the font are the ui.Theme the list is built with.
// DefaultMetrics(w, h) gives working ones for a display; set fields to override.
type Metrics struct {
	// Row selects the row look.
	Row RowStyle
	// RowH is the height of a row; Gap is the space between rows (either style);
	// TitleH the title bar above the rows (0: none, even with a Title).
	RowH, Gap, TitleH int16
	// Window is how many rows show at once (rows, not pixels).
	Window int
	// Lead is how many rows above the cursor stay in view: the window follows the
	// cursor and keeps Lead rows above it.
	Lead int
	// Wrap makes the cursor go to the other end when it is moved past one; off,
	// it stops at the ends.
	Wrap bool
	// Pad is the left inset of a row's icon, and of its label when it has none;
	// TextX is the x of the label of a row with an icon; TextBase is the label's
	// baseline below the row's top (0: three quarters of RowH); ValueRight is the
	// x where the value's right edge sits.
	Pad, TextX, TextBase, ValueRight int16
	// Scrollbar places the scrollbar, whose thumb is at X and track Height (0:
	// no scrollbar). The rows are X-1 wide, so the cursor row is inverted up to
	// the column before the scrollbar.
	Scrollbar draw.ScrollbarStyle
	// IconDY moves every row's icon down by this many pixels from the centred
	// place, y+(RowH-h)/2 for an icon h rows high (0: centred as before). 1 gives
	// y+2+(11-h)/2 in a 13 px row: the icon centred in the lower 11 px.
	IconDY int16
}

// DefaultMetrics is a Metrics that works for a w by h display: 16 px rows, as many
// rows as fit, one row of context above the cursor, the scrollbar at the right
// edge, no title bar.
func DefaultMetrics(w, h int16) Metrics {
	return Metrics{
		RowH: 16, Window: max(int(h)/16, 1), Lead: 1,
		Pad: 5, TextX: 20, ValueRight: w - 9,
		Scrollbar: draw.ScrollbarStyle{X: w - 3, Height: h},
	}
}

// Title is the bar above the rows: an icon and a name, drawn once per frame when
// Metrics.TitleH > 0.
type Title struct {
	Icon draw.Bitmap1
	Name string
}

// List is a windowed list. Build it with New in setup.
type List struct {
	ui.WidgetBase
	rows  []*Row
	th    *ui.Theme
	style Metrics
	title Title
	idx   int
	top   int
	buf   [24]byte
}

// New makes a list of rows under a title. It allocates; call it during setup.
//
// It panics at setup when: style.Window < 1 or style.RowH < 1 (a list that
// draws nothing); a row is nil; a row does not have exactly one of Child, Do,
// Back, Static.
func New(th *ui.Theme, style Metrics, title Title, rows ...*Row) *List {
	if style.Window < 1 || style.RowH < 1 {
		panic("list.New: Window " + strconv.Itoa(style.Window) + " and RowH " + strconv.Itoa(int(style.RowH)) + " must be at least 1")
	}
	for i, r := range rows {
		r.validate(i)
	}
	if style.TextBase == 0 {
		style.TextBase = style.RowH * 3 / 4
	}
	l := &List{WidgetBase: ui.NewWidgetBase(0, 0), rows: rows, th: ui.ThemeOr(th), style: style, title: title}
	for _, r := range rows {
		r.SetParent(l)
		if r.Child != nil {
			r.Child.SetParent(l)
		}
	}
	return l
}

// SetNavigator binds the navigator whose Back a Back row calls, in this list
// and in every list below it. Call it on the root list after ui.NewNavigator.
func (l *List) SetNavigator(n *ui.Navigator) {
	for _, r := range l.rows {
		r.nav = n
		if r.Child != nil {
			r.Child.SetNavigator(n)
		}
	}
}

// Draw implements ui.Widget. The context's display must be an fb.Canvas.
func (l *List) Draw(ctx ui.Context) { l.DrawFrom(ctx, l.top) }

// DrawFrom draws the list as Draw does, with row top as the first visible one: for
// a list shown at a place the cursor's window does not give (a preview, a
// scroll). top is held to the window rule, 0 to len(rows)-Window, so no empty
// window shows; the scrollbar's thumb is at top. The cursor row is the list's own
// (Index): off screen, nothing is inverted. The list's cursor and window (Index,
// Top) are not changed. The display of ctx must be an fb.Canvas, or it panics.
// It allocates nothing.
func (l *List) DrawFrom(ctx ui.Context, top int) {
	top = min(max(top, 0), max(len(l.rows)-l.style.Window, 0))
	c, ok := ctx.D().(fb.Canvas)
	if !ok {
		panic("list: the display of the context is not an fb.Canvas")
	}
	s := &l.style
	th := l.th
	ox, oy := ctx.DisplayPos()
	w, _ := ctx.Size()
	if s.TitleH > 0 {
		l.title.Icon.Draw(c, ox, oy, 1, th.FG)
		ui.DrawText(c, th.Font, ox+14, oy+s.TitleH-3, l.title.Name, th.FG)
	}
	rowW := int16(w)
	if s.Scrollbar.Height > 0 {
		rowW = s.Scrollbar.X - 1
	}
	for i := top; i < min(top+s.Window, len(l.rows)); i++ {
		y := oy + s.TitleH + int16(i-top)*(s.RowH+s.Gap)
		l.drawRow(c, l.rows[i], ox, y, rowW, i == l.idx)
	}
	if s.Scrollbar.Height > 0 {
		bar := s.Scrollbar
		bar.X += ox
		draw.Scrollbar(c, bar, th.FG, len(l.rows), top, s.Window)
	}
}

func (l *List) drawRow(c fb.Canvas, r *Row, x, y, w int16, cursor bool) {
	s := &l.style
	th := l.th
	fg, bg := th.FG, th.BG
	if s.Row == RowBoxed {
		if cursor {
			ui.FillRect(c, x, y, w, s.RowH, fg)
			fg, bg = bg, fg
		} else {
			ui.StrokeRect(c, x, y, w, s.RowH, fg)
		}
	}
	tx := s.Pad
	if r.Icon != nil {
		r.Icon.Draw(c, x+s.Pad, y+(s.RowH-int16(len(r.Icon)))/2+s.IconDY, 1, fg)
		tx = s.TextX
	}
	base := y + s.TextBase
	ui.DrawText(c, th.Font, x+tx, base, r.Label, fg)
	if r.Value != nil {
		v := r.Value(l.buf[:0])
		ui.DrawTextBytes(c, th.Font, x+s.ValueRight-ui.TextWidthBytes(th.Font, v), base, v, fg)
	}
	if r.Dim != nil && r.Dim() {
		for j := y; j < y+s.RowH; j++ {
			for i := x + tx; i < x+s.ValueRight; i++ {
				if (i+j)%2 == 0 {
					c.Fill(i, j, 1, 1, bg)
				}
			}
		}
	}
	if r.Paint != nil {
		r.Paint(c, x, y, w, s.RowH, cursor)
	}
	if cursor && s.Row == RowInverted {
		draw.Invert(c, x, y, w, s.RowH)
	}
}

// Interact implements ui.Widget: NEXT and PREV move the cursor (it stops at the
// ends, or wraps with Metrics.Wrap; it returns true at an end too), ENTER runs a
// Do row or a Back row. ENTER on a Child row is the navigator's: it opens the
// child as the list's item. A list with no rows handles nothing.
func (l *List) Interact(cmd ui.UserCommand) bool {
	n := len(l.rows)
	if n == 0 {
		return false
	}
	switch cmd {
	case ui.NEXT, ui.PREV:
		d := 1
		if cmd == ui.PREV {
			d = -1
		}
		i := l.idx + d
		if l.style.Wrap {
			i = (i + n) % n
		}
		l.SetIndex(i)
		return true
	case ui.ENTER:
		return l.rows[l.idx].Activate()
	}
	return false
}

// Index implements ui.Navigable.
func (l *List) Index() int { return l.idx }

// SetIndex implements ui.Navigable: it moves the cursor and the window, which
// keeps Lead rows above the cursor and stops at the end. An index outside the
// rows is ignored.
func (l *List) SetIndex(i int) {
	if i < 0 || i >= len(l.rows) {
		return
	}
	l.idx = i
	l.top = min(max(i-l.style.Lead, 0), max(len(l.rows)-l.style.Window, 0))
}

// Item implements ui.Navigable: the child list of a Child row, else the row.
func (l *List) Item() ui.Widget { return l.Child(l.idx) }

// SetActive implements ui.Navigable and does nothing: a row acts at once (Do,
// Back, or opening its list), so a list has no row being edited. The navigator
// calls it on entering a list; if it marked a row active, the first Back would
// only clear that mark instead of going up.
func (l *List) SetActive(int) {}

// Active implements ui.Navigable: always false, see SetActive.
func (l *List) Active() bool { return false }

// ChildCount implements ui.Navigable.
func (l *List) ChildCount() int { return len(l.rows) }

// Child implements ui.Navigable: the child list of a Child row, else the row; nil
// outside the rows.
func (l *List) Child(i int) ui.Widget {
	if i < 0 || i >= len(l.rows) {
		return nil
	}
	if c := l.rows[i].Child; c != nil {
		return c
	}
	return l.rows[i]
}

// Top is the first row of the window.
func (l *List) Top() int { return l.top }

// Reset puts the cursor and the window back on the first row
// (for example when an idle timeout returns to the main screen).
func (l *List) Reset() { l.idx, l.top = 0, 0 }
