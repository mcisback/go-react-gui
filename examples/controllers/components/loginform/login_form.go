// Package loginform contains a form that asks who is there.
package loginform

import (
	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

// LoginForm is the view.
func LoginForm(ctx ui.Context) ui.Node {
	c := ui.UseController(ctx, NewLoginFormController)
	c.Toasts = widgets.UseToasts(ctx)

	form := widgets.UseForm(ctx, "form", widgets.FormOptions[Login]{
		Validate:  c.Validate,
		Submit:    c.OnSubmit,
		OnSuccess: c.OnSuccess,
		OnFailure: c.OnFailure,
	})
	username := widgets.FormField(form, "username", func(v *Login) *string { return &v.Username })
	password := widgets.FormField(form, "password", func(v *Login) *string { return &v.Password })

	usernameField := widgets.Input(widgets.InputProps{
		Label:  "Username",
		Value:  username.Value,
		Error:  username.Error,
		OnBlur: username.Touch,
	})
	passwordField := widgets.Input(widgets.InputProps{
		Label:    "Password",
		Password: true,
		Value:    password.Value,
		Error:    password.Error,
		OnBlur:   password.Touch,
		OnSubmit: form.Submit,
	})
	loginButton := widgets.ActionButton(widgets.ActionButtonProps{
		Text:    "Log in",
		Loading: form.Sending(),
		OnClick: form.Submit,
	})

	return ui.ColumnWithProps(ui.StackProps{Gap: 14},
		usernameField,
		passwordField,
		widgets.ErrorText(form.Problem()), // the error of OnSubmit
		loginButton,
	)
}
