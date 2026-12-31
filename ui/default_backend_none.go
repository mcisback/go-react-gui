//go:build nodefaultbackend

package ui

import "github.com/mcisback/go-react-gui/backend"

// With the build tag nodefaultbackend, applications contain only the
// backends that they import, and have to set WindowOptions.Backend.
func defaultBackend() backend.Backend { return nil }
