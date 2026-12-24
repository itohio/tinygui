package ui

// PathSegment represents a single step within the navigator stack.
type PathSegment struct {
	Widget Widget
	Index  int
}

// Path is an ordered collection of PathSegments from root to current focus.
type Path []PathSegment

// Current returns the widget referenced by the last segment in the path.
func (p Path) Current() Widget {
	if len(p) == 0 {
		return nil
	}
	return p[len(p)-1].Widget
}

// NavigatorEventType identifies the kind of navigation change.
type NavigatorEventType byte

const (
	// NavigatorEventFocusChanged: the selection moved, or a level was entered or
	// left.
	NavigatorEventFocusChanged NavigatorEventType = iota
	// NavigatorEventActivated: Enter made a widget active (edit mode).
	NavigatorEventActivated
	// NavigatorEventDeactivated: Back was called (see Navigator.Back).
	NavigatorEventDeactivated
	// NavigatorEventActed: Enter on an Activator, which acted at once (a list
	// opened, a toggle flipped); nothing was left active
	NavigatorEventActed
)

// Activator is a widget that acts as soon as it is entered, instead of
// taking the focus's commands (edit mode): a Dropdown opens its list, a
// Toggle flips. Activate reports whether it acted.
type Activator interface {
	Activate() bool
}

// Modal is an overlay host with modal layers (container.Overlay with a
// dialog or list open). ModalFor reports whether a Navigator rooted at root
// is blocked: a layer is open above root. While it is, the Navigator
// doesn't move the focus, enter or go back; a Navigator rooted inside the
// top layer is not blocked.
type Modal interface {
	ModalFor(root Widget) bool
}

// NavigatorEvent encapsulates navigation changes for observers. Path is
// the navigator's own buffer: valid during the callback, overwritten by the
// next navigation (copy it to keep it).
type NavigatorEvent struct {
	Type NavigatorEventType
	Path Path
}

// NavigatorObserver consumes navigator events.
type NavigatorObserver interface {
	OnNavigatorEvent(NavigatorEvent)
}

// MaxNavDepth bounds how many navigable containers a Navigator stacks: Enter
// into a container deeper than this is refused. The stack and the paths it
// reports live in fixed arrays, so navigating never allocates.
const MaxNavDepth = 8

// Navigator moves a focus through a tree of Navigable containers: Next, Prev
// and Focus move the selection in the current container, Enter makes an item
// active or goes into a Navigable child, Back leaves. It keeps its stack and
// paths in fixed arrays, so navigating allocates nothing.
type Navigator struct {
	stack     [MaxNavDepth]Navigable
	depth     int
	path      [MaxNavDepth + 1]PathSegment // Path's and Walk's buffer
	walk      [2*MaxNavDepth + 2]PathSegment
	observers []NavigatorObserver
}

// NewNavigator creates a navigator rooted at the provided Navigable.
func NewNavigator(root Navigable) *Navigator {
	if root == nil {
		panic("navigator requires root container")
	}
	n := &Navigator{depth: 1}
	n.stack[0] = root
	return n
}

// AddObserver registers obs to hear every NavigatorEvent. Setup only: it
// appends to the observer list.
func (n *Navigator) AddObserver(obs NavigatorObserver) {
	n.observers = append(n.observers, obs)
}

// Depth reports how many navigable containers are currently on the stack.
func (n *Navigator) Depth() int {
	return n.depth
}

// Current yields the currently focused widget or the active container when no
// child has focus.
func (n *Navigator) Current() Widget {
	item := n.currentContainer().Item()
	if item != nil {
		return item
	}
	return n.currentContainer()
}

// Next advances focus to the next selectable widget in the current container.
func (n *Navigator) Next() bool {
	if n.blocked() {
		return false
	}
	container := n.currentContainer()
	target := n.findSelectable(container, container.Index()+1, 1)
	if target < 0 {
		return false
	}
	return n.focusExact(target)
}

