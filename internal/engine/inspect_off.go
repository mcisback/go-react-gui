//go:build !goreactgui_inspector

package engine

import "github.com/mcisback/go-react-gui/backend"

// inspection is where the inspector connects to an application. It is only part of programs that "greg run" or
// "greg dev" start with -inspector. In all others, it consists of nothing.
type inspection struct{}

func (inspection) input(*View, *backend.Event) bool { return false }
func (inspection) paint(*View)                      {}
func (inspection) frame(*View, bool)                {}
func (inspection) stop()                            {}
