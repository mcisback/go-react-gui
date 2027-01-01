package widgets

import (
	"testing"

	"github.com/mcisback/go-react-gui/backend/headless"
	"github.com/mcisback/go-react-gui/ui"
)

func TestSystemMenuBar(t *testing.T) {
	done := ""
	app := func(ctx ui.Context) ui.Node {
		n, gone := ui.UseState(ctx, "n", 0), ui.UseState(ctx, "gone", false)
		var bar ui.Node
		if !gone.Get() {
			bar = SystemMenuBar([]MenuItem{{Command: Command{Label: "File"}, Items: []MenuItem{
				{Command: Command{Label: "Save", Shortcut: Shortcut{Key: ui.KeyS, Primary: true, Shift: true}, Checked: n.Get() > 1, Run: func() { done += string(rune('0' + n.Get())); n.Set(n.Get() + 1) }}},
				Separator,
				{Command: Command{Label: "Nothing", Disabled: true}},
			}}})
		}
		return ui.Column(bar, ui.Text("content"), ui.Button("Leave", func() { gone.Set(true) }))
	}
	for _, native := range []bool{false, true} {
		b := headless.New(func(w *headless.Window) {
			if !native {
				if w.Text() != "File|content|Leave" || w.Menu != nil {
					t.Errorf("without a place in the system: %q, %v", w.Text(), w.Menu)
				}
				return
			}
			if w.Text() != "content|Leave" || len(w.Menu) != 1 || len(w.Menu[0].Items) != 3 {
				t.Fatalf("%q, %+v", w.Text(), w.Menu)
			}
			save := w.Menu[0].Items[0]
			if save.Label != "Save" || save.Key != ui.KeyS || save.Mods != ui.ModMeta|ui.ModShift || save.Checked || !w.Menu[0].Items[1].Separator || !w.Menu[0].Items[2].Disabled {
				t.Errorf("%+v", w.Menu[0].Items)
			}
			// The same menu always does what the last evaluation says.
			for range 3 {
				save.Run()
				w.Frame()
			}
			if done != "012" {
				t.Errorf("it did %q", done)
			}
			if !w.Menu[0].Items[0].Checked {
				t.Error("the tick is missing")
			}
			w.Menu[0].Items[2].Run() // without a function
			w.Frame()
			if w.Click("Leave"); len(w.Menu) != 0 {
				t.Error("the menu stays")
			}
		})
		c := b.Capabilities()
		c.SystemMenu = native
		b.Limit = &c
		if err := ui.Run(ui.WindowOptions{Backend: b, OnError: func(err error) { t.Error(err) }}, app); err != nil {
			t.Fatal(err)
		}
	}
}
