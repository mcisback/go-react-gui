// Package override lets tools for development replace parts of an application without changing it.
package override

import (
	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/internal/trace"
)

// Backend, if it is set, is used instead of that of the application.
var Backend backend.Backend

// Trace, if it is set, receives what happens, instead of what the application or the environment says.
var Trace func(trace.Record)
