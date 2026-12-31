package main

import (
	"github.com/mcisback/go-react-gui/examples/controllers/components/contactsearch"
	"github.com/mcisback/go-react-gui/examples/controllers/components/loginform"
	"github.com/mcisback/go-react-gui/ui"
)

// AppController knows who is there, and which contact is open.
type AppController struct {
	ui.Controller
	User ui.State[string]
	Open ui.State[contactsearch.Contact]
}

// NewAppController creates it.
func NewAppController() *AppController { return ui.NewController(&AppController{}) }

// Events lists what it catches from the components inside.
func (c *AppController) Events() ui.Events {
	return ui.Events{ui.Catch(c.OnLoggedIn), ui.Catch(c.OnContactOpened)}
}

// OnLoggedIn is called when the form has sent this event.
func (c *AppController) OnLoggedIn(e loginform.LoggedIn) { c.User.Set(e.User) }

// OnContactOpened is called when the search has sent this event.
func (c *AppController) OnContactOpened(e contactsearch.ContactOpened) { c.Open.Set(e.Contact) }