// Prev moves focus to the previous selectable widget in the current container;
// false when there is none.
func (n *Navigator) Prev() bool {
	if n.blocked() {
		return false
	}
	container := n.currentContainer()
	start := container.Index()
	if start < 0 {
		start = container.ChildCount() - 1
	} else {
		start--
	}
	target := n.findSelectable(container, start, -1)
	if target < 0 {
		return false
	}
	return n.focusExact(target)
}

// Focus moves the selection inside the current container to index, or to the
// next selectable item after it (a non-selectable index is skipped); it returns
// false when nothing at or after index can be selected. A negative index clears
// the selection and returns true.
func (n *Navigator) Focus(index int) bool {
	if n.blocked() {
		return false
	}
	container := n.currentContainer()
	if index < 0 {
		prev := container.Index()
		container.SetIndex(-1)
		if container.Index() != prev {
			n.notify(NavigatorEventFocusChanged)
		}
		return true
	}
	target := n.findSelectable(container, index, 1)
	if target < 0 {
		return false
	}
	return n.focusExact(target)
}

// Enter activates the selected widget. An Activator acts at once and the
// observers get NavigatorEventActed. Any other item is made active through the
// container's SetActive (when it is an Activatable); a Navigable child is then pushed onto the stack
// (refused, returning false, at MaxNavDepth), and for other widgets the
// observers get NavigatorEventActivated.
func (n *Navigator) Enter() bool {
	if n.blocked() || !n.ensureSelection() {
		return false
	}
	container := n.currentContainer()
	if act, ok := container.Item().(Activator); ok {
		if !act.Activate() {
			return false
		}
		n.notify(NavigatorEventActed)
		return true
	}
	activate(container, container.Index())
	item := container.Item()
	if item == nil {
		return false
	}
	if child, ok := item.(Navigable); ok {
		return n.descend(child)
	}
	n.notify(NavigatorEventActivated)
	return true
}

// activate makes item i of container active when it is an Activatable.
func activate(container Navigable, i int) {
	if a, ok := container.(Activatable); ok {
		a.SetActive(i)
	}
}

// descend pushes a Navigable child on the stack and focuses its first
// selectable item; false when the stack is full.
func (n *Navigator) descend(child Navigable) bool {
	if n.depth == MaxNavDepth {
		return false
	}
	n.stack[n.depth] = child
	n.depth++
	if child.Index() < 0 && child.ChildCount() > 0 {
		if first := n.findSelectable(child, 0, 1); first >= 0 {
			child.SetIndex(first)
		}
	}
	activate(child, child.Index())
	n.notify(NavigatorEventFocusChanged)
	return true
}

// Back deactivates the active widget of the current container; with none
// active it goes up one level. It always notifies NavigatorEventDeactivated and
// returns true, also at the root where there is nowhere to go; it returns false
// only when a modal overlay blocks navigation.
func (n *Navigator) Back() bool {
	if n.blocked() {
		return false
	}
	container := n.currentContainer()
	wasActive := false
	if a, ok := container.(Activatable); ok {
		wasActive = a.Active()
		a.SetActive(-1)
	}
	n.notify(NavigatorEventDeactivated)
	if wasActive {
		return true
	}
	if n.depth == 1 {
		return true
	}
	n.depth--
	n.stack[n.depth] = nil
	n.notify(NavigatorEventFocusChanged)
	return true
}

// Path returns the navigation stack and current item as a Path: the
// navigator's own buffer, valid until the next navigation (no allocation).
func (n *Navigator) Path() Path {
	path := n.path[:0]
	for _, container := range n.stack[:n.depth] {
		path = append(path, PathSegment{
			Widget: container,
			Index:  container.Index(),
		})
	}
	if item := n.currentContainer().Item(); item != nil {
		path = append(path, PathSegment{
			Widget: item,
			Index:  -1,
		})
	}
	return path
}

