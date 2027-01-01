package engine

import (
	"math"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/geom"
	"github.com/mcisback/go-react-gui/internal/scene"
	"github.com/mcisback/go-react-gui/internal/trace"
)

// View shows a scene in a window or popup. Views with a native window implement
// backend.Application.
type View struct {
	engine *Engine
	scene  *scene.Scene
	portal *scene.Node // nil for the main window
	parent *View       // the view that contains the portal
	popup  bool
	native bool // has or will have a window of the backend

	// Position relative to the parent, for popups.
	x, y float64
	w, h float64

	// Native views only.
	opening bool
	failed  bool
	host    backend.Host // nil unless the window is open
	canvas  *scene.Canvas
	scale   float64
	title   string
	size    [2]int // last requested by the props
	target  *View  // that receives the events of a held button
	last    *View  // under the pointer
	typing  bool

	// Text that was entered because the user went on during a composition. Some input methods send it once more.
	finished   string
	finishedAt time.Time

	px, py float64 // pointer
}

var (
	_ backend.Application = (*View)(nil)
	_ backend.Accessible  = (*View)(nil)
)

func (v *View) props() *scene.PortalProps {
	p, _ := v.portal.Portal()
	return p
}

// Host returns the window of the backend.
func (v *View) Host() backend.Host { return v.host }

// Capabilities returns the capabilities of the backend.
func (v *View) Capabilities() backend.Capabilities { return v.engine.config.Capabilities }

// Size returns the size of the content.
func (v *View) Size() (w, h float64) { return v.w, v.h }

// Dispatch runs fn on the UI thread.
func (v *View) Dispatch(fn func()) { v.engine.runtime.Dispatch(fn) }

// window returns the nearest view that is not a popup.
func (v *View) window() *View {
	for v.popup {
		v = v.parent
	}
	return v
}

// surface returns the native view on which v is drawn, and the position there.
func (v *View) surface() (s *View, x, y float64) {
	for !v.native {
		x, y = x+v.x, y+v.y
		v = v.parent
	}
	return v, x, y
}

// overlays returns the popups that are drawn on a native view, topmost last.
func (v *View) overlays() (out []*View) {
	for _, o := range v.engine.views {
		if !o.native {
			if s, _, _ := o.surface(); s == v {
				out = append(out, o)
			}
		}
	}
	return out
}

func (v *View) inside(ancestor *View) bool {
	for ; v != nil; v = v.parent {
		if v == ancestor {
			return true
		}
	}
	return false
}

// refresh applies changed props, opens the window if necessary and places popups.
func (v *View) refresh() {
	p := v.props()
	if v.popup {
		v.place(p)
	}
	if !v.native || v.failed {
		return
	}
	if v.host != nil {
		if !v.popup {
			if v.title != p.Title {
				v.title = p.Title
				v.host.SetTitle(p.Title)
			}
			if s := [2]int{p.Width, p.Height}; s != v.size {
				v.size = s
				v.host.SetSize(p.Width, p.Height)
			}
		}
		return
	}
	parent, _, _ := v.parent.surface()
	if v.opening || parent.host == nil || (v.popup && (v.w == 0 || v.h == 0)) {
		return
	}
	o := backend.WindowOptions{
		Title: p.Title, Width: p.Width, Height: p.Height, MinWidth: p.MinWidth, MinHeight: p.MinHeight,
		FixedSize: p.FixedSize, Modal: p.Modal, BehindCurrentWindows: p.BehindCurrentWindows,
	}
	if v.popup {
		o = backend.WindowOptions{
			Popup: true, Passive: p.Passive, FixedSize: true,
			X: int(math.Round(v.x)), Y: int(math.Round(v.y)), Width: int(v.w), Height: int(v.h),
		}
	}
	v.title, v.size = p.Title, [2]int{p.Width, p.Height}
	opener, ok := parent.host.(backend.WindowOpener)
	if !ok || (!v.popup && !v.engine.config.Capabilities.MultiWindow) {
		v.openError(backend.ErrUnsupported)
		return
	}
	v.opening = true
	if err := opener.OpenWindow(o, v); err != nil {
		v.opening = false
		v.openError(err)
	}
}

