// Tasks is a complete small application: lists of tasks with search, priorities and due
// dates. Everything can be undone, works with the keyboard, is saved, and follows the theme
// that the user chooses.
//
//	go run ./examples/tasks
//	go run ./examples/tasks -theme "Windows 11" -mode dark
package main

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/mcisback/go-react-gui/examples/internal/kit"
	"github.com/mcisback/go-react-gui/ui"
)

//go:generate go run ../../greg styles build .

var class, label = kit.Class, kit.Label

var (
	priorities = []kit.Option{
		{Value: "", Label: "Normal"},
		{Value: "medium", Label: "Medium"},
		{Value: "high", Label: "High"},
	}
	dueOptions = kit.OptionsOf("No date", "Today", "Tomorrow", "Next week")
)

func dueFrom(option string, today time.Time) time.Time {
	switch option {
	case "Today":
		return today
	case "Tomorrow":
		return today.AddDate(0, 0, 1)
	case "Next week":
		return today.AddDate(0, 0, 7)
	}
	return time.Time{}
}

// App holds the state that several parts of the window need.
func App(ctx ui.Context) ui.Node {
	doc := kit.UseDocument(ctx, "tasks", example)
	view := ui.UseState(ctx, "view", views[0])
	search := ui.UseState(ctx, "search", "")
	settings := ui.UseState(ctx, "settings", false)
	addField, searchField := ui.UseFocus(ctx, "add"), ui.UseFocus(ctx, "find")

	navigate := func(v View) {
		view.Set(v)
		settings.Set(false)
	}
	nav := NavProps{doc, view.Get(), settings.Get(), navigate, func() { settings.Set(true) }}

	page := ui.ComponentWithProps(TaskPage, TaskPageProps{nav, search, addField, searchField})
	if settings.Get() {
		page = ui.ColumnWithProps(ui.StackProps{CSSClasses: class("main")},
			ui.RowWithProps(ui.StackProps{CSSClasses: class("topbar narrow-only")},
				ui.ComponentWithProps(NavMenu, nav),
			),
			ui.Component(kit.Appearance),
		)
	}
	return ui.BoxWithProps(ui.BoxProps{
		CSSClasses: class("layout"),
		OnShortcut: func(e *ui.KeyEvent) {
			if !e.Mods.Primary() {
				return
			}
			switch e.Key {
			case ui.KeyN:
				settings.Set(false)
				addField.Focus()
			case ui.KeyF:
				settings.Set(false)
				searchField.Focus()
			case ui.KeyZ:
				doc.Undo()
			case ui.KeyComma:
				settings.Set(!settings.Get())
			default:
				return
			}
			e.StopPropagation()
		},
	},
		ui.ColumnWithProps(ui.StackProps{CSSClasses: class("sidebar")}, navigation(nav)...),
		page,
	)
}

// NavProps are for the navigation, which is at the side or in a menu.
type NavProps struct {
	Doc          kit.Document[Tasks]
	View         View
	Settings     bool
	Navigate     func(View)
	OpenSettings func()
}

func navigation(p NavProps) []ui.Node {
	d, today := p.Doc.Get(), day(time.Now())
	item := func(v View) ui.Node {
		open, _ := d.selectTasks(v, "", today)
		var st ui.StyleState
		if v == p.View && !p.Settings {
			st = ui.StateSelected
		}
		var count ui.Node
		if len(open) > 0 {
			count = label("count", fmt.Sprint(len(open)))
		}
		return ui.Keyed(v, ui.ButtonWithProps(ui.ButtonProps{
			Variant: ui.Ghost,
			Text:    v.title(),
			State:   st,
			OnClick: func() { p.Navigate(v) },
		},
			ui.Spacer(),
			count,
		))
	}
	out := []ui.Node{label("brand", "Tasks")}
	for _, v := range views {
		out = append(out, item(v))
	}
	out = append(out, label("group muted small", "Lists"))
	for _, l := range d.Lists {
		out = append(out, item(View{List: l}))
	}
	var st ui.StyleState
	if p.Settings {
		st = ui.StateSelected
	}
	return append(out, ui.ComponentWithProps(NewList, p), ui.Spacer(),
		ui.ButtonWithProps(ui.ButtonProps{
			Variant: ui.Ghost,
			Text:    "Appearance",
			State:   st,
			OnClick: p.OpenSettings,
		}))
}