// Walk traverses the entire navigable hierarchy depth-first invoking fn with
// the path to each node (the navigator's buffer, valid during the call).
// Containers deeper than MaxNavDepth are not descended into.
func (n *Navigator) Walk(fn func(Path) bool) {
	n.walkContainer(n.stack[0], n.walk[:0], fn)
}

// walkContainer traverses container depth-first, building paths in the
// fixed buffer and invoking fn at each node. Returning false aborts traversal.
func (n *Navigator) walkContainer(container Navigable, path Path, fn func(Path) bool) bool {
	currentPath := append(path, PathSegment{
		Widget: container,
		Index:  container.Index(),
	})
	if !fn(currentPath) {
		return false
	}
	for i := 0; i < container.ChildCount(); i++ {
		w := container.Child(i)
		if w == nil {
			continue
		}
		childPath := append(currentPath, PathSegment{
			Widget: w,
			Index:  i,
		})
		if !fn(childPath) {
			return false
		}
		if child, ok := w.(Navigable); ok && len(childPath) < cap(n.walk)-1 {
			if !n.walkContainer(child, childPath, fn) {
				return false
			}
		}
	}
	return true
}

// ensureSelection guarantees that the current container points at a selectable
// child before navigation actions are performed.
func (n *Navigator) ensureSelection() bool {
	container := n.currentContainer()
	if container.ChildCount() == 0 {
		return false
	}
	if container.Index() >= 0 && isSelectable(container.Item()) {
		return true
	}
	target := n.findSelectable(container, 0, 1)
	if target < 0 {
		return false
	}
	container.SetIndex(target)
	n.notify(NavigatorEventFocusChanged)
	return true
}

// blocked reports a modal overlay (a dialog, an open list) over the root:
// focus moves, Enter and Back are refused (review R-TG-1 L5). A root inside
// the top layer is not blocked (review R-TG-postcommit T1).
func (n *Navigator) blocked() bool {
	root := n.stack[0]
	m, ok := FindOverlayHost(root).(Modal)
	return ok && m.ModalFor(root)
}

// currentContainer returns the Navigable instance at the top of the stack.
func (n *Navigator) currentContainer() Navigable {
	return n.stack[n.depth-1]
}

// notify emits a NavigatorEvent of type t to every observer.
func (n *Navigator) notify(t NavigatorEventType) {
	if len(n.observers) == 0 {
		return
	}
	event := NavigatorEvent{
		Type: t,
		Path: n.Path(),
	}
	for _, obs := range n.observers {
		obs.OnNavigatorEvent(event)
	}
}

// findSelectable searches forward/backward from start for the next selectable
// child index. Returns -1 when no matching widget is found.
func (n *Navigator) findSelectable(container Navigable, start int, direction int) int {
	count := container.ChildCount()
	if count == 0 {
		return -1
	}
	if direction >= 0 {
		if start < 0 {
			start = 0
		}
		for i := start; i < count; i++ {
			if w := container.Child(i); isSelectable(w) {
				return i
			}
		}
		return -1
	}
	if start >= count {
		start = count - 1
	}
	for i := start; i >= 0; i-- {
		if w := container.Child(i); isSelectable(w) {
			return i
		}
	}
	return -1
}

// focusExact applies an index change without additional traversal logic.
func (n *Navigator) focusExact(index int) bool {
	container := n.currentContainer()
	prev := container.Index()
	container.SetIndex(index)
	if container.Index() != prev {
		n.notify(NavigatorEventFocusChanged)
	}
	return container.Index() == index
}

// isSelectable reports whether a widget participates in navigation.
func isSelectable(w Widget) bool {
	if w == nil {
		return false
	}
	if selectable, ok := w.(Selectable); ok {
		if !selectable.CanSelect() {
			return false
		}
	}
	if enabler, ok := w.(EnableState); ok {
		if !enabler.Enabled() {
			return false
		}
	}
	return true
}
