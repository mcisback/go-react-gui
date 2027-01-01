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
- [Change things live](#change-things-live)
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

While you pick, your application does not react to clicks. Press <kbd>Esc</kbd>, or the button **Pick** in the inspector, and it does. <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>C</kbd> (on a Mac <kbd>Cmd</kbd>+<kbd>Shift</kbd>+<kbd>C</kbd>) turns picking on and off in both windows.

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
| **Styles** | the rules that apply, the most important one first: the selector, the stylesheet, and whether it belongs to the theme or to your application. Variables such as `var(--primary)` are shown with their value. What another rule overrides is pale. **This element** is what your Go code says |
| **Variables** | the variables that these rules use, with their values |
| **Computed** | what results from all of that |

The path below the name leads to everything around the element. A click selects it.

Passwords and other secrets are not shown. It depends on the name, as for [traces](debugging.md#secrets).

## Change things live

Click a value, and it becomes a field. Your application changes while you type.

![The tasks have another color and more space, chosen in the inspector](images/inspector-edit.png)

| | |
| --- | --- |
| **Change a value** | click it and type. <kbd>↑</kbd> <kbd>↓</kbd> make a number larger or smaller by 1, with <kbd>Shift</kbd> by 10 and with <kbd>Alt</kbd> by 0.1. <kbd>Enter</kbd> ends it, <kbd>Esc</kbd> goes back to the value before |
| **Choose a color** | click the small square in front of it. Four sliders appear |
| **Switch something off** | with the box in front of it. That shows what a line is good for |
| **Add something** | click **+ add** in a rule and write it like in a stylesheet: `padding: 12px; color: red`. [Suggestions](#suggestions-while-you-type) help |
| **Change only this element** | do it under **This element**. In all other rules, a change applies to everything that the rule is for |
| **Change a color everywhere** | do it under **Variables**: `--primary` is the main color of the whole application |
| **Try other content** | under **Component**, the properties and states with texts, numbers, colors and switches can be changed, too. How does a very long name look? What if there are 0 results? |

If a value means nothing, the field says why, and the last one that worked stays.

### Suggestions while you type

You do not have to know the names. Type `jus` after **+ add**, and `justify-content` appears. After it, its values do:

<img src="images/inspector-suggestions.png" width="560" alt="A list with the color variables of the theme below a rule, one of which is chosen">

- <kbd>↑</kbd> <kbd>↓</kbd> go through the list. Each value is tried out in your application at once, so you can simply look what fits.
- <kbd>Enter</kbd> or <kbd>Tab</kbd> takes one, and so does a click. After the name of a property, you continue with its value.
- Parts of names are enough: `content` finds `justify-content`, too. In an empty field, <kbd>↓</kbd> shows all properties.
- For colors, there are also the variables of your theme and names such as `tomato`; for lengths, variables such as `--radius`.
- Click a value such as `center`, and the list shows all the others.

Only what works in GoReactGUI is suggested. `justify-items`, for example, belongs to CSS grids, which it does not have.

**Your files stay as they are.** Changes only exist in the running application, as a layer above your code and your stylesheets, and are gone when it starts again. Changed lines are marked, and the arrow next to them takes a change back. At the bottom you see how many there are:

- **Undo all** takes them back. Only states stay, because your application may have continued with them.
- **Copy as CSS** puts them on the clipboard, with the value before and the file that each rule comes from. So you can take over what you like:

```css
/* tasks.scss */
.task {
  gap: 28px; /* was 10px */
  background-color: #ece8ff;
}
```

When you save a stylesheet while `greg dev` is running, it is loaded again, and your changes of its rules end. What you have written into the file is what you see then.

## While you work

With `greg dev -inspector`, a change of the code starts your application again. The inspector comes back with the same element, at the same place. After changes of a stylesheet, the new rules are there at once.

Together with `-trace`, you see what an element is, and what happens when you use it: `greg dev -inspector -trace`. See [Finding mistakes](debugging.md).

If you close the window of the inspector, your application goes on without it. To get it back, start it again.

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