// NavMenu shows the navigation as a menu, for narrow windows.
func NavMenu(ctx ui.Context, p NavProps) ui.Node {
	open := ui.UseState(ctx, "open", false)
	var menu ui.Node
	if open.Get() {
		q := p
		q.Navigate = func(v View) { open.Set(false); p.Navigate(v) }
		q.OpenSettings = func() { open.Set(false); p.OpenSettings() }
		menu = ui.Popup(ui.PopupProps{
			CSSClasses: class("menu"),
			Gap:        4,
			OnDismiss:  func() { open.Set(false) },
		},
			ui.ColumnWithProps(ui.StackProps{CSSClasses: class("navmenu")}, navigation(q)...),
		)
	}
	return ui.ButtonWithProps(ui.ButtonProps{
		Variant: ui.Outlined,
		Text:    "Menu",
		OnClick: func() { open.Set(!open.Get()) },
	},
		menu,
	)
}

// NewList is a button that turns into a text field.
func NewList(ctx ui.Context, p NavProps) ui.Node {
	editing := ui.UseState(ctx, "editing", false)
	name := ui.UseState(ctx, "name", "")
	stop := func() { editing.Set(false); name.Set("") }
	if !editing.Get() {
		return ui.ButtonWithProps(ui.ButtonProps{
			Variant:    ui.Ghost,
			CSSClasses: class("muted"),
			Text:       "+ New list",
			OnClick:    func() { editing.Set(true) },
		})
	}
	n := strings.TrimSpace(name.Get())
	_, free := p.Doc.Get().addList(n)
	return ui.BoxWithProps(ui.BoxProps{OnKeyDown: escape(stop)}, ui.TextField(ui.TextFieldProps{
		Value:       name.Get(),
		Placeholder: "Name of the list",
		OnChange:    name.Set,
		OnBlur:      stop,
		AutoFocus:   true,
		MaxLength:   24,
		Invalid:     n != "" && !free,
		OnSubmit: func() {
			if free {
				p.Doc.Change(func(d Tasks) Tasks { d, _ = d.addList(n); return d })
				stop()
				p.Navigate(View{List: n})
			}
		},
	}))
}

func escape(fn func()) func(*ui.KeyEvent) {
	return func(e *ui.KeyEvent) {
		if e.Key == ui.KeyEscape {
			fn()
			e.StopPropagation()
		}
	}
}

type TaskPageProps struct {
	Nav       NavProps
	Search    ui.State[string]
	Add, Find *ui.FocusHandle
}

// TaskPage shows the tasks of the current view.
func TaskPage(ctx ui.Context, p TaskPageProps) ui.Node {
	doc, view, today := p.Nav.Doc, p.Nav.View, day(time.Now())
	editing := ui.UseState(ctx, "editing", 0)
	showDone := ui.UseState(ctx, "show done", true)
	open, done := doc.Get().selectTasks(view, p.Search.Get(), today)

	row := func(t Task) ui.Node {
		if t.ID == editing.Get() {
			return ui.Keyed(t.ID, ui.ComponentWithProps(TaskEditor, TaskEditorProps{doc, t, today, func() { editing.Set(0) }}))
		}
		return ui.Keyed(t.ID, ui.ComponentWithProps(TaskRow, TaskRowProps{doc, t, today, view.List == "", func() { editing.Set(t.ID) }}))
	}
	var rows []ui.Node
	for _, t := range open {
		rows = append(rows, row(t))
	}
	if len(open) == 0 {
		title, hint := "All done", "Enjoy your day, or add something above."
		if p.Search.Get() != "" {
			title, hint = "Nothing found", "No open task contains these words."
		}
		rows = append(rows, ui.Keyed("empty", ui.ColumnWithProps(ui.StackProps{CSSClasses: class("empty")},
			label("heading", title),
			label("muted", hint),
		)))
	}
	if len(done) > 0 {
		text := "Show " + fmt.Sprint(len(done)) + " completed"
		if showDone.Get() {
			text = "Hide completed"
		}
		rows = append(rows, ui.Keyed("done", ui.RowWithProps(ui.StackProps{
			CSSClasses: class("wrap donebar"),
		},
			ui.ButtonWithProps(ui.ButtonProps{
				Variant: ui.Link,
				Text:    text,
				OnClick: func() { showDone.Set(!showDone.Get()) },
			}),
			ui.Spacer(),
			ui.ButtonWithProps(ui.ButtonProps{
				Variant: ui.Link,
				Text:    "Clear",
				OnClick: func() {
					gone := map[int]bool{}
					for _, t := range done {
						gone[t.ID] = true
					}
					doc.Change(func(d Tasks) Tasks { return d.without(func(t Task) bool { return gone[t.ID] }) })
					doc.Say(kit.Count(len(done), "task")+" deleted.", doc.Undo)
				},
			}),
		)))
		if showDone.Get() {
			for _, t := range done {
				rows = append(rows, row(t))
			}
		}
	}

	var deleteList ui.Node
	if view.List != "" {
		deleteList = ui.ButtonWithProps(ui.ButtonProps{
			Variant: ui.Ghost,
			Text:    "Delete list",
			OnClick: func() {
				doc.Change(func(d Tasks) Tasks { return d.removeList(view.List) })
				doc.Say("List \""+view.List+"\" deleted.", func() { doc.Undo(); p.Nav.Navigate(view) })
				p.Nav.Navigate(views[0])
			},
		})
	}
	total := len(open) + len(done)
	part := 0.0
	if total > 0 {
		part = float64(len(done)) / float64(total) * 100
	}
	return ui.ColumnWithProps(ui.StackProps{CSSClasses: class("main")},
		ui.ColumnWithProps(ui.StackProps{CSSClasses: class("header")},
			ui.RowWithProps(ui.StackProps{CSSClasses: class("wrap topbar")},
				ui.BoxWithProps(ui.BoxProps{CSSClasses: class("narrow-only")},
					ui.ComponentWithProps(NavMenu, p.Nav),
				),
				label("title", view.title()),
				ui.Spacer(),
				deleteList,
				ui.BoxWithProps(ui.BoxProps{
					CSSClasses: class("search"),
					OnKeyDown:  escape(func() { p.Search.Set("") }),
				},
					ui.TextField(ui.TextFieldProps{
						Value:       p.Search.Get(),
						Placeholder: "Search",
						OnChange:    p.Search.Set,
						Handle:      p.Find,
					}),
				),
			),
			ui.RowWithProps(ui.StackProps{CSSClasses: class("wrap")},
				label("muted small", fmt.Sprintf("%d open, %d completed", len(open), len(done))),
				ui.BoxWithProps(ui.BoxProps{CSSClasses: class("progress")},
					ui.BoxWithProps(ui.BoxProps{
						CSSClasses: class("bar"),
						Style:      ui.Style{Width: ui.Percent(part)},
					}),
				),
			),
			ui.ComponentWithProps(AddTask, AddTaskProps{doc, view, today, p.Add, func() { p.Search.Set("") }}),
		),
		ui.Keyed(view, ui.ScrollViewWithProps(ui.ScrollProps{
			CSSClasses: class("tasks"),
			Gap:        8,
		}, rows...)),
		doc.Notice(),
	)
}

