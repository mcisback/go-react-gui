# Input and focus

Buttons, text fields and other controls handle their input themselves. This page is for
everything beyond that.

- [How events travel](#how-events-travel)
- [Pointer](#pointer)
- [Wheel](#wheel)
- [Keyboard](#keyboard)
- [Text](#text)
- [Focus](#focus)
- [Moving the focus](#moving-the-focus)
- [Shortcuts](#shortcuts)

<!-- given: func save() {} -->
<!-- given: func undo() {} -->
<!-- given: var content ui.Node -->

## How events travel

Handlers belong to `Box`. An event goes to the innermost box concerned and then outwards, until a
handler calls `StopPropagation`:

```go
return ui.BoxWithProps(ui.BoxProps{OnClick: func(*ui.PointerEvent) { log.Print("card") }},
	ui.BoxWithProps(ui.BoxProps{OnClick: func(e *ui.PointerEvent) {
		log.Print("only the inner box")
		e.StopPropagation()
	}}, ui.Text("Click")),
)
```

Built-in controls stop the clicks that they handle, so a button in a clickable card does not
click the card.

A box with `Disabled` swallows all input for itself and its content. Between two events,
components are evaluated if state changed, so a handler never acts on something outdated.

## Pointer

| Handler | |
| --- | --- |
| `OnClick` | the primary button was pressed *and* released on the box; also Enter and Space with the focus |
| `OnPointerDown`, `OnPointerUp` | any button; see `e.Button` |
| `OnPointerMove` | the pointer moved over the box |
| `OnPointerEnter`, `OnPointerLeave` | do not travel outwards |

`e.X` and `e.Y` are relative to the box, `e.WindowX` and `e.WindowY` to the window.

While a button is held, all events go to where it was pressed, even outside of the window. So
changing a size or a position with the mouse is simple:

```go
func Splitter(ctx ui.Context, width ui.State[float64]) ui.Node {
	drag := ui.UseRef(ctx, "drag", struct {
		on          bool
		start, from float64
	}{})
	return ui.BoxWithProps(ui.BoxProps{
		Style:  ui.Style{Width: ui.Px(6), Background: ui.Hex("#d4d4d8")},
		Cursor: ui.CursorResizeHorizontal,
		OnPointerDown: func(e *ui.PointerEvent) {
			drag.Current.on, drag.Current.start, drag.Current.from = true, e.WindowX, width.Get()
		},
		OnPointerMove: func(e *ui.PointerEvent) {
			if drag.Current.on {
				width.Set(max(120, drag.Current.from+e.WindowX-drag.Current.start))
			}
		},
		OnPointerUp: func(*ui.PointerEvent) { drag.Current.on = false },
	})
}
```

To drag *something somewhere*, such as a card to another column or a file into the window, there is
[Drag and drop](drag-and-drop.md).

For a different look while hovered or pressed, use `:hover` and `:active` in a stylesheet, or
`BoxProps.Hover` and `Active`. State set in `OnPointerEnter` works, but evaluates the component.

## Wheel

`OnScroll` receives `DX` and `DY`, how far to move towards the end of the content. Handle it to zoom,
for example. For lists, use a [`ScrollView`](layout.md#scrolling), which stops the event unless it
is already at the end.

## Keyboard

`OnKeyDown` and `OnKeyUp` go to the focused box and then outwards. A key is a **position** on a US
keyboard: `ui.KeyQ` is the key labeled A on a French one. Never derive text from keys.

```go
return ui.BoxWithProps(ui.BoxProps{
	Focusable: true,
	OnKeyDown: func(e *ui.KeyEvent) {
		switch {
		case e.Key == ui.KeyDelete && !e.Repeat:
			log.Print("delete")
		case e.Key == ui.KeyS && e.Mods.Primary():
			save()
		default:
			return // not ours: others may want it
		}
		e.StopPropagation()
	},
}, content)
```

`e.Mods.Primary()` is the usual modifier for shortcuts: ⌘ on macOS and Ctrl elsewhere.
`e.Mods.Has(ui.ModShift)` checks for a single one. `e.Repeat` is set while a key is held.

Stopping a key also prevents its default action: Tab moves the focus, and Enter and Space click the
focused box.

## Text

`OnText` receives entered characters, after the keyboard layout and dead keys. A focused box with
this handler tells the system that text is expected, which matters for input methods. Normally
you use a [`TextField`](widgets/inputs.md#textfield-and-textarea).

For Chinese, Japanese and Korean, several keys make one character. An input method of the system turns them into text, and shows suggestions. Text fields show what it is working on, underlined, at the caret. The value
changes when the user confirms it, or goes on with something else, such as a click on "Save". Until then, Enter, Tab and the arrow keys belong to the input method, and your handlers do not get them. This works with the
SDL backend. The characters come from a [font](widgets/text.md) of the system, unless one of yours contains them.

For a control of your own with `OnText`, the unfinished text appears in a small box below it. To show it in place, use `OnCompose`:

<!-- given: var value, unfinished ui.State[string] -->

```go
editor := ui.BoxWithProps(ui.BoxProps{
	Focusable: true,
	OnText:    func(e *ui.TextEvent) { value.Set(value.Get() + e.Text) },
	OnCompose: func(e *ui.ComposeEvent) { unfinished.Set(e.Text) }, // empty at the end
}, ui.Text(value.Get()+unfinished.Get()))
```

## Focus

One box per window has the focus. A box can have it if it is `Focusable`, as all controls are.

- Tab and Shift+Tab go through all of them, in the order of the tree. There is no way to define
  another order, so arrange the tree in the order in which people read.
- Clicking focuses the innermost focusable box, or none.
- `ScrollView` follows the focus, so that the focused box is always visible.
- While a [popup](windows.md#popups) is open, it receives the keyboard.

In stylesheets, `:focus-visible` matches if the focus came from the keyboard. Show it clearly:
people who do not use a mouse see nothing else. `:focus` also matches after a click, and
`:focus-within` on all boxes around it.

## Moving the focus

A handle lets handlers and effects focus a box:

```go
func SearchBar(ctx ui.Context) ui.Node {
	text := ui.UseState(ctx, "text", "")
	field := ui.UseFocus(ctx, "field")
	return ui.RowWithProps(ui.StackProps{Gap: 8},
		ui.TextField(ui.TextFieldProps{
			Value:    text.Get(),
			OnChange: text.Set,
			Handle:   field,
		}),
		ui.Button("Clear", func() {
			text.Set("")
			field.Focus()
		}),
	)
}
```

`BoxProps` has a `Handle`, too. If the box is hidden or gone, `Focus` does nothing. For a field that
should have the focus when it appears, set `AutoFocus`.

## Shortcuts

`OnKeyDown` works only around the focus. For the whole window, use `OnShortcut`. It receives every key
that no handler at the focus stopped, wherever the focus is, and even if there is none:

```go
return ui.BoxWithProps(ui.BoxProps{
	Style: ui.Style{Grow: 1},
	OnShortcut: func(e *ui.KeyEvent) {
		if !e.Mods.Primary() {
			return
		}
		switch e.Key {
		case ui.KeyS:
			save()
		case ui.KeyZ:
			undo()
		default:
			return
		}
		e.StopPropagation()
	},
}, content)
```

Inner boxes are asked before outer ones. A text field keeps its own keys: Ctrl+Z reaches the
application only when the field has nothing to undo. Use modifiers for shortcuts, or they
collide with typing. They work only while the window is active; system-wide shortcuts are not
supported.
