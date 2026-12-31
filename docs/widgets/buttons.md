# Buttons

- [Button](#button) · [ActionButton](#actionbutton) · [IconButton](#iconbutton) · [ToggleButton](#togglebutton) ·
  [CopyButton](#copybutton)
- [ButtonGroup](#buttongroup) · [MenuButton](#menubutton) · [SplitButton](#splitbutton)

All of them work with Tab, Enter and Space, too.

<!-- given: func save() {} -->
<!-- given: func remove() {} -->

## Button

`ui.Button` is the short form for the main action. `ui.ButtonWithProps` has all options, above all the `Variant`:

<!-- show: button 560x110 -->
<img src="../images/widgets/button.png" width="560" alt="Buttons in all variants">

```go
return ui.WrapWithProps(ui.StackProps{Gap: 8},
	ui.Button("Save", save),
	ui.ButtonWithProps(ui.ButtonProps{Variant: ui.Secondary, Text: "Secondary"}),
	ui.ButtonWithProps(ui.ButtonProps{Variant: ui.Outlined, Text: "Outlined"}),
	ui.ButtonWithProps(ui.ButtonProps{Variant: ui.Ghost, Text: "Ghost"}),
	ui.ButtonWithProps(ui.ButtonProps{Variant: ui.Link, Text: "Link"}),
	ui.ButtonWithProps(ui.ButtonProps{Variant: ui.Success, Text: "Success"}),
	ui.ButtonWithProps(ui.ButtonProps{Variant: ui.Warning, Text: "Warning"}),
	ui.ButtonWithProps(ui.ButtonProps{
		Variant: ui.Danger,
		Text:    "Delete",
		OnClick: remove,
	}),
	ui.ButtonWithProps(ui.ButtonProps{Text: "Disabled", Disabled: true}),
)
```

**Which one?** One `Primary` button per page for what people usually want, `Outlined` or `Secondary` for other actions, `Ghost` for
less important ones such as *Cancel*, and `Danger` for what destroys something.

`ButtonWithProps` also takes children, which follow the text. Mark the current button of a group with `State: ui.StateSelected`. To make
it wide, use `Style: ui.Style{Width: ui.Percent(100)}`.

**The function** can be missing, for example while you only try out the look: `ui.Button("Save")`. The click then goes to what is around the button: a
[`Box`](containers.md#box) with `OnClick`, or [`Listen`](containers.md#listen), which connects it afterwards. There can also be several functions, which are called one after the other: `ui.Button("Save", save, closeDialog)`.
Give them names, as in [Names for functions and elements](../components.md#names-for-functions-and-elements), if they have more than one line.

All options: [`Button`](../reference/ui.md#button), [`ButtonWithProps`](../reference/ui.md#buttonwithprops).

## ActionButton

A button with icons that can show progress. While `Loading` is set, it cannot be clicked again.

<!-- show: actionbutton 420x70 -->
<img src="../images/widgets/actionbutton.png" width="420" alt="Buttons with icons, one of them in progress">

```go
saving := ui.UseState(ctx, "saving", true)
return ui.RowWithProps(ui.StackProps{Gap: 8},
	widgets.ActionButton(widgets.ActionButtonProps{
		Text:    "Save",
		Icon:    icons.Save,
		OnClick: save,
	}),
	widgets.ActionButton(widgets.ActionButtonProps{
		Text:     "Next",
		Trailing: icons.ArrowRight,
		Variant:  ui.Outlined,
	}),
	widgets.ActionButton(widgets.ActionButtonProps{
		Text:    "Saving",
		Loading: saving.Get(),
	}),
)
```

How to do the work in the background and stop the progress afterwards is in the
[tutorial about loading data](../tutorials/07-loading-data.md).

## IconButton

Only an icon. The `Label` is shown as a tooltip, so give it always. The `Variant` is usually `Ghost` or `Outlined`.

<!-- show: iconbutton 260x70 -->
<img src="../images/widgets/iconbutton.png" width="260" alt="Three icons as buttons">

```go
return ui.RowWithProps(ui.StackProps{Gap: 8},
	widgets.IconButton(widgets.IconButtonProps{
		Icon:    icons.Edit,
		Label:   "Edit",
		Variant: ui.Outlined,
	}),
	widgets.IconButton(widgets.IconButtonProps{
		Icon:    icons.Trash,
		Label:   "Delete",
		Variant: ui.Ghost,
		OnClick: remove,
	}),
	widgets.IconButton(widgets.IconButtonProps{
		Icon:     icons.Star,
		Label:    "Remember",
		Variant:  ui.Ghost,
		Selected: true,
	}),
)
```

## ToggleButton

A button that stays pressed.

<!-- show: togglebutton 260x70 -->
<img src="../images/widgets/togglebutton.png" width="260" alt="A pressed and a normal button">

```go
bold := ui.UseState(ctx, "bold", true)
return ui.RowWithProps(ui.StackProps{Gap: 8},
	widgets.ToggleButton(widgets.ToggleButtonProps{
		Icon:  icons.Bold,
		Value: bold.Bind(),
	}),
	widgets.ToggleButton(widgets.ToggleButtonProps{Text: "Preview", Icon: icons.Eye}),
)
```

## CopyButton

Copies a text to the clipboard, and shows for a moment that it has worked. Without a `Label`, it is only an icon.

<!-- show: copybutton 260x70 -->
<img src="../images/widgets/copybutton.png" width="260" alt="Two buttons for copying">

```go
return ui.RowWithProps(ui.StackProps{Gap: 8},
	widgets.CopyButton(widgets.CopyButtonProps{
		Text:  "https://example.com",
		Label: "Copy link",
	}),
	widgets.CopyButton(widgets.CopyButtonProps{Text: "4711"}),
)
```

## ButtonGroup

Joins buttons that belong together.

<!-- show: buttongroup 260x70 -->
<img src="../images/widgets/buttongroup.png" width="260" alt="Three connected buttons">

```go
return widgets.ButtonGroup(
	widgets.ToggleButton(widgets.ToggleButtonProps{Icon: icons.Bold, Default: true}),
	widgets.ToggleButton(widgets.ToggleButtonProps{Icon: icons.Italic}),
	widgets.ToggleButton(widgets.ToggleButtonProps{Icon: icons.Underline}),
)
```

If exactly one of them can be chosen, a [`Segmented`](choices.md#segmented) control is better.

## MenuButton

Opens a menu.

<!-- show: menubutton 280x190 click=70,38 -->
<img src="../images/widgets/menubutton.png" width="280" alt="A button with an open menu">

```go
return ui.Row(widgets.MenuButton(widgets.MenuButtonProps{
	Text:    "More",
	Variant: ui.Outlined,
	Items: widgets.Items(
		widgets.Command{Label: "Rename", Icon: icons.Edit, Run: save},
		widgets.Command{Label: "Duplicate", Icon: icons.Copy, Run: save},
		widgets.Command{Label: "Delete", Icon: icons.Trash, Run: remove},
	),
}))
```

[Menus and commands](menus.md) describes the items.

## SplitButton

A button for the usual action, with a menu for others next to it.

<!-- show: splitbutton 280x160 click=117,38 -->
<img src="../images/widgets/splitbutton.png" width="280" alt="A button with a separate arrow and an open menu">

```go
return ui.Row(widgets.SplitButton(widgets.MenuButtonProps{
	Text:    "Run",
	Icon:    icons.Play,
	OnClick: save,
	Items: widgets.Items(
		widgets.Command{Label: "Run without cache", Run: save},
		widgets.Command{Label: "Schedule…", Icon: icons.Clock, Run: save},
	),
}))
```
