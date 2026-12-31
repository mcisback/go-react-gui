# greg, the command line tool

greg (from **G**o**RE**act**G**UI) creates projects, generates code, runs your application while you change
it, and makes packages that can be installed.

- [Installation](#installation)
- [A project in a minute](#a-project-in-a-minute)
- [What a project consists of](#what-a-project-consists-of)
- [Working on it: greg dev](#working-on-it-greg-dev)
- [Generating code](#generating-code)
- [Building and packaging](#building-and-packaging)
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
| `components/`, `pages/` | its parts, depending on the template |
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

## Generating code

| Command | Generates |
| --- | --- |
| `greg make:component PriceTag amount:float onBuy:func` | a component with typed properties. `-style` adds a stylesheet of its own, `-test` a test |
| `greg make:page Reports` | a page |
| `greg make:form Contact name:text email:email born:date` | a type, a form for it, and a function that checks the values |
| `greg make:dialog Rename` | a dialog |
| `greg make:window Preferences` | a second window |
| `greg make:store Cart` | data that several components share |
| `greg make:hook Toggle` | a hook of your own |
| `greg make:style Tables` | a stylesheet for the application |
| `greg make:theme Midnight -base macos` | a theme, based on a built-in one |
| `greg make:test Startup` | a test of the application |

Every command shows how to use the result. `greg make component …`, with a space, does the same.

Types for components are `string`, `int`, `float`, `bool`, `time`, `func` and `node`; for forms they are `text`,
`email`, `password`, `longtext`, `number`, `bool` and `date`.

All of them accept `-dir folder`, and `-force` to replace existing files. Without it, greg never overwrites
code. The code is a start and belongs to you: change it as you like.

## Building and packaging

```sh
greg build       # a single file in bin/
greg package     # Notes.app, Notes.exe, or a folder with a menu entry for Linux, in dist/
```

Both work for other systems, too, with `-os darwin`, `-os windows` or `-os linux`, and `-arch amd64` or `-arch arm64`.
`greg icon my-icon.png` sets the icon. See [Icon and packaging](packaging.md).

## All commands

| Command | |
| --- | --- |
| `greg new <Name>` | creates an application |
| `greg dev` | runs it, and applies changes while you work |
| `greg run` | runs it once |
| `greg test` | runs the tests; accepts the arguments of `go test` |
| `greg build` | compiles it to a single file |
| `greg package` | makes an application to install |
| `greg make:…` | [generates code](#generating-code) |
| `greg styles build`, `validate`, `watch` | compile or check stylesheets, see [Styling](styling.md#compiling-stylesheets) |
| `greg themes` | lists the built-in themes |
| `greg icons arrow` | finds built-in icons |
| `greg icon <image>` | sets the icon of the application |
| `greg doctor` | looks for problems with the installation and the project |
| `greg upgrade` | uses the latest version of GoReactGUI in the project |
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

- `greg upgrade` changes the version of the project.
- `go install github.com/mcisback/go-react-gui/greg@latest` changes the one that is installed.
- In CI, nothing needs to be installed: `go tool greg test`.

## In a project without greg

greg also works in other modules that use GoReactGUI. To note the version there:

```sh
go get -tool github.com/mcisback/go-react-gui/greg
```

`greg.json` and `dev.go` are optional. The former tool `goreactgui` still exists and has the commands `styles` and
`package`. Use greg instead, with the same arguments: `go tool goreactgui styles build .` is now
`greg styles build`.
