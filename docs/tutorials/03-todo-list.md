# 3. A to-do list

A complete small application: add tasks, check them off, filter them, and find them again after a restart.

<img src="../images/tutorials/todo-done.png" width="520" alt="The finished to-do list">

- [Step 1: the project](#step-1-the-project)
- [Step 2: what is a task?](#step-2-what-is-a-task)
- [Step 3: show a list](#step-3-show-a-list)
- [Step 4: add tasks](#step-4-add-tasks)
- [Step 5: check off and delete](#step-5-check-off-and-delete)
- [Step 6: filter](#step-6-filter)
- [Step 7: save](#step-7-save)
- [Step 8: shortcuts and the last details](#step-8-shortcuts-and-the-last-details)
- [Step 9: test and package](#step-9-test-and-package)

You should know what components and state are; see [Your first application](02-first-application.md).

## Step 1: the project

<!-- run -->
```sh
greg new DesktopTODOListApp -template blank
cd DesktopTODOListApp
```

```sh
greg dev
```

## Step 2: what is a task?

Before thinking about the window, think about the data. Create a new file `tasks.go` next to `app.go`:

<!-- file: tasks.go -->
```go
package main

// Task is an entry of the list.
type Task struct {
	ID   int
	Text string
	Done bool
}
```

The `ID` is a number that belongs to one task forever. The text cannot do that, because two tasks may have the same one.

## Step 3: show a list

Replace `app.go`. For the moment, the list has some fixed tasks:

<!-- file: app.go -->
```go
package main

import (
	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

// App is the whole content of the window.
func App(ctx ui.Context) ui.Node {
	tasks := ui.UseState(ctx, "tasks", []Task{
		{ID: 1, Text: "Buy milk", Done: true},
		{ID: 2, Text: "Call Ada"},
		{ID: 3, Text: "Learn GoReactGUI"},
	})

	var rows []ui.Node
	for _, t := range tasks.Get() {
		rows = append(rows, ui.Keyed(t.ID, ui.Checkbox(ui.CheckProps{
			Label:   t.Text,
			Checked: t.Done,
		})))
	}

	title := widgets.Heading(1, "To do")
	list := ui.ScrollViewWithProps(ui.ScrollProps{Gap: 4}, rows...)

	return ui.ColumnWithProps(ui.StackProps{CSSClasses: []string{"app"}, Grow: 1},
		title,
		list,
	)
}
```

- **A list is a loop.** For each task, the loop makes a node and adds it to `rows`. The three dots in `rows...` pass all of them on.
- **`ui.Keyed(t.ID, …)`** says which node belongs to which task. Without it, GoReactGUI only knows "the second one", and would mix them up when one is deleted. Always use something that belongs to the
  item, never its position.
- **`ui.ScrollView`** scrolls when there are more tasks than fit.

## Step 4: add tasks

An input for the text, and a button. New are two states: the text while it is being typed, and the tasks.

<!-- file: app.go -->
```go
package main

import (
	"strings"

	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

// App is the whole content of the window.
func App(ctx ui.Context) ui.Node {
	tasks := ui.UseState(ctx, "tasks", []Task{{ID: 1, Text: "Learn GoReactGUI"}})
	text := ui.UseState(ctx, "text", "")

	add := func() {
		s := strings.TrimSpace(text.Get())
		if s == "" {
			return
		}
		tasks.Set(withTask(tasks.Get(), s))
		text.Set("")
	}

	var rows []ui.Node
	for _, t := range tasks.Get() {
		rows = append(rows, ui.Keyed(t.ID, ui.Checkbox(ui.CheckProps{
			Label:   t.Text,
			Checked: t.Done,
		})))
	}

	title := widgets.Heading(1, "To do")
	field := widgets.Input(widgets.InputProps{
		Value:       text.Bind(),
		OnSubmit:    add,
		Placeholder: "What has to be done?",
		AutoFocus:   true,
		Style:       ui.Style{Grow: 1},
	})
	addButton := ui.Button("Add", add)
	list := ui.ScrollViewWithProps(ui.ScrollProps{Gap: 4}, rows...)

	return ui.ColumnWithProps(ui.StackProps{CSSClasses: []string{"app"}, Grow: 1},
		title,
		ui.RowWithProps(ui.StackProps{Gap: 8}, field, addButton),
		list,
	)
}
```

And in `tasks.go`, the function `withTask`:

<!-- file: tasks.go -->
```go
package main

import "slices"

// Task is an entry of the list.
type Task struct {
	ID   int
	Text string
	Done bool
}

// withTask returns the tasks with a new one at the end.
func withTask(tasks []Task, text string) []Task {
	id := 1
	for _, t := range tasks {
		id = max(id, t.ID+1)
	}
	return append(slices.Clone(tasks), Task{ID: id, Text: text})
}
```

<!-- check: code -->
<!-- shot: todo-add 520x300 click=200,90 type=Call_Ada -->
<img src="../images/tutorials/todo-add.png" width="520" alt="A field with a text, a button, and one task">

Three things are worth knowing:

- **`Value: text.Bind()`** connects the input with the state in both directions. After every letter, `text` contains what is in the field. That is why `text.Set("")` empties it.
- **`OnSubmit`** is called on Enter. It does the same as the button.
- **`slices.Clone` makes a copy of the list.** GoReactGUI notices that something has changed when it gets *another* list. So do not change the old one; make a new one, and pass it to `Set`. This rule holds for all
  states that contain lists.

## Step 5: check off and delete

A row now needs a checkbox that works, and a button to delete. That is enough for a component of its own. Create `row.go`:

<!-- file: row.go -->
```go
package main

import (
	"github.com/mcisback/go-react-gui/icons"
	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

// TaskRowProps configures a TaskRow.
type TaskRowProps struct {
	Task     Task
	OnToggle func(done bool)
	OnDelete func()
}

// TaskRow shows a task.
func TaskRow(ctx ui.Context, p TaskRowProps) ui.Node {
	classes := []string{"task"}
	if p.Task.Done {
		classes = append(classes, "done")
	}
	return ui.RowWithProps(ui.StackProps{CSSClasses: classes},
		ui.Checkbox(ui.CheckProps{
			Label:    p.Task.Text,
			Checked:  p.Task.Done,
			OnChange: p.OnToggle,
		}),
		ui.Spacer(),
		widgets.IconButton(widgets.IconButtonProps{
			Icon:    icons.Trash,
			Label:   "Delete",
			Variant: ui.Ghost,
			OnClick: p.OnDelete,
		}),
	)
}
```

The row does not change anything itself. It only tells its parent what the user wants, by calling `OnToggle` and `OnDelete`. This way, there is exactly one place that decides about the tasks: `App`.

<!-- file: app.go -->
```go
package main

import (
	"strings"

	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

// App is the whole content of the window.
func App(ctx ui.Context) ui.Node {
	tasks := ui.UseState(ctx, "tasks", []Task{{ID: 1, Text: "Learn GoReactGUI"}})
	text := ui.UseState(ctx, "text", "")

	add := func() {
		s := strings.TrimSpace(text.Get())
		if s == "" {
			return
		}
		tasks.Set(withTask(tasks.Get(), s))
		text.Set("")
	}

	var rows []ui.Node
	for _, t := range tasks.Get() {
		rows = append(rows, ui.Keyed(t.ID, ui.ComponentWithProps(TaskRow, TaskRowProps{
			Task:     t,
			OnToggle: func(done bool) { tasks.Set(withDone(tasks.Get(), t.ID, done)) },
			OnDelete: func() { tasks.Set(without(tasks.Get(), t.ID)) },
		})))
	}

	title := widgets.Heading(1, "To do")
	field := widgets.Input(widgets.InputProps{
		Value:       text.Bind(),
		OnSubmit:    add,
		Placeholder: "What has to be done?",
		AutoFocus:   true,
		Style:       ui.Style{Grow: 1},
	})
	addButton := ui.Button("Add", add)
	list := ui.ScrollViewWithProps(ui.ScrollProps{Gap: 4}, rows...)

	return ui.ColumnWithProps(ui.StackProps{CSSClasses: []string{"app"}, Grow: 1},
		title,
		ui.RowWithProps(ui.StackProps{Gap: 8}, field, addButton),
		list,
	)
}
```

The two new functions for `tasks.go`:

<!-- file: tasks.go -->
```go
package main

import "slices"

// Task is an entry of the list.
type Task struct {
	ID   int
	Text string
	Done bool
}

// withTask returns the tasks with a new one at the end.
func withTask(tasks []Task, text string) []Task {
	id := 1
	for _, t := range tasks {
		id = max(id, t.ID+1)
	}
	return append(slices.Clone(tasks), Task{ID: id, Text: text})
}

// withDone returns the tasks after checking or unchecking one of them.
func withDone(tasks []Task, id int, done bool) []Task {
	tasks = slices.Clone(tasks)
	for i := range tasks {
		if tasks[i].ID == id {
			tasks[i].Done = done
		}
	}
	return tasks
}

// without returns the tasks except one.
func without(tasks []Task, id int) []Task {
	return slices.DeleteFunc(slices.Clone(tasks), func(t Task) bool { return t.ID == id })
}
```

And some styles, in `styles/app.scss`:

<!-- file: styles/app.scss -->
```scss
.app { padding: 24px; gap: 14px; }

.task {
  align-items: center;
  padding: 2px 6px 2px 10px;
  border-radius: var(--radius);
  transition: background-color 120ms ease;

  &:hover { background-color: var(--surface); }
  &.done { opacity: 0.5; }
}
```

`&.done` means "a `.task` that also has the class `done`", and `&:hover` "while the pointer is over it".

<!-- check: code -->

## Step 6: filter

Three choices: all tasks, those to do, and those that are done. It is tempting to store the filtered list in a state. Do not do that: store only *which filter* is chosen, and calculate the rest. What can be
calculated cannot get out of step.

<!-- file: app.go -->
```go
package main

import (
	"fmt"
	"strings"

	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

// App is the whole content of the window.
func App(ctx ui.Context) ui.Node {
	tasks := ui.UseState(ctx, "tasks", []Task{{ID: 1, Text: "Learn GoReactGUI"}})
	text := ui.UseState(ctx, "text", "")
	filter := ui.UseState(ctx, "filter", "All")

	add := func() {
		s := strings.TrimSpace(text.Get())
		if s == "" {
			return
		}
		tasks.Set(withTask(tasks.Get(), s))
		text.Set("")
	}

	open := 0
	var rows []ui.Node
	for _, t := range tasks.Get() {
		if !t.Done {
			open++
		}
		if filter.Get() == "Open" && t.Done || filter.Get() == "Done" && !t.Done {
			continue
		}
		rows = append(rows, ui.Keyed(t.ID, ui.ComponentWithProps(TaskRow, TaskRowProps{
			Task:     t,
			OnToggle: func(done bool) { tasks.Set(withDone(tasks.Get(), t.ID, done)) },
			OnDelete: func() { tasks.Set(without(tasks.Get(), t.ID)) },
		})))
	}
	if len(rows) == 0 {
		rows = append(rows, widgets.EmptyState(widgets.EmptyStateProps{Title: "Nothing here"}))
	}

	title := widgets.Heading(1, "To do")
	field := widgets.Input(widgets.InputProps{
		Value:       text.Bind(),
		OnSubmit:    add,
		Placeholder: "What has to be done?",
		AutoFocus:   true,
		Style:       ui.Style{Grow: 1},
	})
	addButton := ui.Button("Add", add)
	list := ui.ScrollViewWithProps(ui.ScrollProps{Gap: 4}, rows...)
	count := widgets.Caption(fmt.Sprint(open, " to do"))
	filters := widgets.Segmented(widgets.GroupProps[string]{
		Options: widgets.Options("All", "Open", "Done"),
		Value:   filter.Bind(),
	})

	return ui.ColumnWithProps(ui.StackProps{CSSClasses: []string{"app"}, Grow: 1},
		title,
		ui.RowWithProps(ui.StackProps{Gap: 8}, field, addButton),
		list,
		ui.RowWithProps(ui.StackProps{Align: ui.AlignCenter},
			count,
			ui.Spacer(),
			filters,
		),
	)
}
```

<!-- check: code -->

`widgets.Segmented` is one of many ready-made choices. The [widget guide](../widgets/choices.md) shows them all.

## Step 7: save

Close the window, start the application again: everything is gone. So write the tasks into a file. Add this as `storage.go`:

<!-- file: storage.go -->
```go
package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// file is where the tasks are saved.
var file = defaultFile()

// defaultFile returns a path in the folder that the system provides for the settings of
// applications.
func defaultFile() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = "."
	}
	return filepath.Join(dir, "DesktopTODOListApp", "tasks.json")
}

// load reads the tasks. There are none before the first start.
func load() []Task {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil
	}
	var tasks []Task
	json.Unmarshal(data, &tasks)
	return tasks
}

// save writes the tasks.
func save(tasks []Task) error {
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	return os.WriteFile(file, data, 0o644)
}
```

In `App`, two things change. The state begins with what is in the file, and all changes go through one function that also saves:

<!-- given: type Task struct { ID int; Text string; Done bool } -->
<!-- given: func load() []Task { return nil } -->
<!-- given: func save(tasks []Task) error { return nil } -->

```go
tasks := ui.UseState(ctx, "tasks", ui.UseMemo(ctx, "saved", load, ui.Once()))

change := func(next []Task) {
	tasks.Set(next)
	if err := save(next); err != nil {
		log.Print("cannot save: ", err)
	}
}
```

- **`ui.UseMemo(…, ui.Once())`** remembers a result. Here, it calls `load` only the first time, and not again after every letter that you type.
- **`change(…)`** replaces `tasks.Set(…)` everywhere. If you forget it in one place, that change is not saved, so it is good to have only one way.

The complete file follows in the next step.

## Step 8: shortcuts and the last details

Three small things make the difference between a demonstration and an application:

- The title of the window shows how many tasks are left.
- **Ctrl+Z**, or ⌘Z on macOS, brings back what was deleted.
- A message offers the same after deleting. Messages need a `Toaster` around everything, so `App` becomes the frame, and the list moves into a component `List`.

<!-- file: app.go -->
```go
package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

// App is the frame of the application.
func App(ctx ui.Context) ui.Node {
	return widgets.Toaster(ui.Component(List))
}

// List shows the tasks.
func List(ctx ui.Context) ui.Node {
	tasks := ui.UseState(ctx, "tasks", ui.UseMemo(ctx, "saved", load, ui.Once()))
	before := ui.UseState(ctx, "before", []Task(nil)) // the tasks before the last deletion
	text := ui.UseState(ctx, "text", "")
	filter := ui.UseState(ctx, "filter", "All")
	toasts := widgets.UseToasts(ctx)
	window := ui.UseWindow(ctx)

	change := func(next []Task) {
		tasks.Set(next)
		if err := save(next); err != nil {
			log.Print("cannot save: ", err)
		}
	}
	add := func() {
		s := strings.TrimSpace(text.Get())
		if s == "" {
			return
		}
		change(withTask(tasks.Get(), s))
		text.Set("")
	}
	undo := func() {
		if before.Get() != nil {
			change(before.Get())
			before.Set(nil)
		}
	}
	remove := func(t Task) {
		before.Set(tasks.Get())
		change(without(tasks.Get(), t.ID))
		toasts.Show(widgets.Toast{
			Text:     "Deleted: " + t.Text,
			Action:   "Undo",
			OnAction: undo,
		})
	}

	open := 0
	var rows []ui.Node
	for _, t := range tasks.Get() {
		if !t.Done {
			open++
		}
		if filter.Get() == "Open" && t.Done || filter.Get() == "Done" && !t.Done {
			continue
		}
		rows = append(rows, ui.Keyed(t.ID, ui.ComponentWithProps(TaskRow, TaskRowProps{
			Task:     t,
			OnToggle: func(done bool) { change(withDone(tasks.Get(), t.ID, done)) },
			OnDelete: func() { remove(t) },
		})))
	}
	if len(rows) == 0 {
		rows = append(rows, widgets.EmptyState(widgets.EmptyStateProps{Title: "Nothing here"}))
	}

	ui.UseEffect(ctx, "title", func() func() {
		window.SetTitle(fmt.Sprintf("To do (%d)", open))
		return nil
	}, ui.On(open))

	commands := []widgets.Command{
		{
			Label:    "Undo",
			Run:      undo,
			Shortcut: widgets.Shortcut{Key: ui.KeyZ, Primary: true},
		},
	}

	title := widgets.Heading(1, "To do")
	field := widgets.Input(widgets.InputProps{
		Value:       text.Bind(),
		OnSubmit:    add,
		Placeholder: "What has to be done?",
		AutoFocus:   true,
		Style:       ui.Style{Grow: 1},
	})
	addButton := ui.Button("Add", add)
	list := ui.ScrollViewWithProps(ui.ScrollProps{Gap: 4}, rows...)
	count := widgets.Caption(fmt.Sprint(open, " to do"))
	filters := widgets.Segmented(widgets.GroupProps[string]{
		Options: widgets.Options("All", "Open", "Done"),
		Value:   filter.Bind(),
	})
	page := ui.ColumnWithProps(ui.StackProps{CSSClasses: []string{"app"}, Grow: 1},
		title,
		ui.RowWithProps(ui.StackProps{Gap: 8}, field, addButton),
		list,
		ui.RowWithProps(ui.StackProps{Align: ui.AlignCenter},
			count,
			ui.Spacer(),
			filters,
		),
	)

	return widgets.Shortcuts(commands,
		page,
	)
}
```

Two things are new:

- **`ui.UseEffect`** is for everything that happens *besides* describing the window, such as changing the title, starting a timer or connecting to a server. It runs after the window was updated. The last argument says when to run it
  again: `ui.On(open)` means "when `open` has changed".
- **`widgets.Shortcuts`** makes keys work for everything inside of it. `Primary` is Ctrl on Windows and Linux, and ⌘ on macOS. A text field handles Ctrl+Z itself as long as it has something to undo.

<!-- check: code -->
<!-- shot: todo-done 520x400 click=200,90 type=Buy_milk key=Return type=Call_Ada key=Return type=Learn_GoReactGUI key=Return click=42,138 -->
<img src="../images/tutorials/todo-done.png" width="520" alt="Three tasks, one of them done">

## Step 9: test and package

The test in `app_test.go` still looks for the text of the template. Replace it. It must not touch your real tasks, so it uses another file:

<!-- file: app_test.go -->
```go
package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/mcisback/go-react-gui/backend/headless"
	"github.com/mcisback/go-react-gui/ui"

	"desktop-todo-list-app/styles"
)

// run shows the application without a window and lets script use it.
func run(t *testing.T, script func(w *headless.Window)) {
	t.Helper()
	if err := ui.Run(ui.WindowOptions{Backend: headless.New(script), Theme: styles.Theme},
		App,
	); err != nil {
		t.Fatal(err)
	}
}

func TestApp(t *testing.T) {
	file = filepath.Join(t.TempDir(), "tasks.json")

	run(t, func(w *headless.Window) {
		for _, text := range []string{"Milk", "Bread"} {
			w.Type(text) // the field has the focus
			w.Press(ui.KeyEnter, 0)
		}
		w.Click("Milk")
		w.Frame()
		if w.Title != "To do (1)" {
			t.Errorf("title: %q", w.Title)
		}
		w.Click("Open")
		if strings.Contains(w.Text(), "Milk") || !strings.Contains(w.Text(), "Bread") {
			t.Errorf("filter: %q", w.Text())
		}
	})

	// A second start finds everything again.
	run(t, func(w *headless.Window) {
		if !strings.Contains(w.Text(), "Milk") || !strings.Contains(w.Text(), "1 to do") {
			t.Errorf("after a restart: %q", w.Text())
		}
	})
}
```

<!-- check -->

```sh
greg test
greg package
```

Your application is in the folder `dist`. Its name is in `greg.json`; change `name` there if you prefer *To do*.

## What you have learned

- Lists are loops, and every entry needs a **key**.
- States with lists get a **new list**, not a changed old one.
- Children report, parents decide: `OnToggle`, `OnDelete`.
- Store as little as possible, and **calculate** the rest.
- **Effects** are for everything besides describing the window, such as its title.

## Ideas to continue

- Let the user change a text: show an `Input` in the row after a double click (`e.Clicks == 2` in `OnClick` of a `Box`).
- Add a date with a [`DatePicker`](../widgets/dates.md), and sort by it with `slices.SortFunc`.
- Let the user drag tasks: use a [`Sortable`](../widgets/collections.md#sortable) with `OnMove` inside of the `ScrollView`.
- Look at [`examples/tasks`](../../examples/tasks), a larger application of this kind.

Next: [Contacts](04-contacts.md), with a table, forms and dialogs.
