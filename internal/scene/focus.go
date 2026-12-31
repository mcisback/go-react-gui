package scene

import (
	"slices"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/geom"
	"github.com/mcisback/go-react-gui/style"
)

// focusState says which box receives keyboard input. A box that becomes disabled
// keeps its place, so that Tab continues from there, but receives nothing.
type focusState struct {
	node    *Node
	visible bool // focused through the keyboard, so the user needs to see it
}

// FocusHandle lets the owner of a box focus it.
type FocusHandle struct {
	node *Node
	host *Host
}

// Focus requests the keyboard input for the box, once it is on screen.
func (h *FocusHandle) Focus() {
	if h.node != nil {
		h.host.wanted = h.node
		h.node.repaint()
	}
}

// ApplyFocus carries out a request made with a FocusHandle. It reports whether handlers of
// the application may have run.
func (h *Host) ApplyFocus() bool {
	n := h.wanted
	h.wanted = nil
	if n == nil {
		return false
	}
	s := n.Scene()
	if s == nil || !focusable(n) {
		return false
	}
	s.setFocus(n, true)
	s.reveal(n)
	return true
}

func (s *Scene) setFocus(n *Node, visible bool) {
	old := s.focus
	s.focus = focusState{n, visible}
	if s.focus != old {
		if old.node != nil {
			old.node.setFocusState(false, false)
		}
		if n != nil {
			n.setFocusState(true, visible)
		}
	}
	if old.node == n {
		return
	}
	if old.node != nil && old.node.box.OnBlur != nil {
		s.guard(old.node.box.OnBlur)
	}
	if n != nil && n.box.OnFocus != nil {
		s.guard(n.box.OnFocus)
	}
}

func (n *Node) setFocusState(on, visible bool) {
	n.setState(style.Focus, on)
	n.setState(style.FocusVisible, on && visible)
	for p := n; p != nil; p = p.parent {
		p.setState(style.FocusWithin, on)
	}
}

func focusable(n *Node) bool { return n.box != nil && n.box.Focusable && enabled(n) && n.displayed() }

// focusFromPointer focuses the innermost focusable box of a path, if any.
func (s *Scene) focusFromPointer(path []*Node) {
	i := slices.IndexFunc(path, focusable)
	if i < 0 {
		if s.anchor != nil {
			return // in a dialog, the keyboard always has a place
		}
		s.setFocus(nil, false)
		return
	}
	s.setFocus(path[i], false)
}

// moveFocus goes to the next or previous focusable box in tree order.
func (s *Scene) moveFocus(back bool) {
	var order []*Node
	at := -1
	var visit func(*Node)
	visit = func(n *Node) {
		if n == s.focus.node {
			at = len(order)
		}
		if n.shown != nil && n.shown.Hidden {
			return
		}
		if n == s.focus.node || focusable(n) {
			order = append(order, n)
		}
		for _, c := range n.children {
			visit(c)
		}
	}
	visit(s.Root)
	for i := range order {
		next := (at + 1 + i) % len(order)
		if back {
			next = (max(at, 0) - 1 - i + 2*len(order)) % len(order)
		}
		if focusable(order[next]) {
			s.setFocus(order[next], true)
			s.reveal(order[next])
			return
		}
	}
}

// focusPath returns the focused node and its ancestors.
func (s *Scene) focusPath() (path []*Node) {
	for n := s.focus.node; n != nil; n = n.parent {
		path = append(path, n)
	}
	return path
}

// Key handles a key press or release. Unless a handler stops the event, Tab
// moves the focus, and Enter and Space click the focused box. It reports whether
// a handler stopped the event.
func (s *Scene) Key(k backend.Key, down, repeat bool, mods backend.Modifiers) (stopped bool) {
	s.host.NoteKey(k, down, mods)
	e := &KeyEvent{Key: k, Mods: mods, Repeat: repeat}
	if !down {
		bubble(s, s.focusPath(), e, func(b *BoxProps) func(*KeyEvent) { return b.OnKeyUp })
		return e.stopped
	}
	focused := s.focus.node
	bubble(s, s.focusPath(), e, func(b *BoxProps) func(*KeyEvent) { return b.OnKeyDown })
	if !e.stopped {
		s.shortcut(s.Root, e)
	}
	if e.stopped {
		return true
	}
	switch k {
	case backend.KeyTab:
		if mods&^backend.ModShift == 0 {
			s.moveFocus(mods.Has(backend.ModShift))
		}
	case backend.KeyEnter, backend.KeyNumpadEnter, backend.KeySpace:
		// The handlers may have moved the focus.
		if n := s.focus.node; n != nil && n == focused && !repeat && mods == 0 && n.box.OnClick != nil {
			s.setFocus(n, true)
			bubble(s, s.focusPath(), &PointerEvent{}, func(b *BoxProps) func(*PointerEvent) { return b.OnClick })
		}
	}
	return false
}

// shortcut offers a key to all boxes with OnShortcut until one of them stops it.
func (s *Scene) shortcut(n *Node, e *KeyEvent) {
	if n.shown != nil && n.shown.Hidden || n.box != nil && n.box.Disabled {
		return
	}
	for _, c := range n.children {
		if s.shortcut(c, e); e.stopped {
			return
		}
	}
	call(s, n, e, func(b *BoxProps) func(*KeyEvent) { return b.OnShortcut })
}

// TextTarget returns the bounds of the focused box if it accepts text.
func (s *Scene) TextTarget() (r geom.Rect, ok bool) {
	n := s.focus.node
	if n == nil || n.box.OnText == nil || !enabled(n) {
		return geom.Rect{}, false
	}
	return n.Bounds(), true
}

// Call runs a handler that belongs to the scene and reports its panics.
func (s *Scene) Call(fn func()) {
	if fn != nil {
		s.guard(fn)
	}
}

// Text handles entered text.
func (s *Scene) Text(t string) {
	bubble(s, s.focusPath(), &TextEvent{Text: t}, func(b *BoxProps) func(*TextEvent) { return b.OnText })
}

// modifierOf returns the modifier that a key stands for. Backends differ in whether the
// event of a modifier key already includes it.
func modifierOf(k backend.Key) backend.Modifiers {
	switch k {
	case backend.KeyShiftLeft, backend.KeyShiftRight:
		return backend.ModShift
	case backend.KeyControlLeft, backend.KeyControlRight:
		return backend.ModControl
	case backend.KeyAltLeft, backend.KeyAltRight:
		return backend.ModAlt
	case backend.KeyMetaLeft, backend.KeyMetaRight:
		return backend.ModMeta
	}
	return 0
}

// NoteKey keeps in mind which modifiers are held.
func (h *Host) NoteKey(k backend.Key, down bool, mods backend.Modifiers) {
	h.mods = mods | modifierOf(k)
	if !down {
		h.mods = mods &^ modifierOf(k)
	}
}

// ForgetKeys notes that key events may have been missed.
func (h *Host) ForgetKeys() { h.mods = 0 }
