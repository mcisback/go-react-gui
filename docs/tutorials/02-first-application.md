# 2. Your first application

You build a counter for drinking water, and write every line yourself. On the way, you meet the few ideas on which everything else is built: **components**, **state**, **layout** and
**stylesheets**.

<!-- picture of the result -->
<img src="../images/tutorials/water-style.png" width="420" alt="The finished counter: a number of glasses, a bar, and two buttons">

- [Step 1: an empty project](#step-1-an-empty-project)
- [Step 2: what is in it?](#step-2-what-is-in-it)
- [Step 3: more than one text](#step-3-more-than-one-text)
- [Step 4: something to click](#step-4-something-to-click)
- [Step 5: make it beautiful](#step-5-make-it-beautiful)
- [Step 6: a component of your own](#step-6-a-component-of-your-own)
- [Step 7: a test](#step-7-a-test)
- [Step 8: give it to somebody](#step-8-give-it-to-somebody)

You need greg; see [Install everything](01-install.md).

## Step 1: an empty project

This time, take the template with almost nothing in it:

<!-- run -->
```sh
greg new Water -template blank
cd Water
```

Start it, and leave it running for the rest of the tutorial:

```sh
greg dev
```

You see a window with the text *Hello from Water*.

## Step 2: what is in it?

Open the folder in your editor. Two files matter now.

`main.go` opens the window. You rarely need to change it. Its most important part is:

<!-- given: func App(ctx ui.Context) ui.Node { return nil } -->

```go
err := ui.Run(ui.WindowOptions{
	Title:  "Water",
	Width:  900,
	Height: 640,
}, App)
```

The last word, `App`, is the name of a function. This function is in `app.go`, and says **what is in the window**:

```go
// App is the whole content of the window.
func App(ctx ui.Context) ui.Node {
	return ui.ColumnWithProps(ui.StackProps{CSSClasses: []string{"app"}, Grow: 1},
		ui.Text("Hello from Water"),
	)
}
```

Read it from the inside to the outside:

- `ui.Text("…")` is a text.
- `ui.Column(…)` puts things below each other. To change something about the column, there is a second form, `ui.ColumnWithProps`. It takes the **properties** first, here `ui.StackProps{…}`, and then the things. `CSSClasses` gives it a name for the stylesheet, and `Grow: 1` lets it fill the window.
- `App` returns the result. A function like that is called a **component**. It takes a `ctx`, which you only pass on, and returns a `ui.Node`: a part of
  the interface.

You do not tell the window to draw something. You **describe** what should be there, and GoReactGUI takes care of the rest.

## Step 3: more than one text

Replace the content of `app.go` with this, and save:

<!-- file: app.go -->
```go
package main

import (
	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

// App is the whole content of the window.
func App(ctx ui.Context) ui.Node {
	title := widgets.Heading(1, "Water")
	amount := ui.Text("0 of 8 glasses")
	drinkButton := ui.Button("I drank a glass")
	resetButton := ui.Button("Start again")

	return ui.ColumnWithProps(ui.StackProps{CSSClasses: []string{"app"}, Grow: 1},
		title,
		amount,
		ui.RowWithProps(ui.StackProps{Gap: 8}, drinkButton, resetButton),
	)
}
```

The window shows a title, a text, and two buttons. What is new?

- `widgets.Heading` comes from the package `widgets`, which contains everything that is ready-made. The basic things are in `ui`. Both are listed at the top, after `import`.
- `ui.Row` puts things next to each other. `ui.RowWithProps` does the same with properties, here with a `Gap` of 8 units between them.
- Rows and columns can contain each other. Every interface is made like that.
- `title := …` gives a part a **name**. The last lines then only say how the parts are arranged, and you can read them like a sketch of the window: a title, an amount, and a row with two buttons.

You could also write everything directly into `ui.Column(…)`, without names. It does the same. Names make it easier to find things later.

The buttons do nothing yet, because nobody has told them what to do.

## Step 4: something to click

A button needs a function that it calls. And the number has to be stored somewhere. That is what **state** is for:

<!-- file: app.go -->
```go
package main

import (
	"fmt"

	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

const goal = 8 // glasses

// App is the whole content of the window.
func App(ctx ui.Context) ui.Node {
	glasses := ui.UseState(ctx, "glasses", 0)

	drink := func() { glasses.Set(glasses.Get() + 1) }
	reset := func() { glasses.Set(0) }

	title := widgets.Heading(1, "Water")
	amount := ui.Text(fmt.Sprintf("%d of %d glasses", glasses.Get(), goal))
	bar := widgets.ProgressBar(widgets.ProgressBarProps{Value: float64(glasses.Get()) / goal})
	drinkButton := ui.Button("I drank a glass", drink)
	resetButton := ui.ButtonWithProps(ui.ButtonProps{
		Text:     "Start again",
		Variant:  ui.Ghost,
		OnClick:  reset,
		Disabled: glasses.Get() == 0,
	})

	return ui.ColumnWithProps(ui.StackProps{CSSClasses: []string{"app"}, Grow: 1},
		title,
		amount,
		bar,
		ui.RowWithProps(ui.StackProps{Gap: 8}, drinkButton, resetButton),
	)
}
```

Click on the button. The number and the bar change together.

<!-- check: code -->
<!-- shot: water-state 420x260 click=80,152 click=80,152 click=80,152 -->
<img src="../images/tutorials/water-state.png" width="420" alt="Three of eight glasses">

This is the most important part of the tutorial, so take your time:

1. `ui.UseState(ctx, "glasses", 0)` creates a state with the name `glasses` and the value 0 at the beginning. The name must be different for each state in the same component.
2. `glasses.Get()` returns the current value, and `glasses.Set(…)` changes it.
3. **When a state changes, GoReactGUI calls `App` again.** This time, `Get` returns the new value, so the text, the bar and the button are described anew. What differs from before is
   updated in the window.

So you never write "change the text to 4". You write *how the text depends on the number*, once, and it is always right.

There are two forms of buttons: `ui.Button(text, function)` is the short one. `ui.ButtonWithProps(ui.ButtonProps{…})` has all options, here a less important look (`Ghost`), and `Disabled` as long as there is
nothing to reset. You only write the options that you need.

## Step 5: make it beautiful

How things look is not in the Go code, but in a **stylesheet**. If you know CSS, you know most of it already. Replace `styles/app.scss`:

<!-- file: styles/app.scss -->
```scss
.app {
  align-items: center;
  justify-content: center;
  gap: 16px;
  padding: 24px;
  background-color: var(--surface);
}

.number {
  font-size: 44px;
  font-weight: 700;
  color: var(--primary);
}

progress { width: 260px; }
```

The first part belongs to the class `app`, which the column has in `CSSClasses`. It puts everything into the middle. The second one is for a class `number` that does not exist yet. Give it to the
text. In `app.go`, two parts replace `amount`: `number`, which has the class, and `target`. The file then looks like this:

<!-- file: app.go -->
```go
package main

import (
	"fmt"

	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

const goal = 8 // glasses

// App is the whole content of the window.
func App(ctx ui.Context) ui.Node {
	glasses := ui.UseState(ctx, "glasses", 0)

	drink := func() { glasses.Set(glasses.Get() + 1) }
	reset := func() { glasses.Set(0) }

	title := widgets.Heading(1, "Water")
	number := ui.TextWithProps(ui.TextProps{CSSClasses: []string{"number"}}, fmt.Sprint(glasses.Get()))
	target := widgets.Caption(fmt.Sprintf("of %d glasses", goal))
	bar := widgets.ProgressBar(widgets.ProgressBarProps{Value: float64(glasses.Get()) / goal})
	drinkButton := ui.Button("I drank a glass", drink)
	resetButton := ui.ButtonWithProps(ui.ButtonProps{
		Text:     "Start again",
		Variant:  ui.Ghost,
		OnClick:  reset,
		Disabled: glasses.Get() == 0,
	})

	return ui.ColumnWithProps(ui.StackProps{CSSClasses: []string{"app"}, Grow: 1},
		title,
		number,
		target,
		bar,
		ui.RowWithProps(ui.StackProps{Gap: 8}, drinkButton, resetButton),
	)
}
```

<!-- check: code -->
<!-- shot: water-style 420x360 click=150,274 click=150,274 click=150,274 click=150,274 click=150,274 -->
<img src="../images/tutorials/water-style.png" width="420" alt="A large number above a bar and two buttons, all in the middle">

- `.app` with a dot selects a **class**, `progress` without a dot selects a **kind of element**.
- `var(--primary)` is a **token**: a color of the theme. If you use tokens instead of fixed colors, your application fits its theme, in light and in dark mode. Switch your
  computer to dark mode to see it.

Play with the numbers while `greg dev` is running. Changes of the stylesheet do not even reset the counter.

## Step 6: a component of your own

Now you want to count coffee, too. You could copy everything, but then you would have to change everything twice. Better, make a component out of the counter, and use it twice.

greg can create the file. Use a second terminal, and go to the folder of the project there:

<!-- run -->
```sh
greg make:component Counter title:string goal:int
```

It has made `components/counter/counter.go`. The type `CounterProps` lists the **properties**, called *props*: what can be different each time. Replace the file with this:

<!-- file: components/counter/counter.go -->
```go
// Package counter contains a component. Each component has a folder of its own.
package counter

import (
	"fmt"

	"github.com/mcisback/go-react-gui/ui"
	"github.com/mcisback/go-react-gui/widgets"
)

// CounterProps configures a Counter.
type CounterProps struct {
	Title string
	Goal  int
}

// Counter counts up to a goal.
func Counter(ctx ui.Context, p CounterProps) ui.Node {
	count := ui.UseState(ctx, "count", 0)

	message := fmt.Sprintf("of %d", p.Goal)
	if count.Get() >= p.Goal {
		message = "Done for today!"
	}

	number := ui.TextWithProps(ui.TextProps{CSSClasses: []string{"number"}}, fmt.Sprint(count.Get()))
	caption := widgets.Caption(message)
	bar := widgets.ProgressBar(widgets.ProgressBarProps{
		Value: float64(count.Get()) / float64(p.Goal),
	})
	moreButton := ui.Button("One more", func() { count.Set(count.Get() + 1) })
	resetButton := ui.ButtonWithProps(ui.ButtonProps{
		Text:     "Start again",
		Variant:  ui.Ghost,
		OnClick:  func() { count.Set(0) },
		Disabled: count.Get() == 0,
	})

	return widgets.CardWithProps(widgets.CardProps{Title: p.Title},
		number,
		caption,
		bar,
		ui.RowWithProps(ui.StackProps{Gap: 8}, moreButton, resetButton),
	)
}
```

And `app.go` becomes short. `ui.ComponentWithProps` places a component with props:

<!-- file: app.go -->
```go
package main

import (
	"github.com/mcisback/go-react-gui/ui"

	"water/components/counter"
)

// App is the whole content of the window.
func App(ctx ui.Context) ui.Node {
	water := ui.ComponentWithProps(counter.Counter, counter.CounterProps{
		Title: "Water",
		Goal:  8,
	})
	coffee := ui.ComponentWithProps(counter.Counter, counter.CounterProps{
		Title: "Coffee",
		Goal:  3,
	})

	return ui.RowWithProps(ui.StackProps{CSSClasses: []string{"app"}, Grow: 1},
		water,
		coffee,
	)
}
```

<!-- check: code -->
<!-- shot: water-components 720x360 click=135,248 click=135,248 click=440,248 click=440,248 click=440,248 -->
<img src="../images/tutorials/water-components.png" width="720" alt="Two counters next to each other">

**Each of them has its own state**, although it is the same code. That is the point of components: write once, use as often as you like.

**The quick way for next time.** greg knows all ready-made components, and recognizes them by the name:

```sh
greg make:component LoginButton
```

It asks whether you want a button, and whether it should have a [controller](14-controllers.md) or a stylesheet of its own; press Enter if you do not know. Then it writes the file, and tells you which lines to add to your application, also for reacting to clicks. Try it with `NoteTextArea` or `VolumeSlider`, too.
`greg list:widgets` shows what there is.

Two things to notice:

- `"water/components/counter"` is the name of your module, `water`, followed by the folder. Its last part, `counter`, is how you write it in the code: `counter.Counter` is the component `Counter` from there. The name of the module is in the first line of `go.mod`.
- Go only lets other packages use what begins with a **capital letter**. That is why it is `Counter` and `Title`.

## Step 7: a test

Does it still work after the next change? You could try it by hand each time, or let the computer do it. The file `app_test.go` exists already, but it still looks for *Hello from Water*, so it would fail now. Replace it:

<!-- file: app_test.go -->
```go
package main

import (
	"strings"
	"testing"

	"github.com/mcisback/go-react-gui/backend/headless"
	"github.com/mcisback/go-react-gui/ui"

	"water/styles"
)

func TestApp(t *testing.T) {
	b := headless.New(func(w *headless.Window) {
		for range 8 {
			w.Click("One more") // the first button with this text
		}
		if !strings.Contains(w.Text(), "Done for today!") {
			t.Errorf("no message: %q", w.Text())
		}
		w.Click("Start again")
		if strings.Contains(w.Text(), "Done for today!") {
			t.Error("the counter was not reset")
		}
	})
	if err := ui.Run(ui.WindowOptions{Backend: b, Theme: styles.Theme}, App); err != nil {
		t.Fatal(err)
	}
}
```

<!-- check -->
```sh
greg test
```

```text
ok  	water	0.006s
```

The test runs the whole application *without a window*, clicks like a user, and reads what is visible. It takes milliseconds.

## Step 8: give it to somebody

<!-- run -->
```sh
greg package
```

The folder `dist` now contains your application, with a name and an icon: `Water.app` on macOS, `Water.exe` on Windows, or a folder with a file `install.sh` on Linux. Open it with a double click. The one who
gets it needs neither Go nor greg.

You can also make it for other systems than your own: `greg package -target windows`. [Publishing](12-publishing.md) explains the details, such as your own icon.

## What you have learned

| | |
| --- | --- |
| **Component** | a function that returns a part of the interface. `ui.ComponentWithProps` places it |
| **Props** | what is different each time, as a type of your own |
| **State** | what changes: `ui.UseState`, `Get`, `Set`. A change calls the component again |
| **Layout** | `ui.Row` and `ui.Column`, inside of each other, and `ui.RowWithProps` with a gap or a class |
| **Stylesheet** | how it looks. Classes begin with a dot, tokens like `var(--primary)` are colors of the theme |

Next: [a to-do list](03-todo-list.md), with lists, text input and a file. Or read [the ideas in detail](../components.md).
