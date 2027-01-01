package sdl

func akSystem() map[string]any {
	return map[string]any{
		"windows_subclassing_adapter_new": &ak.New, "windows_subclassing_adapter_free": &ak.Free, "windows_subclassing_adapter_update_if_active": &ak.Update,
		"windows_queued_events_raise": &ak.RaiseEvents,
	}
}

func newAdapter(w *window, key uintptr) uintptr {
	h := api.GetPointerProperty(api.GetWindowProperties(w.ptr), windowHandle, 0)
	if h == 0 {
		return 0
	}
	return ak.New(h, readerCallbacks().activate, key, readerCallbacks().act, key)
}
