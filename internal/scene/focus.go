package scene

import (
	"slices"
	"strconv"
	"strings"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/geom"
	"github.com/mcisback/go-react-gui/internal/trace"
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
	if n != s.focus.node {
		s.FinishComposing()
	}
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
	if n != nil {
		defer s.input("focus", n, "", "", true)()
	} else {
		defer s.input("blur", old.node, "", "", true)()
	}
	s.focusWithin(old.node, n)
	if o := old.node; o != nil && o.box.OnBlur != nil {
		end := trace.Calling("OnBlur", o.box.OnBlur)
		s.host.handle(o, "OnBlur", o.box.OnBlur)
		end()
	}
	if n != nil && n.box.OnFocus != nil {
		end := trace.Calling("OnFocus", n.box.OnFocus)
		s.host.handle(n, "OnFocus", n.box.OnFocus)
		end()
	}
}

// focusWithin tells the boxes around the focus that it came or went, unless it stays inside of them.
func (s *Scene) focusWithin(from, to *Node) {
	around := func(n *Node) (out []*Node) {
		for ; n != nil; n = n.parent {
			if n.box != nil && n.box.OnFocusWithin != nil {
				out = append(out, n)
			}
		}
		return out
	}
	before, after := around(from), around(to)
	for _, n := range before {
		if !slices.Contains(after, n) {
			s.host.handle(n, "OnBlur", func() { n.box.OnFocusWithin(false) })
		}
	}
	for _, n := range after {
		if !slices.Contains(before, n) {
			s.host.handle(n, "OnFocus", func() { n.box.OnFocusWithin(true) })
		}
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
	if down && s.Composing() {
		if !mods.Primary() {
			return true // it chooses or confirms what is being composed
		}
		s.FinishComposing()
	}
	e := &KeyEvent{Key: k, Mods: mods, Repeat: repeat}
	if s.host.Trace != nil {
		name := "key "
		if !down {
			name = "key up "
		}
		// The text follows as an event of its own.
		letter := k.Printable() && mods&^backend.ModShift == 0
		what := KeyName(k, mods)
		if letter && secret(s.focus.node) {
			what = trace.HiddenValue
		}
		defer s.input(name+what, s.focus.node, "", "", !down || letter || repeat || modifierOf(k) != 0)()
	}
	if !down {
		bubble(s, s.focusPath(), e, "OnKeyUp", func(b *BoxProps) func(*KeyEvent) { return b.OnKeyUp })
		return e.stopped
	}
	focused := s.focus.node
	bubble(s, s.focusPath(), e, "OnKeyDown", func(b *BoxProps) func(*KeyEvent) { return b.OnKeyDown })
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
			bubble(s, s.focusPath(), &PointerEvent{}, "OnClick", func(b *BoxProps) func(*PointerEvent) { return b.OnClick })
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
	call(s, n, e, "OnShortcut", func(b *BoxProps) func(*KeyEvent) { return b.OnShortcut })
}

// TextTarget returns where text appears, if the focused box accepts it: the caret, or else the box.
func (s *Scene) TextTarget() (r geom.Rect, ok bool) {
	n := s.focus.node
	if n == nil || n.box.OnText == nil || !enabled(n) {
		return geom.Rect{}, false
	}
	if r, ok := s.caretBounds(n); ok {
		return r.Intersect(geom.Rect{W: s.w, H: s.h}), true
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
	if n := s.focus.node; s.host.Trace != nil {
		value, note := strconv.Quote(t), ""
		if n == nil {
			note = "nothing has the focus"
		} else if secret(n) {
			value = trace.HiddenValue
		}
		defer s.input("text", n, value, note, false)()
		if value == trace.HiddenValue {
			s.host.Trace.Hide()
		}
	}
	bubble(s, s.focusPath(), &TextEvent{Text: t}, "OnText", func(b *BoxProps) func(*TextEvent) { return b.OnText })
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

// KeyName returns a name such as "Ctrl+S".
func KeyName(k backend.Key, mods backend.Modifiers) string {
	var b strings.Builder
	for _, m := range [...]struct {
		mod  backend.Modifiers
		name string
	}{{backend.ModControl, "Ctrl+"}, {backend.ModAlt, "Alt+"}, {backend.ModMeta, "Meta+"}, {backend.ModShift, "Shift+"}} {
		if mods.Has(m.mod) && modifierOf(k) != m.mod {
			b.WriteString(m.name)
		}
	}
	return b.String() + k.String()
}
