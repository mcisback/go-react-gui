# Testing by hand

Automatic tests check what is drawn, and use a mouse on all three systems. They cannot tell whether a touchpad feels right, or what happens when a laptop wakes up.
This list is for a person with a real computer. It takes about half an hour, and you do not have to know the framework. You can also do only a part of it: every result helps.

- [Start](#start)
- [The list](#the-list)
- [Report what you found](#report-what-you-found)

## Start

You need [Go](https://go.dev/dl) and a copy of the repository:

```sh
git clone https://github.com/mcisback/go-react-gui
cd go-react-gui
go run ./examples/gallery
```

Leave the terminal visible. If something fails inside, the message appears there. The other applications in the list start in the same way, for example `go run ./examples/tasks`.

## The list

**Window** (`gallery`)

- [ ] It opens in front, in the right size, and the text is sharp.
- [ ] Make it larger and smaller, maximize it, and use full screen. Nothing flickers or stays behind.
- [ ] Move it to a monitor with another scale. Text stays sharp, and clicks arrive where you point.
- [ ] Unplug that monitor while the window is on it.
- [ ] Minimize it, and bring it back. Change to other applications and back.
- [ ] Let the computer sleep while it is open, and wake it up.
- [ ] Change the system from light to dark while it is open.
- [ ] Leave it alone for a minute. In the task manager or activity monitor, it uses almost no processor time.

**Mouse and touchpad** (`gallery`)

- [ ] Scroll with a wheel and with a touchpad, slowly and fast. The direction is the same as in other applications.
- [ ] Open menus, lists and dialogs close to the edges of the screen. Click next to them to close them.
- [ ] Drag a slider, and leave the window while you hold the button.
- [ ] Drag cards, and a file from your file manager into the window (`board`).

**Keyboard** (`gallery`, `tasks`)

- [ ] Go through a page with Tab and Shift+Tab. You always see where you are.
- [ ] Type with your own keyboard layout: accents, dead keys, `@`, `€`, brackets.
- [ ] If you write Chinese, Japanese or Korean: type with your input method. The text being composed appears in the field, underlined, and the suggestions next to it. Click on a button in the middle of a word: nothing is lost, and nothing appears twice.
- [ ] Copy, cut, paste and undo, also from and to other applications. Use the shortcuts of your system: Cmd on macOS, Ctrl elsewhere.
- [ ] Hold a key until it repeats.

**Screen reader** (`gallery`, `tasks`)

- [ ] Start the one of your system, and then the application: Narrator with Ctrl+Windows+Enter, VoiceOver with Cmd+F5, Orca with Super+Alt+S. Go through a page with Tab. It says what each thing is, its name, and what it is set to.
- [ ] Type in a field, and move through the text with the arrow keys. It reads letter by letter.
- [ ] Open a menu and a list of options, and move with the arrow keys. It reads each row.
- [ ] If you use a screen reader every day, your opinion counts more than this list: what is missing, what is too much?

**Dialogs and several windows** (`windows`)

- [ ] On macOS: the menu *Count* is at the top of the screen. Choose *Add one* there, and press Cmd+U and Cmd+I. Each does it exactly once.
- [ ] Start the application a second time while it is minimized. The first window comes back, and there is no second one.
- [ ] Open the dialogs for files and messages, and cancel them.
- [ ] Open several windows, and close them in another order.
- [ ] Close the application with the button of the window, and with the shortcut of the system.

**A package**

- [ ] `go run ./greg new ../Try -framework .`, then `cd ../Try` and `go tool greg package`. The application starts from the file manager, with an icon in the Dock or the task bar.

## Report what you found

[Open an issue](https://github.com/mcisback/go-react-gui/issues/new), also if everything worked: then the table in the [README](../README.md#what-is-tested) can say so. Please write:

- the version: `go run ./greg version`, and the commit from `git log -1 --oneline`
- the system and its version; on Linux, also the desktop, and whether it uses X11 or Wayland
- the graphics card, the monitors and their scale
- for each problem: what you did, what you expected, what happened, and what the terminal shows. A picture helps.

If something looks wrong only on your computer, try it with `-backend ebitengine` as well, for example `go run ./examples/gallery -backend ebitengine`. If that works, the cause is in the other backend, which saves a lot of searching.