// place computes the size and position of a popup from its content and anchor.
func (v *View) place(p *scene.PortalProps) {
	surface, ox, oy := v.parent.surface()
	if p.Placement >= scene.PlaceFill {
		// Popups of popups with a window of their own refer to the main one, too.
		for surface.popup {
			ox, oy = ox+surface.x, oy+surface.y
			var x, y float64
			surface, x, y = surface.parent.surface()
			ox, oy = ox+x, oy+y
		}
	}
	if surface.w == 0 {
		return
	}
	anchor := v.portal.Anchor().Bounds()
	limit := surface.w
	if v.native && surface.host != nil {
		if d := surface.host.Display(); d.Width > 0 {
			limit = float64(d.Width)
		}
	}
	media := v.window()
	v.scene.SetWindow(media.w, media.h)
	size := v.scene.Natural(limit)
	w, h := math.Ceil(size.W), math.Ceil(size.H)
	if p.MatchWidth {
		w = max(w, math.Ceil(anchor.W))
	}
	at := func(pl scene.Placement) (x, y float64) {
		switch pl {
		case scene.PlaceAbove:
			return anchor.X, anchor.Y - h - p.Gap
		case scene.PlaceRight:
			return anchor.X + anchor.W + p.Gap, anchor.Y
		case scene.PlaceLeft:
			return anchor.X - w - p.Gap, anchor.Y
		case scene.PlaceAt:
			return anchor.X + p.X, anchor.Y + p.Y
		}
		return anchor.X, anchor.Y + anchor.H + p.Gap
	}
	x, y := at(p.Placement)
	if p.Placement >= scene.PlaceFill {
		if p.Placement == scene.PlaceFill {
			w, h = surface.w, surface.h
		}
		x, y = (surface.w-w)/2, (surface.h-h)/2
		switch p.Placement {
		case scene.PlaceTopLeft, scene.PlaceBottomLeft:
			x = p.Gap
		case scene.PlaceTopRight, scene.PlaceBottomRight:
			x = surface.w - w - p.Gap
		}
		switch p.Placement {
		case scene.PlaceTop, scene.PlaceTopLeft, scene.PlaceTopRight:
			y = p.Gap
		case scene.PlaceBottom, scene.PlaceBottomLeft, scene.PlaceBottomRight:
			y = surface.h - h - p.Gap
		}
		x, y = math.Floor(x)-ox, math.Floor(y)-oy
	} else if !v.native {
		// Use the opposite side if only that has enough room, and stay in the
		// window. Native popups are kept on the screen by the system.
		fits := func(x, y float64) bool {
			if p.Placement == scene.PlaceLeft || p.Placement == scene.PlaceRight {
				return x+ox >= 0 && x+ox+w <= surface.w
			}
			return y+oy >= 0 && y+oy+h <= surface.h
		}
		opposite := [...]scene.Placement{scene.PlaceAbove, scene.PlaceBelow, scene.PlaceLeft, scene.PlaceRight}
		if p.Placement != scene.PlaceAt && !fits(x, y) {
			if x2, y2 := at(opposite[p.Placement]); fits(x2, y2) {
				x, y = x2, y2
			}
		}
		x = max(0, min(x+ox, surface.w-w)) - ox
		y = max(0, min(y+oy, surface.h-h)) - oy
	}
	if x == v.x && y == v.y && w == v.w && h == v.h {
		return
	}
	resized := w != v.w || h != v.h
	v.x, v.y, v.w, v.h = x, y, w, h
	v.scene.Resize(w, h)
	if !v.native {
		surface.scene.Repaint()
	} else if v.host != nil {
		v.host.SetPosition(int(math.Round(x)), int(math.Round(y)))
		if resized {
			v.host.SetSize(int(w), int(h))
		}
	}
}

// close is called when the portal was removed.
func (v *View) close() {
	if d := v.engine.drag; d != nil && d.from == v {
		d.finish(false) // its end would never be reported
	}
	if v.native {
		if v.host != nil {
			v.host.CloseWindow()
		}
		v.failed = true // do not open it anymore
	} else if s, _, _ := v.surface(); s != nil {
		s.scene.Repaint()
	}
}

// Start implements backend.Application.
func (v *View) Start(h backend.Host) {
	e := v.engine
	defer e.tracer.Enter()()
	v.host, v.opening = h, false
	v.canvas = e.nodes.NewCanvas(h, e.config.Capabilities.MaxTextureSize, e.config.Capabilities.Layers, e.config.Report)
	if v == e.main {
		e.start(h)
	} else if v.failed {
		h.CloseWindow() // the portal is gone already
	}
}

// Stop implements backend.Application.
func (v *View) Stop() {
	if v == v.engine.main {
		defer v.engine.tracer.Close()
		defer v.engine.tracer.Enter()()
		if d := v.engine.drag; d != nil {
			d.finish(false)
		}
		v.engine.inspect.stop()
		v.engine.runtime.Close()
	}
	v.canvas.Close()
	v.host = nil
}