type AddTaskProps struct {
	Doc    kit.Document[Tasks]
	View   View
	Today  time.Time
	Handle *ui.FocusHandle
	Added  func()
}

// AddTask enters new tasks. What the view selects is chosen already, so that a new task
// always appears in it.
func AddTask(ctx ui.Context, p AddTaskProps) ui.Node {
	title := ui.UseState(ctx, "title", "")
	priority := ui.UseState(ctx, "priority", "")
	due := ui.UseState(ctx, "due", "No date")
	ui.UseEffect(ctx, "view", func() func() {
		priority.Set("")
		due.Set("No date")
		switch p.View.Name {
		case "Important":
			priority.Set("high")
		case "Today":
			due.Set("Today")
		}
		return nil
	}, ui.On(p.View))

	text := strings.TrimSpace(title.Get())
	add := func() {
		if text == "" {
			return
		}
		p.Doc.Change(func(d Tasks) Tasks {
			list := p.View.List
			if list == "" && len(d.Lists) > 0 {
				list = d.Lists[0]
			}
			return d.add(Task{
				Title:    text,
				List:     list,
				Priority: priority.Get(),
				Due:      dueFrom(due.Get(), p.Today),
			})
		})
		title.Set("")
		p.Added()
	}
	return ui.RowWithProps(ui.StackProps{CSSClasses: class("add")},
		ui.TextField(ui.TextFieldProps{
			Value:       title.Get(),
			Placeholder: "Add a task and press Enter",
			OnChange:    title.Set,
			OnSubmit:    add,
			Handle:      p.Handle,
			AutoFocus:   true,
			MaxLength:   200,
			CSSClasses:  class("grow"),
		}),
		kit.Select(kit.SelectProps{
			Options: priorities,
			Value:   priority.Get(),
			OnPick:  priority.Set,
		}),
		kit.Select(kit.SelectProps{
			Options: dueOptions,
			Value:   due.Get(),
			OnPick:  due.Set,
		}),
		ui.ButtonWithProps(ui.ButtonProps{
			Text:     "Add",
			Disabled: text == "",
			OnClick:  add,
		}),
	)
}

type TaskRowProps struct {
	Doc      kit.Document[Tasks]
	Task     Task
	Today    time.Time
	ShowList bool
	Edit     func()
}

