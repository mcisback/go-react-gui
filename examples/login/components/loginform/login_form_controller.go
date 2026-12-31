package loginform

import (
	"context"
	"strings"

	"github.com/mcisback/go-react-gui/ui"
)

// LoggedIn is the event that the form sends when it is done.
type LoggedIn struct{ User string }

// LoginFormController is the logic of LoginForm: its state, and a method for each event.
type LoginFormController struct {
	ui.Controller
	Email, Password     ui.State[string]
	EmailError, Problem ui.State[string]
	Busy                ui.State[bool]

	login func(ctx context.Context, email, password string) (user string, err error)
}

// NewLoginFormController creates it.
func NewLoginFormController() *LoginFormController {
	return ui.NewController(&LoginFormController{login: login})
}

// OnEmailBlur runs when the user leaves the field.
func (c *LoginFormController) OnEmailBlur() {
	if strings.Contains(c.Email.Get(), "@") {
		c.EmailError.Set("")
	} else {
		c.EmailError.Set("This is not an email address")
	}
}

// OnSubmit runs on a click on the button, and on Enter.
func (c *LoginFormController) OnSubmit() {
	if c.OnEmailBlur(); c.EmailError.Get() != "" || c.Busy.Get() {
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
func (c *LoginFormController) finished(user string, err error) {
	c.Busy.Set(false)
	if err != nil {
		c.Problem.Set(err.Error())
		return
	}
	c.Emit(LoggedIn{user})
}
