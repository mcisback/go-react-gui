package scene

import (
	"math"
	"slices"
	"time"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/style"
)

type pointerState struct {
	x, y float64
	seen bool
	path []*Node // hovered nodes, innermost first
	// pressed holds, per button, the nodes under the pointer at the time the
	// button went down. They receive all events until it is released.
	pressed [3][]*Node
	captor  int // index of the button that captured the pointer, or -1
	held    bool

	// grabbed is what the user drags after moving a little from gx, gy.
	grabbed *Node
	gx, gy  float64

	clicks  int // in quick succession at the same place
	clicked time.Time
	cx, cy  float64
}

// toLocal converts a position relative to the parent to one relative to the node,
// undoing its transformation.
func (n *Node) toLocal(x, y float64) (float64, float64) {
	r := n.Layout.Rect
	x, y = x-r.X, y-r.Y
	if n.shown != nil && n.shown.Transform != (style.Transform{}) {
		t := n.shown.Transform
		sx, sy := float64(1+t.ScaleX), float64(1+t.ScaleY)
		if sx == 0 || sy == 0 {
			return outside, outside
		}
		x, y = x-float64(t.X)-r.W/2, y-float64(t.Y)-r.H/2
		sin, cos := math.Sincos(-float64(t.Rotate) * math.Pi / 180)
		x, y = (x*cos-y*sin)/sx+r.W/2, (x*sin+y*cos)/sy+r.H/2
	}
	return x, y
}

// outside is a position that no node contains.
const outside = -1e6

// hit returns the innermost node at a window position and its ancestors. Later
// siblings are on top.
func (s *Scene) hit(x, y float64) []*Node {
	var found *Node
	var visit func(n *Node, x, y float64) bool
	visit = func(n *Node, x, y float64) bool {
		x, y = n.toLocal(x, y)
		inside := x >= 0 && y >= 0 && x < n.Layout.Rect.W && y < n.Layout.Rect.H
		if n.shown == nil || n.shown.Hidden || n.shown.Clip && !inside {
			return false
		}
		for _, c := range slices.Backward(n.children) {
			if visit(c, x, y) {
				return true
			}
		}
		if inside {
			found = n
		}
		return inside
	}
	visit(s.Root, x, y)

	var path []*Node
	for n := found; n != nil; n = n.parent {
		path = append(path, n)
		if n.box != nil && n.box.Disabled {
			// Neither a disabled box nor its contents take part.
			path = path[:0]
			path = append(path, n)
		}
	}
	return path
}

// PointerMove handles a new pointer position.
func (s *Scene) PointerMove(x, y float64) {
	p := &s.pointer
	if p.seen && p.x == x && p.y == y {
		return
	}
	p.x, p.y, p.seen = x, y, true
	s.refreshHover()
	target := p.path
	if p.held {
		target = p.pressed[p.captor]
	}
	bubble(s, target, &PointerEvent{}, "OnPointerMove", func(b *BoxProps) func(*PointerEvent) { return b.OnPointerMove })
}

// Captured reports whether a button is held that was pressed in this scene.
func (s *Scene) Captured() bool { return s.pointer.held }

func (s *Scene) refreshHover() {
	p := &s.pointer
	if !p.seen {
		return
	}
	next := s.hit(p.x, p.y)
	prev := p.path
	if slices.Equal(prev, next) {
		return
	}
	p.path = next
	for _, n := range prev {
		if !slices.Contains(next, n) {
			n.setState(style.Hover|style.Active, false)
			call(s, n, &PointerEvent{}, "OnPointerLeave", func(b *BoxProps) func(*PointerEvent) { return b.OnPointerLeave })
		}
	}
	for _, n := range slices.Backward(next) {
		if !slices.Contains(prev, n) {
			n.setState(style.Hover, true)
			n.setState(style.Active, n.pressed)
			call(s, n, &PointerEvent{}, "OnPointerEnter", func(b *BoxProps) func(*PointerEvent) { return b.OnPointerEnter })
		}
	}
}

