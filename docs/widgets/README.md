# Widget guide

All components, each with a picture, code to copy, and advice. To try them live, with their source:

```sh
go run github.com/mcisback/go-react-gui/examples/gallery@latest
```

![The gallery in four themes](../images/gallery.png)

**New here?** Begin with the [tutorials](../tutorials/README.md), and come back when you need something.

- [All components](#all-components)
- [How to read the examples](#how-to-read-the-examples)
- [How values work](#how-values-work)
- [What all of them have](#what-all-of-them-have)
- [Styling](#styling)
- [Accessibility](#accessibility)
- [Performance](#performance)
- [Planned](#planned)

<!-- given: func save() {} -->

## All components

| Page | Components |
| --- | --- |
| [Text, icons and images](text.md) | `Text`, `Heading`, `Paragraph`, `Caption`, `Label`, `ErrorText`, `Truncated`, `SelectableText`, `Link`, `Code`, `CodeBlock`, `Kbd`, `Quote`, `Icon`, `Image` |
| [Containers](containers.md) | `Row`, `Column`, `Spacer`, `Divider`, `Wrap`, `Grid`, `Stack`, `Box`, `Listen`, `ScrollView`, `VirtualList`, `SplitView`, `Card`, `StatCard`, `GroupBox`, `DescriptionList`, `Avatar`, `Collapsible`, `Accordion` |
| [Buttons](buttons.md) | `Button`, `ActionButton`, `IconButton`, `ToggleButton`, `CopyButton`, `ButtonGroup`, `MenuButton`, `SplitButton` |
| [Text and number inputs](inputs.md) | `Input`, `SearchInput`, `Field`, `NumberInput`, `TagInput`, `PinInput`, `TextField`, `TextArea` |
| [Choices](choices.md) | `Checkbox`, `Switch`, `RadioGroup`, `Radio`, `Segmented`, `Select`, `MultiSelect`, `CheckboxGroup`, `Slider`, `RangeSlider`, `Rating`, `ColorSwatches` |
| [Dates and times](dates.md) | `DatePicker`, `Calendar`, `TimeInput` |
| [Forms](forms.md) | `UseForm`, `FormField` |
| [Navigation](navigation.md) | `NavList`, `Tabs`, `Breadcrumb`, `Pagination`, `Steps` |
| [Menus and commands](menus.md) | `Shortcuts`, `MenuBar`, `SystemMenuBar`, `Toolbar`, `StatusBar`, `ContextMenu`, `Menu`, `CommandPalette` |
| [Dialogs, messages and popups](overlays.md) | `Dialog`, `ConfirmDialog`, `Drawer`, `Toaster`, `UseToasts`, `Tooltip`, `HoverCard`, `Popover`, `Popup`, `SubWindow` |
| [Feedback](feedback.md) | `Alert`, `Badge`, `Chip`, `EmptyState`, `ProgressBar`, `CircularProgress`, `Spinner`, `Skeleton`, `SkeletonText`, `Sparkline` |
| [Lists, trees and tables](collections.md) | `List`, `Tree`, `DataGrid`, `ColumnMenu`, `Sortable` |
| [Charts](charts.md) | `Chart`, `Pie`, `Heatmap`, `Gauge` |
| [Files and folders](files.md) | `Explorer`, `FolderTree`, `PathBreadcrumb`, `Preview`, `FileDrop` |
| [Drawing and your own controls](drawing.md) | `Canvas`, and how to make more |

`Component`, `ComponentWithProps`, `Keyed`, `Fragment` and `Memo` put components into the tree; see [Components, state and effects](../components.md). `Scoped` and
`ThemeProvider` are about [styling](../styling.md).

All of them are tested with mouse and keyboard, in all themes, light and dark, and work with both [backends](../windows.md#choosing-a-backend). The API can still
change before version 1.0.

## How to read the examples

A block of code is the **content of a component**. To try it, put it into the function `App` of a new project:

```go
func App(ctx ui.Context) ui.Node {
	return widgets.Badge("New", widgets.Primary) // the code of the example
}
```

Functions like `save()` stand for something that your application does. Your editor adds the imports, if it has support for Go. By hand, they are:

```go
import (
	"github.com/mcisback/go-react-gui/icons"
	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)
```

The names tell where something comes from: `ui.` has the basic elements, `widgets.` the ready-made ones.

**Or let greg write it.** For each component in this guide, there is a flag, which creates a file with a working example and tells you how to use it:

```sh
greg make:component --date-picker Birthday
greg make:component LoginButton             # recognizes the button by the name, and asks
```

See [Creating components](../greg.md#creating-components).

## How values work

There are three ways to use a component that has a value:

| | |
| --- | --- |
| `Value: name.Bind()` | It shows and changes a state. This is the usual way. |
| `Value: ui.Bind(price, setPrice)` | It shows a value, and calls your function when the user wants another one. If you do not store it, nothing changes. |
| without `Value` | It keeps the value itself, beginning with `Default`. Good if you only need to know about changes. |

```go
name := ui.UseState(ctx, "name", "Ada")
return ui.ColumnWithProps(ui.StackProps{Gap: 12},
	widgets.Input(widgets.InputProps{Label: "Name", Value: name.Bind()}),
	widgets.Input(widgets.InputProps{
		Label: "In capitals",
		Value: ui.Bind(strings.ToUpper(name.Get()), name.Set),
	}),
	widgets.Input(widgets.InputProps{
		Label:    "On its own",
		Default:  "Hello",
		OnChange: func(s string) { log.Print(s) },
	}),
)
```

`OnChange` is called in all three cases, and only when the user changes something. Do not switch between the ways while a component is visible.

The basic elements of package `ui`, such as `ui.Checkbox` and `ui.TextField`, have no `Bind`. They take the value and a function: `Checked: on.Get(), OnChange: on.Set`.

## What all of them have

| | |
| --- | --- |
| `ID`, `CSSClasses` | for [stylesheets](../styling.md#styling-elements), and to find an element in tests |
| `Style` | appearance and layout in Go. It has priority over stylesheets. Zero values mean "not set" |
| `Disabled` | ignores the user |

Properties that you leave out have a sensible default. The [reference](../reference/README.md) lists **every property of every component**, and so does your editor.

## Styling

All components take their colors from the [tokens](../styling.md#tokens) of the theme. Change them like everything else, by name, class, ID and part:

```scss
datagrid::part(header) { background-color: var(--primary); color: var(--primary-foreground); }
calendar::part(day).today { border: 1px solid var(--danger); }
dialog { border-radius: 4px; }
.my-button { font-weight: 700; }
```

The names:

| | |
| --- | --- |
| Text | classes `h1` to `h4`, `paragraph`, `label`, `error`, `codeblock`; `code`, `kbd`, `quote` |
| Buttons | `button` with a class for the variant, class `icon-button`; `buttongroup` |
| Inputs | `field`, `input`, `textarea`, `numberinput`, `taginput`, `pininput` |
| Choices | `checkbox`, `switch`, `radio`, `select`, `option`, `optiongroup`, `radiogroup`, `checkboxgroup`, `segmented`, `slider`, `rating`, `swatches` |
| Dates | `calendar`, `select.date`, `timeinput` |
| Navigation | `tabs`, `tab`, `breadcrumb`, `pagination`, `steps`, `navlist`, `navitem` |
| Menus | `menuitem`, `menubar`, class `toolbar`, `statusbar`, `dialog.palette` |
| Containers | classes `card` and `stat`; `groupbox`, `descriptions`, `avatar`, `collapsible`, `accordion`, `splitview` |
| Overlays | `backdrop`, `dialog`, `drawer`, `popup.popover`, `popup.tooltip`, `toast` |
| Feedback | classes `alert` and `badge`; `chip`, `emptystate`, `progress`, `ring`, `spinner`, `skeleton`, `sparkline` |
| Collections | `list`, `tree`, `datagrid`, `sortable` |
| Dragging | `dragpreview`, `filedrop`; the parts `dropline` of all collections |
| Charts | `chart`, `pie`, `heatmap`, `gauge` |

The [reference](../reference/widgets.md) names the parts of each component. The rules of the themes are in
[`_widgets.scss`](../../themes/scss/core/_widgets.scss).

## Accessibility

- Everything can be used with the keyboard, and shows where the focus is.
- Dialogs keep the focus inside.
- `Theme.SetReducedMotion` and `SetHighContrast` affect all components. The settings of the system are not
  read yet.
- **Screen readers** receive what is on screen, and can use it: Narrator and NVDA on Windows, VoiceOver on macOS, Orca on Linux. This is new. Programs check it on all three systems, but nobody who needs a screen reader has tried it yet; [tell us](../testing-by-hand.md) if you do. With `backend/ebitengine`, they see nothing.
- Your part is names. Text on a button and the label of a `Field` are names already. For a button with only an icon, set `Label`, and for a picture `ui.ImageProps.Label`. [A test](../testing.md#checking-the-result) can find what has none.
- In a chart, the arrow keys go from value to value, and each is read. Give it a `Title`, which is its name.

## Performance

Measured on Linux/arm64 with Go 1.26.12, up to the finished drawing commands:

| | |
| --- | --- |
| `DataGrid` with 100,000 rows: scroll by ten rows, twice | 0.20 ms |
| the same: sort by a text column | 14 ms |
| Chart with a million values: move the pointer | 0.09 ms |
| the same: zoom by one step | 1.2 ms |
| 100 `Input`s: type a letter and delete it | 0.25 ms |

An idle window uses no CPU with any of them, except for `Spinner`, `Skeleton` and an indeterminate
`ProgressBar`, which move. Remove these when they are not needed.

An application contains only the components that it uses. All themes contain the styles of all
components, which adds about 0.1 MB.

## Planned

None of this exists yet. The order is that of the plan, not a promise.

| | |
| --- | --- |
| **Next** | property grid; date ranges in a `DatePicker`; tree with columns; thumbnails; more charts (radar, tree map, funnel) |
| **Then** | docking and saved workspaces; code editor with highlighting; log, diff and JSON viewers; Markdown; image viewer |
| **Later** | rich text; node editor and diagrams; Gantt charts and boards; terminal; audio and video in separate modules |
| **Platform** | custom title bars; dragging files out of the window |
