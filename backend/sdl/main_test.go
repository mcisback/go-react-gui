package sdl

import (
	"os"
	"testing"

	"github.com/mcisback/go-react-gui/backend/backendtest"
)

// The conformance suite needs a display and runs only if GOREACTGUI_GUI is set.
var conformance []backendtest.Result

// onMainThread are further checks that open a window, which has to happen there.
var onMainThread []func()

func TestMain(m *testing.M) {
	if os.Getenv("GOREACTGUI_GUI") == "conformance" {
		conformance = backendtest.Check(New())
		for _, check := range onMainThread {
			check()
		}
	}
	os.Exit(m.Run())
}

func TestConformance(t *testing.T) {
	if conformance == nil {
		t.Skip("needs GOREACTGUI_GUI=conformance and a display")
	}
	for _, r := range conformance {
		t.Run(r.Name, func(t *testing.T) {
			if r.Err != nil {
				t.Error(r.Err)
			}
		})
	}
}

// Every function must exist in the library, even without a display.
func TestLoad(t *testing.T) {
	if err := load(); err != nil {
		t.Fatal(err)
	}
}
