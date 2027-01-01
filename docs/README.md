# Documentation

**New here?** Do the first two [tutorials](tutorials/README.md): [install everything](tutorials/01-install.md) and
[your first application](tutorials/02-first-application.md). They take about an hour, and after that you can find your way through everything else.

## I want to …

| | |
| --- | --- |
| … learn it step by step | [Tutorials](tutorials/README.md): fourteen complete applications, from a counter to a board with cards |
| … find a component | [Widget guide](widgets/README.md): all of them with pictures and code |
| … know every option of a component, function or type | [Reference](reference/README.md) |
| … do something specific | [Recipes](recipes.md): loading, saving, undo, pages, sharing state, opening web pages |
| … find out why nothing happens after a click | [Finding mistakes](debugging.md) |
| … know which component this is, or where a color comes from | [The inspector](inspector.md) |
| … understand a message, or why something does not start | [Troubleshooting](troubleshooting.md) |
| … give my application to others | [Publishing](tutorials/12-publishing.md), [Icon and packaging](packaging.md) |

## Topics

- [Components, state and effects](components.md): how the framework thinks. Read it after the second tutorial.
- [Controllers](controllers.md): the logic of a component in a file of its own, and events between components
- [The inspector](inspector.md): point at something, see what it is, and change it live
- [Finding mistakes](debugging.md): watch what happens; also for coding agents
- [greg](greg.md): the command line tool, and what to do without it
- [Layout](layout.md): sizes, space and scrolling
- [Built-in themes](themes.md): a picture of each one
- [Styling](styling.md): themes, SCSS, animations and effects
- [Input and focus](input.md): pointer, keyboard, shortcuts and text
- [Drag and drop](drag-and-drop.md): lists, boards, trees, and files from other applications
- [Windows, popups and dialogs](windows.md): also the clipboard, closing, and what backends support
- [Icon and packaging](packaging.md): an application for the Dock, the Explorer and menus
- [Signing your application](signing.md): so that Windows and macOS trust it
- [Testing](testing.md): components and whole applications without a display
- [Getting started without greg](getting-started.md): a tutorial with nothing but Go

## Working on the framework

- [Architecture](architecture.md): packages, the path of a frame, and why things are as they are
- [Writing a backend](backends.md)
- [Design: accessibility](accessibility-design.md): how screen readers are connected, and what is missing
- [Testing by hand](testing-by-hand.md): a list for half an hour with a real computer. No knowledge needed
- [Contributing](../CONTRIBUTING.md): setup, tests, and how to add a widget, property or theme

## How this documentation stays correct

- Every example is compiled by a test, and so is every stylesheet.
- A program follows all tutorials, step by step, and runs their tests.
- The reference is generated from the source code, and incomplete descriptions are an error.
- Every component must have an example. The pictures are made from the examples.
