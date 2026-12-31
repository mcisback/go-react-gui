package scene

import (
	"math"
	"runtime"
	"slices"
	"time"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/geom"
	component "github.com/mcisback/go-react-gui/internal/runtime"
	"github.com/mcisback/go-react-gui/internal/trace"
	"github.com/mcisback/go-react-gui/style"
)

// DragSource lets the user drag a box to a DropTarget. While the user drags it, the box matches
// :dragging in stylesheets.
type DragSource struct {
	// Data returns what is dragged, when that begins. Nothing is dragged if it returns nil.
	Data func() any
	// Preview returns what follows the pointer. Without it, that is a picture of the box, for as
	// long as the box exists. If it returns nil, nothing follows the pointer.
	Preview func() component.Node
	// OnEnd is called at the end, also if nothing accepted the data or the user pressed Escape.
	OnEnd func(DropResult)
}

// DropResult says what became of something that was dragged.
type DropResult uint8

// Results of dragging.
const (
	DropCanceled DropResult = iota // it was not dropped, or nothing accepted it
	DropMoved                      // it is somewhere else now, so the source removes it
	DropCopied                     // the user wanted a copy, so the source keeps it
)

// DropTarget lets a box accept what the user drags. If several boxes around the pointer do, the
// innermost one receives it. In stylesheets, the box matches :drop-ready as long as something is
// dragged that it accepts, and :drop-over while that is over the box.
type DropTarget struct {
	// Accept reports whether the box takes what is dragged. It is called often, so it must be
	// fast. Without it, the box accepts everything.
	Accept func(*DropEvent) bool
	// OnOver is called when something comes over the box, for each movement there, and when the
	// content of the window moves. Use it to show where something would be inserted.
	OnOver func(*DropEvent)
	// OnLeave is called when it is not over the box anymore, also because it was dropped.
	OnLeave func()
	// OnDrop is called when the user drops it on the box.
	OnDrop func(*DropEvent)
}

// DropEvent describes what the user drags over a box, or drops on it.
type DropEvent struct {
	position
	Width, Height float64 // of the box
	// Data is what DragSource.Data returned. It is nil if External is set.
	Data any
	// External tells that files of another application are dragged, for example of the Finder or
	// the Explorer. What they are is known only when they are dropped.
	External bool
	// Files are the paths that were dropped, if External is set.
	Files []string
	// Over tells that the pointer is over the box. Accept is also asked when dragging begins, to
	// find out what matches :drop-ready. Then it is false, and the position means nothing.
	Over bool
	Mods backend.Modifiers // held, as far as the window knows
	// Copy tells that the user wants a copy, by holding Option on macOS or Ctrl elsewhere. It is
	// always set for files of other applications.
	Copy bool

	node *Node
}

// Children returns the places of what is inside of the box, relative to the box, in their order.
// They tell between which of them something is dropped. Those that are positioned absolutely are
// left out.
func (e *DropEvent) Children() []geom.Rect {
	if e.node == nil {
		return nil
	}
	var out []geom.Rect
	var add func(children []*Node)
	add = func(children []*Node) {
		for _, c := range children {
			if c.transparent() {
				add(c.children)
			} else if c.shown != nil && !c.shown.Hidden && !c.Layout.Style.Absolute {
				out = append(out, c.Layout.Rect)
			}
		}
	}
	add(e.node.children)
	return out
}

// Drag is what the user drags at the moment. The engine moves it.
type Drag struct {
	Source   *Node // nil if it comes from another application
	Data     any
	External bool
	Files    []string
	// GrabX and GrabY are where in the source the pointer was.
	GrabX, GrabY float64

	host   *Host
	props  *DragSource
	scene  *Scene // under the pointer
	path   []*Node
	x, y   float64 // there
	target *Node
	told   DropEvent // the last one that the target received
	moves  int       // of the scene at that time
	near   time.Time // since when the pointer is near an edge
	at     time.Time // of the last step of scrolling
}

