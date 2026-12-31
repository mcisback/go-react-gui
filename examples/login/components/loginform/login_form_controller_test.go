package loginform

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

// The logic, without a window and without a server.
func TestLoginFormController(t *testing.T) {
	c := NewLoginFormController()
	answer := errors.New("no connection")
	c.login = func(_ context.Context, email, password string) (string, error) { return email + " " + password, answer }

	c.OnSubmit()
	if c.EmailError.Get() == "" {
		t.Error("an empty address was accepted")
	}
	c.Email.Set("ada@example.com")
	c.Password.Set("x")
	c.OnSubmit()
	if c.Problem.Get() != "no connection" || c.Busy.Get() {
		t.Errorf("problem %q, busy %v", c.Problem.Get(), c.Busy.Get())
	}
	answer = nil
	c.OnSubmit()
	if want := []any{LoggedIn{"ada@example.com x"}}; !reflect.DeepEqual(c.Sent(), want) {
		t.Errorf("sent %v, want %v", c.Sent(), want)
	}
}
