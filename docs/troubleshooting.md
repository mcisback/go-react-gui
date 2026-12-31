# Troubleshooting

- [Building and starting](#building-and-starting)
- [Messages of the framework](#messages-of-the-framework)
- [State and updates](#state-and-updates)
- [Layout](#layout)
- [Styles](#styles)
- [Input](#input)
- [Windows and graphics](#windows-and-graphics)

## Building and starting

**`undefined: …` for things that exist in another file.** You started a single file, as in
`go run examples/budget/main.go`. Run the folder: `go run ./examples/budget`.

**`missing go.sum entry for module …`.** Run `go mod tidy`. This happens after
`go get github.com/mcisback/go-react-gui` without `/ui` at the end.

**`greg: command not found`.** After `go install`, programs are in the folder `bin` below `go env GOPATH`. Add it to
your `PATH`: `export PATH="$PATH:$(go env GOPATH)/bin"`.

**greg behaves like an older version, although I installed a new one.** Each project notes its version of GoReactGUI, and greg uses the same one there, so that everybody who works on it gets the same results. `greg version` shows both. To use the new one in the project, run `greg upgrade`, or `greg upgrade dev` for the development version.

**`unknown field Classes in struct literal of type ui.StackProps`.** Since version 0.8.0, this property is called `CSSClasses`. greg changes it in your code. Install the new greg, and then upgrade the project:
`go install github.com/mcisback/go-react-gui/greg@latest`, `greg upgrade`. If greg is older than the project, `go tool greg upgrade` followed by the version in `go.mod` does the same; the message shows the complete command. By hand, replace `Classes:` with `CSSClasses:` in your views. Stylesheets stay as they are.

**`cannot use ui.StackProps{…} … as ui.Node value in argument to ui.Column`.** Since version 0.10.0, `ui.Column`, `ui.Row`, `ui.Box` and other containers take only their content. With properties, use `ui.ColumnWithProps(ui.StackProps{…}, …)`. `greg upgrade` changes that in your code. The same is meant by
`too many arguments in call to ui.ScrollView`.

**The editor crosses out `ui.ComponentWith`, `ui.ButtonWith` or `ui.TextWith`.** They are called `ui.ComponentWithProps`, `ui.ButtonWithProps` and `ui.TextWithProps` now. The former names still work. `greg upgrade` changes them in your code.

**`greg has no command …`, or the list of `greg` lacks a command from the documentation.** The installed greg is older than the project. Up to version 0.7.0, greg does not tell you. Compare the two lines of `greg version`, and update the installed one:
`go install github.com/mcisback/go-react-gui/greg@latest`. If `greg version` still shows the old number afterwards, there are two of them, and the terminal finds the wrong one: `which -a greg` lists them (`where greg` on Windows). Delete the old one. Until then, `go tool greg …` always
uses the version of the project.

**Something cannot be dropped, although the box has a `Drop`.** The type has to fit exactly. `List`, `DataGrid` and `Sortable` send a slice, so `ui.Drop(func(t Task, …) …)` gets nothing from them: write `func(tasks []Task, …)`. See [Which data goes where](drag-and-drop.md#which-data-goes-where).

**greg asks nothing, but creates an empty component.** Perhaps the project uses greg 0.4.0 or older, which had no questions; see above. Also, greg only asks in a terminal. In other programs, say what you want: `greg make:component --button LoginButton`.

**The questions look simple, without colors and arrows.** gum could not be installed. Do it by hand, `go install github.com/charmbracelet/gum@latest`, to see the reason.

**`no such tool "greg"`.** Add it to your module: `go get -tool github.com/mcisback/go-react-gui/greg`.

**`undefined: ThemeStyles`.** The stylesheet was not compiled yet. Run `greg styles build`, as
described in [Styling](styling.md#compiling-stylesheets), and look for errors there.

**A change in a `.scss` file has no effect.** The same reason. Use `greg dev` while you work,
and `go tool greg styles build -check` in CI.

**No window on Linux.** Check that `DISPLAY` or `WAYLAND_DISPLAY` is set, and that the
[libraries](getting-started.md#installation) are there. The Ebitengine backend needs X11 or XWayland.

**A console window opens on Windows.** Build with `-ldflags -H=windowsgui`.

## Messages of the framework

**`the id is already used by …`.** Two hooks of a component have the same id. This also happens if a
component is called like a function, `Row(ctx, p)`, instead of placed with
`ui.ComponentWithProps(Row, p)`.

**`called outside the evaluation of component …`.** A hook was called in a handler, an effect or a
goroutine. Call it in the component and use its result there.

**`this id holds a …, not a …`.** The same id was used for another type before, usually in two
branches of a condition. Use two ids.

**`dependency 0 has type []…, which cannot be compared`.** Slices, maps and functions cannot be in
`ui.On`. Use a length, a version or a pointer.

**`duplicate key … among the children`.** Keys must be unique among siblings. Both rows are shown,
but may exchange their state.

**`update loop: state keeps changing …`.** A component or an effect sets state every time it runs.
Give the effect dependencies, or compute the value instead of storing it.

**`the token … is not defined`.** A stylesheet uses `var(--…)` with a name that the theme does not
have. Check the spelling, or give a fallback: `var(--info, #0ea5e9)`. The blank theme has only a
few tokens.

**`not supported by this backend`.** See [Windows](windows.md#what-if-something-is-not-supported).

## State and updates

**Nothing happens after a change.** You probably modified a slice, map or struct behind a pointer in
place. Make a new one and `Set` it.

**A control does not react.** It is controlled: pass the new value from `OnChange` back as `Value` or
`Checked`.

**A component loses its state.** Its identity changed. Common causes are a key that is different each
time, a missing key in a list, and a wrapper that is there only sometimes. Use a nil node for
something that comes and goes, see [identity](components.md#conditions-lists-and-identity).

**A component keeps state that it should not.** The opposite: give it a key that changes with
whatever it shows.

**The window freezes for a moment.** Something slow runs on the UI thread. Move it to a
[goroutine](components.md#goroutines).

**All colors are computed again and again.** `themes.Default()` was called inside of a component.
Create the theme once.

## Layout

**A `ScrollView` does not scroll, or is empty.** One of the boxes around it is as high as its
content, or has no height at all. See [Scrolling](layout.md#scrolling).

**A button is as wide as the window.** Children of a column are stretched. Set `Align: ui.AlignStart`,
or put it into a `Row`.

**The content does not fill the window.** The outermost box needs `Grow: 1`.

**Something is drawn beyond its box.** Children do not shrink by default. Set `Shrink: 1`, and
`Basis: ui.Px(0)` for equal shares, or `Clip: true` to cut it off.

**A percentage has no effect.** The size of the parent depends on its content.

## Styles

**A rule has no effect.** Check, in this order:

1. Is the stylesheet compiled, and part of the theme (`Extend`) or of `Scoped`?
2. Is there a style in Go? It has priority.
3. Does another rule win? See [Priorities](styling.md#priorities).
4. Is the element inside of a `Scoped` component, and the rule in the stylesheet of another one?

**`padding: 0` works in SCSS, but `Padding: 0` in Go does not.** In Go, zero means "not set".

**Text is hard to read in dark mode.** Use tokens instead of fixed colors.

**An element does not fade in.** `SetReducedMotion(true)` turns animations off.

## Input

**A shortcut works only sometimes.** `OnKeyDown` needs the focus nearby. Use
[`OnShortcut`](input.md#shortcuts).

**A box does not receive keys.** It needs `Focusable: true` and the focus.

**The wrong letter on some keyboards.** Keys are positions. Use `OnText` for characters.

**A tooltip flickers or takes the keyboard.** Set `Passive: true`.

## Windows and graphics

**The window opens behind others.** On macOS, this was a mistake in versions up to 0.2.0. On Linux, the window
manager decides. See [In front or behind other windows](windows.md#in-front-or-behind-other-windows).

**Black corners around menus.** On X11 without a compositor, windows cannot be transparent.

**A `SubWindow` does not open.** The Ebitengine backend has only one window. Use the
[default](windows.md#choosing-a-backend), SDL.

**The clipboard is empty after the application ended.** On Linux, its content disappears with the
application, unless the desktop has a clipboard manager.

**High CPU use.** An idle window uses none. Something is probably animated without end
(`animation: … infinite`), or an effect or timer keeps setting state. Drawing in software, as in
many virtual machines, makes every animation expensive.

**Characters appear as boxes.** The built-in fonts cover Latin, Greek and Cyrillic. Add a font through
`WindowOptions.Fonts`.
