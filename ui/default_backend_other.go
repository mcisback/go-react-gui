//go:build !nodefaultbackend && !((linux || darwin || windows) && (amd64 || arm64))

package ui

import (
	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/backend/ebitengine"
)

// The SDL library is not included for these systems.
func defaultBackend() backend.Backend { return ebitengine.New() }
