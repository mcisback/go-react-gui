package backend

import "github.com/mcisback/go-react-gui/geom"

// Element is something on screen, described for programs and for people who cannot see it.
type Element struct {
	// ID stays the same for as long as the element exists. It is never 0.
	ID uint64
	// Role is what it is, such as "button", "text field", "slider" or "text". A control of the application without a
	// known name is a "control".
	Role string
	// Name is how people call it, such as the text on a button or the label of a field. It is empty if nothing says it.
	Name string
	// Value is what it is set to, such as the content of a field. Passwords are dots.
	Value string
	// States are those that apply, such as "focused", "disabled" or "checked".
	States []string
	// Min and Max are the limits of a Value that is a number. Both are 0 if there are none.
	Min, Max float64
	// Level is that of a heading, from 1.
	Level int
	// Row is the place among the Rows of a list, from 1. Only those on screen are described.
	Row, Rows int
	// Anchor and Caret are where the selection in a field begins and where the caret is, in characters of the Value.
	Anchor, Caret int
	// Actions are what can be done with it.
	Actions Action
	// Rect is its place in the window, in logical units. It can be outside of the visible part.
	Rect geom.Rect
	// Inside are the elements that belong to it.
	Inside []Element
}

// Action is something that programs such as screen readers do with an Element, instead of the mouse and the keyboard. As the
// Actions of an Element, it is a set.
type Action uint8

const (
	ActionFocus    Action = 1 << iota // give it the keyboard
	ActionClick                       // like a click with the mouse
	ActionSetValue                    // replace the content of a field
	ActionMore                        // one step up, for a slider
	ActionLess                        // one step down
	ActionShow                        // scroll until it is visible
	ActionOpen                        // a list of options, a menu, or a branch of a tree
	ActionClose                       // the same
)

// Accessible is implemented by an Application that describes what is on screen. A backend that connects screen readers asks for
// it after frames, while one is running, and passes on what they do as an EventAction.
type Accessible interface {
	// Describe returns the elements of a window together with those of its popups, and the ID of the one that the keyboard
	// belongs to, or 0. In a list, that is the current row.
	Describe() (elements []Element, focus uint64)
}