func TaskRow(ctx ui.Context, p TaskRowProps) ui.Node {
	t := p.Task
	names := "task card"
	if t.Done {
		names += " done"
	}
	badge := func(classes, s string) ui.Node {
		return ui.RowWithProps(ui.StackProps{CSSClasses: class("badge " + classes)},
			ui.Text(s),
		)
	}
	var priority, due, list ui.Node
	switch t.Priority {
	case "high":
		priority = badge("danger", "High")
	case "medium":
		priority = badge("warning", "Medium")
	}
	if !t.Due.IsZero() {
		s, late := dueLabel(t.Due, p.Today)
		if late && !t.Done {
			due = badge("danger", s)
		} else {
			due = badge("", s)
		}
	}
	if p.ShowList {
		list = label("muted small", t.List)
	}
	var meta ui.Node
	if list != nil || priority != nil || due != nil {
		meta = ui.RowWithProps(ui.StackProps{CSSClasses: class("meta")},
			list,
			priority,
			due,
		)
	}
	return ui.RowWithProps(ui.StackProps{CSSClasses: class(names)},
		ui.Checkbox(ui.CheckProps{
			Checked: t.Done,
			OnChange: func(v bool) {
				p.Doc.Change(func(d Tasks) Tasks { return d.with(t.ID, func(t *Task) { t.Done = v }) })
				if v {
					p.Doc.Say("Completed: "+t.Title, p.Doc.Undo)
				}
			},
		}),
		ui.ColumnWithProps(ui.StackProps{CSSClasses: class("body")},
			label("name", t.Title),
			meta,
		),
		ui.RowWithProps(ui.StackProps{CSSClasses: class("actions")},
			ui.ButtonWithProps(ui.ButtonProps{
				Variant: ui.Ghost,
				Text:    "Edit",
				OnClick: p.Edit,
			}),
			ui.ButtonWithProps(ui.ButtonProps{
				Variant: ui.Ghost,
				Text:    "Delete",
				OnClick: func() {
					p.Doc.Change(func(d Tasks) Tasks { return d.without(func(o Task) bool { return o.ID == t.ID }) })
					p.Doc.Say("Deleted: "+t.Title, p.Doc.Undo)
				},
			}),
		),
	)
}

type TaskEditorProps struct {
	Doc   kit.Document[Tasks]
	Task  Task
	Today time.Time
	Close func()
}

// TaskEditor takes the place of a row while the task is edited.
func TaskEditor(ctx ui.Context, p TaskEditorProps) ui.Node {
	draft := ui.UseState(ctx, "draft", p.Task)
	t := draft.Get()
	change := func(fn func(*Task)) { draft.Update(func(t Task) Task { fn(&t); return t }) }
	ok := strings.TrimSpace(t.Title) != ""
	save := func() {
		if !ok {
			return
		}
		t.Title = strings.TrimSpace(t.Title)
		if t != p.Task {
			p.Doc.Change(func(d Tasks) Tasks { return d.with(t.ID, func(o *Task) { *o = t }) })
		}
		p.Close()
	}
	options, due := dueOptions, "No date"
	if !t.Due.IsZero() {
		due, _ = dueLabel(t.Due, p.Today)
		if due != "Today" && due != "Tomorrow" {
			options = append(kit.OptionsOf(due), dueOptions...) // keeps the date
		}
	}
	return ui.BoxWithProps(ui.BoxProps{
		CSSClasses: class("card editor"),
		OnKeyDown:  escape(p.Close),
	},
		ui.TextField(ui.TextFieldProps{
			Value:       t.Title,
			OnChange:    func(s string) { change(func(t *Task) { t.Title = s }) },
			OnSubmit:    save,
			AutoFocus:   true,
			Invalid:     !ok,
			MaxLength:   200,
			Placeholder: "The title must not be empty",
		}),
		ui.RowWithProps(ui.StackProps{CSSClasses: class("wrap fields")},
			kit.Select(kit.SelectProps{
				Options: kit.OptionsOf(p.Doc.Get().Lists...),
				Value:   t.List,
				OnPick:  func(s string) { change(func(t *Task) { t.List = s }) },
			}),
			kit.Select(kit.SelectProps{
				Options: priorities,
				Value:   t.Priority,
				OnPick:  func(s string) { change(func(t *Task) { t.Priority = s }) },
			}),
			kit.Select(kit.SelectProps{
				Options: options,
				Value:   due,
				OnPick: func(s string) {
					if s != due {
						change(func(t *Task) { t.Due = dueFrom(s, p.Today) })
					}
				},
			}),
			ui.Spacer(),
			ui.ButtonWithProps(ui.ButtonProps{
				Variant: ui.Ghost,
				Text:    "Cancel",
				OnClick: p.Close,
			}),
			ui.ButtonWithProps(ui.ButtonProps{
				Text:     "Save",
				Disabled: !ok,
				OnClick:  save,
			}),
		),
	)
}

var options = kit.Options{
	Name:   "tasks",
	Title:  "Tasks",
	Width:  940,
	Height: 660,
	Styles: TasksStyles,
}

func main() {
	if err := kit.Main(options, App); err != nil {
		log.Fatal(err)
	}
}
