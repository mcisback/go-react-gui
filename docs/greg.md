# greg, the command line tool

greg (from **G**o**RE**act**G**UI) creates projects, generates code, runs your application while you change
it, and makes packages that can be installed.

- [Installation](#installation)
- [A project in a minute](#a-project-in-a-minute)
- [What a project consists of](#what-a-project-consists-of)
- [Working on it: greg dev](#working-on-it-greg-dev)
- [Creating components](#creating-components)
- [The logic in a file of its own](#the-logic-in-a-file-of-its-own)
- [Generating other code](#generating-other-code)
- [What components are there?](#what-components-are-there)
- [Finding mistakes](#finding-mistakes)
- [Building and packaging](#building-and-packaging)
- [Questions, and scripts without them](#questions-and-scripts-without-them)
- [All commands](#all-commands)
- [If greg does not work](#if-greg-does-not-work)
- [Versions](#versions)
- [In a project without greg](#in-a-project-without-greg)

## Installation

You need Go 1.25 or newer. Then:

```sh
go install github.com/mcisback/go-react-gui/greg@latest
```

If the shell does not find `greg` afterwards, add the folder of Go programs to your `PATH`:
`export PATH="$PATH:$(go env GOPATH)/bin"`.

Or download it from the [latest release](https://github.com/mcisback/go-react-gui/releases/latest). There are files for
macOS (`darwin`), Linux and Windows, each for `amd64` and `arm64`:

```sh
curl -L https://github.com/mcisback/go-react-gui/releases/latest/download/greg-darwin-arm64.tar.gz | tar xz
sudo mv greg-darwin-arm64/greg /usr/local/bin/
```

Go is necessary in either case, because greg compiles your application with it. `greg doctor` checks whether
everything is there.

## A project in a minute

```sh
greg new DesktopTODOListApp
cd DesktopTODOListApp
greg dev
```

A window opens. Change a text in `app.go` or a color in `styles/app.scss`, and see it in the window.

There are three templates: `starter`, `sidebar` with several pages and settings, and `blank`.

```sh
greg new Notes -template sidebar -theme windows11 -module github.com/me/notes
```

Name the module like the place where the code will be published, if you know it already.

## What a project consists of

| | |
| --- | --- |
| `main.go` | opens the window |
| `app.go` | the component `App`: start here |
| `app_test.go` | a test of the whole application, which needs no display |
| `components/`, `pages/` | its parts, depending on the template. Each component has a [folder of its own](#where-the-files-are) |
| `styles/theme.go` | the theme |
| `styles/app.scss` | your stylesheet; `app_styles.go` is made from it |
| `dev.go` | applies changes of stylesheets with `greg dev`; not part of the finished application |
| `icon.png` | the icon |
| `greg.json` | settings for packages |

It is an ordinary Go module. `go run .`, `go test ./...` and `go build` work without greg, too, so commit
the generated `*_styles.go` files.

`greg.json` contains:

| | |
| --- | --- |
| `name` | what users see |
| `id` | identifies the application to systems, such as `com.example.notes`. Choose it before you publish the application, and do not change it later |
| `version` | of the application, up to three numbers |
| `icon` | optional; another image than `icon.png` |
| `main` | optional; the folder of the main package, if it is not the uppermost one |

## Working on it: greg dev

- **Stylesheets:** changes appear at once, and the application keeps its state. This works for the
  stylesheets that `dev.go` lists. After changes of others, the application starts again.
- **Go code and embedded files:** the application is compiled and started again. Its window then opens without
  taking the focus from your editor.
- **Mistakes** are shown in the terminal. The last working version keeps running.

It ends when you close the window or press Ctrl+C. Arguments for the application follow after `--`:
`greg dev -- -verbose`.

## Creating components

Say what you want to have, and greg finds out the rest:

```sh
greg make:component LoginButton
```

```text
LoginButton sounds like a button. Do you want to create a button?

   Yes        No
```

If there are several kinds, you choose one. The last choice is always an empty component of your own:

```text
Which one?
> Button: a button with a text
  ActionButton: a button with an icon that can show progress
  IconButton: a button that is only an icon
  ToggleButton: a button that stays pressed
  …
  Custom component: an empty one, which you fill yourself
```

With *No*, you see all ready-made components, and can search them by typing. greg always asks before it decides, so `VolumeButton` can also become a slider.

**It knows all of them**, by many names: `LoginTextArea` is a text area, `NameInputText` an input, `BirthdayPicker` a choice of pickers, `UsersTable` a data grid, `SalesBarChart` a chart with bars, `MainSidebar` a
navigation. The text comes from the name, too: the button says *Login*. And `DeleteButton` is red, `SaveButton` can have the right icon, and `LoginPassword` shows dots.

### How to use it

greg writes the file, and then tells you exactly what to do with it, with the names of *your* project:

```text
  created  components/loginbutton/login_button.go

1. Import the package in the file where you want to use it:

    import "todo-app-test/components/loginbutton"

2. Put it between the other elements of a page, window or dialog, for example in App (app.go:11):

    return ui.ColumnWithProps(ui.StackProps{Gap: 12},
        ui.Text("Something above"),
        ui.Component(loginbutton.LoginButton), // here
    )

3. Decide what happens. In components/loginbutton/login_button.go, replace the call of log.Print:

    onClick      runs on a click, and on Enter or Space

4. To react to the pointer, listen to it. (For another look only, use &:hover in a stylesheet.)

    ui.Listen(ui.Listeners{
        OnHover: func(over bool) { log.Print("the pointer is here: ", over) },
    }, ui.Component(loginbutton.LoginButton))
```

The file is short, and yours to change:

```go
// LoginButton is a button with a text.
func LoginButton(ctx ui.Context) ui.Node {
	// onClick runs on a click, and on Enter or Space.
	onClick := func() {
		log.Print("LoginButton: click")
	}

	return ui.ButtonWithProps(ui.ButtonProps{Text: "Login", OnClick: onClick})
}
```

In a terminal, greg asks two more questions after that: whether you want a [controller](#the-logic-in-a-file-of-its-own), and whether you want a stylesheet. Enter means no.

### Where the files are

Everything that belongs to a component is in a folder of its own, `components/` followed by its name:

```text
components/loginform/
  login_form.go               what is on screen
  login_form_controller.go    the logic, with a controller
  login_form.scss             how it looks, with a stylesheet
  login_form_styles.go        is made from the stylesheet
  login_form_test.go          the test, with -test
```

In Go, each folder is a package. So you import the folder, and write its name in front: `loginform.LoginForm`. What else is in there, such as `loginform.LoggedIn`, does not get in the way of other components. To move a component to another project, copy its
folder.

**Do you prefer one folder for all of them?** With `-flat`, the files go directly into `components`, and the component is `components.LoginForm`. Both can be mixed. Components that you already have stay where they are, and greg finds them there.
Pages are next to each other in `pages/`.

### Events and values

There are two ways to handle events, and greg takes the one that fits:

- **In the component,** like above. It is complete in itself, and placed with `ui.Component`.
- **Where it is used.** Everything with a value works like that, because the page needs the value. The component gets properties, and is placed with `ui.ComponentWithProps`:

  | | |
  | --- | --- |
  | `Value` | connects it with a state: `Value: name.Bind()`. Then `name.Get()` is always what the user has entered |
  | `OnChange` and others | a function for each event that you need; you can leave them out |

With `-props`, a button gets properties as well: `Text` and `OnClick`. Take that if the same button does different things in different places.

### More than one word

```sh
greg make:component --button LoginButton          # no questions: a button
greg make:component --data-grid Users             # any name from "greg list:widgets"
greg make:component forms/NameInput               # in components/forms/nameinput
greg make:component PriceTag amount:float onBuy:func   # your own properties
greg make:component -custom Dial                  # an empty one, whatever the name sounds like
greg make:component --card UserCard -style -test  # with a stylesheet of its own, and a test
```

| Flag | |
| --- | --- |
| `--button`, `--text-area`, `--date-picker` … | begin with this ready-made component. All names work, with or without hyphens |
| `-widget name` | the same, if the name comes from a variable in a script |
| `-custom` | begin with an empty component |
| `-props` | text and events become properties |
| `-controller` | the logic goes into a file of its own; see [below](#the-logic-in-a-file-of-its-own) |
| `-style` | a [stylesheet](styling.md#components-with-their-own-stylesheet) that belongs only to this component |
| `-test` | a test |
| `-yes` | accept what greg recognizes, without questions |
| `-flat` | directly into the folder, without [one of its own](#where-the-files-are) for the component |
| `-dir folder` | another folder than `components`. A folder in the name, as in `forms/NameInput`, is one inside of it |
| `-force` | replace existing files. Otherwise, greg never overwrites code |

Types for your own properties are `string`, `int`, `float`, `bool`, `time`, `func` and `node`.

**Component or widget?** There is no difference. A widget is a component that is ready-made. That is why there is only `make:component`.

## The logic in a file of its own

```sh
greg make:component LoginButton -controller
```

```text
  created  components/loginbutton/login_button.go               what is on screen
  created  components/loginbutton/login_button_controller.go    what happens: a method for each event
```

That is optional, and only worth it for components with a lot of logic. In a terminal, greg asks whether you want it; Enter means no. The view then only says which method handles which event, such as `OnClick: c.OnClick`. For a component that you already have, `greg make:controller LoginForm` finds it, creates the second file next to it, and shows how to connect
it.

At the end of the controller is a **list of all events of all elements**, each as a complete method in a comment, with its parameters. For another event, copy its line, remove the `//`, and connect it:

```text
//	func (c *LoginFormController) OnHover(over bool) {} // true when the pointer comes, false when it goes
//	func (c *LoginFormController) OnChange(text string) {} // Input, SearchInput, TextField, TextArea, PinInput
```

Forms, dialogs, windows and pages can have a controller, too: `greg make:form Login email:email password:password -controller`. That of a form has the methods `Validate`, `OnSubmit`, `OnSuccess` and `OnFailure`; the [tutorial about a login](tutorials/15-login-form.md) fills them in.

[Controllers](controllers.md) explains everything.

## Generating other code

| Command | Generates |
| --- | --- |
| `greg make:page Reports` | a page |
| `greg make:form Contact name:text email:email born:date` | a type, a form for it, and a function that checks the values. `Save`, `OnSaved` and `OnFailed` say what happens |
| `greg make:dialog Rename` | a dialog |
| `greg make:window Preferences` | a second window |
| `greg make:store Cart` | data that several components share |
| `greg make:hook Toggle` | a hook of your own |
| `greg make:style Tables` | a stylesheet for the application |
| `greg make:theme Midnight -base macos` | a theme, based on a built-in one |
| `greg make:test Startup` | a test of the application |

`make:component` also leads to the first four of them: `ContactForm` sounds like a form. The first four also have `-controller`, `-style` and `-test`. Each command shows how to use the result. `greg make page …`, with a space, does the same, and without a name, greg asks for it.

Types for the fields of forms are `text`, `email`, `password`, `longtext`, `number`, `bool` and `date`.

All of them accept a folder in the name, `-dir folder`, and `-force` to replace existing files.

## What components are there?

```sh
greg list:components          # those of your project, and the ready-made ones
greg list:components login    # only what contains this word
greg list:widgets             # the ready-made ones, with what they are for
greg list:widgets date        # what has to do with dates
```

`list:components` shows where each component of your project is, and how to place it:

```text
In this project
  App                    ui.Component(App)                       app.go:11
  LoginButton            ui.Component(loginbutton.LoginButton)   components/loginbutton/login_button.go:10
```

The [widget guide](widgets/README.md) has pictures of all of them.

## Finding mistakes

```sh
greg dev -inspector                          # shows what each thing on screen is, as in a browser
greg dev -trace                              # shows what happens while you use the application
greg events                                  # shows which controller handles, sends and catches what
greg events -check                           # only what does not fit together, for CI
greg drive 'click "Save"' 'wait "Saved"'     # uses it without a window, for scripts and agents
```

[The inspector](inspector.md) has a page of its own. [Finding mistakes](debugging.md) shows how to read the other output, and answers questions such as "I click, and nothing happens".

## Building and packaging

```sh
greg build                                  # a single file, in bin/
greg package                                # Notes.app, Notes.exe, or a folder for Linux, in dist/
greg package -target macos,windows,linux    # for others, in dist/macos/, dist/windows/ …
greg package -target choose                 # lets you select from a list
greg package -target all
```

All of them can be made on any system.

| `-target` | |
| --- | --- |
| `macos` | all Macs, in one application |
| `macos-silicon`, `macos-intel` | only Macs with Apple silicon (M1 and later), or with an Intel processor. The files are half as large |
| `windows`, `linux` | usual computers, with 64 bits (x86_64) |
| `windows-arm`, `linux-arm` | computers with an ARM processor, such as the Raspberry Pi 4 |
| `windows-x86`, `linux-x86` | old computers with 32 bits. Applications there have one window, and no file dialogs of the system |
| `all` | `macos`, `windows`, `windows-arm`, `linux` and `linux-arm` |

Other usual names work, too: `macos-arm64`, `windows-x86_64`, `linux/amd64`. If you know Go, there are also `-os` and `-arch`.

`greg icon my-icon.png` sets the icon. See [Icon and packaging](packaging.md).

## Questions, and scripts without them

For questions and lists, greg uses [gum](https://github.com/charmbracelet/gum). If you do not have it, greg installs it once with `go install`, into the folder of your Go programs; no administrator is needed. If that is
not possible, for example without the internet, the questions look simpler, but work the same.

Without a terminal, such as in a script or in CI, greg never asks. `make:component` then creates an empty component, unless a flag such as `--button`, `-widget` or `-yes` says something else.

| Environment variable | |
| --- | --- |
| `GREG_PROMPTS=plain` | simple questions, without gum |
| `GREG_PROMPTS=none` | no questions at all |

## All commands

| Command | |
| --- | --- |
| `greg new <Name>` | creates an application |
| `greg dev` | runs it, and applies changes while you work |
| `greg run` | runs it once |
| `greg test` | runs the tests; accepts the arguments of `go test` |
| `greg build` | compiles it to a single file |
| `greg package` | makes an application to install |
| `greg make:component <Name>` | [creates a component](#creating-components) from a ready-made one, or an empty one |
| `greg make:controller <Component>` | [moves the logic](#the-logic-in-a-file-of-its-own) of a component into a file of its own |
| `greg make:…` | [generates other code](#generating-other-code) |
| `greg events`, `greg drive` | [find mistakes](#finding-mistakes) |
| `greg list:components`, `greg list:widgets` | [show what there is](#what-components-are-there) |
| `greg styles build`, `validate`, `watch` | compile or check stylesheets, see [Styling](styling.md#compiling-stylesheets) |
| `greg themes` | lists the built-in themes |
| `greg icons arrow` | finds built-in icons |
| `greg icon <image>` | sets the icon of the application |
| `greg doctor` | looks for problems with the installation and the project |
| `greg upgrade` | uses the latest version of GoReactGUI in the project, and [adapts your code](#versions) |
| `greg version` | shows the versions |

`greg help <command>` explains each of them with all flags; the [reference](reference/greg.md) shows the same for all commands. Commands work in every
folder of a project.

## If greg does not work

`greg doctor` checks the installation of Go, the versions, and in a project also the settings, stylesheets, icon and code.

| | |
| --- | --- |
| `command not found: greg` | The folder of Go programs is not in the `PATH`; see [Installation](#installation) |
| It cannot be installed | `go run github.com/mcisback/go-react-gui/greg@latest new MyApp` works without installing, and so does a [download](https://github.com/mcisback/go-react-gui/releases/latest) |
| Inside of a project | `go tool greg dev` uses the version that the project has noted |
| Downloads fail | greg lists the commands that are missing. Repeat them later. Behind a proxy, set `HTTPS_PROXY` |

Everything greg does can also be done with Go alone:

| Instead of | |
| --- | --- |
| `greg new` | [Getting started without greg](getting-started.md) |
| `greg dev` | `go run -tags dev .` applies changes of stylesheets; restart it after changes of code |
| `greg run`, `test`, `build` | `go run .`, `go test ./...`, `go build -ldflags "-s -w" .` |
| `greg styles build` | `go tool greg styles build`; there is no way around the compiler for stylesheets |
| `greg package` | `go build` makes a program without an icon; see [Building the application](getting-started.md#building-the-application) |
| `greg make:…` | write the files yourself, or copy an example from the [widget guide](widgets/README.md) |

## Versions

Stylesheets have to be compiled by the version of greg that fits the version of GoReactGUI in the project. You do not
have to care about that: `greg new` notes the version in `go.mod`, and if another one is installed, it
hands over to the noted one. So everybody who works on a project gets the same results.

- `greg upgrade` changes the version of the project. If properties or functions have new names in the new version, it also changes them in your code, and says in which files. That includes tests, and files for other systems. It only touches
  what belongs to GoReactGUI, not your own names. Commit before, so that you can look at the changes with `git diff`.
- `go install github.com/mcisback/go-react-gui/greg@latest` changes the one that is installed. `greg upgrade` asks whether to do that, too, if it is older than the project.
- `greg version` shows both. In a project, `greg` lists the commands of the version that the project uses, and tells you if yours is another one.
- In CI, nothing needs to be installed: `go tool greg test`.

## In a project without greg

greg also works in other modules that use GoReactGUI. To note the version there:

```sh
go get -tool github.com/mcisback/go-react-gui/greg
```

`greg.json` and `dev.go` are optional. The former tool `goreactgui` still exists and has the commands `styles` and
`package`. Use greg instead, with the same arguments: `go tool goreactgui styles build .` is now
`greg styles build`.
