package main

import (
	"github.com/mcisback/go-react-gui/examples/controllers/components/contactsearch"
	"github.com/mcisback/go-react-gui/examples/controllers/components/likebutton"
	"github.com/mcisback/go-react-gui/examples/controllers/components/loginform"
	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

// App shows the form, and the rest after somebody has logged in.
func App(ctx ui.Context) ui.Node {
	c := ui.UseController(ctx, NewAppController)

	content := ui.Component(loginform.LoginForm)
	if user := c.User.Get(); user != "" {
		content = ui.ColumnWithProps(ui.StackProps{Gap: 16},
			widgets.Heading(2, "Hello "+user),
			ui.Row(ui.Component(likebutton.LikeButton)),
			ui.Component(contactsearch.ContactSearch),
			opened(c.Open.Get()),
		)
	}
	return widgets.Toaster(
		ui.ScrollView(
			ui.ColumnWithProps(ui.StackProps{Padding: 24}, content),
		),
	)
}

func opened(contact contactsearch.Contact) ui.Node {
	if contact.ID == 0 {
		return nil
	}
	return widgets.CardWithProps(widgets.CardProps{Title: contact.Name}, ui.Text("lives in "+contact.City))
}
