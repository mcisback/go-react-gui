<h1 align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/logo-big-dark.png">
    <img src="assets/logo-big.png" width="560" alt="GoReactGUI">
  </picture>
</h1>

A framework for desktop applications in Go, inspired by React. You describe the interface with ordinary Go functions, and it
updates itself when something changes. It draws on the graphics card, without a web view, without JavaScript and **without CGO**:
the result is a single file for Windows, macOS or Linux.

```sh
go install github.com/mcisback/go-react-gui/greg@latest
greg new DesktopTODOListApp
cd DesktopTODOListApp
greg dev
```

![Two example applications in four themes](docs/images/apps.png)

**You have never used it?** Start with [Install everything](docs/tutorials/01-install.md). In ten minutes, you have your first window, and after
[the second tutorial](docs/tutorials/02-first-application.md) you know the ideas behind it.

> **Status: early.** Everything here works and is tested automatically on Windows, macOS and Linux, but it has hardly been used by hand yet, and the API
> may still change. See [What is tested](#what-is-tested) and [Limitations](#limitations).

**Contents:** [Why?](#why) · [Compared with Electron, Tauri, Wails and Fyne](#compared-with-electron-tauri-wails-and-fyne) · [A complete application](#a-complete-application) · [Installation](#installation) ·
[Tutorials](#tutorials) · [Documentation](#documentation) · [greg](#greg-the-command-line-tool) · [Examples](#examples) · [A tour](#a-tour) · [Controllers](#controllers) ·
[Backends](#backends) · [Limitations](#limitations) · [Performance](#performance) · [How it works](#how-it-works) ·
[Development](#development) · [Roadmap](#roadmap) · [License](#license)

## Why?

- **You only need Go.** No C compiler, no Node.js, no browser. One command makes applications for all three systems, on any of them.
- **You describe, it updates.** There is no "change the text of this label". Components, state and hooks work like in React, with typed properties, and without its traps: hooks may be called in conditions, and
  there are no outdated closures.
- **More than 100 components are ready:** inputs, forms, menus, dialogs, tables with 100,000 rows, trees, calendars, charts with a million values, a file explorer. All of them can be used with the keyboard.
  [See them all](docs/widgets/README.md).
- **It looks good.** [16 themes](docs/themes.md), light and dark: Liquid Glass, Material 3 and its expressive variant, macOS, Windows 11, GNOME, KDE, Shadcn, Carbon, Ant Design, Mantine, Primer, Bootstrap, Bulma. Or your own in SCSS, with transitions, shadows, gradients and blur.
- **It is quick to work with.** `greg dev` shows changes of styles at once, and restarts after changes of code. `greg make:component LoginForm` writes the first version for you, with fields, checks, and a controller for the logic if you want one. Then it explains how to use it.
- **You can look inside.** `greg dev -inspector` opens developer tools as in a browser: point at anything to see its component, box, styles and states, and [change them live](docs/inspector.md). Releases never contain it.
- **It can be tested.** Whole applications run in unit tests, in milliseconds and without a display.
- **It behaves.** Idle windows use no CPU, states can be set from any goroutine, and a panic in one component does not end the application.

## Compared with Electron, Tauri, Wails and Fyne

Every other framework asks you to give something up. With Electron, Tauri and Wails, your application is a website in a window: you write it in HTML, CSS and JavaScript, and then connect it with the language that does the
work. Fyne stays in Go, but it needs a C compiler, and you update the widgets yourself.

**GoReactGUI is the only one of the five that asks for none of that:** one language, no browser, no C compiler, components and state like in React, and more than 100 ready-made components that fit together.

| | **GoReactGUI** | Electron | Tauri | Wails | Fyne |
| --- | --- | --- | --- | --- | --- |
| You write | **Go, and nothing else** | JavaScript, HTML, CSS | Rust, JavaScript, HTML, CSS | Go, JavaScript, HTML, CSS | Go |
| What draws the window | **its own GPU renderer, the same on every system** | Chromium, in every application | the browser of the system: Chromium on Windows, WebKit on macOS and Linux | as with Tauri | its own GPU renderer |
| You install | **Go** | Node.js | Rust, C++ build tools or Xcode tools, WebKitGTK on Linux | Go, usually npm; Xcode tools on macOS; gcc and WebKitGTK on Linux | Go and a C compiler |
| Applications for all three systems from one computer | **`greg package -target macos,windows,linux`** | yes, with Electron Packager | Windows from elsewhere only ["as a last resort"](https://v2.tauri.app/distribute/windows-installer/) | [with Docker](https://v3.wails.io/guides/build/cross-platform) for macOS and Linux | [with a C compiler for each system](https://docs.fyne.io/started/cross-compiling/), or Docker |
| The interface | **follows the state, as in React** | follows the state with a web framework of your choice | as with Electron | as with Electron | you change widgets, or bind data to them |
| Components | **100+ included: forms, data grid, charts, dates, file explorer, command palette** | you choose web libraries, and combine them | as with Electron | as with Electron | included: forms, lists, table, tree; no charts |
| Look | **SCSS with live changes, and [16 themes](docs/themes.md), from Material 3 to macOS, Windows 11, GNOME and KDE** | CSS | CSS | CSS | a theme in Go |
| Looking inside while it runs | **[the inspector](docs/inspector.md): components, boxes, styles and states, all of which you can change live** | the developer tools of Chromium, for the web part | those of the system's browser, for the web part | as with Tauri | layout debugging |

### The same application, measured

A window with a text and a button that counts, built with each of them for release:

| | **GoReactGUI** | Electron | Tauri | Wails | Fyne |
| --- | --- | --- | --- | --- | --- |
| Size of what you ship | **8.3 MB** | 290 MB | 3.5 MB + browser of the system | 9.2 MB + browser of the system | 22 MB |
| Memory, all processes | **137 MB** | 293 MB | 341 MB | 390 MB | 136 MB |
| Processes | **1** | 6 | 3 | 8 | 1 |
| From the start until you see it | **0.13 s** | 0.13 s | 0.20 s | 0.19 s | 0.10 s |

**35 times smaller than Electron, and less than half the memory of everything with a browser.** Tauri has the smallest file, because the browser is not in it. In memory, it is there again. Fyne needs as little memory and opens a blink earlier, but its file is almost three times as large.

<sub>Electron 45.8.3, Tauri 2.13.1, Wails 3.2.0 and Fyne 2.8.5, in December 2026, on Linux/arm64 in a virtual machine without a graphics card, so all of them drew in software. Median of several runs; memory that processes share is counted once. Other systems give other numbers. Measure it
yourself with [`benchmarks/comparison`](benchmarks/comparison).</sub>

### What that means every day

**A click is a function call.** With Electron, reading a file on a click takes code in three places: the page, a preload script, and the main process. With Tauri and Wails, the call goes from JavaScript to another language and back. Here, it is this:

<!-- given: func readNotes() string { return "" } -->

```go
notes := ui.UseState(ctx, "notes", "")
open := func() { notes.Set(readNotes()) }

return ui.Column(
	ui.Button("Open", open),
	ui.Text(notes.Get()),
)
```

- **You come from Electron?** Keep what you like: components, state, stylesheets, changes that appear at once. Leave the 280 MB, and the second language, behind.
- **You come from Tauri or Wails?** The window looks the same on every system, because the same code draws it. There are no versions of a browser to test, and no bridge between two languages.
- **You come from Fyne?** No C compiler anymore, so every system is one flag away. The interface follows your data by itself, stylesheets change it while it runs, and data grid, charts and file explorer are already there.

**When is another one the better choice?** If you already have a web application, Electron and Tauri can show it. If you need phones, look at Tauri or Fyne. And if people depend on a screen reader, keep in mind that its support here is [new](#limitations). For a desktop application in Go, start here:

```sh
go install github.com/mcisback/go-react-gui/greg@latest
greg new MyApp
```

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

	increment := func() { count.Set(count.Get() + 1) }
	reset := func() { count.Set(0) }

	label := ui.Text(fmt.Sprintf("Count: %d", count.Get()))
	incrementButton := ui.Button("Increment", increment)
	resetButton := ui.Button("Reset", reset)

	return ui.ColumnWithProps(ui.StackProps{Gap: 16, Padding: 24, Align: ui.AlignStart},
		label,
		incrementButton,
		resetButton,
	)
}

func main() {
	if err := ui.Run(ui.WindowOptions{Title: "Counter", Width: 800, Height: 600},
		Counter,
	); err != nil {
		log.Fatal(err)
	}
}
```

`Counter` is an ordinary function. Clicking a button changes `count`, which evaluates `Counter` again,
and only the text that differs is drawn anew. There is nothing to update by hand. Functions and elements have
names here, so that the end shows the arrangement at a glance; writing everything in one expression
[works just as well](docs/components.md#names-for-functions-and-elements). [The tutorial](docs/tutorials/02-first-application.md) explains every line.

**The rule for names:** `ui.Column(a, b)` takes only content. `ui.ColumnWithProps(ui.StackProps{Gap: 8}, a, b)` takes properties first. It is the same for `Row`, `Box`, `Text`, `Button`, `Card` and
[others](docs/components.md#components-and-props), and for your own components: `ui.Component(Clock)` and `ui.ComponentWithProps(Greeting, GreetingProps{Name: "Ada"})`.

## Installation

You need [Go](https://go.dev/dl) 1.25 or newer, and no C compiler.

```sh
go install github.com/mcisback/go-react-gui/greg@latest
greg doctor   # checks whether everything is there
greg new MyApp
```

If the terminal does not find `greg`, add the folder of Go programs to your `PATH`: `export PATH="$PATH:$(go env GOPATH)/bin"`. There are also
[downloads](https://github.com/mcisback/go-react-gui/releases/latest) for all systems, and it works without installation: `go run github.com/mcisback/go-react-gui/greg@latest new MyApp`.
[Install everything](docs/tutorials/01-install.md) helps if something goes wrong.

**Without greg**, or in a module that exists already:

```sh
go get github.com/mcisback/go-react-gui/ui
go get -tool github.com/mcisback/go-react-gui/greg   # compiles stylesheets; optional
```

[Getting started without greg](docs/getting-started.md) shows every step.

Windows and macOS need nothing else. Linux needs the graphics libraries that desktops normally have: OpenGL, and the client libraries of X11 or Wayland.

## Tutorials

Step by step, with every line of code. Each one builds a complete application. A program follows them regularly, so they work.

| | | |
| --- | --- | --- |
| [<img src="docs/images/tutorials/water-components.png" width="280" alt="Two counters">](docs/tutorials/02-first-application.md)<br>**[First application](docs/tutorials/02-first-application.md)**<br>components, state, styles | [<img src="docs/images/tutorials/todo-done.png" width="280" alt="A to-do list">](docs/tutorials/03-todo-list.md)<br>**[To-do list](docs/tutorials/03-todo-list.md)**<br>lists, input, saving | [<img src="docs/images/tutorials/contacts-table.png" width="280" alt="A table">](docs/tutorials/04-contacts.md)<br>**[Contacts](docs/tutorials/04-contacts.md)**<br>tables, forms, dialogs |
| [<img src="docs/images/tutorials/budget-overview.png" width="280" alt="Numbers and charts">](docs/tutorials/05-budget-dashboard.md)<br>**[Budget](docs/tutorials/05-budget-dashboard.md)**<br>pages, charts, shared data | [<img src="docs/images/tutorials/editor-menu.png" width="280" alt="A menu">](docs/tutorials/06-text-editor.md)<br>**[Text editor](docs/tutorials/06-text-editor.md)**<br>menus, shortcuts, file dialogs | [<img src="docs/images/tutorials/github-found.png" width="280" alt="Data of a project">](docs/tutorials/07-loading-data.md)<br>**[Loading data](docs/tutorials/07-loading-data.md)**<br>goroutines, errors, canceling |
| [<img src="docs/images/tutorials/notes-windows.png" width="280" alt="Two windows">](docs/tutorials/08-several-windows.md)<br>**[Several windows](docs/tutorials/08-several-windows.md)**<br>that share their data | [<img src="docs/images/tutorials/dial.png" width="280" alt="Three dials">](docs/tutorials/09-your-own-component.md)<br>**[Your own component](docs/tutorials/09-your-own-component.md)**<br>drawing, mouse, keyboard | [<img src="docs/images/tutorials/look-dark.png" width="280" alt="A dark violet theme">](docs/tutorials/10-your-own-look.md)<br>**[Your own look](docs/tutorials/10-your-own-look.md)**<br>themes, dark mode |

Also: [Install everything](docs/tutorials/01-install.md), [a file manager](docs/tutorials/11-file-manager.md), [a board with cards](docs/tutorials/13-board.md) that can be dragged, [controllers](docs/tutorials/14-controllers.md), [a login form](docs/tutorials/15-login-form.md)
that works or fails, and [publishing](docs/tutorials/12-publishing.md) with an icon and packages for all systems.

## Documentation

| | |
| --- | --- |
| **Learn** | |
| [Tutorials](docs/tutorials/README.md) | Step by step, from the installation to publishing |
| [Components, state and effects](docs/components.md) | How the framework thinks; also for people who know React |
| **Look something up** | |
| [Widget guide](docs/widgets/README.md) | Every component with a picture, code and advice |
| [Recipes](docs/recipes.md) | "How do I …?": loading, saving, undo, pages, sharing state |
| [Reference](docs/reference/README.md) | Every option of everything, generated from the source |
| [Troubleshooting](docs/troubleshooting.md) | Messages and surprises, with their causes |
| **Topics** | |
| [greg](docs/greg.md) | The command line tool |
| [Layout](docs/layout.md) | Sizes, space, scrolling, typical arrangements |
| [Built-in themes](docs/themes.md) | A picture of each one, in light and dark mode |
| [Styling](docs/styling.md) | Themes, SCSS, animations, effects, and all supported properties |
| [Controllers](docs/controllers.md) | The logic of a component in a file of its own, and events between components |
| [The inspector](docs/inspector.md) | Point at something, see its component, box, styles and states, and change them live |
| [Finding mistakes](docs/debugging.md) | What happened, who handled it, and what that changed: for people and for agents |
| [Input and focus](docs/input.md) | Pointer, keyboard, shortcuts, text |
| [Drag and drop](docs/drag-and-drop.md) | Lists, boards, trees, files from other applications |
| [Windows, popups and dialogs](docs/windows.md) | Also the clipboard, and what backends support |
| [Icon and packaging](docs/packaging.md) | An application for the Dock, the Explorer and menus |
| [Signing](docs/signing.md) | So that Windows and macOS trust your application: cost, and every step |
| [Testing](docs/testing.md) | Components and whole applications without a display |
| **Work on the framework** | |
| [Architecture](docs/architecture.md), [backends](docs/backends.md), [contributing](CONTRIBUTING.md), [changelog](CHANGELOG.md) | |

All examples in the documentation are compiled by a test.

## greg, the command line tool

| Command | |
| --- | --- |
| `greg new Notes -template sidebar` | creates a project that runs; templates `starter`, `sidebar`, `blank` |
| `greg dev` | runs it, and applies changes while you work |
| `greg make:component LoginButton` | creates a component in a folder of its own. It recognizes the button in the name, asks what you want, and tells you how to use it. That works for all ready-made components |
| `greg make:component LoginForm -controller` | puts the logic into a file of its own, with a method for each event: `OnSubmit`, `OnSuccess`, `OnFailure`. With `-style`, it also gets a stylesheet |
| `greg make:page`, `form`, `dialog`, `window`, `store` … | generates other code |
| `greg dev -inspector` | opens a second window that shows what each thing on screen is, and lets you change it live: component, box, styles, states. [Like in a browser](docs/inspector.md), and never part of a release |
| `greg dev -trace`, `greg events`, `greg drive` | shows what happens, who handles what, and uses the application without a window |
| `greg list:components`, `greg list:widgets` | shows what there is, in your project and ready-made |
| `greg test`, `greg build` | runs the tests; compiles to a single file |
| `greg package -target macos,windows,linux` | makes applications with an icon, for any system on any system |
| `greg icons arrow`, `greg themes` | finds built-in icons and themes |
| `greg doctor`, `greg upgrade` | looks for problems; uses the latest version of GoReactGUI, and adapts your code to it |

A project notes the version of greg that it needs, so everybody who works on it gets the same results. More: [greg](docs/greg.md), and [all commands with all flags](docs/reference/greg.md).

## Examples

Clone the repository and start one. Always run the folder, not a single file.

| Command | Shows |
| --- | --- |
| `go run ./examples/tasks` | **A complete task manager:** lists, search, editing, undo, keyboard, saving, all themes |
| `go run ./examples/budget` | **A complete expense tracker:** charts, form with validation, budgets, all themes |
| `go run ./examples/board` | **A board with cards:** drag and drop, also of files |
| `go run ./examples/controllers` | **Controllers:** a simple one, a login, and a search with undo; events between them |
| `go run ./examples/login` | The result of the [tutorial about controllers](docs/tutorials/14-controllers.md) |
| `go run ./examples/gallery` | **All components,** live, with search and the source of each example |
| `go run ./examples/showcase` | Themes and effects |
| `go run ./examples/shopping` | The result of [Getting started without greg](docs/getting-started.md) |
| `go run ./examples/hello-world` | The smallest useful application |
| `go run ./examples/counter` | State, reusable components, themes |
| `go run ./examples/lifecycle` | Effects, goroutines, keyed lists, contained errors |
| `go run ./examples/input` | Keyboard, wheel, clipboard, window functions |
| `go run ./examples/windows` | Menus, also at the top of the screen on macOS, several windows, dialogs, running only once |

`tasks`, `budget`, `gallery`, `showcase` and `input` accept `-backend ebitengine`. All but the last also accept
`-theme "Windows 11"` and `-mode dark`.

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
	return ui.ColumnWithProps(ui.StackProps{Gap: 4},
		ui.Button(p.Item.Label, func() { open.Set(!open.Get()) }),
		details,
	)
}

func List(ctx ui.Context, items []Item) ui.Node {
	var rows []ui.Node
	for _, item := range items {
		rows = append(rows, ui.Keyed(item.ID, ui.ComponentWithProps(Row, RowProps{Item: item})))
	}
	return ui.ScrollViewWithProps(ui.ScrollProps{Gap: 8}, rows...)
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
| `UseTheme`, `UseWindow` | Tokens of the theme; the window: title, size, dialogs of the system, clipboard |
| `UseFocus`, `UseScroll` | Handles for moving the focus and for scrolling from code |
| `UseCloseRequest(ctx, id, ask)` | Asks before the window closes, for example because of unsaved changes |
| `widgets.UseForm`, `widgets.UseToasts` | A form with validation; short messages |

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

### Controllers

In a small component, a function next to the button is enough, as in the counter above. When a component does more, a **controller** takes the logic into a file of its own: the state, and a method for each event. The component is then
only the view. That is optional, for each component. greg creates both files and connects them:

```sh
greg make:component LikeButton -controller
```

<img src="docs/images/controllers.png" width="520" alt="A greeting, a button that counts, a search field with a list of contacts, and a message with an Undo button">

These three are from [`examples/controllers`](examples/controllers). Start it with `go run ./examples/controllers`; the password is `secret`.

**1. A simple one.** `like_button_controller.go` says what happens:

<!-- from: examples/controllers/components/likebutton/like_button_controller.go -->
```go
// LikeButtonController is the logic of LikeButton: its state, and a method for each event.
type LikeButtonController struct {
	ui.Controller
	Likes ui.State[int]
	Liked ui.State[bool]
}

// NewLikeButtonController creates it. States that should not begin empty are set here.
func NewLikeButtonController() *LikeButtonController {
	return ui.NewController(&LikeButtonController{Likes: ui.StateOf(41)})
}

// OnClick runs on a click on the button.
func (c *LikeButtonController) OnClick() {
	if c.Liked.Get() {
		c.Likes.Set(c.Likes.Get() - 1)
	} else {
		c.Likes.Set(c.Likes.Get() + 1)
	}
	c.Liked.Set(!c.Liked.Get())
}
```

`like_button.go` says what is on screen, and which method handles the click:

<!-- from: examples/controllers/components/likebutton/like_button.go -->
```go
// LikeButton is the view: what is on screen, and which method handles which event.
func LikeButton(ctx ui.Context) ui.Node {
	c := ui.UseController(ctx, NewLikeButtonController)

	text := fmt.Sprintf("Like (%d)", c.Likes.Get())
	if c.Liked.Get() {
		text = fmt.Sprintf("You like this (%d)", c.Likes.Get())
	}
	return ui.Button(text, c.OnClick)
}
```

**2. A login.** The form calls these methods. An error of `OnSubmit` is shown below the fields, and leads to `OnFailure`:

<!-- from: examples/controllers/components/loginform/login_form_controller.go -->
```go
// Login contains what is entered.
type Login struct{ Username, Password string }

// LoggedIn is the event that the form sends when somebody has logged in.
type LoggedIn struct{ User string }

// LoginFormController is the logic of LoginForm.
type LoginFormController struct {
	ui.Controller
	Toasts widgets.Toasts // for messages in the corner
}

// NewLoginFormController creates it.
func NewLoginFormController() *LoginFormController {
	return ui.NewController(&LoginFormController{})
}

// Validate says what is wrong with the fields. Then nothing is submitted.
func (c *LoginFormController) Validate(v Login) widgets.Problems {
	p := widgets.Problems{}
	if v.Username == "" {
		p["username"] = "Enter your name"
	}
	if v.Password == "" {
		p["password"] = "Enter your password"
	}
	return p
}

// OnSubmit asks the server. It runs in the background, so the window does not freeze.
func (c *LoginFormController) OnSubmit(v Login) (widgets.Problems, error) {
	time.Sleep(300 * time.Millisecond) // stands for the server
	if v.Password != "secret" {
		return nil, errors.New("The user name or the password is wrong")
	}
	return nil, nil
}

// OnSuccess runs after OnSubmit has returned without an error.
func (c *LoginFormController) OnSuccess(v Login) {
	c.Toasts.Show(widgets.Toast{Tone: widgets.Success, Title: "Login success"})
	c.Emit(LoggedIn{v.Username}) // tells the application
}

// OnFailure runs after OnSubmit has returned an error. The form shows its text already.
func (c *LoginFormController) OnFailure(v Login, err error) {
	c.Toasts.Show(widgets.Toast{Tone: widgets.Danger, Title: "Login failed"})
}
```

<details>
<summary>The view: <code>login_form.go</code></summary>

<!-- from: examples/controllers/components/loginform/login_form.go -->
```go
// LoginForm is the view.
func LoginForm(ctx ui.Context) ui.Node {
	c := ui.UseController(ctx, NewLoginFormController)
	c.Toasts = widgets.UseToasts(ctx)

	form := widgets.UseForm(ctx, "form", widgets.FormOptions[Login]{
		Validate:  c.Validate,
		Submit:    c.OnSubmit,
		OnSuccess: c.OnSuccess,
		OnFailure: c.OnFailure,
	})
	username := widgets.FormField(form, "username", func(v *Login) *string { return &v.Username })
	password := widgets.FormField(form, "password", func(v *Login) *string { return &v.Password })

	usernameField := widgets.Input(widgets.InputProps{
		Label:  "Username",
		Value:  username.Value,
		Error:  username.Error,
		OnBlur: username.Touch,
	})
	passwordField := widgets.Input(widgets.InputProps{
		Label:    "Password",
		Password: true,
		Value:    password.Value,
		Error:    password.Error,
		OnBlur:   password.Touch,
		OnSubmit: form.Submit,
	})
	loginButton := widgets.ActionButton(widgets.ActionButtonProps{
		Text:    "Log in",
		Loading: form.Sending(),
		OnClick: form.Submit,
	})

	return ui.ColumnWithProps(ui.StackProps{Gap: 14},
		usernameField,
		passwordField,
		widgets.ErrorText(form.Problem()), // the error of OnSubmit
		loginButton,
	)
}
```

</details>

`greg make:form Login username:text password:password -controller` writes both files. [The tutorial about a login](docs/tutorials/15-login-form.md) explains every line.

**3. A more complex one.** It searches in the background while the user types, ends older searches, can be repeated after an error, and brings back what was deleted:

<!-- from: examples/controllers/components/contactsearch/contact_search_controller.go -->
```go
// Contact is somebody who can be found.
type Contact struct {
	ID         int
	Name, City string
}

// ContactOpened is the event for a click on a contact.
type ContactOpened struct{ Contact Contact }

// ContactSearchController is the logic of ContactSearch.
type ContactSearchController struct {
	ui.Controller
	Query   ui.State[string]
	Found   ui.State[[]Contact]
	Deleted ui.State[[]int] // by their ID
	Busy    ui.State[bool]
	Problem ui.State[string]

	Toasts widgets.Toasts
	search func(ctx context.Context, query string) ([]Contact, error) // a test replaces it
	cancel func()                                                     // ends the search that is running
}

// NewContactSearchController creates it.
func NewContactSearchController() *ContactSearchController {
	return ui.NewController(&ContactSearchController{search: searchServer})
}

// Mounted runs when the component appears.
func (c *ContactSearchController) Mounted() { c.OnSearch("") }

// OnSearch runs after every letter. It ends the search before, so that an old answer never replaces a newer one.
func (c *ContactSearchController) OnSearch(query string) {
	if c.cancel != nil {
		c.cancel()
	}
	c.Busy.Set(true)
	c.cancel = ui.Async(c, func(ctx context.Context) ([]Contact, error) {
		return c.search(ctx, query)
	}, c.answered)
}

// answered runs when the server has answered.
func (c *ContactSearchController) answered(found []Contact, err error) {
	c.Busy.Set(false)
	if err != nil {
		c.Problem.Set(err.Error())
		return
	}
	c.Problem.Set("")
	c.Found.Set(found)
}

// OnRetry runs on a click on "Try again".
func (c *ContactSearchController) OnRetry() { c.OnSearch(c.Query.Get()) }

// OnOpen runs on a click on a name. What happens then is up to the application.
func (c *ContactSearchController) OnOpen(contact Contact) { c.Emit(ContactOpened{contact}) }

// OnDelete hides the contact, and offers to bring it back.
func (c *ContactSearchController) OnDelete(contact Contact) {
	c.Deleted.Set(append(slices.Clone(c.Deleted.Get()), contact.ID))
	c.Toasts.Show(widgets.Toast{
		Text:     contact.Name + " was deleted",
		Action:   "Undo",
		OnAction: ui.With(c.OnUndo, contact.ID),
	})
}

// OnUndo brings a contact back.
func (c *ContactSearchController) OnUndo(id int) {
	c.Deleted.Set(slices.DeleteFunc(slices.Clone(c.Deleted.Get()), func(d int) bool { return d == id }))
}

// Visible returns what was found and is not deleted. It is calculated, so it is never out of date.
func (c *ContactSearchController) Visible() []Contact {
	return slices.DeleteFunc(slices.Clone(c.Found.Get()), func(x Contact) bool {
		return slices.Contains(c.Deleted.Get(), x.ID)
	})
}
```

<details>
<summary>The view: <code>contact_search.go</code></summary>

<!-- from: examples/controllers/components/contactsearch/contact_search.go -->
```go
// ContactSearch is the view.
func ContactSearch(ctx ui.Context) ui.Node {
	c := ui.UseController(ctx, NewContactSearchController)
	c.Toasts = widgets.UseToasts(ctx)

	searchField := widgets.SearchInput(widgets.InputProps{
		Label:    "Search contacts",
		Value:    c.Query.Bind(),
		OnChange: c.OnSearch,
	})

	var rows []ui.Node
	for _, contact := range c.Visible() {
		rows = append(rows, ui.Keyed(contact.ID, contactRow(c, contact)))
	}

	var state ui.Node
	switch {
	case c.Problem.Get() != "":
		state = widgets.Alert(widgets.AlertProps{
			Tone:   widgets.Danger,
			Title:  "The search does not work",
			Text:   c.Problem.Get(),
			Action: ui.Button("Try again", c.OnRetry),
		})
	case c.Busy.Get():
		state = widgets.Caption("Searching…")
	case len(rows) == 0:
		state = widgets.Caption("Nobody found")
	}

	return ui.ColumnWithProps(ui.StackProps{Gap: 10},
		searchField,
		state,
		ui.Column(rows...),
	)
}

func contactRow(c *ContactSearchController, contact Contact) ui.Node {
	name := ui.ButtonWithProps(ui.ButtonProps{
		Text:    contact.Name,
		Variant: ui.Link,
		OnClick: ui.With(c.OnOpen, contact),
	})
	deleteButton := widgets.IconButton(widgets.IconButtonProps{
		Icon:    icons.Trash,
		Label:   "Delete " + contact.Name,
		Variant: ui.Ghost,
		OnClick: ui.With(c.OnDelete, contact),
	})

	return ui.RowWithProps(ui.StackProps{Gap: 8, Align: ui.AlignCenter},
		name,
		widgets.Caption(contact.City),
		ui.Spacer(),
		deleteButton,
	)
}
```

</details>

**They talk to the application with events.** `c.Emit(LoggedIn{…})` sends a value of your own type outwards. The nearest controller that catches this type gets it, here the one of the application:

<!-- from: examples/controllers/app_controller.go -->
```go
// Events lists what it catches from the components inside.
func (c *AppController) Events() ui.Events {
	return ui.Events{ui.Catch(c.OnLoggedIn), ui.Catch(c.OnContactOpened)}
}

// OnLoggedIn is called when the form has sent this event.
func (c *AppController) OnLoggedIn(e loginform.LoggedIn) { c.User.Set(e.User) }

// OnContactOpened is called when the search has sent this event.
func (c *AppController) OnContactOpened(e contactsearch.ContactOpened) { c.Open.Set(e.Contact) }
```

**Everything can be tested without a window,** because a method is only a method:

<!-- from: examples/controllers/components/likebutton/like_button_controller_test.go -->
```go
func TestLikeButtonController(t *testing.T) {
	c := NewLikeButtonController()
	c.OnClick()
	if c.Likes.Get() != 42 || !c.Liked.Get() {
		t.Errorf("%d likes, liked: %v", c.Likes.Get(), c.Liked.Get())
	}
	c.OnClick()
	if c.Likes.Get() != 41 || c.Liked.Get() {
		t.Errorf("%d likes, liked: %v", c.Likes.Get(), c.Liked.Get())
	}
}
```

`greg events` shows which controller handles, sends and catches what, and `greg dev -trace` what happens while you use the application. More: [Controllers](docs/controllers.md), [Finding mistakes](docs/debugging.md).

### Ready-made components

<!-- given: func register(name string) {} -->

```go
name := ui.UseState(ctx, "name", "")
plan := ui.UseState(ctx, "plan", "Free")
return widgets.CardWithProps(widgets.CardProps{Title: "Sign up"},
	widgets.Input(widgets.InputProps{
		Label:    "Name",
		Value:    name.Bind(),
		Required: true,
	}),
	widgets.RadioGroup(widgets.GroupProps[string]{
		Options: widgets.Options("Free", "Professional"),
		Value:   plan.Bind(),
	}),
	widgets.ActionButton(widgets.ActionButtonProps{
		Text:     "Continue",
		Trailing: icons.ArrowRight,
		OnClick:  func() { register(name.Get()) },
	}),
)
```

`Bind` connects a component with a state in both directions. Lists, tables and selections are generic: they work with your own types.

| | | |
| --- | --- | --- |
| <img src="docs/images/widgets/input.png" width="280" alt="Inputs"> | <img src="docs/images/widgets/datagrid.png" width="280" alt="A table"> | <img src="docs/images/widgets/calendar.png" width="280" alt="Calendars"> |
| <img src="docs/images/widgets/chart-lines.png" width="280" alt="A chart"> | <img src="docs/images/widgets/commandpalette.png" width="280" alt="A command palette"> | <img src="docs/images/widgets/explorer.png" width="280" alt="A file explorer"> |

More: [Widget guide](docs/widgets/README.md), [Input and focus](docs/input.md).

### Themes and stylesheets

![The same application in twelve of the built-in themes: Default, macOS Tahoe, Windows 11, Material 3, Material 3 Expressive, Liquid Glass, Breeze, Carbon, Ant Design, Mantine, Primer and Adwaita](docs/images/themes.png)

```go
var theme = themes.Material3() // or Adwaita, Carbon, MacOS …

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
greg dev
```

compiles it to Go code whenever it changes, so applications contain no Sass. What the framework does not support is an error
with the line in your file. Single elements can also be styled in Go, which has priority:

```go
ui.BoxWithProps(ui.BoxProps{
	CSSClasses: []string{"card"},
	Style: ui.Style{
		Width:      ui.Px(300),
		Padding:    ui.Insets(16),
		Background: ui.Hex("#18181B"),
	},
}, ui.Text("Hello world"))
```

![Gradients, translucent layers and blur](docs/images/effects.png)

More: [all built-in themes](docs/themes.md), [Styling](docs/styling.md).

### Look inside, and change it live

```sh
greg dev -inspector
```

![Point at a task, change its space and color in the inspector, and all tasks look different](docs/images/inspector-edit.png)

Point at something in your application, and a box shows its size, margin and padding, with its name and its component. Click, and you see everything: properties, states, events with their line in your code, and each rule that gives it its look. Click a value to try another one,
with suggestions for names, values and the colors of your theme. Your files stay as they are; **Copy as CSS** gives you the result. And `greg build` and `greg package` make sure that it never gets into a release. More: [The inspector](docs/inspector.md).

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
	menu = ui.Popup(ui.PopupProps{
		CSSClasses: []string{"menu"},
		OnDismiss:  func() { menuOpen.Set(false) },
	},
		ui.Button("Settings", func() { settingsOpen.Set(true) }),
	)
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
| Screen readers | yes, new | no |
| Input methods | yes; text fields show the text being composed | no |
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
| Used by a person | **not yet** | **not yet** | **not yet** | the menu bar, its shortcuts, and windows |

The conformance suite opens real windows and compares the pixels that a backend draws. It runs
in CI on Windows, macOS and Linux (X11) for every push; Wayland was tested by hand. It cannot
simulate native input. [Another test](internal/droptest) moves the real mouse in CI on Windows, macOS and Linux (X11): it drags
something inside of a window, and files from another application into it. [A third one](internal/readertest) reads and uses a window in the way of a screen reader, on the same systems. The keyboard was tried only on Linux, with simulated events.
You have half an hour and a real computer? [Here is a list](docs/testing-by-hand.md) of what to try.

Programs for 32-bit processors use Ebitengine. On Windows, the suite runs with them, too. On Linux, only the tests
without a window do.

## Limitations

Not implemented yet:

- Docking, code and rich text editors, and more; see what is
  [planned](docs/widgets/README.md#planned).
- Screen readers are connected with SDL, but not with Ebitengine. This is new, and nobody who needs one has tried it yet.
  Charts and trees say too little. See [Accessibility](docs/widgets/README.md#accessibility).
- System tray icons.
- Baseline alignment, and grids with columns of different width.
- Radial gradients and text shadows. The system's settings for reduced motion and high contrast
  are not read; applications can set them.

Restrictions of what exists:

- The built-in fonts (Go fonts) cover Latin, Greek and Cyrillic. Other scripts come from
  the fonts of the system, if it has them, or from a font in `WindowOptions.Fonts`.
- Emoji come from the system, too, so they look different on each. Right-to-left text is ordered correctly, but interfaces are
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
- [x] Drag and drop, also of files from other applications
- [x] Controllers, events between components, tools that show what happens
- [ ] Docking, code editor
- [x] Input methods with a preview in the text, characters of all languages, color emoji
- [x] Screen readers, still to be tried by people who need them

## License

[MIT](LICENSE). You may use GoReactGUI in open and in commercial applications.

Applications also contain SDL, the Go fonts and some libraries, all under permissive licenses that
ask for a notice. Ship [THIRD_PARTY_LICENSES.md](THIRD_PARTY_LICENSES.md) with your application; it
contains all texts.
