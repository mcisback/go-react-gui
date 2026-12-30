package ebitengine

import (
	"fmt"
	"os"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/mcisback/go-react-gui/backend/backendtest"
)

// Tests that need a display run only if this variable is set. Ebitengine can open
// only one window per process, so there are two separate modes:
//
//	conformance  checks the real backend against the contract
//	loop         runs tests and benchmarks inside a window
var mode = os.Getenv("GOREACTGUI_GUI")

var conformance []backendtest.Result

func TestMain(m *testing.M) {
	switch mode {
	case "":
		os.Exit(m.Run())
	case "conformance":
		conformance = backendtest.Check(New())
		os.Exit(m.Run())
	case "loop":
		l := &loop{m: m}
		if err := ebiten.RunGame(l); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(l.code)
	default:
		fmt.Fprintf(os.Stderr, "unknown mode GOREACTGUI_GUI=%s\n", mode)
		os.Exit(2)
	}
}

type loop struct {
	m    *testing.M
	code int
}

func (l *loop) Update() error {
	l.code = l.m.Run()
	return ebiten.Termination
}
func (l *loop) Draw(*ebiten.Image)         {}
func (l *loop) Layout(w, h int) (int, int) { return w, h }

func TestConformance(t *testing.T) {
	if mode != "conformance" {
		t.Skip("needs GOREACTGUI_GUI=conformance and a display")
	}
	var info ebiten.DebugInfo
	ebiten.ReadDebugInfo(&info)
	t.Logf("graphics library: %v", info.GraphicsLibrary)
	for _, r := range conformance {
		t.Run(r.Name, func(t *testing.T) {
			if r.Err != nil {
				t.Error(r.Err)
			}
		})
	}
}
