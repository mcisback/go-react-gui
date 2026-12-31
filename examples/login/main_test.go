package main

import (
	"strings"
	"testing"
	"time"

	"github.com/mcisback/go-react-gui/backend/headless"
	"github.com/mcisback/go-react-gui/ui"
)

// The whole application.
func TestApp(t *testing.T) {
	b := headless.New(func(w *headless.Window) {
		waits := func(s string) {
			t.Helper()
			for range 400 {
				if w.Frame(); strings.Contains(w.Text(), s) {
					return
				}
				time.Sleep(5 * time.Millisecond)
			}
			t.Fatalf("no %q in:\n%s", s, w.Outline())
		}
		w.Press(ui.KeyTab, 0)
		w.Type("ada@example.com")
		w.Press(ui.KeyTab, 0)
		w.Type("secret")
		w.Press(ui.KeyEnter, 0)
		waits("Hello ada")
		w.Click("Log out")
		waits("Email")
		if strings.Contains(w.Text(), "ada@") {
			t.Errorf("the new form has old values:\n%s", w.Outline())
		}
	})
	if err := ui.Run(ui.WindowOptions{
		Backend: b,
		OnError: func(err error) { t.Error(err) },
	},
		App,
	); err != nil {
		t.Fatal(err)
	}
}
