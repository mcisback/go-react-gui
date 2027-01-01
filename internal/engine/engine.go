// Package engine connects the component runtime and the scenes to a backend and
// defines the lifecycle of a frame.
//
// There is one component tree for the whole application. The main window, every
// other window and every popup is a View with a scene of its own. Views that have
// a native window are driven by the backend; popups without one are drawn on top of
// the window that contains them.
package engine

import (
	"fmt"
	"runtime/debug"
	"slices"
	"time"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/internal/runtime"
	"github.com/mcisback/go-react-gui/internal/scene"
	"github.com/mcisback/go-react-gui/internal/text"
	"github.com/mcisback/go-react-gui/internal/trace"
	"github.com/mcisback/go-react-gui/style"
)

// Config describes the application to run.
type Config struct {
	Capabilities backend.Capabilities
	Fonts        *text.Fonts
	SystemFonts  bool // for characters that are not in Fonts
	Report       func(error)
	ErrorNode    func(error) runtime.Node
	// Root is the outermost node, which must be a box.
	Root runtime.Node
	// Context belongs to Root.
	Context *scene.Context
	// Trace receives everything that happens. It can be nil.
	Trace func(trace.Record)
	// Main will refer to the main window.
	Main *Handle
	// Preview wraps what follows the pointer while the user drags something, in a box.
	Preview func(content runtime.Node) runtime.Node
}

// Engine owns the component tree and all views.
type Engine struct {
	guards []*func() bool // are asked before the main window closes

	config  Config
	runtime *runtime.Runtime
	nodes   *scene.Host
	main    *View
	system  backend.Appearance
	views   []*View // of the portals, in the order of their creation
	drag    *drag   // nil unless the user drags something
	tracer  *trace.Tracer
	inspect inspection // nothing, except with the inspector
}

// New returns the application for the main window. The components are mounted when
// the backend starts it.
func New(c Config) backend.Application {
	e := &Engine{config: c}
	e.nodes = scene.NewHost(c.Fonts, func(phase, path string, v any) {
		c.Report(&runtime.ComponentError{Phase: phase, Path: path, Value: v, Stack: debug.Stack()})
	})
	e.tracer = trace.New(c.Trace)
	e.nodes.Trace = e.tracer
	e.nodes.Where = func(n *scene.Node) string { return e.runtime.Find(n).Path() }
	e.main = &View{engine: e, native: true}
	c.Main.view = e.main
	return e.main
}

// start mounts the components.
func (e *Engine) start(h backend.Host) {
	e.runtime = runtime.New(runtime.Config{
		Host: e.nodes, Report: e.config.Report, ErrorNode: e.config.ErrorNode, Wake: h.Wake, Context: e.config.Context, Trace: e.tracer,
	}, e.config.Root)
	e.main.scene = e.nodes.NewScene(e.runtime.Root().(*scene.Node))
	if e.config.SystemFonts {
		e.config.Fonts.UseSystem(e.runtime.Dispatch, func() {
			e.nodes.FontsChanged()
			e.main.scene.FontsChanged()
			for _, v := range e.views {
				v.scene.FontsChanged()
			}
		})
	}
}

// Handle refers to a window that may not be open yet or not anymore.
type Handle struct{ view *View }

// View returns the view while the window is open.
func (h *Handle) View() *View {
	if h == nil || h.view == nil || h.view.host == nil {
		return nil
	}
	return h.view
}

// Guard lets ask decide whether the main window closes when the user wants that. remove ends it.
func (h *Handle) Guard(ask func() bool) (remove func()) {
	if h == nil || h.view == nil {
		return func() {}
	}
	e, g := h.view.engine, &ask
	e.guards = append(e.guards, g)
	return func() { e.guards = slices.DeleteFunc(e.guards, func(o *func() bool) bool { return o == g }) }
}

// update evaluates components and brings the set of views and all layouts up to
// date.
func (e *Engine) update() {
	// The layout can lead to more updates, such as the visible rows of a list, and they
	// to another layout. What is left after some rounds is done in the next frame.
	for range 4 {
		e.runtime.Flush()
		e.syncViews()
		if !e.nodes.ApplyFocus() && !e.runtime.Pending() {
			break
		}
	}
}

// syncViews opens and closes views according to the portals in the tree.
func (e *Engine) syncViews() {
	for i := 0; i < len(e.views); {
		v := e.views[i]
		if slices.Contains(e.nodes.Portals, v.portal) {
			i++
			continue
		}
		e.views = slices.Delete(e.views, i, i+1)
		v.close()
	}
	for _, n := range e.nodes.Portals {
		if slices.ContainsFunc(e.views, func(v *View) bool { return v.portal == n }) {
			continue
		}
		parent := e.viewOf(n.Anchor())
		if parent == nil {
			continue // inside of something that is not shown
		}
		props, content := n.Portal()
		v := &View{engine: e, scene: content, parent: parent, portal: n, popup: props.Mode == scene.PopupPortal}
		if v.popup {
			v.native = e.config.Capabilities.Popups && !props.Inside
		} else {
			v.native = true
			if h, ok := props.Handle.(*Handle); ok {
				h.view = v
			}
		}
		e.views = append(e.views, v)
	}
	e.main.scene.UpdateLayout()
	for _, v := range e.views {
		v.refresh()
		v.scene.UpdateLayout()
	}
	e.drag.update()
}

// animate advances the animations of all windows, so that they stay in step.
func (e *Engine) animate(now time.Time) {
	e.main.scene.Animate(now)
	for _, v := range e.views {
		v.scene.Animate(now)
	}
}

// appearance tells the themes when the operating system switches between light
// and dark.
func (e *Engine) appearance(a backend.Appearance) {
	if a != e.system {
		e.system = a
		e.nodes.SetSystemMode(map[backend.Appearance]style.Mode{
			backend.AppearanceLight: style.Light, backend.AppearanceDark: style.Dark,
		}[a])
	}
}

// viewOf returns the view whose scene contains the node.
func (e *Engine) viewOf(n *scene.Node) *View {
	if n == nil {
		return nil
	}
	s := n.Scene()
	if s == e.main.scene {
		return e.main
	}
	for _, v := range e.views {
		if v.scene == s {
			return v
		}
	}
	return nil
}

func (v *View) openError(err error) {
	props, _ := v.portal.Portal()
	what := "popup"
	if !v.popup {
		what = fmt.Sprintf("window %q", props.Title)
	}
	v.failed = true
	v.engine.config.Report(fmt.Errorf("%s cannot be opened: %w", what, err))
}
