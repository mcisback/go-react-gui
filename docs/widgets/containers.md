# Containers

Everything in a window is arranged by containers. This page shows them all; [Layout](../layout.md) explains how sizes come
about.

- [Column and Row](#column-and-row) · [Spacer and Divider](#spacer-and-divider) · [Wrap](#wrap) · [Grid](#grid) ·
  [Stack](#stack) · [Box](#box) · [Listen](#listen)
- [ScrollView](#scrollview) · [VirtualList](#virtuallist) · [SplitView](#splitview)
- [Card](#card) · [StatCard](#statcard) · [GroupBox](#groupbox) · [DescriptionList](#descriptionlist) · [Avatar](#avatar)
- [Collapsible](#collapsible) · [Accordion](#accordion)

<!-- given: func save() {} -->
<!-- given: func tile(s string) ui.Node { return ui.BoxWithProps(ui.BoxProps{Style: ui.Style{Padding: ui.InsetsXY(14, 10), Background: ui.Hex("#dbeafe"), BorderRadius: 6}}, ui.StyledText(ui.TextStyle{Color: ui.Hex("#1e3a8a")}, s)) } -->

In the pictures, `tile` makes a small blue box with a text.

**Two forms.** `ui.Column(a, b)` takes only the content. `ui.ColumnWithProps(ui.StackProps{Gap: 8}, a, b)` takes properties first. All containers that work without properties have both: `Column`, `Row`, `Wrap`, `Grid`, `Stack`, `Box`, `ScrollView`, `SplitView` and `Card`.

## Column and Row

`Column` puts its children below each other, `Row` next to each other.

<!-- show: row 420x150 -->
<img src="../images/widgets/row.png" width="420" alt="A row above a column">

```go
return ui.ColumnWithProps(ui.StackProps{Gap: 8},
	ui.RowWithProps(ui.StackProps{Gap: 8}, tile("One"), tile("Two"), tile("Three")),
	tile("Below"),
)
```

| Property | |
| --- | --- |
| `Gap` | space between the children |
| `Padding` | space around them, on all sides |
| `Align` | across the direction: `AlignStretch` (the default), `AlignStart`, `AlignCenter`, `AlignEnd` |
| `Justify` | along the direction: `JustifyStart`, `JustifyCenter`, `JustifyEnd`, `JustifySpaceBetween` and others |
| `Grow` | how much of the free space the container takes, compared to its neighbors |
| `Style` | everything else |

All options: [`Column`](../reference/ui.md#columnwithprops), [`Row`](../reference/ui.md#rowwithprops).

## Spacer and Divider

A `Spacer` takes the free space, and so pushes what follows to the other end. `Divider` is a line in a column,
`VerticalDivider` one in a row.

<!-- show: spacer 420x110 -->
<img src="../images/widgets/spacer.png" width="420" alt="A title at the left, a button at the right, and a line below">

```go
return ui.ColumnWithProps(ui.StackProps{Gap: 10},
	ui.RowWithProps(ui.StackProps{Gap: 8, Align: ui.AlignCenter},
		ui.Text("Unsaved changes"),
		ui.VerticalDivider(),
		ui.Text("Page 3"),
		ui.Spacer(),
		ui.Button("Save", save),
	),
	ui.Divider(),
)
```

## Wrap

Like a `Row`, but begins another line when one is full.

<!-- show: wrap 320x130 -->
<img src="../images/widgets/wrap.png" width="320" alt="Boxes in two lines">

```go
return ui.WrapWithProps(ui.StackProps{Gap: 8},
	tile("Monday"),
	tile("Tuesday"),
	tile("Wednesday"),
	tile("Thursday"),
	tile("Friday"),
)
```

## Grid

Columns of equal width. Give either their number with `Columns`, or with `MinColumn` how narrow they may become. Then
there are as many as fit into the window.

<!-- show: grid 420x130 -->
<img src="../images/widgets/grid.png" width="420" alt="Five boxes in three columns">

```go
return ui.GridWithProps(ui.GridProps{MinColumn: 110, Gap: 8},
	tile("1"),
	tile("2"),
	tile("3"),
	tile("4"),
	tile("5"),
)
```

A child with `Style.Span` takes up several columns.

## Stack

Puts its children on top of each other, the last one in front.

<!-- show: stack 300x130 -->
<img src="../images/widgets/stack.png" width="300" alt="A badge in the corner of a box">

```go
return ui.Stack(
	ui.BoxWithProps(ui.BoxProps{
		Style: ui.Style{
			Height:       ui.Px(90),
			Background:   ui.Hex("#dbeafe"),
			BorderRadius: 8,
		},
	}),
	ui.BoxWithProps(ui.BoxProps{Style: ui.Style{
		Absolute: true,
		Top:      ui.Px(8),
		Right:    ui.Px(8),
	}},
		widgets.Badge("New", widgets.Danger),
	),
)
```

## Box

What everything else is made of: a rectangle with any style that reacts to the mouse and the keyboard. Use it for controls
of your own.

<!-- show: box 340x90 -->
<img src="../images/widgets/box.png" width="340" alt="A gray box with a text">

```go
return ui.BoxWithProps(ui.BoxProps{
	Style: ui.Style{
		Padding:      ui.Insets(12),
		BorderRadius: 8,
		Background:   ui.Hex("#f4f4f5"),
	},
	Hover:     ui.StateStyle{Background: ui.Hex("#e4e4e7")},
	Focus:     ui.StateStyle{Outline: ui.Outline{Color: ui.Hex("#2563eb"), Width: 2}},
	Cursor:    ui.CursorPointer,
	Focusable: true, // with Tab; Enter and Space click it
	OnClick:   func(*ui.PointerEvent) { save() },
}, ui.Text("Click me"))
```

[Input and focus](../input.md) explains all handlers, and [Drawing and your own controls](drawing.md#your-own-control) makes a complete
control from boxes. All options: [`Box`](../reference/ui.md#boxwithprops), [`Style`](../reference/ui.md#style).

## Listen

Tells when the pointer is over something, when it has the keyboard focus, or when it is clicked, for elements that have no property for that:

```go
hint := ui.UseState(ctx, "hint", "")
return ui.ColumnWithProps(ui.StackProps{Gap: 8},
	ui.Listen(ui.Listeners{
		OnHover: func(over bool) { // true when it comes, false when it goes
			if over {
				hint.Set("Keeps everything as it is now")
			} else {
				hint.Set("")
			}
		},
		OnFocus: func() { log.Print("the keyboard is here") },
		OnBlur:  func() { log.Print("and gone again") },
	}, ui.Button("Save", save)),
	ui.Text(hint.Get()),
)
```

`OnClick` is for elements that do not handle clicks themselves, such as a text, a picture or a button without a function. What handles its clicks keeps them:

<!-- given: func remove() {} -->

```go
deleteButton := ui.Button("Delete")

return ui.Listen(ui.Listeners{OnClick: remove}, deleteButton)
```

It is no container of its own: layout and styles are as if it was not there. With several elements inside, moving from one to the other changes nothing. For a different *look*, `:hover` and `:focus-within` in a [stylesheet](../styling.md#selectors) are simpler, and for a
hint, there is a [`Tooltip`](overlays.md#tooltip). All options: [`Listeners`](../reference/ui.md#listeners).

## ScrollView

Scrolls when its content does not fit.

<!-- show: scrollview 300x160 -->
<img src="../images/widgets/scrollview.png" width="300" alt="A list of lines with a scroll bar">

```go
var lines []ui.Node
for i := range 30 {
	lines = append(lines, ui.Text(fmt.Sprint("Line ", i+1)))
}
return ui.ScrollViewWithProps(ui.ScrollProps{Gap: 6}, lines...)
```

**It needs a height.** It takes the free space of the column around it. If that column itself is as high as its content,
there is no free space, and nothing scrolls. Usually, `Grow: 1` on the columns around it helps; see
[Layout](../layout.md#scrolling).

With `Horizontal`, it also scrolls sideways. To scroll from code, use a handle: `scroll := ui.UseScroll(ctx, "log")`,
`Handle: scroll`, and later `scroll.ScrollTo(0, 0)`.

For thousands of rows, use a `VirtualList` or a [`List`](collections.md#list).

## VirtualList

Any number of rows of the same height. Only the visible ones are evaluated.

<!-- show: virtuallist 300x150 -->
<img src="../images/widgets/virtuallist.png" width="300" alt="The first of a hundred thousand rows">

```go
return ui.VirtualList(ui.VirtualListProps{
	Count:     100_000,
	RowHeight: 26,
	Row: func(i int) ui.Node {
		return ui.Text(fmt.Sprint("Row ", i+1))
	},
})
```

It only shows rows. A [`List`](collections.md#list) can also select, move and open them.

## SplitView

Two areas with a line between them that the user can drag.

<!-- show: splitview 460x180 -->
<img src="../images/widgets/splitview.png" width="460" alt="Three areas">

```go
return widgets.SplitViewWithProps(widgets.SplitViewProps{
	Default: 150,
	Min:     100,
	Max:     300,
},
	widgets.Paragraph("Drag the line."),
	widgets.SplitViewWithProps(widgets.SplitViewProps{Vertical: true, Default: 60},
		widgets.Paragraph("Top"),
		widgets.Paragraph("Bottom"),
	),
)
```

Like a `ScrollView`, it needs a height. `FromEnd` keeps the size of the second area instead of the first. To remember the
position, bind `Size` to a state and save it.

## Card

Groups what belongs together, with a title, actions and a footer. All of them can be left out.

<!-- show: card 380x230 -->
<img src="../images/widgets/card.png" width="380" alt="A card with title, text and buttons">

```go
return widgets.CardWithProps(widgets.CardProps{
	Title:       "Backup",
	Description: "Last one 2 hours ago",
	Icon:        icons.Save,
	Actions:     []ui.Node{widgets.Badge("Active", widgets.Success)},
	Footer: []ui.Node{
		ui.Button("Back up now", save),
		ui.ButtonWithProps(ui.ButtonProps{Variant: ui.Ghost, Text: "Settings"}),
	},
}, widgets.Paragraph("Your files are copied every day."))
```

## StatCard

A number with its development, for dashboards. `Inverse` says that less is better, which swaps the colors.

<!-- show: statcard 520x230 -->
<img src="../images/widgets/statcard.png" width="520" alt="Two numbers with trends">

```go
return ui.GridWithProps(ui.GridProps{Columns: 2, Gap: 16},
	widgets.StatCard(widgets.StatCardProps{
		Label:  "Revenue",
		Value:  "$48,210",
		Icon:   icons.Chart,
		Change: 12.5,
		Note:   "since last month",
		Trend:  []float64{3, 4, 3.5, 5, 4.8, 6, 7.2, 6.9, 8},
	}),
	widgets.StatCard(widgets.StatCardProps{
		Label:   "Errors",
		Value:   "17",
		Icon:    icons.AlertTriangle,
		Change:  -30,
		Inverse: true,
		Note:    "less is better",
		Trend:   []float64{9, 8, 8.5, 6, 7, 4, 3, 3.5, 2},
	}),
)
```

## GroupBox

A title above related controls, for example in settings.

<!-- show: groupbox 340x170 -->
<img src="../images/widgets/groupbox.png" width="340" alt="Two switches with a title">

```go
sound := ui.UseState(ctx, "sound", true)
return widgets.GroupBox("Notifications",
	ui.Switch(ui.CheckProps{
		Label:    "Play a sound",
		Checked:  sound.Get(),
		OnChange: sound.Set,
	}),
	ui.Switch(ui.CheckProps{Label: "Show on the lock screen"}),
)
```

## DescriptionList

Names and values in two columns. A `Detail` has a `Value`, or a `Node` with something else than text.

<!-- show: descriptionlist 340x130 -->
<img src="../images/widgets/descriptionlist.png" width="340" alt="Names and values">

```go
return widgets.DescriptionList(
	widgets.Detail{Label: "Name", Value: "Ada Lovelace"},
	widgets.Detail{Label: "Born", Value: "1815"},
	widgets.Detail{Label: "Status", Node: widgets.Badge("Active", widgets.Success)},
)
```

## Avatar

The initials of a person in a circle. The color depends on the name, so a person always has the same.

<!-- show: avatar 260x80 -->
<img src="../images/widgets/avatar.png" width="260" alt="Three circles with initials">

```go
return ui.RowWithProps(ui.StackProps{Gap: 10},
	widgets.Avatar("Ada Lovelace", 40),
	widgets.Avatar("Grace Hopper", 40),
	widgets.Avatar("Alan Turing", 40),
)
```

## Collapsible

A section that can be opened and closed.

<!-- show: collapsible 380x120 -->
<img src="../images/widgets/collapsible.png" width="380" alt="An open section">

```go
return widgets.Collapsible(widgets.CollapsibleProps{
	Title:   "Advanced settings",
	Icon:    icons.Settings,
	Default: true,
},
	widgets.Paragraph("Only visible while the section is open."),
)
```

The content is only rendered while it is visible, so its state is lost when the section closes. `Keep` prevents that.

## Accordion

Several sections, of which one is open at a time, or more with `Multiple`.

<!-- show: accordion 420x190 -->
<img src="../images/widgets/accordion.png" width="420" alt="Three sections, the first of which is open">

```go
return widgets.Accordion(widgets.AccordionProps{
	Default: []string{"How do I start?"},
	Items: []widgets.AccordionItem{
		{
			Title:   "How do I start?",
			Icon:    icons.Help,
			Content: widgets.Paragraph("With greg new."),
		},
		{Title: "What does it cost?", Content: widgets.Paragraph("Nothing.")},
		{Title: "Not yet available", Disabled: true},
	},
})
```
