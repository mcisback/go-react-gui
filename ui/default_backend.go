//go:build !nodefaultbackend && (linux || darwin || windows) && (amd64 || arm64)

package ui

import (
	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/backend/sdl"
)

func defaultBackend() backend.Backend { return sdl.New() }
