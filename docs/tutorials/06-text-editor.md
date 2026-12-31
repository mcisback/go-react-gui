# 6. A text editor

An editor for text files, as you know it from your computer: a menu, a toolbar, shortcuts, the file dialogs of the system, and a question before something is lost.

<img src="../images/tutorials/editor-menu.png" width="760" alt="An editor with an open menu, a toolbar and a status bar">

- [Step 1: the project](#step-1-the-project)
- [Step 2: a document](#step-2-a-document)
- [Step 3: commands](#step-3-commands)
- [Step 4: menu, toolbar, status bar](#step-4-menu-toolbar-status-bar)
- [Step 5: nothing gets lost](#step-5-nothing-gets-lost)
- [Step 6: a test](#step-6-a-test)

It helps to know [the to-do list](03-todo-list.md).

## Step 1: the project

<!-- run -->
```sh
greg new Editor -template blank
cd Editor
```

```sh
greg dev
```

## Step 2: a document

What does the editor have to know? The text, the file, and the text as it was saved last. From these three, everything else follows: if text and saved text differ, there are unsaved changes.

<!-- file: document.go -->
```go
package main

import (
	"os"
	"path/filepath"
)

// Document is a text with the file that it belongs to.
type Document struct {
	Path  string // "" if it has never been saved
	Text  string
	Saved string // the text in the file
}

// Name returns the name for the title.
func (d Document) Name() string {
	if d.Path == "" {
		return "Untitled"
	}
	return filepath.Base(d.Path)
}

// Changed reports whether there is something to save.
func (d Document) Changed() bool { return d.Text != d.Saved }

func open(path string) (Document, error) {
	data, err := os.ReadFile(path)
	return Document{Path: path, Text: string(data), Saved: string(data)}, err
}

func (d Document) save(path string) (Document, error) {
	err := os.WriteFile(path, []byte(d.Text), 0o644)
	if err == nil {
		d.Path, d.Saved = path, d.Text
	}
	return d, err
}
```

## Step 3: commands

*Save* appears in the menu, in the toolbar, and as Ctrl+S. It would be a mistake to write it three times. In GoReactGUI, you describe it once as a `widgets.Command`: a label, an icon, keys, and what it does.

<!-- file: app.go -->
```go
package main

import (
	"github.com/mcisback/go-react-gui/icons"
	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

var textFiles = []ui.FileFilter{{Name: "Text", Extensions: []string{"txt", "md", "go"}}}

// App is the frame of the application.
func App(ctx ui.Context) ui.Node {
	return widgets.Toaster(widgets.ToasterProps{}, ui.Component(Editor))
}

// Editor edits one document.
func Editor(ctx ui.Context) ui.Node {
	document := ui.UseState(ctx, "document", Document{})
	window := ui.UseWindow(ctx)
	toasts := widgets.UseToasts(ctx)
	d := document.Get()

	fail := func(err error) {
		toasts.Show(widgets.Toast{
			Tone:  widgets.Danger,
			Title: "That did not work",
			Text:  err.Error(),
		})
	}
	saveTo := func(path string) {
		saved, err := document.Get().save(path)
		if err != nil {
			fail(err)
			return
		}
		document.Set(saved)
	}
	saveAs := func() {
		window.ShowFileDialog(ui.FileDialog{
			Mode:    ui.FileSave,
			Path:    d.Path,
			Filters: textFiles,
		}, func(paths []string, err error) {
			if err != nil {
				fail(err)
			} else if len(paths) > 0 {
				saveTo(paths[0])
			}
		})
	}
	save := func() {
		if d.Path == "" {
			saveAs()
		} else {
			saveTo(d.Path)
		}
	}
	load := func() {
		window.ShowFileDialog(ui.FileDialog{
			Mode:    ui.FileOpen,
			Filters: textFiles,
		}, func(paths []string, err error) {
			if len(paths) > 0 {
				var opened Document
				if opened, err = open(paths[0]); err == nil {
					document.Set(opened)
				}
			}
			if err != nil {
				fail(err)
			}
		})
	}

	key := func(k ui.Key) widgets.Shortcut { return widgets.Shortcut{Key: k, Primary: true} }
	newCommand := widgets.Command{
		Label:    "New",
		Icon:     icons.File,
		Shortcut: key(ui.KeyN),
		Run:      func() { document.Set(Document{}) },
	}
	openCommand := widgets.Command{
		Label:    "Open…",
		Icon:     icons.Folder,
		Shortcut: key(ui.KeyO),
		Run:      load,
	}
	saveCommand := widgets.Command{
		Label:    "Save",
		Icon:     icons.Save,
		Shortcut: key(ui.KeyS),
		Run:      save,
		Disabled: !d.Changed(),
	}

	toolbar := widgets.Toolbar([]widgets.Command{newCommand, openCommand, saveCommand})
	textArea := ui.TextArea(ui.TextAreaProps{
		TextFieldProps: ui.TextFieldProps{
			CSSClasses: []string{"document"},
			AutoFocus:  true,
			Value:      d.Text,
			OnChange: func(s string) {
				document.Update(func(d Document) Document { d.Text = s; return d })
			},
		},
		Tab: true, // a tab character instead of the next element
	})

	return widgets.Shortcuts([]widgets.Command{newCommand, openCommand, saveCommand},
		ui.Column(ui.StackProps{Grow: 1}, toolbar, textArea),
	)
}
```

And the text should fill the window. Replace `styles/app.scss`:

<!-- file: styles/app.scss -->
```scss
.document {
  flex: 1 1 0;
  padding: 14px 18px;
  border: none;
  border-radius: 0;
  font-family: monospace;
  font-size: 15px;
  line-height: 1.5;

  &:focus, &:focus-visible { outline: none; }
}
```

<!-- check: code -->

Try it: type something, press Ctrl+S (⌘S on macOS), and choose a file. The icon *Save* is gray as long as there is nothing to save, because `Disabled` depends on `d.Changed()`.

**`document.Update`** instead of `Set`: the function gets the *current* document. `d` is the one from the last time `Editor` was evaluated. In most cases both are the same, but if two changes happen quickly one after the other, `Update` is right in any case.

## Step 4: menu, toolbar, status bar

With the commands, a menu is quickly made. Its entries can also have a check mark, like *Wrap lines* in many editors; here, it is the size of the text. While we are at it, the title of the window shows the file and a dot for unsaved changes, and
the status bar counts the words.

The complete `app.go` with the next step follows below. The menu is this part:

<!-- given: var newCommand, openCommand, saveCommand, saveAsCommand widgets.Command -->
<!-- given: var large ui.State[bool] -->
<!-- given: var window ui.Window -->
<!-- given: var quit func() -->

```go
menu := widgets.MenuBar([]widgets.MenuItem{
	{
		Command: widgets.Command{Label: "File"},
		Items: []widgets.MenuItem{
			{Command: newCommand},
			{Command: openCommand},
			widgets.Separator,
			{Command: saveCommand},
			{Command: saveAsCommand},
			widgets.Separator,
			{Command: widgets.Command{Label: "Quit", Run: quit}},
		},
	},
	{
		Command: widgets.Command{Label: "View"},
		Items: widgets.Items(
			widgets.Command{
				Label:   "Large text",
				Checked: large.Get(),
				Run:     func() { large.Set(!large.Get()) },
			},
		),
	},
})
```

## Step 5: nothing gets lost

*New*, *Open* and closing the window all throw away the current text. If it has changes, the editor has to ask first. The trick is to store **what the user wanted to do** in a state. If the answer is *Don't save*, it is
done.

<!-- given: type Document struct{} -->
<!-- given: func (d Document) Changed() bool { return false } -->
<!-- given: var document ui.State[Document] -->

```go
var pending ui.State[func()] // what to do after the question, or nil

discard := func(then func()) {
	if document.Get().Changed() {
		pending.Set(then) // ask first
	} else {
		then()
	}
}
```

And the window? When the user closes it, GoReactGUI asks **`ui.UseCloseRequest`**. If the function returns `false`, the window stays open:

<!-- given: var pending ui.State[func()] -->

```go
ui.UseCloseRequest(ctx, "unsaved", func() bool {
	if !document.Get().Changed() {
		return true // close
	}
	pending.Set(window.Close) // ask first
	return false
})
```

Here is everything together:

<!-- file: app.go -->
```go
package main

import (
	"fmt"
	"strings"

	"github.com/mcisback/go-react-gui/icons"
	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

var textFiles = []ui.FileFilter{{Name: "Text", Extensions: []string{"txt", "md", "go"}}}

// App is the frame of the application.
func App(ctx ui.Context) ui.Node {
	return widgets.Toaster(widgets.ToasterProps{}, ui.Component(Editor))
}

// Editor edits one document.
func Editor(ctx ui.Context) ui.Node {
	document := ui.UseState(ctx, "document", Document{})
	large := ui.UseState(ctx, "large", false)
	pending := ui.UseState(ctx, "pending", (func())(nil)) // what to do after the question
	window := ui.UseWindow(ctx)
	toasts := widgets.UseToasts(ctx)
	d := document.Get()

	title := d.Name()
	if d.Changed() {
		title = "• " + title
	}
	ui.UseEffect(ctx, "title", func() func() { window.SetTitle(title); return nil }, ui.On(title))

	fail := func(err error) {
		toasts.Show(widgets.Toast{
			Tone:  widgets.Danger,
			Title: "That did not work",
			Text:  err.Error(),
		})
	}
	saveTo := func(path string) bool {
		saved, err := document.Get().save(path)
		if err != nil {
			fail(err)
			return false
		}
		document.Set(saved)
		return true
	}
	// Both call then if the document was saved.
	saveAs := func(then func()) {
		window.ShowFileDialog(ui.FileDialog{
			Mode:    ui.FileSave,
			Path:    d.Path,
			Filters: textFiles,
		}, func(paths []string, err error) {
			if err != nil {
				fail(err)
			} else if len(paths) > 0 && saveTo(paths[0]) {
				then()
			}
		})
	}
	save := func(then func()) {
		if d.Path == "" {
			saveAs(then)
		} else if saveTo(d.Path) {
			then()
		}
	}
	load := func() {
		window.ShowFileDialog(ui.FileDialog{
			Mode:    ui.FileOpen,
			Filters: textFiles,
		}, func(paths []string, err error) {
			if len(paths) > 0 {
				var opened Document
				if opened, err = open(paths[0]); err == nil {
					document.Set(opened)
				}
			}
			if err != nil {
				fail(err)
			}
		})
	}

	// discard does something that throws away the document, but asks first if necessary.
	discard := func(then func()) {
		if document.Get().Changed() {
			pending.Set(then)
		} else {
			then()
		}
	}
	ui.UseCloseRequest(ctx, "unsaved", func() bool {
		if !document.Get().Changed() {
			return true
		}
		pending.Set(window.Close)
		return false
	})
	var question ui.Node
	if then := pending.Get(); then != nil {
		done := func() { pending.Set(nil) }
		question = widgets.Dialog(widgets.DialogProps{
			Title:   "Save the changes?",
			Text:    d.Name() + " was changed. Without saving, the changes are lost.",
			Tone:    widgets.Warning,
			OnClose: done,
			Footer: []ui.Node{
				ui.ButtonWith(ui.ButtonProps{
					Text:    "Don't save",
					Variant: ui.Ghost,
					OnClick: func() { done(); then() },
				}),
				ui.ButtonWith(ui.ButtonProps{
					Text:    "Cancel",
					Variant: ui.Outlined,
					OnClick: done,
				}),
				ui.Button("Save", func() { done(); save(then) }),
			},
		})
	}

	key := func(k ui.Key) widgets.Shortcut { return widgets.Shortcut{Key: k, Primary: true} }
	nothing := func() {}
	newCommand := widgets.Command{
		Label:    "New",
		Icon:     icons.File,
		Shortcut: key(ui.KeyN),
		Run:      func() { discard(func() { document.Set(Document{}) }) },
	}
	openCommand := widgets.Command{
		Label:    "Open…",
		Icon:     icons.Folder,
		Shortcut: key(ui.KeyO),
		Run:      func() { discard(load) },
	}
	saveCommand := widgets.Command{
		Label:    "Save",
		Icon:     icons.Save,
		Shortcut: key(ui.KeyS),
		Run:      func() { save(nothing) },
		Disabled: !d.Changed(),
	}
	saveAsCommand := widgets.Command{
		Label:    "Save as…",
		Shortcut: widgets.Shortcut{Key: ui.KeyS, Primary: true, Shift: true},
		Run:      func() { saveAs(nothing) },
	}

	classes := []string{"document"}
	if large.Get() {
		classes = append(classes, "large")
	}

	menu := widgets.MenuBar([]widgets.MenuItem{
		{
			Command: widgets.Command{Label: "File"},
			Items: []widgets.MenuItem{
				{Command: newCommand},
				{Command: openCommand},
				widgets.Separator,
				{Command: saveCommand},
				{Command: saveAsCommand},
				widgets.Separator,
				{
					Command: widgets.Command{
						Label: "Quit",
						Run:   func() { discard(window.Close) },
					},
				},
			},
		},
		{
			Command: widgets.Command{Label: "View"},
			Items: widgets.Items(
				widgets.Command{
					Label:   "Large text",
					Checked: large.Get(),
					Run:     func() { large.Set(!large.Get()) },
				},
			),
		},
	})
	toolbar := widgets.Toolbar([]widgets.Command{newCommand, openCommand, saveCommand})
	textArea := ui.TextArea(ui.TextAreaProps{
		TextFieldProps: ui.TextFieldProps{
			CSSClasses: classes,
			AutoFocus:  true,
			Value:      d.Text,
			OnChange: func(s string) {
				document.Update(func(d Document) Document { d.Text = s; return d })
			},
		},
		Tab: true,
	})
	status := widgets.StatusBar(
		ui.Text(title),
		ui.Spacer(),
		ui.Text(fmt.Sprintf("Words: %d", len(strings.Fields(d.Text)))),
	)

	return widgets.Shortcuts([]widgets.Command{newCommand, openCommand, saveCommand, saveAsCommand},
		ui.Column(ui.StackProps{Grow: 1},
			menu,
			toolbar,
			textArea,
			status,
		),
		question,
	)
}
```

One more rule for the stylesheet:

<!-- file: styles/app.scss -->
```scss
.document {
  flex: 1 1 0;
  padding: 14px 18px;
  border: none;
  border-radius: 0;
  font-family: monospace;
  font-size: 15px;
  line-height: 1.5;

  &:focus, &:focus-visible { outline: none; }
  &.large { font-size: 20px; }
}
```

<!-- check: code -->
<!-- shot: editor-menu 760x420 click=300,200 type=Dear_Ada, key=Return key=Return type=this_editor_has_a_menu,_a_toolbar,_and_a_status_bar. click=26,16 -->
<!-- shot: editor-question 760x420 click=300,200 type=Dear_Ada, key=ctrl+n -->

Type something and close the window:

<img src="../images/tutorials/editor-question.png" width="760" alt="A question whether to save the changes">

## Step 6: a test

The test answers the file dialog itself. No real dialog appears:

<!-- file: app_test.go -->
```go
package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mcisback/go-react-gui/backend"
	"github.com/mcisback/go-react-gui/backend/headless"
	"github.com/mcisback/go-react-gui/ui"

	"editor/styles"
)

func TestEditor(t *testing.T) {
	file := filepath.Join(t.TempDir(), "letter.txt")
	b := headless.New(func(w *headless.Window) {
		w.Type("Dear Ada")
		w.Frame()
		if w.Title != "• Untitled" {
			t.Errorf("title %q", w.Title)
		}

		// The user wants to close the window.
		w.Frame(backend.Event{Kind: backend.EventCloseRequest})
		w.Frame()
		if w.Closing() || !strings.Contains(w.Text(), "Save the changes?") {
			t.Fatalf("no question: %q", w.Text())
		}
		w.Click("Save")
		w.Files[0].Done([]string{file}, nil) // the answer in the file dialog
		w.Frame()
		if !w.Closing() {
			t.Error("the window should close after saving")
		}
	})
	if err := ui.Run(ui.WindowOptions{Backend: b, Theme: styles.Theme}, App); err != nil {
		t.Fatal(err)
	}
	if text, _ := os.ReadFile(file); string(text) != "Dear Ada" {
		t.Errorf("the file contains %q", text)
	}
}
```

<!-- check -->

## What you have learned

- A **`Command`** is described once and used in the menu, the toolbar and for shortcuts.
- **`ShowFileDialog`** opens the dialogs of the system. The answer comes later.
- **`UseCloseRequest`** decides what happens when the user closes the window.
- A state can also contain a function: what to do next.

## Ideas to continue

- Remember the last files, and show them in a submenu.
- Several documents in [tabs](../widgets/navigation.md#tabs).
- A [command palette](../widgets/menus.md#commandpalette) for Ctrl+K: it takes the same commands.

Next: [Loading data](07-loading-data.md).
