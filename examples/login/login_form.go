package main

import (
	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

// LoginForm is the view: what is on screen, and which method handles which event.
func LoginForm(ctx ui.Context) ui.Node {
	c := ui.UseController(ctx, NewLoginController)

	return ui.Column(ui.StackProps{Gap: 12},
		widgets.Input(widgets.InputProps{
			Label:  "Email",
			Value:  c.Email.Bind(),
			Error:  c.EmailError.Get(),
			OnBlur: c.CheckEmail,
		}),
		widgets.Input(widgets.InputProps{
			Label:    "Password",
			Help:     "It is \"secret\".",
			Password: true,
			Value:    c.Password.Bind(),
			OnSubmit: c.Submit,
		}),
		widgets.ErrorText(c.Problem.Get()),
		widgets.ActionButton(widgets.ActionButtonProps{
			Text:    "Log in",
			Loading: c.Busy.Get(),
			OnClick: c.Submit,
		}),
	)
}
