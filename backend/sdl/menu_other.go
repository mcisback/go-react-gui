//go:build !darwin

package sdl

import "github.com/mcisback/go-react-gui/backend"

const systemMenu = false

func (l *loop) menuKeys() {}

// SetSystemMenu is only possible on macOS.
func (w *window) SetSystemMenu([]backend.MenuItem) {}
