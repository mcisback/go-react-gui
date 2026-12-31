package ui_test

import (
	"testing"

	"github.com/mcisback/go-react-gui/backend/headless"
	"github.com/mcisback/go-react-gui/ui"
)

// The former name of ComponentWithProps still works, and places the same component: the state stays if only the
// name in the code changes.
func TestFormerComponentWith(t *testing.T) {
	type props struct{ Name string }
	part := func(ctx ui.Context, p props) ui.Node {
		n := ui.UseState(ctx, "n", 0)
		return ui.Button(p.Name+string(rune('0'+n.Get())), func() { n.Set(n.Get() + 1) })
	}
	b := headless.New(func(w *headless.Window) {
		w.Click("a0")
		w.Click("switch")
		if got := w.Text(); got != "a1|switch" {
			t.Errorf("%q", got)
		}
	})
	if err := ui.Run(ui.WindowOptions{Backend: b, OnError: func(err error) { t.Error(err) }}, func(ctx ui.Context) ui.Node {
		former := ui.UseState(ctx, "former", true)
		place := ui.ComponentWithProps[props]
		if former.Get() {
			place = ui.ComponentWith[props]
		}
		return ui.Column(ui.StackProps{}, place(part, props{"a"}), ui.Button("switch", func() { former.Set(false) }))
	}); err != nil {
		t.Fatal(err)
	}
}
