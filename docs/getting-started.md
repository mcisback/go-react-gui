# Getting started without greg

This page builds a shopping list: a text field, a list that scrolls, a stylesheet and a test.
The result is in [`examples/shopping`](../examples/shopping).

![The finished application](images/shopping.png)

- [Installation](#installation)
- [A first window](#a-first-window)
- [State](#state)
- [Components and lists](#components-and-lists)
- [Entering text](#entering-text)
- [An effect](#an-effect)
- [A stylesheet](#a-stylesheet)
- [A test](#a-test)
- [Building the application](#building-the-application)

## Installation

**In a hurry?** `greg new Shopping` creates an application that runs. See [greg](greg.md). This tutorial builds one
by hand instead, to show how everything fits together.

You need Go 1.25 or newer, and no C compiler.

```sh
mkdir shopping && cd shopping
go mod init shopping
go get github.com/mcisback/go-react-gui/ui
```

Mind the `/ui` at the end: that is the package you import, and Go also gets what it needs.

Windows and macOS need nothing else. Linux needs the graphics libraries that every desktop
installation has. On a minimal Debian or Ubuntu, install these:

```sh
sudo apt-get install libgl1 libegl1 libx11-6 libxcursor1 libxext6 libxi6 libxinerama1 libxrandr2 libxrender1 \
  libwayland-client0 libwayland-cursor0 libwayland-egl1 libxkbcommon0 libdecor-0-0
```

## A first window

Create `main.go`:

```go
package main

import (
	"log"

	"github.com/mcisback/go-react-gui/ui"
)

func App(ctx ui.Context) ui.Node {
	return ui.ColumnWithProps(ui.StackProps{Gap: 16, Padding: 24},
		ui.Text("Shopping"),
	)
}

func main() {
	if err := ui.Run(ui.WindowOptions{Title: "Shopping", Width: 420, Height: 480},
		App,
	); err != nil {
		log.Fatal(err)
	}
}
```

```sh
go run .
```

`App` is a *component*: a function that describes what is on screen. It returns a `ui.Node`, a
light value that you can store, pass on and put into slices. `ui.Run` opens the window and
returns when it is closed. Call it from `main`, not from another goroutine, because many
systems require that.

> Run the folder (`go run .`), not a single file. `go run main.go` ignores all other files of
> the package, which you will have soon.

## State

A component is evaluated again when its state changes. State lives in a *hook*, which has a
name that is unique within the component:

```go
type Item struct {
	ID   int
	Name string
	Done bool
}

func App(ctx ui.Context) ui.Node {
	items := ui.UseState(ctx, "items", []Item{
		{ID: 1, Name: "Coffee"},
		{ID: 2, Name: "Bread"},
	})

	var rows []ui.Node
	for _, item := range items.Get() {
		rows = append(rows, ui.Text(item.Name))
	}
	return ui.ColumnWithProps(ui.StackProps{Gap: 16, Padding: 24}, rows...)
}
```

There is no template language: loops and conditions are Go.

Replace slices and maps instead of changing them in place. The framework, and other
goroutines, may still be reading the old one.

## Components and lists

A row gets a component of its own. What it needs, it receives as *props*, a struct of your own.
What happens in it, it reports through functions:

```go
type ItemRowProps struct {
	Item     Item
	OnToggle func(done bool)
	OnRemove func()
}

func ItemRow(ctx ui.Context, p ItemRowProps) ui.Node {
	classes := []string{"item"}
	if p.Item.Done {
		classes = append(classes, "done")
	}

	checkbox := ui.Checkbox(ui.CheckProps{
		Label:    p.Item.Name,
		Checked:  p.Item.Done,
		OnChange: p.OnToggle,
	})
	deleteButton := ui.ButtonWithProps(ui.ButtonProps{
		Variant: ui.Ghost,
		Text:    "Remove",
		OnClick: p.OnRemove,
	})

	return ui.RowWithProps(ui.StackProps{CSSClasses: classes},
		checkbox,
		ui.Spacer(),
		deleteButton,
	)
}
```

Controls such as `Checkbox` do not change by themselves. They tell what the user wants, and show
what you pass as `Checked`. That way there is only one truth: your state.

In `App`, place the component with `ComponentWithProps`, and give each row a key:

```go
func App(ctx ui.Context) ui.Node {
	items := ui.UseState(ctx, "items", []Item{
		{ID: 1, Name: "Coffee"},
		{ID: 2, Name: "Bread"},
	})

	var rows []ui.Node
	for _, item := range items.Get() {
		rows = append(rows, ui.Keyed(item.ID, ui.ComponentWithProps(ItemRow, ItemRowProps{
			Item: item,
			OnToggle: func(done bool) {
				items.Update(func(old []Item) []Item {
					next := make([]Item, len(old))
					for i, o := range old {
						if o.ID == item.ID {
							o.Done = done
						}
						next[i] = o
					}
					return next
				})
			},
			OnRemove: func() {
				items.Update(func(old []Item) []Item {
					var next []Item
					for _, o := range old {
						if o.ID != item.ID {
							next = append(next, o)
						}
					}
					return next
				})
			},
		})))
	}

	list := ui.ScrollViewWithProps(ui.ScrollProps{Gap: 4}, rows...)

	return ui.ColumnWithProps(ui.StackProps{Grow: 1, Gap: 14, Padding: 24},
		list,
	)
}
```

- `ui.Keyed` ties the state of a row to the item instead of its position. Without it, removing
  the first row would hand its state to the second one.
- `Update` receives the current value. Prefer it to `Set` whenever the new value depends on the
  old one.
- `ScrollView` takes the space that is left, so the column around it must have a height:
  `Grow: 1` makes it fill the window.

## Entering text

A `TextField` works like the checkbox: it shows `Value` and reports changes.

<!-- given: var items ui.State[[]Item] -->

```go
name := ui.UseState(ctx, "name", "")
nextID := ui.UseRef(ctx, "next id", 3)

add := func() {
	text := strings.TrimSpace(name.Get())
	if text == "" {
		return
	}
	item := Item{ID: nextID.Current, Name: text}
	nextID.Current++
	items.Update(func(old []Item) []Item {
		return append(old[:len(old):len(old)], item) // copies instead of changing the old slice
	})
	name.Set("")
}

input := ui.RowWithProps(ui.StackProps{Gap: 8},
	ui.TextField(ui.TextFieldProps{
		Value:       name.Get(),
		OnChange:    name.Set,
		OnSubmit:    add,
		Placeholder: "What do you need?",
		AutoFocus:   true,
		Style:       ui.Style{Grow: 1},
	}),
	ui.Button("Add", add),
)
```

Put `input` above the `ScrollView`. `UseRef` holds a value that has no influence on what is
visible, so changing it does not evaluate anything.

`name.Get()` inside `add` returns the latest value, even if the function was created earlier.
If you know React: there are no stale closures over state here.

## An effect

Whatever is not a description of the interface belongs into an event handler or an *effect*.
This one keeps the title up to date:

<!-- given: var open int -->

```go
window := ui.UseWindow(ctx)

ui.UseEffect(ctx, "title", func() func() {
	window.SetTitle(fmt.Sprintf("Shopping (%d)", open))
	return nil // or a function that cleans up
}, ui.On(open))
```

It runs after the first evaluation and whenever `open`, the number of open items, changes.

## A stylesheet

Create `shopping.scss`:

```scss
.shopping { gap: 14px; padding: 24px; }

.item {
  align-items: center;
  padding: 2px 4px 2px 10px;
  border-radius: var(--radius);
  transition: background-color 120ms ease;

  &:hover { background-color: var(--surface); }
  &.done { opacity: 0.5; }
}
```

Stylesheets are compiled by the tool [greg](greg.md). Add it to your module once, then run it:

```sh
go get -tool github.com/mcisback/go-react-gui/greg
go tool greg styles build
```

This writes `shopping_styles.go` with the variable `ShoppingStyles`. Commit it, like any
generated code. Add it to a theme:

<!-- given: var ShoppingStyles *ui.Stylesheet -->

```go
var theme = themes.Default().Extend(ShoppingStyles)

func main() {
	if err := ui.Run(ui.WindowOptions{
		Title:  "Shopping",
		Width:  420,
		Height: 480,
		Theme:  theme,
	},
		App,
	); err != nil {
		log.Fatal(err)
	}
}
```

Give the outer column the class, instead of the gap and padding written in Go:

<!-- given: var children []ui.Node -->

```go
return ui.ColumnWithProps(ui.StackProps{
	CSSClasses: []string{"shopping"},
	Grow:       1,
}, children...)
```

Try another theme: replace `themes.Default()` with `themes.Windows11()` or `themes.Bulma()`. The
stylesheet uses *tokens* such as `var(--surface)`, so it fits all of them, in light and dark mode.

While you work, start the application with `go tool greg dev`. It compiles the stylesheet after every change,
and starts the application again.

## A test

The headless backend runs the whole application without a window, in milliseconds. Put this into
`main_test.go`:

```go
package main

import (
	"testing"

	"github.com/mcisback/go-react-gui/backend/headless"
	"github.com/mcisback/go-react-gui/ui"
)

func TestAdd(t *testing.T) {
	b := headless.New(func(w *headless.Window) {
		w.Type("Milk")
		w.Press(ui.KeyEnter, 0)
		w.Find("Milk") // panics if it is not on screen
	})
	if err := ui.Run(ui.WindowOptions{Backend: b}, App); err != nil {
		t.Fatal(err)
	}
}
```

## Building the application

```sh
go build -ldflags "-s -w" -o shopping .
```

The result is a single file that contains the fonts and styles. Cross-compiling works as usual:

```sh
GOOS=windows GOARCH=amd64 go build -ldflags "-s -w -H=windowsgui" -o shopping.exe .
GOOS=darwin GOARCH=arm64 go build -o shopping-mac .
```

`-H=windowsgui` prevents Windows from opening a console next to the application.

For an application with an icon that can be installed, such as `Shopping.app`, there is a tool:

```sh
go tool greg package -name "Shopping"
```

See [Icon and packaging](packaging.md).

When you give the application to others, include [the licenses](../THIRD_PARTY_LICENSES.md) of the
software that it contains.

## What next?

- [Components, state and effects](components.md) explains the rules behind this page.
- The [tutorials](tutorials/README.md) build larger applications, with greg.
- The [widget guide](widgets/README.md) shows what there is, with pictures.
- [`examples/tasks`](../examples/tasks) and [`examples/budget`](../examples/budget) are complete
  applications with undo, saved data and a choice of themes.
