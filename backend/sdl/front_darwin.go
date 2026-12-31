package sdl

import "github.com/ebitengine/purego/objc"

// activate makes this the active application and puts its windows in front of all others. SDL
// only orders windows within the application, which does not become active by itself if it was
// started from a terminal. It must be called on the main thread.
func activate() {
	app := objc.ID(objc.GetClass("NSApplication")).Send(objc.RegisterName("sharedApplication"))
	if app == 0 {
		return
	}
	app.Send(objc.RegisterName("activateIgnoringOtherApps:"), true)
	windows := app.Send(objc.RegisterName("windows"))
	for i := range objc.Send[uint](windows, objc.RegisterName("count")) {
		w := windows.Send(objc.RegisterName("objectAtIndex:"), i)
		if objc.Send[bool](w, objc.RegisterName("isVisible")) {
			// In front even if the system lets another application keep the focus.
			w.Send(objc.RegisterName("orderFrontRegardless"))
		}
	}
}
