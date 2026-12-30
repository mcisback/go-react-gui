package main

import (
	"testing"

	"github.com/mcisback/go-react-gui/backend/headless"
	"github.com/mcisback/go-react-gui/ui"
)

func TestShopping(t *testing.T) {
	b := headless.New(func(w *headless.Window) {
		w.Type("Milk")
		w.Press(ui.KeyEnter, 0)
		if got := w.Text(); got != "Shopping|What do you need?|Add|Coffee|Remove|Bread|Remove|Milk|Remove" {
			t.Errorf("after adding: %q", got)
		}
		w.Click("Coffee")
		w.Frame()
		if w.Title != "Shopping (2)" {
			t.Errorf("title %q", w.Title)
		}
		for range 3 {
			w.Click("Remove")
		}
		if got := w.Text(); got != "Shopping|What do you need?|Add|Nothing to buy." {
			t.Errorf("after removing all: %q", got)
		}
	})
	if err := ui.Run(ui.WindowOptions{Backend: b, Theme: theme}, App); err != nil {
		t.Fatal(err)
	}
}
