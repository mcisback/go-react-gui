# 4. Contacts

A table of contacts that can be searched and sorted, with a form in a dialog to add and change them. Applications for work consist mostly of exactly that: a **table**, a **form**, and
a few questions.

<img src="../images/tutorials/contacts-table.png" width="720" alt="A table with names, email addresses and birthdays">

- [Step 1: the project and the data](#step-1-the-project-and-the-data)
- [Step 2: a table](#step-2-a-table)
- [Step 3: search](#step-3-search)
- [Step 4: a form in a dialog](#step-4-a-form-in-a-dialog)
- [Step 5: add, change, delete](#step-5-add-change-delete)
- [Step 6: export](#step-6-export)
- [Step 7: a test](#step-7-a-test)

You should have done [the to-do list](03-todo-list.md) before. Lists, keys and saving to a file are not explained again here.

## Step 1: the project and the data

<!-- run -->
```sh
greg new Contacts -template blank
cd Contacts
```

```sh
greg dev
```

Create `contacts.go`. It has nothing to do with windows, so you could test it alone, or use it in another program:

<!-- file: contacts.go -->
```go
package main

import (
	"slices"
	"time"
)

// Contact is a person.
type Contact struct {
	ID       int // 0 means that it is new
	Name     string
	Email    string
	City     string
	Birthday time.Time
}

func date(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 0, 0, 0, 0, time.Local)
}

var examples = []Contact{
	{1, "Ada Lovelace", "ada@example.com", "London", date(1815, 12, 10)},
	{2, "Alan Turing", "alan@example.com", "London", date(1912, 6, 23)},
	{3, "Grace Hopper", "grace@example.com", "New York", date(1906, 12, 9)},
	{4, "Barbara Liskov", "barbara@example.com", "Los Angeles", date(1939, 11, 7)},
	{5, "Margaret Hamilton", "margaret@example.com", "Paoli", date(1936, 8, 17)},
}

// put returns the contacts with a new or changed one.
func put(all []Contact, c Contact) []Contact {
	all = slices.Clone(all)
	if c.ID == 0 {
		for _, o := range all {
			c.ID = max(c.ID, o.ID)
		}
		c.ID++
		return append(all, c)
	}
	for i := range all {
		if all[i].ID == c.ID {
			all[i] = c
		}
	}
	return all
}

// without returns the contacts except one.
func without(all []Contact, id int) []Contact {
	return slices.DeleteFunc(slices.Clone(all), func(c Contact) bool { return c.ID == id })
}
```

## Step 2: a table

A table is a `widgets.DataGrid`. It needs three things: the rows, what identifies a row, and the columns.

<!-- file: app.go -->
```go
package main

import (
	"time"

	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

// App is the whole content of the window.
func App(ctx ui.Context) ui.Node {
	contacts := ui.UseState(ctx, "contacts", examples)

	title := widgets.Heading(1, "Contacts")
	table := widgets.DataGrid(widgets.DataGridProps[Contact, int]{
		Rows:    contacts.Get(),
		Key:     func(c Contact) int { return c.ID },
		Columns: columns,
		Mode:    widgets.SelectOne,
	})

	return ui.ColumnWithProps(ui.StackProps{CSSClasses: []string{"app"}, Grow: 1},
		title,
		table,
	)
}

var columns = []widgets.Column[Contact]{
	{Title: "Name", Width: 190, Value: func(c Contact) string { return c.Name }},
	{Title: "Email", Width: 210, Value: func(c Contact) string { return c.Email }},
	{Title: "City", Width: 120, Value: func(c Contact) string { return c.City }},
	{
		Title:   "Birthday",
		Width:   120,
		Value:   func(c Contact) string { return c.Birthday.Format(time.DateOnly) },
		Compare: func(a, b Contact) int { return a.Birthday.Compare(b.Birthday) },
	},
}
```

<!-- check: code -->

Try it out: click on a title to sort, drag the line between two titles, use the arrow keys, and copy a row with Ctrl+C into a spreadsheet. You get all of that for free.

- `[Contact, int]` tells the grid the type of the rows, and that of the key.
- `Value` returns the **text** of a cell. It is shown, and used for sorting. For dates and numbers, the order of the texts is often wrong (*10* comes before *9*). `Compare` sorts them properly.

Some space around everything, in `styles/app.scss`:

<!-- file: styles/app.scss -->
```scss
.app { padding: 24px; gap: 14px; }

.toolbar-row { gap: 8px; align-items: center; }
```

## Step 3: search

A field above the table, and only the rows that match. As in the to-do list, only the text of the search is a state. The matching rows are calculated.

<!-- file: app.go -->
```go
package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

// App is the whole content of the window.
func App(ctx ui.Context) ui.Node {
	contacts := ui.UseState(ctx, "contacts", examples)
	query := ui.UseState(ctx, "query", "")

	found := matching(contacts.Get(), query.Get())

	title := widgets.Heading(1, "Contacts")
	search := widgets.SearchInput(widgets.InputProps{
		Value: query.Bind(),
		Style: ui.Style{Width: ui.Px(260)},
	})
	count := widgets.Caption(fmt.Sprintf("%d of %d", len(found), len(contacts.Get())))
	table := widgets.DataGrid(widgets.DataGridProps[Contact, int]{
		Rows:    found,
		Key:     func(c Contact) int { return c.ID },
		Columns: columns,
		Mode:    widgets.SelectOne,
		Empty: widgets.EmptyState(widgets.EmptyStateProps{
			Title: "Nobody found",
			Text:  "Try a shorter word.",
		}),
	})

	return ui.ColumnWithProps(ui.StackProps{CSSClasses: []string{"app"}, Grow: 1},
		title,
		ui.RowWithProps(ui.StackProps{CSSClasses: []string{"toolbar-row"}},
			search,
			count,
		),
		table,
	)
}

// matching returns the contacts that contain a text, whether in capital letters or not.
func matching(all []Contact, query string) []Contact {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return all
	}
	var found []Contact
	for _, c := range all {
		if strings.Contains(strings.ToLower(c.Name+" "+c.Email+" "+c.City), query) {
			found = append(found, c)
		}
	}
	return found
}

var columns = []widgets.Column[Contact]{
	{Title: "Name", Width: 190, Value: func(c Contact) string { return c.Name }},
	{Title: "Email", Width: 210, Value: func(c Contact) string { return c.Email }},
	{Title: "City", Width: 120, Value: func(c Contact) string { return c.City }},
	{
		Title:   "Birthday",
		Width:   120,
		Value:   func(c Contact) string { return c.Birthday.Format(time.DateOnly) },
		Compare: func(a, b Contact) int { return a.Birthday.Compare(b.Birthday) },
	},
}
```

<!-- check: code -->

## Step 4: a form in a dialog

The form gets its own file, `form.go`. It is the longest piece of this tutorial, but it always has the same three parts: **what to check**, **which fields there are**, and **how they are arranged**.

<!-- file: form.go -->
```go
package main

import (
	"strings"
	"time"

	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

// ContactDialogProps configures a ContactDialog.
type ContactDialogProps struct {
	Contact Contact // the zero Contact for a new one
	OnSave  func(Contact)
	OnClose func()
}

// ContactDialog lets the user enter or change a contact.
func ContactDialog(ctx ui.Context, p ContactDialogProps) ui.Node {
	form := widgets.UseForm(ctx, "contact", widgets.FormOptions[Contact]{
		Initial:   p.Contact,
		Validate:  checkContact,
		OnSuccess: p.OnSave,
	})
	name := widgets.FormField(form, "name", func(c *Contact) *string { return &c.Name })
	email := widgets.FormField(form, "email", func(c *Contact) *string { return &c.Email })
	city := widgets.FormField(form, "city", func(c *Contact) *string { return &c.City })
	birthday := widgets.FormField(form, "birthday", func(c *Contact) *time.Time { return &c.Birthday })

	title := "New contact"
	if p.Contact.ID != 0 {
		title = "Change " + p.Contact.Name
	}

	cancelButton := ui.ButtonWithProps(ui.ButtonProps{
		Text:    "Cancel",
		Variant: ui.Ghost,
		OnClick: p.OnClose,
	})
	saveButton := ui.ButtonWithProps(ui.ButtonProps{
		Text:     "Save",
		Disabled: !form.Dirty(),
		OnClick:  form.Submit,
	})
	nameField := widgets.Input(widgets.InputProps{
		Label:     "Name",
		Required:  true,
		AutoFocus: true,
		Value:     name.Value,
		Error:     name.Error,
		OnBlur:    name.Touch,
		OnSubmit:  form.Submit,
	})
	emailField := widgets.Input(widgets.InputProps{
		Label:    "Email",
		Value:    email.Value,
		Error:    email.Error,
		OnBlur:   email.Touch,
		OnSubmit: form.Submit,
	})
	cityField := widgets.Input(widgets.InputProps{
		Label:    "City",
		Value:    city.Value,
		Error:    city.Error,
		OnBlur:   city.Touch,
		OnSubmit: form.Submit,
	})
	birthdayField := widgets.Field(widgets.FieldProps{
		Label: "Birthday",
		Error: birthday.Error,
	},
		widgets.DatePicker(widgets.DatePickerProps{
			Value: birthday.Value,
			Max:   time.Now(),
		}),
	)

	return widgets.Dialog(widgets.DialogProps{
		Title:   title,
		OnClose: p.OnClose,
		Footer:  []ui.Node{cancelButton, saveButton},
	},
		nameField,
		emailField,
		cityField,
		birthdayField,
	)
}

// checkContact says what is wrong with a contact.
func checkContact(c Contact) widgets.Problems {
	p := widgets.Problems{}
	if strings.TrimSpace(c.Name) == "" {
		p["name"] = "Everybody has a name"
	}
	if c.Email != "" && !strings.Contains(c.Email, "@") {
		p["email"] = "An email address contains an @"
	}
	return p
}
```

- **`UseForm`** keeps a copy of the contact. The real one only changes when everything is right and the user saves.
- **`FormField`** connects one input with one field of the type. The function returns *where* the value is: `&c.Name`.
- **`Validate`** returns messages by name. They appear only after the user has left the field, or has tried to save.

This form saves at once. If saving takes time, or can fail, add `Submit`, and `OnFailure` for what should happen then; see [Forms](../widgets/forms.md#saving), and [the tutorial about a login](15-login-form.md).

greg can write such a file for you: `greg make:form Contact name:text email:email birthday:date`.

## Step 5: add, change, delete

Now everything comes together in `app.go`. New are:

- a state `editing`: the contact in the dialog, or `nil` if there is no dialog
- a state `deleting`: the contact about which a question is open
- a **context menu** for rows, and `OnOpen` for a double click or Enter
- a `Toaster` around everything, for messages

<!-- file: app.go -->
```go
package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/mcisback/go-react-gui/icons"
	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

// App is the frame of the application.
func App(ctx ui.Context) ui.Node {
	return widgets.Toaster(ui.Component(Contacts))
}

// Contacts shows the table and its dialogs.
func Contacts(ctx ui.Context) ui.Node {
	contacts := ui.UseState(ctx, "contacts", examples)
	query := ui.UseState(ctx, "query", "")
	editing := ui.UseState(ctx, "editing", (*Contact)(nil))
	deleting := ui.UseState(ctx, "deleting", (*Contact)(nil))
	toasts := widgets.UseToasts(ctx)

	found := matching(contacts.Get(), query.Get())

	var dialog ui.Node
	if c := editing.Get(); c != nil {
		dialog = ui.ComponentWithProps(ContactDialog, ContactDialogProps{
			Contact: *c,
			OnClose: func() { editing.Set(nil) },
			OnSave: func(c Contact) {
				contacts.Set(put(contacts.Get(), c))
				editing.Set(nil)
				toasts.Show(widgets.Toast{
					Tone: widgets.Success,
					Text: c.Name + " was saved",
				})
			},
		})
	}
	if c := deleting.Get(); c != nil {
		dialog = widgets.ConfirmDialog(widgets.ConfirmDialogProps{
			Title:       "Delete " + c.Name + "?",
			Confirm:     "Delete",
			Destructive: true,
			OnCancel:    func() { deleting.Set(nil) },
			OnConfirm: func() {
				contacts.Set(without(contacts.Get(), c.ID))
				deleting.Set(nil)
			},
		})
	}

	title := widgets.Heading(1, "Contacts")
	search := widgets.SearchInput(widgets.InputProps{
		Value: query.Bind(),
		Style: ui.Style{Width: ui.Px(260)},
	})
	count := widgets.Caption(fmt.Sprintf("%d of %d", len(found), len(contacts.Get())))
	newButton := widgets.ActionButton(widgets.ActionButtonProps{
		Text:    "New contact",
		Icon:    icons.Plus,
		OnClick: func() { editing.Set(&Contact{}) },
	})
	table := widgets.DataGrid(widgets.DataGridProps[Contact, int]{
		Rows:    found,
		Key:     func(c Contact) int { return c.ID },
		Columns: columns,
		Mode:    widgets.SelectOne,
		Empty: widgets.EmptyState(widgets.EmptyStateProps{
			Title: "Nobody found",
			Text:  "Try a shorter word.",
		}),
		OnOpen: func(c Contact) { editing.Set(&c) },
		Menu: func(c Contact) []widgets.MenuItem {
			return widgets.Items(
				widgets.Command{
					Label: "Change",
					Icon:  icons.Edit,
					Run:   func() { editing.Set(&c) },
				},
				widgets.Command{
					Label: "Delete",
					Icon:  icons.Trash,
					Run:   func() { deleting.Set(&c) },
				},
			)
		},
	})

	return ui.ColumnWithProps(ui.StackProps{CSSClasses: []string{"app"}, Grow: 1},
		title,
		ui.RowWithProps(ui.StackProps{CSSClasses: []string{"toolbar-row"}},
			search,
			count,
			ui.Spacer(),
			newButton,
		),
		table,
		dialog,
	)
}

// matching returns the contacts that contain a text, whether in capital letters or not.
func matching(all []Contact, query string) []Contact {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return all
	}
	var found []Contact
	for _, c := range all {
		if strings.Contains(strings.ToLower(c.Name+" "+c.Email+" "+c.City), query) {
			found = append(found, c)
		}
	}
	return found
}

var columns = []widgets.Column[Contact]{
	{Title: "Name", Width: 190, Value: func(c Contact) string { return c.Name }},
	{Title: "Email", Width: 210, Value: func(c Contact) string { return c.Email }},
	{Title: "City", Width: 120, Value: func(c Contact) string { return c.City }},
	{
		Title:   "Birthday",
		Width:   120,
		Value:   func(c Contact) string { return c.Birthday.Format(time.DateOnly) },
		Compare: func(a, b Contact) int { return a.Birthday.Compare(b.Birthday) },
	},
}
```

<!-- check: code -->
<!-- shot: contacts-table 720x400 click=80,166 -->
<!-- shot: contacts-form 720x480 click=630,90 type=Ada key=Tab type=ada key=Tab -->

Click on *New contact*, enter a wrong email address, and go to the next field:

<img src="../images/tutorials/contacts-form.png" width="720" alt="A dialog with a message below the email address">

**There is no "open the dialog".** A dialog is visible as long as it is rendered. So opening it means to set `editing`, and closing it means to set `nil`. All dialogs, drawers, menus and windows work like that.

## Step 6: export

A button that writes the visible contacts into a file for a spreadsheet. The file dialog is that of the system. Add this as `export.go`:

<!-- file: export.go -->
```go
package main

import (
	"os"

	"github.com/mcisback/go-react-gui/icons"
	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

// ExportButtonProps configures an ExportButton.
type ExportButtonProps struct{ Contacts []Contact }

// ExportButton writes contacts into a file that the user chooses.
func ExportButton(ctx ui.Context, p ExportButtonProps) ui.Node {
	window := ui.UseWindow(ctx)
	toasts := widgets.UseToasts(ctx)

	export := func() {
		window.ShowFileDialog(ui.FileDialog{
			Mode:    ui.FileSave,
			Path:    "contacts.csv",
			Filters: []ui.FileFilter{{Name: "Table", Extensions: []string{"csv"}}},
		}, func(paths []string, err error) {
			if err == nil && len(paths) == 0 {
				return // canceled
			}
			if err == nil {
				err = write(paths[0], p.Contacts)
			}
			if err != nil {
				toasts.Show(widgets.Toast{
					Tone:  widgets.Danger,
					Title: "The export has failed",
					Text:  err.Error(),
				})
				return
			}
			toasts.Show(widgets.Toast{
				Tone: widgets.Success,
				Text: "Exported to " + paths[0],
			})
		})
	}
	return widgets.ActionButton(widgets.ActionButtonProps{
		Text:    "Export",
		Icon:    icons.Download,
		Variant: ui.Outlined,
		OnClick: export,
	})
}

func write(path string, contacts []Contact) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := widgets.WriteCSV(f, columns, contacts); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
```

`ShowFileDialog` returns at once. The answer comes later, when the user has decided, through the function at the end.

<!-- given: type Contact struct{} -->
<!-- given: type ExportButtonProps struct{ Contacts []Contact } -->
<!-- given: func ExportButton(ctx ui.Context, p ExportButtonProps) ui.Node { return nil } -->
<!-- given: var found []Contact -->
<!-- given: var contacts ui.State[[]Contact] -->
<!-- given: var editing ui.State[*Contact] -->
<!-- given: var query ui.State[string] -->

In `app.go`, it becomes one more part, next to `newButton`:

<!-- given: var found []Contact -->
<!-- given: var title, search, count, newButton, table, dialog ui.Node -->

```go
exportButton := ui.ComponentWithProps(ExportButton, ExportButtonProps{Contacts: found})
```

And it gets its place in the row above the table:

<!-- given: var exportButton ui.Node -->

```go
return ui.ColumnWithProps(ui.StackProps{CSSClasses: []string{"app"}, Grow: 1},
	title,
	ui.RowWithProps(ui.StackProps{CSSClasses: []string{"toolbar-row"}},
		search,
		count,
		ui.Spacer(),
		exportButton, // new
		newButton,
	),
	table,
	dialog,
)
```

## Step 7: a test

<!-- file: app_test.go -->
```go
package main

import (
	"strings"
	"testing"

	"github.com/mcisback/go-react-gui/backend/headless"
	"github.com/mcisback/go-react-gui/ui"

	"contacts/styles"
)

func TestContacts(t *testing.T) {
	b := headless.New(func(w *headless.Window) {
		has := func(text string, want bool) {
			t.Helper()
			w.Frame()
			if strings.Contains(w.Text(), text) != want {
				t.Errorf("%q visible should be %v: %q", text, want, w.Text())
			}
		}
		w.Click("New contact")
		w.Frame()
		w.Type("Ken Thompson")
		w.Press(ui.KeyTab, 0)
		w.Type("ken")
		w.Press(ui.KeyEnter, 0) // tries to save
		has("An email address contains an @", true)
		w.Type("@example.com")
		w.Press(ui.KeyEnter, 0)
		has("New contact|", true)
		has("ken@example.com", true)
		has("Ken Thompson was saved", true)

		w.Click("Search")
		w.Type("hopper")
		has("1 of 6", true)
		has("Ada Lovelace", false)
	})
	if err := ui.Run(ui.WindowOptions{Backend: b, Theme: styles.Theme}, App); err != nil {
		t.Fatal(err)
	}
}
```

<!-- check -->

```sh
greg test
```

## What you have learned

- `DataGrid` for tables: rows, a key, and columns with `Value` and `Compare`
- `UseForm` and `FormField` for entering data
- Dialogs are open **because a state says so**
- `UseToasts` for messages, and `ShowFileDialog` for the dialogs of the system

## Ideas to continue

- Save the contacts as in [the to-do list](03-todo-list.md#step-7-save).
- Let the user edit cells directly: add `Edit` to a column; see [DataGrid](../widgets/collections.md#datagrid).
- Show a [`Badge`](../widgets/feedback.md#badge) for the city with `Cell`.
- Delete with the key *Delete*: a [`Shortcuts`](../widgets/menus.md#shortcuts) around everything, and the selection in a state.

Next: [A budget with charts](05-budget-dashboard.md).
