package contactsearch

import (
	"context"
	"slices"

	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

// Contact is somebody who can be found.
type Contact struct {
	ID         int
	Name, City string
}

// ContactOpened is the event for a click on a contact.
type ContactOpened struct{ Contact Contact }

// ContactSearchController is the logic of ContactSearch.
type ContactSearchController struct {
	ui.Controller
	Query   ui.State[string]
	Found   ui.State[[]Contact]
	Deleted ui.State[[]int] // by their ID
	Busy    ui.State[bool]
	Problem ui.State[string]

	Toasts widgets.Toasts
	search func(ctx context.Context, query string) ([]Contact, error) // a test replaces it
	cancel func()                                                     // ends the search that is running
}

// NewContactSearchController creates it.
func NewContactSearchController() *ContactSearchController {
	return ui.NewController(&ContactSearchController{search: searchServer})
}

// Mounted runs when the component appears.
func (c *ContactSearchController) Mounted() { c.OnSearch("") }

// OnSearch runs after every letter. It ends the search before, so that an old answer never replaces a newer one.
func (c *ContactSearchController) OnSearch(query string) {
	if c.cancel != nil {
		c.cancel()
	}
	c.Busy.Set(true)
	c.cancel = ui.Async(c, func(ctx context.Context) ([]Contact, error) {
		return c.search(ctx, query)
	}, c.answered)
}

// answered runs when the server has answered.
func (c *ContactSearchController) answered(found []Contact, err error) {
	c.Busy.Set(false)
	if err != nil {
		c.Problem.Set(err.Error())
		return
	}
	c.Problem.Set("")
	c.Found.Set(found)
}

// OnRetry runs on a click on "Try again".
func (c *ContactSearchController) OnRetry() { c.OnSearch(c.Query.Get()) }

// OnOpen runs on a click on a name. What happens then is up to the application.
func (c *ContactSearchController) OnOpen(contact Contact) { c.Emit(ContactOpened{contact}) }

// OnDelete hides the contact, and offers to bring it back.
func (c *ContactSearchController) OnDelete(contact Contact) {
	c.Deleted.Set(append(slices.Clone(c.Deleted.Get()), contact.ID))
	c.Toasts.Show(widgets.Toast{
		Text:     contact.Name + " was deleted",
		Action:   "Undo",
		OnAction: ui.With(c.OnUndo, contact.ID),
	})
}

// OnUndo brings a contact back.
func (c *ContactSearchController) OnUndo(id int) {
	c.Deleted.Set(slices.DeleteFunc(slices.Clone(c.Deleted.Get()), func(d int) bool { return d == id }))
}

// Visible returns what was found and is not deleted. It is calculated, so it is never out of date.
func (c *ContactSearchController) Visible() []Contact {
	return slices.DeleteFunc(slices.Clone(c.Found.Get()), func(x Contact) bool {
		return slices.Contains(c.Deleted.Get(), x.ID)
	})
}
