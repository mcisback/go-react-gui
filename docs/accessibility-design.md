# Design: accessibility

**Screen readers are connected on all three systems with the default backend. Only programs have checked it so far, not people who need it.** This page says how screen readers such as VoiceOver, Narrator, NVDA and Orca could use applications made with GoReactGUI, and what that changes for existing code. For what works today, see
[Accessibility](widgets/README.md#accessibility) in the widget guide.

The translation for the systems is done by [AccessKit](https://accesskit.dev), a library that is included precompiled, as SDL is. That replaced the idea of writing three of our own.

- [Goals](#goals)
- [Three layers](#three-layers)
- [What is there already](#what-is-there-already)
- [What is missing](#what-is-missing)
- [What changes for applications](#what-changes-for-applications)
- [The systems](#the-systems)
- [Steps](#steps)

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

- **Charts** are an image with a name at best. They need a description, or their numbers as a table.
- **Trees** do not say which branches are open, and **tables** do not connect a cell with the title of its column.
- **Rows that are not on screen.** Each row says its place, such as 5 of 100,000, but a reader only finds the visible ones. With the arrow keys, all can be reached.
- **The place of each letter,** for a magnifier that follows the caret.
- **Ebitengine** is not connected.

## What changes for applications

Nothing has to. New and optional are properties for what the framework cannot know: `Label` for a box, button or picture without text, and `Value`, `Min` and `Max` for a control of your own.

## The systems

| | Interface | |
| --- | --- | --- |
| Linux | AT-SPI | over D-Bus, on a thread of AccessKit |
| macOS | NSAccessibility | the class of the view in the window is extended |
| Windows | UI Automation | the window procedure is extended, before the window is visible |

`backend/sdl/reader.go` asks the application for its elements (`backend.Accessible`) after frames, and only while a screen reader is running. It sends those that have changed. What the reader does arrives as `backend.EventAction`, on any thread, and is handled in the next frame.

Popups are windows of their own with SDL. They are described as a part of the window that opened them, and have no connection of their own.

`internal/readertest/check.sh` reads and uses a real window through the interface of each system. CI runs it on all three.

## Steps

1. *Done:* the tree of elements, with a test that every control of the gallery has a name.
2. *Done:* names and values, headings, pictures, places in lists, texts in fields.
3. *Done:* Linux, Windows and macOS.
4. People who use a screen reader every day try it. Only then may the README say that it works well.
5. What is missing above.
