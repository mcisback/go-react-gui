// Package widgets contains ready-made components for desktop applications: inputs with
// labels, selections, menus, dialogs, tabs, notifications, dates, tables and trees.
//
// They are built with the public functions of package ui only, so everything here can also
// serve as an example for components of your own. An application contains only those that it
// uses.
//
// # Conventions
//
//   - Values are passed as a ui.Binding: name.Bind() for a state, ui.Bind(value, set) for
//     anything else. If Value is left out, the component keeps the value itself, beginning
//     with Default. OnChange is called for every change that the user makes.
//   - ID and CSSClasses are for stylesheets. The documentation of each component says its name
//     there, and its parts.
//   - Functions are called on the UI thread.
//
// docs/widgets shows all components with pictures and examples.
package widgets

import (
	"strings"

	"github.com/mcisback/go-react-gui/icons"
	"github.com/mcisback/go-react-gui/internal/trace"
	"github.com/mcisback/go-react-gui/ui"
)

// Tone is the meaning of a message or mark. It selects the colors.
type Tone string

// Tones. In stylesheets they are classes.
const (
	Neutral Tone = ""
	Primary Tone = "primary"
	Info    Tone = "info"
	Success Tone = "success"
	Warning Tone = "warning"
	Danger  Tone = "danger"
)

func (t Tone) icon() *icons.Icon {
	switch t {
	case Success:
		return icons.CheckCircle
	case Warning:
		return icons.AlertTriangle
	case Danger:
		return icons.XCircle
	}
	return icons.Info
}

// classes joins the classes of a component with those given by the application.
func classes(own string, given []string) []string { return append(strings.Fields(own), given...) }

func text(class, s string) ui.Node {
	return ui.TextWithProps(ui.TextProps{CSSClasses: strings.Fields(class)}, s)
}

func part(name, s string) ui.Node { return ui.TextWithProps(ui.TextProps{Part: name}, s) }

// partOf makes a box that is a part of the component around it.
func partOf(name string, children ...ui.Node) ui.Node {
	return ui.BoxWithProps(ui.BoxProps{Part: name}, children...)
}

func icon(i *icons.Icon, size float64) ui.Node {
	if i == nil {
		return nil
	}
	return ui.Icon(ui.IconProps{Icon: i, Size: size, Part: "icon"})
}

func selected(on bool) ui.StyleState {
	if on {
		return ui.StateSelected
	}
	return 0
}

func checked(on bool) ui.StyleState {
	if on {
		return ui.StateChecked
	}
	return 0
}

func when(on bool, n ui.Node) ui.Node {
	if on {
		return n
	}
	return nil
}

// call calls a function of the application, unless it is nil. prop is the name of the property.
func call(prop string, fn func()) {
	if fn != nil {
		trace.Called(prop, fn)()
	}
}

// step returns the next index for a key that moves through a list, skipping the ones that
// cannot be selected. ok is false if the key does something else.
func step(e *ui.KeyEvent, at, count, page int, skip func(int) bool) (next int, ok bool) {
	dir, to := 1, at
	switch e.Key {
	case ui.KeyArrowDown:
		to = at + 1
	case ui.KeyArrowUp:
		to, dir = at-1, -1
	case ui.KeyPageDown:
		to = min(at+page, count-1)
	case ui.KeyPageUp:
		to, dir = max(at-page, 0), -1
	case ui.KeyHome:
		to = 0
	case ui.KeyEnd:
		to, dir = count-1, -1
	default:
		return at, false
	}
	for to >= 0 && to < count {
		if skip == nil || !skip(to) {
			return to, true
		}
		to += dir
	}
	return at, true
}
