# 13. A board with cards

A planner with three columns. You move cards from one to the next with the mouse, throw them away, and put files from your computer on them.

<img src="../images/tutorials/board-drag.png" width="760" alt="Three columns with cards, one of which is on its way to another column">

You learn how [drag and drop](../drag-and-drop.md) works, and how to offer the same without a mouse. You should know [the first two tutorials](README.md).

- [Step 1: the project](#step-1-the-project)
- [Step 2: what is a card?](#step-2-what-is-a-card)
- [Step 3: columns](#step-3-columns)
- [Step 4: a trash can](#step-4-a-trash-can)
- [Step 5: files from your computer](#step-5-files-from-your-computer)
- [Step 6: without a mouse](#step-6-without-a-mouse)
- [Step 7: a test](#step-7-a-test)
- [If something does not work](#if-something-does-not-work)

## Step 1: the project

<!-- run -->
```sh
greg new Planner -template blank
cd Planner
```

```sh
greg dev
```

A window says hello. Leave it open: it changes with every step. In `main.go`, you can make it larger, for example `Width: 900, Height: 600`.

## Step 2: what is a card?

First the data, without any interface. Every card knows in which column it is:

<!-- file: board.go -->
```go
package main

import "slices"

// Card is something to do.
type Card struct {
	ID     int
	Title  string
	Column string
	Files  []string
}

// Board contains all cards. Those of a column are in their order.
type Board []Card

var columns = []string{"To do", "In progress", "Done"}

// In returns the cards of a column.
func (b Board) In(column string) (out []Card) {
	for _, c := range b {
		if c.Column == column {
			out = append(out, c)
		}
	}
	return out
}

// Without returns the board without a card.
func (b Board) Without(id int) Board {
	return slices.DeleteFunc(slices.Clone(b), func(c Card) bool { return c.ID == id })
}

// Put returns the board after moving a card into a column, or adding it there. at is the number of
// cards above it.
func (b Board) Put(c Card, column string, at int) Board {
	c.Column = column
	cards := slices.Insert(b.Without(c.ID).In(column), at, c)
	var out Board
	for _, name := range columns {
		if name == column {
			out = append(out, cards...)
		} else {
			out = append(out, b.Without(c.ID).In(name)...)
		}
	}
	return out
}
```

Nothing here changes a board. Each function returns a new one, because a [state](../components.md#state) must be replaced, not modified. That also makes it easy to go back later.

<!-- check: code -->

## Step 3: columns

A column shows its cards in a **`Sortable`**. That is a list whose items the user can drag:

<!-- file: app.go -->
```go
package main

import (
	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

func example() Board {
	return Board{
		{ID: 1, Title: "Drag this card into another column", Column: "To do"},
		{ID: 2, Title: "Write the invitation", Column: "To do"},
		{
			ID:     3,
			Title:  "Compare the offers of three hotels, and ask the first one for a better price",
			Column: "In progress",
		},
		{ID: 4, Title: "Choose a date", Column: "Done"},
	}
}

// App is the whole content of the window.
func App(ctx ui.Context) ui.Node {
	board := ui.UseState(ctx, "board", example())
	var all []ui.Node
	for _, name := range columns {
		all = append(all, ui.Keyed(
			name,
			ui.ComponentWith(Column, ColumnProps{Name: name, Board: board}),
		))
	}
	return ui.Column(ui.StackProps{CSSClasses: []string{"app"}, Grow: 1},
		ui.Row(ui.StackProps{CSSClasses: []string{"columns"}}, all...),
	)
}

// ColumnProps configures a Column.
type ColumnProps struct {
	Name  string
	Board ui.State[Board]
}

// Column shows the cards of one column.
func Column(ctx ui.Context, p ColumnProps) ui.Node {
	cards := p.Board.Get().In(p.Name)
	put := func(c Card, at int) { p.Board.Set(p.Board.Get().Put(c, p.Name, at)) }

	return ui.Box(ui.BoxProps{
		CSSClasses: []string{"lane"},
		Drop:       ui.Drop(func(dropped []Card, e *ui.DropEvent) { put(dropped[0], len(cards)) }), // into the free space
	},
		widgets.Heading(4, p.Name),
		ui.ScrollView(ui.ScrollProps{},
			widgets.Sortable(widgets.SortableProps[Card, int]{
				Items: cards,
				Key:   func(c Card) int { return c.ID },
				Item: func(c Card) ui.Node {
					return widgets.Card(widgets.CardProps{}, ui.Text(c.Title))
				},
				OnMove: func(from, to int) { put(cards[from], to) }, // within this column
				Drag:   true,                                        // cards can leave it
				OnDrop: func(e *ui.DropEvent, at int) { // and others can come
					put(e.Data.([]Card)[0], at)
				},
			}),
		),
	)
}
```

<!-- file: styles/app.scss -->
```scss
.app { padding: 20px; gap: 14px; }

.columns { flex: 1 1 0; gap: 14px; }

.lane {
  flex: 1 1 0;
  gap: 10px;
  padding: 12px;
  border-radius: 10px;
  background-color: var(--surface);
}
```

Try it. Drag a card up and down, and into another column. A line shows where it will go. Press Escape on the way, and nothing happens.

Let us go through the parts:

- **`OnMove`** is called when a card gets another place in *the same* column, with the old and the new index.
- **`Drag: true`** allows cards to leave the column.
- **`OnDrop`** is called when something arrives *from elsewhere*. `at` is its place. What arrives is always a slice, here with one card, because a [`List`](../widgets/collections.md#list) can send several rows at once. That is what `e.Data.([]Card)[0]` is for.
- **The `Drop` of the box** catches cards that are dropped below the last one. Without it, you would have to aim. The `Sortable` is inside of the box. The innermost place that accepts something gets it, so the two do not get in each other's way.

All three end in the same function, `put`. The card gets another `Column`, and disappears from the old one by itself, because both show parts of the same board.

<!-- shot: board-drag 760x420 hold=110,100,420,215 -->

<!-- check: code -->

## Step 4: a trash can

`ui.Drop` makes *any* box a place for cards. Its function says what type it takes: `[]Card`. Add this to the end of `app.go`:

<!-- given: type Card struct { ID int } -->
<!-- given: type Board []Card -->
<!-- given: func (b Board) Without(id int) Board { return b } -->

```go
// Trash deletes the cards that are dropped on it.
func Trash(ctx ui.Context, board ui.State[Board]) ui.Node {
	return ui.Box(ui.BoxProps{
		CSSClasses: []string{"trash"},
		Drop: ui.Drop(func(dropped []Card, e *ui.DropEvent) {
			board.Set(board.Get().Without(dropped[0].ID))
		}),
	}, ui.Text("Drop a card here to delete it"))
}
```

Show it below the columns, with `ui.ComponentWith(Trash, board)`. The complete file comes in the next step. And the look, at the end of `styles/app.scss`:

<!-- file: styles/app.scss -->
```scss
.app { padding: 20px; gap: 14px; }

.columns { flex: 1 1 0; gap: 14px; }

.lane {
  flex: 1 1 0;
  gap: 10px;
  padding: 12px;
  border-radius: 10px;
  background-color: var(--surface);
}

.trash {
  align-items: center;
  padding: 12px;
  border: 1px solid var(--border);
  border-radius: 10px;
  color: var(--muted-foreground);

  &:drop-ready { border-color: var(--danger); color: var(--danger-text, var(--danger)); }
  &:drop-over { background-color: var(--danger); color: var(--danger-foreground); }
}

.file { color: var(--muted-foreground); font-size: 0.86em; }
```

- **`:drop-ready`** applies while the user drags something that the box would accept. The trash can calls "over here!" as soon as you lift a card.
- **`:drop-over`** applies while it is above the box.

You do not have to write any of this for the columns. The themes highlight them already.

## Step 5: files from your computer

`ui.DropFiles` accepts files from the Finder, the Explorer, or whatever your file manager is. Here, each card takes them. This is the complete file:

<!-- file: app.go -->
```go
package main

import (
	"path/filepath"
	"slices"

	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

func example() Board {
	return Board{
		{ID: 1, Title: "Drag this card into another column", Column: "To do"},
		{ID: 2, Title: "Write the invitation", Column: "To do"},
		{
			ID:     3,
			Title:  "Compare the offers of three hotels, and ask the first one for a better price",
			Column: "In progress",
		},
		{ID: 4, Title: "Choose a date", Column: "Done"},
	}
}

// App is the whole content of the window.
func App(ctx ui.Context) ui.Node {
	board := ui.UseState(ctx, "board", example())
	var all []ui.Node
	for _, name := range columns {
		all = append(all, ui.Keyed(
			name,
			ui.ComponentWith(Column, ColumnProps{Name: name, Board: board}),
		))
	}
	return ui.Column(ui.StackProps{CSSClasses: []string{"app"}, Grow: 1},
		ui.Row(ui.StackProps{CSSClasses: []string{"columns"}}, all...),
		ui.ComponentWith(Trash, board),
	)
}

// ColumnProps configures a Column.
type ColumnProps struct {
	Name  string
	Board ui.State[Board]
}

// Column shows the cards of one column.
func Column(ctx ui.Context, p ColumnProps) ui.Node {
	cards := p.Board.Get().In(p.Name)
	put := func(c Card, at int) { p.Board.Set(p.Board.Get().Put(c, p.Name, at)) }

	return ui.Box(ui.BoxProps{
		CSSClasses: []string{"lane"},
		Drop:       ui.Drop(func(dropped []Card, e *ui.DropEvent) { put(dropped[0], len(cards)) }), // into the free space
	},
		widgets.Heading(4, p.Name),
		ui.ScrollView(ui.ScrollProps{},
			widgets.Sortable(widgets.SortableProps[Card, int]{
				Items: cards,
				Key:   func(c Card) int { return c.ID },
				Item: func(c Card) ui.Node {
					return ui.ComponentWith(
						CardView,
						CardProps{Card: c, Board: p.Board},
					)
				},
				OnMove: func(from, to int) { put(cards[from], to) },                   // within this column
				Drag:   true,                                                          // cards can leave it
				OnDrop: func(e *ui.DropEvent, at int) { put(e.Data.([]Card)[0], at) }, // and others can come
			}),
		),
	)
}

// CardProps configures a CardView.
type CardProps struct {
	Card  Card
	Board ui.State[Board]
}

// CardView shows a card with its files.
func CardView(ctx ui.Context, p CardProps) ui.Node {
	attach := func(paths []string, e *ui.DropEvent) {
		next := slices.Clone(p.Board.Get())
		for i := range next {
			if next[i].ID == p.Card.ID {
				next[i].Files = append(slices.Clone(next[i].Files), paths...)
			}
		}
		p.Board.Set(next)
	}

	children := []ui.Node{ui.Text(p.Card.Title)}
	for _, path := range p.Card.Files {
		children = append(children, ui.TextWith(ui.TextProps{
			CSSClasses: []string{"file"},
		},
			filepath.Base(path),
		))
	}

	// A menu for everybody who does not use the mouse for dragging.
	var menu []widgets.MenuItem
	for _, name := range columns {
		menu = append(menu, widgets.MenuItem{Command: widgets.Command{
			Label:    "Move to " + name,
			Disabled: name == p.Card.Column,
			Run:      func() { p.Board.Set(p.Board.Get().Put(p.Card, name, 0)) },
		}})
	}
	return widgets.ContextMenu(menu,
		ui.Box(ui.BoxProps{Drop: ui.DropFiles(attach)},
			widgets.Card(widgets.CardProps{}, children...),
		),
	)
}

// Trash deletes the cards that are dropped on it.
func Trash(ctx ui.Context, board ui.State[Board]) ui.Node {
	return ui.Box(ui.BoxProps{
		CSSClasses: []string{"trash"},
		Drop: ui.Drop(func(dropped []Card, e *ui.DropEvent) {
			board.Set(board.Get().Without(dropped[0].ID))
		}),
	}, ui.Text("Drop a card here to delete it"))
}
```

Take a file from your desktop, move it over a card, and let go. Its name appears on the card. `paths` contains the full paths, so you could also open or copy the files.

Cards on their way ignore each other: they are not files. And files ignore the columns, which only take cards. That is because of the types, and you did not have to do anything for it.

<!-- check: code -->

## Step 6: without a mouse

Some people cannot use a mouse, and dragging on a touchpad is no fun. So everything should have a second way:

- **The order:** press Tab until a card is framed, and then **Alt with ↑ or ↓**. `Sortable` has this built in.
- **The column:** a right click on a card opens the menu that is already in the code above, with *Move to …*.

This costs a few lines, and many people will be grateful.

## Step 7: a test

The backend for tests can drag, too. `DragTo` moves one text to another, and `DropFiles` plays the file manager:

<!-- file: app_test.go -->
```go
package main

import (
	"strings"
	"testing"

	"github.com/mcisback/go-react-gui/backend/headless"
	"github.com/mcisback/go-react-gui/ui"

	"planner/styles"
)

func TestBoard(t *testing.T) {
	b := headless.New(func(w *headless.Window) {
		w.DragTo("Write the invitation", "Choose a date")
		if a, b := w.Find("Write the invitation"), w.Find("Choose a date"); a.X != b.X {
			t.Errorf("not in the same column: %v and %v", a, b)
		}

		card := w.Find("Write the invitation")
		w.DropFiles(card.X, card.Y, "/home/ada/guests.txt")
		if !strings.Contains(w.Text(), "guests.txt") {
			t.Error("the file is missing")
		}

		w.DragTo("Write the invitation", "Drop a card here to delete it")
		if strings.Contains(w.Text(), "Write the invitation") {
			t.Error("the card is still there")
		}
	})
	if err := ui.Run(ui.WindowOptions{Backend: b, Width: 900, Theme: styles.Theme},
		App,
	); err != nil {
		t.Fatal(err)
	}
}
```

```sh
greg test
```

<!-- check -->

## If something does not work

- **A card cannot be dragged.** Is `Drag: true` set? Without it, cards stay in their column. Without `OnMove`, too, they do not move at all.
- **A place does not take the card.** The type must fit exactly. A `Sortable` sends `[]Card`, so `ui.Drop(func(c Card, …) …)` never gets anything.
- **`panic: interface conversion`** in `OnDrop` means that something else than `[]Card` arrived. That only happens if you have set `Accept`.
- **A file does not arrive.** It has to be let go on a card, not next to it.

More is in [Drag and drop](../drag-and-drop.md).

## Ideas to continue

- Save the board to a file, as in the [to-do list](03-todo-list.md#step-7-save).
- Add a field for new cards below each column.
- Let the user undo deleting a card, with a [message](../widgets/overlays.md#toaster-and-usetoasts).
- A version with all of this is in [`examples/board`](../../examples/board/main.go).

Next: [Keep it tidy](14-controllers.md), with the logic in files of its own.
