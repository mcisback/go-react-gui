# Changelog

Versions follow [Semantic Versioning](https://semver.org). Before 1.0, a new minor version (0.2, 0.3, …)
may change the API; changes that break applications are listed here.

## 0.15.0 (2027-01-01)

Screen readers. Existing code does not have to change.

### Added

- **Names for things without text:** `Label` of `ui.ButtonProps`, `ui.BoxProps`, `ToggleButtonProps` and `MenuButtonProps`. It is not shown. `Value` of `ui.BoxProps` says what a control of your own is set to.
- **`Elements` of `headless.Window`** describes what is on screen as data: role, name, value, states and place. With it, a test can find buttons without a name. `Focused` returns the element that a screen reader announces, and `Act` uses one as it does. See [Testing](docs/testing.md).
- **Screen readers:** with the default backend, Narrator, NVDA, VoiceOver and Orca receive what is on screen and can use it. Applications only have to be compiled again. It is new, and checked by programs on all three systems, but not yet by people who need it. See [Accessibility](docs/widgets/README.md#accessibility). The library [AccessKit](https://accesskit.dev) does the translation; it adds 0.3 to 1 MB to a program. The environment variable `GOREACTGUI_ACCESSKIT=off` turns it off.
- **`Label` of `ui.ImageProps`** says what a picture shows, and `Min` and `Max` of `ui.BoxProps` are the limits of a `Value`.

### Changed

- `Outline`, traces and `greg drive` know buttons with only an icon by their label, such as `button "Delete"`.

## 0.14.0 (2027-01-01)

Installers, the menu bar of macOS, and applications that run only once. Existing code does not have to change.

### Added

- **The menu bar of macOS:** `widgets.SystemMenuBar` shows menus at the top of the screen on a Mac, and as a `MenuBar` elsewhere. `MenuBar` stays as it is.
- **Running only once:** with `ui.WindowOptions.OnStartedAgain`, a second start brings the first window to the front and passes its arguments on. See [Running only once](docs/recipes.md#running-only-once).
- **Installers:** `greg package -installer` makes a setup program for Windows, with the free program NSIS, and a `.deb` for Linux. See [Installers](docs/packaging.md#installers).
- **Recipes** for [telling users about a new version](docs/recipes.md#telling-users-about-a-new-version) and for [notifications of the system](docs/recipes.md#a-notification-of-the-system).

## 0.13.0 (2027-01-01)

Text in all languages, color emoji, and reports of errors from your users. Existing code does not have to change.

### Added

- **Error reports:** `ui.OpenErrorReports` saves errors in a folder, also those that end the application, so that your users can send them to you. Nothing is sent by itself. See [Error reports from your users](docs/recipes.md#error-reports-from-your-users).
- **Chinese, Japanese and Korean:** text fields show what the input method is working on, underlined at the caret, and its suggestions appear there. Enter and the arrow keys belong to it in the meantime. `ui.BoxProps.OnCompose` is for controls of your own, and `headless.Window.Compose` for tests. It works with SDL.
- **Characters of all languages:** what is in none of your fonts comes from the fonts of the system, instead of being shown as a box. All other text looks the same as before. Tests without a window do not use them, so their results are the same on each computer.
- **A guide to [signing](docs/signing.md)** for macOS and Windows: whether you need it, what it costs, and every step.
- **Color emoji** in all texts, buttons and fields, also flags, families and skin tones. The arrow keys, Backspace and the mouse treat each of them, and letters with separate accents, as one character.

### Fixed

- If the graphics device disappears, for example while its driver is updated, the window waits for it instead of closing. If it does not come back, the window is drawn without the graphics card.

## 0.12.1 (2027-01-01)

Fixes for the inspector, and for extreme sizes in all applications. Existing code does not have to change.

### Fixed

- **The inspector:** typing a quote, as in `font-family: "Arial"`, caused a panic in the log, and the value was not applied. Everything that is still open while you type is fine now, and with Enter the field says what is missing.
- The inspector sometimes lost what you were typing, if the value hid the element or moved it out of the window, as with `display: none`.
- Extreme sizes do not end or freeze an application anymore, for example a text with `transform: scale(1e30)` in an animation that went wrong. `filter: blur()` with a huge radius does not use up the memory anymore.
- Text with the separators U+2028 or U+2029, which some programs copy instead of line breaks, caused a panic when it was wrapped.
- A negative `flex-basis`, `max-width`, `max-height` or padding does not give elements a negative size anymore.
- With the inspector, closed windows and menus stayed in memory until the application ended.

## 0.12.0 (2027-01-01)

Developer tools as in a browser: see what each thing on screen is, and change it while your application runs. Existing code does not have to change.

### Added

- **The inspector:** `greg dev -inspector` and `greg run -inspector` open a second window with all components and elements. Point at something in the application to see its box with margin, border and padding, its name, id and classes. Click to see its component
  with properties and states, its events, and the rules of the stylesheets. **Change them live:** click a value and type, choose colors with sliders, switch lines off, add new ones, try other properties and states. Suggestions complete the names and values of properties while you type, and trying them out takes one key. No file is modified; "Copy as CSS" gives you the result. It is only for development: no build contains it. See [The inspector](docs/inspector.md).
- **`ui.SystemFonts()`** returns the font of the system for `WindowOptions.Fonts`: San Francisco on macOS, Segoe UI on Windows. It fits to themes such as `themes.MacOSTahoe` and `themes.Windows11`.
- `ui.TextFieldProps` has `SelectAll`: with `AutoFocus`, the whole text is selected, so that typing replaces it.
- `ui.FontFile` has `Axes` for variable fonts, which contain all weights in one file.

### Fixed

- `greg themes` lines up its columns again.
- If the application replaces the text of a field, for example to format it, a caret at the end stays at the end.

## 0.11.0 (2027-01-01)

Ten new themes, among them Liquid Glass, and every text in all themes is readable now, which a test checks. Existing code does not have to change.

### Added

- **Eight themes:** `themes.Material3`, `Material3Expressive`, `Adwaita` (GNOME), `Breeze` (KDE Plasma), `Carbon` (IBM), `AntDesign`, `Mantine` and `Primer` (GitHub), in light and dark mode. `greg new` offers them, and
  `greg make:theme -base` can extend them. [Built-in themes](docs/themes.md) shows a picture of every theme.
- **`themes.MacOSTahoe`,** in the style of macOS 26 and 27: capsules, large round corners, wide knobs and glass. The side bar reaches the edges of the window, or floats with the classes `sidebar floating`. `themes.MacOS` stays as it is.
- **`themes.LiquidGlass`:** panes of thick glass above a colorful background.
- **Glass that bends light:** `backdrop-filter: blur(4px) refract(18px)`. It needs no shaders and works with both backends.
- `border-image: linear-gradient(…)` colors a border, also around its corners. As in CSS, a later `border` replaces it.
- The class `window-background` covers the window with the background of the current theme, for applications that change their theme with a `ThemeProvider`.
- `SearchInput` has the class `search`, so that a theme can give it another shape: `.search input { … }`.
- The README compares GoReactGUI with Electron, Tauri, Wails and Fyne, with measured numbers. `benchmarks/comparison` contains the applications and the scripts, to repeat it.

### Changed

- Colored buttons with white text become darker under the pointer in dark mode, too, instead of lighter, because their text was hard to read.
- If a theme of your own changes only the main color of Shadcn or Windows 11, dark mode uses it, too. `$dark-primary` and `$dark-accent` still set another one.

### Fixed

- `theme.SetColor("primary", …)` changes hovered and pressed buttons, too. They kept the old color in every theme.
- `theme.SetHighContrast(true)` gives all buttons, fields and cards a clear border. Many themes hid it.
- In the theme Blank, error messages, the star of required fields, progress bars and links were invisible.
- Text that was hard to read: warnings in light mode, links and outlined buttons of Bootstrap in dark mode, green buttons of macOS, and the label of a reference line in charts.
- Shadows do not shine through translucent elements anymore, and do not make `backdrop-filter` darker. The blur appears and disappears gradually together with its element.
- In the showcase, the window kept the background of the first theme when another one was chosen.

## 0.10.0 (2026-12-31)

Names that say what they do: the plain name takes only content, and `…WithProps` takes properties first. This breaks existing code, and
`greg upgrade` changes it for you.

### Changed

- **Containers take only their content:** `ui.Column(title, text)` instead of `ui.Column(ui.StackProps{}, title, text)`. With properties, it is `ui.ColumnWithProps(ui.StackProps{Gap: 8}, title, text)`. The same holds for `Row`, `Stack`, `Wrap`,
  `Box`, `Grid` and `ScrollView` of `ui`, and for `Card`, `Toaster` and `SplitView` of `widgets`. This breaks code that uses them. `greg upgrade` changes every call, also those with the properties in a variable, and removes empty ones. If something does not
  compile because of that, `greg build` says what to do.
- **`ui.ComponentWith`, `ui.ButtonWith` and `ui.TextWith` are called `ui.ComponentWithProps`, `ui.ButtonWithProps` and `ui.TextWithProps`.** The former names still work, but editors mark them as deprecated. `greg upgrade` changes them, too.
- Components without properties that greg generates have no empty `ui.StackProps{}` anymore.

### Added

- A larger example, `examples/controllers`: a button that counts, a login, and a search with undo, with a controller each. The README shows it.

### Fixed

- The shadows of messages, menus and dialogs that are drawn inside of the window are not cut off anymore, which left gray corners, and a gray strip between two messages.

## 0.9.0 (2026-12-31)

Forms that can fail: "Login failed" is now as easy as "Login success". The rest are corrections from a review of the last two versions.
Applications made with 0.8.0 compile without changes.

### Added

- Forms tell when it did not work: `FormOptions.OnFailure` gets the values and the error, and `form.Failed()` and `form.Succeeded()` say how the last attempt has ended. See
  [When it fails](docs/widgets/forms.md#when-it-fails).
- `widgets.Problems` is an error, so `Submit` can also return it as one.
- Controllers of forms made by greg have a method `OnFailure`, and forms without a controller a property `OnFailed`.
- A [tutorial](docs/tutorials/15-login-form.md): a login form that greg writes, and what happens when it works or fails.

### Fixed

- If the user presses *Reset* while a form is being saved, the late answer does not appear in the empty form anymore. What the user changes in the meantime does not count as saved, and does
  not get the problems of the old value. The *Reset* button of generated forms is disabled while saving.
- `greg make:form` created code that did not compile for some names of fields, such as `content` or `string`.
- `greg make:controller parts/Thing` finds components outside of the folder `components`.
- `greg upgrade` also applies new names in files for other systems, such as `menu_windows.go`, and in those that are not part of `greg dev`. It names files that it cannot check, and does not
  start the test programs of the project anymore.
- A `Checkbox`, `Switch` or `Radio` without a function passes its clicks on, like a button.

## 0.8.0 (2026-12-31)

Code that is easier to read, a folder for each component, and controllers for forms, dialogs, windows and pages. One property has a new
name: `Classes` is `CSSClasses` now. Install the new greg first, and then run `greg upgrade` in your project, which changes it for you.

### Changed

- **`Classes` is called `CSSClasses` now**, in all properties of elements: `ui.StackProps{CSSClasses: []string{"counter"}}`. The old name did not say what kind of
  classes it means. This breaks code that uses it. Install the new greg, and run `greg upgrade` in your project: it changes the name at exactly the places that do not compile anymore,
  and says in which files. Without greg, replace `Classes:` with `CSSClasses:`. Stylesheets stay as they are.
- **Each component that greg creates has a folder of its own:** `components/loginform` contains `login_form.go`, and also `login_form_controller.go` and `login_form.scss` if you want them. The component is `loginform.LoginForm`
  instead of `components.LoginForm`. Components that exist stay where they are. For the former way, use `-flat`.
- Methods of generated controllers are called like the event: `OnClick` instead of `Click`. Your own code can use any names, as before.
- Traces show `LoginForm` instead of `loginform.LoginForm` if the package only repeats the name.
- A control without a function passes its clicks on to what is around it. Before, it swallowed them.
- greg generates code with one property and one child per line, and names for functions and elements. So do the templates of `greg new`, the
  documentation, the tutorials and the examples. It is a suggestion: [Names for functions and elements](docs/components.md#names-for-functions-and-elements)
  explains it, and where functions can be so that they reach the state.

### Added

- `greg make:form`, `make:dialog`, `make:window` and `make:page` have `-controller`, `-style` and `-test`, and ask like `make:component`. The controller of a form checks the
  values and stores them.
- At the end of each generated controller is a list of all events of all elements, as complete methods in comments, to copy from.
- `greg make:component` asks whether you want a stylesheet. `-flat` puts the files directly into `components`.
- `ui.Button("Add")` works without a function, and with several: `ui.Button("Save", save, closeDialog)`.
- `ui.Listeners.OnClick`, for clicks on elements that do not handle them themselves. `ui.Listen` can connect a button that was made without a function.
- If something does not compile because of the new name, `greg dev`, `greg run` and `greg build` say what to do.

### Fixed

- `greg make:component LoginForm -controller` created no controller, without saying so, and neither did other names that sound like a form, a dialog or a window. In a terminal, greg did not even ask.
- For a form, pressing Enter at the question about its fields was an error. Now it takes usual ones, such as `email` and `password` for `LoginForm`.
- `greg make:controller` finds the component wherever it is, and says so if there is none.
- An installed greg that is older than the project hid what the project can do: `greg` listed its own, older commands, and newer ones such as `make:controller` did not
  exist. Now the version of the project answers, and greg says that the installed one is older. `greg upgrade` asks whether to update it, too.
- `greg upgrade` without a version does not replace a development version by an older release anymore. `greg upgrade latest` still does.

## 0.7.0 (2026-12-31)

Controllers, for those who want the logic of a component in a file of its own, and tools that show what happens in an
application. Applications made with 0.6.0 compile without changes.

### Added

- [Controllers](docs/controllers.md): the logic of a component in a file of its own, with a method for each event. `ui.Controller`, `ui.UseController`,
  `ui.NewController` and `ui.StateOf`. Everything that exists stays as it is.
- Events between components: `Emit` sends a value of your own type, and the nearest controller around it with `ui.Catch` handles it. If nobody
  does, the error says what to add.
- `ui.Async` for work in the background, `ui.With` for handlers with a value, and `ui.Listen`, which tells for any element when the
  pointer or the focus comes and goes.
- `greg make:component -controller` and `greg make:controller`.
- [Finding mistakes](docs/debugging.md): `greg dev -trace` shows each click, the function that handled it, and what that changed at which line, for
  people or as JSON. Without greg, the environment variable `GOREACTGUI_TRACE` does it, or `WindowOptions.Trace`. Passwords are left out.
- `greg events` shows which controller handles, sends and catches what, and finds what does not fit together.
- `greg drive` uses an application without a window, for scripts and coding agents. New projects contain an `AGENTS.md`.
- The headless backend has `Outline`, which describes what is on screen, and `Locate`.
- `TextFieldProps.Secret`, and names for keys: `Key.String`, `Key.Printable` and `backend.KeyByName`.
- An example, `examples/login`, and a [tutorial](docs/tutorials/14-controllers.md).

### Changed

- A panic in a handler is reported with the element and the components around it: `event handler OnClick of button "Save"`.
- Printing a `ui.Key` shows its name, such as `Enter`, instead of a number.

## 0.6.0 (2026-12-31)

Drag and drop: rows, cards, tree entries, and files from other applications. Applications made with 0.5.0 compile without
changes.

### Added

- [Drag and drop](docs/drag-and-drop.md): `BoxProps.Drag` and `Drop`, with `ui.Drag`, `ui.Drop` and `ui.DropFiles`. What the user drags follows
  the pointer, lists scroll near their edges, Escape cancels, and it works from one window to another.
- Files from the Finder, the Explorer and other file managers can be dropped on the window, with both backends.
- `widgets.Sortable` for boards and lists with items of any size, and `widgets.FileDrop`, an area for files.
- `List` and `DataGrid`: `Drag`, `OnTaken`, `OnDrop`, `Accept` and `RowDrop` for dragging rows elsewhere and into them. `DataGrid.OnMove` changes the
  order of the rows.
- `Tree`: `OnMove` lets the user change the tree, also with Alt and the arrow keys, and `Drag`, `OnDrop` and so on as in lists.
- `files.Explorer` and `FolderTree`: `Drag` and `OnDrop` for moving and copying files.
- `:dragging`, `:drop-ready` and `:drop-over` in stylesheets, the cursor `move`, and `ScrollHandle.ContentAt`.
- For tests: `DragTo`, `Drag` and `DropFiles` of the headless backend.
- For backends: the events for dropped files, `Capabilities.FileDrop` and `WindowFinder`.
- An example, `examples/board`, and a [tutorial](docs/tutorials/13-board.md) that builds a board.

### Changed

- The method `Press` of the headless backend also releases the modifiers. Before, they stayed held for everything that followed.
- `List.OnMove` is called once when the user lets go, and not for each row on the way. A line shows the new place. Several selected rows move
  together.

## 0.5.0 (2026-12-31)

greg creates components from everything that is ready-made, and explains how to use them. Applications made with 0.4.0
compile without changes. Projects keep their version of greg until you run `greg upgrade` in them.

### Added

- `greg make:component LoginButton` recognizes what you want by the name, asks, and creates the component from the ready-made one. It knows
  all of them. With *No*, you choose from the complete list. `--button`, `--text-area` and so on decide it without questions.
- After creating something, greg explains how to import it, where to put it, and how to handle its events.
- `greg list:components` and `greg list:widgets`.
- `-target` for `greg build` and `greg package`: `macos`, `macos-silicon`, `macos-intel`, `windows`, `windows-arm`, `windows-x86`, `linux`,
  `linux-arm`, `linux-x86`, several of them, `all`, or `choose`. `macos` makes one application for all Macs.
- greg uses [gum](https://github.com/charmbracelet/gum) for questions, and installs it for the current user if it is missing. Without a name, `greg new`
  and `greg make:…` ask for it.
- A folder in the name: `greg make:component forms/NameInput`.
- greg says so when a project uses an older greg than the installed one, and how to change that.

### Changed

- `greg make:component LoginButton` asks before it creates something. For an empty component without questions, add `-custom`. Scripts
  and CI are never asked, and get an empty component as before.

## 0.4.0 (2026-12-31)

A command line tool, tutorials for beginners, and a guide with a picture of every component. Applications made with 0.3.0
compile without changes.

### Added

- [greg](docs/greg.md), the command line tool. `greg new` creates projects from templates, `greg dev` runs them and applies
  changes while you work, `greg make:…` generates components, pages, forms, dialogs, windows, stores, hooks,
  styles, themes and tests. It can do everything that `goreactgui` can, which stays for existing projects. Releases contain
  it for macOS, Windows and Linux.
- [Tutorials](docs/tutorials/README.md): twelve applications, step by step, for people who have never used GoReactGUI.
- A [widget guide](docs/widgets/README.md) with a picture and code for every component, and a complete [reference](docs/reference/README.md) of
  all options.
- `ui.UseCloseRequest` asks before the main window closes, for example because of unsaved changes.
- `Style` for `widgets.Field`.
- `icons.All` lists the built-in icons.

### Changed

- A `Height` or `Width` that is given in Go, in the direction of the parent, is now exactly that size. Before, themes could make
  lists, trees and tables larger, or let them disappear in a column without a height.
- `Style` of a `widgets.Input` now places the whole input: its width, margin and `Grow` had no useful effect before.
- `ErrorText` with an empty text shows nothing, instead of an empty line.
- The legend of a pie moves below it if there is not enough room.
- Generated Go files name greg in their first line. Existing ones are still up to date for `styles build --check`.

### Fixed

- `CopyButton` with a label broke the text into single letters.
- Axes could pass a negative zero to `Format`, which was visible as "-0".
- `Heatmap` with `Numbers` shows whole numbers without decimals.
- `files.Preview` spoke of a folder when a file was missing.
- The pointer can move into a `HoverCard`, as its option `Passive` promised.

## 0.3.0 (2026-12-31)

Icons and packages for applications, and windows that open in front. Applications made with 0.2.0 compile without
changes. Still a preview: hardly used by hand yet.

### Added

- `BehindCurrentWindows` in `WindowOptions` and `WindowProps` opens a window without taking the focus.
  On Windows it can still be visible above the others, and on Linux the window manager decides.
- Icons for applications: `Icon` in `WindowOptions` sets that of the Dock, the task bar and the windows. The default
  is the logo of GoReactGUI.
- `goreactgui package` makes an application that can be installed, with its icon: `.app` for macOS, `.exe` for
  Windows, and a folder with a menu entry for Linux. See [Icon and packaging](docs/packaging.md).
- `ID` in `WindowOptions` identifies the application to the desktop.

### Changed

- Applications without an icon of their own now show the logo of GoReactGUI instead of a general symbol.
- For backends: `WindowOptions` has the new fields `Icon`, `ID` and `BehindCurrentWindows`. Backends that ignore them
  still work.

### Fixed

- On macOS, windows opened behind those of other applications with the SDL backend, for example after
  `go run`. They now open in front and get the focus, without being pinned there.

## 0.2.0 (2026-12-31)

A library of ready-made components, charts and a file explorer. Applications made with 0.1.0 compile without
changes. Still a preview: hardly used by hand yet, above all on Windows and macOS.

### Added

- Package `widgets` with more than 60 components: inputs, selections, sliders, dates, typed forms, tabs, menus,
  command palette, dialogs, drawers, notifications, cards, split views, lists, trees and a data grid. See the
  [catalog](docs/widgets/README.md), and `examples/gallery`.
- Package `charts`: lines, areas, bars, points, candles, pies, heat maps and gauges.
- Package `files`: a file explorer, a tree of folders and a preview.
- Package `icons`, and `ui.Icon`.
- `ui.TextArea`, and passwords, read-only text, prefixes and suffixes for `ui.TextField`.
- `ui.VirtualList`, horizontal scrolling, and handles for scrolling from code.
- `ui.Stack`, `ui.Wrap`, `ui.Grid`, absolute positions and aspect ratios.
- `ui.Canvas` for free drawing with lines, curves, areas and text.
- `ui.ThemeColor`, and the tokens `--chart-1` to `--chart-8`.
- Popups that refer to the window, for dialogs and notifications.
- In stylesheets: `position`, `flex-wrap`, `aspect-ratio`, `line-clamp`, `width: fit-content`, borders of single
  sides, and classes of parts.
- For backends: the command `KindMesh`. Backends that use `backend/mesh` support it already.

### Changed

- `ScrollProps` and `ui.BoxProps` have more fields, which costs up to a fifth of the time of evaluating many boxes.
- The themes have styles for more names, which can affect an application that uses the same ones: the classes
  `h1` to `h4`, `label`, `error`, `strong`, `paragraph`, `hidden`, `sm` and `plain`, and the names of the new
  components, such as `list` or `dialog`. Rules of the application have priority.
- A `TextField` passes Backspace and Delete on if there is nothing to delete.

### Fixed

- A class after `::part()` was matched against the element around the part.

### Known gaps

- No accessibility: screen readers see nothing.
- Drag and drop between components, docking, and editors for code and rich text do not exist yet. See what is
  [planned](docs/widgets/README.md#planned).

## 0.1.0 (2026-12-31)

The first release. It is a preview: the framework is tested automatically on Windows, macOS and Linux,
but has hardly been used by hand yet.

### What it contains

- **Components** with typed props, state, effects, memos, refs, context and keyed lists. State can be
  changed from any goroutine. A panic in a component is contained.
- **Widgets:** `Text`, `Button`, `TextField`, `Checkbox`, `Switch`, `Radio`, `Image`, `ScrollView`,
  `Row`, `Column`, `Box`, `Popup`, `SubWindow` and more.
- **Layout** like flexbox.
- **Themes:** Shadcn in four gray tones, Bootstrap 4, Bulma, macOS, Windows 11 and a blank one, each
  light and dark, with density, accent color and reduced motion.
- **Stylesheets** in SCSS, compiled to Go by the tool `goreactgui`, with private stylesheets for
  components, media queries, transitions, keyframes, gradients, shadows and blur.
- **Input:** pointer capture, keyboard focus, shortcuts for the whole window, clipboard.
- **Two backends:** SDL 3, the default, with several windows, native dialogs and Wayland; and Ebitengine,
  with one window. Neither needs CGO.
- **Tests without a display,** through the backend `headless`.
- **Documentation** and nine example applications.

### Known gaps

- No accessibility: screen readers see nothing.
- No text area, dropdown, tabs or tables; no virtualized lists.
- The built-in fonts cover Latin, Greek and Cyrillic. System fonts and color emoji are not supported.
- Absolute positioning, wrapping lines and grids are missing.

The README has the [complete list](README.md#limitations).
