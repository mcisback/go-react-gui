// Package contactsearch contains a list of contacts that can be searched.
package contactsearch

import (
	"github.com/mcisback/go-react-gui/icons"
	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

// ContactSearch is the view.
func ContactSearch(ctx ui.Context) ui.Node {
	c := ui.UseController(ctx, NewContactSearchController)
	c.Toasts = widgets.UseToasts(ctx)

	searchField := widgets.SearchInput(widgets.InputProps{
		Label:    "Search contacts",
		Value:    c.Query.Bind(),
		OnChange: c.OnSearch,
	})

	var rows []ui.Node
	for _, contact := range c.Visible() {
		rows = append(rows, ui.Keyed(contact.ID, contactRow(c, contact)))
	}

	var state ui.Node
	switch {
	case c.Problem.Get() != "":
		state = widgets.Alert(widgets.AlertProps{
			Tone:   widgets.Danger,
			Title:  "The search does not work",
			Text:   c.Problem.Get(),
			Action: ui.Button("Try again", c.OnRetry),
		})
	case c.Busy.Get():
		state = widgets.Caption("Searching…")
	case len(rows) == 0:
		state = widgets.Caption("Nobody found")
	}

	return ui.ColumnWithProps(ui.StackProps{Gap: 10},
		searchField,
		state,
		ui.Column(rows...),
	)
}

func contactRow(c *ContactSearchController, contact Contact) ui.Node {
	name := ui.ButtonWithProps(ui.ButtonProps{
		Text:    contact.Name,
		Variant: ui.Link,
		OnClick: ui.With(c.OnOpen, contact),
	})
	deleteButton := widgets.IconButton(widgets.IconButtonProps{
		Icon:    icons.Trash,
		Label:   "Delete " + contact.Name,
		Variant: ui.Ghost,
		OnClick: ui.With(c.OnDelete, contact),
	})

	return ui.RowWithProps(ui.StackProps{Gap: 8, Align: ui.AlignCenter},
		name,
		widgets.Caption(contact.City),
		ui.Spacer(),
		deleteButton,
	)
}
