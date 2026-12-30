# GoReactGUI

A GUI framework for desktop applications in Go, inspired by React. You describe the
interface with ordinary Go functions, and it updates itself when state changes. Drawing
happens on the GPU. There is no web view, no markup language and no CGO.

![The counter example in a light and a dark theme](docs/images/counter.png)

- **Components and hooks:** typed props, local state, effects, context, keyed lists
- **Flexbox-like layout,** typed styles, and light and dark themes
- **Several windows,** menus, native dialogs, clipboard and keyboard focus
- **Safe concurrency:** update state from any goroutine
- **Testable without a display,** including whole applications
- **Idle windows use no CPU**

> **Status: early.** The foundation works and is tested, but there are no text fields or
> scroll areas yet, and it has not been used on real Windows or macOS systems. The API
> may still change. See [What is tested](#what-is-tested) and [Limitations](#limitations).

## A complete application

```go
package main

import (
	"fmt"
	"log"

	"github.com/mcisback/go-react-gui/ui"
)

func Counter(ctx ui.Context) ui.Node {
	count := ui.UseState(ctx, "count", 0)

	return ui.Column(
		ui.StackProps{Gap: 16, Padding: 24, Align: ui.AlignStart},
		ui.Text(fmt.Sprintf("Count: %d", count.Get())),
		ui.Button("Increment", func() {
			count.Update(func(n int) int { return n + 1 })
		}),
		ui.Button("Reset", func() { count.Set(0) }),
	)
}

func main() {
	if err := ui.Run(ui.WindowOptions{Title: "Counter", Width: 800, Height: 600}, Counter); err != nil {
		log.Fatal(err)
	}
}
```

## Getting started

You need Go 1.25 or newer, and no C compiler.

```sh
go get github.com/mcisback/go-react-gui
```

Or try the examples in this repository:

| Command | Shows |
| --- | --- |
| `go run ./examples/hello-world` | The smallest useful application |
| `go run ./examples/counter` | State, reusable components, themes |
| `go run ./examples/lifecycle` | Effects, goroutines, keyed lists, contained errors |
| `go run ./examples/input` | Keyboard, wheel, clipboard, window functions; try `-backend sdl` too |
| `go run ./examples/windows` | Menus, several windows, dialogs (uses SDL) |

Applications cross-compile with `GOOS` and `GOARCH` as usual. Windows and macOS need nothing
else. Linux needs the graphics libraries that desktop installations normally have: OpenGL
and the X11 client libraries, or Wayland with the SDL backend.

## Guide

### Components

Components are functions. Place them with `Component` or `ComponentWith`:

```go
type GreetingProps struct{ Name string }

func Greeting(ctx ui.Context, p GreetingProps) ui.Node {
	return ui.Text("Hello, " + p.Name)
}

ui.ComponentWith(Greeting, GreetingProps{Name: "Ada"})
```

Children and slots are props of type `[]ui.Node` and `ui.Node`. `ui.Memo` skips
evaluation while comparable props stay equal.

Conditions and lists are plain Go. A nil node renders nothing but keeps its
place. Give the items of changing lists a key, so their state follows them:

```go
var rows []ui.Node
for _, item := range items {
	rows = append(rows, ui.Keyed(item.ID, ui.ComponentWith(Row, item)))
}
return ui.Column(ui.StackProps{Gap: 8}, rows...)
```

### Hooks

Hooks take an id that is unique within the component. Unlike in React, they
may be called conditionally and in any order.

| Hook | Purpose |
| --- | --- |
| `UseState(ctx, id, initial)` | State with `Get`, `Set` and atomic `Update`, usable from any goroutine |
| `UseEffect(ctx, id, fn, deps)` | Side effects with cleanup; deps are `Once()`, `On(values...)` or `Always()` |
| `UseMemo(ctx, id, fn, deps)` | Cached computation |
| `UseRef(ctx, id, initial)` | Mutable value that does not cause updates |
| `UseContext(ctx, c)` | Value from the nearest `c.Provide(value, children...)`; declare with `NewContext` |

All updates between two frames cause one evaluation. `ui.Dispatch(ctx, fn)` runs
a function on the UI thread, from any goroutine.

### Building blocks

| Function | Shows |
| --- | --- |
| `Text`, `StyledText` | Text that wraps to the available width |
| `Button`, `ButtonWith` | A button; variants `Primary`, `Secondary`, `Ghost`, `Danger` |
| `Row`, `Column`, `Box` | Containers |
| `Spacer`, `Divider`, `VerticalDivider` | Free space and lines between items |
| `Image` | A picture made with `NewBitmap` |
| `Popup`, `SubWindow` | Content above everything else, or in another window |
| `Fragment`, `Keyed`, `Memo` | Grouping, identity and skipped evaluation |

### Styles and themes

Styles are typed values in logical units, so they look the same on every display.
Containers stretch their children across by default; use `Align` to change that. Hover,
active and focus styles change only the appearance and never the layout.

```go
ui.Box(ui.BoxProps{
	Style: ui.Style{
		Width: ui.Px(300), Padding: ui.Insets(16),
		Background: ui.Hex("#18181B"), TextColor: ui.Hex("#FAFAFA"),
		BorderRadius: 12, BorderWidth: 1, BorderColor: ui.Hex("#27272A"),
	},
	Hover: ui.StateStyle{Background: ui.Hex("#27272A")},
}, ui.Text("Hello world"))
```

Themes are values too: start from `ui.LightTheme()` or `ui.DarkTheme()`, change the
tokens, and pass the result to `WindowOptions.Theme` or `ui.ThemeProvider`. Components read
the current one with `ui.UseTheme(ctx)`.

### Input

Boxes have handlers for the pointer, the wheel, keys and text. Events go to
the innermost box first and then outwards until `StopPropagation` is called. Boxes that
are `Focusable`, such as buttons, are reached with Tab and clicked with Enter or Space.

### Windows, menus and dialogs

![A menu with a submenu, and a second window that shares state](docs/images/windows.png)

The window is controlled through `ui.UseWindow(ctx)`: title, size, position,
fullscreen, display, clipboard, closing, and native message and file dialogs.

Further windows are part of the component tree. State, context and themes reach into
them, and a window is open for as long as it is rendered:

```go
var settings ui.Node
if settingsOpen.Get() {
	settings = ui.SubWindow(ui.WindowProps{
		Title:   "Settings",
		OnClose: func() { settingsOpen.Set(false) },
	}, ui.Component(Settings))
}
```

Popups such as menus and tooltips appear next to the box that contains them, also only
while they are rendered:

```go
var menu ui.Node
if menuOpen.Get() {
	menu = ui.Popup(ui.PopupProps{Gap: 4, OnDismiss: func() { menuOpen.Set(false) }},
		ui.Text("First entry"), ui.Text("Second entry"))
}
return ui.Box(ui.BoxProps{}, ui.Button("File", func() { menuOpen.Set(true) }), menu)
```

Further windows and native dialogs need the SDL backend, see [Backends](#backends).

### Testing

Components and whole applications can be tested without a display:

```go
b := headless.New(func(w *headless.Window) {
	w.Click("Increment")
	if w.Text() != "Count: 1|Increment|Reset" {
		t.Error(w.Text())
	}
})
err := ui.Run(ui.WindowOptions{Backend: b}, Counter)
```

### Errors

A panic in a component is reported with its path, for example
`panic in component main.App > main.Row[7]: ...`, and shown in its place while the
rest of the application keeps running. Set `WindowOptions.OnError` to handle it.

## Backends

Drawing and windowing sit behind the public package `backend`, and
`WindowOptions.Backend` selects the implementation:

```go
import "github.com/mcisback/go-react-gui/backend/sdl"

ui.Run(ui.WindowOptions{Title: "App", Backend: sdl.New()}, App)
```

| | `backend/ebitengine` (default) | `backend/sdl` |
| --- | --- | --- |
| Several windows | no: `SubWindow` reports `ui.ErrUnsupported` | yes |
| Popups | inside the window | native, can extend beyond the window |
| Message and file dialogs | no: `ui.ErrUnsupported` | yes |
| Linux | X11 or XWayland | X11 and Wayland |
| Clipboard (text) | yes; at most 256 kB on Linux | yes |
| Input methods | no | commits text; the text being composed is shown by the system |
| Implementation | Go | C library, included precompiled and called without CGO |

SDL is meant to become the default once it has been tried on real Windows and macOS
systems. At its first start, an application with the SDL backend unpacks the library
(1 to 3 MB) to the user's cache folder. macOS applications with a hardened runtime need
the entitlement that allows libraries signed by others. File dialogs on Linux need a
desktop portal or `zenity`.

To write your own backend, see [docs/backends.md](docs/backends.md).

### What is tested

| | Linux X11 | Linux Wayland | Windows | macOS |
| --- | --- | --- | --- | --- |
| Compiles, `go vet` | yes | yes | yes | yes |
| Conformance suite, Ebitengine | yes | – | in CI, unproven | in CI, unproven |
| Conformance suite, SDL | yes | yes, on Sway | in CI, unproven | in CI, unproven |
| Used by a person | **not yet** | **not yet** | **not yet** | **not yet** |

All tests so far ran on Linux/arm64 with simulated input and a software renderer. The
CI workflow has not run yet, so "in CI" describes what is set up, not a result. The
conformance suite compares the pixels that a backend draws and opens real windows.

## Limitations

Not implemented yet:

- Text fields, scroll containers and virtualized lists. The events for them exist.
  Off-screen boxes are not drawn, but they are still evaluated and laid out.
- Accessibility: neither backend offers anything. It needs UI Automation on Windows,
  NSAccessibility on macOS and AT-SPI on Linux.
- Native menu bars and system tray icons.
- Shortcuts that work regardless of the focus.
- Absolute positioning, wrapping flex lines, grids, baseline alignment and animation.

Restrictions of what exists:

- The built-in fonts (Go fonts) cover Latin, Greek and Cyrillic. Other scripts
  need a font in `WindowOptions.Fonts`. System fonts are not looked up.
- Color emoji are not drawn. Right-to-left text is ordered correctly, but interfaces are
  not mirrored.
- Clipping is rectangular, even for boxes with rounded corners.
- `Opacity` applies to each descendant separately, so overlapping translucent
  children show through each other.
- Shadows approximate a gaussian blur.
- Images are limited to 8190 pixels per side.
- Popups have black instead of transparent corners on X11 without a compositor. Wayland
  shows menus only in response to input.
- With SDL on X11, the wheel scrolls in whole notches, and touch is not supported.

## Performance

Measured on Linux/arm64 in a 12-core VM with Go 1.26.12. Except for the last two rows, the
numbers cover everything up to the finished drawing commands, using the headless backend.

| Benchmark | Time | Allocated |
| --- | --- | --- |
| Frame in which nothing changed | 18 ns | 0 |
| Counter: state change to drawing commands | 1.9 µs | 5.0 kB |
| 1000 rows (8000 components), all evaluated | 1.6 ms | 5.2 MB |
| 1000 memoized rows, one changed | 0.14 ms | 0.4 MB |
| 1000 memoized rows, order reversed | 0.39 ms | 0.5 MB |
| Layout of 1000 rows from scratch | 0.44 ms | 66 kB |
| Ebitengine: submit 3000 commands, 1000 of them text | 2.7 ms | 1.0 MB |
| The same including rendering, by a *software* renderer | 15 ms | |

An idle window blocks until there is an event and used no measurable CPU time, with either
backend.

```sh
go test -run xxx -bench . ./ui ./internal/layout
GOREACTGUI_GUI=loop go test -run xxx -bench . ./backend/ebitengine   # needs a display
```

## Development

```sh
go fmt ./... && go vet ./... && go test ./...
go test -race ./...   # this one does need a C compiler
GOREACTGUI_GUI=conformance go test ./backend/ebitengine   # opens a window
GOREACTGUI_GUI=conformance go test ./backend/sdl          # opens several
```

| Folder | Content |
| --- | --- |
| `ui` | The public API |
| `backend` | The contract for backends, the backends, and tools for writing and testing them |
| `internal` | Component runtime, layout, text and scene |
| `examples`, `docs` | [Architecture](docs/architecture.md) and [backend guide](docs/backends.md) |

## Roadmap

- [x] Components, layout, state, GPU rendering
- [x] Keyed reconciliation, effects, context, batched updates
- [x] Exchangeable backends, headless testing, keyboard focus
- [x] Several windows, popups, dialogs, clipboard, SDL backend
- [ ] Test on real Windows, macOS and Linux desktops, then make SDL the default
- [ ] Text fields with input methods, form controls, scroll areas, todo application
- [ ] Virtualized lists, accessibility, component gallery

## License

No license has been chosen yet. Until then, the usual copyright applies and others may not
use or distribute the code. The SDL library in `backend/sdl` is under the
[zlib license](backend/sdl/internal/libsdl/LICENSE-SDL.txt). The built-in Go fonts and the
other dependencies have licenses of their own.
