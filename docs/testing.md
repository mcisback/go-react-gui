# Testing

The backend `headless` runs a complete application without a display or a GPU. It simulates input
and records what is drawn. A test takes milliseconds, always gives the same result, and works on
any CI server.

- [A test](#a-test)
- [Simulating the user](#simulating-the-user)
- [Checking the result](#checking-the-result)
- [Time and animations](#time-and-animations)
- [Goroutines](#goroutines)
- [Popups, windows and dialogs](#popups-windows-and-dialogs)
- [Sizes and themes](#sizes-and-themes)
- [Errors](#errors)
- [Looking at it](#looking-at-it)

<!-- given: func App(ctx ui.Context) ui.Node { return nil } -->
<!-- given: var t *testing.T -->
<!-- given: var w *headless.Window -->

## A test

```go
func TestCounter(t *testing.T) {
	b := headless.New(func(w *headless.Window) {
		w.Click("Increment")
		if got := w.Text(); got != "Count: 1|Increment|Reset" {
			t.Error(got)
		}
	})
	if err := ui.Run(ui.WindowOptions{Backend: b}, Counter); err != nil {
		t.Fatal(err)
	}
}

func Counter(ctx ui.Context) ui.Node { return nil } // the component to test
```

The script runs after the first frame, and the window closes when it returns. To test a single
component with props, wrap it: `func(ctx ui.Context) ui.Node { return ui.ComponentWithProps(Row, props) }`.

Tests that run in parallel must not share a `Theme` that they change.

## Simulating the user

| | |
| --- | --- |
| `w.Click("Save")` | clicks the text; panics with everything that is visible if it is not there |
| `w.ClickAt(x, y)`, `w.Move(x, y)`, `w.Button(down)` | the pointer |
| `w.DragTo("Write", "Done")`, `w.Drag(x1, y1, x2, y2)` | [drags](drag-and-drop.md) from one text or position to another |
| `w.DropFiles(x, y, "/a.png")` | drops files of another application |
| `w.Type("Milk")` | enters text at the focus |
| `w.Press(ui.KeyEnter, 0)` | a key, with modifiers: `w.Press(ui.KeyS, ui.ModControl)` |
| `w.Frame(events...)` | any events, such as scrolling |

Each of them shows the next frame. Call `w.Frame()` to show one after you changed something from
outside.

```go
w.Move(100, 100)
w.Frame(backend.Event{Kind: backend.EventScroll, DY: 200})
```

Shortcuts use ⌘ on macOS, so choose the modifier like the application does:

```go
primary := ui.ModControl
if !primary.Primary() {
	primary = ui.ModMeta
}
w.Press(ui.KeyZ, primary)
```

## Checking the result

`w.Text()` returns all visible lines of text, separated by `|`. For most tests, that is the best
check: it describes what the user sees and survives changes of the layout.

`w.Find("Total")` returns the position of a text, `w.Commands(kind)` the drawing commands, and
`w.Title`, `w.TextInput` and `w.Closing()` the state of the window. `w.Compose("か")` acts like an input method that is
working on a text, and `w.Type("か")` enters it.

```go
if a, b := w.Find("Name"), w.Find("Email"); b.Y <= a.Y {
	t.Error("the fields are not below each other")
}
```

`w.Outline()` returns an indented list of what is on screen, with captions, values and states such as `(focused)`. It is good for messages: `t.Errorf("not saved:\n%s", w.Outline())`. To see what happened before a
test failed, set `Trace: ui.TraceText(t.Output())`; see [Finding mistakes](debugging.md#in-tests). The logic of [controllers](controllers.md#test-the-logic) can be tested without any window.

`w.Elements()` returns the same as data: what each thing is, its name, its value, its states and its place. So a test can make sure that every button says what it does, also those with only an icon:

```go
func TestButtonsHaveNames(t *testing.T) {
	err := ui.Run(ui.WindowOptions{Backend: headless.New(func(w *headless.Window) {
		for _, e := range w.Elements() {
			if e.Role == "button" && e.Name == "" {
				t.Errorf("the button at %v has no name", e.Rect)
			}
		}
	})}, App)
	if err != nil {
		t.Fatal(err)
	}
}
```

Elements can contain others, in `Inside`. Text on a button, the label of a `Field` and the one of an `IconButton` are names. For everything else, there is `Label`, for example in `ui.ButtonProps` and `ui.BoxProps`. It is not shown.

Screen readers receive the same elements. `w.Focused()` returns the one that they announce, and `w.Act(e, backend.ActionClick, "")` uses an element as they do, without the mouse.

Text that is fully transparent or outside of the visible area does not count as visible.

## Time and animations

Time stands still until you move it. Something that fades in is therefore invisible at first:

```go
w.Click("Add")
w.Advance(time.Second) // until everything has appeared
w.Find("Added.")
```

`Advance` affects transitions and animations. Timers that your own code starts use the real time.

## Goroutines

The script runs on the UI thread. After a background goroutine has set state, the next frame shows
it. Wait for the goroutine, not for a period of time:

```go
func TestLoading(t *testing.T) {
	loaded := make(chan struct{})
	app := func(ctx ui.Context) ui.Node {
		text := ui.UseState(ctx, "text", "Loading")
		ui.UseEffect(ctx, "load", func() func() {
			go func() {
				text.Set("Loaded")
				close(loaded)
			}()
			return nil
		}, ui.Once())
		return ui.Text(text.Get())
	}
	b := headless.New(func(w *headless.Window) {
		<-loaded
		w.Frame()
		w.Find("Loaded")
	})
	if err := ui.Run(ui.WindowOptions{Backend: b}, app); err != nil {
		t.Fatal(err)
	}
}
```

Run such tests with `-race`.

## Popups, windows and dialogs

Popups and other windows are in `w.Windows`, each with the same methods:

```go
w.Click("More")
w.Windows[0].Click("Rename")
```

Dialogs wait for your answer:

```go
w.Click("Delete all")
w.Messages[0].Done(1, nil) // the second button
w.Frame()

w.Click("Open…")
w.Files[0].Done([]string{"/tmp/notes.txt"}, nil)
w.Frame()
```

`headless` supports everything. To see how your application copes with less, limit it. This is what
Ebitengine offers:

```go
b := headless.New(nil)
b.Limit = &backend.Capabilities{Clipboard: true, Layers: true, SystemAppearance: true}
```

Popups are then drawn inside the window, and belong to `w` itself.

## Sizes and themes

This finds text that leaves the window, in all themes. The examples use it:

```go
for _, theme := range themes.All() {
	b := headless.New(func(w *headless.Window) {
		for _, width := range []int{1200, 760, 420} {
			w.SetSize(width, 600)
			w.Frame()
			for _, c := range w.Output.Commands {
				if c.Text != "" && c.Rect.X+c.Rect.W > float64(width) {
					t.Errorf("%s: %q does not fit into %d", theme.Name, c.Text, width)
				}
			}
		}
	})
	if err := ui.Run(ui.WindowOptions{Backend: b, Theme: theme.New()},
		App,
	); err != nil {
		t.Fatal(err)
	}
}
```

`w.Appearance = backend.AppearanceDark` simulates a system in dark mode.

## Errors

Panics in components are contained, so a test does not notice them by itself. Let it:

<!-- given: var b *headless.Backend -->

```go
err := ui.Run(ui.WindowOptions{
	Backend: b,
	OnError: func(err error) { t.Errorf("unexpected: %v", err) },
}, App)
```

## Looking at it

`headless` knows positions and colors but draws no pixels. Use a real backend to judge how something
looks. On a Linux server, `xvfb-run go run ./yourapp` provides a virtual display.
[`examples/tasks`](../examples/tasks/main_test.go) and
[`examples/budget`](../examples/budget/main_test.go) contain larger tests.