// dragDistance is how far the pointer moves with a held button before that counts as dragging.
const dragDistance = 5

// draggable returns the box that would be dragged from a path, if any. Boxes inside of it that
// follow the pointer themselves, such as sliders and text fields, keep it.
func draggable(path []*Node) *Node {
	for _, n := range path {
		if n.box == nil {
			continue
		}
		if n.box.Disabled {
			return nil
		}
		if n.box.Drag != nil {
			return n
		}
		if n.box.OnPointerMove != nil || n.box.OnText != nil {
			return nil
		}
	}
	return nil
}

// Grabbed returns the box that the user begins to drag by moving the pointer to x, y.
func (s *Scene) Grabbed(x, y float64) *Node {
	p := &s.pointer
	n := p.grabbed
	if n == nil || !p.held || p.captor != int(backend.ButtonPrimary) || math.Hypot(x-p.gx, y-p.gy) < dragDistance {
		return nil
	}
	p.grabbed = nil
	if n.box.Drag == nil || !enabled(n) {
		return nil
	}
	return n
}

// Begin starts dragging a box of the scene, unless it has no data. The boxes under the pointer are
// told that the button was released, but not clicked.
func (s *Scene) Begin(n *Node) *Drag {
	d := &Drag{Source: n, host: s.host, props: n.box.Drag}
	if d.props.Data != nil {
		s.guard(func() { d.Data = d.props.Data() })
	}
	if d.Data == nil {
		return nil
	}
	at := positionIn(n, s.pointer.gx, s.pointer.gy)
	d.GrabX, d.GrabY = at.X, at.Y

	p := &s.pointer
	for b, pressed := range p.pressed {
		p.pressed[b] = nil
		for _, o := range pressed {
			o.pressed = false
			o.setState(style.Active, false)
		}
		bubble(s, pressed, &PointerEvent{Button: backend.MouseButton(b)}, "OnPointerUp", func(b *BoxProps) func(*PointerEvent) { return b.OnPointerUp })
	}
	p.held, p.clicks, p.clicked = false, 0, time.Time{}
	s.PointerMove(outside, outside)

	n.setState(style.Dragging, true)
	d.begin()
	s.host.Trace.Add(trace.Record{Kind: trace.Input, Name: "drag", Target: describe(n), Path: s.host.where(n), Value: trace.Value("", d.Data)})
	return d
}

func (h *Host) where(n *Node) string {
	if h.Where == nil || n == nil {
		return ""
	}
	return h.Where(n)
}

// BeginExternal starts dragging files of another application.
func (h *Host) BeginExternal() *Drag {
	d := &Drag{External: true, host: h}
	d.begin()
	return d
}

func (d *Drag) begin() {
	d.host.drag = d
	for _, n := range d.host.targets {
		n.setState(style.DropReady, d.accepted(n, d.event(n)))
	}
}

// bindTarget notes that a box became a DropTarget, or is none anymore.
func (h *Host) bindTarget(n *Node) {
	h.targets = slices.DeleteFunc(h.targets, func(o *Node) bool { return o == n })
	if n.box.Drop == nil {
		n.setState(style.DropReady|style.DropOver, false)
		return
	}
	h.targets = append(h.targets, n)
	if h.drag != nil {
		n.setState(style.DropReady, h.drag.accepted(n, h.drag.event(n)))
	}
}

func (d *Drag) event(n *Node) *DropEvent {
	return &DropEvent{
		position: positionIn(n, d.x, d.y), Width: n.Layout.Rect.W, Height: n.Layout.Rect.H,
		Data: d.Data, External: d.External, Files: d.Files, Mods: d.host.mods, Copy: d.Copy(), node: n,
	}
}

func (e *DropEvent) over() *DropEvent { e.Over = true; return e }

// Copy reports whether the user wants a copy.
func (d *Drag) Copy() bool {
	key := backend.ModControl
	if runtime.GOOS == "darwin" {
		key = backend.ModAlt
	}
	return d.External || d.host.mods.Has(key)
}

