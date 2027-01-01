//go:build goreactgui_inspector

package ui

import (
	"runtime"
	"testing"
	"time"

	"github.com/mcisback/go-react-gui/backend/headless"
	"github.com/mcisback/go-react-gui/internal/scene"
)

// What the inspector knows about a window must not keep it in memory after it is closed.
func TestInspectorForgetsClosedWindows(t *testing.T) {
	gone := make(chan bool, 1)
	func() {
		data := new([1 << 20]byte) // of the application
		runtime.AddCleanup(data, func(int) { gone <- true }, 0)
		app := func(ctx Context) Node { return Button("Use", func() { data[0]++ }) }
		if err := Run(WindowOptions{Backend: headless.New(func(w *headless.Window) { w.Click("Use") })}, app); err != nil {
			t.Fatal(err)
		}
		if data[0] != 1 {
			t.Error("the click did not arrive")
		}
	}()
	for range 100 {
		runtime.GC()
		select {
		case <-gone:
			return
		case <-time.After(10 * time.Millisecond):
		}
	}
	t.Error("the data of the window is still in memory")
}

func TestOriginalFunctionOfAClick(t *testing.T) {
	called := 0
	fn := clicked(func() { called++ })
	original, ok := scene.Original(fn).(func())
	if !ok {
		t.Fatalf("it is %T", scene.Original(fn))
	}
	if called != 0 {
		t.Error("asking for the function calls it")
	}
	if original(); called != 1 {
		t.Error("it is another function")
	}
}
