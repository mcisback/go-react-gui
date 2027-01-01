//go:build goreactgui_inspector

// Package inspector opens a second window next to the application. It shows all components and elements, and everything
// about the one that you click: its box with margin, border and padding, the rules of the stylesheets, and the properties
// and states of its component. It works like the developer tools of a browser.
//
// It is only for development. "greg run -inspector" and "greg dev -inspector" add it while compiling, without changing the
// project. Without the build tag goreactgui_inspector, this package does not exist, so a release cannot contain it.
// Without greg, import it in a file of the main package that has the same tag, and run that with
// "go run -tags goreactgui_inspector .":
//
//	//go:build goreactgui_inspector
//
//	package main
//
//	import _ "github.com/mcisback/go-react-gui/inspector"
package inspector

import (
	"errors"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/internal/engine"
	"github.com/mcisback/go-react-gui/internal/inspectorlook"
	"github.com/mcisback/go-react-gui/internal/runtime"
	"github.com/mcisback/go-react-gui/internal/scene"
	"github.com/mcisback/go-react-gui/style"
	"github.com/mcisback/go-react-gui/themes"
	"github.com/mcisback/go-react-gui/ui"
)

func init() { engine.Attach = attach }

// interval is how often the list follows an application that changes all the time.
var interval = 120 * time.Millisecond

// model is what the window shows. It is only used on the UI thread, which both applications share.
type model struct {
	app  *engine.Inspection
	tick ui.State[int] // changes to draw the window again
	open bool          // the window is there

	width, height int // at the beginning

	picking    bool
	inside     bool // show the components of the framework, too
	query      string
	closed     map[*runtime.Instance]bool
	selected   *runtime.Instance
	reveal     bool // scroll to the selected one
	shown      time.Time
	waiting    bool
	signature  uint64
	persistent store

	edits  changes
	tokens []style.TokenInfo // of the theme of the selected element, for suggestions
	edit   *editing          // nil unless the user is typing
}

// development reports whether the application was started by greg or by "go run", or is a test. A program that was built
// with the tag and given to somebody does not show the inspector.
func development() bool {
	if os.Getenv(Variable) != "" {
		return true
	}
	file, err := os.Executable()
	return err == nil && strings.Contains(filepath.ToSlash(file), "/go-build")
}

func attach(app *engine.Inspection) engine.Inspector {
	if !development() {
		return nil
	}
	m := &model{app: app, closed: map[*runtime.Instance]bool{}, picking: true, edits: newChanges()}
	m.persistent.path = os.Getenv(Variable)
	m.persistent.load()
	s := &m.persistent.saved
	if s.Known {
		m.picking, m.inside = s.Picking, s.Inside
		m.selected = find(app.Root(), s.Selected)
	}
	o := ui.WindowOptions{
		Title: "Inspector", Width: 880, Height: 680, MinWidth: 480, MinHeight: 320, Theme: themes.Default().Extend(inspectorlook.LookStyles).SetDensity("compact"),
	}
	if s.Known {
		o.Width, o.Height = s.Width, s.Height
	}
	m.width, m.height = o.Width, o.Height
	opener, ok := app.Host().(backend.WindowOpener)
	if !ok || !app.Capabilities().MultiWindow {
		log.Print("inspector: this backend supports only one window; use the default one")
		return nil
	}
	content, err := ui.InspectorApplication(o, func(ctx ui.Context) ui.Node { return ui.ComponentWithProps(window, m) }, app.Capabilities())
	if err == nil {
		err = opener.OpenWindow(backend.WindowOptions{
			Title: o.Title, Width: o.Width, Height: o.Height, MinWidth: o.MinWidth, MinHeight: o.MinHeight,
			// After a change of the code, the focus stays in the editor.
			BehindCurrentWindows: os.Getenv("GREG_RESTARTED") != "",
		}, content)
	}
	if err != nil {
		log.Printf("inspector: the window cannot be opened: %v", errors.Unwrap(err))
		return nil
	}
	return m
}

// draw updates the window.
func (m *model) draw() {
	if m.open {
		m.tick.Update(func(n int) int { return n + 1 })
	}
}