func (d *Drag) accepted(n *Node, e *DropEvent) (yes bool) {
	if n.box == nil || n.box.Drop == nil || !enabled(n) {
		return false
	}
	if n.box.Drop.Accept == nil {
		return true
	}
	d.host.handle(n, "Drop.Accept", func() { yes = n.box.Drop.Accept(e) })
	return yes
}

// Over moves what is dragged to a position in a scene, or nowhere if the scene is nil.
func (d *Drag) Over(s *Scene, x, y float64) {
	d.scene, d.x, d.y, d.path = s, x, y, nil
	if s != nil {
		d.path = s.hit(x, y)
	}
	var target *Node
	var e *DropEvent
	for _, n := range d.path {
		if n.box == nil || n.box.Drop == nil {
			continue
		}
		if e = d.event(n); d.accepted(n, e.over()) {
			target = n
			break
		}
	}
	if target != d.target {
		d.leave()
		d.target = target
		if target != nil {
			target.setState(style.DropOver, true)
			d.told = DropEvent{}
		}
	}
	if target == nil {
		return
	}
	now := DropEvent{position: e.position, Width: e.Width, Height: e.Height, Mods: e.Mods, node: target}
	// If the content moved below a resting pointer, something else is there now.
	if before := &d.told; d.moves == s.moves && before.node == target && before.position == now.position && before.Width == now.Width && before.Height == now.Height && before.Mods == now.Mods {
		return
	}
	d.told, d.moves = now, s.moves
	if fn := target.box.Drop.OnOver; fn != nil {
		defer trace.Calling("OnOver", fn)()
		d.host.handle(target, "Drop.OnOver", func() { fn(e) })
	}
}

func (d *Drag) leave() {
	n := d.target
	if n == nil {
		return
	}
	d.target = nil
	n.setState(style.DropOver, false)
	if n.box.Drop != nil && n.box.Drop.OnLeave != nil {
		d.host.handle(n, "Drop.OnLeave", n.box.Drop.OnLeave)
	}
}

// Finish ends the drag, by dropping if drop is set and something accepts it.
func (d *Drag) Finish(drop bool) {
	result, target := DropCanceled, d.target
	d.host.drag = nil
	if d.host.Trace != nil {
		r := trace.Record{Kind: trace.Input, Name: "drop", Value: trace.Value("", d.Data)}
		if d.External {
			r.Value = trace.Value("", d.Files)
		}
		switch {
		case !drop:
			r.Name = "drag canceled"
		case target == nil:
			r.Note = "nothing here accepts it"
		default:
			r.Name, r.Target, r.Path = "drop on", describe(target), d.host.where(target)
		}
		defer d.host.Trace.Begin(r)()
	}
	for _, n := range d.host.targets {
		n.setState(style.DropReady, false)
	}
	d.leave()
	if drop && target != nil && target.box.Drop != nil && target.Scene() != nil {
		e := d.event(target).over()
		if fn := target.box.Drop.OnDrop; fn != nil && d.accepted(target, e) {
			if result = DropMoved; e.Copy {
				result = DropCopied
			}
			end := trace.Calling("OnDrop", fn)
			d.host.handle(target, "Drop.OnDrop", func() { fn(e) })
			end()
		}
	}
	if d.Source == nil {
		return
	}
	d.Source.setState(style.Dragging, false)
	props := d.props
	if d.Source.Scene() != nil && d.Source.box.Drag != nil {
		props = d.Source.box.Drag // the current one
	}
	if props.OnEnd != nil {
		defer trace.Calling("OnEnd", props.OnEnd)()
		d.host.handle(d.Source, "Drag.OnEnd", func() { props.OnEnd(result) })
	}
}

// Accepted reports whether something under the pointer accepts what is dragged.
func (d *Drag) Accepted() bool { return d.target != nil }

