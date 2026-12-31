# Drag and drop

The user grabs something with the mouse and lets it go somewhere else: a card on a board, a row of a table, a file from the desktop.

- [The shortest example](#the-shortest-example)
- [What do you want to build?](#what-do-you-want-to-build)
- [Which data goes where](#which-data-goes-where)
- [Move or copy](#move-or-copy)
- [What the user sees](#what-the-user-sees)
- [Where exactly it was dropped](#where-exactly-it-was-dropped)
- [Files from other applications](#files-from-other-applications)
- [Between two windows](#between-two-windows)
- [Without a mouse](#without-a-mouse)
- [Testing](#testing)
- [What does not work](#what-does-not-work)

**You want to try it first?** `go run github.com/mcisback/go-react-gui/examples/board@latest` starts a board with cards. The [tutorial](tutorials/13-board.md) builds one, step by step.

## The shortest example

A box with `Drag` can be dragged, and a box with `Drop` takes it:

<!-- show: drag-and-drop 420x110 hold=45,48,300,72 -->
<img src="images/widgets/drag-and-drop.png" width="420" alt="A word on its way to a box that is highlighted">

```go
basket := ui.UseState(ctx, "basket", "empty")
look := ui.Style{
	Padding:      ui.InsetsXY(16, 10),
	Background:   ui.Hex("#e0e7ff"),
	TextColor:    ui.Hex("#1e1b4b"),
	BorderRadius: 8,
}
return ui.RowWithProps(ui.StackProps{Gap: 80, Padding: 20},
	ui.BoxWithProps(ui.BoxProps{Style: look, Drag: ui.Drag("Apple")},
		ui.Text("Apple"),
	),
	ui.BoxWithProps(ui.BoxProps{
		Style: look,
		Drop: ui.Drop(func(fruit string, e *ui.DropEvent) {
			basket.Set(fruit)
		}),
	}, ui.Text("Basket: "+basket.Get())),
)
```

That is all. The rest happens by itself:

- Dragging begins when the button is held and the mouse has moved a little. Before that, it is a click, so buttons and `OnClick` still work.
- A picture of the box follows the pointer, and the box that would take it is highlighted.
- Near the edge of something that scrolls, the content moves. The wheel works, too.
- Escape, or the other mouse button, cancels.

## What do you want to build?

| | |
| --- | --- |
| change the order of a list | [`List`](widgets/collections.md#list) with `OnMove` |
| move rows from one list to another | [`List`](widgets/collections.md#rows-that-the-user-drags) with `Drag`, `OnDrop` and `OnTaken` |
| a board with cards, or anything whose items differ in size | [`Sortable`](widgets/collections.md#sortable) |
| sort things into folders | [`Tree`](widgets/collections.md#a-tree-that-the-user-can-change) with `OnMove` |
| rows of a table | [`DataGrid`](widgets/collections.md#datagrid) with the same properties as `List` |
| an area for files from the computer | [`FileDrop`](widgets/files.md#filedrop) |
| files anywhere in the window | [`ui.DropFiles`](#files-from-other-applications) around everything |
| something else, such as a trash can | `ui.Drag` and `ui.Drop`, as above |

All of them fit together: a row of a `List` can be dropped on a `Tree`, or on a box of your own.

To change the *size* or *position* of something with the mouse, such as a slider or a line between two areas, you do not need any of this. See [Pointer](input.md#pointer).

## Which data goes where

`ui.Drag` takes any value. `ui.Drop` accepts what has the type of its function, and nothing else. So use types of your own:

```go
type Task struct {
	ID    int
	Title string
}

func Card(ctx ui.Context, t Task) ui.Node {
	return ui.BoxWithProps(ui.BoxProps{Drag: ui.Drag(t)}, ui.Text(t.Title))
}

type TrashProps struct{ OnDelete func(id int) }

func Trash(ctx ui.Context, p TrashProps) ui.Node {
	return ui.BoxWithProps(ui.BoxProps{Drop: ui.Drop(func(t Task, e *ui.DropEvent) { p.OnDelete(t.ID) })},
		ui.Text("Trash"),
	)
}
```

`List`, `DataGrid` and `Sortable` always send a slice, because the user can select several rows: `ui.Drop(func(tasks []Task, e *ui.DropEvent) { … })`. A `Tree` sends its keys.

If boxes with `Drop` are inside of each other, the innermost one that accepts the data gets it.

**To decide yourself,** write a `ui.DropTarget` instead:

```go
full := false
return ui.BoxWithProps(ui.BoxProps{Drop: &ui.DropTarget{
	Accept: func(e *ui.DropEvent) bool { return ui.Accepts[Task](e) && !full }, // is asked often, so it has to be fast
	OnDrop: func(e *ui.DropEvent) { log.Print("got ", e.Data.(Task).Title) },
}}, ui.Text("At most five"))
```

And a `ui.DragSource` says what is dragged only when that begins, for example what is selected then. If `Data` returns `nil`, nothing is dragged:

```go
selected := []Task{}
return ui.BoxWithProps(ui.BoxProps{Drag: &ui.DragSource{Data: func() any {
	if len(selected) == 0 {
		return nil
	}
	return selected
}}}, ui.Text("Drag the selected ones"))
```

Boxes inside that follow the pointer themselves keep it: moving a slider on a card moves the slider, not the card. For your own controls, that means a box with `OnPointerMove`, or one
that calls `StopPropagation` in `OnPointerDown`.

## Move or copy

The place where something is dropped adds it. **The place where it came from removes it,** in `OnEnd`:

```go
func Shelf(ctx ui.Context, books ui.State[[]string]) ui.Node {
	var children []ui.Node
	for _, title := range books.Get() {
		source := ui.Drag(title)
		source.OnEnd = func(r ui.DropResult) {
			if r == ui.DropMoved {
				books.Set(slices.DeleteFunc(slices.Clone(books.Get()), func(s string) bool { return s == title }))
			}
		}
		children = append(children, ui.Keyed(title, ui.BoxWithProps(ui.BoxProps{Drag: source},
			ui.Text(title),
		)))
	}
	return ui.ColumnWithProps(ui.StackProps{Gap: 4}, children...)
}
```

| Result | |
| --- | --- |
| `ui.DropMoved` | it is somewhere else now |
| `ui.DropCopied` | the user held Ctrl, or Option on macOS, and wants to have it twice. In `OnDrop`, `e.Copy` says the same |
| `ui.DropCanceled` | nothing accepted it, or the user pressed Escape |

If both places show parts of the same data, only `OnDrop` is necessary: change the column of the card, and it appears in the other one.

## What the user sees

Three conditions in [stylesheets](styling.md#selectors) describe what is going on:

```scss
.card:dragging { opacity: 0.4; }            // the box that is being dragged
.trash:drop-ready { border-color: var(--danger); } // something is dragged that it would accept
.trash:drop-over { background-color: var(--danger); } // and it is over the box now
```

The themes have rules for the first and the last one, so you do not have to do anything.

**Something else at the pointer.** `Preview` returns what follows the pointer instead of a picture of the box. In stylesheets it is a `dragpreview`:

```go
source := ui.Drag([]Task{{1, "Write"}, {2, "Test"}})
source.Preview = func() ui.Node { return ui.Text("2 tasks") }
return ui.BoxWithProps(ui.BoxProps{Drag: source}, ui.Text("Drag both"))
```

If it returns `nil`, nothing follows the pointer.

## Where exactly it was dropped

`e.X` and `e.Y` are the position in the box, and `e.Width` and `e.Height` its size. `e.Children()` returns where the elements inside are, to find out between which of them the pointer is.

`OnOver` is called for each movement, and `OnLeave` when it is over: because the pointer went away, or because it was dropped. Together, they show what will happen:

```go
func Timeline(ctx ui.Context) ui.Node {
	at := ui.UseState(ctx, "at", -1.0) // where the line is; -1 means nowhere
	day := func(e *ui.DropEvent) int { return int(e.X / e.Width * 7) }
	var line ui.Node
	if at.Get() >= 0 {
		line = ui.BoxWithProps(ui.BoxProps{
			Style: ui.Style{
				Absolute:   true,
				Left:       ui.Px(at.Get()),
				Top:        ui.Px(0),
				Bottom:     ui.Px(0),
				Width:      ui.Px(2),
				Background: ui.Hex("#2563eb"),
			},
		})
	}
	return ui.BoxWithProps(ui.BoxProps{
		Style: ui.Style{Height: ui.Px(60)},
		Drop: &ui.DropTarget{
			Accept:  ui.Accepts[Task],
			OnOver:  func(e *ui.DropEvent) { at.Set(float64(day(e)) * e.Width / 7) },
			OnLeave: func() { at.Set(-1) },
			OnDrop:  func(e *ui.DropEvent) { log.Print(e.Data.(Task).Title, " on day ", day(e)) },
		},
	}, line)
}
```

In a list that scrolls, `ScrollHandle.ContentAt(e.WindowX, e.WindowY)` returns the position in the whole content. `List`, `Tree`, `DataGrid` and `Sortable` do all of this for you.

## Files from other applications

The user drags files from the Finder, the Explorer or another file manager into your window:

<!-- given: var content ui.Node -->

```go
return ui.BoxWithProps(ui.BoxProps{
	Style: ui.Style{Grow: 1},
	Drop: ui.DropFiles(func(paths []string, e *ui.DropEvent) {
		for _, p := range paths {
			log.Print("open ", p)
		}
	}),
}, content)
```

Around the whole content, as here, the window accepts files everywhere. For an area that says so, with a button for those who prefer to choose, there is [`FileDrop`](widgets/files.md#filedrop).

- You get the full paths, also of folders. The files stay where they are.
- Reading them can take a while. Do it [on a goroutine](components.md#goroutines).
- While the user is still moving, the names are not known yet: `e.External` is set, and `e.Files` is empty until the drop.
- With `Accept: ui.AcceptsFiles`, a `List`, `Tree` or `DataGrid` takes files in `OnDrop`, too.

## Between two windows

Dragging from a [`SubWindow`](windows.md) to the main window works like within one, without anything to do. On Linux, that needs X11, because Wayland does not tell applications where their windows are.

## Without a mouse

Not everybody can use a mouse, and dragging is hard on a touchpad. **Offer another way for everything that can be dragged:**

- `List`, `Tree` and `Sortable` with `OnMove` have one: Alt with the arrow keys.
- For other places, add entries to a menu, such as *Move to …*. The [example](../examples/board/main.go) does that for its cards.
- `FileDrop` opens a dialog with Enter or a click.

## Testing

The [backend for tests](testing.md) can drag, and drop files:

<!-- given: var w *headless.Window -->

```go
w.DragTo("Write", "Done") // from one text to another
w.Drag(40, 100, 300, 180) // from one position to another
w.DropFiles(200, 150, "/home/ada/report.pdf")
```

To look at something in the middle, use the single steps: `w.Move`, `w.Button(true)`, `w.Move`, and `w.Button(false)` at the end.

## What does not work

- Dragging something **out of** your application, for example a file to the desktop.
- Dropping text or pictures from other applications. Only files arrive.
- While files are dragged over your window, the pointer always shows that they can be dropped, even where nothing accepts them. The system does not let applications change that.
- With the [backend](windows.md#choosing-a-backend) Ebitengine, the window learns about files only when they are dropped. So nothing is highlighted before.
