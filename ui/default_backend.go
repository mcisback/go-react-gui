//go:build !nodefaultbackend

package ui

import (
	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/backend/ebitengine"
)

func defaultBackend() backend.Backend { return ebitengine.New() }
