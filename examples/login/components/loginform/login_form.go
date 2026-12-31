// Package loginform contains the form and its logic.
package loginform

import (
	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

// LoginForm is the view: what is on screen, and which method handles which event.
func LoginForm(ctx ui.Context) ui.Node {
	c := ui.UseController(ctx, NewLoginFormController)

	emailField := widgets.Input(widgets.InputProps{
		Label:  "Email",
		Value:  c.Email.Bind(),
		Error:  c.EmailError.Get(),
		OnBlur: c.OnEmailBlur,
	})
	passwordField := widgets.Input(widgets.InputProps{
		Label:    "Password",
		Help:     "It is \"secret\".",
		Password: true,
		Value:    c.Password.Bind(),
		OnSubmit: c.OnSubmit,
	})
	problem := widgets.ErrorText(c.Problem.Get())
	loginButton := widgets.ActionButton(widgets.ActionButtonProps{
		Text:    "Log in",
		Loading: c.Busy.Get(),
		OnClick: c.OnSubmit,
	})

	return ui.ColumnWithProps(ui.StackProps{Gap: 12},
		emailField,
		passwordField,
		problem,
		loginButton,
	)
}
