# 9. Your own component

There are more than a hundred components, but not a dial like on a radio. You build one: it is drawn with lines and circles, can be turned with the mouse, the wheel and the keyboard, and has a stylesheet that
belongs only to it.

<img src="../images/tutorials/dial.png" width="520" alt="Three dials with different values">

- [Step 1: the project](#step-1-the-project)
- [Step 2: draw it](#step-2-draw-it)
- [Step 3: turn it](#step-3-turn-it)
- [Step 4: a stylesheet of its own](#step-4-a-stylesheet-of-its-own)
- [Step 5: a test](#step-5-a-test)
- [When is a component good?](#when-is-a-component-good)

You should have done [the first two tutorials](README.md).

## Step 1: the project

<!-- run -->
```sh
greg new Mixer -template blank
cd Mixer
greg make:component Dial value:float onChange:func -custom -style
```

```sh
greg dev
```

`-custom` means that you want an empty component. Otherwise, greg would ask whether you mean a `Gauge`, because that looks like a dial. There are three new files in `components/dial`: `dial.go`, its stylesheet `dial.scss`, and `dial_styles.go`, which is made from it.

## Step 2: draw it

`ui.Canvas` is a box that you paint yourself. It calls your function with a `*ui.Painter` whenever the window is drawn. Replace `components/dial/dial.go`:

<!-- file: components/dial/dial.go -->
```go
// Package dial contains a component. Each component has a folder of its own.
package dial

import (
	"fmt"
	"math"

	"github.com/mcisback/go-react-gui/ui"
)

// DialProps configures a Dial.
type DialProps struct {
	Label    string
	Value    float64 // from 0 to 100
	OnChange func(float64)
}

// The dial begins at the bottom left and goes around to the bottom right.
const (
	from = 0.75 * math.Pi
	to   = 2.25 * math.Pi
)

// arc returns points on a part of a circle.
func arc(x, y, radius, begin, end float64) []ui.Point {
	var points []ui.Point
	for a := begin; a < end; a += 0.05 {
		points = append(points, ui.Point{
			X: x + radius*math.Cos(a),
			Y: y + radius*math.Sin(a),
		})
	}
	return append(points, ui.Point{
		X: x + radius*math.Cos(end),
		Y: y + radius*math.Sin(end),
	})
}

// Dial is a knob for a value.
func Dial(ctx ui.Context, p DialProps) ui.Node {
	knob := ui.Canvas(ui.BoxProps{CSSClasses: []string{"knob"}}, func(c *ui.Painter) {
		x, y := c.Width/2, c.Height/2
		radius := min(x, y) - 6
		angle := from + p.Value/100*(to-from)
		c.Polyline(arc(x, y, radius, from, to), 6, c.Token("border"))
		c.Polyline(arc(x, y, radius, from, angle), 6, c.Token("primary"))
		c.Circle(x, y, radius-12, c.Token("surface"))
		c.Circle(x+(radius-20)*math.Cos(angle), y+(radius-20)*math.Sin(angle), 4, c.Token("primary"))
		c.Text(x, y, fmt.Sprintf("%.0f", p.Value), ui.TextOptions{
			Size:   18,
			Weight: ui.WeightBold,
			Align:  ui.AlignCenter,
			Middle: true,
		})
	})
	label := ui.Text(p.Label)

	return ui.Scoped(ui.ScopeProps{Name: "Dial", Styles: DialStyles},
		ui.Column(ui.StackProps{}, knob, label),
	)
}
```

- Positions are in units from the **top left corner** of the canvas, and `c.Width` and `c.Height` are its size. So the dial works in every size.
- An arc is a line with many points. The mathematics is that of a circle: the cosine for x, the sine for y.
- **`c.Token("primary")`** is a color of the theme. The dial fits every theme, light or dark, without further work.

The size comes from the stylesheet. Replace `components/dial/dial.scss`:

<!-- file: components/dial/dial.scss -->
```scss
// :host is the outermost element of the component.
:host { align-items: center; gap: 6px; width: 110px; }

.knob { width: 100px; height: 100px; }
```

And show some dials in `app.go`:

<!-- file: app.go -->
```go
package main

import (
	"github.com/mcisback/go-react-gui/ui"

	"mixer/components/dial"
)

// App is the whole content of the window.
func App(ctx ui.Context) ui.Node {
	volume := ui.UseState(ctx, "volume", 70.0)
	bass := ui.UseState(ctx, "bass", 35.0)
	treble := ui.UseState(ctx, "treble", 50.0)

	volumeDial := ui.ComponentWithProps(dial.Dial, dial.DialProps{
		Label:    "Volume",
		Value:    volume.Get(),
		OnChange: volume.Set,
	})
	bassDial := ui.ComponentWithProps(dial.Dial, dial.DialProps{
		Label:    "Bass",
		Value:    bass.Get(),
		OnChange: bass.Set,
	})
	trebleDial := ui.ComponentWithProps(dial.Dial, dial.DialProps{
		Label:    "Treble",
		Value:    treble.Get(),
		OnChange: treble.Set,
	})

	return ui.Row(ui.StackProps{CSSClasses: []string{"app"}, Grow: 1},
		volumeDial,
		bassDial,
		trebleDial,
	)
}
```

<!-- check: code -->

## Step 3: turn it

Now it has to react. A canvas has the same properties as every box: `OnPointerDown`, `OnPointerMove`, `OnScroll`, `OnKeyDown`. The dial does **not** change its value itself. It calculates the new one and calls `OnChange`; what happens then is the decision of
the one who uses it.

<!-- file: components/dial/dial.go -->
```go
// Package dial contains a component. Each component has a folder of its own.
package dial

import (
	"fmt"
	"math"

	"github.com/mcisback/go-react-gui/ui"
)

// DialProps configures a Dial.
type DialProps struct {
	Label    string
	Value    float64 // from 0 to 100
	OnChange func(float64)
}

// The dial begins at the bottom left and goes around to the bottom right.
const (
	from = 0.75 * math.Pi
	to   = 2.25 * math.Pi
)

// arc returns points on a part of a circle.
func arc(x, y, radius, begin, end float64) []ui.Point {
	var points []ui.Point
	for a := begin; a < end; a += 0.05 {
		points = append(points, ui.Point{
			X: x + radius*math.Cos(a),
			Y: y + radius*math.Sin(a),
		})
	}
	return append(points, ui.Point{
		X: x + radius*math.Cos(end),
		Y: y + radius*math.Sin(end),
	})
}

// Dial is a knob for a value. Drag up and down, turn the wheel, or use the arrow keys.
func Dial(ctx ui.Context, p DialProps) ui.Node {
	// Where the mouse button was pressed, and the value at that time.
	drag := ui.UseRef(ctx, "drag", struct {
		on       bool
		y, value float64
	}{})

	set := func(v float64) {
		if v = math.Round(max(0, min(100, v))); v != p.Value && p.OnChange != nil {
			p.OnChange(v)
		}
	}

	knob := ui.Canvas(ui.BoxProps{
		CSSClasses: []string{"knob"},
		Focusable:  true,
		Cursor:     ui.CursorPointer,
		OnPointerDown: func(e *ui.PointerEvent) {
			drag.Current.on, drag.Current.y, drag.Current.value = true, e.WindowY, p.Value
		},
		OnPointerMove: func(e *ui.PointerEvent) {
			if drag.Current.on {
				set(drag.Current.value + (drag.Current.y - e.WindowY)) // up is more
			}
		},
		OnPointerUp: func(*ui.PointerEvent) { drag.Current.on = false },
		OnScroll: func(e *ui.ScrollEvent) {
			set(p.Value - math.Copysign(2, e.DY))
			e.StopPropagation()
		},
		OnKeyDown: func(e *ui.KeyEvent) {
			switch e.Key {
			case ui.KeyArrowUp, ui.KeyArrowRight:
				set(p.Value + 1)
			case ui.KeyArrowDown, ui.KeyArrowLeft:
				set(p.Value - 1)
			case ui.KeyHome:
				set(0)
			case ui.KeyEnd:
				set(100)
			default:
				return // the key is for somebody else
			}
			e.StopPropagation()
		},
	}, func(c *ui.Painter) {
		x, y := c.Width/2, c.Height/2
		radius := min(x, y) - 6
		angle := from + p.Value/100*(to-from)
		c.Polyline(arc(x, y, radius, from, to), 6, c.Token("border"))
		c.Polyline(arc(x, y, radius, from, angle), 6, c.Token("primary"))
		c.Circle(x, y, radius-12, c.Token("surface"))
		c.Circle(x+(radius-20)*math.Cos(angle), y+(radius-20)*math.Sin(angle), 4, c.Token("primary"))
		c.Text(x, y, fmt.Sprintf("%.0f", p.Value), ui.TextOptions{
			Size:   18,
			Weight: ui.WeightBold,
			Align:  ui.AlignCenter,
			Middle: true,
		})
	})
	label := ui.Text(p.Label)

	return ui.Scoped(ui.ScopeProps{Name: "Dial", Styles: DialStyles},
		ui.Column(ui.StackProps{}, knob, label),
	)
}
```

<!-- check: code -->

Two ideas deserve attention:

- **`ui.UseRef`** remembers something that is *not visible*, here where the drag began. Unlike a state, changing it does not evaluate the component again.
- **While a mouse button is held, all moves go to the element where it was pressed**, even outside of it. That is why dragging needs no more than this. `e.WindowY` is the position in the window; `e.Y` would be relative to the element.

`Focusable: true` lets the user reach the dial with the Tab key. Without it, `OnKeyDown` would never be called.

## Step 4: a stylesheet of its own

Press Tab: the dial works, but nobody sees where the focus is. That is a job for the stylesheet:

<!-- file: components/dial/dial.scss -->
```scss
// :host is the outermost element of the component.
:host { align-items: center; gap: 6px; width: 110px; }

.knob {
  width: 100px;
  height: 100px;
  border-radius: 50px;
  transition: background-color 150ms ease;

  &:hover { background-color: var(--surface); }
  &:focus { outline: none; }
  &:focus-visible { outline: 2px solid var(--ring); }
}
```

<!-- file: styles/app.scss -->
```scss
.app { align-items: center; justify-content: center; gap: 24px; }
```

**`ui.Scoped`** in `dial.go` connects both. The class `knob` in this stylesheet reaches only this component. If somebody else also calls something `knob`, neither disturbs the other. Therefore the folder can be copied into another
project, or published as a library.

The one who uses the dial can still adapt it from outside, in `styles/app.scss`: `Dial { width: 200px; }`.

<!-- check: code -->
<!-- shot: dial 520x220 -->

## Step 5: a test

Replace `app_test.go`. It tests the dial inside of the application:

<!-- file: app_test.go -->
```go
package main

import (
	"testing"

	"github.com/mcisback/go-react-gui/backend/headless"
	"github.com/mcisback/go-react-gui/ui"

	"mixer/styles"
)

func TestDial(t *testing.T) {
	b := headless.New(func(w *headless.Window) {
		w.Press(ui.KeyTab, 0) // to the first dial
		w.Press(ui.KeyArrowUp, 0)
		w.Find("71") // stops the test if it is not on screen
		w.Press(ui.KeyHome, 0)
		w.Find("0")

		// Drag the second one up by 20 units.
		knob := w.Find("35")
		x, y := knob.X+knob.W/2, knob.Y+knob.H/2
		w.Move(x, y)
		w.Button(true)
		w.Move(x, y-20)
		w.Button(false)
		w.Frame()
		w.Find("55")
	})
	if err := ui.Run(ui.WindowOptions{Backend: b, Theme: styles.Theme}, App); err != nil {
		t.Fatal(err)
	}
}
```

<!-- check -->

## When is a component good?

- [x] It gets everything from outside: `Value` and `OnChange`, instead of its own state. So others can save the value, reset it, or connect two dials.
- [x] It can be reached with Tab, works with the keyboard, and shows the focus.
- [x] It leaves keys alone that it does not need.
- [x] It uses the colors of the theme.
- [x] It has a test.
- [ ] A disabled state is still missing. Add `Disabled bool` to the props, pass it on as `Disabled` of the canvas, and make it pale with `&:disabled { opacity: 0.5; }`.

More about it: [Drawing and your own controls](../widgets/drawing.md), and [stylesheets of components](../styling.md#components-with-their-own-stylesheet). Next: [Your own look](10-your-own-look.md).
