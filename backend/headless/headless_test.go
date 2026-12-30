package headless_test

import (
	"testing"
	"time"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/backend/backendtest"
	"github.com/mcisback/go-react-gui/backend/headless"
	"github.com/mcisback/go-react-gui/ui"
)

func TestConformance(t *testing.T) {
	b := headless.New(func(w *headless.Window) {
		for !w.Closing() {
			time.Sleep(time.Millisecond)
			w.Frame()
		}
	})
	for _, r := range backendtest.Check(b) {
		if r.Err != nil {
			t.Errorf("%s: %v", r.Name, r.Err)
		}
	}
}

// A complete application, using nothing but public packages.
func TestApplication(t *testing.T) {
	stopped := false
	app := func(ctx ui.Context) ui.Node {
		window := ui.UseWindow(ctx)
		name := ui.UseState(ctx, "name", "nobody")
		ui.UseEffect(ctx, "title", func() func() {
			window.SetTitle("Hello, " + name.Get())
			return func() { stopped = true }
		}, ui.On(name.Get()))
		return ui.Row(ui.StackProps{},
			ui.Text(name.Get()),
			ui.Button("Paste", func() {
				if s, err := window.ReadClipboard(); err == nil {
					name.Set(s)
				}
			}),
			ui.Button("Quit", window.Close))
	}
	ran := false
	b := headless.New(func(w *headless.Window) {
		ran = true
		if err := w.WriteClipboard("Ada"); err != nil {
			t.Fatal(err)
		}
		w.Click("Paste")
		if w.Text() != "Ada|Paste|Quit" || w.Title != "Hello, Ada" {
			t.Errorf("text %q, title %q", w.Text(), w.Title)
		}
		if w.Output.Cursor != backend.CursorPointer {
			t.Errorf("cursor %v", w.Output.Cursor)
		}
		stopped = false
		w.Click("Quit")
		if !w.Closing() {
			t.Error("the window was not closed")
		}
	})
	if err := ui.Run(ui.WindowOptions{Title: "Test", Backend: b}, app); err != nil {
		t.Fatal(err)
	}
	if !ran || !stopped {
		t.Errorf("script ran: %v, effects cleaned up: %v", ran, stopped)
	}
}