// Hovered implements engine.Inspector.
func (m *model) Hovered(i *runtime.Instance) { m.app.Highlight(i) }

// Picked implements engine.Inspector.
func (m *model) Picked(i *runtime.Instance) { m.choose(i, true) }

// Toggle implements engine.Inspector.
func (m *model) Toggle() { m.pick(!m.picking) }

// Escape implements engine.Inspector.
func (m *model) Escape() { m.pick(false) }

// Changed implements engine.Inspector.
func (m *model) Changed() {
	if !m.open || m.waiting {
		return
	}
	if now := m.app.Evaluations()<<20 + uint64(m.app.Moves()); now == m.signature {
		return
	} else if wait := interval - time.Since(m.shown); wait > 0 {
		m.waiting = true
		tick := m.tick
		time.AfterFunc(wait, func() { tick.Update(func(n int) int { return n + 1 }) })
		return
	}
	m.draw()
}

func (m *model) pick(on bool) {
	m.picking = on
	m.app.Pick(on)
	m.draw()
}

// choose selects a component or element. It opens everything around it and scrolls there.
func (m *model) choose(i *runtime.Instance, reveal bool) {
	if i == nil {
		return
	}
	if m.selected != i {
		m.edit = nil
	}
	m.selected, m.reveal = i, reveal
	if reveal {
		for p := i.Parent(); p != nil; p = p.Parent() {
			delete(m.closed, p)
		}
		if m.query != "" && !slices.ContainsFunc(m.rows(), func(r row) bool { return r.at == i }) {
			m.query = ""
		}
	}
	m.draw()
}

// row is a line of the list.
type row struct {
	at     *runtime.Instance
	depth  int
	branch bool
	title  title
}

// title is how a component or element is called.
type title struct {
	component string // or
	element   scene.Inspected
	key       any
}

func titleOf(i *runtime.Instance) (t title, ok bool) {
	t.key = i.Key()
	if name, _, _, _, is := i.Component(); is {
		t.component = name
		return t, true
	}
	if n, is := i.HostNode().(*scene.Node); is {
		t.element = n.Title()
		return t, true
	}
	return t, false
}

// text is what the search looks at.
func (t *title) text() string {
	if t.component != "" {
		return t.component
	}
	e := &t.element
	s := e.Name + " " + e.Part
	if e.ID != "" {
		s += " #" + e.ID
	}
	for _, c := range e.Classes {
		s += " ." + c
	}
	return s + " " + e.Text
}

// listed reports whether something has a line of its own. What only arranges others for the components has none.
func (m *model) listed(i *runtime.Instance) bool {
	if _, _, own, _, is := i.Component(); is {
		return own || m.inside
	}
	n, is := i.HostNode().(*scene.Node)
	return is && (m.inside || !n.Transparent() && n.InControl() == nil)
}

// rows lists what is visible, or matches the search together with everything around it.
func (m *model) rows() (out []row) {
	query := strings.ToLower(strings.TrimSpace(m.query))
	var visit func(i *runtime.Instance, depth int) (any bool)
	visit = func(i *runtime.Instance, depth int) bool {
		if !m.listed(i) {
			any := false
			for _, c := range i.Inside() {
				any = visit(c, depth) || any
			}
			return any
		}
		t, _ := titleOf(i)
		at := len(out)
		out = append(out, row{at: i, depth: depth, title: t})
		any := false
		if query != "" || !m.closed[i] {
			for _, c := range i.Inside() {
				any = visit(c, depth+1) || any
			}
			out[at].branch = len(out) > at+1 || len(i.Inside()) > 0 && m.hasRows(i)
		} else {
			out[at].branch = m.hasRows(i)
		}
		if query == "" || any || strings.Contains(strings.ToLower(t.text()), query) {
			return true
		}
		out = out[:at]
		return false
	}
	visit(m.app.Root(), 0)
	return out
}

// hasRows reports whether there is something to open.
func (m *model) hasRows(i *runtime.Instance) bool {
	return slices.ContainsFunc(i.Inside(), func(c *runtime.Instance) bool { return m.listed(c) || m.hasRows(c) })
}