// Frame implements backend.Application: input, components, layout, then painting.
// Each step is skipped if nothing it depends on has changed.
func (v *View) Frame(in *backend.Input) backend.Output {
	e := v.engine
	defer e.tracer.Enter()()
	if in.TexturesLost {
		v.canvas.Lost()
		v.scene.Repaint()
	}
	if in.Scale != v.scale {
		v.scale = in.Scale
		v.scene.Repaint()
	}
	if !v.popup {
		v.w, v.h = in.Width, in.Height
		v.scene.SetWindow(v.w, v.h)
	}
	v.scene.Resize(v.w, v.h)
	now := in.Time
	if now.IsZero() {
		now = time.Now()
	}
	e.appearance(in.Appearance)
	e.animate(now)
	e.update()
	for i := range in.Events {
		v.handle(&in.Events[i])
		// Components are updated between events, so that a handler never acts
		// on an interface that an earlier event already replaced.
		e.update()
	}
	e.drag.frame(v, now)

	overlays := v.overlays()
	changed := v.scene.Dirty()
	for _, o := range overlays {
		changed = changed || o.scene.Dirty()
	}
	if changed && v.host != nil {
		scale := v.scale
		if scale <= 0 {
			scale = 1
		}
		v.canvas.Paint(scale, func() {
			v.scene.Paint(v.canvas, 0, 0)
			for _, o := range overlays {
				_, x, y := o.surface()
				// Shadows reach beyond the popup.
				o.scene.PaintAbove(v.canvas, x, y, geom.Rect{W: v.w, H: v.h})
			}
			e.drag.paint(v)
			e.inspect.paint(v)
		})
	}
	v.updateTextInput()
	e.wakeOthers(v)
	if v.host != nil && (v.scene.Moving() || slices.ContainsFunc(overlays, func(o *View) bool { return o.scene.Moving() })) {
		v.host.Wake() // for the next step of the animation
	}

	e.inspect.frame(v, changed)

	cursor := v.scene.Cursor()
	if v.last != nil && v.last != v {
		cursor = v.last.scene.Cursor()
	}
	if d := e.drag; d != nil && !d.External {
		cursor = d.cursor()
	}
	return backend.Output{Commands: v.canvas.Commands, Changed: changed, Cursor: cursor}
}

// wakeOthers requests frames for the other windows that have something to show.
func (e *Engine) wakeOthers(current *View) {
	wake := func(v *View) {
		if s, _, _ := v.surface(); s != current && s.host != nil && v.scene.Dirty() {
			s.host.Wake()
		}
	}
	wake(e.main)
	for _, v := range e.views {
		wake(v)
	}
}

// outside is a position that no box contains.
const outside = -1e6

func (v *View) handle(ev *backend.Event) {
	switch ev.Kind {
	case backend.EventCloseRequest:
		defer v.engine.tracer.Begin(trace.Record{Kind: trace.Input, Name: "close the window"})()
		if v.portal == nil {
			for _, ask := range slices.Clone(v.engine.guards) {
				agreed := false
				v.scene.Call(func() { agreed = (*ask)() })
				if !agreed {
					return
				}
			}
			v.host.CloseWindow()
		} else {
			v.scene.Call(v.props().OnClose)
		}
		return
	case backend.EventFocusLost:
		v.engine.nodes.ForgetKeys()
		v.finishComposing()
		if d := v.engine.drag; d != nil && !d.External {
			d.finish(false)
		}
		v.engine.dismiss(func(p *View) bool { return p.window() == v.window() })
		return
	}
	if v.engine.inspect.input(v, ev) || v.handleDrag(ev) {
		return
	}
	if v.blocked() {
		return
	}
	switch ev.Kind {
	case backend.EventPointerMove:
		v.px, v.py = ev.X, ev.Y
		v.movePointer()
	case backend.EventPointerButton:
		if ev.Down && v.finishComposing() {
			v.engine.update()
		}
		v.pressButton(ev)
	case backend.EventScroll:
		v.under().scene.Scroll(ev.DX, ev.DY)
	case backend.EventKey:
		t := v.keyTarget()
		stopped := t.scene.Key(ev.Key, ev.Down, ev.Repeat, ev.Mods)
		if t.popup && ev.Key == backend.KeyEscape && ev.Down && !stopped {
			t.scene.Call(t.props().OnClose)
		}
	case backend.EventText:
		again := ev.Text == v.finished && time.Since(v.finishedAt) < 250*time.Millisecond
		v.finished = ""
		if again {
			return
		}
		s := v.keyTarget().scene
		s.Compose("", 0, 0)
		s.Text(ev.Text)
	case backend.EventCompose:
		v.keyTarget().scene.Compose(ev.Text, ev.From, ev.To)
	case backend.EventAction:
		v.act(ev)
	}
}

