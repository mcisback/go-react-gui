# Lists, trees and tables

- [List](#list) · [Tree](#tree) · [DataGrid](#datagrid) · [ColumnMenu](#columnmenu) · [Sortable](#sortable)
- [Selections](#selections) · [Keys](#keys)

They only evaluate the rows that are visible, so their length hardly matters. All of them need a **height**, like a
[`ScrollView`](containers.md#scrollview): they fill the free space of the column around them, or get one with `Style`.

For a few rows without selection, no special component is necessary: make a `Column` with a child for each row, and give each a
[key](../components.md#conditions-lists-and-identity).

## List

<!-- show: list 340x200 -->
<img src="../images/widgets/list.png" width="340" alt="Five rows, the second one selected">

```go
tasks := ui.UseState(ctx, "tasks", []string{"Write", "Test", "Document", "Release", "Celebrate"})
selected := ui.UseState(ctx, "selected", widgets.NewSelection("Test"))
return widgets.List(widgets.ListProps[string, string]{
	Items:     tasks.Get(),
	Key:       func(s string) string { return s }, // what identifies a row
	Row:       func(s string) ui.Node { return ui.Text(s) },
	Mode:      widgets.SelectOne,
	Selection: selected.Bind(),
	OnOpen:    func(s string) { log.Print("open ", s) }, // Enter or a double click
	OnMove:    func(from, to int) { tasks.Set(widgets.Move(tasks.Get(), from, to)) },
	Style:     ui.Style{Height: ui.Px(170)},
})
```

`OnMove` lets the user change the order by dragging, or with Alt and the arrow keys. If several rows are selected, they move together, and it is called for each of them. `RowHeight` is the height of all rows. `Menu` adds a context menu,
`Loading` shows that data is on its way, and `Empty` replaces the empty list.

### Rows that the user drags

To other lists, or anywhere else:

<!-- show: list-drag 420x200 hold=80,72,330,85 -->
<img src="../images/widgets/list-drag.png" width="420" alt="A row on its way to another list, in which a line shows the place">

```go
open, done := ui.UseState(ctx, "open", []string{"Write", "Test", "Document"}), ui.UseState(ctx, "done", []string{"Plan", "Design"})
list := func(tasks ui.State[[]string]) ui.Node {
	return widgets.List(widgets.ListProps[string, string]{
		Items:  tasks.Get(),
		Key:    func(s string) string { return s },
		Row:    func(s string) ui.Node { return ui.Text(s) },
		Mode:   widgets.SelectMany,
		OnMove: func(from, to int) { tasks.Set(widgets.Move(tasks.Get(), from, to)) }, // within the list
		Drag:   true,                                                                  // rows can go elsewhere
		OnTaken: func(items []string) { // they are somewhere else now
			tasks.Set(slices.DeleteFunc(slices.Clone(tasks.Get()), func(s string) bool { return slices.Contains(items, s) }))
		},
		OnDrop: func(e *ui.DropEvent, at int) { // rows from elsewhere
			tasks.Set(slices.Insert(slices.Clone(tasks.Get()), at, e.Data.([]string)...))
		},
	})
}
return ui.Row(ui.StackProps{Gap: 16, Grow: 1}, list(open), list(done))
```

| Property | |
| --- | --- |
| `Drag` | rows can be dragged to other places. What arrives there is a slice of items: all selected ones, or the one under the pointer |
| `OnTaken` | another place has taken them, so remove them here. It is not called if the user held Ctrl (Option on macOS) for a copy |
| `OnDrop` | something from elsewhere was dropped, and `at` is where it belongs |
| `Accept` | what `OnDrop` takes. Without it, that is the same kind of slice, so rows of other lists. For files: `ui.AcceptsFiles` |
| `RowDrop` | makes single rows accept something, such as a row that stands for a folder |

[Drag and drop](../drag-and-drop.md) explains how all of it works together.

All options: [`List`](../reference/widgets.md#list).

## Tree

A tree knows its entries only by their keys, such as paths or numbers. You say which children an entry has:

<!-- show: tree 320x230 -->
<img src="../images/widgets/tree.png" width="320" alt="Folders and files">

```go
children := map[string][]string{
	"src":    {"src/ui", "src/main.go"},
	"src/ui": {"src/ui/box.go", "src/ui/text.go"},
	"docs":   {"docs/guide.md"},
}
return widgets.Tree(widgets.TreeProps[string]{
	Roots:    []string{"src", "docs", "go.mod"},
	Children: func(path string) []string { return children[path] },
	Label:    func(path string) string { return path[strings.LastIndex(path, "/")+1:] },
	Icon: func(path string, open bool) *icons.Icon {
		if children[path] == nil {
			return icons.File
		}
		return icons.Folder
	},
	Default: []string{"src", "src/ui"}, // open at the beginning
	Mode:    widgets.SelectOne,
	Style:   ui.Style{Height: ui.Px(200)},
})
```

- `Children` is only called for open entries, but often. It must be fast. Read slow data on a [goroutine](../components.md#goroutines), and
  keep it in a state.
- `Branch` says whether an entry has children, without looking for them.
- `Checks` adds check marks, and `Row` replaces the label and icon by anything else.

### A tree that the user can change

With `OnMove`, nodes can be dragged to another place. While the user waits on a closed node, it opens.

<!-- show: tree-drag 320x230 hold=80,149,120,37 -->
<img src="../images/widgets/tree-drag.png" width="320" alt="An entry on its way into another one, which is highlighted">

```go
func Documents(ctx ui.Context) ui.Node {
	// What is inside of what. The roots are inside of "".
	inside := ui.UseState(ctx, "inside", map[string][]string{
		"":         {"Letters", "Invoices", "Ideas"},
		"Letters":  {"To Ada", "To Alan"},
		"Invoices": {"January"},
	})
	return widgets.Tree(widgets.TreeProps[string]{
		Roots:    inside.Get()[""],
		Children: func(name string) []string { return inside.Get()[name] },
		Label:    func(name string) string { return name },
		Default:  []string{"Letters", "Invoices"},
		OnMove: func(names []string, to widgets.TreePlace[string]) {
			next := map[string][]string{}
			for parent, list := range inside.Get() { // take them out …
				next[parent] = slices.DeleteFunc(slices.Clone(list), func(s string) bool { return slices.Contains(names, s) })
			}
			next[to.Parent] = slices.Insert(next[to.Parent], to.Index, names...) // … and put them in
			inside.Set(next)
		},
		Style: ui.Style{Height: ui.Px(200)},
	})
}
```

`to` says where: `Parent` is the node around the place, or empty at the top (`to.Top`), and `Index` the position there, counted without the nodes that move. `to.Into` tells that the user pointed at the node itself.

| Property | |
| --- | --- |
| `CanMove` | which places are possible. Without it, nodes go between all others, and into those that have children. A node never goes into itself |
| `Drag`, `OnTaken` | nodes can be dragged to other places; what arrives there is a slice of keys |
| `OnDrop`, `Accept` | something from elsewhere, such as a row of a list, was dropped at a place in the tree |

For example, a tree of folders whose order is alphabetical accepts things only *into* folders: `CanMove: func(keys []string, to widgets.TreePlace[string]) bool { return to.Into && isFolder(to.Parent) }`.

All options: [`Tree`](../reference/widgets.md#tree), [`TreePlace`](../reference/widgets.md#treeplace).

## DataGrid

A table that sorts, filters, selects and edits.

<!-- given: func rename(id int, name string) {} -->
<!-- given: type Person struct { ID int; Name string; Age int; City string } -->
<!-- given: var people = []Person{{1, "Ada Lovelace", 36, "London"}, {2, "Alan Turing", 41, "London"}, {3, "Grace Hopper", 85, "New York"}, {4, "Barbara Liskov", 87, "Los Angeles"}, {5, "Ken Thompson", 84, "New Orleans"}} -->

<!-- show: datagrid 560x240 -->
<img src="../images/widgets/datagrid.png" width="560" alt="A table with three columns">

```go
type Person struct {
	ID   int
	Name string
	Age  int
	City string
}

func People(ctx ui.Context) ui.Node {
	columns := []widgets.Column[Person]{
		{
			Title: "Name",
			Width: 180,
			Value: func(p Person) string { return p.Name },
			Edit: func(p Person, text string) string { // Enter, F2 or a double click
				if text == "" {
					return "The name must not be empty" // is shown, and the cell stays open
				}
				rename(p.ID, text)
				return ""
			},
		},
		{
			Title:   "Age",
			Width:   90,
			Align:   ui.AlignEnd,
			Value:   func(p Person) string { return fmt.Sprint(p.Age) },
			Compare: widgets.By(func(p Person) int { return p.Age }),
		}, // sort numbers as numbers
		{
			Title: "City",
			Width: 140,
			Value: func(p Person) string { return p.City },
			Cell:  func(p Person) ui.Node { return widgets.Badge(p.City, widgets.Neutral) },
		},
	}
	return widgets.DataGrid(widgets.DataGridProps[Person, int]{
		Rows:    people,
		Key:     func(p Person) int { return p.ID },
		Columns: columns,
		Mode:    widgets.SelectMany,
		Style:   ui.Style{Height: ui.Px(200)},
	})
}
```

**Columns.** `Value` is the text of a cell. It is used for filtering, copying and exporting, too. `Cell` shows something else, `Compare` sorts, `Edit`
makes the cells editable, and `Summary` is shown below, such as a sum. `Frozen` columns stay visible while the others scroll sideways. Columns
next to each other with the same `Group` get a common title.

**Rows.** Replace the slice when data changes. Changes inside of the same slice are not noticed.

**What else it can do:**

| Property | |
| --- | --- |
| `Filters` | a field below each title |
| `GroupBy` | puts rows with the same value of a column together, with subtotals from `Summary` |
| `Mode: widgets.SelectCells` | selects a rectangle of cells instead of rows, like a spreadsheet |
| `Sort`, `OnSort`, `Unsorted` | sort from code; for data that a server sorts |
| `OnOpen`, `Menu` | Enter or a double click; a context menu |
| `OnMove` | the user changes the order of the rows by dragging, as long as the table is not sorted, filtered or grouped |
| `Drag`, `OnTaken`, `OnDrop`, `Accept`, `RowDrop` | rows go to other places, and other things into the table, as in a [`List`](#rows-that-the-user-drags) |
| `Loading`, `Empty` | data is on its way; there is none |
| `Layout` | the order, width and visibility of columns that the user has changed; see [below](#columnmenu) |

`Ctrl+C` copies the selection for a spreadsheet, and `widgets.WriteCSV(w, columns, rows)` writes a file. All rows have the same height.

All options: [`DataGrid`](../reference/widgets.md#datagrid), [`Column`](../reference/widgets.md#column).

## ColumnMenu

A button that shows and hides the columns of a table. Both share the `Layout`, which can be saved as JSON:

<!-- show: columnmenu 520x260 click=62,38 -->
<img src="../images/widgets/columnmenu.png" width="520" alt="A menu with check marks for the columns">

```go
columns := []widgets.Column[Person]{
	{Title: "Name", Value: func(p Person) string { return p.Name }},
	{Title: "City", Value: func(p Person) string { return p.City }},
}
layout := ui.UseState(ctx, "layout", widgets.GridLayout{})
return ui.Column(ui.StackProps{Gap: 10},
	ui.Row(ui.StackProps{}, widgets.ColumnMenu(columns, layout.Bind())),
	widgets.DataGrid(widgets.DataGridProps[Person, int]{
		Rows:    people,
		Key:     func(p Person) int { return p.ID },
		Columns: columns,
		Layout:  layout.Bind(),
		Style:   ui.Style{Height: ui.Px(170)},
	}),
)
```

Users can also drag titles to move columns, and the lines between them to change their width.

## Sortable

Items of any size below each other, or next to each other with `Horizontal`. The user can change their order, and drag them to another `Sortable`. With several of them, you get a board:

<!-- show: sortable 520x250 hold=90,62,300,142 -->
<img src="../images/widgets/sortable.png" width="520" alt="Three columns with cards, one of which is on its way to another column">

```go
type Card struct{ Title, Column string }

func CardBoard(ctx ui.Context) ui.Node {
	cards := ui.UseState(ctx, "cards", []Card{
		{"Write a text", "To do"},
		{"Choose pictures", "To do"},
		{"Compare offers", "Doing"},
		{"Order paper", "Doing"},
		{"Book a room", "Done"},
	})
	column := func(name string) ui.Node {
		var mine []Card
		for _, c := range cards.Get() {
			if c.Column == name {
				mine = append(mine, c)
			}
		}
		put := func(c Card, at int) {
			mine := slices.DeleteFunc(slices.Clone(mine), func(o Card) bool { return o.Title == c.Title })
			others := slices.DeleteFunc(slices.Clone(cards.Get()), func(o Card) bool { return o.Title == c.Title || o.Column == name })
			c.Column = name
			cards.Set(append(others, slices.Insert(mine, at, c)...))
		}
		return ui.Column(ui.StackProps{Gap: 8, Grow: 1}, widgets.Heading(4, name),
			widgets.Sortable(widgets.SortableProps[Card, string]{
				Items: mine,
				Key:   func(c Card) string { return c.Title },
				Item: func(c Card) ui.Node {
					return widgets.Card(widgets.CardProps{},
						ui.Text(c.Title),
					)
				},
				OnMove: func(from, to int) { put(mine[from], to) }, // within the column
				Drag:   true,
				OnDrop: func(e *ui.DropEvent, at int) { put(e.Data.([]Card)[0], at) }, // from another one
				Style:  ui.Style{Grow: 1},
			}),
		)
	}
	return ui.Row(ui.StackProps{Gap: 16, Grow: 1},
		column("To do"),
		column("Doing"),
		column("Done"),
	)
}
```

`Gap` is the space between the items, and `Empty` is shown if there are none. `OnTaken` and `Accept` work as in a [`List`](#rows-that-the-user-drags). Here, `OnTaken` is not necessary, because all columns show parts of the same cards.

With the keyboard, Tab goes from item to item, and Alt with the arrow keys moves one.

**`List` or `Sortable`?** A `List` has rows of equal height, can select, and shows a million rows as fast as ten. A `Sortable` takes anything, but evaluates all of its items. It does not scroll by itself: put it into a [`ScrollView`](containers.md#scrollview).
The [board example](../../examples/board/main.go) does that, and the [tutorial](../tutorials/13-board.md) builds such a board, step by step.

All options: [`Sortable`](../reference/widgets.md#sortable).

## Selections

`Mode` says how much can be selected: `SelectNone` (the default), `SelectOne`, `SelectMany`, and for tables `SelectCells`. A `widgets.Selection` contains the
keys, not the rows. So it stays correct when the data is sorted or loaded again.

```go
selected := ui.UseState(ctx, "selected", widgets.Selection[int]{})
return ui.Text(fmt.Sprint(selected.Get().Len(), " selected"))
```

`widgets.NewSelection(1, 2)` makes one, and `Has`, `Len` and `Keys` read it; see the [reference](../reference/widgets.md#selection).

## Keys

| | |
| --- | --- |
| ↑ ↓ Page Up, Page Down, Home, End | move, and select |
| with Shift | select up to there |
| Space; Ctrl or ⌘ with a click | select one more |
| Ctrl+A or ⌘A | select everything |
| Enter, or double click | open, or edit a cell |
| ← → | in a tree, close and open; in a table, change the column |
| Alt with ↑ ↓ | move the row of a list that has `OnMove` |
