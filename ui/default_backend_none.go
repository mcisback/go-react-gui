//go:build nodefaultbackend

package ui

import "github.com/mcisback/go-react-gui/backend"

// With the build tag nodefaultbackend, applications do not contain Ebitengine
// and have to set WindowOptions.Backend.
func defaultBackend() backend.Backend { return nil }
