# Layout

Layout works like flexbox in CSS, reduced to what applications need. Everything on this page can
be written in Go, as shown here, or in a stylesheet with the
[properties of CSS](styling.md#properties).

- [Units](#units)
- [The model](#the-model)
- [Sizes](#sizes)
- [Free space and missing space](#free-space-and-missing-space)
- [Alignment](#alignment)
- [Several lines, layers and free positions](#several-lines-layers-and-free-positions)
- [Scrolling](#scrolling)
- [Reacting to the size of the window](#reacting-to-the-size-of-the-window)
- [Typical arrangements](#typical-arrangements)
- [Differences from CSS](#differences-from-css)

<!-- given: var content, sidebar, header, toolbar, status, form ui.Node -->
<!-- given: var rows, cards []ui.Node -->

## Units

All lengths are **logical units**. The framework multiplies them by the scale of the display, so
100 units have the same size on a normal and on a high-resolution display. They correspond to `px`
in stylesheets.

```go
ui.Px(200)             // a fixed length
ui.Percent(50)         // half of the content area of the parent
ui.Insets(16)          // the same on all sides
ui.InsetsXY(16, 8)     // left and right, top and bottom
_ = ui.Edges{Left: 12} // single sides
```

The zero `Dimension` means automatic: as large as the content.

## The model

A box places its children in a line, from top to bottom or from left to right. That is the *main
axis*. Along it, children have the size of their content, unless they grow or shrink. Across it,
they are stretched to the size of the box.

```text
Row                                      Column
┌──────────────────────────────┐         ┌────────────────┐
│ padding                      │         │ ┌────────────┐ │
│ ┌──────┐ gap ┌────┐ gap ┌──┐ │         │ └────────────┘ │
│ │      │     │    │     │  │ │         │      gap       │
│ └──────┘     └────┘     └──┘ │         │ ┌────────────┐ │
└──────────────────────────────┘         │ └────────────┘ │
   main axis ─▶                          └────────────────┘
```

Sizes include padding and border, but not margins.

## Sizes

| Field of `Style` | |
| --- | --- |
| `Width`, `Height` | the size |
| `MinWidth`, `MaxWidth`, `MinHeight`, `MaxHeight` | limits, also while growing and shrinking |
| `Basis` | size along the main axis before growing and shrinking |
| `Grow`, `Shrink` | shares of free and of missing space |
| `Padding`, `Margin`, `Gap` | distances inside, outside and between children |

A percentage needs a parent whose size does not depend on its content. Otherwise it acts as
automatic.

## Free space and missing space

**Free space** goes to children with `Grow`, in proportion. With a `Basis` of 0, the children share
the whole space instead of only the rest, and become equally wide:

```go
equal := ui.Style{Grow: 1, Shrink: 1, Basis: ui.Px(0)} // flex: 1 1 0
return ui.RowWithProps(ui.StackProps{Gap: 16},
	ui.BoxWithProps(ui.BoxProps{Style: equal}, ui.Text("One")),
	ui.BoxWithProps(ui.BoxProps{Style: equal}, ui.Text("Two, with much more text")),
)
```

**Missing space** is taken only from children with `Shrink`. The default is 0, so buttons never
collapse. Text is the exception: in a row it gives way and wraps.

**A size given in Go** in the direction of the parent, such as `Style: ui.Style{Height: ui.Px(200)}` in a column, is exactly that
size. Stylesheets, also those of the themes, then do not make the element larger or smaller. Lists and tables, for example, normally
fill the free space.

What still does not fit is drawn beyond the edge, unless the box has `Clip: true`.

## Alignment

`Align` positions children across the axis and `Justify` along it. `AlignSelf` lets a single child
differ:

```go
return ui.ColumnWithProps(ui.StackProps{
	Grow:    1,
	Align:   ui.AlignCenter,
	Justify: ui.JustifyCenter,
},
	ui.Text("In the middle of the window"),
)
```

Children of a column are stretched, so a button in a column is as wide as the column. Use
`Align: ui.AlignStart` there, or put the button into a row.

## Several lines, layers and free positions

| | |
| --- | --- |
| `ui.Wrap` | from left to right, with as many lines as necessary |
| `ui.Grid` | columns of equal width: a fixed number (`Columns`) or as many as fit (`MinColumn`); `Style.Span` covers several |
| `ui.Stack` | all children on top of each other |
| `Style.Absolute` | taken out of the arrangement, and placed by `Top`, `Right`, `Bottom` and `Left` |
| `Style.Aspect` | width divided by height, if only the width is known |

```go
return ui.Box(
	content,
	ui.BoxWithProps(ui.BoxProps{Style: ui.Style{
		Absolute: true,
		Top:      ui.Px(8),
		Right:    ui.Px(8),
	}},
		ui.Text("New"),
	),
)
```

## Scrolling

`ScrollView` has the height that it is given, whatever its content needs. In a column of definite
height, it takes the rest:

```go
return ui.ColumnWithProps(ui.StackProps{Grow: 1}, // as high as the window
	header,
	ui.ScrollView(rows...), // what the header leaves
)
```

**All boxes in between must be bounded, too.** A column that is as high as its content gives a
scroll view nothing to do. If another box is between the window and the scroll view, let it take
the free space, but not more:

```go
bounded := ui.Style{Grow: 1, Shrink: 1, Basis: ui.Px(0)}
return ui.RowWithProps(ui.StackProps{Grow: 1},
	sidebar,
	ui.ColumnWithProps(ui.StackProps{Style: bounded},
		header,
		ui.ScrollView(rows...),
	),
)
```

Alternatively, set a height: `ui.ScrollProps{Style: ui.Style{Height: ui.Px(240)}}`.

To keep some distance between the content and the edge without cutting it off early, pad the part
that scrolls: `.list::part(content) { padding: 16px; }`.

## Reacting to the size of the window

Use media queries. They work without evaluating components:

```scss
.dashboard { flex-direction: row; }

@media (max-width: 760px) {
  .dashboard { flex-direction: column; }
  .sidebar { display: none; }
}
```

Set `MinWidth` and `MinHeight` in `WindowOptions` to the smallest size that you support, and test
it; [Testing](testing.md#sizes-and-themes) shows how.

## Typical arrangements

**A window with a toolbar, a sidebar and a status bar**

```go
return ui.ColumnWithProps(ui.StackProps{Grow: 1},
	toolbar,
	ui.BoxWithProps(ui.BoxProps{
		Style: ui.Style{
			Direction: ui.DirectionRow,
			Grow:      1,
			Shrink:    1,
			Basis:     ui.Px(0),
		},
	},
		sidebar,
		ui.ColumnWithProps(ui.StackProps{Style: ui.Style{
			Grow:   1,
			Shrink: 1,
			Basis:  ui.Px(0),
		}},
			content,
		),
	),
	status,
)
```

**A centered form of limited width**

```go
return ui.ColumnWithProps(ui.StackProps{Grow: 1, Align: ui.AlignCenter, Padding: 24},
	ui.ColumnWithProps(ui.StackProps{
		Gap:   12,
		Style: ui.Style{Width: ui.Percent(100), MaxWidth: ui.Px(420)},
	},
		form,
	),
)
```

**Buttons at the end**

```go
return ui.RowWithProps(ui.StackProps{Gap: 8},
	ui.Spacer(),
	ui.ButtonWithProps(ui.ButtonProps{Variant: ui.Ghost, Text: "Cancel"}),
	ui.Button("Save"),
)
```

**A grid of cards**, with as many columns as fit:

```go
return ui.GridWithProps(ui.GridProps{MinColumn: 240, Gap: 12}, cards...)
```

## Differences from CSS

- The default direction is a column, not a row.
- `flex-shrink` is 0 by default, except for text.
- Sizes include padding and border (`box-sizing: border-box`), margins do not collapse, and there
  is no `margin: auto`; use `Spacer` or `Justify`.
- Absolute boxes are placed relative to their parent, whatever its own position is, and are drawn
  in the order of the tree. There is no `z-index`.
- A `Grid` has only columns of equal width, and there is no baseline alignment.
- Text never loses lines when a column shrinks.
