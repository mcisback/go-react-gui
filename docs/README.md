# Documentation

**Start here**

1. [Getting started](getting-started.md): install the framework and build a small application,
   with styles and a test.
2. [greg](greg.md): the command line tool, which creates projects, runs them while you change them, and more.
3. [Components, state and effects](components.md): how the framework thinks. Read this before
   writing anything larger.

**Guides**

- [Widgets](widgets.md): the basic elements, with their properties
- [Component catalog](components-catalog.md): menus, dialogs, tables, dates, forms and more, and what is planned
- [Layout](layout.md): sizes, space and scrolling
- [Styling](styling.md): themes, SCSS, animations and effects
- [Input and focus](input.md): pointer, keyboard, shortcuts and text
- [Windows, popups and dialogs](windows.md): also the clipboard and what backends support
- [Icon and packaging](packaging.md): an application for the Dock, the Explorer and menus
- [Testing](testing.md): components and whole applications without a display

**When you need something specific**

- [Recipes](recipes.md): loading data, saving, undo, confirmations, menus, forms
- [Troubleshooting](troubleshooting.md): messages and surprises, with their causes

**Working on the framework**

- [Architecture](architecture.md): packages, the path of a frame, and why things are as they are
- [Writing a backend](backends.md)
- [Contributing](../CONTRIBUTING.md): setup, tests, and how to add a widget, property or theme

The reference of all functions and types is in the source. Read it with `go doc`:

```sh
go doc github.com/mcisback/go-react-gui/ui             # overview
go doc github.com/mcisback/go-react-gui/ui BoxProps    # one type
```

A test compiles every example in these pages, so they fit the version they come with.
