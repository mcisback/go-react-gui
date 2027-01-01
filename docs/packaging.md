# Icon and packaging

- [An icon](#an-icon)
- [An application to install](#an-application-to-install)
- [macOS](#macos)
- [Windows](#windows)
- [Linux](#linux)
- [Options](#options)

## An icon

Without further work, applications have the logo of GoReactGUI as their icon. For your own, put a PNG
or JPEG image next to `main.go`, and give it to the window:

```go
package main

import (
	_ "embed"

	"github.com/mcisback/go-react-gui/ui"
)

//go:embed icon.png
var icon []byte

func main() {
	ui.Run(ui.WindowOptions{Title: "Notes", Icon: icon}, App)
}

func App(ctx ui.Context) ui.Node { return ui.Text("Hello") }
```

This is the icon in the Dock of macOS, in the task bar and in the title bar, also with `go run`.

One image is enough: the framework makes all sizes from it. It should have 1024 × 1024 pixels. One that is
not square gets transparent borders.

On macOS, icons are squares with round corners and a margin. An image that fills its square up to the corners
gets that shape automatically. One with transparent corners stays as it is.

## An application to install

The Finder, the Explorer and the menus of Linux take the icon from files, before the application runs. The
tool [greg](greg.md) makes these files:

```sh
greg package
```

It takes the name, the identifier and the version from `greg.json`, and the icon from `icon.png` next to `main.go`. In a
project without `greg.json`, give them as flags: `greg package -name "Notes" -id com.example.notes -version 1.0.0`.
The result is in the folder `dist`. All packages can be made on any system:

```sh
greg package -target macos      # dist/macos/Notes.app
greg package -target windows    # dist/windows/Notes.exe
greg package -target linux      # dist/linux/notes-linux-amd64
greg package -target all        # these, and those for ARM processors
```

A packaged application shows the icon of its package. `WindowOptions.Icon` is then only necessary for `go run`
and `go build`.

When you give the application to others, include [the licenses](../THIRD_PARTY_LICENSES.md) of the software
that it contains.

## macOS

Move `Notes.app` to the folder *Applications*. If the Dock or the Finder still shows an earlier icon, it
comes from their cache: change the `-version`, or log out and in again.

Applications that others download need a signature from Apple. Without one, macOS refuses to open them at first.
The tool does not sign for distribution, because that requires your developer account. [Signing your application](signing.md) shows
how to do it with the finished `Notes.app`.

An application that is opened from the Finder starts in the folder `/`. Use absolute paths, such as those based on
`os.UserConfigDir`.

## Windows

`Notes.exe` contains the icon, the name and the version, and opens no console. It is a single file that can be
copied anywhere. The tool makes no installer and no shortcut in the start menu.
Windows warns about new programs from the internet; see [Signing your application](signing.md#windows).

The tool does not combine its resources with those of a `.syso` file in your package, and stops if there is one.

## Linux

The folder contains the program, a menu entry and the icon in all sizes. `install.sh` copies them to the right
places:

```sh
dist/notes-linux-amd64/install.sh                   # for you, in ~/.local
sudo dist/notes-linux-amd64/install.sh /usr/local   # for everybody
dist/notes-linux-amd64/install.sh --remove          # removes it again
```

To choose the section of the menu, change `Categories` in the file below `share/applications` before
installing.

Before it is installed, an application has its icon only on desktops that take it from the window. GNOME does not:
there, `go run` shows a general symbol.

If you make packages in another way, such as Flatpak, set `WindowOptions.ID` to the name of your `.desktop`
file without its ending. Otherwise the desktop does not know which entry a window belongs to.

## Options

| Option | |
| --- | --- |
| `-name` | what users see; by default the name of the folder |
| `-id` | identifies the application, such as `com.example.notes`; by default it is made from the import path. Do not change it later: systems then see another application |
| `-version` | up to three numbers; by default `1.0.0` |
| `-icon` | an image; by default `icon.png` next to the program, or else the logo of GoReactGUI |
| `-target` | for which computers, such as `macos`, `macos-silicon`, `windows,linux` or `all`; see [the list](greg.md#building-and-packaging). By default for yours |
| `-os`, `-arch` | the same in the words of Go: `darwin`, `windows` or `linux`, and `amd64`, `arm64` or `386` |
| `-o` | the folder for the result; by default `dist`. With `-target`, there is a folder for each target inside |
| `-tags`, `-ldflags` | for `go build` |

The program can be given as the last argument: `greg package -name "Notes" ./cmd/notes`.
