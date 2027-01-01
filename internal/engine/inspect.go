//go:build goreactgui_inspector

package engine

import (
	"fmt"
	"slices"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/geom"
	"github.com/mcisback/go-react-gui/internal/runtime"
	"github.com/mcisback/go-react-gui/internal/scene"
)

// Inspector is told what happens in the windows of the inspected application. All functions are called on the UI thread.
type Inspector interface {
	// Hovered is called when another element is under the pointer while the user picks one, or nil.
	Hovered(*runtime.Instance)
	// Picked is called when the user clicks on an element.
	Picked(*runtime.Instance)
	// Toggle is called for the keyboard shortcut that starts and ends picking, and Escape for the key that ends it.
	Toggle()
	Escape()
	// Changed is called after a frame in which something changed.
	Changed()
}

// Attach is called for each application after its first frame. Package inspector sets it.
var Attach func(*Inspection) Inspector

// Inspection gives the inspector access to a running application.
type Inspection struct{ engine *Engine }

type inspection struct {
	off      bool // for the window of the inspector itself
	attached bool
	client   Inspector

	picking bool
	under   *scene.Node   // the element under the pointer while the user picks
	nodes   []*scene.Node // are highlighted
	label   [][]scene.Run
}

// NotInspected keeps the inspector from inspecting itself.
func (v *View) NotInspected() { v.engine.inspect.off = true }

// Root returns the outermost component or element.
func (i *Inspection) Root() *runtime.Instance { return i.engine.runtime.Tree() }

// Host returns the main window.
func (i *Inspection) Host() backend.Host { return i.engine.main.host }

// Size returns the size of the main window.
func (i *Inspection) Size() (w, h float64) { return i.engine.main.w, i.engine.main.h }

// Capabilities returns those of the backend.
func (i *Inspection) Capabilities() backend.Capabilities { return i.engine.config.Capabilities }

// Evaluations returns how often components were evaluated so far.
func (i *Inspection) Evaluations() uint64 { return i.engine.runtime.Evaluations() }

// Moves changes whenever elements may have moved or look different.
func (i *Inspection) Moves() (n int) {
	n = i.engine.main.scene.Moves()
	for _, v := range i.engine.views {
		n += v.scene.Moves() + 1
	}
	return n
}

// Visible reports whether an element can be seen in its window, at least in part.
func (i *Inspection) Visible(n *scene.Node) bool {
	v := i.engine.viewOf(n)
	return v != nil && !n.Title().Hidden && !n.Bounds().Intersect(geom.Rect{W: v.w, H: v.h}).Empty()
}

// Wake draws all windows again after a change.
func (i *Inspection) Wake() {
	for _, v := range append([]*View{i.engine.main}, i.engine.views...) {
		if v.native && v.host != nil {
			v.host.Wake()
		}
	}
}

// Detach ends the inspection.
func (i *Inspection) Detach() {
	i.Pick(false)
	i.Highlight(nil)
	i.engine.inspect.client = nil
}

// Pick starts or ends picking. Meanwhile, the application does not receive any input of the pointer.
func (i *Inspection) Pick(on bool) {
	s := &i.engine.inspect
	if s.picking == on {
		return
	}
	s.picking, s.under = on, nil
	if !on {
		i.Highlight(nil)
		return
	}
	// Nothing in the application is hovered anymore.
	for _, v := range append([]*View{i.engine.main}, i.engine.views...) {
		if v.scene != nil {
			v.scene.PointerMove(outside, outside)
		}
	}
	i.engine.wakeOthers(nil)
}

// Highlight draws colored areas above an element, or above those of a component. nil ends that.
func (i *Inspection) Highlight(at *runtime.Instance) {
	s := &i.engine.inspect
	var nodes []*scene.Node
	var label [][]scene.Run
	if at != nil && at.Mounted() {
		for _, h := range at.Hosts() {
			n := h.(*scene.Node)
			if _, content := n.Portal(); content != nil {
				n = content.Root
			}
			// Only what is in the same window.
			if len(nodes) == 0 || n.Scene() == nodes[0].Scene() {
				nodes = append(nodes, n)
			}
		}
		if len(nodes) > 0 {
			label = labelOf(at, nodes[0])
		}
	}
	if slices.Equal(nodes, s.nodes) {
		s.label = label
		return
	}
	i.engine.repaintInspected()
	s.nodes, s.label = nodes, label
	i.engine.repaintInspected()
}

func (e *Engine) repaintInspected() {
	for _, n := range e.inspect.nodes {
		if v := e.viewOf(n); v != nil {
			if s, _, _ := v.surface(); s.host != nil {
				s.scene.Repaint()
				s.host.Wake()
			}
		}
	}
}

