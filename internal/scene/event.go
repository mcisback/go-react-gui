package scene

import (
	"fmt"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/internal/trace"
)

// propagation is embedded in all events that travel from the innermost box
// outwards until a handler calls StopPropagation.
type propagation struct{ stopped bool }

// StopPropagation keeps the event from reaching the enclosing boxes. For keys,
// it also prevents the default action.
func (p *propagation) StopPropagation() { p.stopped = true }

func (p *propagation) isStopped() bool { return p.stopped }

// position is embedded in events that belong to a place in the window.
type position struct {
	X, Y             float64 // relative to the box whose handler is running
	WindowX, WindowY float64
}

// PointerEvent describes a mouse event.
type PointerEvent struct {
	propagation
	position
	Button        backend.MouseButton // for down, up and click
	Width, Height float64             // size of the box whose handler is running
	Mods          backend.Modifiers   // held, as far as the window knows
	Clicks        int                 // for down: 2 for a double click, 3 for a triple click
}

// ScrollEvent describes a turn of the mouse wheel or a scroll gesture. DX and DY
// say how far to move towards the end of the content, in logical units.
type ScrollEvent struct {
	propagation
	position
	DX, DY float64
}

// KeyEvent describes a key going down or up.
type KeyEvent struct {
	propagation
	Key    backend.Key
	Mods   backend.Modifiers
	Repeat bool // the key is being held
}

// TextEvent describes entered text.
type TextEvent struct {
	propagation
	Text string
}

func (p *propagation) locate(*Scene, *Node) {}

func (e *PointerEvent) locate(s *Scene, n *Node) {
	e.position = positionIn(n, s.pointer.x, s.pointer.y)
	e.Mods = s.host.mods
	e.Width, e.Height = n.Layout.Rect.W, n.Layout.Rect.H
}
func (e *ScrollEvent) locate(s *Scene, n *Node) { e.position = positionIn(n, s.pointer.x, s.pointer.y) }

// positionIn describes a position in the window as seen from a node.
func positionIn(n *Node, x, y float64) position {
	p := position{WindowX: x, WindowY: y}
	var path []*Node
	for ; n != nil; n = n.parent {
		path = append(path, n)
	}
	p.X, p.Y = p.WindowX, p.WindowY
	for i := len(path) - 1; i >= 0; i-- {
		p.X, p.Y = path[i].toLocal(p.X, p.Y)
	}
	return p
}

type event interface {
	locate(*Scene, *Node)
	StopPropagation()
	isStopped() bool
}

// bubble delivers an event to a node and the ones around it, innermost first. It returns those
// that it reached. prop is the name of the property with the handler.
func bubble[E event](s *Scene, path []*Node, e E, prop string, handler func(*BoxProps) func(E)) (reached []*Node) {
	for i, n := range path {
		call(s, n, e, prop, handler)
		// A disabled box swallows events instead of passing them on.
		if e.isStopped() || (n.box != nil && n.box.Disabled) {
			return path[:i+1]
		}
	}
	return path
}

func call[E event](s *Scene, n *Node, e E, prop string, handler func(*BoxProps) func(E)) {
	if n.box == nil || !enabled(n) {
		return
	}
	if fn := handler(n.box); fn != nil {
		e.locate(s, n)
		defer trace.Calling(prop, fn)()
		if !s.host.handle(n, prop, func() { fn(e) }) {
			e.StopPropagation()
		}
	}
}

// handle runs a handler of a node. If it panics, the message says where that was.
func (h *Host) handle(n *Node, prop string, fn func()) (ok bool) {
	return h.run(func() (string, *Node) { return "event handler " + prop + " of " + describe(n), n }, fn)
}

// guard runs a handler and reports whether it returned normally.
func (s *Scene) guard(fn func()) (ok bool) { return s.host.run(phase("event handler"), fn) }

// guard runs a Draw function.
func (h *Host) guard(fn func()) { h.run(phase("drawing function"), fn) }

func phase(name string) func() (string, *Node) {
	return func() (string, *Node) { return name, nil }
}

func (h *Host) run(what func() (phase string, n *Node), fn func()) (ok bool) {
	defer func() {
		if v := recover(); v != nil {
			phase, n := what()
			path := h.where(n)
			h.panics(phase, path, v)
			h.Trace.Add(trace.Record{Kind: trace.Problem, Name: fmt.Sprint(v), Path: path, Note: "panic in " + phase})
		}
	}()
	fn()
	return true
}

// enabled reports whether neither n nor any box around it is disabled.
func enabled(n *Node) bool {
	for ; n != nil; n = n.parent {
		if n.box != nil && n.box.Disabled {
			return false
		}
	}
	return true
}
