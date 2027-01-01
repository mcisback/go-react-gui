package sdl

import "sync"

func akSystem() map[string]any {
	return map[string]any{
		"macos_subclassing_adapter_for_window": &ak.New, "macos_subclassing_adapter_free": &ak.Free, "macos_subclassing_adapter_update_if_active": &ak.Update,
		"macos_queued_events_raise": &ak.RaiseEvents, "macos_subclassing_adapter_update_view_focus_state": &ak.SetFocused,
		"macos_add_focus_forwarder_to_window_class": &ak.ForwardFocusOfWindow,
	}
}

// SDL gives the keyboard to the window instead of its content.
var forwardFocus = sync.OnceFunc(func() { ak.ForwardFocusOfWindow("SDL3Window") })

func newAdapter(w *window, key uintptr) uintptr {
	h := api.GetPointerProperty(api.GetWindowProperties(w.ptr), "SDL.window.cocoa.window", 0)
	if h == 0 {
		return 0
	}
	forwardFocus()
	return ak.New(h, readerCallbacks().activate, key, readerCallbacks().act, key)
}
