package main

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/mcisback/go-react-gui/backend/headless"
	"github.com/mcisback/go-react-gui/ui"
)

// The logic, without a window and without a server.
func TestLoginController(t *testing.T) {
	c := NewLoginController()
	answer := errors.New("no connection")
	c.login = func(_ context.Context, email, password string) (string, error) { return email + " " + password, answer }

	c.Submit()
	if c.EmailError.Get() == "" {
		t.Error("an empty address was accepted")
	}
	c.Email.Set("ada@example.com")
	c.Password.Set("x")
	c.Submit()
	if c.Problem.Get() != "no connection" || c.Busy.Get() {
		t.Errorf("problem %q, busy %v", c.Problem.Get(), c.Busy.Get())
	}
	answer = nil
	c.Submit()
	if want := []any{LoggedIn{"ada@example.com x"}}; !reflect.DeepEqual(c.Sent(), want) {
		t.Errorf("sent %v, want %v", c.Sent(), want)
	}
}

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
