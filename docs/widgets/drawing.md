# Drawing and your own controls

- [Canvas](#canvas): draw anything
- [Your own control](#your-own-control) · [With a stylesheet](#with-a-stylesheet) · [A checklist](#a-checklist)

First look whether something [exists already](README.md). Most special things can be put together from `Box`, `Row` and the ready-made
components. The [tutorial about components](../tutorials/09-your-own-component.md) goes through all of this slowly.

## Canvas

A box that you paint yourself. Positions are in logical units, from its top left corner.

<!-- show: canvas 420x180 -->
<img src="../images/widgets/canvas.png" width="420" alt="A curve with an area below">

```go
return ui.Canvas(ui.BoxProps{Style: ui.Style{Height: ui.Px(140)}}, func(c *ui.Painter) {
	blue := c.Token("primary") // the colors of the theme, also in dark mode
	c.Rect(ui.Rect{W: c.Width, H: c.Height}, 8, c.Token("surface"))
	var points []ui.Point
	for x := 0.0; x <= c.Width; x += 4 {
		points = append(points, ui.Point{X: x, Y: 60 - 40*math.Sin(x/45)})
	}
	c.Area(points, c.Height, blue.WithAlpha(0.3), blue.WithAlpha(0))
	c.Polyline(points, 2, blue)
	c.Circle(c.Width/2, 60-40*math.Sin(c.Width/90), 5, blue)
	c.Text(c.Width/2, c.Height-24, "Middle", ui.TextOptions{Align: ui.AlignCenter})
})
```

| | |
| --- | --- |
| `Rect`, `Border`, `Circle` | areas and frames; rounded corners |
| `Line`, `Polyline`, `Area` | lines, and the area below them |
| `Fill`, `Stroke` | a `ui.Path` in the notation of SVG |
| `Text`, `Image` | |
| `Clip` | only draws inside of a rectangle |
| `Width`, `Height`, `Token(name)` | the size, and the colors of the theme |

The function is called whenever the window is painted. Do calculations before, not inside. Everything is drawn on the graphics card, with smooth
edges. All methods: [`Painter`](../reference/ui.md#painter).

A canvas has the same handlers as a `Box`. This one shows where the pointer is:

```go
at := ui.UseState(ctx, "at", ui.Point{})
return ui.Canvas(ui.BoxProps{
	Style:         ui.Style{Height: ui.Px(140)},
	OnPointerMove: func(e *ui.PointerEvent) { at.Set(ui.Point{X: e.X, Y: e.Y}) },
}, func(c *ui.Painter) { c.Circle(at.Get().X, at.Get().Y, 6, c.Token("primary")) })
```

## Your own control

A control is a component around a `Box`. It shows a value from its properties, and reports what the user wants. This one works with the mouse and the keyboard:

<!-- show: own-control 240x70 -->
<img src="../images/widgets/own-control.png" width="240" alt="Five dots, three of them filled">

```go
type DotsProps struct {
	Value    int
	OnChange func(int)
}

func Dots(ctx ui.Context, p DotsProps) ui.Node {
	var dots []ui.Node
	for i := 1; i <= 5; i++ {
		color := ui.Hex("#d4d4d8")
		if i <= p.Value {
			color = ui.Hex("#2563eb")
		}
		dots = append(dots, ui.BoxWithProps(ui.BoxProps{
			Style: ui.Style{
				Width:        ui.Px(18),
				Height:       ui.Px(18),
				BorderRadius: 9,
				Background:   color,
			},
			OnClick: func(*ui.PointerEvent) { p.OnChange(i) },
		}))
	}
	return ui.BoxWithProps(ui.BoxProps{
		Name:      "dots",
		Focusable: true,
		Cursor:    ui.CursorPointer,
		Style: ui.Style{
			Direction:    ui.DirectionRow,
			Gap:          4,
			AlignSelf:    ui.AlignStart,
			BorderRadius: 9,
		},
		Focus: ui.StateStyle{Outline: ui.Outline{
			Color:  ui.Hex("#2563eb"),
			Width:  2,
			Offset: 3,
		}},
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
	}, dots...)
}

func Example(ctx ui.Context) ui.Node {
	value := ui.UseState(ctx, "value", 3)
	return ui.ComponentWithProps(Dots, DotsProps{Value: value.Get(), OnChange: value.Set})
}
```

To let it keep its value itself, like the built-in ones do without `Value`, use [`ui.UseBinding`](../reference/ui.md#usebinding).

## With a stylesheet

The colors above are fixed, and wrong in dark mode. Better, the control only says *what* something is, and a stylesheet says how it looks. Give the elements names
and states instead of a `Style`:

```go
var state ui.StyleState
if i := 1; i <= 3 {
	state = ui.StateChecked
}
return ui.BoxWithProps(ui.BoxProps{Name: "dot", State: state})
```

```scss
dot {
  width: 18px;
  height: 18px;
  border-radius: 9px;
  background-color: var(--border);

  &:hover { background-color: var(--muted-foreground); }
  &:checked { background-color: var(--primary); }
}
```

`greg make:component Dots -custom -style` creates a component with a [stylesheet of its own](../styling.md#components-with-their-own-stylesheet), which applies nowhere else.

## A checklist

- [ ] It can be reached with Tab: `Focusable`.
- [ ] It works with the keyboard, and passes on keys that it does not need.
- [ ] The focus is visible.
- [ ] It has a disabled state.
- [ ] Its colors are tokens of the theme.
- [ ] It has a [test](../testing.md).
