package engine

import (
	"math"
	"time"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/geom"
	"github.com/mcisback/go-react-gui/internal/runtime"
	"github.com/mcisback/go-react-gui/internal/scene"
)

// drag is what the user drags at the moment, possibly from one window to another. While it lasts,
// it receives all input of the pointer and the keyboard.
//
// What follows the pointer has a component tree of its own, because it must not end when its source
// disappears, for example when a list scrolls. The contexts are those of the source.
type drag struct {
	*scene.Drag
	engine *Engine
	view   *View // the window under the pointer, or the last one that was
	from   *View // the window that reports the movements
	inside bool  // the pointer is really there
	files  []string

	preview *runtime.Runtime // nil if a picture of the source follows the pointer
	content *scene.Scene     // of the preview
	w, h    float64
}

// beginDrag starts dragging a box of the view t, which is part of the window v. It reports whether
// there is something to drag.
func (e *Engine) beginDrag(v, t *View, n *scene.Node) bool {
	sd := t.scene.Begin(n)
	if sd == nil {
		return false
	}
	e.drag = &drag{Drag: sd, engine: e, view: v, from: v}
	if preview := sd.Preview(); preview != nil {
		var node runtime.Node
		t.scene.Call(func() { node = preview() })
		if node != nil {
			e.drag.show(node)
		}
	}
	e.drag.move(v)
	return true
}

func (d *drag) show(content runtime.Node) {
	e := d.engine
	d.preview = runtime.New(runtime.Config{
		Host: e.nodes, Report: e.config.Report, ErrorNode: e.config.ErrorNode, Wake: e.main.host.Wake,
		Within: e.runtime.Find(d.Source), Context: e.config.Context, Trace: e.tracer,
	}, e.config.Preview(content))
	d.content = e.nodes.NewScene(d.preview.Root().(*scene.Node))
	d.update()
}

// update brings the preview up to date.
func (d *drag) update() {
	if d == nil || d.preview == nil {
		return
	}
	d.preview.Flush()
	media := d.view.window()
	d.content.SetWindow(media.w, media.h)
	size := d.content.Natural(max(media.w, 1))
	d.w, d.h = math.Ceil(size.W), math.Ceil(size.H)
	d.content.Resize(d.w, d.h)
	if d.content.UpdateLayout() {
		d.view.scene.Repaint()
	}
}

// move continues at the pointer of a window, which may have moved into another one.
func (d *drag) move(v *View) {
	d.inside = v.px >= 0 && v.py >= 0 && v.px < v.w && v.py < v.h
	if finder, ok := v.host.(backend.WindowFinder); ok {
		if h, x, y := finder.WindowAt(v.px, v.py); h != nil {
			if o := d.engine.viewWith(h); o != nil {
				o.px, o.py, d.inside = x, y, true
				v = o
			}
		}
	}
	if v != d.view {
		d.view.scene.Repaint()
		d.view = v
	}
	v.scene.Repaint()
	d.over()
}

// over finds out what is under the pointer.
func (d *drag) over() {
	v := d.view
	if !d.inside || v.host == nil || v.blocked() {
		d.Over(nil, 0, 0)
		return
	}
	t := v.under()
	_, x, y := t.surface()
	d.Over(t.scene, v.px-x, v.py-y)
}

// frame continues without input: content may have moved below the pointer, and near the edges of
// something that scrolls, it does.
func (d *drag) frame(v *View, now time.Time) {
	if d == nil || v != d.view {
		return
	}
	d.over()
	if d.inside && d.Scroll(now) {
		d.over()
		v.scene.Repaint()
		v.host.Wake()
	}
	d.engine.update()
}

func (d *drag) paint(v *View) {
	switch {
	case d == nil || v != d.view || !d.inside:
	case d.preview != nil:
		// Next to the pointer, so that what is below remains visible, but not beyond the window.
		x, y := min(v.px+12, v.w-d.w), min(v.py+12, v.h-d.h)
		d.content.PaintAbove(v.canvas, max(0, x), max(0, y), geom.Rect{W: v.w, H: v.h})
	case d.Preview() == nil:
		d.PaintSource(v.canvas, v.px, v.py, v.w, v.h)
	}
}

func (d *drag) cursor() backend.Cursor {
	if d.Accepted() {
		return backend.CursorMove
	}
	return backend.CursorNotAllowed
}

func (d *drag) finish(drop bool) {
	if drop {
		d.over() // something may have changed since the last movement
	}
	d.engine.drag = nil
	d.view.scene.Repaint()
	d.Files = d.files
	d.Finish(drop)
	if d.preview != nil {
		d.preview.Close()
	}
}

// viewWith returns the view with a native window.
func (e *Engine) viewWith(h backend.Host) *View {
	if e.main.host == h {
		return e.main
	}
	for _, v := range e.views {
		if v.host == h {
			return v
		}
	}
	return nil
}

// handleDrag handles an event that concerns dragging, or arrives during it.
func (v *View) handleDrag(ev *backend.Event) (handled bool) {
	e := v.engine
	external := func() *drag {
		if e.drag != nil && !e.drag.External {
			e.drag.finish(false)
		}
		if e.drag == nil {
			e.drag = &drag{Drag: e.nodes.BeginExternal(), engine: e, view: v, from: v}
		}
		return e.drag
	}
	switch ev.Kind {
	case backend.EventDragOver:
		v.px, v.py = ev.X, ev.Y
		external().move(v)
		return true
	case backend.EventDropFile:
		d := external()
		d.files = append(d.files, ev.Text)
		return true
	case backend.EventDrop:
		v.px, v.py = ev.X, ev.Y
		d := external()
		d.move(v)
		d.finish(true)
		return true
	case backend.EventDragLeave:
		if e.drag != nil && e.drag.External {
			e.drag.finish(false)
		}
		return true
	}
	d := e.drag
	if d == nil || d.External {
		return false
	}
	switch ev.Kind {
	case backend.EventPointerMove:
		v.px, v.py = ev.X, ev.Y
		d.move(v)
	case backend.EventPointerButton:
		if ev.Down || ev.Button == backend.ButtonPrimary {
			d.finish(!ev.Down) // another button cancels
			e.update()
			if v.host != nil {
				v.movePointer()
			}
		}
	case backend.EventScroll:
		d.Turn(ev.DX, ev.DY)
	case backend.EventKey:
		e.nodes.NoteKey(ev.Key, ev.Down, ev.Mods)
		if ev.Key == backend.KeyEscape && ev.Down {
			d.finish(false)
		} else {
			d.over() // the user may want a copy now
		}
	}
	return true
}
