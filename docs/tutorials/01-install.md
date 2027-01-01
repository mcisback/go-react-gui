# 1. Install everything

At the end of this page, you have a window on your screen that you have made yourself. It takes about ten minutes, most of which are downloads.

- [Step 1: a terminal](#step-1-a-terminal)
- [Step 2: Go](#step-2-go)
- [Step 3: greg](#step-3-greg)
- [Step 4: your first window](#step-4-your-first-window)
- [Step 5: change something](#step-5-change-something)
- [Step 6: an editor](#step-6-an-editor)
- [If greg does not work](#if-greg-does-not-work)
- [If something else goes wrong](#if-something-else-goes-wrong)

## Step 1: a terminal

All commands on these pages are typed into a terminal:

- **macOS:** press ⌘ and the space bar, type `Terminal`, and press Enter.
- **Windows:** press the Windows key, type `Terminal` or `PowerShell`, and press Enter.
- **Linux:** you know how. Usually it is Ctrl+Alt+T.

## Step 2: Go

GoReactGUI is a library for the programming language Go. Download Go from <https://go.dev/dl> and install it like any other program. On macOS with Homebrew,
`brew install go` does the same. **You do not need a C compiler**, and neither Node.js nor a browser.

Open a *new* terminal, and check:

```sh
go version
```

It should answer something like `go version go1.26.1 darwin/arm64`. The number must be 1.25 or higher.

**On Linux**, windows also need some libraries. Every desktop has them. On a minimal Debian or Ubuntu, install them with:

```sh
sudo apt-get install libgl1 libegl1 libx11-6 libxcursor1 libxext6 libxi6 libxinerama1 libxrandr2 libxrender1 \
  libwayland-client0 libwayland-cursor0 libwayland-egl1 libxkbcommon0 libdecor-0-0
```

## Step 3: greg

greg is the command line tool of GoReactGUI. It creates projects, runs them, and does much more. Install it:

```sh
go install github.com/mcisback/go-react-gui/greg@latest
```

This takes a minute the first time. Then let it look at your computer:

```sh
greg doctor
```

```text
  ok       greg v0.12.1
  ok       Go: go1.26.1

This is not the folder of a project, so there is nothing more to check.
```

**`command not found: greg`?** Go puts programs into a folder that your terminal does not know yet. Tell it once:

| | |
| --- | --- |
| macOS | `echo 'export PATH="$PATH:$(go env GOPATH)/bin"' >> ~/.zshrc` |
| Linux | `echo 'export PATH="$PATH:$(go env GOPATH)/bin"' >> ~/.bashrc` |
| Windows | The installer of Go does it. Open a new terminal. If that does not help, add `%USERPROFILE%\go\bin` to the variable `Path` in *Edit the system environment variables* |

Then open a new terminal, and try again.

## Step 4: your first window

Go to the folder where you keep your projects, and create one:

<!-- run -->
```sh
greg new HelloWorld
cd HelloWorld
```

greg writes some files and downloads GoReactGUI. Now start it:

```sh
greg dev
```

<!-- check -->
<!-- shot: hello 720x500 -->
<img src="../images/tutorials/hello.png" width="720" alt="A window with a greeting, a field for a name and a counter">

A window opens, and comes to the front. Type your name, and click on *Add*. The very first start takes up to a minute, because Go compiles everything once. After that, it takes
about a second.

## Step 5: change something

Leave the window open, and place it next to your editor. Open the file `styles/app.scss` in any text editor. Find these lines:

```scss
.app {
  align-items: center;
  justify-content: center;
  padding: 24px;
  background-color: var(--surface);
}
```

Replace `var(--surface)` with `#dbeafe`, and save. **The window turns blue at once**, and your name is still there.

Now open `app.go`, and change the text `Welcome to` to something else. When you save, the application starts again with the new text. If you make a mistake, the terminal
tells you where, and the last working version stays open.

To end, close the window, or press Ctrl+C in the terminal.

🎉 That was it. Everything else is only more of the same: change, save, look.

## Step 6: an editor

Any editor works, but one that knows Go completes names, shows mistakes while you type, and adds imports by itself. If you have none, take
[Visual Studio Code](https://code.visualstudio.com) and install the extension *Go*. It offers to install further tools; say yes. Open your project with *File → Open Folder*.

Next: [your first application](02-first-application.md), in which you write everything yourself.

## If greg does not work

greg is comfortable, but not necessary. There are three other ways:

**Run it without installing.** Put this instead of `greg` in front of every command:

```sh
go run github.com/mcisback/go-react-gui/greg@latest new HelloWorld
```

Inside of a project that greg has created, it is shorter: `go tool greg dev`.

**Download it.** Take the file for your system from the [latest release](https://github.com/mcisback/go-react-gui/releases/latest), and unpack it. On macOS and Linux, this does
both (replace `darwin-arm64` with `darwin-amd64` for a Mac with an Intel processor, or with `linux-amd64`):

```sh
curl -L https://github.com/mcisback/go-react-gui/releases/latest/download/greg-darwin-arm64.tar.gz | tar xz
./greg-darwin-arm64/greg doctor
```

If macOS refuses to open a file that you downloaded with the browser, use the command above, or allow it in *System Settings → Privacy & Security*.

**Use only Go.** A project is an ordinary Go module:

| Instead of | |
| --- | --- |
| `greg dev`, `greg run` | `go run .` (without live changes) |
| `greg test` | `go test ./...` |
| `greg build` | `go build -o HelloWorld .` |
| `greg styles build` | `go tool greg styles build` after every change of a `.scss` file |
| `greg new` | [Getting started without greg](../getting-started.md) shows every step by hand |

## If something else goes wrong

Run `greg doctor` in the folder of the project. It checks your installation, the versions, the stylesheets and the code, and says what to do.

| | |
| --- | --- |
| `go: command not found` | Go is not installed, or the terminal was open before. Open a new one |
| `there is no project here` | You are in another folder. Change into that of the project: `cd HelloWorld` |
| `the folder HelloWorld is not empty` | It exists already. Take another name, or delete it |
| Downloads fail | greg shows the commands that are missing. Repeat them when the internet works again. Behind a company proxy, set `HTTPS_PROXY` |
| `No available video device` | You are connected to a computer without a display, for example with SSH |
| The window stays black on Linux | The graphics libraries are missing; see [step 2](#step-2-go) |
| Something else | [Troubleshooting](../troubleshooting.md), or [ask](https://github.com/mcisback/go-react-gui/issues) |
