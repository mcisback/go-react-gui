# Widgets

The basic elements, in the package `ui`. Menus, dialogs, tables, dates and other ready-made components
are in the [component catalog](components-catalog.md). Names in stylesheets and parts are listed in
[Styling](styling.md#styling-elements).

- [Containers](#containers): `Box`, `Row`, `Column`, `ScrollView`, `Spacer`, `Divider`
- [Text](#text)
- [Buttons](#buttons)
- [Checkbox, Switch and Radio](#checkbox-switch-and-radio)
- [TextField](#textfield)
- [Image](#image)
- [Popups and windows](#popups-and-windows)
- [Grouping and themes](#grouping-and-themes)
- [Icons and drawing](#icons-and-drawing)
- [Building your own](#building-your-own)

<!-- given: func save() {} -->
<!-- given: var name, search ui.State[string] -->
<!-- given: var accepted, on ui.State[bool] -->
<!-- given: var rows []ui.Node -->

Three things hold for all of them:

- **`ID` and `Classes`** are for stylesheets.
- **`Style`** is an appearance given in Go. It has priority over stylesheets, and zero values mean
  "not set".
- **Controls are controlled.** They show the value you pass and report what the user wants. If
  you ignore the report, nothing changes.

## Containers

`Column` arranges its children from top to bottom and `Row` from left to right. Both take
`StackProps`:

| Field | |
| --- | --- |
| `Gap` | distance between the children |
| `Padding` | distance to the edge, on all sides |
| `Align` | across the direction: `AlignStretch` (the default), `AlignStart`, `AlignCenter`, `AlignEnd` |
| `Justify` | along the direction: `JustifyStart`, `JustifyCenter`, `JustifyEnd`, `JustifySpaceBetween`, … |
| `Grow` | share of the free space around it to take up |

```go
ui.Row(ui.StackProps{Gap: 8, Align: ui.AlignCenter},
	ui.Text("Name"), ui.Spacer(), ui.Button("Save", save))
```

Three more arrange their children in other ways: `Wrap` starts another line when one is full, `Grid`
has columns of equal width, and `Stack` puts its children on top of each other.

```go
ui.Wrap(ui.StackProps{Gap: 8}, rows...)
ui.Grid(ui.GridProps{MinColumn: 220, Gap: 16}, rows...) // as many columns as fit
ui.Stack(ui.StackProps{Align: ui.AlignEnd}, rows...)
```

`Spacer` takes the free space. `Divider` is a horizontal line in a column, `VerticalDivider` a
vertical one in a row.

**`Box`** is what everything else is made of. It is a column with a complete `Style`, handlers for
all [input](input.md), and appearances for states:

```go
ui.Box(ui.BoxProps{
	Style:     ui.Style{Padding: ui.Insets(12), BorderRadius: 8, Background: ui.Hex("#f4f4f5")},
	Hover:     ui.StateStyle{Background: ui.Hex("#e4e4e7")},
	Focus:     ui.StateStyle{Outline: ui.Outline{Color: ui.Hex("#2563eb"), Width: 2}},
	Cursor:    ui.CursorPointer,
	Focusable: true,
	OnClick:   func(*ui.PointerEvent) { save() },
}, ui.Text("A clickable card"))
```

`Name` gives it a name for stylesheets, `State` adds conditions such as `ui.StateSelected`, and
`Disabled` turns off all input for the box and everything inside.

**`ScrollView`** scrolls vertically if its children do not fit. It takes the free space of the column
around it, which therefore needs a definite height; see [Layout](layout.md#scrolling).

```go
ui.ScrollView(ui.ScrollProps{Gap: 4}, rows...)
```

`Horizontal` also scrolls sideways, and a `Handle` from `ui.UseScroll` moves the content from code.

**`VirtualList`** shows any number of rows of equal height, but evaluates only the visible ones:

```go
ui.VirtualList(ui.VirtualListProps{Count: 100_000, RowHeight: 28, Row: func(i int) ui.Node {
	return ui.Text(fmt.Sprint("Row ", i))
}})
```

## Text

```go
ui.Text("Plain text")
ui.TextWith(ui.TextProps{Classes: []string{"muted"}}, "Selected by a stylesheet")
ui.StyledText(ui.TextStyle{Size: 24, Weight: ui.WeightBold, Color: ui.Hex("#2563eb")}, "Styled in Go")
```

Text wraps to the available width, and at `\n`. `TextStyle` has `Family`, `Size`, `Weight`,
`Italic`, `LineHeight`, `Color` and `Align`; what is missing is inherited. The built-in families
are a sans-serif one, with the empty name, and `ui.FamilyMonospace`. Add others through
`WindowOptions.Fonts`:

```go
//go:embed Inter-Regular.ttf
var inter []byte

var options = ui.WindowOptions{Title: "App", Fonts: []ui.FontFile{{Family: "Inter", Data: inter}}}
```

A text has one style. Put several into a `Row` to mix them on one line.

## Buttons

```go
ui.Button("Save", save) // the primary style
ui.ButtonWith(ui.ButtonProps{Variant: ui.Danger, Text: "Delete", OnClick: save, Disabled: rows == nil})
```

Variants: `Primary`, `Secondary`, `Outlined`, `Ghost`, `Link`, `Danger`, `Success`, `Warning`.
`ButtonWith` accepts children, which follow the `Text`, for example an image. Mark the current one
of a group with `State: ui.StateSelected`.

## Checkbox, Switch and Radio

```go
ui.Checkbox(ui.CheckProps{Label: "I agree", Checked: accepted.Get(), OnChange: accepted.Set})
ui.Switch(ui.CheckProps{Label: "Notifications", Checked: on.Get(), OnChange: on.Set})
```

`Indeterminate` shows that only some of a group are checked. A `Radio` is one of several choices.
Which one is checked is up to you:

```go
size := ui.UseState(ctx, "size", "M")
var choices []ui.Node
for _, s := range []string{"S", "M", "L"} {
	choices = append(choices, ui.Radio(ui.RadioProps{
		Label: s, Checked: size.Get() == s, OnSelect: func() { size.Set(s) },
	}))
}
```

## TextField

One line of text. `TextArea` is the same for several lines.

```go
ui.TextField(ui.TextFieldProps{
	Value: name.Get(), OnChange: name.Set,
	Placeholder: "Name", MaxLength: 40, OnSubmit: save,
	Invalid: name.Get() == "",
})
```

| Field | |
| --- | --- |
| `Value`, `OnChange` | the text, and what it should become |
| `Placeholder` | shown while it is empty |
| `OnSubmit` | Enter was pressed |
| `OnFocus`, `OnBlur` | the field got or lost the keyboard |
| `MaxLength` | in characters |
| `Password`, `ReadOnly` | shows dots; can be selected and copied, but not changed |
| `Prefix`, `Suffix` | something inside of the field, such as an icon |
| `Invalid`, `Disabled` | states for styling; a disabled field cannot be used |
| `AutoFocus` | take the focus when the field appears |
| `Handle` | focus it later, see [Input](input.md#moving-the-focus) |

`OnChange` is the place to filter. This one accepts only digits:

<!-- given: var digits ui.State[string] -->

```go
ui.TextField(ui.TextFieldProps{Value: digits.Get(), OnChange: func(s string) {
	if strings.Trim(s, "0123456789") == "" {
		digits.Set(s)
	}
}})
```

Keys (⌘ instead of Ctrl on macOS):

| | |
| --- | --- |
| ← → Home End, with Shift | move the caret, select |
| Ctrl or Alt with ← → | by words |
| Ctrl or Alt with Backspace, Delete | delete a word |
| Ctrl+A, C, X, V | select all, copy, cut, paste |
| Ctrl+Z, Ctrl+Shift+Z or Ctrl+Y | undo, redo |
| double and triple click | select a word, everything |

If the application replaces the text, for example with an empty one after Enter, the undo
history of the field ends.

## Image

Decode a picture once and keep the bitmap. Its texture is created when it is first visible, and
freed when nothing shows it anymore.

```go
func load(file string) (*ui.Bitmap, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		return nil, err
	}
	return ui.NewBitmap(img), nil
}
```

<!-- given: var logo *ui.Bitmap -->

```go
ui.Image(logo, ui.ImageProps{Width: ui.Px(64)}) // the height follows from the proportions
```

Do not modify the image afterwards; make another bitmap. Sides are limited to 8190 pixels.

## Popups and windows

`Popup` and `SubWindow` show their children outside of the normal arrangement, for as long as they
are rendered. See [Windows, popups and dialogs](windows.md).

## Grouping and themes

| | |
| --- | --- |
| `Component`, `ComponentWith`, `Memo` | place a [component](components.md) |
| `Keyed`, `Fragment` | identity, and grouping without a box |
| `Scoped` | a component with [its own stylesheet](styling.md#components-with-their-own-stylesheet) |
| `ThemeProvider` | another theme for a part of the interface |

## Icons and drawing

An `Icon` has the color of the text around it and is sharp at every size. Package
[`icons`](../icons/icons.go) contains about 90; make others from a path in the notation of SVG:

```go
var diamond = &icons.Icon{D: "M12 3l9 9-9 9-9-9z"} // in a square of 24 units

func Mark(ctx ui.Context) ui.Node {
	return ui.Row(ui.StackProps{Gap: 8}, ui.Icon(ui.IconProps{Icon: icons.Search, Size: 20}), ui.Icon(ui.IconProps{Icon: diamond}))
}
```

A `Canvas` draws itself. Positions are in logical units, from its top-left corner:

```go
ui.Canvas(ui.BoxProps{Style: ui.Style{Height: ui.Px(120)}}, func(c *ui.Painter) {
	c.Rect(ui.Rect{W: c.Width, H: c.Height}, 8, c.Token("surface"))
	c.Line(10, 60, c.Width-10, 60, 2, c.Token("primary"))
	c.Circle(c.Width/2, 60, 8, c.Token("primary"))
	c.Text(c.Width/2, 90, "Middle", ui.TextOptions{Align: ui.AlignCenter})
})
```

There are also `Border`, `Polyline`, `Area`, `Stroke` and `Fill` for a `Path`, `Image` and `Clip`. The function is
called whenever the window is painted, so prepare data outside of it. Everything is drawn on the GPU,
with smooth edges.

## Building your own

Look into the [catalog](components-catalog.md) first. A control is a component around a `Box`. This rating works with mouse and keyboard, and can be
styled like the built-in ones:

```go
type RatingProps struct {
	Value    int
	OnChange func(int)
}

func Rating(ctx ui.Context, p RatingProps) ui.Node {
	var stars []ui.Node
	for i := 1; i <= 5; i++ {
		var state ui.StyleState
		if i <= p.Value {
			state = ui.StateChecked
		}
		stars = append(stars, ui.Box(ui.BoxProps{
			Name: "star", State: state,
			OnClick: func(*ui.PointerEvent) { p.OnChange(i) },
		}))
	}
	return ui.Box(ui.BoxProps{
		Name: "rating", Focusable: true, Cursor: ui.CursorPointer,
		OnKeyDown: func(e *ui.KeyEvent) {
			switch e.Key {
			case ui.KeyArrowRight:
				p.OnChange(min(5, p.Value+1))
			case ui.KeyArrowLeft:
				p.OnChange(max(0, p.Value-1))
			default:
				return // let others have the key
			}
			e.StopPropagation()
		},
	}, stars...)
}
```

```scss
rating {
  flex-direction: row;
  gap: 4px;
  align-self: flex-start;

  &:focus-visible { outline: 2px solid var(--ring); outline-offset: 3px; }
}

star {
  width: 18px;
  height: 18px;
  border-radius: 9px;
  background-color: var(--surface-hover);

  &:hover { background-color: var(--border); }
  &:checked { background-color: var(--warning); }
}
```

A checklist for controls: reachable with Tab, usable with the keyboard, a visible focus, a
disabled state, and colors from tokens.