// PointerDown handles a button press at the current position.
func (s *Scene) PointerDown(b backend.MouseButton) {
	p := &s.pointer
	p.pressed[b] = slices.Clone(p.path)
	if s.host.Trace != nil {
		target, note := clickTarget(p.path)
		defer s.input([...]string{"press", "right press", "middle press"}[b], target, "", note, true)()
	}
	if !p.held {
		p.held, p.captor = true, int(b)
	}
	if b == backend.ButtonPrimary {
		s.focusFromPointer(p.pressed[b])
		for _, n := range p.pressed[b] {
			n.pressed = true
			n.setState(style.Active, n.el.State&style.Hover != 0)
		}
	}
	now := time.Now()
	if b == backend.ButtonPrimary && now.Sub(p.clicked) < 400*time.Millisecond && math.Hypot(p.x-p.cx, p.y-p.cy) < 5 {
		p.clicks++
	} else {
		p.clicks = 1
	}
	p.clicked, p.cx, p.cy = now, p.x, p.y
	reached := bubble(s, p.pressed[b], &PointerEvent{Button: b, Clicks: p.clicks}, "OnPointerDown", func(b *BoxProps) func(*PointerEvent) { return b.OnPointerDown })
	if b == backend.ButtonPrimary {
		p.grabbed, p.gx, p.gy = draggable(reached), p.x, p.y
	}
}

// PointerUp handles a button release. A click is delivered to the boxes that
// were under the pointer both when the button went down and now.
func (s *Scene) PointerUp(b backend.MouseButton) {
	p := &s.pointer
	pressed := p.pressed[b]
	p.pressed[b] = nil
	if p.held && p.captor == int(b) {
		p.held = false
	}
	if b == backend.ButtonPrimary {
		p.grabbed = nil
		for _, n := range pressed {
			n.pressed = false
			n.setState(style.Active, false)
		}
	}
	clicked := slices.DeleteFunc(slices.Clone(pressed), func(n *Node) bool { return n.el.State&style.Hover == 0 })
	bubble(s, pressed, &PointerEvent{Button: b}, "OnPointerUp", func(b *BoxProps) func(*PointerEvent) { return b.OnPointerUp })
	if b == backend.ButtonPrimary {
		if s.host.Trace != nil && len(clicked) > 0 {
			target, note := clickTarget(clicked)
			if note != "" && !slices.ContainsFunc(clicked, func(n *Node) bool { return n.box != nil && n.box.OnClick != nil }) && focusable(target) {
				note = "" // it got the focus
			}
			defer s.input("click", target, "", note, false)()
		}
		bubble(s, clicked, &PointerEvent{Button: b}, "OnClick", func(b *BoxProps) func(*PointerEvent) { return b.OnClick })
	}
}

// Scroll handles a turn of the mouse wheel or a scroll gesture.
func (s *Scene) Scroll(dx, dy float64) { s.scroll(s.pointer.path, dx, dy) }

func (s *Scene) scroll(path []*Node, dx, dy float64) {
	bubble(s, path, &ScrollEvent{DX: dx, DY: dy}, "OnScroll",
		func(b *BoxProps) func(*ScrollEvent) { return b.OnScroll })
}

// forget drops all input state of a node that was removed.
func (s *Scene) forget(n *Node) {
	if s.focus.node == n {
		s.focus = focusState{}
	}
	if s.pointer.grabbed == n {
		s.pointer.grabbed = nil
	}
	is := func(o *Node) bool { return o == n }
	for i := range s.pointer.pressed {
		s.pointer.pressed[i] = slices.DeleteFunc(s.pointer.pressed[i], is)
	}
	s.pointer.path = slices.DeleteFunc(s.pointer.path, is)
}

// Cursor returns the pointer shape for the current position. A captured
// pointer keeps the shape of the box that captured it.
func (s *Scene) Cursor() backend.Cursor {
	path := s.pointer.path
	if s.pointer.held {
		path = s.pointer.pressed[s.pointer.captor]
	}
	for _, n := range path {
		if n.shown != nil && n.shown.Cursor != backend.CursorAuto {
			return n.shown.Cursor
		}
	}
	return backend.CursorDefault
}
