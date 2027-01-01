# The inspector

Which component is this? Why is there so much space? Where does this color come from? The inspector answers that, like the developer tools of a browser: it opens a second window next to your application, with everything that is on screen.

```sh
greg dev -inspector
```

`greg run -inspector` works, too, and so do two dashes: `--inspector`.

![An application with a highlighted input, and the inspector with its box, its component and the list of all elements](images/inspector.png)

- [Point and click](#point-and-click)
- [Use the application again](#use-the-application-again)
- [The list](#the-list)
- [The details](#the-details)
- [While you work](#while-you-work)
- [Without greg](#without-greg)
- [It is never part of a release](#it-is-never-part-of-a-release)

## Point and click

**Point** at anything in your application. A blue box covers it, and a label says what it is:

| In the label | |
| --- | --- |
| `input.grow` | the name of the element, its `#id` and its `.classes`, written as in a stylesheet |
| `417 × 34` | its size |
| `App > TaskPage > AddTask` | the components that it belongs to, from the outside to the inside |
| margin, border, padding | the space around it, its border, and the space inside. Four numbers mean top, right, bottom, left; two mean top and bottom, left and right |

The colors say where that space is: **blue** is the content, **green** the padding, **yellow** the border and **orange** the margin.

**Click**, and the inspector shows everything about it. Your application does not notice this click, so nothing is deleted or sent by accident. Scrolling works as usual.

## Use the application again

While you pick, your application does not react to clicks. Press <kbd>Esc</kbd>, or the button **Pick** in the inspector, and it does. <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>C</kbd> (on a Mac <kbd>⌘</kbd>+<kbd>⇧</kbd>+<kbd>C</kbd>) turns picking on and off in both windows.

That is how you look at a menu: turn picking off, open the menu, press the shortcut, and point at it. The menu stays open.

## The list

On the left is everything that exists right now. Your components are violet, elements are blue. What is pale exists, but is hidden.

- Point at a line, and it lights up in the application.
- <kbd>↑</kbd> <kbd>↓</kbd> go through the list, <kbd>←</kbd> <kbd>→</kbd> close and open.
- The search finds names, `#ids`, `.classes` and texts.
- **Inside of widgets** also shows what the ready-made components consist of, for example to style a part of them.

## The details

| Section | |
| --- | --- |
| **Box** | the margin, border, padding and content with all numbers, the size, and the position in the window |
| **Component** | the component, the line where it is, how often it was evaluated, its properties, and its states with their current values. For a [controller](controllers.md), that is each of its fields |
| **Events** | which function reacts to what, and the line where it is |
| **Styles** | the rules that apply, the most important one first: the selector, the stylesheet, and whether it belongs to the theme or to your application. Variables such as `var(--primary)` are shown with their value. What another rule overrides is pale. What your Go code says comes first |
| **Computed** | what results from all of that |

The path below the name leads to everything around the element. A click selects it.

Passwords and other secrets are not shown. It depends on the name, as for [traces](debugging.md#secrets).

## While you work

With `greg dev -inspector`, a change of the code starts your application again. The inspector comes back with the same element, at the same place. After changes of a stylesheet, the new rules are there at once.

Together with `-trace`, you see what an element is, and what happens when you use it: `greg dev -inspector -trace`. See [Finding mistakes](debugging.md).

The inspector needs the default backend, because the other one has only one window.

## Without greg

Create the file `inspector.go` next to your `main.go`:

```go
//go:build goreactgui_inspector

package main

import _ "github.com/mcisback/go-react-gui/inspector"
```

and start the application with the tag in the first line:

```sh
go run -tags goreactgui_inspector .
```

Without this tag, Go ignores the file.

## It is never part of a release

What you give to others does not contain the inspector, and nothing can turn it on there:

- Its code only exists with the build tag `goreactgui_inspector`. In every other program, there is not a single line of it, also not inside of the framework.
- Only `greg run` and `greg dev` with `-inspector` set this tag. `greg build` and `greg package` refuse it.
- If somebody builds a program with the tag by hand, it does not show the inspector: that needs to be started by greg or `go run`.

A test builds applications in all these ways and looks inside.
