# GoReactGUI

A GUI framework for desktop applications in Go, inspired by React. You describe the
interface with ordinary Go functions, and it updates itself when state changes. Drawing
happens on the GPU. There is no web view, no JavaScript and no CGO: `go build` creates a
single file for Windows, macOS or Linux.

```sh
go install github.com/mcisback/go-react-gui/greg@latest
greg new DesktopTODOListApp
cd DesktopTODOListApp
greg dev
```

![Two example applications in four themes](docs/images/apps.png)

> **Status: early.** The foundation works and is tested automatically on
> Windows, macOS and Linux, but hardly anybody has used it by hand yet. The API may still change. See
> [What is tested](#what-is-tested) and [Limitations](#limitations).

**Contents:** [Features](#features) · [A complete application](#a-complete-application) ·
[Installation](#installation) · [Examples](#examples) · [Documentation](#documentation) ·
[A tour](#a-tour) · [Backends](#backends) · [Limitations](#limitations) ·
[Performance](#performance) · [How it works](#how-it-works) · [Development](#development) ·
[Roadmap](#roadmap) · [License](#license)

## Features

- **Components and hooks:** typed props, local state, effects, context and keyed lists. Hooks may be
  called in conditions, and there are no stale closures.
- **More than 60 components:** inputs, selections, sliders, dates, forms, tabs, menus, a command palette,
  dialogs, notifications, tables with 100,000 rows, trees, a file explorer and more. All of them work with
  the keyboard.
- **Charts:** lines, areas, bars, points, candles, pies and heat maps, with a million values if necessary.
- **Icons and free drawing** with lines, curves and areas.
- **Packages with an icon** for macOS, Windows and Linux, made with one command on any system.
- **A command line tool** that creates projects, generates code, and applies changes while you work.
- **Themes in SCSS:** Shadcn, Bootstrap 4, Bulma, macOS and Windows 11 styles, each light and dark,
  and your own. Stylesheets are compiled to Go, and components can have private ones.
- **Effects on the GPU:** transitions, keyframes, shadows, gradients, blur.
- **Flexbox-like layout** that responds to the size of the window.
- **Desktop integration:** several windows, native dialogs, clipboard, and the light or dark mode of
  the system. Some of it depends on the [backend](#backends).
- **Safe concurrency:** update state from any goroutine.
- **Testable:** whole applications run in unit tests, without a display.
- **Economical:** idle windows use no CPU.
- **Forgiving:** a panic in one component does not end the application.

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

`Counter` is an ordinary function. Clicking a button changes `count`, which evaluates `Counter` again,
and only the text that differs is drawn anew. There is nothing to update by hand.

## Installation

You need Go 1.25 or newer, and no C compiler.

```sh
go install github.com/mcisback/go-react-gui/greg@latest
greg new MyApp
```

[greg](docs/greg.md) is the command line tool of GoReactGUI. It creates projects, generates code, runs the application
while you change it, and makes packages. You can also
[download](https://github.com/mcisback/go-react-gui/releases/latest) it. To use the framework in a module that exists already:

```sh
go get github.com/mcisback/go-react-gui/ui
go get -tool github.com/mcisback/go-react-gui/greg   # compiles stylesheets; optional
```

Applications cross-compile with `GOOS` and `GOARCH` as usual. Windows and macOS need nothing
else. Linux needs the graphics libraries that desktop installations normally have: OpenGL
and the client libraries of X11 or Wayland.
[Getting started](docs/getting-started.md) goes through everything step by step.

## Examples

Clone the repository and start one. Always run the folder, not a single file.

| Command | Shows |
| --- | --- |
| `go run ./examples/tasks` | **A complete task manager:** lists, search, editing, undo, keyboard, saving, all themes |
| `go run ./examples/budget` | **A complete expense tracker:** charts, form with validation, budgets, all themes |
| `go run ./examples/gallery` | **All components,** live, with search and the source of each example |
| `go run ./examples/showcase` | Themes and effects |
| `go run ./examples/shopping` | The result of the [tutorial](docs/getting-started.md) |
| `go run ./examples/hello-world` | The smallest useful application |
| `go run ./examples/counter` | State, reusable components, themes |
| `go run ./examples/lifecycle` | Effects, goroutines, keyed lists, contained errors |
| `go run ./examples/input` | Keyboard, wheel, clipboard, window functions |
| `go run ./examples/windows` | Menus, several windows, dialogs |

`tasks`, `budget`, `gallery`, `showcase` and `input` accept `-backend ebitengine`. All but the last also accept
`-theme "Windows 11"` and `-mode dark`.

## Documentation

| | |
| --- | --- |
| [Getting started](docs/getting-started.md) | A tutorial from an empty folder to a tested application |
| [greg](docs/greg.md) | The command line tool: projects, generated code, live changes, packages |
| [Components, state and effects](docs/components.md) | How the framework thinks; also for people who know React |
| [Widgets](docs/widgets.md) | The basic elements, and how to build your own |
| [Component catalog](docs/components-catalog.md) | Menus, dialogs, tables, dates, forms and more; also what is planned |
| [Layout](docs/layout.md) | Sizes, space, scrolling, typical arrangements |
| [Styling](docs/styling.md) | Themes, SCSS, animations, effects, and all supported properties |
| [Input and focus](docs/input.md) | Pointer, keyboard, shortcuts, text |
| [Windows, popups and dialogs](docs/windows.md) | Also the clipboard and what backends support |
| [Icon and packaging](docs/packaging.md) | An application for the Dock, the Explorer and menus |
| [Testing](docs/testing.md) | Components and whole applications without a display |
| [Recipes](docs/recipes.md) | Loading, saving, undo, forms, dropdowns, messages |
| [Troubleshooting](docs/troubleshooting.md) | Messages and surprises, with their causes |
| [Changelog](CHANGELOG.md) | What is new in each version |
| [Architecture](docs/architecture.md), [backends](docs/backends.md), [contributing](CONTRIBUTING.md) | For work on the framework itself |

`go doc github.com/mcisback/go-react-gui/ui` shows the reference. All examples in the documentation are
compiled by a test.

## A tour

![The gallery of components in four themes](docs/images/gallery.png)

<!-- given: func Settings(ctx ui.Context) ui.Node { return nil } -->
<!-- given: func App(ctx ui.Context) ui.Node { return nil } -->
<!-- given: func save() {} -->
<!-- given: var settingsOpen, menuOpen ui.State[bool] -->

### Components, conditions and lists

Components take typed props. Conditions and lists are plain Go; keys tie the state of a row to its
item:

```go
type Item struct {
	ID    int
	Label string
}

type RowProps struct {
	Item     Item
	OnRemove func()
}

func Row(ctx ui.Context, p RowProps) ui.Node {
	open := ui.UseState(ctx, "open", false)

	var details ui.Node // nil renders nothing
	if open.Get() {
		details = ui.Text("Details")
	}
	return ui.Column(ui.StackProps{Gap: 4},
		ui.Button(p.Item.Label, func() { open.Set(!open.Get()) }),
		details)
}

func List(ctx ui.Context, items []Item) ui.Node {
	var rows []ui.Node
	for _, item := range items {
		rows = append(rows, ui.Keyed(item.ID, ui.ComponentWith(Row, RowProps{Item: item})))
	}
	return ui.ScrollView(ui.ScrollProps{Gap: 8}, rows...)
}
```

### Hooks

| Hook | Purpose |
| --- | --- |
| `UseState(ctx, id, initial)` | State with `Get`, `Set` and atomic `Update`, usable from any goroutine |
| `UseEffect(ctx, id, fn, deps)` | Side effects with cleanup; deps are `Once()`, `On(values...)` or `Always()` |
| `UseMemo(ctx, id, fn, deps)` | Cached computation |
| `UseRef(ctx, id, initial)` | Mutable value that does not cause updates |
| `UseContext(ctx, c)` | Value from the nearest `c.Provide(value, children...)`; declare with `NewContext` |
| `UseTheme`, `UseWindow`, `UseFocus` | Tokens of the theme, the window, and a handle for moving the focus |

This loads something in the background. No locks and no callbacks to the UI thread are needed:

<!-- given: func fetch() string { return "" } -->

```go
text := ui.UseState(ctx, "text", "Loading…")
ui.UseEffect(ctx, "load", func() func() {
	go func() { text.Set(fetch()) }()
	return nil
}, ui.Once())
```

More: [Components, state and effects](docs/components.md).

### Forms and keyboard

```go
name := ui.UseState(ctx, "name", "")
field := ui.UseFocus(ctx, "field") // field.Focus() moves the focus there

ui.TextField(ui.TextFieldProps{
	Value: name.Get(), OnChange: name.Set, OnSubmit: save,
	Placeholder: "Name", Invalid: name.Get() == "", Handle: field,
})
```

Controls show the value they are given and report what the user wants. Boxes have handlers for the
pointer, the wheel, keys and text, and `OnShortcut` for the whole window. More:
[Widgets](docs/widgets.md), [Input and focus](docs/input.md).

### Themes and stylesheets

![The same application in four of the built-in themes](docs/images/themes.png)

```go
var theme = themes.Shadcn()

func main() {
	ui.Run(ui.WindowOptions{Title: "App", Theme: theme}, App)
}

func goDark() { theme.SetMode(ui.ThemeDark) } // at any time; nothing loses its state
```

Without a theme, applications get a neutral one that follows the light or dark appearance of
the system. Your own theme is an SCSS file that extends a built-in one:

```scss
@use "goreactgui/themes/bootstrap4-blue" with ($primary: #7c3aed);

button { font-weight: 600; }

.card {
  transition: transform 180ms ease-out;
  &:hover { transform: translateY(-4px); }
}

@media (max-width: 900px) {
  .dashboard { flex-direction: column; }
}
```

```sh
greg styles build
```

compiles it to Go code, so applications contain no Sass. What the framework does not support is an error
with the line in your file. Single elements can also be styled in Go, which has priority:

```go
ui.Box(ui.BoxProps{
	Classes: []string{"card"},
	Style:   ui.Style{Width: ui.Px(300), Padding: ui.Insets(16), Background: ui.Hex("#18181B")},
}, ui.Text("Hello world"))
```

![Gradients, translucent layers and blur](docs/images/effects.png)

More: [Styling](docs/styling.md).

### Windows and menus

![A menu with a submenu, and a second window that shares state](docs/images/windows.png)

Further windows and popups are part of the component tree. State, context and themes reach into
them, and they are open for as long as they are rendered:

```go
var settings, menu ui.Node
if settingsOpen.Get() {
	settings = ui.SubWindow(ui.WindowProps{
		Title:   "Settings",
		OnClose: func() { settingsOpen.Set(false) },
	}, ui.Component(Settings))
}
if menuOpen.Get() {
	menu = ui.Popup(ui.PopupProps{Classes: []string{"menu"}, OnDismiss: func() { menuOpen.Set(false) }},
		ui.Button("Settings", func() { settingsOpen.Set(true) }))
}
```

More: [Windows, popups and dialogs](docs/windows.md).

### Tests

```go
func TestCounter(t *testing.T) {
	b := headless.New(func(w *headless.Window) {
		w.Click("Increment")
		if w.Text() != "Count: 1|Increment|Reset" {
			t.Error(w.Text())
		}
	})
	if err := ui.Run(ui.WindowOptions{Backend: b}, Counter); err != nil {
		t.Fatal(err)
	}
}
```

More: [Testing](docs/testing.md).

## Backends

Drawing and windowing sit behind the public package `backend`, and
`WindowOptions.Backend` selects the implementation. The default is SDL 3. To use the other one:

```go
import "github.com/mcisback/go-react-gui/backend/ebitengine"

ui.Run(ui.WindowOptions{Title: "App", Backend: ebitengine.New()}, App)
```

| | `backend/sdl` (default) | `backend/ebitengine` |
| --- | --- | --- |
| Several windows | yes | no: `SubWindow` reports `ui.ErrUnsupported` |
| Popups | native, can extend beyond the window | inside the window |
| Message and file dialogs | yes | no: `ui.ErrUnsupported` |
| Linux | X11 and Wayland | X11 or XWayland |
| Clipboard (text) | yes | yes; at most 256 kB on Linux |
| Input methods | commits text; the text being composed is shown by the system | no |
| Implementation | C library, included precompiled and called without CGO | Go |

SDL is included for Windows, macOS and Linux on amd64 and arm64. Elsewhere, Ebitengine is the
default. At its first start, an application with SDL unpacks the library (1 to 3 MB) to the
user's cache folder; the environment variable `GOREACTGUI_SDL` selects another file. macOS
applications with a hardened runtime need the entitlement that allows libraries signed by
others. File dialogs on Linux need a desktop portal or `zenity`.

Components stay the same with every backend. [Windows, popups and dialogs](docs/windows.md) shows how
to use these features and how to find out what is available. To write your own backend, see
[docs/backends.md](docs/backends.md).

### What is tested

| | Linux X11 | Linux Wayland | Windows | macOS |
| --- | --- | --- | --- | --- |
| Compiles, `go vet` | yes | yes | yes | yes |
| Conformance suite, Ebitengine | yes | – | yes, with DirectX | yes, with Metal |
| Conformance suite, SDL | yes | yes, on Sway | yes | yes |
| Used by a person | **not yet** | **not yet** | **not yet** | **not yet** |

The conformance suite opens real windows and compares the pixels that a backend draws. It runs
in CI on Windows, macOS and Linux (X11) for every push; Wayland was tested by hand. It cannot
simulate native input, so mouse and keyboard were tried only on Linux, with simulated events.

## Limitations

Not implemented yet:

- Docking, code and rich text editors, and more; see what is
  [planned](docs/components-catalog.md#planned).
- Accessibility: neither backend offers anything. It needs UI Automation on Windows,
  NSAccessibility on macOS and AT-SPI on Linux.
- Native menu bars and system tray icons.
- Baseline alignment, and grids with columns of different width.
- Radial gradients and text shadows. The system's settings for reduced motion and high contrast
  are not read; applications can set them.

Restrictions of what exists:

- The built-in fonts (Go fonts) cover Latin, Greek and Cyrillic. Other scripts
  need a font in `WindowOptions.Fonts`. System fonts are not looked up.
- Color emoji are not drawn. Right-to-left text is ordered correctly, but interfaces are
  not mirrored.
- Clipping is rectangular, even for boxes with rounded corners.
- `opacity` applies to each descendant separately, so overlapping translucent
  children show through each other, unless `isolation: isolate` is set.
- Shadows approximate a gaussian blur.
- Images are limited to 8190 pixels per side.
- Popups have black instead of transparent corners on X11 without a compositor. Wayland
  shows menus only in response to input.
- With SDL on X11, the wheel scrolls in whole notches, and touch is not supported.

## Performance

Measured on Linux/arm64 in a 12-core VM with Go 1.26.12. Except for the last three rows, the
numbers cover everything up to the finished drawing commands, using the headless backend.

| Benchmark | Time | Allocated |
| --- | --- | --- |
| Frame in which nothing changed | 56 ns | 0 |
| Counter: state change to drawing commands | 1.5 µs | 2.6 kB |
| 1000 rows (4000 elements), all evaluated | 1.0 ms | 3.5 MB |
| 1000 memoized rows, one changed | 0.13 ms | 0.4 MB |
| Layout of 1000 rows from scratch | 0.42 ms | 66 kB |
| Style of an element, cached | 0.11 µs | 0 |
| Pointer moves across two of 1000 buttons | 0.21 ms | 9 kB |
| Light to dark for 1000 rows | 0.9 ms | 19 kB |
| Data grid with 100,000 rows: scroll by ten rows, twice | 0.22 ms | 0.6 MB |
| One step of 100 animations | 18 µs | 75 kB |
| Ebitengine: submit 3000 commands, 1000 of them text | 2.4 ms | 1.0 MB |
| The same including rendering, by a *software* renderer | 15 ms | |
| Blur behind 400 × 300 pixels, by the same renderer | 7 to 9 ms | |

An idle window blocks until there is an event and used no measurable CPU time, with either
backend.

```sh
go test -run xxx -bench . ./ui ./widgets ./style ./internal/layout
GOREACTGUI_GUI=loop go test -run xxx -bench . ./backend/ebitengine   # needs a display
```

## How it works

```text
input ─▶ handlers ─▶ state ─▶ components ─▶ differences ─▶ styles ─▶ layout ─▶ commands ─▶ GPU
                              ui, runtime                  style    layout    scene       backend
```

Each step runs only if something it depends on has changed. Hovering a button starts at the styles,
scrolling repaints, and a frame in which nothing happened costs some nanoseconds. The framework shapes
text and turns the interface into a list of simple drawing commands; a backend shows them.
[Architecture](docs/architecture.md) explains the parts and the reasons behind them.

| Folder | Content |
| --- | --- |
| [`ui`](ui) | The public API: components, hooks and basic elements |
| [`widgets`](widgets), [`charts`](charts), [`files`](files), [`icons`](icons) | Ready-made components, charts, file explorer and icons |
| [`themes`](themes), [`style`](style) | Built-in themes, and compiled stylesheets at run time |
| [`greg`](greg), [`devstyles`](devstyles) | The command line tool, and reloading of styles during development |
| [`backend`](backend) | The contract for backends, three backends, and tools for writing and testing them |
| [`internal`](internal) | Component runtime, layout, text, scene, engine, Sass processing |
| [`examples`](examples), [`docs`](docs) | Applications and documentation |

## Development

```sh
go vet ./... && go test ./...
go test -race ./...   # this one does need a C compiler
go generate ./...     # after changing stylesheets
```

[CONTRIBUTING.md](CONTRIBUTING.md) describes the tests that open windows, and how to add a widget, a
style property or a theme.

## Roadmap

- [x] Components, state, effects, context, layout, GPU rendering
- [x] Exchangeable backends, headless testing
- [x] Several windows, popups, dialogs, clipboard, SDL as the default backend
- [x] Themes, SCSS stylesheets, responsive layout, animations, blur
- [x] Text field, form controls, scrolling, complete example applications
- [ ] More use on real Windows, macOS and Linux desktops
- [x] Component library: forms, menus, dialogs, dates, data grid, tree
- [x] Charts, file explorer
- [x] Application icons, packages for macOS, Windows and Linux
- [x] Command line tool with templates, generators and live changes
- [ ] Drag and drop, docking, code editor
- [ ] Input methods with a preview in the text
- [ ] Accessibility

## License

[MIT](LICENSE). You may use GoReactGUI in open and in commercial applications.

Applications also contain SDL, the Go fonts and some libraries, all under permissive licenses that
ask for a notice. Ship [THIRD_PARTY_LICENSES.md](THIRD_PARTY_LICENSES.md) with your application; it
contains all texts.
