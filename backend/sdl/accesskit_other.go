//go:build !darwin && !windows

package sdl

func akSystem() map[string]any {
	return map[string]any{
		"unix_adapter_new": &ak.UnixNew, "unix_adapter_free": &ak.Free, "unix_adapter_update_window_focus_state": &ak.SetFocused,
		"unix_adapter_set_root_window_bounds": &ak.UnixSetBounds, "unix_adapter_update_if_active": &ak.Update,
	}
}

func newAdapter(_ *window, key uintptr) uintptr {
	c := readerCallbacks()
	return ak.UnixNew(c.activate, key, c.act, key, c.deactivate, key)
}