// finishComposing enters the text that an input method is still working on, and reports whether there was any.
func (v *View) finishComposing() bool {
	t := v.keyTarget().scene.FinishComposing()
	if t != "" {
		v.finished, v.finishedAt = t, time.Now()
	}
	return t != ""
}

// blocked reports whether a modal window waits for an answer.
func (v *View) blocked() bool {
	for _, o := range v.engine.views {
		if !o.popup && o.host != nil && o.props().Modal && !v.inside(o) && o.inside(v.window()) {
			return true
		}
	}
	return false
}

// under returns the view under the pointer on a native view.
func (v *View) under() *View {
	overlays := v.overlays()
	for i := len(overlays) - 1; i >= 0; i-- {
		o := overlays[i]
		_, x, y := o.surface()
		if !o.props().Passive && (geom.Rect{X: x, Y: y, W: o.w, H: o.h}).Contains(v.px, v.py) {
			return o
		}
	}
	return v
}

func (v *View) movePointer() {
	t := v.target
	if t == nil {
		t = v.under()
	}
	_, x, y := t.surface()
	if n := t.scene.Grabbed(v.px-x, v.py-y); n != nil && v.engine.beginDrag(v, t, n) {
		v.target, v.last = nil, nil
		return
	}
	if v.last != nil && v.last != t {
		v.last.scene.PointerMove(outside, outside)
	}
	v.last = t
	t.scene.PointerMove(v.px-x, v.py-y)
}

func (v *View) pressButton(ev *backend.Event) {
	if !ev.Down {
		t := v.target
		if t == nil {
			t = v.under()
		}
		t.scene.PointerUp(ev.Button)
		if !t.scene.Captured() {
			v.target = nil
			v.movePointer()
		}
		return
	}
	t := v.under()
	if v.target == nil {
		// A press outside of a popup dismisses it and does nothing else, so that
		// a button that toggles a popup can close it.
		dismissed := v.engine.dismiss(func(p *View) bool { return !t.inside(p) && !(p.parent == t && p.props().Attached) })
		if dismissed {
			return
		}
		v.movePointer()
		v.target = t
	}
	v.target.scene.PointerDown(ev.Button)
}

// dismiss asks the owners of the matching popups to close them, topmost first.
func (e *Engine) dismiss(match func(*View) bool) (any bool) {
	for i := len(e.views) - 1; i >= 0; i-- {
		if p := e.views[i]; p.popup && !p.props().Passive && !p.props().Persistent && match(p) {
			p.scene.Call(p.props().OnClose)
			any = true
		}
	}
	return any
}

// keyTarget returns the topmost popup of the window, or the window itself.
func (v *View) keyTarget() *View {
	w := v.window()
	t := w
	for _, p := range v.engine.views {
		if p.popup && !p.props().Passive && !p.props().Persistent && p.window() == w {
			t = p
		}
	}
	return t
}

// updateTextInput tells the backend whether text is expected.
func (v *View) updateTextInput() {
	ti, ok := v.host.(backend.TextInput)
	if !ok {
		return
	}
	t := v.keyTarget()
	s, x, y := t.surface()
	area, typing := t.scene.TextTarget()
	typing = typing && s == v
	if typing || v.typing {
		area.X, area.Y = area.X+x, area.Y+y
		if t.scene.Interrupted() && typing {
			ti.SetTextInput(false, area) // the input method starts anew
		}
		v.typing = typing
		ti.SetTextInput(typing, area)
	}
}

// Restyled returns how many styles were computed so far, for tests and measurements.
func (v *View) Restyled() int {
	n := v.engine.main.scene.Restyled
	for _, o := range v.engine.views {
		n += o.scene.Restyled
	}
	return n
}

// Outline describes what is on screen in the window, for people and programs that cannot see it.
func (v *View) Outline() string {
	var b strings.Builder
	v.scene.Outline(&b, 0)
	for _, o := range v.overlays() {
		o.scene.Outline(&b, 0)
	}
	return b.String()
}

