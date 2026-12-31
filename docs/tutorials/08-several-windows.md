# 8. Several windows

Notes on your desktop, each in a window of its own. When you change a note, its window and the list show the new text at the same time.

<img src="../images/tutorials/notes-windows.png" width="760" alt="A list of notes, and a second window with one of them">

- [Step 1: the project](#step-1-the-project)
- [Step 2: a list in the main window](#step-2-a-list-in-the-main-window)
- [Step 3: a window for a note](#step-3-a-window-for-a-note)
- [Step 4: a test](#step-4-a-test)
- [Good to know](#good-to-know)

## Step 1: the project

<!-- run -->
```sh
greg new Notes -template blank
cd Notes
greg make:window Note
```

```sh
greg dev
```

`greg make:window` has made `components/notewindow/note_window.go`. Have a look at it. The interesting part is `ui.SubWindow`: it is used like any other element, but shows its content in a window of its own.

## Step 2: a list in the main window

First without other windows. The state contains the notes, and which of them are open:

<!-- file: notes.go -->
```go
package main

import (
	"slices"
	"strings"
)

// Note is a text, whose first line is the title.
type Note struct {
	ID   int
	Text string
	Open bool // in a window of its own
}

// Title returns the first line.
func (n Note) Title() string {
	title, _, _ := strings.Cut(strings.TrimSpace(n.Text), "\n")
	if title == "" {
		return "Empty note"
	}
	return title
}

// change returns the notes after changing one of them.
func change(notes []Note, id int, f func(*Note)) []Note {
	notes = slices.Clone(notes)
	for i := range notes {
		if notes[i].ID == id {
			f(&notes[i])
		}
	}
	return notes
}
```

## Step 3: a window for a note

Replace the generated file with a window that shows the text of a note:

<!-- file: components/notewindow/note_window.go -->
```go
// Package notewindow contains a component. Each component has a folder of its own.
package notewindow

import (
	"fmt"
	"strings"

	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

// NoteWindowProps configures a NoteWindow.
type NoteWindowProps struct {
	Title    string
	Text     string
	OnChange func(string)
	OnClose  func() // the user wants to close the window; stop rendering it
}

// NoteWindow edits a note in a window of its own.
func NoteWindow(ctx ui.Context, p NoteWindowProps) ui.Node {
	return ui.SubWindow(ui.WindowProps{
		Title:   p.Title,
		Width:   340,
		Height:  260,
		OnClose: p.OnClose,
	},
		ui.ComponentWithProps(noteContent, p),
	)
}

func noteContent(ctx ui.Context, p NoteWindowProps) ui.Node {
	textArea := ui.TextArea(ui.TextAreaProps{TextFieldProps: ui.TextFieldProps{
		CSSClasses:  []string{"note"},
		Value:       p.Text,
		OnChange:    p.OnChange,
		AutoFocus:   true,
		Placeholder: "Write something",
	}})
	status := widgets.StatusBar(
		ui.Text(fmt.Sprint(len(strings.Fields(p.Text)), " words")),
		ui.Spacer(),
		widgets.Link("Close", p.OnClose),
	)

	return ui.ColumnWithProps(ui.StackProps{Grow: 1},
		textArea,
		status,
	)
}
```

And the main window. The loop at the end is the important part: **for every open note, a window is rendered.**

<!-- file: app.go -->
```go
package main

import (
	"github.com/mcisback/go-react-gui/icons"
	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"

	"notes/components/notewindow"
)

// App shows the list, and a window for every open note.
func App(ctx ui.Context) ui.Node {
	notes := ui.UseState(ctx, "notes", []Note{
		{ID: 1, Text: "Shopping\nMilk, bread, and something sweet"},
		{ID: 2, Text: "Ideas\nA window for every note"},
	})

	update := func(id int, f func(*Note)) {
		notes.Update(func(all []Note) []Note { return change(all, id, f) })
	}
	add := func() {
		notes.Update(func(all []Note) []Note {
			id := 1
			for _, n := range all {
				id = max(id, n.ID+1)
			}
			return append(all[:len(all):len(all)], Note{ID: id, Open: true})
		})
	}

	var windows []ui.Node
	for _, n := range notes.Get() {
		if n.Open {
			windows = append(windows, ui.Keyed(n.ID, ui.ComponentWithProps(notewindow.NoteWindow, notewindow.NoteWindowProps{
				Title:    n.Title(),
				Text:     n.Text,
				OnChange: func(s string) { update(n.ID, func(n *Note) { n.Text = s }) },
				OnClose:  func() { update(n.ID, func(n *Note) { n.Open = false }) },
			})))
		}
	}

	title := widgets.Heading(1, "Notes")
	newButton := widgets.ActionButton(widgets.ActionButtonProps{
		Text:    "New",
		Icon:    icons.Plus,
		OnClick: add,
	})
	list := widgets.List(widgets.ListProps[Note, int]{
		Items: notes.Get(),
		Key:   func(n Note) int { return n.ID },
		Row: func(n Note) ui.Node {
			return ui.RowWithProps(ui.StackProps{Gap: 8, Align: ui.AlignCenter},
				ui.Icon(ui.IconProps{Icon: icons.File}),
				ui.Text(n.Title()),
			)
		},
		Mode:   widgets.SelectOne,
		OnOpen: func(n Note) { update(n.ID, func(n *Note) { n.Open = true }) },
	})
	hint := widgets.Caption("Double click a note to open it.")

	return ui.ColumnWithProps(ui.StackProps{CSSClasses: []string{"app"}, Grow: 1},
		ui.RowWithProps(ui.StackProps{Align: ui.AlignCenter},
			title,
			ui.Spacer(),
			newButton,
		),
		list,
		hint,
		ui.Fragment(windows...),
	)
}
```

<!-- file: styles/app.scss -->
```scss
.app { padding: 20px; gap: 12px; }

.note {
  flex: 1 1 0;
  border: none;
  border-radius: 0;
  background-color: #fef9c3;
  color: #422006;

  &:focus, &:focus-visible { outline: none; }
}
```

<!-- check: code -->
<!-- shot: notes-windows 380x300 windows double=100,98 place=400,20 crop=760,300 -->

Double click on a note. Change its first line: the title of its window and the list follow with every letter. Why? Because there is only **one** text, in the state of `App`. All windows of an application belong to the same tree, so props, states and
context work across them, as if there was only one window.

New here is **`ui.Fragment`**. It groups several nodes into one without a box around them. The windows do not take up space in the main window anyway.

The `Mode` of the list is `SelectOne`, so that a double click works like in the file manager of your computer.

## Step 4: a test

In a test, `w.Windows` contains the other windows:

<!-- file: app_test.go -->
```go
package main

import (
	"strings"
	"testing"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/backend/headless"
	"github.com/mcisback/go-react-gui/ui"

	"notes/styles"
)

func TestNotes(t *testing.T) {
	b := headless.New(func(w *headless.Window) {
		w.Click("New")
		w.Frame()
		if len(w.Windows) != 1 {
			t.Fatalf("%d windows", len(w.Windows))
		}
		note := w.Windows[0]
		note.Type("Call Ada")
		w.Frame()
		if note.Title != "Call Ada" || !strings.Contains(w.Text(), "Call Ada") {
			t.Errorf("title %q, list %q", note.Title, w.Text())
		}
		note.Frame(backend.Event{Kind: backend.EventCloseRequest}) // the user closes it
		w.Frame()
		if len(w.Windows) != 0 || !strings.Contains(w.Text(), "Call Ada") {
			t.Errorf("%d windows, list %q", len(w.Windows), w.Text())
		}
	})
	if err := ui.Run(ui.WindowOptions{Backend: b, Theme: styles.Theme}, App); err != nil {
		t.Fatal(err)
	}
}
```

<!-- check -->

## Good to know

- **Closing is your decision.** `OnClose` only says that the user wants it. The window disappears when you stop rendering it. If you do nothing, it stays open, for example to ask about unsaved changes.
- **`Modal: true`** blocks the main window until the other one is closed, for settings or questions. Mostly, a [`Dialog`](../widgets/overlays.md#dialog) inside of the window is nicer.
- **When the main window is closed**, the application ends, with all other windows.
- **`ui.UseWindow`** returns the window in which a component is shown. Inside of `noteContent`, it is that of the note.
- **Position:** `window.SetPosition(x, y)` moves a window. On Linux with Wayland, applications may not do that.
- Several windows need the SDL backend, which is the default; see [Choosing a backend](../windows.md#choosing-a-backend).

All options are in the [reference](../reference/ui.md#subwindow). Next: [Your own component](09-your-own-component.md).
