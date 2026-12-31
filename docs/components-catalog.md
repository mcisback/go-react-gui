# Component catalog

Package [`widgets`](../widgets) contains ready-made components, [`charts`](../charts) draws data, and
[`files`](../files) shows folders. All are built with the public functions of `ui` only. See them live, with the source of each example:

```sh
go run ./examples/gallery
```

![The gallery in four themes](images/gallery.png)

- [Using them](#using-them)
- [What the status means](#what-the-status-means)
- [Components](#components)
- [Data grids, lists and trees](#data-grids-lists-and-trees)
- [Charts](#charts)
- [Files](#files)
- [Forms](#forms)
- [Commands and menus](#commands-and-menus)
- [Dialogs and notifications](#dialogs-and-notifications)
- [Styling](#styling)
- [Accessibility](#accessibility)
- [Performance](#performance)
- [Planned](#planned)

<!-- given: func close() {} -->
<!-- given: func save() {} -->
<!-- given: var rows []ui.Node -->

## Using them

```go
import "github.com/mcisback/go-react-gui/widgets"

func Profile(ctx ui.Context) ui.Node {
	name := ui.UseState(ctx, "name", "")
	return ui.Column(ui.StackProps{Gap: 12},
		widgets.Input(widgets.InputProps{Label: "Name", Value: name.Bind(), Required: true}),
		widgets.Select(widgets.SelectProps[string]{Options: widgets.Options("Reader", "Author"), Default: "Reader"}))
}
```

**Values.** There are three ways to use a component that has a value:

| | |
| --- | --- |
| `Value: name.Bind()` | it shows and changes a `ui.State` |
| `Value: ui.Bind(price, setPrice)` | it shows a value and reports what the user wants. If you ignore that, nothing changes. |
| without `Value` | it keeps the value itself, beginning with `Default` |

A value that is left out is therefore different from a zero value. `OnChange` is called in all three
cases, and only for changes that the user makes, so passing values on cannot cause a loop. Do not
change between these ways while a component is on screen.

**Types.** Selections, lists, trees, grids and forms are generic: they work with your own types,
without `any` and without reflection.

## What the status means

| | |
| --- | --- |
| **Ready** | tested with mouse and keyboard, in all themes, light and dark. The API can still change before 1.0. |
| **Experimental** | works, but something important is missing, as noted |
| **Planned** | does not exist. See [below](#planned). |

All components work with both backends. The tests use the headless backend; with SDL and Ebitengine,
the gallery was looked at on Linux. Nobody has used them on Windows or macOS yet.

## Components

| Component | Status | Name in stylesheets |
| --- | --- | --- |
| **Text** | | |
| `Heading`, `Paragraph`, `Caption`, `Label`, `ErrorText`, `Truncated` | Ready | classes `h1` to `h4`, `paragraph`, `label`, `error` |
| `Code`, `CodeBlock`, `Kbd`, `Quote`, `Link` | Ready | `code`, class `codeblock`, `kbd`, `quote` |
| `SelectableText` | Ready | `textarea.plain` |
| **Buttons** | | |
| `ActionButton`, `IconButton`, `ToggleButton`, `CopyButton` | Ready | `button`, class `icon-button` |
| `ButtonGroup`, `SplitButton`, `MenuButton` | Ready | `buttongroup` |
| **Inputs** | | |
| `Input`, `SearchInput`, `Field` | Ready | `field`, `input`, `textarea` |
| `NumberInput`, `TagInput`, `PinInput` | Ready | `numberinput`, `taginput`, `pininput` |
| **Choices** | | |
| `Select`, `MultiSelect` | Ready | `select`, `option`, `optiongroup` |
| `RadioGroup`, `CheckboxGroup`, `Segmented` | Ready | `radiogroup`, `checkboxgroup`, `segmented` |
| `Slider`, `RangeSlider`, `Rating`, `ColorSwatches` | Ready | `slider`, `rating`, `swatches` |
| **Dates** | | |
| `Calendar`, `DatePicker`, `TimeInput` | Ready | `calendar`, `select.date`, `timeinput` |
| **Forms** | | |
| `UseForm`, `FormField` | Ready | |
| **Navigation** | | |
| `Tabs`, `Breadcrumb`, `Pagination`, `Steps`, `NavList` | Ready | `tabs`, `tab`, `breadcrumb`, `pagination`, `steps`, `navlist`, `navitem` |
| **Menus** | | |
| `Menu`, `ContextMenu`, `MenuBar`, `Toolbar`, `StatusBar` | Ready | `menuitem`, `menubar`, class `toolbar`, `statusbar` |
| `CommandPalette`, `Shortcuts` | Ready | `dialog.palette` |
| **Containers** | | |
| `Card`, `StatCard`, `GroupBox`, `DescriptionList`, `Avatar` | Ready | classes `card` and `stat`, `groupbox`, `descriptions`, `avatar` |
| `Collapsible`, `Accordion`, `SplitView` | Ready | `collapsible`, `accordion`, `splitview` |
| **Overlays** | | |
| `Dialog`, `ConfirmDialog`, `Drawer` | Ready; they appear with an animation, but disappear without one | `backdrop`, `dialog`, `drawer` |
| `Popover`, `Tooltip`, `HoverCard` | Ready | `popup.popover`, `popup.tooltip` |
| **Feedback** | | |
| `Alert`, `Badge`, `Chip`, `EmptyState` | Ready | classes `alert` and `badge`, `chip`, `emptystate` |
| `Toaster` | Ready | `toast` |
| `ProgressBar`, `CircularProgress`, `Spinner`, `Skeleton`, `SkeletonText` | Ready | `progress`, `ring`, `spinner`, `skeleton` |
| `Sparkline` | Ready | `sparkline` |
| **Collections** | | |
| `List`, `Tree` | Ready | `list`, `tree` |
| `DataGrid`, `ColumnMenu` | Ready; rows have the same height, and cannot be unfolded | `datagrid` |

The package `ui` has the elements below them: `Box`, `Row`, `Column`, `Stack`, `Wrap`, `Grid`, `ScrollView`,
`VirtualList`, `Text`, `Button`, `Checkbox`, `Radio`, `Switch`, `TextField`, `TextArea`, `Image`, `Icon`, `Canvas`,
`Popup` and `SubWindow`. [Widgets](widgets.md) describes them. Package [`icons`](../icons) has about 90 icons,
drawn for this project and under its license.

`go doc github.com/mcisback/go-react-gui/widgets SelectProps` shows all properties of a component.

## Data grids, lists and trees

They evaluate only visible rows, so their length hardly matters.

<!-- given: type User struct{ ID int; Name string; Age int } -->
<!-- given: var users ui.State[[]User] -->
<!-- given: func rename(id int, name string) {} -->
<!-- given: func open(u User) {} -->

```go
return widgets.DataGrid(widgets.DataGridProps[User, int]{
	Rows: users.Get(),
	Key:  func(u User) int { return u.ID },
	Mode: widgets.SelectMany,
	Columns: []widgets.Column[User]{
		{Title: "Name", Value: func(u User) string { return u.Name }, Edit: func(u User, text string) string {
			if text == "" {
				return "The name must not be empty" // is shown, and the cell stays open
			}
			rename(u.ID, text)
			return ""
		}},
		{Title: "Age", Width: 80, Align: ui.AlignEnd,
			Value:   func(u User) string { return fmt.Sprint(u.Age) },
			Compare: widgets.By(func(u User) int { return u.Age })},
	},
	OnOpen: open,
})
```

- Give them a definite height, like a [`ScrollView`](layout.md#scrolling).
- Replace the slice when data changes. The grid keeps its sorted order as long as it gets the same one.
- For data from a server, set `Unsorted`, sort there in `OnSort`, and show `Loading` meanwhile.
- `WriteCSV` exports, and Ctrl+C copies the selection for a spreadsheet.
- `Frozen` columns stay in place while the others scroll, and columns with the same `Group` get a common
  title. Users move columns by dragging the titles.
- `Filters` adds a field below each title. `GroupBy` puts rows with the same value together, with subtotals
  from `Summary`.
- `Mode: widgets.SelectCells` selects a rectangle of cells instead of rows.
- To remember what the user changed, save the `Layout`:

<!-- given: var columns []widgets.Column[User] -->

```go
layout := ui.UseState(ctx, "layout", widgets.GridLayout{}) // can be written as JSON
return ui.Fragment(
	widgets.ColumnMenu(columns, layout.Bind()), // shows and hides columns
	widgets.DataGrid(widgets.DataGridProps[User, int]{
		Rows: users.Get(), Key: func(u User) int { return u.ID }, Columns: columns, Layout: layout.Bind(),
		GroupBy: "Age", Filters: true, Mode: widgets.SelectCells,
	}))
```

A `Tree` knows its nodes only by keys, such as paths. `Children` is called for open nodes only:

<!-- given: func readDir(path string) []string { return nil } -->
<!-- given: func isDir(path string) bool { return false } -->

```go
return widgets.Tree(widgets.TreeProps[string]{
	Roots: []string{"/home"}, Children: readDir, Branch: isDir,
	Label: func(path string) string { return path[strings.LastIndex(path, "/")+1:] },
	Mode:  widgets.SelectOne,
})
```

`Children` runs on the UI thread and is called often. Read slow folders on a
[goroutine](components.md#goroutines) and keep the result in a state.

| Keys | |
| --- | --- |
| ↑ ↓ Page Up, Page Down, Home, End | move, and select |
| with Shift | select up to there |
| Space; Ctrl or ⌘ with a click | select one more |
| Ctrl+A or ⌘A | select everything |
| Enter, or double click | open, or edit a cell |
| ← → | in a tree, close and open; in a grid, change the column |
| Alt with ↑ ↓ | move the row of a list that has `OnMove` |

## Charts

```go
import "github.com/mcisback/go-react-gui/charts"

return charts.Chart(charts.ChartProps{
	Title: "Sales", Labels: []string{"Jan", "Feb", "Mar"},
	Series: []charts.Series{
		{Name: "Shoes", Kind: charts.Bars, Y: []float64{10, 14, 12}},
		{Name: "Goal", Y: []float64{9, 11, 13}},
	},
	Style: ui.Style{Height: ui.Px(260)},
})
```

| | Status | |
| --- | --- | --- |
| `charts.Chart` | Ready | `Line`, `Area`, `Bars`, `Points` and `Candles`, also mixed; `Stacked`, `Horizontal`, reference lines, time axis, `Zoom` |
| `charts.Pie` | Ready | with `Hole` for a ring |
| `charts.Heatmap` | Ready | |
| `charts.Gauge` | Ready | |
| `charts.Histogram`, `charts.WriteCSV` | Ready | counts values for `Bars`; exports the data |

- Series without `X` are next to each other, above the `Labels`. With `X`, positions are numbers, or times
  made with `charts.Seconds` and an axis with `Time`.
- `math.NaN()` leaves a gap.
- Long series are reduced to what the current width can show, without losing peaks. A million values are
  fine. Pass a new slice when data changes, or append to the old one.
- Colors are the tokens `--chart-1` to `--chart-8` of the theme. In stylesheets, the names are `chart`, `pie`,
  `heatmap` and `gauge`.
- The arrow keys go through the values.
- `Points` are all drawn, so use at most some ten thousand.
- With `Zoom`, the wheel changes the chart instead of scrolling the page.

## Files

```go
import "github.com/mcisback/go-react-gui/files"

return files.Explorer(files.ExplorerProps{
	OnOpen: func(e files.Entry) { log.Print("open ", e.Path) },
	Menu: func(selected []files.Entry, refresh func()) []widgets.MenuItem {
		return widgets.Items(widgets.Command{Label: "Copy path", Icon: icons.Copy})
	},
})
```

| | Status | |
| --- | --- | --- |
| `files.Explorer` | Ready; only as a table, without thumbnails | list with sorting, search, history and context menu |
| `files.FolderTree`, `files.PathBreadcrumb` | Ready | |
| `files.Preview` | Ready | text, PNG, JPEG and GIF |

They read in the background, and **never change files**. Deleting or renaming is up to you, in `Menu`;
call `refresh` afterwards. `Root` keeps users inside of a folder in the interface; it is not a security
boundary, because links can lead out of it. Changes on the disk are noticed when the folder is read again,
for example with F5. With `Read`, the content can come from an archive or a server.

## Forms

`UseForm` keeps the values in a type of your own:

```go
type Login struct{ Name, Password string }

func LoginForm(ctx ui.Context) ui.Node {
	form := widgets.UseForm(ctx, "login", widgets.FormOptions[Login]{
		Validate: func(l Login) widgets.Problems { // on every change
			if l.Name == "" {
				return widgets.Problems{"name": "Enter your name"}
			}
			return nil
		},
		Submit: func(l Login) (widgets.Problems, error) { // on another goroutine
			return nil, nil // ask the server
		},
		OnSuccess: func(l Login) { log.Print("welcome, ", l.Name) },
	})
	name := widgets.FormField(form, "name", func(l *Login) *string { return &l.Name })
	password := widgets.FormField(form, "password", func(l *Login) *string { return &l.Password })

	return ui.Column(ui.StackProps{Gap: 12},
		widgets.Input(widgets.InputProps{Label: "Name", Value: name.Value, Error: name.Error, OnBlur: name.Touch}),
		widgets.Input(widgets.InputProps{Label: "Password", Password: true, Value: password.Value, OnSubmit: form.Submit}),
		widgets.ErrorText(form.Problem()),
		widgets.ActionButton(widgets.ActionButtonProps{Text: "Log in", Loading: form.Sending(), OnClick: form.Submit}))
}
```

A problem appears after the user has left the field or tried to submit. What the server says about a
field disappears when it changes. While `Submit` runs, further attempts are ignored.

## Commands and menus

Describe what the application can do once, and use it everywhere:

```go
saveCommand := widgets.Command{
	ID: "save", Label: "Save", Icon: icons.Save, Run: save,
	Shortcut: widgets.Shortcut{Key: ui.KeyS, Primary: true}, // Ctrl+S, or ⌘S on macOS
}
commands := []widgets.Command{saveCommand}

return widgets.Shortcuts(commands,
	widgets.MenuBar([]widgets.MenuItem{{Command: widgets.Command{Label: "File"}, Items: widgets.Items(commands...)}}),
	widgets.Toolbar(commands),
	widgets.ContextMenu(widgets.Items(commands...), ui.Text("The document")))
```

A menu shows shortcuts, but `Shortcuts` is what makes them work. The menu bar is part of the window on
all systems; the native one of macOS is not supported.

## Dialogs and notifications

A dialog is open for as long as it is rendered:

<!-- given: var asking ui.State[bool] -->

```go
var question ui.Node
if asking.Get() {
	question = widgets.ConfirmDialog(widgets.ConfirmDialogProps{
		Title: "Delete the project?", Confirm: "Delete", Destructive: true,
		OnCancel:  func() { asking.Set(false) },
		OnConfirm: func() { asking.Set(false) },
	})
}
```

Put it anywhere in the tree. The keyboard stays inside until it closes, and then returns to where it
was. Popups in dialogs, and dialogs in dialogs, work. For dialogs of the system, see
[Windows](windows.md#native-dialogs).

Messages need one `Toaster` around the application:

```go
func App(ctx ui.Context) ui.Node {
	return widgets.Toaster(widgets.ToasterProps{}, ui.Component(Page))
}

func Page(ctx ui.Context) ui.Node {
	toasts := widgets.UseToasts(ctx)
	return ui.Button("Delete", func() {
		toasts.Show(widgets.Toast{Tone: widgets.Success, Text: "Deleted", Action: "Undo", OnAction: func() {}})
	})
}
```

`Show` can be called from any goroutine.

## Styling

All components take their colors from the [tokens](styling.md#tokens) of the theme. Change them like
everything else, by name, class, ID and part:

```scss
datagrid::part(header) { background-color: var(--primary); color: var(--primary-foreground); }
datagrid::part(row):hover { background-color: var(--surface); }
calendar::part(day).today { border: 1px solid var(--danger); }
dialog { border-radius: 4px; }
```

The comment of each component lists its parts. The rules themselves are in
[`themes/scss/core/_widgets.scss`](../themes/scss/core/_widgets.scss).

## Accessibility

- Everything can be used with the keyboard, and shows where the focus is.
- Dialogs keep the focus inside.
- `Theme.SetReducedMotion` and `SetHighContrast` affect all components. The settings of the system are not
  read yet.
- **Screen readers see nothing**, with either backend. Roles, names and values are not reported, because
  the connection to the systems is missing. That is planned, and a large piece of work.

## Performance

Measured on Linux/arm64 with Go 1.26.12, up to the finished drawing commands:

| | |
| --- | --- |
| `DataGrid` with 100,000 rows: scroll by ten rows, twice | 0.20 ms |
| the same: sort by a text column | 14 ms |
| Chart with a million values: move the pointer | 0.09 ms |
| the same: zoom by one step | 1.2 ms |
| 100 `Input`s: type a letter and delete it | 0.25 ms |

An idle window uses no CPU with any of them, except for `Spinner`, `Skeleton` and an indeterminate
`ProgressBar`, which move. Remove these when they are not needed.

An application contains only the components that it uses. All themes contain the styles of all
components, which adds about 0.1 MB.

## Planned

None of this exists yet. The order is that of the plan, not a promise.

| | |
| --- | --- |
| **Next** | drag and drop between components; property grid; date ranges in a `DatePicker`; tree with columns; thumbnails; more charts (radar, tree map, funnel) |
| **Then** | docking and saved workspaces; code editor with highlighting; log, diff and JSON viewers; Markdown; image viewer |
| **Later** | rich text; node editor and diagrams; Gantt charts and boards; terminal; audio and video in separate modules |
| **Platform** | accessibility; native menu bar; custom title bars; files dropped by the system |
