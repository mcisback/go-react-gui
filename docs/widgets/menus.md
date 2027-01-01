# Menus and commands

- [Commands](#commands): describe once, use everywhere
- [Shortcuts](#shortcuts) · [MenuBar](#menubar) · [SystemMenuBar](#systemmenubar) · [Toolbar](#toolbar) · [StatusBar](#statusbar)
- [ContextMenu](#contextmenu) · [Menu](#menu) · [CommandPalette](#commandpalette)

<!-- given: func save() {} -->
<!-- given: func undo() {} -->

## Commands

A `widgets.Command` is something that the application can do: a label, an icon, keys, and a function. Menus, toolbars, shortcuts and
the command palette all work with it. So the shortcut in the menu is always the one that works.

<!-- show: commands 460x220 click=46,36 -->
<img src="../images/widgets/commands.png" width="460" alt="A menu bar with an open menu, a toolbar and a status bar">

```go
wrap := ui.UseState(ctx, "wrap", true)
saveCommand := widgets.Command{
	Label:    "Save",
	Icon:     icons.Save,
	Run:      save,
	Shortcut: widgets.Shortcut{Key: ui.KeyS, Primary: true},
}
undoCommand := widgets.Command{
	Label:    "Undo",
	Icon:     icons.Undo,
	Run:      undo,
	Shortcut: widgets.Shortcut{Key: ui.KeyZ, Primary: true},
}
wrapCommand := widgets.Command{
	Label:   "Wrap lines",
	Checked: wrap.Get(),
	Run:     func() { wrap.Set(!wrap.Get()) },
}

return widgets.Shortcuts([]widgets.Command{saveCommand, undoCommand},
	ui.ColumnWithProps(ui.StackProps{Grow: 1},
		widgets.MenuBar([]widgets.MenuItem{
			{
				Command: widgets.Command{Label: "File"},
				Items: []widgets.MenuItem{
					{Command: saveCommand},
					{
						Command: widgets.Command{Label: "Export"},
						Items: widgets.Items(widgets.Command{Label: "As PDF"},
							widgets.Command{Label: "As text"},
						),
					},
					widgets.Separator,
					{
						Command: widgets.Command{
							Label:    "Print",
							Icon:     icons.Printer,
							Disabled: true,
						},
					},
				},
			},
			{
				Command: widgets.Command{Label: "Edit"},
				Items:   widgets.Items(undoCommand),
			},
			{
				Command: widgets.Command{Label: "View"},
				Items:   widgets.Items(wrapCommand),
			},
		}),
		widgets.Toolbar([]widgets.Command{saveCommand, {}, undoCommand}),
		ui.Spacer(),
		widgets.StatusBar(ui.Text("Ready"), ui.Spacer(), ui.Text("Line 1")),
	),
)
```

| `Command` | |
| --- | --- |
| `Label`, `Icon` | what the user sees |
| `Run` | what happens |
| `Shortcut` | `Primary` is Ctrl, or ⌘ on macOS; also `Shift` and `Alt` |
| `Checked`, `Disabled` | a check mark; cannot be used at the moment |
| `Group` | a title in the command palette |
| `ID` | identifies it, for example in the list of recent commands; by default the label |

`widgets.Items(a, b, c)` turns commands into entries of a menu. An entry with `Items` opens a submenu, and `widgets.Separator` is a line.

## Shortcuts

Makes the keys of commands work, for everything inside of it. Menus only *show* the keys. Put it around the whole application, as above. A text
field gets keys first, so Ctrl+Z in a field undoes the typing.

For keys without commands, see [Input and focus](../input.md#shortcuts).

## MenuBar

The menu at the top. It is part of the window on all systems. The arrow keys go through the menus.

## SystemMenuBar

On macOS, people look for menus at the top of the screen. `SystemMenuBar` takes the same items as `MenuBar`, and puts them there. On Windows and Linux, and with the Ebitengine backend, it is a `MenuBar` in the window.

```go
bar := widgets.SystemMenuBar([]widgets.MenuItem{
	{Command: widgets.Command{Label: "File"}, Items: widgets.Items(
		widgets.Command{Label: "Save", Shortcut: widgets.Shortcut{Key: ui.KeyS, Primary: true}, Run: save},
	)},
})
```

Use it once, in the main window. macOS adds the menu with the name of the application, with *Hide* and *Quit*, and the one for windows, so leave these out. Icons are not shown there. As in all menus, the keys are only *shown*: put [`Shortcuts`](#shortcuts) around
the application to make them work.

In tests, `headless.Window.Menu` contains the items if `headless.Backend.Limit` has the capability `SystemMenu`.

## Toolbar

Commands as buttons with icons, and their label and keys as a tooltip. An empty command `{}` makes a line between groups. Further elements can follow, such as a
search field.

## StatusBar

A line at the bottom for short information. It takes any elements.

## ContextMenu

Opens with a right click.

<!-- show: contextmenu 340x170 right=60,50 -->
<img src="../images/widgets/contextmenu.png" width="340" alt="A menu at the pointer">

```go
return widgets.ContextMenu(widgets.Items(
	widgets.Command{Label: "Rename", Icon: icons.Edit, Run: save},
	widgets.Command{Label: "Delete", Icon: icons.Trash, Run: save},
), ui.BoxWithProps(ui.BoxProps{Style: ui.Style{
	Height:  ui.Px(120),
	Padding: ui.Insets(12),
}},
	ui.Text("Right click here"),
))
```

`List`, `Tree`, `DataGrid` and `files.Explorer` have a property `Menu` for the entries at the pointer.

## Menu

The open menu alone, if a [`MenuButton`](buttons.md#menubutton) or `ContextMenu` does not fit. Render it while it should be visible, inside of the element
at which it appears:

<!-- show: menu 300x150 click=60,38 -->
<img src="../images/widgets/menu.png" width="300" alt="A menu below a badge">

```go
open := ui.UseState(ctx, "open", false)
var menu ui.Node
if open.Get() {
	menu = widgets.Menu(widgets.MenuProps{
		OnClose: func() { open.Set(false) },
		Items: widgets.Items(
			widgets.Command{Label: "Available"}, widgets.Command{Label: "Do not disturb"}),
	})
}
return ui.Row(ui.BoxWithProps(ui.BoxProps{
	Focusable: true,
	OnClick:   func(*ui.PointerEvent) { open.Set(true) },
},
	widgets.Badge("Available", widgets.Success),
	menu,
))
```

## CommandPalette

A search for everything that the application can do. Usually, Ctrl+K opens it.

<!-- show: commandpalette 560x330 -->
<img src="../images/widgets/commandpalette.png" width="560" alt="A search field with commands below">

```go
open := ui.UseState(ctx, "open", true)
commands := []widgets.Command{
	{
		Label:    "Save",
		Icon:     icons.Save,
		Group:    "File",
		Run:      save,
		Shortcut: widgets.Shortcut{Key: ui.KeyS, Primary: true},
	},
	{Label: "Undo", Icon: icons.Undo, Group: "Edit", Run: undo},
	{Label: "Settings", Icon: icons.Settings, Group: "View"},
}
find := widgets.Command{
	Label:    "Find a command",
	Run:      func() { open.Set(true) },
	Shortcut: widgets.Shortcut{Key: ui.KeyK, Primary: true},
}
var palette ui.Node
if open.Get() {
	palette = widgets.CommandPalette(widgets.CommandPaletteProps{
		Commands: commands,
		OnClose:  func() { open.Set(false) },
	})
}
return widgets.Shortcuts(append(commands, find), palette)
```

`Recent` keeps the IDs of the last commands and shows them first. Bind it to a state that you save.
