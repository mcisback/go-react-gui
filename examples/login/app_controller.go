package main

import "github.com/mcisback/go-react-gui/ui"

// AppController knows who has logged in.
type AppController struct {
	ui.Controller
	User ui.State[string]
}

// NewAppController creates it.
func NewAppController() *AppController { return ui.NewController(&AppController{}) }

// Events returns what it catches from the components inside.
func (c *AppController) Events() ui.Events { return ui.Events{ui.Catch(c.LoggedIn)} }

// LoggedIn is called when the form has sent this event.
func (c *AppController) LoggedIn(e LoggedIn) { c.User.Set(e.User) }

// LogOut runs on a click on the button.
func (c *AppController) LogOut() { c.User.Set("") }
