package ui

import (
	"github.com/mcisback/go-react-gui/internal/engine"
	"github.com/mcisback/go-react-gui/internal/runtime"
	"github.com/mcisback/go-react-gui/internal/scene"
)

// WindowProps configures a SubWindow.
type WindowProps struct {
	// ID and CSSClasses are for stylesheets, in which the name is "window".
	ID         string
	CSSClasses []string

	Title string
	// Width and Height are the initial size in logical units; 0 means 480 by 320.
	// Changing them later resizes the window.
	Width, Height       int
	MinWidth, MinHeight int
	FixedSize           bool
	// BehindCurrentWindows opens the window without giving it the focus.
	BehindCurrentWindows bool
	// Modal blocks the window that opened this one while it is open.
	Modal bool
	// OnClose is called when the user wants to close the window. It closes only
	// if the application stops rendering it.
	OnClose func()

	children []Node
}

// SubWindow shows its children in another window for as long as it is rendered. It
// belongs to the component tree like any other node: state, context and themes
// reach into it, and removing it closes the window.
//
//	if settingsOpen.Get() {
//		settings = ui.SubWindow(ui.WindowProps{
//			Title:   "Settings",
//			OnClose: func() { settingsOpen.Set(false) },
//		}, ui.Component(Settings))
//	}
//
// It requires a backend with the MultiWindow capability. Otherwise the error
// ErrUnsupported is reported to WindowOptions.OnError and nothing is shown.
func SubWindow(p WindowProps, children ...Node) Node {
	p.children = children
	return ComponentWithProps(subWindow, p)
}

func subWindow(ctx Context, p WindowProps) Node {
	handle := UseRef(ctx, "handle", &engine.Handle{}).Current
	set(&p.Width, 480)
	set(&p.Height, 320)
	return runtime.Primitive(scene.PortalKind, &scene.PortalProps{
		Mode: scene.WindowPortal, Handle: handle, ID: p.ID, Classes: p.CSSClasses,
		Title: p.Title, Width: p.Width, Height: p.Height, MinWidth: p.MinWidth, MinHeight: p.MinHeight,
		FixedSize: p.FixedSize, Modal: p.Modal, BehindCurrentWindows: p.BehindCurrentWindows, OnClose: p.OnClose,
	}, []Node{windowContext.Provide(Window{handle}, p.children...)})
}

// Placement is where a Popup goes relative to its anchor.
type Placement = scene.Placement

// Placements. If there is not enough room, a popup moves to where there is.
const (
	PlaceBelow = scene.PlaceBelow
	PlaceAbove = scene.PlaceAbove
	PlaceRight = scene.PlaceRight
	PlaceLeft  = scene.PlaceLeft
	// PlaceAt puts the popup at PopupProps.X and Y, relative to the box around it.
	PlaceAt = scene.PlaceAt

	// These refer to the window instead of the box. PlaceFill covers all of it.
	PlaceFill        = scene.PlaceFill
	PlaceCenter      = scene.PlaceCenter
	PlaceTop         = scene.PlaceTop
	PlaceBottom      = scene.PlaceBottom
	PlaceTopLeft     = scene.PlaceTopLeft
	PlaceTopRight    = scene.PlaceTopRight
	PlaceBottomLeft  = scene.PlaceBottomLeft
	PlaceBottomRight = scene.PlaceBottomRight
)

// PopupProps configures a Popup.
type PopupProps struct {
	// ID and CSSClasses are for stylesheets, in which the name is "popup". The
	// built-in themes have the classes "menu" and "tooltip".
	ID         string
	CSSClasses []string

	Placement  Placement
	Gap        float64 // distance from the anchor, or from the edge of the window
	X, Y       float64 // for PlaceAt
	MatchWidth bool    // at least as wide as the anchor
	// Passive popups, such as tooltips, ignore all input.
	Passive bool
	// Persistent popups, such as notifications, react to the pointer, but leave the
	// keyboard to the window and stay when the user clicks elsewhere.
	Persistent bool
	// Attached popups, such as submenus, stay when the user clicks into what they belong to.
	Attached bool
	// Inside draws the popup in the window even if the backend can do otherwise. Use it
	// for what covers the window.
	Inside bool
	// OnDismiss is called when the user presses Escape or a mouse button outside
	// of the popup, or changes to another application. The popup disappears only
	// if the application stops rendering it.
	OnDismiss func()
}

// Popup shows its children above everything else, next to the box that contains
// it, without taking up room there. Its size follows from its content. Use it for
// menus, lists of choices and tooltips. Popups can contain further ones.
//
// While a popup is open, it receives all keyboard input of the window. With a
// backend that has the Popups capability, it can extend beyond the window.
func Popup(p PopupProps, children ...Node) Node {
	return runtime.Primitive(scene.PortalKind, &scene.PortalProps{
		Mode: scene.PopupPortal, ID: p.ID, Classes: p.CSSClasses, Placement: p.Placement, Gap: p.Gap,
		MatchWidth: p.MatchWidth, Passive: p.Passive, OnClose: p.OnDismiss,
		X: p.X, Y: p.Y, Inside: p.Inside, Persistent: p.Persistent, Attached: p.Attached,
	}, children)
}
