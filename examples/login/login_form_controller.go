package main

import (
	"context"
	"strings"

	"github.com/mcisback/go-react-gui/ui"
)

// LoggedIn is the event that the form sends when it is done.
type LoggedIn struct{ User string }

// LoginController is the logic of LoginForm: its state, and a method for each event.
type LoginController struct {
	ui.Controller
	Email, Password     ui.State[string]
	EmailError, Problem ui.State[string]
	Busy                ui.State[bool]

	login func(ctx context.Context, email, password string) (user string, err error)
}

// NewLoginController creates it.
func NewLoginController() *LoginController {
	return ui.NewController(&LoginController{login: login})
}

// CheckEmail runs when the user leaves the field.
func (c *LoginController) CheckEmail() {
	if strings.Contains(c.Email.Get(), "@") {
		c.EmailError.Set("")
	} else {
		c.EmailError.Set("This is not an email address")
	}
}

// Submit runs on a click on the button, and on Enter.
func (c *LoginController) Submit() {
	if c.CheckEmail(); c.EmailError.Get() != "" || c.Busy.Get() {
		return
	}
	c.Busy.Set(true)
	c.Problem.Set("")
	email, password := c.Email.Get(), c.Password.Get()
	ui.Async(
		c,
		func(ctx context.Context) (string, error) { return c.login(ctx, email, password) },
		c.finished,
	)
}

// finished runs when the server has answered.
func (c *LoginController) finished(user string, err error) {
	c.Busy.Set(false)
	if err != nil {
		c.Problem.Set(err.Error())
		return
	}
	c.Emit(LoggedIn{user})
}
