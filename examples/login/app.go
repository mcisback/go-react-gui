package main

import (
	"github.com/mcisback/go-react-gui/examples/login/components/loginform"
	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

// App shows the form, or who has logged in.
func App(ctx ui.Context) ui.Node {
	c := ui.UseController(ctx, NewAppController)

	content := ui.Component(loginform.LoginForm)
	if user := c.User.Get(); user != "" {
		content = ui.Fragment(
			widgets.Heading(2, "Hello "+user),
			ui.Button("Log out", c.OnLogOut),
		)
	}
	return ui.ColumnWithProps(ui.StackProps{Padding: 24, Gap: 16, Grow: 1}, content)
}
