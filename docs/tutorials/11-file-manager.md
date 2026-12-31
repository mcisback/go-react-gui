# 11. A file manager

Folders at the left, their content in the middle, and a preview at the right. It can rename and delete, and asks before it does. Package `files` has the parts; you put them together.

<img src="../images/tutorials/files-manager.png" width="900" alt="A tree of folders, a table of files and a preview">

- [Step 1: the project](#step-1-the-project)
- [Step 2: two components, one folder](#step-2-two-components-one-folder)
- [Step 3: a preview](#step-3-a-preview)
- [Step 4: rename and delete](#step-4-rename-and-delete)
- [Step 5: a test](#step-5-a-test)

## Step 1: the project

<!-- run -->
```sh
greg new Files -template blank
cd Files
```

```sh
greg dev
```

**Be careful:** from step 4 on, this program really deletes files. Try it in a folder with copies.

## Step 2: two components, one folder

`files.FolderTree` shows folders, and `files.Explorer` the content of one. Both take the current folder as a state. If you give both of them **the same state**, they always show the same folder, without further work:

<!-- file: app.go -->
```go
package main

import (
	"os"

	"github.com/mcisback/go-react-gui/files"
	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

// root is the uppermost folder.
var root = home()

func home() string {
	dir, err := os.UserHomeDir()
	if err != nil {
		return "/"
	}
	return dir
}

// App is the whole content of the window.
func App(ctx ui.Context) ui.Node {
	folder := ui.UseState(ctx, "folder", root)

	folders := files.FolderTree(files.FolderTreeProps{
		Roots:      []string{root},
		Value:      folder.Bind(),
		CSSClasses: []string{"tree"},
	})
	explorer := files.Explorer(files.ExplorerProps{Folder: folder.Bind(), Root: root})

	return widgets.SplitViewWithProps(widgets.SplitViewProps{
		Default: 210,
		Min:     120,
		Max:     400,
	},
		folders,
		ui.ColumnWithProps(ui.StackProps{CSSClasses: []string{"main"}, Grow: 1},
			explorer,
		),
	)
}
```

<!-- file: styles/app.scss -->
```scss
.tree { border: none; border-radius: 0; background-color: var(--surface); }
.main { padding: 12px; }
```

<!-- check: code -->

Click on a folder at the left, or open one with a double click at the right. Sort by size, search, and use the arrow keys, Enter and Backspace.

The folders are read in the background. Even a slow network drive does not freeze the window.

## Step 3: a preview

`files.Preview` shows the content of a file. It needs to know which one is selected. The explorer tells it with `OnSelect`:

<!-- given: var folder ui.State[string] -->
<!-- given: var selected ui.State[files.Entry] -->
<!-- given: var root string -->

```go
return widgets.SplitViewWithProps(widgets.SplitViewProps{Default: 260, FromEnd: true},
	files.Explorer(files.ExplorerProps{
		Folder: folder.Bind(),
		Root:   root,
		OnSelect: func(entries []files.Entry) {
			if len(entries) == 1 {
				selected.Set(entries[0])
			} else {
				selected.Set(files.Entry{})
			}
		},
	}),
	files.Preview(selected.Get()),
)
```

`FromEnd` means that the *right* side keeps its width when the window changes its size.

## Step 4: rename and delete

The components of package `files` never change anything on the disk. That is on purpose: only you know what is allowed in your application. You add commands to the context menu, and do it yourself.

A small dialog for the new name, as `rename.go`:

<!-- file: rename.go -->
```go
package main

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/mcisback/go-react-gui/files"
	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

// RenameDialogProps configures a RenameDialog.
type RenameDialogProps struct {
	Entry   files.Entry
	OnDone  func()
	OnClose func()
}

// RenameDialog gives a file or folder another name.
func RenameDialog(ctx ui.Context, p RenameDialogProps) ui.Node {
	name := ui.UseState(ctx, "name", p.Entry.Name)
	problem := ui.UseState(ctx, "problem", "")

	rename := func() {
		to := filepath.Join(filepath.Dir(p.Entry.Path), name.Get())
		switch _, err := os.Stat(to); {
		case name.Get() == p.Entry.Name:
			p.OnClose()
		case name.Get() == "" || strings.ContainsAny(name.Get(), `/\`):
			problem.Set("This cannot be a name.")
		case err == nil:
			problem.Set("This name exists already.")
		default:
			if err := os.Rename(p.Entry.Path, to); err != nil {
				problem.Set(err.Error())
				return
			}
			p.OnDone()
		}
	}

	cancelButton := ui.ButtonWithProps(ui.ButtonProps{
		Text:    "Cancel",
		Variant: ui.Ghost,
		OnClick: p.OnClose,
	})
	renameButton := ui.Button("Rename", rename)
	field := widgets.Input(widgets.InputProps{
		Label:     "New name",
		Value:     name.Bind(),
		Error:     problem.Get(),
		OnSubmit:  rename,
		AutoFocus: true,
	})

	return widgets.Dialog(widgets.DialogProps{
		Title:   "Rename",
		OnClose: p.OnClose,
		Footer:  []ui.Node{cancelButton, renameButton},
	}, field)
}
```

It checks whether the name exists. Otherwise, `os.Rename` would silently replace the other file on some systems.

Now the complete `app.go`:

<!-- file: app.go -->
```go
package main

import (
	"fmt"
	"os"

	"github.com/mcisback/go-react-gui/files"
	"github.com/mcisback/go-react-gui/icons"
	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

// root is the uppermost folder.
var root = home()

func home() string {
	dir, err := os.UserHomeDir()
	if err != nil {
		return "/"
	}
	return dir
}

// App is the frame of the application.
func App(ctx ui.Context) ui.Node {
	return widgets.Toaster(ui.Component(Manager))
}

// task is something to do with files, for which a dialog is open. refresh reads the folder again
// afterwards.
type task struct {
	entries []files.Entry
	refresh func()
}

// Manager shows folders, files and a preview.
func Manager(ctx ui.Context) ui.Node {
	folder := ui.UseState(ctx, "folder", root)
	selected := ui.UseState(ctx, "selected", files.Entry{})
	renaming := ui.UseState(ctx, "renaming", task{})
	deleting := ui.UseState(ctx, "deleting", task{})
	toasts := widgets.UseToasts(ctx)

	var dialog ui.Node
	if t := renaming.Get(); len(t.entries) == 1 {
		dialog = ui.ComponentWithProps(RenameDialog, RenameDialogProps{
			Entry:   t.entries[0],
			OnClose: func() { renaming.Set(task{}) },
			OnDone:  func() { renaming.Set(task{}); t.refresh() },
		})
	}
	if t := deleting.Get(); len(t.entries) > 0 {
		dialog = widgets.ConfirmDialog(widgets.ConfirmDialogProps{
			Title:       fmt.Sprintf("Delete %s?", describe(t.entries)),
			Text:        "This cannot be undone.",
			Confirm:     "Delete",
			Destructive: true,
			Tone:        widgets.Danger,
			OnCancel:    func() { deleting.Set(task{}) },
			OnConfirm: func() {
				for _, e := range t.entries {
					if err := os.Remove(e.Path); err != nil { // refuses folders that are not empty
						toasts.Show(widgets.Toast{
							Tone:  widgets.Danger,
							Title: "Not deleted",
							Text:  err.Error(),
						})
					}
				}
				deleting.Set(task{})
				selected.Set(files.Entry{})
				t.refresh()
			},
		})
	}

	explorer := files.Explorer(files.ExplorerProps{
		Folder: folder.Bind(),
		Root:   root,
		Mode:   widgets.SelectMany,
		OnSelect: func(entries []files.Entry) {
			if len(entries) == 1 {
				selected.Set(entries[0])
			} else {
				selected.Set(files.Entry{})
			}
		},
		Menu: func(entries []files.Entry, refresh func()) []widgets.MenuItem {
			return widgets.Items(
				widgets.Command{
					Label:    "Rename…",
					Icon:     icons.Edit,
					Disabled: len(entries) != 1,
					Run:      func() { renaming.Set(task{entries, refresh}) },
				},
				widgets.Command{
					Label:    "Delete…",
					Icon:     icons.Trash,
					Disabled: len(entries) == 0,
					Run:      func() { deleting.Set(task{entries, refresh}) },
				},
			)
		},
	})

	folders := files.FolderTree(files.FolderTreeProps{
		Roots:      []string{root},
		Value:      folder.Bind(),
		CSSClasses: []string{"tree"},
	})
	list := ui.ColumnWithProps(ui.StackProps{CSSClasses: []string{"main"}, Grow: 1},
		explorer,
	)
	preview := files.Preview(selected.Get())

	return ui.ColumnWithProps(ui.StackProps{Grow: 1},
		widgets.SplitViewWithProps(widgets.SplitViewProps{
			Default: 190,
			Min:     120,
			Max:     400,
		},
			folders,
			widgets.SplitViewWithProps(widgets.SplitViewProps{
				Default: 260,
				FromEnd: true,
			},
				list,
				preview,
			),
		),
		dialog,
	)
}

func describe(entries []files.Entry) string {
	if len(entries) == 1 {
		return entries[0].Name
	}
	return fmt.Sprint(len(entries), " files")
}
```

<!-- check: code -->
<!-- shot: files-manager 1040x440 click=15,17 click=300,222 -->

Right click on a file. What is worth a look:

- **`Menu`** receives the selected entries, and `refresh`. Call it after every change, so that the explorer reads the folder again.
- A state can contain **a task**: which entries, and what to call afterwards. The dialog is open as long as there is one.
- `os.Remove` only deletes files and *empty* folders. For everything inside of a folder, there is `os.RemoveAll`. Think twice before you use it.
- **`Root`** keeps the user inside of a folder. It is a convenience and no protection, because links can lead out of it.

## Step 5: a test

The test makes a folder of its own. Reading takes a moment, so it waits for what should appear:

<!-- file: app_test.go -->
```go
package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mcisback/go-react-gui/backend/headless"
	"github.com/mcisback/go-react-gui/files"
	"github.com/mcisback/go-react-gui/ui"

	"files/styles"
)

func TestRename(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"a.txt", "b.txt"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("text of "+name), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	entry := files.Entry{Path: filepath.Join(dir, "a.txt"), Name: "a.txt"}
	done := false
	b := headless.New(func(w *headless.Window) {
		w.Type("b.txt") // replaces the selected text
		w.Press(ui.KeyEnter, 0)
		w.Frame()
		if !strings.Contains(w.Text(), "This name exists already.") {
			t.Errorf("no message: %q", w.Text())
		}
		for range "b.txt" {
			w.Press(ui.KeyBackspace, 0)
		}
		w.Type("c.txt")
		w.Press(ui.KeyEnter, 0)
	})
	err := ui.Run(ui.WindowOptions{
		Backend: b,
		Theme:   styles.Theme,
	}, func(ctx ui.Context) ui.Node {
		return ui.ComponentWithProps(RenameDialog, RenameDialogProps{
			Entry:   entry,
			OnDone:  func() { done = true },
			OnClose: func() {},
		})
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "c.txt")); err != nil || !done {
		t.Errorf("not renamed: %v", err)
	}
}

func TestManager(t *testing.T) {
	root = t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "hello.txt"), []byte("Hello, world"), 0o644); err != nil {
		t.Fatal(err)
	}
	b := headless.New(func(w *headless.Window) {
		waitFor := func(text string) {
			t.Helper()
			for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
				if w.Frame(); strings.Contains(w.Text(), text) {
					return
				}
			}
			t.Fatalf("%q did not appear: %q", text, w.Text())
		}
		waitFor("hello.txt")
		w.Click("hello.txt")
		waitFor("Hello, world") // in the preview
	})
	if err := ui.Run(ui.WindowOptions{Backend: b, Width: 1000, Theme: styles.Theme},
		App,
	); err != nil {
		t.Fatal(err)
	}
}
```

<!-- check -->

## Ideas to continue

- Open files with the program of the system; there is a [recipe](../recipes.md#opening-a-web-page).
- Move files with the mouse, also from the desktop: [`Drag` and `OnDrop`](../widgets/files.md#explorer).
- Only show pictures: `Filter: func(e files.Entry) bool { return e.Folder || strings.HasSuffix(e.Name, ".png") }`.
- Show the content of an archive or a server instead of the disk with [`Read`](../widgets/files.md#something-else-than-the-disk).

Last: [Publishing](12-publishing.md).
