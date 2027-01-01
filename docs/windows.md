# Windows, popups and dialogs

- [The main window](#the-main-window)
- [In front or behind other windows](#in-front-or-behind-other-windows)
- [Before the window closes](#before-the-window-closes)
- [More windows](#more-windows)
- [Popups](#popups)
- [Native dialogs](#native-dialogs)
- [Clipboard](#clipboard)
- [Choosing a backend](#choosing-a-backend)
- [What if something is not supported?](#what-if-something-is-not-supported)

<!-- given: func App(ctx ui.Context) ui.Node { return nil } -->
<!-- given: func Settings(ctx ui.Context) ui.Node { return nil } -->
<!-- given: var settingsOpen, menuOpen ui.State[bool] -->
<!-- given: var status ui.State[string] -->
<!-- given: func deleteAll() {} -->

## The main window

`ui.Run` opens it and returns when it is closed.

| `WindowOptions` | |
| --- | --- |
| `Title`, `Width`, `Height` | the size is that of the content, in logical units; by default 800 × 600 |
| `MinWidth`, `MinHeight`, `FixedSize` | limits for the user |
| `Icon` | a PNG or JPEG file, see [Icon and packaging](packaging.md) |
| `ID` | tells the desktop on Linux which menu entry belongs to the window, see [Linux](packaging.md#linux) |
| `Theme` | see [Styling](styling.md#using-a-theme) |
| `BehindCurrentWindows` | opens the window without taking the focus, see [below](#in-front-or-behind-other-windows) |
| `Transparent` | the desktop shines through where nothing is opaque |
| `Fonts` | additional fonts. `ui.SystemFonts()` is the one of the system: San Francisco on macOS, Segoe UI on Windows |
| `Backend` | see [below](#choosing-a-backend) |
| `OnError` | receives [errors](components.md#errors) |
| `OnStartedAgain` | the application [runs only once](recipes.md#running-only-once) |

Components control the window that shows them through `UseWindow`:

```go
window := ui.UseWindow(ctx)
return ui.RowWithProps(ui.StackProps{Gap: 8},
	ui.Button("Fullscreen", func() { window.SetFullscreen(!window.Fullscreen()) }),
	ui.Button("Quit", window.Close),
)
```

There are `SetTitle`, `Size`, `SetSize`, `Position`, `SetPosition`, `Fullscreen`, `SetFullscreen`,
`Display`, `Capabilities` and `Close`. Call them in handlers and effects, not while a component is
evaluated. From goroutines, go through `ui.Dispatch`. Wayland neither tells nor changes the
position of windows.

## In front or behind other windows

A new window appears in front of the windows of all other applications and gets the focus, like that of
any application. It is not kept there: when the user clicks on something else, that comes to the front.

Applications that should not interrupt anybody, such as a monitor that starts with the system, set
`BehindCurrentWindows`. The window then opens without the focus:

```go
ui.Run(ui.WindowOptions{Title: "Monitor", BehindCurrentWindows: true}, App)
```

`WindowProps` of a `SubWindow` has the same field. On Windows, the window does not get
the focus, but can still be visible above the others. On Linux, the window manager has the last word about both.
Some ignore `BehindCurrentWindows`, and some, above all with Wayland, show a hint instead of putting a new window in
front.

## Before the window closes

When the user closes the main window, or quits the application in another way, it ends. If something could be lost, ask first:

<!-- given: var changed, asking ui.State[bool] -->

```go
window := ui.UseWindow(ctx)
ui.UseCloseRequest(ctx, "unsaved", func() bool {
	if changed.Get() {
		asking.Set(true) // shows a question, whose buttons call window.Close
	}
	return !changed.Get() // false keeps the window open
})
```

The function is asked as long as the component is part of the tree. If several components ask, all of them have to agree. `window.Close()` closes
without asking. The [tutorial about a text editor](tutorials/06-text-editor.md#step-5-nothing-gets-lost) has the complete dialog. Other windows
have `OnClose` instead, see below.

A crash or a computer that is switched off does not ask. Save important things early.

## More windows

A `SubWindow` is open for as long as it is rendered. This needs a backend with the capability
`MultiWindow`, as the default has.

```go
var settings ui.Node
if settingsOpen.Get() {
	settings = ui.SubWindow(ui.WindowProps{
		Title:   "Settings",
		Width:   420,
		Height:  300,
		Modal:   true,
		OnClose: func() { settingsOpen.Set(false) },
	}, ui.Component(Settings))
}
```

Put it anywhere in the tree; it takes up no space there. State, context and theme reach into it.
`OnClose` is a request: if you keep rendering the window, it stays open, for example to ask about
unsaved changes. `Modal` blocks the window that opened it. Inside, `UseWindow` returns the
new window.

## Popups

A `Popup` appears next to the **box that contains it**, above everything else. It works with every
backend.

```go
var menu ui.Node
if menuOpen.Get() {
	menu = ui.Popup(ui.PopupProps{
		CSSClasses: []string{"menu"},
		Gap:        4,
		OnDismiss:  func() { menuOpen.Set(false) },
	},
		ui.ButtonWithProps(ui.ButtonProps{Variant: ui.Ghost, Text: "Rename"}),
		ui.ButtonWithProps(ui.ButtonProps{Variant: ui.Ghost, Text: "Delete"}),
	)
}
return ui.ButtonWithProps(ui.ButtonProps{
	Text:    "More",
	OnClick: func() { menuOpen.Set(true) },
},
	menu,
)
```

| `PopupProps` | |
| --- | --- |
| `Placement` | `PlaceBelow` (the default), `PlaceAbove`, `PlaceRight`, `PlaceLeft`; it moves if there is no room. `PlaceAt` with `X` and `Y`; `PlaceCenter`, `PlaceFill` and the corners refer to the window. |
| `Gap` | distance from the box |
| `MatchWidth` | at least as wide as the box, for dropdowns |
| `Passive` | ignores all input, for tooltips |
| `Persistent` | leaves the keyboard to the window and is not dismissed, for notifications |
| `Inside` | is drawn in the window even if the backend can do otherwise |
| `OnDismiss` | the user pressed Escape, clicked elsewhere or changed to another application |

A popup receives the keyboard while it is open. The click that dismisses it does nothing else,
so a button can open and close the same menu. Popups can contain popups, for submenus. The themes
have the classes `menu` and `tooltip`. Ready-made [menus and dialogs](widgets/overlays.md) are in package
`widgets`.

With SDL, popups are windows of the system and can extend beyond yours. With Ebitengine, they are
drawn inside of it, so they need room there.

## Native dialogs

These need the capability `Dialogs`. The functions return at once, and the answer arrives on the UI
thread:

```go
window := ui.UseWindow(ctx)

confirm := func() {
	window.ShowMessage(ui.MessageDialog{
		Kind:    ui.DialogWarning,
		Title:   "Delete everything?",
		Text:    "This cannot be undone.",
		Buttons: []string{"Cancel", "Delete"},
	}, func(button int, err error) {
		if err == nil && button == 1 {
			deleteAll()
		}
	})
}

open := func() {
	window.ShowFileDialog(ui.FileDialog{
		Mode:    ui.FileOpen,
		Filters: []ui.FileFilter{{Name: "Text", Extensions: []string{"txt", "md"}}},
	}, func(paths []string, err error) {
		switch {
		case err != nil:
			status.Set(err.Error())
		case len(paths) > 0: // otherwise the user canceled
			status.Set("Opening " + paths[0])
		}
	})
}
```

The first button is the default one. `button` is -1 if the dialog was closed in another way. The
modes are `FileOpen`, `FileSave` and `FolderOpen`; `Multiple` allows several files. On Linux, file
dialogs need a desktop portal or `zenity`.

## Clipboard

```go
window := ui.UseWindow(ctx)
paste := func() {
	text, err := window.ReadClipboard()
	if err != nil {
		status.Set(err.Error())
		return
	}
	status.Set(text)
}
```

`WriteClipboard` replaces its content. Only text is supported. On Linux, the text is gone when the
application ends, unless the desktop has a clipboard manager.

## Choosing a backend

```go
import "github.com/mcisback/go-react-gui/backend/ebitengine"

err := ui.Run(ui.WindowOptions{Title: "App", Backend: ebitengine.New()}, App)
```

| Use | if |
| --- | --- |
| SDL (nothing to set) | you have no reason against it. It has several windows, native dialogs, menus beyond the window, and Wayland. |
| Ebitengine | one window is enough and you want everything written in Go, without a library that is unpacked at the first start. |

Components do not have to change. The [README](../README.md#backends) compares them in detail. To
leave SDL out of an application that uses Ebitengine, build with `-tags nodefaultbackend`.

## What if something is not supported?

Nothing fails silently. Functions return `ui.ErrUnsupported`, and a `SubWindow` that cannot be opened
is reported to `OnError`. To offer something else, ask first:

```go
caps := ui.UseWindow(ctx).Capabilities()
if caps.Dialogs {
	return ui.Button("Open…")
}
return ui.Text("Drop the file into the folder.")
```

In a `SubWindow`, `Capabilities` is empty until the window has opened, which includes the first
evaluation of its content. Ask in the component that opens it, or in handlers. The fields are documented in
[`backend/backend.go`](../backend/backend.go).
