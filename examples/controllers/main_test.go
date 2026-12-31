package main

import (
	"strings"
	"testing"
	"time"

	"github.com/mcisback/go-react-gui/backend/headless"
	"github.com/mcisback/go-react-gui/ui"
)

// The whole application, used like a person would.
func TestApp(t *testing.T) {
	b := headless.New(func(w *headless.Window) {
		until := func(what string, ok func(text string) bool) {
			t.Helper()
			for range 600 {
				w.Advance(20 * time.Millisecond) // for the animations of messages
				if ok(w.Text()) {
					return
				}
				time.Sleep(5 * time.Millisecond) // for the server
			}
			t.Fatalf("%s:\n%s", what, w.Outline())
		}
		waits := func(s string) {
			t.Helper()
			until("no "+s, func(text string) bool { return strings.Contains(text, s) })
		}
		gone := func(s string) {
			t.Helper()
			until("still "+s, func(text string) bool { return !strings.Contains(text, s) })
		}

		w.Click("Log in")
		waits("Enter your password")
		w.Press(ui.KeyTab, 0)
		w.Type("ada")
		w.Press(ui.KeyTab, 0)
		w.Type("1234")
		w.Press(ui.KeyEnter, 0)
		waits("Login failed")
		waits("The user name or the password is wrong")
		for range "1234" {
			w.Press(ui.KeyBackspace, 0)
		}
		w.Type("secret")
		w.Press(ui.KeyEnter, 0)
		waits("Hello ada")
		waits("Login success")

		w.Click("Like (41)")
		waits("You like this (42)")

		waits("Grace Hopper")
		w.Click("Grace Hopper")
		waits("lives in New York")

		// The search field comes after the button that counts.
		w.Click("You like this (42)")
		w.Press(ui.KeyTab, 0)
		w.Type("lon") // three searches, and only the last one counts
		gone("Alan Turing")
		waits("Ada Lovelace")
		w.Type("?")
		waits("The server did not understand that")
		w.Press(ui.KeyBackspace, 0)
		gone("The server did not understand that")
	})
	if err := ui.Run(ui.WindowOptions{
		Backend: b,
		Height:  900,
		OnError: func(err error) { t.Error(err) },
		Trace:   ui.TraceText(t.Output()),
	},
		App,
	); err != nil {
		t.Fatal(err)
	}
}
