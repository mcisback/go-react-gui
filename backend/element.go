package backend

import "github.com/mcisback/go-react-gui/geom"

// Element is something on screen, described for programs and for people who cannot see it.
type Element struct {
	// Role is what it is, such as "button", "text field", "slider" or "text". A control of the application without a
	// known name is a "control".
	Role string
	// Name is how people call it, such as the text on a button or the label of a field. It is empty if nothing says it.
	Name string
	// Value is what it is set to, such as the content of a field. Passwords are dots.
	Value string
	// States are those that apply, such as "focused", "disabled" or "checked".
	States []string
	// Rect is its place in the window, in logical units. It can be outside of the visible part.
	Rect geom.Rect
	// Inside are the elements that belong to it.
	Inside []Element
}
