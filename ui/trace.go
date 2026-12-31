package ui

import (
	"fmt"
	"io"
	"os"

	"github.com/mcisback/go-react-gui/internal/trace"
)

// TraceRecord is one thing that happened in an application: something that the user did, a function that was
// called because of it, a state that changed, an event of a controller, and so on. Its Cause is the number of the
// record that led to it, so the records form a tree. WindowOptions.Trace receives them.
type TraceRecord = trace.Record

// TraceText returns a function for WindowOptions.Trace that writes the records for people, each below what
// caused it.
//
//	err := ui.Run(ui.WindowOptions{Trace: ui.TraceText(os.Stderr)}, App)
func TraceText(w io.Writer) func(TraceRecord) { return trace.Text(w, false) }

// TraceJSON returns a function for WindowOptions.Trace that writes each record as a line of JSON, for programs.
func TraceJSON(w io.Writer) func(TraceRecord) { return trace.JSON(w) }

// TraceVariable is the environment variable that traces any application without changing it. It is set to "text"
// or "json", which go to the standard error output, or to the name of a file, which gets lines of JSON.
const TraceVariable = "GOREACTGUI_TRACE"

func traceFromEnvironment() (report func(TraceRecord), err error) {
	switch v := os.Getenv(TraceVariable); v {
	case "", "0", "off":
		return nil, nil
	case "1", "on", "text":
		return trace.Text(os.Stderr, false), nil
	case "color":
		return trace.Text(os.Stderr, true), nil
	case "json":
		return trace.JSON(os.Stderr), nil
	default:
		f, err := os.Create(v) // is closed when the application ends
		if err != nil {
			return nil, fmt.Errorf("%s: %w", TraceVariable, err)
		}
		return trace.JSON(f), nil
	}
}
