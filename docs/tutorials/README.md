# Tutorials

Step by step, from an empty folder to an application that you can give to others. Each tutorial builds something complete, explains every
step, and shows the whole code, so you can copy it. A program follows all of them regularly, so they work.

**You have never used GoReactGUI?** Begin with 1 and 2. After that, take what you need; the order does not matter much.

**You are new to Go, too?** Do the [Tour of Go](https://go.dev/tour/) first, at least up to *Methods and interfaces*. It takes an afternoon.

| | You build | You learn |
| --- | --- | --- |
| 1 | [Install everything](01-install.md) | your first window, `greg dev`, and what to do if something goes wrong |
| 2 | [Your first application](02-first-application.md) | components, state, layout, styles, tests |
| 3 | [A to-do list](03-todo-list.md) | lists, text input, saving to a file, filters, shortcuts |
| 4 | [Contacts](04-contacts.md) | tables, forms, dialogs, messages, search, export |
| 5 | [A budget with charts](05-budget-dashboard.md) | several pages, numbers, charts, dates |
| 6 | [A text editor](06-text-editor.md) | menus, toolbar, the file dialogs of the system, unsaved changes |
| 7 | [Loading data](07-loading-data.md) | the internet, working in the background, errors, canceling |
| 8 | [Several windows](08-several-windows.md) | a second window that shares data with the first |
| 9 | [Your own component](09-your-own-component.md) | drawing, mouse and keyboard, a private stylesheet |
| 10 | [Your own look](10-your-own-look.md) | themes, dark mode, letting the user choose |
| 11 | [A file manager](11-file-manager.md) | folders, previews, renaming and deleting |
| 12 | [Publishing](12-publishing.md) | an icon, packages for macOS, Windows and Linux, automatic builds |
| 13 | [A board with cards](13-board.md) | drag and drop: cards, a trash can, files from the computer |
| 14 | [Keep it tidy: controllers](14-controllers.md) | the logic in a file of its own, events between components, finding mistakes |
| 15 | [A login form: it works, or it fails](15-login-form.md) | a form that greg writes, what happens on success and on failure, messages in the corner |

There is one more, [without greg](../getting-started.md): a shopping list made with nothing but Go, which shows what greg does for you.

## How to read them

- Commands for the terminal look like this. Type them without the text after `#`:


  `greg dev   # starts the application`

- Above every block of code, there is the name of its file. **Replace the whole content** of the file with it, unless the text says otherwise.
- Leave `greg dev` running in one terminal, and use a second one for other commands. After every step, look at your window.

## When you are done

- The [widget guide](../widgets/README.md) shows every component with a picture and an example.
- [Components, state and effects](../components.md) explains the ideas behind everything. It is worth reading after the second tutorial.
- [Recipes](../recipes.md) answer questions like "How do I …?".
- The [examples](../../examples) are larger applications to look into: a task planner, a budget, and a gallery of all components.
