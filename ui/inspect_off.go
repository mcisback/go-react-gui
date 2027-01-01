//go:build !goreactgui_inspector

package ui

// remember notes for the inspector which function of the application is behind one of the framework. Without the
// inspector, it does nothing.
func remember(wrapped func(*PointerEvent), _ func()) func(*PointerEvent) { return wrapped }

// adjusted returns the properties of a component with the changes of the inspector. Without the inspector, there are none.
func adjusted[P any](_ Context, props P) P { return props }
