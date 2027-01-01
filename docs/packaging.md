# Icon and packaging

- [An icon](#an-icon)
- [An application to install](#an-application-to-install)
- [macOS](#macos)
- [Windows](#windows)
- [Linux](#linux)
- [Installers](#installers)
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
copied anywhere. For an entry in the start menu, make an [installer](#installers).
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

## Installers

Many people expect a setup program on Windows, and a package on Linux. Both are optional:

```sh
greg package -target windows,linux -installer
```

| | |
| --- | --- |
| `dist/windows/Notes Setup.exe` | installs for the current user, without the password of an administrator. It adds the start menu entry, and the application appears in the list of installed programs, where it can be removed |
| `dist/linux/notes_1.0.0_amd64.deb` | for Debian, Ubuntu, Linux Mint and others: `sudo apt install ./notes_1.0.0_amd64.deb`, or a double click. For other systems, there is still `install.sh` |
| macOS | has none. People drag the application into the folder *Applications*, so send `Notes.app` as a `.zip` |

Someone who installs a newer version replaces the old one. The data of the application stays, also when it is removed.

**For Windows, you need NSIS,** a free program that makes installers. It works on every system: `winget install NSIS.NSIS` on Windows, `brew install makensis` on macOS, `sudo apt install nsis` on Debian and Ubuntu. The `.deb` needs nothing.

**To sign** the program inside, make the package first, [sign it](signing.md), and then make the installer from it. `-keep` uses the package that is there, instead of making a new one:

```sh
greg package -target windows
signtool sign /a /fd SHA256 /tr http://timestamp.digicert.com /td SHA256 dist/windows/Notes.exe
greg package -target windows -installer -keep
signtool sign /a /fd SHA256 /tr http://timestamp.digicert.com /td SHA256 "dist/windows/Notes Setup.exe"
```

If you need more, such as a license to accept or several languages, write a script of your own for NSIS, or use another tool such as Inno Setup or WiX. All of them can take the program from `dist`.

## Options

| Option | |
| --- | --- |
| `-name` | what users see; by default the name of the folder |
| `-id` | identifies the application, such as `com.example.notes`; by default it is made from the import path. Do not change it later: systems then see another application |
| `-version` | up to three numbers; by default `1.0.0` |
| `-icon` | an image; by default `icon.png` next to the program, or else the logo of GoReactGUI |
| `-target` | for which computers, such as `macos`, `macos-silicon`, `windows,linux` or `all`; see [the list](greg.md#building-and-packaging). By default for yours |
| `-os`, `-arch` | the same in the words of Go: `darwin`, `windows` or `linux`, and `amd64`, `arm64` or `386` |
| `-installer` | makes an [installer](#installers) as well |
| `-keep` | with `-installer`: uses the package that is there already |
| `-o` | the folder for the result; by default `dist`. With `-target`, there is a folder for each target inside |
| `-tags`, `-ldflags` | for `go build` |

The program can be given as the last argument: `greg package -name "Notes" ./cmd/notes`.
