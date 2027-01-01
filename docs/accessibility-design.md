# Design: accessibility

**This is a plan. Only the first step is done: the list of what is on screen. Screen readers still see nothing.** It says how screen readers such as VoiceOver, Narrator, NVDA and Orca could use applications made with GoReactGUI, and what that changes for existing code. For what works today, see
[Accessibility](widgets/README.md#accessibility) in the widget guide.

- [Goals](#goals)
- [Three layers](#three-layers)
- [What is there already](#what-is-there-already)
- [What is missing](#what-is-missing)
- [What changes for applications](#what-changes-for-applications)
- [The systems](#the-systems)
- [Steps](#steps)
- [Open questions](#open-questions)

## Goals

- Existing applications get a useful result by compiling again.
- No CGO, as everywhere in the framework.
- It costs nothing while no screen reader is running.
- It can be tested without a screen reader.

## Three layers

```text
scene (boxes and texts) ─▶ tree of accessible nodes ─▶ backend ─▶ UI Automation, NSAccessibility, AT-SPI
                                                        ◀─ focus, click, set the value
```

1. `internal/scene` makes a tree of accessible nodes from the boxes: role, name, value, states, bounds, actions, and an identifier that stays the same.
2. `backend` gets an optional interface for it, such as `Clipboard` and `Dialogs` are today. A backend without it works as before.
3. Each system gets a translation. That is the larger part of the work.

Actions come back as ordinary input on the UI thread: a click on a button calls its `OnClick`, in the same way as with the mouse.

## What is there already

`Outline` lists what is on screen for programs, for `greg drive` and for tests. It knows the captions of controls, the labels of fields, values, and the states focused, disabled, checked, selected, indeterminate, invalid and
read-only. Passwords are shown there as dots. Accessible nodes need the same, as data instead of text.

Elements have names for stylesheets, and most names say the role:

| Name | Role |
| --- | --- |
| `button`, `input`, `textarea`, `checkbox`, `switch`, `radio` | the same |
| `slider`, `progress`, `select`, `tab`, `tabs`, `menubar`, `menuitem`, `dialog`, `list`, `tree`, `calendar` | the same, or the closest one of the system |
| `datagrid` | table |
| `toast` | a message that is read aloud when it appears |
| `box`, `row`, `column`, `grid` and others that arrange | none; only what is inside |

## What is missing

- **Limits of sliders and ratings.** Their value is known, but not the minimum and the maximum.
- **Images and charts** need a description.
- **Headings** are texts with a class.
- **Rows that are not on screen.** A list with 100,000 rows creates only the visible ones. The tree has to say how many there are, and scroll when the reader moves on.
- **Positions in text fields,** so that a reader can read letter by letter.

## What changes for applications

Nothing has to. New and optional would be properties for what the framework cannot know, for example:

- a label for a box or button that has no text
- a role for a control of your own
- a description for an image or a chart
- "leave this out", for decoration

Properties are added to structs such as `BoxProps`, so existing code compiles as before. The names are to be decided with the first version, before 1.0.

## The systems

| | Interface | Without CGO | Most difficult |
| --- | --- | --- | --- |
| Linux | AT-SPI | messages over D-Bus, which can be written in Go | the protocol for texts |
| macOS | NSAccessibility | Objective-C through `purego`, which the SDL backend already uses | objects that live as long as the system uses them |
| Windows | UI Automation | COM objects made of callbacks | calls that arrive on other threads, and the number of interfaces |

SDL gives access to the native window on all three, which is where each of them begins. Ebitengine might follow later.

## Steps

1. *Done:* the tree of nodes, as `Elements` of the [backend for tests](testing.md), with a test that every control of the gallery has a name.
2. *Partly done:* `Label` and `Value` for boxes and buttons. Headings, descriptions of images, and the number of rows that are not on screen are missing.
3. One system completely. **Linux first** is the suggestion: D-Bus needs no native code, and CI can read the tree with the programs that exist for it.
4. Windows and macOS.
5. People who use a screen reader every day try it. Only then may the README say that it works.

Step 1 is useful on its own, because `Outline`, `greg drive` and tests can use the same tree.

## Open questions

- Whether COM objects made of Go callbacks are reliable enough on Windows, or whether a small library in C, included precompiled as SDL is, is the better way. A small trial has to answer that before step 4.
- Whether D-Bus is a new dependency, or a few hundred lines of our own.
- Popups are windows of their own with SDL. Each system has to learn that they belong to the button that opened them.