// Preview returns the function that makes the preview, or nil if that is a picture of the source.
func (d *Drag) Preview() func() component.Node {
	if d.props == nil {
		return func() component.Node { return nil }
	}
	return d.props.Preview
}

// Turn scrolls what is under the pointer with the mouse wheel.
func (d *Drag) Turn(dx, dy float64) {
	if d.scene != nil {
		d.scene.scroll(d.path, dx, dy)
	}
}

const (
	edgeDelay = 250 * time.Millisecond // before the content scrolls
	edgeSpeed = 900                    // units per second, directly at the edge
	edgeSize  = 40
)

// Scroll moves the content of a scrolling box while the pointer is near one of its edges. It reports
// whether it has to be called again soon.
func (d *Drag) Scroll(now time.Time) bool {
	speed := func(at, size float64) float64 {
		zone := min(edgeSize, size/4)
		switch {
		case at < zone:
			return -edgeSpeed * (zone - max(0, at)) / zone
		case at > size-zone:
			return edgeSpeed * (min(size, at) - (size - zone)) / zone
		}
		return 0
	}
	for _, n := range d.path {
		if n.box == nil || n.box.Scroller == nil {
			continue
		}
		s := n.box.Scroller
		p := positionIn(n, d.x, d.y)
		vx, vy := speed(p.X, n.Layout.Rect.W), speed(p.Y, n.Layout.Rect.H)
		if vx < 0 && s.X() <= 0 || vx > 0 && s.X() >= s.MaxX() {
			vx = 0
		}
		if vy < 0 && s.Y() <= 0 || vy > 0 && s.Y() >= s.MaxY() {
			vy = 0
		}
		if vx == 0 && vy == 0 {
			continue
		}
		if d.near.IsZero() {
			d.near, d.at = now, now
		}
		if now.Sub(d.near) >= edgeDelay {
			step := min(now.Sub(d.at), 50*time.Millisecond).Seconds()
			s.Set(s.X()+vx*step, s.Y()+vy*step)
		}
		d.at = now
		return true
	}
	d.near = time.Time{}
	return false
}

// PaintSource draws a picture of the source so that it follows the pointer, which is at x, y of a
// window with the given size.
func (d *Drag) PaintSource(c *Canvas, x, y, width, height float64) {
	n := d.Source
	if n == nil || n.shown == nil || n.Scene() == nil {
		return // it was scrolled out of sight, for example
	}
	window := geom.Rect{W: width, H: height}
	x, y = x-d.GrabX, y-d.GrabY
	c.add(backend.Command{Kind: backend.KindClip, Rect: window})
	p := painter{canvas: c, host: d.host}
	in := inherited{clip: window, opacity: 1}
	for o := n; o != nil; o = o.parent {
		if o.shown != nil && o.shown.ColorSet {
			in.color = o.shown.Text.Color
			break
		}
	}
	// The source itself is often paler while it is dragged. The picture is not.
	shown := n.shown
	look := *shown
	look.Opacity, look.Transform = 1, style.Transform{}
	n.shown = &look
	defer func() { n.shown = shown }()
	const opacity = 0.85
	if c.layers {
		area := p.extent(n, geom.Rect{X: x, Y: y, W: n.Layout.Rect.W, H: n.Layout.Rect.H}).Intersect(window)
		if area.Empty() {
			return
		}
		c.add(backend.Command{Kind: backend.KindLayer, Rect: area, Color: white(opacity)})
		defer c.add(backend.Command{Kind: backend.KindLayerEnd})
	} else {
		in.opacity = opacity
	}
	p.node(n, x-n.Layout.Rect.X, y-n.Layout.Rect.Y, in)
}

// Contents converts a position in the window to one in the content of the scrolling box.
func (s *Scroller) Contents(x, y float64) (cx, cy float64) {
	if s.node == nil || len(s.node.children) == 0 {
		return 0, 0
	}
	p := positionIn(s.node.children[0], x, y)
	return p.X, p.Y
}