// labelOf describes what is highlighted: the element, its component, and the space around and inside of it.
func labelOf(at *runtime.Instance, n *scene.Node) (out [][]scene.Run) {
	color := func(r, g, b uint8) backend.Color { return backend.Color{R: r, G: g, B: b, A: 255} }
	d := n.Inspect()
	size := scene.Run{Text: fmt.Sprintf("    %.0f × %.0f", d.Rect.W, d.Rect.H)}
	if name, _, _, _, ok := at.Component(); ok {
		return [][]scene.Run{{{Text: name, Color: color(216, 160, 255), Bold: true}, size}}
	}
	name := d.Name
	if d.Part != "" {
		name = "::part(" + d.Part + ")"
	}
	first := []scene.Run{{Text: name, Color: color(130, 190, 255), Bold: true}}
	if d.ID != "" {
		first = append(first, scene.Run{Text: "#" + d.ID, Color: color(255, 190, 110), Bold: true})
	}
	for _, c := range d.Classes {
		first = append(first, scene.Run{Text: "." + c, Color: color(140, 225, 160), Bold: true})
	}
	out = append(out, append(first, size))
	if path := at.Path(); path != "" {
		out = append(out, []scene.Run{{Text: path, Color: color(216, 160, 255)}})
	}
	return append(out, []scene.Run{
		{Text: "margin " + scene.Edges(d.Margin) + "    ", Color: scene.MarginColor, Mark: true},
		{Text: "border " + scene.Edges(d.Border) + "    ", Color: scene.BorderColor, Mark: true},
		{Text: "padding " + scene.Edges(d.Padding), Color: scene.PaddingColor, Mark: true},
	})
}

// input handles what the user does in a window while the inspector is there. It reports whether the application must not
// see it.
func (s *inspection) input(v *View, ev *backend.Event) bool {
	if s.client == nil {
		return false
	}
	e := v.engine
	switch ev.Kind {
	case backend.EventKey:
		if ev.Key == backend.KeyC && ev.Mods.Has(backend.ModShift) && ev.Mods.Primary() {
			if ev.Down && !ev.Repeat {
				s.client.Toggle()
			}
			return true
		}
		if s.picking && ev.Key == backend.KeyEscape {
			if ev.Down {
				s.client.Escape()
			}
			return true
		}
		return false
	case backend.EventPointerMove:
		if !s.picking {
			return false
		}
		v.px, v.py = ev.X, ev.Y
		s.look(v)
		return true
	case backend.EventPointerButton:
		if !s.picking {
			return false
		}
		if ev.Down {
			s.look(v)
			if s.under != nil {
				s.client.Picked(e.runtime.Find(s.under))
			}
		}
		return true
	case backend.EventScroll:
		if !s.picking {
			return false
		}
		t := v.topmost()
		_, x, y := t.surface()
		t.scene.InspectScroll(v.px-x, v.py-y, ev.DX, ev.DY)
		e.update()
		s.look(v)
		return true
	}
	return false
}

// topmost returns the view under the pointer, also if that never receives input.
func (v *View) topmost() *View {
	for _, o := range slices.Backward(v.overlays()) {
		_, x, y := o.surface()
		if (geom.Rect{X: x, Y: y, W: o.w, H: o.h}).Contains(v.px, v.py) {
			return o
		}
	}
	return v
}

// look finds out what is under the pointer.
func (s *inspection) look(v *View) {
	t := v.topmost()
	_, x, y := t.surface()
	var n *scene.Node
	if v.px >= 0 && v.py >= 0 && v.px < v.w && v.py < v.h {
		n = t.scene.InspectAt(v.px-x, v.py-y)
	}
	if n == s.under {
		return
	}
	s.under = n
	if n == nil {
		s.client.Hovered(nil)
		return
	}
	s.client.Hovered(v.engine.runtime.Find(n))
}

// paint draws the highlight above a window.
func (s *inspection) paint(v *View) {
	if len(s.nodes) == 0 {
		return
	}
	t := v.engine.viewOf(s.nodes[0])
	if t == nil {
		return // removed in the meantime
	}
	if surface, x, y := t.surface(); surface == v {
		nodes := slices.DeleteFunc(slices.Clone(s.nodes), func(n *scene.Node) bool { return v.engine.viewOf(n) != t })
		t.scene.PaintHighlight(v.canvas, nodes, s.label, x, y, geom.Rect{W: v.w, H: v.h})
	}
}

// frame is called at the end of each frame of a window.
func (s *inspection) frame(v *View, changed bool) {
	if s.off {
		return
	}
	if !s.attached && v == v.engine.main && Attach != nil {
		s.attached = true
		s.client = Attach(&Inspection{v.engine})
		return
	}
	if changed && s.client != nil {
		s.client.Changed()
	}
}

func (s *inspection) stop() { s.client = nil }