// Describe implements backend.Accessible.
func (v *View) Describe() (out []backend.Element, focus uint64) {
	out = v.scene.Elements(0, 0)
	target := v.keyTarget()
	focus = focused(out, false)
	for _, o := range v.popups() {
		list := o.scene.Elements(o.from(v))
		if o == target {
			focus = focused(list, true)
		}
		out = append(out, list...)
	}
	return out, focus
}

// popups returns those that belong to this window or popup, also if they have a window of their own.
func (v *View) popups() (out []*View) {
	for _, o := range v.engine.views {
		if o != v && o.popup && o.inside(v) && o.window() == v.window() {
			out = append(out, o)
		}
	}
	return out
}

// from returns the position of a popup in the window or popup that it belongs to.
func (v *View) from(window *View) (x, y float64) {
	for ; v != window; v = v.parent {
		x, y = x+v.x, y+v.y
	}
	return x, y
}

// focused returns the element that the keyboard belongs to: the one with the focus, or the current row in it. Menus and lists of
// options work without the focus, so their current row counts as well.
func focused(list []backend.Element, popup bool) uint64 {
	var find func(list []backend.Element, match func(*backend.Element) bool) *backend.Element
	find = func(list []backend.Element, match func(*backend.Element) bool) *backend.Element {
		for i := range list {
			e := &list[i]
			if o := find(e.Inside, match); o != nil {
				return o
			}
			if match(e) {
				return e
			}
		}
		return nil
	}
	is := func(state string) func(*backend.Element) bool {
		return func(e *backend.Element) bool { return slices.Contains(e.States, state) }
	}
	if popup {
		if o := find(list, func(e *backend.Element) bool {
			return (e.Role == "option" || e.Role == "menu item") && is("current")(e)
		}); o != nil {
			return o.ID
		}
	}
	if e := find(list, is("focused")); e != nil {
		if row := find(e.Inside, is("current")); row != nil {
			return row.ID
		}
		return e.ID
	}
	if popup && len(list) > 0 {
		return list[0].ID
	}
	return 0
}

// act does what a screen reader asks for.
func (v *View) act(ev *backend.Event) {
	t := v
	for _, o := range v.popups() {
		if o.scene.Has(ev.Element) {
			t = o
		}
	}
	if !t.scene.Has(ev.Element) {
		return // it has disappeared in the meantime
	}
	// As with the mouse, something outside of an open menu only closes the menu.
	if ev.Action != backend.ActionShow && v.engine.dismiss(func(p *View) bool { return !t.inside(p) && !(p.parent == t && p.props().Attached) }) {
		return
	}
	press := func(k backend.Key, mods backend.Modifiers) {
		t.scene.Key(k, true, false, mods)
		v.engine.update()
		t.scene.Key(k, false, false, 0)
	}
	switch ev.Action {
	case backend.ActionShow:
		t.scene.Show(ev.Element)
	case backend.ActionFocus:
		t.scene.Focus(ev.Element)
	case backend.ActionClick:
		t.scene.Click(ev.Element)
	case backend.ActionOpen, backend.ActionClose:
		t.scene.Click(ev.Element)
		v.engine.update()
		if t.scene.IsRow(ev.Element) { // the click has only selected it
			press(map[backend.Action]backend.Key{backend.ActionOpen: backend.KeyArrowRight, backend.ActionClose: backend.KeyArrowLeft}[ev.Action], 0)
		}
	case backend.ActionMore, backend.ActionLess, backend.ActionSetValue:
		if !t.scene.Focus(ev.Element) {
			return
		}
		v.engine.update()
		switch {
		case ev.Action == backend.ActionMore:
			press(backend.KeyArrowRight, 0)
		case ev.Action == backend.ActionLess:
			press(backend.KeyArrowLeft, 0)
		default:
			all := backend.ModControl
			if runtime.GOOS == "darwin" {
				all = backend.ModMeta
			}
			press(backend.KeyA, all)
			if ev.Text == "" {
				press(backend.KeyDelete, 0)
			} else {
				t.scene.Text(ev.Text)
			}
		}
	}
}

// Locate returns the middle of the element that people would call by a text.
func (v *View) Locate(text string) (x, y float64, ok bool) {
	for quality := range scene.LocateQualities {
		for _, o := range slices.Backward(v.overlays()) {
			if x, y, ok := o.scene.Locate(text, quality); ok {
				_, dx, dy := o.surface()
				return x + dx, y + dy, true
			}
		}
		if x, y, ok := v.scene.Locate(text, quality); ok {
			return x, y, true
		}
	}
	return 0, 0, false
}
